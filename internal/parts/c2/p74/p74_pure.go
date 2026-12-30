//go:build !arm64 && !amd64

package p74

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p73"
	"unsafe"
)

func Fn3655(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f4, b, cV, f5, bp, cW, cd, cX, ce, cY, cf, f6, f7, cg, cZ, ch int32
	var c0, bq, f8, f9, ga, ci, gb, gc, c1, cj, ck, c2, gd, c3, c4, cl int32
	var W, X, ge, gf, gg, gh, c5, gi, c6, H, D, gj, c7, gk, gl, B int32
	var c8, k, br, c9, gm, gn, da, l, db, cm, dc, dd, de, cn, df, gp int32
	var gq, dg, dh, bs, di, gr, co, bt, dj, gs, dk, cp, dl, dm, aD, gt int32
	var gu, gv, gw, cq, dn, do, dp, gx, gy, gz, bu, dq, bv, dr, cr, ds int32
	var dt, du, dv, cs, aE, aF, aG, dw, dx, x, dy, dz, gA, gB, bw, Y int32
	var dA, gC, Z, gD, aH, dB, gE, gF, aI, dC, dD, dE, dF, dG, dH, c int32
	var d, j, gG, gH, gI, gJ, dI, dJ, dK, gK, gL, gM, gN, dL, dM, dN int32
	var bx, gO, gP, dO, gQ, gR, aJ, by, dP, dQ, dR, I, gS, dS, gT, dT int32
	var gU, gV, E, dU, dV, dW, dX, dY, gW, dZ, gX, d0, gY, gZ, i, d1 int32
	var d2, g0, d3, g1, d4, g2, g3, F, g4, d5, g5, d6, g6, g7, h, ct int32
	var d7, d8, g8, g9, ha, hb, d9, ea, eb, ec, hc, hd, ed, ee, ef, eg int32
	var eh, ei, f, g, ej, he, hf, bz, z, ek, el, cu, em, hg, hh, en int32
	var eo, ep, bA, hi, eq, hj, bB, cv, bC, bD, er, y, bE, aK, w, A int32
	var hk, hl, es, hm, cw, et, cx, eu, cy, ev, cz, ew, ex, hn, ho, hp int32
	var ey, ez, eA, eB, hq, eC, hr, hs, C, eD, eE, ht, hu, eF, eG, hv int32
	var hw, hx, hy, eH, eI, eJ, eK, eL, hz, hA, hB, eM, J, hC, eN, bF int32
	var hD, hE, hF, eO, aa, eP, eQ, hG, hH, aL, eR, eS, eT, eU, hI, hJ int32
	var aM, eV, eW, eX, cA, eY, eZ, e0, e, K, e1, e2, hK, hL, hM, hN int32
	var e3, e4, hO, e5, hP, hQ, hR, hS, aN, cB, e6, e7, hT, e8, hU, hV int32
	var hW, hX, hY, e9, hZ, fa, h0, aO, h1, fb, h2, cC, fc, h3, h4, bG int32
	var bH, fd, fe, bI, bJ, bK, bL, bM, ff, aP, aQ, aR, aS, aT, fg, cD int32
	var cE, cF, fh, fi, h5, h6, h7, h8, h9, ab, cG, cH, fj, fk, fl, fm int32
	var fn, fo, cI, fp, fq, fr, fs, ft, fu, fv, fw, fx, ac, ad, ae, af int32
	var ag, ah, ai, aj, ak, al, cJ, fy, fz, am, an, ao, ap, aq, ar, as int32
	var at, au, av, cK, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, fA int32
	var fB, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, bY, bZ, b0, b1, b2 int32
	var b3, b4, b5, b6, b7, fC, fD, a4, a5, a6, a7, a8, a9, ba, bb, bc int32
	var bd, be, bf, bg, bh, bi, bj, bk, bl, fE, fF, L, N, O, P, Q int32
	var R, S, T, U, V, fG, fH, cL, cM, cN, cO, cP, cQ, cR, cS, cT int32
	var cU, n, o, p, q, r, s, t, u, v, fI, G, aw, ax, ay, az int32
	var aA, aB, aC, fJ, fK, fL, fM, fN, fO, fP, fQ, fR, fS, fT, fU, b8 int32
	var fV, fW, b9, fX, fY, bm, ca, ia, ib, ic, cb, fZ, f0, cc, f1, f2 int32
	var f3, bn, bo int32
	var id int64
	_, _, _, _, _ = ga, gw, gz, h9, ic
	f4 = m.G0
	b = f4 - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	cV = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = f5
	id = *(*int64)(unsafe.Add(a, uint32(cV)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = id
	if l3 == 0 {
		goto K
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bp < 0 {
		goto e
	}
	if bp == 0 {
		goto K
	}
	cW = l1 + l2<<2
	switch l2 {
	case 0:
		goto ay
	case 1:
		goto L
	case 2:
		goto az
	default:
	}
aA:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	bq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bq + 47216
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bq + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bq + 27635
	f8 = m.G15
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	ga = m.Env.PyErr_Format(m, f9, bq+124861, b+48)
	a = m.M
f:
	cc = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if cc == 0 {
		goto q
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < f1 {
		goto q
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = f2
	if f2 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
q:
	f3 = m.G1
	Fn3457(m, f3+47199, 303, f3+4472)
	a = m.M
	bn = b
	bo = 0
g:
	m.G0 = bn + 128
	return bo
e:
	cb = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if cb == 0 {
		goto f
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < fZ {
		goto f
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = f0
	if f0 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	ca = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ca + 47216
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ca + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ca + 27635
	ia = m.G15
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	ic = m.Env.PyErr_Format(m, ib, ca+124861, b+80)
	a = m.M
	goto e
aB:
	bm = W + 2
	goto c
aC:
	bm = W + 3
	goto c
h:
	gi = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[2])))
	H = *(*int32)(unsafe.Add(a, uint32(b)+108))
	D = *(*int32)(unsafe.Add(a, uint32(b)+104))
	gj = *(*int32)(unsafe.Add(a, uint32(D)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(gj)+72))
	if c7 == 0 {
		goto aD
	}
	gk = m.T0[c7].(func(*base.Module, int32, int32) int32)(m, D, c6)
	a = m.M
	B = gk
aE:
	c8 = 313
	k = 0
	if B != 0 {
		goto aF
	}
	br = 0
	aP = c8
	aQ = br
	aR = br
	aS = br
	aT = br
i:
	fg = 0
	n = b
	o = fg
	p = aP
	q = k
	r = aQ
	s = aR
	t = aS
	u = aT
	v = fg
a:
	fI = m.G1
	Fn3457(m, fI+47199, p, fI+4472)
	a = m.M
	G = n
	aw = o
	ax = q
	ay = r
	az = s
	aA = t
	aB = u
	aC = v
M:
	if ay == 0 {
		goto r
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < fJ {
		goto r
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = fK
	if fK != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
r:
	if az == 0 {
		goto s
	}
	fL = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < fL {
		goto s
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = fM
	if fM != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
s:
	if aA == 0 {
		goto t
	}
	fN = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < fN {
		goto t
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = fO
	if fO != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
t:
	if aB == 0 {
		goto u
	}
	fP = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < fP {
		goto u
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = fQ
	if fQ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
u:
	if aC == 0 {
		goto v
	}
	fR = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fR {
		goto v
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = fS
	if fS != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
v:
	if aw == 0 {
		goto w
	}
	fT = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < fT {
		goto w
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = fU
	if fU != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
w:
	b8 = *(*int32)(unsafe.Add(a, uint32(G)+104))
	if b8 == 0 {
		goto x
	}
	fV = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < fV {
		goto x
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = fW
	if fW != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
x:
	b9 = *(*int32)(unsafe.Add(a, uint32(G)+108))
	if b9 == 0 {
		bn = G
		bo = ax
		goto g
	}
	fX = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < fX {
		bn = G
		bo = ax
		goto g
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = fY
	if fY != 0 {
		bn = G
		bo = ax
		goto g
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
	bn = G
	bo = ax
	goto g
N:
	c1 = (2 - l2) & 3
	if c1 == 0 {
		cl = l2
		goto aG
	}
	cj = l2
	ck = b + 104 + l2<<2
	c2 = c1
aH:
	gd = *(*int32)(unsafe.Add(a, uint32(ck)))
	if gd == 0 {
		bm = cj
		goto c
	}
	c3 = cj + 1
	c4 = c2 + -1
	if c4 != 0 {
		cj = c3
		ck = ck + 4
		c2 = c4
		goto aH
	}
	cl = c3
aG:
	if uint32(l2+1) < 3 {
		goto h
	}
	W = cl
	X = b + 104 + cl<<2
aI:
	ge = *(*int32)(unsafe.Add(a, uint32(X)))
	if ge == 0 {
		bm = W
		goto c
	}
	gf = *(*int32)(unsafe.Add(a, uint32(X+4)))
	if gf != 0 {
		goto aJ
	}
	bm = W + 1
	goto c
ay:
	ci = 0
	gb = m.G1
	gc = Fn3584(m, l3, cW, b+112, ci, b+104, l2, bp, gb+47216, ci)
	a = m.M
	if gc < ci {
		goto e
	}
	goto N
K:
	if l2 != 2 {
		goto aA
	}
	cg = *(*int32)(unsafe.Add(a, uint32(l1)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < cZ {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = cZ + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < c0 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = c0 + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ch
	goto h
L:
	ce = *(*int32)(unsafe.Add(a, uint32(l1)))
	cY = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < cY {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = cY + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ce
	cf = 0
	f6 = m.G1
	f7 = Fn3584(m, l3, cW, b+112, cf, b+104, l2, bp, f6+47216, cf)
	a = m.M
	if f7 < cf {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto N
az:
	cd = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < cX {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = cX + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cd
	goto L
aJ:
	gg = *(*int32)(unsafe.Add(a, uint32(X+8)))
	if gg == 0 {
		goto aB
	}
	gh = *(*int32)(unsafe.Add(a, uint32(X+12)))
	if gh == 0 {
		goto aC
	}
	c5 = W + 4
	if c5 != 2 {
		W = c5
		X = X + 16
		goto aI
	}
	goto h
aD:
	gl = m.Env.PyObject_GetAttr(m, D, c6)
	a = m.M
	B = gl
	goto aE
y:
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
	n = cL
	o = cM
	p = cN
	q = cP
	r = cQ
	s = cR
	t = cS
	u = cT
	v = cU
	goto a
j:
	if O != 0 {
		goto aO
	}
	n = L
	o = V
	p = N
	q = P
	r = Q
	s = R
	t = S
	u = T
	v = U
	goto a
z:
	fE = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fE {
		L = b
		N = be
		O = bf
		P = k
		Q = bg
		R = bh
		S = bi
		T = bj
		U = bk
		V = bl
		goto j
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = fF
	if fF != 0 {
		L = b
		N = be
		O = bf
		P = k
		Q = bg
		R = bh
		S = bi
		T = bj
		U = bk
		V = bl
		goto j
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	L = b
	N = be
	O = bf
	P = k
	Q = bg
	R = bh
	S = bi
	T = bj
	U = bk
	V = bl
	goto j
k:
	if a4 == 0 {
		L = b
		N = a5
		O = a6
		P = k
		Q = a7
		R = a8
		S = a9
		T = ba
		U = bb
		V = bc
		goto j
	}
	bd = a4
	be = a5
	bf = a6
	bg = a7
	bh = a8
	bi = a9
	bj = ba
	bk = bb
	bl = bc
	goto z
O:
	fC = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < fC {
		a4 = bY
		a5 = bZ
		a6 = b0
		a7 = b1
		a8 = b2
		a9 = b3
		ba = b4
		bb = b5
		bc = b7
		goto k
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = fD
	if fD != 0 {
		a4 = bY
		a5 = bZ
		a6 = b0
		a7 = b1
		a8 = b2
		a9 = b3
		ba = b4
		bb = b5
		bc = b7
		goto k
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
	a4 = bY
	a5 = bZ
	a6 = b0
	a7 = b1
	a8 = b2
	a9 = b3
	ba = b4
	bb = b5
	bc = b7
	goto k
l:
	if a2 == 0 {
		a4 = aU
		a5 = aV
		a6 = aW
		a7 = aX
		a8 = aY
		a9 = aZ
		ba = a0
		bb = a1
		bc = a3
		goto k
	}
	bY = aU
	bZ = aV
	b0 = aW
	b1 = aX
	b2 = aY
	b3 = aZ
	b4 = a0
	b5 = a1
	b6 = a2
	b7 = a3
	goto O
P:
	fA = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < fA {
		aU = bN
		aV = bP
		aW = bQ
		aX = bR
		aY = bS
		aZ = bT
		a0 = bU
		a1 = bV
		a2 = bW
		a3 = bX
		goto l
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = fB
	if fB != 0 {
		aU = bN
		aV = bP
		aW = bQ
		aX = bR
		aY = bS
		aZ = bT
		a0 = bU
		a1 = bV
		a2 = bW
		a3 = bX
		goto l
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
	aU = bN
	aV = bP
	aW = bQ
	aX = bR
	aY = bS
	aZ = bT
	a0 = bU
	a1 = bV
	a2 = bW
	a3 = bX
	goto l
d:
	cK = 0
	if an == cK {
		aU = am
		aV = ao
		aW = cK
		aX = ap
		aY = aq
		aZ = ar
		a0 = as
		a1 = at
		a2 = au
		a3 = av
		goto l
	}
	bN = am
	bO = an
	bP = ao
	bQ = cK
	bR = ap
	bS = aq
	bT = ar
	bU = as
	bV = at
	bW = au
	bX = av
	goto P
m:
	cJ = 0
	fy = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fy {
		am = ac
		an = ad
		ao = af
		ap = ag
		aq = ah
		ar = ai
		as = aj
		at = ak
		au = cJ
		av = al
		goto d
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = fz
	if fz != 0 {
		am = ac
		an = ad
		ao = af
		ap = ag
		aq = ah
		ar = ai
		as = aj
		at = ak
		au = cJ
		av = al
		goto d
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	am = ac
	an = ad
	ao = af
	ap = ag
	aq = ah
	ar = ai
	as = aj
	at = ak
	au = cJ
	av = al
	goto d
Q:
	fx = 0
	ac = fx
	ad = fx
	ae = fp
	af = fq
	ag = fr
	ah = fs
	ai = ft
	aj = fu
	ak = fv
	al = fw
	goto m
R:
	cI = 0
	fp = fk
	fq = fl
	fr = fm
	fs = fn
	ft = fo
	fu = cI
	fv = cI
	fw = cI
	goto Q
A:
	fj = 0
	fk = l
	fl = cG
	fm = cH
	fn = fj
	fo = fj
	goto R
B:
	fh = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fh {
		goto S
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fi
	if fi != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
S:
	h5 = Fn3653(m)
	a = m.M
	if h5 != 0 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cF
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cD
	h6 = m.G1
	h7 = m.G9
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	h9 = m.Env.PyErr_Format(m, h8, h6+53039, b+32)
	a = m.M
aP:
	ab = 0
	am = ab
	an = cE
	ao = 313
	ap = 0
	aq = ab
	ar = ab
	as = ab
	at = ab
	au = Y
	av = ab
	goto d
aF:
	c9 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < c9 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = c9 + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = H
	gm = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = B
	da = 0
	l = m.Env.PyObject_VectorcallMethod(m, gn, b+112, int32(-2147483646), da)
	a = m.M
	db = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < db {
		goto C
	}
	cm = db + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cm
	if cm != 0 {
		dd = cm
		goto aR
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	dc = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dc {
		goto C
	}
	dd = dc
aR:
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = de
	if de != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
C:
	if l != 0 {
		goto aS
	}
	cn = 0
	dU = c8
	dV = cn
	dW = cn
	dX = cn
aT:
	dY = 0
	n = b
	o = dY
	p = dU
	q = k
	r = dV
	s = dW
	t = dX
	u = dY
	v = da
	goto a
T:
	aP = 314
	aQ = c
	aR = d
	aS = j
	aT = ff
	goto i
aU:
	gW = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[4])))
	gX = *(*int32)(unsafe.Add(a, uint32(E)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(gX)+72))
	if d0 == 0 {
		goto aV
	}
	gY = m.T0[d0].(func(*base.Module, int32, int32) int32)(m, E, dZ)
	a = m.M
	i = gY
aW:
	if i != 0 {
		goto aX
	}
	fk = E
	fl = 316
	fm = c
	fn = d
	fo = j
	goto R
aS:
	df = *(*int32)(unsafe.Add(a, uint32(l)+4))
	gp = m.G13
	if df == gp {
		goto aY
	}
	gq = m.G14
	if df != gq {
		goto aZ
	}
	dg = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if dg != 3 {
		aD = dg
		goto U
	}
	dh = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(dh)))
	di = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < di {
		co = dh
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = di + 1
	gr = *(*int32)(unsafe.Add(a, uint32(l)+12))
	co = gr
a0:
	bt = *(*int32)(unsafe.Add(a, uint32(co)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < dj {
		dk = co
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = dj + 1
	gs = *(*int32)(unsafe.Add(a, uint32(l)+12))
	dk = gs
a1:
	cp = *(*int32)(unsafe.Add(a, uint32(dk)+8))
	dl = *(*int32)(unsafe.Add(a, uint32(cp)))
	if dl <= 1073741823 {
		dt = dl
		du = bs
		dv = bt
		cs = cp
		goto V
	}
	aE = bs
	aF = bt
	aG = cp
W:
	dw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dw {
		c = aE
		d = aF
		j = aG
		goto n
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dx
	if dx == 0 {
		dE = l
		dF = aE
		dG = aF
		dH = aG
		goto X
	}
	c = aE
	d = aF
	j = aG
n:
	gG = m.G18
	if d == gG {
		goto Y
	}
	gH = m.G17
	if d == gH {
		goto Y
	}
	gI = m.G5
	if d != gI {
		goto a2
	}
Y:
	gJ = m.G18
	dK = base.B2i32(d == gJ)
a3:
	if dK != 0 {
		goto a4
	}
	gK = m.G18
	if c == gK {
		goto Z
	}
	gL = m.G17
	if c == gL {
		goto Z
	}
	gM = m.G5
	if c != gM {
		goto a5
	}
Z:
	gN = m.G18
	dN = base.B2i32(c == gN)
a6:
	if dN == 0 {
		goto a7
	}
a4:
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bx
	gO = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = gP
	dO = 315
	gQ = m.G44
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	aJ = Fn3468(m, gR, b+116, -2147483647, bx)
	a = m.M
	if aJ == bx {
		aP = dO
		aQ = c
		aR = d
		aS = j
		aT = bx
		goto i
	}
	by = 0
	Fn3505(m, aJ, by, by, by)
	a = m.M
	dP = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dP {
		aP = dO
		aQ = c
		aR = d
		aS = j
		aT = by
		goto i
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dQ
	dR = 315
	I = 0
	if dQ == I {
		cL = b
		cM = I
		cN = dR
		cO = aJ
		cP = k
		cQ = c
		cR = d
		cS = j
		cT = I
		cU = I
		goto y
	}
	n = b
	o = I
	p = dR
	q = k
	r = c
	s = d
	t = j
	u = I
	v = I
	goto a
X:
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
	c = dF
	d = dG
	j = dH
	goto n
a8:
	dy = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dy {
		goto aa
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dz
	if dz != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aa:
	gA = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(gB)+112))
	Y = m.T0[bw].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	if Y != 0 {
		goto a9
	}
	dA = 0
	cD = gA + 27635
	cE = dA
	cF = dA
	goto B
ab:
	cG = 313
	cH = 0
	goto A
aZ:
	x = m.Env.PyObject_GetIter(m, l)
	a = m.M
	if x != 0 {
		goto a8
	}
	goto ab
V:
	*(*int32)(unsafe.Add(a, uint32(cs))) = dt + 1
	aE = du
	aF = dv
	aG = cs
	goto W
ba:
	bu = *(*int32)(unsafe.Add(a, uint32(l)+16))
	dq = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < dq {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = dq + 1
bb:
	bv = *(*int32)(unsafe.Add(a, uint32(l)+20))
	dr = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < dr {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = dr + 1
bc:
	cr = *(*int32)(unsafe.Add(a, uint32(l)+24))
	ds = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741824 <= ds {
		aE = bu
		aF = bv
		aG = cr
		goto W
	}
	dt = ds
	du = bu
	dv = bv
	cs = cr
	goto V
U:
	if aD < 4 {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	gt = m.G1
	gu = m.G9
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	gw = m.Env.PyErr_Format(m, gv, gt+124945, b)
	a = m.M
	goto ab
aY:
	dm = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if dm == 3 {
		goto ba
	}
	aD = dm
	goto U
bd:
	cq = 0
	dn = 313
	if aD < cq {
		cG = dn
		cH = cq
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aD
	do = m.G1
	if aD == 1 {
		goto be
	}
	dp = 27635
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = do + dp
	gx = m.G9
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	gz = m.Env.PyErr_Format(m, gy, do+53039, b+16)
	a = m.M
	cG = dn
	cH = cq
	goto A
be:
	dp = 125320
	goto bf
a9:
	gC = m.G1
	Z = m.T0[bw].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	if Z == 0 {
		cD = gC + 125320
		cE = 0
		cF = 1
		goto B
	}
	gD = m.G1
	aH = m.T0[bw].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	if aH == 0 {
		cD = gD + 27635
		cE = Z
		cF = 2
		goto B
	}
	dB = 0
	gE = m.T0[bw].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	gF = Fn3652(m, gE, 3)
	a = m.M
	if !(dB <= gF) {
		aI = 0
		bN = aH
		bO = Z
		bP = 313
		bQ = x
		bR = aI
		bS = aI
		bT = aI
		bU = aI
		bV = aI
		bW = Y
		bX = dB
		goto P
	}
	dC = *(*int32)(unsafe.Add(a, uint32(x)))
	if !(dC <= 1073741823) {
		c = Y
		d = Z
		j = aH
		goto n
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dD
	if dD != 0 {
		c = Y
		d = Z
		j = aH
		goto n
	}
	dE = x
	dF = Y
	dG = Z
	dH = aH
	goto X
a2:
	dI = 0
	dJ = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if dJ < dI {
		ff = dI
		goto T
	}
	dK = dJ
	goto a3
a7:
	gS = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[2])))
	gT = *(*int32)(unsafe.Add(a, uint32(D)+4))
	dT = *(*int32)(unsafe.Add(a, uint32(gT)+72))
	if dT == 0 {
		goto bg
	}
	gU = m.T0[dT].(func(*base.Module, int32, int32) int32)(m, D, dS)
	a = m.M
	E = gU
bh:
	if E != 0 {
		goto aU
	}
	dU = 316
	dV = c
	dW = d
	dX = j
	goto aT
a5:
	dL = 0
	dM = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if dM < dL {
		ff = dL
		goto T
	}
	dN = dM
	goto a6
bg:
	gV = m.Env.PyObject_GetAttr(m, D, dS)
	a = m.M
	E = gV
	goto bh
aV:
	gZ = m.Env.PyObject_GetAttr(m, E, dZ)
	a = m.M
	i = gZ
	goto aW
aX:
	d1 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < d1 {
		goto ac
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = d2
	if d2 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ac:
	g0 = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[2])))
	g1 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	d4 = *(*int32)(unsafe.Add(a, uint32(g1)+72))
	if d4 == 0 {
		goto bi
	}
	g2 = m.T0[d4].(func(*base.Module, int32, int32) int32)(m, D, d3)
	a = m.M
	F = g2
bj:
	if F != 0 {
		goto bk
	}
	aP = 317
	aQ = c
	aR = d
	aS = j
	aT = i
	goto i
bi:
	g3 = m.Env.PyObject_GetAttr(m, D, d3)
	a = m.M
	F = g3
	goto bj
bk:
	g4 = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[6])))
	g5 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(g5)+72))
	if d6 == 0 {
		goto bl
	}
	g6 = m.T0[d6].(func(*base.Module, int32, int32) int32)(m, F, d5)
	a = m.M
	h = g6
bm:
	if h != 0 {
		goto bn
	}
	ct = 0
	bd = F
	be = 317
	bf = ct
	bg = c
	bh = d
	bi = j
	bj = i
	bk = ct
	bl = ct
	goto z
bl:
	g7 = m.Env.PyObject_GetAttr(m, F, d5)
	a = m.M
	h = g7
	goto bm
bn:
	d7 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < d7 {
		goto ad
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = d8
	if d8 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ad:
	g8 = m.G18
	if h == g8 {
		goto ae
	}
	g9 = m.G17
	if h == g9 {
		goto ae
	}
	ha = m.G5
	if h != ha {
		goto bo
	}
ae:
	hb = m.G18
	eb = base.B2i32(h == hb)
bp:
	if eb == 0 {
		f = j
		goto af
	}
	ec = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ec {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ec + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = h
	hc = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = j
	ed = 0
	ee = m.Env.PyObject_VectorcallMethod(m, hd, b+112, int32(-2147483645), ed)
	a = m.M
	ef = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ef {
		goto ag
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eg
	if eg != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ag:
	if ee != 0 {
		goto br
	}
	n = b
	o = ed
	p = 319
	q = k
	r = c
	s = d
	t = j
	u = i
	v = h
	goto a
bo:
	d9 = 0
	ea = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if d9 <= ea {
		eb = ea
		goto bp
	}
	n = b
	o = d9
	p = 318
	q = k
	r = c
	s = d
	t = j
	u = i
	v = h
	goto a
af:
	g = m.Env.PyList_New(m, int32(0))
	a = m.M
	if g != 0 {
		goto bs
	}
	n = b
	o = 0
	p = 320
	q = k
	r = c
	s = d
	t = f
	u = i
	v = h
	goto a
br:
	eh = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eh {
		goto ah
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ei
	if ei != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ah:
	f = ee
	goto af
bs:
	ej = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ej {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ej + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = i
	he = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = f
	bz = 0
	z = m.Env.PyObject_VectorcallMethod(m, hf, b+112, int32(-2147483646), bz)
	a = m.M
	ek = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ek {
		goto ai
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = el
	if el != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ai:
	cu = 320
	if z == 0 {
		fp = g
		fq = cu
		fr = c
		fs = d
		ft = f
		fu = i
		fv = h
		fw = bz
		goto Q
	}
	em = *(*int32)(unsafe.Add(a, uint32(z)+4))
	hg = m.G14
	if em == hg {
		goto bu
	}
	hh = m.G13
	if em != hh {
		goto bv
	}
bu:
	en = *(*int32)(unsafe.Add(a, uint32(z)))
	if en <= 1073741823 {
		goto bw
	}
	y = z
	bE = 0
	aK = 0
D:
	w = 0
	A = bE
b:
	if aK != 0 {
		goto bx
	}
	hk = *(*int32)(unsafe.Add(a, uint32(y)+4))
	hl = m.G14
	es = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if hk != hl {
		goto by
	}
	if es <= A {
		goto o
	}
	hm = *(*int32)(unsafe.Add(a, uint32(y)+12))
	cw = *(*int32)(unsafe.Add(a, uint32(hm+A<<2)))
	et = *(*int32)(unsafe.Add(a, uint32(cw)))
	if et < 1073741824 {
		cy = cw
		ev = et
		goto aj
	}
	cz = cw
ak:
	e = cz
	K = A + 1
bz:
	if w == 0 {
		goto E
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < e1 {
		goto E
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = e2
	if e2 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
E:
	hK = m.G18
	if e == hK {
		goto al
	}
	hL = m.G17
	if e == hL {
		goto al
	}
	hM = m.G5
	if e != hM {
		goto bA
	}
al:
	hN = m.G18
	e4 = base.B2i32(e == hN)
bB:
	if e4 == 0 {
		w = e
		A = K
		goto b
	}
	hO = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[9])))
	if e == e5 {
		w = e
		A = K
		goto b
	}
	hP = m.G5
	if e == hP {
		goto F
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	hR = m.G27
	if hQ != hR {
		goto bC
	}
	hS = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if hS != 1 {
		goto F
	}
	aN = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cB = aN & 32
	e6 = int32(uint32(aN)>>2) & 7
	if e6 == 1 {
		goto bD
	}
	if e6 != 2 {
		goto bE
	}
	if cB == 0 {
		goto bF
	}
	if aN&64 != 0 {
		goto bG
	}
	e7 = 28
bH:
	hT = int32(*(*uint16)(unsafe.Add(a, uint32(e+e7))))
	aO = hT
p:
	if aO == 46 {
		w = e
		A = K
		goto b
	}
F:
	h2 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	cC = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if h2 <= cC {
		goto bI
	}
	fc = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fc {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = fc + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = cC + 1
	h3 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(h3+cC<<2))) = e
	w = e
	A = K
	goto b
am:
	if 1073741823 < cv {
		y = bB
		bE = bC
		aK = bD
		goto D
	}
	er = cv + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = er
	if er != 0 {
		y = bB
		bE = bC
		aK = bD
		goto D
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	y = bB
	bE = bC
	aK = bD
	goto D
bv:
	bA = m.Env.PyObject_GetIter(m, z)
	a = m.M
	if bA != 0 {
		goto bK
	}
	ac = z
	ad = 0
	ae = g
	af = cu
	ag = c
	ah = d
	ai = f
	aj = i
	ak = h
	al = bz
	goto m
bw:
	eo = en + 1
	*(*int32)(unsafe.Add(a, uint32(z))) = eo
	ep = 0
	bB = z
	cv = eo
	bC = ep
	bD = ep
	goto am
bK:
	hi = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	eq = *(*int32)(unsafe.Add(a, uint32(hi)+112))
	if eq == 0 {
		ac = z
		ad = bA
		ae = g
		af = cu
		ag = c
		ah = d
		ai = f
		aj = i
		ak = h
		al = bz
		goto m
	}
	hj = *(*int32)(unsafe.Add(a, uint32(z)))
	bB = bA
	cv = hj
	bC = -1
	bD = eq
	goto am
G:
	bM = 0
	if bJ == bM {
		am = bM
		an = bI
		ao = bK
		ap = c
		aq = d
		ar = f
		as = i
		at = h
		au = bM
		av = bL
		goto d
	}
	ac = bM
	ad = bI
	ae = bJ
	af = bK
	ag = c
	ah = d
	ai = f
	aj = i
	ak = h
	al = bL
	goto m
an:
	fd = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < fd {
		goto ao
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = fe
	if fe != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
ao:
	bI = y
	bJ = g
	bK = 320
	bL = 0
	goto G
H:
	if bG != 0 {
		bH = bG
		goto an
	}
	bI = y
	bJ = g
	bK = 320
	bL = 0
	goto G
o:
	ey = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ey {
		goto ap
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ez
	if ez != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ap:
	if w == 0 {
		goto I
	}
	eA = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eA {
		goto I
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eB
	if eB != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
I:
	hq = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if hq == 0 {
		goto bL
	}
	eC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eC {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = eC + 1
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = i
	hr = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = f
	C = m.Env.PyObject_VectorcallMethod(m, hs, b+112, int32(-2147483646), int32(0))
	a = m.M
	eD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eD {
		goto aq
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eE
	if eE != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aq:
	if C != 0 {
		goto bN
	}
	n = b
	o = g
	p = 323
	q = k
	r = c
	s = d
	t = f
	u = i
	v = h
	goto a
bx:
	ew = m.T0[aK].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	if ew != 0 {
		e = ew
		K = A
		goto bz
	}
	ex = m.Env.PyErr_Occurred(m)
	a = m.M
	if ex == 0 {
		goto o
	}
	hn = m.G25
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	hp = Fn3495(m, ex, ho)
	a = m.M
	if hp != 0 {
		goto bO
	}
	bG = w
	goto H
aj:
	*(*int32)(unsafe.Add(a, uint32(cy))) = ev + 1
	cz = cy
	goto ak
by:
	if es <= A {
		goto o
	}
	cx = *(*int32)(unsafe.Add(a, uint32(y+16+A<<2)))
	eu = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < eu {
		cz = cx
		goto ak
	}
	cy = cx
	ev = eu
	goto aj
bO:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
J:
	hC = m.G1
	eN = 0
	bF = m.Env.PyObject_Repr(m, J)
	a = m.M
	if bF == eN {
		goto ar
	}
	hD = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[11])))
	hE = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	hF = m.G27
	if hE == hF {
		aa = bF
		goto bP
	}
	eO = Fn3608(m, bF, hD)
	a = m.M
	if eO == 0 {
		goto ar
	}
	aa = eO
bP:
	eP = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < eP {
		goto as
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eQ
	if eQ != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
as:
	hG = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[12])))
	aL = m.Env.PyUnicode_Concat(m, hH, aa)
	a = m.M
	if aL != 0 {
		goto bQ
	}
	eR = 0
	bY = eR
	bZ = 322
	b0 = eR
	b1 = c
	b2 = d
	b3 = f
	b4 = i
	b5 = h
	b6 = aa
	b7 = g
	goto O
bN:
	hv = m.G18
	if C == hv {
		goto at
	}
	hw = m.G17
	if C == hw {
		goto at
	}
	hx = m.G5
	if C != hx {
		goto bR
	}
at:
	hy = m.G18
	eJ = base.B2i32(C == hy)
bS:
	eK = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eK {
		goto au
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eL
	if eL != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
au:
	if eJ == 0 {
		goto av
	}
	hz = m.G1
	hA = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[13])))
	hB = Fn3609(m, g, hA)
	a = m.M
	if hB != -1 {
		goto av
	}
	n = b
	o = g
	p = 325
	q = k
	r = c
	s = d
	t = f
	u = i
	v = h
	goto a
bL:
	ht = *(*int32)(unsafe.Add(a, uint32(H)+4))
	hu = m.G27
	if ht != hu {
		goto bT
	}
	eF = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eF {
		J = H
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = eF + 1
	J = H
	goto J
bT:
	eG = m.Env.PyObject_Str(m, H)
	a = m.M
	if eG != 0 {
		J = eG
		goto J
	}
	n = b
	o = g
	p = 322
	q = k
	r = c
	s = d
	t = f
	u = i
	v = h
	goto a
bR:
	eH = 0
	eI = m.Env.PyObject_IsTrue(m, C)
	a = m.M
	if eH <= eI {
		eJ = eI
		goto bS
	}
	bI = eH
	bJ = C
	bK = 323
	bL = g
	goto G
av:
	eM = *(*int32)(unsafe.Add(a, uint32(g)))
	if !(eM <= 1073741823) {
		G = b
		aw = g
		ax = g
		ay = c
		az = d
		aA = f
		aB = i
		aC = h
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = eM + 1
	G = b
	aw = g
	ax = g
	ay = c
	az = d
	aA = f
	aB = i
	aC = h
	goto M
ar:
	bd = J
	be = 322
	bf = eN
	bg = c
	bh = d
	bi = f
	bj = i
	bk = h
	bl = g
	goto z
bQ:
	eS = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < eS {
		goto aw
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = eT
	if eT != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aw:
	eU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = eU
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aL
	hI = m.G9
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	aM = Fn3468(m, hJ, b+116, -2147483647, eU)
	a = m.M
	eV = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < eV {
		goto ax
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = eW
	if eW != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
ax:
	eX = 322
	if aM == 0 {
		n = b
		o = g
		p = eX
		q = k
		r = c
		s = d
		t = f
		u = i
		v = h
		goto a
	}
	cA = 0
	Fn3505(m, aM, cA, cA, cA)
	a = m.M
	eY = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eY {
		n = b
		o = g
		p = eX
		q = k
		r = c
		s = d
		t = f
		u = i
		v = h
		goto a
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = eZ
	e0 = 322
	if eZ == 0 {
		cL = b
		cM = g
		cN = e0
		cO = aM
		cP = k
		cQ = c
		cR = d
		cS = f
		cT = i
		cU = h
		goto y
	}
	n = b
	o = g
	p = e0
	q = k
	r = c
	s = d
	t = f
	u = i
	v = h
	goto a
bA:
	e3 = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if e3 < 0 {
		bG = e
		goto H
	}
	e4 = e3
	goto bB
bC:
	h1 = m.Env.PyObject_RichCompare(m, e, e5, int32(3))
	a = m.M
	fb = Fn3592(m, h1)
	a = m.M
	if fb < 0 {
		bG = e
		goto H
	}
	if fb == 0 {
		w = e
		A = K
		goto b
	}
	goto F
bE:
	if cB == 0 {
		goto bU
	}
	if aN&64 != 0 {
		goto bV
	}
	e9 = 28
bW:
	fa = e + e9
bX:
	h0 = *(*int32)(unsafe.Add(a, uint32(fa)))
	aO = h0
	goto p
bF:
	hX = *(*int32)(unsafe.Add(a, uint32(e)+28))
	hY = int32(*(*uint16)(unsafe.Add(a, uint32(hX))))
	aO = hY
	goto p
bD:
	if cB == 0 {
		goto bY
	}
	if aN&64 != 0 {
		goto bZ
	}
	e8 = 28
b0:
	hU = int32(*(*uint8)(unsafe.Add(a, uint32(e+e8))))
	aO = hU
	goto p
bG:
	e7 = 20
	goto bH
bY:
	hV = *(*int32)(unsafe.Add(a, uint32(e)+28))
	hW = int32(*(*uint8)(unsafe.Add(a, uint32(hV))))
	aO = hW
	goto p
bZ:
	e8 = 20
	goto b0
bU:
	hZ = *(*int32)(unsafe.Add(a, uint32(e)+28))
	fa = hZ
	goto bX
bV:
	e9 = 20
	goto bW
bI:
	h4 = m.Env.PyList_Append(m, g, e)
	a = m.M
	if h4 == 0 {
		w = e
		A = K
		goto b
	}
	bH = e
	goto an
aO:
	fG = *(*int32)(unsafe.Add(a, uint32(O)))
	if !(fG <= 1073741823) {
		n = L
		o = V
		p = N
		q = P
		r = Q
		s = R
		t = S
		u = T
		v = U
		goto a
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fH
	if fH != 0 {
		n = L
		o = V
		p = N
		q = P
		r = Q
		s = R
		t = S
		u = T
		v = U
		goto a
	}
	cL = L
	cM = V
	cN = N
	cO = O
	cP = P
	cQ = Q
	cR = R
	cS = S
	cT = T
	cU = U
	goto y
}
func Fn4101(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var T, eK, b, aO, aP, aQ, bn, aR, bo, aS, bp, aT, bq, aU, br, aV int32
	var eL, eM, bs, eN, bt, eO, bu, ag, bv, eP, bw, eQ, bx, ah, by, eR int32
	var bz, eS, bA, ai, eT, aW, eU, aX, aj, bB, bC, ak, bD, bE, bF, al int32
	var bG, aY, aZ, a0, a1, bH, a2, bI, eV, bJ, eW, bK, a3, eX, bL, eY int32
	var bM, a4, eZ, bN, e0, bO, U, e1, bP, bQ, e2, e3, e4, V, l, W int32
	var am, e5, bR, bS, bT, e6, a5, e7, X, bU, bV, e8, e9, fa, bW, a6 int32
	var q, fb, fc, an, ao, bX, bY, bZ, b0, Y, F, b1, b2, b3, d, b4 int32
	var b5, b6, b7, b8, a7, b9, ca, cb, fd, cc, fe, cd, ce, ff, fg, o int32
	var a8, cf, fh, cg, fi, ch, fj, fk, p, ci, cj, fl, a9, fm, ck, fn int32
	var fo, fp, fq, w, cl, cm, cn, ap, fr, fs, G, co, cp, cq, ba, cr int32
	var cs, ct, cu, cv, ft, bb, fu, Z, cw, cx, fv, fw, fx, cy, bc, r int32
	var fy, fz, aq, ar, cz, cA, cB, cC, H, aa, cD, cE, cF, fA, x, cG int32
	var cH, cI, cJ, cK, cL, cM, cN, cO, fB, y, cP, cQ, z, fC, cR, cS int32
	var fD, fE, cT, e, fF, cU, cV, A, cW, cX, cY, as, fG, cZ, B, fH int32
	var at, bd, c0, c1, c2, c3, I, ab, c4, c5, be, c, c6, c7, c8, c9 int32
	var da, db, dc, ac, fI, bf, C, fJ, dd, bg, de, bh, df, fK, au, f int32
	var g, dg, fL, fM, av, dh, di, dj, dk, aw, dl, dm, dn, do, dp, dq int32
	var dr, fN, ds, fO, dt, fP, du, J, K, L, N, fQ, dv, fR, fS, fT int32
	var dw, fU, fV, fW, fX, n, dx, dy, dz, dA, fY, fZ, f0, f1, f2, bi int32
	var dB, dC, f3, bj, dD, ax, dE, dF, dG, dH, ad, ay, dI, dJ, dK, dL int32
	var dM, dN, dO, dP, dQ, dR, dS, az, dT, dU, dV, dW, dX, dY, dZ, d0 int32
	var d1, d2, f4, f5, d3, f6, f7, f8, f9, O, d4, d5, d6, d7, ga, gb int32
	var bk, bl, d8, d9, P, Q, h, i, j, k, aA, ea, eb, ae, R, S int32
	var s, aB, ec, ed, aC, ee, ef, eg, eh, ei, bm, t, u, v, ej, ek int32
	var D, E, el, em, aD, en, eo, aE, ep, eq, aF, er, es, aG, et, eu int32
	var aH, ev, ew, ex, aI, gc, gd, ge, aJ, ey, ez, aK, eA, eB, aL, eC int32
	var eD, aM, eE, eF, aN, eG, eH, eI, af int32
	var eJ, gf, gg, gh int64
	_, _, _ = e1, e4, ge
	T = 0
	eK = m.G0
	b = eK - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = T
	eJ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eJ
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eJ
	aO = m.G1
	gf = *(*int64)(unsafe.Add(a, uint32(aO)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(aO)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(aO)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gh
	if l3 == T {
		goto M
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aP < 0 {
		goto i
	}
	if aP == 0 {
		goto M
	}
	switch l2 {
	case 0:
		goto N
	case 1:
		goto O
	case 2:
		goto P
	case 3:
		goto Q
	case 4:
		goto R
	case 5:
		goto ay
	default:
	}
az:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = U + 6561
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = U + 27635
	e1 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto aA
	}
	bP = U + 6745
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bP
	if l2 < 2 {
		goto aC
	}
	bQ = 5
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bQ
	e2 = m.G15
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	e4 = m.Env.PyErr_Format(m, e3, U+124861, b)
	a = m.M
f:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aK == 0 {
		goto j
	}
	eA = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eA {
		goto j
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = eB
	if eB != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
j:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aL == 0 {
		goto k
	}
	eC = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < eC {
		goto k
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = eD
	if eD != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
k:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aM == 0 {
		goto l
	}
	eE = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eE {
		goto l
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = eF
	if eF != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
l:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aN == 0 {
		goto m
	}
	eG = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < eG {
		goto m
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = eH
	if eH != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
m:
	eI = m.G1
	Fn3936(m, eI+6509, 440, eI+2454)
	a = m.M
	af = 0
g:
	m.G0 = b + 144
	return af
i:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aJ == 0 {
		goto f
	}
	ey = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < ey {
		goto f
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ez
	if ez != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	goto f
S:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ex
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aI = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aI + 6561
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aI + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aI + 27635
	gc = m.G15
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	ge = m.Env.PyErr_Format(m, gd, aI+124861, b+32)
	a = m.M
	goto i
c:
	am = *(*int32)(unsafe.Add(a, uint32(b)+68))
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	bR = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bR {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bR + 1
aE:
	bS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bS
	bT = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[17])))
	a5 = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[18])))
	e7 = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	X = m.Env.X_PyDict_GetItem_KnownHash(m, e6, a5, e7)
	a = m.M
	if X == bS {
		goto aF
	}
	bU = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bU {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bU + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = X
	q = X
aH:
	fb = *(*int32)(unsafe.Add(a, uint32(q)+4))
	fc = m.G12
	if fb == fc {
		goto aI
	}
	Y = q
	F = 0
	b1 = b + 100
	b2 = -2147483647
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = F
	b3 = 0
	d = Fn3935(m, Y, b1, b2, b3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d
	if F == b3 {
		goto n
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < b4 {
		goto n
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = b5
	if b5 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
n:
	b6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < b7 {
		goto T
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = b8
	if b8 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	if d != 0 {
		goto aK
	}
	a7 = b6
U:
	h = 446
	i = 0
	j = l
	k = a7
a:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aA == 0 {
		ae = h
		R = i
		S = j
		s = k
		goto h
	}
	ea = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < ea {
		ae = h
		R = i
		S = j
		s = k
		goto h
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = eb
	if eb != 0 {
		ae = h
		R = i
		S = j
		s = k
		goto h
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	ae = h
	R = i
	S = j
	s = k
h:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aB == 0 {
		goto o
	}
	ec = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ec {
		goto o
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = ed
	if ed != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
o:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aC == 0 {
		goto p
	}
	ee = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ee {
		goto p
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = ef
	if ef != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
p:
	if s == 0 {
		goto q
	}
	eg = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eg {
		goto q
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eh
	if eh != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
q:
	ei = m.G1
	Fn3936(m, ei+6509, ae, ei+2454)
	a = m.M
	bm = 0
	if R == bm {
		D = S
		E = bm
		goto r
	}
	t = R
	u = S
	v = bm
d:
	ej = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ej {
		D = u
		E = v
		goto r
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ek
	if ek != 0 {
		D = u
		E = v
		goto r
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	D = u
	E = v
r:
	if D == 0 {
		goto s
	}
	el = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < el {
		goto s
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = em
	if em != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
s:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aD == 0 {
		goto t
	}
	en = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < en {
		goto t
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = eo
	if eo != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
t:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aE == 0 {
		goto u
	}
	ep = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < ep {
		goto u
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = eq
	if eq != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
u:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aF == 0 {
		goto v
	}
	er = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < er {
		goto v
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = es
	if es != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
v:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aG == 0 {
		goto w
	}
	et = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < et {
		goto w
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = eu
	if eu != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
w:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aH == 0 {
		af = E
		goto g
	}
	ev = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ev {
		af = E
		goto g
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = ew
	if ew != 0 {
		af = E
		goto g
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	af = E
	goto g
M:
	aX = 0
	switch l2 + -2 {
	case 0:
		aY = T
		aZ = aX
		a0 = aX
		goto V
	case 1:
		bE = aX
		bF = T
		goto W
	case 2:
		bC = T
		goto X
	case 3:
		goto aL
	default:
		goto az
	}
N:
	aV = 0
	eL = m.G1
	eM = Fn4020(m, l3, l1+l2<<2, b+96, aV, b+64, l2, aP, eL+6561, aV)
	a = m.M
	if eM < aV {
		goto i
	}
	bs = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bs != 0 {
		ag = bs
		goto aM
	}
	eN = m.G5
	bt = *(*int32)(unsafe.Add(a, uint32(eN)))
	if 1073741823 < bt {
		goto aN
	}
	eO = m.G5
	*(*int32)(unsafe.Add(a, uint32(eO))) = bt + 1
aN:
	bu = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bu
	ag = bu
aM:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bv != 0 {
		ah = bv
		goto aO
	}
	eP = m.G5
	bw = *(*int32)(unsafe.Add(a, uint32(eP)))
	if 1073741823 < bw {
		goto aP
	}
	eQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(eQ))) = bw + 1
aP:
	bx = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bx
	ah = bx
aO:
	by = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if by != 0 {
		ai = by
		goto aQ
	}
	eR = m.G5
	bz = *(*int32)(unsafe.Add(a, uint32(eR)))
	if 1073741823 < bz {
		goto aR
	}
	eS = m.G5
	*(*int32)(unsafe.Add(a, uint32(eS))) = bz + 1
aR:
	bA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bA
	ai = bA
aQ:
	if 1 < uint32(l2) {
		V = ai
		l = ag
		W = ah
		goto c
	}
	eT = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if eT == 0 {
		ex = l2
		goto S
	}
	aW = l2 + 1
	if aW == 2 {
		V = ai
		l = ag
		W = ah
		goto c
	}
	eU = *(*int32)(unsafe.Add(a, uint32(b+64+aW<<2)))
	if eU == 0 {
		ex = aW
		goto S
	}
	V = ai
	l = ag
	W = ah
	goto c
O:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)))
	br = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < br {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = br + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aU
	goto N
P:
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < bq {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = bq + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aT
	goto O
Q:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < bp {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = bp + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aS
	goto P
R:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bo {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bo + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aR
	goto Q
ay:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bn = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bn {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bn + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aQ
	goto R
V:
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < bH {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = bH + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bI = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < bI {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = bI + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a2
	if aZ != 0 {
		a3 = aZ
		goto aZ
	}
	eV = m.G5
	bJ = *(*int32)(unsafe.Add(a, uint32(eV)))
	if 1073741823 < bJ {
		goto a0
	}
	eW = m.G5
	*(*int32)(unsafe.Add(a, uint32(eW))) = bJ + 1
a0:
	bK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bK
	a3 = bK
aZ:
	if a0 != 0 {
		a4 = a0
		goto a1
	}
	eX = m.G5
	bL = *(*int32)(unsafe.Add(a, uint32(eX)))
	if 1073741823 < bL {
		goto a2
	}
	eY = m.G5
	*(*int32)(unsafe.Add(a, uint32(eY))) = bL + 1
a2:
	bM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bM
	a4 = bM
a1:
	if aY != 0 {
		V = aY
		l = a3
		W = a4
		goto c
	}
	eZ = m.G5
	bN = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if 1073741823 < bN {
		goto a3
	}
	e0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(e0))) = bN + 1
a3:
	bO = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bO
	V = bO
	l = a3
	W = a4
	goto c
W:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bG {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bG + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = al
	aY = bF
	aZ = al
	a0 = bE
	goto V
X:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bD {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bD + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ak
	bE = ak
	bF = bC
	goto W
aL:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bB = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bB {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bB + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aj
	bC = aj
	goto X
aA:
	bP = U + 7219
	goto aB
aC:
	bQ = 2
	goto aD
aK:
	b9 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b9 {
		goto Y
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ca
	if ca != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	cb = *(*int32)(unsafe.Add(a, uint32(am)+4))
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(cb)+87)))
	if fd&16 != 0 {
		goto a7
	}
	cc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cc
	fe = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[19])))
	ce = *(*int32)(unsafe.Add(a, uint32(cb)+72))
	if ce == cc {
		goto a8
	}
	ff = m.T0[ce].(func(*base.Module, int32, int32) int32)(m, am, cd)
	a = m.M
	o = ff
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = o
	a8 = 0
	cf = 449
	if o != 0 {
		goto ba
	}
	h = cf
	i = a8
	j = d
	k = 0
	goto a
aF:
	bV = m.Env.PyErr_Occurred(m)
	a = m.M
	if bV == 0 {
		goto Z
	}
	e8 = m.G22
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	fa = m.Env.PyErr_GivenExceptionMatches(m, bV, e9)
	a = m.M
	if fa != 0 {
		goto bb
	}
	bW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bW
	a7 = bW
	goto U
Z:
	a6 = Fn3943(m, a5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a6
	if a6 != 0 {
		q = a6
		goto aH
	}
	a7 = 0
	goto U
bb:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Z
aI:
	an = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bX = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bX {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bX + 1
bc:
	bY = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bY {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bY + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ao
	bZ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bZ {
		goto aa
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b0
	if b0 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aa:
	Y = ao
	F = an
	b1 = b + 96
	b2 = 2
	goto aJ
b:
	h = P
	i = 0
	j = d
	k = Q
	goto a
a7:
	cu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cu
	cv = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[17])))
	bb = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[20])))
	fu = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, ft, bb, fu)
	a = m.M
	if Z == cu {
		goto be
	}
	cw = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cw {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = cw + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = Z
	r = Z
bg:
	fy = *(*int32)(unsafe.Add(a, uint32(r)+4))
	fz = m.G12
	if fy == fz {
		goto bh
	}
	H = 0
	aa = r
	cD = b + 96 | 4
	cE = -2147483647
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e5
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = d
	cF = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fA
	x = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[22])))
	if x == 0 {
		goto e
	}
	cG = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cG {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = cG + 1
bj:
	cH = m.Env.PyObject_Vectorcall(m, aa, cD, cE, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cH
	if H == 0 {
		goto x
	}
	cI = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cI {
		goto x
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cJ
	if cJ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	cK = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cK {
		goto ab
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cL
	if cL != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ab:
	cM = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cM {
		goto ac
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cN
	if cN != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
ac:
	cO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cO
	if cH == cO {
		goto e
	}
	fB = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(b)+140))
	cP = *(*int32)(unsafe.Add(a, uint32(y)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[23])))
	z = m.Env.X_PyType_Lookup(m, cP, cQ)
	a = m.M
	if z == 0 {
		goto bk
	}
	fC = *(*int32)(unsafe.Add(a, uint32(z)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(fC)+136))
	if cR != 0 {
		goto bl
	}
	cS = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cS {
		e = z
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = cS + 1
	e = z
ad:
	fF = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(y)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[24])))
	A = m.Env.X_PyType_Lookup(m, cU, cV)
	a = m.M
	if A == 0 {
		goto bm
	}
	cW = *(*int32)(unsafe.Add(a, uint32(A)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)+136))
	if cX != 0 {
		goto bn
	}
	cY = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cY {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = cY + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = A
	cZ = cW
	B = A
bp:
	fH = m.G12
	if cZ == fH {
		goto bq
	}
	I = 0
	ab = B
	c4 = -2147483648
	c5 = b + 100
br:
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = I
	c = Fn3935(m, ab, c5, c4, be)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c
	if I == be {
		goto y
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < c6 {
		goto y
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = c7
	if c7 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
y:
	c8 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < c8 {
		goto ae
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = c9
	if c9 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ae:
	da = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = da
	if c == da {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	db = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < db {
		goto af
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dc
	if dc != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
af:
	ac = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fI = *(*int32)(unsafe.Add(a, uint32(ac)+92))
	bf = fI
bs:
	C = *(*int32)(unsafe.Add(a, uint32(bf)))
	if C == 0 {
		goto bt
	}
	fJ = m.G5
	if C != fJ {
		goto bu
	}
bt:
	dd = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	if dd != 0 {
		bf = dd
		goto bs
	}
	bg = 0
	au = bg
	f = bg
	g = bg
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c
	dg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dg {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dg + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = am
	fL = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	av = m.Env.PyObject_VectorcallMethod(m, fM, b+96, int32(-2147483646), int32(0))
	a = m.M
	dh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dh {
		goto ag
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = di
	if di != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ag:
	dj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dj
	if av == dj {
		goto bx
	}
	dk = *(*int32)(unsafe.Add(a, uint32(ac)+92))
	aw = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = au
	dl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dl
	if aw == dl {
		goto A
	}
	dm = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dm {
		goto A
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dn
	if dn != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
A:
	if f == 0 {
		goto B
	}
	do = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < do {
		goto B
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dp
	if dp != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	if g == 0 {
		goto C
	}
	dq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dq {
		goto C
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dr
	if dr != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
C:
	fN = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[26])))
	fO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(fO)+64))
	if dt != 0 {
		goto by
	}
	fP = m.Env.PyObject_Call(m, e, ds, int32(0))
	a = m.M
	O = fP
ah:
	d4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < d4 {
		goto ai
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = d5
	if d5 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ai:
	if O != 0 {
		goto bz
	}
	h = 450
	i = c
	j = d
	k = 0
	goto a
a8:
	fg = m.Env.PyObject_GetAttr(m, am, cd)
	a = m.M
	o = fg
	goto a9
ba:
	fh = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[27])))
	fi = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(fi)+72))
	if ch == 0 {
		goto bA
	}
	fj = m.T0[ch].(func(*base.Module, int32, int32) int32)(m, o, cg)
	a = m.M
	p = fj
bB:
	if p != 0 {
		goto bC
	}
	h = cf
	i = a8
	j = d
	k = 0
	goto a
bA:
	fk = m.Env.PyObject_GetAttr(m, o, cg)
	a = m.M
	p = fk
	goto bB
bC:
	ci = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ci {
		goto aj
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cj
	if cj != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aj:
	fl = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[28])))
	fm = m.G5
	if a9 == fm {
		goto bD
	}
	ck = *(*int32)(unsafe.Add(a, uint32(p)+4))
	fn = *(*int32)(unsafe.Add(a, uint32(ck)+84))
	fo = m.G27
	if ck == fo {
		goto ak
	}
	if fn&268435456 == 0 {
		goto ak
	}
bD:
	fp = m.Env.PyNumber_Remainder(m, a9, p)
	a = m.M
	w = fp
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = w
	cl = 448
	if w == 0 {
		h = cl
		i = a8
		j = d
		k = p
		goto a
	}
	cm = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cm {
		goto al
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cn
	if cn != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
al:
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = w
	fr = m.G15
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	G = Fn3935(m, fs, b+100, -2147483647, ap)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = G
	co = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < co {
		goto am
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cp
	if cp != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
am:
	cq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cq
	if G == cq {
		P = cl
		Q = ap
		goto b
	}
	ba = 0
	Fn3969(m, G, ba, ba)
	a = m.M
	cr = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cr {
		goto an
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cs
	if cs != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
an:
	ct = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ct
	ae = 448
	R = ba
	S = d
	s = ct
	goto h
ak:
	fq = m.Env.PyUnicode_Format(m, a9, p)
	a = m.M
	w = fq
	goto bE
e:
	P = 450
	Q = 0
	goto b
be:
	cx = m.Env.PyErr_Occurred(m)
	a = m.M
	if cx == 0 {
		goto ao
	}
	fv = m.G22
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	fx = m.Env.PyErr_GivenExceptionMatches(m, cx, fw)
	a = m.M
	if fx != 0 {
		goto bF
	}
	cy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cy
	P = 450
	Q = cy
	goto b
ao:
	bc = Fn3943(m, bb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bc
	if bc == 0 {
		goto e
	}
	r = bc
	goto bg
bF:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ao
bh:
	aq = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(r)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cz {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = cz + 1
bG:
	cA = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cA {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = cA + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ar
	cB = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cB {
		goto ap
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cC
	if cC != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ap:
	H = aq
	aa = ar
	cD = b + 96
	cE = 2
	goto bi
bl:
	cT = m.T0[cR].(func(*base.Module, int32, int32, int32) int32)(m, z, y, cP)
	a = m.M
	if cT == 0 {
		goto e
	}
	e = cT
	goto ad
bk:
	fD = m.G4
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	m.Env.PyErr_SetObject(m, fE, cQ)
	a = m.M
	goto e
z:
	bk = 0
	bl = 450
	d8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < d8 {
		P = bl
		Q = bk
		goto b
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = d9
	if d9 != 0 {
		P = bl
		Q = bk
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	P = bl
	Q = bk
	goto b
bm:
	ga = m.G4
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	m.Env.PyErr_SetObject(m, gb, cV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	goto z
bn:
	as = m.T0[cX].(func(*base.Module, int32, int32, int32) int32)(m, A, y, cU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = as
	if as == 0 {
		goto z
	}
	fG = *(*int32)(unsafe.Add(a, uint32(as)+4))
	cZ = fG
	B = as
	goto bp
bq:
	at = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(B)+12))
	c0 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < c0 {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = c0 + 1
bI:
	c1 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < c1 {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = c1 + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = at
	c2 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < c2 {
		goto aq
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = c3
	if c3 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aq:
	I = bd
	ab = at
	c4 = 1
	c5 = b + 96
	goto br
bu:
	de = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < de {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = de + 1
bK:
	bh = *(*int32)(unsafe.Add(a, uint32(C)+4))
	df = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < df {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = df + 1
bL:
	fK = m.Env.PyException_GetTraceback(m, C)
	a = m.M
	au = C
	f = bh
	g = fK
	goto bv
by:
	f4 = m.G1
	f5 = m.Env.Py_EnterRecursiveCall(m, f4+12782)
	a = m.M
	if f5 != 0 {
		goto ar
	}
	d3 = m.T0[dt].(func(*base.Module, int32, int32, int32) int32)(m, e, ds, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if d3 != 0 {
		O = d3
		goto ah
	}
	f6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f6 != 0 {
		goto ar
	}
	f7 = m.G1
	f8 = m.G20
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	m.Env.PyErr_SetString(m, f9, f7+51519)
	a = m.M
ar:
	O = 0
	goto ah
bx:
	du = m.G1
	Fn3936(m, du+6509, 451, du+2454)
	a = m.M
	Fn4045(m, ac, b+136, b+140, b+132)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = J
	K = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = K
	L = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = L
	N = m.Env.PyTuple_FromArray(m, b+96, int32(3))
	a = m.M
	if N == 0 {
		goto D
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(fQ)+64))
	if dv != 0 {
		goto bM
	}
	fR = m.Env.PyObject_Call(m, e, N, int32(0))
	a = m.M
	n = fR
as:
	dx = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dx {
		goto at
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dy
	if dy != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
at:
	dz = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dz {
		goto au
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dA
	if dA != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
au:
	if n == 0 {
		goto D
	}
	fY = m.G18
	if n == fY {
		goto av
	}
	fZ = m.G17
	if n == fZ {
		goto av
	}
	f0 = m.G5
	if n != f0 {
		goto bN
	}
av:
	f1 = m.G18
	bi = base.B2i32(n == f1)
bO:
	dB = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dB {
		goto aw
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dC
	if dC != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aw:
	if bi < 0 {
		goto D
	}
	if bi != 0 {
		goto bP
	}
	f3 = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn3959(m, f3, J, K, L)
	a = m.M
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bj
D:
	dD = *(*int32)(unsafe.Add(a, uint32(ac)+92))
	ax = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = au
	if ax == 0 {
		goto E
	}
	dE = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dE {
		goto E
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dF
	if dF != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
E:
	if f == 0 {
		goto F
	}
	dG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dG {
		goto F
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dH
	if dH != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
F:
	ad = 0
	ay = 450
	if g == ad {
		h = ay
		i = c
		j = d
		k = ad
		goto a
	}
	dI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dI {
		h = ay
		i = c
		j = d
		k = ad
		goto a
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dJ
	if dJ != 0 {
		h = ay
		i = c
		j = d
		k = ad
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	h = ay
	i = c
	j = d
	k = ad
	goto a
bP:
	if J == 0 {
		goto G
	}
	dK = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dK {
		goto G
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dL
	if dL != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
G:
	dM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dM
	if K == dM {
		goto H
	}
	dN = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dN {
		goto H
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dO
	if dO != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
H:
	dP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dP
	if L == dP {
		goto I
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dQ {
		goto I
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dR
	if dR != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
I:
	dS = *(*int32)(unsafe.Add(a, uint32(ac)+92))
	az = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = au
	dT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dT
	if az == dT {
		goto J
	}
	dU = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dU {
		goto J
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dV
	if dV != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
J:
	if f == 0 {
		goto K
	}
	dW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dW {
		goto K
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dX
	if dX != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
K:
	if g == 0 {
		goto L
	}
	dY = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dY {
		goto L
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dZ
	if dZ != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
L:
	d0 = m.G5
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < d1 {
		t = c
		u = d
		v = d0
		goto d
	}
	d2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d2))) = d1 + 1
	t = c
	u = d
	v = d2
	goto d
bM:
	fS = m.G1
	fT = m.Env.Py_EnterRecursiveCall(m, fS+12782)
	a = m.M
	if fT != 0 {
		goto ax
	}
	dw = m.T0[dv].(func(*base.Module, int32, int32, int32) int32)(m, e, N, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if dw != 0 {
		n = dw
		goto as
	}
	fU = m.Env.PyErr_Occurred(m)
	a = m.M
	if fU != 0 {
		goto ax
	}
	fV = m.G1
	fW = m.G20
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	m.Env.PyErr_SetString(m, fX, fV+51519)
	a = m.M
ax:
	n = 0
	goto as
bN:
	f2 = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	bi = f2
	goto bO
bz:
	d6 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < d6 {
		t = c
		u = d
		v = av
		goto d
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = d7
	if d7 != 0 {
		t = c
		u = d
		v = av
		goto d
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	t = c
	u = d
	v = av
	goto d
}
func Fn6009(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bo, ez, b, eA, aY, aZ, bp, eB, eC, F, ar, eD, eE, eF, as, bq int32
	var c, o, a0, br, V, eG, a1, G, eH, bs, a2, at, eI, eJ, eK, bt int32
	var bu, bv, a3, bw, eL, a4, p, q, bx, a5, eM, eN, eO, eP, eQ, by int32
	var au, eR, a6, w, eS, bz, W, bA, av, bB, eT, r, s, n, bC, bD int32
	var eU, eV, aw, bE, bF, eW, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP int32
	var bQ, bR, bS, eX, bT, eY, ax, ay, H, x, eZ, bU, e0, e1, e2, e3 int32
	var e4, a7, e5, bV, bW, a8, e6, bX, a9, bY, e7, e8, ba, bZ, e9, L int32
	var b0, fa, N, b1, b2, b3, az, b4, b5, fb, b6, fc, O, b7, b8, fd int32
	var X, b9, ca, aA, fe, cb, cc, ff, cd, ce, fg, P, cf, cg, fh, bb int32
	var fi, Y, ch, ci, fj, fk, fl, cj, d, fm, ck, fn, cl, fo, fp, cm int32
	var fq, fr, fs, ft, cn, co, Z, cp, cq, aa, cr, cs, e, ab, aB, ct int32
	var cu, cv, t, cw, fu, cx, cy, cz, bc, cA, ac, cB, bd, cC, ad, ae int32
	var cD, cE, cF, cG, aC, cH, cI, cJ, cK, cL, cM, Q, aD, aE, fv, fw int32
	var aF, cN, cO, cP, cQ, cR, cS, be, fx, fy, fz, fA, af, y, z, A int32
	var B, cT, aG, cU, cV, cW, cX, cY, cZ, I, aH, bf, fB, fC, fD, c0 int32
	var fE, u, fF, fG, aI, aJ, c1, c2, c3, c4, c5, ag, R, c6, S, c7 int32
	var c8, c9, da, fH, db, dc, aK, dd, de, df, dg, dh, di, dj, f, g int32
	var h, aL, dk, dl, dm, dn, do, dp, C, i, j, dq, aM, dr, ds, dt int32
	var aN, du, dv, dw, dx, fI, J, D, fJ, dy, fK, fL, fM, fN, fO, bg int32
	var dz, dA, bh, fP, dB, bi, dC, fQ, fR, bj, fS, T, dD, dE, fT, bk int32
	var fU, ah, dF, dG, fV, fW, fX, dH, k, fY, dI, fZ, dJ, f0, f1, dK int32
	var f2, f3, f4, f5, dL, dM, ai, dN, dO, aj, dP, dQ, l, ak, aO, dR int32
	var dS, dT, v, dU, f6, dV, dW, dX, bl, dY, al, dZ, bm, d0, am, an int32
	var d1, d2, d3, d4, aP, d5, d6, d7, d8, d9, ea, U, aQ, aR, f7, f8 int32
	var aS, eb, ec, ed, ee, ef, eg, bn, f9, ao, ap, eh, aT, ei, ej, ek int32
	var el, em, en, aU, eo, ep, aV, eq, er, aW, es, et, ga, E, K, eu int32
	var ev, aX, ew, ex, ey, aq int32
	var gb int64
	_, _, _, _, _, _ = eF, eK, eO, fw, fD, f8
	bo = 0
	ez = m.G0
	b = ez - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bo
	eA = m.G1
	gb = *(*int64)(unsafe.Add(a, uint32(eA)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gb
	if l3 == bo {
		goto U
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aY < 0 {
		goto e
	}
	if aY == 0 {
		goto U
	}
	switch l2 {
	case 0:
		goto V
	case 1:
		goto av
	default:
	}
aw:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	at = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = at + 38344
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = at + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = at + 125320
	eI = m.G15
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	eK = m.Env.PyErr_Format(m, eJ, at+124861, b+32)
	a = m.M
e:
	ey = m.G1
	Fn5700(m, ey+38280, 683, ey+3818)
	a = m.M
	aq = 0
g:
	m.G0 = b + 144
	return aq
W:
	bx = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	if bx != 0 {
		goto ax
	}
	a5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = a5 + 61712
	eM = m.G11
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	eO = m.Env.PyErr_Format(m, eN, a5+62705, b)
	a = m.M
	f = c
	g = a5 + 3818
	h = 685
a:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aL == 0 {
		C = f
		i = g
		j = h
		goto d
	}
	dk = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < dk {
		C = f
		i = g
		j = h
		goto d
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = dl
	if dl != 0 {
		C = f
		i = g
		j = h
		goto d
	}
	dm = aL
	dn = f
	do = g
	dp = h
ay:
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
	C = dn
	i = do
	j = dp
d:
	dq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dq
	aM = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aM == dq {
		goto m
	}
	dr = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < dr {
		goto m
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = ds
	if ds != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
m:
	dt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dt
	aN = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aN == dt {
		goto n
	}
	du = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < du {
		goto n
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = dv
	if dv != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
n:
	dw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(V)+88))
	fI = m.G15
	if dx == dw {
		ao = i
		ap = j
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(dx)+4))
	D = *(*int32)(unsafe.Add(a, uint32(fI)))
	if J == D {
		goto o
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(D)+4))
	dy = *(*int32)(unsafe.Add(a, uint32(fJ)+84))
	if dy&67108864 == 0 {
		goto az
	}
	fK = Fn6010(m, J, D)
	a = m.M
	bj = fK
X:
	if bj == 0 {
		ao = i
		ap = j
		goto h
	}
o:
	fS = m.G1
	Fn5700(m, fS+38280, j, i)
	a = m.M
	Fn6011(m, V, b+120, b+128, b+124)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(b)+128))
	dD = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dD {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = dD + 1
aA:
	dE = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[30])))
	bk = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[31])))
	fU = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	ah = m.Env.X_PyDict_GetItem_KnownHash(m, fT, bk, fU)
	a = m.M
	if ah == 0 {
		goto aB
	}
	dF = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dF {
		k = ah
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = dF + 1
	k = ah
Y:
	fY = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[32])))
	fZ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(fZ)+64))
	if dJ == 0 {
		goto aC
	}
	f0 = m.G1
	f1 = m.Env.Py_EnterRecursiveCall(m, f0+12782)
	a = m.M
	if f1 != 0 {
		l = k
		goto b
	}
	dK = m.T0[dJ].(func(*base.Module, int32, int32, int32) int32)(m, k, dI, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if dK != 0 {
		ai = dK
		goto Z
	}
	f2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f2 != 0 {
		l = k
		goto b
	}
	f3 = m.G1
	f4 = m.G20
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	m.Env.PyErr_SetString(m, f5, f3+51519)
	a = m.M
	l = k
b:
	ak = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aO
	if l == aO {
		goto p
	}
	dR = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dR {
		goto p
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dS
	if dS != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	dT = *(*int32)(unsafe.Add(a, uint32(ak)+92))
	v = *(*int32)(unsafe.Add(a, uint32(dT)))
	dU = 0
	*(*int32)(unsafe.Add(a, uint32(dT))) = dU
	if v == dU {
		goto aD
	}
	f6 = m.G5
	if v != f6 {
		goto aE
	}
aD:
	dV = 0
	if v == dV {
		goto q
	}
	dW = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dW {
		goto q
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dX
	if dX != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
q:
	d0 = 0
	am = d0
	an = d0
	d1 = dV
aF:
	Fn6011(m, ak, b+132, b+136, b+140)
	a = m.M
	d2 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < d2 {
		goto aa
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = d3
	if d3 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aa:
	d4 = *(*int32)(unsafe.Add(a, uint32(ak)+92))
	aP = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d1
	if aP == 0 {
		goto r
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < d5 {
		goto r
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = d6
	if d6 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
r:
	if an == 0 {
		goto s
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < d7 {
		goto s
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = d8
	if d8 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
s:
	if am == 0 {
		goto t
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < d9 {
		goto t
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = ea
	if ea != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
t:
	U = *(*int32)(unsafe.Add(a, uint32(b)+140))
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+132))
	aR = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aR == 0 {
		goto ab
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(aR)+20))
	if f7 == U {
		goto ab
	}
	f8 = m.Env.PyException_SetTraceback(m, aR, U)
	a = m.M
ab:
	aS = *(*int32)(unsafe.Add(a, uint32(ak)+88))
	*(*int32)(unsafe.Add(a, uint32(ak)+88)) = aR
	if aS == 0 {
		goto u
	}
	eb = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eb {
		goto u
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = ec
	if ec != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
u:
	if aQ == 0 {
		goto v
	}
	ed = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < ed {
		goto v
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ee
	if ee != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
v:
	if U == 0 {
		goto w
	}
	ef = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ef {
		goto w
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = eg
	if eg != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
w:
	bn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bn
	f9 = m.G1
	ao = f9 + 3818
	ap = 698
h:
	eh = *(*int32)(unsafe.Add(a, uint32(V)+92))
	aT = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = a4
	if aT == 0 {
		goto x
	}
	ei = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < ei {
		goto x
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = ej
	if ej != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
x:
	if p == 0 {
		goto y
	}
	ek = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ek {
		goto y
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = el
	if el != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
y:
	if q == 0 {
		goto z
	}
	em = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < em {
		goto z
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = en
	if en != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
z:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aU == 0 {
		goto A
	}
	eo = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < eo {
		goto A
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = ep
	if ep != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
A:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aV == 0 {
		goto B
	}
	eq = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < eq {
		goto B
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = er
	if er != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
B:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aW == 0 {
		goto C
	}
	es = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < es {
		goto C
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = et
	if et != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
C:
	ga = m.G1
	Fn5700(m, ga+38280, ap, ao)
	a = m.M
	E = 0
	K = C
i:
	eu = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eu {
		goto ac
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ev
	if ev != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ac:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aX == 0 {
		aq = E
		goto g
	}
	ew = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < ew {
		aq = E
		goto g
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = ex
	if ex != 0 {
		aq = E
		goto g
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	aq = E
	goto g
aG:
	bv = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bv {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bv + 1
aH:
	a3 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < bw {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = bw + 1
aI:
	eL = m.Env.PyException_GetTraceback(m, G)
	a = m.M
	a4 = G
	p = a3
	q = eL
	goto W
aJ:
	if F == 0 {
		goto e
	}
	bt = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bt {
		goto e
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bu
	if bu != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto e
D:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = o
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	br = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < br {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = br + 1
aK:
	V = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	eG = *(*int32)(unsafe.Add(a, uint32(V)+92))
	a1 = eG
aL:
	G = *(*int32)(unsafe.Add(a, uint32(a1)))
	if G == 0 {
		goto aM
	}
	eH = m.G5
	if G != eH {
		goto aG
	}
aM:
	bs = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	if bs != 0 {
		a1 = bs
		goto aL
	}
	a2 = 0
	a4 = a2
	p = a2
	q = a2
	goto W
U:
	if l2 != 1 {
		goto aw
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	bq = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bq {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bq + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = as
	c = as
	goto D
V:
	eB = m.G1
	eC = Fn5903(m, l3, l1+l2<<2, b+96, b+92, l2, aY, eB+38344)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if eC < 0 {
		goto aJ
	}
	if l2 != 0 {
		c = F
		goto D
	}
	if F != 0 {
		c = F
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	ar = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ar + 38344
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ar + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ar + 125320
	eD = m.G15
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = m.Env.PyErr_Format(m, eE, ar+124861, b+64)
	a = m.M
	goto e
av:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	bp = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < bp {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = bp + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aZ
	goto V
ax:
	eP = m.G31
	eQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	by = *(*int32)(unsafe.Add(a, uint32(eQ)+84))
	if bx != eP {
		goto aP
	}
	if by&134217728 == 0 {
		goto aQ
	}
	au = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	eR = *(*int32)(unsafe.Add(a, uint32(au)+92))
	a6 = eR
aR:
	w = *(*int32)(unsafe.Add(a, uint32(a6)))
	if w == 0 {
		goto aS
	}
	eS = m.G5
	if w != eS {
		goto aT
	}
aS:
	bz = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	if bz != 0 {
		a6 = bz
		goto aR
	}
	W = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = W
	r = W
	s = W
	n = W
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c
	bC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bC {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bC + 1
aV:
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bD
	eU = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	aw = m.Env.PyObject_VectorcallMethod(m, eV, b+96, int32(-2147483647), bD)
	a = m.M
	bE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bE {
		goto ad
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bF
	if bF != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ad:
	eW = m.G1
	if aw == 0 {
		goto aW
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bG {
		goto ae
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bH
	if bH != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ae:
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bI
	if s == bI {
		goto E
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bJ {
		goto E
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bK
	if bK != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
E:
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bL
	if r == bL {
		goto F
	}
	bM = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bM {
		goto F
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bN
	if bN != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
F:
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bO
	if n == bO {
		goto G
	}
	bP = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bP {
		goto G
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bQ
	if bQ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	I = aw
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	aH = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	if aH != 0 {
		goto aY
	}
	bf = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bf + 36059
	fB = m.G11
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	fD = m.Env.PyErr_Format(m, fC, bf+62705, b+16)
	a = m.M
	db = bf + 3818
aZ:
	f = I
	g = db
	h = 696
	goto a
f:
	cT = *(*int32)(unsafe.Add(a, uint32(au)+92))
	aG = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = af
	if aG == 0 {
		goto H
	}
	cU = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < cU {
		goto H
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = cV
	if cV != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
H:
	if A == 0 {
		goto I
	}
	cW = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cW {
		goto I
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cX
	if cX != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
I:
	if B == 0 {
		f = c
		g = y
		h = z
		goto a
	}
	cY = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cY {
		f = c
		g = y
		h = z
		goto a
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cZ
	if cZ != 0 {
		f = c
		g = y
		h = z
		goto a
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	f = c
	g = y
	h = z
	goto a
j:
	fg = m.G1
	Fn5700(m, fg+38280, ax, ay)
	a = m.M
	Fn6011(m, au, b+128, b+124, b+120)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(b)+124))
	cf = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cf {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = cf + 1
a0:
	cg = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[30])))
	bb = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[31])))
	fi = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, fh, bb, fi)
	a = m.M
	if Y == 0 {
		goto a1
	}
	ch = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ch {
		d = Y
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = ch + 1
	d = Y
af:
	fm = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[34])))
	fn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(fn)+64))
	if cl == 0 {
		goto a2
	}
	fo = m.G1
	fp = m.Env.Py_EnterRecursiveCall(m, fo+12782)
	a = m.M
	if fp != 0 {
		e = d
		goto c
	}
	cm = m.T0[cl].(func(*base.Module, int32, int32, int32) int32)(m, d, ck, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cm != 0 {
		Z = cm
		goto ag
	}
	fq = m.Env.PyErr_Occurred(m)
	a = m.M
	if fq != 0 {
		e = d
		goto c
	}
	fr = m.G1
	fs = m.G20
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	m.Env.PyErr_SetString(m, ft, fr+51519)
	a = m.M
	e = d
c:
	ab = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aB
	if e == aB {
		goto J
	}
	ct = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ct {
		goto J
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cu
	if cu != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
J:
	cv = *(*int32)(unsafe.Add(a, uint32(ab)+92))
	t = *(*int32)(unsafe.Add(a, uint32(cv)))
	cw = 0
	*(*int32)(unsafe.Add(a, uint32(cv))) = cw
	if t == cw {
		goto a3
	}
	fu = m.G5
	if t != fu {
		goto a4
	}
a3:
	cx = 0
	if t == cx {
		goto K
	}
	cy = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cy {
		goto K
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cz
	if cz != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
K:
	cC = 0
	ad = cC
	ae = cC
	cD = cx
a5:
	Fn6011(m, ab, b+116, b+112, b+108)
	a = m.M
	cE = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cE {
		goto ah
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cF
	if cF != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ah:
	cG = *(*int32)(unsafe.Add(a, uint32(ab)+92))
	aC = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cD
	if aC == 0 {
		goto L
	}
	cH = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cH {
		goto L
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = cI
	if cI != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
L:
	if ae == 0 {
		goto M
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cJ {
		goto M
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cK
	if cK != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
M:
	if ad == 0 {
		goto N
	}
	cL = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cL {
		goto N
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cM
	if cM != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
N:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+108))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+116))
	aE = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aE == 0 {
		goto ai
	}
	fv = *(*int32)(unsafe.Add(a, uint32(aE)+20))
	if fv == Q {
		goto ai
	}
	fw = m.Env.PyException_SetTraceback(m, aE, Q)
	a = m.M
ai:
	aF = *(*int32)(unsafe.Add(a, uint32(ab)+88))
	*(*int32)(unsafe.Add(a, uint32(ab)+88)) = aE
	if aF == 0 {
		goto O
	}
	cN = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < cN {
		goto O
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = cO
	if cO != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
O:
	if aD == 0 {
		goto P
	}
	cP = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < cP {
		goto P
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = cQ
	if cQ != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
P:
	if Q == 0 {
		goto Q
	}
	cR = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cR {
		goto Q
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cS
	if cS != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
Q:
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = be
	fx = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(b)+132))
	fz = *(*int32)(unsafe.Add(a, uint32(b)+136))
	fA = *(*int32)(unsafe.Add(a, uint32(b)+140))
	af = fz
	y = fx + 3818
	z = 690
	A = fA
	B = fy
	goto f
aP:
	if by&268435456 == 0 {
		goto a6
	}
	I = c
	goto aX
aQ:
	bZ = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[31])))
	L = Fn5681(m, e9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = L
	if L != 0 {
		goto a7
	}
	C = c
	i = bZ + 3818
	j = 692
	goto d
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = w
	bA = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bA {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bA + 1
a8:
	av = *(*int32)(unsafe.Add(a, uint32(w)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = av
	bB = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bB {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bB + 1
a9:
	eT = m.Env.PyException_GetTraceback(m, w)
	a = m.M
	r = w
	s = av
	n = eT
	goto aU
aW:
	bR = 688
	bS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bS
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bS
	eX = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(au)+88))
	eY = m.G60
	if bT == 0 {
		af = r
		y = eX + 3818
		z = bR
		A = s
		B = n
		goto f
	}
	if aw != 0 {
		goto ba
	}
	ax = 688
bb:
	if aw != 0 {
		goto bc
	}
	ay = eW + 3818
bd:
	H = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	x = *(*int32)(unsafe.Add(a, uint32(eY)))
	if H == x {
		goto j
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(eZ)+84))
	if bU&67108864 == 0 {
		goto be
	}
	e0 = Fn6010(m, H, x)
	a = m.M
	ba = e0
aj:
	if ba != 0 {
		goto j
	}
	af = r
	y = ay
	z = ax
	A = s
	B = n
	goto f
ba:
	ax = 0
	goto bb
bc:
	ay = 0
	goto bd
be:
	e1 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)+84))
	if -1 < e2 {
		goto k
	}
	if -1 < bU {
		goto k
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(H)+84))
	if e3&1073741824 == 0 {
		goto k
	}
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(x)+87)))
	if e4&64 == 0 {
		goto k
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(H)+172))
	if a7 == 0 {
		goto bf
	}
	e5 = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	if 1 <= bV {
		goto bg
	}
	af = r
	y = e5 + 3818
	z = bR
	A = s
	B = n
	goto f
k:
	e8 = m.Env.PyErr_GivenExceptionMatches(m, H, x)
	a = m.M
	ba = e8
	goto aj
bf:
	a9 = H
bh:
	if a9 == 0 {
		goto bi
	}
	bY = *(*int32)(unsafe.Add(a, uint32(a9)+128))
	if bY == x {
		goto j
	}
	a9 = bY
	goto bh
bg:
	bW = bV
	a8 = a7 + 16
bj:
	e6 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if e6 == x {
		goto j
	}
	bX = bW + -1
	if bX != 0 {
		bW = bX
		a8 = a8 + 4
		goto bj
	}
	af = r
	y = ay
	z = ax
	A = s
	B = n
	goto f
bi:
	e7 = m.G24
	ba = base.B2i32(x == e7)
	goto aj
a7:
	b0 = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[35])))
	N = Fn5736(m, L, fa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = N
	b1 = 692
	if N == 0 {
		f = c
		g = b0 + 3818
		h = b1
		goto a
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < b2 {
		goto ak
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = b3
	if b3 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ak:
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = az
	Fn5735(m, N, az, az, az)
	a = m.M
	b4 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b4 {
		goto al
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = b5
	if b5 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	fb = m.G1
	f = c
	g = fb + 3818
	h = b1
	goto a
a6:
	b6 = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[31])))
	O = Fn5681(m, fc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = O
	if O == 0 {
		f = c
		g = b6 + 3818
		h = 694
		goto a
	}
	b7 = 694
	b8 = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[32])))
	X = Fn5736(m, O, fd)
	a = m.M
	if X == 0 {
		C = c
		i = b8 + 3818
		j = b7
		goto d
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b9 {
		goto am
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ca
	if ca != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
am:
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aA
	Fn5735(m, X, aA, aA, aA)
	a = m.M
	fe = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(X)))
	if !(cb <= 1073741823) {
		C = c
		i = fe + 3818
		j = b7
		goto d
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cc
	ff = m.G1
	cd = ff + 3818
	ce = 694
	if cc != 0 {
		C = c
		i = cd
		j = ce
		goto d
	}
	dm = X
	dn = c
	do = cd
	dp = ce
	goto ay
a1:
	ci = m.Env.PyErr_Occurred(m)
	a = m.M
	if ci == 0 {
		goto an
	}
	fj = m.G22
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	fl = m.Env.PyErr_GivenExceptionMatches(m, ci, fk)
	a = m.M
	if fl != 0 {
		goto bk
	}
	e = 0
	goto c
an:
	cj = Fn5703(m, bb)
	a = m.M
	if cj != 0 {
		d = cj
		goto af
	}
	e = 0
	goto c
bk:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto an
ag:
	cp = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cp {
		goto ao
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cq
	if cq != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ao:
	aa = 0
	Fn5735(m, Z, aa, aa, P)
	a = m.M
	cr = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cr {
		e = aa
		goto c
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cs
	if cs != 0 {
		e = aa
		goto c
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	e = aa
	goto c
a2:
	cn = 0
	co = m.Env.PyObject_Call(m, d, ck, cn)
	a = m.M
	if co == cn {
		e = d
		goto c
	}
	Z = co
	goto ag
a4:
	bc = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < cA {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = cA + 1
bl:
	ac = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if ac != 0 {
		goto bm
	}
	bd = 0
ap:
	ad = bd
	ae = bc
	cD = t
	goto a5
bm:
	cB = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cB {
		bd = ac
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = cB + 1
	bd = ac
	goto ap
bn:
	dc = *(*int32)(unsafe.Add(a, uint32(V)+92))
	aK = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = a4
	dd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dd
	if aK == dd {
		goto R
	}
	de = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < de {
		goto R
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = df
	if df != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
R:
	if p == 0 {
		goto S
	}
	dg = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dg {
		goto S
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dh
	if dh != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
S:
	if q != 0 {
		goto bo
	}
	E = S
	K = I
	goto i
aY:
	c0 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < c0 {
		u = aH
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = c0 + 1
	fE = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	u = fE
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = u
	fF = *(*int32)(unsafe.Add(a, uint32(u)+4))
	fG = m.G12
	if fF == fG {
		goto bq
	}
	c5 = -2147483647
	ag = u
	R = 0
	c6 = b + 100
br:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = R
	S = Fn5687(m, ag, c6, c5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = S
	if R == 0 {
		goto T
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < c7 {
		goto T
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = c8
	if c8 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	c9 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < c9 {
		goto aq
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = da
	if da != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	fH = m.G1
	if S != 0 {
		goto bn
	}
	db = fH + 3818
	goto aZ
bq:
	aI = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(u)+8))
	c1 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < c1 {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = c1 + 1
bs:
	c2 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < c2 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = c2 + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aJ
	c3 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < c3 {
		goto ar
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = c4
	if c4 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ar:
	c5 = 2
	ag = aJ
	R = aI
	c6 = b + 96
	goto br
bo:
	di = *(*int32)(unsafe.Add(a, uint32(q)))
	if !(di <= 1073741823) {
		E = S
		K = I
		goto i
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dj
	if dj != 0 {
		E = S
		K = I
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	E = S
	K = I
	goto i
az:
	fL = *(*int32)(unsafe.Add(a, uint32(J)+4))
	fM = *(*int32)(unsafe.Add(a, uint32(fL)+84))
	if -1 < fM {
		goto l
	}
	if -1 < dy {
		goto l
	}
	fN = *(*int32)(unsafe.Add(a, uint32(J)+84))
	if fN&1073741824 == 0 {
		goto l
	}
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(D)+87)))
	if fO&64 == 0 {
		goto l
	}
	bg = *(*int32)(unsafe.Add(a, uint32(J)+172))
	if bg == 0 {
		goto bu
	}
	dz = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	if dz < 1 {
		ao = i
		ap = j
		goto h
	}
	dA = dz
	bh = bg + 16
bv:
	fP = *(*int32)(unsafe.Add(a, uint32(bh)))
	if fP == D {
		goto o
	}
	dB = dA + -1
	if dB == 0 {
		ao = i
		ap = j
		goto h
	}
	dA = dB
	bh = bh + 4
	goto bv
l:
	fR = m.Env.PyErr_GivenExceptionMatches(m, J, D)
	a = m.M
	bj = fR
	goto X
bu:
	bi = J
bw:
	if bi == 0 {
		goto bx
	}
	dC = *(*int32)(unsafe.Add(a, uint32(bi)+128))
	if dC != D {
		bi = dC
		goto bw
	}
	goto o
bx:
	fQ = m.G24
	bj = base.B2i32(D == fQ)
	goto X
aB:
	dG = m.Env.PyErr_Occurred(m)
	a = m.M
	if dG == 0 {
		goto as
	}
	fV = m.G22
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	fX = m.Env.PyErr_GivenExceptionMatches(m, dG, fW)
	a = m.M
	if fX != 0 {
		goto by
	}
	l = 0
	goto b
as:
	dH = Fn5703(m, bk)
	a = m.M
	if dH != 0 {
		k = dH
		goto Y
	}
	l = 0
	goto b
by:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto as
Z:
	dN = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dN {
		goto at
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dO
	if dO != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
at:
	aj = 0
	Fn5735(m, ai, aj, aj, T)
	a = m.M
	dP = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dP {
		l = aj
		goto b
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dQ
	if dQ != 0 {
		l = aj
		goto b
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	l = aj
	goto b
aC:
	dL = 0
	dM = m.Env.PyObject_Call(m, k, dI, dL)
	a = m.M
	if dM == dL {
		l = k
		goto b
	}
	ai = dM
	goto Z
aE:
	bl = *(*int32)(unsafe.Add(a, uint32(v)+4))
	dY = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < dY {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = dY + 1
bz:
	al = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if al != 0 {
		goto bA
	}
	bm = 0
au:
	am = bm
	an = bl
	d1 = v
	goto aF
bA:
	dZ = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dZ {
		bm = al
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = dZ + 1
	bm = al
	goto au
}
func Fn6716(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fM, b, bh, fN, bi, bj, b4, bk, b5, bl, b6, bm, b7, bn, fO, fP int32
	var b8, fQ, b9, fR, ca, av, fS, bo, fT, bp, fU, aO, cb, bq, br, cc int32
	var bs, cd, bt, ce, fV, cf, fW, cg, aw, fX, ch, ci, fY, fZ, f0, V int32
	var cj, f1, f2, g, f3, bu, f4, ax, ck, cl, f5, f6, f7, cm, D, f8 int32
	var f9, bv, bw, cn, co, cp, cq, ay, W, cr, cs, ct, i, cu, cv, cw int32
	var cx, bx, cy, ga, by, gb, az, cz, cA, gc, gd, ge, cB, E, gf, gg int32
	var bz, bA, cC, cD, cE, cF, cG, Q, X, cH, gh, R, cI, d, cJ, cK int32
	var cL, cM, cN, cO, cP, cQ, cR, cS, gi, gj, cT, cU, aP, cV, gk, bB int32
	var aQ, cW, gl, bC, aR, cX, gm, cY, bD, cZ, c0, aA, gn, gp, gq, gr int32
	var bE, c1, c2, c3, gs, gt, gu, aS, c4, aT, c5, aU, c6, bF, c7, c8 int32
	var c9, da, db, bG, aB, aC, aD, aE, dc, dd, j, de, df, gv, gw, aF int32
	var Y, bH, gx, dg, S, gy, Z, gz, aG, gA, gB, dh, di, dj, dk, dl int32
	var dm, dn, e, f, c, h, gC, do, gD, dp, gE, gF, dq, dr, gG, ds int32
	var gH, dt, gI, gJ, du, bI, gK, dv, gL, dw, gM, gN, y, dx, dy, gO int32
	var gP, bJ, aV, dz, bK, dA, dB, dC, dD, dE, gQ, dF, gR, dG, gS, gT int32
	var z, dH, dI, gU, gV, bL, aW, dJ, bM, dK, dL, dM, dN, dO, dP, gW int32
	var gX, dQ, dR, dS, aX, gY, dT, dU, l, bN, aY, dV, n, w, A, gZ int32
	var g0, dW, g1, bO, dX, bP, dY, dZ, bQ, bR, d0, d1, g2, g3, g4, d2 int32
	var d3, d4, d5, d6, d7, C, aa, d8, d9, g5, ea, g6, eb, g7, g8, B int32
	var aZ, ec, g9, ha, hb, k, ed, bS, ee, ef, eg, eh, ei, hc, hd, ej int32
	var he, ek, hf, hg, T, el, em, hh, bT, hi, aH, en, eo, hj, hk, hl int32
	var ep, ab, eq, er, es, et, hm, eu, hn, ev, ho, hp, U, ew, hq, ex int32
	var ey, ez, bU, bV, bW, a0, a1, a2, a3, eA, eB, hr, hs, ht, hu, hv int32
	var bX, bY, aI, eC, eD, eE, eF, eG, eH, eI, eJ, eK, ac, ad, ae, af int32
	var ag, ah, ai, aj, ak, al, eL, eM, bZ, b0, b1, b2, aJ, eN, eO, a4 int32
	var eP, eQ, eR, eS, aK, a5, a6, a7, eT, eU, eV, eW, x, eX, eY, eZ int32
	var e0, e1, e2, e3, e4, e5, e6, e7, aL, F, G, H, I, J, K, L int32
	var N, O, P, e8, e9, fa, fb, fc, fd, aM, fe, am, o, p, q, r int32
	var s, t, u, v, ff, an, ao, ap, aq, ar, as, at, au, fg, fh, fi int32
	var fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, a8, fu, fv, a9, fw int32
	var fx, ba, fy, fz, bb, fA, fB, b3, bc, hw, hx, hy, bd, fC, fD, be int32
	var fE, fF, bf, fG, fH, bg, fI, fJ, fK, aN int32
	var fL, hz, hA int64
	_, _, _, _, _, _ = fX, f0, gr, gu, hv, hy
	fM = m.G0
	b = fM - 160
	m.G0 = b
	fL = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fL
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fL
	bh = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = fN
	hz = *(*int64)(unsafe.Add(a, uint32(bh)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(bh)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = hA
	if l3 == 0 {
		goto K
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bi < 0 {
		goto k
	}
	if bi == 0 {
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
		goto O
	case 4:
		goto ax
	default:
	}
ay:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	aw = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aw + 26218
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aw + 27635
	fX = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto az
	}
	ch = aw + 6745
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ch
	if l2 < 3 {
		goto aB
	}
	ci = 4
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ci
	fY = m.G15
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	f0 = m.Env.PyErr_Format(m, fZ, aw+124861, b)
	a = m.M
d:
	be = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if be == 0 {
		goto l
	}
	fE = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < fE {
		goto l
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = fF
	if fF != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
l:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bf == 0 {
		goto m
	}
	fG = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < fG {
		goto m
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = fH
	if fH != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
m:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bg == 0 {
		goto n
	}
	fI = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < fI {
		goto n
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = fJ
	if fJ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
n:
	fK = m.G1
	Fn6546(m, fK+26179, 528, fK+2985)
	a = m.M
	aN = 0
e:
	m.G0 = b + 160
	return aN
k:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bd == 0 {
		goto d
	}
	fC = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fC {
		goto d
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = fD
	if fD != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	goto d
o:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = b3
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 3
	bc = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bc + 26218
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bc + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bc + 27635
	hw = m.G15
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	hy = m.Env.PyErr_Format(m, hx, bc+124861, b+80)
	a = m.M
	goto k
b:
	cj = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	f2 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	g = *(*int32)(unsafe.Add(a, uint32(b)+112))
	f3 = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[39])))
	bu = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[40])))
	f4 = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	ax = m.Env.X_PyDict_GetItem_KnownHash(m, f3, bu, f4)
	a = m.M
	if ax == 0 {
		goto aD
	}
	ck = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ck {
		D = ax
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = ck + 1
	D = ax
P:
	f8 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	f9 = m.G12
	if f8 == f9 {
		goto aE
	}
	ay = D
	W = 0
	cr = b + 132
	cs = -2147483647
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = W
	ct = 0
	i = Fn6537(m, ay, cr, cs, ct)
	a = m.M
	if W == ct {
		goto p
	}
	cu = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cu {
		goto p
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cv
	if cv != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
p:
	cw = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < cw {
		goto Q
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = cx
	if cx != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
Q:
	bx = 0
	if i == bx {
		fe = bx
		goto R
	}
	cy = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[39])))
	by = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[41])))
	gb = *(*int32)(unsafe.Add(a, uint32(by)+12))
	az = m.Env.X_PyDict_GetItem_KnownHash(m, ga, by, gb)
	a = m.M
	if az == 0 {
		goto aG
	}
	cz = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cz {
		E = az
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = cz + 1
	E = az
S:
	gf = *(*int32)(unsafe.Add(a, uint32(E)+4))
	gg = m.G12
	if gf == gg {
		goto aH
	}
	cG = b + 128 | 4
	Q = 0
	X = E
	cH = -2147483645
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = f1
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = f2
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = Q
	gh = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[42])))
	if R != 0 {
		goto aJ
	}
	cQ = Q
	cR = X
aK:
	b0 = cQ
	b1 = cR
	b2 = 0
aL:
	aJ = 0
	if b1 == aJ {
		aK = b0
		a5 = aJ
		a6 = b2
		a7 = aJ
		goto aM
	}
	eN = b0
	eO = aJ
	a4 = b1
	eP = b2
	eQ = aJ
aN:
	eR = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < eR {
		goto T
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = eS
	if eS != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
T:
	aK = eN
	a5 = eO
	a6 = eP
	a7 = eQ
aM:
	eT = 0
	if aK == eT {
		goto U
	}
	eU = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eU {
		goto U
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = eV
	eW = 543
	x = 0
	if eV != 0 {
		F = x
		G = x
		H = a5
		I = x
		J = eW
		K = a6
		L = x
		N = x
		O = x
		P = a7
		goto f
	}
	eX = aK
	eY = x
	eZ = x
	e0 = a5
	e1 = x
	e2 = eW
	e3 = a6
	e4 = x
	e5 = x
	e6 = x
	e7 = a7
aO:
	m.Env.X_Py_Dealloc(m, eX)
	a = m.M
	F = eY
	G = eZ
	H = e0
	I = e1
	J = e2
	K = e3
	L = e4
	N = e5
	O = e6
	P = e7
f:
	if K == 0 {
		goto q
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < e8 {
		goto q
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = e9
	if e9 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
q:
	if P == 0 {
		goto r
	}
	fa = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fa {
		goto r
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fb
	if fb != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
r:
	if H == 0 {
		o = F
		p = G
		q = I
		r = i
		s = J
		t = L
		u = N
		v = O
		goto a
	}
	fc = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fc {
		o = F
		p = G
		q = I
		r = i
		s = J
		t = L
		u = N
		v = O
		goto a
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fd
	if fd != 0 {
		o = F
		p = G
		q = I
		r = i
		s = J
		t = L
		u = N
		v = O
		goto a
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	o = F
	p = G
	q = I
	r = i
	s = J
	t = L
	u = N
	v = O
a:
	ff = m.G1
	Fn6546(m, ff+26179, s, ff+2985)
	a = m.M
	an = 0
	ao = o
	ap = p
	aq = q
	ar = r
	as = t
	at = u
	au = v
V:
	if ar == 0 {
		goto s
	}
	fg = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < fg {
		goto s
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = fh
	if fh != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
s:
	if aq == 0 {
		goto t
	}
	fi = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < fi {
		goto t
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = fj
	if fj != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
t:
	if as == 0 {
		goto u
	}
	fk = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < fk {
		goto u
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = fl
	if fl != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
u:
	if at == 0 {
		goto v
	}
	fm = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < fm {
		goto v
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = fn
	if fn != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
v:
	if au == 0 {
		goto w
	}
	fo = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < fo {
		goto w
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = fp
	if fp != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
w:
	if ap == 0 {
		goto x
	}
	fq = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fq {
		goto x
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fr
	if fr != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
x:
	if ao == 0 {
		goto y
	}
	fs = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fs {
		goto y
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = ft
	if ft != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
y:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if a8 == 0 {
		goto z
	}
	fu = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < fu {
		goto z
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = fv
	if fv != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
z:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if a9 == 0 {
		goto A
	}
	fw = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < fw {
		goto A
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = fx
	if fx != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
A:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ba == 0 {
		goto B
	}
	fy = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < fy {
		goto B
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = fz
	if fz != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
B:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bb == 0 {
		aN = an
		goto e
	}
	fA = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < fA {
		aN = an
		goto e
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = fB
	if fB != 0 {
		aN = an
		goto e
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
	aN = an
	goto e
K:
	switch l2 + -3 {
	case 0:
		bq = 0
		goto W
	case 1:
		goto aP
	default:
		goto ay
	}
L:
	bn = 0
	fO = m.G1
	fP = Fn6648(m, l3, l1+l2<<2, b+128, bn, b+112, l2, bi, fO+26218, bn)
	a = m.M
	if fP < bn {
		goto k
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if b8 != 0 {
		av = b8
		goto aQ
	}
	fQ = m.G5
	b9 = *(*int32)(unsafe.Add(a, uint32(fQ)))
	if 1073741823 < b9 {
		goto aR
	}
	fR = m.G5
	*(*int32)(unsafe.Add(a, uint32(fR))) = b9 + 1
aR:
	ca = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ca
	av = ca
aQ:
	if 2 < uint32(l2) {
		V = av
		goto b
	}
	fS = *(*int32)(unsafe.Add(a, uint32(b+112+l2<<2)))
	if fS != 0 {
		goto aS
	}
	b3 = l2
	goto o
M:
	bm = *(*int32)(unsafe.Add(a, uint32(l1)))
	b7 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < b7 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = b7 + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bm
	goto L
N:
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < b6 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = b6 + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bl
	goto M
O:
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < b5 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = b5 + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bk
	goto N
ax:
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b4 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < b4 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = b4 + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bj
	goto O
aS:
	bo = l2 + 1
	if bo == 3 {
		V = av
		goto b
	}
	fT = *(*int32)(unsafe.Add(a, uint32(b+112+bo<<2)))
	if fT == 0 {
		b3 = bo
		goto o
	}
	bp = l2 + 2
	if bp == 3 {
		V = av
		goto b
	}
	fU = *(*int32)(unsafe.Add(a, uint32(b+112+bp<<2)))
	if fU == 0 {
		b3 = bp
		goto o
	}
	V = av
	goto b
W:
	br = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < cc {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = cc + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < cd {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = cd + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(l1)))
	ce = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < ce {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = ce + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bt
	if bq != 0 {
		V = bq
		goto b
	}
	fV = m.G5
	cf = *(*int32)(unsafe.Add(a, uint32(fV)))
	if 1073741823 < cf {
		goto a0
	}
	fW = m.G5
	*(*int32)(unsafe.Add(a, uint32(fW))) = cf + 1
a0:
	cg = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cg
	V = cg
	goto b
aP:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cb = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < cb {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = cb + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aO
	bq = aO
	goto W
az:
	ch = aw + 7219
	goto aA
aB:
	ci = 3
	goto aC
R:
	am = 0
	o = fe
	p = am
	q = am
	r = am
	s = 542
	t = am
	u = am
	v = am
	goto a
X:
	fe = 0
	goto R
aD:
	cl = m.Env.PyErr_Occurred(m)
	a = m.M
	if cl == 0 {
		goto a2
	}
	f5 = m.G22
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	f7 = m.Env.PyErr_GivenExceptionMatches(m, cl, f6)
	a = m.M
	if f7 == 0 {
		goto X
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a2:
	cm = Fn6549(m, bu)
	a = m.M
	if cm == 0 {
		goto X
	}
	D = cm
	goto P
aE:
	bv = *(*int32)(unsafe.Add(a, uint32(D)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(D)+12))
	cn = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < cn {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = cn + 1
a3:
	co = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < co {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = co + 1
a4:
	cp = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cp {
		goto Y
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cq
	if cq != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
Y:
	ay = bv
	W = bw
	cr = b + 128
	cs = 2
	goto aF
Z:
	aM = 0
	o = bx
	p = aM
	q = aM
	r = i
	s = 543
	t = aM
	u = aM
	v = aM
	goto a
aG:
	cA = m.Env.PyErr_Occurred(m)
	a = m.M
	if cA == 0 {
		goto a5
	}
	gc = m.G22
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	ge = m.Env.PyErr_GivenExceptionMatches(m, cA, gd)
	a = m.M
	if ge == 0 {
		goto Z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a5:
	cB = Fn6549(m, by)
	a = m.M
	if cB == 0 {
		goto Z
	}
	E = cB
	goto S
aH:
	bz = *(*int32)(unsafe.Add(a, uint32(E)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(E)+12))
	cC = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < cC {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = cC + 1
a6:
	cD = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < cD {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = cD + 1
a7:
	cE = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cE {
		goto aa
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cF
	if cF != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aa:
	cG = b + 128
	Q = bA
	X = bz
	cH = 4
	goto aI
U:
	aL = 0
	F = aL
	G = aL
	H = a5
	I = eT
	J = 543
	K = a6
	L = aL
	N = aL
	O = aL
	P = a7
	goto f
a8:
	cS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gi = m.G13
	if cS == gi {
		goto a9
	}
	gj = m.G14
	if cS != gj {
		goto ba
	}
	cT = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cT != 4 {
		aA = cT
		goto ab
	}
	cU = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(cU)))
	cV = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < cV {
		bB = cU
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = cV + 1
	gk = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bB = gk
bb:
	aQ = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < cW {
		bC = bB
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = cW + 1
	gl = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bC = gl
bc:
	aR = *(*int32)(unsafe.Add(a, uint32(bC)+8))
	cX = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < cX {
		cY = bC
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = cX + 1
	gm = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cY = gm
bd:
	bD = *(*int32)(unsafe.Add(a, uint32(cY)+12))
	cZ = *(*int32)(unsafe.Add(a, uint32(bD)))
	if cZ <= 1073741823 {
		c8 = cZ
		c9 = aP
		da = aQ
		db = aR
		bG = bD
		goto ac
	}
	aB = aP
	aC = aQ
	aD = aR
	aE = bD
ad:
	dc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dc {
		e = aB
		f = aC
		c = aD
		h = aE
		goto g
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dd
	if dd == 0 {
		dj = d
		dk = aB
		dl = aC
		dm = aD
		dn = aE
		goto ae
	}
	e = aB
	f = aC
	c = aD
	h = aE
g:
	gC = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[43])))
	gD = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(gD)+76))
	if dp == 0 {
		goto be
	}
	gE = m.T0[dp].(func(*base.Module, int32, int32, int32) int32)(m, g, do, e)
	a = m.M
	dq = gE
bf:
	dr = 0
	if dr <= dq {
		goto bg
	}
	o = dr
	p = 0
	q = e
	r = i
	s = 547
	t = f
	u = c
	v = h
	goto a
aJ:
	cI = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cI {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = cI + 1
bh:
	d = m.Env.PyObject_Vectorcall(m, X, cG, cH, R)
	a = m.M
	if Q == 0 {
		goto C
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cJ {
		goto C
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cK
	if cK != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
C:
	cL = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cL {
		goto af
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cM
	if cM != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
af:
	cN = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cN {
		goto ag
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cO
	if cO != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ag:
	if d != 0 {
		goto a8
	}
	cP = 0
	cQ = cP
	cR = cP
	goto aK
h:
	eL = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < eL {
		F = ad
		G = ae
		H = 0
		I = af
		J = ag
		K = ah
		L = ai
		N = aj
		O = ak
		P = al
		goto f
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = eM
	bZ = 0
	if eM == bZ {
		eX = ac
		eY = ad
		eZ = ae
		e0 = bZ
		e1 = af
		e2 = ag
		e3 = ah
		e4 = ai
		e5 = aj
		e6 = ak
		e7 = al
		goto aO
	}
	F = ad
	G = ae
	H = bZ
	I = af
	J = ag
	K = ah
	L = ai
	N = aj
	O = ak
	P = al
	goto f
ah:
	eK = 0
	ac = eC
	ad = eK
	ae = eK
	af = eD
	ag = eE
	ah = eF
	ai = eG
	aj = eH
	ak = eI
	al = eJ
	goto h
D:
	aI = 0
	eC = d
	eD = aI
	eE = bX
	eF = bY
	eG = aI
	eH = aI
	eI = aI
	eJ = aI
	goto ah
i:
	eA = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eA {
		goto ai
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eB
	if eB != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ai:
	hr = Fn6668(m)
	a = m.M
	if hr != 0 {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a1
	hs = m.G1
	ht = m.G9
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	hv = m.Env.PyErr_Format(m, hu, hs+53039, b+64)
	a = m.M
bi:
	b0 = a0
	b1 = Y
	b2 = a3
	goto aL
ae:
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
	e = dk
	f = dl
	c = dm
	h = dn
	goto g
bj:
	de = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < de {
		goto aj
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = df
	if df != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aj:
	gv = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(gw)+112))
	Y = m.T0[aF].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if Y != 0 {
		goto bk
	}
	bH = 0
	a0 = bH
	a1 = gv + 27635
	a2 = bH
	a3 = bH
	goto i
ak:
	bX = 543
	bY = 0
	goto D
ba:
	j = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if j != 0 {
		goto bj
	}
	goto ak
ac:
	*(*int32)(unsafe.Add(a, uint32(bG))) = c8 + 1
	aB = c9
	aC = da
	aD = db
	aE = bG
	goto ad
bl:
	aS = *(*int32)(unsafe.Add(a, uint32(d)+16))
	c4 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < c4 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = c4 + 1
bm:
	aT = *(*int32)(unsafe.Add(a, uint32(d)+20))
	c5 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < c5 {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = c5 + 1
bn:
	aU = *(*int32)(unsafe.Add(a, uint32(d)+24))
	c6 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < c6 {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = c6 + 1
bo:
	bF = *(*int32)(unsafe.Add(a, uint32(d)+28))
	c7 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741824 <= c7 {
		aB = aS
		aC = aT
		aD = aU
		aE = bF
		goto ad
	}
	c8 = c7
	c9 = aS
	da = aT
	db = aU
	bG = bF
	goto ac
ab:
	if aA < 5 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 4
	gn = m.G1
	gp = m.G9
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	gr = m.Env.PyErr_Format(m, gq, gn+124945, b+32)
	a = m.M
	goto ak
a9:
	c0 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if c0 == 4 {
		goto bl
	}
	aA = c0
	goto ab
bp:
	bE = 0
	c1 = 543
	if aA < bE {
		bX = c1
		bY = bE
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aA
	c2 = m.G1
	if aA == 1 {
		goto bq
	}
	c3 = 27635
br:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c2 + c3
	gs = m.G9
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	gu = m.Env.PyErr_Format(m, gt, c2+53039, b+48)
	a = m.M
	bX = c1
	bY = bE
	goto D
bq:
	c3 = 125320
	goto br
bk:
	gx = m.G1
	dg = 0
	S = m.T0[aF].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if S == 0 {
		a0 = dg
		a1 = gx + 125320
		a2 = 1
		a3 = 0
		goto i
	}
	gy = m.G1
	Z = m.T0[aF].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if Z == 0 {
		a0 = dg
		a1 = gy + 27635
		a2 = 2
		a3 = S
		goto i
	}
	gz = m.G1
	aG = m.T0[aF].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if aG == 0 {
		a0 = Z
		a1 = gz + 27635
		a2 = 3
		a3 = S
		goto i
	}
	gA = m.T0[aF].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	gB = Fn6658(m, gA, 4)
	a = m.M
	if !(0 <= gB) {
		eN = Z
		eO = j
		a4 = Y
		eP = S
		eQ = aG
		goto aN
	}
	dh = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dh {
		e = Y
		f = S
		c = Z
		h = aG
		goto g
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = di
	if di != 0 {
		e = Y
		f = S
		c = Z
		h = aG
		goto g
	}
	dj = j
	dk = Y
	dl = S
	dm = Z
	dn = aG
	goto ae
be:
	gF = m.Env.PyObject_SetAttr(m, g, do, e)
	a = m.M
	dq = gF
	goto bf
bg:
	gG = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[44])))
	gH = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(gH)+76))
	if dt == 0 {
		goto bs
	}
	gI = m.T0[dt].(func(*base.Module, int32, int32, int32) int32)(m, g, ds, f)
	a = m.M
	du = gI
bt:
	bI = 0
	if bI <= du {
		goto bu
	}
	o = bI
	p = 0
	q = e
	r = i
	s = 548
	t = f
	u = c
	v = h
	goto a
bs:
	gJ = m.Env.PyObject_SetAttr(m, g, ds, f)
	a = m.M
	du = gJ
	goto bt
bu:
	gK = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[45])))
	gL = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dw = *(*int32)(unsafe.Add(a, uint32(gL)+72))
	if dw == 0 {
		goto bv
	}
	gM = m.T0[dw].(func(*base.Module, int32, int32) int32)(m, g, dv)
	a = m.M
	y = gM
bw:
	dx = 549
	if y != 0 {
		goto bx
	}
	o = bI
	p = 0
	q = e
	r = i
	s = dx
	t = f
	u = c
	v = h
	goto a
bv:
	gN = m.Env.PyObject_GetAttr(m, g, dv)
	a = m.M
	y = gN
	goto bw
bx:
	dy = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dy {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = dy + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c
	gO = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = y
	bJ = 0
	aV = m.Env.PyObject_VectorcallMethod(m, gP, b+128, int32(-2147483646), bJ)
	a = m.M
	dz = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dz {
		goto E
	}
	bK = dz + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bK
	if bK != 0 {
		dB = bK
		goto bz
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	dA = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dA {
		goto E
	}
	dB = dA
bz:
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dC
	if dC != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
E:
	if aV == 0 {
		o = bJ
		p = 0
		q = e
		r = i
		s = dx
		t = f
		u = c
		v = h
		goto a
	}
	dD = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < dD {
		goto al
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = dE
	if dE != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
al:
	gQ = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[47])))
	gR = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dG = *(*int32)(unsafe.Add(a, uint32(gR)+72))
	if dG == 0 {
		goto bA
	}
	gS = m.T0[dG].(func(*base.Module, int32, int32) int32)(m, g, dF)
	a = m.M
	z = gS
bB:
	dH = 550
	if z != 0 {
		goto bC
	}
	o = bJ
	p = 0
	q = e
	r = i
	s = dH
	t = f
	u = c
	v = h
	goto a
bA:
	gT = m.Env.PyObject_GetAttr(m, g, dF)
	a = m.M
	z = gT
	goto bB
bC:
	dI = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dI {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = dI + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = h
	gU = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = z
	bL = 0
	aW = m.Env.PyObject_VectorcallMethod(m, gV, b+128, int32(-2147483646), bL)
	a = m.M
	dJ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dJ {
		goto F
	}
	bM = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bM
	if bM != 0 {
		dL = bM
		goto bE
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	dK = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dK {
		goto F
	}
	dL = dK
bE:
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dM
	if dM != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
F:
	if aW == 0 {
		o = bL
		p = 0
		q = e
		r = i
		s = dH
		t = f
		u = c
		v = h
		goto a
	}
	dN = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < dN {
		goto am
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = dO
	if dO != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
am:
	dP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gW = m.G14
	if dP == gW {
		goto bF
	}
	gX = m.G13
	if dP != gX {
		goto bG
	}
bF:
	dQ = 0
	dR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dR {
		l = c
		bN = dQ
		aY = dQ
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dR + 1
	dS = 0
	l = c
	bN = dS
	aY = dS
an:
	dV = 0
	n = dV
	w = dV
	A = bN
c:
	if aY != 0 {
		goto bH
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	g0 = m.G14
	dW = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if gZ != g0 {
		goto bI
	}
	if dW <= A {
		goto j
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(g1+A<<2)))
	dX = *(*int32)(unsafe.Add(a, uint32(bO)))
	if dX < 1073741824 {
		dZ = dX
		bQ = bO
		goto ao
	}
	bR = bO
ap:
	C = bR
	aa = A + 1
bJ:
	if w == 0 {
		goto G
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < d8 {
		goto G
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = d9
	if d9 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
G:
	g5 = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[47])))
	g6 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(g6)+72))
	if eb == 0 {
		goto bK
	}
	g7 = m.T0[eb].(func(*base.Module, int32, int32) int32)(m, g, ea)
	a = m.M
	B = g7
bL:
	aZ = 0
	if B == aZ {
		goto aq
	}
	ec = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ec {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ec + 1
bM:
	g9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = g9
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = C
	ha = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = B
	k = m.Env.PyObject_VectorcallMethod(m, hb, b+128, int32(-2147483645), int32(0))
	a = m.M
	ed = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ed {
		goto H
	}
	bS = ed + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bS
	if bS != 0 {
		ef = bS
		goto bN
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	ee = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ee {
		goto H
	}
	ef = ee
bN:
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eg
	if eg != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
H:
	if k == 0 {
		goto aq
	}
	if n == 0 {
		goto I
	}
	eh = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eh {
		goto I
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ei
	if ei != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
I:
	hc = m.G5
	if k == hc {
		n = k
		w = C
		A = aa
		goto c
	}
	hd = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[49])))
	he = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ek = *(*int32)(unsafe.Add(a, uint32(he)+72))
	if ek == 0 {
		goto bO
	}
	hf = m.T0[ek].(func(*base.Module, int32, int32) int32)(m, k, ej)
	a = m.M
	T = hf
bP:
	el = 557
	if T == 0 {
		ez = el
		goto ar
	}
	em = m.G1
	hh = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[39])))
	bT = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[50])))
	hi = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	aH = m.Env.X_PyDict_GetItem_KnownHash(m, hh, bT, hi)
	a = m.M
	if aH == 0 {
		goto bQ
	}
	en = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < en {
		ab = aH
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = en + 1
	ab = aH
as:
	eq = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eq {
		goto at
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = er
	if er != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
at:
	es = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < es {
		goto au
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = et
	if et != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
au:
	if T == ab {
		n = k
		w = C
		A = aa
		goto c
	}
	hm = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[49])))
	hn = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(hn)+72))
	if ev == 0 {
		goto bR
	}
	ho = m.T0[ev].(func(*base.Module, int32, int32) int32)(m, k, eu)
	a = m.M
	U = ho
bS:
	ew = 558
	if U == 0 {
		ez = ew
		goto ar
	}
	hq = m.Env.PyObject_SetAttr(m, g, C, U)
	a = m.M
	if hq == -1 {
		bU = ew
		bV = U
		bW = aZ
		goto J
	}
	ex = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ex {
		n = k
		w = C
		A = aa
		goto c
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ey
	if ey != 0 {
		n = k
		w = C
		A = aa
		goto c
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	n = k
	w = C
	A = aa
	goto c
bG:
	aX = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if aX == 0 {
		o = bL
		p = 0
		q = e
		r = i
		s = 552
		t = f
		u = c
		v = h
		goto a
	}
	gY = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	dT = *(*int32)(unsafe.Add(a, uint32(gY)+112))
	if dT != 0 {
		l = aX
		bN = -1
		aY = dT
		goto an
	}
	dU = 0
	eC = aX
	eD = e
	eE = 552
	eF = dU
	eG = f
	eH = c
	eI = h
	eJ = dU
	goto ah
aq:
	ac = l
	ad = n
	ae = C
	af = e
	ag = 556
	ah = 0
	ai = f
	aj = c
	ak = h
	al = aZ
	goto h
J:
	ac = l
	ad = k
	ae = C
	af = e
	ag = bU
	ah = bV
	ai = f
	aj = c
	ak = h
	al = bW
	goto h
ar:
	bU = ez
	bV = 0
	bW = aZ
	goto J
bT:
	bU = el
	bV = 0
	bW = T
	goto J
j:
	d3 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < d3 {
		goto av
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = d4
	if d4 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
av:
	d5 = m.G5
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < d6 {
		an = d5
		ao = n
		ap = w
		aq = e
		ar = i
		as = f
		at = c
		au = h
		goto V
	}
	d7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d7))) = d6 + 1
	an = d7
	ao = n
	ap = w
	aq = e
	ar = i
	as = f
	at = c
	au = h
	goto V
bH:
	d0 = m.T0[aY].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if d0 != 0 {
		C = d0
		aa = A
		goto bJ
	}
	d1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d1 == 0 {
		goto j
	}
	g2 = m.G25
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	g4 = Fn6568(m, d1, g3)
	a = m.M
	if g4 != 0 {
		goto bU
	}
	d2 = 0
	ac = l
	ad = n
	ae = w
	af = e
	ag = 552
	ah = d2
	ai = f
	aj = c
	ak = h
	al = d2
	goto h
ao:
	*(*int32)(unsafe.Add(a, uint32(bQ))) = dZ + 1
	bR = bQ
	goto ap
bI:
	if dW <= A {
		goto j
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l+16+A<<2)))
	dY = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < dY {
		bR = bP
		goto ap
	}
	dZ = dY
	bQ = bP
	goto ao
bU:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto j
bK:
	g8 = m.Env.PyObject_GetAttr(m, g, ea)
	a = m.M
	B = g8
	goto bL
bO:
	hg = m.Env.PyObject_GetAttr(m, k, ej)
	a = m.M
	T = hg
	goto bP
aw:
	goto bT
bQ:
	eo = m.Env.PyErr_Occurred(m)
	a = m.M
	if eo == 0 {
		goto bV
	}
	hj = m.G22
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	hl = m.Env.PyErr_GivenExceptionMatches(m, eo, hk)
	a = m.M
	if hl == 0 {
		goto aw
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bV:
	ep = Fn6549(m, bT)
	a = m.M
	if ep == 0 {
		goto aw
	}
	ab = ep
	goto as
bR:
	hp = m.Env.PyObject_GetAttr(m, k, eu)
	a = m.M
	U = hp
	goto bS
}
func Fn8075(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c1, f0, b, f1, cd, ce, c2, f2, f3, D, bl, f4, f5, f6, bm, c3 int32
	var f, f7, c4, f8, c5, f9, bn, ga, gb, gc, c6, c7, gd, w, c8, ge int32
	var c9, gf, da, gg, gh, aa, x, db, dc, dd, de, gi, bo, gj, gk, E int32
	var df, gl, gm, g, dg, dh, di, dj, dk, dl, gn, gp, dm, dn, bp, do int32
	var gq, cf, bq, dp, gr, dq, cg, dr, ds, aD, gs, gt, gu, gv, ch, dt int32
	var du, dv, gw, gx, gy, br, dw, bs, dx, ci, dy, dz, dA, cj, dB, aE int32
	var aF, aG, dC, dD, l, dE, dF, gz, gA, bt, ab, dG, gB, ac, gC, aH int32
	var dH, gD, gE, aI, dI, dJ, dK, dL, dM, dN, s, t, e, dO, gF, gG int32
	var dP, ck, dQ, dR, dS, gH, gI, gJ, gK, gL, gM, gN, gO, aJ, gP, gQ int32
	var F, dT, gR, gS, d, dU, dV, dW, dX, dY, gT, gU, dZ, d0, bu, d1 int32
	var gV, cl, bv, d2, gW, cm, bw, d3, gX, d4, cn, d5, d6, aK, gY, gZ int32
	var g0, g1, co, d7, d8, d9, g2, g3, g4, bx, ea, by, eb, bz, ec, cp int32
	var ed, ee, ef, eg, cq, eh, aL, aM, aN, aO, ei, ej, i, ek, el, g5 int32
	var g6, aP, ad, cr, g7, em, G, g8, ae, g9, aQ, en, ha, hb, bA, eo int32
	var ep, eq, er, es, et, eu, j, k, h, c, ev, hc, hd, ew, cs, ex int32
	var ey, ez, he, hf, hg, hh, hi, hj, hk, hl, aR, H, hm, hn, n, eA int32
	var eB, ho, hp, q, eC, eD, hq, hr, r, y, eE, hs, ct, eF, ht, hu int32
	var eG, hv, cu, hw, eH, cv, hx, hy, cw, eI, hz, hA, hB, hC, eJ, eK int32
	var o, eL, eM, cx, hD, eN, eO, hE, hF, hG, hH, hI, hJ, hK, hL, hM int32
	var hN, hO, bB, hP, bC, cy, eP, u, cz, cA, hQ, hR, eQ, eR, eS, hS int32
	var hT, hU, hV, bD, bE, bF, bG, eT, eU, eV, eW, eX, eY, eZ, e0, e1 int32
	var e2, e3, bH, bI, bJ, bK, bL, bM, e4, e5, hW, hX, hY, hZ, h0, cB int32
	var cC, bN, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj int32
	var I, h1, h2, v, fk, fl, h3, h4, z, cD, h5, h6, B, fm, fn, fo int32
	var bO, cE, h7, fp, h8, fq, fr, bP, h9, ia, ib, cF, cG, cH, fs, ft int32
	var bQ, fu, fv, fw, fx, fy, fz, cI, cJ, cK, fA, fB, ic, id, ie, ig int32
	var ih, cL, cM, J, cN, cO, cP, bR, bS, bT, bU, bV, p, A, K, L int32
	var N, O, P, Q, R, S, T, U, fC, fD, cQ, cR, cS, cT, cU, cV int32
	var cW, cX, cY, cZ, af, ag, ah, ai, aj, ak, al, am, an, ao, fE, fF int32
	var aS, aT, aU, aV, aW, aX, aY, aZ, a0, ap, aq, ar, as, at, au, av int32
	var aw, ax, fG, fH, a1, a2, a3, a4, a5, a6, a7, a8, bW, bX, bY, bZ int32
	var b0, b1, b2, b3, fI, fJ, a9, ba, bb, bc, bd, be, bf, b4, b5, b6 int32
	var b7, b8, b9, ca, fK, fL, bg, cb, bh, bi, bj, V, fM, fN, fO, c0 int32
	var ay, az, aA, aB, aC, fP, fQ, W, X, Y, Z, fR, fS, fT, fU, fV int32
	var fW, C, cc, fX, fY, fZ, bk int32
	var ii int64
	var ij, ik float64
	_, _, _, _, _, _, _, _ = f6, gc, gv, gy, g1, g4, h0, ih
	c1 = 0
	f0 = m.G0
	b = f0 - 208
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = c1
	f1 = m.G1
	ii = *(*int64)(unsafe.Add(a, uint32(f1)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ii
	if l3 == c1 {
		goto B
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cd < 0 {
		goto a
	}
	if cd == 0 {
		goto B
	}
	switch l2 {
	case 0:
		goto C
	case 1:
		goto aq
	default:
	}
ar:
	*(*int32)(unsafe.Add(a, uint32(b+112))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 1
	bn = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bn + 51158
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bn + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bn + 125320
	ga = m.G15
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	gc = m.Env.PyErr_Format(m, gb, bn+124861, b+96)
	a = m.M
a:
	fZ = m.G1
	Fn7921(m, fZ+51106, 193, fZ+2740)
	a = m.M
	bk = 0
c:
	m.G0 = b + 208
	return bk
D:
	if w != 0 {
		goto as
	}
	c8 = m.G1
	Fn7921(m, c8+51106, 195, c8+2740)
	a = m.M
	C = 0
d:
	cc = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if cc == 0 {
		bk = C
		goto c
	}
	fX = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < fX {
		bk = C
		goto c
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = fY
	if fY != 0 {
		bk = C
		goto c
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
	bk = C
	goto c
at:
	gd = m.Env.PyObject_GetAttr(m, f, c4)
	a = m.M
	w = gd
	goto D
au:
	if D == 0 {
		goto a
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < c6 {
		goto a
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = c7
	if c7 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto a
j:
	f7 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[52])))
	f8 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(f8)+72))
	if c5 == 0 {
		goto at
	}
	f9 = m.T0[c5].(func(*base.Module, int32, int32) int32)(m, f, c4)
	a = m.M
	w = f9
	goto D
B:
	if l2 != 1 {
		goto ar
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < c3 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = c3 + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bm
	f = bm
	goto j
C:
	f2 = m.G1
	f3 = Fn8050(m, l3, l1+l2<<2, b+160, b+156, l2, cd, f2+51158)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if f3 < 0 {
		goto au
	}
	if l2 != 0 {
		f = D
		goto j
	}
	if D != 0 {
		f = D
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+144))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 1
	bl = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bl + 51158
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bl + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bl + 125320
	f4 = m.G15
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	f6 = m.Env.PyErr_Format(m, f5, bl+124861, b+128)
	a = m.M
	goto a
aq:
	ce = *(*int32)(unsafe.Add(a, uint32(l1)))
	c2 = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < c2 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = c2 + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ce
	goto C
as:
	ge = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[53])))
	gf = *(*int32)(unsafe.Add(a, uint32(w)+4))
	da = *(*int32)(unsafe.Add(a, uint32(gf)+72))
	if da == 0 {
		goto ax
	}
	gg = m.T0[da].(func(*base.Module, int32, int32) int32)(m, w, c9)
	a = m.M
	aa = gg
ay:
	if aa != 0 {
		goto az
	}
	x = 0
	A = w
	K = x
	L = x
	N = x
	O = 195
	P = x
	Q = x
	R = x
	S = x
	T = x
	U = x
b:
	fC = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fC {
		goto E
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fD
	if fD != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
E:
	cQ = K
	cR = L
	cS = N
	cT = R
	cU = U
	cV = O
	cW = P
	cX = S
	cY = Q
	cZ = T
aA:
	if cQ == 0 {
		aS = cR
		aT = cS
		aU = cT
		aV = cU
		aW = cV
		aX = cW
		aY = cX
		aZ = cY
		a0 = cZ
		goto k
	}
	af = cQ
	ag = cR
	ah = cS
	ai = cT
	aj = cU
	ak = cV
	al = cW
	am = cX
	an = cY
	ao = cZ
l:
	fE = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < fE {
		aS = ag
		aT = ah
		aU = ai
		aV = aj
		aW = ak
		aX = al
		aY = am
		aZ = an
		a0 = ao
		goto k
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = fF
	if fF != 0 {
		aS = ag
		aT = ah
		aU = ai
		aV = aj
		aW = ak
		aX = al
		aY = am
		aZ = an
		a0 = ao
		goto k
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	aS = ag
	aT = ah
	aU = ai
	aV = aj
	aW = ak
	aX = al
	aY = am
	aZ = an
	a0 = ao
k:
	if aS == 0 {
		a1 = aT
		a2 = aU
		a3 = aV
		a4 = aW
		a5 = aX
		a6 = aY
		a7 = aZ
		a8 = a0
		goto m
	}
	ap = aS
	aq = aT
	ar = aU
	as = aV
	at = aW
	au = aX
	av = aY
	aw = aZ
	ax = a0
n:
	fG = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fG {
		a1 = aq
		a2 = ar
		a3 = as
		a4 = at
		a5 = au
		a6 = av
		a7 = aw
		a8 = ax
		goto m
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fH
	if fH != 0 {
		a1 = aq
		a2 = ar
		a3 = as
		a4 = at
		a5 = au
		a6 = av
		a7 = aw
		a8 = ax
		goto m
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	a1 = aq
	a2 = ar
	a3 = as
	a4 = at
	a5 = au
	a6 = av
	a7 = aw
	a8 = ax
m:
	if a1 == 0 {
		a9 = a2
		ba = a3
		bb = a4
		bc = a5
		bd = a6
		be = a7
		bf = a8
		goto o
	}
	bW = a1
	bX = a2
	bY = a3
	bZ = a4
	b0 = a5
	b1 = a6
	b2 = a7
	b3 = a8
aB:
	fI = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < fI {
		a9 = bX
		ba = bY
		bb = bZ
		bc = b0
		bd = b1
		be = b2
		bf = b3
		goto o
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = fJ
	if fJ != 0 {
		a9 = bX
		ba = bY
		bb = bZ
		bc = b0
		bd = b1
		be = b2
		bf = b3
		goto o
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
	a9 = bX
	ba = bY
	bb = bZ
	bc = b0
	bd = b1
	be = b2
	bf = b3
o:
	if ba == 0 {
		bg = a9
		cb = bb
		bh = bc
		bi = bd
		bj = be
		V = bf
		goto p
	}
	b4 = a9
	b5 = ba
	b6 = bb
	b7 = bc
	b8 = bd
	b9 = be
	ca = bf
aC:
	fK = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < fK {
		bg = b4
		cb = b6
		bh = b7
		bi = b8
		bj = b9
		V = ca
		goto p
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = fL
	if fL != 0 {
		bg = b4
		cb = b6
		bh = b7
		bi = b8
		bj = b9
		V = ca
		goto p
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
	bg = b4
	cb = b6
	bh = b7
	bi = b8
	bj = b9
	V = ca
p:
	if V == 0 {
		goto q
	}
	fM = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fM {
		goto q
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fN
	if fN != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
q:
	fO = m.G1
	Fn7921(m, fO+51106, cb, fO+2740)
	a = m.M
	c0 = 0
	if bh == c0 {
		W = bg
		X = c0
		Y = bi
		Z = bj
		goto r
	}
	ay = bg
	az = c0
	aA = bh
	aB = bi
	aC = bj
s:
	fP = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < fP {
		W = ay
		X = az
		Y = aB
		Z = aC
		goto r
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = fQ
	if fQ != 0 {
		W = ay
		X = az
		Y = aB
		Z = aC
		goto r
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	W = ay
	X = az
	Y = aB
	Z = aC
r:
	if Z == 0 {
		goto t
	}
	fR = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fR {
		goto t
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fS
	if fS != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
t:
	if W == 0 {
		goto u
	}
	fT = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fT {
		goto u
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fU
	if fU != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
u:
	if Y == 0 {
		C = X
		goto d
	}
	fV = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fV {
		C = X
		goto d
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fW
	if fW != 0 {
		C = X
		goto d
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	C = X
	goto d
ax:
	gh = m.Env.PyObject_GetAttr(m, w, c9)
	a = m.M
	aa = gh
	goto ay
az:
	db = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < db {
		goto F
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dc
	if dc != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
F:
	dd = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dd {
		goto G
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = de
	if de != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
G:
	gi = m.G5
	bo = *(*int32)(unsafe.Add(a, uint32(f)))
	if aa != gi {
		goto aD
	}
	if 1073741823 < bo {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bo + 1
aE:
	gj = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gj
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = f
	gk = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[54])))
	if E != 0 {
		goto aF
	}
	dk = f
aG:
	cN = dk
	cO = 196
H:
	cP = 0
	bR = cN
	bS = cP
	bT = cP
	bU = cP
	bV = cO
I:
	p = 0
	if bR == p {
		cQ = bS
		cR = bT
		cS = bU
		cT = p
		cU = p
		cV = bV
		cW = p
		cX = p
		cY = p
		cZ = p
		goto aA
	}
	A = bR
	K = bS
	L = bT
	N = bU
	O = bV
	P = p
	Q = p
	R = p
	S = p
	T = p
	U = p
	goto b
v:
	J = 0
	af = g
	ag = J
	ah = cL
	ai = J
	aj = J
	ak = cM
	al = J
	am = J
	an = J
	ao = J
	goto l
w:
	fA = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fA {
		goto J
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fB
	if fB != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
J:
	ic = Fn7931(m)
	a = m.M
	if ic != 0 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cK
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cJ
	id = m.G1
	ie = m.G9
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	ih = m.Env.PyErr_Format(m, ig, id+53039, b+32)
	a = m.M
aH:
	bR = cI
	bS = 0
	bT = ab
	bU = 0
	bV = 196
	goto I
x:
	h1 = m.G1
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[57])))
	v = m.Env.PyObject_Format(m, I, h2)
	a = m.M
	if v != 0 {
		goto aI
	}
	fm = I
	fn = 0
	fo = 197
aJ:
	bO = 0
	af = fm
	ag = bO
	ah = fn
	ai = t
	aj = bO
	ak = fo
	al = e
	am = bO
	an = s
	ao = bO
	goto l
K:
	fj = m.G1
	Fn7921(m, fj+51106, fe, fj+2740)
	a = m.M
	ay = ff
	az = 0
	aA = fg
	aB = fh
	aC = fi
	goto s
aD:
	if 1073741823 < bo {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bo + 1
aK:
	gP = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gP
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = f
	gQ = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[54])))
	if F != 0 {
		goto aL
	}
	cN = f
	cO = 199
	goto H
aM:
	dl = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gn = m.G13
	if dl == gn {
		goto aN
	}
	gp = m.G14
	if dl != gp {
		goto aO
	}
	dm = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if dm != 3 {
		aD = dm
		goto L
	}
	dn = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(dn)))
	do = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < do {
		cf = dn
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = do + 1
	gq = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cf = gq
aP:
	bq = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < dp {
		dq = cf
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = dp + 1
	gr = *(*int32)(unsafe.Add(a, uint32(g)+12))
	dq = gr
aQ:
	cg = *(*int32)(unsafe.Add(a, uint32(dq)+8))
	dr = *(*int32)(unsafe.Add(a, uint32(cg)))
	if dr <= 1073741823 {
		dz = bq
		dA = dr
		cj = cg
		dB = bp
		goto M
	}
	aE = bq
	aF = cg
	aG = bp
N:
	dC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dC {
		s = aE
		t = aF
		e = aG
		goto e
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dD
	if dD == 0 {
		dK = aE
		dL = g
		dM = aF
		dN = aG
		goto O
	}
	s = aE
	t = aF
	e = aG
e:
	dO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gF = m.G26
	gG = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[56])))
	if dO != gF {
		goto aR
	}
	ck = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ck&1 == 0 {
		goto aS
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dQ {
		I = e
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = dQ + 1
	I = e
	goto x
aF:
	df = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < df {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = df + 1
aT:
	gl = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[55])))
	g = m.Env.PyObject_VectorcallMethod(m, gm, b+160, int32(-2147483647), E)
	a = m.M
	dg = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dg {
		goto P
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dh
	if dh != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
P:
	di = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < di {
		goto Q
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dj
	if dj != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
Q:
	if g != 0 {
		goto aM
	}
	dk = 0
	goto aG
O:
	m.Env.X_Py_Dealloc(m, dL)
	a = m.M
	s = dK
	t = dM
	e = dN
	goto e
aU:
	dE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dE {
		goto R
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dF
	if dF != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
R:
	gz = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(gA)+112))
	ab = m.T0[bt].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if ab != 0 {
		goto aV
	}
	dG = 0
	cI = dG
	cJ = gz + 27635
	cK = dG
	goto w
S:
	cL = 0
	cM = 196
	goto v
aO:
	l = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if l != 0 {
		goto aU
	}
	goto S
M:
	*(*int32)(unsafe.Add(a, uint32(cj))) = dA + 1
	aE = dz
	aF = cj
	aG = dB
	goto N
aW:
	br = *(*int32)(unsafe.Add(a, uint32(g)+16))
	dw = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < dw {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = dw + 1
aX:
	bs = *(*int32)(unsafe.Add(a, uint32(g)+20))
	dx = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < dx {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = dx + 1
aY:
	ci = *(*int32)(unsafe.Add(a, uint32(g)+24))
	dy = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741824 <= dy {
		aE = bs
		aF = ci
		aG = br
		goto N
	}
	dz = bs
	dA = dy
	cj = ci
	dB = br
	goto M
L:
	if aD < 4 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	gs = m.G1
	gt = m.G9
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	gv = m.Env.PyErr_Format(m, gu, gs+124945, b)
	a = m.M
	goto S
aN:
	ds = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if ds == 3 {
		goto aW
	}
	aD = ds
	goto L
aZ:
	ch = 0
	dt = 196
	if aD < ch {
		cL = ch
		cM = dt
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aD
	du = m.G1
	if aD == 1 {
		goto a0
	}
	dv = 27635
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = du + dv
	gw = m.G9
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	gy = m.Env.PyErr_Format(m, gx, du+53039, b+16)
	a = m.M
	cL = ch
	cM = dt
	goto v
a0:
	dv = 125320
	goto a1
aV:
	gB = m.G1
	ac = m.T0[bt].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if ac == 0 {
		cI = 0
		cJ = gB + 125320
		cK = 1
		goto w
	}
	gC = m.G1
	aH = m.T0[bt].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if aH == 0 {
		cI = ac
		cJ = gC + 27635
		cK = 2
		goto w
	}
	dH = 0
	gD = m.T0[bt].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	gE = Fn8074(m, gD, 3)
	a = m.M
	if !(dH <= gE) {
		aI = 0
		A = ac
		K = aI
		L = ab
		N = aH
		O = 196
		P = dH
		Q = aI
		R = aI
		S = aI
		T = aI
		U = l
		goto b
	}
	dI = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dI {
		s = ac
		t = aH
		e = ab
		goto e
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dJ
	if dJ != 0 {
		s = ac
		t = aH
		e = ab
		goto e
	}
	dK = ac
	dL = l
	dM = aH
	dN = ab
	goto O
f:
	if aJ != 0 {
		I = aJ
		goto x
	}
	fe = 197
	ff = t
	fg = e
	fh = 0
	fi = s
	goto K
aR:
	gM = m.G10
	if dO != gM {
		goto a2
	}
	ij = *(*float64)(unsafe.Add(a, uint32(e)+8))
	gN = m.Env.PyFloat_FromDouble(m, base.F64_mul(ij, float64(360)))
	a = m.M
	aJ = gN
	goto f
aS:
	if ck&-8 != 8 {
		goto a3
	}
	dR = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if ck&2 != 0 {
		goto a4
	}
	dS = dR
a5:
	gH = m.Env.PyLong_FromLongLong(m, base.I64_extend_i32_s(dS)*360)
	a = m.M
	aJ = gH
	goto f
a3:
	gI = m.G26
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)+48))
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)+8))
	gL = m.T0[gK].(func(*base.Module, int32, int32) int32)(m, e, dP)
	a = m.M
	aJ = gL
	goto f
a4:
	dS = 0 - dR
	goto a5
a2:
	gO = m.Env.PyNumber_Multiply(m, e, dP)
	a = m.M
	aJ = gO
	goto f
aL:
	dT = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dT {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = dT + 1
a6:
	gR = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[55])))
	d = m.Env.PyObject_VectorcallMethod(m, gS, b+160, int32(-2147483647), F)
	a = m.M
	dU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dU {
		goto T
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dV
	if dV != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
T:
	dW = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dW {
		goto U
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dX
	if dX != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
U:
	if d == 0 {
		cN = 0
		cO = 199
		goto H
	}
	dY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gT = m.G13
	if dY == gT {
		goto a7
	}
	gU = m.G14
	if dY != gU {
		goto a8
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dZ != 4 {
		aK = dZ
		goto V
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(d0)))
	d1 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < d1 {
		cl = d0
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = d1 + 1
	gV = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cl = gV
a9:
	bv = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	d2 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < d2 {
		cm = cl
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = d2 + 1
	gW = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cm = gW
ba:
	bw = *(*int32)(unsafe.Add(a, uint32(cm)+8))
	d3 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < d3 {
		d4 = cm
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = d3 + 1
	gX = *(*int32)(unsafe.Add(a, uint32(d)+12))
	d4 = gX
bb:
	cn = *(*int32)(unsafe.Add(a, uint32(d4)+12))
	d5 = *(*int32)(unsafe.Add(a, uint32(cn)))
	if d5 <= 1073741823 {
		ee = bv
		ef = d5
		eg = bw
		cq = cn
		eh = bu
		goto W
	}
	aL = bv
	aM = bw
	aN = cn
	aO = bu
X:
	ei = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ei {
		j = aL
		k = aM
		h = aN
		c = aO
		goto g
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ej
	if ej == 0 {
		eq = aL
		er = d
		es = aM
		et = aN
		eu = aO
		goto Y
	}
	j = aL
	k = aM
	h = aN
	c = aO
g:
	ev = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hc = m.G26
	hd = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[56])))
	if ev != hc {
		goto bc
	}
	cs = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cs&1 == 0 {
		goto bd
	}
	ex = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ex {
		H = c
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ex + 1
	H = c
Z:
	hm = m.G1
	hn = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[57])))
	n = m.Env.PyObject_Format(m, H, hn)
	a = m.M
	if n != 0 {
		goto be
	}
	e6 = H
	e7 = k
	e8 = 200
	e9 = c
	fa = h
	fb = j
	fc = 0
bf:
	fd = 0
	ap = e6
	aq = fd
	ar = e7
	as = fd
	at = e8
	au = e9
	av = fa
	aw = fb
	ax = fc
	goto n
y:
	bN = 0
	e6 = d
	e7 = bN
	e8 = cB
	e9 = cC
	fa = bN
	fb = bN
	fc = bN
	goto bf
h:
	e4 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < e4 {
		goto aa
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = e5
	if e5 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aa:
	hW = Fn7931(m)
	a = m.M
	if hW != 0 {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bK
	hX = m.G1
	hY = m.G9
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	h0 = m.Env.PyErr_Format(m, hZ, hX+53039, b+80)
	a = m.M
bg:
	bR = bJ
	bS = ad
	bT = 0
	bU = bL
	bV = 199
	goto I
Y:
	m.Env.X_Py_Dealloc(m, er)
	a = m.M
	j = eq
	k = es
	h = et
	c = eu
	goto g
bh:
	ek = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ek {
		goto ab
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = el
	if el != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ab:
	g5 = m.G1
	g6 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(g6)+112))
	ad = m.T0[aP].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if ad != 0 {
		goto bi
	}
	cr = 0
	bJ = cr
	bK = g5 + 27635
	bL = cr
	bM = cr
	goto h
ac:
	cB = 199
	cC = 0
	goto y
a8:
	i = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if i != 0 {
		goto bh
	}
	goto ac
W:
	*(*int32)(unsafe.Add(a, uint32(cq))) = ef + 1
	aL = ee
	aM = eg
	aN = cq
	aO = eh
	goto X
bj:
	bx = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ea = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < ea {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = ea + 1
bk:
	by = *(*int32)(unsafe.Add(a, uint32(d)+20))
	eb = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < eb {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = eb + 1
bl:
	bz = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ec = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < ec {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = ec + 1
bm:
	cp = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ed = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741824 <= ed {
		aL = by
		aM = bz
		aN = cp
		aO = bx
		goto X
	}
	ee = by
	ef = ed
	eg = bz
	cq = cp
	eh = bx
	goto W
V:
	if aK < 5 {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 4
	gY = m.G1
	gZ = m.G9
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g1 = m.Env.PyErr_Format(m, g0, gY+124945, b+48)
	a = m.M
	goto ac
a7:
	d6 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if d6 == 4 {
		goto bj
	}
	aK = d6
	goto V
bn:
	co = 0
	d7 = 199
	if aK < co {
		cB = d7
		cC = co
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aK
	d8 = m.G1
	if aK == 1 {
		goto bo
	}
	d9 = 27635
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d8 + d9
	g2 = m.G9
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	g4 = m.Env.PyErr_Format(m, g3, d8+53039, b+64)
	a = m.M
	cB = d7
	cC = co
	goto y
bo:
	d9 = 125320
	goto bp
bi:
	g7 = m.G1
	em = 0
	G = m.T0[aP].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if G == 0 {
		bJ = 0
		bK = g7 + 125320
		bL = em
		bM = 1
		goto h
	}
	g8 = m.G1
	ae = m.T0[aP].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if ae == 0 {
		bJ = G
		bK = g8 + 27635
		bL = em
		bM = 2
		goto h
	}
	g9 = m.G1
	aQ = m.T0[aP].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if aQ == 0 {
		bJ = G
		bK = g9 + 27635
		bL = ae
		bM = 3
		goto h
	}
	en = 0
	ha = m.T0[aP].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	hb = Fn8074(m, ha, 4)
	a = m.M
	if !(en <= hb) {
		bA = 0
		A = G
		K = ad
		L = bA
		N = ae
		O = 199
		P = en
		Q = bA
		R = bA
		S = bA
		T = i
		U = aQ
		goto b
	}
	eo = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eo {
		j = G
		k = ae
		h = aQ
		c = ad
		goto g
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ep
	if ep != 0 {
		j = G
		k = ae
		h = aQ
		c = ad
		goto g
	}
	eq = G
	er = i
	es = ae
	et = aQ
	eu = ad
	goto Y
i:
	if aR != 0 {
		H = aR
		goto Z
	}
	fe = 200
	ff = k
	fg = c
	fh = h
	fi = j
	goto K
bc:
	hj = m.G10
	if ev != hj {
		goto bq
	}
	ik = *(*float64)(unsafe.Add(a, uint32(c)+8))
	hk = m.Env.PyFloat_FromDouble(m, base.F64_mul(ik, float64(360)))
	a = m.M
	aR = hk
	goto i
bd:
	if cs&-8 != 8 {
		goto br
	}
	ey = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if cs&2 != 0 {
		goto bs
	}
	ez = ey
bt:
	he = m.Env.PyLong_FromLongLong(m, base.I64_extend_i32_s(ez)*360)
	a = m.M
	aR = he
	goto i
br:
	hf = m.G26
	hg = *(*int32)(unsafe.Add(a, uint32(hf)+48))
	hh = *(*int32)(unsafe.Add(a, uint32(hg)+8))
	hi = m.T0[hh].(func(*base.Module, int32, int32) int32)(m, c, ew)
	a = m.M
	aR = hi
	goto i
bs:
	ez = 0 - ey
	goto bt
bq:
	hl = m.Env.PyNumber_Multiply(m, c, ew)
	a = m.M
	aR = hl
	goto i
be:
	eA = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eA {
		goto ad
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eB
	if eB != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ad:
	ho = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[58])))
	q = m.Env.PyObject_Format(m, j, hp)
	a = m.M
	if q == 0 {
		b4 = k
		b5 = n
		b6 = 200
		b7 = c
		b8 = h
		b9 = j
		ca = 0
		goto aC
	}
	eC = 0
	eD = 200
	hq = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[58])))
	r = m.Env.PyObject_Format(m, k, hr)
	a = m.M
	if r == 0 {
		ap = q
		aq = 0
		ar = k
		as = n
		at = eD
		au = c
		av = h
		aw = j
		ax = eC
		goto n
	}
	y = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if y == 0 {
		ap = q
		aq = r
		ar = k
		as = n
		at = eD
		au = c
		av = h
		aw = j
		ax = eC
		goto n
	}
	eE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eE {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = eE + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = h
	hs = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[59])))
	eF = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < eF {
		eG = ct
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = eF + 1
	ht = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[59])))
	eG = hu
bv:
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = eG
	hv = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[60])))
	hw = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	eH = *(*int32)(unsafe.Add(a, uint32(hw)+64))
	if eH == 0 {
		goto bw
	}
	cv = 200
	hx = m.G1
	hy = m.Env.Py_EnterRecursiveCall(m, hx+12782)
	a = m.M
	if hy == 0 {
		goto bx
	}
	bH = cv
	bI = 0
z:
	A = y
	K = 0
	L = q
	N = r
	O = bH
	P = c
	Q = j
	R = k
	S = h
	T = bI
	U = n
	goto b
ae:
	eL = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eL {
		goto af
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eM
	if eM != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
af:
	cx = *(*int32)(unsafe.Add(a, uint32(o)+4))
	hD = m.G27
	if cx != hD {
		goto by
	}
	eN = *(*int32)(unsafe.Add(a, uint32(o)))
	if eN <= 1073741823 {
		goto bz
	}
	u = o
A:
	cz = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cA
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cA
	hQ = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = hQ
	hR = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = hR
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cA
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = n
	eQ = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = q
	eR = *(*int32)(unsafe.Add(a, uint32(q)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = r
	eS = *(*int32)(unsafe.Add(a, uint32(r)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = u
	hS = *(*int32)(unsafe.Add(a, uint32(n)+8))
	hT = *(*int32)(unsafe.Add(a, uint32(q)+8))
	hU = *(*int32)(unsafe.Add(a, uint32(r)+8))
	hV = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bD = 25
	bE = 31
	bF = 2
	bG = 7
	eT = *(*int32)(unsafe.Add(a, uint32(u)+16))
	eU = Fn7912(m, b+160, 9, hS+hT+hU+hV+11, eR<<(uint(bD)%32)>>(uint(bE)%32)+int32(uint32(eR)>>(uint(bF)%32))&bG|(eQ<<(uint(bD)%32)>>(uint(bE)%32)+int32(uint32(eQ)>>(uint(bF)%32))&bG)|(eS<<(uint(bD)%32)>>(uint(bE)%32)+int32(uint32(eS)>>(uint(bF)%32))&bG)|(eT<<(uint(bD)%32)>>(uint(bE)%32)+int32(uint32(eT)>>(uint(bF)%32))&bG))
	a = m.M
	if eU != 0 {
		goto bA
	}
	eV = 0
	A = u
	K = eV
	L = q
	N = r
	O = 200
	P = c
	Q = j
	R = k
	S = h
	T = eV
	U = n
	goto b
bw:
	eJ = 0
	eK = m.Env.PyObject_Call(m, cu, y, eJ)
	a = m.M
	if eK != 0 {
		o = eK
		goto ae
	}
	bH = 200
	bI = eJ
	goto z
bx:
	cw = 0
	eI = m.T0[eH].(func(*base.Module, int32, int32, int32) int32)(m, cu, y, cw)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if eI != 0 {
		o = eI
		goto ae
	}
	hz = m.Env.PyErr_Occurred(m)
	a = m.M
	if hz != 0 {
		bH = cv
		bI = cw
		goto z
	}
	hA = m.G1
	hB = m.G20
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	m.Env.PyErr_SetString(m, hC, hA+51519)
	a = m.M
	bH = cv
	bI = cw
	goto z
ag:
	if 1073741823 < cy {
		u = bC
		goto A
	}
	eP = cy + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eP
	if eP != 0 {
		u = bC
		goto A
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	u = bC
	goto A
by:
	hE = m.G26
	if cx != hE {
		goto bB
	}
	hF = m.G26
	hG = *(*int32)(unsafe.Add(a, uint32(hF)+44))
	hH = m.T0[hG].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	bB = hH
ah:
	if bB != 0 {
		goto bC
	}
	af = o
	ag = q
	ah = r
	ai = k
	aj = n
	ak = 200
	al = c
	am = h
	an = j
	ao = 0
	goto l
bz:
	eO = eN + 1
	*(*int32)(unsafe.Add(a, uint32(o))) = eO
	bC = o
	cy = eO
	goto ag
bB:
	hI = m.G10
	if cx == hI {
		hJ = m.G10
		hK = *(*int32)(unsafe.Add(a, uint32(hJ)+44))
		hL = m.T0[hK].(func(*base.Module, int32) int32)(m, o)
		a = m.M
		bB = hL
		goto ah
	}
	hM = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[61])))
	hO = m.Env.PyObject_Format(m, o, hN)
	a = m.M
	bB = hO
	goto ah
bC:
	hP = *(*int32)(unsafe.Add(a, uint32(o)))
	bC = bB
	cy = hP
	goto ag
bA:
	eW = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eW {
		goto ai
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eX
	if eX != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ai:
	eY = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eY {
		goto aj
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eZ
	if eZ != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aj:
	e0 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < e0 {
		goto ak
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = e1
	if e1 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ak:
	e2 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < e2 {
		goto al
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = e3
	if e3 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
al:
	ay = k
	az = eU
	aA = c
	aB = h
	aC = j
	goto s
bD:
	cE = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = h7
	fp = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = fp
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fp
	h8 = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = h8
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = v
	fq = *(*int32)(unsafe.Add(a, uint32(v)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = z
	fr = *(*int32)(unsafe.Add(a, uint32(z)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = B
	bP = 7
	h9 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	ia = *(*int32)(unsafe.Add(a, uint32(z)+8))
	ib = *(*int32)(unsafe.Add(a, uint32(B)+8))
	cF = 25
	cG = 31
	cH = 2
	fs = *(*int32)(unsafe.Add(a, uint32(B)+16))
	ft = Fn7912(m, b+160, bP, h9+ia+ib+9, fr<<(uint(cF)%32)>>(uint(cG)%32)+int32(uint32(fr)>>(uint(cH)%32))&bP|(fq<<(uint(cF)%32)>>(uint(cG)%32)+int32(uint32(fq)>>(uint(cH)%32))&bP)|(fs<<(uint(cF)%32)>>(uint(cG)%32)+int32(uint32(fs)>>(uint(cH)%32))&bP))
	a = m.M
	if ft != 0 {
		goto bE
	}
	bQ = 0
	A = B
	K = z
	L = bQ
	N = v
	O = 197
	P = e
	Q = s
	R = t
	S = bQ
	T = bQ
	U = bQ
	goto b
aI:
	fk = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fk {
		goto am
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fl
	if fl != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
am:
	h3 = m.G1
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[58])))
	z = m.Env.PyObject_Format(m, s, h4)
	a = m.M
	if z == 0 {
		cD = 0
		bW = v
		bX = t
		bY = cD
		bZ = 197
		b0 = e
		b1 = cD
		b2 = s
		b3 = cD
		goto aB
	}
	h5 = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[58])))
	B = m.Env.PyObject_Format(m, t, h6)
	a = m.M
	if B != 0 {
		goto bD
	}
	fm = z
	fn = v
	fo = 197
	goto aJ
bE:
	fu = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fu {
		goto an
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fv
	if fv != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
an:
	fw = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fw {
		goto ao
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fx
	if fx != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ao:
	fy = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fy {
		goto ap
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fz
	if fz != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ap:
	ay = t
	az = ft
	aA = e
	aB = 0
	aC = s
	goto s
}
func Fn8955(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bm, d7, b, d8, aT, aU, bn, d9, ea, T, ax, eb, ec, ed, ay, bo int32
	var j, ee, az, bp, ef, aA, bq, eg, eh, ei, br, aB, ej, ek, el, bs int32
	var bt, em, bu, en, bv, eo, ep, l, bw, bx, eq, ag, er, es, aV, et int32
	var eu, ev, by, ew, x, ex, ey, ez, eA, eB, aW, bz, bA, bB, eC, eD int32
	var ah, bC, bD, aX, eE, eF, bE, bF, eG, eH, bG, eI, eJ, eK, c, bH int32
	var U, bI, eL, eM, eN, bJ, eO, eP, bK, e, bL, bM, eQ, bN, eR, bO int32
	var eS, eT, bP, bQ, eU, eV, f, bR, bS, eW, ai, eX, eY, aY, eZ, e0 int32
	var e1, e2, bT, y, e3, e4, e5, e6, e7, aZ, bU, bV, bW, e8, aj, e9 int32
	var fa, a0, fb, fc, fd, bX, z, fe, ff, fg, fh, fi, a1, bY, bZ, fj int32
	var ak, b0, b1, b2, b3, b4, fk, a2, fl, al, b5, b6, fm, fn, fo, b7 int32
	var A, fp, fq, a3, a4, b8, b9, ca, cb, ab, am, cc, cd, r, ce, cf int32
	var cg, ch, fr, fs, ft, fu, ci, cj, ck, cl, n, cm, fv, fw, fx, cn int32
	var aC, ac, co, fy, fz, fA, V, cp, cq, fB, cr, fC, fD, a5, cs, ct int32
	var cu, cv, cw, cx, fE, cy, cz, d, cA, fF, a6, fG, an, cB, cC, fH int32
	var fI, fJ, cD, B, fK, cE, fL, cF, fM, fN, C, fO, cG, cH, fP, fQ int32
	var a7, a8, cI, cJ, cK, cL, ao, cM, ad, cN, s, cO, cP, cQ, cR, D int32
	var W, fR, fS, fT, fU, cS, fV, cT, cU, cV, cW, fW, a9, fX, ap, cX int32
	var cY, fY, fZ, f0, cZ, t, f1, c0, f2, c1, f3, f4, E, aD, c2, f5 int32
	var f6, ba, bb, c3, c4, c5, c6, ae, aq, c7, c8, u, c9, da, db, dc int32
	var f7, f8, f9, ga, dd, gb, de, df, dg, dh, aE, di, gc, gd, ge, gf int32
	var dj, gg, dk, gh, gi, o, dl, gj, gk, dm, gl, gm, gn, F, dn, gp int32
	var do, dp, dq, dr, gq, gr, gs, gt, k, gu, ds, dt, du, dv, dw, gv int32
	var gw, ar, as, dx, dy, bc, bd, dz, dA, X, aF, K, aG, aH, dB, dC int32
	var dD, dE, gx, dF, gy, dG, gz, Y, v, Z, dH, be, gA, dI, gB, gC int32
	var gD, gE, gF, gG, gH, gI, gJ, gK, gL, aI, dJ, aa, gM, gN, gO, at int32
	var dK, dL, dM, gP, gQ, au, dN, dO, aJ, af, dP, dQ, g, h, i, dR int32
	var gR, L, N, O, P, bf, bg, bh, bi, aK, aL, av, aM, aN, dS, dT int32
	var G, H, I, J, dU, dV, p, q, w, dW, aO, dX, bj, dY, gS, aP int32
	var bk, bl, aQ, aR, dZ, Q, R, S, d0, d1, d2, d3, aS, d4, d5, d6 int32
	var aw int32
	var gT int64
	_, _, _, _, _, _ = ed, ei, el, eN, fx, ge
	bm = 0
	d7 = m.G0
	b = d7 - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bm
	d8 = m.G1
	gT = *(*int64)(unsafe.Add(a, uint32(d8)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = gT
	if l3 == bm {
		goto B
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aT < 0 {
		goto e
	}
	if aT == 0 {
		goto B
	}
	switch l2 {
	case 0:
		goto C
	case 1:
		goto aA
	default:
	}
aB:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	aB = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aB + 73071
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aB + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aB + 125320
	ej = m.G15
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	el = m.Env.PyErr_Format(m, ek, aB+124861, b+64)
	a = m.M
e:
	d6 = m.G1
	Fn8765(m, d6+73016, 488, d6+3787)
	a = m.M
	aw = 0
h:
	m.G0 = b + 128
	return aw
g:
	if S == 0 {
		goto n
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < d0 {
		goto n
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = d1
	if d1 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
n:
	if Q == 0 {
		goto o
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < d2 {
		goto o
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = d3
	if d3 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
o:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aS == 0 {
		aw = R
		goto h
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < d4 {
		aw = R
		goto h
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = d5
	if d5 != 0 {
		aw = R
		goto h
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	aw = R
	goto h
D:
	if 1073741823 < bk {
		Q = aP
		R = aQ
		S = aR
		goto g
	}
	dZ = bk + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = dZ
	if dZ != 0 {
		Q = aP
		R = aQ
		S = aR
		goto g
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
	Q = aP
	R = aQ
	S = aR
	goto g
E:
	gS = *(*int32)(unsafe.Add(a, uint32(bj)))
	aP = dX
	bk = gS
	bl = bj
	aQ = 0
	aR = dY
	goto D
b:
	dW = m.G1
	Fn8765(m, dW+73016, w, dW+3787)
	a = m.M
	aO = 0
	if p == aO {
		Q = aO
		R = aO
		S = q
		goto g
	}
	dX = aO
	bj = p
	dY = q
	goto E
c:
	dU = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dU {
		p = H
		q = I
		w = J
		goto b
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dV
	if dV != 0 {
		p = H
		q = I
		w = J
		goto b
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	p = H
	q = I
	w = J
	goto b
p:
	dS = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dS {
		goto F
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dT
	if dT != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
F:
	if aK == 0 {
		p = aL
		q = aM
		w = aN
		goto b
	}
	G = aK
	H = aL
	I = aM
	J = aN
	goto c
q:
	aK = 0
	aL = bf
	av = bg
	aM = bh
	aN = bi
	goto p
d:
	if N == 0 {
		p = L
		q = O
		w = P
		goto b
	}
	bf = L
	bg = N
	bh = O
	bi = P
	goto q
a:
	dR = m.G1
	Fn8765(m, dR+73016, i, dR+3787)
	a = m.M
	gR = m.G5
	dX = g
	bj = gR
	dY = h
	goto E
aC:
	em = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[66])))
	en = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(en)+72))
	if bv == 0 {
		goto aD
	}
	eo = m.T0[bv].(func(*base.Module, int32, int32) int32)(m, aA, bu)
	a = m.M
	l = eo
aE:
	bw = 502
	if l != 0 {
		goto aF
	}
	bx = 0
	g = bx
	h = bx
	i = bw
	goto a
aG:
	if T == 0 {
		goto e
	}
	bs = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bs {
		goto e
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bt
	if bt != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	goto e
r:
	ee = m.G5
	az = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	bp = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < bp {
		goto aH
	}
	ef = m.G5
	*(*int32)(unsafe.Add(a, uint32(ef))) = bp + 1
aH:
	aA = *(*int32)(unsafe.Add(a, uint32(az)+20))
	if aA != 0 {
		goto aC
	}
	bq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bq + 57040
	eg = m.G11
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = m.Env.PyErr_Format(m, eh, bq+62705, b)
	a = m.M
	br = 0
	g = br
	h = br
	i = 502
	goto a
B:
	if l2 != 1 {
		goto aB
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l1)))
	bo = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bo {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bo + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ay
	j = ay
	goto r
C:
	d9 = m.G1
	ea = Fn8903(m, l3, l1+l2<<2, b+120, b+116, l2, aT, d9+73071)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ea < 0 {
		goto aG
	}
	if l2 != 0 {
		j = T
		goto r
	}
	if T != 0 {
		j = T
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b+112))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 1
	ax = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ax + 73071
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ax + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ax + 125320
	eb = m.G15
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = m.Env.PyErr_Format(m, ec, ax+124861, b+96)
	a = m.M
	goto e
aA:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)))
	bn = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bn {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bn + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aU
	goto C
aD:
	ep = m.Env.PyObject_GetAttr(m, aA, bu)
	a = m.M
	l = ep
	goto aE
aF:
	eq = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[67])))
	er = m.G5
	if ag != er {
		goto aK
	}
	es = m.G5
	if l != es {
		goto i
	}
	ah = 1
j:
	bC = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bC {
		goto G
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bD
	if bD != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
G:
	if ah == 0 {
		goto H
	}
	aX = 0
	eE = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[67])))
	bE = m.Env.PySequence_Contains(m, j, eF)
	a = m.M
	if bE < aX {
		g = aX
		h = aX
		i = bw
		goto a
	}
	if bE != 1 {
		goto H
	}
	bF = *(*int32)(unsafe.Add(a, uint32(j)+4))
	eG = m.G16
	eH = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[67])))
	if bF == eG {
		goto aL
	}
	eI = m.G35
	if bF != eI {
		goto aM
	}
aL:
	eJ = Fn8924(m, j, bG)
	a = m.M
	c = eJ
aN:
	bH = 0
	if c != 0 {
		goto aO
	}
	g = bH
	h = 0
	i = 506
	goto a
aP:
	eD = m.Env.PyUnicode_Equal(m, l, ag)
	a = m.M
	ah = base.B2i32(eD != 0)
	goto j
i:
	by = 502
	ew = m.G5
	x = m.Env.PyObject_RichCompare(m, l, ag, int32(2))
	a = m.M
	if x != 0 {
		goto aQ
	}
	bf = ew
	bg = l
	bh = 0
	bi = by
	goto q
aK:
	aV = *(*int32)(unsafe.Add(a, uint32(l)+4))
	et = m.G10
	if aV == et {
		goto i
	}
	eu = m.G26
	if aV != eu {
		goto aR
	}
	if l != ag {
		goto i
	}
	ah = 1
	goto j
aR:
	ev = m.G27
	if aV != ev {
		goto i
	}
	if l != ag {
		goto aP
	}
	ah = 1
	goto j
aQ:
	ex = m.G18
	if x == ex {
		goto I
	}
	ey = m.G17
	if x == ey {
		goto I
	}
	ez = m.G5
	if x != ez {
		goto aS
	}
I:
	eA = m.G18
	aW = base.B2i32(x == eA)
aT:
	bz = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bz {
		goto J
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bA
	if bA != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
J:
	bB = 0
	eC = m.G5
	if bB <= aW {
		ah = aW
		goto j
	}
	aK = bB
	aL = eC
	av = l
	aM = 0
	aN = by
	goto p
aS:
	eB = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	aW = eB
	goto aT
K:
	g = 0
	h = d
	i = 519
	goto a
s:
	gM = m.G1
	gN = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[68])))
	gO = m.G5
	at = m.Env.PyUnicode_Concat(m, gN, aa)
	a = m.M
	if at != 0 {
		goto aU
	}
	G = aa
	H = gO
	I = d
	J = 523
	goto c
aV:
	dJ = dH + 1
	*(*int32)(unsafe.Add(a, uint32(v))) = dJ
	aP = Y
	bk = dJ
	bl = v
	aQ = v
	aR = Z
	goto D
aW:
	be = *(*int32)(unsafe.Add(a, uint32(j)+4))
	gA = m.G27
	if be != gA {
		goto aX
	}
	dI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dI {
		aa = j
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = dI + 1
	aa = j
	goto s
f:
	dH = *(*int32)(unsafe.Add(a, uint32(v)))
	if dH <= 1073741823 {
		goto aV
	}
	Q = Y
	R = v
	S = Z
	goto g
t:
	cA = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[69])))
	a6 = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[70])))
	fG = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	an = m.Env.X_PyDict_GetItem_KnownHash(m, fF, a6, fG)
	a = m.M
	if an == 0 {
		goto aY
	}
	cB = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cB {
		B = an
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = cB + 1
	B = an
L:
	fK = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[71])))
	fL = *(*int32)(unsafe.Add(a, uint32(B)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(fL)+72))
	if cF == 0 {
		goto aZ
	}
	fM = m.T0[cF].(func(*base.Module, int32, int32) int32)(m, B, cE)
	a = m.M
	C = fM
a0:
	fO = m.G5
	if C != 0 {
		goto a1
	}
	G = B
	H = fO
	I = d
	J = 519
	goto c
H:
	d = 0
	goto t
aM:
	eK = m.Env.PyObject_GetItem(m, j, bG)
	a = m.M
	c = eK
	goto aN
aO:
	U = *(*int32)(unsafe.Add(a, uint32(az)+20))
	if U == 0 {
		bI = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = bI + 57040
		eL = m.G11
		eM = *(*int32)(unsafe.Add(a, uint32(eL)))
		eN = m.Env.PyErr_Format(m, eM, bI+62705, b+32)
		a = m.M
		g = bH
		h = c
		i = 507
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bJ {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bJ + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c
	eO = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = U
	bK = 0
	e = m.Env.PyObject_VectorcallMethod(m, eP, b+120, int32(-2147483646), bK)
	a = m.M
	bL = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bL {
		goto M
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bM
	if bM != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
M:
	if e == 0 {
		g = bK
		h = c
		i = 507
		goto a
	}
	eQ = m.G5
	bN = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if 1073741823 < bN {
		goto N
	}
	eR = m.G5
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(eR))) = bO
	if bO != 0 {
		goto N
	}
	eS = m.G5
	m.Env.X_Py_Dealloc(m, eS)
	a = m.M
N:
	eT = m.G5
	if e == eT {
		d = c
		goto t
	}
	bP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bP {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bP + 1
a3:
	bQ = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = eU
	eV = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c
	f = m.Env.PyObject_VectorcallMethod(m, eV, b+120, int32(-2147483646), int32(0))
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bR {
		goto O
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bS
	if bS != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
O:
	if f == 0 {
		p = e
		q = c
		w = 514
		goto b
	}
	eW = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[75])))
	eX = m.G5
	if ai != eX {
		goto a4
	}
	eY = m.G5
	if f != eY {
		goto k
	}
u:
	b2 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b2 {
		goto v
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b3
	if b3 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	b4 = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[69])))
	a2 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[76])))
	fl = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	al = m.Env.X_PyDict_GetItem_KnownHash(m, fk, a2, fl)
	a = m.M
	if al == 0 {
		goto a5
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < b5 {
		A = al
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = b5 + 1
	A = al
P:
	fp = *(*int32)(unsafe.Add(a, uint32(A)+4))
	fq = m.G12
	if fp == fq {
		goto a6
	}
	ab = 0
	am = A
	cc = b + 124
	cd = -2147483647
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ab
	r = Fn8758(m, am, cc, cd)
	a = m.M
	if ab == 0 {
		goto w
	}
	ce = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ce {
		goto w
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cf
	if cf != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
w:
	cg = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cg {
		goto Q
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = ch
	if ch != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
Q:
	if r != 0 {
		goto a8
	}
	p = e
	q = c
	w = 515
	goto b
R:
	if bW != 0 {
		goto u
	}
	e8 = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[77])))
	e9 = m.G5
	if aj != e9 {
		goto a9
	}
	fa = m.G5
	if f != fa {
		goto l
	}
	ak = 1
m:
	b0 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b0 {
		goto S
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b1
	if b1 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
S:
	if ak != 0 {
		goto v
	}
	Y = 0
	v = e
	Z = c
	goto f
k:
	bT = 514
	y = m.Env.PyObject_RichCompare(m, f, ai, int32(2))
	a = m.M
	if y == 0 {
		L = e
		N = f
		O = c
		P = bT
		goto d
	}
	e3 = m.G18
	if y == e3 {
		goto T
	}
	e4 = m.G17
	if y == e4 {
		goto T
	}
	e5 = m.G5
	if y != e5 {
		goto ba
	}
T:
	e6 = m.G18
	aZ = base.B2i32(y == e6)
bb:
	bU = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bU {
		goto U
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bV
	if bV != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
U:
	if aZ < 0 {
		L = e
		N = f
		O = c
		P = bT
		goto d
	}
	bW = aZ
	goto R
a4:
	aY = *(*int32)(unsafe.Add(a, uint32(f)+4))
	eZ = m.G10
	if aY == eZ {
		goto k
	}
	e0 = m.G26
	if aY != e0 {
		goto bc
	}
	if f == ai {
		goto u
	}
	goto k
bc:
	e1 = m.G27
	if aY != e1 {
		goto k
	}
	if f == ai {
		goto u
	}
	e2 = m.Env.PyUnicode_Equal(m, f, ai)
	a = m.M
	bW = base.B2i32(e2 != 0)
	goto R
ba:
	e7 = m.Env.PyObject_IsTrue(m, y)
	a = m.M
	aZ = e7
	goto bb
bd:
	fj = m.Env.PyUnicode_Equal(m, f, aj)
	a = m.M
	ak = base.B2i32(fj != 0)
	goto m
l:
	bX = 514
	z = m.Env.PyObject_RichCompare(m, f, aj, int32(2))
	a = m.M
	if z == 0 {
		L = e
		N = f
		O = c
		P = bX
		goto d
	}
	fe = m.G18
	if z == fe {
		goto V
	}
	ff = m.G17
	if z == ff {
		goto V
	}
	fg = m.G5
	if z != fg {
		goto be
	}
V:
	fh = m.G18
	a1 = base.B2i32(z == fh)
bf:
	bY = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bY {
		goto W
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bZ
	if bZ != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
W:
	if 0 <= a1 {
		ak = a1
		goto m
	}
	L = e
	N = f
	O = c
	P = bX
	goto d
a9:
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fb = m.G10
	if a0 == fb {
		goto l
	}
	fc = m.G26
	if a0 != fc {
		goto bg
	}
	if f != aj {
		goto l
	}
	ak = 1
	goto m
bg:
	fd = m.G27
	if a0 != fd {
		goto l
	}
	if f != aj {
		goto bd
	}
	ak = 1
	goto m
be:
	fi = m.Env.PyObject_IsTrue(m, z)
	a = m.M
	a1 = fi
	goto bf
a5:
	b6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b6 == 0 {
		goto X
	}
	fm = m.G22
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	fo = m.Env.PyErr_GivenExceptionMatches(m, b6, fn)
	a = m.M
	if fo != 0 {
		goto bh
	}
	p = e
	q = c
	w = 515
	goto b
X:
	b7 = Fn8768(m, a2)
	a = m.M
	if b7 != 0 {
		A = b7
		goto P
	}
	p = e
	q = c
	w = 515
	goto b
bh:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto X
a6:
	a3 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	b8 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < b8 {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = b8 + 1
bi:
	b9 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < b9 {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = b9 + 1
bj:
	ca = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ca {
		goto Y
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cb
	if cb != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
Y:
	ab = a4
	am = a3
	cc = b + 120
	cd = 2
	goto a7
a8:
	fr = m.G18
	if r == fr {
		goto Z
	}
	fs = m.G17
	if r == fs {
		goto Z
	}
	ft = m.G5
	if r != ft {
		goto bk
	}
Z:
	fu = m.G18
	cj = base.B2i32(r == fu)
bl:
	ck = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ck {
		goto aa
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cl
	if cl != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aa:
	if cj != 0 {
		goto bm
	}
	Y = 0
	v = e
	Z = c
	goto f
bk:
	ci = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if 0 <= ci {
		cj = ci
		goto bl
	}
	L = e
	N = r
	O = c
	P = 515
	goto d
bm:
	n = *(*int32)(unsafe.Add(a, uint32(az)+20))
	if n != 0 {
		goto bn
	}
	cm = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cm + 57040
	fv = m.G11
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	fx = m.Env.PyErr_Format(m, fw, cm+62705, b+48)
	a = m.M
bo:
	p = e
	q = c
	w = 517
	goto b
bn:
	cn = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cn {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = cn + 1
bp:
	aC = 517
	ac = m.Env.PyDict_New(m)
	a = m.M
	if ac == 0 {
		G = n
		H = e
		I = c
		J = aC
		goto c
	}
	co = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[78])))
	fz = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[79])))
	fA = m.Env.PyDict_SetItem(m, ac, fy, fz)
	a = m.M
	if fA < 0 {
		goto ab
	}
	V = m.Env.PyList_New(m, int32(2))
	a = m.M
	if V == 0 {
		goto ab
	}
	cp = *(*int32)(unsafe.Add(a, uint32(V)+12))
	*(*int32)(unsafe.Add(a, uint32(cp))) = ac
	cq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cq {
		cr = cp
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cq + 1
	fB = *(*int32)(unsafe.Add(a, uint32(V)+12))
	cr = fB
bq:
	*(*int32)(unsafe.Add(a, uint32(cr)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = V
	fC = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = n
	a5 = m.Env.PyObject_VectorcallMethod(m, fD, b+120, int32(-2147483646), int32(0))
	a = m.M
	cs = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cs {
		goto ac
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ct
	if ct != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ac:
	cu = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cu {
		goto ad
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cv
	if cv != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ad:
	if a5 == 0 {
		goto bo
	}
	cw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cw {
		goto ae
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cx
	if cx != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ae:
	fE = m.G5
	if a5 == fE {
		d = c
		goto t
	}
	Y = 0
	v = a5
	Z = c
	goto f
ab:
	cy = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cy {
		G = n
		H = e
		I = c
		J = aC
		goto c
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cz
	if cz != 0 {
		G = n
		H = e
		I = c
		J = aC
		goto c
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	G = n
	H = e
	I = c
	J = aC
	goto c
aY:
	cC = m.Env.PyErr_Occurred(m)
	a = m.M
	if cC == 0 {
		goto br
	}
	fH = m.G22
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	fJ = m.Env.PyErr_GivenExceptionMatches(m, cC, fI)
	a = m.M
	if fJ == 0 {
		goto K
	}
	m.Env.PyErr_Clear(m)
	a = m.M
br:
	cD = Fn8768(m, a6)
	a = m.M
	if cD == 0 {
		goto K
	}
	B = cD
	goto L
aZ:
	fN = m.Env.PyObject_GetAttr(m, B, cE)
	a = m.M
	C = fN
	goto a0
a1:
	cG = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cG {
		goto af
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cH
	if cH != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
af:
	fP = *(*int32)(unsafe.Add(a, uint32(C)+4))
	fQ = m.G12
	if fP == fQ {
		goto bs
	}
	ao = C
	cM = -2147483647
	ad = 0
	cN = b + 124
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ad
	s = Fn8758(m, ao, cN, cM)
	a = m.M
	if ad == 0 {
		goto x
	}
	cO = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cO {
		goto x
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cP
	if cP != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
x:
	cQ = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cQ {
		goto ag
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cR
	if cR != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
ag:
	D = 0
	W = 519
	if s == D {
		g = D
		h = d
		i = W
		goto a
	}
	fR = m.G18
	if s == fR {
		goto ah
	}
	fS = m.G17
	if s == fS {
		goto ah
	}
	fT = m.G5
	if s != fT {
		goto bu
	}
ah:
	fU = m.G18
	cT = base.B2i32(s == fU)
bv:
	cU = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cU {
		goto ai
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cV
	if cV != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ai:
	if cT != 0 {
		goto aj
	}
	cW = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[69])))
	a9 = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[70])))
	fX = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	ap = m.Env.X_PyDict_GetItem_KnownHash(m, fW, a9, fX)
	a = m.M
	if ap == 0 {
		goto bw
	}
	cX = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cX {
		t = ap
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = cX + 1
	t = ap
ak:
	f1 = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[81])))
	f2 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(f2)+72))
	if c1 == 0 {
		goto bx
	}
	f3 = m.T0[c1].(func(*base.Module, int32, int32) int32)(m, t, c0)
	a = m.M
	E = f3
by:
	aD = *(*int32)(unsafe.Add(a, uint32(t)))
	if E == 0 {
		goto bz
	}
	if 1073741823 < aD {
		goto al
	}
	c2 = aD + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = c2
	if c2 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
al:
	f5 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	f6 = m.G12
	if f5 == f6 {
		goto bA
	}
	ae = 0
	aq = E
	c7 = b + 124
	c8 = -2147483647
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ae
	u = Fn8758(m, aq, c7, c8)
	a = m.M
	if ae == 0 {
		goto y
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < c9 {
		goto y
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = da
	if da != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
y:
	db = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < db {
		goto am
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dc
	if dc != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
am:
	if u != 0 {
		goto bC
	}
	g = 0
	h = d
	i = W
	goto a
bs:
	a7 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	cI = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < cI {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = cI + 1
bD:
	cJ = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < cJ {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = cJ + 1
bE:
	cK = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cK {
		goto an
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cL
	if cL != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
an:
	ao = a7
	cM = 2
	ad = a8
	cN = b + 120
	goto bt
bu:
	cS = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	fV = m.G5
	if 0 <= cS {
		cT = cS
		goto bv
	}
	L = fV
	N = s
	O = d
	P = 519
	goto d
aj:
	aE = *(*int32)(unsafe.Add(a, uint32(az)+20))
	if aE != 0 {
		goto bF
	}
	di = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = di + 57040
	gc = m.G11
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	ge = m.Env.PyErr_Format(m, gd, di+62705, b+16)
	a = m.M
	g = D
	h = d
	i = 520
	goto a
bw:
	cY = m.Env.PyErr_Occurred(m)
	a = m.M
	if cY == 0 {
		goto bG
	}
	fY = m.G22
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	f0 = m.Env.PyErr_GivenExceptionMatches(m, cY, fZ)
	a = m.M
	if f0 == 0 {
		g = D
		h = d
		i = W
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bG:
	cZ = Fn8768(m, a9)
	a = m.M
	if cZ == 0 {
		g = D
		h = d
		i = W
		goto a
	}
	t = cZ
	goto ak
bx:
	f4 = m.Env.PyObject_GetAttr(m, t, c0)
	a = m.M
	E = f4
	goto by
ao:
	dg = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dg {
		goto ap
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dh
	if dh != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ap:
	if df == 0 {
		goto aW
	}
	goto aj
bz:
	if 1073741823 < aD {
		g = D
		h = d
		i = W
		goto a
	}
	de = aD + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = de
	if de != 0 {
		g = D
		h = d
		i = W
		goto a
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	g = D
	h = d
	i = W
	goto a
bA:
	ba = *(*int32)(unsafe.Add(a, uint32(E)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(E)+12))
	c3 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < c3 {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = c3 + 1
bH:
	c4 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < c4 {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = c4 + 1
bI:
	c5 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < c5 {
		goto aq
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = c6
	if c6 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aq:
	ae = bb
	aq = ba
	c7 = b + 120
	c8 = 2
	goto bB
bC:
	f7 = m.G18
	if u == f7 {
		goto ar
	}
	f8 = m.G17
	if u == f8 {
		goto ar
	}
	f9 = m.G5
	if u != f9 {
		goto bJ
	}
ar:
	ga = m.G18
	df = base.B2i32(u == ga)
	goto ao
bJ:
	dd = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	gb = m.G5
	if 0 <= dd {
		df = dd
		goto ao
	}
	L = gb
	N = u
	O = d
	P = 519
	goto d
bF:
	gf = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[82])))
	gg = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(gg)+72))
	if dk == 0 {
		goto bK
	}
	gh = m.T0[dk].(func(*base.Module, int32, int32) int32)(m, aE, dj)
	a = m.M
	o = gh
bL:
	if o != 0 {
		goto bM
	}
	g = D
	h = d
	i = 520
	goto a
bK:
	gi = m.Env.PyObject_GetAttr(m, aE, dj)
	a = m.M
	o = gi
	goto bL
bM:
	dl = *(*int32)(unsafe.Add(a, uint32(j)+4))
	gj = m.G16
	gk = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[78])))
	if dl == gj {
		goto bN
	}
	gl = m.G35
	if dl != gl {
		goto bO
	}
bN:
	gm = Fn8924(m, j, dm)
	a = m.M
	F = gm
bP:
	dn = 520
	gp = m.G5
	if F == 0 {
		bf = gp
		bg = o
		bh = d
		bi = dn
		goto q
	}
	do = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(do)+52))
	dq = *(*int32)(unsafe.Add(a, uint32(do)+56))
	if dq == 0 {
		goto as
	}
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+4))
	if dr == 0 {
		goto as
	}
	gq = m.T0[dr].(func(*base.Module, int32, int32) int32)(m, o, F)
	a = m.M
	k = gq
at:
	gu = m.G5
	if k == 0 {
		aK = F
		aL = gu
		av = o
		aM = d
		aN = dn
		goto p
	}
	ds = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ds {
		goto au
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dt
	if dt != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
au:
	du = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < du {
		goto av
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dv
	if dv != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
av:
	dw = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dw {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = dw + 1
bQ:
	gv = *(*int32)(unsafe.Add(a, uint32(k)+4))
	gw = m.G12
	if gv == gw {
		goto bR
	}
	X = k
	aF = b + 124
	K = 0
	aG = -2147483647
z:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = K
	aH = Fn8758(m, X, aF, aG)
	a = m.M
	if K == 0 {
		goto A
	}
	dB = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dB {
		goto A
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dC
	if dC != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
A:
	dD = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dD {
		goto aw
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dE
	if dE != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aw:
	if aH != 0 {
		goto bS
	}
	g = k
	h = d
	i = 521
	goto a
bO:
	gn = m.Env.PyObject_GetItem(m, j, dm)
	a = m.M
	F = gn
	goto bP
as:
	if dp == 0 {
		goto bT
	}
	gr = *(*int32)(unsafe.Add(a, uint32(dp)+12))
	if gr != 0 {
		gs = Fn8769(m, o, F)
		a = m.M
		k = gs
		goto at
	}
bT:
	gt = Fn8770(m, o, F)
	a = m.M
	k = gt
	goto at
bR:
	ar = *(*int32)(unsafe.Add(a, uint32(k)+8))
	as = *(*int32)(unsafe.Add(a, uint32(k)+12))
	dx = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dx {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = dx + 1
bU:
	dy = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dy {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = dy + 1
bV:
	bc = 2
	bd = b + 120
	dz = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dz {
		X = ar
		aF = bd
		K = as
		aG = bc
		goto z
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dA
	if dA != 0 {
		X = ar
		aF = bd
		K = as
		aG = bc
		goto z
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	X = ar
	aF = bd
	K = as
	aG = bc
	goto z
bS:
	gx = m.G5
	dF = *(*int32)(unsafe.Add(a, uint32(gx)))
	if 1073741823 < dF {
		Y = k
		v = aH
		Z = d
		goto f
	}
	gy = m.G5
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(gy))) = dG
	if dG != 0 {
		Y = k
		v = aH
		Z = d
		goto f
	}
	gz = m.G5
	m.Env.X_Py_Dealloc(m, gz)
	a = m.M
	Y = k
	v = aH
	Z = d
	goto f
aX:
	gB = m.G26
	if be != gB {
		goto bW
	}
	gC = m.G26
	gD = *(*int32)(unsafe.Add(a, uint32(gC)+44))
	gE = m.T0[gD].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	aI = gE
ax:
	if aI != 0 {
		aa = aI
		goto s
	}
	g = 0
	h = d
	i = 523
	goto a
bW:
	gF = m.G10
	if be == gF {
		gG = m.G10
		gH = *(*int32)(unsafe.Add(a, uint32(gG)+44))
		gI = m.T0[gH].(func(*base.Module, int32) int32)(m, j)
		a = m.M
		aI = gI
		goto ax
	}
	gJ = m.G1
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[83])))
	gL = m.Env.PyObject_Format(m, j, gK)
	a = m.M
	aI = gL
	goto ax
aU:
	dK = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dK {
		goto ay
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dL
	if dL != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
ay:
	dM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dM
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = at
	gP = m.G15
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	au = Fn8758(m, gQ, b+124, -2147483647)
	a = m.M
	dN = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dN {
		goto az
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dO
	if dO != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
az:
	aJ = 523
	if au == 0 {
		g = dM
		h = d
		i = aJ
		goto a
	}
	af = 0
	Fn8800(m, au, af, af, af)
	a = m.M
	dP = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dP {
		g = af
		h = d
		i = aJ
		goto a
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dQ
	if dQ != 0 {
		g = af
		h = d
		i = aJ
		goto a
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	g = af
	h = d
	i = aJ
	goto a
}
func Fn9130(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a4, dO, b, dP, aw, ax, a5, dQ, dR, C, ao, dS, dT, dU, ap, a6 int32
	var c, a7, dV, dW, a8, dX, dY, aq, dZ, d0, d1, a9, ba, d2, f, ay int32
	var d3, R, d4, d5, az, d6, d7, d8, u, d9, ea, eb, ec, ed, aA, bb int32
	var bc, ee, S, bd, be, bf, ef, aB, eg, T, bg, bh, eh, ei, ej, bi int32
	var v, ek, bj, el, bk, em, en, w, bl, bm, eo, ep, aC, aD, bn, bo int32
	var bp, bq, U, br, H, bs, o, bt, bu, bv, bw, eq, er, es, et, bx int32
	var aE, by, bz, bA, bB, eu, ev, bC, ew, ex, bD, ey, aF, ez, V, bE int32
	var bF, eA, eB, eC, bG, eD, g, eE, W, eF, eG, aG, eH, eI, eJ, bH int32
	var x, eK, eL, eM, eN, eO, aH, bI, bJ, eP, X, bK, bL, bM, eQ, aI int32
	var eR, Y, bN, bO, eS, eT, eU, bP, bQ, eV, eW, bR, eX, eY, eZ, h int32
	var e0, Z, e1, e2, aJ, e3, e4, e5, bS, y, e6, e7, e8, e9, fa, aK int32
	var bT, bU, fb, aa, bV, bW, bX, fc, aL, fd, ab, bY, bZ, fe, ff, fg int32
	var b0, b1, fh, fi, b2, fj, fk, fl, i, fm, ac, fn, fo, aM, fp, fq int32
	var fr, b3, z, fs, ft, fu, fv, fw, aN, b4, b5, fx, ad, b6, b7, b8 int32
	var fy, aO, fz, ae, b9, ca, fA, fB, fC, cb, cc, fD, fE, cd, fF, fG int32
	var fH, j, fI, af, fJ, fK, fL, aP, fM, fN, fO, fP, fQ, fR, fS, fT int32
	var ce, cf, D, cg, ch, p, ci, fU, fV, cj, fW, fX, fY, I, fZ, f0 int32
	var aQ, aR, ck, cl, cm, cn, co, ag, J, cp, cq, cr, cs, ct, cu, cv int32
	var cw, e, f1, cx, f2, cy, f3, f4, k, aS, f5, cz, f6, cA, aT, f7 int32
	var f8, cB, f9, ga, gb, gc, cC, q, cD, cE, gd, ge, gf, gg, cF, cG int32
	var cH, cI, cJ, gh, gi, cK, gj, cL, gk, gl, aU, gm, cM, gn, gp, aV int32
	var ah, gq, gr, aW, aX, cN, cO, cP, cQ, cR, K, cS, ai, cT, cU, cV int32
	var cW, cX, cY, cZ, l, c0, gs, gt, c1, gu, gv, gw, E, c2, aj, c3 int32
	var c4, gx, gy, aY, aZ, c5, c6, c7, c8, c9, L, ak, da, db, dc, dd int32
	var de, df, dg, dh, r, di, gz, gA, dj, gB, gC, gD, N, ar, as, dk int32
	var dl, gE, gF, a0, a1, dm, dn, do, dp, dq, al, O, dr, ds, dt, du int32
	var dv, dw, dx, dy, s, t, dz, dA, at, am, au, dB, dC, F, P, Q int32
	var dD, dE, dF, A, B, G, dG, dH, dI, dJ, a2, a3, d, dK, n, av int32
	var dL, dM, dN, an int32
	var gG int64
	_, _ = dU, d1
	a4 = 0
	dO = m.G0
	b = dO - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a4
	dP = m.G1
	gG = *(*int64)(unsafe.Add(a, uint32(dP)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = gG
	if l3 == a4 {
		goto z
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aw < 0 {
		goto d
	}
	if aw == 0 {
		goto z
	}
	switch l2 {
	case 0:
		goto A
	case 1:
		goto aC
	default:
	}
aD:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	aq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aq + 83833
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aq + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aq + 125320
	dZ = m.G15
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d1 = m.Env.PyErr_Format(m, d0, aq+124861, b)
	a = m.M
d:
	dN = m.G1
	Fn8765(m, dN+83812, 3265, dN+3787)
	a = m.M
	an = 0
e:
	m.G0 = b + 64
	return an
B:
	ay = 3272
	if f == 0 {
		d = ay
		goto a
	}
	d3 = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[85])))
	d4 = m.G5
	if R != d4 {
		goto aE
	}
	d5 = m.G5
	if f != d5 {
		goto f
	}
	S = 1
g:
	bd = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bd {
		goto C
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = be
	if be != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
C:
	if S != 0 {
		goto D
	}
	bf = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[69])))
	aB = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[70])))
	eg = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	T = m.Env.X_PyDict_GetItem_KnownHash(m, ef, aB, eg)
	a = m.M
	if T == 0 {
		goto aF
	}
	bg = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bg {
		v = T
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bg + 1
	v = T
E:
	ek = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[86])))
	el = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(el)+72))
	if bk == 0 {
		goto aG
	}
	em = m.T0[bk].(func(*base.Module, int32, int32) int32)(m, v, bj)
	a = m.M
	w = em
aH:
	if w != 0 {
		goto aI
	}
	at = 0
	am = v
	au = 3272
F:
	dB = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dB {
		goto G
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dC
	if dC != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
G:
	if at == 0 {
		d = au
		goto a
	}
	F = at
	P = au
	Q = 0
h:
	dD = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dD {
		goto H
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dE
	if dE != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
H:
	dF = 0
	if Q == dF {
		d = P
		goto a
	}
	A = dF
	B = P
	G = Q
i:
	dG = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dG {
		goto I
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dH
	if dH != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
I:
	if A == 0 {
		d = B
		goto a
	}
	dI = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dI {
		d = B
		goto a
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dJ
	if dJ != 0 {
		d = B
		goto a
	}
	a2 = A
	a3 = B
J:
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
	d = a3
a:
	dK = m.G1
	Fn8765(m, dK+83812, d, dK+3787)
	a = m.M
	n = 0
c:
	av = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if av == 0 {
		an = n
		goto e
	}
	dL = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dL {
		an = n
		goto e
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dM
	if dM != 0 {
		an = n
		goto e
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	an = n
	goto e
aJ:
	d2 = m.Env.PyObject_GetItem(m, c, a8)
	a = m.M
	f = d2
	goto B
aK:
	if C == 0 {
		goto d
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a9 {
		goto d
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ba
	if ba != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto d
r:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dV = m.G16
	dW = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[78])))
	if a7 == dV {
		goto aL
	}
	dX = m.G35
	if a7 != dX {
		goto aJ
	}
aL:
	dY = Fn8924(m, c, a8)
	a = m.M
	f = dY
	goto B
z:
	if l2 != 1 {
		goto aD
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	a6 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < a6 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = a6 + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ap
	c = ap
	goto r
A:
	dQ = m.G1
	dR = Fn8903(m, l3, l1+l2<<2, b+56, b+52, l2, aw, dQ+83833)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if dR < 0 {
		goto aK
	}
	if l2 != 0 {
		c = C
		goto r
	}
	if C != 0 {
		c = C
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	ao = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ao + 83833
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ao + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ao + 125320
	dS = m.G15
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = m.Env.PyErr_Format(m, dT, ao+124861, b+32)
	a = m.M
	goto d
aC:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)))
	a5 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < a5 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = a5 + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ax
	goto A
b:
	dz = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dz {
		d = t
		goto a
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dA
	if dA == 0 {
		a2 = s
		a3 = t
		goto J
	}
	d = t
	goto a
aO:
	gE = *(*int32)(unsafe.Add(a, uint32(r)+4))
	gF = m.G12
	if gE == gF {
		goto aP
	}
	dq = b + 60
	al = r
	O = 0
	dr = -2147483647
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = O
	ds = Fn8758(m, al, dq, dr)
	a = m.M
	if O == 0 {
		goto s
	}
	dt = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dt {
		goto s
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = du
	if du != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
s:
	dv = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dv {
		goto K
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dw
	if dw != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
K:
	dx = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dx {
		goto L
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dy
	if dy != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
L:
	if ds != 0 {
		n = ds
		goto c
	}
	d = 3273
	goto a
M:
	dk = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dk {
		d = as
		goto a
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dl
	if dl != 0 {
		d = as
		goto a
	}
	a2 = ar
	a3 = as
	goto J
t:
	di = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gz = m.G16
	gA = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[87])))
	if di == gz {
		goto aR
	}
	gB = m.G35
	if di != gB {
		goto aS
	}
aR:
	gC = Fn8924(m, c, dj)
	a = m.M
	N = gC
aT:
	if N != 0 {
		goto aO
	}
	ar = r
	as = 3273
	goto M
N:
	if g != 0 {
		goto aU
	}
	d = 3274
	goto a
aV:
	eD = m.Env.PyObject_GetItem(m, c, bC)
	a = m.M
	g = eD
	goto N
D:
	bD = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[69])))
	aF = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[76])))
	ez = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, ey, aF, ez)
	a = m.M
	if V == 0 {
		goto aW
	}
	bE = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bE {
		r = V
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bE + 1
	r = V
	goto t
O:
	bz = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bz {
		goto P
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bA
	if bA != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
P:
	if by != 0 {
		goto D
	}
	bB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eu = m.G16
	ev = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[78])))
	if bB == eu {
		goto aX
	}
	ew = m.G35
	if bB != ew {
		goto aV
	}
aX:
	ex = Fn8924(m, c, bC)
	a = m.M
	g = ex
	goto N
u:
	s = aE
	t = 3272
	goto b
aY:
	ee = m.Env.PyUnicode_Equal(m, f, R)
	a = m.M
	S = base.B2i32(ee != 0)
	goto g
f:
	u = m.Env.PyObject_RichCompare(m, f, R, int32(2))
	a = m.M
	if u == 0 {
		aE = f
		goto u
	}
	d9 = m.G18
	if u == d9 {
		goto Q
	}
	ea = m.G17
	if u == ea {
		goto Q
	}
	eb = m.G5
	if u != eb {
		goto aZ
	}
Q:
	ec = m.G18
	aA = base.B2i32(u == ec)
a0:
	bb = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bb {
		goto R
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bc
	if bc != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
R:
	if 0 <= aA {
		S = aA
		goto g
	}
	aE = f
	goto u
aE:
	az = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d6 = m.G10
	if az == d6 {
		goto f
	}
	d7 = m.G26
	if az != d7 {
		goto a1
	}
	if f != R {
		goto f
	}
	S = 1
	goto g
a1:
	d8 = m.G27
	if az != d8 {
		goto f
	}
	if f != R {
		goto aY
	}
	S = 1
	goto g
aZ:
	ed = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	aA = ed
	goto a0
aF:
	bh = m.Env.PyErr_Occurred(m)
	a = m.M
	if bh == 0 {
		goto a2
	}
	eh = m.G22
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = m.Env.PyErr_GivenExceptionMatches(m, bh, ei)
	a = m.M
	if ej == 0 {
		d = ay
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a2:
	bi = Fn8768(m, aB)
	a = m.M
	if bi == 0 {
		d = ay
		goto a
	}
	v = bi
	goto E
aG:
	en = m.Env.PyObject_GetAttr(m, v, bj)
	a = m.M
	w = en
	goto aH
aI:
	bl = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bl {
		goto S
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bm
	if bm != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
S:
	eo = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ep = m.G12
	if eo == ep {
		goto a3
	}
	U = w
	br = b + 60
	H = 0
	bs = -2147483647
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = H
	o = Fn8758(m, U, br, bs)
	a = m.M
	if H == 0 {
		goto v
	}
	bt = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bt {
		goto v
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bu
	if bu != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
v:
	bv = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bv {
		goto T
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bw
	if bw != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
T:
	if o != 0 {
		goto a5
	}
	d = 3272
	goto a
a3:
	aC = *(*int32)(unsafe.Add(a, uint32(w)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(w)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bn {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bn + 1
a6:
	bo = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bo {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bo + 1
a7:
	bp = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bp {
		goto U
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bq
	if bq != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
U:
	U = aC
	br = b + 56
	H = aD
	bs = 2
	goto a4
a5:
	eq = m.G18
	if o == eq {
		goto V
	}
	er = m.G17
	if o == er {
		goto V
	}
	es = m.G5
	if o != es {
		goto a8
	}
V:
	et = m.G18
	by = base.B2i32(o == et)
	goto O
a8:
	bx = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if 0 <= bx {
		by = bx
		goto O
	}
	aE = o
	goto u
aW:
	bF = m.Env.PyErr_Occurred(m)
	a = m.M
	if bF == 0 {
		goto W
	}
	eA = m.G22
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = m.Env.PyErr_GivenExceptionMatches(m, bF, eB)
	a = m.M
	if eC != 0 {
		goto a9
	}
	d = 3273
	goto a
W:
	bG = Fn8768(m, aF)
	a = m.M
	if bG != 0 {
		r = bG
		goto t
	}
	d = 3273
	goto a
a9:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto W
aU:
	eE = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[88])))
	eF = m.G5
	if W != eF {
		goto ba
	}
	eG = m.G5
	if g != eG {
		goto j
	}
	X = 1
k:
	bK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bK {
		goto X
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bL
	if bL != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
X:
	if X == 0 {
		goto bb
	}
	bM = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[69])))
	aI = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[76])))
	eR = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, eQ, aI, eR)
	a = m.M
	if Y == 0 {
		goto bc
	}
	bN = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bN {
		l = Y
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bN + 1
	l = Y
Y:
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gs = m.G16
	gt = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[89])))
	if c0 == gs {
		goto bd
	}
	gu = m.G35
	if c0 != gu {
		goto be
	}
bd:
	gv = Fn8924(m, c, c1)
	a = m.M
	E = gv
bf:
	c2 = 3275
	if E != 0 {
		goto bg
	}
	at = 0
	am = l
	au = c2
	goto F
bh:
	eP = m.Env.PyUnicode_Equal(m, g, W)
	a = m.M
	X = base.B2i32(eP != 0)
	goto k
j:
	bH = 3274
	x = m.Env.PyObject_RichCompare(m, g, W, int32(2))
	a = m.M
	if x == 0 {
		s = g
		t = bH
		goto b
	}
	eK = m.G18
	if x == eK {
		goto Z
	}
	eL = m.G17
	if x == eL {
		goto Z
	}
	eM = m.G5
	if x != eM {
		goto bi
	}
Z:
	eN = m.G18
	aH = base.B2i32(x == eN)
bj:
	bI = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bI {
		goto aa
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bJ
	if bJ != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aa:
	if aH < 0 {
		s = g
		t = bH
		goto b
	}
	X = aH
	goto k
ba:
	aG = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eH = m.G10
	if aG == eH {
		goto j
	}
	eI = m.G26
	if aG != eI {
		goto bk
	}
	if g != W {
		goto j
	}
	X = 1
	goto k
bk:
	eJ = m.G27
	if aG != eJ {
		goto j
	}
	if g != W {
		goto bh
	}
	X = 1
	goto k
bi:
	eO = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	aH = eO
	goto bj
bb:
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eV = m.G16
	eW = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[78])))
	if bQ == eV {
		goto bl
	}
	eX = m.G35
	if bQ != eX {
		goto bm
	}
bl:
	eY = Fn8924(m, c, bR)
	a = m.M
	h = eY
bn:
	if h != 0 {
		goto bo
	}
	d = 3276
	goto a
bc:
	bO = m.Env.PyErr_Occurred(m)
	a = m.M
	if bO == 0 {
		goto ab
	}
	eS = m.G22
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	eU = m.Env.PyErr_GivenExceptionMatches(m, bO, eT)
	a = m.M
	if eU != 0 {
		goto bp
	}
	d = 3275
	goto a
ab:
	bP = Fn8768(m, aI)
	a = m.M
	if bP != 0 {
		l = bP
		goto Y
	}
	d = 3275
	goto a
bp:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ab
bm:
	eZ = m.Env.PyObject_GetItem(m, c, bR)
	a = m.M
	h = eZ
	goto bn
bo:
	e0 = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[90])))
	e1 = m.G5
	if Z != e1 {
		goto bq
	}
	e2 = m.G5
	if h != e2 {
		goto l
	}
	aa = 1
m:
	bV = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bV {
		goto ac
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bW
	if bW != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ac:
	if aa == 0 {
		goto br
	}
	bX = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[69])))
	aL = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[76])))
	fd = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, fc, aL, fd)
	a = m.M
	if ab == 0 {
		goto bs
	}
	bY = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bY {
		e = ab
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bY + 1
	e = ab
ad:
	f1 = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[74])))
	f2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(f2)+72))
	if cy == 0 {
		goto bt
	}
	f3 = m.T0[cy].(func(*base.Module, int32, int32) int32)(m, c, cx)
	a = m.M
	k = f3
bu:
	aS = 0
	if k != 0 {
		goto bv
	}
	A = aS
	B = 3278
	G = e
	goto i
bw:
	fb = m.Env.PyUnicode_Equal(m, h, Z)
	a = m.M
	aa = base.B2i32(fb != 0)
	goto m
l:
	bS = 3276
	y = m.Env.PyObject_RichCompare(m, h, Z, int32(2))
	a = m.M
	if y == 0 {
		s = h
		t = bS
		goto b
	}
	e6 = m.G18
	if y == e6 {
		goto ae
	}
	e7 = m.G17
	if y == e7 {
		goto ae
	}
	e8 = m.G5
	if y != e8 {
		goto bx
	}
ae:
	e9 = m.G18
	aK = base.B2i32(y == e9)
by:
	bT = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bT {
		goto af
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bU
	if bU != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
af:
	if aK < 0 {
		s = h
		t = bS
		goto b
	}
	aa = aK
	goto m
bq:
	aJ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	e3 = m.G10
	if aJ == e3 {
		goto l
	}
	e4 = m.G26
	if aJ != e4 {
		goto bz
	}
	if h != Z {
		goto l
	}
	aa = 1
	goto m
bz:
	e5 = m.G27
	if aJ != e5 {
		goto l
	}
	if h != Z {
		goto bw
	}
	aa = 1
	goto m
bx:
	fa = m.Env.PyObject_IsTrue(m, y)
	a = m.M
	aK = fa
	goto by
br:
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fh = m.G16
	fi = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[78])))
	if b1 == fh {
		goto bA
	}
	fj = m.G35
	if b1 != fj {
		goto bB
	}
bA:
	fk = Fn8924(m, c, b2)
	a = m.M
	i = fk
bC:
	if i != 0 {
		goto bD
	}
	d = 3279
	goto a
bs:
	bZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bZ == 0 {
		goto ag
	}
	fe = m.G22
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	fg = m.Env.PyErr_GivenExceptionMatches(m, bZ, ff)
	a = m.M
	if fg != 0 {
		goto bE
	}
	d = 3278
	goto a
ag:
	b0 = Fn8768(m, aL)
	a = m.M
	if b0 != 0 {
		e = b0
		goto ad
	}
	d = 3278
	goto a
bE:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ag
bB:
	fl = m.Env.PyObject_GetItem(m, c, b2)
	a = m.M
	i = fl
	goto bC
bD:
	fm = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[91])))
	fn = m.G5
	if ac != fn {
		goto bF
	}
	fo = m.G5
	if i != fo {
		goto n
	}
	ad = 1
o:
	b6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b6 {
		goto ah
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b7
	if b7 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ah:
	if ad == 0 {
		goto bG
	}
	b8 = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[69])))
	aO = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[76])))
	fz = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	ae = m.Env.X_PyDict_GetItem_KnownHash(m, fy, aO, fz)
	a = m.M
	if ae == 0 {
		goto bH
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < b9 {
		p = ae
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = b9 + 1
	p = ae
ai:
	ci = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fU = m.G16
	fV = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[92])))
	if ci == fU {
		goto bI
	}
	fW = m.G35
	if ci != fW {
		goto bJ
	}
bI:
	fX = Fn8924(m, c, cj)
	a = m.M
	I = fX
bK:
	if I != 0 {
		goto bL
	}
	ar = p
	as = 3280
	goto M
bM:
	fx = m.Env.PyUnicode_Equal(m, i, ac)
	a = m.M
	ad = base.B2i32(fx != 0)
	goto o
n:
	b3 = 3279
	z = m.Env.PyObject_RichCompare(m, i, ac, int32(2))
	a = m.M
	if z == 0 {
		s = i
		t = b3
		goto b
	}
	fs = m.G18
	if z == fs {
		goto aj
	}
	ft = m.G17
	if z == ft {
		goto aj
	}
	fu = m.G5
	if z != fu {
		goto bN
	}
aj:
	fv = m.G18
	aN = base.B2i32(z == fv)
bO:
	b4 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < b4 {
		goto ak
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = b5
	if b5 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ak:
	if aN < 0 {
		s = i
		t = b3
		goto b
	}
	ad = aN
	goto o
bF:
	aM = *(*int32)(unsafe.Add(a, uint32(i)+4))
	fp = m.G10
	if aM == fp {
		goto n
	}
	fq = m.G26
	if aM != fq {
		goto bP
	}
	if i != ac {
		goto n
	}
	ad = 1
	goto o
bP:
	fr = m.G27
	if aM != fr {
		goto n
	}
	if i != ac {
		goto bM
	}
	ad = 1
	goto o
bN:
	fw = m.Env.PyObject_IsTrue(m, z)
	a = m.M
	aN = fw
	goto bO
bG:
	cc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fD = m.G16
	fE = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[78])))
	if cc == fD {
		goto bQ
	}
	fF = m.G35
	if cc != fF {
		goto bR
	}
bQ:
	fG = Fn8924(m, c, cd)
	a = m.M
	j = fG
bS:
	if j != 0 {
		goto bT
	}
	d = 3281
	goto a
bH:
	ca = m.Env.PyErr_Occurred(m)
	a = m.M
	if ca == 0 {
		goto al
	}
	fA = m.G22
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	fC = m.Env.PyErr_GivenExceptionMatches(m, ca, fB)
	a = m.M
	if fC != 0 {
		goto bU
	}
	d = 3280
	goto a
al:
	cb = Fn8768(m, aO)
	a = m.M
	if cb != 0 {
		p = cb
		goto ai
	}
	d = 3280
	goto a
bU:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto al
bR:
	fH = m.Env.PyObject_GetItem(m, c, cd)
	a = m.M
	j = fH
	goto bS
bT:
	fI = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[93])))
	fJ = m.G5
	if af != fJ {
		goto bV
	}
	fK = m.G5
	fL = m.G18
	if j != fK {
		goto p
	}
	D = fL
q:
	cg = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cg {
		n = D
		goto c
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ch
	if ch != 0 {
		n = D
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	n = D
	goto c
p:
	cf = m.Env.PyObject_RichCompare(m, j, af, int32(2))
	a = m.M
	if cf != 0 {
		D = cf
		goto q
	}
	s = j
	t = 3281
	goto b
bV:
	aP = *(*int32)(unsafe.Add(a, uint32(j)+4))
	fM = m.G10
	if aP == fM {
		goto p
	}
	fN = m.G26
	if aP != fN {
		goto bW
	}
	fO = m.G18
	if j == af {
		D = fO
		goto q
	}
	goto p
bW:
	fP = m.G27
	if aP != fP {
		goto p
	}
	fQ = m.G18
	if j == af {
		D = fQ
		goto q
	}
	fR = m.G17
	fS = m.G18
	fT = m.Env.PyUnicode_Equal(m, j, af)
	a = m.M
	if fT != 0 {
		goto bX
	}
	ce = fR
bY:
	D = ce
	goto q
bX:
	ce = fS
	goto bY
bJ:
	fY = m.Env.PyObject_GetItem(m, c, cj)
	a = m.M
	I = fY
	goto bK
bL:
	fZ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	f0 = m.G12
	if fZ == f0 {
		goto bZ
	}
	co = b + 60
	ag = p
	J = 0
	cp = -2147483647
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = J
	cq = Fn8758(m, ag, co, cp)
	a = m.M
	if J == 0 {
		goto w
	}
	cr = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cr {
		goto w
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cs
	if cs != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
w:
	ct = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ct {
		goto am
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cu
	if cu != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
am:
	cv = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cv {
		goto an
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cw
	if cw != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
an:
	if cq != 0 {
		n = cq
		goto c
	}
	d = 3280
	goto a
bZ:
	aQ = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(p)+12))
	ck = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ck {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = ck + 1
b1:
	cl = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < cl {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = cl + 1
b2:
	cm = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cm {
		goto ao
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cn
	if cn != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ao:
	co = b + 56
	ag = aQ
	J = aR
	cp = 2
	goto b0
bt:
	f4 = m.Env.PyObject_GetAttr(m, c, cx)
	a = m.M
	k = f4
	goto bu
bv:
	f5 = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[94])))
	f6 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(f6)+64))
	if cA == 0 {
		goto b3
	}
	aT = 3278
	f7 = m.G1
	f8 = m.Env.Py_EnterRecursiveCall(m, f7+12782)
	a = m.M
	if f8 != 0 {
		F = k
		P = aT
		Q = e
		goto h
	}
	cB = m.T0[cA].(func(*base.Module, int32, int32, int32) int32)(m, k, cz, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cB != 0 {
		q = cB
		goto ap
	}
	f9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f9 != 0 {
		F = k
		P = aT
		Q = e
		goto h
	}
	ga = m.G1
	gb = m.G20
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	m.Env.PyErr_SetString(m, gc, ga+51519)
	a = m.M
	F = k
	P = aT
	Q = e
	goto h
ap:
	cD = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cD {
		goto aq
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cE
	if cE != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aq:
	gd = m.G18
	if q == gd {
		goto ar
	}
	ge = m.G17
	if q == ge {
		goto ar
	}
	gf = m.G5
	if q != gf {
		goto b4
	}
ar:
	gg = m.G18
	cG = base.B2i32(q == gg)
b5:
	cH = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cH {
		goto as
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cI
	if cI != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
as:
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gh = m.G35
	gi = m.G16
	cK = base.B2i32(cJ == gi) | base.B2i32(cJ == gh)
	if cG == 0 {
		goto b6
	}
	gj = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[95])))
	if cK == 0 {
		goto b7
	}
	gk = Fn8924(m, c, cL)
	a = m.M
	aU = gk
b8:
	if aU != 0 {
		ah = aU
		goto at
	}
	A = aS
	B = 3278
	G = e
	goto i
b3:
	cC = m.Env.PyObject_Call(m, k, cz, int32(0))
	a = m.M
	if cC != 0 {
		q = cC
		goto ap
	}
	F = k
	P = 3278
	Q = e
	goto h
b4:
	cF = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if 0 <= cF {
		cG = cF
		goto b5
	}
	A = q
	B = 3278
	G = e
	goto i
at:
	gq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gr = m.G12
	if gq == gr {
		goto b9
	}
	cR = b + 60
	K = 0
	cS = -2147483647
	ai = e
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = K
	cT = Fn8758(m, ai, cR, cS)
	a = m.M
	if K == 0 {
		goto x
	}
	cU = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cU {
		goto x
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cV
	if cV != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
x:
	cW = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cW {
		goto au
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cX
	if cX != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
au:
	cY = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cY {
		goto av
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cZ
	if cZ != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
av:
	if cT != 0 {
		n = cT
		goto c
	}
	d = 3278
	goto a
b6:
	gm = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[96])))
	if cK == 0 {
		goto cb
	}
	gn = Fn8924(m, c, cM)
	a = m.M
	aV = gn
cc:
	if aV != 0 {
		ah = aV
		goto at
	}
	A = aS
	B = 3278
	G = e
	goto i
b7:
	gl = m.Env.PyObject_GetItem(m, c, cL)
	a = m.M
	aU = gl
	goto b8
cb:
	gp = m.Env.PyObject_GetItem(m, c, cM)
	a = m.M
	aV = gp
	goto cc
b9:
	aW = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cN = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < cN {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = cN + 1
cd:
	cO = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < cO {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = cO + 1
ce:
	cP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cP {
		goto aw
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cQ
	if cQ != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aw:
	cR = b + 56
	K = aX
	cS = 2
	ai = aW
	goto ca
be:
	gw = m.Env.PyObject_GetItem(m, c, c1)
	a = m.M
	E = gw
	goto bf
bg:
	aj = Fn8897(m, E, -1, 1)
	a = m.M
	if aj == 0 {
		at = E
		am = l
		au = c2
		goto F
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < c3 {
		goto ax
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = c4
	if c4 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ax:
	gx = *(*int32)(unsafe.Add(a, uint32(l)+4))
	gy = m.G12
	if gx == gy {
		goto cf
	}
	c9 = b + 60
	L = 0
	ak = l
	da = -2147483647
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = L
	db = Fn8758(m, ak, c9, da)
	a = m.M
	if L == 0 {
		goto y
	}
	dc = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dc {
		goto y
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dd
	if dd != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
y:
	de = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < de {
		goto ay
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = df
	if df != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ay:
	dg = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dg {
		goto az
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dh
	if dh != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
az:
	if db != 0 {
		n = db
		goto c
	}
	d = 3275
	goto a
cf:
	aY = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(l)+12))
	c5 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < c5 {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = c5 + 1
ch:
	c6 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < c6 {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = c6 + 1
ci:
	c7 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < c7 {
		goto aA
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = c8
	if c8 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aA:
	c9 = b + 56
	L = aZ
	ak = aY
	da = 2
	goto cg
aS:
	gD = m.Env.PyObject_GetItem(m, c, dj)
	a = m.M
	N = gD
	goto aT
aP:
	a0 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	dm = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < dm {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = dm + 1
cj:
	dn = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < dn {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = dn + 1
ck:
	do = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < do {
		goto aB
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dp
	if dp != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aB:
	dq = b + 56
	al = a0
	O = a1
	dr = 2
	goto aQ
}
func Fn10441(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c1, f0, b, f1, cd, ce, c2, f2, f3, D, bl, f4, f5, f6, bm, c3 int32
	var f, f7, c4, f8, c5, f9, bn, ga, gb, gc, c6, c7, gd, w, c8, ge int32
	var c9, gf, da, gg, gh, aa, x, db, dc, dd, de, gi, bo, gj, gk, E int32
	var df, gl, gm, g, dg, dh, di, dj, dk, dl, gn, gp, dm, dn, bp, do int32
	var gq, cf, bq, dp, gr, dq, cg, dr, ds, aD, gs, gt, gu, gv, ch, dt int32
	var du, dv, gw, gx, gy, br, dw, bs, dx, ci, dy, dz, dA, cj, dB, aE int32
	var aF, aG, dC, dD, l, dE, dF, gz, gA, bt, ab, dG, gB, ac, gC, aH int32
	var dH, gD, gE, aI, dI, dJ, dK, dL, dM, dN, s, t, e, dO, gF, gG int32
	var dP, ck, dQ, dR, dS, gH, gI, gJ, gK, gL, gM, gN, gO, aJ, gP, gQ int32
	var F, dT, gR, gS, d, dU, dV, dW, dX, dY, gT, gU, dZ, d0, bu, d1 int32
	var gV, cl, bv, d2, gW, cm, bw, d3, gX, d4, cn, d5, d6, aK, gY, gZ int32
	var g0, g1, co, d7, d8, d9, g2, g3, g4, bx, ea, by, eb, bz, ec, cp int32
	var ed, ee, ef, eg, cq, eh, aL, aM, aN, aO, ei, ej, i, ek, el, g5 int32
	var g6, aP, ad, cr, g7, em, G, g8, ae, g9, aQ, en, ha, hb, bA, eo int32
	var ep, eq, er, es, et, eu, j, k, h, c, ev, hc, hd, ew, cs, ex int32
	var ey, ez, he, hf, hg, hh, hi, hj, hk, hl, aR, H, hm, hn, n, eA int32
	var eB, ho, hp, q, eC, eD, hq, hr, r, y, eE, hs, ct, eF, ht, hu int32
	var eG, hv, cu, hw, eH, cv, hx, hy, cw, eI, hz, hA, hB, hC, eJ, eK int32
	var o, eL, eM, cx, hD, eN, eO, hE, hF, hG, hH, hI, hJ, hK, hL, hM int32
	var hN, hO, bB, hP, bC, cy, eP, u, cz, cA, hQ, hR, eQ, eR, eS, hS int32
	var hT, hU, hV, bD, bE, bF, bG, eT, eU, eV, eW, eX, eY, eZ, e0, e1 int32
	var e2, e3, bH, bI, bJ, bK, bL, bM, e4, e5, hW, hX, hY, hZ, h0, cB int32
	var cC, bN, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj int32
	var I, h1, h2, v, fk, fl, h3, h4, z, cD, h5, h6, B, fm, fn, fo int32
	var bO, cE, h7, fp, h8, fq, fr, bP, h9, ia, ib, cF, cG, cH, fs, ft int32
	var bQ, fu, fv, fw, fx, fy, fz, cI, cJ, cK, fA, fB, ic, id, ie, ig int32
	var ih, cL, cM, J, cN, cO, cP, bR, bS, bT, bU, bV, p, A, K, L int32
	var N, O, P, Q, R, S, T, U, fC, fD, cQ, cR, cS, cT, cU, cV int32
	var cW, cX, cY, cZ, af, ag, ah, ai, aj, ak, al, am, an, ao, fE, fF int32
	var aS, aT, aU, aV, aW, aX, aY, aZ, a0, ap, aq, ar, as, at, au, av int32
	var aw, ax, fG, fH, a1, a2, a3, a4, a5, a6, a7, a8, bW, bX, bY, bZ int32
	var b0, b1, b2, b3, fI, fJ, a9, ba, bb, bc, bd, be, bf, b4, b5, b6 int32
	var b7, b8, b9, ca, fK, fL, bg, cb, bh, bi, bj, V, fM, fN, fO, c0 int32
	var ay, az, aA, aB, aC, fP, fQ, W, X, Y, Z, fR, fS, fT, fU, fV int32
	var fW, C, cc, fX, fY, fZ, bk int32
	var ii int64
	var ij, ik float64
	_, _, _, _, _, _, _, _ = f6, gc, gv, gy, g1, g4, h0, ih
	c1 = 0
	f0 = m.G0
	b = f0 - 208
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = c1
	f1 = m.G1
	ii = *(*int64)(unsafe.Add(a, uint32(f1)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ii
	if l3 == c1 {
		goto B
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cd < 0 {
		goto a
	}
	if cd == 0 {
		goto B
	}
	switch l2 {
	case 0:
		goto C
	case 1:
		goto aq
	default:
	}
ar:
	*(*int32)(unsafe.Add(a, uint32(b+112))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 1
	bn = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bn + 51158
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bn + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bn + 125320
	ga = m.G15
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	gc = m.Env.PyErr_Format(m, gb, bn+124861, b+96)
	a = m.M
a:
	fZ = m.G1
	Fn10282(m, fZ+51134, 153, fZ+2765)
	a = m.M
	bk = 0
c:
	m.G0 = b + 208
	return bk
D:
	if w != 0 {
		goto as
	}
	c8 = m.G1
	Fn10282(m, c8+51134, 157, c8+2765)
	a = m.M
	C = 0
d:
	cc = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if cc == 0 {
		bk = C
		goto c
	}
	fX = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < fX {
		bk = C
		goto c
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = fY
	if fY != 0 {
		bk = C
		goto c
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
	bk = C
	goto c
at:
	gd = m.Env.PyObject_GetAttr(m, f, c4)
	a = m.M
	w = gd
	goto D
au:
	if D == 0 {
		goto a
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < c6 {
		goto a
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = c7
	if c7 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto a
j:
	f7 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[98])))
	f8 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(f8)+72))
	if c5 == 0 {
		goto at
	}
	f9 = m.T0[c5].(func(*base.Module, int32, int32) int32)(m, f, c4)
	a = m.M
	w = f9
	goto D
B:
	if l2 != 1 {
		goto ar
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < c3 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = c3 + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bm
	f = bm
	goto j
C:
	f2 = m.G1
	f3 = Fn10416(m, l3, l1+l2<<2, b+160, b+156, l2, cd, f2+51158)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if f3 < 0 {
		goto au
	}
	if l2 != 0 {
		f = D
		goto j
	}
	if D != 0 {
		f = D
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+144))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 1
	bl = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bl + 51158
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bl + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bl + 125320
	f4 = m.G15
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	f6 = m.Env.PyErr_Format(m, f5, bl+124861, b+128)
	a = m.M
	goto a
aq:
	ce = *(*int32)(unsafe.Add(a, uint32(l1)))
	c2 = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < c2 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = c2 + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ce
	goto C
as:
	ge = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[99])))
	gf = *(*int32)(unsafe.Add(a, uint32(w)+4))
	da = *(*int32)(unsafe.Add(a, uint32(gf)+72))
	if da == 0 {
		goto ax
	}
	gg = m.T0[da].(func(*base.Module, int32, int32) int32)(m, w, c9)
	a = m.M
	aa = gg
ay:
	if aa != 0 {
		goto az
	}
	x = 0
	A = w
	K = x
	L = x
	N = x
	O = 157
	P = x
	Q = x
	R = x
	S = x
	T = x
	U = x
b:
	fC = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fC {
		goto E
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fD
	if fD != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
E:
	cQ = K
	cR = L
	cS = N
	cT = R
	cU = U
	cV = O
	cW = P
	cX = S
	cY = Q
	cZ = T
aA:
	if cQ == 0 {
		aS = cR
		aT = cS
		aU = cT
		aV = cU
		aW = cV
		aX = cW
		aY = cX
		aZ = cY
		a0 = cZ
		goto k
	}
	af = cQ
	ag = cR
	ah = cS
	ai = cT
	aj = cU
	ak = cV
	al = cW
	am = cX
	an = cY
	ao = cZ
l:
	fE = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < fE {
		aS = ag
		aT = ah
		aU = ai
		aV = aj
		aW = ak
		aX = al
		aY = am
		aZ = an
		a0 = ao
		goto k
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = fF
	if fF != 0 {
		aS = ag
		aT = ah
		aU = ai
		aV = aj
		aW = ak
		aX = al
		aY = am
		aZ = an
		a0 = ao
		goto k
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	aS = ag
	aT = ah
	aU = ai
	aV = aj
	aW = ak
	aX = al
	aY = am
	aZ = an
	a0 = ao
k:
	if aS == 0 {
		a1 = aT
		a2 = aU
		a3 = aV
		a4 = aW
		a5 = aX
		a6 = aY
		a7 = aZ
		a8 = a0
		goto m
	}
	ap = aS
	aq = aT
	ar = aU
	as = aV
	at = aW
	au = aX
	av = aY
	aw = aZ
	ax = a0
n:
	fG = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fG {
		a1 = aq
		a2 = ar
		a3 = as
		a4 = at
		a5 = au
		a6 = av
		a7 = aw
		a8 = ax
		goto m
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fH
	if fH != 0 {
		a1 = aq
		a2 = ar
		a3 = as
		a4 = at
		a5 = au
		a6 = av
		a7 = aw
		a8 = ax
		goto m
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	a1 = aq
	a2 = ar
	a3 = as
	a4 = at
	a5 = au
	a6 = av
	a7 = aw
	a8 = ax
m:
	if a1 == 0 {
		a9 = a2
		ba = a3
		bb = a4
		bc = a5
		bd = a6
		be = a7
		bf = a8
		goto o
	}
	bW = a1
	bX = a2
	bY = a3
	bZ = a4
	b0 = a5
	b1 = a6
	b2 = a7
	b3 = a8
aB:
	fI = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < fI {
		a9 = bX
		ba = bY
		bb = bZ
		bc = b0
		bd = b1
		be = b2
		bf = b3
		goto o
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = fJ
	if fJ != 0 {
		a9 = bX
		ba = bY
		bb = bZ
		bc = b0
		bd = b1
		be = b2
		bf = b3
		goto o
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
	a9 = bX
	ba = bY
	bb = bZ
	bc = b0
	bd = b1
	be = b2
	bf = b3
o:
	if ba == 0 {
		bg = a9
		cb = bb
		bh = bc
		bi = bd
		bj = be
		V = bf
		goto p
	}
	b4 = a9
	b5 = ba
	b6 = bb
	b7 = bc
	b8 = bd
	b9 = be
	ca = bf
aC:
	fK = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < fK {
		bg = b4
		cb = b6
		bh = b7
		bi = b8
		bj = b9
		V = ca
		goto p
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = fL
	if fL != 0 {
		bg = b4
		cb = b6
		bh = b7
		bi = b8
		bj = b9
		V = ca
		goto p
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
	bg = b4
	cb = b6
	bh = b7
	bi = b8
	bj = b9
	V = ca
p:
	if V == 0 {
		goto q
	}
	fM = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fM {
		goto q
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fN
	if fN != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
q:
	fO = m.G1
	Fn10282(m, fO+51134, cb, fO+2765)
	a = m.M
	c0 = 0
	if bh == c0 {
		W = bg
		X = c0
		Y = bi
		Z = bj
		goto r
	}
	ay = bg
	az = c0
	aA = bh
	aB = bi
	aC = bj
s:
	fP = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < fP {
		W = ay
		X = az
		Y = aB
		Z = aC
		goto r
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = fQ
	if fQ != 0 {
		W = ay
		X = az
		Y = aB
		Z = aC
		goto r
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	W = ay
	X = az
	Y = aB
	Z = aC
r:
	if Z == 0 {
		goto t
	}
	fR = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fR {
		goto t
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fS
	if fS != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
t:
	if W == 0 {
		goto u
	}
	fT = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fT {
		goto u
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fU
	if fU != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
u:
	if Y == 0 {
		C = X
		goto d
	}
	fV = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fV {
		C = X
		goto d
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fW
	if fW != 0 {
		C = X
		goto d
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	C = X
	goto d
ax:
	gh = m.Env.PyObject_GetAttr(m, w, c9)
	a = m.M
	aa = gh
	goto ay
az:
	db = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < db {
		goto F
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dc
	if dc != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
F:
	dd = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dd {
		goto G
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = de
	if de != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
G:
	gi = m.G5
	bo = *(*int32)(unsafe.Add(a, uint32(f)))
	if aa != gi {
		goto aD
	}
	if 1073741823 < bo {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bo + 1
aE:
	gj = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gj
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = f
	gk = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[100])))
	if E != 0 {
		goto aF
	}
	dk = f
aG:
	cN = dk
	cO = 158
H:
	cP = 0
	bR = cN
	bS = cP
	bT = cP
	bU = cP
	bV = cO
I:
	p = 0
	if bR == p {
		cQ = bS
		cR = bT
		cS = bU
		cT = p
		cU = p
		cV = bV
		cW = p
		cX = p
		cY = p
		cZ = p
		goto aA
	}
	A = bR
	K = bS
	L = bT
	N = bU
	O = bV
	P = p
	Q = p
	R = p
	S = p
	T = p
	U = p
	goto b
v:
	J = 0
	af = g
	ag = J
	ah = cL
	ai = J
	aj = J
	ak = cM
	al = J
	am = J
	an = J
	ao = J
	goto l
w:
	fA = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fA {
		goto J
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fB
	if fB != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
J:
	ic = Fn10292(m)
	a = m.M
	if ic != 0 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cK
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cJ
	id = m.G1
	ie = m.G9
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	ih = m.Env.PyErr_Format(m, ig, id+53039, b+32)
	a = m.M
aH:
	bR = cI
	bS = 0
	bT = ab
	bU = 0
	bV = 158
	goto I
x:
	h1 = m.G1
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[103])))
	v = m.Env.PyObject_Format(m, I, h2)
	a = m.M
	if v != 0 {
		goto aI
	}
	fm = I
	fn = 0
	fo = 159
aJ:
	bO = 0
	af = fm
	ag = bO
	ah = fn
	ai = t
	aj = bO
	ak = fo
	al = e
	am = bO
	an = s
	ao = bO
	goto l
K:
	fj = m.G1
	Fn10282(m, fj+51134, fe, fj+2765)
	a = m.M
	ay = ff
	az = 0
	aA = fg
	aB = fh
	aC = fi
	goto s
aD:
	if 1073741823 < bo {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bo + 1
aK:
	gP = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gP
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = f
	gQ = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[100])))
	if F != 0 {
		goto aL
	}
	cN = f
	cO = 161
	goto H
aM:
	dl = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gn = m.G13
	if dl == gn {
		goto aN
	}
	gp = m.G14
	if dl != gp {
		goto aO
	}
	dm = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if dm != 3 {
		aD = dm
		goto L
	}
	dn = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(dn)))
	do = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < do {
		cf = dn
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = do + 1
	gq = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cf = gq
aP:
	bq = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < dp {
		dq = cf
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = dp + 1
	gr = *(*int32)(unsafe.Add(a, uint32(g)+12))
	dq = gr
aQ:
	cg = *(*int32)(unsafe.Add(a, uint32(dq)+8))
	dr = *(*int32)(unsafe.Add(a, uint32(cg)))
	if dr <= 1073741823 {
		dz = bq
		dA = dr
		cj = cg
		dB = bp
		goto M
	}
	aE = bq
	aF = cg
	aG = bp
N:
	dC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dC {
		s = aE
		t = aF
		e = aG
		goto e
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dD
	if dD == 0 {
		dK = aE
		dL = g
		dM = aF
		dN = aG
		goto O
	}
	s = aE
	t = aF
	e = aG
e:
	dO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gF = m.G26
	gG = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[102])))
	if dO != gF {
		goto aR
	}
	ck = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ck&1 == 0 {
		goto aS
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dQ {
		I = e
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = dQ + 1
	I = e
	goto x
aF:
	df = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < df {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = df + 1
aT:
	gl = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[101])))
	g = m.Env.PyObject_VectorcallMethod(m, gm, b+160, int32(-2147483647), E)
	a = m.M
	dg = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dg {
		goto P
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dh
	if dh != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
P:
	di = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < di {
		goto Q
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dj
	if dj != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
Q:
	if g != 0 {
		goto aM
	}
	dk = 0
	goto aG
O:
	m.Env.X_Py_Dealloc(m, dL)
	a = m.M
	s = dK
	t = dM
	e = dN
	goto e
aU:
	dE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dE {
		goto R
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dF
	if dF != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
R:
	gz = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(gA)+112))
	ab = m.T0[bt].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if ab != 0 {
		goto aV
	}
	dG = 0
	cI = dG
	cJ = gz + 27635
	cK = dG
	goto w
S:
	cL = 0
	cM = 158
	goto v
aO:
	l = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if l != 0 {
		goto aU
	}
	goto S
M:
	*(*int32)(unsafe.Add(a, uint32(cj))) = dA + 1
	aE = dz
	aF = cj
	aG = dB
	goto N
aW:
	br = *(*int32)(unsafe.Add(a, uint32(g)+16))
	dw = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < dw {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = dw + 1
aX:
	bs = *(*int32)(unsafe.Add(a, uint32(g)+20))
	dx = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < dx {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = dx + 1
aY:
	ci = *(*int32)(unsafe.Add(a, uint32(g)+24))
	dy = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741824 <= dy {
		aE = bs
		aF = ci
		aG = br
		goto N
	}
	dz = bs
	dA = dy
	cj = ci
	dB = br
	goto M
L:
	if aD < 4 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	gs = m.G1
	gt = m.G9
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	gv = m.Env.PyErr_Format(m, gu, gs+124945, b)
	a = m.M
	goto S
aN:
	ds = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if ds == 3 {
		goto aW
	}
	aD = ds
	goto L
aZ:
	ch = 0
	dt = 158
	if aD < ch {
		cL = ch
		cM = dt
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aD
	du = m.G1
	if aD == 1 {
		goto a0
	}
	dv = 27635
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = du + dv
	gw = m.G9
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	gy = m.Env.PyErr_Format(m, gx, du+53039, b+16)
	a = m.M
	cL = ch
	cM = dt
	goto v
a0:
	dv = 125320
	goto a1
aV:
	gB = m.G1
	ac = m.T0[bt].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if ac == 0 {
		cI = 0
		cJ = gB + 125320
		cK = 1
		goto w
	}
	gC = m.G1
	aH = m.T0[bt].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if aH == 0 {
		cI = ac
		cJ = gC + 27635
		cK = 2
		goto w
	}
	dH = 0
	gD = m.T0[bt].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	gE = Fn10440(m, gD, 3)
	a = m.M
	if !(dH <= gE) {
		aI = 0
		A = ac
		K = aI
		L = ab
		N = aH
		O = 158
		P = dH
		Q = aI
		R = aI
		S = aI
		T = aI
		U = l
		goto b
	}
	dI = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dI {
		s = ac
		t = aH
		e = ab
		goto e
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dJ
	if dJ != 0 {
		s = ac
		t = aH
		e = ab
		goto e
	}
	dK = ac
	dL = l
	dM = aH
	dN = ab
	goto O
f:
	if aJ != 0 {
		I = aJ
		goto x
	}
	fe = 159
	ff = t
	fg = e
	fh = 0
	fi = s
	goto K
aR:
	gM = m.G10
	if dO != gM {
		goto a2
	}
	ij = *(*float64)(unsafe.Add(a, uint32(e)+8))
	gN = m.Env.PyFloat_FromDouble(m, base.F64_mul(ij, float64(360)))
	a = m.M
	aJ = gN
	goto f
aS:
	if ck&-8 != 8 {
		goto a3
	}
	dR = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if ck&2 != 0 {
		goto a4
	}
	dS = dR
a5:
	gH = m.Env.PyLong_FromLongLong(m, base.I64_extend_i32_s(dS)*360)
	a = m.M
	aJ = gH
	goto f
a3:
	gI = m.G26
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)+48))
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)+8))
	gL = m.T0[gK].(func(*base.Module, int32, int32) int32)(m, e, dP)
	a = m.M
	aJ = gL
	goto f
a4:
	dS = 0 - dR
	goto a5
a2:
	gO = m.Env.PyNumber_Multiply(m, e, dP)
	a = m.M
	aJ = gO
	goto f
aL:
	dT = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dT {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = dT + 1
a6:
	gR = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[101])))
	d = m.Env.PyObject_VectorcallMethod(m, gS, b+160, int32(-2147483647), F)
	a = m.M
	dU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dU {
		goto T
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dV
	if dV != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
T:
	dW = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dW {
		goto U
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dX
	if dX != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
U:
	if d == 0 {
		cN = 0
		cO = 161
		goto H
	}
	dY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gT = m.G13
	if dY == gT {
		goto a7
	}
	gU = m.G14
	if dY != gU {
		goto a8
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dZ != 4 {
		aK = dZ
		goto V
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(d0)))
	d1 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < d1 {
		cl = d0
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = d1 + 1
	gV = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cl = gV
a9:
	bv = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	d2 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < d2 {
		cm = cl
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = d2 + 1
	gW = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cm = gW
ba:
	bw = *(*int32)(unsafe.Add(a, uint32(cm)+8))
	d3 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < d3 {
		d4 = cm
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = d3 + 1
	gX = *(*int32)(unsafe.Add(a, uint32(d)+12))
	d4 = gX
bb:
	cn = *(*int32)(unsafe.Add(a, uint32(d4)+12))
	d5 = *(*int32)(unsafe.Add(a, uint32(cn)))
	if d5 <= 1073741823 {
		ee = bv
		ef = d5
		eg = bw
		cq = cn
		eh = bu
		goto W
	}
	aL = bv
	aM = bw
	aN = cn
	aO = bu
X:
	ei = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ei {
		j = aL
		k = aM
		h = aN
		c = aO
		goto g
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ej
	if ej == 0 {
		eq = aL
		er = d
		es = aM
		et = aN
		eu = aO
		goto Y
	}
	j = aL
	k = aM
	h = aN
	c = aO
g:
	ev = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hc = m.G26
	hd = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[102])))
	if ev != hc {
		goto bc
	}
	cs = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cs&1 == 0 {
		goto bd
	}
	ex = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ex {
		H = c
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ex + 1
	H = c
Z:
	hm = m.G1
	hn = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[103])))
	n = m.Env.PyObject_Format(m, H, hn)
	a = m.M
	if n != 0 {
		goto be
	}
	e6 = H
	e7 = k
	e8 = 162
	e9 = c
	fa = h
	fb = j
	fc = 0
bf:
	fd = 0
	ap = e6
	aq = fd
	ar = e7
	as = fd
	at = e8
	au = e9
	av = fa
	aw = fb
	ax = fc
	goto n
y:
	bN = 0
	e6 = d
	e7 = bN
	e8 = cB
	e9 = cC
	fa = bN
	fb = bN
	fc = bN
	goto bf
h:
	e4 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < e4 {
		goto aa
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = e5
	if e5 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aa:
	hW = Fn10292(m)
	a = m.M
	if hW != 0 {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bK
	hX = m.G1
	hY = m.G9
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	h0 = m.Env.PyErr_Format(m, hZ, hX+53039, b+80)
	a = m.M
bg:
	bR = bJ
	bS = ad
	bT = 0
	bU = bL
	bV = 161
	goto I
Y:
	m.Env.X_Py_Dealloc(m, er)
	a = m.M
	j = eq
	k = es
	h = et
	c = eu
	goto g
bh:
	ek = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ek {
		goto ab
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = el
	if el != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ab:
	g5 = m.G1
	g6 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(g6)+112))
	ad = m.T0[aP].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if ad != 0 {
		goto bi
	}
	cr = 0
	bJ = cr
	bK = g5 + 27635
	bL = cr
	bM = cr
	goto h
ac:
	cB = 161
	cC = 0
	goto y
a8:
	i = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if i != 0 {
		goto bh
	}
	goto ac
W:
	*(*int32)(unsafe.Add(a, uint32(cq))) = ef + 1
	aL = ee
	aM = eg
	aN = cq
	aO = eh
	goto X
bj:
	bx = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ea = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < ea {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = ea + 1
bk:
	by = *(*int32)(unsafe.Add(a, uint32(d)+20))
	eb = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < eb {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = eb + 1
bl:
	bz = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ec = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < ec {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = ec + 1
bm:
	cp = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ed = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741824 <= ed {
		aL = by
		aM = bz
		aN = cp
		aO = bx
		goto X
	}
	ee = by
	ef = ed
	eg = bz
	cq = cp
	eh = bx
	goto W
V:
	if aK < 5 {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 4
	gY = m.G1
	gZ = m.G9
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g1 = m.Env.PyErr_Format(m, g0, gY+124945, b+48)
	a = m.M
	goto ac
a7:
	d6 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if d6 == 4 {
		goto bj
	}
	aK = d6
	goto V
bn:
	co = 0
	d7 = 161
	if aK < co {
		cB = d7
		cC = co
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aK
	d8 = m.G1
	if aK == 1 {
		goto bo
	}
	d9 = 27635
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d8 + d9
	g2 = m.G9
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	g4 = m.Env.PyErr_Format(m, g3, d8+53039, b+64)
	a = m.M
	cB = d7
	cC = co
	goto y
bo:
	d9 = 125320
	goto bp
bi:
	g7 = m.G1
	em = 0
	G = m.T0[aP].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if G == 0 {
		bJ = 0
		bK = g7 + 125320
		bL = em
		bM = 1
		goto h
	}
	g8 = m.G1
	ae = m.T0[aP].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if ae == 0 {
		bJ = G
		bK = g8 + 27635
		bL = em
		bM = 2
		goto h
	}
	g9 = m.G1
	aQ = m.T0[aP].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if aQ == 0 {
		bJ = G
		bK = g9 + 27635
		bL = ae
		bM = 3
		goto h
	}
	en = 0
	ha = m.T0[aP].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	hb = Fn10440(m, ha, 4)
	a = m.M
	if !(en <= hb) {
		bA = 0
		A = G
		K = ad
		L = bA
		N = ae
		O = 161
		P = en
		Q = bA
		R = bA
		S = bA
		T = i
		U = aQ
		goto b
	}
	eo = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eo {
		j = G
		k = ae
		h = aQ
		c = ad
		goto g
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ep
	if ep != 0 {
		j = G
		k = ae
		h = aQ
		c = ad
		goto g
	}
	eq = G
	er = i
	es = ae
	et = aQ
	eu = ad
	goto Y
i:
	if aR != 0 {
		H = aR
		goto Z
	}
	fe = 162
	ff = k
	fg = c
	fh = h
	fi = j
	goto K
bc:
	hj = m.G10
	if ev != hj {
		goto bq
	}
	ik = *(*float64)(unsafe.Add(a, uint32(c)+8))
	hk = m.Env.PyFloat_FromDouble(m, base.F64_mul(ik, float64(360)))
	a = m.M
	aR = hk
	goto i
bd:
	if cs&-8 != 8 {
		goto br
	}
	ey = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if cs&2 != 0 {
		goto bs
	}
	ez = ey
bt:
	he = m.Env.PyLong_FromLongLong(m, base.I64_extend_i32_s(ez)*360)
	a = m.M
	aR = he
	goto i
br:
	hf = m.G26
	hg = *(*int32)(unsafe.Add(a, uint32(hf)+48))
	hh = *(*int32)(unsafe.Add(a, uint32(hg)+8))
	hi = m.T0[hh].(func(*base.Module, int32, int32) int32)(m, c, ew)
	a = m.M
	aR = hi
	goto i
bs:
	ez = 0 - ey
	goto bt
bq:
	hl = m.Env.PyNumber_Multiply(m, c, ew)
	a = m.M
	aR = hl
	goto i
be:
	eA = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eA {
		goto ad
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eB
	if eB != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ad:
	ho = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[104])))
	q = m.Env.PyObject_Format(m, j, hp)
	a = m.M
	if q == 0 {
		b4 = k
		b5 = n
		b6 = 162
		b7 = c
		b8 = h
		b9 = j
		ca = 0
		goto aC
	}
	eC = 0
	eD = 162
	hq = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[104])))
	r = m.Env.PyObject_Format(m, k, hr)
	a = m.M
	if r == 0 {
		ap = q
		aq = 0
		ar = k
		as = n
		at = eD
		au = c
		av = h
		aw = j
		ax = eC
		goto n
	}
	y = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if y == 0 {
		ap = q
		aq = r
		ar = k
		as = n
		at = eD
		au = c
		av = h
		aw = j
		ax = eC
		goto n
	}
	eE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eE {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = eE + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = h
	hs = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[105])))
	eF = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < eF {
		eG = ct
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = eF + 1
	ht = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[105])))
	eG = hu
bv:
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = eG
	hv = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[106])))
	hw = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	eH = *(*int32)(unsafe.Add(a, uint32(hw)+64))
	if eH == 0 {
		goto bw
	}
	cv = 162
	hx = m.G1
	hy = m.Env.Py_EnterRecursiveCall(m, hx+12782)
	a = m.M
	if hy == 0 {
		goto bx
	}
	bH = cv
	bI = 0
z:
	A = y
	K = 0
	L = q
	N = r
	O = bH
	P = c
	Q = j
	R = k
	S = h
	T = bI
	U = n
	goto b
ae:
	eL = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eL {
		goto af
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eM
	if eM != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
af:
	cx = *(*int32)(unsafe.Add(a, uint32(o)+4))
	hD = m.G27
	if cx != hD {
		goto by
	}
	eN = *(*int32)(unsafe.Add(a, uint32(o)))
	if eN <= 1073741823 {
		goto bz
	}
	u = o
A:
	cz = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cA
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cA
	hQ = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = hQ
	hR = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = hR
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cA
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = n
	eQ = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = q
	eR = *(*int32)(unsafe.Add(a, uint32(q)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = r
	eS = *(*int32)(unsafe.Add(a, uint32(r)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = u
	hS = *(*int32)(unsafe.Add(a, uint32(n)+8))
	hT = *(*int32)(unsafe.Add(a, uint32(q)+8))
	hU = *(*int32)(unsafe.Add(a, uint32(r)+8))
	hV = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bD = 25
	bE = 31
	bF = 2
	bG = 7
	eT = *(*int32)(unsafe.Add(a, uint32(u)+16))
	eU = Fn10273(m, b+160, 9, hS+hT+hU+hV+11, eR<<(uint(bD)%32)>>(uint(bE)%32)+int32(uint32(eR)>>(uint(bF)%32))&bG|(eQ<<(uint(bD)%32)>>(uint(bE)%32)+int32(uint32(eQ)>>(uint(bF)%32))&bG)|(eS<<(uint(bD)%32)>>(uint(bE)%32)+int32(uint32(eS)>>(uint(bF)%32))&bG)|(eT<<(uint(bD)%32)>>(uint(bE)%32)+int32(uint32(eT)>>(uint(bF)%32))&bG))
	a = m.M
	if eU != 0 {
		goto bA
	}
	eV = 0
	A = u
	K = eV
	L = q
	N = r
	O = 162
	P = c
	Q = j
	R = k
	S = h
	T = eV
	U = n
	goto b
bw:
	eJ = 0
	eK = m.Env.PyObject_Call(m, cu, y, eJ)
	a = m.M
	if eK != 0 {
		o = eK
		goto ae
	}
	bH = 162
	bI = eJ
	goto z
bx:
	cw = 0
	eI = m.T0[eH].(func(*base.Module, int32, int32, int32) int32)(m, cu, y, cw)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if eI != 0 {
		o = eI
		goto ae
	}
	hz = m.Env.PyErr_Occurred(m)
	a = m.M
	if hz != 0 {
		bH = cv
		bI = cw
		goto z
	}
	hA = m.G1
	hB = m.G20
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	m.Env.PyErr_SetString(m, hC, hA+51519)
	a = m.M
	bH = cv
	bI = cw
	goto z
ag:
	if 1073741823 < cy {
		u = bC
		goto A
	}
	eP = cy + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eP
	if eP != 0 {
		u = bC
		goto A
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	u = bC
	goto A
by:
	hE = m.G26
	if cx != hE {
		goto bB
	}
	hF = m.G26
	hG = *(*int32)(unsafe.Add(a, uint32(hF)+44))
	hH = m.T0[hG].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	bB = hH
ah:
	if bB != 0 {
		goto bC
	}
	af = o
	ag = q
	ah = r
	ai = k
	aj = n
	ak = 162
	al = c
	am = h
	an = j
	ao = 0
	goto l
bz:
	eO = eN + 1
	*(*int32)(unsafe.Add(a, uint32(o))) = eO
	bC = o
	cy = eO
	goto ag
bB:
	hI = m.G10
	if cx == hI {
		hJ = m.G10
		hK = *(*int32)(unsafe.Add(a, uint32(hJ)+44))
		hL = m.T0[hK].(func(*base.Module, int32) int32)(m, o)
		a = m.M
		bB = hL
		goto ah
	}
	hM = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[107])))
	hO = m.Env.PyObject_Format(m, o, hN)
	a = m.M
	bB = hO
	goto ah
bC:
	hP = *(*int32)(unsafe.Add(a, uint32(o)))
	bC = bB
	cy = hP
	goto ag
bA:
	eW = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eW {
		goto ai
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eX
	if eX != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ai:
	eY = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eY {
		goto aj
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eZ
	if eZ != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aj:
	e0 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < e0 {
		goto ak
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = e1
	if e1 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ak:
	e2 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < e2 {
		goto al
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = e3
	if e3 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
al:
	ay = k
	az = eU
	aA = c
	aB = h
	aC = j
	goto s
bD:
	cE = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = h7
	fp = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = fp
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fp
	h8 = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = h8
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = v
	fq = *(*int32)(unsafe.Add(a, uint32(v)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = z
	fr = *(*int32)(unsafe.Add(a, uint32(z)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = B
	bP = 7
	h9 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	ia = *(*int32)(unsafe.Add(a, uint32(z)+8))
	ib = *(*int32)(unsafe.Add(a, uint32(B)+8))
	cF = 25
	cG = 31
	cH = 2
	fs = *(*int32)(unsafe.Add(a, uint32(B)+16))
	ft = Fn10273(m, b+160, bP, h9+ia+ib+9, fr<<(uint(cF)%32)>>(uint(cG)%32)+int32(uint32(fr)>>(uint(cH)%32))&bP|(fq<<(uint(cF)%32)>>(uint(cG)%32)+int32(uint32(fq)>>(uint(cH)%32))&bP)|(fs<<(uint(cF)%32)>>(uint(cG)%32)+int32(uint32(fs)>>(uint(cH)%32))&bP))
	a = m.M
	if ft != 0 {
		goto bE
	}
	bQ = 0
	A = B
	K = z
	L = bQ
	N = v
	O = 159
	P = e
	Q = s
	R = t
	S = bQ
	T = bQ
	U = bQ
	goto b
aI:
	fk = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fk {
		goto am
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fl
	if fl != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
am:
	h3 = m.G1
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[104])))
	z = m.Env.PyObject_Format(m, s, h4)
	a = m.M
	if z == 0 {
		cD = 0
		bW = v
		bX = t
		bY = cD
		bZ = 159
		b0 = e
		b1 = cD
		b2 = s
		b3 = cD
		goto aB
	}
	h5 = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[104])))
	B = m.Env.PyObject_Format(m, t, h6)
	a = m.M
	if B != 0 {
		goto bD
	}
	fm = z
	fn = v
	fo = 159
	goto aJ
bE:
	fu = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fu {
		goto an
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fv
	if fv != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
an:
	fw = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fw {
		goto ao
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fx
	if fx != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ao:
	fy = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fy {
		goto ap
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fz
	if fz != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ap:
	ay = t
	az = ft
	aA = e
	aB = 0
	aC = s
	goto s
}
func Fn11741(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ft, b, bk, fu, bl, bm, bY, bn, bZ, bo, b0, bp, fv, fw, b1, fx int32
	var b2, fy, b3, ai, fz, bq, fA, br, fB, bs, b4, bt, b5, bu, b6, fC int32
	var b7, fD, b8, a1, fE, fF, fG, l, b9, ca, c, cb, fH, fI, fJ, fK int32
	var cc, cd, ce, cf, cg, ch, w, ci, fL, cj, fM, ck, fN, fO, f, a2 int32
	var fP, cl, fQ, fR, fS, cm, fT, fU, cn, fV, co, cp, cq, cr, D, cs int32
	var ct, fW, fX, bv, bw, cu, cv, fY, a3, a4, bx, by, aj, cw, cx, n int32
	var cy, cz, E, x, y, ak, fZ, a5, cA, cB, cC, d, cD, cE, f0, cF int32
	var f1, cG, f2, f3, i, cH, f4, f5, f6, f7, cI, cJ, cK, cL, cM, cN int32
	var cO, cP, cQ, cR, f8, bz, f9, al, cS, cT, ga, gb, gc, cU, g, gd int32
	var cV, ge, cW, gf, gg, j, gh, cX, gi, cY, gj, gk, k, gl, cZ, gm int32
	var c0, gn, gp, o, gq, c1, gr, c2, gs, gt, z, gu, c3, gv, c4, gw int32
	var gx, F, gy, gz, a6, bA, c5, c6, c7, c8, O, c9, da, db, gA, gB int32
	var G, dc, gC, a7, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, do int32
	var dp, dq, dr, ds, am, P, gD, dt, du, p, dv, gE, dw, gF, dx, gG int32
	var gH, H, dy, gI, gJ, gK, e, dz, dA, dB, dC, dD, dE, gL, gM, dF int32
	var dG, an, dH, gN, dI, bB, dJ, dK, ao, gO, gP, gQ, gR, bC, dL, dM int32
	var dN, gS, gT, gU, ap, dO, bD, dP, dQ, dR, bE, aq, ar, dS, dT, h int32
	var dU, dV, gV, bF, Q, as, dW, gW, gX, dX, dY, dZ, d0, R, d1, d2 int32
	var d3, d4, d5, A, I, d6, gY, d7, gZ, d8, g0, g1, J, S, g2, K int32
	var d9, g3, g4, ea, eb, ec, ed, ee, ef, eg, eh, ei, T, ej, ek, el int32
	var em, en, g5, eo, ep, g6, g7, g8, bG, bH, L, bI, bJ, U, bK, bL int32
	var eq, er, es, et, eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, at, au int32
	var av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, eE int32
	var eF, aK, eG, eH, a8, N, V, B, W, X, Y, Z, aa, ab, ac, ad int32
	var eI, eJ, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, aL, aM, aN int32
	var aO, aP, aQ, aR, aS, aT, aU, aV, eK, eL, eM, eN, C, q, ae, af int32
	var ag, ah, r, s, t, u, v, a9, eO, eP, ba, eQ, eR, eS, eT, eU int32
	var eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, aW, aX, aY, aZ, e5, e6 int32
	var e7, e8, e9, fa, bb, fb, fc, bc, fd, fe, bd, ff, fg, be, fh, fi int32
	var bX, bf, g9, ha, hb, bg, fj, fk, bh, fl, fm, bi, fn, fo, bj, fp int32
	var fq, fr, a0 int32
	var fs, hc, hd int64
	_, _, _, _, _, _ = fG, fS, gR, gU, g8, hb
	ft = m.G0
	b = ft - 192
	m.G0 = b
	fs = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = fs
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fs
	bk = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fu
	hc = *(*int64)(unsafe.Add(a, uint32(bk)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(bk)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = hd
	if l3 == 0 {
		goto J
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bl < 0 {
		goto j
	}
	if bl == 0 {
		goto J
	}
	switch l2 {
	case 0:
		goto K
	case 1:
		goto L
	case 2:
		goto M
	case 3:
		goto aE
	default:
	}
aF:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 3
	a1 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a1 + 62317
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a1 + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a1 + 27635
	fE = m.G15
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	fG = m.Env.PyErr_Format(m, fF, a1+124861, b+64)
	a = m.M
f:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bh == 0 {
		goto k
	}
	fl = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < fl {
		goto k
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = fm
	if fm != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
k:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bi == 0 {
		goto l
	}
	fn = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < fn {
		goto l
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = fo
	if fo != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
l:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bj == 0 {
		goto m
	}
	fp = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fp {
		goto m
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = fq
	if fq != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
m:
	fr = m.G1
	Fn11546(m, fr+62287, 786, fr+2541)
	a = m.M
	a0 = 0
g:
	m.G0 = b + 192
	return a0
j:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bg == 0 {
		goto f
	}
	fj = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < fj {
		goto f
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = fk
	if fk != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
	goto f
n:
	*(*int32)(unsafe.Add(a, uint32(b+112))) = bX
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 3
	bf = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bf + 62317
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bf + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bf + 27635
	g9 = m.G15
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	hb = m.Env.PyErr_Format(m, ha, bf+124861, b+96)
	a = m.M
	goto j
b:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	ca = *(*int32)(unsafe.Add(a, uint32(b)+132))
	c = *(*int32)(unsafe.Add(a, uint32(b)+128))
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cb
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cb
	fH = m.G18
	if l == fH {
		goto N
	}
	fI = m.G17
	if l == fI {
		goto N
	}
	fJ = m.G5
	if l != fJ {
		goto aG
	}
N:
	fK = m.G18
	ce = base.B2i32(l == fK)
aH:
	if ce == 0 {
		goto aI
	}
	cf = m.G5
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < cg {
		p = cf
		goto O
	}
	ch = m.G5
	*(*int32)(unsafe.Add(a, uint32(ch))) = cg + 1
	p = ch
O:
	dv = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dv {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dv + 1
aJ:
	gE = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[114])))
	gF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dx = *(*int32)(unsafe.Add(a, uint32(gF)+72))
	if dx == 0 {
		goto aK
	}
	gG = m.T0[dx].(func(*base.Module, int32, int32) int32)(m, c, dw)
	a = m.M
	H = gG
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = H
	if H != 0 {
		goto aM
	}
	dy = 0
	dX = c
	dY = dy
	dZ = 804
	d0 = dy
aN:
	R = 0
	aL = dX
	aM = dY
	aN = p
	aO = R
	aP = R
	aQ = dZ
	aR = d0
	aS = R
	aT = R
	aU = R
	aV = R
P:
	eK = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < eK {
		q = aM
		ae = aN
		af = aO
		ag = aP
		ah = aQ
		r = aR
		s = aS
		t = aT
		u = aU
		v = aV
		goto c
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = eL
	if eL != 0 {
		q = aM
		ae = aN
		af = aO
		ag = aP
		ah = aQ
		r = aR
		s = aS
		t = aT
		u = aU
		v = aV
		goto c
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	q = aM
	ae = aN
	af = aO
	ag = aP
	ah = aQ
	r = aR
	s = aS
	t = aT
	u = aU
	v = aV
c:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if a9 == 0 {
		goto o
	}
	eO = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < eO {
		goto o
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = eP
	if eP != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
o:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if ba == 0 {
		goto p
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < eQ {
		goto p
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = eR
	if eR != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
p:
	if q == 0 {
		goto q
	}
	eS = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eS {
		goto q
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eT
	if eT != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
q:
	if r == 0 {
		goto r
	}
	eU = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eU {
		goto r
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eV
	if eV != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
r:
	if t == 0 {
		goto s
	}
	eW = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eW {
		goto s
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eX
	if eX != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
s:
	if u == 0 {
		goto t
	}
	eY = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eY {
		goto t
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eZ
	if eZ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
t:
	if v == 0 {
		goto u
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < e0 {
		goto u
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = e1
	if e1 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
u:
	if s == 0 {
		goto v
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < e2 {
		goto v
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = e3
	if e3 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
v:
	e4 = m.G1
	Fn11546(m, e4+62287, ah, e4+2541)
	a = m.M
	aW = 0
	aX = ae
	aY = af
	aZ = ag
aO:
	if aX == 0 {
		goto w
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < e5 {
		goto w
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = e6
	if e6 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
w:
	if aY == 0 {
		goto x
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < e7 {
		goto x
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = e8
	if e8 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
x:
	if aZ == 0 {
		goto y
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < e9 {
		goto y
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fa
	if fa != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
y:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bb == 0 {
		goto z
	}
	fb = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < fb {
		goto z
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = fc
	if fc != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
z:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bc == 0 {
		goto A
	}
	fd = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fd {
		goto A
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = fe
	if fe != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
A:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bd == 0 {
		goto B
	}
	ff = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < ff {
		goto B
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = fg
	if fg != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
B:
	be = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if be == 0 {
		a0 = aW
		goto g
	}
	fh = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < fh {
		a0 = aW
		goto g
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = fi
	if fi != 0 {
		a0 = aW
		goto g
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
	a0 = aW
	goto g
J:
	if l2 != 3 {
		goto aF
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l1)))
	b4 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < b4 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = b4 + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < b5 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = b5 + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < b6 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = b6 + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bu
	fC = m.G17
	b7 = *(*int32)(unsafe.Add(a, uint32(fC)))
	if 1073741823 < b7 {
		goto aS
	}
	fD = m.G17
	*(*int32)(unsafe.Add(a, uint32(fD))) = b7 + 1
aS:
	b8 = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = b8
	l = b8
	goto b
K:
	bp = 0
	fv = m.G1
	fw = Fn11665(m, l3, l1+l2<<2, b+144, bp, b+128, l2, bl, fv+62317, bp)
	a = m.M
	if fw < bp {
		goto j
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if b1 != 0 {
		ai = b1
		goto aT
	}
	fx = m.G17
	b2 = *(*int32)(unsafe.Add(a, uint32(fx)))
	if 1073741823 < b2 {
		goto aU
	}
	fy = m.G17
	*(*int32)(unsafe.Add(a, uint32(fy))) = b2 + 1
aU:
	b3 = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = b3
	ai = b3
aT:
	if 2 < uint32(l2) {
		l = ai
		goto b
	}
	fz = *(*int32)(unsafe.Add(a, uint32(b+128+l2<<2)))
	if fz != 0 {
		goto aV
	}
	bX = l2
	goto n
L:
	bo = *(*int32)(unsafe.Add(a, uint32(l1)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < b0 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = b0 + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bo
	goto K
M:
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < bZ {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = bZ + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bn
	goto L
aE:
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < bY {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = bY + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bm
	goto M
aV:
	bq = l2 + 1
	if bq == 3 {
		l = ai
		goto b
	}
	fA = *(*int32)(unsafe.Add(a, uint32(b+128+bq<<2)))
	if fA == 0 {
		bX = bq
		goto n
	}
	br = l2 + 2
	if br == 3 {
		l = ai
		goto b
	}
	fB = *(*int32)(unsafe.Add(a, uint32(b+128+br<<2)))
	if fB == 0 {
		bX = br
		goto n
	}
	l = ai
	goto b
Q:
	C = 0
	q = eM
	ae = C
	af = C
	ag = C
	ah = eN
	r = C
	s = C
	t = C
	u = C
	v = C
	goto c
aG:
	cc = 0
	cd = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if cc <= cd {
		ce = cd
		goto aH
	}
	eM = cc
	eN = 787
	goto Q
R:
	if bM == 0 {
		q = bN
		ae = bO
		af = bP
		ag = bQ
		ah = bR
		r = bS
		s = bT
		t = bU
		u = bV
		v = bW
		goto c
	}
	aL = bM
	aM = bN
	aN = bO
	aO = bP
	aP = bQ
	aQ = bR
	aR = bS
	aS = bT
	aT = bU
	aU = bV
	aV = bW
	goto P
a:
	eI = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eI {
		goto S
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eJ
	if eJ != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
S:
	bM = Z
	bN = V
	bO = W
	bP = 0
	bQ = 0
	bR = X
	bS = Y
	bT = aa
	bU = ab
	bV = ac
	bW = ad
	goto R
h:
	N = 0
	V = N
	B = w
	W = a8
	X = 800
	Y = N
	Z = N
	aa = N
	ab = N
	ac = N
	ad = N
	goto a
T:
	if aD == 0 {
		goto C
	}
	eE = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eE {
		goto C
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = eF
	if eF != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
C:
	aK = 0
	if aC == aK {
		V = aB
		B = w
		W = aK
		X = aE
		Y = aF
		Z = n
		aa = aG
		ab = aH
		ac = aI
		ad = aJ
		goto a
	}
	eG = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < eG {
		V = aB
		B = w
		W = aK
		X = aE
		Y = aF
		Z = n
		aa = aG
		ab = aH
		ac = aI
		ad = aJ
		goto a
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = eH
	if eH != 0 {
		V = aB
		B = w
		W = aK
		X = aE
		Y = aF
		Z = n
		aa = aG
		ab = aH
		ac = aI
		ad = aJ
		goto a
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	V = aB
	B = w
	W = aK
	X = aE
	Y = aF
	Z = n
	aa = aG
	ab = aH
	ac = aI
	ad = aJ
	goto a
d:
	aB = au
	aC = d
	aD = a5
	aE = av
	aF = aw
	aG = ax
	aH = ay
	aI = az
	aJ = aA
	goto T
U:
	at = 0
	au = eC
	av = eD
	aw = at
	ax = at
	ay = at
	az = at
	aA = at
	goto d
V:
	au = ex
	av = ey
	aw = ez
	ax = E
	ay = eA
	az = eB
	aA = 0
	goto d
W:
	ex = et
	ey = eu
	ez = ev
	eA = ew
	eB = 0
	goto V
X:
	et = eq
	eu = er
	ev = es
	ew = 0
	goto W
D:
	eq = bK
	er = bL
	es = 0
	goto X
Y:
	bK = 0
	bL = 792
	goto D
aI:
	w = m.Env.PyDict_New(m)
	a = m.M
	if w == 0 {
		eM = 0
		eN = 791
		goto Q
	}
	ci = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ci
	fL = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[115])))
	fM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(fM)+72))
	if ck == ci {
		goto aZ
	}
	fN = m.T0[ck].(func(*base.Module, int32, int32) int32)(m, c, cj)
	a = m.M
	f = fN
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = f
	a2 = 0
	if f == a2 {
		a8 = a2
		goto h
	}
	fP = m.G5
	if f != fP {
		goto a1
	}
	cl = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = cl + 20102
	fQ = m.G4
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	fS = m.Env.PyErr_Format(m, fR, cl+125025, b)
	a = m.M
	a8 = a2
	goto h
aZ:
	fO = m.Env.PyObject_GetAttr(m, c, cj)
	a = m.M
	f = fO
	goto a0
a1:
	cm = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fT = m.G16
	fU = m.G1
	if cm == fT {
		goto a2
	}
	cn = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[116])))
	fV = m.G35
	if cm != fV {
		goto a3
	}
a2:
	co = m.Env.PyDict_Size(m, f)
	a = m.M
	cp = *(*int32)(unsafe.Add(a, uint32(f)))
	if cp <= 1073741823 {
		goto a4
	}
	bx = co
	by = 1
	aj = f
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aj
	if aj == 0 {
		a8 = a2
		goto h
	}
	cw = bx
	cx = by
	n = aj
a5:
	cy = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cy {
		goto aa
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cz
	if cz != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aa:
	E = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = E
	x = E
	y = E
ab:
	ak = 0
	fZ = Fn11696(m, n, cw, b+188, b+180, b+184, cx)
	a = m.M
	switch fZ + 1 {
	case 0:
		aB = ak
		aC = x
		aD = y
		aE = 800
		aF = ak
		aG = E
		aH = ak
		aI = ak
		aJ = ak
		goto T
	case 1:
		goto a6
	default:
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if y == 0 {
		goto E
	}
	cA = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cA {
		goto E
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cB
	if cB != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
E:
	cC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cC
	d = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if x == cC {
		goto F
	}
	cD = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cD {
		goto F
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cE
	if cE != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
F:
	f0 = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[117])))
	f1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(f1)+72))
	if cG == 0 {
		goto a7
	}
	f2 = m.T0[cG].(func(*base.Module, int32, int32) int32)(m, d, cF)
	a = m.M
	i = f2
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = i
	cH = 801
	if i != 0 {
		goto a9
	}
	bK = 0
	bL = cH
	goto D
ac:
	cw = 0
	cx = cr
	n = D
	goto a5
a3:
	if cn == 0 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = f
	cr = 0
	D = m.Env.PyObject_VectorcallMethod(m, cn, b+144, int32(-2147483647), cr)
	a = m.M
	if D != 0 {
		goto bb
	}
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cs
	a8 = cs
	goto h
a4:
	cq = 1
	*(*int32)(unsafe.Add(a, uint32(f))) = cp + cq
	bx = co
	by = cq
	aj = f
	goto Z
i:
	bx = a3
	by = 0
	aj = a4
	goto Z
ba:
	fY = m.Env.PyObject_GetIter(m, f)
	a = m.M
	a3 = 0
	a4 = fY
	goto i
bb:
	ct = *(*int32)(unsafe.Add(a, uint32(D)+4))
	fW = m.G13
	if ct == fW {
		goto ac
	}
	fX = m.G14
	if ct == fX {
		goto ac
	}
	bv = m.Env.PyObject_GetIter(m, D)
	a = m.M
	bw = 0
	cu = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cu {
		a3 = bw
		a4 = bv
		goto i
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cv
	if cv != 0 {
		a3 = bw
		a4 = bv
		goto i
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	a3 = bw
	a4 = bv
	goto i
ad:
	cN = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cN {
		goto ae
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cO
	if cO != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ae:
	cP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cP
	if cM == cP {
		x = d
		y = a5
		goto ab
	}
	cQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cQ
	cR = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[118])))
	bz = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[119])))
	f9 = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	al = m.Env.X_PyDict_GetItem_KnownHash(m, f8, bz, f9)
	a = m.M
	if al == cQ {
		goto bc
	}
	cS = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cS {
		g = al
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = cS + 1
	g = al
af:
	gd = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[120])))
	ge = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(ge)+72))
	if cW == 0 {
		goto bd
	}
	gf = m.T0[cW].(func(*base.Module, int32, int32) int32)(m, d, cV)
	a = m.M
	j = gf
be:
	if j != 0 {
		goto bf
	}
	bK = g
	bL = 793
	goto D
a6:
	cK = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cK {
		goto ag
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cL
	if cL != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ag:
	Fn11515(m, y)
	a = m.M
	Fn11515(m, x)
	a = m.M
	p = w
	goto O
a7:
	f3 = m.Env.PyObject_GetAttr(m, d, cF)
	a = m.M
	i = f3
	goto a8
a9:
	f4 = m.G18
	if i == f4 {
		goto ah
	}
	f5 = m.G17
	if i == f5 {
		goto ah
	}
	f6 = m.G5
	if i != f6 {
		goto bg
	}
ah:
	f7 = m.G18
	cM = base.B2i32(i == f7)
	goto ad
bg:
	cI = 0
	cJ = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if cI <= cJ {
		cM = cJ
		goto ad
	}
	eC = cI
	eD = cH
	goto U
bc:
	cT = m.Env.PyErr_Occurred(m)
	a = m.M
	if cT == 0 {
		goto bh
	}
	ga = m.G22
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	gc = m.Env.PyErr_GivenExceptionMatches(m, cT, gb)
	a = m.M
	if gc == 0 {
		goto Y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bh:
	cU = Fn11549(m, bz)
	a = m.M
	if cU == 0 {
		goto Y
	}
	g = cU
	goto af
bd:
	gg = m.Env.PyObject_GetAttr(m, d, cV)
	a = m.M
	j = gg
	goto be
bf:
	gh = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[121])))
	gi = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(gi)+72))
	if cY == 0 {
		goto bi
	}
	gj = m.T0[cY].(func(*base.Module, int32, int32) int32)(m, d, cX)
	a = m.M
	k = gj
bj:
	if k != 0 {
		goto bk
	}
	eq = g
	er = 794
	es = j
	goto X
bi:
	gk = m.Env.PyObject_GetAttr(m, d, cX)
	a = m.M
	k = gk
	goto bj
bk:
	gl = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[122])))
	gm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(gm)+72))
	if c0 == 0 {
		goto bl
	}
	gn = m.T0[c0].(func(*base.Module, int32, int32) int32)(m, d, cZ)
	a = m.M
	o = gn
bm:
	if o != 0 {
		goto bn
	}
	et = g
	eu = 796
	ev = j
	ew = k
	goto W
bl:
	gp = m.Env.PyObject_GetAttr(m, d, cZ)
	a = m.M
	o = gp
	goto bm
bn:
	gq = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[123])))
	gr = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(gr)+72))
	if c2 == 0 {
		goto bo
	}
	gs = m.T0[c2].(func(*base.Module, int32, int32) int32)(m, d, c1)
	a = m.M
	z = gs
bp:
	if z != 0 {
		goto bq
	}
	ex = g
	ey = 797
	ez = j
	eA = k
	eB = o
	goto V
bo:
	gt = m.Env.PyObject_GetAttr(m, d, c1)
	a = m.M
	z = gt
	goto bp
bq:
	gu = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[124])))
	gv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(gv)+72))
	if c4 == 0 {
		goto br
	}
	gw = m.T0[c4].(func(*base.Module, int32, int32) int32)(m, d, c3)
	a = m.M
	F = gw
bs:
	if F != 0 {
		goto bt
	}
	au = g
	av = 798
	aw = j
	ax = E
	ay = k
	az = o
	aA = z
	goto d
br:
	gx = m.Env.PyObject_GetAttr(m, d, c3)
	a = m.M
	F = gx
	goto bs
bt:
	gy = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gz = m.G12
	if gy == gz {
		goto bu
	}
	O = g
	c9 = 0
	da = -2147483648
	db = b + 144 | 4
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = o
	gA = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = gA
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c9
	gB = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[125])))
	if G != 0 {
		goto bw
	}
	au = O
	av = 792
	aw = j
	ax = F
	ay = k
	az = o
	aA = z
	goto d
bu:
	a6 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = a6
	bA = *(*int32)(unsafe.Add(a, uint32(g)+8))
	c5 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < c5 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = c5 + 1
bx:
	c6 = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < c6 {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = c6 + 1
by:
	c7 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < c7 {
		goto ai
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = c8
	if c8 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ai:
	O = bA
	c9 = a6
	da = 1
	db = b + 144
	goto bv
bw:
	dc = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dc {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = dc + 1
bz:
	gC = m.Env.PyObject_Vectorcall(m, O, db, da, G)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = gC
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if a7 == 0 {
		goto G
	}
	dd = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < dd {
		goto G
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = de
	if de != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	df = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < df {
		goto aj
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dg
	if dg != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aj:
	dh = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dh {
		goto ak
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = di
	if di != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ak:
	dj = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dj {
		goto al
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dk
	if dk != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
al:
	dl = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dl {
		goto am
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dm
	if dm != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
am:
	dn = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dn {
		goto an
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = do
	if do != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
an:
	dp = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dp {
		goto ao
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dq
	if dq != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ao:
	dr = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dr {
		goto ap
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ds
	if ds != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ap:
	am = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if am == 0 {
		P = 0
		au = P
		av = 792
		aw = P
		ax = P
		ay = P
		az = P
		aA = P
		goto d
	}
	gD = m.Env.PyDict_SetItem(m, w, a5, am)
	a = m.M
	if gD != 0 {
		eC = 0
		eD = 792
		goto U
	}
	dt = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dt {
		goto aq
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = du
	if du != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	x = d
	y = a5
	goto ab
aK:
	gH = m.Env.PyObject_GetAttr(m, c, dw)
	a = m.M
	H = gH
	goto aL
H:
	U = 0
	V = U
	B = e
	W = p
	X = bI
	Y = U
	Z = U
	aa = bJ
	ab = U
	ac = U
	ad = U
	goto a
I:
	L = 0
	q = bG
	ae = p
	af = L
	ag = L
	ah = bH
	r = L
	s = L
	t = L
	u = L
	v = L
	goto c
ar:
	ek = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ek {
		goto as
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = el
	if el != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
as:
	em = 804
	en = 0
	g5 = Fn11686(m)
	a = m.M
	if g5 != 0 {
		bG = en
		bH = em
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ej
	eo = m.G1
	if Q != 0 {
		goto bA
	}
	ep = 27635
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eo + ep
	g6 = m.G9
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	g8 = m.Env.PyErr_Format(m, g7, eo+53039, b+48)
	a = m.M
	bG = en
	bH = em
	goto I
e:
	d6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d6 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = d6 + 1
bC:
	gY = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[114])))
	gZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d8 = *(*int32)(unsafe.Add(a, uint32(gZ)+72))
	if d8 == 0 {
		goto bD
	}
	g0 = m.T0[d8].(func(*base.Module, int32, int32) int32)(m, c, d7)
	a = m.M
	J = g0
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = J
	if J != 0 {
		goto bF
	}
	S = 0
	aL = c
	aM = S
	aN = p
	aO = A
	aP = I
	aQ = 810
	aR = S
	aS = S
	aT = S
	aU = S
	aV = S
	goto P
at:
	m.Env.X_Py_Dealloc(m, d3)
	a = m.M
	A = d4
	I = d5
	goto e
bG:
	d1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < d1 {
		A = Q
		I = as
		goto e
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = d2
	if d2 != 0 {
		A = Q
		I = as
		goto e
	}
	d3 = h
	d4 = Q
	d5 = as
	goto at
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = H
	gI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = gI
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ca
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = b9
	gJ = m.G1
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c
	e = m.Env.PyObject_VectorcallMethod(m, gK, b+144, int32(-2147483643), int32(0))
	a = m.M
	dz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dz {
		goto au
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dA
	if dA != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
au:
	dB = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dB {
		goto av
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dC
	if dC != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
av:
	dD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dD
	if e == 0 {
		bG = dD
		bH = 804
		goto I
	}
	dE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gL = m.G13
	if dE == gL {
		goto bH
	}
	gM = m.G14
	if dE != gM {
		goto bI
	}
	dF = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if dF != 2 {
		ao = dF
		goto aw
	}
	dG = *(*int32)(unsafe.Add(a, uint32(e)+12))
	an = *(*int32)(unsafe.Add(a, uint32(dG)))
	dH = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dH {
		dI = dG
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = dH + 1
	gN = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dI = gN
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = an
	bB = *(*int32)(unsafe.Add(a, uint32(dI)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(bB)))
	if dJ <= 1073741823 {
		dQ = dJ
		dR = an
		bE = bB
		goto ax
	}
	aq = an
	ar = bB
ay:
	dS = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dS {
		A = aq
		I = ar
		goto e
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dT
	if dT == 0 {
		d3 = e
		d4 = aq
		d5 = ar
		goto at
	}
	A = aq
	I = ar
	goto e
bK:
	dU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dU {
		goto az
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dV
	if dV != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
az:
	gV = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(gV)+112))
	Q = m.T0[bF].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = Q
	if Q != 0 {
		goto bL
	}
	ej = 0
	goto ar
aA:
	bI = 804
	bJ = 0
	goto H
bI:
	h = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if h != 0 {
		goto bK
	}
	goto aA
ax:
	*(*int32)(unsafe.Add(a, uint32(bE))) = dQ + 1
	aq = dR
	ar = bE
	goto ay
bM:
	ap = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ap
	dO = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dO {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = dO + 1
bN:
	bD = *(*int32)(unsafe.Add(a, uint32(e)+20))
	dP = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741824 <= dP {
		aq = ap
		ar = bD
		goto ay
	}
	dQ = dP
	dR = ap
	bE = bD
	goto ax
aw:
	if ao < 3 {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	gO = m.G1
	gP = m.G9
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	gR = m.Env.PyErr_Format(m, gQ, gO+124945, b+16)
	a = m.M
	goto aA
bH:
	dK = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if dK == 2 {
		goto bM
	}
	ao = dK
	goto aw
bO:
	bC = 0
	dL = 804
	if ao < bC {
		bI = dL
		bJ = bC
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ao
	dM = m.G1
	if ao == 1 {
		goto bP
	}
	dN = 27635
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dM + dN
	gS = m.G9
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	gU = m.Env.PyErr_Format(m, gT, dM+53039, b+32)
	a = m.M
	bI = dL
	bJ = bC
	goto H
bP:
	dN = 125320
	goto bQ
bL:
	as = m.T0[bF].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if as == 0 {
		ej = 1
		goto ar
	}
	dW = 0
	gW = m.T0[bF].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	gX = Fn11684(m, gW)
	a = m.M
	if dW <= gX {
		goto bG
	}
	dX = as
	dY = h
	dZ = 804
	d0 = dW
	goto aN
bD:
	g1 = m.Env.PyObject_GetAttr(m, c, d7)
	a = m.M
	J = g1
	goto bE
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = b9
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ca
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c
	g2 = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[127])))
	if K == 0 {
		ei = c
		goto bR
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < d9 {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = d9 + 1
bS:
	g3 = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[128])))
	ea = m.Env.PyObject_VectorcallMethod(m, g4, b+144, int32(-2147483647), K)
	a = m.M
	eb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eb {
		goto aB
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ec
	if ec != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aB:
	ed = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ed {
		goto aC
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ee
	if ee != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aC:
	ef = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ef
	eg = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eg {
		goto aD
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = eh
	if eh != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aD:
	if ea != 0 {
		aW = ea
		aX = p
		aY = A
		aZ = I
		goto aO
	}
	ei = ef
bR:
	T = 0
	bM = ei
	bN = T
	bO = p
	bP = A
	bQ = I
	bR = 806
	bS = T
	bT = T
	bU = T
	bV = T
	bW = T
	goto R
bA:
	ep = 125320
	goto bB
}
func Fn11761(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var eN, b, aj, eO, ak, bM, aU, bN, aV, bO, aW, bP, aX, bQ, aY, bR int32
	var aZ, bS, a0, eP, eQ, a1, bT, a2, bU, a3, bV, a4, bW, a5, bX, a6 int32
	var bY, al, eR, eS, eT, a7, eU, eV, bZ, a8, b0, a9, eW, b1, b2, ba int32
	var H, I, eX, eY, eZ, e0, b3, O, e1, e2, e3, am, P, J, b4, b5 int32
	var e4, e5, b6, b7, an, e6, b8, b9, f, bb, i, c, j, e7, e8, ca int32
	var e9, bc, cb, bd, cc, be, cd, ao, bf, ce, fa, fb, fc, cf, cg, ap int32
	var ch, fd, ci, fe, ff, d, Q, cj, ck, x, fg, bg, y, fh, cl, bh int32
	var cm, bi, cn, fi, z, g, h, co, fj, cp, fk, cq, fl, fm, A, fn int32
	var fo, bj, R, cr, cs, bk, bl, ct, cu, q, aq, ar, as, cv, K, cw int32
	var cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM int32
	var at, cN, cO, cP, cQ, cR, cS, au, fp, L, B, r, fq, cT, fr, fs int32
	var ft, fu, fv, bm, cU, bn, cV, fw, cW, bo, cX, fx, fy, bp, fz, bq int32
	var av, fA, C, s, fB, cY, fC, fD, fE, fF, fG, br, cZ, bs, c0, fH int32
	var c1, bt, c2, fI, fJ, bu, fK, bv, c3, fL, D, t, fM, c4, fN, fO int32
	var fP, fQ, fR, bw, c5, bx, c6, fS, c7, by, c8, fT, fU, bz, c9, k int32
	var da, db, fV, bA, fW, S, dc, dd, fX, fY, fZ, de, l, f0, f1, T int32
	var U, df, dg, bB, bC, dh, di, u, E, aw, ax, dj, V, dk, dl, dm int32
	var dn, F, do, dp, dq, bD, dr, ds, bE, dt, du, bF, dv, dw, dx, dy int32
	var dz, ay, dA, dB, dC, dD, dE, dF, f2, bG, dG, dH, v, dI, n, bH int32
	var f3, dJ, dK, bI, dL, W, dM, bJ, dN, X, Y, dO, dP, dQ, dR, az int32
	var dS, dT, dU, dV, dW, dX, N, aA, aB, f4, f5, aC, dY, dZ, d0, d1 int32
	var d2, d3, bK, G, d4, aD, d5, d6, d7, d8, d9, ea, Z, aa, ab, ac int32
	var eb, ec, ad, ae, af, aE, ed, ee, aF, ef, eg, aG, eh, ei, ej, o int32
	var w, e, p, ek, el, em, en, aH, eo, ep, aI, eq, er, aJ, es, et int32
	var aK, eu, ev, aL, ew, ex, aM, ey, ez, ag, aN, f6, f7, f8, aO, eA int32
	var eB, aP, eC, eD, aQ, eE, eF, aR, eG, eH, aS, eI, eJ, aT, eK, eL int32
	var eM, ah, ai int32
	var bL, f9, ga, gb int64
	_, _, _ = eT, f5, f8
	eN = m.G0
	b = eN - 144
	m.G0 = b
	bL = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bL
	aj = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eO
	f9 = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gb
	if l3 == 0 {
		goto aa
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ak < 0 {
		goto f
	}
	if ak == 0 {
		goto aa
	}
	bM = l1 + l2<<2
	switch l2 {
	case 0:
		goto aB
	case 1:
		goto ab
	case 2:
		goto ac
	case 3:
		goto ad
	case 4:
		goto ae
	case 5:
		goto af
	case 6:
		goto aC
	default:
	}
aD:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 6
	al = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = al + 17025
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = al + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = al + 27635
	eR = m.G15
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	eT = m.Env.PyErr_Format(m, eS, al+124861, b)
	a = m.M
g:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aP == 0 {
		goto q
	}
	eC = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eC {
		goto q
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = eD
	if eD != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
q:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aQ == 0 {
		goto r
	}
	eE = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eE {
		goto r
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eF
	if eF != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
r:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aR == 0 {
		goto s
	}
	eG = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eG {
		goto s
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = eH
	if eH != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
s:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aS == 0 {
		goto t
	}
	eI = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eI {
		goto t
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = eJ
	if eJ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
t:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aT == 0 {
		goto u
	}
	eK = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eK {
		goto u
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = eL
	if eL != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
u:
	eM = m.G1
	Fn11546(m, eM+16995, 1149, eM+2541)
	a = m.M
	ah = b
	ai = 0
h:
	m.G0 = ah + 144
	return ai
f:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aO == 0 {
		goto g
	}
	eA = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < eA {
		goto g
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = eB
	if eB != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	goto g
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 6
	aN = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aN + 17025
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aN + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aN + 27635
	f6 = m.G15
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	f8 = m.Env.PyErr_Format(m, f7, aN+124861, b+32)
	a = m.M
	goto f
aE:
	ag = I + 2
	goto d
aF:
	ag = I + 3
	goto d
i:
	O = *(*int32)(unsafe.Add(a, uint32(b)+116))
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	am = *(*int32)(unsafe.Add(a, uint32(b)+96))
	P = *(*int32)(unsafe.Add(a, uint32(b)+100))
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = J
	b4 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < b4 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = b4 + 1
aG:
	b5 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	e4 = m.G14
	if b5 == e4 {
		goto aH
	}
	e5 = m.G13
	if b5 != e5 {
		goto aI
	}
aH:
	b6 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b6 {
		b7 = 0
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = b6 + 1
	b7 = 0
aJ:
	b9 = 0
	f = O
	bb = b7
aK:
	i = 0
	c = P
	j = b9
j:
	if bb != 0 {
		goto aL
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	e8 = m.G14
	ca = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if e7 != e8 {
		goto aM
	}
	if ca <= j {
		goto k
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(e9+j<<2)))
	cb = *(*int32)(unsafe.Add(a, uint32(bc)))
	if cb < 1073741824 {
		be = bc
		cd = cb
		goto ag
	}
	ao = bc
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ao
	d = ao
	Q = j + 1
aN:
	if i == 0 {
		goto v
	}
	cj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cj {
		goto v
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ck
	if ck != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	x = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fg = *(*int32)(unsafe.Add(a, uint32(x)+92))
	bg = fg
aO:
	y = *(*int32)(unsafe.Add(a, uint32(bg)))
	if y == 0 {
		goto aP
	}
	fh = m.G5
	if y != fh {
		goto aQ
	}
aP:
	cl = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	if cl != 0 {
		bg = cl
		goto aO
	}
	bh = 0
	z = bh
	g = bh
	h = bh
aR:
	co = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < co {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = co + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = d
	fj = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[114])))
	fk = *(*int32)(unsafe.Add(a, uint32(am)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(fk)+72))
	if cq == 0 {
		goto aT
	}
	fl = m.T0[cq].(func(*base.Module, int32, int32) int32)(m, am, cp)
	a = m.M
	A = fl
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = A
	if A == 0 {
		goto aV
	}
	fn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fo = m.G12
	if fn == fo {
		goto aW
	}
	q = 0
	aq = -2147483643
	ar = b + 64 | 4
w:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e3
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	as = *(*int32)(unsafe.Add(a, uint32(b)+136))
	cv = 0
	K = Fn11533(m, as, ar, aq, cv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = K
	if q == cv {
		goto x
	}
	cw = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cw {
		goto x
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cx
	if cx != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
x:
	cy = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cy {
		goto ai
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cz
	if cz != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	cA = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cA {
		goto aj
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cB
	if cB != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aj:
	cC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cC
	if K == cC {
		goto aX
	}
	cD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cD {
		goto ak
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cE
	if cE != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ak:
	cF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cF
	if g == cF {
		goto y
	}
	cG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cG {
		goto y
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cH
	if cH != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
y:
	if z == 0 {
		goto z
	}
	cI = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cI {
		goto z
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cJ
	if cJ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
z:
	if h == 0 {
		i = d
		c = K
		j = Q
		goto j
	}
	cK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cK {
		i = d
		c = K
		j = Q
		goto j
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cL
	if cL != 0 {
		i = d
		c = K
		j = Q
		goto j
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	i = d
	c = K
	j = Q
	goto j
al:
	bZ = (2 - l2) & 3
	if bZ == 0 {
		ba = l2
		goto aY
	}
	a8 = b + 96 + l2<<2
	b0 = bZ
	a9 = l2
aZ:
	eW = *(*int32)(unsafe.Add(a, uint32(a8)))
	if eW == 0 {
		ag = a9
		goto d
	}
	b1 = a9 + 1
	b2 = b0 + -1
	if b2 != 0 {
		a8 = a8 + 4
		b0 = b2
		a9 = b1
		goto aZ
	}
	ba = b1
aY:
	if uint32(l2+-3) < 3 {
		goto i
	}
	H = b + 96 + ba<<2
	I = ba
a0:
	eX = *(*int32)(unsafe.Add(a, uint32(H)))
	if eX == 0 {
		ag = I
		goto d
	}
	eY = *(*int32)(unsafe.Add(a, uint32(H+4)))
	if eY != 0 {
		goto a1
	}
	ag = I + 1
	goto d
aB:
	a7 = 0
	eU = m.G1
	eV = Fn11665(m, l3, bM, b+64, a7, b+96, l2, ak, eU+17025, a7)
	a = m.M
	if eV < a7 {
		goto f
	}
	goto al
aa:
	if l2 != 6 {
		goto aD
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bT = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < bT {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = bT + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < bU {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = bU + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < bV {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = bV + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bW = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < bW {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = bW + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bX = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < bX {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = bX + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bY = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < bY {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = bY + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a6
	goto i
ab:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	bS = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < bS {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = bS + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aZ
	a0 = 0
	eP = m.G1
	eQ = Fn11665(m, l3, bM, b+64, a0, b+96, l2, ak, eP+17025, a0)
	a = m.M
	if eQ < a0 {
		goto f
	}
	if 5 < uint32(l2) {
		goto i
	}
	goto al
ac:
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < bR {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = bR + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aY
	goto ab
ad:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bQ {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bQ + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aX
	goto ac
ae:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bP {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bP + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aW
	goto ad
af:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bO = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bO {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bO + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aV
	goto ae
aC:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bN = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bN {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bN + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aU
	goto af
a1:
	eZ = *(*int32)(unsafe.Add(a, uint32(H+8)))
	if eZ == 0 {
		goto aE
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(H+12)))
	if e0 == 0 {
		goto aF
	}
	b3 = I + 4
	if b3 != 6 {
		H = H + 16
		I = b3
		goto a0
	}
	goto i
c:
	if o == 0 {
		goto A
	}
	ek = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ek {
		goto A
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = el
	if el != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
A:
	em = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < em {
		goto am
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = en
	if en != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
am:
	aH = *(*int32)(unsafe.Add(a, uint32(e)+96))
	if aH == 0 {
		goto B
	}
	eo = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eo {
		goto B
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = ep
	if ep != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
B:
	aI = *(*int32)(unsafe.Add(a, uint32(e)+100))
	if aI == 0 {
		goto C
	}
	eq = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < eq {
		goto C
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = er
	if er != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
C:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+104))
	if aJ == 0 {
		goto D
	}
	es = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < es {
		goto D
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = et
	if et != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
D:
	aK = *(*int32)(unsafe.Add(a, uint32(e)+108))
	if aK == 0 {
		goto E
	}
	eu = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eu {
		goto E
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = ev
	if ev != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
E:
	aL = *(*int32)(unsafe.Add(a, uint32(e)+112))
	if aL == 0 {
		goto F
	}
	ew = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ew {
		goto F
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = ex
	if ex != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
F:
	aM = *(*int32)(unsafe.Add(a, uint32(e)+116))
	if aM == 0 {
		ah = e
		ai = p
		goto h
	}
	ey = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < ey {
		ah = e
		ai = p
		goto h
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = ez
	if ez != 0 {
		ah = e
		ai = p
		goto h
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	ah = e
	ai = p
	goto h
e:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aE == 0 {
		goto G
	}
	ed = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < ed {
		goto G
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = ee
	if ee != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
G:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aF == 0 {
		goto H
	}
	ef = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ef {
		goto H
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = eg
	if eg != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
H:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aG == 0 {
		goto I
	}
	eh = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < eh {
		goto I
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = ei
	if ei != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
I:
	ej = m.G1
	Fn11546(m, ej+16995, af, ej+2541)
	a = m.M
	o = ad
	w = ae
	e = b
	p = 0
	goto c
J:
	eb = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eb {
		ad = Z
		ae = aa
		af = ac
		goto e
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ec
	if ec != 0 {
		ad = Z
		ae = aa
		af = ac
		goto e
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	ad = Z
	ae = aa
	af = ac
	goto e
aI:
	an = m.Env.PyObject_GetIter(m, O)
	a = m.M
	if an == 0 {
		ad = 0
		ae = P
		af = 1152
		goto e
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(an)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(e6)+112))
	if b8 != 0 {
		b9 = -1
		f = an
		bb = b8
		goto aK
	}
	Z = 0
	aa = P
	ab = an
	ac = 1152
	goto J
l:
	cS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cS
	au = *(*int32)(unsafe.Add(a, uint32(x)+88))
	fp = m.G9
	L = 1154
	if au == cS {
		G = L
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(au)+4))
	r = *(*int32)(unsafe.Add(a, uint32(fp)))
	if B == r {
		goto a
	}
	fq = *(*int32)(unsafe.Add(a, uint32(r)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(fq)+84))
	if cT&67108864 == 0 {
		goto be
	}
	fr = Fn11703(m, B, r)
	a = m.M
	bp = fr
an:
	if bp != 0 {
		goto a
	}
	fz = *(*int32)(unsafe.Add(a, uint32(x)+88))
	bq = fz
bf:
	if bq == 0 {
		G = L
		goto b
	}
	av = bq
bg:
	fA = m.G15
	C = *(*int32)(unsafe.Add(a, uint32(av)+4))
	s = *(*int32)(unsafe.Add(a, uint32(fA)))
	if C == s {
		goto a
	}
	fB = *(*int32)(unsafe.Add(a, uint32(s)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(fB)+84))
	if cY&67108864 == 0 {
		goto bh
	}
	fC = Fn11703(m, C, s)
	a = m.M
	bu = fC
ao:
	if bu != 0 {
		goto a
	}
	fK = *(*int32)(unsafe.Add(a, uint32(x)+88))
	bv = fK
bi:
	if bv == 0 {
		G = L
		goto b
	}
	c3 = bv
bj:
	fL = m.G57
	D = *(*int32)(unsafe.Add(a, uint32(c3)+4))
	t = *(*int32)(unsafe.Add(a, uint32(fL)))
	if D == t {
		goto a
	}
	fM = *(*int32)(unsafe.Add(a, uint32(t)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(fM)+84))
	if c4&67108864 == 0 {
		goto bk
	}
	fN = Fn11703(m, D, t)
	a = m.M
	bz = fN
ap:
	if bz == 0 {
		G = L
		goto b
	}
a:
	c9 = m.G1
	Fn11546(m, c9+16995, 1154, c9+2541)
	a = m.M
	Fn11693(m, x, b+140, b+136, b+132)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+136))
	da = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < da {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = da + 1
bl:
	db = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[118])))
	bA = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[133])))
	fW = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, fV, bA, fW)
	a = m.M
	if S == 0 {
		goto bm
	}
	dc = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dc {
		l = S
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = dc + 1
	l = S
aq:
	f0 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	f1 = m.G12
	if f0 == f1 {
		goto bn
	}
	u = 0
	E = l
	aw = -2147483646
	ax = b + 68
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e2
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
	dj = 0
	V = Fn11533(m, E, ax, aw, dj)
	a = m.M
	if u == dj {
		goto L
	}
	dk = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dk {
		goto L
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dl
	if dl != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
L:
	dm = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dm {
		goto ar
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dn
	if dn != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ar:
	if V == 0 {
		goto M
	}
	F = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if F == 0 {
		goto bo
	}
	do = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < do {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = do + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = V
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = c
	dp = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dp {
		goto as
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dq
	if dq != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
as:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+140))
	dr = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < dr {
		goto at
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = ds
	if ds != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	bE = *(*int32)(unsafe.Add(a, uint32(b)+136))
	dt = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < dt {
		goto au
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = du
	if du != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	bF = *(*int32)(unsafe.Add(a, uint32(b)+132))
	dv = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < dv {
		goto av
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = dw
	if dw != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
av:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	dx = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dx {
		goto aw
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dy
	if dy != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aw:
	dz = *(*int32)(unsafe.Add(a, uint32(x)+92))
	ay = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = z
	if ay == 0 {
		goto N
	}
	dA = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dA {
		goto N
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dB
	if dB != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
N:
	if g == 0 {
		goto O
	}
	dC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dC {
		goto O
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dD
	if dD != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
O:
	if h != 0 {
		goto bq
	}
	o = d
	w = c
	e = b
	p = F
	goto c
aX:
	cR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cR
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cR
	goto l
aV:
	cM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cM
	at = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if at == cM {
		goto P
	}
	cN = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cN {
		goto P
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = cO
	if cO != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	cP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cP {
		goto l
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cQ
	if cQ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto l
k:
	cf = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cf {
		goto ax
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cg
	if cg != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ax:
	ap = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if ap != 0 {
		goto br
	}
	ad = i
	ae = c
	af = 1157
	goto e
aL:
	bf = m.T0[bb].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bf
	if bf != 0 {
		d = bf
		Q = j
		goto aN
	}
	ce = m.Env.PyErr_Occurred(m)
	a = m.M
	if ce == 0 {
		goto k
	}
	fa = m.G25
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	fc = Fn11570(m, ce, fb)
	a = m.M
	if fc != 0 {
		goto bs
	}
	Z = i
	aa = c
	ab = f
	ac = 1152
	goto J
ag:
	*(*int32)(unsafe.Add(a, uint32(be))) = cd + 1
	ao = be
	goto ah
aM:
	if ca <= j {
		goto k
	}
	bd = *(*int32)(unsafe.Add(a, uint32(f+16+j<<2)))
	cc = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < cc {
		ao = bd
		goto ah
	}
	be = bd
	cd = cc
	goto ag
bs:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
br:
	ch = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ch {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ch + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(ap)+16)) = c
	fd = m.G5
	ci = *(*int32)(unsafe.Add(a, uint32(fd)))
	if 1073741823 < ci {
		goto bu
	}
	fe = m.G5
	*(*int32)(unsafe.Add(a, uint32(fe))) = ci + 1
bu:
	ff = m.G5
	*(*int32)(unsafe.Add(a, uint32(ap)+20)) = ff
	o = i
	w = c
	e = b
	p = ap
	goto c
aQ:
	cm = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cm {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = cm + 1
bv:
	bi = *(*int32)(unsafe.Add(a, uint32(y)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < cn {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = cn + 1
bw:
	fi = m.Env.PyException_GetTraceback(m, y)
	a = m.M
	z = y
	g = bi
	h = fi
	goto aR
aT:
	fm = m.Env.PyObject_GetAttr(m, am, cp)
	a = m.M
	A = fm
	goto aU
aW:
	bj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	R = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cr = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cr {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = cr + 1
bx:
	cs = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < cs {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = cs + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bj
	bk = 6
	bl = b + 64
	ct = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ct {
		q = R
		aq = bk
		ar = bl
		goto w
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cu
	if cu != 0 {
		q = R
		aq = bk
		ar = bl
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	q = R
	aq = bk
	ar = bl
	goto w
b:
	d4 = *(*int32)(unsafe.Add(a, uint32(x)+92))
	aD = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = z
	if aD == 0 {
		goto Q
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < d5 {
		goto Q
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = d6
	if d6 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
Q:
	if g == 0 {
		goto R
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < d7 {
		goto R
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = d8
	if d8 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
R:
	if h == 0 {
		goto S
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < d9 {
		goto S
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ea
	if ea != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
S:
	Z = d
	aa = c
	ab = f
	ac = G
	goto J
be:
	fs = *(*int32)(unsafe.Add(a, uint32(B)+4))
	ft = *(*int32)(unsafe.Add(a, uint32(fs)+84))
	if -1 < ft {
		goto m
	}
	if -1 < cT {
		goto m
	}
	fu = *(*int32)(unsafe.Add(a, uint32(B)+84))
	if fu&1073741824 == 0 {
		goto m
	}
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if fv&64 == 0 {
		goto m
	}
	bm = *(*int32)(unsafe.Add(a, uint32(B)+172))
	if bm == 0 {
		goto bz
	}
	cU = *(*int32)(unsafe.Add(a, uint32(bm)+8))
	if cU < 1 {
		av = au
		goto bg
	}
	bn = bm + 16
	cV = cU
bA:
	fw = *(*int32)(unsafe.Add(a, uint32(bn)))
	if fw == r {
		goto a
	}
	cW = cV + -1
	if cW == 0 {
		bq = au
		goto bf
	}
	bn = bn + 4
	cV = cW
	goto bA
m:
	fy = m.Env.PyErr_GivenExceptionMatches(m, B, r)
	a = m.M
	bp = fy
	goto an
bz:
	bo = B
bB:
	if bo == 0 {
		goto bC
	}
	cX = *(*int32)(unsafe.Add(a, uint32(bo)+128))
	if cX != r {
		bo = cX
		goto bB
	}
	goto a
bC:
	fx = m.G24
	bp = base.B2i32(r == fx)
	goto an
bh:
	fD = *(*int32)(unsafe.Add(a, uint32(C)+4))
	fE = *(*int32)(unsafe.Add(a, uint32(fD)+84))
	if -1 < fE {
		goto n
	}
	if -1 < cY {
		goto n
	}
	fF = *(*int32)(unsafe.Add(a, uint32(C)+84))
	if fF&1073741824 == 0 {
		goto n
	}
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(s)+87)))
	if fG&64 == 0 {
		goto n
	}
	br = *(*int32)(unsafe.Add(a, uint32(C)+172))
	if br == 0 {
		goto bD
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(br)+8))
	if cZ < 1 {
		c3 = av
		goto bj
	}
	bs = br + 16
	c0 = cZ
bE:
	fH = *(*int32)(unsafe.Add(a, uint32(bs)))
	if fH == s {
		goto a
	}
	c1 = c0 + -1
	if c1 == 0 {
		bv = av
		goto bi
	}
	bs = bs + 4
	c0 = c1
	goto bE
n:
	fJ = m.Env.PyErr_GivenExceptionMatches(m, C, s)
	a = m.M
	bu = fJ
	goto ao
bD:
	bt = C
bF:
	if bt == 0 {
		goto bG
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(bt)+128))
	if c2 != s {
		bt = c2
		goto bF
	}
	goto a
bG:
	fI = m.G24
	bu = base.B2i32(s == fI)
	goto ao
bk:
	fO = *(*int32)(unsafe.Add(a, uint32(D)+4))
	fP = *(*int32)(unsafe.Add(a, uint32(fO)+84))
	if -1 < fP {
		goto o
	}
	if -1 < c4 {
		goto o
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(D)+84))
	if fQ&1073741824 == 0 {
		goto o
	}
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(t)+87)))
	if fR&64 == 0 {
		goto o
	}
	bw = *(*int32)(unsafe.Add(a, uint32(D)+172))
	if bw == 0 {
		goto bH
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(bw)+8))
	if c5 < 1 {
		G = L
		goto b
	}
	bx = bw + 16
	c6 = c5
bI:
	fS = *(*int32)(unsafe.Add(a, uint32(bx)))
	if fS == t {
		goto a
	}
	c7 = c6 + -1
	if c7 == 0 {
		G = L
		goto b
	}
	bx = bx + 4
	c6 = c7
	goto bI
o:
	fU = m.Env.PyErr_GivenExceptionMatches(m, D, t)
	a = m.M
	bz = fU
	goto ap
bH:
	by = D
bJ:
	if by == 0 {
		goto bK
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(by)+128))
	if c8 != t {
		by = c8
		goto bJ
	}
	goto a
bK:
	fT = m.G24
	bz = base.B2i32(t == fT)
	goto ap
p:
	dI = *(*int32)(unsafe.Add(a, uint32(v)+92))
	n = *(*int32)(unsafe.Add(a, uint32(dI)))
	bH = 0
	*(*int32)(unsafe.Add(a, uint32(dI))) = bH
	if n == bH {
		goto bL
	}
	f3 = m.G5
	if n != f3 {
		goto bM
	}
bL:
	if n == 0 {
		goto T
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dJ {
		goto T
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dK
	if dK != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
T:
	dN = 0
	X = dN
	Y = dN
	dO = bH
bN:
	Fn11693(m, v, b+128, b+124, b+120)
	a = m.M
	dP = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dP {
		goto ay
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dQ
	if dQ != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ay:
	dR = *(*int32)(unsafe.Add(a, uint32(v)+92))
	az = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dO
	if az == 0 {
		goto U
	}
	dS = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dS {
		goto U
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dT
	if dT != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
U:
	if Y == 0 {
		goto V
	}
	dU = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dU {
		goto V
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dV
	if dV != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
V:
	if X == 0 {
		goto W
	}
	dW = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dW {
		goto W
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dX
	if dX != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
W:
	N = *(*int32)(unsafe.Add(a, uint32(b)+120))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+128))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aB == 0 {
		goto az
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(aB)+20))
	if f4 == N {
		goto az
	}
	f5 = m.Env.PyException_SetTraceback(m, aB, N)
	a = m.M
az:
	aC = *(*int32)(unsafe.Add(a, uint32(v)+88))
	*(*int32)(unsafe.Add(a, uint32(v)+88)) = aB
	if aC == 0 {
		goto X
	}
	dY = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dY {
		goto X
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dZ
	if dZ != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
X:
	if aA == 0 {
		goto Y
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < d0 {
		goto Y
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = d1
	if d1 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
Y:
	if N == 0 {
		goto Z
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < d2 {
		goto Z
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = d3
	if d3 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
Z:
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bK
	G = 1156
	goto b
bo:
	bG = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dG = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dG {
		v = bG
		goto p
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dH
	if dH != 0 {
		v = bG
		goto p
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	v = bG
	goto p
M:
	f2 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	v = f2
	goto p
bm:
	dd = m.Env.PyErr_Occurred(m)
	a = m.M
	if dd == 0 {
		goto bO
	}
	fX = m.G22
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	fZ = m.Env.PyErr_GivenExceptionMatches(m, dd, fY)
	a = m.M
	if fZ == 0 {
		goto M
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bO:
	de = Fn11549(m, bA)
	a = m.M
	if de == 0 {
		goto M
	}
	l = de
	goto aq
bn:
	T = *(*int32)(unsafe.Add(a, uint32(l)+8))
	U = *(*int32)(unsafe.Add(a, uint32(l)+12))
	df = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < df {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = df + 1
bP:
	dg = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dg {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = dg + 1
bQ:
	bB = 3
	bC = b + 64
	dh = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dh {
		u = U
		E = T
		aw = bB
		ax = bC
		goto K
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = di
	if di != 0 {
		u = U
		E = T
		aw = bB
		ax = bC
		goto K
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	u = U
	E = T
	aw = bB
	ax = bC
	goto K
bq:
	dE = *(*int32)(unsafe.Add(a, uint32(h)))
	if !(dE <= 1073741823) {
		o = d
		w = c
		e = b
		p = F
		goto c
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dF
	if dF != 0 {
		o = d
		w = c
		e = b
		p = F
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	o = d
	w = c
	e = b
	p = F
	goto c
bM:
	bI = *(*int32)(unsafe.Add(a, uint32(n)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < dL {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = dL + 1
bR:
	W = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if W != 0 {
		goto bS
	}
	bJ = 0
aA:
	X = bJ
	Y = bI
	dO = n
	goto bN
bS:
	dM = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dM {
		bJ = W
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = dM + 1
	bJ = W
	goto aA
}
