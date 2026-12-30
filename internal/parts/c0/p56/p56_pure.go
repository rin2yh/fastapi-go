//go:build !arm64 && !amd64

package p56

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p55"
	"unsafe"
)

func Fn608(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a5 + 15783
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a5 + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a5 + 24710
	gL = m.G10
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	gN = m.Env.PyErr_Format(m, gM, a5+98279, b+48)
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
	Fn393(m, gG+15764, 717, gG+1936)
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bC + 15783
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bC + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bC + 24710
	iW = m.G10
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	iY = m.Env.PyErr_Format(m, iX, bC+98279, b+80)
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
	a6 = Fn600(m, d, gX)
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
	Fn393(m, gm+15764, v, gm+1936)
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
	gP = Fn529(m, l3, cK, b+112, bK, b+104, l2, a4, gO+15783, bK)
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
	gK = Fn529(m, l3, cK, b+112, bH, b+104, l2, a4, gJ+15783, bH)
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
	g4 = Fn601(m, d)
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
	aw = Fn404(m, ht, b+116, -2147483647)
	a = m.M
	if aw == bV {
		I = bV
		J = dk
		goto b
	}
	N = 0
	Fn406(m, aw, N, N)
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
	c1 = Fn415(m, bS)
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
	w = Fn404(m, av, da, db)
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
	du = Fn415(m, bW)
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
	x = Fn404(m, ay, dD, dE)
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
	dV = Fn404(m, aA, dT, dU)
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
	d5 = Fn415(m, b2)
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
	h = Fn404(m, aC, ee, ef)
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
	en = Fn428(m, el)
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
	h9 = Fn601(m, d)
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
	iC = Fn558(m)
	a = m.M
	if iC != 0 {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e8
	fb = m.G1
	if O != 0 {
		goto cd
	}
	fc = 24710
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fb + fc
	iD = m.G25
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	iF = m.Env.PyErr_Format(m, iE, fb+49421, b+32)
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
	il = m.Env.PyErr_Format(m, ik, ii+98363, b)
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
	eF = 24710
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eE + eF
	im = m.G25
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	io = m.Env.PyErr_Format(m, in, eE+49421, b+16)
	a = m.M
	Z = 0
	aa = cc
	ab = f
	ac = eD
	goto c
ck:
	eF = 98896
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
	ir = Fn561(m, iq)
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
	H = Fn398(m, X, iv, 1, 0)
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
	l = Fn577(m, g, Y, e1)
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
	fc = 98896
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
	fI = Fn415(m, cu)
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
	K = Fn404(m, aK, fN, fO)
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
	ga = Fn404(m, aN, f8, f9)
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
	cy = Fn415(m, cx)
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
func Fn4039(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ci, gh, b, cj, aQ, ck, bh, cl, bi, cm, bj, cn, gi, gj, bk, co int32
	var bl, cp, bm, cq, aR, gk, gl, gm, gn, gp, cr, cs, bn, bo, gq, bp int32
	var bq, N, O, gr, gs, gt, gu, ct, g, d, c, z, cu, cv, gv, gw int32
	var s, cw, cx, br, cy, gx, gy, gz, gA, t, cz, cA, cB, cC, cD, cE int32
	var cF, cG, bs, gB, gC, A, cH, cI, w, gD, bt, D, gE, cJ, bu, cK int32
	var bv, cL, gF, aS, E, F, cM, cN, gG, gH, f, cO, cP, ai, cQ, gI int32
	var gJ, cR, cS, aT, cT, gK, cU, aU, cV, cW, aj, gL, gM, gN, gO, cX int32
	var cY, cZ, gP, gQ, gR, ak, c0, al, c1, bw, bx, c2, c3, j, c4, c5 int32
	var c6, by, gS, bz, P, am, c7, c8, c9, da, gT, db, gU, gV, dc, dd int32
	var e, p, de, gW, gX, gY, an, df, dg, dh, di, dj, dk, B, dl, dm int32
	var dn, gZ, g0, ao, do, dp, dq, dr, bA, ds, dt, du, dv, dw, ap, aq int32
	var ar, as, bB, dx, dy, dz, dA, g1, g2, g3, dB, at, au, av, aw, dC int32
	var ax, dD, dE, ay, dF, aV, dG, dH, dI, dJ, dK, dL, dM, dN, k, az int32
	var l, dO, g4, h, g5, G, g6, q, g7, g8, g9, aA, bC, bD, dP, dQ int32
	var bE, bF, dR, bG, ha, bH, dS, hb, dT, bI, dU, bJ, bK, dV, dW, bL int32
	var dX, hc, n, aW, hd, he, dY, dZ, d0, hf, hg, bM, aX, d1, d2, d3 int32
	var d4, d5, d6, hh, d7, hi, d8, hj, hk, Q, d9, hl, hm, H, ea, eb int32
	var ec, ed, aB, ee, ef, hn, bN, ho, aC, eg, eh, hp, hq, hr, ei, x int32
	var hs, ej, ht, ek, hu, hv, u, bO, el, em, en, hw, eo, hx, ep, hy int32
	var hz, I, eq, hA, hB, bP, bQ, er, es, et, eu, ev, J, R, ew, hC int32
	var K, ex, aD, ey, ez, eA, eB, eC, eD, eE, eF, bR, eG, eH, eI, hD int32
	var hE, aY, eJ, eK, eL, eM, eN, eO, eP, hF, hG, eQ, hH, i, hI, L int32
	var hJ, r, hK, hL, hM, aE, bS, bT, eR, eS, bU, bV, eT, bW, hN, bX int32
	var eU, hO, eV, bY, eW, bZ, b0, eX, eY, b1, eZ, hP, o, aZ, hQ, hR int32
	var e0, e1, e2, S, a0, a1, hS, hT, a2, e3, e4, e5, e6, e7, e8, a3 int32
	var hU, hV, hW, e9, v, fa, fb, hX, hY, a4, fc, fd, fe, ff, fg, fh int32
	var hZ, fi, fj, fk, fl, h0, fm, a5, fn, fo, h1, h2, h3, h4, h5, h6 int32
	var T, U, V, W, X, fp, b2, b3, b4, b5, b6, b7, b8, fq, fr, fs int32
	var b9, aF, aG, aH, aI, aJ, aK, aL, aM, aN, ft, a6, fu, fv, fw, fx int32
	var fy, fz, ca, cb, cc, fA, fB, fC, fD, fE, C, Y, cd, Z, ce, cf int32
	var aa, ab, ac, cg, ch, a7, fF, fG, a8, fH, fI, a9, fJ, fK, fL, fM int32
	var fN, fO, fP, fQ, fR, fS, fT, fU, fV, ad, ae, af, ag, ah, fW, fX int32
	var fY, fZ, f0, f1, f2, f3, y, ba, f4, f5, bb, f6, f7, bc, f8, f9 int32
	var aO, bd, h7, h8, h9, be, ga, gb, bf, gc, gd, bg, ge, gf, gg, aP int32
	var ia, ib int64
	_, _, _, _, _, _ = gm, gO, gR, g3, hT, h9
	ci = 0
	gh = m.G0
	b = gh - 192
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 0
	cj = m.G1
	ia = *(*int64)(unsafe.Add(a, uint32(cj)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(cj)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ib
	if l3 == ci {
		goto S
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aQ < 0 {
		goto g
	}
	if aQ == 0 {
		goto S
	}
	ck = l1 + l2<<2
	switch l2 {
	case 0:
		goto aO
	case 1:
		goto T
	case 2:
		goto U
	case 3:
		goto aP
	default:
	}
aQ:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 3
	aR = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aR + 9631
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aR + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aR + 24710
	gk = m.G10
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	gm = m.Env.PyErr_Format(m, gl, aR+98279, b+48)
	a = m.M
h:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bf == 0 {
		goto l
	}
	gc = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < gc {
		goto l
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = gd
	if gd != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
l:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bg == 0 {
		goto m
	}
	ge = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < ge {
		goto m
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = gf
	if gf != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
m:
	gg = m.G1
	Fn3792(m, gg+9585, 715, gg+969)
	a = m.M
	aP = 0
i:
	m.G0 = b + 192
	return aP
g:
	be = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if be == 0 {
		goto h
	}
	ga = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < ga {
		goto h
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = gb
	if gb != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
	goto h
d:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 3
	bd = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bd + 9631
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bd + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bd + 24710
	h7 = m.G10
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	h9 = m.Env.PyErr_Format(m, h8, bd+98279, b+80)
	a = m.M
	goto g
aR:
	aO = O + 2
	goto d
aS:
	aO = O + 3
	goto d
aT:
	aO = l2 + bo
	goto d
j:
	g = *(*int32)(unsafe.Add(a, uint32(b)+120))
	d = *(*int32)(unsafe.Add(a, uint32(b)+112))
	c = *(*int32)(unsafe.Add(a, uint32(b)+116))
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = z
	cu = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cu {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cu + 1
aU:
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cv
	gv = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c
	s = m.Env.PyObject_VectorcallMethod(m, gw, b+128, int32(-2147483647), cv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = s
	cw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cw {
		goto V
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cx
	if cx != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
V:
	br = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = br
	cy = 717
	if s == br {
		fD = br
		fE = cy
		goto W
	}
	gx = m.G31
	if s == gx {
		goto X
	}
	gy = m.G30
	if s == gy {
		goto X
	}
	gz = m.G5
	if s != gz {
		goto aV
	}
X:
	gA = m.G31
	cA = base.B2i32(s == gA)
aW:
	cB = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cB {
		goto Y
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cC
	if cC != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
Y:
	if cA == 0 {
		goto aX
	}
	cD = m.G5
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < cE {
		y = cD
		goto e
	}
	cF = m.G5
	*(*int32)(unsafe.Add(a, uint32(cF))) = cE + 1
	y = cF
e:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ba == 0 {
		goto n
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < f4 {
		goto n
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = f5
	if f5 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
n:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bb == 0 {
		goto o
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < f6 {
		goto o
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = f7
	if f7 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
o:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bc == 0 {
		aP = y
		goto i
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < f8 {
		aP = y
		goto i
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = f9
	if f9 != 0 {
		aP = y
		goto i
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
	aP = y
	goto i
Z:
	cr = 3
	cs = l2 & cr
	if cs == cr {
		bq = l2
		goto aY
	}
	bn = b + 112 + l2<<2
	bo = 0
aZ:
	gq = *(*int32)(unsafe.Add(a, uint32(bn)))
	if gq == 0 {
		goto aT
	}
	bp = bo + 1
	if cs^bp != 3 {
		bn = bn + 4
		bo = bp
		goto aZ
	}
	bq = l2 + bp
aY:
	if uint32(l2) < 3 {
		goto j
	}
	N = b + 112 + bq<<2
	O = bq
a0:
	gr = *(*int32)(unsafe.Add(a, uint32(N)))
	if gr == 0 {
		aO = O
		goto d
	}
	gs = *(*int32)(unsafe.Add(a, uint32(N+4)))
	if gs != 0 {
		goto a1
	}
	aO = O + 1
	goto d
aO:
	gn = m.G1
	gp = Fn3958(m, l3, ck, b+128, b+112, l2, aQ, gn+9631)
	a = m.M
	if gp < 0 {
		goto g
	}
	goto Z
S:
	if l2 != 3 {
		goto aQ
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l1)))
	co = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < co {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = co + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < cp {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = cp + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cq = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < cq {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = cq + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bm
	goto j
T:
	bj = *(*int32)(unsafe.Add(a, uint32(l1)))
	cn = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < cn {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = cn + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bj
	gi = m.G1
	gj = Fn3958(m, l3, ck, b+128, b+112, l2, aQ, gi+9631)
	a = m.M
	if gj < 0 {
		goto g
	}
	if 2 < uint32(l2) {
		goto j
	}
	goto Z
U:
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < cm {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = cm + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bi
	goto T
aP:
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < cl {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = cl + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bh
	goto U
a1:
	gt = *(*int32)(unsafe.Add(a, uint32(N+8)))
	if gt == 0 {
		goto aR
	}
	gu = *(*int32)(unsafe.Add(a, uint32(N+12)))
	if gu == 0 {
		goto aS
	}
	ct = O + 4
	if ct != 3 {
		N = N + 16
		O = ct
		goto a0
	}
	goto j
p:
	if af == 0 {
		goto q
	}
	fW = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < fW {
		goto q
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = fX
	if fX != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
q:
	if ae == 0 {
		goto r
	}
	fY = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fY {
		goto r
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = fZ
	if fZ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
r:
	if ah == 0 {
		goto s
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < f0 {
		goto s
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = f1
	if f1 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
s:
	if ag == 0 {
		y = ad
		goto e
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < f2 {
		y = ad
		goto e
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = f3
	if f3 != 0 {
		y = ad
		goto e
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	y = ad
	goto e
t:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if a7 == 0 {
		goto u
	}
	fF = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < fF {
		goto u
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = fG
	if fG != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
u:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if a8 == 0 {
		goto v
	}
	fH = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < fH {
		goto v
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = fI
	if fI != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
v:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if a9 == 0 {
		goto w
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < fJ {
		goto w
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = fK
	if fK != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
w:
	if Z == 0 {
		goto x
	}
	fL = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fL {
		goto x
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fM
	if fM != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
x:
	if Y == 0 {
		goto y
	}
	fN = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fN {
		goto y
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fO
	if fO != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
y:
	if aa == 0 {
		goto z
	}
	fP = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fP {
		goto z
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fQ
	if fQ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
z:
	if ab == 0 {
		goto A
	}
	fR = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fR {
		goto A
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fS
	if fS != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
A:
	if ac == 0 {
		goto B
	}
	fT = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fT {
		goto B
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fU
	if fU != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
B:
	fV = m.G1
	Fn3792(m, fV+9585, cf, fV+969)
	a = m.M
	ad = 0
	ae = cd
	af = ce
	ag = cg
	ah = ch
	goto p
W:
	C = 0
	Y = C
	cd = C
	Z = fD
	ce = C
	cf = fE
	aa = C
	ab = C
	ac = C
	cg = C
	ch = C
	goto t
aV:
	t = 0
	cz = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if cz < t {
		Y = t
		cd = t
		Z = t
		ce = t
		cf = cy
		aa = t
		ab = t
		ac = t
		cg = t
		ch = t
		goto t
	}
	cA = cz
	goto aW
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = g
	cG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cG {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cG + 1
a8:
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bs
	gB = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = g
	A = m.Env.PyObject_VectorcallMethod(m, gC, b+128, int32(-2147483647), bs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = A
	cH = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cH {
		goto aa
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cI
	if cI != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	if A == 0 {
		fD = bs
		fE = 719
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	w = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	gD = *(*int32)(unsafe.Add(a, uint32(w)+92))
	bt = gD
a9:
	D = *(*int32)(unsafe.Add(a, uint32(bt)))
	if D == 0 {
		goto ba
	}
	gE = m.G5
	if D != gE {
		goto bb
	}
ba:
	cJ = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	if cJ != 0 {
		bt = cJ
		goto a9
	}
	bu = 0
	aS = bu
	E = bu
	F = bu
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = g
	cM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cM {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cM + 1
bd:
	cN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cN
	gG = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = g
	f = m.Env.PyObject_VectorcallMethod(m, gH, b+128, int32(-2147483647), cN)
	a = m.M
	cO = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cO {
		goto ab
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cP
	if cP != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	if f != 0 {
		goto be
	}
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ai
	k = ai
	az = 721
	l = ai
bf:
	dO = *(*int32)(unsafe.Add(a, uint32(w)+88))
	if dO != 0 {
		goto bg
	}
	h = 0
bh:
	g5 = m.G77
	G = *(*int32)(unsafe.Add(a, uint32(g5)))
	g6 = m.G76
	if h == G {
		goto C
	}
	q = *(*int32)(unsafe.Add(a, uint32(g6)))
	if h == q {
		goto C
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)+84))
	if -1 < g8 {
		goto ac
	}
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if g9&64 == 0 {
		goto ac
	}
	if G == 0 {
		goto bi
	}
	aA = 1
	if h == G {
		n = aA
		goto a
	}
	if h == q {
		n = aA
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, uint32(h)+172))
	if bC != 0 {
		goto bj
	}
	bD = h
bk:
	if bD == 0 {
		goto bl
	}
	dP = *(*int32)(unsafe.Add(a, uint32(bD)+128))
	if dP != G {
		bD = dP
		goto bk
	}
	n = aA
a:
	aW = n
D:
	dY = aW
bm:
	if dY == 0 {
		goto bn
	}
C:
	dZ = m.G1
	Fn3792(m, dZ+9585, az, dZ+969)
	a = m.M
	Fn3793(m, w, b+188, b+184, b+180)
	a = m.M
	d0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < d0 {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = d0 + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = A
	hf = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = d
	bM = 0
	aX = m.Env.PyObject_VectorcallMethod(m, hg, b+128, int32(-2147483646), bM)
	a = m.M
	d1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < d1 {
		goto ad
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = d2
	if d2 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ad:
	if aX != 0 {
		goto bp
	}
	d3 = 0
	b2 = d3
	b3 = k
	b4 = d3
	b5 = 724
	b6 = bM
	b7 = l
ae:
	b8 = 0
	aF = b2
	aG = b3
	aH = b4
	aI = b5
	aJ = b6
	aK = b8
	aL = b8
	aM = b8
	aN = b7
k:
	ft = *(*int32)(unsafe.Add(a, uint32(w)+92))
	a6 = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = aS
	if a6 == 0 {
		goto E
	}
	fu = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < fu {
		goto E
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = fv
	if fv != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
E:
	if E == 0 {
		goto F
	}
	fw = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fw {
		goto F
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fx
	if fx != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
F:
	if F == 0 {
		goto G
	}
	fy = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fy {
		goto G
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fz
	if fz != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
G:
	Y = aF
	cd = aG
	Z = aH
	ce = A
	cf = aI
	aa = aJ
	ab = aK
	ac = aL
	cg = aM
	ch = aN
	goto t
bb:
	cK = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cK {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = cK + 1
bq:
	bv = *(*int32)(unsafe.Add(a, uint32(D)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < cL {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = cL + 1
br:
	gF = m.Env.PyException_GetTraceback(m, D)
	a = m.M
	aS = D
	E = bv
	F = gF
	goto bc
af:
	fA = m.G5
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	if 1073741823 < fB {
		ad = fA
		ae = ca
		af = A
		ag = cb
		ah = cc
		goto p
	}
	fC = m.G5
	*(*int32)(unsafe.Add(a, uint32(fC))) = fB + 1
	ad = fC
	ae = ca
	af = A
	ag = cb
	ah = cc
	goto p
ag:
	b9 = 0
	aF = fq
	aG = k
	aH = fr
	aI = fs
	aJ = b9
	aK = b9
	aL = b9
	aM = H
	aN = l
	goto k
ah:
	fq = c
	fr = aB
	fs = 727
	goto ag
c:
	fp = 0
	b2 = fp
	b3 = U
	b4 = V
	b5 = W
	b6 = fp
	b7 = X
	goto ae
be:
	cQ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gI = m.G21
	if cQ == gI {
		goto bs
	}
	gJ = m.G20
	if cQ != gJ {
		goto bt
	}
	cR = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if cR != 2 {
		aj = cR
		goto ai
	}
	cS = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cT = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < cT {
		cU = cS
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = cT + 1
	gK = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cU = gK
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(cU)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < cV {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = cV + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aU
	bw = aT
	bx = aU
aj:
	c2 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < c2 {
		goto ak
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = c3
	if c3 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	e = bw
	p = bx
H:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = e
	de = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < de {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = de + 1
bw:
	gW = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = gW
	gX = m.G1
	gY = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = e
	an = m.Env.PyObject_VectorcallMethod(m, gY, b+128, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = an
	df = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < df {
		goto al
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dg
	if dg != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
al:
	if an == 0 {
		goto bx
	}
	dh = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dh {
		goto am
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = di
	if di != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
am:
	dj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = dj
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = c
	dk = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dk {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dk + 1
by:
	B = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = B
	dl = 733
	if B == 0 {
		U = e
		V = dj
		W = dl
		X = p
		goto c
	}
	dm = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dm {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = dm + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = e
	dn = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dn {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = dn + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = B
	gZ = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c
	ao = m.Env.PyObject_VectorcallMethod(m, g0, b+128, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ao
	do = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < do {
		goto an
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dp
	if dp != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	dq = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dq {
		goto ao
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dr
	if dr != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ao:
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bA
	if ao == bA {
		U = e
		V = bA
		W = dl
		X = p
		goto c
	}
	ds = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ds {
		goto ap
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dt
	if dt != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
ap:
	du = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = du
	Fn3770(m, E)
	a = m.M
	Fn3770(m, aS)
	a = m.M
	Fn3770(m, F)
	a = m.M
	ca = e
	cb = du
	cc = p
	goto af
aq:
	dF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = dF
	aV = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if aV == dF {
		goto I
	}
	dG = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < dG {
		goto I
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = dH
	if dH != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
I:
	dI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dI
	if ay == dI {
		goto J
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dJ {
		goto J
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dK
	if dK != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
J:
	dL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dL
	if ax == dL {
		goto K
	}
	dM = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dM {
		goto K
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dN
	if dN != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
K:
	k = dE
	az = dD
	l = dC
	goto bf
f:
	dC = at
	ax = au
	dD = av
	dE = aw
	ay = 0
	goto aq
ar:
	dB = 0
	at = dB
	au = dB
	av = 721
	aw = da
	goto f
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c7
	dz = m.G1
	if P != 0 {
		goto bC
	}
	dA = 24710
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dz + dA
	g1 = m.G25
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	g3 = m.Env.PyErr_Format(m, g2, dz+49421, b+32)
	a = m.M
	goto ar
bE:
	at = p
	au = 0
	av = dv
	aw = e
	goto f
L:
	bB = 0
	dx = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dx {
		at = aq
		au = bB
		av = ar
		aw = as
		goto f
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dy
	if dy != 0 {
		at = aq
		au = bB
		av = ar
		aw = as
		goto f
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	at = aq
	au = bB
	av = ar
	aw = as
	goto f
bF:
	c5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < c5 {
		goto as
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = c6
	if c6 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
as:
	by = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = by
	gS = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(gS)+112))
	P = m.T0[bz].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = P
	if P == by {
		c7 = by
		goto bG
	}
	am = m.T0[bz].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if am != 0 {
		goto bH
	}
	c7 = 1
bG:
	c8 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < c8 {
		goto at
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = c9
	if c9 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
at:
	da = 0
	gT = Fn3973(m)
	a = m.M
	if gT == da {
		goto bB
	}
	goto ar
au:
	c4 = 0
	ap = f
	aq = c4
	ar = 721
	as = c4
	goto L
bt:
	j = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if j != 0 {
		goto bF
	}
	goto au
bI:
	ak = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ak
	c0 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < c0 {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = c0 + 1
bJ:
	al = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = al
	c1 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < c1 {
		bw = ak
		bx = al
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = c1 + 1
	bw = ak
	bx = al
	goto aj
ai:
	if aj < 3 {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	gL = m.G1
	gM = m.G25
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	gO = m.Env.PyErr_Format(m, gN, gL+98363, b)
	a = m.M
	goto au
bs:
	cW = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if cW == 2 {
		goto bI
	}
	aj = cW
	goto ai
bK:
	cX = 0
	if aj < cX {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aj
	cY = m.G1
	if aj == 1 {
		goto bM
	}
	cZ = 24710
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cY + cZ
	gP = m.G25
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	gR = m.Env.PyErr_Format(m, gQ, cY+49421, b+16)
	a = m.M
bL:
	ap = f
	aq = 0
	ar = 721
	as = cX
	goto L
bM:
	cZ = 98896
	goto bN
bH:
	db = 0
	gU = m.T0[bz].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	gV = Fn3972(m, gU, 2)
	a = m.M
	if !(db <= gV) {
		dC = 0
		ax = j
		dD = 721
		dE = db
		ay = am
		goto aq
	}
	dc = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dc {
		e = P
		p = am
		goto H
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dd
	if dd != 0 {
		e = P
		p = am
		goto H
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	e = P
	p = am
	goto H
bx:
	dv = 722
	dw = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if dw == 0 {
		goto bE
	}
	ap = dw
	aq = p
	ar = dv
	as = e
	goto L
bC:
	dA = 98896
	goto bD
bg:
	g4 = *(*int32)(unsafe.Add(a, uint32(dO)+4))
	h = g4
	goto bh
bO:
	fm = 0
	a5 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fm
	Fn3987(m, a5, b+164, b+160, b+156)
	a = m.M
	Fn3793(m, a5, b+176, b+172, b+168)
	a = m.M
	fn = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fn {
		goto av
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fo
	if fo != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
av:
	h1 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	h2 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	h3 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	Fn3794(m, a5, h1, h2, h3)
	a = m.M
	h4 = *(*int32)(unsafe.Add(a, uint32(b)+176))
	h5 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	h6 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn3838(m, a5, h4, h5, h6)
	a = m.M
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = T
	U = k
	V = fm
	W = 731
	X = l
	goto c
aw:
	Fn3770(m, fj)
	a = m.M
	fl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = fl
	h0 = *(*int32)(unsafe.Add(a, uint32(b)+180))
	Fn3770(m, h0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = fl
	Fn3794(m, w, E, aS, F)
	a = m.M
	ca = k
	cb = fk
	cc = l
	goto af
bn:
	eQ = *(*int32)(unsafe.Add(a, uint32(w)+88))
	if eQ != 0 {
		goto bP
	}
	i = 0
bQ:
	hI = m.G64
	L = *(*int32)(unsafe.Add(a, uint32(hI)))
	hJ = m.G65
	if i == L {
		goto M
	}
	r = *(*int32)(unsafe.Add(a, uint32(hJ)))
	if i == r {
		goto M
	}
	hK = *(*int32)(unsafe.Add(a, uint32(i)+4))
	hL = *(*int32)(unsafe.Add(a, uint32(hK)+84))
	if -1 < hL {
		goto ax
	}
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if hM&64 == 0 {
		goto ax
	}
	if L == 0 {
		goto bR
	}
	aE = 1
	if i == L {
		o = aE
		goto b
	}
	if i == r {
		o = aE
		goto b
	}
	bS = *(*int32)(unsafe.Add(a, uint32(i)+172))
	if bS != 0 {
		goto bS
	}
	bT = i
bT:
	if bT == 0 {
		goto bU
	}
	eR = *(*int32)(unsafe.Add(a, uint32(bT)+128))
	if eR != L {
		bT = eR
		goto bT
	}
	o = aE
b:
	aZ = o
N:
	e0 = aZ
bV:
	if e0 == 0 {
		goto bW
	}
M:
	e1 = m.G1
	Fn3792(m, e1+9585, az, e1+969)
	a = m.M
	Fn3793(m, w, b+180, b+184, b+188)
	a = m.M
	e2 = m.Env.PyThreadState_Get(m)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(b)+188))
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+180))
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if a1 == 0 {
		goto ay
	}
	hS = *(*int32)(unsafe.Add(a, uint32(a1)+20))
	if hS == S {
		goto ay
	}
	hT = m.Env.PyException_SetTraceback(m, a1, S)
	a = m.M
ay:
	a2 = *(*int32)(unsafe.Add(a, uint32(e2)+88))
	*(*int32)(unsafe.Add(a, uint32(e2)+88)) = a1
	if a2 == 0 {
		goto O
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < e3 {
		goto O
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = e4
	if e4 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
O:
	if a0 == 0 {
		goto P
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < e5 {
		goto P
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = e6
	if e6 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
P:
	if S == 0 {
		goto Q
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < e7 {
		goto Q
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = e8
	if e8 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
Q:
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = a3
	U = k
	V = a3
	W = 729
	X = l
	goto c
ac:
	hd = m.Env.PyErr_GivenExceptionMatches(m, h, G)
	a = m.M
	if hd != 0 {
		goto C
	}
	he = m.Env.PyErr_GivenExceptionMatches(m, h, q)
	a = m.M
	dY = he
	goto bm
bi:
	dT = 1
	if h == q {
		n = dT
		goto a
	}
	bI = *(*int32)(unsafe.Add(a, uint32(h)+172))
	if bI == 0 {
		goto bX
	}
	dU = *(*int32)(unsafe.Add(a, uint32(bI)+8))
	if 1 <= dU {
		goto bY
	}
	aW = 0
	goto D
bl:
	ha = m.G14
	if G == ha {
		n = aA
		goto a
	}
	bH = h
bZ:
	if bH == 0 {
		goto b0
	}
	dS = *(*int32)(unsafe.Add(a, uint32(bH)+128))
	if dS != q {
		bH = dS
		goto bZ
	}
	n = aA
	goto a
bj:
	dQ = *(*int32)(unsafe.Add(a, uint32(bC)+8))
	if !(1 <= dQ) {
		aW = 0
		goto D
	}
	bE = bC + 16
	bF = dQ + -1
b1:
	dR = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = base.B2i32(dR == G) | base.B2i32(dR == q)
	if bG != 0 {
		n = bG
		goto a
	}
	if bF != 0 {
		bE = bE + 4
		bF = bF + -1
		goto b1
	}
	n = bG
	goto a
b0:
	hb = m.G14
	aW = base.B2i32(q == hb)
	goto D
bX:
	bL = h
b2:
	if bL == 0 {
		goto b3
	}
	dX = *(*int32)(unsafe.Add(a, uint32(bL)+128))
	if dX != q {
		bL = dX
		goto b2
	}
	n = dT
	goto a
bY:
	bJ = bI + 16
	bK = dU + -1
b4:
	dV = *(*int32)(unsafe.Add(a, uint32(bJ)))
	dW = base.B2i32(dV == q)
	if dV == q {
		n = dW
		goto a
	}
	if bK != 0 {
		bJ = bJ + 4
		bK = bK + -1
		goto b4
	}
	n = dW
	goto a
b3:
	hc = m.G14
	n = base.B2i32(q == hc)
	goto a
bp:
	d4 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < d4 {
		goto az
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = d5
	if d5 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
az:
	d6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < d6 {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = d6 + 1
b5:
	hh = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[24])))
	hi = *(*int32)(unsafe.Add(a, uint32(d)+4))
	d8 = *(*int32)(unsafe.Add(a, uint32(hi)+72))
	if d8 == 0 {
		goto b6
	}
	hj = m.T0[d8].(func(*base.Module, int32, int32) int32)(m, d, d7)
	a = m.M
	Q = hj
b7:
	d9 = 725
	if Q != 0 {
		goto b8
	}
	b2 = 0
	b3 = k
	b4 = d
	b5 = d9
	b6 = bM
	b7 = l
	goto ae
b6:
	hk = m.Env.PyObject_GetAttr(m, d, d7)
	a = m.M
	Q = hk
	goto b7
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = A
	hl = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = d
	H = m.Env.PyObject_VectorcallMethod(m, hm, b+128, int32(-2147483643), int32(0))
	a = m.M
	ea = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ea {
		goto aA
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eb
	if eb != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aA:
	ec = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ec {
		goto aB
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ed
	if ed != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aB:
	aB = 0
	if H == aB {
		U = k
		V = aB
		W = d9
		X = l
		goto c
	}
	ee = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ee {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ee + 1
b9:
	ef = m.G1
	hn = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[26])))
	bN = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[27])))
	ho = *(*int32)(unsafe.Add(a, uint32(bN)+12))
	aC = m.Env.X_PyDict_GetItem_KnownHash(m, hn, bN, ho)
	a = m.M
	if aC == 0 {
		goto ca
	}
	eg = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < eg {
		x = aC
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = eg + 1
	x = aC
aC:
	hs = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[28])))
	ht = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ek = *(*int32)(unsafe.Add(a, uint32(ht)+72))
	if ek == 0 {
		goto cb
	}
	hu = m.T0[ek].(func(*base.Module, int32, int32) int32)(m, x, ej)
	a = m.M
	u = hu
cc:
	bO = 727
	if u != 0 {
		goto cd
	}
	el = 0
	aF = c
	aG = k
	aH = aB
	aI = bO
	aJ = el
	aK = x
	aL = el
	aM = H
	aN = l
	goto k
ca:
	eh = m.Env.PyErr_Occurred(m)
	a = m.M
	if eh == 0 {
		goto ce
	}
	hp = m.G11
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	hr = m.Env.PyErr_GivenExceptionMatches(m, eh, hq)
	a = m.M
	if hr == 0 {
		goto ah
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ce:
	ei = Fn3813(m, bN)
	a = m.M
	if ei == 0 {
		goto ah
	}
	x = ei
	goto aC
cb:
	hv = m.Env.PyObject_GetAttr(m, x, ej)
	a = m.M
	u = hv
	goto cc
cd:
	em = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < em {
		goto aD
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = en
	if en != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aD:
	hw = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[29])))
	hx = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ep = *(*int32)(unsafe.Add(a, uint32(hx)+72))
	if ep == 0 {
		goto cf
	}
	hy = m.T0[ep].(func(*base.Module, int32, int32) int32)(m, d, eo)
	a = m.M
	I = hy
cg:
	if I != 0 {
		goto ch
	}
	eq = 0
	aF = c
	aG = k
	aH = aB
	aI = bO
	aJ = eq
	aK = eq
	aL = u
	aM = H
	aN = l
	goto k
cf:
	hz = m.Env.PyObject_GetAttr(m, d, eo)
	a = m.M
	I = hz
	goto cg
ch:
	hA = *(*int32)(unsafe.Add(a, uint32(u)+4))
	hB = m.G43
	if hA == hB {
		goto ci
	}
	ev = -2147483646
	J = 0
	R = u
	ew = b + 128 | 4
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = J
	hC = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[30])))
	if K == 0 {
		eG = J
		eH = I
		eI = R
		goto ck
	}
	ex = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ex {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ex + 1
cl:
	aD = m.Env.PyObject_Vectorcall(m, R, ew, ev, K)
	a = m.M
	if J == 0 {
		goto R
	}
	ey = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ey {
		goto R
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ez
	if ez != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
R:
	eA = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eA {
		goto aE
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eB
	if eB != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aE:
	eC = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eC {
		goto aF
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = eD
	if eD != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aF:
	eE = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < eE {
		goto aG
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = eF
	if eF != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aG:
	if aD != 0 {
		goto cm
	}
	bR = 0
	eG = bR
	eH = bR
	eI = bR
ck:
	aF = c
	aG = k
	aH = 0
	aI = bO
	aJ = eG
	aK = eH
	aL = eI
	aM = H
	aN = l
	goto k
ci:
	bP = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(u)+12))
	er = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < er {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = er + 1
cn:
	es = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < es {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = es + 1
co:
	et = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < et {
		goto aH
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eu
	if eu != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aH:
	ev = 3
	J = bQ
	R = bP
	ew = b + 128
	goto cj
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aD
	hD = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c
	aY = m.Env.PyObject_VectorcallMethod(m, hE, b+128, int32(-2147483646), int32(0))
	a = m.M
	eJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eJ {
		goto aI
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eK
	if eK != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aI:
	eL = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eL {
		goto aJ
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = eM
	if eM != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aJ:
	if aY == 0 {
		eN = 0
		fq = eN
		fr = eN
		fs = 726
		goto ag
	}
	eO = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < eO {
		goto aK
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = eP
	if eP != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
aK:
	hF = *(*int32)(unsafe.Add(a, uint32(b)+188))
	Fn3770(m, hF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	hG = *(*int32)(unsafe.Add(a, uint32(b)+184))
	fj = hG
	fk = H
	goto aw
bP:
	hH = *(*int32)(unsafe.Add(a, uint32(eQ)+4))
	i = hH
	goto bQ
bW:
	hU = m.G71
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	hW = Fn3791(m, w, hV)
	a = m.M
	if hW != 0 {
		goto cp
	}
	U = k
	V = 0
	W = az
	X = l
	goto c
ax:
	hQ = m.Env.PyErr_GivenExceptionMatches(m, i, L)
	a = m.M
	if hQ != 0 {
		goto M
	}
	hR = m.Env.PyErr_GivenExceptionMatches(m, i, r)
	a = m.M
	e0 = hR
	goto bV
bR:
	eV = 1
	if i == r {
		o = eV
		goto b
	}
	bY = *(*int32)(unsafe.Add(a, uint32(i)+172))
	if bY == 0 {
		goto cq
	}
	eW = *(*int32)(unsafe.Add(a, uint32(bY)+8))
	if 1 <= eW {
		goto cr
	}
	aZ = 0
	goto N
bU:
	hN = m.G14
	if L == hN {
		o = aE
		goto b
	}
	bX = i
cs:
	if bX == 0 {
		goto ct
	}
	eU = *(*int32)(unsafe.Add(a, uint32(bX)+128))
	if eU != r {
		bX = eU
		goto cs
	}
	o = aE
	goto b
bS:
	eS = *(*int32)(unsafe.Add(a, uint32(bS)+8))
	if !(1 <= eS) {
		aZ = 0
		goto N
	}
	bU = bS + 16
	bV = eS + -1
cu:
	eT = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = base.B2i32(eT == L) | base.B2i32(eT == r)
	if bW != 0 {
		o = bW
		goto b
	}
	if bV != 0 {
		bU = bU + 4
		bV = bV + -1
		goto cu
	}
	o = bW
	goto b
ct:
	hO = m.G14
	aZ = base.B2i32(r == hO)
	goto N
cq:
	b1 = i
cv:
	if b1 == 0 {
		goto cw
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(b1)+128))
	if eZ != r {
		b1 = eZ
		goto cv
	}
	o = eV
	goto b
cr:
	bZ = bY + 16
	b0 = eW + -1
cx:
	eX = *(*int32)(unsafe.Add(a, uint32(bZ)))
	eY = base.B2i32(eX == r)
	if eX == r {
		o = eY
		goto b
	}
	if b0 != 0 {
		bZ = bZ + 4
		b0 = b0 + -1
		goto cx
	}
	o = eY
	goto b
cw:
	hP = m.G14
	o = base.B2i32(r == hP)
	goto b
cp:
	e9 = m.G1
	Fn3792(m, e9+9585, az, e9+969)
	a = m.M
	Fn3793(m, w, b+188, b+184, b+180)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)+184))
	fa = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fa {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = fa + 1
cy:
	fb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fb {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fb + 1
cz:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = v
	hX = m.G1
	hY = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c
	a4 = m.Env.PyObject_VectorcallMethod(m, hY, b+128, int32(-2147483646), int32(0))
	a = m.M
	fc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fc {
		goto aL
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fd
	if fd != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aL:
	if a4 == 0 {
		goto bO
	}
	fe = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fe {
		goto aM
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = ff
	if ff != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
aM:
	fg = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fg {
		goto aN
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fh
	if fh != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aN:
	hZ = *(*int32)(unsafe.Add(a, uint32(b)+188))
	Fn3770(m, hZ)
	a = m.M
	fi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = fi
	fj = v
	fk = fi
	goto aw
}
func Fn4257(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	hl = *(*int64)(unsafe.Add(a, uint32(eR)+uint32(_consts[33])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = an + 71829
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = an + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = an + 98896
	e1 = m.G10
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	e3 = m.Env.PyErr_Format(m, e2, an+98279, b)
	a = m.M
e:
	eP = m.G1
	Fn4117(m, eP+71760, 453, eP+1880)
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
	Fn4117(m, eM+71760, ai, eM+1880)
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
	a5 = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[34])))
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
	eT = Fn4188(m, l3, l1+l2<<2, b+56, b+52, l2, aE, eS+71829)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ak + 71829
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ak + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ak + 98896
	eU = m.G10
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	eW = m.Env.PyErr_Format(m, eV, ak+98279, b+32)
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
	bd = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[35])))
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
	fe = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[36])))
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
	fj = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[37])))
	aK = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[38])))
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
	bx = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[39])))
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
	g6 = Fn4131(m, L, z)
	a = m.M
	aY = g6
P:
	if aY == 0 {
		r = q
		goto g
	}
v:
	aZ = m.G1
	Fn4117(m, aZ+71760, q, aZ+1880)
	a = m.M
	Fn4118(m, R, b+68, b+72, b+76)
	a = m.M
	eh = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[40])))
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
	hi = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[41])))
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
	bN = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[42])))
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
	bw = Fn4133(m, aK)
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
	fv = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fv
	U = Fn4128(m, T, bG, bF)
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
	fB = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[37])))
	aN = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[44])))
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
	bS = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[45])))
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
	bY = Fn4240(m, i, E)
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
	fK = m.G80
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fL
	fM = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[46])))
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
	aO = Fn4133(m, aN)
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
	b8 = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[42])))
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
	fS = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[37])))
	aP = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[44])))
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
	cd = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[47])))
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
	aQ = Fn4133(m, aP)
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
	ci = Fn4240(m, F, G)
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
	f1 = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[37])))
	aR = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[44])))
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
	cs = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[48])))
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
	cY = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[42])))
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
	gx = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[37])))
	aU = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[44])))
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
	c4 = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[48])))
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
	aS = Fn4133(m, aR)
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
	gb = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[49])))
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
	cD = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[50])))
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
	gs = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[51])))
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
	c3 = Fn4133(m, aU)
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
	c8 = Fn4240(m, H, I)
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
	gH = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[52])))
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
	dA = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[42])))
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
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[44])))
	y = Fn4121(m, gJ)
	a = m.M
	if y == 0 {
		d = 478
		goto a
	}
	gK = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[53])))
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
	gP = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[49])))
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
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[54])))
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
	gX = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[44])))
	v = Fn4121(m, gX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	if v == 0 {
		n = 481
		goto c
	}
	gY = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[53])))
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
	dH = Fn4240(m, J, K)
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
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[54])))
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
func Fn4668(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	fa = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fa
	h7 = *(*int64)(unsafe.Add(a, uint32(bj)+uint32(_consts[56])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = ag + 63968
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ag + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ag + 24710
	fd = m.G10
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	ff = m.Env.PyErr_Format(m, fe, ag+98279, b)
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
	Fn4538(m, e8+63939, 255, e8+1246)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aI + 63968
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aI + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aI + 24710
	h4 = m.G10
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	h6 = m.Env.PyErr_Format(m, h5, aI+98279, b+32)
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
	bu = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[57])))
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
	Fn4538(m, eY+63939, e, eY+1246)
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
	fh = Fn4639(m, l3, bk, b+80, aQ, b+64, l2, af, fg+63968, aQ)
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
	fc = Fn4639(m, l3, bk, b+80, aN, b+64, l2, af, fb+63968, aN)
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
	fs = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[58])))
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
	ft = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[59])))
	aV = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[60])))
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
	bI = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[61])))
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
	bH = Fn4580(m, aV)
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
	bM = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[62])))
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
	ak = Fn4564(m, ab, bS, bT, bU)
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
	b3 = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[63])))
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
	b8 = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[57])))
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
	ce = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[63])))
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
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[64])))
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
	gd = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[65])))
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
	cs = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[63])))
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
	gb = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[66])))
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
	gj = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[67])))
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
	cU = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[68])))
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
	gx = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[69])))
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
	gv = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[70])))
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
	db = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[71])))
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
	di = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[62])))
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
	df = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[71])))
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
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[64])))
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
	dv = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[72])))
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
	d6 = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[73])))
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
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[74])))
	g1 = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	g2 = m.G17
	if g1 == g2 {
		C = aq
		goto bZ
	}
	dx = Fn4650(m, aq, g0)
	a = m.M
	if dx == 0 {
		goto ag
	}
	C = dx
