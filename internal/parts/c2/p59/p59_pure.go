//go:build !arm64 && !amd64

package p59

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p58"
	"unsafe"
)

func Fn504(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cJ, ha, b, hb, bG, bH, cK, bI, hc, hd, F, a1, he, hf, hg, a2 int32
	var cL, c, cM, p, hh, hi, u, cN, cO, a3, hj, hk, hl, cP, cQ, hm int32
	var hn, ho, hp, cR, cS, cT, cU, cV, cW, hq, cX, hr, cY, hs, ht, q int32
	var hu, hv, hw, hx, cZ, c0, c1, c2, c3, c4, hy, bJ, hz, aw, c5, c6 int32
	var hA, hB, hC, c7, hD, c8, hE, c9, hF, hG, r, hH, hI, hJ, hK, da int32
	var db, dc, dd, de, df, hL, a4, hM, v, dg, dh, hN, hO, hP, di, dj int32
	var dk, hQ, hR, hS, dl, w, hT, dm, hU, dn, hV, hW, x, do, dp, hX int32
	var hY, bK, bL, dq, dr, ds, dt, du, ax, V, dv, bM, dw, dx, dy, dz int32
	var dA, y, hZ, dB, h0, dC, h1, h2, i, dD, dE, dF, h3, dG, h4, dH int32
	var h5, h6, W, a5, h7, h8, dI, dJ, dK, dL, dM, dN, dO, e, h9, dP int32
	var ia, dQ, ib, ic, s, id, ie, ig, ih, dR, dS, dT, dU, dV, dW, ay int32
	var dX, dY, dZ, d0, ii, ij, d1, d2, d3, d4, d5, d6, ik, bN, il, az int32
	var d7, d8, im, in, io, d9, z, ip, ea, iq, eb, ir, is, t, ec, ed int32
	var ee, it, iu, f, ef, bO, eg, eh, ei, ej, iv, iw, ek, el, a6, em int32
	var ix, bP, a7, en, iy, eo, bQ, ep, eq, aA, iz, iA, iB, iC, bR, er int32
	var es, et, iD, iE, iF, a8, eu, a9, ev, bS, ew, ex, bT, ey, ez, aB int32
	var aC, aD, eA, eB, j, eC, eD, iG, iH, ba, X, eE, iI, Y, iJ, aE int32
	var eF, iK, iL, eG, eH, eI, eJ, eK, eL, eM, d, k, l, iM, iN, iO int32
	var iP, eN, eO, eP, eQ, iQ, eR, iR, eS, iS, iT, Z, bU, iU, iV, eT int32
	var eU, eV, eW, eX, bV, eY, iW, eZ, iX, e0, iY, iZ, A, bb, i0, e1 int32
	var i1, e2, i2, i3, aa, e3, e4, e5, i4, i5, n, e6, e7, e8, e9, fa int32
	var i6, fb, i7, fc, i8, i9, ab, ja, jb, bc, fd, fe, ff, fg, fh, fi int32
	var fj, jc, jd, fk, fl, fm, aF, aG, bW, bX, bY, fn, fo, je, jf, jg int32
	var jh, ji, bZ, b0, b1, aH, B, jj, fp, jk, fq, jl, jm, o, b2, b3 int32
	var ac, fr, fs, ft, fu, jn, b4, jo, aI, fv, fw, jp, jq, jr, fx, C int32
	var js, fy, jt, fz, ju, jv, D, fA, fB, fC, jw, jx, b5, b6, fD, fE int32
	var fF, fG, aJ, ad, fH, fI, b7, aK, fJ, fK, fL, fM, jy, jz, ae, fN int32
	var fO, fP, fQ, fR, fS, bd, fT, af, fU, fV, fW, jA, fX, jB, fY, jC int32
	var jD, G, fZ, f0, jE, f1, jF, f2, jG, jH, ag, be, jI, jJ, f3, f4 int32
	var f5, f6, f7, f8, f9, b8, b9, ga, gb, gc, gd, ge, gf, gg, gh, gi int32
	var g, h, gj, bf, ca, gk, gl, gm, gn, gp, gq, gr, cb, cc, ah, gs int32
	var gt, gu, cd, ce, cf, cg, gv, gw, gx, gy, gz, gA, gB, gC, gD, gE int32
	var gF, gG, gH, gI, gJ, aL, H, aM, aN, aO, aP, aQ, aR, aS, gK, gL int32
	var ch, ci, cj, ck, cl, cm, cn, co, aT, cp, cq, cr, cs, ct, cu, cv int32
	var cw, cx, aU, gM, gN, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, bg int32
	var bh, bi, bj, bk, bl, bm, bn, bo, bp, gO, gP, ai, aj, ak, al, am int32
	var an, ao, ap, aq, bq, br, bs, bt, bu, bv, bw, bx, by, gQ, gR, aV int32
	var aW, I, aX, aY, aZ, bz, J, gS, gT, gU, gV, gW, cI, K, L, N int32
	var O, P, Q, gX, gY, ar, as, at, au, av, bA, bB, bC, bD, bE, gZ int32
	var g0, R, S, T, U, g1, g2, g3, g4, g5, g6, E, bF, g7, g8, g9 int32
	var a0 int32
	var jK int64
	_, _, _, _, _ = hg, hl, iC, iF, ji
	cJ = 0
	ha = m.G0
	b = ha - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cJ
	hb = m.G1
	jK = *(*int64)(unsafe.Add(a, uint32(hb)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = jK
	if l3 == cJ {
		goto A
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bG < 0 {
		goto b
	}
	if bG == 0 {
		goto A
	}
	switch l2 {
	case 0:
		goto B
	case 1:
		goto aU
	default:
	}
aV:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	a3 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a3 + 47158
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a3 + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a3 + 104795
	hj = m.G13
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	hl = m.Env.PyErr_Format(m, hk, a3+104387, b+48)
	a = m.M
b:
	g9 = m.G1
	Fn225(m, g9+47145, 1093, g9+2828)
	a = m.M
	a0 = 0
i:
	m.G0 = b + 128
	return a0
c:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bF == 0 {
		a0 = E
		goto i
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < g7 {
		a0 = E
		goto i
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = g8
	if g8 != 0 {
		a0 = E
		goto i
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
	a0 = E
	goto i
j:
	if U == 0 {
		goto m
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < g1 {
		goto m
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = g2
	if g2 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
m:
	if T == 0 {
		goto n
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < g3 {
		goto n
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = g4
	if g4 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
n:
	if R == 0 {
		E = S
		goto c
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < g5 {
		E = S
		goto c
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = g6
	if g6 != 0 {
		E = S
		goto c
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	E = S
	goto c
C:
	gZ = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < gZ {
		R = bB
		S = bC
		T = bD
		U = bE
		goto j
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = g0
	if g0 != 0 {
		R = bB
		S = bC
		T = bD
		U = bE
		goto j
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
	R = bB
	S = bC
	T = bD
	U = bE
	goto j
d:
	if ar == 0 {
		R = as
		S = at
		T = au
		U = av
		goto j
	}
	bA = ar
	bB = as
	bC = at
	bD = au
	bE = av
	goto C
e:
	gX = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < gX {
		ar = K
		as = L
		at = N
		au = O
		av = P
		goto d
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = gY
	if gY != 0 {
		ar = K
		as = L
		at = N
		au = O
		av = P
		goto d
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	ar = K
	as = L
	at = N
	au = O
	av = P
	goto d
k:
	if I == 0 {
		goto o
	}
	gS = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < gS {
		goto o
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = gT
	if gT != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
o:
	if J == 0 {
		goto p
	}
	gU = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < gU {
		goto p
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = gV
	if gV != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
p:
	gW = m.G1
	Fn225(m, gW+47145, bz, gW+2828)
	a = m.M
	cI = 0
	if aZ == cI {
		ar = aV
		as = aW
		at = cI
		au = aX
		av = aY
		goto d
	}
	K = aV
	L = aW
	N = cI
	O = aX
	P = aY
	Q = aZ
	goto e
D:
	gQ = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < gQ {
		aV = bq
		aW = br
		I = bs
		aX = bu
		aY = bv
		aZ = bw
		bz = bx
		J = by
		goto k
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = gR
	if gR != 0 {
		aV = bq
		aW = br
		I = bs
		aX = bu
		aY = bv
		aZ = bw
		bz = bx
		J = by
		goto k
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
	aV = bq
	aW = br
	I = bs
	aX = bu
	aY = bv
	aZ = bw
	bz = bx
	J = by
	goto k
f:
	if al == 0 {
		aV = ai
		aW = aj
		I = ak
		aX = am
		aY = an
		aZ = ao
		bz = ap
		J = aq
		goto k
	}
	bq = ai
	br = aj
	bs = ak
	bt = al
	bu = am
	bv = an
	bw = ao
	bx = ap
	by = aq
	goto D
E:
	gO = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < gO {
		ai = bg
		aj = bh
		ak = bi
		al = bj
		am = bk
		an = bl
		ao = bm
		ap = bn
		aq = bp
		goto f
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = gP
	if gP != 0 {
		ai = bg
		aj = bh
		ak = bi
		al = bj
		am = bk
		an = bl
		ao = bm
		ap = bn
		aq = bp
		goto f
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
	ai = bg
	aj = bh
	ak = bi
	al = bj
	am = bk
	an = bl
	ao = bm
	ap = bn
	aq = bp
	goto f
F:
	cH = 0
	if cF == cH {
		ai = cy
		aj = cH
		ak = cz
		al = cA
		am = cB
		an = cC
		ao = cD
		ap = cE
		aq = cG
		goto f
	}
	bg = cy
	bh = cH
	bi = cz
	bj = cA
	bk = cB
	bl = cC
	bm = cD
	bn = cE
	bo = cF
	bp = cG
	goto E
q:
	gM = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < gM {
		goto G
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = gN
	if gN != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
G:
	cy = cp
	cz = cq
	cA = cr
	cB = cs
	cC = ct
	cD = cu
	cE = cv
	cF = cw
	cG = cx
	goto F
H:
	aT = 0
	if co == aT {
		cy = ch
		cz = aT
		cA = aT
		cB = ci
		cC = cj
		cD = ck
		cE = cl
		cF = cm
		cG = cn
		goto F
	}
	cp = ch
	cq = aT
	cr = aT
	cs = ci
	ct = cj
	cu = ck
	cv = cl
	cw = cm
	cx = cn
	aU = co
	goto q
g:
	gK = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < gK {
		goto I
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = gL
	if gL != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
I:
	ch = aL
	ci = aM
	cj = aN
	ck = aO
	cl = aP
	cm = aS
	cn = aR
	co = aQ
	goto H
J:
	gJ = 0
	aL = gC
	H = gD
	aM = gE
	aN = gF
	aO = gG
	aP = gH
	aQ = gI
	aR = gJ
	aS = gJ
	goto g
K:
	gC = gw
	gD = gx
	gE = gy
	gF = gz
	gG = gA
	gH = gB
	gI = 0
	goto J
r:
	gv = 0
	gw = cd
	gx = ce
	gy = gv
	gz = gv
	gA = cf
	gB = cg
	goto K
L:
	cd = 0
	ce = gs
	cf = gt
	cg = gu
	goto r
s:
	ah = 0
	cp = ah
	cq = cb
	cr = o
	cs = ah
	ct = ah
	cu = ah
	cv = cc
	cw = ah
	cx = ah
	aU = o
	goto q
M:
	cb = 0
	cc = 1102
	goto s
N:
	gr = m.G1
	Fn225(m, gr+47145, gm, gr+2828)
	a = m.M
	K = gk
	L = gl
	N = 0
	O = gn
	P = gp
	Q = gq
	goto e
aW:
	ca = 0
	gk = ca
	gl = b8
	gm = 1103
	gn = ca
	gp = ca
	gq = af
	goto N
a:
	gj = m.G1
	Fn225(m, gj+47145, h, gj+2828)
	a = m.M
	bf = 0
	ar = g
	as = bf
	at = bf
	au = bf
	av = bf
	goto d
aX:
	hm = m.G12
	if u == hm {
		goto O
	}
	hn = m.G11
	if u == hn {
		goto O
	}
	ho = m.G5
	if u != ho {
		goto aY
	}
O:
	hp = m.G12
	cT = base.B2i32(u == hp)
aZ:
	cU = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cU {
		goto P
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cV
	if cV != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
P:
	if cT == 0 {
		goto a0
	}
	cW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cW {
		E = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cW + 1
	E = c
	goto c
a1:
	if F == 0 {
		goto b
	}
	cP = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cP {
		goto b
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cQ
	if cQ != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto b
t:
	cM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cM {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cM + 1
a2:
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = p
	hh = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[1])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	u = m.Env.PyObject_VectorcallMethod(m, hi, b+112, int32(-2147483647), p)
	a = m.M
	cN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cN {
		goto Q
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cO
	if cO != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Q:
	if u != 0 {
		goto aX
	}
	g = p
	h = 1099
	goto a
A:
	if l2 != 1 {
		goto aV
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	cL = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < cL {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = cL + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a2
	c = a2
	goto t
B:
	bI = 0
	hc = m.G1
	hd = Fn351(m, l3, l1+l2<<2, b+112, bI, b+108, l2, bG, hc+47158, bI)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if hd < bI {
		goto a1
	}
	if l2 != 0 {
		c = F
		goto t
	}
	if F != 0 {
		c = F
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	a1 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a1 + 47158
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a1 + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a1 + 104795
	he = m.G13
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	hg = m.Env.PyErr_Format(m, hf, a1+104387, b+80)
	a = m.M
	goto b
aU:
	bH = *(*int32)(unsafe.Add(a, uint32(l1)))
	cK = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < cK {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = cK + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bH
	goto B
aY:
	cR = 0
	cS = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	if cR <= cS {
		cT = cS
		goto aZ
	}
	gs = u
	gt = cR
	gu = 1099
	goto L
a0:
	hq = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[2])))
	hr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(hr)+72))
	if cY == 0 {
		goto a5
	}
	hs = m.T0[cY].(func(*base.Module, int32, int32) int32)(m, c, cX)
	a = m.M
	q = hs
a6:
	if q != 0 {
		goto a7
	}
	g = p
	h = 1101
	goto a
a5:
	ht = m.Env.PyObject_GetAttr(m, c, cX)
	a = m.M
	q = ht
	goto a6
a7:
	hu = m.G12
	if q == hu {
		goto R
	}
	hv = m.G11
	if q == hv {
		goto R
	}
	hw = m.G5
	if q != hw {
		goto a8
	}
R:
	hx = m.G12
	c1 = base.B2i32(q == hx)
a9:
	c2 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < c2 {
		goto S
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = c3
	if c3 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
S:
	if c1 == 0 {
		goto ba
	}
	c4 = m.G1
	hy = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[4])))
	bJ = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[5])))
	hz = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	aw = m.Env.X_PyDict_GetItem_KnownHash(m, hy, bJ, hz)
	a = m.M
	if aw == 0 {
		goto bb
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < c5 {
		B = aw
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = c5 + 1
	B = aw
T:
	jj = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[8])))
	jk = *(*int32)(unsafe.Add(a, uint32(B)+4))
	fq = *(*int32)(unsafe.Add(a, uint32(jk)+72))
	if fq == 0 {
		goto bc
	}
	jl = m.T0[fq].(func(*base.Module, int32, int32) int32)(m, B, fp)
	a = m.M
	o = jl
bd:
	if o != 0 {
		goto be
	}
	b2 = 1102
	b3 = B
U:
	ac = 0
	ga = ac
	gb = ac
	gc = ac
	gd = ac
	ge = ac
	gf = b2
	gg = b3
	gh = ac
bf:
	gi = 0
	bg = ga
	bh = gb
	bi = gi
	bj = gi
	bk = gc
	bl = gd
	bm = ge
	bn = gf
	bo = gg
	bp = gh
	goto E
a8:
	cZ = 0
	c0 = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if cZ <= c0 {
		c1 = c0
		goto a9
	}
	gs = q
	gt = cZ
	gu = 1101
	goto L
be:
	fr = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fr {
		goto V
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fs
	if fs != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
V:
	ft = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ft {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ft + 1
bg:
	fu = m.G1
	jn = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[4])))
	b4 = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[5])))
	jo = *(*int32)(unsafe.Add(a, uint32(b4)+12))
	aI = m.Env.X_PyDict_GetItem_KnownHash(m, jn, b4, jo)
	a = m.M
	if aI == 0 {
		goto bh
	}
	fv = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < fv {
		C = aI
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = fv + 1
	C = aI
W:
	js = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[6])))
	jt = *(*int32)(unsafe.Add(a, uint32(C)+4))
	fz = *(*int32)(unsafe.Add(a, uint32(jt)+72))
	if fz == 0 {
		goto bi
	}
	ju = m.T0[fz].(func(*base.Module, int32, int32) int32)(m, C, fy)
	a = m.M
	D = ju
bj:
	fA = 1102
	if D == 0 {
		cb = C
		cc = fA
		goto s
	}
	fB = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fB {
		goto X
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fC
	if fC != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
X:
	jw = *(*int32)(unsafe.Add(a, uint32(D)+4))
	jx = m.G22
	if jw == jx {
		goto bk
	}
	aJ = D
	ad = 0
	fH = b + 116
	fI = -2147483648
bl:
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b7
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ad
	aK = Fn236(m, aJ, fH, fI, b7)
	a = m.M
	if ad == b7 {
		goto u
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fJ {
		goto u
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = fK
	if fK != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
u:
	fL = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < fL {
		goto Y
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = fM
	if fM != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
Y:
	if aK != 0 {
		goto bm
	}
	cb = 0
	cc = fA
	goto s
ba:
	hD = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[3])))
	hE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(hE)+72))
	if c9 == 0 {
		goto bn
	}
	hF = m.T0[c9].(func(*base.Module, int32, int32) int32)(m, c, c8)
	a = m.M
	r = hF
bo:
	if r != 0 {
		goto bp
	}
	g = p
	h = 1104
	goto a
bb:
	c6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c6 == 0 {
		goto Z
	}
	hA = m.G17
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	hC = m.Env.PyErr_GivenExceptionMatches(m, c6, hB)
	a = m.M
	if hC != 0 {
		goto bq
	}
	g = p
	h = 1102
	goto a
Z:
	c7 = Fn244(m, bJ)
	a = m.M
	if c7 != 0 {
		B = c7
		goto T
	}
	g = p
	h = 1102
	goto a
bq:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Z
bn:
	hG = m.Env.PyObject_GetAttr(m, c, c8)
	a = m.M
	r = hG
	goto bo
bp:
	hH = m.G12
	if r == hH {
		goto aa
	}
	hI = m.G11
	if r == hI {
		goto aa
	}
	hJ = m.G5
	if r != hJ {
		goto br
	}
aa:
	hK = m.G12
	dc = base.B2i32(r == hK)
bs:
	dd = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dd {
		goto ab
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = de
	if de != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ab:
	df = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[4])))
	a4 = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[5])))
	hM = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, hL, a4, hM)
	a = m.M
	if dc == 0 {
		goto bt
	}
	if v == 0 {
		goto bu
	}
	dg = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dg {
		y = v
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = dg + 1
	y = v
ac:
	hZ = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[8])))
	h0 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(h0)+72))
	if dC == 0 {
		goto bv
	}
	h1 = m.T0[dC].(func(*base.Module, int32, int32) int32)(m, y, dB)
	a = m.M
	i = h1
bw:
	if i != 0 {
		goto bx
	}
	b2 = 1106
	b3 = y
	goto U
ad:
	dY = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dY {
		goto ae
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dZ
	if dZ != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ae:
	if dX != 0 {
		goto by
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d0 {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = d0 + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = e
	ii = m.G1
	ij = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	d1 = 0
	d2 = m.Env.PyObject_VectorcallMethod(m, ij, b+112, int32(-2147483646), d1)
	a = m.M
	d3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d3 {
		goto af
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = d4
	if d4 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
af:
	if d2 == 0 {
		goto bA
	}
	d5 = 0
	bA = e
	bB = d1
	bC = d2
	bD = d5
	bE = d5
	goto C
ag:
	ay = 0
	ai = dT
	aj = ay
	ak = ay
	al = dU
	am = ay
	an = ay
	ao = dV
	ap = dW
	aq = ay
	goto f
br:
	da = 0
	db = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if da <= db {
		dc = db
		goto bs
	}
	dT = 0
	dU = r
	dV = da
	dW = 1104
	goto ag
ah:
	h9 = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[7])))
	ia = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dQ = *(*int32)(unsafe.Add(a, uint32(ia)+72))
	if dQ == 0 {
		goto bB
	}
	ib = m.T0[dQ].(func(*base.Module, int32, int32) int32)(m, c, dP)
	a = m.M
	s = ib
bC:
	if s != 0 {
		goto bD
	}
	g = e
	h = 1109
	goto a
bt:
	if v == 0 {
		goto bE
	}
	dj = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dj {
		w = v
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = dj + 1
	w = v
ai:
	hT = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[6])))
	hU = *(*int32)(unsafe.Add(a, uint32(w)+4))
	dn = *(*int32)(unsafe.Add(a, uint32(hU)+72))
	if dn == 0 {
		goto bF
	}
	hV = m.T0[dn].(func(*base.Module, int32, int32) int32)(m, w, dm)
	a = m.M
	x = hV
bG:
	if x != 0 {
		goto bH
	}
	b2 = 1108
	b3 = w
	goto U
bu:
	dh = m.Env.PyErr_Occurred(m)
	a = m.M
	if dh == 0 {
		goto aj
	}
	hN = m.G17
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	hP = m.Env.PyErr_GivenExceptionMatches(m, dh, hO)
	a = m.M
	if hP != 0 {
		goto bI
	}
	g = p
	h = 1106
	goto a
aj:
	di = Fn244(m, a4)
	a = m.M
	if di != 0 {
		y = di
		goto ac
	}
	g = p
	h = 1106
	goto a
bI:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aj
bE:
	dk = m.Env.PyErr_Occurred(m)
	a = m.M
	if dk == 0 {
		goto ak
	}
	hQ = m.G17
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	hS = m.Env.PyErr_GivenExceptionMatches(m, dk, hR)
	a = m.M
	if hS != 0 {
		goto bJ
	}
	g = p
	h = 1108
	goto a
ak:
	dl = Fn244(m, a4)
	a = m.M
	if dl != 0 {
		w = dl
		goto ai
	}
	g = p
	h = 1108
	goto a
bJ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ak
bF:
	hW = m.Env.PyObject_GetAttr(m, w, dm)
	a = m.M
	x = hW
	goto bG
bH:
	do = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < do {
		goto al
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dp
	if dp != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
al:
	hX = *(*int32)(unsafe.Add(a, uint32(x)+4))
	hY = m.G22
	if hX == hY {
		goto bK
	}
	du = b + 116
	ax = x
	V = 0
	dv = -2147483648
bL:
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = V
	dw = Fn236(m, ax, du, dv, bM)
	a = m.M
	if V == bM {
		goto v
	}
	dx = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dx {
		goto v
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dy
	if dy != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
v:
	dz = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dz {
		goto am
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dA
	if dA != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
am:
	if dw != 0 {
		e = dw
		goto ah
	}
	g = 0
	h = 1108
	goto a
bK:
	bK = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(x)+12))
	dq = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < dq {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = dq + 1
bM:
	dr = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < dr {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = dr + 1
bN:
	ds = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ds {
		goto an
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dt
	if dt != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
an:
	du = b + 112
	ax = bK
	V = bL
	dv = 1
	goto bL
bv:
	h2 = m.Env.PyObject_GetAttr(m, y, dB)
	a = m.M
	i = h2
	goto bw
bx:
	dD = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dD {
		goto ao
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dE
	if dE != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ao:
	dF = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dF {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = dF + 1
bO:
	h3 = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[3])))
	h4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dH = *(*int32)(unsafe.Add(a, uint32(h4)+72))
	if dH == 0 {
		goto bP
	}
	h5 = m.T0[dH].(func(*base.Module, int32, int32) int32)(m, c, dG)
	a = m.M
	W = h5
bQ:
	if W != 0 {
		goto bR
	}
	a5 = 0
	gC = a5
	gD = i
	gE = a5
	gF = a5
	gG = a5
	gH = 1106
	gI = i
	goto J
bP:
	h6 = m.Env.PyObject_GetAttr(m, c, dG)
	a = m.M
	W = h6
	goto bQ
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = W
	h7 = m.G1
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = i
	dI = m.Env.PyObject_VectorcallMethod(m, h8, b+112, int32(-2147483646), int32(0))
	a = m.M
	dJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dJ {
		goto ap
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dK
	if dK != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ap:
	dL = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dL {
		goto aq
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dM
	if dM != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aq:
	dN = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dN {
		goto ar
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dO
	if dO != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ar:
	if dI != 0 {
		e = dI
		goto ah
	}
	g = 0
	h = 1106
	goto a
bB:
	ic = m.Env.PyObject_GetAttr(m, c, dP)
	a = m.M
	s = ic
	goto bC
bD:
	id = m.G12
	if s == id {
		goto as
	}
	ie = m.G11
	if s == ie {
		goto as
	}
	ig = m.G5
	if s != ig {
		goto bS
	}
as:
	ih = m.G12
	dX = base.B2i32(s == ih)
	goto ad
bS:
	dR = 0
	dS = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if dR <= dS {
		dX = dS
		goto ad
	}
	dT = e
	dU = s
	dV = dR
	dW = 1109
	goto ag
w:
	ip = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[8])))
	iq = *(*int32)(unsafe.Add(a, uint32(z)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(iq)+72))
	if eb == 0 {
		goto bT
	}
	ir = m.T0[eb].(func(*base.Module, int32, int32) int32)(m, z, ea)
	a = m.M
	t = ir
bU:
	if t != 0 {
		goto bV
	}
	cd = e
	ce = z
	cf = 0
	cg = 1116
	goto r
bA:
	g = e
	h = 1115
	goto a
by:
	d6 = m.G1
	ik = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[4])))
	bN = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[5])))
	il = *(*int32)(unsafe.Add(a, uint32(bN)+12))
	az = m.Env.X_PyDict_GetItem_KnownHash(m, ik, bN, il)
	a = m.M
	if az == 0 {
		goto bW
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < d7 {
		z = az
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = d7 + 1
	z = az
	goto w
bW:
	d8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d8 == 0 {
		goto at
	}
	im = m.G17
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	io = m.Env.PyErr_GivenExceptionMatches(m, d8, in)
	a = m.M
	if io != 0 {
		goto bX
	}
	g = e
	h = 1116
	goto a
at:
	d9 = Fn244(m, bN)
	a = m.M
	if d9 != 0 {
		z = d9
		goto w
	}
	g = e
	h = 1116
	goto a
bX:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto at
bT:
	is = m.Env.PyObject_GetAttr(m, z, ea)
	a = m.M
	t = is
	goto bU
bV:
	ec = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ec {
		goto au
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ed
	if ed != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
au:
	ee = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ee {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ee + 1
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = e
	it = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = t
	f = m.Env.PyObject_VectorcallMethod(m, iu, b+112, int32(-2147483646), int32(0))
	a = m.M
	ef = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ef {
		goto x
	}
	bO = ef + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bO
	if bO != 0 {
		eh = bO
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	eg = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eg {
		goto x
	}
	eh = eg
bZ:
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ei
	if ei != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
x:
	if f == 0 {
		g = e
		h = 1116
		goto a
	}
	ej = *(*int32)(unsafe.Add(a, uint32(f)+4))
	iv = m.G32
	if ej == iv {
		goto b0
	}
	iw = m.G37
	if ej != iw {
		goto b1
	}
	ek = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if ek != 3 {
		aA = ek
		goto av
	}
	el = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(el)))
	em = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < em {
		bP = el
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = em + 1
	ix = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bP = ix
b2:
	a7 = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	en = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < en {
		eo = bP
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = en + 1
	iy = *(*int32)(unsafe.Add(a, uint32(f)+12))
	eo = iy
b3:
	bQ = *(*int32)(unsafe.Add(a, uint32(eo)+8))
	ep = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if ep <= 1073741823 {
		ex = ep
		bT = bQ
		ey = a7
		ez = a6
		goto aw
	}
	aB = bQ
	aC = a7
	aD = a6
ax:
	eA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eA {
		d = aB
		k = aC
		l = aD
		goto l
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eB
	if eB == 0 {
		eJ = f
		eK = aB
		eL = aC
		eM = aD
		goto ay
	}
	d = aB
	k = aC
	l = aD
l:
	iM = m.G12
	if d == iM {
		goto az
	}
	iN = m.G11
	if d == iN {
		goto az
	}
	iO = m.G5
	if d != iO {
		goto b4
	}
az:
	iP = m.G12
	eP = base.B2i32(d == iP)
b5:
	if eP != 0 {
		goto b6
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eQ {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eQ + 1
b7:
	iQ = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[7])))
	iR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eS = *(*int32)(unsafe.Add(a, uint32(iR)+72))
	if eS == 0 {
		goto b8
	}
	iS = m.T0[eS].(func(*base.Module, int32, int32) int32)(m, c, eR)
	a = m.M
	Z = iS
b9:
	if Z != 0 {
		goto ca
	}
	bU = 0
	aL = e
	H = c
	aM = d
	aN = k
	aO = l
	aP = 1118
	aQ = bU
	aR = bU
	aS = bU
	goto g
y:
	aH = 0
	bq = e
	br = aH
	bs = b0
	bt = f
	bu = aH
	bv = aH
	bw = aH
	bx = b1
	by = aH
	goto D
z:
	fn = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fn {
		goto aA
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fo
	if fo != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aA:
	je = Fn420(m)
	a = m.M
	if je != 0 {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bX
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bW
	jf = m.G1
	jg = m.G26
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	ji = m.Env.PyErr_Format(m, jh, jf+41674, b+32)
	a = m.M
cb:
	bZ = 0
	ch = e
	ci = bZ
	cj = bZ
	ck = 0
	cl = 1116
	cm = X
	cn = bZ
	co = bY
	goto H
ay:
	m.Env.X_Py_Dealloc(m, eJ)
	a = m.M
	d = eK
	k = eL
	l = eM
	goto l
cc:
	eC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eC {
		goto aB
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eD
	if eD != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aB:
	iG = m.G1
	iH = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(iH)+112))
	X = m.T0[ba].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if X != 0 {
		goto cd
	}
	eE = 0
	bW = iG + 21106
	bX = eE
	bY = eE
	goto z
aC:
	b0 = 0
	b1 = 1116
	goto y
b1:
	j = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if j != 0 {
		goto cc
	}
	goto aC
aw:
	*(*int32)(unsafe.Add(a, uint32(bT))) = ex + 1
	aB = bT
	aC = ey
	aD = ez
	goto ax
ce:
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	eu = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < eu {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = eu + 1
cf:
	a9 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	ev = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < ev {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = ev + 1
cg:
	bS = *(*int32)(unsafe.Add(a, uint32(f)+24))
	ew = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741824 <= ew {
		aB = bS
		aC = a9
		aD = a8
		goto ax
	}
	ex = ew
	bT = bS
	ey = a9
	ez = a8
	goto aw
av:
	if aA < 4 {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	iz = m.G1
	iA = m.G26
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	iC = m.Env.PyErr_Format(m, iB, iz+104471, b)
	a = m.M
	goto aC
b0:
	eq = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if eq == 3 {
		goto ce
	}
	aA = eq
	goto av
ch:
	bR = 0
	er = 1116
	if aA < bR {
		b0 = bR
		b1 = er
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aA
	es = m.G1
	if aA == 1 {
		goto ci
	}
	et = 21106
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = es + et
	iD = m.G26
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	iF = m.Env.PyErr_Format(m, iE, es+41674, b+16)
	a = m.M
	b0 = bR
	b1 = er
	goto y
ci:
	et = 104795
	goto cj
cd:
	iI = m.G1
	Y = m.T0[ba].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if Y == 0 {
		bW = iI + 104795
		bX = 1
		bY = 0
		goto z
	}
	iJ = m.G1
	aE = m.T0[ba].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if aE == 0 {
		bW = iJ + 21106
		bX = 2
		bY = Y
		goto z
	}
	eF = 0
	iK = m.T0[ba].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	iL = Fn419(m, iK, 3)
	a = m.M
	if !(eF <= iL) {
		eG = 0
		aL = e
		H = aE
		aM = eG
		aN = eG
		aO = eF
		aP = 1116
		aQ = Y
		aR = j
		aS = X
		goto g
	}
	eH = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eH {
		d = aE
		k = Y
		l = X
		goto l
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eI
	if eI != 0 {
		d = aE
		k = Y
		l = X
		goto l
	}
	eJ = j
	eK = aE
	eL = Y
	eM = X
	goto ay
h:
	gk = e
	gl = aF
	gm = aG
	gn = d
	gp = k
	gq = l
	goto N
b4:
	eN = 0
	eO = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if eN <= eO {
		eP = eO
		goto b5
	}
	aF = eN
	aG = 1117
	goto h
b6:
	eY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eY {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eY + 1
ck:
	iW = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[12])))
	iX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e0 = *(*int32)(unsafe.Add(a, uint32(iX)+72))
	if e0 == 0 {
		goto cl
	}
	iY = m.T0[e0].(func(*base.Module, int32, int32) int32)(m, c, eZ)
	a = m.M
	A = iY
cm:
	if A != 0 {
		goto cn
	}
	bb = 0
	cp = e
	cq = bb
	cr = bb
	cs = d
	ct = k
	cu = l
	cv = 1119
	cw = bb
	cx = bb
	aU = d
	goto q
b8:
	iT = m.Env.PyObject_GetAttr(m, c, eR)
	a = m.M
	Z = iT
	goto b9
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l
	iU = m.G1
	iV = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	eT = m.Env.PyObject_VectorcallMethod(m, iV, b+112, int32(-2147483644), int32(0))
	a = m.M
	eU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eU {
		goto aD
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eV
	if eV != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aD:
	eW = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < eW {
		goto aE
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = eX
	if eX != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aE:
	bV = 0
	if eT != bV {
		K = e
		L = bV
		N = eT
		O = d
		P = k
		Q = l
		goto e
	}
	aF = bV
	aG = 1118
	goto h
cl:
	iZ = m.Env.PyObject_GetAttr(m, c, eZ)
	a = m.M
	A = iZ
	goto cm
cn:
	i0 = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[14])))
	i1 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	e2 = *(*int32)(unsafe.Add(a, uint32(i1)+72))
	if e2 == 0 {
		goto co
	}
	i2 = m.T0[e2].(func(*base.Module, int32, int32) int32)(m, A, e1)
	a = m.M
	aa = i2
cp:
	if aa != 0 {
		goto cq
	}
	e3 = 0
	aL = e
	H = A
	aM = d
	aN = k
	aO = l
	aP = 1119
	aQ = d
	aR = e3
	aS = e3
	goto g
co:
	i3 = m.Env.PyObject_GetAttr(m, A, e1)
	a = m.M
	aa = i3
	goto cp
cq:
	e4 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < e4 {
		goto aF
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = e5
	if e5 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aa
	i4 = m.G1
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d
	n = m.Env.PyObject_VectorcallMethod(m, i5, b+112, int32(-2147483646), int32(0))
	a = m.M
	e6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < e6 {
		goto aG
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = e7
	if e7 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aG:
	e8 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < e8 {
		goto aH
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = e9
	if e9 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aH:
	if n == 0 {
		aF = 0
		aG = 1119
		goto h
	}
	fa = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fa {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = fa + 1
cr:
	i6 = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[7])))
	i7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fc = *(*int32)(unsafe.Add(a, uint32(i7)+72))
	if fc == 0 {
		goto cs
	}
	i8 = m.T0[fc].(func(*base.Module, int32, int32) int32)(m, c, fb)
	a = m.M
	ab = i8
ct:
	if ab != 0 {
		goto cu
	}
	ga = e
	gb = n
	gc = d
	gd = k
	ge = l
	gf = 1120
	gg = n
	gh = 0
	goto bf
cs:
	i9 = m.Env.PyObject_GetAttr(m, c, fb)
	a = m.M
	ab = i9
	goto ct
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ab
	ja = m.G1
	jb = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = n
	bc = m.Env.PyObject_VectorcallMethod(m, jb, b+112, int32(-2147483646), int32(0))
	a = m.M
	fd = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fd {
		goto aI
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fe
	if fe != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aI:
	ff = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ff {
		goto aJ
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fg
	if fg != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aJ:
	if bc == 0 {
		aF = n
		aG = 1120
		goto h
	}
	fh = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fh {
		goto aK
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = fi
	if fi != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
aK:
	fj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fj {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fj + 1
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l
	jc = m.G1
	jd = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	fk = m.Env.PyObject_VectorcallMethod(m, jd, b+112, int32(-2147483644), int32(0))
	a = m.M
	fl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fl {
		goto aL
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fm
	if fm != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aL:
	if fk != 0 {
		K = e
		L = n
		N = fk
		O = d
		P = k
		Q = l
		goto e
	}
	aF = n
	aG = 1121
	goto h
bc:
	jm = m.Env.PyObject_GetAttr(m, B, fp)
	a = m.M
	o = jm
	goto bd
bh:
	fw = m.Env.PyErr_Occurred(m)
	a = m.M
	if fw == 0 {
		goto cw
	}
	jp = m.G17
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	jr = m.Env.PyErr_GivenExceptionMatches(m, fw, jq)
	a = m.M
	if jr == 0 {
		goto M
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cw:
	fx = Fn244(m, b4)
	a = m.M
	if fx == 0 {
		goto M
	}
	C = fx
	goto W
bi:
	jv = m.Env.PyObject_GetAttr(m, C, fy)
	a = m.M
	D = jv
	goto bj
bk:
	b5 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	fD = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < fD {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = fD + 1
cx:
	fE = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < fE {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = fE + 1
cy:
	fF = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fF {
		goto aM
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fG
	if fG != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aM:
	aJ = b5
	ad = b6
	fH = b + 112
	fI = 1
	goto bl
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aK
	jy = m.G1
	jz = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = o
	ae = m.Env.PyObject_VectorcallMethod(m, jz, b+112, int32(-2147483646), int32(0))
	a = m.M
	fN = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fN {
		goto aN
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fO
	if fO != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aN:
	fP = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fP {
		goto aO
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = fQ
	if fQ != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aO:
	fR = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fR {
		goto aP
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fS
	if fS != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aP:
	bd = 0
	if ae == 0 {
		g = bd
		h = 1102
		goto a
	}
	fT = 0
	af = Fn368(m, ae, fT, fT)
	a = m.M
	if af == 0 {
		cd = bd
		ce = ae
		cf = 0
		cg = 1102
		goto r
	}
	fU = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fU {
		goto aQ
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = fV
	if fV != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aQ:
	fW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fW {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fW + 1
cz:
	jA = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[2])))
	jB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fY = *(*int32)(unsafe.Add(a, uint32(jB)+72))
	if fY == 0 {
		goto cA
	}
	jC = m.T0[fY].(func(*base.Module, int32, int32) int32)(m, c, fX)
	a = m.M
	G = jC
cB:
	fZ = 1103
	if G != 0 {
		goto cC
	}
	f0 = 0
	gw = bd
	gx = c
	gy = f0
	gz = f0
	gA = af
	gB = fZ
	goto K
cA:
	jD = m.Env.PyObject_GetAttr(m, c, fX)
	a = m.M
	G = jD
	goto cB
cC:
	jE = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[7])))
	jF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f2 = *(*int32)(unsafe.Add(a, uint32(jF)+72))
	if f2 == 0 {
		goto cD
	}
	jG = m.T0[f2].(func(*base.Module, int32, int32) int32)(m, c, f1)
	a = m.M
	ag = jG
cE:
	if ag != 0 {
		goto cF
	}
	be = 0
	aL = bd
	H = c
	aM = be
	aN = be
	aO = af
	aP = fZ
	aQ = be
	aR = be
	aS = G
	goto g
cD:
	jH = m.Env.PyObject_GetAttr(m, c, f1)
	a = m.M
	ag = jH
	goto cE
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = af
	jI = m.G1
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	f3 = m.Env.PyObject_VectorcallMethod(m, jJ, b+112, int32(-2147483644), int32(0))
	a = m.M
	f4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f4 {
		goto aR
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = f5
	if f5 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aR:
	f6 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < f6 {
		goto aS
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = f7
	if f7 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aS:
	f8 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < f8 {
		goto aT
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = f9
	if f9 != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aT:
	b8 = 0
	if f3 == b8 {
		goto aW
	}
	b9 = 0
	K = b9
	L = b8
	N = f3
	O = b9
	P = b9
	Q = af
	goto e
}
func Fn2820(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var hH, b, dw, hI, bE, dx, cB, dy, cC, dz, hJ, hK, cD, dA, cE, dB int32
	var bF, hL, hM, hN, hO, hP, dC, cF, cG, dD, hQ, dE, dF, cH, au, av int32
	var hR, hS, hT, hU, dG, hV, k, dH, hW, hX, Y, dI, hY, hZ, h, dJ int32
	var dK, dL, dM, dN, dO, d, dP, h0, h1, dQ, dR, dS, bG, h2, dT, aw int32
	var cI, i, bH, aM, cJ, c, j, bI, bJ, h3, h4, dU, h5, cK, dV, cL int32
	var dW, dX, cM, cN, dY, dZ, h6, h7, h8, d0, d1, bK, h9, d2, ia, cO int32
	var ib, aN, d3, d4, ic, id, ie, d5, D, ig, d6, ih, d7, ii, ij, E int32
	var cP, d8, d9, ik, il, aO, aP, ea, eb, cQ, cR, ec, ed, Z, S, bL int32
	var bM, ee, ef, eg, eh, ei, ej, ek, cS, im, cT, el, em, g, cU, cV int32
	var en, eo, in, ep, bN, aQ, n, cW, eq, io, e, er, es, et, eu, ip int32
	var cX, iq, aR, ev, ew, ir, is, it, ex, l, ey, iu, cY, iv, aS, ez int32
	var eA, iw, ix, iy, eB, T, eC, bO, aT, eD, eE, iz, iA, aU, eF, eG int32
	var eH, eI, cZ, iB, iC, c0, c1, eJ, eK, eL, eM, eN, ax, aV, eO, y int32
	var eP, eQ, eR, eS, eT, eU, eV, eW, ay, eX, eY, iD, iE, F, eZ, c2 int32
	var e0, e1, e2, e3, e4, iF, e5, o, e6, e7, e8, bP, e9, iG, iH, fa int32
	var bQ, fb, iI, iJ, iK, fc, fd, fe, iL, iM, bR, c3, bS, ff, fg, iN int32
	var c4, iO, aW, fh, fi, iP, iQ, iR, fj, G, iS, fk, iT, fl, iU, iV int32
	var H, fm, fn, iW, iX, c5, c6, fo, fp, fq, fr, aX, fs, az, ft, fu int32
	var fv, fw, fx, fy, bT, aY, aZ, a0, fz, I, z, J, K, fA, iY, c7 int32
	var iZ, a1, fB, fC, i0, i1, i2, fD, L, i3, fE, i4, fF, i5, i6, N int32
	var c8, fG, fH, i7, i8, c9, da, fI, fJ, fK, fL, a2, fM, fN, aA, bU int32
	var fO, fP, fQ, fR, fS, fT, U, V, W, p, fU, i9, db, ja, a3, fV int32
	var fW, jb, jc, jd, fX, O, je, fY, jf, fZ, jg, jh, P, bV, f0, f1 int32
	var ji, jj, dc, dd, f2, f3, f4, f5, aB, f6, f7, a4, bW, f8, f9, ga int32
	var gb, gc, gd, Q, ge, f, A, gf, gg, gh, jk, de, jl, a5, gi, gj int32
	var gk, jm, jn, jo, df, jp, dg, a6, gl, gm, jq, dh, jr, a7, gn, gp int32
	var gq, js, jt, ju, di, jv, dj, a8, gr, gs, jw, jx, R, gt, gu, gv int32
	var gw, gx, bX, gy, jy, jz, gz, gA, gB, a9, ba, bb, bc, bd, be, bf int32
	var bg, gC, gD, gE, gF, gG, gH, bY, bZ, b0, b1, dk, dl, dm, dn, do int32
	var dp, dq, dr, gI, gJ, gK, gL, gM, gN, gO, gP, ds, bh, bi, bj, bk int32
	var bl, aC, bm, bn, bo, bp, bq, gQ, gR, dt, b2, b3, b4, b5, b6, b7 int32
	var b8, b9, ca, cb, cc, gS, gT, br, bs, bt, bu, bv, bw, bx, by, bz int32
	var bA, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, gU, gV int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, gW, gX, gY, gZ int32
	var g0, g1, g2, g3, g4, g5, g6, g7, g8, g9, ha, hb, q, r, s, t int32
	var u, v, w, x, B, hc, du, hd, he, hf, hg, hh, hi, dv, cq, cr int32
	var cs, ct, cu, cv, hj, aD, aE, aF, aG, aH, aI, aJ, aK, aL, hk, hl int32
	var am, an, ao, ap, aq, ar, as, at, hm, hn, ho, hp, hq, hr, hs, ht int32
	var hu, hv, hw, hx, C, X, cw, hy, hz, cx, hA, hB, bB, cy, jA, jB int32
	var jC, cz, hC, hD, cA, hE, hF, hG, bC, bD int32
	var jD int64
	_, _ = hN, jC
	hH = m.G0
	b = hH - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	dw = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = hI
	jD = *(*int64)(unsafe.Add(a, uint32(dw)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = jD
	if l3 == 0 {
		goto S
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bE < 0 {
		goto g
	}
	if bE == 0 {
		goto S
	}
	dx = l1 + l2<<2
	switch l2 {
	case 0:
		goto a0
	case 1:
		goto T
	case 2:
		goto a1
	default:
	}
a2:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	bF = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bF + 65086
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bF + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bF + 21106
	hL = m.G13
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	hN = m.Env.PyErr_Format(m, hM, bF+104387, b)
	a = m.M
h:
	cA = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if cA == 0 {
		goto t
	}
	hE = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < hE {
		goto t
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = hF
	if hF != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
t:
	hG = m.G1
	Fn2460(m, hG+65035, 1421, hG+2690)
	a = m.M
	bC = b
	bD = 0
i:
	m.G0 = bC + 80
	return bD
g:
	cz = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if cz == 0 {
		goto h
	}
	hC = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < hC {
		goto h
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = hD
	if hD != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
	goto h
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	cy = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cy + 65086
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cy + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cy + 21106
	jA = m.G13
	jB = *(*int32)(unsafe.Add(a, uint32(jA)))
	jC = m.Env.PyErr_Format(m, jB, cy+104387, b+32)
	a = m.M
	goto g
a3:
	bB = au + 2
	goto c
a4:
	bB = au + 3
	goto c
j:
	hV = *(*int32)(unsafe.Add(a, uint32(b)+60))
	k = *(*int32)(unsafe.Add(a, uint32(b)+56))
	dH = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dH {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = dH + 1
a5:
	hW = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = hW
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hV
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	hX = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[19])))
	if Y == 0 {
		goto a6
	}
	dI = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dI {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = dI + 1
a7:
	hY = m.G1
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[20])))
	h = m.Env.PyObject_VectorcallMethod(m, hZ, b+64, int32(-2147483646), Y)
	a = m.M
	dJ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dJ {
		goto U
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dK
	if dK != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
U:
	dL = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dL {
		goto V
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dM
	if dM != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
V:
	if h != 0 {
		goto a8
	}
	dN = m.G1
	Fn2460(m, dN+65035, 1423, dN+2690)
	a = m.M
	C = b
	X = 0
k:
	cw = *(*int32)(unsafe.Add(a, uint32(C)+56))
	if cw == 0 {
		goto u
	}
	hy = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < hy {
		goto u
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = hz
	if hz != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
u:
	cx = *(*int32)(unsafe.Add(a, uint32(C)+60))
	if cx == 0 {
		bC = C
		bD = X
		goto i
	}
	hA = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < hA {
		bC = C
		bD = X
		goto i
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = hB
	if hB != 0 {
		bC = C
		bD = X
		goto i
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
	bC = C
	bD = X
	goto i
W:
	dC = (2 - l2) & 3
	if dC == 0 {
		cH = l2
		goto a9
	}
	cF = l2
	cG = b + 56 + l2<<2
	dD = dC
ba:
	hQ = *(*int32)(unsafe.Add(a, uint32(cG)))
	if hQ == 0 {
		bB = cF
		goto c
	}
	dE = cF + 1
	dF = dD + -1
	if dF != 0 {
		cF = dE
		cG = cG + 4
		dD = dF
		goto ba
	}
	cH = dE
a9:
	if uint32(l2+1) < 3 {
		goto j
	}
	au = cH
	av = b + 56 + cH<<2
bb:
	hR = *(*int32)(unsafe.Add(a, uint32(av)))
	if hR == 0 {
		bB = au
		goto c
	}
	hS = *(*int32)(unsafe.Add(a, uint32(av+4)))
	if hS != 0 {
		goto bc
	}
	bB = au + 1
	goto c
a0:
	hO = m.G1
	hP = Fn2662(m, l3, dx, b+64, b+56, l2, bE, hO+65086)
	a = m.M
	if hP < 0 {
		goto g
	}
	goto W
S:
	if l2 != 2 {
		goto a2
	}
	cD = *(*int32)(unsafe.Add(a, uint32(l1)))
	dA = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < dA {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = dA + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dB = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < dB {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = dB + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cE
	goto j
T:
	cC = *(*int32)(unsafe.Add(a, uint32(l1)))
	dz = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < dz {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = dz + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cC
	hJ = m.G1
	hK = Fn2662(m, l3, dx, b+64, b+56, l2, bE, hJ+65086)
	a = m.M
	if hK < 0 {
		goto g
	}
	if 1 < uint32(l2) {
		goto j
	}
	goto W
a1:
	cB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dy = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < dy {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = dy + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cB
	goto T
bc:
	hT = *(*int32)(unsafe.Add(a, uint32(av+8)))
	if hT == 0 {
		goto a3
	}
	hU = *(*int32)(unsafe.Add(a, uint32(av+12)))
	if hU == 0 {
		goto a4
	}
	dG = au + 4
	if dG != 2 {
		au = dG
		av = av + 16
		goto bb
	}
	goto j
l:
	if at == 0 {
		goto v
	}
	hm = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < hm {
		goto v
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = hn
	if hn != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
v:
	if am == 0 {
		goto w
	}
	ho = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < ho {
		goto w
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = hp
	if hp != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
w:
	if ap == 0 {
		goto x
	}
	hq = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < hq {
		goto x
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = hr
	if hr != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
x:
	if ar == 0 {
		goto y
	}
	hs = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < hs {
		goto y
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = ht
	if ht != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
y:
	if an == 0 {
		goto z
	}
	hu = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < hu {
		goto z
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = hv
	if hv != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
z:
	if aq == 0 {
		C = ao
		X = as
		goto k
	}
	hw = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < hw {
		C = ao
		X = as
		goto k
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = hx
	if hx != 0 {
		C = ao
		X = as
		goto k
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	C = ao
	X = as
	goto k
m:
	hk = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < hk {
		am = aD
		an = aE
		ao = aF
		ap = aG
		aq = aH
		ar = aI
		as = aK
		at = aL
		goto l
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = hl
	if hl != 0 {
		am = aD
		an = aE
		ao = aF
		ap = aG
		aq = aH
		ar = aI
		as = aK
		at = aL
		goto l
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	am = aD
	an = aE
	ao = aF
	ap = aG
	aq = aH
	ar = aI
	as = aK
	at = aL
	goto l
n:
	hj = m.G1
	Fn2460(m, hj+65035, cr, hj+2690)
	a = m.M
	aD = cq
	aE = cs
	aF = b
	aG = ct
	aH = cu
	aI = cv
	aJ = h
	aK = dO
	aL = d
	goto m
X:
	dv = 0
	cq = hg
	cr = hh
	cs = dv
	ct = hi
	cu = dv
	cv = dv
	goto n
Y:
	hg = he
	hh = hf
	hi = 0
	goto X
Z:
	he = 0
	hf = hd
	goto Y
a:
	hc = m.G1
	Fn2460(m, hc+65035, B, hc+2690)
	a = m.M
	du = 0
	if w == du {
		am = q
		an = r
		ao = s
		ap = t
		aq = u
		ar = v
		as = du
		at = x
		goto l
	}
	aD = q
	aE = r
	aF = s
	aG = t
	aH = u
	aI = v
	aJ = w
	aK = du
	aL = x
	goto m
aa:
	m.Env.X_Py_Dealloc(m, g8)
	a = m.M
	q = g2
	r = g3
	s = g4
	t = g5
	u = g6
	v = g7
	w = g9
	x = ha
	B = hb
	goto a
o:
	if aj == 0 {
		goto A
	}
	gW = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < gW {
		goto A
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = gX
	if gX != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
A:
	if al == 0 {
		goto B
	}
	gY = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < gY {
		goto B
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = gZ
	if gZ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
B:
	if ag == 0 {
		q = aa
		r = ab
		s = ac
		t = ad
		u = ae
		v = af
		w = ah
		x = ai
		B = ak
		goto a
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < g0 {
		q = aa
		r = ab
		s = ac
		t = ad
		u = ae
		v = af
		w = ah
		x = ai
		B = ak
		goto a
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = g1
	if g1 != 0 {
		q = aa
		r = ab
		s = ac
		t = ad
		u = ae
		v = af
		w = ah
		x = ai
		B = ak
		goto a
	}
	g2 = aa
	g3 = ab
	g4 = ac
	g5 = ad
	g6 = ae
	g7 = af
	g8 = ag
	g9 = ah
	ha = ai
	hb = ak
	goto aa
ab:
	gU = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < gU {
		aa = cd
		ab = ce
		ac = cf
		ad = cg
		ae = ch
		af = ci
		ag = cj
		ah = ck
		ai = cl
		aj = cm
		ak = cn
		al = co
		goto o
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = gV
	if gV != 0 {
		aa = cd
		ab = ce
		ac = cf
		ad = cg
		ae = ch
		af = ci
		ag = cj
		ah = ck
		ai = cl
		aj = cm
		ak = cn
		al = co
		goto o
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
	aa = cd
	ab = ce
	ac = cf
	ad = cg
	ae = ch
	af = ci
	ag = cj
	ah = ck
	ai = cl
	aj = cm
	ak = cn
	al = co
	goto o
p:
	if bA == 0 {
		aa = br
		ab = bs
		ac = b
		ad = bt
		ae = bu
		af = bv
		ag = bw
		ah = h
		ai = d
		aj = bx
		ak = by
		al = bz
		goto o
	}
	cd = br
	ce = bs
	cf = b
	cg = bt
	ch = bu
	ci = bv
	cj = bw
	ck = h
	cl = d
	cm = bx
	cn = by
	co = bz
	cp = bA
	goto ab
ac:
	gS = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < gS {
		br = b2
		bs = b4
		bt = b5
		bu = b6
		bv = b7
		bw = b8
		bx = b9
		by = ca
		bz = cb
		bA = cc
		goto p
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = gT
	if gT != 0 {
		br = b2
		bs = b4
		bt = b5
		bu = b6
		bv = b7
		bw = b8
		bx = b9
		by = ca
		bz = cb
		bA = cc
		goto p
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
	br = b2
	bs = b4
	bt = b5
	bu = b6
	bv = b7
	bw = b8
	bx = b9
	by = ca
	bz = cb
	bA = cc
	goto p
q:
	gQ = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < gQ {
		goto ad
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = gR
	if gR != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
ad:
	dt = 0
	if bi == dt {
		br = bh
		bs = bj
		bt = dt
		bu = bk
		bv = bl
		bw = bm
		bx = bn
		by = bo
		bz = bp
		bA = bq
		goto p
	}
	b2 = bh
	b3 = bi
	b4 = bj
	b5 = dt
	b6 = bk
	b7 = bl
	b8 = bm
	b9 = bn
	ca = bo
	cb = bp
	cc = bq
	goto ac
ae:
	ds = 0
	bh = gI
	bi = gJ
	bj = gK
	bk = gL
	bl = gM
	aC = gN
	bm = ds
	bn = ds
	bo = gO
	bp = ds
	bq = gP
	goto q
C:
	gI = dl
	gJ = dm
	gK = dn
	gL = do
	gM = dp
	gN = dq
	gO = dr
	gP = 0
	goto ae
r:
	dk = 0
	dl = bY
	dm = dk
	dn = dk
	do = dk
	dp = bZ
	dq = b0
	dr = b1
	goto C
af:
	bY = gF
	bZ = 0
	b0 = gG
	b1 = gH
	goto r
ag:
	bY = f
	bZ = 0
	b0 = i
	b1 = 1428
	goto r
ah:
	bY = f
	bZ = 0
	b0 = i
	b1 = 1430
	goto r
D:
	gC = *(*int32)(unsafe.Add(a, uint32(bd)))
	if gC <= 1073741823 {
		goto bh
	}
	q = a9
	r = ba
	s = b
	t = 0
	u = bb
	v = bc
	w = be
	x = bf
	B = bg
	goto a
E:
	aM = b + 68
	cJ = 0
	c = cJ
	j = cI
	bI = cJ
	bJ = cJ
b:
	if bH != 0 {
		goto bi
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	h4 = m.G37
	dU = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if h3 != h4 {
		goto bj
	}
	if dU <= j {
		goto s
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cK = *(*int32)(unsafe.Add(a, uint32(h5+j<<2)))
	dV = *(*int32)(unsafe.Add(a, uint32(cK)))
	if dV < 1073741824 {
		dX = dV
		cM = cK
		goto ai
	}
	cN = cK
aj:
	f = cN
	A = j + 1
bk:
	if c == 0 {
		goto F
	}
	gf = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gf {
		goto F
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gg
	if gg != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
F:
	gh = m.G1
	jk = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[21])))
	de = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[22])))
	jl = *(*int32)(unsafe.Add(a, uint32(de)+12))
	a5 = m.Env.X_PyDict_GetItem_KnownHash(m, jk, de, jl)
	a = m.M
	if a5 == 0 {
		goto bl
	}
	gi = *(*int32)(unsafe.Add(a, uint32(a5)))
	if gi < 1073741824 {
		goto bm
	}
	if f == a5 {
		c = f
		j = A
		bJ = 1
		goto b
	}
ak:
	gm = m.G1
	jq = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[21])))
	dh = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[23])))
	jr = *(*int32)(unsafe.Add(a, uint32(dh)+12))
	a7 = m.Env.X_PyDict_GetItem_KnownHash(m, jq, dh, jr)
	a = m.M
	if a7 == 0 {
		goto bn
	}
	gn = *(*int32)(unsafe.Add(a, uint32(a7)))
	if gn < 1073741824 {
		goto bo
	}
	if f == a7 {
		c = f
		j = A
		bI = 1
		goto b
	}
al:
	gs = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gs {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = gs + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	jw = m.G1
	jx = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	R = m.Env.PyObject_VectorcallMethod(m, jx, b+64, int32(-2147483646), int32(0))
	a = m.M
	gt = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gt {
		goto am
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gu
	if gu != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
am:
	gv = 1433
	gw = 0
	if R != 0 {
		goto bq
	}
	bY = f
	bZ = gw
	b0 = i
	b1 = gv
	goto r
a6:
	aw = 0
	a9 = aw
	ba = aw
	bb = aw
	bc = aw
	bd = k
	be = aw
	bf = aw
	bg = 1423
	goto D
a8:
	dO = 0
	d = m.Env.PyList_New(m, dO)
	a = m.M
	if d == 0 {
		hd = 1424
		goto Z
	}
	dP = *(*int32)(unsafe.Add(a, uint32(h)+4))
	h0 = m.G37
	if dP == h0 {
		goto br
	}
	h1 = m.G32
	if dP != h1 {
		goto bs
	}
br:
	dQ = 0
	dR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dR {
		cI = dQ
		i = h
		bH = dQ
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = dR + 1
	dS = 0
	cI = dS
	i = h
	bH = dS
	goto E
bs:
	bG = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if bG == 0 {
		hd = 1427
		goto Z
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	dT = *(*int32)(unsafe.Add(a, uint32(h2)+112))
	if dT != 0 {
		cI = -1
		i = bG
		bH = dT
		goto E
	}
	gF = 0
	gG = bG
	gH = 1427
	goto af
s:
	d0 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < d0 {
		goto an
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = d1
	if d1 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
an:
	bK = 0
	h9 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch h9 + 1 {
	case 0:
		q = c
		r = bK
		s = b
		t = bK
		u = bK
		v = bK
		w = h
		x = d
		B = 1439
		goto a
	case 1:
		goto bt
	case 2:
		goto bu
	default:
	}
	em = 0
	g = m.Env.PyList_New(m, em)
	a = m.M
	if g != 0 {
		goto bv
	}
	cU = 0
	q = c
	r = cU
	s = b
	t = em
	u = cU
	v = cU
	w = h
	x = d
	B = 1442
	goto a
bi:
	dY = m.T0[bH].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if dY != 0 {
		f = dY
		A = j
		goto bk
	}
	dZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if dZ == 0 {
		goto s
	}
	h6 = m.G27
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	h8 = Fn2484(m, dZ, h7)
	a = m.M
	if h8 != 0 {
		goto bw
	}
	gF = c
	gG = i
	gH = 1427
	goto af
ai:
	*(*int32)(unsafe.Add(a, uint32(cM))) = dX + 1
	cN = cM
	goto aj
bj:
	if dU <= j {
		goto s
	}
	cL = *(*int32)(unsafe.Add(a, uint32(i+16+j<<2)))
	dW = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < dW {
		cN = cL
		goto aj
	}
	dX = dW
	cM = cL
	goto ai
bw:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
ao:
	he = c
	hf = 1437
	goto Y
d:
	if bI != 0 {
		goto bx
	}
	Q = p
G:
	ge = *(*int32)(unsafe.Add(a, uint32(Q)))
	if ge <= 1073741823 {
		goto by
	}
	aD = c
	aE = U
	aF = b
	aG = Q
	aH = V
	aI = W
	aJ = h
	aK = Q
	aL = d
	goto m
ap:
	if bJ != 0 {
		goto bz
	}
	U = I
	V = J
	W = K
	p = z
	goto d
aq:
	fz = 0
	I = fz
	z = cT
	J = 0
	K = fz
	goto ap
bu:
	im = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cT = *(*int32)(unsafe.Add(a, uint32(im)))
	el = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < el {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = el + 1
	goto aq
bt:
	d2 = m.G1
	ia = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[21])))
	cO = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[25])))
	ib = *(*int32)(unsafe.Add(a, uint32(cO)+12))
	aN = m.Env.X_PyDict_GetItem_KnownHash(m, ia, cO, ib)
	a = m.M
	if aN == 0 {
		goto bA
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < d3 {
		D = aN
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = d3 + 1
	D = aN
ar:
	ig = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[26])))
	ih = *(*int32)(unsafe.Add(a, uint32(D)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(ih)+72))
	if d7 == 0 {
		goto bB
	}
	ii = m.T0[d7].(func(*base.Module, int32, int32) int32)(m, D, d6)
	a = m.M
	E = ii
bC:
	if E != 0 {
		goto bD
	}
	cP = 0
	a9 = c
	ba = cP
	bb = cP
	bc = cP
	bd = D
	be = h
	bf = d
	bg = 1437
	goto D
bA:
	d4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d4 == 0 {
		goto bE
	}
	ic = m.G17
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	ie = m.Env.PyErr_GivenExceptionMatches(m, d4, id)
	a = m.M
	if ie == 0 {
		goto ao
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bE:
	d5 = Fn2463(m, cO)
	a = m.M
	if d5 == 0 {
		goto ao
	}
	D = d5
	goto ar
bB:
	ij = m.Env.PyObject_GetAttr(m, D, d6)
	a = m.M
	E = ij
	goto bC
bD:
	d8 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < d8 {
		goto as
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = d9
	if d9 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
as:
	ik = *(*int32)(unsafe.Add(a, uint32(E)+4))
	il = m.G22
	if ik == il {
		goto bF
	}
	Z = E
	S = 0
	bL = -2147483648
	bM = aM
H:
	ee = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ee
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	ef = Fn2447(m, Z, bM, bL)
	a = m.M
	if S == ee {
		goto I
	}
	eg = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eg {
		goto I
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eh
	if eh != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
I:
	ei = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ei {
		goto at
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ej
	if ej != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
at:
	ek = 0
	if ef == ek {
		goto bG
	}
	cS = 0
	U = cS
	V = cS
	W = cS
	p = ef
	goto d
bF:
	aO = *(*int32)(unsafe.Add(a, uint32(E)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(E)+12))
	ea = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ea {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = ea + 1
bH:
	eb = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < eb {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = eb + 1
bI:
	cQ = 1
	cR = b + 64
	ec = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ec {
		Z = aO
		S = aP
		bL = cQ
		bM = cR
		goto H
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ed
	if ed != 0 {
		Z = aO
		S = aP
		bL = cQ
		bM = cR
		goto H
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	Z = aO
	S = aP
	bL = cQ
	bM = cR
	goto H
bG:
	hg = c
	hh = 1437
	hi = ek
	goto X
bv:
	cV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cV {
		eo = cV
		goto bJ
	}
	en = cV + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = en
	eo = en
bJ:
	in = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= in {
		goto bK
	}
	ep = 0
	bR = ep
	c3 = eo
	bS = ep
bL:
	if 1073741823 < c3 {
		goto au
	}
	ff = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ff
	if ff != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
au:
	fg = m.G1
	iN = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[21])))
	c4 = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[25])))
	iO = *(*int32)(unsafe.Add(a, uint32(c4)+12))
	aW = m.Env.X_PyDict_GetItem_KnownHash(m, iN, c4, iO)
	a = m.M
	if aW == 0 {
		goto bM
	}
	fh = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < fh {
		G = aW
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = fh + 1
	G = aW
av:
	iS = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[27])))
	iT = *(*int32)(unsafe.Add(a, uint32(G)+4))
	fl = *(*int32)(unsafe.Add(a, uint32(iT)+72))
	if fl == 0 {
		goto bN
	}
	iU = m.T0[fl].(func(*base.Module, int32, int32) int32)(m, G, fk)
	a = m.M
	H = iU
bO:
	if H != 0 {
		goto bP
	}
	a9 = c
	ba = bR
	bb = bS
	bc = g
	bd = G
	be = h
	bf = d
	bg = 1449
	goto D
e:
	dl = c
	dm = aY
	dn = e
	do = aZ
	dp = g
	dq = d
	dr = a0
	goto C
aw:
	aY = 0
	aZ = n
	a0 = 1444
	goto e
ax:
	bT = 0
	bh = c
	bi = bT
	bj = e
	bk = n
	bl = g
	aC = d
	bm = bT
	bn = l
	bo = 1444
	bp = bT
	bq = bT
	goto q
bK:
	bN = 0
	aQ = bN
	n = bN
	cW = bN
	eq = bN
bQ:
	io = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = *(*int32)(unsafe.Add(a, uint32(io+cW)))
	er = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < er {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = er + 1
bR:
	if aQ == 0 {
		goto J
	}
	es = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < es {
		goto J
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = et
	if et != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
J:
	eu = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[21])))
	cX = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[28])))
	iq = *(*int32)(unsafe.Add(a, uint32(cX)+12))
	aR = m.Env.X_PyDict_GetItem_KnownHash(m, ip, cX, iq)
	a = m.M
	if aR == 0 {
		goto bS
	}
	ev = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ev {
		l = aR
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = ev + 1
	l = aR
ay:
	ey = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[21])))
	cY = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[29])))
	iv = *(*int32)(unsafe.Add(a, uint32(cY)+12))
	aS = m.Env.X_PyDict_GetItem_KnownHash(m, iu, cY, iv)
	a = m.M
	if aS == 0 {
		goto bT
	}
	ez = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ez {
		T = aS
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = ez + 1
	T = aS
az:
	eC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eC {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = eC + 1
bU:
	bO = 1444
	aT = m.Env.PyDict_New(m)
	a = m.M
	if aT != 0 {
		goto bV
	}
	eD = 0
	bh = c
	bi = eD
	bj = e
	bk = n
	bl = g
	aC = d
	bm = e
	bn = l
	bo = bO
	bp = T
	bq = eD
	goto q
bW:
	iM = *(*int32)(unsafe.Add(a, uint32(d)))
	bR = e
	c3 = iM
	bS = F
	goto bL
bS:
	ew = m.Env.PyErr_Occurred(m)
	a = m.M
	if ew == 0 {
		goto bX
	}
	ir = m.G17
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	it = m.Env.PyErr_GivenExceptionMatches(m, ew, is)
	a = m.M
	if it == 0 {
		goto aw
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bX:
	ex = Fn2463(m, cX)
	a = m.M
	if ex == 0 {
		goto aw
	}
	l = ex
	goto ay
bT:
	eA = m.Env.PyErr_Occurred(m)
	a = m.M
	if eA == 0 {
		goto bY
	}
	iw = m.G17
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	iy = m.Env.PyErr_GivenExceptionMatches(m, eA, ix)
	a = m.M
	if iy == 0 {
		goto ax
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bY:
	eB = Fn2463(m, cY)
	a = m.M
	if eB == 0 {
		goto ax
	}
	T = eB
	goto az
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aT
	eE = m.G1
	iz = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = iz
	iA = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	aU = m.Env.PyObject_VectorcallMethod(m, iA, b+64, int32(-2147483645), int32(0))
	a = m.M
	eF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eF {
		goto aA
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eG
	if eG != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aA:
	eH = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eH {
		goto aB
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = eI
	if eI != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aB:
	if aU == 0 {
		cZ = 0
		bh = c
		bi = cZ
		bj = e
		bk = n
		bl = g
		aC = d
		bm = cZ
		bn = l
		bo = bO
		bp = T
		bq = cZ
		goto q
	}
	iB = *(*int32)(unsafe.Add(a, uint32(l)+4))
	iC = m.G22
	if iB == iC {
		goto bZ
	}
	eN = -2147483646
	ax = 0
	aV = l
	eO = aM
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ax
	y = Fn2447(m, aV, eO, eN)
	a = m.M
	if ax == 0 {
		goto K
	}
	eP = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < eP {
		goto K
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = eQ
	if eQ != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
K:
	eR = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eR {
		goto aC
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = eS
	if eS != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aC:
	eT = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < eT {
		goto aD
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = eU
	if eU != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
aD:
	eV = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < eV {
		goto aE
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = eW
	if eW != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
aE:
	ay = 0
	if y == ay {
		aY = ay
		aZ = n
		a0 = bO
		goto e
	}
	eX = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eX {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = eX + 1
b1:
	eY = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = iD
	iE = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = y
	F = m.Env.PyObject_VectorcallMethod(m, iE, b+64, int32(-2147483646), int32(0))
	a = m.M
	eZ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eZ {
		goto L
	}
	c2 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = c2
	if c2 != 0 {
		e1 = c2
		goto b2
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	e0 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < e0 {
		goto L
	}
	e1 = e0
b2:
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = e2
	if e2 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
L:
	if F == 0 {
		aY = ay
		aZ = n
		a0 = bO
		goto e
	}
	if n == 0 {
		goto M
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < e3 {
		goto M
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = e4
	if e4 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
M:
	iF = m.G5
	if F == iF {
		goto b3
	}
	e5 = 1446
	o = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if o != 0 {
		goto b4
	}
	aY = ay
	aZ = F
	a0 = e5
	goto e
bZ:
	c0 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	c1 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	eJ = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < eJ {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(c1))) = eJ + 1
b5:
	eK = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < eK {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(c0))) = eK + 1
b6:
	eL = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eL {
		goto aF
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eM
	if eM != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aF:
	eN = 3
	ax = c1
	aV = c0
	eO = b + 64
	goto b0
f:
	fe = eq + 1
	iL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if fe < iL {
		aQ = e
		n = F
		cW = cW + 4
		eq = fe
		goto bQ
	}
	goto bW
aG:
	fc = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fc {
		goto f
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fd
	if fd != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto f
b3:
	fa = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bQ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if fa <= bQ {
		goto aH
	}
	if bQ <= fa>>1 {
		goto aH
	}
	fb = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fb {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = fb + 1
b7:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bQ + 1
	iI = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(iI+bQ<<2))) = e
	goto f
b4:
	e6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < e6 {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = e6 + 1
b8:
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = e
	e7 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < e7 {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = e7 + 1
b9:
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = F
	e8 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bP = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if e8 <= bP {
		goto aI
	}
	if bP <= e8>>1 {
		goto aI
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < e9 {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = e9 + 1
ca:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bP + 1
	iG = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(iG+bP<<2))) = o
	goto aG
aI:
	iH = m.Env.PyList_Append(m, g, o)
	a = m.M
	if iH != -1 {
		goto aG
	}
	gI = c
	gJ = ay
	gK = e
	gL = F
	gM = g
	gN = d
	gO = e5
	gP = o
	goto ae
aH:
	iJ = m.Env.PyList_Append(m, g, e)
	a = m.M
	iK = m.G5
	if iJ != -1 {
		goto f
	}
	aY = ay
	aZ = iK
	a0 = 1448
	goto e
N:
	cq = c
	cr = 1449
	cs = bR
	ct = 0
	cu = bS
	cv = g
	goto n
bM:
	fi = m.Env.PyErr_Occurred(m)
	a = m.M
	if fi == 0 {
		goto cb
	}
	iP = m.G17
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	iR = m.Env.PyErr_GivenExceptionMatches(m, fi, iQ)
	a = m.M
	if iR == 0 {
		goto N
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cb:
	fj = Fn2463(m, c4)
	a = m.M
	if fj == 0 {
		goto N
	}
	G = fj
	goto av
bN:
	iV = m.Env.PyObject_GetAttr(m, G, fk)
	a = m.M
	H = iV
	goto bO
bP:
	fm = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fm {
		goto aJ
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fn
	if fn != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aJ:
	iW = *(*int32)(unsafe.Add(a, uint32(H)+4))
	iX = m.G22
	if iW == iX {
		goto cc
	}
	aX = H
	fs = -2147483647
	az = 0
	ft = aM
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = az
	fu = Fn2447(m, aX, ft, fs)
	a = m.M
	if az == 0 {
		goto O
	}
	fv = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < fv {
		goto O
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = fw
	if fw != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
O:
	fx = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fx {
		goto aK
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = fy
	if fy != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
aK:
	if fu == 0 {
		goto N
	}
	I = bR
	z = fu
	J = bS
	K = g
	goto ap
cc:
	c5 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	c6 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	fo = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < fo {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(c6))) = fo + 1
ce:
	fp = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < fp {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(c5))) = fp + 1
cf:
	fq = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fq {
		goto aL
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fr
	if fr != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aL:
	aX = c5
	fs = 2
	az = c6
	ft = b + 64
	goto cd
bz:
	fA = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[21])))
	c7 = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[25])))
	iZ = *(*int32)(unsafe.Add(a, uint32(c7)+12))
	a1 = m.Env.X_PyDict_GetItem_KnownHash(m, iY, c7, iZ)
	a = m.M
	if a1 == 0 {
		goto cg
	}
	fB = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fB {
		L = a1
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = fB + 1
	L = a1
aM:
	i3 = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[33])))
	i4 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	fF = *(*int32)(unsafe.Add(a, uint32(i4)+72))
	if fF == 0 {
		goto ch
	}
	i5 = m.T0[fF].(func(*base.Module, int32, int32) int32)(m, L, fE)
	a = m.M
	N = i5
ci:
	if N != 0 {
		goto cj
	}
	c8 = 0
	cd = c
	ce = I
	cf = b
	cg = z
	ch = J
	ci = K
	cj = c8
	ck = h
	cl = d
	cm = c8
	cn = 1452
	co = c8
	cp = L
	goto ab
cg:
	fC = m.Env.PyErr_Occurred(m)
	a = m.M
	if fC == 0 {
		goto aN
	}
	i0 = m.G17
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	i2 = m.Env.PyErr_GivenExceptionMatches(m, fC, i1)
	a = m.M
	if i2 != 0 {
		goto ck
	}
	q = c
	r = I
	s = b
	t = z
	u = J
	v = K
	w = h
	x = d
	B = 1452
	goto a
aN:
	fD = Fn2463(m, c7)
	a = m.M
	if fD != 0 {
		L = fD
		goto aM
	}
	q = c
	r = I
	s = b
	t = z
	u = J
	v = K
	w = h
	x = d
	B = 1452
	goto a
ck:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aN
ch:
	i6 = m.Env.PyObject_GetAttr(m, L, fE)
	a = m.M
	N = i6
	goto ci
cj:
	fG = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fG {
		goto aO
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fH
	if fH != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aO:
	i7 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	i8 = m.G22
	if i7 == i8 {
		goto cl
	}
	a2 = N
	fM = -2147483647
	fN = aM
	aA = 0
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aA
	bU = Fn2447(m, a2, fN, fM)
	a = m.M
	if aA == 0 {
		goto P
	}
	fO = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < fO {
		goto P
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = fP
	if fP != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
P:
	fQ = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < fQ {
		goto aP
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = fR
	if fR != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
aP:
	if bU != 0 {
		goto cn
	}
	cq = c
	cr = 1452
	cs = I
	ct = z
	cu = J
	cv = K
	goto n
cl:
	c9 = *(*int32)(unsafe.Add(a, uint32(N)+8))
	da = *(*int32)(unsafe.Add(a, uint32(N)+12))
	fI = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < fI {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(da))) = fI + 1
co:
	fJ = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < fJ {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = fJ + 1
cp:
	fK = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fK {
		goto aQ
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fL
	if fL != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aQ:
	a2 = c9
	fM = 2
	fN = b + 64
	aA = da
	goto cm
cn:
	fS = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fS {
		U = I
		V = J
		W = K
		p = bU
		goto d
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fT
	if fT != 0 {
		U = I
		V = J
		W = K
		p = bU
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	U = I
	V = J
	W = K
	p = bU
	goto d
Q:
	cq = c
	cr = 1454
	cs = U
	ct = p
	cu = V
	cv = W
	goto n
bx:
	fU = m.G1
	i9 = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[21])))
	db = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[25])))
	ja = *(*int32)(unsafe.Add(a, uint32(db)+12))
	a3 = m.Env.X_PyDict_GetItem_KnownHash(m, i9, db, ja)
	a = m.M
	if a3 == 0 {
		goto cq
	}
	fV = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < fV {
		O = a3
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = fV + 1
	O = a3
aR:
	je = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[34])))
	jf = *(*int32)(unsafe.Add(a, uint32(O)+4))
	fZ = *(*int32)(unsafe.Add(a, uint32(jf)+72))
	if fZ == 0 {
		goto cr
	}
	jg = m.T0[fZ].(func(*base.Module, int32, int32) int32)(m, O, fY)
	a = m.M
	P = jg
cs:
	if P != 0 {
		goto ct
	}
	bV = 0
	b2 = c
	b3 = O
	b4 = U
	b5 = p
	b6 = V
	b7 = W
	b8 = bV
	b9 = bV
	ca = 1454
	cb = bV
	cc = bV
	goto ac
cq:
	fW = m.Env.PyErr_Occurred(m)
	a = m.M
	if fW == 0 {
		goto cu
	}
	jb = m.G17
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	jd = m.Env.PyErr_GivenExceptionMatches(m, fW, jc)
	a = m.M
	if jd == 0 {
		goto Q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cu:
	fX = Fn2463(m, db)
	a = m.M
	if fX == 0 {
		goto Q
	}
	O = fX
	goto aR
cr:
	jh = m.Env.PyObject_GetAttr(m, O, fY)
	a = m.M
	P = jh
	goto cs
ct:
	f0 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < f0 {
		goto aS
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = f1
	if f1 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aS:
	ji = *(*int32)(unsafe.Add(a, uint32(P)+4))
	jj = m.G22
	if ji == jj {
		goto cv
	}
	aB = 0
	f6 = -2147483647
	f7 = aM
	a4 = P
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aB
	bW = Fn2447(m, a4, f7, f6)
	a = m.M
	if aB == 0 {
		goto R
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < f8 {
		goto R
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = f9
	if f9 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
R:
	ga = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < ga {
		goto aT
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = gb
	if gb != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
aT:
	if bW == 0 {
		goto Q
	}
	gc = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < gc {
		Q = bW
		goto G
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = gd
	if gd != 0 {
		Q = bW
		goto G
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	Q = bW
	goto G
cv:
	dc = *(*int32)(unsafe.Add(a, uint32(P)+8))
	dd = *(*int32)(unsafe.Add(a, uint32(P)+12))
	f2 = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < f2 {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(dd))) = f2 + 1
cx:
	f3 = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < f3 {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(dc))) = f3 + 1
cy:
	f4 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < f4 {
		goto aU
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = f5
	if f5 != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aU:
	aB = dd
	f6 = 2
	f7 = b + 64
	a4 = dc
	goto cw
by:
	*(*int32)(unsafe.Add(a, uint32(Q))) = ge + 1
	aD = c
	aE = U
	aF = b
	aG = Q
	aH = V
	aI = W
	aJ = h
	aK = Q
	aL = d
	goto m
aV:
	if 1073741823 < dg {
		goto aW
	}
	gl = dg + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = gl
	if gl != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
	if f == a6 {
		c = f
		j = A
		bJ = 1
		goto b
	}
	goto ak
bl:
	gk = m.Env.PyErr_Occurred(m)
	a = m.M
	if gk == 0 {
		goto cz
	}
	jm = m.G17
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	jo = m.Env.PyErr_GivenExceptionMatches(m, gk, jn)
	a = m.M
	if jo == 0 {
		goto ag
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cz:
	df = Fn2463(m, de)
	a = m.M
	if df == 0 {
		goto ag
	}
	jp = *(*int32)(unsafe.Add(a, uint32(df)))
	dg = jp
	a6 = df
	goto aV
bm:
	gj = gi + 1
	*(*int32)(unsafe.Add(a, uint32(a5))) = gj
	dg = gj
	a6 = a5
	goto aV
aW:
	if f == a6 {
		c = f
		j = A
		bJ = 1
		goto b
	}
	goto ak
aX:
	if 1073741823 < dj {
		goto aY
	}
	gr = dj + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = gr
	if gr != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
	if f == a8 {
		c = f
		j = A
		bI = 1
		goto b
	}
	goto al
bn:
	gq = m.Env.PyErr_Occurred(m)
	a = m.M
	if gq == 0 {
		goto cA
	}
	js = m.G17
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	ju = m.Env.PyErr_GivenExceptionMatches(m, gq, jt)
	a = m.M
	if ju == 0 {
		goto ah
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cA:
	di = Fn2463(m, dh)
	a = m.M
	if di == 0 {
		goto ah
	}
	jv = *(*int32)(unsafe.Add(a, uint32(di)))
	dj = jv
	a8 = di
	goto aX
bo:
	gp = gn + 1
	*(*int32)(unsafe.Add(a, uint32(a7))) = gp
	dj = gp
	a8 = a7
	goto aX
aY:
	if f == a8 {
		c = f
		j = A
		bI = 1
		goto b
	}
	goto al
bq:
	gx = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bX = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if gx <= bX {
		goto aZ
	}
	if bX <= gx>>1 {
		goto aZ
	}
	gy = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < gy {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = gy + 1
cB:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bX + 1
	jy = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(jy+bX<<2))) = R
cC:
	gA = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < gA {
		c = f
		j = A
		goto b
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = gB
	if gB != 0 {
		c = f
		j = A
		goto b
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	c = f
	j = A
	goto b
aZ:
	jz = m.Env.PyList_Append(m, d, R)
	a = m.M
	if jz != -1 {
		goto cC
	}
	gz = 0
	dl = f
	dm = R
	dn = gz
	do = gz
	dp = gw
	dq = i
	dr = gv
	goto C
bh:
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = gD
	gE = 0
	if gD != 0 {
		q = a9
		r = ba
		s = b
		t = gE
		u = bb
		v = bc
		w = be
		x = bf
		B = bg
		goto a
	}
	g2 = a9
	g3 = ba
	g4 = b
	g5 = gE
	g6 = bb
	g7 = bc
	g8 = bd
	g9 = be
	ha = bf
	hb = bg
	goto aa
}
func Fn2846(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ht, b, c0, hu, bd, c1, b0, c2, b1, c3, hv, hw, b2, c4, b3, c5 int32
	var be, hx, hy, hz, hA, hB, c6, b4, b5, c7, hC, c8, c9, b6, Z, aa int32
	var hD, hE, hF, hG, da, b7, bf, F, hH, hI, db, hJ, ab, dc, hK, hL int32
	var e, b8, aA, dd, de, d, b9, bg, aB, hM, hN, hO, hP, ca, df, G int32
	var dg, hQ, dh, hR, hS, hT, cb, di, dj, dk, hU, cc, hV, aC, dl, dm int32
	var hW, hX, hY, dn, p, hZ, do, h0, dp, h1, h2, f, bh, dq, dr, ds int32
	var h3, cd, h4, aD, dt, du, h5, h6, h7, dv, q, h8, h9, ce, cf, dw int32
	var dx, dy, dz, aE, dA, ac, dB, ia, ib, H, dC, dD, dE, dF, dG, ic int32
	var cg, id, aF, dH, dI, ie, ig, ih, dJ, r, ii, dK, ij, dL, ik, il int32
	var s, dM, dN, dO, im, in, ch, ci, dP, dQ, dR, dS, ad, aG, dT, dU int32
	var dV, ae, dW, dX, dY, dZ, d0, io, ip, cj, ck, d1, d2, d3, d4, af int32
	var I, d5, d6, d7, iq, J, d8, c, d9, ea, eb, ec, ed, ee, ef, eg int32
	var eh, ei, bi, ej, ek, el, em, cl, en, ir, cm, is, aH, eo, ep, it int32
	var iu, iv, eq, t, iw, er, ix, es, iy, iz, ag, cn, co, cp, cq, cr int32
	var et, eu, ev, ew, ex, iA, cs, iB, aI, ey, ez, iC, iD, iE, eA, u int32
	var iF, eB, iG, eC, iH, iI, ah, bj, eD, eE, eF, eG, eH, iJ, ct, iK int32
	var aJ, eI, eJ, iL, iM, iN, eK, v, iO, eL, iP, eM, iQ, iR, g, eN int32
	var eO, iS, eP, iT, eQ, iU, iV, K, iW, iX, cu, cv, eR, eS, eT, eU int32
	var eV, L, eW, ai, iY, N, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6 int32
	var cw, e7, e8, e9, fa, fb, iZ, i0, O, fc, i1, i2, aj, fd, fe, ff int32
	var fg, fh, cx, aK, h, fi, fj, i3, i4, i5, i6, w, i7, fk, i8, fl int32
	var i9, ja, i, jb, fm, fn, jc, fo, jd, fp, je, jf, x, jg, jh, ji int32
	var cy, cz, fq, fr, fs, ft, aL, fu, fv, P, jj, Q, fw, fx, fy, fz int32
	var fA, fB, fC, fD, jk, fE, jl, jm, jn, jo, jp, y, jq, fF, jr, fG int32
	var js, jt, j, ju, cA, fH, fI, jv, fJ, jw, fK, jx, jy, R, jz, jA int32
	var jB, cB, cC, fL, fM, fN, fO, fP, fQ, ak, bk, jC, S, fR, fS, fT int32
	var fU, fV, fW, fX, fY, cD, fZ, f0, f1, jD, jE, jF, jG, k, jH, f2 int32
	var bl, jI, jJ, jK, f3, z, f4, jL, jM, jN, f5, aM, f6, f7, jO, jP int32
	var cE, cF, f8, f9, ga, gb, aN, gc, cG, gd, aO, ge, gf, gg, gh, bm int32
	var cH, gi, gj, gk, aP, gl, cI, cJ, cK, gm, bn, bo, bp, bq, br, bs int32
	var gn, gp, gq, gr, gs, gt, gu, gv, gw, gx, gy, gz, gA, gB, gC, gD int32
	var bt, gE, gF, gG, gH, gI, gJ, gK, gL, gM, gN, gO, cL, cM, cN, cO int32
	var cP, cQ, cR, cS, cT, cU, gP, cV, cW, cX, gQ, gR, gS, gT, gU, gV int32
	var cY, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, gW, gX, bE, bF, T int32
	var bG, bH, bI, bJ, bK, bL, gY, gZ, bM, bN, bO, bP, bQ, bR, bS, bT int32
	var aQ, al, am, an, ao, ap, aq, ar, as, g0, g1, at, au, av, aw, ax int32
	var ay, az, aR, aS, aT, aU, aV, aW, aX, g2, g3, U, aY, aZ, a0, a1 int32
	var a2, g4, g5, a3, a4, a5, a6, a7, g6, g7, a8, bU, a9, ba, g8, cZ int32
	var g9, ha, l, n, o, hb, A, B, C, D, hc, hd, V, W, X, Y int32
	var he, hf, hg, hh, hi, hj, E, bV, hk, hl, bW, hm, hn, bb, bX, jQ int32
	var jR, jS, bY, ho, hp, bZ, hq, hr, hs, bc int32
	var jT int64
	_, _ = hz, jS
	ht = m.G0
	b = ht - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	c0 = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = hu
	jT = *(*int64)(unsafe.Add(a, uint32(c0)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = jT
	if l3 == 0 {
		goto E
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bd < 0 {
		goto d
	}
	if bd == 0 {
		goto E
	}
	c1 = l1 + l2<<2
	switch l2 {
	case 0:
		goto aM
	case 1:
		goto F
	case 2:
		goto aN
	default:
	}
aO:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	be = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = be + 64189
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = be + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = be + 21106
	hx = m.G13
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	hz = m.Env.PyErr_Format(m, hy, be+104387, b)
	a = m.M
e:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bZ == 0 {
		goto k
	}
	hq = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < hq {
		goto k
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = hr
	if hr != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
k:
	hs = m.G1
	Fn2460(m, hs+64138, 1927, hs+2690)
	a = m.M
	bc = 0
f:
	m.G0 = b + 96
	return bc
d:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bY == 0 {
		goto e
	}
	ho = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < ho {
		goto e
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = hp
	if hp != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	bX = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bX + 64189
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bX + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bX + 21106
	jQ = m.G13
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	jS = m.Env.PyErr_Format(m, jR, bX+104387, b+32)
	a = m.M
	goto d
aP:
	bb = Z + 2
	goto b
aQ:
	bb = Z + 3
	goto b
g:
	b7 = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(b)+68))
	F = *(*int32)(unsafe.Add(a, uint32(b)+64))
	hH = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = hH
	hI = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[38])))
	db = 1
	hJ = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[39])))
	ab = Fn2439(m, hI, b+80, db, hJ, db)
	a = m.M
	if ab != 0 {
		goto aR
	}
	dc = m.G1
	Fn2460(m, dc+64138, 1928, dc+2690)
	a = m.M
	E = 0
h:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bV == 0 {
		goto l
	}
	hk = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < hk {
		goto l
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = hl
	if hl != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
l:
	bW = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bW == 0 {
		bc = E
		goto f
	}
	hm = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < hm {
		bc = E
		goto f
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = hn
	if hn != 0 {
		bc = E
		goto f
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
	bc = E
	goto f
G:
	c6 = (2 - l2) & 3
	if c6 == 0 {
		b6 = l2
		goto aS
	}
	b4 = l2
	b5 = b + 64 + l2<<2
	c7 = c6
aT:
	hC = *(*int32)(unsafe.Add(a, uint32(b5)))
	if hC == 0 {
		bb = b4
		goto b
	}
	c8 = b4 + 1
	c9 = c7 + -1
	if c9 != 0 {
		b4 = c8
		b5 = b5 + 4
		c7 = c9
		goto aT
	}
	b6 = c8
aS:
	if uint32(l2+1) < 3 {
		goto g
	}
	Z = b6
	aa = b + 64 + b6<<2
aU:
	hD = *(*int32)(unsafe.Add(a, uint32(aa)))
	if hD == 0 {
		bb = Z
		goto b
	}
	hE = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	if hE != 0 {
		goto aV
	}
	bb = Z + 1
	goto b
aM:
	hA = m.G1
	hB = Fn2662(m, l3, c1, b+80, b+64, l2, bd, hA+64189)
	a = m.M
	if hB < 0 {
		goto d
	}
	goto G
E:
	if l2 != 2 {
		goto aO
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	c4 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < c4 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = c4 + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < c5 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = c5 + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b3
	goto g
F:
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < c3 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = c3 + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b1
	hv = m.G1
	hw = Fn2662(m, l3, c1, b+80, b+64, l2, bd, hv+64189)
	a = m.M
	if hw < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto G
aN:
	b0 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < c2 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = c2 + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b0
	goto F
aV:
	hF = *(*int32)(unsafe.Add(a, uint32(aa+8)))
	if hF == 0 {
		goto aP
	}
	hG = *(*int32)(unsafe.Add(a, uint32(aa+12)))
	if hG == 0 {
		goto aQ
	}
	da = Z + 4
	if da != 2 {
		Z = da
		aa = aa + 16
		goto aU
	}
	goto g
aR:
	hK = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[37])))
	e = Fn2440(m, ab, hL)
	a = m.M
	if e != 0 {
		goto a0
	}
	b8 = 0
	cn = ab
	co = b8
	cp = 1928
	cq = b8
	cr = b8
H:
	bn = cn
	bo = 0
	bp = co
	bq = cp
	br = cq
	bs = cr
m:
	gn = bn
	gp = bo
	gq = 0
	gr = bp
	gs = bq
	gt = br
	gu = bs
a1:
	gv = gn
	gw = 0
	gx = gp
	gy = gq
	gz = gr
	gA = gs
	gB = gt
	gC = gu
a2:
	gD = 0
	bt = gv
	gE = gw
	gF = gx
	gG = gy
	gH = gD
	gI = gD
	gJ = gz
	gK = gA
	gL = gB
	gM = gC
a3:
	gN = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < gN {
		goto I
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = gO
	if gO != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
I:
	cL = gE
	cM = gF
	cN = gG
	cO = gH
	cP = gI
	cQ = gJ
	cR = gK
	cS = gM
	cT = gL
a4:
	cU = 0
	if cM == cU {
		bE = cU
		bF = cL
		T = cN
		bG = cO
		bH = cP
		bI = cQ
		bJ = cR
		bK = cS
		bL = cT
		goto n
	}
	bu = cU
	bv = cL
	bw = cM
	bx = cN
	by = cO
	bz = cP
	bA = cQ
	bB = cR
	bC = cS
	bD = cT
a5:
	gW = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < gW {
		bE = bu
		bF = bv
		T = bx
		bG = by
		bH = bz
		bI = bA
		bJ = bB
		bK = bC
		bL = bD
		goto n
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = gX
	if gX != 0 {
		bE = bu
		bF = bv
		T = bx
		bG = by
		bH = bz
		bI = bA
		bJ = bB
		bK = bC
		bL = bD
		goto n
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
	bE = bu
	bF = bv
	T = bx
	bG = by
	bH = bz
	bI = bA
	bJ = bB
	bK = bC
	bL = bD
n:
	if T == 0 {
		goto o
	}
	gY = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < gY {
		goto o
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = gZ
	if gZ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
o:
	bM = bF
	bN = bE
	bO = bG
	bP = bH
	bQ = bI
	bR = bJ
	bS = bK
	bT = bL
J:
	if bM == 0 {
		at = bN
		au = bO
		av = bP
		aw = bQ
		ax = bR
		ay = bS
		az = bT
		goto i
	}
	al = bM
	am = bN
	an = bO
	ao = bP
	ap = bQ
	aq = bR
	ar = bS
	as = bT
p:
	g0 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < g0 {
		at = am
		au = an
		av = ao
		aw = ap
		ax = aq
		ay = ar
		az = as
		goto i
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = g1
	if g1 != 0 {
		at = am
		au = an
		av = ao
		aw = ap
		ax = aq
		ay = ar
		az = as
		goto i
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	at = am
	au = an
	av = ao
	aw = ap
	ax = aq
	ay = ar
	az = as
i:
	if au == 0 {
		U = at
		aY = av
		aZ = aw
		a0 = ax
		a1 = ay
		a2 = az
		goto q
	}
	aR = at
	aS = au
	aT = av
	aU = aw
	aV = ax
	aW = ay
	aX = az
K:
	g2 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < g2 {
		U = aR
		aY = aT
		aZ = aU
		a0 = aV
		a1 = aW
		a2 = aX
		goto q
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = g3
	if g3 != 0 {
		U = aR
		aY = aT
		aZ = aU
		a0 = aV
		a1 = aW
		a2 = aX
		goto q
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	U = aR
	aY = aT
	aZ = aU
	a0 = aV
	a1 = aW
	a2 = aX
q:
	if U == 0 {
		goto r
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < g4 {
		goto r
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = g5
	if g5 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
r:
	if aY == 0 {
		a8 = aZ
		bU = a0
		a9 = a1
		ba = a2
		goto s
	}
	a3 = aY
	a4 = aZ
	a5 = a0
	a6 = a1
	a7 = a2
L:
	g6 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < g6 {
		a8 = a4
		bU = a5
		a9 = a6
		ba = a7
		goto s
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = g7
	if g7 != 0 {
		a8 = a4
		bU = a5
		a9 = a6
		ba = a7
		goto s
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
	a8 = a4
	bU = a5
	a9 = a6
	ba = a7
s:
	g8 = m.G1
	Fn2460(m, g8+64138, bU, g8+2690)
	a = m.M
	cZ = 0
	if e == cZ {
		V = cZ
		W = a8
		X = a9
		Y = ba
		goto t
	}
	A = cZ
	B = a8
	C = a9
	D = ba
c:
	hc = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < hc {
		V = A
		W = B
		X = C
		Y = D
		goto t
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = hd
	if hd != 0 {
		V = A
		W = B
		X = C
		Y = D
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	V = A
	W = B
	X = C
	Y = D
t:
	if Y == 0 {
		goto u
	}
	he = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < he {
		goto u
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = hf
	if hf != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
u:
	if X == 0 {
		goto v
	}
	hg = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < hg {
		goto v
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = hh
	if hh != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
v:
	if W == 0 {
		E = V
		goto h
	}
	hi = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < hi {
		E = V
		goto h
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = hj
	if hj != 0 {
		E = V
		goto h
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	E = V
	goto h
a:
	hb = m.G1
	Fn2460(m, hb+64138, l, hb+2690)
	a = m.M
	A = 0
	B = n
	C = o
	D = d
	goto c
M:
	ha = 0
	l = g9
	n = ha
	o = ha
	goto a
N:
	g9 = 1931
	goto M
w:
	aQ = 0
	al = f
	am = aQ
	an = aQ
	ao = aQ
	ap = aQ
	aq = 1932
	ar = aQ
	as = d
	goto p
O:
	cY = 0
	bu = gQ
	bv = gR
	bw = gS
	bx = cY
	by = gT
	bz = gU
	bA = cY
	bB = gV
	bC = cY
	bD = d
	goto a5
x:
	gQ = cV
	gR = f
	gS = H
	gT = 0
	gU = cW
	gV = cX
	goto O
P:
	gP = 0
	cV = gP
	cW = gP
	cX = 1932
	goto x
j:
	l = 1934
	n = 0
	o = c
	goto a
a6:
	et = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < et {
		goto Q
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eu
	if eu != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
Q:
	ev = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ev {
		goto R
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ew
	if ew != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
R:
	if bf == ag {
		goto S
	}
	ex = m.G1
	iA = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[21])))
	cs = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[40])))
	iB = *(*int32)(unsafe.Add(a, uint32(cs)+12))
	aI = m.Env.X_PyDict_GetItem_KnownHash(m, iA, cs, iB)
	a = m.M
	if aI == 0 {
		goto a7
	}
	ey = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < ey {
		u = aI
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = ey + 1
	u = aI
T:
	iF = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[41])))
	iG = *(*int32)(unsafe.Add(a, uint32(u)+4))
	eC = *(*int32)(unsafe.Add(a, uint32(iG)+72))
	if eC == 0 {
		goto a8
	}
	iH = m.T0[eC].(func(*base.Module, int32, int32) int32)(m, u, eB)
	a = m.M
	ah = iH
a9:
	if ah != 0 {
		goto ba
	}
	bj = 0
	al = u
	am = bj
	an = bj
	ao = bj
	ap = bj
	aq = 1934
	ar = c
	as = d
	goto p
a0:
	aA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aA {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aA + 1
	if aA == 1073741823 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aA
	if aA != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	dd = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dd {
		goto U
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = de
	if de != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
U:
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == 0 {
		g9 = 1930
		goto M
	}
	b9 = 1930
	bg = 0
	aB = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[42])))
	hN = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[43])))
	hO = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[21])))
	hP = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[44])))
	ca = Fn2448(m, aB+682888, bg, hM, bg, hN, hO, hP)
	a = m.M
	if ca == 0 {
		df = 0
		cn = d
		co = df
		cp = b9
		cq = bg
		cr = df
		goto H
	}
	G = m.Env.PyList_New(m, int32(1))
	a = m.M
	if G == 0 {
		dg = 0
		bn = d
		bo = ca
		bp = dg
		bq = b9
		br = bg
		bs = dg
		goto m
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(G)+12))
	*(*int32)(unsafe.Add(a, uint32(hQ))) = ca
	dh = 0
	hR = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[45])))
	hT = m.Env.PyDict_SetItem(m, d, hS, G)
	a = m.M
	if !(dh <= hT) {
		cb = 0
		gn = d
		gp = cb
		gq = G
		gr = cb
		gs = b9
		gt = dh
		gu = cb
		goto a1
	}
	di = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < di {
		goto V
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dj
	if dj != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
V:
	dk = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[21])))
	cc = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[25])))
	hV = *(*int32)(unsafe.Add(a, uint32(cc)+12))
	aC = m.Env.X_PyDict_GetItem_KnownHash(m, hU, cc, hV)
	a = m.M
	if aC == 0 {
		goto bb
	}
	dl = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dl {
		p = aC
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = dl + 1
	p = aC
W:
	hZ = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[46])))
	h0 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(h0)+72))
	if dp == 0 {
		goto bc
	}
	h1 = m.T0[dp].(func(*base.Module, int32, int32) int32)(m, p, do)
	a = m.M
	f = h1
bd:
	if f != 0 {
		goto be
	}
	bh = 0
	gQ = bh
	gR = bh
	gS = p
	gT = bh
	gU = bh
	gV = 1931
	goto O
bb:
	dm = m.Env.PyErr_Occurred(m)
	a = m.M
	if dm == 0 {
		goto bf
	}
	hW = m.G17
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	hY = m.Env.PyErr_GivenExceptionMatches(m, dm, hX)
	a = m.M
	if hY == 0 {
		goto N
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bf:
	dn = Fn2463(m, cc)
	a = m.M
	if dn == 0 {
		goto N
	}
	p = dn
	goto W
bc:
	h2 = m.Env.PyObject_GetAttr(m, p, do)
	a = m.M
	f = h2
	goto bd
be:
	dq = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dq {
		goto X
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dr
	if dr != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
X:
	ds = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[21])))
	cd = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[47])))
	h4 = *(*int32)(unsafe.Add(a, uint32(cd)+12))
	aD = m.Env.X_PyDict_GetItem_KnownHash(m, h3, cd, h4)
	a = m.M
	if aD == 0 {
		goto bg
	}
	dt = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dt {
		q = aD
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = dt + 1
	q = aD
Y:
	h8 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	h9 = m.G22
	if h8 == h9 {
		goto bh
	}
	aE = q
	dA = b + 84
	ac = 0
	dB = -2147483647
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ac
	ia = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ib
	H = Fn2447(m, aE, dA, dB)
	a = m.M
	if ac == 0 {
		goto z
	}
	dC = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dC {
		goto z
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dD
	if dD != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
z:
	dE = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dE {
		goto Z
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dF
	if dF != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
Z:
	if H == 0 {
		goto w
	}
	dG = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[21])))
	cg = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[25])))
	id = *(*int32)(unsafe.Add(a, uint32(cg)+12))
	aF = m.Env.X_PyDict_GetItem_KnownHash(m, ic, cg, id)
	a = m.M
	if aF == 0 {
		goto bj
	}
	dH = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dH {
		r = aF
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = dH + 1
	r = aF
aa:
	ii = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[49])))
	ij = *(*int32)(unsafe.Add(a, uint32(r)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(ij)+72))
	if dL == 0 {
		goto bk
	}
	ik = m.T0[dL].(func(*base.Module, int32, int32) int32)(m, r, dK)
	a = m.M
	s = ik
bl:
	dM = 1932
	if s != 0 {
		goto bm
	}
	cV = r
	cW = 0
	cX = dM
	goto x
bg:
	du = m.Env.PyErr_Occurred(m)
	a = m.M
	if du == 0 {
		goto bn
	}
	h5 = m.G17
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	h7 = m.Env.PyErr_GivenExceptionMatches(m, du, h6)
	a = m.M
	if h7 == 0 {
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bn:
	dv = Fn2463(m, cd)
	a = m.M
	if dv == 0 {
		goto w
	}
	q = dv
	goto Y
bh:
	ce = *(*int32)(unsafe.Add(a, uint32(q)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(q)+12))
	dw = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < dw {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = dw + 1
bo:
	dx = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < dx {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = dx + 1
bp:
	dy = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dy {
		goto ab
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dz
	if dz != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ab:
	aE = ce
	dA = b + 80
	ac = cf
	dB = 2
	goto bi
bj:
	dI = m.Env.PyErr_Occurred(m)
	a = m.M
	if dI == 0 {
		goto bq
	}
	ie = m.G17
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	ih = m.Env.PyErr_GivenExceptionMatches(m, dI, ig)
	a = m.M
	if ih == 0 {
		goto P
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bq:
	dJ = Fn2463(m, cg)
	a = m.M
	if dJ == 0 {
		goto P
	}
	r = dJ
	goto aa
bk:
	il = m.Env.PyObject_GetAttr(m, r, dK)
	a = m.M
	s = il
	goto bl
bm:
	dN = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dN {
		goto ac
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dO
	if dO != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ac:
	im = *(*int32)(unsafe.Add(a, uint32(s)+4))
	in = m.G22
	if im == in {
		goto br
	}
	ad = 0
	aG = s
	dT = b + 84
	dU = -2147483648
bs:
	dV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dV
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ad
	ae = Fn2447(m, aG, dT, dU)
	a = m.M
	if ad == dV {
		goto A
	}
	dW = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dW {
		goto A
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dX
	if dX != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
A:
	dY = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dY {
		goto ad
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dZ
	if dZ != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
ad:
	if ae != 0 {
		goto bt
	}
	d0 = 0
	cV = d0
	cW = d0
	cX = dM
	goto x
br:
	ch = *(*int32)(unsafe.Add(a, uint32(s)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(s)+12))
	dP = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < dP {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = dP + 1
bu:
	dQ = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < dQ {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = dQ + 1
bv:
	dR = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dR {
		goto ae
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dS
	if dS != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ae:
	ad = ci
	aG = ch
	dT = b + 80
	dU = 1
	goto bs
bt:
	io = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ip = m.G22
	if io == ip {
		goto bw
	}
	af = f
	I = 0
	d5 = -2147483647
	d6 = b + 80 | 4
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ae
	d7 = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = iq
	J = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[51])))
	if J == 0 {
		ej = af
		ek = H
		el = I
		em = ae
		goto by
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < d8 {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = d8 + 1
bz:
	c = m.Env.PyObject_Vectorcall(m, af, d6, d5, J)
	a = m.M
	if I == 0 {
		goto B
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < d9 {
		goto B
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ea
	if ea != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
B:
	eb = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eb {
		goto af
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ec
	if ec != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
af:
	ed = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ed {
		goto ag
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ee
	if ee != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
ag:
	ef = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ef {
		goto ah
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eg
	if eg != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ah:
	eh = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < eh {
		goto ai
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ei
	if ei != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ai:
	if c != 0 {
		goto bA
	}
	bi = 0
	ej = bi
	ek = bi
	el = bi
	em = bi
by:
	cl = 0
	cL = ej
	cM = ek
	cN = el
	cO = em
	cP = cl
	cQ = cl
	cR = 1931
	cS = cl
	cT = d
	goto a4
bw:
	cj = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(f)+12))
	d1 = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < d1 {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = d1 + 1
bB:
	d2 = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < d2 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = d2 + 1
bC:
	d3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < d3 {
		goto aj
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = d4
	if d4 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aj:
	af = cj
	I = ck
	d5 = 2
	d6 = b + 80
	goto bx
bA:
	en = m.G1
	ir = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[21])))
	cm = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[52])))
	is = *(*int32)(unsafe.Add(a, uint32(cm)+12))
	aH = m.Env.X_PyDict_GetItem_KnownHash(m, ir, cm, is)
	a = m.M
	if aH == 0 {
		goto bD
	}
	eo = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eo {
		t = aH
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = eo + 1
	t = aH
ak:
	iw = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[41])))
	ix = *(*int32)(unsafe.Add(a, uint32(t)+4))
	es = *(*int32)(unsafe.Add(a, uint32(ix)+72))
	if es == 0 {
		goto bE
	}
	iy = m.T0[es].(func(*base.Module, int32, int32) int32)(m, t, er)
	a = m.M
	ag = iy
bF:
	if ag != 0 {
		goto a6
	}
	cn = t
	co = 0
	cp = 1934
	cq = d
	cr = c
	goto H
bD:
	ep = m.Env.PyErr_Occurred(m)
	a = m.M
	if ep == 0 {
		goto bG
	}
	it = m.G17
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	iv = m.Env.PyErr_GivenExceptionMatches(m, ep, iu)
	a = m.M
	if iv == 0 {
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bG:
	eq = Fn2463(m, cm)
	a = m.M
	if eq == 0 {
		goto j
	}
	t = eq
	goto ak
bE:
	iz = m.Env.PyObject_GetAttr(m, t, er)
	a = m.M
	ag = iz
	goto bF
al:
	l = 1936
	n = 0
	o = c
	goto a
C:
	gm = 0
	aR = gm
	aS = cI
	aT = gm
	aU = cJ
	aV = cK
	aW = c
	aX = d
	goto K
bH:
	fb = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fb {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = fb + 1
bI:
	iZ = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = iZ
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = F
	i0 = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[19])))
	if O != 0 {
		goto bJ
	}
	fh = F
bK:
	cx = 0
	at = cx
	au = fh
	av = cx
	aw = cx
	ax = 1940
	ay = c
	az = d
	goto i
S:
	eH = m.G1
	iJ = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[21])))
	ct = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[25])))
	iK = *(*int32)(unsafe.Add(a, uint32(ct)+12))
	aJ = m.Env.X_PyDict_GetItem_KnownHash(m, iJ, ct, iK)
	a = m.M
	if aJ == 0 {
		goto bL
	}
	eI = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < eI {
		v = aJ
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eI + 1
	v = aJ
am:
	iO = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[53])))
	iP = *(*int32)(unsafe.Add(a, uint32(v)+4))
	eM = *(*int32)(unsafe.Add(a, uint32(iP)+72))
	if eM == 0 {
		goto bM
	}
	iQ = m.T0[eM].(func(*base.Module, int32, int32) int32)(m, v, eL)
	a = m.M
	g = iQ
bN:
	if g != 0 {
		goto bO
	}
	a3 = v
	a4 = 0
	a5 = 1936
	a6 = c
	a7 = d
	goto L
a7:
	ez = m.Env.PyErr_Occurred(m)
	a = m.M
	if ez == 0 {
		goto bP
	}
	iC = m.G17
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	iE = m.Env.PyErr_GivenExceptionMatches(m, ez, iD)
	a = m.M
	if iE == 0 {
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bP:
	eA = Fn2463(m, cs)
	a = m.M
	if eA == 0 {
		goto j
	}
	u = eA
	goto T
a8:
	iI = m.Env.PyObject_GetAttr(m, u, eB)
	a = m.M
	ah = iI
	goto a9
ba:
	eD = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eD {
		goto an
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eE
	if eE != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
an:
	eF = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < eF {
		goto ao
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = eG
	if eG != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
ao:
	if bf != ah {
		goto bH
	}
	goto S
bL:
	eJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if eJ == 0 {
		goto bQ
	}
	iL = m.G17
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	iN = m.Env.PyErr_GivenExceptionMatches(m, eJ, iM)
	a = m.M
	if iN == 0 {
		goto al
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bQ:
	eK = Fn2463(m, ct)
	a = m.M
	if eK == 0 {
		goto al
	}
	v = eK
	goto am
bM:
	iR = m.Env.PyObject_GetAttr(m, v, eL)
	a = m.M
	g = iR
	goto bN
bO:
	eN = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eN {
		goto ap
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eO
	if eO != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ap:
	iS = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[54])))
	iT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eQ = *(*int32)(unsafe.Add(a, uint32(iT)+72))
	if eQ == 0 {
		goto bR
	}
	iU = m.T0[eQ].(func(*base.Module, int32, int32) int32)(m, e, eP)
	a = m.M
	K = iU
bS:
	if K != 0 {
		goto bT
	}
	cI = g
	cJ = 0
	cK = 1937
	goto C
bR:
	iV = m.Env.PyObject_GetAttr(m, e, eP)
	a = m.M
	K = iV
	goto bS
bT:
	iW = *(*int32)(unsafe.Add(a, uint32(g)+4))
	iX = m.G22
	if iW == iX {
		goto bU
	}
	eV = b + 80 | 4
	L = 0
	eW = -2147483647
	ai = g
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = L
	iY = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[55])))
	if N == 0 {
		e7 = L
		e8 = ai
		e9 = K
		goto bW
	}
	eX = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eX {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = eX + 1
bX:
	eY = m.Env.PyObject_Vectorcall(m, ai, eV, eW, N)
	a = m.M
	if L == 0 {
		goto D
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < eZ {
		goto D
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = e0
	if e0 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
D:
	e1 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < e1 {
		goto aq
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = e2
	if e2 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aq:
	e3 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < e3 {
		goto ar
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = e4
	if e4 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ar:
	e5 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < e5 {
		goto as
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = e6
	if e6 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
as:
	if eY != 0 {
		goto bY
	}
	cw = 0
	e7 = cw
	e8 = cw
	e9 = cw
bW:
	fa = 0
	bM = e7
	bN = fa
	bO = e8
	bP = e9
	bQ = fa
	bR = 1936
	bS = c
	bT = d
	goto J
bU:
	cu = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cv = *(*int32)(unsafe.Add(a, uint32(g)+12))
	eR = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < eR {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = eR + 1
bZ:
	eS = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < eS {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = eS + 1
b0:
	eT = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eT {
		goto at
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eU
	if eU != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
at:
	eV = b + 80
	L = cv
	eW = 2
	ai = cu
	goto bV
bY:
	A = eY
	B = 0
	C = c
	D = d
	goto c
b1:
	aK = 0
	h = Fn2657(m, aj, aK, aK)
	a = m.M
	if h != 0 {
		goto b2
	}
	bn = aj
	bo = aK
	bp = 0
	bq = 1943
	br = d
	bs = c
	goto m
bJ:
	fc = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fc {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = fc + 1
b3:
	i1 = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[20])))
	aj = m.Env.PyObject_VectorcallMethod(m, i2, b+80, int32(-2147483646), O)
	a = m.M
	fd = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fd {
		goto au
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fe
	if fe != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
au:
	ff = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ff {
		goto av
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fg
	if fg != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
av:
	if aj != 0 {
		goto b1
	}
	fh = 0
	goto bK
b2:
	fi = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < fi {
		goto aw
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = fj
	if fj != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aw:
	i3 = m.G25
	if h != i3 {
		goto b4
	}
	i4 = m.G1
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[25])))
	i6 = m.G25
	w = Fn2441(m, i5)
	a = m.M
	if w != 0 {
		goto b5
	}
	l = 1945
	n = i6
	o = c
	goto a
ax:
	bn = k
	bo = aK
	bp = h
	bq = f2
	br = d
	bs = c
	goto m
b6:
	gk = 1945
	aP = 0
	gl = m.G25
	if aL == aP {
		aR = aP
		aS = x
		aT = P
		aU = gl
		aV = gk
		aW = c
		aX = d
		goto K
	}
	bt = aL
	gE = aP
	gF = aP
	gG = aP
	gH = x
	gI = P
	gJ = gl
	gK = gk
	gL = d
	gM = c
	goto a3
b4:
	jm = m.G39
	if h != jm {
		goto b7
	}
	jn = m.G1
	jo = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[25])))
	jp = m.G39
	y = Fn2441(m, jo)
	a = m.M
	if y != 0 {
		goto b8
	}
	l = 1949
	n = jp
	o = c
	goto a
b5:
	i7 = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[53])))
	i8 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	fl = *(*int32)(unsafe.Add(a, uint32(i8)+72))
	if fl == 0 {
		goto b9
	}
	i9 = m.T0[fl].(func(*base.Module, int32, int32) int32)(m, w, fk)
	a = m.M
	i = i9
ca:
	jb = m.G25
	if i != 0 {
		goto cb
	}
	cI = w
	cJ = jb
	cK = 1945
	goto C
b9:
	ja = m.Env.PyObject_GetAttr(m, w, fk)
	a = m.M
	i = ja
	goto ca
cb:
	fm = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fm {
		goto ay
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fn
	if fn != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ay:
	jc = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[56])))
	jd = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fp = *(*int32)(unsafe.Add(a, uint32(jd)+72))
	if fp == 0 {
		goto cc
	}
	je = m.T0[fp].(func(*base.Module, int32, int32) int32)(m, e, fo)
	a = m.M
	x = je
cd:
	jg = m.G25
	if x != 0 {
		goto ce
	}
	a3 = i
	a4 = jg
	a5 = 1946
	a6 = c
	a7 = d
	goto L
cc:
	jf = m.Env.PyObject_GetAttr(m, e, fo)
	a = m.M
	x = jf
	goto cd
ce:
	jh = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ji = m.G22
	if jh == ji {
		goto cf
	}
	aL = 0
	fu = -2147483647
	fv = b + 80 | 4
	P = i
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aL
	jj = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[55])))
	if Q == 0 {
		goto b6
	}
	fw = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fw {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = fw + 1
ch:
	fx = m.Env.PyObject_Vectorcall(m, P, fv, fu, Q)
	a = m.M
	Fn2410(m, aL)
	a = m.M
	fy = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fy {
		goto az
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fz
	if fz != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
az:
	fA = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fA {
		goto aA
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fB
	if fB != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aA:
	fC = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fC {
		goto aB
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fD
	if fD != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aB:
	jk = m.G25
	if fx != 0 {
		A = fx
		B = jk
		C = c
		D = d
		goto c
	}
	fE = m.G1
	Fn2460(m, fE+64138, 1945, fE+2690)
	a = m.M
	jl = m.G25
	A = 0
	B = jl
	C = c
	D = d
	goto c
cf:
	cy = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(i)+12))
	fq = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < fq {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = fq + 1
ci:
	fr = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < fr {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = fr + 1
cj:
	fs = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fs {
		goto aC
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ft
	if ft != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aC:
	aL = cz
	fu = 2
	fv = b + 80
	P = cy
	goto cg
b7:
	jF = m.G1
	jG = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[57])))
	k = Fn2441(m, jG)
	a = m.M
	if k != 0 {
		goto ck
	}
	l = 1953
	n = h
	o = c
	goto a
b8:
	jq = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[53])))
	jr = *(*int32)(unsafe.Add(a, uint32(y)+4))
	fG = *(*int32)(unsafe.Add(a, uint32(jr)+72))
	if fG == 0 {
		goto cl
	}
	js = m.T0[fG].(func(*base.Module, int32, int32) int32)(m, y, fF)
	a = m.M
	j = js
cm:
	ju = m.G39
	if j != 0 {
		goto cn
	}
	cA = 0
	al = y
	am = cA
	an = cA
	ao = cA
	ap = ju
	aq = 1949
	ar = c
	as = d
	goto p
cl:
	jt = m.Env.PyObject_GetAttr(m, y, fF)
	a = m.M
	j = jt
	goto cm
cn:
	fH = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fH {
		goto aD
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fI
	if fI != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aD:
	jv = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[58])))
	jw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fK = *(*int32)(unsafe.Add(a, uint32(jw)+72))
	if fK == 0 {
		goto co
	}
	jx = m.T0[fK].(func(*base.Module, int32, int32) int32)(m, e, fJ)
	a = m.M
	R = jx
cp:
	jz = m.G39
	if R != 0 {
		goto cq
	}
	cI = j
	cJ = jz
	cK = 1950
	goto C
co:
	jy = m.Env.PyObject_GetAttr(m, e, fJ)
	a = m.M
	R = jy
	goto cp
cq:
	jA = *(*int32)(unsafe.Add(a, uint32(j)+4))
	jB = m.G22
	if jA == jB {
		goto cr
	}
	fP = b + 80 | 4
	fQ = -2147483647
	ak = j
	bk = 0
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bk
	jC = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[55])))
	if S == 0 {
		fZ = R
		f0 = ak
		f1 = bk
		goto ct
	}
	fR = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fR {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = fR + 1
cu:
	fS = m.Env.PyObject_Vectorcall(m, ak, fP, fQ, S)
	a = m.M
	Fn2410(m, bk)
	a = m.M
	fT = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fT {
		goto aE
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fU
	if fU != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aE:
	fV = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fV {
		goto aF
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fW
	if fW != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aF:
	fX = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < fX {
		goto aG
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = fY
	if fY != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aG:
	if fS != 0 {
		goto cv
	}
	cD = 0
	fZ = cD
	f0 = cD
	f1 = cD
ct:
	jD = m.G39
	bM = fZ
	bN = 0
	bO = f0
	bP = f1
	bQ = jD
	bR = 1949
	bS = c
	bT = d
	goto J
cr:
	cB = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(j)+12))
	fL = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < fL {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = fL + 1
cw:
	fM = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < fM {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = fM + 1
cx:
	fN = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fN {
		goto aH
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fO
	if fO != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aH:
	fP = b + 80
	fQ = 2
	ak = cB
	bk = cC
	goto cs
cv:
	jE = m.G39
	A = fS
	B = jE
	C = c
	D = d
	goto c
ck:
	jH = m.G1
	f2 = 1953
	bl = m.Env.PyObject_Repr(m, bf)
	a = m.M
	if bl == 0 {
		goto ax
	}
	jI = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[59])))
	jJ = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	jK = m.G25
	if jJ == jK {
		z = bl
		goto cy
	}
	f3 = Fn2783(m, bl, jI)
	a = m.M
	if f3 == 0 {
		goto ax
	}
	z = f3
cy:
	f4 = m.G1
	jL = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = jL
	jM = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = jM
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z
	jN = *(*int32)(unsafe.Add(a, uint32(z)+8))
	f5 = *(*int32)(unsafe.Add(a, uint32(z)+16))
	aM = Fn2671(m, b+80, 3, jN+45, f5<<25>>31+int32(uint32(f5)>>2)&7)
	a = m.M
	if aM == 0 {
		gv = k
		gw = z
		gx = aK
		gy = 0
		gz = h
		gA = f2
		gB = d
		gC = c
		goto a2
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < f6 {
		goto aI
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = f7
	if f7 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aI:
	jO = *(*int32)(unsafe.Add(a, uint32(k)+4))
	jP = m.G22
	if jO == jP {
		goto cz
	}
	aN = k
	gc = b + 76
	cG = 0
	gd = -2147483647
cA:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cG
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aM
	aO = Fn2447(m, aN, gc, gd)
	a = m.M
	Fn2410(m, cG)
	a = m.M
	ge = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < ge {
		goto aJ
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = gf
	if gf != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aJ:
	gg = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < gg {
		goto aK
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = gh
	if gh != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
aK:
	bm = 1953
	if aO == 0 {
		l = bm
		n = h
		o = c
		goto a
	}
	cH = 0
	Fn2495(m, aO, cH, cH, cH)
	a = m.M
	gi = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < gi {
		l = bm
		n = h
		o = c
		goto a
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = gj
	if gj != 0 {
		l = bm
		n = h
		o = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	l = bm
	n = h
	o = c
	goto a
cz:
	cE = *(*int32)(unsafe.Add(a, uint32(k)+8))
	cF = *(*int32)(unsafe.Add(a, uint32(k)+12))
	f8 = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < f8 {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = f8 + 1
cB:
	f9 = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < f9 {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = f9 + 1
cC:
	ga = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ga {
		goto aL
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gb
	if gb != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aL:
	aN = cE
	gc = b + 72
	cG = cF
	gd = 2
	goto cA
}
func Fn4004(m *base.Module, l0 int32) int32 {
	a := m.M
	var eQ, e, eR, bt, eS, eT, eU, bu, bv, aC, aQ, bw, bx, by, bz, bA int32
	var bB, aR, eV, eW, eX, eY, aS, bC, aT, bD, eZ, bE, aU, e0, bF, e1 int32
	var bG, bH, bI, bJ, bK, bL, bM, aV, o, ag, bN, bO, aW, e2, e3, O int32
	var aD, G, e4, e5, bP, bQ, e6, bR, bS, aX, ah, e7, e8, aY, aE, aZ int32
	var a0, aF, aG, a1, aH, a2, a3, e9, fa, bT, bU, aI, fb, aJ, bV, bW int32
	var fc, bX, bY, fd, H, bZ, fe, b0, ff, b1, fg, b2, fh, b3, fi, b4 int32
	var fj, b5, b6, b7, a4, a5, a6, fk, fl, fm, b8, fn, b9, fo, ca, fp int32
	var fq, cb, ai, cc, cd, ce, cf, fr, fs, cg, ft, fu, fv, fw, a7, fx int32
	var fy, fz, fA, a8, fB, fC, ch, fD, fE, fF, fG, fH, fI, fJ, P, fK int32
	var fL, aK, Q, ci, cj, fM, fN, fO, ck, cl, cm, fP, a9, fQ, I, cn int32
	var fR, co, R, fS, fT, fU, cp, cq, cr, cs, aj, fV, fW, fX, ba, fY int32
	var i, ak, ct, cu, cv, cw, y, cx, S, fZ, f0, f1, cy, cz, T, f2 int32
	var f3, f4, cA, cB, U, f5, f6, f7, cC, cD, V, f8, f9, ga, cE, cF int32
	var W, gb, gc, gd, cG, cH, cI, cJ, bb, ge, gf, bc, gg, z, cK, cL int32
	var aL, cM, X, gh, gi, gj, cN, cO, Y, gk, gl, gm, cP, cQ, cR, cS int32
	var bd, gn, gp, cT, gq, J, cU, gr, cV, Z, gs, gt, gu, cW, cX, cY int32
	var cZ, be, gv, gw, c0, gx, K, c1, gy, c2, aa, gz, gA, gB, c3, c4 int32
	var c5, c6, bf, gC, gD, c7, gE, L, c8, gF, c9, ab, gG, gH, gI, da int32
	var db, dc, dd, gJ, gK, A, gL, gM, gN, gO, de, df, dg, dh, di, dj int32
	var gP, bg, gQ, N, dk, gR, dl, ac, gS, gT, gU, dm, dn, do, dp, v int32
	var dq, bh, dr, gV, gW, gX, ds, gY, gZ, g0, al, g1, g2, g3, g4, C int32
	var g5, am, dt, du, g6, g7, g8, dv, dw, p, dx, aM, dy, g9, ha, hb int32
	var dz, dA, hc, hd, he, bi, dB, hf, hg, hh, an, hi, hj, hk, hl, B int32
	var hm, hn, bj, dC, ao, dD, dE, ho, hp, hq, dF, dG, q, dH, aN, dI int32
	var hr, hs, ht, dJ, dK, hu, hv, hw, dL, hx, hy, hz, ap, hA, hB, hC int32
	var hD, D, hE, aq, dM, dN, hF, hG, hH, dO, dP, dQ, hI, hJ, ar, hK int32
	var hL, ad, dR, dS, dT, dU, hM, hN, hO, dV, dW, l, dX, ae, dY, hP int32
	var hQ, hR, dZ, d0, hS, hT, hU, d1, hV, hW, hX, as, hY, hZ, h0, h1 int32
	var r, h2, h3, h4, d2, d3, h5, h6, d4, h7, h8, at, d5, h9, ia, ib int32
	var d6, d7, n, aO, d8, ic, id, ie, d9, ig, ih, ii, ea, ij, ik, il int32
	var au, im, in, io, ip, s, iq, ir, is, eb, ec, bk, it, iu, ed, iv int32
	var iw, av, ee, ef, ix, iy, iz, eg, eh, w, ei, bl, ej, iA, iB, iC int32
	var ek, iD, iE, iF, aw, iG, iH, iI, iJ, E, iK, ax, el, iL, iM, iN int32
	var em, en, x, bm, eo, iO, iP, iQ, ep, iR, iS, iT, ay, iU, iV, iW int32
	var iX, F, iY, az, eq, er, iZ, i0, i1, es, et, af, eu, ev, i2, i3 int32
	var i4, ew, ex, d, f, g, ey, ez, aA, aB, j, k, h, eA, eB, t int32
	var u, eC, eD, eE, bn, bo, eF, eG, i5, i6, i7, bp, bq, eH, eI, eJ int32
	var eK, b, c, i8, eL, i9, ja, br, eM, aP, jb, eN, eO, jc, jd, je int32
	var jf, jg, jh, eP, bs int32
	var ji int64
	_, _, _, _, _, _, _, _ = eZ, g5, hm, hE, h2, iq, iK, iY
	eQ = m.G0
	e = eQ - 256
	m.G0 = e
	eR = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[62])))
	if bt == 0 {
		goto ad
	}
	if bt != l0 {
		goto ae
	}
	bs = 0
q:
	m.G0 = e + 256
	return bs
ad:
	bu = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < bu {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bu + 1
af:
	bv = m.G1
	*(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[62]))) = l0
	aC = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[63]))) = aC
	aQ = 0
	if aC != 0 {
		goto ag
	}
	b = aQ
	c = 1
a:
	i8 = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[62])))
	if eL == 0 {
		goto ah
	}
	i9 = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[63])))
	if b^1|base.B2i32(ja == 0) != 0 {
		aP = eL
		goto ai
	}
	br = m.G1
	Fn4018(m, br+16953, c, br+1372)
	a = m.M
	eM = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[62])))
	if eM == 0 {
		goto f
	}
	aP = eM
ai:
	jb = m.G1
	*(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[62]))) = 0
	eN = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eN {
		goto f
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = eO
	if eO != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
f:
	jg = m.G1
	jh = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[62])))
	if jh != 0 {
		goto aj
	}
	eP = -1
ak:
	bs = eP
	goto q
ae:
	eS = m.G1
	eT = m.G6
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	m.Env.PyErr_SetString(m, eU, eS+101084)
	a = m.M
	bs = -1
	goto q
ag:
	bw = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bw {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bw + 1
al:
	bx = m.G1
	by = m.Env.PyImport_AddModuleRef(m, bx+14628)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[64]))) = by
	if by == 0 {
		b = aQ
		c = 1
		goto a
	}
	bz = m.G1
	bA = m.Env.PyImport_AddModuleRef(m, bz+50455)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[65]))) = bA
	if bA == 0 {
		b = aQ
		c = 1
		goto a
	}
	bB = 0
	aR = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[62])))
	eW = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[64])))
	eX = m.Env.PyObject_SetAttrString(m, eV, aR+79008, eW)
	a = m.M
	if !(bB <= eX) {
		b = bB
		c = 1
		goto a
	}
	eY = m.G7
	aS = *(*int32)(unsafe.Add(a, uint32(eY)))
	if aS&-65536 == 51314688 {
		goto am
	}
	bC = 16
	*(*int32)(unsafe.Add(a, uint32(e+32))) = int32(uint32(aS) >> 24)
	*(*int32)(unsafe.Add(a, uint32(e+36))) = int32(uint32(aS)>>(uint(bC)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 64424509443
	aT = m.G1
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aT + 16958
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = aT + 43003
	bD = e + 48
	eZ = m.Env.PyOS_snprintf(m, bD, int32(200), aT+57353, e+bC)
	a = m.M
	bE = 1
	aU = 0
	e0 = m.Env.PyErr_WarnEx(m, aU, bD, bE)
	a = m.M
	if e0 < aU {
		b = aU
		c = bE
		goto a
	}
am:
	bF = 0
	e1 = m.G1
	bG = m.Env.PyTuple_New(m, bF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[66]))) = bG
	if bG == 0 {
		b = bF
		c = 1
		goto a
	}
	bH = 0
	bI = m.G1
	bJ = m.Env.PyBytes_FromStringAndSize(m, bI+104795, bH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[67]))) = bJ
	if bJ == 0 {
		b = bH
		c = 1
		goto a
	}
	bK = 0
	bL = m.G1
	bM = m.Env.PyUnicode_FromStringAndSize(m, bL+104795, bK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[68]))) = bM
	if bM == 0 {
		b = bK
		c = 1
		goto a
	}
	aV = 0
	o = m.Env.PyBytes_FromStringAndSize(m, aV, int32(1760))
	a = m.M
	if o == aV {
		b = aV
		c = 1
		goto a
	}
	ag = o + 16
	bN = 0
	bO = bN
	aW = bN
an:
	e2 = m.G1
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(e2+309344+aW))))
	O = bO
	aD = e3 | 65280
	G = aW + 1
ao:
	if aD&1 == 0 {
		goto ap
	}
	e4 = m.G1
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(e4+309344+G))))
	*(*uint8)(unsafe.Add(a, uint32(ag+O))) = uint8(e5)
	bP = 1
	aF = O + bP
	aG = G + bP
aq:
	if 1760 <= uint32(aF) {
		goto ar
	}
	if aD&512 == 0 {
		bO = aF
		aW = aG
		goto an
	}
	O = aF
	aD = int32(uint32(aD) >> 1)
	G = aG
	goto ao
ar:
	if aG != 1258 {
		goto as
	}
	a1 = 0
	aH = a1
	a2 = a1
	a3 = a1
at:
	e9 = m.G1
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(e9+308976+aH))))
	bT = fa & 63
	bU = 0
	aI = m.Env.PyUnicode_DecodeUTF8(m, ag+a2, bT, bU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = aI
	if aI == bU {
		aJ = aI
		goto r
	}
	if uint32(a3) < 27 {
		aJ = aI
		goto r
	}
	m.Env.PyUnicode_InternInPlace(m, e+48)
	a = m.M
	fb = *(*int32)(unsafe.Add(a, uint32(e)+48))
	aJ = fb
r:
	if aJ != 0 {
		goto au
	}
	bV = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bV {
		goto s
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bW
	if bW != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
s:
	b = 0
	c = 1
	goto a
ap:
	bQ = G + 2
	e6 = m.G1
	bR = e6 + 309344 + G
	bS = int32(*(*int8)(unsafe.Add(a, uint32(bR))))
	aX = bS & 255
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(bR+1))))
	if bS <= -1 {
		goto av
	}
	aY = bQ
	aE = ah
	aZ = aX
t:
	a0 = aE + 3
	if a0 == 0 {
		goto aw
	}
	base.MemoryCopy(m, ag+O, ag+(O-(aZ+aE))+-3, a0)
aw:
	aF = a0 + O
	aG = aY
	goto aq
av:
	if !(base.I32_extend8_s(ah) < 0) {
		aY = bQ
		aE = ah & 31
		aZ = ah<<2&384 + aX
		goto t
	}
	e7 = m.G1
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(e7+309344+G+2))))
	aY = G + 3
	aE = e8
	aZ = ah<<7&16256 + aX
	goto t
u:
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	b = eJ
	c = eK
	goto a
as:
	i5 = m.G1
	i6 = m.G6
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	m.Env.PyErr_SetString(m, i7, i5+56996)
	a = m.M
	bp = 1
	bq = 0
	eH = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eH {
		b = bq
		c = bp
		goto a
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eI
	if eI != 0 {
		b = bq
		c = bp
		goto a
	}
	eJ = bq
	eK = bp
	goto u
ax:
	fd = m.G1
	H = ag + bX
	bZ = m.Env.PyBytes_FromStringAndSize(m, H, int32(108))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[69]))) = bZ
	if bZ == 0 {
		goto g
	}
	fe = m.G1
	b0 = m.Env.PyBytes_FromStringAndSize(m, H+108, int32(172))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[70]))) = b0
	if b0 == 0 {
		goto g
	}
	ff = m.G1
	b1 = m.Env.PyBytes_FromStringAndSize(m, H+280, int32(63))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[71]))) = b1
	if b1 == 0 {
		goto g
	}
	fg = m.G1
	b2 = m.Env.PyBytes_FromStringAndSize(m, H+343, int32(91))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[72]))) = b2
	if b2 == 0 {
		goto g
	}
	fh = m.G1
	b3 = m.Env.PyBytes_FromStringAndSize(m, H+434, int32(160))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[73]))) = b3
	if b3 == 0 {
		goto g
	}
	fi = m.G1
	b4 = m.Env.PyBytes_FromStringAndSize(m, H+594, int32(72))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[74]))) = b4
	if b4 == 0 {
		goto g
	}
	fj = m.G1
	b5 = m.Env.PyBytes_FromStringAndSize(m, H+666, int32(120))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[75]))) = b5
	if b5 == 0 {
		goto g
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b6 {
		goto v
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b7
	if b7 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
v:
	a4 = 128
ay:
	a5 = 1
	a6 = 0
	fk = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(fk+822852+a4)))
	fm = m.Env.PyObject_Hash(m, fl)
	a = m.M
	if fm == -1 {
		b = a6
		c = a5
		goto a
	}
	b8 = a4 + 4
	if b8 != 516 {
		a4 = b8
		goto ay
	}
	fn = m.G1
	b9 = m.Env.PyLong_FromLong(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[76]))) = b9
	if b9 == 0 {
		b = a6
		c = a5
		goto a
	}
	fo = m.G1
	ca = m.Env.PyLong_FromLong(m, int32(15))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[77]))) = ca
	if ca == 0 {
		b = a6
		c = a5
		goto a
	}
	fp = m.Env.PyErr_Occurred(m)
	a = m.M
	if fp != 0 {
		goto d
	}
	fq = m.G8
	*(*int32)(unsafe.Add(a, uint32(e))) = fq
	cb = 1
	ai = m.Env.PyTuple_Pack(m, cb, e)
	a = m.M
	if ai == 0 {
		goto az
	}
	cc = m.G1
	cd = Fn4005(m, 0, cc+699056, ai)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[78]))) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ce {
		cg = cd
		goto aA
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cf
	if cf != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aB:
	fr = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[78])))
	cg = fs
aA:
	if cg != 0 {
		goto w
	}
az:
	ft = m.Env.PyErr_Occurred(m)
	a = m.M
	if ft == 0 {
		goto w
	}
	b = cb
	c = 1
	goto a
au:
	fc = m.G1
	*(*int32)(unsafe.Add(a, uint32(fc+822852+aH+128))) = aJ
	bX = a2 + bT
	bY = a3 + 1
	if bY != 90 {
		aH = aH + 4
		a2 = bX
		a3 = bY
		goto at
	}
	goto ax
g:
	bn = 1
	bo = 0
	eF = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eF {
		b = bo
		c = bn
		goto a
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eG
	if eG == 0 {
		eJ = bo
		eK = bn
		goto u
	}
	b = bo
	c = bn
	goto a
d:
	eE = 1
	b = eE
	c = eE
	goto a
w:
	fu = m.Env.PyErr_Occurred(m)
	a = m.M
	if fu != 0 {
		goto d
	}
	fv = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[79])))
	if fw == 0 {
		goto aC
	}
	a7 = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[62])))
	fy = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[80])))
	fz = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[81])))
	fA = m.Env.PyObject_SetAttr(m, fx, fy, fz)
	a = m.M
	if fA < 0 {
		goto d
	}
aC:
	a8 = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if a8 == 0 {
		goto d
	}
	fB = m.G1
	fC = m.Env.PyDict_GetItemString(m, a8, fB+16958)
	a = m.M
	if fC != 0 {
		goto aD
	}
	ch = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[62])))
	fE = m.Env.PyDict_SetItemString(m, a8, ch+16958, fD)
	a = m.M
	if fE < 0 {
		goto d
	}
aD:
	fF = Fn4006(m)
	a = m.M
	if fF < 0 {
		goto d
	}
	fG = Fn4007(m)
	a = m.M
	if fG < 0 {
		goto d
	}
	fH = Fn4008(m)
	a = m.M
	if fH < 0 {
		goto d
	}
	fI = Fn4009(m)
	a = m.M
	if fI < 0 {
		goto d
	}
	fJ = Fn4010(m)
	a = m.M
	if fJ < 0 {
		goto d
	}
	P = 1
	fK = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[82])))
	aK = 0
	Q = Fn4011(m, fL, aK, aK, aK, aK)
	a = m.M
	if Q == 0 {
		b = P
		c = 5
		goto a
	}
	ci = 0
	cj = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[63])))
	fN = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[82])))
	fO = m.Env.PyDict_SetItem(m, fM, fN, Q)
	a = m.M
	if ci <= fO {
		goto aE
	}
	d = Q
	f = 5
	g = ci
b:
	ey = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ey {
		goto x
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ez
	if ez != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	if g == 0 {
		b = P
		c = f
		goto a
	}
	aA = f
	aB = g
h:
	j = aA
	k = 0
	h = aB
c:
	eA = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eA {
		goto y
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eB
	if eB != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
y:
	if k == 0 {
		b = P
		c = j
		goto a
	}
	t = j
	u = k
e:
	eC = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eC {
		b = P
		c = t
		goto a
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eD
	if eD != 0 {
		b = P
		c = t
		goto a
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	b = P
	c = t
	goto a
aE:
	ck = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ck {
		goto z
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cl
	if cl != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
z:
	cm = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = fP
	a9 = 0
	fQ = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[84])))
	I = Fn4011(m, fQ, e+48, 1, a9, a9)
	a = m.M
	if I == 0 {
		b = 1
		c = 6
		goto a
	}
	cn = 6
	fR = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[83])))
	R = Fn4012(m, I, co)
	a = m.M
	if R == 0 {
		d = I
		f = cn
		g = a9
		goto b
	}
	fS = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[63])))
	fU = m.Env.PyDict_SetItem(m, fT, co, R)
	a = m.M
	if !(0 <= fU) {
		d = I
		f = cn
		g = R
		goto b
	}
	cp = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cp {
		goto A
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cq
	if cq != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
A:
	cr = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cr {
		goto B
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cs
	if cs != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
B:
	aj = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = fV
	fW = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = fW
	fX = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = fX
	ji = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(e)+60)) = ji
	ba = 0
	fY = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[89])))
	i = Fn4011(m, fY, e+48, 5, ba, ba)
	a = m.M
	if i == 0 {
		b = 1
		c = 7
		goto a
	}
	ak = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[90])))
	cu = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[88])))
	cv = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[87])))
	cw = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[86])))
	y = 7
	cx = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[85])))
	S = Fn4012(m, i, cx)
	a = m.M
	if S == 0 {
		d = i
		f = y
		g = ba
		goto b
	}
	fZ = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[63])))
	f1 = m.Env.PyDict_SetItem(m, f0, cx, S)
	a = m.M
	if !(0 <= f1) {
		d = i
		f = y
		g = S
		goto b
	}
	cy = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cy {
		goto C
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cz
	if cz != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
C:
	T = Fn4012(m, i, cw)
	a = m.M
	if T == 0 {
		d = i
		f = y
		g = 0
		goto b
	}
	f2 = m.G1
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[63])))
	f4 = m.Env.PyDict_SetItem(m, f3, cw, T)
	a = m.M
	if f4 < 0 {
		d = i
		f = y
		g = T
		goto b
	}
	cA = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cA {
		goto D
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cB
	if cB != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
D:
	U = Fn4012(m, i, cv)
	a = m.M
	if U == 0 {
		d = i
		f = y
		g = 0
		goto b
	}
	f5 = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[63])))
	f7 = m.Env.PyDict_SetItem(m, f6, cv, U)
	a = m.M
	if f7 < 0 {
		d = i
		f = y
		g = U
		goto b
	}
	cC = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cC {
		goto E
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cD
	if cD != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
E:
	V = Fn4012(m, i, cu)
	a = m.M
	if V == 0 {
		d = i
		f = y
		g = 0
		goto b
	}
	f8 = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[63])))
	ga = m.Env.PyDict_SetItem(m, f9, cu, V)
	a = m.M
	if ga < 0 {
		d = i
		f = y
		g = V
		goto b
	}
	cE = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cE {
		goto F
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cF
	if cF != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
F:
	W = Fn4012(m, i, ct)
	a = m.M
	if W == 0 {
		d = i
		f = y
		g = 0
		goto b
	}
	gb = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[63])))
	gd = m.Env.PyDict_SetItem(m, gc, ct, W)
	a = m.M
	if gd < 0 {
		d = i
		f = y
		g = W
		goto b
	}
	cG = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cG {
		goto G
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cH
	if cH != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
G:
	cI = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cI {
		goto H
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cJ
	if cJ != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
H:
	bb = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = ge
	gf = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = gf
	bc = 0
	gg = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[93])))
	z = Fn4011(m, gg, e+48, 2, bc, bc)
	a = m.M
	if z == 0 {
		b = 1
		c = 9
		goto a
	}
	cK = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[92])))
	aL = 9
	cM = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[91])))
	X = Fn4012(m, z, cM)
	a = m.M
	if X == 0 {
		d = z
		f = aL
		g = bc
		goto b
	}
	gh = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[63])))
	gj = m.Env.PyDict_SetItem(m, gi, cM, X)
	a = m.M
	if !(0 <= gj) {
		d = z
		f = aL
		g = X
		goto b
	}
	cN = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cN {
		goto I
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cO
	if cO != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
I:
	Y = Fn4012(m, z, cL)
	a = m.M
	if Y == 0 {
		d = z
		f = aL
		g = 0
		goto b
	}
	gk = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[63])))
	gm = m.Env.PyDict_SetItem(m, gl, cL, Y)
	a = m.M
	if gm < 0 {
		d = z
		f = aL
		g = Y
		goto b
	}
	cP = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cP {
		goto J
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cQ
	if cQ != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
J:
	cR = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cR {
		goto K
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cS
	if cS != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
K:
	bd = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = gn
	gp = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[95])))
	cT = 1
	gq = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[96])))
	J = Fn4011(m, gp, e+48, cT, gq, cT)
	a = m.M
	if J == 0 {
		b = 1
		c = 11
		goto a
	}
	cU = 11
	gr = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[94])))
	Z = Fn4012(m, J, cV)
	a = m.M
	if Z == 0 {
		d = J
		f = cU
		g = 0
		goto b
	}
	gs = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[63])))
	gu = m.Env.PyDict_SetItem(m, gt, cV, Z)
	a = m.M
	if gu < 0 {
		d = J
		f = cU
		g = Z
		goto b
	}
	cW = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cW {
		goto L
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cX
	if cX != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
L:
	cY = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cY {
		goto M
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cZ
	if cZ != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
M:
	be = m.G1
	gv = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = gv
	gw = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[98])))
	c0 = 1
	gx = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[99])))
	K = Fn4011(m, gw, e+48, c0, gx, c0)
	a = m.M
	if K == 0 {
		b = 1
		c = 12
		goto a
	}
	c1 = 12
	gy = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[97])))
	aa = Fn4012(m, K, c2)
	a = m.M
	if aa == 0 {
		d = K
		f = c1
		g = 0
		goto b
	}
	gz = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[63])))
	gB = m.Env.PyDict_SetItem(m, gA, c2, aa)
	a = m.M
	if gB < 0 {
		d = K
		f = c1
		g = aa
		goto b
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < c3 {
		goto N
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = c4
	if c4 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
N:
	c5 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < c5 {
		goto O
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = c6
	if c6 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
O:
	bf = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = gC
	gD = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[101])))
	c7 = 1
	gE = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[102])))
	L = Fn4011(m, gD, e+48, c7, gE, c7)
	a = m.M
	if L == 0 {
		b = 1
		c = 13
		goto a
	}
	c8 = 13
	gF = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[100])))
	ab = Fn4012(m, L, c9)
	a = m.M
	if ab == 0 {
		d = L
		f = c8
		g = 0
		goto b
	}
	gG = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[63])))
	gI = m.Env.PyDict_SetItem(m, gH, c9, ab)
	a = m.M
	if gI < 0 {
		d = L
		f = c8
		g = ab
		goto b
	}
	da = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < da {
		goto P
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = db
	if db != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
P:
	dc = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dc {
		goto Q
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dd
	if dd != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
Q:
	gJ = m.G1
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[85])))
	A = Fn4013(m, gK)
	a = m.M
	if A == 0 {
		b = 1
		c = 15
		goto a
	}
	gL = m.G12
	if A == gL {
		goto R
	}
	gM = m.G11
	if A == gM {
		goto R
	}
	gN = m.G5
	if A != gN {
		goto aF
	}
R:
	gO = m.G12
	dg = base.B2i32(A == gO)
aG:
	dh = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dh {
		goto S
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = di
	if di != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
S:
	if dg == 0 {
		goto i
	}
	dj = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = gP
	bg = 0
	gQ = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[104])))
	N = Fn4011(m, gQ, e+48, 1, bg, bg)
	a = m.M
	if N != 0 {
		goto aH
	}
	b = 1
	c = 16
	goto a
aF:
	de = 0
	df = m.Env.PyObject_IsTrue(m, A)
	a = m.M
	if de <= df {
		dg = df
		goto aG
	}
	d = A
	f = 15
	g = de
	goto b
i:
	v = m.Env.PyDict_New(m)
	a = m.M
	if v != 0 {
		goto aI
	}
	b = 1
	c = 19
	goto a
aH:
	dk = 16
	gR = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[103])))
	ac = Fn4012(m, N, dl)
	a = m.M
	if ac == 0 {
		d = N
		f = dk
		g = bg
		goto b
	}
	gS = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[63])))
	gU = m.Env.PyDict_SetItem(m, gT, dl, ac)
	a = m.M
	if !(0 <= gU) {
		d = N
		f = dk
		g = ac
		goto b
	}
	dm = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dm {
		goto T
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dn
	if dn != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
T:
	do = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < do {
		goto i
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dp
	if dp != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto i
aI:
	dq = 0
	bh = 19
	dr = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[105])))
	gW = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[106])))
	gX = m.Env.PyDict_SetItem(m, v, gV, gW)
	a = m.M
	if gX < dq {
		d = v
		f = bh
		g = dq
		goto b
	}
	ds = m.G1
	gY = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[107])))
	gZ = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[108])))
	g0 = m.Env.PyDict_SetItem(m, v, gY, gZ)
	a = m.M
	if !(0 <= g0) {
		d = v
		f = bh
		g = 0
		goto b
	}
	al = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[109])))
	g2 = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[110])))
	g3 = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[63])))
	g4 = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[111])))
	C = Fn4014(m, al+698944, g1, g2, g3, g4)
	a = m.M
	if C == 0 {
		d = v
		f = bh
		g = 0
		goto b
	}
	g5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+76)) = v
	am = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < am {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = am + 1
	if am == 1073741823 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = am
	if am != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
j:
	dt = 0
	du = m.G1
	g6 = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[63])))
	g7 = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[109])))
	g8 = m.Env.PyDict_SetItem(m, g6, g7, C)
	a = m.M
	if !(dt <= g8) {
		j = 19
		k = dt
		h = C
		goto c
	}
	dv = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dv {
		goto U
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dw
	if dw != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
U:
	p = m.Env.PyDict_New(m)
	a = m.M
	if p == 0 {
		b = 1
		c = 36
		goto a
	}
	dx = 0
	aM = 36
	dy = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[112])))
	ha = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[113])))
	hb = m.Env.PyDict_SetItem(m, p, g9, ha)
	a = m.M
	if hb < dx {
		j = aM
		k = dx
		h = p
		goto c
	}
	dz = 0
	dA = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[114])))
	hd = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[115])))
	he = m.Env.PyDict_SetItem(m, p, hc, hd)
	a = m.M
	if he < dz {
		j = aM
		k = dz
		h = p
		goto c
	}
	bi = 0
	dB = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[107])))
	hg = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[108])))
	hh = m.Env.PyDict_SetItem(m, p, hf, hg)
	a = m.M
	if hh < bi {
		j = aM
		k = bi
		h = p
		goto c
	}
	an = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[116])))
	hj = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[110])))
	hk = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[63])))
	hl = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[117])))
	B = Fn4014(m, an+698960, hi, hj, hk, hl)
	a = m.M
	if B == 0 {
		j = aM
		k = bi
		h = p
		goto c
	}
	hm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, B)
	a = m.M
	hn = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(B)+64)) = bj
	dC = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < dC {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = dC + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(B)+76)) = p
	ao = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ao {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ao + 1
	if ao == 1073741823 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ao
	if ao != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
k:
	dD = 0
	dE = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[63])))
	hp = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[116])))
	hq = m.Env.PyDict_SetItem(m, ho, hp, B)
	a = m.M
	if !(dD <= hq) {
		d = B
		f = 36
		g = dD
		goto b
	}
	dF = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dF {
		goto V
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dG
	if dG != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
V:
	q = m.Env.PyDict_New(m)
	a = m.M
	if q == 0 {
		b = 1
		c = 57
		goto a
	}
	dH = 0
	aN = 57
	dI = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[112])))
	hs = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[86])))
	ht = m.Env.PyDict_SetItem(m, q, hr, hs)
	a = m.M
	if ht < dH {
		d = q
		f = aN
		g = dH
		goto b
	}
	dJ = 0
	dK = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[119])))
	hv = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[120])))
	hw = m.Env.PyDict_SetItem(m, q, hu, hv)
	a = m.M
	if hw < dJ {
		d = q
		f = aN
		g = dJ
		goto b
	}
	dL = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[107])))
	hy = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[108])))
	hz = m.Env.PyDict_SetItem(m, q, hx, hy)
	a = m.M
	if !(0 <= hz) {
		d = q
		f = aN
		g = 0
		goto b
	}
	ap = m.G1
	hA = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[121])))
	hB = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[110])))
	hC = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[63])))
	hD = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[122])))
	D = Fn4014(m, ap+698976, hA, hB, hC, hD)
	a = m.M
	if D == 0 {
		d = q
		f = aN
		g = 0
		goto b
	}
	hE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+76)) = q
	aq = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aq {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aq + 1
	if aq == 1073741823 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aq
	if aq != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
l:
	dM = 0
	dN = m.G1
	hF = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[63])))
	hG = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[121])))
	hH = m.Env.PyDict_SetItem(m, hF, hG, D)
	a = m.M
	if !(dM <= hH) {
		j = 57
		k = dM
		h = D
		goto c
	}
	dO = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dO {
		goto W
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dP
	if dP != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
W:
	dQ = 69
	hI = m.G1
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[91])))
	ar = Fn4013(m, hJ)
	a = m.M
	if ar == 0 {
		b = 1
		c = dQ
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = 0
	hK = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = hL
	ad = Fn4015(m, ar, e+52, -2147483647)
	a = m.M
	dR = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dR {
		goto X
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dS
	if dS != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
X:
	if ad == 0 {
		b = 1
		c = dQ
		goto a
	}
	dT = 0
	dU = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[63])))
	hN = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[123])))
	hO = m.Env.PyDict_SetItem(m, hM, hN, ad)
	a = m.M
	if !(dT <= hO) {
		j = 69
		k = dT
		h = ad
		goto c
	}
	dV = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dV {
		goto Y
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dW
	if dW != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
Y:
	l = m.Env.PyDict_New(m)
	a = m.M
	if l == 0 {
		b = 1
		c = 72
		goto a
	}
	dX = 0
	ae = 72
	dY = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[112])))
	hQ = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[86])))
	hR = m.Env.PyDict_SetItem(m, l, hP, hQ)
	a = m.M
	if hR < dX {
		j = ae
		k = dX
		h = l
		goto c
	}
	dZ = 0
	d0 = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[119])))
	hT = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[124])))
	hU = m.Env.PyDict_SetItem(m, l, hS, hT)
	a = m.M
	if hU < dZ {
		j = ae
		k = dZ
		h = l
		goto c
	}
	d1 = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[107])))
	hW = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[108])))
	hX = m.Env.PyDict_SetItem(m, l, hV, hW)
	a = m.M
	if hX < 0 {
		aA = ae
		aB = l
		goto h
	}
	as = m.G1
	hY = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[125])))
	hZ = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[110])))
	h0 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[63])))
	h1 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[126])))
	r = Fn4014(m, as+698992, hY, hZ, h0, h1)
	a = m.M
	if r == 0 {
		aA = ae
		aB = l
		goto h
	}
	h2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, r)
	a = m.M
	h3 = m.G1
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[127])))
	d2 = 0
	d3 = m.Env.PyObject_CallObject(m, h4, d2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+56)) = d3
	if d3 == d2 {
		j = ae
		k = r
		h = l
		goto c
	}
	h5 = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[123])))
	d4 = Fn4013(m, h6)
	a = m.M
	if d4 == 0 {
		j = ae
		k = r
		h = l
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(r)+76)) = l
	h7 = *(*int32)(unsafe.Add(a, uint32(r)+56))
	*(*int32)(unsafe.Add(a, uint32(h7)+8)) = d4
	h8 = m.G2
	*(*int32)(unsafe.Add(a, uint32(r)+72)) = h8 + 2124
	at = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < at {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = at + 1
	if at == 1073741823 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = at
	if at != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
m:
	d5 = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[63])))
	ia = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[125])))
	ib = m.Env.PyDict_SetItem(m, h9, ia, r)
	a = m.M
	if !(0 <= ib) {
		t = 72
		u = r
		goto e
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < d6 {
		goto Z
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = d7
	if d7 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
Z:
	n = m.Env.PyDict_New(m)
	a = m.M
	if n == 0 {
		b = 1
		c = 83
		goto a
	}
	aO = 83
	d8 = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[112])))
	id = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[86])))
	ie = m.Env.PyDict_SetItem(m, n, ic, id)
	a = m.M
	if ie < 0 {
		t = aO
		u = n
		goto e
	}
	d9 = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[119])))
	ih = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[128])))
	ii = m.Env.PyDict_SetItem(m, n, ig, ih)
	a = m.M
	if ii < 0 {
		t = aO
		u = n
		goto e
	}
	ea = m.G1
	ij = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[107])))
	ik = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[108])))
	il = m.Env.PyDict_SetItem(m, n, ij, ik)
	a = m.M
	if il < 0 {
		t = aO
		u = n
		goto e
	}
	au = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[129])))
	in = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[110])))
	io = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[63])))
	ip = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[130])))
	s = Fn4014(m, au+699008, im, in, io, ip)
	a = m.M
	if s == 0 {
		t = aO
		u = n
		goto e
	}
	iq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, s)
	a = m.M
	ir = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[127])))
	eb = 0
	ec = m.Env.PyObject_CallObject(m, is, eb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+56)) = ec
	bk = 83
	if ec == eb {
		j = bk
		k = n
		h = s
		goto c
	}
	it = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[123])))
	ed = Fn4013(m, iu)
	a = m.M
	if ed == 0 {
		j = bk
		k = n
		h = s
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(s)+76)) = n
	iv = *(*int32)(unsafe.Add(a, uint32(s)+56))
	*(*int32)(unsafe.Add(a, uint32(iv)+8)) = ed
	iw = m.G2
	*(*int32)(unsafe.Add(a, uint32(s)+72)) = iw + 2125
	av = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < av {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = av + 1
	if av == 1073741823 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = av
	if av != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
n:
	ee = 0
	ef = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[63])))
	iy = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[129])))
	iz = m.Env.PyDict_SetItem(m, ix, iy, s)
	a = m.M
	if iz < ee {
		j = bk
		k = ee
		h = s
		goto c
	}
	eg = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eg {
		goto aa
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eh
	if eh != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aa:
	w = m.Env.PyDict_New(m)
	a = m.M
	if w == 0 {
		b = 1
		c = 105
		goto a
	}
	ei = 0
	bl = 105
	ej = m.G1
	iA = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[112])))
	iB = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[131])))
	iC = m.Env.PyDict_SetItem(m, w, iA, iB)
	a = m.M
	if iC < ei {
		j = bl
		k = ei
		h = w
		goto c
	}
	ek = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[107])))
	iE = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[108])))
	iF = m.Env.PyDict_SetItem(m, w, iD, iE)
	a = m.M
	if iF < 0 {
		aA = bl
		aB = w
		goto h
	}
	aw = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[132])))
	iH = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[110])))
	iI = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[63])))
	iJ = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[133])))
	E = Fn4014(m, aw+699024, iG, iH, iI, iJ)
	a = m.M
	if E == 0 {
		aA = bl
		aB = w
		goto h
	}
	iK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+76)) = w
	ax = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ax {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ax + 1
	if ax == 1073741823 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ax
	if ax != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
o:
	el = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[63])))
	iM = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[132])))
	iN = m.Env.PyDict_SetItem(m, iL, iM, E)
	a = m.M
	if !(0 <= iN) {
		t = 105
		u = E
		goto e
	}
	em = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < em {
		goto ab
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = en
	if en != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ab:
	x = m.Env.PyDict_New(m)
	a = m.M
	if x == 0 {
		b = 1
		c = 115
		goto a
	}
	bm = 115
	eo = m.G1
	iO = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[112])))
	iP = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[92])))
	iQ = m.Env.PyDict_SetItem(m, x, iO, iP)
	a = m.M
	if iQ < 0 {
		t = bm
		u = x
		goto e
	}
	ep = m.G1
	iR = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[107])))
	iS = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[108])))
	iT = m.Env.PyDict_SetItem(m, x, iR, iS)
	a = m.M
	if iT < 0 {
		t = bm
		u = x
		goto e
	}
	ay = m.G1
	iU = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[134])))
	iV = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[110])))
	iW = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[63])))
	iX = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[135])))
	F = Fn4014(m, ay+699040, iU, iV, iW, iX)
	a = m.M
	if F == 0 {
		t = bm
		u = x
		goto e
	}
	iY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+76)) = x
	az = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < az {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = az + 1
	if az == 1073741823 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = az
	if az != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
p:
	eq = 0
	er = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[63])))
	i0 = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[134])))
	i1 = m.Env.PyDict_SetItem(m, iZ, i0, F)
	a = m.M
	if !(eq <= i1) {
		j = 115
		k = eq
		h = F
		goto c
	}
	es = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < es {
		goto ac
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = et
	if et != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ac:
	af = m.Env.PyDict_New(m)
	a = m.M
	if af == 0 {
		goto d
	}
	eu = 0
	ev = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[63])))
	i3 = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[136])))
	i4 = m.Env.PyDict_SetItem(m, i2, i3, af)
	a = m.M
	if !(eu <= i4) {
		j = 1
		k = eu
		h = af
		goto c
	}
	ew = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ew {
		goto f
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ex
	if ex != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	goto f
ah:
	jc = m.Env.PyErr_Occurred(m)
	a = m.M
	if jc != 0 {
		goto f
	}
	jd = m.G1
	je = m.G3
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	m.Env.PyErr_SetString(m, jf, jd+16953)
	a = m.M
	goto f
aj:
	eP = 0
	goto ak
}
func Fn4397(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bl, gh, b, ch, bm, bn, ci, bo, cj, bp, ck, gi, gj, cl, gk, cm int32
	var gl, cn, aJ, gm, bq, gn, aK, co, br, bs, cp, bt, cq, gp, cr, gq int32
	var cs, ai, gr, ct, cu, gs, gt, gu, X, aL, q, cv, bu, aj, gv, bv int32
	var Q, gw, cw, bw, cx, bx, cy, gx, by, D, E, cz, cA, gy, bz, gz int32
	var ak, cB, cC, gA, gB, gC, cD, F, gD, gE, aM, bA, cE, cF, cG, cH int32
	var cI, al, cJ, cK, gF, aN, cL, cM, aO, cN, cO, r, cP, gG, gH, cQ int32
	var cR, bB, cS, gI, cT, bC, cU, cV, am, gJ, gK, gL, gM, bD, cW, cX int32
	var cY, gN, gO, gP, aP, cZ, bE, c0, an, c1, u, aQ, c2, c3, bF, gQ int32
	var bG, H, c4, c5, c6, c7, aR, gR, c8, gS, gT, c9, da, db, dc, dd int32
	var gU, gV, gW, de, df, dg, dh, di, o, ao, dj, gX, gY, dk, dl, bH int32
	var dm, gZ, dn, bI, do, dp, ap, g0, g1, g2, g3, bJ, dq, dr, ds, g4 int32
	var g5, g6, bK, dt, bL, du, dv, bM, aq, dw, dx, bN, v, dy, dz, g7 int32
	var bO, bP, ar, dA, g8, g9, dB, dC, dD, dE, c, d, s, dF, ha, hb int32
	var dG, dH, bQ, dI, hc, dJ, aS, dK, dL, as, hd, he, hf, hg, dM, bR int32
	var dN, dO, dP, hh, hi, hj, aT, dQ, at, dR, bS, bT, dS, dT, dU, w int32
	var dV, dW, dX, bU, hk, bV, Y, bW, dY, dZ, d0, hl, d1, d2, hm, hn int32
	var ho, Z, hp, hq, d3, d4, g, e, bX, d5, d6, d7, d8, bY, bZ, hr int32
	var hs, A, R, d9, ht, hu, hv, hw, hx, au, av, ea, eb, b0, b1, ec int32
	var ed, S, aU, aV, aw, hy, hz, aa, ee, ef, eg, eh, ei, aW, ej, ek int32
	var el, hA, B, aX, em, ab, en, eo, ep, eq, b2, b3, hB, er, es, b4 int32
	var aY, et, p, ax, b5, ac, eu, ev, ew, ex, ey, b6, ad, ez, eA, eB int32
	var eC, eD, aZ, hC, hD, G, b7, T, eE, hE, hF, hG, hH, hI, a0, b8 int32
	var eF, eG, eH, eI, b9, ay, eJ, eK, hJ, hK, ae, eL, eM, eN, eO, eP int32
	var eQ, a1, eR, eS, af, eT, eU, a2, eV, eW, eX, eY, eZ, e0, ag, ca int32
	var cb, az, e1, e2, e3, e4, e5, aA, aB, aC, aD, aE, e6, e7, e8, e9 int32
	var fa, hL, fb, fc, hM, hN, hO, a3, a4, fd, x, y, z, a5, h, i int32
	var j, k, l, n, f, a6, fe, ff, fg, a7, fh, fi, fj, fk, fl, a8 int32
	var fm, fn, U, fo, hP, V, I, hQ, fp, hR, hS, hT, hU, hV, cc, fq int32
	var cd, fr, hW, fs, ce, ft, hX, hY, cf, fu, cg, hZ, fv, h0, h1, h2 int32
	var h3, h4, h5, h6, h7, h8, h9, ia, a9, W, aF, ib, ic, aG, fw, fx int32
	var fy, id, ie, aH, fz, fA, ah, fB, fC, t, C, fD, ba, fE, fF, fG int32
	var fH, fI, fJ, bb, fK, fL, bc, fM, fN, bd, fO, fP, fQ, fR, fS, J int32
	var K, L, N, O, P, fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2, be int32
	var f3, f4, bf, f5, f6, bg, f7, f8, f9, bh, ig, ih, ii, bi, ga, gb int32
	var bj, gc, gd, bk, ge, gf, gg, aI int32
	var ij, ik int64
	_, _, _, _, _, _, _, _, _, _, _, _ = gr, gu, gM, gP, gW, g3, g6, hg, hj, ho, hO, ii
	bl = 0
	gh = m.G0
	b = gh - 256
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = 0
	ch = m.G1
	ij = *(*int64)(unsafe.Add(a, uint32(ch)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(ch)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ik
	if l3 == bl {
		goto Q
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bm < 0 {
		goto n
	}
	if bm == 0 {
		goto Q
	}
	switch l2 {
	case 0:
		goto R
	case 1:
		goto S
	case 2:
		goto T
	case 3:
		goto aL
	default:
	}
aM:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	ai = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ai + 30522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ai + 21106
	gr = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto aN
	}
	ct = ai + 4536
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ct
	if l2 < 2 {
		goto aP
	}
	cu = 3
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cu
	gs = m.G13
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	gu = m.Env.PyErr_Format(m, gt, ai+104387, b)
	a = m.M
f:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if bj == 0 {
		goto o
	}
	gc = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < gc {
		goto o
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = gd
	if gd != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
o:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if bk == 0 {
		goto p
	}
	ge = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < ge {
		goto p
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = gf
	if gf != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
p:
	gg = m.G1
	Fn4242(m, gg+30491, 401, gg+919)
	a = m.M
	aI = 0
g:
	m.G0 = b + 256
	return aI
n:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if bi == 0 {
		goto f
	}
	ga = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < ga {
		goto f
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = gb
	if gb != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
	goto f
U:
	*(*int32)(unsafe.Add(a, uint32(b+192))) = f9
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 2
	bh = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bh + 30522
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bh + 5039
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bh + 21106
	ig = m.G13
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	ii = m.Env.PyErr_Format(m, ih, bh+104387, b+176)
	a = m.M
	goto n
d:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+236))
	q = *(*int32)(unsafe.Add(a, uint32(b)+232))
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = cv
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cv
	bu = b + 212
	aj = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	gv = *(*int32)(unsafe.Add(a, uint32(aj)+92))
	bv = gv
aR:
	Q = *(*int32)(unsafe.Add(a, uint32(bv)))
	if Q == 0 {
		goto aS
	}
	gw = m.G5
	if Q != gw {
		goto aT
	}
aS:
	cw = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	if cw != 0 {
		bv = cw
		goto aR
	}
	bw = 0
	by = bw
	D = bw
	E = bw
aU:
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cz
	cA = m.G1
	gy = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[139])))
	bz = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[140])))
	gz = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	ak = m.Env.X_PyDict_GetItem_KnownHash(m, gy, bz, gz)
	a = m.M
	if ak == cz {
		goto aV
	}
	cB = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cB {
		F = ak
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = cB + 1
	F = ak
V:
	gD = *(*int32)(unsafe.Add(a, uint32(F)+4))
	gE = m.G22
	if gD == gE {
		goto aW
	}
	cI = 0
	al = F
	cJ = bu
	cK = -2147483647
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cI
	gF = Fn4239(m, al, cJ, cK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = gF
	aN = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if aN == 0 {
		goto q
	}
	cL = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < cL {
		goto q
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = cM
	if cM != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
q:
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = aO
	cN = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cN {
		goto W
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cO
	if cO != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
W:
	r = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if r != 0 {
		goto aY
	}
	x = aO
	y = 0
	z = 404
b:
	a5 = 0
	h = x
	i = y
	j = a5
	k = a5
	l = a5
	n = a5
	f = z
a:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if a6 == 0 {
		goto r
	}
	fe = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < fe {
		goto r
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = ff
	if ff != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
r:
	fg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = fg
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if a7 == fg {
		goto s
	}
	fh = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < fh {
		goto s
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = fi
	if fi != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
s:
	fj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = fj
	if h == fj {
		goto t
	}
	fk = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fk {
		goto t
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fl
	if fl != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if a8 == 0 {
		goto u
	}
	fm = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < fm {
		goto u
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = fn
	if fn != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
u:
	U = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = U
	fo = *(*int32)(unsafe.Add(a, uint32(aj)+88))
	hP = m.G13
	if fo == U {
		t = U
		C = f
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(fo)+4))
	I = *(*int32)(unsafe.Add(a, uint32(hP)))
	if V == I {
		goto v
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(I)+4))
	fp = *(*int32)(unsafe.Add(a, uint32(hQ)+84))
	if fp&67108864 == 0 {
		goto aZ
	}
	hR = Fn4339(m, V, I)
	a = m.M
	cf = hR
X:
	if cf == 0 {
		t = U
		C = f
		goto c
	}
v:
	fu = m.G1
	Fn4242(m, fu+30491, f, fu+919)
	a = m.M
	Fn4340(m, aj, b+252, b+244, b+248)
	a = m.M
	cg = *(*int32)(unsafe.Add(a, uint32(q)+4))
	hZ = m.G25
	if cg != hZ {
		goto a0
	}
	fv = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fv {
		W = q
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = fv + 1
	W = q
Y:
	aF = 422
	ib = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[141])))
	aG = m.Env.PyUnicode_Concat(m, ic, W)
	a = m.M
	if aG != 0 {
		goto a1
	}
	t = W
	C = aF
c:
	fD = *(*int32)(unsafe.Add(a, uint32(aj)+92))
	ba = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = by
	if ba == 0 {
		goto w
	}
	fE = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < fE {
		goto w
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = fF
	if fF != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
w:
	if D == 0 {
		goto x
	}
	fG = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fG {
		goto x
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fH
	if fH != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
x:
	if E == 0 {
		goto y
	}
	fI = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fI {
		goto y
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fJ
	if fJ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
y:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if bb == 0 {
		goto z
	}
	fK = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < fK {
		goto z
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = fL
	if fL != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
z:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if bc == 0 {
		goto A
	}
	fM = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fM {
		goto A
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = fN
	if fN != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
A:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if bd == 0 {
		goto B
	}
	fO = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fO {
		goto B
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = fP
	if fP != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
B:
	if t == 0 {
		goto C
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fQ {
		goto C
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fR
	if fR != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
C:
	fS = m.G1
	Fn4242(m, fS+30491, C, fS+919)
	a = m.M
	J = 0
	K = i
	L = j
	N = k
	O = l
	P = n
h:
	if N == 0 {
		goto D
	}
	fT = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fT {
		goto D
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fU
	if fU != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
D:
	if P == 0 {
		goto E
	}
	fV = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fV {
		goto E
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fW
	if fW != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
E:
	if O == 0 {
		goto F
	}
	fX = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fX {
		goto F
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fY
	if fY != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
F:
	if L == 0 {
		goto G
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fZ {
		goto G
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = f0
	if f0 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
G:
	if K == 0 {
		goto H
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < f1 {
		goto H
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = f2
	if f2 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
H:
	be = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if be == 0 {
		goto I
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < f3 {
		goto I
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = f4
	if f4 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
I:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if bf == 0 {
		goto J
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < f5 {
		goto J
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = f6
	if f6 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
J:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if bg == 0 {
		aI = J
		goto g
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < f7 {
		aI = J
		goto g
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = f8
	if f8 != 0 {
		aI = J
		goto g
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
	aI = J
	goto g
Q:
	switch l2 + -2 {
	case 0:
		br = bl
		goto Z
	case 1:
		goto a2
	default:
		goto aM
	}
R:
	gi = m.G1
	gj = Fn4333(m, l3, l1+l2<<2, b+208, b+232, l2, bm, gi+30522)
	a = m.M
	if gj < 0 {
		goto n
	}
	cl = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if cl != 0 {
		aJ = cl
		goto a3
	}
	gk = m.G5
	cm = *(*int32)(unsafe.Add(a, uint32(gk)))
	if 1073741823 < cm {
		goto a4
	}
	gl = m.G5
	*(*int32)(unsafe.Add(a, uint32(gl))) = cm + 1
a4:
	cn = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cn
	aJ = cn
a3:
	if 1 < uint32(l2) {
		X = aJ
		goto d
	}
	gm = *(*int32)(unsafe.Add(a, uint32(b+232+l2<<2)))
	if gm == 0 {
		f9 = l2
		goto U
	}
	bq = l2 + 1
	if bq == 2 {
		X = aJ
		goto d
	}
	gn = *(*int32)(unsafe.Add(a, uint32(b+232+bq<<2)))
	if gn == 0 {
		f9 = bq
		goto U
	}
	X = aJ
	goto d
S:
	bp = *(*int32)(unsafe.Add(a, uint32(l1)))
	ck = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < ck {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = ck + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = bp
	goto R
T:
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < cj {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = cj + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = bo
	goto S
aL:
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < ci {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = ci + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bn
	goto T
Z:
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < cp {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = cp + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(l1)))
	cq = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < cq {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = cq + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = bt
	if br != 0 {
		X = br
		goto d
	}
	gp = m.G5
	cr = *(*int32)(unsafe.Add(a, uint32(gp)))
	if 1073741823 < cr {
		goto ba
	}
	gq = m.G5
	*(*int32)(unsafe.Add(a, uint32(gq))) = cr + 1
ba:
	cs = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cs
	X = cs
	goto d
a2:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	co = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < co {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = co + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = aK
	br = aK
	goto Z
aN:
	ct = ai + 5039
	goto aO
aP:
	cu = 2
	goto aQ
aT:
	cx = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cx {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = cx + 1
bc:
	bx = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < cy {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = cy + 1
bd:
	gx = m.Env.PyException_GetTraceback(m, Q)
	a = m.M
	by = Q
	D = bx
	E = gx
	goto aU
aa:
	fd = 0
	x = fd
	y = fd
	z = 404
	goto b
aV:
	cC = m.Env.PyErr_Occurred(m)
	a = m.M
	if cC == 0 {
		goto be
	}
	gA = m.G17
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	gC = m.Env.PyErr_GivenExceptionMatches(m, cC, gB)
	a = m.M
	if gC == 0 {
		goto aa
	}
	m.Env.PyErr_Clear(m)
	a = m.M
be:
	cD = Fn4249(m, bz)
	a = m.M
	if cD == 0 {
		goto aa
	}
	F = cD
	goto V
aW:
	aM = *(*int32)(unsafe.Add(a, uint32(F)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = aM
	bA = *(*int32)(unsafe.Add(a, uint32(F)+8))
	cE = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < cE {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = cE + 1
bf:
	cF = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < cF {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = cF + 1
bg:
	cG = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cG {
		goto ab
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cH
	if cH != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ab:
	cI = aM
	al = bA
	cJ = b + 208
	cK = 2
	goto aX
aY:
	cP = *(*int32)(unsafe.Add(a, uint32(r)+4))
	gG = m.G32
	if cP == gG {
		goto bh
	}
	gH = m.G37
	if cP != gH {
		goto bi
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if cQ != 2 {
		am = cQ
		goto ac
	}
	cR = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(cR)))
	cS = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < cS {
		cT = cR
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = cS + 1
	gI = *(*int32)(unsafe.Add(a, uint32(r)+12))
	cT = gI
bj:
	bC = *(*int32)(unsafe.Add(a, uint32(cT)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < cU {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = cU + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bC
	an = bB
ad:
	c1 = *(*int32)(unsafe.Add(a, uint32(r)))
	if c1 <= 1073741823 {
		goto bl
	}
	o = an
	ao = b + 252
i:
	*(*int32)(unsafe.Add(a, uint32(ao))) = 0
	dj = *(*int32)(unsafe.Add(a, uint32(o)+4))
	gX = m.G32
	if dj == gX {
		goto bm
	}
	gY = m.G37
	if dj != gY {
		goto bn
	}
	dk = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if dk != 2 {
		ap = dk
		goto ae
	}
	dl = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(dl)))
	dm = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < dm {
		dn = dl
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = dm + 1
	gZ = *(*int32)(unsafe.Add(a, uint32(o)+12))
	dn = gZ
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(dn)+4))
	do = *(*int32)(unsafe.Add(a, uint32(bI)))
	if do <= 1073741823 {
		dv = do
		bM = bI
		goto af
	}
	aq = bI
ag:
	dw = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dw {
		c = aq
		goto j
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dx
	if dx == 0 {
		dD = o
		dE = aq
		goto ah
	}
	c = aq
j:
	d = *(*int32)(unsafe.Add(a, uint32(b)+244))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	s = *(*int32)(unsafe.Add(a, uint32(b)+248))
	dF = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ha = m.G32
	if dF == ha {
		goto bp
	}
	hb = m.G37
	if dF != hb {
		goto bq
	}
	dG = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if dG != 2 {
		as = dG
		goto ai
	}
	dH = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(dH)))
	dI = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < dI {
		dJ = dH
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = dI + 1
	hc = *(*int32)(unsafe.Add(a, uint32(s)+12))
	dJ = hc
br:
	aS = *(*int32)(unsafe.Add(a, uint32(dJ)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < dK {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = dK + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = aS
	bS = aS
	bT = bQ
aj:
	dS = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dS {
		goto ak
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dT
	if dT != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	g = bS
	e = bT
bt:
	bX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bX
	d5 = 406
	d6 = Fn4367(m, d, aL)
	a = m.M
	if bX <= d6 {
		goto bu
	}
	h = bX
	i = 0
	j = g
	k = d
	l = e
	n = c
	f = d5
	goto a
k:
	x = a3
	y = 0
	z = a4
	goto b
al:
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
	o = dg
	ao = di
	goto i
bl:
	de = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = de
	df = b + 252
	if de != 0 {
		o = an
		ao = df
		goto i
	}
	dg = an
	dh = r
	di = df
	goto al
bi:
	u = m.Env.PyObject_GetIter(m, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = u
	aQ = 403
	if u == 0 {
		a3 = aO
		a4 = aQ
		goto k
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < c2 {
		goto am
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = c3
	if c3 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
am:
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = bF
	gQ = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(gQ)+112))
	H = m.T0[bG].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	if H == bF {
		c5 = bF
		goto bv
	}
	c4 = m.T0[bG].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = c4
	if c4 != 0 {
		goto bw
	}
	c5 = 1
bv:
	c6 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < c6 {
		goto an
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = c7
	if c7 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
an:
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = aR
	gR = Fn4350(m)
	a = m.M
	if gR == aR {
		goto bx
	}
	x = H
	y = aR
	z = aQ
	goto b
by:
	aP = *(*int32)(unsafe.Add(a, uint32(r)+16))
	cZ = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < cZ {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = cZ + 1
bz:
	bE = *(*int32)(unsafe.Add(a, uint32(r)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bE
	c0 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < c0 {
		an = aP
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = c0 + 1
	an = aP
	goto ad
ac:
	if am < 3 {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 2
	gJ = m.G1
	gK = m.G26
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	gM = m.Env.PyErr_Format(m, gL, gJ+104471, b+128)
	a = m.M
	x = aO
	y = 0
	z = 403
	goto b
bh:
	cV = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if cV == 2 {
		goto by
	}
	am = cV
	goto ac
bA:
	bD = 0
	cW = 403
	if am < bD {
		a3 = bD
		a4 = cW
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = am
	cX = m.G1
	if am != 0 {
		goto bB
	}
	cY = 21106
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cX + cY
	gN = m.G26
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	gP = m.Env.PyErr_Format(m, gO, cX+41674, b+144)
	a = m.M
	x = bD
	y = 0
	z = cW
	goto b
bB:
	cY = 104795
	goto bC
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = c5
	dc = m.G1
	if H != 0 {
		goto bD
	}
	dd = 21106
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dc + dd
	gU = m.G26
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	gW = m.Env.PyErr_Format(m, gV, dc+41674, b+160)
	a = m.M
	x = H
	y = aR
	z = aQ
	goto b
bw:
	c8 = 0
	gS = m.T0[bG].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	gT = Fn4348(m, gS)
	a = m.M
	if gT < c8 {
		x = H
		y = c8
		z = aQ
		goto b
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(u)))
	if !(c9 <= 1073741823) {
		o = H
		ao = b + 244
		goto i
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = da
	db = b + 244
	if da == 0 {
		dg = H
		dh = u
		di = db
		goto al
	}
	o = H
	ao = db
	goto i
bD:
	dd = 104795
	goto bE
ao:
	e8 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < e8 {
		goto ap
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = e9
	if e9 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ap:
	fa = 0
	hL = Fn4350(m)
	a = m.M
	if hL != 0 {
		a3 = fa
		a4 = bN
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = e7
	fb = m.G1
	if bP != 0 {
		goto bF
	}
	fc = 21106
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fb + fc
	hM = m.G26
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	hO = m.Env.PyErr_Format(m, hN, fb+41674, b+112)
	a = m.M
	x = fa
	y = 0
	z = bN
	goto b
e:
	e6 = 0
	h = aA
	i = aB
	j = e6
	k = aC
	l = e6
	n = aD
	f = aE
	goto a
K:
	e1 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < e1 {
		goto aq
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = e2
	if e2 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aq:
	e3 = 0
	if ag == e3 {
		goto L
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < e4 {
		goto L
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = e5
	if e5 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
L:
	aA = 0
	aB = e3
	aC = ca
	aD = cb
	aE = 403
	goto e
ah:
	m.Env.X_Py_Dealloc(m, dD)
	a = m.M
	c = dE
	goto j
bn:
	bN = 403
	v = m.Env.PyObject_GetIter(m, o)
	a = m.M
	if v == 0 {
		a3 = o
		a4 = bN
		goto k
	}
	dy = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dy {
		goto ar
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dz
	if dz != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ar:
	g7 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(g7)+112))
	bP = m.T0[bO].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bP
	if bP != 0 {
		goto bH
	}
	e7 = 0
	goto ao
af:
	*(*int32)(unsafe.Add(a, uint32(bM))) = dv + 1
	aq = bM
	goto ag
bI:
	bK = *(*int32)(unsafe.Add(a, uint32(o)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bK
	dt = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < dt {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = dt + 1
bJ:
	bL = *(*int32)(unsafe.Add(a, uint32(o)+20))
	du = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741824 <= du {
		aq = bL
		goto ag
	}
	dv = du
	bM = bL
	goto af
ae:
	if ap < 3 {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 2
	g0 = m.G1
	g1 = m.G26
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	g3 = m.Env.PyErr_Format(m, g2, g0+104471, b+80)
	a = m.M
	x = o
	y = 0
	z = 403
	goto b
bm:
	dp = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if dp == 2 {
		goto bI
	}
	ap = dp
	goto ae
bK:
	bJ = 0
	dq = 403
	if ap < bJ {
		x = o
		y = bJ
		z = dq
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ap
	dr = m.G1
	if ap != 0 {
		goto bL
	}
	ds = 21106
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dr + ds
	g4 = m.G26
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	g6 = m.Env.PyErr_Format(m, g5, dr+41674, b+96)
	a = m.M
	x = o
	y = bJ
	z = dq
	goto b
bL:
	ds = 104795
	goto bM
bH:
	ar = m.T0[bO].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	if ar == 0 {
		e7 = 1
		goto ao
	}
	dA = 0
	g8 = m.T0[bO].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	g9 = Fn4348(m, g8)
	a = m.M
	if !(dA <= g9) {
		ag = v
		ca = dA
		cb = 0
		az = ar
		goto K
	}
	dB = *(*int32)(unsafe.Add(a, uint32(v)))
	if !(dB <= 1073741823) {
		c = ar
		goto j
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dC
	if dC != 0 {
		c = ar
		goto j
	}
	dD = v
	dE = ar
	goto ah
bq:
	dU = 403
	w = m.Env.PyObject_GetIter(m, s)
	a = m.M
	if w != 0 {
		goto bN
	}
	dV = 0
	aA = dV
	aB = dV
	aC = d
	aD = c
	aE = dU
	goto e
bO:
	aT = *(*int32)(unsafe.Add(a, uint32(s)+16))
	dQ = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < dQ {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = dQ + 1
bP:
	at = *(*int32)(unsafe.Add(a, uint32(s)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = at
	dR = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dR {
		bS = at
		bT = aT
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = dR + 1
	bS = at
	bT = aT
	goto aj
ai:
	if as < 3 {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	hd = m.G1
	he = m.G26
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	hg = m.Env.PyErr_Format(m, hf, hd+104471, b+32)
	a = m.M
	dM = 0
	aA = dM
	aB = dM
	aC = d
	aD = c
	aE = 403
	goto e
bp:
	dL = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if dL == 2 {
		goto bO
	}
	as = dL
	goto ai
bQ:
	bR = 0
	dN = 403
	if !(bR <= as) {
		aA = bR
		aB = 0
		aC = d
		aD = c
		aE = dN
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = as
	dO = m.G1
	if as != 0 {
		goto bR
	}
	dP = 21106
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dO + dP
	hh = m.G26
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	hj = m.Env.PyErr_Format(m, hi, dO+41674, b+48)
	a = m.M
	aA = bR
	aB = 0
	aC = d
	aD = c
	aE = dN
	goto e
bR:
	dP = 104795
	goto bS
bN:
	dW = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dW {
		goto as
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dX
	if dX != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
as:
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bU
	hk = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(hk)+112))
	Y = m.T0[bV].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	if Y == bU {
		dY = bU
		goto bT
	}
	bW = m.T0[bV].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bW
	if bW != 0 {
		goto bU
	}
	dY = 1
bT:
	dZ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dZ {
		goto at
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = d0
	if d0 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
at:
	hl = Fn4350(m)
	a = m.M
	if hl != 0 {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dY
	d1 = m.G1
	if Y != 0 {
		goto bW
	}
	d2 = 21106
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d1 + d2
	hm = m.G26
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	ho = m.Env.PyErr_Format(m, hn, d1+41674, b+64)
	a = m.M
bV:
	Z = 0
	if Y == Z {
		h = Z
		i = Z
		j = Z
		k = d
		l = Z
		n = c
		f = dU
		goto a
	}
	ag = Z
	ca = d
	cb = c
	az = Y
	goto K
bU:
	hp = m.T0[bV].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	hq = Fn4348(m, hp)
	a = m.M
	if hq < 0 {
		ag = w
		ca = d
		cb = c
		az = Y
		goto K
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < d3 {
		goto au
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = d4
	if d4 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
au:
	g = bW
	e = Y
	goto bt
bW:
	d2 = 104795
	goto bX
bu:
	if d6 == 0 {
		goto av
	}
	d7 = 0
	d8 = Fn4367(m, e, aL)
	a = m.M
	if d7 <= d8 {
		goto bY
	}
	h = d7
	i = 0
	j = g
	k = d
	l = e
	n = c
	f = d5
	goto a
av:
	hA = m.G5
	if X != hA {
		goto bZ
	}
	af = 0
aw:
	eT = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eT {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = eT + 1
b0:
	eU = *(*int32)(unsafe.Add(a, uint32(aj)+92))
	a2 = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = by
	if a2 == 0 {
		goto M
	}
	eV = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < eV {
		goto M
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = eW
	if eW != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
M:
	if D == 0 {
		goto N
	}
	eX = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eX {
		goto N
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eY
	if eY != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
N:
	if E == 0 {
		J = q
		K = af
		L = g
		N = d
		O = e
		P = c
		goto h
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eZ {
		J = q
		K = af
		L = g
		N = d
		O = e
		P = c
		goto h
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = e0
	if e0 != 0 {
		J = q
		K = af
		L = g
		N = d
		O = e
		P = c
		goto h
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	J = q
	K = af
	L = g
	N = d
	O = e
	P = c
	goto h
bY:
	if d8 == 0 {
		goto av
	}
	bY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bY
	bZ = 407
	hr = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[142])))
	A = Fn4238(m, hs)
	a = m.M
	if A == 0 {
		h = 0
		i = bY
		j = g
		k = d
		l = e
		n = c
		f = bZ
		goto a
	}
	R = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = R
	if R == 0 {
		h = A
		i = bY
		j = g
		k = d
		l = e
		n = c
		f = 409
		goto a
	}
	d9 = 0
	ht = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[143])))
	hv = m.Env.PyDict_SetItem(m, R, hu, aL)
	a = m.M
	if !(d9 <= hv) {
		h = A
		i = d9
		j = g
		k = d
		l = e
		n = c
		f = 409
		goto a
	}
	hw = *(*int32)(unsafe.Add(a, uint32(A)+4))
	hx = m.G22
	if hw == hx {
		goto b1
	}
	S = A
	aU = -2147483646
	aV = bu
	aw = 0
O:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = aw
	hy = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = hz
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = R
	aa = Fn4239(m, S, aV, aU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = aa
	Fn4225(m, aw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	ee = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ee {
		goto ax
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ef
	if ef != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ax:
	eg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = eg
	eh = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eh {
		goto ay
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ei
	if ei != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ay:
	if aa != 0 {
		goto b2
	}
	h = eg
	i = 0
	j = g
	k = d
	l = e
	n = c
	f = bZ
	goto a
b1:
	au = *(*int32)(unsafe.Add(a, uint32(A)+8))
	av = *(*int32)(unsafe.Add(a, uint32(A)+12))
	ea = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < ea {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = ea + 1
b3:
	eb = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < eb {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = eb + 1
b4:
	b0 = 3
	b1 = b + 208
	ec = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ec {
		S = au
		aU = b0
		aV = b1
		aw = av
		goto O
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ed
	if ed != 0 {
		S = au
		aU = b0
		aV = b1
		aw = av
		goto O
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	S = au
	aU = b0
	aV = b1
	aw = av
	goto O
b2:
	aW = 0
	Fn4275(m, aa, aW, aW, aW)
	a = m.M
	ej = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ej {
		goto az
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ek
	if ek != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
az:
	el = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = el
	h = aW
	i = el
	j = g
	k = d
	l = e
	n = c
	f = bZ
	goto a
bZ:
	B = Fn4398(m, X, aL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = B
	aX = 412
	em = 0
	if B == 0 {
		h = em
		i = 0
		j = g
		k = d
		l = e
		n = c
		f = aX
		goto a
	}
	ab = m.Env.PyLong_FromLong(m, int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = ab
	if ab == 0 {
		h = em
		i = 0
		j = g
		k = d
		l = e
		n = c
		f = aX
		goto a
	}
	en = 0
	eo = Fn4390(m, ab, B)
	a = m.M
	if !(en <= eo) {
		h = en
		i = 0
		j = g
		k = d
		l = e
		n = c
		f = aX
		goto a
	}
	ep = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ep {
		goto aA
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = eq
	if eq != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aA:
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = b2
	if eo == b2 {
		goto b5
	}
	b3 = m.Env.PyLong_FromLong(m, int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = b3
	if b3 != 0 {
		goto b6
	}
	h = b2
	i = 0
	j = g
	k = d
	l = e
	n = c
	f = aX
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = p
	ax = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ax {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ax + 1
	if ax == 1073741823 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ax
	if ax != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
P:
	b5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = b5
	ac = Fn4398(m, c, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = ac
	eu = 413
	if ac == b5 {
		h = b5
		i = p
		j = g
		k = d
		l = e
		n = c
		f = eu
		goto a
	}
	ev = 0
	ew = Fn4367(m, ac, p)
	a = m.M
	if ew < ev {
		h = ev
		i = p
		j = g
		k = d
		l = e
		n = c
		f = eu
		goto a
	}
	ex = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ex {
		goto aB
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ey
	if ey != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aB:
	b6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = b6
	if ew == b6 {
		af = p
		goto aw
	}
	ad = Fn4398(m, g, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = ad
	ez = 414
	if ad == 0 {
		h = b6
		i = p
		j = g
		k = d
		l = e
		n = c
		f = ez
		goto a
	}
	eA = 0
	eB = Fn4367(m, ad, p)
	a = m.M
	if eB < eA {
		h = eA
		i = p
		j = g
		k = d
		l = e
		n = c
		f = ez
		goto a
	}
	eC = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < eC {
		goto aC
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = eD
	if eD != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aC:
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = aZ
	if eB == aZ {
		af = p
		goto aw
	}
	hC = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[142])))
	G = Fn4238(m, hD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = G
	b7 = 416
	if G == 0 {
		h = aZ
		i = p
		j = g
		k = d
		l = e
		n = c
		f = b7
		goto a
	}
	T = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = T
	if T != 0 {
		goto b7
	}
	h = aZ
	i = p
	j = g
	k = d
	l = e
	n = c
	f = 418
	goto a
aD:
	if 1073741823 < b4 {
		p = aY
		goto l
	}
	et = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = et
	if et != 0 {
		p = aY
		goto l
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	p = aY
	goto l
b5:
	er = *(*int32)(unsafe.Add(a, uint32(B)))
	if er <= 1073741823 {
		goto b8
	}
	p = B
	goto l
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	hB = *(*int32)(unsafe.Add(a, uint32(B)))
	b4 = hB
	aY = b3
	goto aD
b8:
	es = er + 1
	*(*int32)(unsafe.Add(a, uint32(B))) = es
	b4 = es
	aY = B
	goto aD
b7:
	eE = 0
	hE = m.G1
	hF = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[145])))
	hG = m.Env.PyDict_SetItem(m, T, hF, p)
	a = m.M
	if !(eE <= hG) {
		h = eE
		i = p
		j = g
		k = d
		l = e
		n = c
		f = 418
		goto a
	}
	hH = *(*int32)(unsafe.Add(a, uint32(G)+4))
	hI = m.G22
	if hH == hI {
		goto b9
	}
	b9 = 0
	ay = G
	eJ = -2147483646
	eK = bu
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = b9
	hJ = m.G1
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = hK
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = T
	ae = Fn4239(m, ay, eK, eJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = ae
	Fn4225(m, b9)
	a = m.M
	eL = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eL {
		goto aE
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = eM
	if eM != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aE:
	eN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = eN
	eO = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < eO {
		goto aF
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = eP
	if eP != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aF:
	eQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = eQ
	if ae == eQ {
		h = eN
		i = p
		j = g
		k = d
		l = e
		n = c
		f = b7
		goto a
	}
	a1 = 0
	Fn4275(m, ae, a1, a1, a1)
	a = m.M
	eR = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < eR {
		goto aG
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = eS
	if eS != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 0
	h = a1
	i = p
	j = g
	k = d
	l = e
	n = c
	f = b7
	goto a
b9:
	a0 = *(*int32)(unsafe.Add(a, uint32(G)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(G)+12))
	eF = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < eF {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = eF + 1
cb:
	eG = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < eG {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = eG + 1
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = a0
	eH = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eH {
		goto aH
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eI
	if eI != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aH:
	b9 = b8
	ay = a0
	eJ = 3
	eK = b + 208
	goto ca
bF:
	fc = 104795
	goto bG
aZ:
	hS = *(*int32)(unsafe.Add(a, uint32(V)+4))
	hT = *(*int32)(unsafe.Add(a, uint32(hS)+84))
	if -1 < hT {
		goto m
	}
	if -1 < fp {
		goto m
	}
	hU = *(*int32)(unsafe.Add(a, uint32(V)+84))
	if hU&1073741824 == 0 {
		goto m
	}
	hV = int32(*(*uint8)(unsafe.Add(a, uint32(I)+87)))
	if hV&64 == 0 {
		goto m
	}
	cc = *(*int32)(unsafe.Add(a, uint32(V)+172))
	if cc == 0 {
		goto cd
	}
	fq = *(*int32)(unsafe.Add(a, uint32(cc)+8))
	if fq < 1 {
		t = U
		C = f
		goto c
	}
	cd = cc + 16
	fr = fq
ce:
	hW = *(*int32)(unsafe.Add(a, uint32(cd)))
	if hW == I {
		goto v
	}
	fs = fr + -1
	if fs == 0 {
		t = U
		C = f
		goto c
	}
	cd = cd + 4
	fr = fs
	goto ce
m:
	hY = m.Env.PyErr_GivenExceptionMatches(m, V, I)
	a = m.M
	cf = hY
	goto X
cd:
	ce = V
cf:
	if ce == 0 {
		goto cg
	}
	ft = *(*int32)(unsafe.Add(a, uint32(ce)+128))
	if ft != I {
		ce = ft
		goto cf
	}
	goto v
cg:
	hX = m.G19
	cf = base.B2i32(I == hX)
	goto X
a0:
	h0 = m.G24
	if cg != h0 {
		goto ch
	}
	h1 = m.G24
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)+44))
	h3 = m.T0[h2].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	a9 = h3
aI:
	if a9 == 0 {
		t = U
		C = 422
		goto c
	}
	W = a9
	goto Y
ch:
	h4 = m.G23
	if cg == h4 {
		h5 = m.G23
		h6 = *(*int32)(unsafe.Add(a, uint32(h5)+44))
		h7 = m.T0[h6].(func(*base.Module, int32) int32)(m, q)
		a = m.M
		a9 = h7
		goto aI
	}
	h8 = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[147])))
	ia = m.Env.PyObject_Format(m, q, h9)
	a = m.M
	a9 = ia
	goto aI
a1:
	fw = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fw {
		goto aJ
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fx
	if fx != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aJ:
	fy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = fy
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = aG
	id = m.G13
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	aH = Fn4239(m, ie, b+212, -2147483647)
	a = m.M
	fz = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < fz {
		goto aK
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = fA
	if fA != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aK:
	if aH == 0 {
		t = fy
		C = aF
		goto c
	}
	ah = 0
	Fn4275(m, aH, ah, ah, ah)
	a = m.M
	fB = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < fB {
		t = ah
		C = aF
		goto c
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = fC
	if fC != 0 {
		t = ah
		C = aF
		goto c
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	t = ah
	C = aF
	goto c
}
func Fn5227(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bs, gl, b, y, b7, gm, a4, b8, bt, b9, bu, ca, gn, gp, bv, cb int32
	var bw, cc, a5, gq, gr, gs, gt, gu, cd, bx, by, ce, gv, cf, cg, bz int32
	var am, an, gw, gx, gy, gz, ch, aH, bA, ci, l, cj, n, ck, gA, gB int32
	var cl, cm, a6, gC, cn, aI, co, d, bB, a7, a8, bC, bD, f, e, g int32
	var cp, cq, ae, j, gD, gE, cr, gF, bE, cs, bF, ct, cu, bG, bH, cv int32
	var cw, gG, gH, gI, cx, cy, a9, cz, cA, B, gJ, cB, gK, cC, bI, bJ int32
	var gL, gM, cD, gN, gO, gP, gQ, cE, O, cF, cG, gR, cH, gS, cI, gT int32
	var gU, cJ, cK, cL, ao, c, cM, cN, cO, gV, bK, gW, aJ, cP, cQ, gX int32
	var gY, gZ, cR, ag, cS, cT, cU, g0, cV, g1, cW, g2, g3, ah, cX, aK int32
	var g4, cY, cZ, g5, c0, g6, c1, c2, g7, c3, g8, c4, g9, ha, h, hb int32
	var c5, c6, c7, aL, hc, hd, c8, he, hf, hg, ba, hh, hi, hj, aM, hk int32
	var hl, c9, da, hm, hn, i, ho, db, dc, bL, hp, dd, hq, hr, hs, ht int32
	var hu, de, hv, hw, df, bM, hx, dg, hy, ap, hz, hA, hB, hC, hD, hE int32
	var hF, hG, hH, hI, hJ, hK, hL, dh, di, dj, hM, hN, dk, hO, dl, hP int32
	var dm, hQ, dn, hR, bN, hS, aN, do, dp, hT, hU, hV, dq, P, hW, hX int32
	var bO, bP, dr, ds, dt, du, aO, dv, aq, dw, hY, hZ, h0, h1, dx, bb int32
	var dy, dz, dA, dB, dC, dD, h2, h3, h4, h5, h6, dE, h7, bQ, h8, aP int32
	var dF, dG, h9, ia, ib, ic, id, dH, Q, ie, ig, bR, bS, dI, dJ, dK int32
	var dL, aQ, dM, ar, dN, ih, ii, ij, ik, dO, bc, dP, dQ, dR, dS, il int32
	var dT, im, dU, dV, bT, bU, af, dW, in, bV, io, aR, dX, dY, ip, iq int32
	var ir, dZ, R, is, d0, it, d1, iu, iv, S, bW, d2, d3, iw, ix, bX int32
	var bY, d4, d5, d6, d7, aS, as, d8, d9, ea, C, eb, ec, ed, ee, ef int32
	var iy, iz, iA, iB, eg, eh, ei, ej, ek, el, iC, iD, iE, em, bd, en int32
	var iF, iG, eo, z, o, iH, ep, iI, eq, iJ, iK, A, er, iL, iM, iN int32
	var iO, es, et, eu, ev, ew, aT, D, ex, iP, bZ, iQ, aU, ey, ez, iR int32
	var iS, iT, eA, p, eB, iU, iV, eC, eD, eE, be, iW, eF, iX, b0, bf int32
	var bg, bh, eG, bi, k, aV, T, q, iY, iZ, eH, i0, b1, eI, b2, eJ int32
	var eK, b3, b4, eL, eM, i1, i2, i3, eN, eO, eP, eQ, bj, b5, eR, eS int32
	var eT, eU, E, bk, eV, eW, i4, i5, i6, eX, i7, i8, ai, i9, eY, eZ int32
	var aW, aX, e0, e1, ja, e2, jb, e3, jc, jd, aj, e4, bl, e5, e6, e7 int32
	var e8, e9, fa, fb, fc, je, jf, jg, aY, aZ, fd, fe, ff, b6, fg, fh int32
	var fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, fu, fv, fw, fx int32
	var fy, fz, r, s, t, u, v, w, x, U, V, W, X, Y, Z, aa int32
	var ab, F, G, H, ac, I, J, K, L, N, fA, fB, fC, fD, fE, fF int32
	var fG, fH, at, au, av, aw, ax, fI, fJ, fK, bm, fL, fM, fN, fO, fP int32
	var fQ, fR, fS, fT, ay, az, aA, aB, aC, aD, a0, aE, aF, aG, fU, fV int32
	var fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7, ad, ak, al, bn int32
	var f8, f9, bo, ga, gb, gc, gd, a1, bp, jh, ji, jj, bq, ge, gf, br int32
	var gg, gh, gi, gj, gk, a2, a3 int32
	var jk int64
	_, _, _ = gs, hJ, jj
	bs = 0
	gl = m.G0
	b = gl - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	y = m.Env.PyDict_New(m)
	a = m.M
	if y == bs {
		a2 = b
		a3 = bs
		goto j
	}
	b7 = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = gm
	jk = *(*int64)(unsafe.Add(a, uint32(b7)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = jk
	if l3 == 0 {
		goto O
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a4 < 0 {
		goto k
	}
	if a4 == 0 {
		goto O
	}
	b8 = l1 + l2<<2
	switch l2 {
	case 0:
		goto aW
	case 1:
		goto P
	case 2:
		goto aX
	default:
	}
aY:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	a5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a5 + 7862
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a5 + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a5 + 21106
	gq = m.G13
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	gs = m.Env.PyErr_Format(m, gr, a5+104387, b+32)
	a = m.M
l:
	br = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if br == 0 {
		goto r
	}
	gg = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < gg {
		goto r
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = gh
	if gh != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
r:
	gi = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741824 <= gi {
		goto Q
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = gj
	if gj != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
Q:
	gk = m.G1
	Fn5078(m, gk+7836, 651, gk+1639)
	a = m.M
	a2 = b
	a3 = bs
j:
	m.G0 = a2 + 112
	return a3
k:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bq == 0 {
		goto l
	}
	ge = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < ge {
		goto l
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = gf
	if gf != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
	goto l
e:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	bp = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bp + 7862
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bp + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bp + 21106
	jh = m.G13
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	jj = m.Env.PyErr_Format(m, ji, bp+104387, b+64)
	a = m.M
	goto k
aZ:
	a1 = am + 2
	goto e
a0:
	a1 = am + 3
	goto e
m:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bA = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ci = 0
	l = m.Env.PyList_New(m, ci)
	a = m.M
	if l != 0 {
		goto a1
	}
	cj = m.G1
	Fn5078(m, cj+7836, 679, cj+1639)
	a = m.M
	ad = b
	ak = ci
	al = y
n:
	bn = *(*int32)(unsafe.Add(a, uint32(ad)+88))
	if bn == 0 {
		goto s
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < f8 {
		goto s
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = f9
	if f9 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
s:
	bo = *(*int32)(unsafe.Add(a, uint32(ad)+92))
	if bo == 0 {
		goto t
	}
	ga = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < ga {
		goto t
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = gb
	if gb != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
t:
	gc = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741824 <= gc {
		a2 = ad
		a3 = ak
		goto j
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = gd
	if gd != 0 {
		a2 = ad
		a3 = ak
		goto j
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	a2 = ad
	a3 = ak
	goto j
R:
	cd = (2 - l2) & 3
	if cd == 0 {
		bz = l2
		goto a2
	}
	bx = l2
	by = b + 88 + l2<<2
	ce = cd
a3:
	gv = *(*int32)(unsafe.Add(a, uint32(by)))
	if gv == 0 {
		a1 = bx
		goto e
	}
	cf = bx + 1
	cg = ce + -1
	if cg != 0 {
		bx = cf
		by = by + 4
		ce = cg
		goto a3
	}
	bz = cf
a2:
	if uint32(l2+1) < 3 {
		goto m
	}
	am = bz
	an = b + 88 + bz<<2
a4:
	gw = *(*int32)(unsafe.Add(a, uint32(an)))
	if gw == 0 {
		a1 = am
		goto e
	}
	gx = *(*int32)(unsafe.Add(a, uint32(an+4)))
	if gx != 0 {
		goto a5
	}
	a1 = am + 1
	goto e
aW:
	gt = m.G1
	gu = Fn5203(m, l3, b8, b+96, y, b+88, l2, a4, gt+7862, 1)
	a = m.M
	if gu < 0 {
		goto k
	}
	goto R
O:
	if l2 != 2 {
		goto aY
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l1)))
	cb = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < cb {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = cb + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < cc {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = cc + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bw
	goto m
P:
	bu = *(*int32)(unsafe.Add(a, uint32(l1)))
	ca = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < ca {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = ca + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bu
	gn = m.G1
	gp = Fn5203(m, l3, b8, b+96, y, b+88, l2, a4, gn+7862, 1)
	a = m.M
	if gp < 0 {
		goto k
	}
	if 1 < uint32(l2) {
		goto m
	}
	goto R
aX:
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < b9 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = b9 + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bt
	goto P
a5:
	gy = *(*int32)(unsafe.Add(a, uint32(an+8)))
	if gy == 0 {
		goto aZ
	}
	gz = *(*int32)(unsafe.Add(a, uint32(an+12)))
	if gz == 0 {
		goto a0
	}
	ch = am + 4
	if ch != 2 {
		am = ch
		an = an + 16
		goto a4
	}
	goto m
a1:
	n = m.Env.PyDict_New(m)
	a = m.M
	if n != 0 {
		goto ba
	}
	fJ = 680
bb:
	fK = m.G1
	Fn5078(m, fK+7836, fJ, fK+1639)
	a = m.M
	bm = 0
	fL = b
	fM = y
	fN = bm
	fO = bm
	fP = l
	fQ = n
	fR = bm
	fS = bm
bc:
	fT = 0
	ay = fT
	az = fL
	aA = fT
	aB = fM
	aC = fN
	aD = fO
	a0 = fP
	aE = fQ
	aF = fR
	aG = fS
S:
	fU = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fU {
		goto T
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fV
	if fV != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
T:
	if aE == 0 {
		goto u
	}
	fW = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < fW {
		goto u
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = fX
	if fX != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
u:
	if aC == 0 {
		goto v
	}
	fY = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fY {
		goto v
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = fZ
	if fZ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
v:
	if aD == 0 {
		goto w
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < f0 {
		goto w
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = f1
	if f1 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
w:
	if aF == 0 {
		goto x
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < f2 {
		goto x
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = f3
	if f3 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
x:
	if aG == 0 {
		goto y
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < f4 {
		goto y
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = f5
	if f5 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
y:
	if ay == 0 {
		ad = az
		ak = aA
		al = aB
		goto n
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < f6 {
		ad = az
		ak = aA
		al = aB
		goto n
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = f7
	if f7 != 0 {
		ad = az
		ak = aA
		al = aB
		goto n
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	ad = az
	ak = aA
	al = aB
	goto n
ba:
	ck = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	gA = m.G37
	if ck == gA {
		goto bd
	}
	gB = m.G32
	if ck != gB {
		goto be
	}
bd:
	cl = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < cl {
		cm = 0
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = cl + 1
	cm = 0
bf:
	co = 0
	d = aH
	bB = cm
bg:
	a7 = b + 100
	a8 = 0
	bC = co
	bD = a8
	f = a8
	e = a8
	g = a8
U:
	cp = bC
	cq = bD
bh:
	ae = cp
	j = cq
V:
	if bB != 0 {
		goto bi
	}
	gD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gE = m.G37
	cr = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if gD != gE {
		goto bj
	}
	if cr <= ae {
		goto o
	}
	gF = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(gF+ae<<2)))
	cs = *(*int32)(unsafe.Add(a, uint32(bE)))
	if cs < 1073741824 {
		cu = cs
		bG = bE
		goto W
	}
	bH = bE
X:
	ao = ae + 1
	c = bH
bk:
	if j == 0 {
		goto z
	}
	cM = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cM {
		goto z
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cN
	if cN != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
z:
	cO = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[150])))
	bK = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[151])))
	gW = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	aJ = m.Env.X_PyDict_GetItem_KnownHash(m, gV, bK, gW)
	a = m.M
	if aJ == 0 {
		goto bl
	}
	cP = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < cP {
		ag = aJ
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = cP + 1
	ag = aJ
Y:
	cS = m.Env.PyObject_IsInstance(m, c, ag)
	a = m.M
	if cS != -1 {
		goto bm
	}
	U = ag
	V = 0
	W = d
	X = c
	Y = f
	Z = 683
	aa = g
	ab = e
b:
	F = U
	G = V
	H = 0
	ac = W
	I = X
	J = Y
	K = Z
	L = aa
	N = ab
d:
	fA = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fA {
		goto Z
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fB
	if fB != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
Z:
	if F == 0 {
		goto A
	}
	fC = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fC {
		goto A
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fD
	if fD != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
A:
	if G == 0 {
		goto B
	}
	fE = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fE {
		goto B
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fF
	if fF != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
B:
	if H == 0 {
		at = I
		au = J
		av = K
		aw = L
		ax = N
		goto f
	}
	fG = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fG {
		at = I
		au = J
		av = K
		aw = L
		ax = N
		goto f
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fH
	if fH != 0 {
		at = I
		au = J
		av = K
		aw = L
		ax = N
		goto f
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	at = I
	au = J
	av = K
	aw = L
	ax = N
f:
	fI = m.G1
	Fn5078(m, fI+7836, av, fI+1639)
	a = m.M
	fL = b
	fM = y
	fN = at
	fO = au
	fP = l
	fQ = n
	fR = aw
	fS = ax
	goto bc
a:
	U = r
	V = 0
	W = s
	X = t
	Y = u
	Z = v
	aa = w
	ab = x
	goto b
be:
	a6 = m.Env.PyObject_GetIter(m, aH)
	a = m.M
	if a6 == 0 {
		fJ = 682
		goto bb
	}
	gC = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(gC)+112))
	if cn != 0 {
		co = -1
		d = a6
		bB = cn
		goto bg
	}
	aI = 0
	r = aI
	s = a6
	t = aI
	u = aI
	v = 682
	w = aI
	x = aI
	goto a
aa:
	r = 0
	s = d
	t = c
	u = f
	v = 683
	w = g
	x = e
	goto a
ab:
	fz = 0
	F = fz
	G = fz
	H = aK
	ac = d
	I = c
	J = fv
	K = fw
	L = fx
	N = fy
	goto d
ac:
	fv = ft
	fw = fu
	fx = g
	fy = e
	goto ab
ad:
	U = 0
	V = aL
	W = d
	X = c
	Y = fr
	Z = fs
	aa = h
	ab = e
	goto b
ae:
	U = 0
	V = aL
	W = d
	X = c
	Y = fp
	Z = fq
	aa = h
	ab = i
	goto b
af:
	fp = fn
	fq = fo
	goto ae
ag:
	r = fk
	s = d
	t = c
	u = fl
	v = fm
	w = h
	x = i
	goto a
ah:
	fk = fh
	fl = fi
	fm = fj
	goto ag
ai:
	U = ap
	V = aL
	W = d
	X = c
	Y = fg
	Z = 695
	aa = h
	ab = i
	goto b
aj:
	fp = i
	fq = 702
	goto ae
C:
	fv = o
	fw = b6
	fx = h
	fy = z
	goto ab
ak:
	U = fd
	V = fe
	W = d
	X = c
	Y = o
	Z = ff
	aa = h
	ab = z
	goto b
al:
	F = D
	G = 0
	H = aK
	ac = d
	I = c
	J = o
	K = aT
	L = h
	N = z
	goto d
g:
	F = D
	G = aY
	H = aZ
	ac = d
	I = c
	J = o
	K = aT
	L = h
	N = z
	goto d
bn:
	r = fc
	s = d
	t = c
	u = o
	v = 736
	w = h
	x = z
	goto a
p:
	iH = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[152])))
	iI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eq = *(*int32)(unsafe.Add(a, uint32(iI)+72))
	if eq == 0 {
		goto bo
	}
	iJ = m.T0[eq].(func(*base.Module, int32, int32) int32)(m, c, ep)
	a = m.M
	A = iJ
bp:
	er = 730
	if A == 0 {
		b6 = er
		goto C
	}
	iL = m.G12
	if A == iL {
		goto am
	}
	iM = m.G11
	if A == iM {
		goto am
	}
	iN = m.G5
	if A != iN {
		goto bq
	}
am:
	iO = m.G12
	eu = base.B2i32(A == iO)
br:
	ev = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ev {
		goto an
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ew
	if ew != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
an:
	if eu == 0 {
		goto bs
	}
	aT = 731
	D = m.Env.PyDict_New(m)
	a = m.M
	if D == 0 {
		b6 = aT
		goto C
	}
	ex = m.G1
	iP = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[150])))
	bZ = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[153])))
	iQ = *(*int32)(unsafe.Add(a, uint32(bZ)+12))
	aU = m.Env.X_PyDict_GetItem_KnownHash(m, iP, bZ, iQ)
	a = m.M
	if aU == 0 {
		goto bt
	}
	ey = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < ey {
		p = aU
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = ey + 1
	p = aU
ao:
	eB = *(*int32)(unsafe.Add(a, uint32(p)+4))
	iU = m.G37
	if eB == iU {
		goto bu
	}
	iV = m.G32
	if eB != iV {
		goto bv
	}
bu:
	eC = *(*int32)(unsafe.Add(a, uint32(p)))
	if eC <= 1073741823 {
		goto bw
	}
	bi = 0
	k = p
	aV = 0
D:
	T = bi
	q = 0
E:
	if aV != 0 {
		goto bx
	}
	iY = *(*int32)(unsafe.Add(a, uint32(k)+4))
	iZ = m.G37
	eH = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if iY != iZ {
		goto by
	}
	if eH <= T {
		goto q
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	b1 = *(*int32)(unsafe.Add(a, uint32(i0+T<<2)))
	eI = *(*int32)(unsafe.Add(a, uint32(b1)))
	if eI < 1073741824 {
		eK = eI
		b3 = b1
		goto ap
	}
	b4 = b1
aq:
	E = b4
	bk = T + 1
bz:
	if q == 0 {
		goto F
	}
	eV = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eV {
		goto F
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eW
	if eW != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
F:
	i4 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	i5 = int32(*(*uint8)(unsafe.Add(a, uint32(i4)+87)))
	if i5&16 == 0 {
		goto ar
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eX = *(*int32)(unsafe.Add(a, uint32(i6)+72))
	if eX == 0 {
		goto ar
	}
	i7 = m.T0[eX].(func(*base.Module, int32, int32) int32)(m, c, E)
	a = m.M
	ai = i7
bA:
	if ai != 0 {
		goto bB
	}
	aW = 0
	aX = E
as:
	e0 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < e0 {
		aY = aW
		aZ = k
		goto g
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = e1
	if e1 != 0 {
		aY = aW
		aZ = k
		goto g
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	aY = aW
	aZ = k
	goto g
at:
	z = i
	o = i
	goto p
au:
	fn = eo
	fo = 709
	goto af
av:
	r = 0
	s = d
	t = c
	u = f
	v = 737
	w = g
	x = e
	goto a
bC:
	r = ef
	s = d
	t = c
	u = f
	v = 740
	w = g
	x = e
	goto a
o:
	cx = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cx {
		goto aw
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cy
	if cy != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aw:
	a9 = Fn5210(m, n, y)
	a = m.M
	if a9 != 0 {
		goto bD
	}
	at = j
	au = f
	av = 742
	aw = g
	ax = e
	goto f
bi:
	cv = m.T0[bB].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if cv != 0 {
		ao = ae
		c = cv
		goto bk
	}
	cw = m.Env.PyErr_Occurred(m)
	a = m.M
	if cw == 0 {
		goto o
	}
	gG = m.G27
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	gI = Fn5101(m, cw, gH)
	a = m.M
	if gI != 0 {
		goto bE
	}
	r = 0
	s = d
	t = j
	u = f
	v = 682
	w = g
	x = e
	goto a
W:
	*(*int32)(unsafe.Add(a, uint32(bG))) = cu + 1
	bH = bG
	goto X
bj:
	if cr <= ae {
		goto o
	}
	bF = *(*int32)(unsafe.Add(a, uint32(d+16+ae<<2)))
	ct = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < ct {
		bH = bF
		goto X
	}
	cu = ct
	bG = bF
	goto W
bE:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
bD:
	cz = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < cz {
		goto ax
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = cA
	if cA != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
ax:
	B = m.Env.PyDict_Copy(m, n)
	a = m.M
	if B == 0 {
		at = j
		au = f
		av = 743
		aw = g
		ax = e
		goto f
	}
	gJ = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[154])))
	gK = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(gK)+64))
	if cC == 0 {
		goto bF
	}
	bI = 743
	bJ = 0
	gL = m.G1
	gM = m.Env.Py_EnterRecursiveCall(m, gL+8445)
	a = m.M
	if gM != 0 {
		r = bJ
		s = B
		t = j
		u = f
		v = bI
		w = g
		x = e
		goto a
	}
	cD = m.T0[cC].(func(*base.Module, int32, int32, int32) int32)(m, bA, cB, B)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cD != 0 {
		O = cD
		goto ay
	}
	gN = m.Env.PyErr_Occurred(m)
	a = m.M
	if gN != 0 {
		r = bJ
		s = B
		t = j
		u = f
		v = bI
		w = g
		x = e
		goto a
	}
	gO = m.G1
	gP = m.G18
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	m.Env.PyErr_SetString(m, gQ, gO+40250)
	a = m.M
	r = bJ
	s = B
	t = j
	u = f
	v = bI
	w = g
	x = e
	goto a
ay:
	cF = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cF {
		goto az
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cG
	if cG != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
az:
	gR = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[155])))
	gS = *(*int32)(unsafe.Add(a, uint32(O)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(gS)+76))
	if cI == 0 {
		goto bG
	}
	gT = m.T0[cI].(func(*base.Module, int32, int32, int32) int32)(m, O, cH, l)
	a = m.M
	cJ = gT
bH:
	if -1 < cJ {
		goto bI
	}
	cK = m.G1
	Fn5078(m, cK+7836, 744, cK+1639)
	a = m.M
	ay = O
	az = b
	aA = 0
	aB = y
	aC = j
	aD = f
	a0 = l
	aE = n
	aF = g
	aG = e
	goto S
bF:
	cE = m.Env.PyObject_Call(m, bA, cB, B)
	a = m.M
	if cE != 0 {
		O = cE
		goto ay
	}
	r = 0
	s = B
	t = j
	u = f
	v = 743
	w = g
	x = e
	goto a
bG:
	gU = m.Env.PyObject_SetAttr(m, O, cH, l)
	a = m.M
	cJ = gU
	goto bH
bI:
	cL = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cL {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = cL + 1
bJ:
	ay = O
	az = b
	aA = O
	aB = y
	aC = j
	aD = f
	a0 = l
	aE = n
	aF = g
	aG = e
	goto S
bl:
	cQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cQ == 0 {
		goto bK
	}
	gX = m.G17
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	gZ = m.Env.PyErr_GivenExceptionMatches(m, cQ, gY)
	a = m.M
	if gZ == 0 {
		goto aa
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bK:
	cR = Fn5081(m, bK)
	a = m.M
	if cR == 0 {
		goto aa
	}
	ag = cR
	goto Y
bm:
	cT = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cT {
		goto aA
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cU
	if cU != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aA:
	if cS == 0 {
		goto bL
	}
	g0 = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[155])))
	g1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(g1)+72))
	if cW == 0 {
		goto bM
	}
	g2 = m.T0[cW].(func(*base.Module, int32, int32) int32)(m, c, cV)
	a = m.M
	ah = g2
bN:
	cX = 684
	aK = 0
	if ah == aK {
		ft = f
		fu = cX
		goto ac
	}
	g4 = m.Env.PyList_Extend(m, l, ah)
	a = m.M
	if g4 != -1 {
		goto bO
	}
	F = ah
	G = 0
	H = aK
	ac = d
	I = c
	J = f
	K = cX
	L = g
	N = e
	goto d
bL:
	dW = m.G1
	in = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[150])))
	bV = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[156])))
	io = *(*int32)(unsafe.Add(a, uint32(bV)+12))
	aR = m.Env.X_PyDict_GetItem_KnownHash(m, in, bV, io)
	a = m.M
	if aR == 0 {
		goto bP
	}
	dX = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < dX {
		R = aR
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = dX + 1
	R = aR
aB:
	is = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[157])))
	it = *(*int32)(unsafe.Add(a, uint32(R)+4))
	d1 = *(*int32)(unsafe.Add(a, uint32(it)+72))
	if d1 == 0 {
		goto bQ
	}
	iu = m.T0[d1].(func(*base.Module, int32, int32) int32)(m, R, d0)
	a = m.M
	S = iu
bR:
	bW = 737
	if S != 0 {
		goto bS
	}
	U = 0
	V = R
	W = d
	X = c
	Y = f
	Z = bW
	aa = g
	ab = e
	goto b
bM:
	g3 = m.Env.PyObject_GetAttr(m, c, cV)
	a = m.M
	ah = g3
	goto bN
bO:
	cY = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cY {
		goto aC
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cZ
	if cZ != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aC:
	g5 = m.G5
	c0 = *(*int32)(unsafe.Add(a, uint32(g5)))
	if 1073741823 < c0 {
		goto bT
	}
	g6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(g6))) = c0 + 1
bT:
	if f == 0 {
		goto G
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < c1 {
		goto G
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = c2
	if c2 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
G:
	g7 = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[158])))
	g8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(g8)+72))
	if c4 == 0 {
		goto bU
	}
	g9 = m.T0[c4].(func(*base.Module, int32, int32) int32)(m, c, c3)
	a = m.M
	h = g9
bV:
	hb = m.G5
	if h != 0 {
		goto bW
	}
	ft = hb
	fu = 687
	goto ac
bU:
	ha = m.Env.PyObject_GetAttr(m, c, c3)
	a = m.M
	h = ha
	goto bV
bW:
	if g == 0 {
		goto H
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < c5 {
		goto H
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = c6
	if c6 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
H:
	c7 = m.G5
	if h == c7 {
		z = e
		o = c7
		goto p
	}
	aL = 0
	hc = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[158])))
	c8 = m.Env.PyDict_Contains(m, n, hd)
	a = m.M
	he = m.G5
	if !(aL <= c8) {
		fr = he
		fs = 688
		goto ad
	}
	hf = m.G5
	if c8 != 1 {
		z = e
		o = hf
		goto p
	}
	hg = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[158])))
	hh = m.Env.PyDict_GetItemRef(m, n, ba, b+96)
	a = m.M
	if hh != 0 {
		goto h
	}
	hi = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(hi)+87)))
	if hj&4 == 0 {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ba
	aM = m.Env.PyTuple_Pack(m, int32(1), b+16)
	a = m.M
	if aM == 0 {
		goto h
	}
	hk = m.G51
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	m.Env.PyErr_SetObject(m, hl, aM)
	a = m.M
	c9 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < c9 {
		goto h
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = da
	if da != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
h:
	i = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ho = m.G5
	if i != 0 {
		goto bY
	}
	fr = ho
	fs = 690
	goto ad
bX:
	hm = m.G51
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	m.Env.PyErr_SetObject(m, hn, ba)
	a = m.M
	goto h
bY:
	if e == 0 {
		goto I
	}
	db = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < db {
		goto I
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dc
	if dc != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
I:
	bL = *(*int32)(unsafe.Add(a, uint32(i)+4))
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(bL)+87)))
	if hp&32 == 0 {
		goto bZ
	}
	dd = *(*int32)(unsafe.Add(a, uint32(h)+4))
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(dd)+87)))
	if hq&32 == 0 {
		goto b0
	}
	hr = m.G5
	if i != hr {
		goto b1
	}
	hs = m.G1
	ht = m.G13
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	m.Env.PyErr_SetString(m, hu, hs+49899)
	a = m.M
	de = m.G5
	U = 0
	V = aL
	W = d
	X = c
	Y = de
	Z = 694
	aa = h
	ab = de
	goto b
c:
	z = i
	o = af
	goto p
J:
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
	af = bU
	goto c
bZ:
	h2 = *(*int32)(unsafe.Add(a, uint32(bL)+64))
	h3 = m.G5
	if h2 == 0 {
		af = h3
		goto c
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(h4)+87)))
	h6 = m.G5
	if h5&32 == 0 {
		af = h6
		goto c
	}
	dE = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[150])))
	bQ = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[159])))
	h8 = *(*int32)(unsafe.Add(a, uint32(bQ)+12))
	aP = m.Env.X_PyDict_GetItem_KnownHash(m, h7, bQ, h8)
	a = m.M
	if aP == 0 {
		goto b2
	}
	dF = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < dF {
		Q = aP
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = dF + 1
	Q = aP
aD:
	ie = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	ig = m.G22
	if ie == ig {
		goto b3
	}
	aQ = Q
	dM = -2147483646
	ar = 0
	dN = a7
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ar
	ih = m.G57
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ii
	ij = m.G1
	ik = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ik
	dO = 0
	bc = Fn5063(m, aQ, dN, dM, dO)
	a = m.M
	if ar == dO {
		goto K
	}
	dP = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dP {
		goto K
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dQ
	if dQ != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
K:
	dR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < dR {
		goto aE
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = dS
	if dS != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
aE:
	il = m.G5
	if bc != 0 {
		goto b5
	}
	fh = 0
	fi = il
	fj = 709
	goto ah
b0:
	hM = *(*int32)(unsafe.Add(a, uint32(dd)+64))
	hN = m.G5
	if hM == 0 {
		af = hN
		goto c
	}
	dk = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dk {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = dk + 1
b6:
	hO = m.G5
	dl = *(*int32)(unsafe.Add(a, uint32(hO)))
	if 1073741823 < dl {
		goto aF
	}
	hP = m.G5
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(hP))) = dm
	if dm != 0 {
		goto aF
	}
	hQ = m.G5
	m.Env.X_Py_Dealloc(m, hQ)
	a = m.M
aF:
	dn = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[150])))
	bN = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[159])))
	hS = *(*int32)(unsafe.Add(a, uint32(bN)+12))
	aN = m.Env.X_PyDict_GetItem_KnownHash(m, hR, bN, hS)
	a = m.M
	if aN == 0 {
		goto b7
	}
	do = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < do {
		P = aN
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = do + 1
	P = aN
aG:
	hW = *(*int32)(unsafe.Add(a, uint32(P)+4))
	hX = m.G22
	if hW == hX {
		goto b8
	}
	aO = P
	dv = -2147483646
	aq = 0
	dw = a7
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aq
	hY = m.G57
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = hZ
	h0 = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = h1
	dx = 0
	bb = Fn5063(m, aO, dw, dv, dx)
	a = m.M
	if aq == dx {
		goto L
	}
	dy = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dy {
		goto L
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dz
	if dz != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
L:
	dA = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < dA {
		goto aH
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = dB
	if dB != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
aH:
	if bb != 0 {
		goto ca
	}
	fk = 0
	fl = i
	fm = 702
	goto ag
b1:
	hv = m.G10
	if bL != hv {
		goto cb
	}
	hw = m.G5
	df = m.Env.PyDict_Copy(m, i)
	a = m.M
	if df != 0 {
		ap = df
		goto aI
	}
	fn = hw
	fo = 694
	goto af
aI:
	hz = m.Env.PyDict_Update(m, ap, h)
	a = m.M
	if -1 < hz {
		goto cc
	}
	hA = m.G4
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	hC = m.G5
	hD = m.Env.PyErr_ExceptionMatches(m, hB)
	a = m.M
	if hD == 0 {
		fg = hC
		goto ai
	}
	hE = *(*int32)(unsafe.Add(a, uint32(h)+4))
	hF = *(*int32)(unsafe.Add(a, uint32(hE)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = hF
	hG = m.G1
	hH = m.G13
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	hJ = m.Env.PyErr_Format(m, hI, hG+43708, b)
	a = m.M
	hK = m.G5
	fg = hK
	goto ai
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = i
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bM
	hx = m.G10
	dg = Fn5063(m, hx, a7, -2147483647, bM)
	a = m.M
	hy = m.G5
	if dg != 0 {
		ap = dg
		goto aI
	}
	fh = bM
	fi = hy
	fj = 693
	goto ah
cc:
	hL = m.G5
	dh = *(*int32)(unsafe.Add(a, uint32(hL)))
	if 1073741823 < dh {
		af = ap
		goto c
	}
	di = m.G5
	dj = dh + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = dj
	if dj == 0 {
		bT = di
		bU = ap
		goto J
	}
	af = ap
	goto c
b7:
	dp = m.Env.PyErr_Occurred(m)
	a = m.M
	if dp == 0 {
		goto cd
	}
	hT = m.G17
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	hV = m.Env.PyErr_GivenExceptionMatches(m, dp, hU)
	a = m.M
	if hV == 0 {
		goto aj
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cd:
	dq = Fn5081(m, bN)
	a = m.M
	if dq == 0 {
		goto aj
	}
	P = dq
	goto aG
b8:
	bO = *(*int32)(unsafe.Add(a, uint32(P)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(P)+12))
	dr = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < dr {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = dr + 1
ce:
	ds = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < ds {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = ds + 1
cf:
	dt = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dt {
		goto aJ
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = du
	if du != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aJ:
	aO = bO
	dv = 3
	aq = bP
	dw = b + 96
	goto b9
ca:
	dC = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < dC {
		goto at
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = dD
	if dD != 0 {
		goto at
	}
	bT = bb
	bU = i
	goto J
b2:
	dG = m.Env.PyErr_Occurred(m)
	a = m.M
	if dG == 0 {
		goto cg
	}
	h9 = m.G17
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	ib = m.G5
	ic = m.Env.PyErr_GivenExceptionMatches(m, dG, ia)
	a = m.M
	if ic == 0 {
		eo = ib
		goto au
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cg:
	id = m.G5
	dH = Fn5081(m, bQ)
	a = m.M
	if dH == 0 {
		eo = id
		goto au
	}
	Q = dH
	goto aD
b3:
	bR = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	dI = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < dI {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = dI + 1
ch:
	dJ = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < dJ {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = dJ + 1
ci:
	dK = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dK {
		goto aK
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dL
	if dL != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aK:
	aQ = bR
	dM = 3
	ar = bS
	dN = b + 96
	goto b4
b5:
	dT = *(*int32)(unsafe.Add(a, uint32(bc)))
	im = m.G5
	if 1073741823 < dT {
		af = im
		goto c
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = dU
	dV = m.G5
	if dU != 0 {
		af = dV
		goto c
	}
	bT = bc
	bU = dV
	goto J
bP:
	dY = m.Env.PyErr_Occurred(m)
	a = m.M
	if dY == 0 {
		goto cj
	}
	ip = m.G17
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	ir = m.Env.PyErr_GivenExceptionMatches(m, dY, iq)
	a = m.M
	if ir == 0 {
		goto av
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cj:
	dZ = Fn5081(m, bV)
	a = m.M
	if dZ == 0 {
		goto av
	}
	R = dZ
	goto aB
bQ:
	iv = m.Env.PyObject_GetAttr(m, R, d0)
	a = m.M
	S = iv
	goto bR
bS:
	d2 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < d2 {
		goto aL
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = d3
	if d3 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aL:
	iw = *(*int32)(unsafe.Add(a, uint32(S)+4))
	ix = m.G22
	if iw == ix {
		goto ck
	}
	aS = S
	as = 0
	d8 = -2147483647
	d9 = a7
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = as
	ea = 0
	C = Fn5063(m, aS, d9, d8, ea)
	a = m.M
	if as == ea {
		goto M
	}
	eb = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < eb {
		goto M
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = ec
	if ec != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
M:
	ed = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ed {
		goto aM
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = ee
	if ee != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aM:
	ef = 0
	if C != 0 {
		goto cm
	}
	r = ef
	s = d
	t = c
	u = f
	v = bW
	w = g
	x = e
	goto a
ck:
	bX = *(*int32)(unsafe.Add(a, uint32(S)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(S)+12))
	d4 = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < d4 {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = d4 + 1
cn:
	d5 = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < d5 {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = d5 + 1
co:
	d6 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < d6 {
		goto aN
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = d7
	if d7 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aN:
	aS = bX
	as = bY
	d8 = 2
	d9 = b + 96
	goto cl
cm:
	iy = m.G12
	if C == iy {
		goto aO
	}
	iz = m.G11
	if C == iz {
		goto aO
	}
	iA = m.G5
	if C != iA {
		goto cp
	}
aO:
	iB = m.G12
	ei = base.B2i32(C == iB)
cq:
	ej = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ej {
		goto aP
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ek
	if ek != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aP:
	if ei == 0 {
		goto cr
	}
	el = 0
	iC = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[161])))
	iE = m.Env.PyDict_SetItem(m, n, iD, c)
	a = m.M
	if el <= iE {
		ae = ao
		j = c
		goto V
	}
	r = el
	s = d
	t = c
	u = f
	v = 738
	w = g
	x = e
	goto a
cp:
	eg = 0
	eh = m.Env.PyObject_IsTrue(m, C)
	a = m.M
	if eg <= eh {
		ei = eh
		goto cq
	}
	U = C
	V = eg
	W = d
	X = c
	Y = f
	Z = bW
	aa = g
	ab = e
	goto b
cr:
	em = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if em <= bd {
		goto aQ
	}
	if bd <= em>>1 {
		goto aQ
	}
	en = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < en {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = en + 1
cs:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = bd + 1
	iF = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(iF+bd<<2))) = c
	cp = ao
	cq = c
	goto bh
aQ:
	iG = m.Env.PyList_Append(m, l, c)
	a = m.M
	if iG != -1 {
		ae = ao
		j = c
		goto V
	}
	goto bC
bo:
	iK = m.Env.PyObject_GetAttr(m, c, ep)
	a = m.M
	A = iK
	goto bp
bq:
	es = 0
	et = m.Env.PyObject_IsTrue(m, A)
	a = m.M
	if et < es {
		fd = A
		fe = es
		ff = er
		goto ak
	}
	eu = et
	goto br
i:
	fb = m.G5
	if o == fb {
		bC = ao
		bD = c
		f = fb
		e = z
		g = h
		goto U
	}
	fc = 0
	je = m.G1
	jf = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[158])))
	jg = m.Env.PyDict_SetItem(m, n, jf, o)
	a = m.M
	if fc <= jg {
		bC = ao
		bD = c
		f = o
		e = z
		g = h
		goto U
	}
	goto bn
aR:
	m.Env.X_Py_Dealloc(m, fa)
	a = m.M
	goto i
bs:
	ja = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[162])))
	jb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e3 = *(*int32)(unsafe.Add(a, uint32(jb)+72))
	if e3 == 0 {
		goto ct
	}
	jc = m.T0[e3].(func(*base.Module, int32, int32) int32)(m, c, e2)
	a = m.M
	aj = jc
cu:
	e4 = 733
	if aj == 0 {
		b6 = e4
		goto C
	}
	bl = Fn5210(m, n, aj)
	a = m.M
	if bl != 0 {
		goto cv
	}
	e5 = 0
	F = e5
	G = e5
	H = aj
	ac = d
	I = c
	J = o
	K = e4
	L = h
	N = z
	goto d
bt:
	ez = m.Env.PyErr_Occurred(m)
	a = m.M
	if ez == 0 {
		goto cw
	}
	iR = m.G17
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	iT = m.Env.PyErr_GivenExceptionMatches(m, ez, iS)
	a = m.M
	if iT == 0 {
		goto al
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cw:
	eA = Fn5081(m, bZ)
	a = m.M
	if eA == 0 {
		goto al
	}
	p = eA
	goto ao
aS:
	if 1073741823 < b0 {
		bi = bf
		k = bg
		aV = bh
		goto D
	}
	eG = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eG
	if eG != 0 {
		bi = bf
		k = bg
		aV = bh
		goto D
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	bi = bf
	k = bg
	aV = bh
	goto D
bv:
	be = m.Env.PyObject_GetIter(m, p)
	a = m.M
	if be != 0 {
		goto cx
	}
	F = D
	G = p
	H = aK
	ac = d
	I = c
	J = o
	K = aT
	L = h
	N = z
	goto d
bw:
	eD = eC + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = eD
	eE = 0
	b0 = eD
	bf = eE
	bg = p
	bh = eE
	goto aS
cx:
	iW = *(*int32)(unsafe.Add(a, uint32(be)+4))
	eF = *(*int32)(unsafe.Add(a, uint32(iW)+112))
	if eF == 0 {
		aY = p
		aZ = be
		goto g
	}
	iX = *(*int32)(unsafe.Add(a, uint32(p)))
	b0 = iX
	bf = -1
	bg = be
	bh = eF
	goto aS
cy:
	eR = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eR {
		goto aT
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eS
	if eS != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aT:
	eT = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < eT {
		goto i
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = eU
	if eU == 0 {
		fa = bj
		goto aR
	}
	goto i
cz:
	b5 = 0
	if q == b5 {
		aY = b5
		aZ = k
		goto g
	}
	aW = b5
	aX = q
	goto as
q:
	eN = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eN {
		goto aU
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eO
	if eO != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aU:
	if q == 0 {
		goto N
	}
	eP = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eP {
		goto N
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eQ
	if eQ != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
N:
	bj = Fn5210(m, n, D)
	a = m.M
	if bj != 0 {
		goto cy
	}
	fd = D
	fe = 0
	ff = aT
	goto ak
bx:
	eL = m.T0[aV].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if eL != 0 {
		E = eL
		bk = T
		goto bz
	}
	eM = m.Env.PyErr_Occurred(m)
	a = m.M
	if eM == 0 {
		goto q
	}
	i1 = m.G27
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	i3 = Fn5101(m, eM, i2)
	a = m.M
	if i3 == 0 {
		goto cz
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
ap:
	*(*int32)(unsafe.Add(a, uint32(b3))) = eK + 1
	b4 = b3
	goto aq
by:
	if eH <= T {
		goto q
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(k+16+T<<2)))
	eJ = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < eJ {
		b4 = b2
		goto aq
	}
	eK = eJ
	b3 = b2
	goto ap
ar:
	i8 = m.Env.PyObject_GetAttr(m, c, E)
	a = m.M
	ai = i8
	goto bA
bB:
	i9 = m.Env.PyDict_SetItem(m, D, E, ai)
	a = m.M
	if i9 != 0 {
		aW = ai
		aX = E
		goto as
	}
	eY = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < eY {
		T = bk
		q = E
		goto E
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = eZ
	if eZ != 0 {
		T = bk
		q = E
		goto E
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	T = bk
	q = E
	goto E
ct:
	jd = m.Env.PyObject_GetAttr(m, c, e2)
	a = m.M
	aj = jd
	goto cu
cv:
	e6 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < e6 {
		goto aV
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = e7
	if e7 != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aV:
	e8 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < e8 {
		goto i
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = e9
	if e9 != 0 {
		goto i
	}
	fa = bl
	goto aR
}
func Fn5694(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bC, gc, b, cj, bD, bE, ck, bF, cl, bG, cm, gd, ge, cn, gf, bi int32
	var co, bj, gg, bH, gh, bk, cp, bI, bJ, cq, bK, cr, gi, bl, cs, an int32
	var gj, ct, cu, gk, gl, gm, N, gn, cv, gp, c, gq, cw, gr, gs, cx int32
	var cy, gt, cz, gu, cA, gv, gw, u, gx, gy, gz, gA, cB, cC, ao, cD int32
	var cE, cF, bm, gB, gC, v, gD, cG, bL, gE, cH, gF, gG, j, cI, bM int32
	var O, bN, gH, cJ, cK, gI, gJ, gK, gL, gM, gN, gO, gP, gQ, gR, gS int32
	var bn, ap, gT, bO, bo, cL, A, cM, gU, gV, gW, cN, P, aq, cO, cP int32
	var gX, gY, bP, bQ, cQ, cR, cS, cT, cU, cV, bp, Q, cW, gZ, C, cX int32
	var ar, cY, cZ, c0, c1, c2, c3, bR, c4, c5, c6, R, bS, c7, c8, c9 int32
	var g0, g1, e, da, db, dc, g2, g3, bT, f, dd, de, df, g4, bU, g5 int32
	var as, dg, dh, g6, g7, g8, di, w, dj, g9, bV, ha, at, dk, dl, hb int32
	var hc, hd, dm, D, dn, do, he, hf, dp, au, dq, dr, ds, hg, hh, bW int32
	var bX, dt, du, dv, dw, S, dx, dy, av, d, dz, dA, dB, dC, dD, dE int32
	var dF, dG, hi, dH, hj, hk, bq, g, dI, dJ, dK, dL, dM, dN, hl, hm int32
	var hn, ho, n, dO, hp, dP, dQ, hq, hr, hs, dR, ht, dS, hu, aw, dT int32
	var dU, hv, hw, dV, bY, hx, hy, k, dW, dX, dY, dZ, d0, d1, d2, d3 int32
	var d4, hz, hA, hB, hC, i, bZ, d5, d6, hD, hE, d7, b0, hF, d8, d9 int32
	var hG, hH, hI, hJ, hK, hL, hM, hN, ea, eb, hO, x, ec, ed, ee, hP int32
	var ef, eg, eh, ei, ej, hQ, b1, hR, ax, ek, el, hS, hT, hU, em, y int32
	var en, hV, b2, hW, ay, eo, ep, hX, hY, hZ, eq, E, er, es, h0, h1 int32
	var et, az, eu, ev, h2, h3, b3, b4, ew, ex, ey, ez, T, eA, eB, aA int32
	var eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, U, V, h4, eN, h5 int32
	var eO, eP, h, o, eQ, h6, h7, eR, br, eS, eT, h8, eU, eV, eW, b5 int32
	var h9, ia, l, eX, eY, ib, ic, eZ, id, e0, ie, ig, z, ih, ii, ij int32
	var ik, il, e1, e2, im, e3, e4, e5, in, e6, io, e7, ip, iq, F, ir int32
	var e8, is, it, iu, iv, e9, fa, fb, iw, ix, bs, fc, fd, iy, fe, ff int32
	var iz, fg, iA, fh, iB, iC, iD, iE, fi, iF, fj, iG, iH, fk, fl, fm int32
	var fn, fo, fp, W, X, Y, Z, aa, ab, ac, ad, fq, bt, fr, fs, ft int32
	var fu, fv, fw, fx, fy, fz, b6, b7, b8, fA, p, q, r, s, t, fB int32
	var G, fC, b9, ca, cb, cc, cd, ce, aB, cf, cg, ch, fD, fE, ae, af int32
	var ag, ah, ai, aj, ak, al, am, fF, fG, aC, aD, aE, aF, aG, aH, aI int32
	var aJ, aK, aL, aM, aN, aO, aP, aQ, aR, fH, fI, aS, aT, aU, aV, aW int32
	var aX, aY, aZ, a0, a1, a2, a3, a4, a5, fJ, fK, a6, a7, a8, bu, a9 int32
	var ba, fL, ci, bb, bc, bd, be, bf, bg, fM, fN, H, I, J, K, L int32
	var fO, fP, fQ, fR, fS, fT, fU, fV, B, bv, fW, fX, bw, fY, fZ, bx int32
	var f0, f1, f2, by, iI, iJ, iK, bz, f3, f4, bA, f5, f6, bB, f7, f8 int32
	var f9, bh int32
	var iL, iM, iN, iO, ga, gb int64
	var iP, iQ float64
	_, _, _ = gj, gm, iK
	bC = 0
	gc = m.G0
	b = gc - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	cj = m.G1
	iL = *(*int64)(unsafe.Add(a, uint32(cj)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(cj)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = iM
	if l3 == bC {
		goto I
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bD < 0 {
		goto p
	}
	if bD == 0 {
		goto I
	}
	switch l2 {
	case 0:
		goto J
	case 1:
		goto K
	case 2:
		goto L
	case 3:
		goto aN
	default:
	}
aO:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	an = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = an + 47483
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = an + 21106
	gj = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto aP
	}
	ct = an + 4536
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ct
	if l2 < 2 {
		goto aR
	}
	cu = 3
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cu
	gk = m.G13
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	gm = m.Env.PyErr_Format(m, gl, an+104387, b)
	a = m.M
f:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bA == 0 {
		goto q
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < f5 {
		goto q
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = f6
	if f6 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
q:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bB == 0 {
		goto r
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < f7 {
		goto r
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = f8
	if f8 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
r:
	f9 = m.G1
	Fn5516(m, f9+47443, 403, f9+2659)
	a = m.M
	bh = 0
g:
	m.G0 = b + 112
	return bh
p:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bz == 0 {
		goto f
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < f3 {
		goto f
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = f4
	if f4 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
	goto f
M:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = f2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	by = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = by + 47483
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = by + 5039
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = by + 21106
	iI = m.G13
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	iK = m.Env.PyErr_Format(m, iJ, by+104387, b+32)
	a = m.M
	goto p
d:
	gn = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[166])))
	gp = *(*int32)(unsafe.Add(a, uint32(b)+92))
	c = *(*int32)(unsafe.Add(a, uint32(b)+88))
	gq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(gq)+76))
	if cw == 0 {
		goto aT
	}
	gr = m.T0[cw].(func(*base.Module, int32, int32, int32) int32)(m, c, cv, N)
	a = m.M
	cx = gr
aU:
	cy = 0
	if cy <= cx {
		goto aV
	}
	G = 416
b:
	fC = m.G1
	Fn5516(m, fC+47443, G, fC+2659)
	a = m.M
	B = cy
h:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bv == 0 {
		goto s
	}
	fW = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < fW {
		goto s
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = fX
	if fX != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
s:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bw == 0 {
		goto t
	}
	fY = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < fY {
		goto t
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = fZ
	if fZ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
t:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bx == 0 {
		bh = B
		goto g
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < f0 {
		bh = B
		goto g
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = f1
	if f1 != 0 {
		bh = B
		goto g
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
	bh = B
	goto g
I:
	switch l2 + -2 {
	case 0:
		bI = bC
		goto N
	case 1:
		goto aW
	default:
		goto aO
	}
J:
	gd = m.G1
	ge = Fn5653(m, l3, l1+l2<<2, b+64, b+88, l2, bD, gd+47483)
	a = m.M
	if ge < 0 {
		goto p
	}
	cn = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if cn != 0 {
		bj = cn
		goto aX
	}
	gf = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[165])))
	co = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < co {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = co + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bi
	bj = bi
aX:
	if 1 < uint32(l2) {
		N = bj
		goto d
	}
	gg = *(*int32)(unsafe.Add(a, uint32(b+88+l2<<2)))
	if gg == 0 {
		f2 = l2
		goto M
	}
	bH = l2 + 1
	if bH == 2 {
		N = bj
		goto d
	}
	gh = *(*int32)(unsafe.Add(a, uint32(b+88+bH<<2)))
	if gh == 0 {
		f2 = bH
		goto M
	}
	N = bj
	goto d
K:
	bG = *(*int32)(unsafe.Add(a, uint32(l1)))
	cm = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < cm {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = cm + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bG
	goto J
L:
	bF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < cl {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = cl + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bF
	goto K
aN:
	bE = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < ck {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = ck + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bE
	goto L
N:
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < cq {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = cq + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(l1)))
	cr = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < cr {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = cr + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bK
	if bI != 0 {
		N = bI
		goto d
	}
	gi = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[165])))
	cs = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < cs {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = cs + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bl
	N = bl
	goto d
aW:
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cp = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < cp {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = cp + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bk
	bI = bk
	goto N
aP:
	ct = an + 5039
	goto aQ
aR:
	cu = 2
	goto aS
aT:
	gs = m.Env.PyObject_SetAttr(m, c, cv, N)
	a = m.M
	cx = gs
	goto aU
i:
	if J == 0 {
		goto u
	}
	fO = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fO {
		goto u
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fP
	if fP != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
u:
	if I == 0 {
		goto v
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fQ {
		goto v
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fR
	if fR != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
v:
	if K == 0 {
		goto w
	}
	fS = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fS {
		goto w
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fT
	if fT != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
w:
	if L == 0 {
		B = H
		goto h
	}
	fU = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fU {
		B = H
		goto h
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fV
	if fV != 0 {
		B = H
		goto h
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	B = H
	goto h
x:
	fM = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < fM {
		H = bc
		I = bd
		J = be
		K = bf
		L = bg
		goto i
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = fN
	if fN != 0 {
		H = bc
		I = bd
		J = be
		K = bf
		L = bg
		goto i
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
	H = bc
	I = bd
	J = be
	K = bf
	L = bg
	goto i
j:
	fL = m.G1
	Fn5516(m, fL+47443, bu, fL+2659)
	a = m.M
	ci = 0
	if a6 == ci {
		H = ci
		I = a7
		J = a8
		K = a9
		L = ba
		goto i
	}
	bb = a6
	bc = ci
	bd = a7
	be = a8
	bf = a9
	bg = ba
	goto x
y:
	fJ = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fJ {
		a6 = aZ
		a7 = a0
		a8 = a1
		bu = a2
		a9 = a3
		ba = a4
		goto j
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = fK
	if fK != 0 {
		a6 = aZ
		a7 = a0
		a8 = a1
		bu = a2
		a9 = a3
		ba = a4
		goto j
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
	a6 = aZ
	a7 = a0
	a8 = a1
	bu = a2
	a9 = a3
	ba = a4
	goto j
k:
	if aY == 0 {
		a6 = aS
		a7 = aT
		a8 = aU
		bu = aV
		a9 = aW
		ba = aX
		goto j
	}
	aZ = aS
	a0 = aT
	a1 = aU
	a2 = aV
	a3 = aW
	a4 = aX
	a5 = aY
	goto y
z:
	fH = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < fH {
		aS = aK
		aT = aL
		aU = aM
		aV = aN
		aW = aO
		aX = aQ
		aY = aR
		goto k
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = fI
	if fI != 0 {
		aS = aK
		aT = aL
		aU = aM
		aV = aN
		aW = aO
		aX = aQ
		aY = aR
		goto k
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	aS = aK
	aT = aL
	aU = aM
	aV = aN
	aW = aO
	aX = aQ
	aY = aR
	goto k
l:
	if aH == 0 {
		aS = aC
		aT = aD
		aU = aE
		aV = aF
		aW = aG
		aX = aI
		aY = aJ
		goto k
	}
	aK = aC
	aL = aD
	aM = aE
	aN = aF
	aO = aG
	aP = aH
	aQ = aI
	aR = aJ
	goto z
m:
	fF = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < fF {
		aC = ae
		aD = af
		aE = ag
		aF = ah
		aG = ai
		aH = aj
		aI = al
		aJ = am
		goto l
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = fG
	if fG != 0 {
		aC = ae
		aD = af
		aE = ag
		aF = ah
		aG = ai
		aH = aj
		aI = al
		aJ = am
		goto l
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	aC = ae
	aD = af
	aE = ag
	aF = ah
	aG = ai
	aH = aj
	aI = al
	aJ = am
	goto l
O:
	if aB == 0 {
		goto A
	}
	fD = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < fD {
		goto A
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = fE
	if fE != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
A:
	if cf == 0 {
		aC = b9
		aD = ca
		aE = cb
		aF = cc
		aG = cd
		aH = ce
		aI = cg
		aJ = ch
		goto l
	}
	ae = b9
	af = ca
	ag = cb
	ah = cc
	ai = cd
	aj = ce
	ak = cf
	al = cg
	am = ch
	goto m
aV:
	gt = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[167])))
	gu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(gu)+72))
	if cA == 0 {
		goto a6
	}
	gv = m.T0[cA].(func(*base.Module, int32, int32) int32)(m, c, cz)
	a = m.M
	u = gv
a7:
	if u != 0 {
		goto a8
	}
	G = 417
	goto b
a6:
	gw = m.Env.PyObject_GetAttr(m, c, cz)
	a = m.M
	u = gw
	goto a7
a8:
	gx = m.G12
	if u == gx {
		goto P
	}
	gy = m.G11
	if u == gy {
		goto P
	}
	gz = m.G5
	if u != gz {
		goto a9
	}
P:
	gA = m.G12
	cD = base.B2i32(u == gA)
ba:
	cE = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cE {
		goto Q
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cF
	if cF != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
Q:
	if cD == 0 {
		goto bb
	}
	bm = 418
	gB = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[173])))
	v = Fn5503(m, gC)
	a = m.M
	if v == 0 {
		G = bm
		goto b
	}
	gD = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[174])))
	bL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gE = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(gE)+72))
	if cH == 0 {
		goto bc
	}
	gF = m.T0[cH].(func(*base.Module, int32, int32) int32)(m, bL, cG)
	a = m.M
	j = gF
bd:
	cI = 420
	bM = 0
	if j != 0 {
		goto be
	}
	O = 0
	ae = bM
	af = O
	ag = O
	ah = cI
	ai = O
	aj = O
	ak = v
	al = O
	am = O
	goto m
a:
	fB = m.G1
	Fn5516(m, fB+47443, q, fB+2659)
	a = m.M
	bb = p
	bc = 0
	bd = r
	be = f
	bf = s
	bg = t
	goto x
B:
	fA = 0
	p = e
	q = b7
	r = b8
	s = fA
	t = fA
	goto a
R:
	b7 = 427
	b8 = bT
	goto B
S:
	b6 = 0
	aZ = e
	a0 = b6
	a1 = f
	a2 = 427
	a3 = b6
	a4 = b6
	a5 = w
	goto y
C:
	p = k
	q = 434
	r = d
	s = g
	t = 0
	goto a
T:
	aZ = k
	a0 = d
	a1 = f
	a2 = 434
	a3 = g
	a4 = 0
	a5 = y
	goto y
U:
	fy = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < fy {
		goto V
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = fz
	if fz != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
V:
	b9 = fq
	ca = fr
	cb = fs
	cc = ft
	cd = fu
	ce = 0
	aB = fw
	cf = 0
	cg = fv
	ch = fx
	goto O
c:
	fq = W
	bt = X
	fr = Y
	fs = Z
	ft = aa
	fu = ab
	fv = ac
	fw = ad
	fx = 0
	goto U
a9:
	cB = 0
	cC = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	if cB <= cC {
		cD = cC
		goto ba
	}
	ao = 0
	W = cB
	X = u
	Y = ao
	Z = ao
	aa = 417
	ab = ao
	ac = ao
	ad = ao
	goto c
bb:
	c9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c9 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = c9 + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gp
	g0 = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	e = m.Env.PyObject_VectorcallMethod(m, g1, b+64, int32(-2147483646), int32(0))
	a = m.M
	da = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < da {
		goto W
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = db
	if db != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
W:
	if e != 0 {
		goto bg
	}
	G = 424
	goto b
bc:
	gG = m.Env.PyObject_GetAttr(m, bL, cG)
	a = m.M
	j = gG
	goto bd
be:
	bN = *(*int32)(unsafe.Add(a, uint32(j)+4))
	gH = m.G25
	if bN != gH {
		goto bh
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if cJ <= 1073741823 {
		goto bi
	}
	A = j
D:
	cM = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = gU
	gV = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gV
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = A
	gW = *(*int32)(unsafe.Add(a, uint32(A)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(A)+16))
	P = Fn5688(m, b+64, 3, gW+141, cN<<25>>31+int32(uint32(cN)>>2)&7)
	a = m.M
	if P != 0 {
		goto bj
	}
	aq = 0
	ae = bM
	af = aq
	ag = aq
	ah = 419
	ai = aq
	aj = aq
	ak = v
	al = aq
	am = A
	goto m
X:
	if 1073741823 < bO {
		A = bo
		goto D
	}
	cL = bO + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cL
	if cL != 0 {
		A = bo
		goto D
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	A = bo
	goto D
bh:
	gI = m.G24
	if bN != gI {
		goto bk
	}
	gJ = m.G24
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)+44))
	gL = m.T0[gK].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	bn = gL
Y:
	if bn != 0 {
		goto bl
	}
	ap = 0
	ae = bM
	af = ap
	ag = ap
	ah = cI
	ai = ap
	aj = j
	ak = v
	al = ap
	am = ap
	goto m
bi:
	cK = cJ + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = cK
	bO = cK
	bo = j
	goto X
bk:
	gM = m.G23
	if bN == gM {
		gN = m.G23
		gO = *(*int32)(unsafe.Add(a, uint32(gN)+44))
		gP = m.T0[gO].(func(*base.Module, int32) int32)(m, j)
		a = m.M
		bn = gP
		goto Y
	}
	gQ = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[177])))
	gS = m.Env.PyObject_Format(m, j, gR)
	a = m.M
	bn = gS
	goto Y
bl:
	gT = *(*int32)(unsafe.Add(a, uint32(j)))
	bO = gT
	bo = bn
	goto X
bj:
	cO = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cO {
		goto Z
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cP
	if cP != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
Z:
	gX = *(*int32)(unsafe.Add(a, uint32(v)+4))
	gY = m.G22
	if gX == gY {
		goto bm
	}
	cU = b + 104
	cV = -2147483647
	bp = 0
	Q = v
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bp
	cW = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = gZ
	C = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[179])))
	if C == 0 {
		c4 = P
		c5 = bp
		c6 = Q
		goto bo
	}
	cX = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cX {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = cX + 1
bp:
	ar = m.Env.PyObject_Vectorcall(m, Q, cU, cV, C)
	a = m.M
	Fn5484(m, bp)
	a = m.M
	cY = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cY {
		goto aa
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cZ
	if cZ != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aa:
	c0 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < c0 {
		goto ab
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = c1
	if c1 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ab:
	c2 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < c2 {
		goto ac
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = c3
	if c3 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ac:
	if ar != 0 {
		goto bq
	}
	bR = 0
	c4 = bR
	c5 = bR
	c6 = bR
bo:
	R = 0
	b9 = R
	ca = R
	cb = R
	cc = 418
	cd = R
	ce = c4
	aB = c5
	cf = c6
	cg = R
	ch = R
	goto O
bm:
	bP = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(v)+12))
	cQ = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < cQ {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = cQ + 1
br:
	cR = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < cR {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = cR + 1
bs:
	cS = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cS {
		goto ad
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cT
	if cT != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ad:
	cU = b + 100
	cV = 2
	bp = bQ
	Q = bP
	goto bn
bq:
	bS = 0
	Fn5551(m, ar, bS, bS, bS)
	a = m.M
	c7 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < c7 {
		G = bm
		goto b
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = c8
	if c8 != 0 {
		G = bm
		goto b
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	G = bm
	goto b
bg:
	dc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dc {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dc + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	g2 = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bT = 0
	f = m.Env.PyObject_VectorcallMethod(m, g3, b+64, int32(-2147483646), bT)
	a = m.M
	dd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dd {
		goto ae
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = de
	if de != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ae:
	if f == 0 {
		b7 = 425
		b8 = bT
		goto B
	}
	df = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[170])))
	bU = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[171])))
	g5 = *(*int32)(unsafe.Add(a, uint32(bU)+12))
	as = m.Env.X_PyDict_GetItem_KnownHash(m, g4, bU, g5)
	a = m.M
	if as == 0 {
		goto bu
	}
	dg = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dg {
		w = as
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = dg + 1
	w = as
af:
	dj = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[170])))
	bV = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[172])))
	ha = *(*int32)(unsafe.Add(a, uint32(bV)+12))
	at = m.Env.X_PyDict_GetItem_KnownHash(m, g9, bV, ha)
	a = m.M
	if at == 0 {
		goto bv
	}
	dk = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dk {
		D = at
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = dk + 1
	D = at
ag:
	dn = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dn {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = dn + 1
bw:
	do = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = he
	hf = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	dp = 0
	au = m.Env.PyObject_VectorcallMethod(m, hf, b+64, int32(-2147483646), dp)
	a = m.M
	dq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dq {
		goto ah
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dr
	if dr != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ah:
	if au != 0 {
		goto bx
	}
	ds = 0
	aK = e
	aL = ds
	aM = f
	aN = 427
	aO = ds
	aP = D
	aQ = dp
	aR = w
	goto z
bu:
	dh = m.Env.PyErr_Occurred(m)
	a = m.M
	if dh == 0 {
		goto by
	}
	g6 = m.G17
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	g8 = m.Env.PyErr_GivenExceptionMatches(m, dh, g7)
	a = m.M
	if g8 == 0 {
		goto R
	}
	m.Env.PyErr_Clear(m)
	a = m.M
by:
	di = Fn5519(m, bU)
	a = m.M
	if di == 0 {
		goto R
	}
	w = di
	goto af
bv:
	dl = m.Env.PyErr_Occurred(m)
	a = m.M
	if dl == 0 {
		goto bz
	}
	hb = m.G17
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	hd = m.Env.PyErr_GivenExceptionMatches(m, dl, hc)
	a = m.M
	if hd == 0 {
		goto S
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bz:
	dm = Fn5519(m, bV)
	a = m.M
	if dm == 0 {
		goto S
	}
	D = dm
	goto ag
bx:
	hg = *(*int32)(unsafe.Add(a, uint32(w)+4))
	hh = m.G22
	if hg == hh {
		goto bA
	}
	S = 0
	dx = b + 68
	dy = -2147483646
	av = w
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	d = Fn5509(m, av, dx, dy)
	a = m.M
	if S == 0 {
		goto E
	}
	dz = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dz {
		goto E
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dA
	if dA != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
E:
	dB = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dB {
		goto ai
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dC
	if dC != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ai:
	dD = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dD {
		goto aj
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dE
	if dE != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aj:
	dF = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dF {
		goto ak
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dG
	if dG != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
ak:
	if d != 0 {
		goto bC
	}
	b7 = 427
	b8 = 0
	goto B
bA:
	bW = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bX = *(*int32)(unsafe.Add(a, uint32(w)+12))
	dt = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < dt {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = dt + 1
bD:
	du = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < du {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = du + 1
bE:
	dv = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dv {
		goto al
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dw
	if dw != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
al:
	S = bX
	dx = b + 64
	dy = 3
	av = bW
	goto bB
bC:
	hi = m.G5
	if d != hi {
		goto bF
	}
	h = e
	o = 0
F:
	eQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eQ {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eQ + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	h6 = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	eR = 0
	br = m.Env.PyObject_VectorcallMethod(m, h7, b+64, int32(-2147483646), eR)
	a = m.M
	eS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eS {
		goto am
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eT
	if eT != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
am:
	h8 = m.G5
	if br != 0 {
		goto bH
	}
	p = h
	q = 437
	r = h8
	s = o
	t = eR
	goto a
bF:
	dH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dH {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dH + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	hj = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bq = 0
	g = m.Env.PyObject_VectorcallMethod(m, hk, b+64, int32(-2147483646), bq)
	a = m.M
	dI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dI {
		goto an
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dJ
	if dJ != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
an:
	if g == 0 {
		p = e
		q = 429
		r = d
		s = 0
		t = bq
		goto a
	}
	dK = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+52))
	dM = *(*int32)(unsafe.Add(a, uint32(dK)+56))
	if dM == 0 {
		goto ao
	}
	dN = *(*int32)(unsafe.Add(a, uint32(dM)+4))
	if dN == 0 {
		goto ao
	}
	hl = m.T0[dN].(func(*base.Module, int32, int32) int32)(m, f, d)
	a = m.M
	n = hl
ap:
	dO = 430
	if n == 0 {
		p = e
		q = dO
		r = d
		s = g
		t = bq
		goto a
	}
	hp = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[184])))
	if n != dP {
		goto bJ
	}
	aw = 1
n:
	dT = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dT {
		goto aq
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dU
	if dU != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aq:
	if aw == 0 {
		U = e
		V = d
		goto G
	}
	hv = m.G5
	if g == hv {
		U = e
		V = d
		goto G
	}
	hw = m.Env.PyObject_Size(m, e)
	a = m.M
	switch hw + 1 {
	case 0:
		p = e
		q = dO
		r = d
		s = g
		t = bq
		goto a
	default:
		U = e
		V = d
	case 2:
		goto bK
	}
G:
	h4 = m.G5
	eN = *(*int32)(unsafe.Add(a, uint32(h4)))
	if 1073741823 < eN {
		goto bL
	}
	h5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(h5))) = eN + 1
bL:
	eO = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < eO {
		h = U
		o = g
		goto F
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = eP
	if eP != 0 {
		h = U
		o = g
		goto F
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	h = U
	o = g
	goto F
ao:
	if dL == 0 {
		goto bM
	}
	hm = *(*int32)(unsafe.Add(a, uint32(dL)+12))
	if hm != 0 {
		hn = Fn5520(m, f, d)
		a = m.M
		n = hn
		goto ap
	}
bM:
	ho = Fn5521(m, f, d)
	a = m.M
	n = ho
	goto ap
bJ:
	dQ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	hq = m.G24
	if dQ != hq {
		goto bN
	}
	hr = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if hr&-6 != 8 {
		aw = 0
		goto n
	}
	hu = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aw = base.B2i32(hu == 1)
	goto n
bN:
	hs = m.G23
	if dQ == hs {
		iP = *(*float64)(unsafe.Add(a, uint32(n)+8))
		aw = base.F64_eq(iP, float64(1))
		goto n
	}
	dR = 0
	ht = m.Env.PyObject_RichCompare(m, n, dP, int32(2))
	a = m.M
	dS = Fn5669(m, ht)
	a = m.M
	if dR <= dS {
		aw = dS
		goto n
	}
	W = e
	X = n
	Y = d
	Z = f
	aa = 430
	ab = g
	ac = dR
	ad = 0
	goto c
bK:
	dV = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dV {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = dV + 1
bO:
	bY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bY
	hx = m.G1
	hy = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	k = m.Env.PyObject_VectorcallMethod(m, hy, b+64, int32(-2147483647), bY)
	a = m.M
	dW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dW {
		goto ar
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dX
	if dX != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ar:
	if k == 0 {
		p = e
		q = 432
		r = d
		s = g
		t = bY
		goto a
	}
	dY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dY {
		goto as
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dZ
	if dZ != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
as:
	d0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < d0 {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = d0 + 1
bP:
	d1 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)+52))
	d3 = *(*int32)(unsafe.Add(a, uint32(d1)+56))
	if d3 == 0 {
		goto at
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+4))
	if d4 == 0 {
		goto at
	}
	hz = m.T0[d4].(func(*base.Module, int32, int32) int32)(m, f, d)
	a = m.M
	i = hz
au:
	bZ = 433
	d5 = 0
	if i != 0 {
		goto bQ
	}
	W = k
	X = d
	Y = d
	Z = f
	aa = bZ
	ab = g
	ac = d5
	ad = 0
	goto c
at:
	if d2 == 0 {
		goto bR
	}
	hA = *(*int32)(unsafe.Add(a, uint32(d2)+12))
	if hA != 0 {
		hB = Fn5520(m, f, d)
		a = m.M
		i = hB
		goto au
	}
bR:
	hC = Fn5521(m, f, d)
	a = m.M
	i = hC
	goto au
bQ:
	d6 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	hD = m.G24
	hE = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[184])))
	if d6 != hD {
		goto bS
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if b0&1 == 0 {
		goto bT
	}
	hF = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	x = hF
e:
	if x != 0 {
		goto bU
	}
	fq = k
	bt = d
	fr = d
	fs = f
	ft = bZ
	fu = g
	fv = d5
	fw = 0
	fx = i
	goto U
bV:
	ea = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if d8 != 0 {
		goto bW
	}
	eb = ea
bX:
	hO = m.Env.PyLong_FromLong(m, eb+-1)
	a = m.M
	x = hO
	goto e
bS:
	hL = m.G23
	if d6 != hL {
		goto bY
	}
	iQ = *(*float64)(unsafe.Add(a, uint32(i)+8))
	hM = m.Env.PyFloat_FromDouble(m, base.F64_add(iQ, float64(-1)))
	a = m.M
	x = hM
	goto e
bT:
	d8 = b0 & 2
	d9 = int32(uint32(b0) >> 3)
	if d9 == 1 {
		goto bV
	}
	if d9 != 2 {
		goto bZ
	}
	iN = int64(*(*uint32)(unsafe.Add(a, uint32(i)+16)))
	iO = int64(*(*uint32)(unsafe.Add(a, uint32(i)+12)))
	ga = iN<<30 | iO
	if d8 != 0 {
		goto b0
	}
	gb = ga
b1:
	hG = m.Env.PyLong_FromLongLong(m, gb+-1)
	a = m.M
	x = hG
	goto e
bZ:
	hH = m.G24
	hI = *(*int32)(unsafe.Add(a, uint32(hH)+48))
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)+4))
	hK = m.T0[hJ].(func(*base.Module, int32, int32) int32)(m, i, d7)
	a = m.M
	x = hK
	goto e
b0:
	gb = 0 - ga
	goto b1
bY:
	hN = m.Env.PyNumber_InPlaceSubtract(m, i, d7)
	a = m.M
	x = hN
	goto e
bW:
	eb = 0 - ea
	goto bX
bU:
	ec = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ec {
		goto av
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ed
	if ed != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
av:
	ee = 0
	hP = m.Env.PyObject_SetItem(m, f, d, x)
	a = m.M
	if !(ee <= hP) {
		W = k
		X = d
		Y = d
		Z = f
		aa = bZ
		ab = g
		ac = ee
		ad = x
		goto c
	}
	ef = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ef {
		goto aw
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = eg
	if eg != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aw:
	eh = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eh {
		goto ax
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ei
	if ei != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ax:
	ej = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[170])))
	b1 = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[171])))
	hR = *(*int32)(unsafe.Add(a, uint32(b1)+12))
	ax = m.Env.X_PyDict_GetItem_KnownHash(m, hQ, b1, hR)
	a = m.M
	if ax == 0 {
		goto b2
	}
	ek = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ek {
		y = ax
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = ek + 1
	y = ax
ay:
	en = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[170])))
	b2 = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[172])))
	hW = *(*int32)(unsafe.Add(a, uint32(b2)+12))
	ay = m.Env.X_PyDict_GetItem_KnownHash(m, hV, b2, hW)
	a = m.M
	if ay == 0 {
		goto b3
	}
	eo = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < eo {
		E = ay
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = eo + 1
	E = ay
az:
	er = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < er {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = er + 1
b4:
	es = m.G1
	h0 = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h0
	h1 = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	et = 0
	az = m.Env.PyObject_VectorcallMethod(m, h1, b+64, int32(-2147483646), et)
	a = m.M
	eu = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eu {
		goto aA
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ev
	if ev != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aA:
	if az != 0 {
		goto b5
	}
	aK = k
	aL = d
	aM = f
	aN = 434
	aO = g
	aP = E
	aQ = et
	aR = y
	goto z
b2:
	el = m.Env.PyErr_Occurred(m)
	a = m.M
	if el == 0 {
		goto b6
	}
	hS = m.G17
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	hU = m.Env.PyErr_GivenExceptionMatches(m, el, hT)
	a = m.M
	if hU == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b6:
	em = Fn5519(m, b1)
	a = m.M
	if em == 0 {
		goto C
	}
	y = em
	goto ay
b3:
	ep = m.Env.PyErr_Occurred(m)
	a = m.M
	if ep == 0 {
		goto b7
	}
	hX = m.G17
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	hZ = m.Env.PyErr_GivenExceptionMatches(m, ep, hY)
	a = m.M
	if hZ == 0 {
		goto T
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b7:
	eq = Fn5519(m, b2)
	a = m.M
	if eq == 0 {
		goto T
	}
	E = eq
	goto az
b5:
	h2 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	h3 = m.G22
	if h2 == h3 {
		goto b8
	}
	T = 0
	eA = -2147483646
	eB = b + 68
	aA = y
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = T
	eC = Fn5509(m, aA, eB, eA)
	a = m.M
	if T == 0 {
		goto H
	}
	eD = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eD {
		goto H
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = eE
	if eE != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
H:
	eF = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eF {
		goto aB
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eG
	if eG != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aB:
	eH = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < eH {
		goto aC
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = eI
	if eI != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aC:
	eJ = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < eJ {
		goto aD
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = eK
	if eK != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aD:
	if eC == 0 {
		goto C
	}
	eL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eL {
		goto aE
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eM
	if eM != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aE:
	U = k
	V = eC
	goto G
b8:
	b3 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(y)+12))
	ew = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < ew {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = ew + 1
ca:
	ex = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < ex {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = ex + 1
cb:
	ey = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ey {
		goto aF
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ez
	if ez != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aF:
	T = b4
	eA = 3
	eB = b + 64
	aA = b3
	goto b9
bH:
	eU = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < eU {
		goto aG
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = eV
	if eV != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
aG:
	eW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eW {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eW + 1
cc:
	b5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b5
	h9 = m.G1
	ia = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	l = m.Env.PyObject_VectorcallMethod(m, ia, b+64, int32(-2147483647), b5)
	a = m.M
	eX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eX {
		goto aH
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eY
	if eY != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aH:
	ib = m.G5
	if l == 0 {
		p = h
		q = 438
		r = ib
		s = o
		t = b5
		goto a
	}
	ic = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[187])))
	id = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e0 = *(*int32)(unsafe.Add(a, uint32(id)+72))
	if e0 == 0 {
		goto cd
	}
	ie = m.T0[e0].(func(*base.Module, int32, int32) int32)(m, c, eZ)
	a = m.M
	z = ie
ce:
	ih = m.G5
	if z != 0 {
		goto cf
	}
	p = h
	q = 440
	r = ih
	s = o
	t = l
	goto a
cd:
	ig = m.Env.PyObject_GetAttr(m, c, eZ)
	a = m.M
	z = ig
	goto ce
cf:
	ii = m.G12
	if z == ii {
		goto aI
	}
	ij = m.G11
	if z == ij {
		goto aI
	}
	ik = m.G5
	if z != ik {
		goto cg
	}
aI:
	il = m.G12
	e3 = base.B2i32(z == il)
ch:
	e4 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < e4 {
		goto aJ
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = e5
	if e5 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aJ:
	if e3 == 0 {
		goto o
	}
	in = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[187])))
	io = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e7 = *(*int32)(unsafe.Add(a, uint32(io)+72))
	if e7 == 0 {
		goto ci
	}
	ip = m.T0[e7].(func(*base.Module, int32, int32) int32)(m, c, e6)
	a = m.M
	F = ip
cj:
	ir = m.G5
	if F != 0 {
		goto ck
	}
	p = h
	q = 441
	r = ir
	s = o
	t = l
	goto a
cg:
	e1 = 0
	e2 = m.Env.PyObject_IsTrue(m, z)
	a = m.M
	im = m.G5
	if e1 <= e2 {
		e3 = e2
		goto ch
	}
	W = h
	X = z
	Y = im
	Z = f
	aa = 440
	ab = o
	ac = l
	ad = e1
	goto c
o:
	fb = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fb {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = fb + 1
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	iw = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	bs = m.Env.PyObject_VectorcallMethod(m, ix, b+64, int32(-2147483646), int32(0))
	a = m.M
	fc = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fc {
		goto aK
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fd
	if fd != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aK:
	iy = m.G5
	if bs != 0 {
		goto cm
	}
	p = h
	q = 443
	r = iy
	s = o
	t = l
	goto a
ci:
	iq = m.Env.PyObject_GetAttr(m, c, e6)
	a = m.M
	F = iq
	goto cj
ck:
	e8 = 0
	is = m.G1
	it = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[189])))
	iu = m.Env.PyObject_SetItem(m, h, it, F)
	a = m.M
	iv = m.G5
	if !(e8 <= iu) {
		W = h
		X = F
		Y = iv
		Z = f
		aa = 441
		ab = o
		ac = l
		ad = e8
		goto c
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < e9 {
		goto o
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fa
	if fa != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto o
cm:
	fe = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fe {
		goto aL
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ff
	if ff != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aL:
	iz = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[167])))
	iA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fh = *(*int32)(unsafe.Add(a, uint32(iA)+76))
	if fh == 0 {
		goto cn
	}
	iB = m.G12
	iC = m.T0[fh].(func(*base.Module, int32, int32, int32) int32)(m, c, fg, iB)
	a = m.M
	fi = iC
co:
	iF = m.G5
	if 0 <= fi {
		goto cp
	}
	fo = 449
	fp = iF
cq:
	p = bs
	q = fo
	r = fp
	s = o
	t = l
	goto a
cn:
	iD = m.G12
	iE = m.Env.PyObject_SetAttr(m, c, fg, iD)
	a = m.M
	fi = iE
	goto co
cp:
	fj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fj {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fj + 1
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bs
	iG = m.G1
	iH = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	fk = m.Env.PyObject_VectorcallMethod(m, iH, b+64, int32(-2147483646), int32(0))
	a = m.M
	fl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fl {
		goto aM
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fm
	if fm != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aM:
	fn = m.G5
	if fk != 0 {
		bb = bs
		bc = fk
		bd = fn
		be = f
		bf = o
		bg = l
		goto x
	}
	fo = 450
	fp = fn
	goto cq
}
func Fn7321(m *base.Module) int32 {
	a := m.M
	var B, b, e, C, D, i, c, E, F, G, H, I, J, K, j, d int32
	var L, N, O, P, Q, R, k, f, S, l, n, T, o, p, U, q int32
	var g, V, W, r, h, X, Y, s, t, Z, u, v, aa, w, ab, ac int32
	var x, y, z, A int32
	var ad, ae int64
	B = m.G0
	b = B - 32
	m.G0 = b
	e = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	D = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D
	i = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[193]))) = i
	if i == 0 {
		goto a
	}
	c = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	F = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = F
	G = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = G
	H = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H
	I = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = I
	J = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = J
	K = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = K
	j = m.Env.PyTuple_FromArray(m, b, int32(7))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[201]))) = j
	if j == 0 {
		goto a
	}
	d = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	N = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = N
	O = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = O
	P = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = R
	k = m.Env.PyTuple_FromArray(m, b, int32(6))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[202]))) = k
	if k == 0 {
		goto a
	}
	f = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = S
	ad = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[204])))
	*(*int64)(unsafe.Add(a, uint32(b))) = ad
	l = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[205]))) = l
	if l == 0 {
		goto a
	}
	n = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	o = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[207]))) = o
	if o == 0 {
		goto a
	}
	p = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b))) = U
	q = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[209]))) = q
	if q == 0 {
		goto a
	}
	g = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	W = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = W
	r = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[211]))) = r
	if r == 0 {
		goto a
	}
	h = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b))) = X
	Y = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Y
	s = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[214]))) = s
	if s == 0 {
		goto a
	}
	t = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	u = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[216]))) = u
	if u == 0 {
		goto a
	}
	v = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aa
	w = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[218]))) = w
	if w == 0 {
		goto a
	}
	ab = m.G5
	*(*int32)(unsafe.Add(a, uint32(b))) = ab
	ac = m.G1
	x = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[219]))) = x
	if x == 0 {
		goto a
	}
	y = m.G1
	ae = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[191])))
	*(*int64)(unsafe.Add(a, uint32(b))) = ae
	z = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[220]))) = z
	if z != 0 {
		A = 0
		goto b
	}
a:
	A = -1
b:
	m.G0 = b + 32
	return A
}
func Fn8455(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var gQ, b, cK, gR, bF, cL, b4, cM, b5, cN, b6, gS, gT, b7, cO, b8 int32
	var cP, bG, gU, gV, gW, b9, gX, gY, cQ, ca, cb, cR, gZ, cS, cT, cc int32
	var ak, al, g0, g1, g2, g3, cU, g4, cV, k, g, g5, cW, g6, g7, cX int32
	var cY, cZ, g8, c0, g9, c1, ha, hb, am, C, hc, hd, d, c2, c3, c4 int32
	var c5, c6, he, hf, c7, bH, c8, c9, da, db, dc, dd, de, hg, hh, df int32
	var e, dg, dh, di, dj, dk, hi, hj, dl, l, dm, dn, do, hk, hl, hm int32
	var hn, dp, dq, bI, dr, T, ds, dt, du, dv, c, ho, hp, hq, hr, dw int32
	var dx, dy, hs, dz, ht, dA, hu, hv, r, hw, dB, hx, dC, hy, hz, j int32
	var dD, dE, dF, hA, hB, hC, hD, dG, dH, cd, dI, U, dJ, ce, dK, f int32
	var aM, hE, dL, hF, hG, cf, dM, hH, dN, dO, hI, bJ, dP, hJ, aN, cg int32
	var dQ, ch, dR, dS, dT, dU, aO, dV, ci, cj, ck, hK, hL, cl, dW, hM int32
	var cm, dX, hN, dY, dZ, s, hO, hP, hQ, hR, hS, bK, d0, d1, hT, hU int32
	var hV, d2, hW, hX, d3, hY, hZ, h0, h1, h2, d4, h3, h4, h5, h6, t int32
	var h7, h8, h9, ia, ib, bL, d5, d6, ic, id, aP, d7, bM, u, ie, ig int32
	var ih, ii, ij, bN, d8, d9, cn, co, D, ea, h, eb, ec, ik, ed, il int32
	var ee, im, in, v, io, ef, ip, eg, iq, ir, eh, ei, ej, ek, is, el int32
	var it, em, iu, iv, w, iw, en, ix, eo, iy, iz, ep, eq, er, es, iA int32
	var et, iB, eu, iC, iD, ev, ew, ex, E, F, G, H, ey, ez, iE, iF int32
	var bO, i, eA, eB, iG, eC, iH, cp, iI, aQ, eD, eE, iJ, iK, iL, eF int32
	var x, iM, eG, iN, eH, iO, iP, o, eI, eJ, eK, eL, eM, eN, eO, iQ int32
	var eP, iR, eQ, iS, iT, y, eR, iU, eS, iV, eT, iW, iX, an, eU, eV int32
	var eW, iY, iZ, cq, cr, eX, eY, eZ, e0, e1, ao, aR, e2, e3, I, e4 int32
	var e5, e6, e7, e8, e9, i0, fa, i1, fb, i2, i3, z, fc, aS, aT, aU int32
	var fd, i4, fe, i5, ff, i6, i7, fg, fh, fi, fj, fk, fl, fm, fn, fo int32
	var fp, fq, fr, fs, ft, i8, i9, fu, n, fv, fw, ja, jb, jc, J, jd int32
	var fx, je, fy, jf, jg, p, fz, fA, jh, fB, ji, fC, jj, jk, A, fD int32
	var fE, jl, fF, jm, fG, jn, jo, K, fH, fI, jp, jq, cs, ct, fJ, fK int32
	var fL, fM, aV, fN, fO, V, jr, js, W, fP, L, fQ, fR, fS, fT, fU int32
	var fV, fW, jt, fX, ju, fY, jv, jw, B, jx, fZ, jy, f0, jz, jA, f1 int32
	var f2, f3, f4, f5, f6, f7, f8, f9, ga, gb, cu, cv, cw, cx, bP, gc int32
	var gd, ge, gf, gg, gh, gi, gj, cy, cz, cA, cB, cC, cD, cE, cF, cG int32
	var cH, cI, ap, aq, ar, as, at, au, av, aw, ax, ay, az, gk, gl, aA int32
	var aB, aC, aD, aE, aF, aG, aH, aI, aJ, aW, aX, aY, aZ, a0, a1, a2 int32
	var a3, a4, a5, gm, gn, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg int32
	var bh, bi, bj, bk, bl, bm, bn, gp, gq, bo, bp, bq, br, bs, bt, bu int32
	var bv, bQ, bR, bS, bT, bU, bV, bW, bX, gr, gs, bw, bx, by, bz, bA int32
	var bY, bB, gt, cJ, N, O, P, Q, R, gu, X, Y, Z, aa, ab, ac int32
	var ad, gv, gw, ae, af, ag, ah, ai, aj, gx, gy, gz, gA, gB, gC, gD int32
	var gE, gF, gG, q, S, bZ, gH, gI, b0, gJ, gK, bC, b1, jB, jC, jD int32
	var b2, gL, gM, b3, gN, gO, gP, bD, bE int32
	var jE int64
	var jF, jG, aK, aL float64
	_, _ = gW, jD
	gQ = m.G0
	b = gQ - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	cK = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gR
	jE = *(*int64)(unsafe.Add(a, uint32(cK)+uint32(_consts[222])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = jE
	if l3 == 0 {
		goto K
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bF < 0 {
		goto i
	}
	if bF == 0 {
		goto K
	}
	cL = l1 + l2<<2
	switch l2 {
	case 0:
		goto aG
	case 1:
		goto L
	case 2:
		goto aH
	default:
	}
aI:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	bG = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bG + 44164
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bG + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bG + 21106
	gU = m.G13
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	gW = m.Env.PyErr_Format(m, gV, bG+104387, b)
	a = m.M
j:
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if b3 == 0 {
		goto u
	}
	gN = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < gN {
		goto u
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = gO
	if gO != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
u:
	gP = m.G1
	Fn8287(m, gP+44134, 516, gP+1665)
	a = m.M
	bD = b
	bE = 0
k:
	m.G0 = bD + 80
	return bE
i:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if b2 == 0 {
		goto j
	}
	gL = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < gL {
		goto j
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = gM
	if gM != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
	goto j
g:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	b1 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b1 + 44164
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b1 + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b1 + 21106
	jB = m.G13
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	jD = m.Env.PyErr_Format(m, jC, b1+104387, b+32)
	a = m.M
	goto i
aJ:
	bC = ak + 2
	goto g
aK:
	bC = ak + 3
	goto g
l:
	g4 = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[223])))
	k = *(*int32)(unsafe.Add(a, uint32(b)+60))
	g = *(*int32)(unsafe.Add(a, uint32(b)+56))
	g5 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(g5)+76))
	if cW == 0 {
		goto aL
	}
	g6 = m.T0[cW].(func(*base.Module, int32, int32, int32) int32)(m, g, cV, k)
	a = m.M
	cX = g6
aM:
	cY = 0
	if cY <= cX {
		goto aN
	}
	gF = 517
aO:
	gG = m.G1
	Fn8287(m, gG+44134, gF, gG+1665)
	a = m.M
	q = b
	S = cY
m:
	bZ = *(*int32)(unsafe.Add(a, uint32(q)+56))
	if bZ == 0 {
		goto v
	}
	gH = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < gH {
		goto v
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = gI
	if gI != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
v:
	b0 = *(*int32)(unsafe.Add(a, uint32(q)+60))
	if b0 == 0 {
		bD = q
		bE = S
		goto k
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < gJ {
		bD = q
		bE = S
		goto k
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = gK
	if gK != 0 {
		bD = q
		bE = S
		goto k
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
	bD = q
	bE = S
	goto k
M:
	cQ = (2 - l2) & 3
	if cQ == 0 {
		cc = l2
		goto aP
	}
	ca = l2
	cb = b + 56 + l2<<2
	cR = cQ
aQ:
	gZ = *(*int32)(unsafe.Add(a, uint32(cb)))
	if gZ == 0 {
		bC = ca
		goto g
	}
	cS = ca + 1
	cT = cR + -1
	if cT != 0 {
		ca = cS
		cb = cb + 4
		cR = cT
		goto aQ
	}
	cc = cS
aP:
	if uint32(l2+1) < 3 {
		goto l
	}
	ak = cc
	al = b + 56 + cc<<2
aR:
	g0 = *(*int32)(unsafe.Add(a, uint32(al)))
	if g0 == 0 {
		bC = ak
		goto g
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(al+4)))
	if g1 != 0 {
		goto aS
	}
	bC = ak + 1
	goto g
aG:
	b9 = 0
	gX = m.G1
	gY = Fn8405(m, l3, cL, b+64, b9, b+56, l2, bF, gX+44164, b9)
	a = m.M
	if gY < b9 {
		goto i
	}
	goto M
K:
	if l2 != 2 {
		goto aI
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	cO = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < cO {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = cO + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < cP {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = cP + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b8
	goto l
L:
	b5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	cN = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < cN {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = cN + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b5
	b6 = 0
	gS = m.G1
	gT = Fn8405(m, l3, cL, b+64, b6, b+56, l2, bF, gS+44164, b6)
	a = m.M
	if gT < b6 {
		goto i
	}
	if 1 < uint32(l2) {
		goto l
	}
	goto M
aH:
	b4 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < cM {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = cM + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b4
	goto L
aS:
	g2 = *(*int32)(unsafe.Add(a, uint32(al+8)))
	if g2 == 0 {
		goto aJ
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(al+12)))
	if g3 == 0 {
		goto aK
	}
	cU = ak + 4
	if cU != 2 {
		ak = cU
		al = al + 16
		goto aR
	}
	goto l
aL:
	g7 = m.Env.PyObject_SetAttr(m, g, cV, k)
	a = m.M
	cX = g7
	goto aM
aN:
	cZ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cZ {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = cZ + 1
aX:
	g8 = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[224])))
	g9 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(g9)+72))
	if c1 == 0 {
		goto aY
	}
	ha = m.T0[c1].(func(*base.Module, int32, int32) int32)(m, g, c0)
	a = m.M
	am = ha
aZ:
	if am != 0 {
		goto a0
	}
	C = 0
	ap = C
	aq = k
	ar = b
	as = C
	at = C
	au = C
	av = C
	aw = 518
	ax = C
	ay = C
	az = C
w:
	gk = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < gk {
		aA = ap
		aB = ar
		aC = as
		aD = at
		aE = au
		aF = av
		aG = aw
		aH = ax
		aI = ay
		aJ = az
		goto n
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = gl
	if gl != 0 {
		aA = ap
		aB = ar
		aC = as
		aD = at
		aE = au
		aF = av
		aG = aw
		aH = ax
		aI = ay
		aJ = az
		goto n
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	aA = ap
	aB = ar
	aC = as
	aD = at
	aE = au
	aF = av
	aG = aw
	aH = ax
	aI = ay
	aJ = az
n:
	if aD == 0 {
		a6 = aA
		a7 = aB
		a8 = aC
		a9 = aE
		ba = aF
		bb = aG
		bc = aH
		bd = aI
		be = aJ
		goto x
	}
	aW = aA
	aX = aB
	aY = aC
	aZ = aD
	a0 = aE
	a1 = aF
	a2 = aG
	a3 = aH
	a4 = aI
	a5 = aJ
N:
	gm = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < gm {
		a6 = aW
		a7 = aX
		a8 = aY
		a9 = a0
		ba = a1
		bb = a2
		bc = a3
		bd = a4
		be = a5
		goto x
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = gn
	if gn != 0 {
		a6 = aW
		a7 = aX
		a8 = aY
		a9 = a0
		ba = a1
		bb = a2
		bc = a3
		bd = a4
		be = a5
		goto x
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
	a6 = aW
	a7 = aX
	a8 = aY
	a9 = a0
	ba = a1
	bb = a2
	bc = a3
	bd = a4
	be = a5
x:
	if bd == 0 {
		bo = a6
		bp = a7
		bq = a8
		br = a9
		bs = ba
		bt = bb
		bu = bc
		bv = be
		goto y
	}
	bf = a6
	bg = a7
	bh = a8
	bi = a9
	bj = ba
	bk = bb
	bl = bc
	bm = bd
	bn = be
O:
	gp = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < gp {
		bo = bf
		bp = bg
		bq = bh
		br = bi
		bs = bj
		bt = bk
		bu = bl
		bv = bn
		goto y
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = gq
	if gq != 0 {
		bo = bf
		bp = bg
		bq = bh
		br = bi
		bs = bj
		bt = bk
		bu = bl
		bv = bn
		goto y
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
	bo = bf
	bp = bg
	bq = bh
	br = bi
	bs = bj
	bt = bk
	bu = bl
	bv = bn
y:
	if bv == 0 {
		bw = bo
		bx = bp
		by = bq
		bz = br
		bA = bs
		bY = bt
		bB = bu
		goto z
	}
	bQ = bo
	bR = bp
	bS = bq
	bT = br
	bU = bs
	bV = bt
	bW = bu
	bX = bv
a1:
	gr = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < gr {
		bw = bQ
		bx = bR
		by = bS
		bz = bT
		bA = bU
		bY = bV
		bB = bW
		goto z
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = gs
	if gs != 0 {
		bw = bQ
		bx = bR
		by = bS
		bz = bT
		bA = bU
		bY = bV
		bB = bW
		goto z
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
	bw = bQ
	bx = bR
	by = bS
	bz = bT
	bA = bU
	bY = bV
	bB = bW
z:
	gt = m.G1
	Fn8287(m, gt+44134, bY, gt+1665)
	a = m.M
	cJ = 0
	if by == cJ {
		ae = bw
		af = bx
		ag = cJ
		ah = bz
		ai = bA
		aj = bB
		goto A
	}
	X = bw
	Y = bx
	Z = by
	aa = cJ
	ab = bz
	ac = bA
	ad = bB
o:
	gv = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < gv {
		ae = X
		af = Y
		ag = aa
		ah = ab
		ai = ac
		aj = ad
		goto A
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = gw
	if gw != 0 {
		ae = X
		af = Y
		ag = aa
		ah = ab
		ai = ac
		aj = ad
		goto A
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	ae = X
	af = Y
	ag = aa
	ah = ab
	ai = ac
	aj = ad
A:
	if ae == 0 {
		goto B
	}
	gx = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gx {
		goto B
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = gy
	if gy != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
B:
	if ah == 0 {
		goto C
	}
	gz = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gz {
		goto C
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = gA
	if gA != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
C:
	if ai == 0 {
		goto D
	}
	gB = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gB {
		goto D
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gC
	if gC != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
D:
	if aj == 0 {
		q = af
		S = ag
		goto m
	}
	gD = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < gD {
		q = af
		S = ag
		goto m
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = gE
	if gE != 0 {
		q = af
		S = ag
		goto m
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	q = af
	S = ag
	goto m
aY:
	hb = m.Env.PyObject_GetAttr(m, g, c0)
	a = m.M
	am = hb
	goto aZ
c:
	gu = m.G1
	Fn8287(m, gu+44134, O, gu+1665)
	a = m.M
	X = N
	Y = b
	Z = d
	aa = 0
	ab = P
	ac = Q
	ad = R
	goto o
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = am
	hc = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	d = m.Env.PyObject_VectorcallMethod(m, hd, b+64, int32(-2147483646), int32(0))
	a = m.M
	c2 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < c2 {
		goto P
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = c3
	if c3 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
P:
	c4 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < c4 {
		goto Q
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = c5
	if c5 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
Q:
	if d == 0 {
		gF = 518
		goto aO
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < c6 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = c6 + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	he = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	c7 = 0
	bH = m.Env.PyObject_VectorcallMethod(m, hf, b+64, int32(-2147483646), c7)
	a = m.M
	c8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < c8 {
		goto R
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = c9
	if c9 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
R:
	if bH != 0 {
		goto a3
	}
	da = 0
	E = c7
	F = 519
	G = da
	H = da
d:
	N = E
	O = F
	P = G
	Q = H
	R = 0
	goto c
S:
	cI = 0
	if cz == cI {
		aA = cy
		aB = cA
		aC = cB
		aD = cC
		aE = cD
		aF = cE
		aG = cF
		aH = cG
		aI = cH
		aJ = cI
		goto n
	}
	ap = cy
	aq = cz
	ar = cA
	as = cB
	at = cC
	au = cD
	av = cE
	aw = cF
	ax = cG
	ay = cH
	az = cI
	goto w
T:
	gi = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < gi {
		goto U
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = gj
	if gj != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
U:
	cy = e
	cz = gh
	cA = b
	cB = d
	cC = gc
	cD = c
	cE = gd
	cF = ge
	cG = gg
	cH = gf
	goto S
p:
	fs = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fs {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fs + 1
a4:
	ft = m.G1
	i8 = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i8
	i9 = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	fu = 0
	n = m.Env.PyObject_VectorcallMethod(m, i9, b+64, int32(-2147483646), fu)
	a = m.M
	fv = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fv {
		goto V
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fw
	if fw != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
V:
	if n != 0 {
		goto a5
	}
	N = e
	O = 529
	P = c
	Q = i
	R = fu
	goto c
a6:
	fo = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fo {
		goto W
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fp
	if fp != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
W:
	fq = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fq {
		goto p
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fr
	if fr != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto p
X:
	fn = 0
	bP = fi
	gc = fj
	gd = fk
	ge = fl
	gf = fm
	gg = fn
	gh = fn
	goto T
a7:
	i4 = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[229])))
	i5 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	ff = *(*int32)(unsafe.Add(a, uint32(i5)+76))
	if ff == 0 {
		goto a8
	}
	i6 = m.T0[ff].(func(*base.Module, int32, int32, int32) int32)(m, z, fe, I)
	a = m.M
	fg = i6
a9:
	fh = 0
	if fh <= fg {
		goto a6
	}
	fi = I
	fj = fh
	fk = i
	fl = fc
	fm = z
	goto X
h:
	fd = 0
	fi = aS
	fj = fd
	fk = aT
	fl = aU
	fm = fd
	goto X
ba:
	eN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eN {
		goto Y
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = eO
	if eO != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
Y:
	iQ = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[230])))
	iR = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eQ = *(*int32)(unsafe.Add(a, uint32(iR)+72))
	if eQ == 0 {
		goto bb
	}
	iS = m.T0[eQ].(func(*base.Module, int32, int32) int32)(m, g, eP)
	a = m.M
	y = iS
bc:
	if y != 0 {
		goto bd
	}
	eR = 0
	bf = e
	bg = b
	bh = d
	bi = c
	bj = i
	bk = 528
	bl = eR
	bm = o
	bn = eR
	goto O
Z:
	eM = 0
	aW = e
	aX = b
	aY = d
	aZ = eI
	a0 = c
	a1 = eJ
	a2 = eK
	a3 = eM
	a4 = eM
	a5 = eL
	goto N
E:
	ey = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ey {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ey + 1
be:
	ez = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = iE
	iF = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	bO = 0
	i = m.Env.PyObject_VectorcallMethod(m, iF, b+64, int32(-2147483646), bO)
	a = m.M
	eA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eA {
		goto aa
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eB
	if eB != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aa:
	if i != 0 {
		goto bf
	}
	N = e
	O = 526
	P = c
	Q = 0
	R = bO
	goto c
a3:
	db = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < db {
		goto ab
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = dc
	if dc != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
ab:
	dd = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dd {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dd + 1
bg:
	de = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hg
	hh = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	df = 0
	e = m.Env.PyObject_VectorcallMethod(m, hh, b+64, int32(-2147483646), df)
	a = m.M
	dg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dg {
		goto ac
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dh
	if dh != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ac:
	if e == 0 {
		di = 0
		E = di
		F = 520
		G = df
		H = di
		goto d
	}
	dj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dj {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dj + 1
bh:
	dk = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hi
	hj = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	dl = 0
	l = m.Env.PyObject_VectorcallMethod(m, hj, b+64, int32(-2147483646), dl)
	a = m.M
	dm = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dm {
		goto ad
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dn
	if dn != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ad:
	do = 521
	if l == 0 {
		E = e
		F = do
		G = dl
		H = 0
		goto d
	}
	hk = m.G12
	if l == hk {
		goto ae
	}
	hl = m.G11
	if l == hl {
		goto ae
	}
	hm = m.G5
	if l != hm {
		goto bi
	}
ae:
	hn = m.G12
	dr = base.B2i32(l == hn)
bj:
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if dr != 0 {
		goto bk
	}
	if 1073741823 < T {
		goto af
	}
	ds = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ds
	if ds != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
af:
	dt = 0
	du = m.Env.PyLong_FromLong(m, dt)
	a = m.M
	if du != 0 {
		c = du
		goto ag
	}
	dv = 0
	N = e
	O = do
	P = dv
	Q = dv
	R = dt
	goto c
bi:
	dp = 0
	dq = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if dp <= dq {
		dr = dq
		goto bj
	}
	bI = 0
	aA = e
	aB = b
	aC = d
	aD = l
	aE = bI
	aF = bI
	aG = 521
	aH = dp
	aI = bI
	aJ = bI
	goto n
ag:
	ho = m.G12
	if e == ho {
		goto ah
	}
	hp = m.G11
	if e == hp {
		goto ah
	}
	hq = m.G5
	if e != hq {
		goto bl
	}
ah:
	hr = m.G12
	dy = base.B2i32(e == hr)
bm:
	if dy == 0 {
		goto E
	}
	hs = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[230])))
	ht = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dA = *(*int32)(unsafe.Add(a, uint32(ht)+72))
	if dA == 0 {
		goto bn
	}
	hu = m.T0[dA].(func(*base.Module, int32, int32) int32)(m, g, dz)
	a = m.M
	r = hu
bo:
	if r != 0 {
		goto bp
	}
	E = e
	F = 522
	G = c
	H = 0
	goto d
bk:
	if 1073741823 < T {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = T + 1
	if T == 1073741823 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = T
	if T != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
F:
	c = l
	goto ag
ai:
	E = e
	F = 522
	G = c
	H = ex
	goto d
bl:
	dw = 0
	dx = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if dx < dw {
		ex = dw
		goto ai
	}
	dy = dx
	goto bm
bn:
	hv = m.Env.PyObject_GetAttr(m, g, dz)
	a = m.M
	r = hv
	goto bo
bp:
	hw = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[232])))
	hx = *(*int32)(unsafe.Add(a, uint32(r)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(hx)+72))
	if dC == 0 {
		goto bq
	}
	hy = m.T0[dC].(func(*base.Module, int32, int32) int32)(m, r, dB)
	a = m.M
	j = hy
br:
	if j != 0 {
		goto bs
	}
	dD = 0
	eI = r
	eJ = dD
	eK = 522
	eL = dD
	goto Z
bq:
	hz = m.Env.PyObject_GetAttr(m, r, dB)
	a = m.M
	j = hz
	goto br
bs:
	dE = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dE {
		goto aj
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dF
	if dF != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aj:
	hA = m.G12
	if j == hA {
		goto ak
	}
	hB = m.G11
	if j == hB {
		goto ak
	}
	hC = m.G5
	if j != hC {
		goto bt
	}
ak:
	hD = m.G12
	dI = base.B2i32(j == hD)
bu:
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	if dI != 0 {
		goto bv
	}
	if 1073741823 < U {
		goto al
	}
	dJ = U + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dJ
	if dJ != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
al:
	ce = 0
	dK = m.Env.PyLong_FromLong(m, ce)
	a = m.M
	if dK == ce {
		ex = ce
		goto ai
	}
	f = dK
q:
	aM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hE = m.G23
	if aM != hE {
		goto bw
	}
	dL = *(*int32)(unsafe.Add(a, uint32(f)+4))
	hF = m.G23
	if dL != hF {
		goto bx
	}
	jF = *(*float64)(unsafe.Add(a, uint32(c)+8))
	jG = *(*float64)(unsafe.Add(a, uint32(f)+8))
	if base.F64_ge(jF, jG) == 0 {
		goto b
	}
	h = 1
a:
	eb = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eb {
		goto am
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ec
	if ec != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
am:
	if h == 0 {
		goto E
	}
	ik = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[230])))
	il = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ee = *(*int32)(unsafe.Add(a, uint32(il)+72))
	if ee == 0 {
		goto by
	}
	im = m.T0[ee].(func(*base.Module, int32, int32) int32)(m, g, ed)
	a = m.M
	v = im
bz:
	if v != 0 {
		goto bA
	}
	E = e
	F = 523
	G = c
	H = 0
	goto d
bt:
	dG = 0
	dH = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if dG <= dH {
		dI = dH
		goto bu
	}
	cd = 0
	cy = e
	cz = j
	cA = b
	cB = d
	cC = cd
	cD = c
	cE = dG
	cF = 522
	cG = cd
	cH = cd
	goto S
bv:
	if 1073741823 < U {
		f = j
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = U + 1
	if U == 1073741823 {
		f = j
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = U
	if U != 0 {
		f = j
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	f = j
	goto q
e:
	ea = 0
	if ea <= D {
		h = D
		goto a
	}
	aS = f
	aT = ea
	aU = 522
	goto h
G:
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
	D = cn
	goto e
bB:
	ie = m.G12
	if u == ie {
		goto an
	}
	ig = m.G11
	if u == ig {
		goto an
	}
	ih = m.G5
	if u != ih {
		goto bC
	}
an:
	ii = m.G12
	bN = base.B2i32(u == ii)
bD:
	d8 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < d8 {
		D = bN
		goto e
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = d9
	if d9 != 0 {
		D = bN
		goto e
	}
	cn = bN
	co = u
	goto G
r:
	aS = f
	aT = 0
	aU = 522
	goto h
ao:
	u = m.Env.PyObject_RichCompare(m, c, f, int32(5))
	a = m.M
	if u != 0 {
		goto bB
	}
	goto r
s:
	h = int32(uint32(bM^-1) >> 31)
	goto a
H:
	if aP != 0 {
		goto bE
	}
	h = 1
	goto a
b:
	h = 0
	goto a
bF:
	ic = *(*int32)(unsafe.Add(a, uint32(c)+12))
	id = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aP = ic - id
	goto H
f:
	t = m.Env.PyObject_RichCompare(m, c, f, int32(5))
	a = m.M
	if t == 0 {
		goto r
	}
	h7 = m.G12
	if t == h7 {
		goto ap
	}
	h8 = m.G11
	if t == h8 {
		goto ap
	}
	h9 = m.G5
	if t != h9 {
		goto bG
	}
ap:
	ia = m.G12
	bL = base.B2i32(t == ia)
bH:
	d5 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < d5 {
		D = bL
		goto e
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = d6
	if d6 != 0 {
		D = bL
		goto e
	}
	cn = bL
	co = t
	goto G
bw:
	hI = m.G24
	if aM != hI {
		goto bI
	}
	bJ = 1
	if c == f {
		h = bJ
		goto a
	}
	dP = *(*int32)(unsafe.Add(a, uint32(f)+4))
	hJ = m.G24
	if dP != hJ {
		goto bJ
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if aN != cg {
		goto bK
	}
	aO = int32(uint32(aN) >> 3)
bL:
	if aO == 0 {
		h = bJ
		goto a
	}
	if aO == 1 {
		goto bF
	}
	dV = aO<<2 + 8
	ci = c + dV
	cj = aO
	ck = f + dV
bM:
	hK = *(*int32)(unsafe.Add(a, uint32(ci)))
	hL = *(*int32)(unsafe.Add(a, uint32(ck)))
	cl = hK - hL
	if uint32(cj) < 2 {
		aP = cl
		goto H
	}
	dW = -4
	if cl == 0 {
		ci = ci + dW
		cj = cj + -1
		ck = ck + dW
		goto bM
	}
	aP = cl
	goto H
bx:
	hG = m.G24
	if dL != hG {
		goto f
	}
	aK = *(*float64)(unsafe.Add(a, uint32(c)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 15 < uint32(cf) {
		goto bN
	}
	dM = 1
	hH = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if base.F64_ge(aK, base.F64_convert_i32_s(hH*(dM-cf&3))) == 0 {
		goto b
	}
	h = dM
	goto a
bN:
	if uint64(base.I64_reinterpret_f64(aK)<<1) < 18437736874454810624 {
		goto bO
	}
	if base.F64_ge(aK, float64(0)) == 0 {
		goto b
	}
	h = 1
	goto a
bO:
	dN = cf & 3
	if base.F64_ge(aK, float64(0)) == 0 {
		goto bP
	}
	dO = 1
	if uint32(dO) < uint32(dN) {
		h = dO
		goto a
	}
	if base.F64_lt(aK, float64(1.073741824e+09)) != 0 {
		goto b
	}
	goto ao
bP:
	if dN == 0 {
		goto b
	}
	if base.F64_gt(aK, float64(-1.073741824e+09)) == 0 {
		goto ao
	}
	h = 1
	goto a
bI:
	hT = m.G25
	if aM != hT {
		goto bQ
	}
	if c != f {
		goto bR
	}
	h = 1
	goto a
bJ:
	hM = m.G23
	if dP != hM {
		goto f
	}
	aL = *(*float64)(unsafe.Add(a, uint32(f)+8))
	cm = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(cm) {
		goto bS
	}
	dX = 1
	hN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if base.F64_le(aL, base.F64_convert_i32_s(hN*(dX-cm&3))) != 0 {
		h = dX
		goto a
	}
	goto b
bK:
	dQ = 3
	ch = aN & dQ
	dR = cg & dQ
	if !(uint32(ch) <= uint32(dR)) {
		bM = -1
		goto s
	}
	if !(uint32(dR) <= uint32(ch)) {
		bM = 1
		goto s
	}
	dS = 3
	dT = int32(uint32(aN) >> (uint(dS) % 32))
	dU = (dT - int32(uint32(cg)>>(uint(dS)%32))) * (1 - ch)
	if dU != 0 {
		bM = dU
		goto s
	}
	aO = dT
	goto bL
bS:
	if uint64(base.I64_reinterpret_f64(aL)<<1) < 18437736874454810624 {
		goto bT
	}
	if base.F64_le(aL, float64(0)) == 0 {
		goto b
	}
	h = bJ
	goto a
bT:
	dY = cm & 3
	if base.F64_ge(aL, float64(0)) == 0 {
		goto bU
	}
	dZ = 1
	if uint32(dZ) < uint32(dY) {
		goto b
	}
	if base.F64_lt(aL, float64(1.073741824e+09)) != 0 {
		h = dZ
		goto a
	}
bV:
	s = m.Env.PyObject_RichCompare(m, c, f, int32(5))
	a = m.M
	if s == 0 {
		goto r
	}
	hO = m.G12
	if s == hO {
		goto aq
	}
	hP = m.G11
	if s == hP {
		goto aq
	}
	hQ = m.G5
	if s != hQ {
		goto bW
	}
aq:
	hR = m.G12
	bK = base.B2i32(s == hR)
bX:
	d0 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < d0 {
		D = bK
		goto e
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = d1
	if d1 == 0 {
		cn = bK
		co = s
		goto G
	}
	D = bK
	goto e
bU:
	if dY == 0 {
		h = bJ
		goto a
	}
	if base.F64_gt(aL, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto bV
bW:
	hS = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	bK = hS
	goto bX
bQ:
	hX = m.G39
	if aM != hX {
		goto bY
	}
	if c != f {
		goto bZ
	}
	h = 1
	goto a
bR:
	hU = *(*int32)(unsafe.Add(a, uint32(f)+4))
	hV = m.G25
	if hU != hV {
		goto f
	}
	d2 = m.Env.PyUnicode_Compare(m, c, f)
	a = m.M
	if d2 != -1 {
		goto b0
	}
	hW = m.Env.PyErr_Occurred(m)
	a = m.M
	if hW != 0 {
		goto r
	}
b0:
	h = int32(uint32(d2^-1) >> 31)
	goto a
bY:
	h2 = m.G40
	if aM != h2 {
		goto f
	}
	if c != f {
		goto b1
	}
	h = 1
	goto a
bZ:
	d3 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	hY = m.G39
	if d3 == hY {
		hZ = Fn8456(m, c, f)
		a = m.M
		h = hZ
		goto a
	}
	h0 = m.G40
	if d3 != h0 {
		goto f
	}
	h1 = Fn8457(m, c, f)
	a = m.M
	h = h1
	goto a
b1:
	d4 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	h3 = m.G40
	if d4 == h3 {
		h4 = Fn8458(m, c, f)
		a = m.M
		h = h4
		goto a
	}
	h5 = m.G39
	if d4 != h5 {
		goto f
	}
	h6 = Fn8459(m, c, f)
	a = m.M
	h = h6
	goto a
bG:
	ib = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	bL = ib
	goto bH
bE:
	if aN&2 != 0 {
		goto b2
	}
	d7 = aP
b3:
	bM = d7
	goto s
b2:
	d7 = 0 - aP
	goto b3
bC:
	ij = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	bN = ij
	goto bD
by:
	in = m.Env.PyObject_GetAttr(m, g, ed)
	a = m.M
	v = in
	goto bz
bA:
	io = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[231])))
	ip = *(*int32)(unsafe.Add(a, uint32(v)+4))
	eg = *(*int32)(unsafe.Add(a, uint32(ip)+76))
	if eg == 0 {
		goto b4
	}
	iq = m.T0[eg].(func(*base.Module, int32, int32, int32) int32)(m, v, ef, e)
	a = m.M
	eh = iq
b5:
	ei = 0
	if ei <= eh {
		goto b6
	}
	aS = v
	aT = ei
	aU = 523
	goto h
b4:
	ir = m.Env.PyObject_SetAttr(m, v, ef, e)
	a = m.M
	eh = ir
	goto b5
b6:
	ej = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ej {
		goto ar
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ek
	if ek != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ar:
	is = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[230])))
	it = *(*int32)(unsafe.Add(a, uint32(g)+4))
	em = *(*int32)(unsafe.Add(a, uint32(it)+72))
	if em == 0 {
		goto b7
	}
	iu = m.T0[em].(func(*base.Module, int32, int32) int32)(m, g, el)
	a = m.M
	w = iu
b8:
	if w != 0 {
		goto b9
	}
	E = e
	F = 524
	G = c
	H = 0
	goto d
b7:
	iv = m.Env.PyObject_GetAttr(m, g, el)
	a = m.M
	w = iv
	goto b8
b9:
	iw = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[232])))
	ix = *(*int32)(unsafe.Add(a, uint32(w)+4))
	eo = *(*int32)(unsafe.Add(a, uint32(ix)+76))
	if eo == 0 {
		goto ca
	}
	iy = m.T0[eo].(func(*base.Module, int32, int32, int32) int32)(m, w, en, c)
	a = m.M
	ep = iy
cb:
	eq = 0
	if eq <= ep {
		goto cc
	}
	aS = w
	aT = eq
	aU = 524
	goto h
ca:
	iz = m.Env.PyObject_SetAttr(m, w, en, c)
	a = m.M
	ep = iz
	goto cb
cc:
	er = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < er {
		goto as
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = es
	if es != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
as:
	iA = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[231])))
	iB = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eu = *(*int32)(unsafe.Add(a, uint32(iB)+76))
	if eu == 0 {
		goto cd
	}
	iC = m.T0[eu].(func(*base.Module, int32, int32, int32) int32)(m, g, et, e)
	a = m.M
	ev = iC
ce:
	ew = 0
	if ew <= ev {
		goto E
	}
	E = e
	F = 525
	G = c
	H = ew
	goto d
cd:
	iD = m.Env.PyObject_SetAttr(m, g, et, e)
	a = m.M
	ev = iD
	goto ce
bf:
	iG = m.G5
	if i == iG {
		goto p
	}
	eC = m.G1
	iH = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[233])))
	cp = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[234])))
	iI = *(*int32)(unsafe.Add(a, uint32(cp)+12))
	aQ = m.Env.X_PyDict_GetItem_KnownHash(m, iH, cp, iI)
	a = m.M
	if aQ == 0 {
		goto cf
	}
	eD = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eD {
		x = aQ
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eD + 1
	x = aQ
at:
	iM = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[235])))
	iN = *(*int32)(unsafe.Add(a, uint32(x)+4))
	eH = *(*int32)(unsafe.Add(a, uint32(iN)+72))
	if eH == 0 {
		goto cg
	}
	iO = m.T0[eH].(func(*base.Module, int32, int32) int32)(m, x, eG)
	a = m.M
	o = iO
ch:
	if o != 0 {
		goto ba
	}
	eI = x
	eJ = i
	eK = 528
	eL = 0
	goto Z
cf:
	eE = m.Env.PyErr_Occurred(m)
	a = m.M
	if eE == 0 {
		goto au
	}
	iJ = m.G17
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	iL = m.Env.PyErr_GivenExceptionMatches(m, eE, iK)
	a = m.M
	if iL != 0 {
		goto ci
	}
	N = e
	O = 528
	P = c
	Q = i
	R = bO
	goto c
au:
	eF = Fn8290(m, cp)
	a = m.M
	if eF != 0 {
		x = eF
		goto at
	}
	N = e
	O = 528
	P = c
	Q = i
	R = bO
	goto c
ci:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto au
cg:
	iP = m.Env.PyObject_GetAttr(m, x, eG)
	a = m.M
	o = iP
	goto ch
bb:
	iT = m.Env.PyObject_GetAttr(m, g, eP)
	a = m.M
	y = iT
	goto bc
bd:
	iU = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[229])))
	iV = *(*int32)(unsafe.Add(a, uint32(y)+4))
	eT = *(*int32)(unsafe.Add(a, uint32(iV)+72))
	if eT == 0 {
		goto cj
	}
	iW = m.T0[eT].(func(*base.Module, int32, int32) int32)(m, y, eS)
	a = m.M
	an = iW
ck:
	if an != 0 {
		goto cl
	}
	eU = 0
	aW = e
	aX = b
	aY = d
	aZ = y
	a0 = c
	a1 = i
	a2 = 528
	a3 = eU
	a4 = o
	a5 = eU
	goto N
cj:
	iX = m.Env.PyObject_GetAttr(m, y, eS)
	a = m.M
	an = iX
	goto ck
cl:
	eV = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eV {
		goto av
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eW
	if eW != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
av:
	iY = *(*int32)(unsafe.Add(a, uint32(o)+4))
	iZ = m.G22
	if iY == iZ {
		goto cm
	}
	e1 = b + 68
	ao = 0
	aR = o
	e2 = -2147483646
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ao
	e3 = 0
	I = Fn8274(m, aR, e1, e2, e3)
	a = m.M
	if ao == e3 {
		goto I
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < e4 {
		goto I
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = e5
	if e5 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
I:
	e6 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < e6 {
		goto aw
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = e7
	if e7 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aw:
	e8 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < e8 {
		goto ax
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = e9
	if e9 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
ax:
	if I != 0 {
		goto co
	}
	N = e
	O = 528
	P = c
	Q = i
	R = 0
	goto c
cm:
	cq = *(*int32)(unsafe.Add(a, uint32(o)+8))
	cr = *(*int32)(unsafe.Add(a, uint32(o)+12))
	eX = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < eX {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = eX + 1
cp:
	eY = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < eY {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = eY + 1
cq:
	eZ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eZ {
		goto ay
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = e0
	if e0 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ay:
	e1 = b + 64
	ao = cr
	aR = cq
	e2 = 3
	goto cn
co:
	i0 = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[230])))
	i1 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fb = *(*int32)(unsafe.Add(a, uint32(i1)+72))
	if fb == 0 {
		goto cr
	}
	i2 = m.T0[fb].(func(*base.Module, int32, int32) int32)(m, g, fa)
	a = m.M
	z = i2
cs:
	fc = 528
	if z != 0 {
		goto a7
	}
	aS = I
	aT = i
	aU = fc
	goto h
cr:
	i3 = m.Env.PyObject_GetAttr(m, g, fa)
	a = m.M
	z = i3
	goto cs
a8:
	i7 = m.Env.PyObject_SetAttr(m, z, fe, I)
	a = m.M
	fg = i7
	goto a9
a5:
	ja = m.G5
	if n == ja {
		goto t
	}
	jb = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[234])))
	J = Fn8273(m, jc)
	a = m.M
	if J != 0 {
		goto ct
	}
	N = e
	O = 531
	P = c
	Q = i
	R = n
	goto c
J:
	ap = e
	aq = cu
	ar = b
	as = d
	at = cv
	au = c
	av = i
	aw = cw
	ax = n
	ay = cx
	az = 0
	goto w
cu:
	ga = 531
	gb = 0
	if aV != 0 {
		bP = aV
		gc = K
		gd = i
		ge = ga
		gf = gb
		gg = n
		gh = V
		goto T
	}
	cu = V
	cv = K
	cw = ga
	cx = gb
	goto J
t:
	f7 = m.G5
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	if f8 <= 1073741823 {
		goto cv
	}
	X = e
	Y = b
	Z = d
	aa = f7
	ab = c
	ac = i
	ad = n
	goto o
ct:
	jd = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[235])))
	je = *(*int32)(unsafe.Add(a, uint32(J)+4))
	fy = *(*int32)(unsafe.Add(a, uint32(je)+72))
	if fy == 0 {
		goto cw
	}
	jf = m.T0[fy].(func(*base.Module, int32, int32) int32)(m, J, fx)
	a = m.M
	p = jf
cx:
	if p != 0 {
		goto cy
	}
	bQ = e
	bR = b
	bS = d
	bT = c
	bU = i
	bV = 531
	bW = n
	bX = J
	goto a1
cw:
	jg = m.Env.PyObject_GetAttr(m, J, fx)
	a = m.M
	p = jg
	goto cx
cy:
	fz = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fz {
		goto az
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fA
	if fA != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
az:
	jh = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[230])))
	ji = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fC = *(*int32)(unsafe.Add(a, uint32(ji)+72))
	if fC == 0 {
		goto cz
	}
	jj = m.T0[fC].(func(*base.Module, int32, int32) int32)(m, g, fB)
	a = m.M
	A = jj
cA:
	fD = 531
	fE = 0
	if A != 0 {
		goto cB
	}
	cu = p
	cv = 0
	cw = fD
	cx = fE
	goto J
cz:
	jk = m.Env.PyObject_GetAttr(m, g, fB)
	a = m.M
	A = jk
	goto cA
cB:
	jl = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[227])))
	jm = *(*int32)(unsafe.Add(a, uint32(A)+4))
	fG = *(*int32)(unsafe.Add(a, uint32(jm)+72))
	if fG == 0 {
		goto cC
	}
	jn = m.T0[fG].(func(*base.Module, int32, int32) int32)(m, A, fF)
	a = m.M
	K = jn
cD:
	if K != 0 {
		goto cE
	}
	ap = e
	aq = p
	ar = b
	as = d
	at = 0
	au = c
	av = i
	aw = fD
	ax = n
	ay = fE
	az = A
	goto w
cC:
	jo = m.Env.PyObject_GetAttr(m, A, fF)
	a = m.M
	K = jo
	goto cD
cE:
	fH = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fH {
		goto aA
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fI
	if fI != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aA:
	jp = *(*int32)(unsafe.Add(a, uint32(p)+4))
	jq = m.G22
	if jp == jq {
		goto cF
	}
	aV = 0
	fN = b + 64 | 4
	fO = -2147483646
	V = p
cG:
	jr = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = jr
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aV
	js = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[236])))
	if W == 0 {
		goto cu
	}
	fP = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fP {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = fP + 1
cH:
	L = m.Env.PyObject_Vectorcall(m, V, fN, fO, W)
	a = m.M
	Fn8256(m, aV)
	a = m.M
	fQ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fQ {
		goto aB
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fR
	if fR != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aB:
	fS = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fS {
		goto aC
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fT
	if fT != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aC:
	fU = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fU {
		goto aD
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fV
	if fV != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aD:
	if L != 0 {
		goto cI
	}
	fW = m.G1
	Fn8287(m, fW+44134, 531, fW+1665)
	a = m.M
	X = e
	Y = b
	Z = d
	aa = 0
	ab = c
	ac = i
	ad = n
	goto o
cF:
	cs = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ct = *(*int32)(unsafe.Add(a, uint32(p)+12))
	fJ = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < fJ {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = fJ + 1
cJ:
	fK = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < fK {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = fK + 1
cK:
	fL = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fL {
		goto aE
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fM
	if fM != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aE:
	aV = ct
	fN = b + 64
	fO = 3
	V = cs
	goto cG
cI:
	jt = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[230])))
	ju = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fY = *(*int32)(unsafe.Add(a, uint32(ju)+72))
	if fY == 0 {
		goto cL
	}
	jv = m.T0[fY].(func(*base.Module, int32, int32) int32)(m, g, fX)
	a = m.M
	B = jv
cM:
	if B != 0 {
		goto cN
	}
	bf = e
	bg = b
	bh = d
	bi = c
	bj = i
	bk = 531
	bl = n
	bm = L
	bn = 0
	goto O
cL:
	jw = m.Env.PyObject_GetAttr(m, g, fX)
	a = m.M
	B = jw
	goto cM
cN:
	jx = m.G1
	fZ = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[227])))
	jy = *(*int32)(unsafe.Add(a, uint32(B)+4))
	f0 = *(*int32)(unsafe.Add(a, uint32(jy)+76))
	if f0 == 0 {
		goto cO
	}
	jz = m.T0[f0].(func(*base.Module, int32, int32, int32) int32)(m, B, fZ, L)
	a = m.M
	f1 = jz
cP:
	f2 = 0
	if f2 <= f1 {
		goto cQ
	}
	cu = B
	cv = f2
	cw = 531
	cx = L
	goto J
cO:
	jA = m.Env.PyObject_SetAttr(m, B, fZ, L)
	a = m.M
	f1 = jA
	goto cP
cQ:
	f3 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < f3 {
		goto aF
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = f4
	if f4 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aF:
	f5 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < f5 {
		goto t
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = f6
	if f6 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto t
cv:
	f9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(f9))) = f8 + 1
	X = e
	Y = b
	Z = d
	aa = f9
	ab = c
	ac = i
	ad = n
	goto o
}