bZ:
	g3 = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[62])))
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
	hk = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = hk
	hl = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = hl
	hm = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[77])))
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
	Z = Fn4646(m, b+80, 5, hn+ho+63, dF<<(uint(dG)%32)>>(uint(dH)%32)+int32(uint32(dF)>>(uint(dI)%32))&dJ|(dE<<(uint(dG)%32)>>(uint(dH)%32)+int32(uint32(dE)>>(uint(dI)%32))&dJ))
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
	hh = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[74])))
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
	hq = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[78])))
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
	ht = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[67])))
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
	hw = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[79])))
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
	hz = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[80])))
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
	ec = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[81])))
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
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[82])))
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
	eo = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[81])))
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
	er = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[62])))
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
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[83])))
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
func Fn4950(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var F, bR, b, c, bS, bT, ar, X, bU, bV, bW, bX, Y, o, bY, as int32
	var Z, at, aa, au, bZ, v, w, x, b0, av, ab, b1, aw, b2, b3, e int32
	var ax, ay, b4, b5, y, az, ac, aA, aB, aC, aD, aE, aF, aG, b6, K int32
	var aH, aI, ad, ae, af, aJ, aK, ag, z, A, B, aL, aM, aN, aO, aP int32
	var aQ, aR, b7, b8, b9, ca, j, ah, ai, cb, aS, cc, aT, cd, L, p int32
	var q, aj, aU, ak, ce, aV, cf, cg, d, al, aW, aX, ch, ci, C, am int32
	var aY, aZ, a0, cj, ck, cl, cm, cn, co, cp, cq, cr, r, a1, a2, G int32
	var a3, a4, a5, H, cs, ct, cu, cv, a6, a7, a8, a9, cw, ba, f, bb int32
	var an, cx, cy, ao, bc, bd, be, cz, ap, N, bf, bg, D, k, bh, bi int32
	var cA, bj, aq, cB, bk, cC, cD, bl, bm, bn, bo, bp, E, O, P, cE int32
	var cF, Q, bq, br, bs, bt, bu, bv, I, s, t, u, bw, R, bx, by int32
	var bz, bA, bB, bC, S, T, g, h, i, U, bD, bE, l, n, J, V int32
	var bF, bG, W, bH, bI, bJ, bK, bL, bM, cG, bN, cH, bO int32
	var cI, cJ, bP, bQ int64
	var cK float64
	_ = cF
	F = 0
	bR = m.G0
	b = bR - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = F
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bS {
	case 0:
		goto J
	case 1:
		goto K
	default:
		bO = F
	}
L:
	m.G0 = b + 32
	return bO
y:
	cH = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bO = cH
	goto L
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn4723(m, l0)
	a = m.M
	goto y
c:
	V = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if V == 0 {
		goto h
	}
	bF = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bF {
		goto h
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bG
	if bG != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
h:
	W = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if W == 0 {
		goto i
	}
	bH = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bH {
		goto i
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bI
	if bI != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
i:
	if n == 0 {
		goto j
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bJ {
		goto j
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bK
	if bK != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
j:
	if l == 0 {
		goto k
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bL {
		goto k
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bM
	if bM != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
k:
	cG = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cG == 0 {
		goto b
	}
	bN = m.G1
	Fn4925(m)
	a = m.M
	Fn4709(m, bN+64259, J, bN+1425)
	a = m.M
	goto b
a:
	U = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if U == 0 {
		l = g
		n = h
		J = i
		goto c
	}
	bD = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bD {
		l = g
		n = h
		J = i
		goto c
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bE
	if bE != 0 {
		l = g
		n = h
		J = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	l = g
	n = h
	J = i
	goto c
e:
	g = 0
	h = S
	i = T
	goto a
f:
	bw = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	R = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = L
	if R == 0 {
		goto l
	}
	bx = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bx {
		goto l
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = by
	if by != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
l:
	if p == 0 {
		goto m
	}
	bz = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bz {
		goto m
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bA
	if bA != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
m:
	if q == 0 {
		g = s
		h = t
		i = u
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bB {
		g = s
		h = t
		i = u
		goto a
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bC
	if bC != 0 {
		g = s
		h = t
		i = u
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	g = s
	h = t
	i = u
	goto a
n:
	bh = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bh {
		goto z
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bi
	if bi != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	cA = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[84])))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cB = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(cB)+76))
	if bk == 0 {
		goto M
	}
	cC = m.T0[bk].(func(*base.Module, int32, int32, int32) int32)(m, aq, bj, k)
	a = m.M
	bl = cC
N:
	bm = 0
	if bm <= bl {
		goto O
	}
	s = k
	t = bm
	u = al
	goto f
d:
	if D == 0 {
		s = aW
		t = d
		u = al
		goto f
	}
	k = D
	goto n
A:
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ba == 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	bb = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bb {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bb + 1
Q:
	an = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = an
	cx = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	ao = m.Env.PyObject_VectorcallMethod(m, cy, b+8, int32(-2147483647), an)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ao
	bc = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bc {
		goto B
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bd
	if bd != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	if ao != 0 {
		ap = ao
		goto o
	}
	l = an
	n = 0
	J = 639
	goto c
R:
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aZ != 0 {
		goto S
	}
	a9 = a8
T:
	cw = m.Env.PyLong_FromLong(m, a9+1)
	a = m.M
	D = cw
	goto d
U:
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cs = m.G31
	if H == cs {
		goto C
	}
	ct = m.G30
	if H == ct {
		goto C
	}
	cu = m.G5
	if H != cu {
		goto V
	}
C:
	cv = m.G31
	ba = base.B2i32(H == cv)
	goto A
D:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r
	if r == 0 {
		S = ai
		T = ah
		goto e
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a1 {
		goto E
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a2
	if a2 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
E:
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = G
	Fn4743(m, r, G, G, G)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a3 {
		goto F
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a4
	if a4 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
F:
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a5
	g = a5
	h = G
	i = ah
	goto a
W:
	cr = m.Env.PyObject_GetAttr(m, j, aS)
	a = m.M
	r = cr
	goto D
g:
	aj = m.G1
	Fn4709(m, aj+64224, 632, aj+1425)
	a = m.M
	Fn4888(m, l1, b+24, b+16, b+20)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[84])))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ce = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(ce)+72))
	if aV == 0 {
		goto X
	}
	cf = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, ak, aU)
	a = m.M
	d = cf
Y:
	al = 634
	aW = 0
	if d != 0 {
		goto Z
	}
	s = aW
	t = 0
	u = al
	goto f
p:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ag
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aL
	if A == aL {
		goto q
	}
	aM = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aM {
		goto q
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aN
	if aN != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
q:
	if z == 0 {
		goto r
	}
	aO = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aO {
		goto r
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aP
	if aP != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
r:
	if B == 0 {
		goto s
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aQ {
		goto s
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aR
	if aR != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
s:
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	b8 = m.G5
	if b7 != b8 {
		goto U
	}
	b9 = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[86])))
	j = Fn4696(m, ca)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	ah = 638
	ai = 0
	if j == ai {
		S = ai
		T = ah
		goto e
	}
	cb = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[87])))
	cc = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(cc)+72))
	if aT == 0 {
		goto W
	}
	cd = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, j, aS)
	a = m.M
	r = cd
	goto D
K:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ae = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	af = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aJ
	if l2 == aJ {
		L = ad
		p = ae
		q = af
		goto g
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < aK {
		ag = l2
		z = ad
		A = ae
		B = af
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = aK + 1
	ag = l2
	z = ad
	A = ae
	B = af
	goto p
J:
	bT = m.G5
	if l2 == bT {
		goto aa
	}
	ar = 627
	X = 0
	if l2 == X {
		S = X
		T = ar
		goto e
	}
	bU = m.G1
	bV = m.G10
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	m.Env.PyErr_SetString(m, bW, bU+64609)
	a = m.M
	S = X
	T = ar
	goto e
aa:
	bX = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	Y = bX
ab:
	o = *(*int32)(unsafe.Add(a, uint32(Y)))
	if o == 0 {
		goto ac
	}
	bY = m.G5
	if o != bY {
		goto ad
	}
ac:
	as = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if as != 0 {
		Y = as
		goto ab
	}
	Z = 0
	v = Z
	w = Z
	x = Z
ae:
	b0 = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[88])))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+16))
	b1 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(b1)+72))
	if aw == 0 {
		goto af
	}
	b2 = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, ab, av)
	a = m.M
	e = b2
ag:
	if e == 0 {
		L = v
		p = w
		q = x
		goto g
	}
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ax {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ax + 1
ah:
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ay
	b4 = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	y = m.Env.PyObject_VectorcallMethod(m, b5, b+8, int32(-2147483647), ay)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = y
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	if az < 1073741824 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
t:
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aD
	if y == aD {
		L = v
		p = w
		q = x
		goto g
	}
	aE = Fn4924(m, l0, y, b+28)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aF {
		goto G
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aG
	if aG != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
G:
	if aE == 1 {
		goto aj
	}
	if aE != 0 {
		L = v
		p = w
		q = x
		goto g
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	ag = b6
	z = v
	A = w
	B = x
	goto p
ad:
	at = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < at {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = at + 1
ak:
	aa = *(*int32)(unsafe.Add(a, uint32(o)+4))
	au = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < au {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = au + 1
al:
	bZ = m.Env.PyException_GetTraceback(m, o)
	a = m.M
	v = o
	w = aa
	x = bZ
	goto ae
af:
	b3 = m.Env.PyObject_GetAttr(m, ab, av)
	a = m.M
	e = b3
	goto ag
ai:
	ac = az + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ac
	if ac == 0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	aB = ac
an:
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aC
	if aC != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto t
am:
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	aA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aA {
		goto t
	}
	aB = aA
	goto an
aj:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = w
	K = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if K == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aH = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aH {
		goto u
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = aI
	if aI != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto y
X:
	cg = m.Env.PyObject_GetAttr(m, ak, aU)
	a = m.M
	d = cg
	goto Y
Z:
	aX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ch = m.G36
	ci = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[90])))
	if aX != ch {
		goto ao
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if am&1 == 0 {
		goto ap
	}
	aY = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aY {
		k = C
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aY + 1
	k = C
	goto n
ao:
	co = m.G35
	if aX != co {
		goto aq
	}
	cK = *(*float64)(unsafe.Add(a, uint32(d)+8))
	cp = m.Env.PyFloat_FromDouble(m, base.F64_add(cK, float64(1)))
	a = m.M
	D = cp
	goto d
ap:
	aZ = am & 2
	a0 = int32(uint32(am) >> 3)
	if a0 == 1 {
		goto R
	}
	if a0 != 2 {
		goto ar
	}
	cI = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	cJ = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	bP = cI<<30 | cJ
	if aZ != 0 {
		goto as
	}
	bQ = bP
at:
	cj = m.Env.PyLong_FromLongLong(m, bQ+1)
	a = m.M
	D = cj
	goto d
ar:
	ck = m.G36
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+48))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = m.T0[cm].(func(*base.Module, int32, int32) int32)(m, d, C)
	a = m.M
	D = cn
	goto d
as:
	bQ = 0 - bP
	goto at
aq:
	cq = m.Env.PyNumber_InPlaceAdd(m, d, C)
	a = m.M
	D = cq
	goto d
V:
	a6 = 0
	a7 = m.Env.PyObject_IsTrue(m, H)
	a = m.M
	if a6 <= a7 {
		ba = a7
		goto A
	}
	g = 0
	h = a6
	i = 639
	goto a
S:
	a9 = 0 - a8
	goto T
o:
	N = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ap
	if N == 0 {
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bf {
		goto b
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bg
	if bg != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto b
P:
	be = *(*int32)(unsafe.Add(a, uint32(f)))
	if !(be <= 1073741823) {
		ap = f
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = be + 1
	cz = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ap = cz
	goto o
M:
	cD = m.Env.PyObject_SetAttr(m, aq, bj, k)
	a = m.M
	bl = cD
	goto N
O:
	bn = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bn {
		goto H
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bo
	if bo != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
H:
	bp = m.Env.PyThreadState_Get(m)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(b)+20))
	O = *(*int32)(unsafe.Add(a, uint32(b)+24))
	P = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if P == 0 {
		goto I
	}
	cE = *(*int32)(unsafe.Add(a, uint32(P)+20))
	if cE == E {
		goto I
	}
	cF = m.Env.PyException_SetTraceback(m, P, E)
	a = m.M
I:
	Q = *(*int32)(unsafe.Add(a, uint32(bp)+88))
	*(*int32)(unsafe.Add(a, uint32(bp)+88)) = P
	if Q == 0 {
		goto v
	}
	bq = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bq {
		goto v
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = br
	if br != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
v:
	if O == 0 {
		goto w
	}
	bs = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bs {
		goto w
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bt
	if bt != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
w:
	if E == 0 {
		goto x
	}
	bu = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bu {
		goto x
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bv
	if bv != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
x:
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = I
	s = I
	t = I
	u = 635
	goto f
}
func Fn6530(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	fA = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fA
	iG = *(*int64)(unsafe.Add(a, uint32(b3)+uint32(_consts[92])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = ad + 76758
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ad + 24710
	fL = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto aB
	}
	cl = ad + 5792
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
	fO = m.Env.PyErr_Format(m, fN, ad+98279, b)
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
	Fn6457(m, cv+76487, 118, cv+2252)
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
	Fn6457(m, fi+76487, aA, fi+2252)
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
	fC = Fn6503(m, l3, l1+l2<<2, b+56, bl, b+32|8, l2+-2, bg, fB+76758, bl)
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
	cl = ad + 6863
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
	Z = Fn6454(m, iE, b+60, -2147483647, a3)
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
	Fn6525(m, Z, e4)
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
	iC = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[93])))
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
	f2 = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[94])))
	bv = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[95])))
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
	de = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[96])))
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
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[97])))
	fS = *(*int32)(unsafe.Add(a, uint32(af)+4))
	fT = m.G17
	if fS == fT {
		*(*int32)(unsafe.Add(a, uint32(b)+72)) = af
		az = af
		goto X
	}
	bs = Fn6531(m, af, fR)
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
	gA = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[98])))
	if gA == 0 {
		goto aa
	}
	gB = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[99])))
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
	Fn6525(m, gG, R)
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
	f9 = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[94])))
	bx = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[95])))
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
	cS = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[100])))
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
	bw = Fn6459(m, bv)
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
	cR = Fn6459(m, bx)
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
	aj = Fn6454(m, ai, c2, c3, c4)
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
	gI = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[94])))
	bA = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[95])))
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
	dz = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[96])))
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
	hE = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[94])))
	bP = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[101])))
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
	Fn6436(m, hU)
	a = m.M
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = V
	hV = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn6436(m, hV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = V
	Fn6436(m, ap)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = V
	hW = m.G54
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	hY = Fn6511(m, an, hX)
	a = m.M
	if hY == V {
		aX = V
		aY = U
		goto D
	}
	ei = m.G1
	Fn6457(m, ei+76487, U, ei+2252)
	a = m.M
	Fn6512(m, an, b+72, b+68, b+76)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if J != 0 {
		goto bG
	}
	hZ = m.G1
	h0 = m.G6
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	m.Env.PyErr_SetString(m, h1, hZ+46286)
	a = m.M
	aX = V
	aY = 135
D:
	av = T
	aw = aX
	ax = aY
	ay = 0
n:
	Fn6515(m, an, H, G, I)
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
	bB = Fn6459(m, bA)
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
	hk = Fn6532(m, c, f)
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
	hq = Fn6534(m, c, f)
	a = m.M
	h = hq
	goto b
bW:
	hl = m.G38
	if dP != hl {
		goto d
	}
	hm = Fn6533(m, c, f)
	a = m.M
	h = hm
	goto b
bX:
	hr = m.G37
	if dQ != hr {
		goto d
	}
	hs = Fn6535(m, c, f)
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
	bR = Fn6459(m, bP)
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
		hL = Fn6536(m, v, e)
		a = m.M
		x = hL
		goto ap
	}
b2:
	hM = Fn6537(m, v, e)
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
	hO = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[98])))
	if hO == aT {
		goto b3
	}
	ea = 133
	hP = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[102])))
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
	Fn6525(m, hT, eh)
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
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	t = Fn6454(m, h3, b+60, -2147483646, bS)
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
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[104])))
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
	Fn6436(m, T)
	a = m.M
	es = 136
	h6 = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[101])))
	W = Fn6447(m, h7)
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
	ew = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[105])))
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
	eA = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[106])))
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
	eE = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[102])))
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
	Fn6436(m, iy)
	a = m.M
	bZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bZ
	iz = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn6436(m, iz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bZ
	iA = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn6436(m, iA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bZ
	Fn6515(m, an, H, G, I)
	a = m.M
	X = i
	goto ar
ci:
	is = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[107])))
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
	ir = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[95])))
	y = Fn6447(m, ir)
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
	aW = Fn6454(m, K, aV, aU, 0)
	a = m.M
	Fn6436(m, as)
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
func Fn7164(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h1 = *(*int64)(unsafe.Add(a, uint32(fz)+uint32(_consts[108])))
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
	fB = Fn7073(m, l3, l1+l2<<2, b+128, 0, b+124, bV, bg, fA+78436, bW)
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
	aI = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[109])))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[110])))
	if b7 < 1 {
		goto R
	}
	fC = *(*int32)(unsafe.Add(a, uint32(aI)+16))
	if fC != 12 {
		goto R
	}
	b8 = m.G1
	b9 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[110]))) = b9
	am = *(*int32)(unsafe.Add(a, uint32(b8+825892+b9<<2)+2572))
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
	fM = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[111])))
	bn = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[112])))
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
	cp = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[113])))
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
	bo = Fn6815(m, ao, cy, cz)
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
	fX = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[114])))
	fY = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[115])))
	fZ = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[111])))
	f0 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[116])))
	n = Fn6814(m, ap+727680, cH, fX, h, fY, fZ, f0)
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
	Fn6817(m, fa+78387, t, fa+2180)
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
	Fn6817(m, fx+78387, 630, fx+2180)
	a = m.M
	aG = bf
	goto g
Q:
	*(*int32)(unsafe.Add(a, uint32(b+112))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 1
	be = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = be + 78436
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = be + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = be + 98896
	hY = m.G10
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	h0 = m.Env.PyErr_Format(m, hZ, be+98279, b+96)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = aJ + 78436
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aJ + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aJ + 98896
	fE = m.G10
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	fG = m.Env.PyErr_Format(m, fF, aJ+98279, b)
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
	bi = Fn7165(m, l)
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
	co = Fn6820(m, bn)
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
	cI = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[117])))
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
	cR = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[117])))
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
	gD = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[118])))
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
	Fn6850(m, hc, aw, aw, aw)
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
	bH = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[119])))
	ek = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < ek {
		aZ = bH
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = ek + 1
	hi = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[119])))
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
	hw = m.Env.Py_EnterRecursiveCall(m, hv+15237)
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
	dy = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[120])))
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
	gP = m.G71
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
	gR = Fn7119(m, S, O)
	a = m.M
	bB = gR
am:
	if bB == 0 {
		E = N
		goto d
	}
J:
	dP = m.G1
	Fn6817(m, dP+78387, N, dP+2180)
	a = m.M
	Fn7085(m, aP, b+172, b+168, b+164)
	a = m.M
	if L != 0 {
		goto bE
	}
	dQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dQ + 3474
	gZ = m.G27
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g1 = m.Env.PyErr_Format(m, g0, dQ+11032, b+32)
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
	gj = Fn7144(m, p)
	a = m.M
	g = gj
	goto ac
a6:
	gi = Fn7143(m, p)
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
	gw = Fn7152(m)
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
	di = 24710
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dh + di
	gx = m.G25
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	gz = m.Env.PyErr_Format(m, gy, dh+49421, b+80)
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
	gr = m.Env.PyErr_Format(m, gq, gn+98363, b+48)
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
	c5 = 24710
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c4 + c5
	gs = m.G25
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	gu = m.Env.PyErr_Format(m, gt, c4+49421, b+64)
	a = m.M
	ac = K
	ad = bq
	goto c
bM:
	c5 = 98896
	goto bN
bG:
	dj = 0
	gA = m.T0[bu].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	gB = Fn7151(m, gA)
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
	di = 98896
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
	Fn6850(m, c, au, au, au)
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
	dR = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[120])))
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
	Fn6772(m, hK)
	a = m.M
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = a2
	hL = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn6772(m, hL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = a2
	Fn6772(m, ak)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = a2
	hM = m.G71
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	hO = Fn7118(m, ax, hN)
	a = m.M
	if hO == a2 {
		eU = ab
		goto b4
	}
	eQ = m.G1
	Fn6817(m, eQ+78387, ab, eQ+2180)
	a = m.M
	Fn7085(m, ax, b+164, b+168, b+172)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(b)+168))
	eR = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eR {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = eR + 1
b5:
	a3 = Fn7166(m, n, A, c)
	a = m.M
	if a3 != 0 {
		goto b6
	}
	a4 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 0
	Fn7122(m, a4, b+148, b+144, b+140)
	a = m.M
	Fn7085(m, a4, b+160, b+156, b+152)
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
	Fn7097(m, a4, hP, hQ, hR)
	a = m.M
	hS = *(*int32)(unsafe.Add(a, uint32(b)+160))
	hT = *(*int32)(unsafe.Add(a, uint32(b)+156))
	hU = *(*int32)(unsafe.Add(a, uint32(b)+152))
	Fn6845(m, a4, hS, hT, hU)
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
	Fn7097(m, ax, W, U, V)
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
	en = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[121])))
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
	m.Env.PyErr_SetString(m, hA, hy+46857)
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
	Fn6772(m, hV)
	a = m.M
	bQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bQ
	hW = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn6772(m, hW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bQ
	hX = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Fn6772(m, hX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bQ
	Fn7097(m, ax, W, U, V)
	a = m.M
	e = D
	c = A
	f = o
	d = aa
	P = 1
	goto f
}
func Fn8210(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cg, fF, d, fG, bv, bw, ch, bx, fH, fI, aa, a6, fJ, fK, fL, a7 int32
	var ci, by, cj, fM, bz, fN, aw, ck, a8, fO, fP, fQ, cl, cm, cn, fR int32
	var fS, fT, co, a9, f, ba, fU, cp, fV, bA, fW, ax, cq, cr, fX, fY int32
	var fZ, cs, J, bB, W, ct, f0, bC, f1, ay, cu, cv, f2, f3, f4, cw int32
	var bb, ab, cx, f5, n, cy, cz, cA, cB, cC, f6, f7, cD, cE, cF, cG int32
	var cH, bc, cI, f8, cJ, f9, bd, bD, be, bf, cK, bg, e, az, bE, cL int32
	var bh, bi, c, bj, ac, G, ga, gb, cM, gc, bF, cN, bG, cO, bH, cP int32
	var bI, cQ, cR, gd, ge, gf, cS, cT, cU, gg, bJ, gh, aA, cV, cW, gi int32
	var gj, gk, cX, H, cY, cZ, c0, gl, gm, gn, gp, gq, gr, gs, aB, gt int32
	var gu, bK, bL, c1, c2, c3, c4, c5, am, aC, c6, an, c7, c8, c9, da int32
	var db, dc, dd, de, gv, df, gw, dg, gx, gy, bM, dh, di, aD, b, dj int32
	var dk, gz, dl, gA, dm, gB, gC, g, aE, gD, aF, gE, gF, bN, gG, gH int32
	var gI, dn, K, gJ, gK, gL, gM, gN, bO, do, dp, dq, gO, aG, dr, ds int32
	var gP, dt, gQ, du, gR, gS, h, gT, aH, gU, gV, bP, gW, gX, gY, dv int32
	var L, gZ, g0, g1, g2, g3, bQ, dw, dx, dy, g4, aI, dz, dA, g5, g6 int32
	var g7, g8, dB, dC, dD, X, g9, dE, ha, dF, hb, hc, i, dG, dH, hd int32
	var aJ, he, hf, bR, hg, hh, hi, dI, N, hj, hk, hl, hm, hn, bS, dJ int32
	var dK, ho, aK, dL, dM, dN, hp, bT, hq, aL, dO, dP, hr, hs, ht, dQ int32
	var v, dR, dS, dT, dU, dV, hu, hv, aM, hw, hx, bU, bV, dW, dX, dY int32
	var dZ, aN, d0, ao, d1, ap, d2, d3, d4, d5, d6, d7, hy, d8, d9, ea int32
	var hz, bW, hA, aO, eb, ec, hB, hC, hD, ed, ad, aP, ee, ef, hE, eg int32
	var hF, eh, hG, hH, j, hI, aQ, hJ, hK, bX, hL, hM, hN, ei, O, hO int32
	var hP, hQ, hR, hS, bY, ej, ek, hT, aR, el, em, hU, hV, hW, hX, en int32
	var eo, ep, aS, Y, hY, eq, hZ, er, h0, h1, k, es, et, h2, aT, h3 int32
	var h4, bZ, h5, h6, h7, eu, P, h8, h9, ia, ib, ic, b0, ev, ew, id int32
	var aU, ex, ey, ez, ie, b1, ig, aV, eA, eB, ih, ii, ij, eC, o, eD int32
	var eE, b2, eF, eG, bk, ik, il, aW, im, in, b3, b4, eH, eI, eJ, eK int32
	var aX, eL, aq, eM, w, eN, eO, eP, eQ, eR, eS, io, ip, eT, bl, eU int32
	var iq, eV, ir, is, it, eW, bm, eX, eY, eZ, e0, iu, iv, e1, bn, e2 int32
	var e3, iw, e4, ix, iy, iz, b5, bo, e5, e6, e7, iA, b6, iB, bp, e8 int32
	var e9, aY, fa, fb, fc, fd, fe, ff, b7, b8, b9, ca, iC, iD, iE, iF int32
	var iG, fg, fh, fi, fj, cb, cc, cd, ce, fk, Q, I, R, S, T, U int32
	var fl, fm, p, q, r, s, t, fn, fo, ar, as, at, au, x, y, z int32
	var A, B, C, u, D, E, F, l, fp, fq, fr, fs, bq, br, bs, bt int32
	var ft, fu, ae, af, ag, av, ah, fv, cf, aZ, a0, a1, a2, a3, fw, fx int32
	var ai, aj, ak, al, fy, fz, fA, fB, V, Z, bu, fC, fD, fE, a4, a5 int32
	var iH int64
	_, _, _, _ = fL, fQ, gq, iG
	cg = 0
	fF = m.G0
	d = fF - 96
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = cg
	fG = m.G1
	iH = *(*int64)(unsafe.Add(a, uint32(fG)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(d)+88)) = iH
	if l3 == cg {
		goto M
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bv < 0 {
		goto f
	}
	if bv == 0 {
		goto M
	}
	switch l2 {
	case 0:
		goto N
	case 1:
		goto aY
	default:
	}
aZ:
	*(*int32)(unsafe.Add(a, uint32(d+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 1
	a8 = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = a8 + 9433
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = a8 + 2478
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = a8 + 98896
	fO = m.G10
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	fQ = m.Env.PyErr_Format(m, fP, a8+98279, d+32)
	a = m.M
f:
	fE = m.G1
	Fn7966(m, fE+9254, 639, fE+1698)
	a = m.M
	a4 = d
	a5 = 0
k:
	m.G0 = a4 + 96
	return a5
i:
	bu = *(*int32)(unsafe.Add(a, uint32(V)+84))
	if bu == 0 {
		a4 = V
		a5 = Z
		goto k
	}
	fC = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < fC {
		a4 = V
		a5 = Z
		goto k
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = fD
	if fD != 0 {
		a4 = V
		a5 = Z
		goto k
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
	a4 = V
	a5 = Z
	goto k
l:
	if al == 0 {
		goto z
	}
	fy = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fy {
		goto z
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = fz
	if fz != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
z:
	if ai == 0 {
		V = aj
		Z = ak
		goto i
	}
	fA = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < fA {
		V = aj
		Z = ak
		goto i
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = fB
	if fB != 0 {
		V = aj
		Z = ak
		goto i
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	V = aj
	Z = ak
	goto i
A:
	fw = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < fw {
		ai = aZ
		aj = a0
		ak = a1
		al = a3
		goto l
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = fx
	if fx != 0 {
		ai = aZ
		aj = a0
		ak = a1
		al = a3
		goto l
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
	ai = aZ
	aj = a0
	ak = a1
	al = a3
	goto l
g:
	fv = m.G1
	Fn7966(m, fv+9254, av, fv+1698)
	a = m.M
	cf = 0
	if ag == cf {
		ai = ae
		aj = af
		ak = cf
		al = ah
		goto l
	}
	aZ = ae
	a0 = af
	a1 = cf
	a2 = ag
	a3 = ah
	goto A
O:
	ft = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < ft {
		ae = bq
		af = d
		ag = f
		av = bs
		ah = bt
		goto g
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = fu
	if fu != 0 {
		ae = bq
		af = d
		ag = f
		av = bs
		ah = bt
		goto g
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
	ae = bq
	af = d
	ag = f
	av = bs
	ah = bt
	goto g
b:
	fp = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fp {
		goto P
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fq
	if fq != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
P:
	if l == 0 {
		goto B
	}
	fr = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fr {
		goto B
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fs
	if fs != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
B:
	if D == 0 {
		ae = C
		af = d
		ag = f
		av = E
		ah = F
		goto g
	}
	bq = C
	br = D
	bs = E
	bt = F
	goto O
a:
	C = x
	u = y
	D = 0
	E = z
	F = A
	l = B
	goto b
j:
	if as != 0 {
		goto a0
	}
	ae = ar
	af = d
	ag = f
	av = au
	ah = at
	goto g
c:
	fn = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fn {
		ar = p
		as = q
		at = s
		au = t
		goto j
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fo
	if fo != 0 {
		ar = p
		as = q
		at = s
		au = t
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	ar = p
	as = q
	at = s
	au = t
	goto j
d:
	fl = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fl {
		goto Q
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fm
	if fm != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
Q:
	if S == 0 {
		ar = Q
		as = R
		at = T
		au = U
		goto j
	}
	p = Q
	q = R
	r = S
	s = T
	t = U
	goto c
C:
	fk = m.G1
	Fn7966(m, fk+9254, cc, fk+1698)
	a = m.M
	aZ = cb
	a0 = d
	a1 = 0
	a2 = cd
	a3 = ce
	goto A
R:
	fj = 0
	cb = fj
	cc = 643
	cd = f
	ce = fj
	goto C
S:
	fi = 0
	p = fi
	q = fi
	r = W
	s = J
	t = 645
	goto c
T:
	Q = b
	I = fg
	R = e
	S = 0
	T = c
	U = fh
	goto d
U:
	x = b
	y = e
	z = 650
	A = c
	B = 0
	goto a
D:
	iC = *(*int32)(unsafe.Add(a, uint32(ca)+12))
	*(*int32)(unsafe.Add(a, uint32(d))) = iC
	iD = m.G1
	iE = m.G10
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	iG = m.Env.PyErr_Format(m, iF, iD+67404, d)
	a = m.M
	C = b
	u = e
	D = b7
	E = b8
	F = c
	l = b9
	goto b
V:
	b7 = dR
	b8 = 650
	b9 = v
	ca = dS
	goto D
W:
	x = b
	y = e
	z = ff
	A = c
	B = 0
	goto a
X:
	x = b
	y = e
	z = 651
	A = c
	B = aE
	goto a
Y:
	x = b
	y = e
	z = 652
	A = c
	B = fe
	goto a
Z:
	C = b
	u = e
	D = aS
	E = 654
	F = c
	l = 0
	goto b
aa:
	x = b
	y = e
	z = 656
	A = c
	B = fd
	goto a
ab:
	fc = m.G1
	Fn7966(m, fc+9254, 642, fc+1698)
	a = m.M
	V = d
	Z = 0
	goto i
E:
	f = m.Env.PyList_New(m, int32(1))
	a = m.M
	if f != 0 {
		goto a1
	}
	ba = 0
	Q = ba
	I = a9
	R = ba
	S = ba
	T = ba
	U = 642
	goto d
a2:
	cn = m.Env.PyErr_Occurred(m)
	a = m.M
	if cn == 0 {
		goto a3
	}
	fR = m.G11
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	fT = m.Env.PyErr_GivenExceptionMatches(m, cn, fS)
	a = m.M
	if fT == 0 {
		goto ab
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a3:
	co = Fn7969(m, bz)
	a = m.M
	if co == 0 {
		goto ab
	}
	a9 = co
	goto E
a4:
	if aa == 0 {
		goto f
	}
	cl = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cl {
		goto f
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cm
	if cm != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	goto f
F:
	cj = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[123])))
	bz = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[124])))
	fN = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	aw = m.Env.X_PyDict_GetItem_KnownHash(m, fM, bz, fN)
	a = m.M
	if aw == 0 {
		goto a2
	}
	ck = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ck {
		a9 = aw
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = ck + 1
	a9 = aw
	goto E
M:
	if l2 != 1 {
		goto aZ
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	ci = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < ci {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = ci + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = a7
	by = a7
	goto F
N:
	bx = 0
	fH = m.G1
	fI = Fn8112(m, l3, l1+l2<<2, d+88, bx, d+84, l2, bv, fH+9433, bx)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(d)+84))
	if fI < bx {
		goto a4
	}
	if l2 != 0 {
		by = aa
		goto F
	}
	if aa != 0 {
		by = aa
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(d+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = 1
	a6 = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = a6 + 9433
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = a6 + 2478
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = a6 + 98896
	fJ = m.G10
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fL = m.Env.PyErr_Format(m, fK, a6+98279, d+64)
	a = m.M
	goto f
aY:
	bw = *(*int32)(unsafe.Add(a, uint32(l1)))
	ch = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < ch {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = ch + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = bw
	goto N
a1:
	fU = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(fU))) = a9
	cp = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[123])))
	bA = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[124])))
	fW = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	ax = m.Env.X_PyDict_GetItem_KnownHash(m, fV, bA, fW)
	a = m.M
	if ax == 0 {
		goto a7
	}
	cq = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < cq {
		J = ax
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = cq + 1
	J = ax
ac:
	bB = 0
	W = Fn8133(m, by, bB, bB)
	a = m.M
	if W != 0 {
		goto a8
	}
	cb = bB
	cc = 645
	cd = f
	ce = J
	goto C
a7:
	cr = m.Env.PyErr_Occurred(m)
	a = m.M
	if cr == 0 {
		goto a9
	}
	fX = m.G11
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	fZ = m.Env.PyErr_GivenExceptionMatches(m, cr, fY)
	a = m.M
	if fZ == 0 {
		goto R
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a9:
	cs = Fn7969(m, bA)
	a = m.M
	if cs == 0 {
		goto R
	}
	J = cs
	goto ac
a8:
	ct = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[123])))
	bC = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[124])))
	f1 = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	ay = m.Env.X_PyDict_GetItem_KnownHash(m, f0, bC, f1)
	a = m.M
	if ay == 0 {
		goto ba
	}
	cu = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < cu {
		bb = ay
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = cu + 1
	bb = ay
ad:
	ab = m.Env.PyList_New(m, int32(1))
	a = m.M
	if ab != 0 {
		goto bb
	}
	cx = 0
	Q = cx
	I = bb
	R = cx
	S = W
	T = J
	U = 645
	goto d
ba:
	cv = m.Env.PyErr_Occurred(m)
	a = m.M
	if cv == 0 {
		goto bc
	}
	f2 = m.G11
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	f4 = m.Env.PyErr_GivenExceptionMatches(m, cv, f3)
	a = m.M
	if f4 == 0 {
		goto S
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bc:
	cw = Fn7969(m, bC)
	a = m.M
	if cw == 0 {
		goto S
	}
	bb = cw
	goto ad
bb:
	f5 = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	*(*int32)(unsafe.Add(a, uint32(f5))) = bb
	n = m.Env.PyNumber_Add(m, W, ab)
	a = m.M
	if n == 0 {
		p = 0
		q = ab
		r = W
		s = J
		t = 645
		goto c
	}
	cy = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cy {
		goto ae
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cz
	if cz != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ae:
	cA = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cA {
		goto af
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cB
	if cB != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
af:
	cC = *(*int32)(unsafe.Add(a, uint32(n)+4))
	f6 = m.G20
	if cC == f6 {
		goto bd
	}
	f7 = m.G21
	if cC != f7 {
		goto be
	}
bd:
	cD = *(*int32)(unsafe.Add(a, uint32(n)))
	if cD <= 1073741823 {
		goto bf
	}
	bg = 0
	e = n
	az = 0
G:
	bE = d + 92
	cL = 0
	bh = bg
	bi = cL
	c = J
	bj = cL
H:
	ac = bh
	G = bi
bg:
	if az != 0 {
		goto bh
	}
	ga = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gb = m.G20
	cM = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ga != gb {
		goto bi
	}
	if cM <= ac {
		goto m
	}
	gc = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bF = *(*int32)(unsafe.Add(a, uint32(gc+ac<<2)))
	cN = *(*int32)(unsafe.Add(a, uint32(bF)))
	if cN < 1073741824 {
		bH = bF
		cP = cN
		goto ag
	}
	bI = bF
ah:
	aD = ac + 1
	b = bI
bj:
	if G == 0 {
		goto I
	}
	dj = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dj {
		goto I
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dk
	if dk != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
I:
	gz = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[125])))
	gA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dm = *(*int32)(unsafe.Add(a, uint32(gA)+72))
	if dm == 0 {
		goto bk
	}
	gB = m.T0[dm].(func(*base.Module, int32, int32) int32)(m, b, dl)
	a = m.M
	g = gB
bl:
	aE = 0
	if g != 0 {
		goto bm
	}
	x = b
	y = e
	z = 646
	A = c
	B = aE
	goto a
ai:
	if 1073741823 < bD {
		bg = bd
		e = be
		az = bf
		goto G
	}
	cK = bD + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cK
	if cK != 0 {
		bg = bd
		e = be
		az = bf
		goto G
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	bg = bd
	e = be
	az = bf
	goto G
be:
	cG = 0
	cH = 645
	bc = m.Env.PyObject_GetIter(m, n)
	a = m.M
	if bc != 0 {
		goto bn
	}
	cI = 0
	Q = cI
	I = n
	R = cI
	S = cG
	T = J
	U = cH
	goto d
bf:
	cE = cD + 1
	*(*int32)(unsafe.Add(a, uint32(n))) = cE
	cF = 0
	bd = cF
	bD = cE
	be = n
	bf = cF
	goto ai
bn:
	f8 = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(f8)+112))
	if cJ == 0 {
		Q = 0
		I = n
		R = bc
		S = cG
		T = J
		U = cH
		goto d
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(n)))
	bd = -1
	bD = f9
	be = bc
	bf = cJ
	goto ai
bo:
	if bj == 0 {
		goto e
	}
	gP = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[125])))
	gQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	du = *(*int32)(unsafe.Add(a, uint32(gQ)+72))
	if du == 0 {
		goto bp
	}
	gR = m.T0[du].(func(*base.Module, int32, int32) int32)(m, b, dt)
	a = m.M
	h = gR
bq:
	if h != 0 {
		goto br
	}
	x = b
	y = e
	z = 648
	A = c
	B = aE
	goto a
m:
	cS = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cS {
		goto aj
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cT
	if cT != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aj:
	cU = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[123])))
	bJ = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[126])))
	gh = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	aA = m.Env.X_PyDict_GetItem_KnownHash(m, gg, bJ, gh)
	a = m.M
	if aA == 0 {
		goto bs
	}
	cV = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cV {
		H = aA
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = cV + 1
	H = aA
ak:
	cY = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+56))
	if cZ == 0 {
		goto bt
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+4))
	if c0 != 0 {
		goto bu
	}
bt:
	gl = *(*int32)(unsafe.Add(a, uint32(cY)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = gl
	gm = m.G1
	gn = m.G10
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	gq = m.Env.PyErr_Format(m, gp, gm+67404, d+16)
	a = m.M
bv:
	bq = G
	br = H
	bs = 659
	bt = c
	goto O
bh:
	cQ = m.T0[az].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if cQ != 0 {
		aD = ac
		b = cQ
		goto bj
	}
	cR = m.Env.PyErr_Occurred(m)
	a = m.M
	if cR == 0 {
		goto m
	}
	gd = m.G22
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	gf = Fn7990(m, cR, ge)
	a = m.M
	if gf != 0 {
		goto bw
	}
	x = G
	y = e
	z = 645
	A = c
	B = 0
	goto a
ag:
	*(*int32)(unsafe.Add(a, uint32(bH))) = cP + 1
	bI = bH
	goto ah
bi:
	if cM <= ac {
		goto m
	}
	bG = *(*int32)(unsafe.Add(a, uint32(e+16+ac<<2)))
	cO = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < cO {
		bI = bG
		goto ah
	}
	bH = bG
	cP = cO
	goto ag
bw:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto m
al:
	ae = G
	af = d
	ag = f
	av = 659
	ah = c
	goto g
bs:
	cW = m.Env.PyErr_Occurred(m)
	a = m.M
	if cW == 0 {
		goto bx
	}
	gi = m.G11
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	gk = m.Env.PyErr_GivenExceptionMatches(m, cW, gj)
	a = m.M
	if gk == 0 {
		goto al
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bx:
	cX = Fn7969(m, bJ)
	a = m.M
	if cX == 0 {
		goto al
	}
	H = cX
	goto ak
by:
	gt = *(*int32)(unsafe.Add(a, uint32(H)+4))
	gu = m.G43
	if gt == gu {
		goto bz
	}
	c5 = -2147483647
	am = 0
	aC = H
	c6 = bE
bA:
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = aB
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = am
	an = Fn7958(m, aC, c6, c5)
	a = m.M
	if am == 0 {
		goto J
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < c7 {
		goto J
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = c8
	if c8 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
J:
	c9 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < c9 {
		goto am
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = da
	if da != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
am:
	db = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < db {
		goto an
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dc
	if dc != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
an:
	if an != 0 {
		goto bB
	}
	dh = 659
	di = f
bC:
	cb = G
	cc = dh
	cd = di
	ce = c
	goto C
bu:
	gr = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[127])))
	aB = m.T0[c0].(func(*base.Module, int32, int32) int32)(m, f, gs)
	a = m.M
	if aB != 0 {
		goto by
	}
	goto bv
bz:
	bK = *(*int32)(unsafe.Add(a, uint32(H)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(H)+12))
	c1 = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < c1 {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = c1 + 1
bD:
	c2 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < c2 {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = c2 + 1
bE:
	c3 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < c3 {
		goto ao
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = c4
	if c4 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ao:
	c5 = 2
	am = bL
	aC = bK
	c6 = d + 88
	goto bA
bB:
	dd = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dd {
		goto ap
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = de
	if de != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ap:
	gv = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[128])))
	gw = *(*int32)(unsafe.Add(a, uint32(an)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(gw)+72))
	if dg == 0 {
		goto bF
	}
	gx = m.T0[dg].(func(*base.Module, int32, int32) int32)(m, an, df)
	a = m.M
	bM = gx
bG:
	if bM == 0 {
		goto bH
	}
	aZ = G
	a0 = d
	a1 = bM
	a2 = an
	a3 = c
	goto A
bF:
	gy = m.Env.PyObject_GetAttr(m, an, df)
	a = m.M
	bM = gy
	goto bG
bH:
	dh = 660
	di = an
	goto bC
bk:
	gC = m.Env.PyObject_GetAttr(m, b, dl)
	a = m.M
	g = gC
	goto bl
bm:
	gD = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[129])))
	gE = m.G5
	if aF != gE {
		goto bI
	}
	gF = m.G5
	if g != gF {
		goto n
	}
	aG = 1
o:
	dr = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dr {
		goto aq
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ds
	if ds != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aq:
	if aG != 0 {
		ac = aD
		G = b
		goto bg
	}
	goto bo
bJ:
	gO = m.Env.PyUnicode_Equal(m, g, aF)
	a = m.M
	aG = base.B2i32(gO != 0)
	goto o
n:
	dn = 646
	K = m.Env.PyObject_RichCompare(m, g, aF, int32(2))
	a = m.M
	if K == 0 {
		fg = g
		fh = dn
		goto T
	}
	gJ = m.G31
	if K == gJ {
		goto ar
	}
	gK = m.G30
	if K == gK {
		goto ar
	}
	gL = m.G5
	if K != gL {
		goto bK
	}
ar:
	gM = m.G31
	bO = base.B2i32(K == gM)
bL:
	do = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < do {
		goto as
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dp
	if dp != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
as:
	dq = 0
	if dq <= bO {
		aG = bO
		goto o
	}
	Q = b
	I = g
	R = e
	S = dq
	T = c
	U = dn
	goto d
bI:
	bN = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gG = m.G35
	if bN == gG {
		goto n
	}
	gH = m.G36
	if bN != gH {
		goto bM
	}
	if g != aF {
		goto n
	}
	aG = 1
	goto o
bM:
	gI = m.G17
	if bN != gI {
		goto n
	}
	if g != aF {
		goto bJ
	}
	aG = 1
	goto o
bK:
	gN = m.Env.PyObject_IsTrue(m, K)
	a = m.M
	bO = gN
	goto bL
e:
	ea = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[123])))
	bW = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[126])))
	hA = *(*int32)(unsafe.Add(a, uint32(bW)+12))
	aO = m.Env.X_PyDict_GetItem_KnownHash(m, hz, bW, hA)
	a = m.M
	if aO == 0 {
		goto bN
	}
	eb = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < eb {
		ad = aO
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = eb + 1
	ad = aO
at:
	aP = m.Env.PyObject_IsInstance(m, b, ad)
	a = m.M
	if aP != -1 {
		goto bO
	}
	p = b
	q = e
	r = ad
	s = c
	t = 651
	goto c
bp:
	gS = m.Env.PyObject_GetAttr(m, b, dt)
	a = m.M
	h = gS
	goto bq
br:
	gT = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[130])))
	gU = m.G5
	if aH != gU {
		goto bP
	}
	gV = m.G5
	if h != gV {
		goto p
	}
	aI = 1
q:
	dz = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dz {
		goto au
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dA
	if dA != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
au:
	if aI == 0 {
		goto e
	}
	g5 = m.G31
	if c == g5 {
		goto av
	}
	g6 = m.G30
	if c == g6 {
		goto av
	}
	g7 = m.G5
	if c != g7 {
		goto bQ
	}
av:
	g8 = m.G31
	dD = base.B2i32(c == g8)
bR:
	if dD == 0 {
		goto e
	}
	X = Fn8133(m, c, -1, 1)
	a = m.M
	if X != 0 {
		goto bS
	}
	x = b
	y = e
	z = 649
	A = c
	B = aE
	goto a
bT:
	g4 = m.Env.PyUnicode_Equal(m, h, aH)
	a = m.M
	aI = base.B2i32(g4 != 0)
	goto q
p:
	dv = 648
	L = m.Env.PyObject_RichCompare(m, h, aH, int32(2))
	a = m.M
	if L == 0 {
		fg = h
		fh = dv
		goto T
	}
	gZ = m.G31
	if L == gZ {
		goto aw
	}
	g0 = m.G30
	if L == g0 {
		goto aw
	}
	g1 = m.G5
	if L != g1 {
		goto bU
	}
aw:
	g2 = m.G31
	bQ = base.B2i32(L == g2)
bV:
	dw = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dw {
		goto ax
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dx
	if dx != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ax:
	dy = 0
	if dy <= bQ {
		aI = bQ
		goto q
	}
	Q = b
	I = h
	R = e
	S = dy
	T = c
	U = dv
	goto d
bP:
	bP = *(*int32)(unsafe.Add(a, uint32(h)+4))
	gW = m.G35
	if bP == gW {
		goto p
	}
	gX = m.G36
	if bP != gX {
		goto bW
	}
	if h != aH {
		goto p
	}
	aI = 1
	goto q
bW:
	gY = m.G17
	if bP != gY {
		goto p
	}
	if h != aH {
		goto bT
	}
	aI = 1
	goto q
bU:
	g3 = m.Env.PyObject_IsTrue(m, L)
	a = m.M
	bQ = g3
	goto bV
bQ:
	dB = 0
	dC = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if dB <= dC {
		dD = dC
		goto bR
	}
	C = b
	u = e
	D = dB
	E = 648
	F = c
	l = 0
	goto b
bS:
	g9 = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[125])))
	ha = *(*int32)(unsafe.Add(a, uint32(X)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(ha)+72))
	if dF == 0 {
		goto bX
	}
	hb = m.T0[dF].(func(*base.Module, int32, int32) int32)(m, X, dE)
	a = m.M
	i = hb
bY:
	if i != 0 {
		goto bZ
	}
	Q = b
	I = X
	R = e
	S = 0
	T = c
	U = 649
	goto d
bX:
	hc = m.Env.PyObject_GetAttr(m, X, dE)
	a = m.M
	i = hc
	goto bY
bZ:
	dG = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dG {
		goto ay
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dH
	if dH != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ay:
	hd = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[129])))
	he = m.G5
	if aJ != he {
		goto b0
	}
	hf = m.G5
	if i != hf {
		goto r
	}
	aK = 1
s:
	dL = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dL {
		goto az
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dM
	if dM != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
az:
	if aK == 0 {
		goto e
	}
	dN = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[123])))
	bT = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[126])))
	hq = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	aL = m.Env.X_PyDict_GetItem_KnownHash(m, hp, bT, hq)
	a = m.M
	if aL == 0 {
		goto b1
	}
	dO = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < dO {
		v = aL
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = dO + 1
	v = aL
aA:
	dR = 0
	dS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dT = *(*int32)(unsafe.Add(a, uint32(dS)+56))
	if dT == dR {
		goto V
	}
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+4))
	if dU == 0 {
		goto V
	}
	dV = 650
	hu = m.G1
	hv = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[131])))
	aM = m.T0[dU].(func(*base.Module, int32, int32) int32)(m, c, hv)
	a = m.M
	if aM != 0 {
		goto b2
	}
	C = b
	u = e
	D = 0
	E = dV
	F = c
	l = v
	goto b
b3:
	ho = m.Env.PyUnicode_Equal(m, i, aJ)
	a = m.M
	aK = base.B2i32(ho != 0)
	goto s
r:
	dI = 649
	N = m.Env.PyObject_RichCompare(m, i, aJ, int32(2))
	a = m.M
	if N != 0 {
		goto b4
	}
	p = b
	q = e
	r = i
	s = c
	t = dI
	goto c
b0:
	bR = *(*int32)(unsafe.Add(a, uint32(i)+4))
	hg = m.G35
	if bR == hg {
		goto r
	}
	hh = m.G36
	if bR != hh {
		goto b5
	}
	if i != aJ {
		goto r
	}
	aK = 1
	goto s
b5:
	hi = m.G17
	if bR != hi {
		goto r
	}
	if i != aJ {
		goto b3
	}
	aK = 1
	goto s
b4:
	hj = m.G31
	if N == hj {
		goto aB
	}
	hk = m.G30
	if N == hk {
		goto aB
	}
	hl = m.G5
	if N != hl {
		goto b6
	}
aB:
	hm = m.G31
	bS = base.B2i32(N == hm)
b7:
	dJ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dJ {
		goto aC
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dK
	if dK != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aC:
	if 0 <= bS {
		aK = bS
		goto s
	}
	p = b
	q = e
	r = i
	s = c
	t = dI
	goto c
b6:
	hn = m.Env.PyObject_IsTrue(m, N)
	a = m.M
	bS = hn
	goto b7
b1:
	dP = m.Env.PyErr_Occurred(m)
	a = m.M
	if dP == 0 {
		goto b8
	}
	hr = m.G11
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	ht = m.Env.PyErr_GivenExceptionMatches(m, dP, hs)
	a = m.M
	if ht == 0 {
		goto U
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b8:
	dQ = Fn7969(m, bT)
	a = m.M
	if dQ == 0 {
		goto U
	}
	v = dQ
	goto aA
b2:
	hw = *(*int32)(unsafe.Add(a, uint32(v)+4))
	hx = m.G43
	if hw == hx {
		goto b9
	}
	aN = v
	d0 = -2147483647
	ao = 0
	d1 = bE
ca:
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = aM
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = ao
	ap = Fn7958(m, aN, d1, d0)
	a = m.M
	if ao == 0 {
		goto K
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < d2 {
		goto K
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = d3
	if d3 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
K:
	d4 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < d4 {
		goto aD
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = d5
	if d5 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aD:
	d6 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < d6 {
		goto aE
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = d7
	if d7 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
aE:
	if ap == 0 {
		ff = dV
		goto W
	}
	hy = Fn8201(m, f, -1, ap, 1)
	a = m.M
	if 0 <= hy {
		goto cb
	}
	p = b
	q = e
	r = ap
	s = c
	t = 650
	goto c
b9:
	bU = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(v)+12))
	dW = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < dW {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = dW + 1
cc:
	dX = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < dX {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = dX + 1
cd:
	dY = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dY {
		goto aF
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dZ
	if dZ != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aF:
	aN = bU
	d0 = 2
	ao = bV
	d1 = d + 88
	goto ca
cb:
	d8 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < d8 {
		goto e
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = d9
	if d9 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	goto e
bN:
	ec = m.Env.PyErr_Occurred(m)
	a = m.M
	if ec == 0 {
		goto ce
	}
	hB = m.G11
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	hD = m.Env.PyErr_GivenExceptionMatches(m, ec, hC)
	a = m.M
	if hD == 0 {
		goto X
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ce:
	ed = Fn7969(m, bW)
	a = m.M
	if ed == 0 {
		goto X
	}
	ad = ed
	goto at
bO:
	ee = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ee {
		goto aG
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ef
	if ef != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aG:
	if aP == 0 {
		goto t
	}
	hE = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[125])))
	hF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eh = *(*int32)(unsafe.Add(a, uint32(hF)+72))
	if eh == 0 {
		goto cf
	}
	hG = m.T0[eh].(func(*base.Module, int32, int32) int32)(m, c, eg)
	a = m.M
	j = hG
cg:
	if j == 0 {
		fe = aE
		goto Y
	}
	hI = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[130])))
	hJ = m.G5
	if aQ != hJ {
		goto ch
	}
	hK = m.G5
	if j != hK {
		goto u
	}
	aR = 1
v:
	el = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < el {
		goto aH
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = em
	if em != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aH:
	if aR == 0 {
		goto t
	}
	hU = m.G31
	if b == hU {
		goto aI
	}
	hV = m.G30
	if b == hV {
		goto aI
	}
	hW = m.G5
	if b != hW {
		goto ci
	}
aI:
	hX = m.G31
	ep = base.B2i32(b == hX)
cj:
	if ep == 0 {
		goto t
	}
	aS = 0
	Y = Fn8133(m, b, aS, aS)
	a = m.M
	if Y != 0 {
		goto ck
	}
	C = b
	u = e
	D = aS
	E = 653
	F = c
	l = 0
	goto b
aJ:
	if b6 == 0 {
		goto cl
	}
	iB = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(iB+b6<<2+-4)))
	e8 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < e8 {
		aY = bp
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = e8 + 1
	aY = bp
aK:
	fa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fa {
		bh = aD
		bi = b
		c = aY
		bj = aP
		goto H
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fb
	if fb != 0 {
		bh = aD
		bi = b
		c = aY
		bj = aP
		goto H
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	bh = aD
	bi = b
	c = aY
	bj = aP
	goto H
h:
	iA = *(*int32)(unsafe.Add(a, uint32(f)+8))
	b6 = iA
	goto aJ
aL:
	m.Env.X_Py_Dealloc(m, e7)
	a = m.M
	goto h
t:
	iu = *(*int32)(unsafe.Add(a, uint32(f)+4))
	iv = m.G20
	if iu != iv {
		goto cm
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bn = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if e1 <= bn {
		goto aM
	}
	if bn <= e1>>1 {
		goto aM
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e2 {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e2 + 1
cn:
	e3 = bn + 1
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = e3
	iw = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(iw+bn<<2))) = b
	b6 = e3
	goto aJ
cf:
	hH = m.Env.PyObject_GetAttr(m, c, eg)
	a = m.M
	j = hH
	goto cg
co:
	hT = m.Env.PyUnicode_Equal(m, j, aQ)
	a = m.M
	aR = base.B2i32(hT != 0)
	goto v
u:
	ei = 652
	O = m.Env.PyObject_RichCompare(m, j, aQ, int32(2))
	a = m.M
	if O != 0 {
		goto cp
	}
	p = b
	q = e
	r = j
	s = c
	t = ei
	goto c
ch:
	bX = *(*int32)(unsafe.Add(a, uint32(j)+4))
	hL = m.G35
	if bX == hL {
		goto u
	}
	hM = m.G36
	if bX != hM {
		goto cq
	}
	if j != aQ {
		goto u
	}
	aR = 1
	goto v
cq:
	hN = m.G17
	if bX != hN {
		goto u
	}
	if j != aQ {
		goto co
	}
	aR = 1
	goto v
cp:
	hO = m.G31
	if O == hO {
		goto aN
	}
	hP = m.G30
	if O == hP {
		goto aN
	}
	hQ = m.G5
	if O != hQ {
		goto cr
	}
aN:
	hR = m.G31
	bY = base.B2i32(O == hR)
cs:
	ej = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ej {
		goto aO
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ek
	if ek != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aO:
	if 0 <= bY {
		aR = bY
		goto v
	}
	p = b
	q = e
	r = j
	s = c
	t = ei
	goto c
cr:
	hS = m.Env.PyObject_IsTrue(m, O)
	a = m.M
	bY = hS
	goto cs
ci:
	en = 0
	eo = m.Env.PyObject_IsTrue(m, b)
	a = m.M
	if eo < en {
		fe = en
		goto Y
	}
	ep = eo
	goto cj
ck:
	hY = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[125])))
	hZ = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	er = *(*int32)(unsafe.Add(a, uint32(hZ)+72))
	if er == 0 {
		goto ct
	}
	h0 = m.T0[er].(func(*base.Module, int32, int32) int32)(m, Y, eq)
	a = m.M
	k = h0
cu:
	if k != 0 {
		goto cv
	}
	p = b
	q = e
	r = Y
	s = c
	t = 653
	goto c
ct:
	h1 = m.Env.PyObject_GetAttr(m, Y, eq)
	a = m.M
	k = h1
	goto cu
cv:
	es = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < es {
		goto aP
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = et
	if et != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aP:
	h2 = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[129])))
	h3 = m.G5
	if aT != h3 {
		goto cw
	}
	h4 = m.G5
	if k != h4 {
		goto w
	}
	aU = 1
x:
	ex = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ex {
		goto aQ
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ey
	if ey != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aQ:
	if aU == 0 {
		goto t
	}
	ez = m.G1
	ie = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[123])))
	b1 = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[126])))
	ig = *(*int32)(unsafe.Add(a, uint32(b1)+12))
	aV = m.Env.X_PyDict_GetItem_KnownHash(m, ie, b1, ig)
	a = m.M
	if aV == 0 {
		goto cx
	}
	eA = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < eA {
		o = aV
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = eA + 1
	o = aV
aR:
	eD = 654
	eE = 0
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	eF = *(*int32)(unsafe.Add(a, uint32(b2)+56))
	if eF != 0 {
		goto cy
	}
	b7 = o
	b8 = eD
	b9 = eE
	ca = b2
	goto D
cz:
	id = m.Env.PyUnicode_Equal(m, k, aT)
	a = m.M
	aU = base.B2i32(id != 0)
	goto x
w:
	eu = 653
	P = m.Env.PyObject_RichCompare(m, k, aT, int32(2))
	a = m.M
	if P == 0 {
		C = b
		u = e
		D = aS
		E = eu
		F = c
		l = k
		goto b
	}
	h8 = m.G31
	if P == h8 {
		goto aS
	}
	h9 = m.G30
	if P == h9 {
		goto aS
	}
	ia = m.G5
	if P != ia {
		goto cA
	}
aS:
	ib = m.G31
	b0 = base.B2i32(P == ib)
cB:
	ev = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ev {
		goto aT
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ew
	if ew != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aT:
	if 0 <= b0 {
		aU = b0
		goto x
	}
	x = b
	y = e
	z = eu
	A = c
	B = k
	goto a
cw:
	bZ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	h5 = m.G35
	if bZ == h5 {
		goto w
	}
	h6 = m.G36
	if bZ != h6 {
		goto cC
	}
	if k != aT {
		goto w
	}
	aU = 1
	goto x
cC:
	h7 = m.G17
	if bZ != h7 {
		goto w
	}
	if k != aT {
		goto cz
	}
	aU = 1
	goto x
cA:
	ic = m.Env.PyObject_IsTrue(m, P)
	a = m.M
	b0 = ic
	goto cB
cx:
	eB = m.Env.PyErr_Occurred(m)
	a = m.M
	if eB == 0 {
		goto cD
	}
	ih = m.G11
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	ij = m.Env.PyErr_GivenExceptionMatches(m, eB, ii)
	a = m.M
	if ij == 0 {
		goto Z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cD:
	eC = Fn7969(m, b1)
	a = m.M
	if eC == 0 {
		goto Z
	}
	o = eC
	goto aR
cy:
	eG = *(*int32)(unsafe.Add(a, uint32(eF)+4))
	if eG == 0 {
		b7 = o
		b8 = eD
		b9 = eE
		ca = b2
		goto D
	}
	bk = 654
	ik = m.G1
	il = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[132])))
	aW = m.T0[eG].(func(*base.Module, int32, int32) int32)(m, b, il)
	a = m.M
	if aW == 0 {
		C = b
		u = e
		D = o
		E = bk
		F = c
		l = 0
		goto b
	}
	im = *(*int32)(unsafe.Add(a, uint32(o)+4))
	in = m.G43
	if im == in {
		goto cE
	}
	aX = o
	eL = -2147483647
	aq = 0
	eM = bE
cF:
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = aW
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = aq
	w = Fn7958(m, aX, eM, eL)
	a = m.M
	if aq == 0 {
		goto L
	}
	eN = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < eN {
		goto L
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = eO
	if eO != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
L:
	eP = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < eP {
		goto aU
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = eQ
	if eQ != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
aU:
	eR = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < eR {
		goto aV
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = eS
	if eS != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
aV:
	if w == 0 {
		ff = bk
		goto W
	}
	io = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ip = m.G20
	if io != ip {
		goto cG
	}
	eT = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bl = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if eT <= bl {
		goto aW
	}
	if bl <= eT>>1 {
		goto aW
	}
	eU = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eU {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = eU + 1
cH:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bl + 1
	iq = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(iq+bl<<2))) = w
y:
	eZ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eZ {
		goto h
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = e0
	if e0 == 0 {
		e7 = w
		goto aL
	}
	goto h
cE:
	b3 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	eH = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < eH {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = eH + 1
cI:
	eI = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < eI {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = eI + 1
cJ:
	eJ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eJ {
		goto aX
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eK
	if eK != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aX:
	aX = b3
	eL = 2
	aq = b4
	eM = d + 88
	goto cF
cG:
	is = m.G1
	it = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = f
	eW = 0
	bm = m.Env.PyObject_VectorcallMethod(m, it, d+88, int32(-2147483646), eW)
	a = m.M
	if bm != 0 {
		goto cK
	}
	C = b
	u = e
	D = eW
	E = bk
	F = c
	l = w
	goto b
aW:
	eV = 0
	ir = m.Env.PyList_Append(m, f, w)
	a = m.M
	if eV <= ir {
		goto y
	}
	C = b
	u = e
	D = eV
	E = bk
	F = c
	l = w
	goto b
cK:
	eX = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < eX {
		goto y
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = eY
	if eY != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
	goto y
cm:
	iy = m.G1
	iz = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = f
	b5 = 0
	bo = m.Env.PyObject_VectorcallMethod(m, iz, d+88, int32(-2147483646), b5)
	a = m.M
	if bo == b5 {
		fd = b5
		goto aa
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < e5 {
		goto h
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = e6
	if e6 != 0 {
		goto h
	}
	e7 = bo
	goto aL
aM:
	e4 = 0
	ix = m.Env.PyList_Append(m, f, b)
	a = m.M
	if e4 <= ix {
		goto h
	}
	fd = e4
	goto aa
cl:
	e9 = Fn8136(m, f, -1)
	a = m.M
	if e9 != 0 {
		aY = e9
		goto aK
	}
	ar = b
	as = e
	at = c
	au = 657
	goto j
a0:
	x = ar
	y = as
	z = au
	A = at
	B = 0
	goto a
}
func Fn9958(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cf, fZ, b, cg, aC, ch, bk, ci, bl, cj, bm, ck, bn, f0, f1, bo int32
	var cl, bp, cm, bq, cn, aD, f2, f3, f4, br, f5, f6, co, cp, bs, bt int32
	var f7, bu, bv, ag, ah, f8, f9, ga, gb, cq, gc, bw, T, bx, gd, ge int32
	var by, O, cr, gf, gg, cs, i, ct, cu, cv, cw, c, aE, bz, cx, gh int32
	var bA, gi, am, cy, cz, gj, gk, gl, cA, C, gm, gn, aF, bB, cB, cC int32
	var cD, cE, an, cF, cG, cH, gp, aG, cI, cJ, bC, cK, cL, y, cM, gq int32
	var gr, cN, cO, cP, aH, gs, cQ, gt, bD, aI, aJ, aK, cR, e, aL, ao int32
	var bE, D, f, E, g, gu, gv, cS, gw, bF, cT, bG, cU, bH, cV, aM int32
	var bI, cW, gx, gy, gz, cX, cY, cZ, c0, gA, bJ, gB, ap, c1, c2, gC int32
	var gD, gE, c3, bK, U, gF, c4, gG, c5, gH, gI, z, c6, c7, c8, c9 int32
	var gJ, gK, ai, aj, da, db, bL, bM, dc, dd, aN, P, aO, V, aq, de int32
	var df, dg, dh, di, ar, as, dj, dk, dl, d, aP, dm, dn, at, gL, bN int32
	var W, gM, do, bO, dp, bP, dq, gN, X, k, o, gO, dr, gP, ds, gQ int32
	var gR, F, gS, dt, gT, du, gU, gV, dv, bQ, gW, gX, gY, gZ, dw, bR int32
	var bS, h, dx, dy, dz, g0, g1, dA, dB, aQ, dC, g2, dD, bT, dE, dF int32
	var au, g3, g4, g5, g6, bU, dG, dH, dI, g7, g8, g9, av, dJ, bV, dK int32
	var bW, dL, dM, aR, p, dN, dO, bX, ha, bY, ak, dP, dQ, dR, dS, dT int32
	var hb, dU, dV, hc, hd, he, hf, hg, dW, dX, j, dY, dZ, d0, q, d1 int32
	var d2, d3, d4, hh, hi, Y, d5, d6, d7, d8, d9, ea, eb, hj, hk, al int32
	var ec, ed, ee, ef, eg, eh, ei, ej, ek, el, em, en, bZ, r, s, t int32
	var u, aS, eo, ep, G, v, w, Q, eq, aT, er, es, et, eu, ev, aU int32
	var ew, ex, ey, ez, hl, Z, R, hm, eA, hn, ho, hp, hq, hr, b0, eB int32
	var b1, eC, hs, eD, b2, eE, ht, hu, b3, eF, eG, eH, hv, hw, aw, eI int32
	var eJ, S, eK, aV, eL, eM, eN, eO, eP, eQ, eR, eS, hx, b4, eT, hy int32
	var hz, ax, eU, eV, aW, eW, eX, eY, aX, eZ, e0, e1, aY, e2, e3, e4 int32
	var aZ, e5, e6, e7, e8, e9, fa, fb, fc, fd, l, n, a0, fe, ff, hA int32
	var A, hB, hC, fg, a1, fh, hD, hE, hF, hG, fi, a2, fj, fk, fl, fm int32
	var fn, b5, b6, b7, fo, b8, fp, fq, ay, H, x, I, J, K, L, N int32
	var a3, fr, fs, a4, ft, fu, fv, fw, a5, fx, fy, fz, b9, ca, cb, cc int32
	var cd, ce, a6, a7, a8, a9, ba, bb, bc, fA, fB, aa, ab, B, ac, ad int32
	var ae, af, fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL, bd, fM, fN, be int32
	var fO, fP, bf, fQ, fR, az, bg, hH, hI, hJ, bh, fS, fT, bi, fU, fV int32
	var bj, fW, fX, fY, aA, aB int32
	var hK, hL int64
	_, _, _, _, _ = f4, g6, g9, he, hJ
	cf = 0
	fZ = m.G0
	b = fZ - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = 0
	cg = m.G1
	hK = *(*int64)(unsafe.Add(a, uint32(cg)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(cg)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = hL
	if l3 == cf {
		goto ae
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aC < 0 {
		goto g
	}
	if aC == 0 {
		goto ae
	}
	ch = l1 + l2<<2
	switch l2 {
	case 0:
		goto aK
	case 1:
		goto af
	case 2:
		goto ag
	case 3:
		goto aL
	default:
	}
aM:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 3
	aD = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aD + 56425
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aD + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aD + 24710
	f2 = m.G10
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	f4 = m.Env.PyErr_Format(m, f3, aD+98279, b+48)
	a = m.M
h:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bi == 0 {
		goto o
	}
	fU = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < fU {
		goto o
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = fV
	if fV != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
o:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bj == 0 {
		goto p
	}
	fW = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fW {
		goto p
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = fX
	if fX != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
p:
	fY = m.G1
	Fn9771(m, fY+56403, 668, fY+2156)
	a = m.M
	aA = 0
	aB = b
i:
	m.G0 = aB + 160
	return aA
g:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bh == 0 {
		goto h
	}
	fS = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < fS {
		goto h
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = fT
	if fT != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
	goto h
d:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 3
	bg = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bg + 56425
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bg + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bg + 24710
	hH = m.G10
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	hJ = m.Env.PyErr_Format(m, hI, bg+98279, b+80)
	a = m.M
	goto g
aN:
	az = ah + 2
	goto d
aO:
	az = ah + 3
	goto d
aP:
	az = l2 + bt
	goto d
j:
	gc = *(*int32)(unsafe.Add(a, uint32(b)+144))
	bw = *(*int32)(unsafe.Add(a, uint32(b)+140))
	T = *(*int32)(unsafe.Add(a, uint32(b)+136))
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 0
	gd = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[136])))
	by = b + 116
	O = Fn9763(m, ge, by, -2147483648)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = O
	if O != 0 {
		goto aQ
	}
	fp = bx
	fq = 671
aR:
	ay = 0
	H = ay
	x = fp
	I = ay
	J = fq
	K = ay
	L = ay
	N = ay
a:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if a3 == 0 {
		goto q
	}
	fr = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < fr {
		goto q
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = fs
	if fs != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
q:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if a4 == 0 {
		goto r
	}
	ft = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < ft {
		goto r
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fu
	if fu != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
r:
	if x == 0 {
		goto s
	}
	fv = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fv {
		goto s
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fw
	if fw != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
s:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if a5 == 0 {
		goto t
	}
	fx = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fx {
		goto t
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = fy
	if fy != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
t:
	fz = m.G1
	Fn9771(m, fz+56403, J, fz+2156)
	a = m.M
	b9 = H
	ca = 0
	cb = I
	cc = K
	cd = L
	ce = N
aS:
	if O == 0 {
		aa = b9
		ab = ca
		B = b
		ac = cb
		ad = cc
		ae = cd
		af = ce
		goto u
	}
	a6 = b9
	a7 = ca
	a8 = b
	a9 = cb
	ba = cc
	bb = cd
	bc = ce
aT:
	fA = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fA {
		aa = a6
		ab = a7
		B = a8
		ac = a9
		ad = ba
		ae = bb
		af = bc
		goto u
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fB
	if fB != 0 {
		aa = a6
		ab = a7
		B = a8
		ac = a9
		ad = ba
		ae = bb
		af = bc
		goto u
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	aa = a6
	ab = a7
	B = a8
	ac = a9
	ad = ba
	ae = bb
	af = bc
u:
	if ad == 0 {
		goto v
	}
	fC = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fC {
		goto v
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = fD
	if fD != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
v:
	if ac == 0 {
		goto w
	}
	fE = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fE {
		goto w
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fF
	if fF != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
w:
	if aa == 0 {
		goto x
	}
	fG = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fG {
		goto x
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fH
	if fH != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
x:
	if af == 0 {
		goto y
	}
	fI = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < fI {
		goto y
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = fJ
	if fJ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
y:
	if ae == 0 {
		goto z
	}
	fK = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fK {
		goto z
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = fL
	if fL != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
z:
	bd = *(*int32)(unsafe.Add(a, uint32(B)+136))
	if bd == 0 {
		goto A
	}
	fM = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fM {
		goto A
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = fN
	if fN != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
A:
	be = *(*int32)(unsafe.Add(a, uint32(B)+140))
	if be == 0 {
		goto B
	}
	fO = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < fO {
		goto B
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = fP
	if fP != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
B:
	bf = *(*int32)(unsafe.Add(a, uint32(B)+144))
	if bf == 0 {
		aA = ab
		aB = B
		goto i
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < fQ {
		aA = ab
		aB = B
		goto i
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = fR
	if fR != 0 {
		aA = ab
		aB = B
		goto i
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
	aA = ab
	aB = B
	goto i
ah:
	co = 3
	cp = l2 & co
	if cp == co {
		bv = l2
		goto aU
	}
	bs = b + 136 + l2<<2
	bt = 0
aV:
	f7 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if f7 == 0 {
		goto aP
	}
	bu = bt + 1
	if cp^bu != 3 {
		bs = bs + 4
		bt = bu
		goto aV
	}
	bv = l2 + bu
aU:
	if uint32(l2) < 3 {
		goto j
	}
	ag = b + 136 + bv<<2
	ah = bv
aW:
	f8 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if f8 == 0 {
		az = ah
		goto d
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(ag+4)))
	if f9 != 0 {
		goto aX
	}
	az = ah + 1
	goto d
aK:
	br = 0
	f5 = m.G1
	f6 = Fn9873(m, l3, ch, b+112, br, b+136, l2, aC, f5+56425, br)
	a = m.M
	if f6 < br {
		goto g
	}
	goto ah
ae:
	if l2 != 3 {
		goto aM
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l1)))
	cl = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < cl {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = cl + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < cm {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = cm + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < cn {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = cn + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bq
	goto j
af:
	bm = *(*int32)(unsafe.Add(a, uint32(l1)))
	ck = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < ck {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = ck + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bm
	bn = 0
	f0 = m.G1
	f1 = Fn9873(m, l3, ch, b+112, bn, b+136, l2, aC, f0+56425, bn)
	a = m.M
	if f1 < bn {
		goto g
	}
	if 2 < uint32(l2) {
		goto j
	}
	goto ah
ag:
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < cj {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = cj + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bl
	goto af
aL:
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < ci {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = ci + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bk
	goto ag
aX:
	ga = *(*int32)(unsafe.Add(a, uint32(ag+8)))
	if ga == 0 {
		goto aN
	}
	gb = *(*int32)(unsafe.Add(a, uint32(ag+12)))
	if gb == 0 {
		goto aO
	}
	cq = ah + 4
	if cq != 3 {
		ag = ag + 16
		ah = cq
		goto aW
	}
	goto j
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = T
	cr = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cr {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = cr + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = gc
	gf = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = T
	cs = 0
	i = m.Env.PyObject_VectorcallMethod(m, gg, b+112, int32(-2147483645), cs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = i
	ct = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ct {
		goto ai
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cu
	if cu != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	if i == 0 {
		fp = cs
		fq = 672
		goto aR
	}
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cv
	if i != O {
		goto a5
	}
	cw = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < cw {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = cw + 1
a6:
	b8 = 0
	a6 = b8
	a7 = bw
	a8 = b
	a9 = 0
	ba = i
	bb = b8
	bc = b8
	goto aT
a5:
	c = m.Env.PyList_New(m, int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = c
	if c == 0 {
		aE = 0
		H = aE
		x = cv
		I = aE
		J = 675
		K = i
		L = aE
		N = aE
		goto a
	}
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bz
	cx = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[138])))
	bA = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[139])))
	gi = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	am = m.Env.X_PyDict_GetItem_KnownHash(m, gh, bA, gi)
	a = m.M
	if am == bz {
		goto a7
	}
	cy = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cy {
		C = am
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = cy + 1
	C = am
aj:
	gm = *(*int32)(unsafe.Add(a, uint32(C)+4))
	gn = m.G43
	if gm == gn {
		goto a8
	}
	an = C
	cF = -2147483647
	cG = 0
	cH = by
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cG
	gp = Fn9763(m, an, cH, cF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = gp
	aG = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if aG == 0 {
		goto C
	}
	cI = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < cI {
		goto C
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = cJ
	if cJ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
C:
	bC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bC
	cK = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cK {
		goto ak
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cL
	if cL != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
ak:
	y = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if y == 0 {
		goto al
	}
	cM = *(*int32)(unsafe.Add(a, uint32(y)+4))
	gq = m.G20
	if cM == gq {
		goto ba
	}
	gr = m.G21
	if cM != gr {
		goto bb
	}
ba:
	cN = *(*int32)(unsafe.Add(a, uint32(y)))
	if cN <= 1073741823 {
		goto bc
	}
	e = y
	aL = 0
	ao = 0
D:
	bE = 0
	D = bE
	f = bE
	E = aL
	g = bE
E:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	if ao != 0 {
		goto bd
	}
	gu = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gv = m.G20
	cS = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if gu != gv {
		goto be
	}
	if cS <= E {
		goto k
	}
	gw = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bF = *(*int32)(unsafe.Add(a, uint32(gw+E<<2)))
	cT = *(*int32)(unsafe.Add(a, uint32(bF)))
	if cT < 1073741824 {
		bH = bF
		cV = cT
		goto am
	}
	aM = bF
an:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aM
	d = aM
	aP = E + 1
bf:
	if D == 0 {
		goto F
	}
	dm = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dm {
		goto F
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dn
	if dn != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
F:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	at = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	gL = *(*int32)(unsafe.Add(a, uint32(at)+92))
	bN = gL
bg:
	W = *(*int32)(unsafe.Add(a, uint32(bN)))
	if W == 0 {
		goto bh
	}
	gM = m.G5
	if W != gM {
		goto bi
	}
bh:
	do = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	if do != 0 {
		bN = do
		goto bg
	}
	bO = 0
	X = bO
	k = bO
	o = bO
bj:
	gO = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[140])))
	gP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(gP)+72))
	if ds == 0 {
		goto bk
	}
	gQ = m.T0[ds].(func(*base.Module, int32, int32) int32)(m, d, dr)
	a = m.M
	F = gQ
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = F
	if F != 0 {
		goto bm
	}
	G = 678
	v = f
	w = g
	Q = 0
l:
	eq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = eq
	aT = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if aT == eq {
		goto G
	}
	er = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < er {
		goto G
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = es
	if es != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
G:
	et = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = et
	if Q == et {
		goto H
	}
	eu = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < eu {
		goto H
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ev
	if ev != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
H:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if aU == 0 {
		goto I
	}
	ew = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < ew {
		goto I
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = ex
	if ex != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
I:
	ey = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ey
	ez = *(*int32)(unsafe.Add(a, uint32(at)+88))
	hl = m.G25
	if ez == ey {
		S = G
		goto m
	}
	Z = *(*int32)(unsafe.Add(a, uint32(ez)+4))
	R = *(*int32)(unsafe.Add(a, uint32(hl)))
	if Z == R {
		goto J
	}
	hm = *(*int32)(unsafe.Add(a, uint32(R)+4))
	eA = *(*int32)(unsafe.Add(a, uint32(hm)+84))
	if eA&67108864 == 0 {
		goto bn
	}
	hn = Fn9883(m, Z, R)
	a = m.M
	b3 = hn
ao:
	if b3 == 0 {
		S = G
		goto m
	}
J:
	eF = m.G1
	Fn9771(m, eF+56403, G, eF+2156)
	a = m.M
	Fn9884(m, at, b+152, b+148, b+156)
	a = m.M
	eG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eG {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eG + 1
bo:
	eH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eH
	hv = m.G1
	hw = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d
	aw = m.Env.PyObject_VectorcallMethod(m, hw, b+112, int32(-2147483647), eH)
	a = m.M
	eI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eI {
		goto ap
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eJ
	if eJ != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ap:
	if aw != 0 {
		goto bp
	}
	S = 683
m:
	eK = *(*int32)(unsafe.Add(a, uint32(at)+92))
	aV = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = X
	if aV == 0 {
		goto K
	}
	eL = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < eL {
		goto K
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = eM
	if eM != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
K:
	if k == 0 {
		goto L
	}
	eN = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eN {
		goto L
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eO
	if eO != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
L:
	if o == 0 {
		H = d
		x = e
		I = c
		J = S
		K = i
		L = w
		N = v
		goto a
	}
	eP = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eP {
		H = d
		x = e
		I = c
		J = S
		K = i
		L = w
		N = v
		goto a
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eQ
	if eQ != 0 {
		H = d
		x = e
		I = c
		J = S
		K = i
		L = w
		N = v
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	H = d
	x = e
	I = c
	J = S
	K = i
	L = w
	N = v
	goto a
M:
	fo = 0
	H = fo
	x = b5
	I = c
	J = b6
	K = i
	L = b7
	N = fo
	goto a
aq:
	fn = 0
	b5 = fn
	b6 = 676
	b7 = fn
	goto M
a7:
	cz = m.Env.PyErr_Occurred(m)
	a = m.M
	if cz == 0 {
		goto bq
	}
	gj = m.G11
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	gl = m.Env.PyErr_GivenExceptionMatches(m, cz, gk)
	a = m.M
	if gl == 0 {
		goto aq
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bq:
	cA = Fn9774(m, bA)
	a = m.M
	if cA == 0 {
		goto aq
	}
	C = cA
	goto aj
a8:
	aF = *(*int32)(unsafe.Add(a, uint32(C)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aF
	bB = *(*int32)(unsafe.Add(a, uint32(C)+8))
	cB = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < cB {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = cB + 1
br:
	cC = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < cC {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = cC + 1
bs:
	cD = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cD {
		goto ar
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cE
	if cE != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ar:
	an = bB
	cF = 2
	cG = aF
	cH = b + 112
	goto a9
al:
	b5 = 0
	b6 = 676
	b7 = bC
	goto M
as:
	if 1073741823 < bD {
		e = aI
		aL = aJ
		ao = aK
		goto D
	}
	cR = bD + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cR
	if cR != 0 {
		e = aI
		aL = aJ
		ao = aK
		goto D
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	e = aI
	aL = aJ
	ao = aK
	goto D
bb:
	aH = m.Env.PyObject_GetIter(m, y)
	a = m.M
	if aH == 0 {
		goto al
	}
	gs = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(gs)+112))
	if cQ != 0 {
		goto bt
	}
	b5 = aH
	b6 = 676
	b7 = bC
	goto M
bc:
	cO = cN + 1
	*(*int32)(unsafe.Add(a, uint32(y))) = cO
	cP = 0
	bD = cO
	aI = y
	aJ = cP
	aK = cP
	goto as
bt:
	gt = *(*int32)(unsafe.Add(a, uint32(y)))
	bD = gt
	aI = aH
	aJ = -1
	aK = cQ
	goto as
bu:
	H = d
	x = e
	I = c
	J = 685
	K = i
	L = n
	N = l
	goto a
bv:
	dj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dj {
		goto at
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dk
	if dk != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
at:
	dl = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dl {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = dl + 1
bw:
	b9 = D
	ca = aq
	cb = aq
	cc = i
	cd = g
	ce = f
	goto aS
e:
	H = D
	x = ar
	I = c
	J = as
	K = i
	L = g
	N = f
	goto a
k:
	cX = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cX {
		goto au
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cY
	if cY != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
au:
	cZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cZ
	c0 = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[138])))
	bJ = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[142])))
	gB = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	ap = m.Env.X_PyDict_GetItem_KnownHash(m, gA, bJ, gB)
	a = m.M
	if ap == cZ {
		goto bx
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < c1 {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = c1 + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ap
	U = ap
bz:
	gF = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[143])))
	gG = *(*int32)(unsafe.Add(a, uint32(U)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(gG)+72))
	if c5 == 0 {
		goto bA
	}
	gH = m.T0[c5].(func(*base.Module, int32, int32) int32)(m, U, c4)
	a = m.M
	z = gH
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = z
	c6 = 686
	if z != 0 {
		goto bC
	}
	ar = 0
	as = c6
	goto e
bd:
	bI = m.T0[ao].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bI
	if bI != 0 {
		d = bI
		aP = E
		goto bf
	}
	cW = m.Env.PyErr_Occurred(m)
	a = m.M
	if cW == 0 {
		goto k
	}
	gx = m.G22
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	gz = Fn9795(m, cW, gy)
	a = m.M
	if gz != 0 {
		goto bD
	}
	ar = e
	as = 676
	goto e
am:
	*(*int32)(unsafe.Add(a, uint32(bH))) = cV + 1
	aM = bH
	goto an
be:
	if cS <= E {
		goto k
	}
	bG = *(*int32)(unsafe.Add(a, uint32(e+16+E<<2)))
	cU = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < cU {
		aM = bG
		goto an
	}
	bH = bG
	cV = cU
	goto am
bD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
bx:
	c2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c2 == 0 {
		goto av
	}
	gC = m.G11
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	gE = m.Env.PyErr_GivenExceptionMatches(m, c2, gD)
	a = m.M
	if gE != 0 {
		goto bE
	}
	c3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = c3
	ar = c3
	as = 686
	goto e
av:
	bK = Fn9774(m, bJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bK
	if bK != 0 {
		U = bK
		goto bz
	}
	ar = 0
	as = 686
	goto e
bE:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto av
bA:
	gI = m.Env.PyObject_GetAttr(m, U, c4)
	a = m.M
	z = gI
	goto bB
bC:
	c7 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < c7 {
		goto aw
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = c8
	if c8 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aw:
	c9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = c9
	gJ = *(*int32)(unsafe.Add(a, uint32(z)+4))
	gK = m.G43
	if gJ == gK {
		goto bF
	}
	aN = -2147483647
	P = c9
	aO = by
	V = z
N:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = P
	aq = Fn9763(m, V, aO, aN)
	a = m.M
	if P == 0 {
		goto O
	}
	de = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < de {
		goto O
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = df
	if df != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
O:
	dg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dh {
		goto ax
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = di
	if di != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	if aq != 0 {
		goto bv
	}
	ar = dg
	as = c6
	goto e
bF:
	ai = *(*int32)(unsafe.Add(a, uint32(z)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(z)+8))
	da = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < da {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = da + 1
bG:
	db = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < db {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = db + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aj
	bL = 2
	bM = b + 112
	dc = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dc {
		aN = bL
		P = ai
		aO = bM
		V = aj
		goto N
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dd
	if dd != 0 {
		aN = bL
		P = ai
		aO = bM
		V = aj
		goto N
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	aN = bL
	P = ai
	aO = bM
	V = aj
	goto N
bi:
	dp = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dp {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = dp + 1
bI:
	bP = *(*int32)(unsafe.Add(a, uint32(W)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < dq {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = dq + 1
bJ:
	gN = m.Env.PyException_GetTraceback(m, W)
	a = m.M
	X = W
	k = bP
	o = gN
	goto bj
bk:
	gR = m.Env.PyObject_GetAttr(m, d, dr)
	a = m.M
	F = gR
	goto bl
c:
	a0 = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = a0
	if a0 == 0 {
		goto P
	}
	fe = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fe {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = fe + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(a0)+16)) = l
	ff = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ff {
		A = a0
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ff + 1
	hA = *(*int32)(unsafe.Add(a, uint32(b)+156))
	A = hA
bL:
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = n
	hB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hC = m.G20
	if hB != hC {
		goto bM
	}
	fg = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if fg <= a1 {
		goto ay
	}
	if a1 <= fg>>1 {
		goto ay
	}
	fh = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fh {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = fh + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = a1 + 1
	hD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(hD+a1<<2))) = A
f:
	fl = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fl {
		D = d
		f = l
		E = aP
		g = n
		goto E
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fm
	if fm != 0 {
		D = d
		f = l
		E = aP
		g = n
		goto E
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	D = d
	f = l
	E = aP
	g = n
	goto E
az:
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	l = fc
	n = fd
	goto c
bm:
	gS = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[144])))
	gT = *(*int32)(unsafe.Add(a, uint32(F)+4))
	du = *(*int32)(unsafe.Add(a, uint32(gT)+64))
	if du == 0 {
		goto bO
	}
	gU = m.G1
	gV = m.Env.Py_EnterRecursiveCall(m, gU+15237)
	a = m.M
	if gV != 0 {
		goto Q
	}
	dv = 0
	bQ = m.T0[du].(func(*base.Module, int32, int32, int32) int32)(m, F, dt, dv)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bQ == dv {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bQ
	h = bQ
bQ:
	dx = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dx {
		goto aA
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dy
	if dy != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	dz = *(*int32)(unsafe.Add(a, uint32(h)+4))
	g0 = m.G21
	if dz == g0 {
		goto bR
	}
	g1 = m.G20
	if dz != g1 {
		goto bS
	}
	dA = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if dA != 2 {
		au = dA
		goto aB
	}
	dB = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(dB)))
	dC = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < dC {
		dD = dB
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = dC + 1
	g2 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	dD = g2
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aQ
	bT = *(*int32)(unsafe.Add(a, uint32(dD)+4))
	dE = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < dE {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = dE + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bT
	bW = aQ
aC:
	dL = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dL {
		goto aD
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dM
	if dM != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	j = bW
R:
	if f == 0 {
		goto S
	}
	dY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dY {
		goto S
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dZ
	if dZ != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
S:
	d0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = d0
	q = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if g == d0 {
		goto T
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < d1 {
		goto T
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = d2
	if d2 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = j
	d3 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < d3 {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = d3 + 1
bV:
	d4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d4
	hh = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = j
	Y = m.Env.PyObject_VectorcallMethod(m, hi, b+112, int32(-2147483647), d4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = Y
	d5 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < d5 {
		goto aE
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = d6
	if d6 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aE:
	d7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = d7
	if Y != 0 {
		goto bW
	}
	r = 679
	s = j
	t = q
	u = d7
b:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if aS == 0 {
		G = r
		v = s
		w = t
		Q = u
		goto l
	}
	eo = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eo {
		G = r
		v = s
		w = t
		Q = u
		goto l
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = ep
	if ep != 0 {
		G = r
		v = s
		w = t
		Q = u
		goto l
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	G = r
	v = s
	w = t
	Q = u
	goto l
U:
	r = 678
	s = f
	t = g
	u = bZ
	goto b
bO:
	bR = 0
	bS = m.Env.PyObject_Call(m, F, dt, bR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bS
	if bS == bR {
		bZ = bR
		goto U
	}
	h = bS
	goto bQ
Q:
	dw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dw
	bZ = dw
	goto U
bP:
	gW = m.Env.PyErr_Occurred(m)
	a = m.M
	if gW != 0 {
		goto Q
	}
	gX = m.G1
	gY = m.G12
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	m.Env.PyErr_SetString(m, gZ, gX+46857)
	a = m.M
	goto Q
bS:
	aR = 678
	p = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if p != 0 {
		goto bX
	}
	r = aR
	s = f
	t = g
	u = 0
	goto b
bY:
	av = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = av
	dJ = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dJ {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = dJ + 1
bZ:
	bV = *(*int32)(unsafe.Add(a, uint32(h)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bV
	dK = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < dK {
		bW = av
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = dK + 1
	bW = av
	goto aC
aB:
	if au < 3 {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	g3 = m.G1
	g4 = m.G25
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	g6 = m.Env.PyErr_Format(m, g5, g3+98363, b)
	a = m.M
	bZ = 0
	goto U
bR:
	dF = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if dF == 2 {
		goto bY
	}
	au = dF
	goto aB
b0:
	bU = 0
	dG = 678
	if au < bU {
		r = dG
		s = f
		t = g
		u = bU
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = au
	dH = m.G1
	if au == 1 {
		goto b1
	}
	dI = 24710
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dH + dI
	g7 = m.G25
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	g9 = m.Env.PyErr_Format(m, g8, dH+49421, b+16)
	a = m.M
	r = dG
	s = f
	t = g
	u = bU
	goto b
b1:
	dI = 98896
	goto b2
bX:
	dN = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dN {
		goto aF
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dO
	if dO != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aF:
	bX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bX
	ha = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(ha)+112))
	ak = m.T0[bY].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ak
	if ak == bX {
		dQ = bX
		goto b3
	}
	dP = m.T0[bY].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dP
	if dP != 0 {
		goto b4
	}
	dQ = 1
b3:
	dR = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dR {
		goto aG
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dS
	if dS != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aG:
	dT = 0
	hb = Fn9908(m)
	a = m.M
	if hb != 0 {
		r = aR
		s = f
		t = g
		u = dT
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dQ
	dU = m.G1
	if ak != 0 {
		goto b5
	}
	dV = 24710
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dU + dV
	hc = m.G25
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	he = m.Env.PyErr_Format(m, hd, dU+49421, b+32)
	a = m.M
	r = aR
	s = f
	t = g
	u = dT
	goto b
b4:
	hf = m.T0[bY].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	hg = Fn9907(m, hf, 2)
	a = m.M
	if hg < 0 {
		r = aR
		s = f
		t = g
		u = p
		goto b
	}
	dW = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dW {
		j = ak
		goto R
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dX
	if dX != 0 {
		j = ak
		goto R
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	j = ak
	goto R
b5:
	dV = 98896
	goto b6
bW:
	d8 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < d8 {
		goto aH
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = d9
	if d9 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = q
	ea = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ea {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ea + 1
b7:
	eb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eb
	hj = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = q
	al = m.Env.PyObject_VectorcallMethod(m, hk, b+112, int32(-2147483647), eb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = al
	ec = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ec {
		goto aI
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ed
	if ed != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aI:
	ee = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ee
	if al == 0 {
		r = 680
		s = Y
		t = q
		u = ee
		goto b
	}
	ef = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ef {
		goto aJ
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eg
	if eg != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aJ:
	eh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = eh
	if k == eh {
		goto V
	}
	ei = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ei {
		goto V
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ej
	if ej != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
V:
	if X == 0 {
		goto W
	}
	ek = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ek {
		goto W
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = el
	if el != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
W:
	if o == 0 {
		l = Y
		n = al
		goto c
	}
	em = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < em {
		l = Y
		n = al
		goto c
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = en
	if en == 0 {
		fc = Y
		fd = al
		goto az
	}
	l = Y
	n = al
	goto c
bp:
	if v == 0 {
		goto X
	}
	eR = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eR {
		goto X
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eS
	if eS != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
X:
	hx = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[145])))
	eT = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < eT {
		ax = b4
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = eT + 1
	hy = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[145])))
	ax = hz
b8:
	if w == 0 {
		goto Y
	}
	eU = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eU {
		goto Y
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eV
	if eV != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
Y:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if aW == 0 {
		goto Z
	}
	eW = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < eW {
		goto Z
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = eX
	if eX != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
Z:
	eY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = eY
	aX = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if aX == eY {
		goto aa
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < eZ {
		goto aa
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = e0
	if e0 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
aa:
	e1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = e1
	aY = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if aY == e1 {
		goto ab
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < e2 {
		goto ab
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = e3
	if e3 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
ab:
	e4 = *(*int32)(unsafe.Add(a, uint32(at)+92))
	aZ = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = X
	e5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = e5
	if aZ == e5 {
		goto ac
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < e6 {
		goto ac
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = e7
	if e7 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
ac:
	if k == 0 {
		goto ad
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < e8 {
		goto ad
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = e9
	if e9 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ad:
	if o == 0 {
		l = aw
		n = ax
		goto c
	}
	fa = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fa {
		l = aw
		n = ax
		goto c
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fb
	if fb != 0 {
		l = aw
		n = ax
		goto c
	}
	fc = aw
	fd = ax
	goto az
bn:
	ho = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	hp = *(*int32)(unsafe.Add(a, uint32(ho)+84))
	if -1 < hp {
		goto n
	}
	if -1 < eA {
		goto n
	}
	hq = *(*int32)(unsafe.Add(a, uint32(Z)+84))
	if hq&1073741824 == 0 {
		goto n
	}
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(R)+87)))
	if hr&64 == 0 {
		goto n
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(Z)+172))
	if b0 == 0 {
		goto b9
	}
	eB = *(*int32)(unsafe.Add(a, uint32(b0)+8))
	if eB < 1 {
		S = G
		goto m
	}
	b1 = b0 + 16
	eC = eB
ca:
	hs = *(*int32)(unsafe.Add(a, uint32(b1)))
	if hs == R {
		goto J
	}
	eD = eC + -1
	if eD == 0 {
		S = G
		goto m
	}
	b1 = b1 + 4
	eC = eD
	goto ca
n:
	hu = m.Env.PyErr_GivenExceptionMatches(m, Z, R)
	a = m.M
	b3 = hu
	goto ao
b9:
	b2 = Z
cb:
	if b2 == 0 {
		goto cc
	}
	eE = *(*int32)(unsafe.Add(a, uint32(b2)+128))
	if eE != R {
		b2 = eE
		goto cb
	}
	goto J
cc:
	ht = m.G14
	b3 = base.B2i32(R == ht)
	goto ao
P:
	goto bu
bM:
	hF = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	fi = 0
	a2 = m.Env.PyObject_VectorcallMethod(m, hG, b+112, int32(-2147483646), fi)
	a = m.M
	if a2 == fi {
		goto P
	}
	fj = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < fj {
		goto f
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = fk
	if fk != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
	goto f
ay:
	hE = m.Env.PyList_Append(m, c, A)
	a = m.M
	if hE < 0 {
		goto P
	}
	goto f
	goto f
}
