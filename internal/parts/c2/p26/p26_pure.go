//go:build !arm64 && !amd64

package p26

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p25"
	"unsafe"
)

func Fn327(m *base.Module, l0 int32) int32 {
	Fn321(m, l0)
	return 0
}
func Fn422(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bq + 37114
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bq + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bq + 21106
	f8 = m.G13
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	ga = m.Env.PyErr_Format(m, f9, bq+104387, b+48)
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
	Fn225(m, f3+37097, 303, f3+2828)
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ca + 37114
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ca + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ca + 21106
	ia = m.G13
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	ic = m.Env.PyErr_Format(m, ib, ca+104387, b+80)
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
	Fn225(m, fI+37097, p, fI+2828)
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
	gc = Fn351(m, l3, cW, b+112, ci, b+104, l2, bp, gb+37114, ci)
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
	f7 = Fn351(m, l3, cW, b+112, cf, b+104, l2, bp, f6+37114, cf)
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
	h5 = Fn420(m)
	a = m.M
	if h5 != 0 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cF
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cD
	h6 = m.G1
	h7 = m.G26
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	h9 = m.Env.PyErr_Format(m, h8, h6+41674, b+32)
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
	gp = m.G32
	if df == gp {
		goto aY
	}
	gq = m.G37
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
	gG = m.G12
	if d == gG {
		goto Y
	}
	gH = m.G11
	if d == gH {
		goto Y
	}
	gI = m.G5
	if d != gI {
		goto a2
	}
Y:
	gJ = m.G12
	dK = base.B2i32(d == gJ)
a3:
	if dK != 0 {
		goto a4
	}
	gK = m.G12
	if c == gK {
		goto Z
	}
	gL = m.G11
	if c == gL {
		goto Z
	}
	gM = m.G5
	if c != gM {
		goto a5
	}
Z:
	gN = m.G12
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
	gQ = m.G9
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	aJ = Fn236(m, gR, b+116, -2147483647, bx)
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
	Fn273(m, aJ, by, by, by)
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
	cD = gA + 21106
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
	gu = m.G26
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	gw = m.Env.PyErr_Format(m, gv, gt+104471, b)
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
	dp = 21106
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = do + dp
	gx = m.G26
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	gz = m.Env.PyErr_Format(m, gy, do+41674, b+16)
	a = m.M
	cG = dn
	cH = cq
	goto A
be:
	dp = 104795
	goto bf
a9:
	gC = m.G1
	Z = m.T0[bw].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	if Z == 0 {
		cD = gC + 104795
		cE = 0
		cF = 1
		goto B
	}
	gD = m.G1
	aH = m.T0[bw].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	if aH == 0 {
		cD = gD + 21106
		cE = Z
		cF = 2
		goto B
	}
	dB = 0
	gE = m.T0[bw].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	gF = Fn419(m, gE, 3)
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
	g8 = m.G12
	if h == g8 {
		goto ae
	}
	g9 = m.G11
	if h == g9 {
		goto ae
	}
	ha = m.G5
	if h != ha {
		goto bo
	}
ae:
	hb = m.G12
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
	hg = m.G37
	if em == hg {
		goto bu
	}
	hh = m.G32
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
	hl = m.G37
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
	hK = m.G12
	if e == hK {
		goto al
	}
	hL = m.G11
	if e == hL {
		goto al
	}
	hM = m.G5
	if e != hM {
		goto bA
	}
al:
	hN = m.G12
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
	hR = m.G25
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
	hn = m.G27
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	hp = Fn263(m, ex, ho)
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
	hF = m.G25
	if hE == hF {
		aa = bF
		goto bP
	}
	eO = Fn375(m, bF, hD)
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
	hv = m.G12
	if C == hv {
		goto at
	}
	hw = m.G11
	if C == hw {
		goto at
	}
	hx = m.G5
	if C != hx {
		goto bR
	}
at:
	hy = m.G12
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
	hB = Fn376(m, g, hA)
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
	hu = m.G25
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
	hI = m.G26
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	aM = Fn236(m, hJ, b+116, -2147483647, eU)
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
	Fn273(m, aM, cA, cA, cA)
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
	fb = Fn359(m, h1)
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
func Fn3414(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var eh, Df, b, m5, ei, m6, Dg, m7, m8, bY, Dh, Di, m9, na, nb, nc int32
	var nd, ne, l, Dj, Dk, Dl, Dm, nf, ng, nh, ni, Dn, Do, cI, s, nj int32
	var nk, ej, ek, el, gx, nl, Dp, Dq, nm, nn, gy, no, Dr, gz, gA, np int32
	var Ds, nq, gB, nr, ns, cJ, Dt, Du, Dv, Dw, gC, nt, nu, nv, Dx, Dy int32
	var Dz, em, nw, gD, nx, gE, ny, cK, nz, nA, aa, nB, nC, DA, DB, en int32
	var bZ, nD, DC, nE, DD, nF, DE, DF, gF, nG, nH, nI, nJ, f, g, gG int32
	var e, nK, DG, gH, DH, cL, nL, nM, DI, DJ, DK, nN, gI, nO, DL, gJ int32
	var nP, gK, gL, b0, DM, aL, nQ, DN, nR, nS, DO, DP, nT, DQ, DR, DS int32
	var DT, nU, nV, nW, nX, DU, DV, DW, nY, eo, ep, nZ, n0, n1, n2, n3 int32
	var n4, gM, n5, n6, n7, n8, gN, cM, DX, n9, DY, DZ, oa, D0, eq, ob int32
	var oc, od, oe, bl, of, og, D1, D2, D3, oh, oi, gO, oj, ok, gP, er int32
	var ol, om, gQ, cN, D4, D5, D6, on, D7, oo, op, oq, es, gR, D8, D9 int32
	var Ea, or, os, Eb, Ec, aY, gS, ot, ou, cO, et, Ed, ov, Ee, ow, Ef int32
	var Eg, gT, ox, oy, cP, gU, Eh, Ei, gV, gW, oz, oA, gX, gY, gZ, oB int32
	var oC, eu, ev, Ej, Ek, El, ew, oD, oE, oF, oG, g0, oH, oI, g1, oJ int32
	var aZ, cQ, cR, oK, oL, oM, oN, oO, oP, g2, g3, oQ, g4, g5, g6, g7 int32
	var g8, g9, oR, oS, oT, oU, oV, oW, oX, oY, oZ, T, ex, Em, o0, En int32
	var o1, Eo, Ep, a0, o2, ha, o3, o4, Eq, Er, hb, hc, o5, o6, o7, o8 int32
	var o9, cS, pa, Es, pb, d, ey, pc, pd, hd, pe, pf, pg, Et, he, Eu int32
	var ez, ph, pi, Ev, Ew, Ex, hf, pj, Ey, pk, Ez, pl, EA, EB, hg, hh int32
	var EC, ED, hi, cT, pm, pn, hj, hk, hl, po, pp, a1, eA, eB, EE, EF int32
	var bm, pq, EG, h, pr, ps, hm, pt, pu, pv, pw, hn, px, py, pz, pA int32
	var EH, pB, EI, pC, EJ, EK, i, pD, U, EL, pE, EM, pF, EN, EO, bn int32
	var pG, EP, EQ, ER, pH, pI, eC, ES, ET, EU, EV, EW, EX, EY, EZ, E0 int32
	var E1, pJ, eD, E2, pK, aM, E3, E4, E5, E6, E7, E8, pL, ho, E9, Fa int32
	var Fb, Fc, Fd, Fe, Ff, Fg, Fh, pM, Fi, Fj, Fk, pN, pO, pP, pQ, Fl int32
	var hp, Fm, cU, pR, pS, Fn, Fo, Fp, pT, pU, ax, bo, Fq, Fr, Fs, pV int32
	var pW, pX, pY, eE, hq, Ft, Fu, Fv, pZ, p0, Fw, Fx, hr, p1, p2, Fy int32
	var cV, hs, ht, Fz, p3, FA, p4, FB, FC, aN, hu, p5, p6, p7, p8, FD int32
	var FE, hv, hw, p9, qa, qb, qc, cW, hx, qd, qe, FF, FG, hy, qf, qg int32
	var qh, qi, qj, FH, FI, FJ, hz, hA, qk, ql, qm, qn, qo, qp, cX, FK int32
	var FL, FM, FN, qq, c, FO, hB, qr, qs, qt, qu, qv, hC, FP, FQ, cY int32
	var hD, FR, FS, hE, cZ, qw, qx, hF, hG, hH, qy, qz, c0, eF, eG, qA int32
	var FT, k, hI, qB, qC, eH, hJ, FU, qD, FV, qE, FW, FX, j, Y, FY int32
	var FZ, b1, qF, qG, qH, qI, qJ, qK, F0, F1, c1, F2, F3, F4, hK, bp int32
	var F5, qL, qM, qN, F6, qO, eI, F7, F8, b2, F9, qP, qQ, qR, qS, qT int32
	var qU, Ga, Gb, c2, hL, hM, Gc, qV, Gd, qW, Ge, Gf, hN, hO, qX, qY int32
	var qZ, Gg, Gh, c3, Gi, Gj, hP, c4, q0, q1, hQ, hR, hS, q2, q3, c5 int32
	var eJ, eK, Gk, Gl, Gm, Gn, hT, q4, q5, q6, Go, hU, Gp, Gq, hV, c6 int32
	var q7, q8, hW, hX, hY, q9, ra, bq, eL, eM, Gr, rb, Gs, c7, rc, Gt int32
	var rd, Gu, eN, hZ, re, rf, h0, rg, rh, h1, ri, rj, h2, rk, rl, Gv int32
	var rm, Gw, rn, Gx, Gy, br, h3, eO, Gz, GA, GB, ro, rp, rq, rr, GC int32
	var b3, GD, GE, GF, rs, rt, GG, eP, ru, rv, rw, GH, GI, b4, rx, GJ int32
	var ry, GK, rz, GL, GM, rA, rB, h4, rC, rD, h5, eQ, rE, GN, rF, GO int32
	var rG, GP, GQ, rH, rI, h6, rJ, rK, eR, GR, GS, c8, c9, GT, rL, GU int32
	var rM, GV, GW, h7, h8, rN, rO, rP, h9, GX, GY, ia, da, rQ, rR, ib int32
	var ic, id, rS, rT, b5, eS, eT, GZ, G2, db, rU, G3, rV, G7, G8, ie int32
	var rW, rX, rY, ig, rZ, r0, r1, ih, G9, r2, Ha, r3, Hb, Hc, r4, r5 int32
	var ii, r6, r7, r8, Hd, r9, He, sa, Hf, Hg, bs, sb, sc, Hh, sd, ij int32
	var Hi, Hj, Hk, Hl, ik, se, sf, sg, eU, sh, si, Hm, Hn, Ho, Hp, sj int32
	var sk, sl, sm, sn, Hq, so, Hr, sp, Hs, Ht, sq, sr, il, im, eV, Hu int32
	var Hv, ss, in, st, su, sv, Hw, sw, io, Hx, sx, Hy, Hz, ip, iq, sy int32
	var sz, eW, HA, HB, HC, sA, ir, sB, sC, HD, eX, HE, HF, HG, bt, sD int32
	var HH, HI, HJ, HK, sE, sF, sG, dc, eY, sH, is, sI, HL, HM, dd, sJ int32
	var sK, HN, bb, HO, HP, HQ, HR, sL, sM, sN, de, HS, HT, HU, HV, sO int32
	var sP, sQ, HW, it, iu, iv, sR, iw, sS, sT, HX, b6, HY, HZ, H0, sU int32
	var sV, H1, eZ, sW, sX, sY, ix, iy, H2, sZ, H3, H4, iz, iA, H5, H6 int32
	var b7, H7, s0, s1, e0, e1, s2, s3, ab, iB, iC, s4, s5, H8, bu, s6 int32
	var ay, H9, Ia, s7, s8, az, iD, aA, s9, Ib, Ic, Id, Ie, ta, tb, If int32
	var Ig, Ih, tc, Ii, Ij, Ik, Il, e2, Im, td, In, te, Io, Ip, tf, tg int32
	var th, ti, Iq, tj, Ir, tk, Is, It, Iu, Iv, tl, tm, e3, Iw, Ix, tn int32
	var to, a2, tp, df, b8, Iy, n, o, aO, Iz, IA, iE, tq, b9, tr, IB int32
	var ts, iF, IC, ID, IE, IF, e4, e5, tt, tu, tv, tw, IG, IH, II, IJ int32
	var tx, ty, tz, iG, IK, IL, tA, e6, IM, IN, bc, IO, IP, dg, dh, tB int32
	var tC, iH, iI, tD, tE, bv, e7, di, e8, tF, IQ, tG, tH, IR, iJ, IS int32
	var IT, iK, iL, tI, tJ, iM, iN, iO, tK, tL, e9, fa, IU, IV, IW, tM int32
	var bw, IX, iP, tN, tO, iQ, tP, tQ, tR, IY, tS, IZ, tT, I0, I1, tU int32
	var tV, tW, tX, I2, I3, I4, a3, I5, I6, tY, I7, I8, dj, tZ, dk, I9 int32
	var Ja, iR, iS, t0, t1, iT, iU, iV, t2, t3, fb, fc, Jb, iW, Jc, fd int32
	var Jd, iX, t4, t5, ca, t6, t7, p, dl, Je, Jf, dm, iY, Jg, Jh, iZ int32
	var i0, t8, t9, i1, i2, i3, ua, ub, fe, ff, Ji, Jj, dn, uc, Jk, ud int32
	var Jl, V, Jm, i4, ue, uf, i5, ug, uh, ui, fg, fh, fi, uj, uk, ul int32
	var um, i6, un, Jn, Jo, do, Jp, Jq, i7, i8, uo, up, i9, ja, jb, uq int32
	var ur, fj, fk, Jr, Js, dp, us, Jt, ut, Ju, fl, Jv, jc, uu, uv, jd int32
	var uw, ux, je, uy, uz, Jw, uA, Jx, uB, Jy, Jz, aD, uC, fm, JA, JB int32
	var JC, JD, uD, uE, uF, uG, uH, jf, JE, JF, dq, uI, JG, JH, jg, jh int32
	var uJ, uK, ji, jj, jk, uL, uM, fn, fo, JI, fp, JJ, jl, JK, jm, uN int32
	var uO, uP, JL, fq, dr, JM, JN, bd, JO, JP, jn, ds, uQ, uR, jo, jp int32
	var uS, uT, bx, fr, fs, JQ, JR, ft, JS, JT, uU, uV, JU, aP, uW, uX int32
	var JV, JW, JX, uY, uZ, JY, JZ, J0, u0, u1, J1, J2, J3, jq, dt, J4 int32
	var J5, J6, J7, jr, du, js, J8, J9, jt, ju, u2, u3, jv, jw, jx, u4 int32
	var u5, fu, fv, Ka, Kb, Kc, u6, dv, Kd, jy, u7, u8, jz, u9, va, jA int32
	var Ke, vb, Kf, vc, Kg, Kh, vd, ve, vf, vg, Ki, Kj, by, Kk, vh, Kl int32
	var vi, Km, Kn, vj, vk, jB, vl, vm, Z, Ko, vn, Kp, vo, Kq, Kr, jC int32
	var jD, vp, Ks, vq, Kt, vr, Ku, Kv, fw, fx, vs, vt, jE, vu, vv, vw int32
	var vx, vy, Kw, jF, vz, Kx, Ky, a4, Kz, vA, KA, vB, KB, KC, vC, vD int32
	var vE, vF, a5, vG, KD, vH, KE, vI, KF, KG, cb, jG, cc, KH, vJ, KI int32
	var vK, KJ, KK, jH, jI, vL, vM, jJ, KL, vN, vO, KM, KN, KO, vP, KP int32
	var KQ, vQ, jK, vR, vS, fy, KR, vT, KS, vU, fz, fA, KT, KU, jL, jM int32
	var dw, KV, vV, KW, vW, KX, KY, fB, KZ, jN, vX, vY, K0, jO, vZ, v0 int32
	var v1, K1, v2, K2, v3, K3, K4, v4, v5, v6, v7, K5, v8, K6, v9, K7 int32
	var K8, aE, jP, wa, K9, La, Lb, Lc, wb, wc, wd, we, wf, jQ, Ld, Le int32
	var dx, Lf, Lg, jR, jS, wg, wh, jT, jU, jV, wi, wj, fC, fD, Lh, jW int32
	var Li, fE, Lj, jX, wk, wl, wm, wn, wo, jY, Lk, Ll, dy, Lm, Ln, jZ int32
	var j0, wp, wq, j1, j2, j3, wr, ws, fF, fG, Lo, Lp, Lq, dz, wt, Lr int32
	var wu, Ls, fH, Lt, j4, wv, ww, j5, wx, wy, wz, wA, wB, wC, Lu, wD int32
	var Lv, wE, Lw, Lx, aF, j6, Ly, Lz, LA, LB, wF, wG, wH, wI, wJ, wK int32
	var wL, LC, LD, wM, j7, LE, LF, dA, wN, LG, LH, j8, j9, wO, wP, ka int32
	var kb, kc, wQ, wR, fI, fJ, LI, kd, LJ, fK, LK, ke, wS, wT, wU, wV int32
	var wW, a6, LL, LM, be, LN, fL, LO, wX, LP, wY, LQ, LR, kf, wZ, w0 int32
	var w1, cd, LS, LT, LU, w2, w3, kg, w4, w5, w6, w7, kh, w8, w9, xa int32
	var xb, ce, xc, xd, xe, xf, xg, xh, xi, dB, dC, ki, kj, kk, a7, a8 int32
	var kl, fM, bz, bA, xj, xk, xl, km, kn, ko, kp, xm, kq, kr, fN, fO int32
	var xn, xo, xp, xq, xr, xs, xt, ks, xu, xv, dD, aG, xw, LV, xx, xy int32
	var LW, xz, dE, fP, xA, xB, LX, fQ, xC, LY, xD, kt, xE, xF, aQ, xG int32
	var LZ, xH, xI, L0, xJ, Ma, xK, Mb, Mc, fR, Md, Me, xL, ku, Mf, xM int32
	var fS, xN, xO, xP, Mg, Mh, Mi, xQ, kv, xR, kw, xS, xT, kx, fT, Mj int32
	var xU, Mk, xV, Ml, Mm, aR, ky, kz, kA, Mn, xW, Mo, Mp, Mq, Mr, Ms int32
	var Mt, Mu, Mv, Mw, Mx, My, Mz, dF, kB, xX, xY, MA, MB, MC, fU, xZ int32
	var MD, x0, ME, x1, MF, MG, aS, x2, kC, MH, x3, MI, MJ, MK, ML, MM int32
	var MN, MO, MP, MQ, MR, MS, MT, dG, dH, bf, kD, x4, x5, x6, kE, fV int32
	var fW, MU, MV, MW, MX, MY, MZ, M0, x7, x8, kF, kG, kH, kI, x9, ya int32
	var yb, yc, fX, kJ, yd, ye, kK, yf, yg, yh, yi, M1, kL, M2, t, cf int32
	var yj, yk, M3, M4, yl, ym, kM, fY, yn, M5, yo, aH, kN, fZ, M6, M7 int32
	var yp, f0, M8, kO, yq, kP, yr, kQ, ys, f1, M9, kR, yt, Na, Nb, Nc int32
	var yu, yv, Nd, Ne, Nf, ac, kS, kT, yw, yx, Ng, Nh, Ni, aT, yy, yz int32
	var Nj, Nk, Nl, yA, yB, yC, yD, a9, yE, yF, X, yG, yH, Nm, Nn, No int32
	var yI, yJ, yK, kU, yL, kV, Np, Nq, kW, yM, yN, yO, dI, kX, yP, yQ int32
	var yR, dJ, yS, yT, Nr, Ns, yU, yV, kY, f2, yW, Nt, yX, aI, kZ, f3 int32
	var Nu, Nv, yY, f4, Nw, k0, yZ, k1, y0, k2, y1, f5, Nx, k3, y2, Ny int32
	var Nz, NA, y3, y4, k4, k5, bB, y5, NB, NC, y6, k6, y7, y8, y9, za int32
	var zb, ND, NE, NF, aU, dK, k7, zc, zd, ze, NG, zf, NH, zg, NI, NJ int32
	var ad, f6, k8, k9, NK, zh, NL, NM, NN, NO, NP, NQ, NR, NS, NT, NU int32
	var NV, f7, zi, zj, NW, NX, NY, aV, zk, la, lb, NZ, N0, N1, N2, N3 int32
	var zl, zm, zn, zo, zp, zq, zr, zs, zt, lc, zu, zv, zw, zx, zy, N4 int32
	var zz, ld, zA, zB, le, zC, zD, cg, zE, N5, zF, N6, zG, N7, N8, f8 int32
	var N9, Oa, dL, dM, zH, zI, zJ, zK, zL, zM, zN, zO, zP, zQ, zR, zS int32
	var zT, zU, zV, zW, zX, zY, zZ, lf, lg, lh, li, lj, lk, ll, lm, ba int32
	var Ob, Oc, z0, ln, z1, Od, Oe, bg, bh, bi, bj, ch, Of, Og, Oh, dN int32
	var Oi, f9, ci, z2, z3, ga, gb, gc, gd, ge, gf, gg, z4, z5, z6, z7 int32
	var z8, z9, Aa, lo, lp, lq, lr, ls, lt, lu, lv, Ab, Ac, Ad, Ae, Af int32
	var Ag, Ah, Ai, Aj, Ak, Al, lw, dO, dP, Am, An, Ao, Ap, bk, lx, ly int32
	var dQ, lz, lA, lB, lC, lD, lE, lF, dR, lG, lH, Aq, Ar, As, At, Au int32
	var lI, Av, Aw, Ax, Ay, Az, AA, AB, cj, AC, AD, lJ, lK, AE, aJ, aK int32
	var AF, AG, AH, AI, AJ, AK, aW, aX, bC, gh, gi, lL, AL, AM, bD, AN int32
	var ck, cl, AO, AP, AQ, AR, aB, lM, AS, AT, dS, dT, dU, AU, AV, AW int32
	var AX, AY, AZ, A0, A1, A2, gj, gk, gl, gm, gn, gp, ae, A3, A4, A5 int32
	var A6, W, A7, A8, A9, Ba, Bb, u, lN, lO, Bc, Bd, Oj, Ok, Ol, Om int32
	var On, lP, lQ, lR, lS, lT, lU, lV, Be, cm, Bf, Bg, gq, Bh, Bi, Bj int32
	var Bk, Bl, Bm, dV, Bn, Bo, Bp, Bq, Br, Bs, Bt, Bu, Bv, Bw, Bx, By int32
	var aC, lW, lX, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, lY, cx, cy int32
	var cz, bE, cA, cB, cC, cD, cE, cF, cG, cH, Bz, BA, lZ, l9, ma, mb int32
	var mc, md, me, mf, mg, mh, mi, mj, mk, ml, mm, mn, mo, mp, mq, mr int32
	var ms, mt, mu, mv, mw, mx, my, mz, mA, mB, mC, mD, mE, mF, mG, mH int32
	var mI, mJ, mK, BB, BC, BD, BE, BF, BG, BH, BI, BJ, BK, BL, BM, BN int32
	var BO, BP, BQ, BR, BS, BT, BU, BV, BW, BX, BY, BZ, B0, B1, B2, B3 int32
	var B4, B5, B6, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar int32
	var as, at, au, av, aw, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP int32
	var bQ, bR, bS, bT, bU, bV, bW, bX, mL, mM, mN, mO, mP, mQ, mR, mS int32
	var mT, mU, mV, mW, mX, mY, mZ, m0, m1, m2, m3, m4, gr, v, w, x int32
	var y, z, A, B, C, q, D, r, E, F, G, H, I, J, K, L int32
	var N, O, P, Q, R, S, gs, B7, B8, gt, B9, Ca, Cb, Cc, gu, Cd int32
	var Ce, Cf, Cg, Ch, Ci, dW, dX, Cj, Ck, dY, dZ, Cl, Cm, Cn, d0, Co int32
	var d1, d2, Cp, Cq, Cr, Cs, d3, d4, d5, d6, d7, Ct, Cu, Cv, Cw, Cx int32
	var Cy, Cz, CA, CB, CC, CD, CE, CF, CG, CH, CI, CJ, CK, CL, CM, CN int32
	var CO, CP, CQ, d8, CR, d9, ea, gv, eb, ec, ed, ee, ef, eg, gw, CS int32
	var CT, CU, CV, CW, CX, CY, CZ, C0, C1, C2, C3, C4, C5, C6, C7, C8 int32
	var C9, Da, Db, Dc, Dd int32
	var De int64
	_, _, _, _, _, _, _ = Dh, Dw, Dz, DT, Fh, KO, On
	eh = 0
	Df = m.G0
	b = Df - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eh
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eh
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eh
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eh
	m5 = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(m5)+uint32(_consts[14])))
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)+uint32(_consts[15])))
	if m6 < 1 {
		goto aZ
	}
	Dg = *(*int32)(unsafe.Add(a, uint32(ei)+16))
	if Dg != 20 {
		goto aZ
	}
	m7 = m.G1
	m8 = m6 + -1
	*(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[15]))) = m8
	bY = *(*int32)(unsafe.Add(a, uint32(m7+816980+m8<<2)+2236))
	*(*int32)(unsafe.Add(a, uint32(bY)+16)) = 0
	De = 0
	*(*int64)(unsafe.Add(a, uint32(bY)+8)) = De
	*(*int64)(unsafe.Add(a, uint32(bY))) = De
	Dh = m.Env.PyObject_Init(m, bY, ei)
	a = m.M
	m.Env.PyObject_GC_Track(m, bY)
	a = m.M
	l = bY
dX:
	Dj = m.G12
	if l3 == Dj {
		goto a0
	}
	Dk = m.G11
	if l3 == Dk {
		goto a0
	}
	Dl = m.G5
	if l3 != Dl {
		goto dY
	}
a0:
	Dm = m.G12
	nh = base.B2i32(l3 == Dm)
dZ:
	if nh == 0 {
		goto d0
	}
	ni = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < ni {
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = ni + 1
d1:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l3
	Dn = m.G1
	Do = *(*int32)(unsafe.Add(a, uint32(Dn)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = l1
	cI = 0
	s = m.Env.PyObject_VectorcallMethod(m, Do, b+112, int32(-2147483646), cI)
	a = m.M
	nj = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < nj {
		goto a1
	}
	nk = nj + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = nk
	if nk != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
a1:
	if s != 0 {
		goto d2
	}
	ej = l
	ek = cI
	el = 117
E:
	gx = 0
	g4 = gx
	g5 = ej
	g6 = ek
	g7 = el
	g8 = gx
	g9 = gx
a2:
	oR = 0
	oS = oR
	oT = g4
	oU = g5
	oV = g6
	oW = g7
	oX = g8
	oY = g9
	oZ = oR
d3:
	T = 0
	v = oS
	w = T
	x = T
	y = T
	z = T
	A = T
	B = oT
	C = oU
	q = oV
	D = oW
	r = oX
	E = oY
	F = T
	G = T
	H = T
	I = T
	J = oZ
	K = T
	L = T
	N = T
	O = T
	P = T
	Q = T
	R = T
	S = T
a:
	gs = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if gs == 0 {
		goto F
	}
	B7 = *(*int32)(unsafe.Add(a, uint32(gs)))
	if 1073741823 < B7 {
		goto F
	}
	B8 = B7 + -1
	*(*int32)(unsafe.Add(a, uint32(gs))) = B8
	if B8 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, gs)
	a = m.M
F:
	gt = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if gt == 0 {
		goto G
	}
	B9 = *(*int32)(unsafe.Add(a, uint32(gt)))
	if 1073741823 < B9 {
		goto G
	}
	Ca = B9 + -1
	*(*int32)(unsafe.Add(a, uint32(gt))) = Ca
	if Ca != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, gt)
	a = m.M
G:
	if r == 0 {
		goto H
	}
	Cb = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < Cb {
		goto H
	}
	Cc = Cb + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = Cc
	if Cc != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
H:
	gu = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if gu == 0 {
		goto I
	}
	Cd = *(*int32)(unsafe.Add(a, uint32(gu)))
	if 1073741823 < Cd {
		goto I
	}
	Ce = Cd + -1
	*(*int32)(unsafe.Add(a, uint32(gu))) = Ce
	if Ce != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, gu)
	a = m.M
I:
	if q == 0 {
		goto J
	}
	Cf = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < Cf {
		goto J
	}
	Cg = Cf + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = Cg
	if Cg != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
J:
	Ch = m.G1
	Fn3304(m, Ch+71808, D, Ch+2006)
	a = m.M
	Ci = v
	dW = w
	dX = x
	Cj = 0
	Ck = y
	dY = z
	dZ = A
	Cl = B
	Cm = C
	Cn = E
	d0 = F
	Co = G
	d1 = H
	d2 = I
	Cp = J
	Cq = K
	Cr = L
	Cs = N
	d3 = O
	d4 = P
	d5 = Q
	d6 = R
	d7 = S
d4:
	if d0 == 0 {
		goto K
	}
	Ct = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < Ct {
		goto K
	}
	Cu = Ct + -1
	*(*int32)(unsafe.Add(a, uint32(d0))) = Cu
	if Cu != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, d0)
	a = m.M
K:
	if d2 == 0 {
		goto L
	}
	Cv = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < Cv {
		goto L
	}
	Cw = Cv + -1
	*(*int32)(unsafe.Add(a, uint32(d2))) = Cw
	if Cw != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, d2)
	a = m.M
L:
	if d1 == 0 {
		goto M
	}
	Cx = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < Cx {
		goto M
	}
	Cy = Cx + -1
	*(*int32)(unsafe.Add(a, uint32(d1))) = Cy
	if Cy != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, d1)
	a = m.M
M:
	if dY == 0 {
		goto N
	}
	Cz = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < Cz {
		goto N
	}
	CA = Cz + -1
	*(*int32)(unsafe.Add(a, uint32(dY))) = CA
	if CA != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, dY)
	a = m.M
N:
	if d7 == 0 {
		goto O
	}
	CB = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < CB {
		goto O
	}
	CC = CB + -1
	*(*int32)(unsafe.Add(a, uint32(d7))) = CC
	if CC != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, d7)
	a = m.M
O:
	if d6 == 0 {
		goto P
	}
	CD = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < CD {
		goto P
	}
	CE = CD + -1
	*(*int32)(unsafe.Add(a, uint32(d6))) = CE
	if CE != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, d6)
	a = m.M
P:
	if d5 == 0 {
		goto Q
	}
	CF = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < CF {
		goto Q
	}
	CG = CF + -1
	*(*int32)(unsafe.Add(a, uint32(d5))) = CG
	if CG != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, d5)
	a = m.M
Q:
	if dX == 0 {
		goto R
	}
	CH = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < CH {
		goto R
	}
	CI = CH + -1
	*(*int32)(unsafe.Add(a, uint32(dX))) = CI
	if CI != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, dX)
	a = m.M
R:
	if dW == 0 {
		goto S
	}
	CJ = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < CJ {
		goto S
	}
	CK = CJ + -1
	*(*int32)(unsafe.Add(a, uint32(dW))) = CK
	if CK != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, dW)
	a = m.M
S:
	if d4 == 0 {
		goto T
	}
	CL = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < CL {
		goto T
	}
	CM = CL + -1
	*(*int32)(unsafe.Add(a, uint32(d4))) = CM
	if CM != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, d4)
	a = m.M
T:
	if d3 == 0 {
		goto U
	}
	CN = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < CN {
		goto U
	}
	CO = CN + -1
	*(*int32)(unsafe.Add(a, uint32(d3))) = CO
	if CO != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, d3)
	a = m.M
U:
	if dZ == 0 {
		goto V
	}
	CP = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < CP {
		goto V
	}
	CQ = CP + -1
	*(*int32)(unsafe.Add(a, uint32(dZ))) = CQ
	if CQ != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, dZ)
	a = m.M
V:
	d8 = Ci
	CR = Cj
	d9 = Ck
	ea = Cl
	gv = Cm
	eb = Cn
	ec = Co
	ed = Cp
	ee = Cq
	ef = Cr
	eg = Cs
d5:
	gw = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if gw == 0 {
		goto W
	}
	CS = *(*int32)(unsafe.Add(a, uint32(gw)))
	if 1073741823 < CS {
		goto W
	}
	CT = CS + -1
	*(*int32)(unsafe.Add(a, uint32(gw))) = CT
	if CT != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, gw)
	a = m.M
W:
	if eg == 0 {
		goto X
	}
	CU = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < CU {
		goto X
	}
	CV = CU + -1
	*(*int32)(unsafe.Add(a, uint32(eg))) = CV
	if CV != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, eg)
	a = m.M
X:
	if ef == 0 {
		goto Y
	}
	CW = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < CW {
		goto Y
	}
	CX = CW + -1
	*(*int32)(unsafe.Add(a, uint32(ef))) = CX
	if CX != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ef)
	a = m.M
Y:
	if d9 == 0 {
		goto Z
	}
	CY = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < CY {
		goto Z
	}
	CZ = CY + -1
	*(*int32)(unsafe.Add(a, uint32(d9))) = CZ
	if CZ != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, d9)
	a = m.M
Z:
	if ee == 0 {
		goto aa
	}
	C0 = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < C0 {
		goto aa
	}
	C1 = C0 + -1
	*(*int32)(unsafe.Add(a, uint32(ee))) = C1
	if C1 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ee)
	a = m.M
aa:
	if ec == 0 {
		goto ab
	}
	C2 = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < C2 {
		goto ab
	}
	C3 = C2 + -1
	*(*int32)(unsafe.Add(a, uint32(ec))) = C3
	if C3 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ec)
	a = m.M
ab:
	if ed == 0 {
		goto ac
	}
	C4 = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < C4 {
		goto ac
	}
	C5 = C4 + -1
	*(*int32)(unsafe.Add(a, uint32(ed))) = C5
	if C5 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ed)
	a = m.M
ac:
	if d8 == 0 {
		goto ad
	}
	C6 = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < C6 {
		goto ad
	}
	C7 = C6 + -1
	*(*int32)(unsafe.Add(a, uint32(d8))) = C7
	if C7 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, d8)
	a = m.M
ad:
	if eb == 0 {
		goto ae
	}
	C8 = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < C8 {
		goto ae
	}
	C9 = C8 + -1
	*(*int32)(unsafe.Add(a, uint32(eb))) = C9
	if C9 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, eb)
	a = m.M
ae:
	if ea == 0 {
		goto af
	}
	Da = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < Da {
		goto af
	}
	Db = Da + -1
	*(*int32)(unsafe.Add(a, uint32(ea))) = Db
	if Db != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, ea)
	a = m.M
af:
	Dc = *(*int32)(unsafe.Add(a, uint32(gv)))
	if 1073741823 < Dc {
		goto a3
	}
	Dd = Dc + -1
	*(*int32)(unsafe.Add(a, uint32(gv))) = Dd
	if Dd != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, gv)
	a = m.M
a3:
	m.G0 = b + 176
	return CR
ag:
	gr = 0
	v = mL
	w = mM
	x = mN
	y = mO
	z = mP
	A = gr
	B = mQ
	C = l
	q = mR
	D = mS
	r = mT
	E = mU
	F = mV
	G = mW
	H = mX
	I = mY
	J = mZ
	K = m0
	L = m1
	N = gr
	O = gr
	P = gr
	Q = m2
	R = m3
	S = m4
	goto a
f:
	mL = bF
	mM = bG
	mN = bH
	mO = bI
	mP = bJ
	mQ = bK
	mR = bL
	mS = bM
	mT = bN
	mU = bO
	mV = bP
	mW = bQ
	mX = bR
	mY = bS
	mZ = bT
	m0 = bU
	m1 = 0
	m2 = bV
	m3 = bW
	m4 = bX
	goto ag
b:
	bF = af
	bG = ag
	bH = ah
	bI = 0
	bJ = ai
	bK = aj
	bL = ak
	bM = al
	bN = am
	bO = an
	bP = ao
	bQ = ap
	bR = aq
	bS = ar
	bT = as
	bU = at
	bV = au
	bW = av
	bX = aw
	goto f
a4:
	B6 = 0
	af = BQ
	ag = BR
	ah = BS
	ai = BT
	aj = BU
	ak = BV
	al = BW
	am = BX
	an = BY
	ao = BZ
	ap = B6
	aq = B0
	ar = B1
	as = B2
	at = B6
	au = B3
	av = B4
	aw = B5
	goto b
a5:
	BQ = BB
	BR = BC
	BS = BD
	BT = BE
	BU = BF
	BV = BG
	BW = BH
	BX = BI
	BY = BJ
	BZ = BK
	B0 = BL
	B1 = BM
	B2 = 0
	B3 = BN
	B4 = BO
	B5 = BP
	goto a4
ah:
	BB = 0
	BC = mx
	BD = my
	BE = mz
	BF = mA
	BG = mB
	BH = mC
	BI = mD
	BJ = mE
	BK = mF
	BL = mG
	BM = mH
	BN = mI
	BO = mJ
	BP = mK
	goto a5
ai:
	mx = mk
	my = ml
	mz = mm
	mA = mn
	mB = mo
	mC = mp
	mD = mq
	mE = 0
	mF = mr
	mG = ms
	mH = mt
	mI = mu
	mJ = mv
	mK = mw
	goto ah
aj:
	mk = lZ
	ml = l9
	mm = ma
	mn = 0
	mo = mb
	mp = mc
	mq = md
	mr = me
	ms = mf
	mt = mg
	mu = mh
	mv = mi
	mw = mj
	goto ai
i:
	Bz = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < Bz {
		goto a6
	}
	BA = Bz + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = BA
	if BA != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
	lZ = cx
	l9 = cy
	ma = cz
	mb = cI
	mc = cA
	md = cC
	me = cB
	mf = cD
	mg = cE
	mh = cF
	mi = cG
	mj = cH
	goto aj
h:
	lY = 0
	cx = lY
	cy = lY
	cz = co
	bE = cp
	cA = cq
	cB = cr
	cC = lY
	cD = cs
	cE = ct
	cF = cu
	cG = cv
	cH = cw
	goto i
ak:
	cn = 0
	co = cn
	cp = s
	cq = lW
	cr = lX
	cs = cn
	ct = cn
	cu = cn
	cv = cn
	cw = cn
	goto h
a7:
	aC = 0
	v = Bn
	w = aC
	x = aC
	y = aC
	z = Bp
	A = aC
	B = Bq
	C = l
	q = Br
	D = Bs
	r = Bt
	E = Bu
	F = Bo
	G = Bv
	H = Bw
	I = Bx
	J = By
	K = aC
	L = aC
	N = aC
	O = aC
	P = aC
	Q = aC
	R = aC
	S = aC
	goto a
a8:
	Bl = *(*int32)(unsafe.Add(a, uint32(gq)))
	if 1073741823 < Bl {
		goto a9
	}
	Bm = Bl + -1
	*(*int32)(unsafe.Add(a, uint32(gq))) = Bm
	if Bm != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, gq)
	a = m.M
a9:
	dV = 0
	Bn = dV
	Bo = Bf
	Bp = Bg
	Bq = dV
	Br = cI
	Bs = Bh
	Bt = Bi
	Bu = dV
	Bv = dV
	Bw = Bj
	Bx = Bk
	By = dV
	goto a7
ba:
	Be = 0
	if lS != 0 {
		Bf = lQ
		Bg = lR
		gq = lS
		Bh = lT
		Bi = Be
		Bj = lU
		Bk = lV
		goto a8
	}
	cm = 0
	Bn = cm
	Bo = lQ
	Bp = lR
	Bq = cm
	Br = cm
	Bs = lT
	Bt = cm
	Bu = cm
	Bv = Be
	Bw = lU
	Bx = lV
	By = cm
	goto a7
al:
	Bc = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < Bc {
		goto bb
	}
	Bd = Bc + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = Bd
	if Bd != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
bb:
	Oj = Fn3425(m)
	a = m.M
	if Oj != 0 {
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = lO
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = lN
	Ok = m.G1
	Ol = m.G26
	Om = *(*int32)(unsafe.Add(a, uint32(Ol)))
	On = m.Env.PyErr_Format(m, Om, Ok+41674, b+80)
	a = m.M
d6:
	lP = 0
	lQ = 0
	lR = lP
	lS = bZ
	lT = 117
	lU = lP
	lV = lP
	goto ba
bc:
	u = 0
	v = u
	w = u
	x = u
	y = u
	z = u
	A = u
	B = u
	C = l
	q = A9
	D = Ba
	r = Bb
	E = u
	F = f
	G = u
	H = e
	I = g
	J = u
	K = u
	L = u
	N = u
	O = u
	P = u
	Q = u
	R = u
	S = u
	goto a
bd:
	A9 = A7
	Ba = A8
	Bb = 0
	goto bc
be:
	Em = m.G1
	o0 = *(*int32)(unsafe.Add(a, uint32(Em)+uint32(_consts[17])))
	En = *(*int32)(unsafe.Add(a, uint32(ex)+4))
	o1 = *(*int32)(unsafe.Add(a, uint32(En)+72))
	if o1 == 0 {
		goto d7
	}
	Eo = m.T0[o1].(func(*base.Module, int32, int32) int32)(m, ex, o0)
	a = m.M
	a0 = Eo
d8:
	o2 = 119
	if a0 != 0 {
		goto d9
	}
	A7 = 0
	A8 = o2
	goto bd
d0:
	DL = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(DL)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = gJ
	nP = *(*int32)(unsafe.Add(a, uint32(gJ)))
	if 1073741823 < nP {
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(gJ))) = nP + 1
ea:
	gK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = gK
	gL = gK
	b0 = gK
eb:
	DM = *(*int32)(unsafe.Add(a, uint32(b)+168))
	aL = *(*int32)(unsafe.Add(a, uint32(DM+gL<<2+16)))
	nQ = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < nQ {
		nR = gL
		goto ec
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = nQ + 1
	DN = *(*int32)(unsafe.Add(a, uint32(b)+156))
	nR = DN
ec:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = nR + 1
	nS = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	DO = m.G25
	if nS == DO {
		goto bf
	}
	DP = m.G5
	if aL == DP {
		goto bf
	}
	nT = m.G1
	DQ = *(*int32)(unsafe.Add(a, uint32(nS)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = nT + 21491
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = DQ
	DR = m.G13
	DS = *(*int32)(unsafe.Add(a, uint32(DR)))
	DT = m.Env.PyErr_Format(m, DS, nT+21069, b)
	a = m.M
	nU = 0
	g4 = b0
	g5 = l
	g6 = nU
	g7 = 271
	g8 = aL
	g9 = nU
	goto a2
d2:
	nl = *(*int32)(unsafe.Add(a, uint32(s)+4))
	Dp = m.G32
	if nl == Dp {
		goto ed
	}
	Dq = m.G37
	if nl != Dq {
		goto ee
	}
	nm = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if nm != 3 {
		cJ = nm
		goto bg
	}
	nn = *(*int32)(unsafe.Add(a, uint32(s)+12))
	gy = *(*int32)(unsafe.Add(a, uint32(nn)))
	no = *(*int32)(unsafe.Add(a, uint32(gy)))
	if 1073741823 < no {
		gz = nn
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(gy))) = no + 1
	Dr = *(*int32)(unsafe.Add(a, uint32(s)+12))
	gz = Dr
ef:
	gA = *(*int32)(unsafe.Add(a, uint32(gz)+4))
	np = *(*int32)(unsafe.Add(a, uint32(gA)))
	if 1073741823 < np {
		nq = gz
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(gA))) = np + 1
	Ds = *(*int32)(unsafe.Add(a, uint32(s)+12))
	nq = Ds
eg:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = gA
	gB = *(*int32)(unsafe.Add(a, uint32(nq)+8))
	nr = *(*int32)(unsafe.Add(a, uint32(gB)))
	if 1073741823 < nr {
		goto eh
	}
	*(*int32)(unsafe.Add(a, uint32(gB))) = nr + 1
eh:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gB
	cK = gy
bh:
	nz = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < nz {
		f = cK
		goto p
	}
	nA = nz + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = nA
	if nA == 0 {
		nI = s
		nJ = cK
		goto bi
	}
	f = cK
p:
	g = *(*int32)(unsafe.Add(a, uint32(b)+168))
	gG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = gG
	e = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gG
	nK = m.G1
	DG = *(*int32)(unsafe.Add(a, uint32(nK)+uint32(_consts[19])))
	gH = *(*int32)(unsafe.Add(a, uint32(nK)+uint32(_consts[20])))
	DH = *(*int32)(unsafe.Add(a, uint32(gH)+12))
	cL = m.Env.X_PyDict_GetItem_KnownHash(m, DG, gH, DH)
	a = m.M
	if cL == gG {
		goto ei
	}
	nL = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < nL {
		goto ej
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = nL + 1
ej:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cL
	ex = cL
	goto be
aZ:
	Di = *(*int32)(unsafe.Add(a, uint32(ei)+152))
	m9 = m.T0[Di].(func(*base.Module, int32, int32) int32)(m, ei, 0)
	a = m.M
	if m9 != 0 {
		l = m9
		goto dX
	}
	na = 0
	nb = 89
	nc = m.G5
	nd = *(*int32)(unsafe.Add(a, uint32(nc)))
	if 1073741823 < nd {
		ej = nc
		ek = na
		el = nb
		goto E
	}
	ne = m.G5
	*(*int32)(unsafe.Add(a, uint32(ne))) = nd + 1
	ej = ne
	ek = na
	el = nb
	goto E
dY:
	nf = 0
	ng = m.Env.PyObject_IsTrue(m, l3)
	a = m.M
	if nf <= ng {
		nh = ng
		goto dZ
	}
	ej = l
	ek = nf
	el = 116
	goto E
bi:
	m.Env.X_Py_Dealloc(m, nI)
	a = m.M
	f = nJ
	goto p
ek:
	nB = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < nB {
		goto bj
	}
	nC = nB + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = nC
	if nC != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
bj:
	DA = m.G1
	DB = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	en = *(*int32)(unsafe.Add(a, uint32(DB)+112))
	bZ = m.T0[en].(func(*base.Module, int32) int32)(m, aa)
	a = m.M
	if bZ != 0 {
		goto el
	}
	lN = DA + 21106
	lO = 0
	goto al
bk:
	lW = 117
	lX = 0
	goto ak
ee:
	aa = m.Env.PyObject_GetIter(m, s)
	a = m.M
	if aa != 0 {
		goto ek
	}
	goto bk
em:
	em = *(*int32)(unsafe.Add(a, uint32(s)+16))
	nw = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < nw {
		goto en
	}
	*(*int32)(unsafe.Add(a, uint32(em))) = nw + 1
en:
	gD = *(*int32)(unsafe.Add(a, uint32(s)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = gD
	nx = *(*int32)(unsafe.Add(a, uint32(gD)))
	if 1073741823 < nx {
		goto eo
	}
	*(*int32)(unsafe.Add(a, uint32(gD))) = nx + 1
eo:
	gE = *(*int32)(unsafe.Add(a, uint32(s)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gE
	ny = *(*int32)(unsafe.Add(a, uint32(gE)))
	if 1073741823 < ny {
		cK = em
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(gE))) = ny + 1
	cK = em
	goto bh
bg:
	if cJ < 4 {
		goto ep
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 3
	Dt = m.G1
	Du = m.G26
	Dv = *(*int32)(unsafe.Add(a, uint32(Du)))
	Dw = m.Env.PyErr_Format(m, Dv, Dt+104471, b+48)
	a = m.M
	goto bk
ed:
	ns = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if ns == 3 {
		goto em
	}
	cJ = ns
	goto bg
ep:
	gC = 0
	nt = 117
	if cJ < gC {
		lW = nt
		lX = gC
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cJ
	nu = m.G1
	if cJ == 1 {
		goto eq
	}
	nv = 21106
er:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = nu + nv
	Dx = m.G26
	Dy = *(*int32)(unsafe.Add(a, uint32(Dx)))
	Dz = m.Env.PyErr_Format(m, Dy, nu+41674, b+64)
	a = m.M
	lW = nt
	lX = gC
	goto ak
eq:
	nv = 104795
	goto er
el:
	nD = m.T0[en].(func(*base.Module, int32) int32)(m, aa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = nD
	DC = m.G1
	if nD == 0 {
		lN = DC + 104795
		lO = 1
		goto al
	}
	nE = m.T0[en].(func(*base.Module, int32) int32)(m, aa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = nE
	DD = m.G1
	if nE == 0 {
		lN = DD + 21106
		lO = 2
		goto al
	}
	nF = 0
	DE = m.T0[en].(func(*base.Module, int32) int32)(m, aa)
	a = m.M
	DF = Fn3415(m, DE, 3)
	a = m.M
	if !(nF <= DF) {
		gF = 0
		Bf = gF
		Bg = nF
		gq = bZ
		Bh = 117
		Bi = aa
		Bj = gF
		Bk = gF
		goto a8
	}
	nG = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < nG {
		f = bZ
		goto p
	}
	nH = nG + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = nH
	if nH != 0 {
		f = bZ
		goto p
	}
	nI = aa
	nJ = bZ
	goto bi
ei:
	nM = m.Env.PyErr_Occurred(m)
	a = m.M
	if nM == 0 {
		goto bl
	}
	DI = m.G17
	DJ = *(*int32)(unsafe.Add(a, uint32(DI)))
	DK = m.Env.PyErr_GivenExceptionMatches(m, nM, DJ)
	a = m.M
	if DK != 0 {
		goto es
	}
	nN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = nN
	nO = nN
et:
	A7 = nO
	A8 = 119
	goto bd
bl:
	gI = Fn3307(m, gH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = gI
	if gI != 0 {
		ex = gI
		goto be
	}
	nO = 0
	goto et
es:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bl
am:
	oQ = 0
	g4 = aL
	g5 = l
	g6 = oQ
	g7 = g2
	g8 = oQ
	g9 = g3
	goto a2
eu:
	gM = *(*int32)(unsafe.Add(a, uint32(b)+168))
	n5 = *(*int32)(unsafe.Add(a, uint32(gM)))
	if 1073741823 < n5 {
		goto bm
	}
	n6 = n5 + -1
	*(*int32)(unsafe.Add(a, uint32(gM))) = n6
	if n6 != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, gM)
	a = m.M
bm:
	n7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = n7
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = l4
	n8 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < n8 {
		goto ev
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = n8 + 1
ev:
	gN = 276
	cM = m.Env.PyDict_New(m)
	a = m.M
	if cM == 0 {
		cQ = gN
		cR = n7
		goto j
	}
	DX = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = DX
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cM
	n9 = m.G1
	DY = *(*int32)(unsafe.Add(a, uint32(n9)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = DY
	DZ = *(*int32)(unsafe.Add(a, uint32(n9)+uint32(_consts[22])))
	oa = 0
	D0 = m.Env.PyObject_VectorcallMethod(m, DZ, b+112, int32(-2147483645), oa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = D0
	eq = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if eq == oa {
		goto an
	}
	ob = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < ob {
		goto an
	}
	oc = ob + -1
	*(*int32)(unsafe.Add(a, uint32(eq))) = oc
	if oc != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, eq)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	od = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < od {
		goto bn
	}
	oe = od + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = oe
	if oe != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
bn:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if bl != 0 {
		goto ew
	}
	g2 = gN
	g3 = 0
	goto am
bf:
	if b0 == 0 {
		goto ao
	}
	nV = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < nV {
		goto ao
	}
	nW = nV + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = nW
	if nW != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = l4
	nX = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < nX {
		goto ex
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = nX + 1
ex:
	DU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = DU
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = l4
	DV = m.G1
	DW = *(*int32)(unsafe.Add(a, uint32(DV)+uint32(_consts[23])))
	nY = 0
	eo = m.Env.PyObject_VectorcallMethod(m, DW, b+112, int32(-2147483645), nY)
	a = m.M
	ep = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if ep == nY {
		goto ap
	}
	nZ = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < nZ {
		goto ap
	}
	n0 = nZ + -1
	*(*int32)(unsafe.Add(a, uint32(ep))) = n0
	if n0 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ep)
	a = m.M
ap:
	n1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = n1
	if eo == 0 {
		g2 = 272
		g3 = n1
		goto am
	}
	n2 = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < n2 {
		goto bo
	}
	n3 = n2 + -1
	*(*int32)(unsafe.Add(a, uint32(eo))) = n3
	if n3 != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, eo)
	a = m.M
bo:
	n4 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if n4 < 3 {
		gL = n4
		b0 = aL
		goto eb
	}
	goto eu
bp:
	oP = 0
	oS = oP
	oT = aL
	oU = l
	oV = oL
	oW = oM
	oX = oN
	oY = oP
	oZ = oO
	goto d3
j:
	oK = 0
	oL = oK
	oM = cQ
	oN = oK
	oO = cR
	goto bp
ew:
	of = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < of {
		goto ey
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = of + 1
ey:
	og = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = og
	D1 = m.G1
	D2 = *(*int32)(unsafe.Add(a, uint32(D1)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bl
	D3 = m.Env.PyObject_VectorcallMethod(m, D2, b+112, int32(-2147483647), og)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = D3
	oh = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < oh {
		goto bq
	}
	oi = oh + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = oi
	if oi != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
bq:
	gO = *(*int32)(unsafe.Add(a, uint32(b)+164))
	oj = *(*int32)(unsafe.Add(a, uint32(gO)))
	if 1073741823 < oj {
		goto br
	}
	ok = oj + -1
	*(*int32)(unsafe.Add(a, uint32(gO))) = ok
	if ok != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, gO)
	a = m.M
br:
	gP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gP
	er = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if er == gP {
		cQ = gN
		cR = gP
		goto j
	}
	ol = *(*int32)(unsafe.Add(a, uint32(er)))
	if 1073741823 < ol {
		goto bs
	}
	om = ol + -1
	*(*int32)(unsafe.Add(a, uint32(er))) = om
	if om != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, er)
	a = m.M
bs:
	gQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gQ
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = gQ
	cN = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cN
	if cN == 0 {
		D4 = m.G1
		D5 = m.G6
		D6 = *(*int32)(unsafe.Add(a, uint32(D5)))
		m.Env.PyErr_SetString(m, D6, D4+40175)
		a = m.M
		g2 = 277
		g3 = gQ
		goto am
	}
	on = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < on {
		oo = cN
		goto ez
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = on + 1
	D7 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	oo = D7
ez:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = oo
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	op = b + 116
	oq = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(oq)+uint32(_consts[25])))
	gR = *(*int32)(unsafe.Add(a, uint32(es)+4))
	D8 = *(*int32)(unsafe.Add(a, uint32(oq)+uint32(_consts[26])))
	if gR != D8 {
		goto eA
	}
	or = 24
eB:
	os = *(*int32)(unsafe.Add(a, uint32(es+or)))
	if os == 0 {
		goto bt
	}
	Eb = m.T0[os].(func(*base.Module, int32, int32, int32, int32) int32)(m, es, op, -2147483646, 0)
	a = m.M
	aY = Eb
eC:
	gS = *(*int32)(unsafe.Add(a, uint32(b)+160))
	ot = *(*int32)(unsafe.Add(a, uint32(gS)))
	if 1073741823 < ot {
		goto bu
	}
	ou = ot + -1
	*(*int32)(unsafe.Add(a, uint32(gS))) = ou
	if ou != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, gS)
	a = m.M
bu:
	cO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cO
	et = 277
	if aY == cO {
		cQ = et
		cR = cO
		goto j
	}
	Ed = m.G1
	ov = *(*int32)(unsafe.Add(a, uint32(Ed)+uint32(_consts[27])))
	Ee = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	ow = *(*int32)(unsafe.Add(a, uint32(Ee)+72))
	if ow == 0 {
		goto eD
	}
	Ef = m.T0[ow].(func(*base.Module, int32, int32) int32)(m, aY, ov)
	a = m.M
	gT = Ef
eE:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = gT
	if gT != 0 {
		goto eF
	}
	oL = 0
	oM = et
	oN = aY
	oO = cO
	goto bp
bt:
	Ec = m.Env.PyObject_VectorcallDict(m, es, op, int32(-2147483646), int32(0))
	a = m.M
	aY = Ec
	goto eC
eA:
	D9 = int32(*(*uint8)(unsafe.Add(a, uint32(gR)+85)))
	if D9&8 == 0 {
		goto bt
	}
	Ea = *(*int32)(unsafe.Add(a, uint32(gR)+28))
	or = Ea
	goto eB
eD:
	Eg = m.Env.PyObject_GetAttr(m, aY, ov)
	a = m.M
	gT = Eg
	goto eE
eF:
	ox = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < ox {
		goto bv
	}
	oy = ox + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = oy
	if oy != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
bv:
	cP = m.Env.PyDict_Copy(m, l8)
	a = m.M
	if cP == 0 {
		cQ = et
		cR = cO
		goto j
	}
	gU = *(*int32)(unsafe.Add(a, uint32(b)+160))
	Eh = *(*int32)(unsafe.Add(a, uint32(gU)+4))
	Ei = m.G22
	if Eh == Ei {
		goto eG
	}
	eu = -2147483644
	ev = b + 112 | 4
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l1
	Ej = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Ej
	Ek = *(*int32)(unsafe.Add(a, uint32(b)+160))
	El = m.Env.PyObject_VectorcallDict(m, Ek, ev, eu, cP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = El
	ew = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if ew == 0 {
		goto ar
	}
	oD = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < oD {
		goto ar
	}
	oE = oD + -1
	*(*int32)(unsafe.Add(a, uint32(ew))) = oE
	if oE != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, ew)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	oF = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < oF {
		goto bw
	}
	oG = oF + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = oG
	if oG != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
bw:
	g0 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	oH = *(*int32)(unsafe.Add(a, uint32(g0)))
	if 1073741823 < oH {
		goto bx
	}
	oI = oH + -1
	*(*int32)(unsafe.Add(a, uint32(g0))) = oI
	if oI != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, g0)
	a = m.M
bx:
	g1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = g1
	oJ = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if oJ == g1 {
		cQ = et
		cR = g1
		goto j
	}
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aZ
	d8 = aZ
	CR = oJ
	d9 = aZ
	ea = aL
	gv = l
	eb = aZ
	ec = aZ
	ed = aZ
	ee = aZ
	ef = aZ
	eg = aZ
	goto d5
eG:
	gV = *(*int32)(unsafe.Add(a, uint32(gU)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gV
	gW = *(*int32)(unsafe.Add(a, uint32(gU)+8))
	oz = *(*int32)(unsafe.Add(a, uint32(gV)))
	if 1073741823 < oz {
		goto eH
	}
	*(*int32)(unsafe.Add(a, uint32(gV))) = oz + 1
eH:
	oA = *(*int32)(unsafe.Add(a, uint32(gW)))
	if 1073741823 < oA {
		goto eI
	}
	*(*int32)(unsafe.Add(a, uint32(gW))) = oA + 1
eI:
	gX = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = gW
	gY = 5
	gZ = b + 112
	oB = *(*int32)(unsafe.Add(a, uint32(gX)))
	if 1073741823 < oB {
		eu = gY
		ev = gZ
		goto aq
	}
	oC = oB + -1
	*(*int32)(unsafe.Add(a, uint32(gX))) = oC
	if oC != 0 {
		eu = gY
		ev = gZ
		goto aq
	}
	m.Env.X_Py_Dealloc(m, gX)
	a = m.M
	eu = gY
	ev = gZ
	goto aq
d7:
	Ep = m.Env.PyObject_GetAttr(m, ex, o0)
	a = m.M
	a0 = Ep
	goto d8
d9:
	ha = *(*int32)(unsafe.Add(a, uint32(b)+168))
	o3 = *(*int32)(unsafe.Add(a, uint32(ha)))
	if 1073741823 < o3 {
		goto by
	}
	o4 = o3 + -1
	*(*int32)(unsafe.Add(a, uint32(ha))) = o4
	if o4 != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, ha)
	a = m.M
by:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	Eq = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	Er = m.G22
	if Eq == Er {
		goto eJ
	}
	o9 = b + 112 | 4
	cS = a0
	pa = -2147483645
eK:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = l8
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l3
	Es = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Es
	pb = 0
	d = Fn3295(m, cS, o9, pa, pb)
	a = m.M
	ey = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if ey == pb {
		goto as
	}
	pc = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < pc {
		goto as
	}
	pd = pc + -1
	*(*int32)(unsafe.Add(a, uint32(ey))) = pd
	if pd != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, ey)
	a = m.M
as:
	hd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = hd
	pe = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < pe {
		goto bz
	}
	pf = pe + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = pf
	if pf != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
bz:
	if d != 0 {
		goto eL
	}
	A9 = 0
	Ba = o2
	Bb = hd
	goto bc
eJ:
	hb = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = hb
	hc = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	o5 = *(*int32)(unsafe.Add(a, uint32(hb)))
	if 1073741823 < o5 {
		goto eM
	}
	*(*int32)(unsafe.Add(a, uint32(hb))) = o5 + 1
eM:
	o6 = *(*int32)(unsafe.Add(a, uint32(hc)))
	if 1073741823 < o6 {
		goto eN
	}
	*(*int32)(unsafe.Add(a, uint32(hc))) = o6 + 1
eN:
	o7 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < o7 {
		goto bA
	}
	o8 = o7 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = o8
	if o8 != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
bA:
	o9 = b + 112
	cS = hc
	pa = 4
	goto eK
eL:
	pg = m.G1
	Et = *(*int32)(unsafe.Add(a, uint32(pg)+uint32(_consts[19])))
	he = *(*int32)(unsafe.Add(a, uint32(pg)+uint32(_consts[28])))
	Eu = *(*int32)(unsafe.Add(a, uint32(he)+12))
	ez = m.Env.X_PyDict_GetItem_KnownHash(m, Et, he, Eu)
	a = m.M
	if ez == 0 {
		goto eO
	}
	ph = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < ph {
		goto eP
	}
	*(*int32)(unsafe.Add(a, uint32(ez))) = ph + 1
eP:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ez
eQ:
	Ey = m.G1
	pk = *(*int32)(unsafe.Add(a, uint32(Ey)+uint32(_consts[29])))
	Ez = *(*int32)(unsafe.Add(a, uint32(d)+4))
	pl = *(*int32)(unsafe.Add(a, uint32(Ez)+72))
	if pl == 0 {
		goto eR
	}
	EA = m.T0[pl].(func(*base.Module, int32, int32) int32)(m, d, pk)
	a = m.M
	hg = EA
eS:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = hg
	if hg != 0 {
		goto eT
	}
	A3 = 122
eU:
	A4 = 0
	A5 = A3
	A6 = hd
eV:
	W = 0
	v = W
	w = W
	x = W
	y = W
	z = d
	A = W
	B = W
	C = l
	q = A4
	D = A5
	r = A6
	E = W
	F = f
	G = W
	H = e
	I = g
	J = W
	K = W
	L = W
	N = W
	O = W
	P = W
	Q = W
	R = W
	S = W
	goto a
eO:
	pi = m.Env.PyErr_Occurred(m)
	a = m.M
	if pi == 0 {
		goto bB
	}
	Ev = m.G17
	Ew = *(*int32)(unsafe.Add(a, uint32(Ev)))
	Ex = m.Env.PyErr_GivenExceptionMatches(m, pi, Ew)
	a = m.M
	if Ex != 0 {
		goto eW
	}
	hf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = hf
	A4 = hf
	A5 = 120
	A6 = hf
	goto eV
bB:
	pj = Fn3307(m, he)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = pj
	if pj != 0 {
		goto eQ
	}
	A3 = 120
	goto eU
eW:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bB
eR:
	EB = m.Env.PyObject_GetAttr(m, d, pk)
	a = m.M
	hg = EB
	goto eS
eT:
	hh = *(*int32)(unsafe.Add(a, uint32(b)+164))
	EC = *(*int32)(unsafe.Add(a, uint32(hh)+4))
	ED = m.G22
	if EC == ED {
		goto eX
	}
	a1 = 0
	eA = -2147483646
	eB = b + 112 | 4
at:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = f
	EE = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = EE
	EF = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(EF)+uint32(_consts[30])))
	if bm == 0 {
		pA = a1
		goto eY
	}
	pq = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < pq {
		goto eZ
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = pq + 1
eZ:
	EG = *(*int32)(unsafe.Add(a, uint32(b)+164))
	h = m.Env.PyObject_Vectorcall(m, EG, eB, eA, bm)
	a = m.M
	if a1 == 0 {
		goto au
	}
	pr = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < pr {
		goto au
	}
	ps = pr + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = ps
	if ps != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
au:
	hm = *(*int32)(unsafe.Add(a, uint32(b)+168))
	pt = *(*int32)(unsafe.Add(a, uint32(hm)))
	if 1073741823 < pt {
		goto bC
	}
	pu = pt + -1
	*(*int32)(unsafe.Add(a, uint32(hm))) = pu
	if pu != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, hm)
	a = m.M
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	pv = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < pv {
		goto bD
	}
	pw = pv + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = pw
	if pw != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
bD:
	hn = *(*int32)(unsafe.Add(a, uint32(b)+164))
	px = *(*int32)(unsafe.Add(a, uint32(hn)))
	if 1073741823 < px {
		goto bE
	}
	py = px + -1
	*(*int32)(unsafe.Add(a, uint32(hn))) = py
	if py != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, hn)
	a = m.M
bE:
	pz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = pz
	if h != 0 {
		goto e0
	}
	pA = pz
eY:
	lQ = f
	lR = d
	lS = pA
	lT = 120
	lU = e
	lV = g
	goto ba
eX:
	hi = *(*int32)(unsafe.Add(a, uint32(hh)+8))
	cT = *(*int32)(unsafe.Add(a, uint32(hh)+12))
	pm = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < pm {
		goto e1
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = pm + 1
e1:
	pn = *(*int32)(unsafe.Add(a, uint32(hi)))
	if 1073741823 < pn {
		goto e2
	}
	*(*int32)(unsafe.Add(a, uint32(hi))) = pn + 1
e2:
	hj = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = hi
	hk = 3
	hl = b + 112
	po = *(*int32)(unsafe.Add(a, uint32(hj)))
	if 1073741823 < po {
		a1 = cT
		eA = hk
		eB = hl
		goto at
	}
	pp = po + -1
	*(*int32)(unsafe.Add(a, uint32(hj))) = pp
	if pp != 0 {
		a1 = cT
		eA = hk
		eB = hl
		goto at
	}
	m.Env.X_Py_Dealloc(m, hj)
	a = m.M
	a1 = cT
	eA = hk
	eB = hl
	goto at
e0:
	EH = m.G1
	pB = *(*int32)(unsafe.Add(a, uint32(EH)+uint32(_consts[31])))
	EI = *(*int32)(unsafe.Add(a, uint32(h)+4))
	pC = *(*int32)(unsafe.Add(a, uint32(EI)+72))
	if pC == 0 {
		goto e3
	}
	EJ = m.T0[pC].(func(*base.Module, int32, int32) int32)(m, h, pB)
	a = m.M
	i = EJ
e4:
	pD = 0
	if i != 0 {
		goto e5
	}
	U = 0
	v = U
	w = U
	x = U
	y = U
	z = d
	A = U
	B = U
	C = l
	q = U
	D = 126
	r = pD
	E = U
	F = f
	G = U
	H = e
	I = g
	J = U
	K = U
	L = U
	N = U
	O = U
	P = U
	Q = U
	R = U
	S = h
	goto a
e3:
	EK = m.Env.PyObject_GetAttr(m, h, pB)
	a = m.M
	i = EK
	goto e4
e5:
	EL = m.G1
	pE = *(*int32)(unsafe.Add(a, uint32(EL)+uint32(_consts[32])))
	EM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	pF = *(*int32)(unsafe.Add(a, uint32(EM)+72))
	if pF == 0 {
		goto e6
	}
	EN = m.T0[pF].(func(*base.Module, int32, int32) int32)(m, d, pE)
	a = m.M
	bn = EN
e7:
	if bn != 0 {
		goto e8
	}
	dS = 129
	dT = pD
	dU = e
q:
	AU = 0
	AV = dS
	AW = dT
	AX = dU
e9:
	AY = 0
	AZ = AU
	A0 = AV
	A1 = AW
	A2 = AX
fa:
	gj = AY
	gk = AZ
	gl = A0
	gm = A1
	gn = 0
	gp = A2
av:
	ae = 0
	v = ae
	w = ae
	x = ae
	y = ae
	z = d
	A = ae
	B = gj
	C = l
	q = gk
	D = gl
	r = gm
	E = gn
	F = f
	G = ae
	H = gp
	I = g
	J = ae
	K = ae
	L = ae
	N = ae
	O = ae
	P = ae
	Q = ae
	R = i
	S = h
	goto a
e6:
	EO = m.Env.PyObject_GetAttr(m, d, pE)
	a = m.M
	bn = EO
	goto e7
e8:
	pG = 0
	EP = m.G1
	EQ = *(*int32)(unsafe.Add(a, uint32(EP)+uint32(_consts[33])))
	ER = m.Env.PyObject_SetItem(m, l4, EQ, bn)
	a = m.M
	if !(pG <= ER) {
		co = d
		cp = bn
		cq = 129
		cr = f
		cs = e
		ct = g
		cu = pG
		cv = i
		cw = h
		goto h
	}
	pH = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < pH {
		goto bF
	}
	pI = pH + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = pI
	if pI != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
bF:
	eC = 0
	ES = m.G1
	ET = *(*int32)(unsafe.Add(a, uint32(ES)+uint32(_consts[34])))
	EU = m.Env.PyObject_SetItem(m, l4, ET, g)
	a = m.M
	if !(eC <= EU) {
		dS = 130
		dT = eC
		dU = e
		goto q
	}
	EV = m.G5
	if e == EV {
		EW = m.G1
		EX = m.G13
		EY = *(*int32)(unsafe.Add(a, uint32(EX)))
		m.Env.PyErr_SetString(m, EY, EW+49899)
		a = m.M
		EZ = m.G5
		dS = 131
		dT = eC
		dU = EZ
		goto q
	}
	E0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	E1 = m.G10
	if E0 != E1 {
		goto fb
	}
	pJ = m.Env.PyDict_Copy(m, e)
	a = m.M
	if pJ != 0 {
		aM = pJ
		goto bG
	}
	AT = eC
fc:
	dS = 131
	dT = AT
	dU = e
	goto q
bG:
	E3 = m.G5
	if i != E3 {
		goto fd
	}
	E4 = m.G1
	E5 = m.G13
	E6 = *(*int32)(unsafe.Add(a, uint32(E5)))
	m.Env.PyErr_SetString(m, E6, E4+49899)
	a = m.M
	E7 = m.G5
	co = d
	cp = aM
	cq = 131
	cr = f
	cs = e
	ct = g
	cu = 0
	cv = E7
	cw = h
	goto h
fb:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = e
	eD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = eD
	E2 = m.G10
	pK = Fn3295(m, E2, b+116, -2147483647, eD)
	a = m.M
	if pK == eD {
		AT = eD
		goto fc
	}
	aM = pK
	goto bG
fd:
	E8 = m.Env.PyDict_Update(m, aM, i)
	a = m.M
	if -1 < E8 {
		goto fe
	}
	pL = 131
	ho = 0
	E9 = m.G4
	Fa = *(*int32)(unsafe.Add(a, uint32(E9)))
	Fb = m.Env.PyErr_ExceptionMatches(m, Fa)
	a = m.M
	if Fb == ho {
		co = d
		cp = aM
		cq = pL
		cr = f
		cs = e
		ct = g
		cu = ho
		cv = i
		cw = h
		goto h
	}
	Fc = *(*int32)(unsafe.Add(a, uint32(i)+4))
	Fd = *(*int32)(unsafe.Add(a, uint32(Fc)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Fd
	Fe = m.G1
	Ff = m.G13
	Fg = *(*int32)(unsafe.Add(a, uint32(Ff)))
	Fh = m.Env.PyErr_Format(m, Fg, Fe+43708, b+16)
	a = m.M
	co = d
	cp = aM
	cq = pL
	cr = f
	cs = e
	ct = g
	cu = ho
	cv = i
	cw = h
	goto h
fe:
	pM = 0
	Fi = m.G1
	Fj = *(*int32)(unsafe.Add(a, uint32(Fi)+uint32(_consts[35])))
	Fk = m.Env.PyObject_SetItem(m, l4, Fj, aM)
	a = m.M
	if !(pM <= Fk) {
		co = d
		cp = aM
		cq = 131
		cr = f
		cs = e
		ct = g
		cu = pM
		cv = i
		cw = h
		goto h
	}
	pN = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < pN {
		goto bH
	}
	pO = pN + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = pO
	if pO != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
bH:
	pP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = pP
	pQ = m.G1
	Fl = *(*int32)(unsafe.Add(a, uint32(pQ)+uint32(_consts[19])))
	hp = *(*int32)(unsafe.Add(a, uint32(pQ)+uint32(_consts[36])))
	Fm = *(*int32)(unsafe.Add(a, uint32(hp)+12))
	cU = m.Env.X_PyDict_GetItem_KnownHash(m, Fl, hp, Fm)
	a = m.M
	if cU == pP {
		goto ff
	}
	pR = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < pR {
		ax = cU
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(cU))) = pR + 1
	ax = cU
bI:
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if bo != 0 {
		goto fg
	}
	Fq = m.G1
	Fr = m.G6
	Fs = *(*int32)(unsafe.Add(a, uint32(Fr)))
	m.Env.PyErr_SetString(m, Fs, Fq+40175)
	a = m.M
	pV = 0
	AY = pV
	AZ = pV
	A0 = 133
	A1 = ax
	A2 = e
	goto fa
ff:
	pS = m.Env.PyErr_Occurred(m)
	a = m.M
	if pS == 0 {
		goto bJ
	}
	Fn = m.G17
	Fo = *(*int32)(unsafe.Add(a, uint32(Fn)))
	Fp = m.Env.PyErr_GivenExceptionMatches(m, pS, Fo)
	a = m.M
	if Fp != 0 {
		goto fh
	}
	pT = 0
	AU = pT
	AV = 133
	AW = pT
	AX = e
	goto e9
bJ:
	pU = Fn3307(m, hp)
	a = m.M
	if pU != 0 {
		ax = pU
		goto bI
	}
	dS = 133
	dT = 0
	dU = e
	goto q
fh:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bJ
fg:
	pW = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < pW {
		goto fi
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = pW + 1
fi:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	pX = b + 116
	pY = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(pY)+uint32(_consts[25])))
	hq = *(*int32)(unsafe.Add(a, uint32(eE)+4))
	Ft = *(*int32)(unsafe.Add(a, uint32(pY)+uint32(_consts[26])))
	if hq != Ft {
		goto fj
	}
	pZ = 24
fk:
	p0 = *(*int32)(unsafe.Add(a, uint32(eE+pZ)))
	if p0 == 0 {
		goto bK
	}
	Fw = m.T0[p0].(func(*base.Module, int32, int32, int32, int32) int32)(m, eE, pX, -2147483646, 0)
	a = m.M
	hr = Fw
fl:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = hr
	p1 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < p1 {
		cV = hr
		goto fm
	}
	p2 = p1 + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = p2
	if p2 != 0 {
		goto fn
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
fn:
	Fy = *(*int32)(unsafe.Add(a, uint32(b)+160))
	cV = Fy
fm:
	hs = 0
	ht = 133
	if cV == hs {
		lM = hs
		goto aw
	}
	Fz = m.G1
	p3 = *(*int32)(unsafe.Add(a, uint32(Fz)+uint32(_consts[27])))
	FA = *(*int32)(unsafe.Add(a, uint32(cV)+4))
	p4 = *(*int32)(unsafe.Add(a, uint32(FA)+72))
	if p4 == 0 {
		goto fo
	}
	FB = m.T0[p4].(func(*base.Module, int32, int32) int32)(m, cV, p3)
	a = m.M
	aN = FB
fp:
	if aN == 0 {
		lM = hs
		goto aw
	}
	hu = *(*int32)(unsafe.Add(a, uint32(b)+160))
	p5 = *(*int32)(unsafe.Add(a, uint32(hu)))
	if 1073741823 < p5 {
		goto bL
	}
	p6 = p5 + -1
	*(*int32)(unsafe.Add(a, uint32(hu))) = p6
	if p6 != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, hu)
	a = m.M
bL:
	p7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = p7
	p8 = m.Env.PyDict_Copy(m, l8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = p8
	if p8 != 0 {
		goto fq
	}
	gj = 0
	gk = aN
	gl = ht
	gm = ax
	gn = p7
	gp = e
	goto av
bK:
	Fx = m.Env.PyObject_VectorcallDict(m, eE, pX, int32(-2147483646), int32(0))
	a = m.M
	hr = Fx
	goto fl
fj:
	Fu = int32(*(*uint8)(unsafe.Add(a, uint32(hq)+85)))
	if Fu&8 == 0 {
		goto bK
	}
	Fv = *(*int32)(unsafe.Add(a, uint32(hq)+28))
	pZ = Fv
	goto fk
aw:
	AS = 0
	gj = AS
	gk = AS
	gl = ht
	gm = ax
	gn = lM
	gp = e
	goto av
fo:
	FC = m.Env.PyObject_GetAttr(m, cV, p3)
	a = m.M
	aN = FC
	goto fp
fq:
	FD = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	FE = m.G22
	if FD == FE {
		goto fr
	}
	cW = aN
	hx = 0
	qd = -2147483644
	qe = b + 112 | 4
fs:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = hx
	FF = *(*int32)(unsafe.Add(a, uint32(b)+160))
	FG = Fn3295(m, cW, qe, qd, FF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = FG
	Fn3280(m, hx)
	a = m.M
	hy = *(*int32)(unsafe.Add(a, uint32(b)+160))
	qf = *(*int32)(unsafe.Add(a, uint32(hy)))
	if 1073741823 < qf {
		goto bM
	}
	qg = qf + -1
	*(*int32)(unsafe.Add(a, uint32(hy))) = qg
	if qg != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, hy)
	a = m.M
bM:
	qh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = qh
	qi = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < qi {
		goto bN
	}
	qj = qi + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = qj
	if qj != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
bN:
	FH = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if FH == 0 {
		lM = qh
		goto aw
	}
	FI = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	FJ = m.G22
	if FI == FJ {
		goto ft
	}
	qo = b + 116
	qp = -2147483646
	cX = ax
fu:
	FK = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = FK
	FL = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = FL
	FM = m.G1
	FN = *(*int32)(unsafe.Add(a, uint32(FM)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = FN
	qq = 0
	c = Fn3295(m, cX, qo, qp, qq)
	a = m.M
	FO = *(*int32)(unsafe.Add(a, uint32(b)+164))
	Fn3280(m, FO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = qq
	hB = *(*int32)(unsafe.Add(a, uint32(b)+168))
	qr = *(*int32)(unsafe.Add(a, uint32(hB)))
	if 1073741823 < qr {
		goto bO
	}
	qs = qr + -1
	*(*int32)(unsafe.Add(a, uint32(hB))) = qs
	if qs != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, hB)
	a = m.M
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	qt = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < qt {
		goto bP
	}
	qu = qt + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = qu
	if qu != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
bP:
	qv = 0
	if c != 0 {
		goto fv
	}
	hC = 0
	gj = hC
	gk = hC
	gl = ht
	gm = hC
	gn = qv
	gp = e
	goto av
fr:
	hv = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	hw = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	p9 = *(*int32)(unsafe.Add(a, uint32(hw)))
	if 1073741823 < p9 {
		goto fw
	}
	*(*int32)(unsafe.Add(a, uint32(hw))) = p9 + 1
fw:
	qa = *(*int32)(unsafe.Add(a, uint32(hv)))
	if 1073741823 < qa {
		goto fx
	}
	*(*int32)(unsafe.Add(a, uint32(hv))) = qa + 1
fx:
	qb = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < qb {
		goto bQ
	}
	qc = qb + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = qc
	if qc != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
bQ:
	cW = hv
	hx = hw
	qd = 5
	qe = b + 112
	goto fs
ft:
	hz = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = hz
	hA = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	qk = *(*int32)(unsafe.Add(a, uint32(hz)))
	if 1073741823 < qk {
		goto fy
	}
	*(*int32)(unsafe.Add(a, uint32(hz))) = qk + 1
fy:
	ql = *(*int32)(unsafe.Add(a, uint32(hA)))
	if 1073741823 < ql {
		goto fz
	}
	*(*int32)(unsafe.Add(a, uint32(hA))) = ql + 1
fz:
	qm = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < qm {
		goto bR
	}
	qn = qm + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = qn
	if qn != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
bR:
	qo = b + 112
	qp = 3
	cX = hA
	goto fu
fv:
	FP = m.G1
	FQ = *(*int32)(unsafe.Add(a, uint32(FP)+uint32(_consts[38])))
	cY = Fn3294(m, FQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cY
	if cY != 0 {
		goto fA
	}
	hD = 0
	AO = hD
	AP = hD
	AQ = hD
	AR = qv
fB:
	aB = 0
	v = aB
	w = aB
	x = aB
	y = aB
	z = d
	A = aB
	B = AO
	C = l
	q = AP
	D = 134
	r = AQ
	E = AR
	F = f
	G = aB
	H = e
	I = g
	J = aB
	K = aB
	L = aB
	N = aB
	O = aB
	P = aB
	Q = c
	R = i
	S = h
	goto a
fA:
	FR = *(*int32)(unsafe.Add(a, uint32(cY)+4))
	FS = m.G22
	if FR == FS {
		goto fC
	}
	c0 = 0
	eF = b + 116
	eG = -2147483648
ax:
	qA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = qA
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c0
	FT = *(*int32)(unsafe.Add(a, uint32(b)+168))
	k = Fn3295(m, FT, eF, eG, qA)
	a = m.M
	Fn3280(m, c0)
	a = m.M
	hI = *(*int32)(unsafe.Add(a, uint32(b)+168))
	qB = *(*int32)(unsafe.Add(a, uint32(hI)))
	if 1073741823 < qB {
		goto bS
	}
	qC = qB + -1
	*(*int32)(unsafe.Add(a, uint32(hI))) = qC
	if qC != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, hI)
	a = m.M
bS:
	eH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eH
	if k != 0 {
		goto fD
	}
	hJ = 0
	AO = hJ
	AP = hJ
	AQ = eH
	AR = hJ
	goto fB
fC:
	hE = *(*int32)(unsafe.Add(a, uint32(cY)+8))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+12))
	qw = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < qw {
		goto fE
	}
	*(*int32)(unsafe.Add(a, uint32(cZ))) = qw + 1
fE:
	qx = *(*int32)(unsafe.Add(a, uint32(hE)))
	if 1073741823 < qx {
		goto fF
	}
	*(*int32)(unsafe.Add(a, uint32(hE))) = qx + 1
fF:
	hF = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = hE
	hG = 1
	hH = b + 112
	qy = *(*int32)(unsafe.Add(a, uint32(hF)))
	if 1073741823 < qy {
		c0 = cZ
		eF = hH
		eG = hG
		goto ax
	}
	qz = qy + -1
	*(*int32)(unsafe.Add(a, uint32(hF))) = qz
	if qz != 0 {
		c0 = cZ
		eF = hH
		eG = hG
		goto ax
	}
	m.Env.X_Py_Dealloc(m, hF)
	a = m.M
	c0 = cZ
	eF = hH
	eG = hG
	goto ax
fD:
	FU = m.G1
	qD = *(*int32)(unsafe.Add(a, uint32(FU)+uint32(_consts[39])))
	FV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	qE = *(*int32)(unsafe.Add(a, uint32(FV)+72))
	if qE == 0 {
		goto fG
	}
	FW = m.T0[qE].(func(*base.Module, int32, int32) int32)(m, c, qD)
	a = m.M
	j = FW
fH:
	if j != 0 {
		goto fI
	}
	Y = 0
	v = Y
	w = Y
	x = k
	y = Y
	z = d
	A = Y
	B = Y
	C = l
	q = Y
	D = 136
	r = eH
	E = Y
	F = f
	G = Y
	H = e
	I = g
	J = Y
	K = Y
	L = Y
	N = Y
	O = Y
	P = Y
	Q = c
	R = i
	S = h
	goto a
fG:
	FX = m.Env.PyObject_GetAttr(m, c, qD)
	a = m.M
	j = FX
	goto fH
fI:
	FY = m.G1
	FZ = *(*int32)(unsafe.Add(a, uint32(FY)+uint32(_consts[40])))
	b1 = Fn3294(m, FZ)
	a = m.M
	if b1 != 0 {
		goto fJ
	}
	ck = 137
	cl = eH
k:
	lZ = j
	l9 = k
	ma = d
	mb = 0
	mc = ck
	md = cl
	me = f
	mf = e
	mg = g
	mh = c
	mi = i
	mj = h
	goto aj
fJ:
	qF = 0
	qG = m.Env.PySequence_Contains(m, j, b1)
	a = m.M
	if !(qF <= qG) {
		cx = j
		cy = k
		cz = d
		bE = b1
		cA = 137
		cB = f
		cC = qF
		cD = e
		cE = g
		cF = c
		cG = i
		cH = h
		goto i
	}
	qH = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < qH {
		goto bT
	}
	qI = qH + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = qI
	if qI != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
bT:
	if qG != 1 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = j
	qJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < qJ {
		goto fK
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = qJ + 1
fK:
	qK = 137
	F0 = m.G1
	F1 = *(*int32)(unsafe.Add(a, uint32(F0)+uint32(_consts[40])))
	c1 = Fn3294(m, F1)
	a = m.M
	if c1 == 0 {
		AN = qK
		goto bU
	}
	F2 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = F2
	F3 = m.G1
	F4 = *(*int32)(unsafe.Add(a, uint32(F3)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c1
	hK = 0
	bp = m.Env.PyObject_VectorcallMethod(m, F4, b+112, int32(-2147483646), hK)
	a = m.M
	F5 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn3280(m, F5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = hK
	qL = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < qL {
		goto bV
	}
	qM = qL + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = qM
	if qM != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
bV:
	if bp == 0 {
		AL = qK
		AM = hK
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = j
	qN = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < qN {
		qO = j
		goto fL
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = qN + 1
	F6 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	qO = F6
fL:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = qO
	eI = 0
	F7 = m.G1
	F8 = *(*int32)(unsafe.Add(a, uint32(F7)+uint32(_consts[41])))
	b2 = m.Env.PyObject_VectorcallMethod(m, F8, b+112, int32(-2147483646), eI)
	a = m.M
	F9 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn3280(m, F9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eI
	qP = 137
	if b2 == eI {
		cx = j
		cy = k
		cz = d
		bE = bp
		cA = qP
		cB = f
		cC = eI
		cD = e
		cE = g
		cF = c
		cG = i
		cH = h
		goto i
	}
	qQ = Fn3416(m, bp, b2)
	a = m.M
	if 0 <= qQ {
		goto fM
	}
	cx = j
	cy = k
	cz = d
	bE = bp
	cA = qP
	cB = f
	cC = b2
	cD = e
	cE = g
	cF = c
	cG = i
	cH = h
	goto i
bU:
	ck = AN
	cl = 0
	goto k
bW:
	bD = 0
	af = bD
	ag = j
	ah = k
	ai = d
	aj = bD
	ak = bD
	al = AL
	am = bD
	an = bD
	ao = f
	ap = bD
	aq = e
	ar = g
	as = AM
	at = bD
	au = c
	av = i
	aw = h
	goto b
r:
	lL = 0
	mx = j
	my = k
	mz = d
	mA = lL
	mB = lL
	mC = gh
	mD = lL
	mE = gi
	mF = f
	mG = e
	mH = g
	mI = c
	mJ = i
	mK = h
	goto ah
d:
	bC = 0
	af = bC
	ag = j
	ah = k
	ai = d
	aj = bC
	ak = bC
	al = aW
	am = bC
	an = bC
	ao = f
	ap = aX
	aq = e
	ar = g
	as = bC
	at = bC
	au = c
	av = i
	aw = h
	goto b
bX:
	AK = 0
	BB = AG
	BC = j
	BD = k
	BE = d
	BF = AK
	BG = AH
	BH = AI
	BI = AJ
	BJ = AK
	BK = f
	BL = e
	BM = g
	BN = c
	BO = i
	BP = h
	goto a5
c:
	AF = 0
	AG = aJ
	AH = AF
	AI = aK
	AJ = AF
	goto bX
bY:
	if sn == 0 {
		goto fN
	}
	Hq = m.G1
	so = *(*int32)(unsafe.Add(a, uint32(Hq)+uint32(_consts[42])))
	Hr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	sp = *(*int32)(unsafe.Add(a, uint32(Hr)+76))
	if sp == 0 {
		goto fO
	}
	Hs = m.T0[sp].(func(*base.Module, int32, int32, int32) int32)(m, c, so, l5)
	a = m.M
	sq = Hs
fP:
	sr = 0
	if sr <= sq {
		goto s
	}
	ck = 155
	cl = sr
	goto k
fQ:
	sl = 0
	sm = 138
	if bq != 0 {
		cx = j
		cy = k
		cz = d
		bE = bq
		cA = sm
		cB = f
		cC = sl
		cD = e
		cE = g
		cF = c
		cG = i
		cH = h
		goto i
	}
	aW = sm
	aX = sl
	goto d
l:
	Gv = m.G1
	rm = *(*int32)(unsafe.Add(a, uint32(Gv)+uint32(_consts[43])))
	Gw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	rn = *(*int32)(unsafe.Add(a, uint32(Gw)+72))
	if rn == 0 {
		goto fR
	}
	Gx = m.T0[rn].(func(*base.Module, int32, int32) int32)(m, c, rm)
	a = m.M
	br = Gx
fS:
	h3 = 0
	eO = 146
	if br == h3 {
		gh = eO
		gi = h3
		goto r
	}
	Gz = m.G1
	GA = *(*int32)(unsafe.Add(a, uint32(Gz)+uint32(_consts[44])))
	GB = m.G11
	ro = Fn3417(m, br, GA, GB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ro
	if ro != 0 {
		goto fT
	}
	rp = 0
	mx = j
	my = k
	mz = d
	mA = rp
	mB = rp
	mC = eO
	mD = br
	mE = h3
	mF = f
	mG = e
	mH = g
	mI = c
	mJ = i
	mK = h
	goto ah
fM:
	qR = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < qR {
		goto bZ
	}
	qS = qR + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = qS
	if qS != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
bZ:
	qT = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < qT {
		goto b0
	}
	qU = qT + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = qU
	if qU != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
b0:
	if qQ == 0 {
		goto l
	}
	Ga = m.G1
	Gb = *(*int32)(unsafe.Add(a, uint32(Ga)+uint32(_consts[45])))
	c2 = Fn3294(m, Gb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = c2
	hL = 0
	hM = 138
	if c2 == hL {
		gh = hM
		gi = hL
		goto r
	}
	Gc = m.G1
	qV = *(*int32)(unsafe.Add(a, uint32(Gc)+uint32(_consts[46])))
	Gd = *(*int32)(unsafe.Add(a, uint32(c2)+4))
	qW = *(*int32)(unsafe.Add(a, uint32(Gd)+72))
	if qW == 0 {
		goto fU
	}
	Ge = m.T0[qW].(func(*base.Module, int32, int32) int32)(m, c2, qV)
	a = m.M
	hN = Ge
fV:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = hN
	if hN == 0 {
		gh = hM
		gi = hL
		goto r
	}
	hO = *(*int32)(unsafe.Add(a, uint32(b)+168))
	qX = *(*int32)(unsafe.Add(a, uint32(hO)))
	if 1073741823 < qX {
		goto b1
	}
	qY = qX + -1
	*(*int32)(unsafe.Add(a, uint32(hO))) = qY
	if qY != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, hO)
	a = m.M
b1:
	qZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = qZ
	Gg = m.G1
	Gh = *(*int32)(unsafe.Add(a, uint32(Gg)+uint32(_consts[47])))
	c3 = Fn3294(m, Gh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = c3
	if c3 != 0 {
		goto fW
	}
	gh = 139
	gi = qZ
	goto r
fU:
	Gf = m.Env.PyObject_GetAttr(m, c2, qV)
	a = m.M
	hN = Gf
	goto fV
fW:
	Gi = *(*int32)(unsafe.Add(a, uint32(c3)+4))
	Gj = m.G22
	if Gi == Gj {
		goto fX
	}
	c5 = 0
	eJ = b + 116
	eK = -2147483647
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c5
	Gk = m.G1
	Gl = *(*int32)(unsafe.Add(a, uint32(Gk)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Gl
	Gm = *(*int32)(unsafe.Add(a, uint32(b)+160))
	Gn = Fn3295(m, Gm, eJ, eK, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = Gn
	Fn3280(m, c5)
	a = m.M
	hT = *(*int32)(unsafe.Add(a, uint32(b)+160))
	q4 = *(*int32)(unsafe.Add(a, uint32(hT)))
	if 1073741823 < q4 {
		goto b2
	}
	q5 = q4 + -1
	*(*int32)(unsafe.Add(a, uint32(hT))) = q5
	if q5 != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, hT)
	a = m.M
b2:
	q6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = q6
	Go = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if Go != 0 {
		goto fY
	}
	AL = 139
	AM = q6
	goto bW
fX:
	hP = *(*int32)(unsafe.Add(a, uint32(c3)+8))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+12))
	q0 = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < q0 {
		goto fZ
	}
	*(*int32)(unsafe.Add(a, uint32(c4))) = q0 + 1
fZ:
	q1 = *(*int32)(unsafe.Add(a, uint32(hP)))
	if 1073741823 < q1 {
		goto f0
	}
	*(*int32)(unsafe.Add(a, uint32(hP))) = q1 + 1
f0:
	hQ = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = hP
	hR = 2
	hS = b + 112
	q2 = *(*int32)(unsafe.Add(a, uint32(hQ)))
	if 1073741823 < q2 {
		c5 = c4
		eJ = hS
		eK = hR
		goto ay
	}
	q3 = q2 + -1
	*(*int32)(unsafe.Add(a, uint32(hQ))) = q3
	if q3 != 0 {
		c5 = c4
		eJ = hS
		eK = hR
		goto ay
	}
	m.Env.X_Py_Dealloc(m, hQ)
	a = m.M
	c5 = c4
	eJ = hS
	eK = hR
	goto ay
fY:
	hU = *(*int32)(unsafe.Add(a, uint32(b)+164))
	Gp = *(*int32)(unsafe.Add(a, uint32(hU)+4))
	Gq = m.G22
	if Gp == Gq {
		goto f1
	}
	bq = 0
	eL = -2147483647
	eM = b + 116
az:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bq
	Gr = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Gr
	rb = m.G1
	Gs = *(*int32)(unsafe.Add(a, uint32(rb)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = Gs
	c7 = *(*int32)(unsafe.Add(a, uint32(rb)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = c7
	if c7 == 0 {
		goto fQ
	}
	rc = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < rc {
		rd = c7
		goto f2
	}
	*(*int32)(unsafe.Add(a, uint32(c7))) = rc + 1
	Gt = *(*int32)(unsafe.Add(a, uint32(b)+160))
	rd = Gt
f2:
	Gu = *(*int32)(unsafe.Add(a, uint32(b)+164))
	eN = m.Env.PyObject_Vectorcall(m, Gu, eM, eL, rd)
	a = m.M
	Fn3280(m, bq)
	a = m.M
	hZ = *(*int32)(unsafe.Add(a, uint32(b)+168))
	re = *(*int32)(unsafe.Add(a, uint32(hZ)))
	if 1073741823 < re {
		goto b3
	}
	rf = re + -1
	*(*int32)(unsafe.Add(a, uint32(hZ))) = rf
	if rf != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, hZ)
	a = m.M
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	h0 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	rg = *(*int32)(unsafe.Add(a, uint32(h0)))
	if 1073741823 < rg {
		goto b4
	}
	rh = rg + -1
	*(*int32)(unsafe.Add(a, uint32(h0))) = rh
	if rh != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, h0)
	a = m.M
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	h1 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	ri = *(*int32)(unsafe.Add(a, uint32(h1)))
	if 1073741823 < ri {
		goto b5
	}
	rj = ri + -1
	*(*int32)(unsafe.Add(a, uint32(h1))) = rj
	if rj != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, h1)
	a = m.M
b5:
	h2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = h2
	if eN == h2 {
		aW = hM
		aX = h2
		goto d
	}
	rk = *(*int32)(unsafe.Add(a, uint32(eN)))
	if 1073741823 < rk {
		goto l
	}
	rl = rk + -1
	*(*int32)(unsafe.Add(a, uint32(eN))) = rl
	if rl != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, eN)
	a = m.M
	goto l
f1:
	hV = *(*int32)(unsafe.Add(a, uint32(hU)+8))
	c6 = *(*int32)(unsafe.Add(a, uint32(hU)+12))
	q7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < q7 {
		goto f3
	}
	*(*int32)(unsafe.Add(a, uint32(c6))) = q7 + 1
f3:
	q8 = *(*int32)(unsafe.Add(a, uint32(hV)))
	if 1073741823 < q8 {
		goto f4
	}
	*(*int32)(unsafe.Add(a, uint32(hV))) = q8 + 1
f4:
	hW = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = hV
	hX = 2
	hY = b + 112
	q9 = *(*int32)(unsafe.Add(a, uint32(hW)))
	if 1073741823 < q9 {
		bq = c6
		eL = hX
		eM = hY
		goto az
	}
	ra = q9 + -1
	*(*int32)(unsafe.Add(a, uint32(hW))) = ra
	if ra != 0 {
		bq = c6
		eL = hX
		eM = hY
		goto az
	}
	m.Env.X_Py_Dealloc(m, hW)
	a = m.M
	bq = c6
	eL = hX
	eM = hY
	goto az
fR:
	Gy = m.Env.PyObject_GetAttr(m, c, rm)
	a = m.M
	br = Gy
	goto fS
fT:
	rq = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < rq {
		goto b6
	}
	rr = rq + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = rr
	if rr != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
b6:
	GC = m.G12
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if GC == b3 {
		goto b7
	}
	GD = m.G11
	if b3 == GD {
		goto b7
	}
	GE = m.G5
	if b3 != GE {
		goto f5
	}
b7:
	GF = m.G12
	eP = b3
	ru = base.B2i32(b3 != GF)
f6:
	rv = *(*int32)(unsafe.Add(a, uint32(eP)))
	if 1073741823 < rv {
		goto b8
	}
	rw = rv + -1
	*(*int32)(unsafe.Add(a, uint32(eP))) = rw
	if rw != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, eP)
	a = m.M
b8:
	GH = m.G11
	GI = m.G12
	if ru != 0 {
		goto f7
	}
	b4 = GH
f8:
	rx = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < rx {
		goto f9
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = rx + 1
f9:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = b4
	GJ = m.G1
	ry = *(*int32)(unsafe.Add(a, uint32(GJ)+uint32(_consts[51])))
	GK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	rz = *(*int32)(unsafe.Add(a, uint32(GK)+76))
	if rz == 0 {
		goto ga
	}
	GL = m.T0[rz].(func(*base.Module, int32, int32, int32) int32)(m, c, ry, b4)
	a = m.M
	rA = GL
gb:
	rB = 0
	if rA < rB {
		aW = eO
		aX = rB
		goto d
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	rC = *(*int32)(unsafe.Add(a, uint32(h4)))
	if 1073741823 < rC {
		goto b9
	}
	rD = rC + -1
	*(*int32)(unsafe.Add(a, uint32(h4))) = rD
	if rD != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, h4)
	a = m.M
b9:
	h5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = h5
	eQ = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eQ
	rE = 148
	if eQ == h5 {
		aJ = h5
		aK = rE
		goto c
	}
	GN = m.G1
	rF = *(*int32)(unsafe.Add(a, uint32(GN)+uint32(_consts[52])))
	GO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	rG = *(*int32)(unsafe.Add(a, uint32(GO)+76))
	if rG == 0 {
		goto gc
	}
	GP = m.T0[rG].(func(*base.Module, int32, int32, int32) int32)(m, c, rF, eQ)
	a = m.M
	rH = GP
gd:
	rI = 0
	if rH < rI {
		aW = rE
		aX = rI
		goto d
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	rJ = *(*int32)(unsafe.Add(a, uint32(h6)))
	if 1073741823 < rJ {
		goto ca
	}
	rK = rJ + -1
	*(*int32)(unsafe.Add(a, uint32(h6))) = rK
	if rK != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, h6)
	a = m.M
ca:
	eR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eR
	GR = m.G1
	GS = *(*int32)(unsafe.Add(a, uint32(GR)+uint32(_consts[53])))
	c8 = Fn3294(m, GS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = c8
	c9 = 150
	if c8 == eR {
		aJ = eR
		aK = c9
		goto c
	}
	GT = m.G1
	rL = *(*int32)(unsafe.Add(a, uint32(GT)+uint32(_consts[54])))
	GU = *(*int32)(unsafe.Add(a, uint32(c8)+4))
	rM = *(*int32)(unsafe.Add(a, uint32(GU)+72))
	if rM == 0 {
		goto ge
	}
	GV = m.T0[rM].(func(*base.Module, int32, int32) int32)(m, c8, rL)
	a = m.M
	h7 = GV
gf:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = h7
	if h7 == 0 {
		aJ = eR
		aK = c9
		goto c
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	rN = *(*int32)(unsafe.Add(a, uint32(h8)))
	if 1073741823 < rN {
		goto cb
	}
	rO = rN + -1
	*(*int32)(unsafe.Add(a, uint32(h8))) = rO
	if rO != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, h8)
	a = m.M
cb:
	rP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = rP
	h9 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	GX = *(*int32)(unsafe.Add(a, uint32(h9)+4))
	GY = m.G22
	if GX == GY {
		goto gg
	}
	b5 = rP
	eS = -2147483647
	eT = b + 116
aA:
	GZ = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = GZ
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b5
	G2 = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(G2)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = db
	if db != 0 {
		goto gh
	}
	ck = c9
	cl = b5
	goto k
f5:
	rs = 0
	rt = m.Env.PyObject_IsTrue(m, b3)
	a = m.M
	if rt < rs {
		aJ = rs
		aK = eO
		goto c
	}
	GG = *(*int32)(unsafe.Add(a, uint32(b)+164))
	eP = GG
	ru = base.B2i32(rt == 0)
	goto f6
f7:
	b4 = GI
	goto f8
ga:
	GM = m.Env.PyObject_SetAttr(m, c, ry, b4)
	a = m.M
	rA = GM
	goto gb
gc:
	GQ = m.Env.PyObject_SetAttr(m, c, rF, eQ)
	a = m.M
	rH = GQ
	goto gd
ge:
	GW = m.Env.PyObject_GetAttr(m, c8, rL)
	a = m.M
	h7 = GW
	goto gf
gg:
	ia = *(*int32)(unsafe.Add(a, uint32(h9)+8))
	da = *(*int32)(unsafe.Add(a, uint32(h9)+12))
	rQ = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < rQ {
		goto gi
	}
	*(*int32)(unsafe.Add(a, uint32(da))) = rQ + 1
gi:
	rR = *(*int32)(unsafe.Add(a, uint32(ia)))
	if 1073741823 < rR {
		goto gj
	}
	*(*int32)(unsafe.Add(a, uint32(ia))) = rR + 1
gj:
	ib = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ia
	ic = 2
	id = b + 112
	rS = *(*int32)(unsafe.Add(a, uint32(ib)))
	if 1073741823 < rS {
		b5 = da
		eS = ic
		eT = id
		goto aA
	}
	rT = rS + -1
	*(*int32)(unsafe.Add(a, uint32(ib))) = rT
	if rT != 0 {
		b5 = da
		eS = ic
		eT = id
		goto aA
	}
	m.Env.X_Py_Dealloc(m, ib)
	a = m.M
	b5 = da
	eS = ic
	eT = id
	goto aA
gh:
	rU = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < rU {
		rV = db
		goto gk
	}
	*(*int32)(unsafe.Add(a, uint32(db))) = rU + 1
	G3 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	rV = G3
gk:
	G7 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	G8 = m.Env.PyObject_Vectorcall(m, G7, eT, eS, rV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = G8
	Fn3280(m, b5)
	a = m.M
	ie = *(*int32)(unsafe.Add(a, uint32(b)+160))
	rW = *(*int32)(unsafe.Add(a, uint32(ie)))
	if 1073741823 < rW {
		goto cc
	}
	rX = rW + -1
	*(*int32)(unsafe.Add(a, uint32(ie))) = rX
	if rX != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, ie)
	a = m.M
cc:
	rY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = rY
	ig = *(*int32)(unsafe.Add(a, uint32(b)+168))
	rZ = *(*int32)(unsafe.Add(a, uint32(ig)))
	if 1073741823 < rZ {
		goto cd
	}
	r0 = rZ + -1
	*(*int32)(unsafe.Add(a, uint32(ig))) = r0
	if r0 != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, ig)
	a = m.M
cd:
	r1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = r1
	ih = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if ih == r1 {
		ck = c9
		cl = rY
		goto k
	}
	G9 = m.G1
	r2 = *(*int32)(unsafe.Add(a, uint32(G9)+uint32(_consts[56])))
	Ha = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r3 = *(*int32)(unsafe.Add(a, uint32(Ha)+76))
	if r3 == 0 {
		goto gl
	}
	Hb = m.T0[r3].(func(*base.Module, int32, int32, int32) int32)(m, c, r2, ih)
	a = m.M
	r4 = Hb
gm:
	r5 = 0
	if r4 < r5 {
		aW = c9
		aX = r5
		goto d
	}
	ii = *(*int32)(unsafe.Add(a, uint32(b)+164))
	r6 = *(*int32)(unsafe.Add(a, uint32(ii)))
	if 1073741823 < r6 {
		goto ce
	}
	r7 = r6 + -1
	*(*int32)(unsafe.Add(a, uint32(ii))) = r7
	if r7 != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, ii)
	a = m.M
ce:
	r8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = r8
	Hd = m.G1
	r9 = *(*int32)(unsafe.Add(a, uint32(Hd)+uint32(_consts[56])))
	He = *(*int32)(unsafe.Add(a, uint32(c)+4))
	sa = *(*int32)(unsafe.Add(a, uint32(He)+72))
	if sa == r8 {
		goto gn
	}
	Hf = m.T0[sa].(func(*base.Module, int32, int32) int32)(m, c, r9)
	a = m.M
	bs = Hf
gp:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bs
	sb = 151
	if bs == 0 {
		AN = sb
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bs
	sc = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < sc {
		sd = bs
		goto gq
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = sc + 1
	Hh = *(*int32)(unsafe.Add(a, uint32(b)+168))
	sd = Hh
gq:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = sd
	ij = 0
	Hi = m.G1
	Hj = *(*int32)(unsafe.Add(a, uint32(Hi)+uint32(_consts[57])))
	Hk = m.Env.PyObject_VectorcallMethod(m, Hj, b+112, int32(-2147483646), ij)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = Hk
	Hl = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn3280(m, Hl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ij
	ik = *(*int32)(unsafe.Add(a, uint32(b)+160))
	se = *(*int32)(unsafe.Add(a, uint32(ik)))
	if 1073741823 < se {
		goto cf
	}
	sf = se + -1
	*(*int32)(unsafe.Add(a, uint32(ik))) = sf
	if sf != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, ik)
	a = m.M
cf:
	sg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = sg
	eU = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if eU == sg {
		aW = sb
		aX = ij
		goto d
	}
	sh = *(*int32)(unsafe.Add(a, uint32(eU)))
	if 1073741823 < sh {
		goto cg
	}
	si = sh + -1
	*(*int32)(unsafe.Add(a, uint32(eU))) = si
	if si != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, eU)
	a = m.M
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	Hm = m.G12
	if l5 == Hm {
		goto ch
	}
	Hn = m.G11
	if l5 == Hn {
		goto ch
	}
	Ho = m.G5
	if l5 != Ho {
		goto gr
	}
ch:
	Hp = m.G12
	sn = base.B2i32(l5 == Hp)
	goto bY
gl:
	Hc = m.Env.PyObject_SetAttr(m, c, r2, ih)
	a = m.M
	r4 = Hc
	goto gm
gn:
	Hg = m.Env.PyObject_GetAttr(m, c, r9)
	a = m.M
	bs = Hg
	goto gp
gr:
	sj = 0
	sk = m.Env.PyObject_IsTrue(m, l5)
	a = m.M
	if sj <= sk {
		sn = sk
		goto bY
	}
	ck = 154
	cl = sj
	goto k
aB:
	AE = 0
	mk = j
	ml = k
	mm = d
	mn = lJ
	mo = AE
	mp = lK
	mq = AE
	mr = f
	ms = e
	mt = g
	mu = c
	mv = i
	mw = h
	goto ai
ci:
	lJ = 0
	lK = AD
	goto aB
cj:
	lJ = AC
	lK = 159
	goto aB
ck:
	ks = *(*int32)(unsafe.Add(a, uint32(b)+164))
	xu = *(*int32)(unsafe.Add(a, uint32(ks)))
	if 1073741823 < xu {
		goto cl
	}
	xv = xu + -1
	*(*int32)(unsafe.Add(a, uint32(ks))) = xv
	if xv != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, ks)
	a = m.M
cl:
	dD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dD
	aG = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dD
	xw = 163
	LV = *(*int32)(unsafe.Add(a, uint32(l)+16))
	xx = m.Env.PySequence_Contains(m, LV, ab)
	a = m.M
	if xx < dD {
		lG = dD
		lH = xw
		goto aC
	}
	if xx != 1 {
		goto cm
	}
	xy = 0
	LW = *(*int32)(unsafe.Add(a, uint32(l)+12))
	xz = m.Env.PySequence_Contains(m, LW, ab)
	a = m.M
	if xy <= xz {
		goto gs
	}
	dE = 0
	Av = dE
	Aw = dE
	Ax = dE
	Ay = xw
	Az = dE
	AA = dE
	AB = xy
gt:
	cj = 0
	v = Av
	w = j
	x = k
	y = cj
	z = d
	A = cj
	B = Aw
	C = l
	q = Ax
	D = Ay
	r = Az
	E = AA
	F = f
	G = cj
	H = e
	I = g
	J = AB
	K = cj
	L = cj
	N = cj
	O = aG
	P = ab
	Q = c
	R = i
	S = h
	goto a
cn:
	AG = xt
	AH = 0
	AI = iD
	AJ = aA
	goto bX
s:
	Iq = m.G1
	tj = *(*int32)(unsafe.Add(a, uint32(Iq)+uint32(_consts[58])))
	Ir = *(*int32)(unsafe.Add(a, uint32(c)+4))
	tk = *(*int32)(unsafe.Add(a, uint32(Ir)+76))
	if tk == 0 {
		goto gu
	}
	Is = m.G11
	It = m.T0[tk].(func(*base.Module, int32, int32, int32) int32)(m, c, tj, Is)
	a = m.M
	tl = It
gv:
	tm = 0
	if tm <= tl {
		goto gw
	}
	lJ = tm
	lK = 202
	goto aB
fN:
	il = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = il
	im = 0
	eV = 157
	if il == im {
		aJ = im
		aK = eV
		goto c
	}
	Hu = m.G1
	Hv = *(*int32)(unsafe.Add(a, uint32(Hu)+uint32(_consts[42])))
	ss = Fn3417(m, c, Hv, il)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ss
	if ss == 0 {
		aJ = im
		aK = eV
		goto c
	}
	in = *(*int32)(unsafe.Add(a, uint32(b)+164))
	st = *(*int32)(unsafe.Add(a, uint32(in)))
	if 1073741823 < st {
		goto co
	}
	su = st + -1
	*(*int32)(unsafe.Add(a, uint32(in))) = su
	if su != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, in)
	a = m.M
co:
	sv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = sv
	Hw = m.G1
	sw = *(*int32)(unsafe.Add(a, uint32(Hw)+uint32(_consts[22])))
	io = *(*int32)(unsafe.Add(a, uint32(b)+160))
	Hx = *(*int32)(unsafe.Add(a, uint32(io)+4))
	sx = *(*int32)(unsafe.Add(a, uint32(Hx)+72))
	if sx == sv {
		goto gx
	}
	Hy = m.T0[sx].(func(*base.Module, int32, int32) int32)(m, io, sw)
	a = m.M
	ip = Hy
gy:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ip
	if ip == 0 {
		AD = eV
		goto ci
	}
	iq = *(*int32)(unsafe.Add(a, uint32(b)+160))
	sy = *(*int32)(unsafe.Add(a, uint32(iq)))
	if 1073741823 < sy {
		goto cp
	}
	sz = sy + -1
	*(*int32)(unsafe.Add(a, uint32(iq))) = sz
	if sz != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, iq)
	a = m.M
cp:
	eW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eW
	HA = m.G1
	HB = *(*int32)(unsafe.Add(a, uint32(b)+164))
	HC = *(*int32)(unsafe.Add(a, uint32(HA)+uint32(_consts[59])))
	sA = Fn3338(m, HB, HC, eW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = sA
	if sA == eW {
		aW = eV
		aX = eW
		goto d
	}
	ir = *(*int32)(unsafe.Add(a, uint32(b)+164))
	sB = *(*int32)(unsafe.Add(a, uint32(ir)))
	if 1073741823 < sB {
		goto cq
	}
	sC = sB + -1
	*(*int32)(unsafe.Add(a, uint32(ir))) = sC
	if sC != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, ir)
	a = m.M
cq:
	HD = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = HD
	eX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eX
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eX
	HE = m.G1
	HF = *(*int32)(unsafe.Add(a, uint32(HE)+uint32(_consts[60])))
	HG = m.G5
	bt = Fn3417(m, c, HF, HG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bt
	sD = 158
	if bt == eX {
		aJ = eX
		aK = sD
		goto c
	}
	HH = m.G12
	if bt == HH {
		goto cr
	}
	HI = m.G11
	if bt == HI {
		goto cr
	}
	HJ = m.G5
	if bt != HJ {
		goto gz
	}
cr:
	HK = m.G12
	sG = base.B2i32(bt == HK)
gA:
	dc = *(*int32)(unsafe.Add(a, uint32(b)+164))
	eY = *(*int32)(unsafe.Add(a, uint32(dc)))
	if sG != 0 {
		goto gB
	}
	if 1073741823 < eY {
		goto cs
	}
	sH = eY + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = sH
	if sH != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	is = *(*int32)(unsafe.Add(a, uint32(l)+16))
	sI = *(*int32)(unsafe.Add(a, uint32(is)))
	if 1073741823 < sI {
		bb = is
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(is))) = sI + 1
	HL = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bb = HL
ct:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	HO = m.G12
	if bb == HO {
		goto cu
	}
	HP = m.G11
	if bb == HP {
		goto cu
	}
	HQ = m.G5
	if bb != HQ {
		goto gC
	}
cu:
	HR = m.G12
	sN = base.B2i32(bb == HR)
gD:
	if sN == 0 {
		goto aD
	}
	de = *(*int32)(unsafe.Add(a, uint32(l)+16))
	HS = m.G12
	if de == HS {
		goto cv
	}
	HT = m.G11
	if de == HT {
		goto cv
	}
	HU = m.G5
	if de != HU {
		goto gE
	}
cv:
	HV = m.G12
	sQ = base.B2i32(de == HV)
gF:
	if sQ == 0 {
		goto aD
	}
	HW = *(*int32)(unsafe.Add(a, uint32(l)+16))
	it = Fn3418(m, l, HW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = it
	iu = 0
	iv = 159
	if it == iu {
		aJ = iu
		aK = iv
		goto c
	}
	sR = Fn3419(m, it)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = sR
	if sR == 0 {
		aJ = iu
		aK = iv
		goto c
	}
	iw = *(*int32)(unsafe.Add(a, uint32(b)+160))
	sS = *(*int32)(unsafe.Add(a, uint32(iw)))
	if 1073741823 < sS {
		goto cw
	}
	sT = sS + -1
	*(*int32)(unsafe.Add(a, uint32(iw))) = sT
	if sT != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, iw)
	a = m.M
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	HX = m.G12
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if HX == b6 {
		goto cx
	}
	HY = m.G11
	if b6 == HY {
		goto cx
	}
	HZ = m.G5
	if b6 != HZ {
		goto gG
	}
cx:
	H0 = m.G12
	eZ = b6
	sW = base.B2i32(b6 != H0)
gH:
	sX = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if 1073741823 < sX {
		goto cy
	}
	sY = sX + -1
	*(*int32)(unsafe.Add(a, uint32(eZ))) = sY
	if sY != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, eZ)
	a = m.M
cy:
	ix = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ix
	if sW == ix {
		goto aD
	}
	iy = m.G1
	H2 = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = H2
	sZ = 160
	H3 = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[62])))
	H4 = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[63])))
	iz = Fn3292(m, H3, b+112, 1, H4, 2)
	a = m.M
	if iz == 0 {
		aJ = ix
		aK = sZ
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = iz
	iA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = iA
	H5 = m.G1
	H6 = *(*int32)(unsafe.Add(a, uint32(H5)+uint32(_consts[61])))
	b7 = Fn3293(m, iz, H6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b7
	if b7 == iA {
		aW = sZ
		aX = iA
		goto d
	}
	H7 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if H7 != 0 {
		e0 = b7
		e1 = 0
		goto cz
	}
	s0 = *(*int32)(unsafe.Add(a, uint32(b7)))
	if s0 <= 1073741823 {
		goto gI
	}
	ab = b7
aE:
	iB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = iB
	iC = *(*int32)(unsafe.Add(a, uint32(b)+164))
	s4 = *(*int32)(unsafe.Add(a, uint32(iC)))
	if 1073741823 < s4 {
		goto cA
	}
	s5 = s4 + -1
	*(*int32)(unsafe.Add(a, uint32(iC))) = s5
	if s5 != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, iC)
	a = m.M
cA:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	H8 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bu = Fn3420(m, l, H8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bu
	s6 = 162
	if bu != 0 {
		goto gJ
	}
	ay = 0
	v = iB
	w = j
	x = k
	y = ay
	z = d
	A = ay
	B = ay
	C = l
	q = ay
	D = s6
	r = ay
	E = ay
	F = f
	G = ay
	H = e
	I = g
	J = ay
	K = ay
	L = ay
	N = ay
	O = ay
	P = ab
	Q = c
	R = i
	S = h
	goto a
fO:
	Ht = m.Env.PyObject_SetAttr(m, c, so, l5)
	a = m.M
	sq = Ht
	goto fP
gx:
	Hz = m.Env.PyObject_GetAttr(m, io, sw)
	a = m.M
	ip = Hz
	goto gy
gz:
	sE = 0
	sF = m.Env.PyObject_IsTrue(m, bt)
	a = m.M
	if sF < sE {
		aW = sD
		aX = sE
		goto d
	}
	sG = sF
	goto gA
gB:
	if 1073741823 < eY {
		dd = dc
		goto gK
	}
	*(*int32)(unsafe.Add(a, uint32(dc))) = eY + 1
	HM = *(*int32)(unsafe.Add(a, uint32(b)+164))
	dd = HM
gK:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dd
	sJ = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < sJ {
		goto cB
	}
	sK = sJ + -1
	*(*int32)(unsafe.Add(a, uint32(dd))) = sK
	if sK != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, dd)
	a = m.M
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	HN = *(*int32)(unsafe.Add(a, uint32(b)+160))
	bb = HN
	goto ct
gC:
	sL = 0
	sM = m.Env.PyObject_IsTrue(m, bb)
	a = m.M
	if sM < sL {
		AC = sL
		goto cj
	}
	sN = sM
	goto gD
aD:
	iD = 197
	aA = m.Env.PyDict_New(m)
	a = m.M
	if aA == 0 {
		AD = iD
		goto ci
	}
	s9 = 0
	Ib = m.G1
	Ic = *(*int32)(unsafe.Add(a, uint32(Ib)+uint32(_consts[64])))
	Id = m.G5
	Ie = m.Env.PyDict_SetItem(m, aA, Ic, Id)
	a = m.M
	if Ie < s9 {
		xt = s9
		goto cn
	}
	ta = 0
	tb = m.G1
	If = *(*int32)(unsafe.Add(a, uint32(tb)+uint32(_consts[65])))
	Ig = *(*int32)(unsafe.Add(a, uint32(tb)+uint32(_consts[66])))
	Ih = m.Env.PyDict_SetItem(m, aA, If, Ig)
	a = m.M
	if Ih < ta {
		xt = ta
		goto cn
	}
	tc = 0
	Ii = m.G1
	Ij = *(*int32)(unsafe.Add(a, uint32(Ii)+uint32(_consts[67])))
	Ik = *(*int32)(unsafe.Add(a, uint32(l)+12))
	Il = m.Env.PyDict_SetItem(m, aA, Ij, Ik)
	a = m.M
	if tc <= Il {
		goto gL
	}
	e2 = 0
	BQ = e2
	BR = j
	BS = k
	BT = d
	BU = e2
	BV = e2
	BW = iD
	BX = aA
	BY = e2
	BZ = f
	B0 = e
	B1 = g
	B2 = tc
	B3 = c
	B4 = i
	B5 = h
	goto a4
gE:
	sO = 0
	sP = m.Env.PyObject_IsTrue(m, de)
	a = m.M
	if sP < sO {
		AC = sO
		goto cj
	}
	sQ = sP
	goto gF
gG:
	sU = 0
	sV = m.Env.PyObject_IsTrue(m, b6)
	a = m.M
	if sV < sU {
		aW = iv
		aX = sU
		goto d
	}
	H1 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	eZ = H1
	sW = base.B2i32(sV == 0)
	goto gH
cz:
	s2 = *(*int32)(unsafe.Add(a, uint32(e0)))
	if 1073741823 < s2 {
		ab = e1
		goto aE
	}
	s3 = s2 + -1
	*(*int32)(unsafe.Add(a, uint32(e0))) = s3
	if s3 != 0 {
		ab = e1
		goto aE
	}
	m.Env.X_Py_Dealloc(m, e0)
	a = m.M
	ab = e1
	goto aE
gI:
	*(*int32)(unsafe.Add(a, uint32(b7))) = s0 + 1
	s1 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	e0 = s1
	e1 = s1
	goto cz
gJ:
	H9 = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	Ia = m.G32
	if H9 != Ia {
		goto gM
	}
	s7 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < s7 {
		goto gN
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = s7 + 1
gN:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bu
	goto ck
gM:
	s8 = m.Env.PySequence_Tuple(m, bu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = s8
	if s8 != 0 {
		goto ck
	}
	az = 0
	v = iB
	w = j
	x = k
	y = az
	z = d
	A = az
	B = az
	C = l
	q = az
	D = s6
	r = az
	E = az
	F = f
	G = az
	H = e
	I = g
	J = az
	K = az
	L = az
	N = az
	O = az
	P = ab
	Q = c
	R = i
	S = h
	goto a
gL:
	Im = m.G1
	td = *(*int32)(unsafe.Add(a, uint32(Im)+uint32(_consts[42])))
	In = *(*int32)(unsafe.Add(a, uint32(c)+4))
	te = *(*int32)(unsafe.Add(a, uint32(In)+76))
	if te == 0 {
		goto gO
	}
	Io = m.T0[te].(func(*base.Module, int32, int32, int32) int32)(m, c, td, aA)
	a = m.M
	tf = Io
gP:
	tg = 0
	if tg <= tf {
		goto gQ
	}
	mk = j
	ml = k
	mm = d
	mn = tg
	mo = 0
	mp = 196
	mq = aA
	mr = f
	ms = e
	mt = g
	mu = c
	mv = i
	mw = h
	goto ai
gO:
	Ip = m.Env.PyObject_SetAttr(m, c, td, aA)
	a = m.M
	tf = Ip
	goto gP
gQ:
	th = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < th {
		goto s
	}
	ti = th + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = ti
	if ti != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	goto s
gu:
	Iu = m.G11
	Iv = m.Env.PyObject_SetAttr(m, c, tj, Iu)
	a = m.M
	tl = Iv
	goto gv
gw:
	e3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = e3
	Iw = m.G1
	Ix = *(*int32)(unsafe.Add(a, uint32(Iw)+uint32(_consts[68])))
	tn = Fn3421(m, i, e3, Ix, b+96, b+108)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = tn
	to = 206
	if tn == e3 {
		aJ = e3
		aK = to
		goto c
	}
	a2 = b + 116
	tp = b + 112 | 4
	df = 0
	Fn3280(m, df)
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = df
	Iy = *(*int32)(unsafe.Add(a, uint32(b)+108))
	n = df
	o = df
gR:
	aO = 0
	Iz = *(*int32)(unsafe.Add(a, uint32(b)+96))
	IA = Fn3422(m, b8, Iz, b+156, b+168, b+164, Iy)
	a = m.M
	switch IA + 1 {
	case 0:
		v = aO
		w = j
		x = k
		y = aO
		z = d
		A = aO
		B = aO
		C = l
		q = df
		D = to
		r = b8
		E = aO
		F = f
		G = n
		H = e
		I = g
		J = aO
		K = o
		L = aO
		N = aO
		O = aO
		P = aO
		Q = c
		R = i
		S = h
		goto a
	case 1:
		goto gS
	default:
	}
	iE = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn3280(m, o)
	a = m.M
	tq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = tq
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	Fn3280(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = b9
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = tq
	tr = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < tr {
		ts = b9
		goto gT
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = tr + 1
	IB = *(*int32)(unsafe.Add(a, uint32(b)+168))
	ts = IB
gT:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = iE
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ts
	iF = 0
	IC = m.G1
	ID = *(*int32)(unsafe.Add(a, uint32(IC)+uint32(_consts[69])))
	IE = m.Env.PyObject_VectorcallMethod(m, ID, b+112, int32(-2147483645), iF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = IE
	IF = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn3280(m, IF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = iF
	e4 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if e4 != 0 {
		goto gU
	}
	e5 = 0
	af = e5
	ag = j
	ah = k
	ai = d
	aj = iF
	ak = e5
	al = 207
	am = b8
	an = e5
	ao = f
	ap = b9
	aq = e
	ar = g
	as = e5
	at = iE
	au = c
	av = i
	aw = h
	goto b
gS:
	tv = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < tv {
		goto cC
	}
	tw = tv + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = tw
	if tw != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
cC:
	IG = m.G12
	if l6 == IG {
		goto cD
	}
	IH = m.G11
	if l6 == IH {
		goto cD
	}
	II = m.G5
	if l6 != II {
		goto gV
	}
cD:
	IJ = m.G12
	tz = base.B2i32(l6 == IJ)
gW:
	if tz == 0 {
		goto t
	}
	iG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = iG
	IK = m.G1
	IL = *(*int32)(unsafe.Add(a, uint32(IK)+uint32(_consts[70])))
	tA = Fn3294(m, IL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = tA
	e6 = 210
	if tA == iG {
		goto cE
	}
	IM = m.G1
	IN = *(*int32)(unsafe.Add(a, uint32(IM)+uint32(_consts[71])))
	bc = Fn3294(m, IN)
	a = m.M
	if bc == 0 {
		goto cE
	}
	IO = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	IP = m.G22
	if IO == IP {
		goto gX
	}
	bv = bc
	e7 = -2147483648
	di = 0
	e8 = a2
aF:
	tF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = tF
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = di
	IQ = Fn3295(m, bv, e8, e7, tF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = IQ
	Fn3280(m, di)
	a = m.M
	tG = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < tG {
		goto cF
	}
	tH = tG + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = tH
	if tH != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
cF:
	IR = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if IR != 0 {
		goto gY
	}
	kq = 0
	kr = e6
cG:
	fN = 0
	xn = fN
	xo = kq
	xp = fN
	xq = kr
	xr = fN
	xs = fN
gZ:
	af = xn
	ag = j
	ah = k
	ai = d
	aj = xo
	ak = xp
	al = xq
	am = xr
	an = xs
	ao = f
	ap = n
	aq = e
	ar = g
	as = 0
	at = o
	au = c
	av = i
	aw = h
	goto b
gU:
	tt = *(*int32)(unsafe.Add(a, uint32(e4)))
	if 1073741823 < tt {
		goto cH
	}
	tu = tt + -1
	*(*int32)(unsafe.Add(a, uint32(e4))) = tu
	if tu != 0 {
		goto cH
	}
	m.Env.X_Py_Dealloc(m, e4)
	a = m.M
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	n = b9
	o = iE
	goto gR
cE:
	fO = 0
	xn = iG
	xo = fO
	xp = fO
	xq = e6
	xr = fO
	xs = fO
	goto gZ
gV:
	tx = 0
	ty = m.Env.PyObject_IsTrue(m, l6)
	a = m.M
	if tx <= ty {
		tz = ty
		goto gW
	}
	kq = tx
	kr = 209
	goto cG
g0:
	un = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = un
	Jn = m.G1
	Jo = *(*int32)(unsafe.Add(a, uint32(Jn)+uint32(_consts[72])))
	do = Fn3294(m, Jo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = do
	if do == un {
		goto cI
	}
	Jp = *(*int32)(unsafe.Add(a, uint32(do)+4))
	Jq = m.G22
	if Jp != Jq {
		fj = -2147483647
		fk = tp
		goto aG
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(do)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = i7
	i8 = *(*int32)(unsafe.Add(a, uint32(do)+8))
	uo = *(*int32)(unsafe.Add(a, uint32(i7)))
	if 1073741823 < uo {
		goto g1
	}
	*(*int32)(unsafe.Add(a, uint32(i7))) = uo + 1
g1:
	up = *(*int32)(unsafe.Add(a, uint32(i8)))
	if 1073741823 < up {
		goto g2
	}
	*(*int32)(unsafe.Add(a, uint32(i8))) = up + 1
g2:
	i9 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = i8
	ja = 2
	jb = b + 112
	uq = *(*int32)(unsafe.Add(a, uint32(i9)))
	if 1073741823 < uq {
		fj = ja
		fk = jb
		goto aG
	}
	ur = uq + -1
	*(*int32)(unsafe.Add(a, uint32(i9))) = ur
	if ur != 0 {
		fj = ja
		fk = jb
		goto aG
	}
	m.Env.X_Py_Dealloc(m, i9)
	a = m.M
	fj = ja
	fk = jb
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	Jr = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Jr
	Js = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(Js)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dp
	if dp == 0 {
		goto cI
	}
	us = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < us {
		ut = dp
		goto g3
	}
	*(*int32)(unsafe.Add(a, uint32(dp))) = us + 1
	Jt = *(*int32)(unsafe.Add(a, uint32(b)+160))
	ut = Jt
g3:
	Ju = *(*int32)(unsafe.Add(a, uint32(b)+164))
	fl = m.Env.PyObject_Vectorcall(m, Ju, fk, fj, ut)
	a = m.M
	Jv = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn3280(m, Jv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	jc = *(*int32)(unsafe.Add(a, uint32(b)+160))
	uu = *(*int32)(unsafe.Add(a, uint32(jc)))
	if 1073741823 < uu {
		goto cJ
	}
	uv = uu + -1
	*(*int32)(unsafe.Add(a, uint32(jc))) = uv
	if uv != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, jc)
	a = m.M
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	jd = *(*int32)(unsafe.Add(a, uint32(b)+164))
	uw = *(*int32)(unsafe.Add(a, uint32(jd)))
	if 1073741823 < uw {
		goto cK
	}
	ux = uw + -1
	*(*int32)(unsafe.Add(a, uint32(jd))) = ux
	if ux != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, jd)
	a = m.M
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	if fl != 0 {
		goto g4
	}
cI:
	je = 0
	af = V
	ag = j
	ah = k
	ai = d
	aj = je
	ak = je
	al = 217
	am = ui
	an = je
	ao = f
	ap = n
	aq = e
	ar = g
	as = p
	at = o
	au = c
	av = i
	aw = h
	goto b
cL:
	i6 = 0
	af = i6
	ag = j
	ah = k
	ai = d
	aj = i6
	ak = uj
	al = uk
	am = ul
	an = i6
	ao = f
	ap = n
	aq = e
	ar = g
	as = um
	at = o
	au = c
	av = i
	aw = h
	goto b
u:
	uj = fg
	uk = fh
	ul = 0
	um = fi
	goto cL
t:
	I2 = m.G1
	I3 = *(*int32)(unsafe.Add(a, uint32(I2)+uint32(_consts[74])))
	I4 = m.G5
	a3 = Fn3417(m, c, I3, I4)
	a = m.M
	if a3 != 0 {
		goto g5
	}
	kq = 0
	kr = 211
	goto cG
gX:
	dg = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	dh = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	tB = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < tB {
		goto g6
	}
	*(*int32)(unsafe.Add(a, uint32(dh))) = tB + 1
g6:
	tC = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < tC {
		goto g7
	}
	*(*int32)(unsafe.Add(a, uint32(dg))) = tC + 1
g7:
	iH = 1
	iI = b + 112
	tD = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < tD {
		bv = dg
		e7 = iH
		di = dh
		e8 = iI
		goto aF
	}
	tE = tD + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = tE
	if tE != 0 {
		bv = dg
		e7 = iH
		di = dh
		e8 = iI
		goto aF
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
	bv = dg
	e7 = iH
	di = dh
	e8 = iI
	goto aF
gY:
	iJ = *(*int32)(unsafe.Add(a, uint32(b)+168))
	IS = *(*int32)(unsafe.Add(a, uint32(iJ)+4))
	IT = m.G22
	if IS != IT {
		e9 = -2147483647
		fa = a2
		goto aH
	}
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = iK
	iL = *(*int32)(unsafe.Add(a, uint32(iJ)+8))
	tI = *(*int32)(unsafe.Add(a, uint32(iK)))
	if 1073741823 < tI {
		goto g8
	}
	*(*int32)(unsafe.Add(a, uint32(iK))) = tI + 1
g8:
	tJ = *(*int32)(unsafe.Add(a, uint32(iL)))
	if 1073741823 < tJ {
		goto g9
	}
	*(*int32)(unsafe.Add(a, uint32(iL))) = tJ + 1
g9:
	iM = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = iL
	iN = 2
	iO = b + 112
	tK = *(*int32)(unsafe.Add(a, uint32(iM)))
	if 1073741823 < tK {
		e9 = iN
		fa = iO
		goto aH
	}
	tL = tK + -1
	*(*int32)(unsafe.Add(a, uint32(iM))) = tL
	if tL != 0 {
		e9 = iN
		fa = iO
		goto aH
	}
	m.Env.X_Py_Dealloc(m, iM)
	a = m.M
	e9 = iN
	fa = iO
aH:
	IU = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = IU
	IV = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = IV
	IW = *(*int32)(unsafe.Add(a, uint32(b)+168))
	tM = 0
	bw = Fn3295(m, IW, fa, e9, tM)
	a = m.M
	IX = *(*int32)(unsafe.Add(a, uint32(b)+164))
	Fn3280(m, IX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = tM
	iP = *(*int32)(unsafe.Add(a, uint32(b)+160))
	tN = *(*int32)(unsafe.Add(a, uint32(iP)))
	if 1073741823 < tN {
		goto cM
	}
	tO = tN + -1
	*(*int32)(unsafe.Add(a, uint32(iP))) = tO
	if tO != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, iP)
	a = m.M
cM:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	iQ = *(*int32)(unsafe.Add(a, uint32(b)+168))
	tP = *(*int32)(unsafe.Add(a, uint32(iQ)))
	if 1073741823 < tP {
		goto cN
	}
	tQ = tP + -1
	*(*int32)(unsafe.Add(a, uint32(iQ))) = tQ
	if tQ != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, iQ)
	a = m.M
cN:
	tR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = tR
	if bw == 0 {
		fg = 0
		fh = e6
		fi = tR
		goto u
	}
	IY = m.G1
	tS = *(*int32)(unsafe.Add(a, uint32(IY)+uint32(_consts[74])))
	IZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	tT = *(*int32)(unsafe.Add(a, uint32(IZ)+76))
	if tT == 0 {
		goto ha
	}
	I0 = m.T0[tT].(func(*base.Module, int32, int32, int32) int32)(m, c, tS, bw)
	a = m.M
	tU = I0
hb:
	tV = 0
	if tV <= tU {
		goto hc
	}
	uj = 0
	uk = e6
	ul = bw
	um = tV
	goto cL
ha:
	I1 = m.Env.PyObject_SetAttr(m, c, tS, bw)
	a = m.M
	tU = I1
	goto hb
hc:
	tW = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < tW {
		goto t
	}
	tX = tW + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = tX
	if tX != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
	goto t
g5:
	I5 = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	I6 = int32(*(*uint8)(unsafe.Add(a, uint32(I5)+87)))
	if I6&32 != 0 {
		goto hd
	}
	p = a3
aI:
	dl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dl
	Je = m.G1
	Jf = *(*int32)(unsafe.Add(a, uint32(Je)+uint32(_consts[75])))
	dm = Fn3294(m, Jf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dm
	iY = 215
	if dm == dl {
		fg = dl
		fh = iY
		fi = p
		goto u
	}
	Jg = *(*int32)(unsafe.Add(a, uint32(dm)+4))
	Jh = m.G22
	if Jg != Jh {
		fe = -2147483648
		ff = a2
		goto aJ
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(dm)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = iZ
	i0 = *(*int32)(unsafe.Add(a, uint32(dm)+8))
	t8 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	if 1073741823 < t8 {
		goto he
	}
	*(*int32)(unsafe.Add(a, uint32(iZ))) = t8 + 1
he:
	t9 = *(*int32)(unsafe.Add(a, uint32(i0)))
	if 1073741823 < t9 {
		goto hf
	}
	*(*int32)(unsafe.Add(a, uint32(i0))) = t9 + 1
hf:
	i1 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = i0
	i2 = 1
	i3 = b + 112
	ua = *(*int32)(unsafe.Add(a, uint32(i1)))
	if 1073741823 < ua {
		fe = i2
		ff = i3
		goto aJ
	}
	ub = ua + -1
	*(*int32)(unsafe.Add(a, uint32(i1))) = ub
	if ub != 0 {
		fe = i2
		ff = i3
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, i1)
	a = m.M
	fe = i2
	ff = i3
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = p
	Ji = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Ji
	Jj = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(Jj)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dn
	if dn == 0 {
		fg = dl
		fh = iY
		fi = p
		goto u
	}
	uc = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < uc {
		ud = dn
		goto hg
	}
	*(*int32)(unsafe.Add(a, uint32(dn))) = uc + 1
	Jk = *(*int32)(unsafe.Add(a, uint32(b)+164))
	ud = Jk
hg:
	Jl = *(*int32)(unsafe.Add(a, uint32(b)+168))
	V = m.Env.PyObject_Vectorcall(m, Jl, ff, fe, ud)
	a = m.M
	Jm = *(*int32)(unsafe.Add(a, uint32(b)+160))
	Fn3280(m, Jm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	i4 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	ue = *(*int32)(unsafe.Add(a, uint32(i4)))
	if 1073741823 < ue {
		goto cO
	}
	uf = ue + -1
	*(*int32)(unsafe.Add(a, uint32(i4))) = uf
	if uf != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, i4)
	a = m.M
cO:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	i5 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	ug = *(*int32)(unsafe.Add(a, uint32(i5)))
	if 1073741823 < ug {
		goto cP
	}
	uh = ug + -1
	*(*int32)(unsafe.Add(a, uint32(i5))) = uh
	if uh != 0 {
		goto cP
	}
	m.Env.X_Py_Dealloc(m, i5)
	a = m.M
cP:
	ui = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ui
	if V != 0 {
		goto g0
	}
	fg = dl
	fh = iY
	fi = p
	goto u
hd:
	tY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = tY
	I7 = m.G1
	I8 = *(*int32)(unsafe.Add(a, uint32(I7)+uint32(_consts[77])))
	dj = Fn3294(m, I8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dj
	tZ = 213
	if dj == 0 {
		dk = 0
		bF = dk
		bG = j
		bH = k
		bI = tY
		bJ = d
		bK = dk
		bL = dk
		bM = tZ
		bN = dk
		bO = dk
		bP = f
		bQ = n
		bR = e
		bS = g
		bT = a3
		bU = o
		bV = c
		bW = i
		bX = h
		goto f
	}
	I9 = *(*int32)(unsafe.Add(a, uint32(dj)+4))
	Ja = m.G22
	if I9 != Ja {
		fb = -2147483647
		fc = a2
		goto aK
	}
	iR = *(*int32)(unsafe.Add(a, uint32(dj)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = iR
	iS = *(*int32)(unsafe.Add(a, uint32(dj)+8))
	t0 = *(*int32)(unsafe.Add(a, uint32(iR)))
	if 1073741823 < t0 {
		goto hh
	}
	*(*int32)(unsafe.Add(a, uint32(iR))) = t0 + 1
hh:
	t1 = *(*int32)(unsafe.Add(a, uint32(iS)))
	if 1073741823 < t1 {
		goto hi
	}
	*(*int32)(unsafe.Add(a, uint32(iS))) = t1 + 1
hi:
	iT = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = iS
	iU = 2
	iV = b + 112
	t2 = *(*int32)(unsafe.Add(a, uint32(iT)))
	if 1073741823 < t2 {
		fb = iU
		fc = iV
		goto aK
	}
	t3 = t2 + -1
	*(*int32)(unsafe.Add(a, uint32(iT))) = t3
	if t3 != 0 {
		fb = iU
		fc = iV
		goto aK
	}
	m.Env.X_Py_Dealloc(m, iT)
	a = m.M
	fb = iU
	fc = iV
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a3
	Jb = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Jb
	iW = 0
	Jc = *(*int32)(unsafe.Add(a, uint32(b)+160))
	fd = Fn3295(m, Jc, fc, fb, iW)
	a = m.M
	Jd = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn3280(m, Jd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = iW
	iX = *(*int32)(unsafe.Add(a, uint32(b)+160))
	t4 = *(*int32)(unsafe.Add(a, uint32(iX)))
	if 1073741823 < t4 {
		goto cQ
	}
	t5 = t4 + -1
	*(*int32)(unsafe.Add(a, uint32(iX))) = t5
	if t5 != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, iX)
	a = m.M
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	if fd == 0 {
		ca = 0
		mL = ca
		mM = j
		mN = k
		mO = ca
		mP = d
		mQ = ca
		mR = ca
		mS = tZ
		mT = ca
		mU = ca
		mV = f
		mW = n
		mX = e
		mY = g
		mZ = a3
		m0 = o
		m1 = iW
		m2 = c
		m3 = i
		m4 = h
		goto ag
	}
	t6 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < t6 {
		p = fd
		goto aI
	}
	t7 = t6 + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = t7
	if t7 != 0 {
		p = fd
		goto aI
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
	p = fd
	goto aI
g4:
	uy = *(*int32)(unsafe.Add(a, uint32(fl)))
	if 1073741823 < uy {
		goto cR
	}
	uz = uy + -1
	*(*int32)(unsafe.Add(a, uint32(fl))) = uz
	if uz != 0 {
		goto cR
	}
	m.Env.X_Py_Dealloc(m, fl)
	a = m.M
cR:
	Jw = m.G1
	uA = *(*int32)(unsafe.Add(a, uint32(Jw)+uint32(_consts[35])))
	Jx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	uB = *(*int32)(unsafe.Add(a, uint32(Jx)+72))
	if uB == 0 {
		goto hj
	}
	Jy = m.T0[uB].(func(*base.Module, int32, int32) int32)(m, c, uA)
	a = m.M
	aD = Jy
hk:
	uC = 221
	if aD != 0 {
		goto hl
	}
	fm = 0
	af = V
	ag = j
	ah = k
	ai = d
	aj = fm
	ak = fm
	al = uC
	am = fm
	an = fm
	ao = f
	ap = n
	aq = e
	ar = g
	as = p
	at = o
	au = c
	av = i
	aw = h
	goto b
hj:
	Jz = m.Env.PyObject_GetAttr(m, c, uA)
	a = m.M
	aD = Jz
	goto hk
hl:
	JA = m.G12
	if aD == JA {
		goto cS
	}
	JB = m.G11
	if aD == JB {
		goto cS
	}
	JC = m.G5
	if aD != JC {
		goto hm
	}
cS:
	JD = m.G12
	uF = base.B2i32(aD == JD)
hn:
	uG = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < uG {
		goto cT
	}
	uH = uG + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = uH
	if uH != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
cT:
	if uF != 0 {
		goto ho
	}
	Z = 0
v:
	Ko = m.G1
	vn = *(*int32)(unsafe.Add(a, uint32(Ko)+uint32(_consts[78])))
	Kp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	vo = *(*int32)(unsafe.Add(a, uint32(Kp)+72))
	if vo == 0 {
		goto hp
	}
	Kq = m.T0[vo].(func(*base.Module, int32, int32) int32)(m, c, vn)
	a = m.M
	jC = Kq
hq:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = jC
	jD = 0
	vp = 239
	if jC == jD {
		a7 = jD
		a8 = vp
		goto e
	}
	Ks = m.G1
	vq = *(*int32)(unsafe.Add(a, uint32(Ks)+uint32(_consts[78])))
	Kt = *(*int32)(unsafe.Add(a, uint32(k)+4))
	vr = *(*int32)(unsafe.Add(a, uint32(Kt)+72))
	if vr == 0 {
		goto hr
	}
	Ku = m.T0[vr].(func(*base.Module, int32, int32) int32)(m, k, vq)
	a = m.M
	fw = Ku
hs:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fw
	if fw == 0 {
		a7 = jD
		a8 = vp
		goto e
	}
	fx = *(*int32)(unsafe.Add(a, uint32(b)+164))
	vs = *(*int32)(unsafe.Add(a, uint32(fx)))
	if 1073741823 < vs {
		goto cU
	}
	vt = vs + -1
	*(*int32)(unsafe.Add(a, uint32(fx))) = vt
	if vt != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, fx)
	a = m.M
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	jE = *(*int32)(unsafe.Add(a, uint32(b)+168))
	vu = *(*int32)(unsafe.Add(a, uint32(jE)))
	if 1073741823 < vu {
		goto cV
	}
	vv = vu + -1
	*(*int32)(unsafe.Add(a, uint32(jE))) = vv
	if vv != 0 {
		goto cV
	}
	m.Env.X_Py_Dealloc(m, jE)
	a = m.M
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	if fx != fw {
		goto ht
	}
	vw = m.G5
	vx = *(*int32)(unsafe.Add(a, uint32(vw)))
	if 1073741823 < vx {
		a4 = vw
		goto aL
	}
	vy = m.G5
	*(*int32)(unsafe.Add(a, uint32(vy))) = vx + 1
	a4 = vy
aL:
	Kz = m.G1
	vA = *(*int32)(unsafe.Add(a, uint32(Kz)+uint32(_consts[79])))
	KA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	vB = *(*int32)(unsafe.Add(a, uint32(KA)+76))
	if vB == 0 {
		goto hu
	}
	KB = m.T0[vB].(func(*base.Module, int32, int32, int32) int32)(m, c, vA, a4)
	a = m.M
	vC = KB
hv:
	vD = 0
	if vD <= vC {
		goto hw
	}
	af = V
	ag = j
	ah = k
	ai = d
	aj = vD
	ak = 0
	al = 238
	am = a4
	an = Z
	ao = f
	ap = n
	aq = e
	ar = g
	as = p
	at = o
	au = c
	av = i
	aw = h
	goto b
aM:
	xm = 0
	bF = V
	bG = j
	bH = k
	bI = km
	bJ = d
	bK = xm
	bL = kn
	bM = ko
	bN = kp
	bO = xm
	bP = f
	bQ = n
	bR = e
	bS = g
	bT = p
	bU = o
	bV = c
	bW = i
	bX = h
	goto f
hm:
	uD = 0
	uE = m.Env.PyObject_IsTrue(m, aD)
	a = m.M
	if uD <= uE {
		uF = uE
		goto hn
	}
	km = uD
	kn = 0
	ko = uC
	kp = aD
	goto aM
cW:
	km = xj
	kn = xk
	ko = xl
	kp = 0
	goto aM
g:
	xj = bz
	xk = 0
	xl = bA
	goto cW
w:
	xj = fM
	xk = aP
	xl = dr
	goto cW
ho:
	jf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = jf
	JE = m.G1
	JF = *(*int32)(unsafe.Add(a, uint32(JE)+uint32(_consts[80])))
	dq = Fn3294(m, JF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dq
	uI = 222
	if dq == jf {
		bz = jf
		bA = uI
		goto g
	}
	JG = *(*int32)(unsafe.Add(a, uint32(dq)+4))
	JH = m.G22
	if JG != JH {
		fn = -2147483646
		fo = a2
		goto aN
	}
	jg = *(*int32)(unsafe.Add(a, uint32(dq)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = jg
	jh = *(*int32)(unsafe.Add(a, uint32(dq)+8))
	uJ = *(*int32)(unsafe.Add(a, uint32(jg)))
	if 1073741823 < uJ {
		goto hx
	}
	*(*int32)(unsafe.Add(a, uint32(jg))) = uJ + 1
hx:
	uK = *(*int32)(unsafe.Add(a, uint32(jh)))
	if 1073741823 < uK {
		goto hy
	}
	*(*int32)(unsafe.Add(a, uint32(jh))) = uK + 1
hy:
	ji = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = jh
	jj = 3
	jk = b + 112
	uL = *(*int32)(unsafe.Add(a, uint32(ji)))
	if 1073741823 < uL {
		fn = jj
		fo = jk
		goto aN
	}
	uM = uL + -1
	*(*int32)(unsafe.Add(a, uint32(ji))) = uM
	if uM != 0 {
		fn = jj
		fo = jk
		goto aN
	}
	m.Env.X_Py_Dealloc(m, ji)
	a = m.M
	fn = jj
	fo = jk
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l4
	JI = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = JI
	fp = 0
	JJ = *(*int32)(unsafe.Add(a, uint32(b)+160))
	jl = Fn3295(m, JJ, fo, fn, fp)
	a = m.M
	JK = *(*int32)(unsafe.Add(a, uint32(b)+164))
	Fn3280(m, JK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fp
	jm = *(*int32)(unsafe.Add(a, uint32(b)+160))
	uN = *(*int32)(unsafe.Add(a, uint32(jm)))
	if 1073741823 < uN {
		goto cX
	}
	uO = uN + -1
	*(*int32)(unsafe.Add(a, uint32(jm))) = uO
	if uO != 0 {
		goto cX
	}
	m.Env.X_Py_Dealloc(m, jm)
	a = m.M
cX:
	uP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = uP
	if jl == uP {
		bz = fp
		bA = uI
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = jl
	JL = m.G5
	if jl == JL {
		goto hz
	}
	fq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fq
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fq
	dr = 226
	JM = m.G1
	JN = *(*int32)(unsafe.Add(a, uint32(JM)+uint32(_consts[81])))
	bd = Fn3294(m, JN)
	a = m.M
	if bd == fq {
		bz = fq
		bA = dr
		goto g
	}
	JO = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	JP = m.G22
	if JO == JP {
		goto hA
	}
	bx = bd
	fr = -2147483647
	fs = a2
aO:
	JQ = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = JQ
	JR = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = JR
	ft = 0
	JS = Fn3295(m, bx, fs, fr, ft)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = JS
	JT = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn3280(m, JT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ft
	uU = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < uU {
		goto cY
	}
	uV = uU + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = uV
	if uV != 0 {
		goto cY
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
cY:
	JU = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if JU == 0 {
		bz = ft
		bA = dr
		goto g
	}
	aP = m.Env.PyDict_New(m)
	a = m.M
	if aP == 0 {
		bz = ft
		bA = dr
		goto g
	}
	uW = 0
	uX = m.G1
	JV = *(*int32)(unsafe.Add(a, uint32(uX)+uint32(_consts[82])))
	JW = *(*int32)(unsafe.Add(a, uint32(uX)+uint32(_consts[83])))
	JX = m.Env.PyDict_SetItem(m, aP, JV, JW)
	a = m.M
	if JX < uW {
		fM = uW
		goto w
	}
	uY = 0
	uZ = m.G1
	JY = *(*int32)(unsafe.Add(a, uint32(uZ)+uint32(_consts[84])))
	JZ = *(*int32)(unsafe.Add(a, uint32(uZ)+uint32(_consts[85])))
	J0 = m.Env.PyDict_SetItem(m, aP, JY, JZ)
	a = m.M
	if J0 < uY {
		fM = uY
		goto w
	}
	u0 = 0
	u1 = m.G1
	J1 = *(*int32)(unsafe.Add(a, uint32(u1)+uint32(_consts[86])))
	J2 = *(*int32)(unsafe.Add(a, uint32(u1)+uint32(_consts[87])))
	J3 = m.Env.PyDict_SetItem(m, aP, J1, J2)
	a = m.M
	if J3 < u0 {
		fM = u0
		goto w
	}
	jq = 0
	dt = m.G1
	J4 = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[88])))
	J5 = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[89])))
	J6 = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[19])))
	J7 = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[90])))
	jr = Fn3299(m, dt+691584, jq, J4, l, J5, J6, J7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = jr
	if jr == jq {
		fM = jq
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(jr)+76)) = aP
	du = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < du {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = du + 1
	if du == 1073741823 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = du
	if du != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
aP:
	js = *(*int32)(unsafe.Add(a, uint32(b)+164))
	J8 = *(*int32)(unsafe.Add(a, uint32(js)+4))
	J9 = m.G22
	if J8 != J9 {
		fu = -2147483647
		fv = a2
		goto aQ
	}
	jt = *(*int32)(unsafe.Add(a, uint32(js)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = jt
	ju = *(*int32)(unsafe.Add(a, uint32(js)+8))
	u2 = *(*int32)(unsafe.Add(a, uint32(jt)))
	if 1073741823 < u2 {
		goto hB
	}
	*(*int32)(unsafe.Add(a, uint32(jt))) = u2 + 1
hB:
	u3 = *(*int32)(unsafe.Add(a, uint32(ju)))
	if 1073741823 < u3 {
		goto hC
	}
	*(*int32)(unsafe.Add(a, uint32(ju))) = u3 + 1
hC:
	jv = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ju
	jw = 2
	jx = b + 112
	u4 = *(*int32)(unsafe.Add(a, uint32(jv)))
	if 1073741823 < u4 {
		fu = jw
		fv = jx
		goto aQ
	}
	u5 = u4 + -1
	*(*int32)(unsafe.Add(a, uint32(jv))) = u5
	if u5 != 0 {
		fu = jw
		fv = jx
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, jv)
	a = m.M
	fu = jw
	fv = jx
aQ:
	Ka = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Ka
	Kb = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Kb
	Kc = *(*int32)(unsafe.Add(a, uint32(b)+164))
	u6 = 0
	dv = Fn3295(m, Kc, fv, fu, u6)
	a = m.M
	Kd = *(*int32)(unsafe.Add(a, uint32(b)+160))
	Fn3280(m, Kd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = u6
	jy = *(*int32)(unsafe.Add(a, uint32(b)+168))
	u7 = *(*int32)(unsafe.Add(a, uint32(jy)))
	if 1073741823 < u7 {
		goto cZ
	}
	u8 = u7 + -1
	*(*int32)(unsafe.Add(a, uint32(jy))) = u8
	if u8 != 0 {
		goto cZ
	}
	m.Env.X_Py_Dealloc(m, jy)
	a = m.M
cZ:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	jz = *(*int32)(unsafe.Add(a, uint32(b)+164))
	u9 = *(*int32)(unsafe.Add(a, uint32(jz)))
	if 1073741823 < u9 {
		goto c0
	}
	va = u9 + -1
	*(*int32)(unsafe.Add(a, uint32(jz))) = va
	if va != 0 {
		goto c0
	}
	m.Env.X_Py_Dealloc(m, jz)
	a = m.M
c0:
	jA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = jA
	if dv == jA {
		bz = jA
		bA = dr
		goto g
	}
	Ke = m.G1
	vb = *(*int32)(unsafe.Add(a, uint32(Ke)+uint32(_consts[78])))
	Kf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	vc = *(*int32)(unsafe.Add(a, uint32(Kf)+76))
	if vc == 0 {
		goto hD
	}
	Kg = m.T0[vc].(func(*base.Module, int32, int32, int32) int32)(m, c, vb, dv)
	a = m.M
	vd = Kg
hE:
	ve = 0
	if ve <= vd {
		Z = dv
		goto v
	}
	vf = 0
	af = V
	ag = j
	ah = k
	ai = d
	aj = ve
	ak = vf
	al = 234
	am = vf
	an = dv
	ao = f
	ap = n
	aq = e
	ar = g
	as = p
	at = o
	au = c
	av = i
	aw = h
	goto b
hz:
	vg = 236
	Ki = m.G1
	Kj = *(*int32)(unsafe.Add(a, uint32(Ki)+uint32(_consts[91])))
	by = Fn3294(m, Kj)
	a = m.M
	if by == 0 {
		bz = fp
		bA = vg
		goto g
	}
	Kk = m.G1
	vh = *(*int32)(unsafe.Add(a, uint32(Kk)+uint32(_consts[78])))
	Kl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	vi = *(*int32)(unsafe.Add(a, uint32(Kl)+76))
	if vi == 0 {
		goto hF
	}
	Km = m.T0[vi].(func(*base.Module, int32, int32, int32) int32)(m, c, vh, by)
	a = m.M
	vj = Km
hG:
	vk = 0
	if vk <= vj {
		goto hH
	}
	km = vk
	kn = 0
	ko = vg
	kp = by
	goto aM
hA:
	jn = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = jn
	ds = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	uQ = *(*int32)(unsafe.Add(a, uint32(jn)))
	if 1073741823 < uQ {
		goto hI
	}
	*(*int32)(unsafe.Add(a, uint32(jn))) = uQ + 1
hI:
	uR = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < uR {
		goto hJ
	}
	*(*int32)(unsafe.Add(a, uint32(ds))) = uR + 1
hJ:
	jo = 2
	jp = b + 112
	uS = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < uS {
		bx = ds
		fr = jo
		fs = jp
		goto aO
	}
	uT = uS + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = uT
	if uT != 0 {
		bx = ds
		fr = jo
		fs = jp
		goto aO
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	bx = ds
	fr = jo
	fs = jp
	goto aO
hD:
	Kh = m.Env.PyObject_SetAttr(m, c, vb, dv)
	a = m.M
	vd = Kh
	goto hE
hF:
	Kn = m.Env.PyObject_SetAttr(m, c, vh, by)
	a = m.M
	vj = Kn
	goto hG
hH:
	jB = 0
	vl = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < vl {
		Z = jB
		goto v
	}
	vm = vl + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = vm
	if vm != 0 {
		Z = jB
		goto v
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
	Z = jB
	goto v
hp:
	Kr = m.Env.PyObject_GetAttr(m, c, vn)
	a = m.M
	jC = Kr
	goto hq
e:
	kl = 0
	bF = V
	bG = j
	bH = k
	bI = a7
	bJ = d
	bK = kl
	bL = kl
	bM = a8
	bN = kl
	bO = Z
	bP = f
	bQ = n
	bR = e
	bS = g
	bT = p
	bU = o
	bV = c
	bW = i
	bX = h
	goto f
hr:
	Kv = m.Env.PyObject_GetAttr(m, k, vq)
	a = m.M
	fw = Kv
	goto hs
ht:
	Kw = m.G1
	jF = *(*int32)(unsafe.Add(a, uint32(Kw)+uint32(_consts[78])))
	vz = *(*int32)(unsafe.Add(a, uint32(jF)))
	if 1073741823 < vz {
		a4 = jF
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(jF))) = vz + 1
	Kx = m.G1
	Ky = *(*int32)(unsafe.Add(a, uint32(Kx)+uint32(_consts[78])))
	a4 = Ky
	goto aL
hu:
	KC = m.Env.PyObject_SetAttr(m, c, vA, a4)
	a = m.M
	vC = KC
	goto hv
hw:
	vE = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < vE {
		goto c1
	}
	vF = vE + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = vF
	if vF != 0 {
		goto c1
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
c1:
	a5 = m.Env.PyDict_New(m)
	a = m.M
	if a5 != 0 {
		goto hK
	}
	dB = 0
	dC = 244
x:
	ki = dB
	kj = 0
	kk = dC
c2:
	Fn3280(m, kj)
	a = m.M
	Fn3280(m, ki)
	a = m.M
	af = V
	ag = j
	ah = k
	ai = d
	aj = 0
	ak = 0
	al = kk
	am = a5
	an = Z
	ao = f
	ap = n
	aq = e
	ar = g
	as = p
	at = o
	au = c
	av = i
	aw = h
	goto b
hK:
	vG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = vG
	KD = m.G1
	vH = *(*int32)(unsafe.Add(a, uint32(KD)+uint32(_consts[56])))
	KE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	vI = *(*int32)(unsafe.Add(a, uint32(KE)+72))
	if vI == vG {
		goto hL
	}
	KF = m.T0[vI].(func(*base.Module, int32, int32) int32)(m, c, vH)
	a = m.M
	cb = KF
hM:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cb
	jG = 0
	cc = 245
	if cb == jG {
		dB = jG
		dC = cc
		goto x
	}
	KH = m.G1
	vJ = *(*int32)(unsafe.Add(a, uint32(KH)+uint32(_consts[92])))
	KI = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	vK = *(*int32)(unsafe.Add(a, uint32(KI)+72))
	if vK == 0 {
		goto hN
	}
	KJ = m.T0[vK].(func(*base.Module, int32, int32) int32)(m, cb, vJ)
	a = m.M
	jH = KJ
hO:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = jH
	if jH == 0 {
		dB = jG
		dC = cc
		goto x
	}
	jI = *(*int32)(unsafe.Add(a, uint32(b)+164))
	vL = *(*int32)(unsafe.Add(a, uint32(jI)))
	if 1073741823 < vL {
		goto c3
	}
	vM = vL + -1
	*(*int32)(unsafe.Add(a, uint32(jI))) = vM
	if vM != 0 {
		goto c3
	}
	m.Env.X_Py_Dealloc(m, jI)
	a = m.M
c3:
	jJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = jJ
	KL = m.G5
	vN = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if KL != vN {
		goto hP
	}
	vO = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = vO + 14935
	KM = m.G4
	KN = *(*int32)(unsafe.Add(a, uint32(KM)))
	KO = m.Env.PyErr_Format(m, KN, vO+104551, b+32)
	a = m.M
	dB = jJ
	dC = cc
	goto x
hL:
	KG = m.Env.PyObject_GetAttr(m, c, vH)
	a = m.M
	cb = KG
	goto hM
hN:
	KK = m.Env.PyObject_GetAttr(m, cb, vJ)
	a = m.M
	jH = KK
	goto hO
hP:
	vP = 0
	KP = m.G1
	KQ = *(*int32)(unsafe.Add(a, uint32(KP)+uint32(_consts[68])))
	vQ = Fn3421(m, vN, vP, KQ, b+156, b+108)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = vQ
	if vQ == vP {
		dB = jJ
		dC = cc
		goto x
	}
	jK = *(*int32)(unsafe.Add(a, uint32(b)+160))
	vR = *(*int32)(unsafe.Add(a, uint32(jK)))
	if 1073741823 < vR {
		goto c4
	}
	vS = vR + -1
	*(*int32)(unsafe.Add(a, uint32(jK))) = vS
	if vS != 0 {
		goto c4
	}
	m.Env.X_Py_Dealloc(m, jK)
	a = m.M
c4:
	fy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fy
	KR = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn3280(m, KR)
	a = m.M
	vT = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = vT
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fy
	KS = *(*int32)(unsafe.Add(a, uint32(b)+108))
	vU = vT
	fz = fy
	fA = fy
hQ:
	KT = *(*int32)(unsafe.Add(a, uint32(b)+156))
	KU = Fn3422(m, vU, KT, b+96, b+164, b+160, KS)
	a = m.M
	switch KU + 1 {
	case 0:
		ki = fz
		kj = fA
		kk = cc
		goto c2
	case 1:
		goto hR
	default:
	}
	jL = *(*int32)(unsafe.Add(a, uint32(b)+164))
	Fn3280(m, fA)
	a = m.M
	jM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = jM
	dw = *(*int32)(unsafe.Add(a, uint32(b)+160))
	Fn3280(m, fz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = jM
	KV = m.G1
	vV = *(*int32)(unsafe.Add(a, uint32(KV)+uint32(_consts[93])))
	KW = *(*int32)(unsafe.Add(a, uint32(dw)+4))
	vW = *(*int32)(unsafe.Add(a, uint32(KW)+72))
	if vW == jM {
		goto hS
	}
	KX = m.T0[vW].(func(*base.Module, int32, int32) int32)(m, dw, vV)
	a = m.M
	fB = KX
hT:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fB
	if fB == 0 {
		goto c5
	}
	KZ = m.Env.PyDict_SetItem(m, a5, jL, fB)
	a = m.M
	if KZ != 0 {
		goto c5
	}
	jN = *(*int32)(unsafe.Add(a, uint32(b)+160))
	vX = *(*int32)(unsafe.Add(a, uint32(jN)))
	if 1073741823 < vX {
		goto c6
	}
	vY = vX + -1
	*(*int32)(unsafe.Add(a, uint32(jN))) = vY
	if vY != 0 {
		goto c6
	}
	m.Env.X_Py_Dealloc(m, jN)
	a = m.M
c6:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	K0 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	vU = K0
	fz = dw
	fA = jL
	goto hQ
c5:
	ki = dw
	kj = jL
	kk = cc
	goto c2
hR:
	jO = *(*int32)(unsafe.Add(a, uint32(b)+168))
	vZ = *(*int32)(unsafe.Add(a, uint32(jO)))
	if 1073741823 < vZ {
		goto c7
	}
	v0 = vZ + -1
	*(*int32)(unsafe.Add(a, uint32(jO))) = v0
	if v0 != 0 {
		goto c7
	}
	m.Env.X_Py_Dealloc(m, jO)
	a = m.M
c7:
	v1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = v1
	Fn3280(m, fA)
	a = m.M
	Fn3280(m, fz)
	a = m.M
	K1 = m.G1
	v2 = *(*int32)(unsafe.Add(a, uint32(K1)+uint32(_consts[94])))
	K2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	v3 = *(*int32)(unsafe.Add(a, uint32(K2)+76))
	if v3 == v1 {
		goto hU
	}
	K3 = m.T0[v3].(func(*base.Module, int32, int32, int32) int32)(m, c, v2, a5)
	a = m.M
	v4 = K3
hV:
	v5 = 0
	if v5 <= v4 {
		goto hW
	}
	af = V
	ag = j
	ah = k
	ai = d
	aj = v5
	ak = 0
	al = 244
	am = a5
	an = Z
	ao = f
	ap = n
	aq = e
	ar = g
	as = p
	at = o
	au = c
	av = i
	aw = h
	goto b
hS:
	KY = m.Env.PyObject_GetAttr(m, dw, vV)
	a = m.M
	fB = KY
	goto hT
hU:
	K4 = m.Env.PyObject_SetAttr(m, c, v2, a5)
	a = m.M
	v4 = K4
	goto hV
hW:
	v6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < v6 {
		goto c8
	}
	v7 = v6 + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = v7
	if v7 != 0 {
		goto c8
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
c8:
	K5 = m.G1
	v8 = *(*int32)(unsafe.Add(a, uint32(K5)+uint32(_consts[95])))
	K6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	v9 = *(*int32)(unsafe.Add(a, uint32(K6)+72))
	if v9 == 0 {
		goto hX
	}
	K7 = m.T0[v9].(func(*base.Module, int32, int32) int32)(m, d, v8)
	a = m.M
	aE = K7
hY:
	jP = 0
	wa = 248
	if aE == jP {
		a7 = jP
		a8 = wa
		goto e
	}
	K9 = m.G12
	if aE == K9 {
		goto c9
	}
	La = m.G11
	if aE == La {
		goto c9
	}
	Lb = m.G5
	if aE != Lb {
		goto hZ
	}
c9:
	Lc = m.G12
	wd = base.B2i32(aE == Lc)
h0:
	we = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < we {
		goto da
	}
	wf = we + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = wf
	if wf != 0 {
		goto da
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
da:
	if wd == 0 {
		goto h1
	}
	jQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = jQ
	Ld = m.G1
	Le = *(*int32)(unsafe.Add(a, uint32(Ld)+uint32(_consts[96])))
	dx = Fn3294(m, Le)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dx
	if dx == jQ {
		xc = jQ
		goto db
	}
	Lf = *(*int32)(unsafe.Add(a, uint32(dx)+4))
	Lg = m.G22
	if Lf != Lg {
		fC = -2147483647
		fD = a2
		goto aR
	}
	jR = *(*int32)(unsafe.Add(a, uint32(dx)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = jR
	jS = *(*int32)(unsafe.Add(a, uint32(dx)+8))
	wg = *(*int32)(unsafe.Add(a, uint32(jR)))
	if 1073741823 < wg {
		goto h2
	}
	*(*int32)(unsafe.Add(a, uint32(jR))) = wg + 1
h2:
	wh = *(*int32)(unsafe.Add(a, uint32(jS)))
	if 1073741823 < wh {
		goto h3
	}
	*(*int32)(unsafe.Add(a, uint32(jS))) = wh + 1
h3:
	jT = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = jS
	jU = 2
	jV = b + 112
	wi = *(*int32)(unsafe.Add(a, uint32(jT)))
	if 1073741823 < wi {
		fC = jU
		fD = jV
		goto aR
	}
	wj = wi + -1
	*(*int32)(unsafe.Add(a, uint32(jT))) = wj
	if wj != 0 {
		fC = jU
		fD = jV
		goto aR
	}
	m.Env.X_Py_Dealloc(m, jT)
	a = m.M
	fC = jU
	fD = jV
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	Lh = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Lh
	jW = 0
	Li = *(*int32)(unsafe.Add(a, uint32(b)+160))
	fE = Fn3295(m, Li, fD, fC, jW)
	a = m.M
	Lj = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn3280(m, Lj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = jW
	jX = *(*int32)(unsafe.Add(a, uint32(b)+160))
	wk = *(*int32)(unsafe.Add(a, uint32(jX)))
	if 1073741823 < wk {
		goto dc
	}
	wl = wk + -1
	*(*int32)(unsafe.Add(a, uint32(jX))) = wl
	if wl != 0 {
		goto dc
	}
	m.Env.X_Py_Dealloc(m, jX)
	a = m.M
dc:
	wm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = wm
	if fE == wm {
		xc = jW
		goto db
	}
	wn = *(*int32)(unsafe.Add(a, uint32(fE)))
	if 1073741823 < wn {
		goto y
	}
	wo = wn + -1
	*(*int32)(unsafe.Add(a, uint32(fE))) = wo
	if wo == 0 {
		wC = fE
		goto dd
	}
y:
	Lu = m.G1
	wD = *(*int32)(unsafe.Add(a, uint32(Lu)+uint32(_consts[97])))
	Lv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	wE = *(*int32)(unsafe.Add(a, uint32(Lv)+72))
	if wE == 0 {
		goto h4
	}
	Lw = m.T0[wE].(func(*base.Module, int32, int32) int32)(m, d, wD)
	a = m.M
	aF = Lw
h5:
	j6 = 261
	if aF == 0 {
		a7 = jP
		a8 = j6
		goto e
	}
	Ly = m.G12
	if aF == Ly {
		goto de
	}
	Lz = m.G11
	if aF == Lz {
		goto de
	}
	LA = m.G5
	if aF != LA {
		goto h6
	}
de:
	LB = m.G12
	wI = base.B2i32(aF == LB)
h7:
	wJ = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < wJ {
		goto df
	}
	wK = wJ + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = wK
	if wK != 0 {
		goto df
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
df:
	if wI == 0 {
		goto z
	}
	wL = 0
	LC = m.G1
	LD = *(*int32)(unsafe.Add(a, uint32(LC)+uint32(_consts[98])))
	wM = m.Env.PySequence_Contains(m, l4, LD)
	a = m.M
	if wM < wL {
		a7 = wL
		a8 = j6
		goto e
	}
	if wM != 0 {
		goto z
	}
	j7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = j7
	LE = m.G1
	LF = *(*int32)(unsafe.Add(a, uint32(LE)+uint32(_consts[99])))
	dA = Fn3294(m, LF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dA
	wN = 262
	if dA == j7 {
		a7 = j7
		a8 = wN
		goto e
	}
	LG = *(*int32)(unsafe.Add(a, uint32(dA)+4))
	LH = m.G22
	if LG != LH {
		fI = -2147483646
		fJ = a2
		goto aS
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(dA)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = j8
	j9 = *(*int32)(unsafe.Add(a, uint32(dA)+8))
	wO = *(*int32)(unsafe.Add(a, uint32(j8)))
	if 1073741823 < wO {
		goto h8
	}
	*(*int32)(unsafe.Add(a, uint32(j8))) = wO + 1
h8:
	wP = *(*int32)(unsafe.Add(a, uint32(j9)))
	if 1073741823 < wP {
		goto h9
	}
	*(*int32)(unsafe.Add(a, uint32(j9))) = wP + 1
h9:
	ka = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = j9
	kb = 3
	kc = b + 112
	wQ = *(*int32)(unsafe.Add(a, uint32(ka)))
	if 1073741823 < wQ {
		fI = kb
		fJ = kc
		goto aS
	}
	wR = wQ + -1
	*(*int32)(unsafe.Add(a, uint32(ka))) = wR
	if wR != 0 {
		fI = kb
		fJ = kc
		goto aS
	}
	m.Env.X_Py_Dealloc(m, ka)
	a = m.M
	fI = kb
	fJ = kc
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	LI = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = LI
	kd = 0
	LJ = *(*int32)(unsafe.Add(a, uint32(b)+164))
	fK = Fn3295(m, LJ, fJ, fI, kd)
	a = m.M
	LK = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn3280(m, LK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = kd
	ke = *(*int32)(unsafe.Add(a, uint32(b)+164))
	wS = *(*int32)(unsafe.Add(a, uint32(ke)))
	if 1073741823 < wS {
		goto dg
	}
	wT = wS + -1
	*(*int32)(unsafe.Add(a, uint32(ke))) = wT
	if wT != 0 {
		goto dg
	}
	m.Env.X_Py_Dealloc(m, ke)
	a = m.M
dg:
	wU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = wU
	if fK == wU {
		a7 = kd
		a8 = wN
		goto e
	}
	wV = *(*int32)(unsafe.Add(a, uint32(fK)))
	if 1073741823 < wV {
		goto z
	}
	wW = wV + -1
	*(*int32)(unsafe.Add(a, uint32(fK))) = wW
	if wW != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, fK)
	a = m.M
z:
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a6
	LL = m.G1
	LM = *(*int32)(unsafe.Add(a, uint32(LL)+uint32(_consts[25])))
	be = Fn3295(m, LM, b+116, -2147483646, a6)
	a = m.M
	LN = *(*int32)(unsafe.Add(a, uint32(b)+164))
	Fn3280(m, LN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = a6
	fL = 267
	if be == a6 {
		a7 = a6
		a8 = fL
		goto e
	}
	LO = m.G1
	wX = *(*int32)(unsafe.Add(a, uint32(LO)+uint32(_consts[100])))
	LP = *(*int32)(unsafe.Add(a, uint32(be)+4))
	wY = *(*int32)(unsafe.Add(a, uint32(LP)+72))
	if wY == 0 {
		goto ia
	}
	LQ = m.T0[wY].(func(*base.Module, int32, int32) int32)(m, be, wX)
	a = m.M
	kf = LQ
ib:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = kf
	if kf != 0 {
		goto ic
	}
	wZ = 0
	bF = V
	bG = j
	bH = k
	bI = a6
	bJ = d
	bK = wZ
	bL = wZ
	bM = fL
	bN = be
	bO = Z
	bP = f
	bQ = n
	bR = e
	bS = g
	bT = p
	bU = o
	bV = c
	bW = i
	bX = h
	goto f
hX:
	K8 = m.Env.PyObject_GetAttr(m, d, v8)
	a = m.M
	aE = K8
	goto hY
dh:
	xi = 0
	mL = V
	mM = j
	mN = k
	mO = xi
	mP = d
	mQ = xi
	mR = xe
	mS = xf
	mT = xg
	mU = Z
	mV = f
	mW = n
	mX = e
	mY = g
	mZ = p
	m0 = o
	m1 = xh
	m2 = c
	m3 = i
	m4 = h
	goto ag
hZ:
	wb = 0
	wc = m.Env.PyObject_IsTrue(m, aE)
	a = m.M
	if wb <= wc {
		wd = wc
		goto h0
	}
	xe = 0
	xf = wa
	xg = aE
	xh = wb
	goto dh
db:
	xd = 0
	xe = xd
	xf = 249
	xg = xd
	xh = xc
	goto dh
dd:
	m.Env.X_Py_Dealloc(m, wC)
	a = m.M
	goto y
h1:
	jY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = jY
	Lk = m.G1
	Ll = *(*int32)(unsafe.Add(a, uint32(Lk)+uint32(_consts[101])))
	dy = Fn3294(m, Ll)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dy
	if dy == jY {
		goto di
	}
	Lm = *(*int32)(unsafe.Add(a, uint32(dy)+4))
	Ln = m.G22
	if Lm != Ln {
		fF = -2147483645
		fG = tp
		goto aT
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(dy)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = jZ
	j0 = *(*int32)(unsafe.Add(a, uint32(dy)+8))
	wp = *(*int32)(unsafe.Add(a, uint32(jZ)))
	if 1073741823 < wp {
		goto id
	}
	*(*int32)(unsafe.Add(a, uint32(jZ))) = wp + 1
id:
	wq = *(*int32)(unsafe.Add(a, uint32(j0)))
	if 1073741823 < wq {
		goto ie
	}
	*(*int32)(unsafe.Add(a, uint32(j0))) = wq + 1
ie:
	j1 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = j0
	j2 = 4
	j3 = b + 112
	wr = *(*int32)(unsafe.Add(a, uint32(j1)))
	if 1073741823 < wr {
		fF = j2
		fG = j3
		goto aT
	}
	ws = wr + -1
	*(*int32)(unsafe.Add(a, uint32(j1))) = ws
	if ws != 0 {
		fF = j2
		fG = j3
		goto aT
	}
	m.Env.X_Py_Dealloc(m, j1)
	a = m.M
	fF = j2
	fG = j3
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = l7
	Lo = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = Lo
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	Lp = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Lp
	Lq = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(Lq)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dz
	if dz == 0 {
		goto di
	}
	wt = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < wt {
		wu = dz
		goto ig
	}
	*(*int32)(unsafe.Add(a, uint32(dz))) = wt + 1
	Lr = *(*int32)(unsafe.Add(a, uint32(b)+164))
	wu = Lr
ig:
	Ls = *(*int32)(unsafe.Add(a, uint32(b)+168))
	fH = m.Env.PyObject_Vectorcall(m, Ls, fG, fF, wu)
	a = m.M
	Lt = *(*int32)(unsafe.Add(a, uint32(b)+160))
	Fn3280(m, Lt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	j4 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	wv = *(*int32)(unsafe.Add(a, uint32(j4)))
	if 1073741823 < wv {
		goto dj
	}
	ww = wv + -1
	*(*int32)(unsafe.Add(a, uint32(j4))) = ww
	if ww != 0 {
		goto dj
	}
	m.Env.X_Py_Dealloc(m, j4)
	a = m.M
dj:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	j5 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	wx = *(*int32)(unsafe.Add(a, uint32(j5)))
	if 1073741823 < wx {
		goto dk
	}
	wy = wx + -1
	*(*int32)(unsafe.Add(a, uint32(j5))) = wy
	if wy != 0 {
		goto dk
	}
	m.Env.X_Py_Dealloc(m, j5)
	a = m.M
dk:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	if fH != 0 {
		goto ih
	}
di:
	wz = 0
	af = V
	ag = j
	ah = k
	ai = d
	aj = wz
	ak = jY
	al = 253
	am = wz
	an = Z
	ao = f
	ap = n
	aq = e
	ar = g
	as = p
	at = o
	au = c
	av = i
	aw = h
	goto b
ih:
	wA = *(*int32)(unsafe.Add(a, uint32(fH)))
	if 1073741823 < wA {
		goto y
	}
	wB = wA + -1
	*(*int32)(unsafe.Add(a, uint32(fH))) = wB
	if wB != 0 {
		goto y
	}
	wC = fH
	goto dd
h4:
	Lx = m.Env.PyObject_GetAttr(m, d, wD)
	a = m.M
	aF = Lx
	goto h5
h6:
	wF = 0
	wG = m.Env.PyObject_IsTrue(m, aF)
	a = m.M
	if wF <= wG {
		wI = wG
		goto h7
	}
	wH = 0
	bF = V
	bG = j
	bH = k
	bI = wF
	bJ = d
	bK = wH
	bL = wH
	bM = j6
	bN = aF
	bO = Z
	bP = f
	bQ = n
	bR = e
	bS = g
	bT = p
	bU = o
	bV = c
	bW = i
	bX = h
	goto f
ia:
	LR = m.Env.PyObject_GetAttr(m, be, wX)
	a = m.M
	kf = LR
	goto ib
ic:
	w0 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < w0 {
		goto dl
	}
	w1 = w0 + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = w1
	if w1 != 0 {
		goto dl
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
dl:
	cd = m.Env.PyDict_Copy(m, l8)
	a = m.M
	if cd == 0 {
		a7 = a6
		a8 = fL
		goto e
	}
	LS = m.G1
	LT = *(*int32)(unsafe.Add(a, uint32(b)+164))
	LU = *(*int32)(unsafe.Add(a, uint32(LS)+uint32(_consts[66])))
	w2 = Fn3338(m, LT, LU, cd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = w2
	if w2 == 0 {
		w3 = 0
		bF = V
		bG = j
		bH = k
		bI = a6
		bJ = d
		bK = w3
		bL = w3
		bM = fL
		bN = cd
		bO = Z
		bP = f
		bQ = n
		bR = e
		bS = g
		bT = p
		bU = o
		bV = c
		bW = i
		bX = h
		goto f
	}
	kg = *(*int32)(unsafe.Add(a, uint32(b)+164))
	w4 = *(*int32)(unsafe.Add(a, uint32(kg)))
	if 1073741823 < w4 {
		goto dm
	}
	w5 = w4 + -1
	*(*int32)(unsafe.Add(a, uint32(kg))) = w5
	if w5 != 0 {
		goto dm
	}
	m.Env.X_Py_Dealloc(m, kg)
	a = m.M
dm:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	w6 = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < w6 {
		goto dn
	}
	w7 = w6 + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = w7
	if w7 != 0 {
		goto dn
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
dn:
	kh = *(*int32)(unsafe.Add(a, uint32(b)+168))
	w8 = *(*int32)(unsafe.Add(a, uint32(kh)))
	if 1073741823 < w8 {
		goto do
	}
	w9 = w8 + -1
	*(*int32)(unsafe.Add(a, uint32(kh))) = w9
	if w9 != 0 {
		goto do
	}
	m.Env.X_Py_Dealloc(m, kh)
	a = m.M
do:
	xa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = xa
	xb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < xb {
		goto ii
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = xb + 1
ii:
	ce = 0
	Ci = V
	dW = j
	dX = k
	Cj = c
	Ck = ce
	dY = d
	dZ = ce
	Cl = xa
	Cm = l
	Cn = Z
	d0 = f
	Co = n
	d1 = e
	d2 = g
	Cp = p
	Cq = o
	Cr = ce
	Cs = ce
	d3 = ce
	d4 = ce
	d5 = c
	d6 = i
	d7 = h
	goto d4
dp:
	lI = 0
	Av = lI
	Aw = Ar
	Ax = As
	Ay = At
	Az = Au
	AA = lI
	AB = lI
	goto gt
aC:
	Aq = 0
	Ar = lG
	As = Aq
	At = lH
	Au = Aq
	goto dp
aU:
	dR = 0
	v = lz
	w = j
	x = k
	y = dR
	z = d
	A = fT
	B = lA
	C = l
	q = lB
	D = lC
	r = lD
	E = lE
	F = f
	G = dR
	H = e
	I = g
	J = lF
	K = dR
	L = dR
	N = dR
	O = aG
	P = ab
	Q = c
	R = i
	S = h
	goto a
aV:
	dQ = 0
	lz = lx
	lA = dQ
	lB = dQ
	lC = ly
	lD = dQ
	lE = dQ
	lF = dQ
	goto aU
dq:
	bk = 0
	v = bk
	w = j
	x = k
	y = bk
	z = d
	A = bk
	B = Am
	C = l
	q = An
	D = Ao
	r = Ap
	E = bk
	F = f
	G = bk
	H = e
	I = g
	J = bk
	K = bk
	L = bk
	N = t
	O = aG
	P = ab
	Q = c
	R = i
	S = h
	goto a
m:
	Fn3280(m, dO)
	a = m.M
	Am = 0
	An = cf
	Ao = 179
	Ap = dP
	goto dq
dr:
	lw = 0
	v = Ac
	w = j
	x = k
	y = Ad
	z = d
	A = Ae
	B = Af
	C = l
	q = Ag
	D = Ah
	r = Ai
	E = Aj
	F = f
	G = lw
	H = e
	I = g
	J = lw
	K = lw
	L = Ak
	N = Al
	O = aG
	P = ab
	Q = c
	R = i
	S = h
	goto a
aW:
	Ab = 0
	Ac = lo
	Ad = lp
	Ae = lq
	Af = Ab
	Ag = lr
	Ah = ls
	Ai = lt
	Aj = Ab
	Ak = lu
	Al = lv
	goto dr
ds:
	Aa = 0
	lo = z4
	lp = z5
	lq = z6
	lr = Aa
	ls = z7
	lt = Aa
	lu = z8
	lv = z9
	goto aW
A:
	gg = 0
	Ac = gg
	Ad = ga
	Ae = gb
	Af = gc
	Ag = gg
	Ah = gd
	Ai = gg
	Aj = gg
	Ak = ge
	Al = gf
	goto dr
n:
	ch = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ch
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ch
	Of = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Of
	Og = m.G13
	Oh = *(*int32)(unsafe.Add(a, uint32(Og)))
	dN = Fn3295(m, Oh, b+92, -2147483647, ch)
	a = m.M
	Oi = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn3280(m, Oi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ch
	f9 = 194
	if dN == ch {
		z4 = ch
		z5 = bg
		z6 = bh
		z7 = f9
		z8 = bi
		z9 = bj
		goto ds
	}
	ci = 0
	Fn3337(m, dN, ci, ci, ci)
	a = m.M
	z2 = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < z2 {
		ga = bg
		gb = bh
		gc = ci
		gd = f9
		ge = bi
		gf = bj
		goto A
	}
	z3 = z2 + -1
	*(*int32)(unsafe.Add(a, uint32(dN))) = z3
	if z3 != 0 {
		ga = bg
		gb = bh
		gc = ci
		gd = f9
		ge = bi
		gf = bj
		goto A
	}
	m.Env.X_Py_Dealloc(m, dN)
	a = m.M
	ga = bg
	gb = bh
	gc = ci
	gd = f9
	ge = bi
	gf = bj
	goto A
cm:
	M2 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	t = m.Env.PyNumber_Add(m, M2, aG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = t
	if t != 0 {
		goto ij
	}
	lG = dD
	lH = 178
	goto aC
gs:
	if xz != 0 {
		goto cm
	}
	fP = 0
	xA = m.Env.PyList_New(m, fP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = xA
	if xA == fP {
		kv = fP
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aG
	xB = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < xB {
		fQ = aG
		goto ik
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = xB + 1
	LX = *(*int32)(unsafe.Add(a, uint32(b)+164))
	fQ = LX
ik:
	xC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = xC
	LY = *(*int32)(unsafe.Add(a, uint32(fQ)+8))
	if LY < 1 {
		xM = xC
		fS = fQ
		goto il
	}
	xD = 0
	kt = xD
	xE = fQ
	xF = xD
im:
	aQ = *(*int32)(unsafe.Add(a, uint32(xE+kt<<2+16)))
	xG = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < xG {
		xH = kt
		goto in
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = xG + 1
	LZ = *(*int32)(unsafe.Add(a, uint32(b)+156))
	xH = LZ
in:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = xH + 1
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aQ
	Fn3280(m, xF)
	a = m.M
	xI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = xI
	L0 = m.G1
	xJ = *(*int32)(unsafe.Add(a, uint32(L0)+uint32(_consts[103])))
	Ma = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	xK = *(*int32)(unsafe.Add(a, uint32(Ma)+72))
	if xK == xI {
		goto io
	}
	Mb = m.T0[xK].(func(*base.Module, int32, int32) int32)(m, aQ, xJ)
	a = m.M
	fR = Mb
ip:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fR
	if fR == 0 {
		kv = aQ
		goto aX
	}
	Md = *(*int32)(unsafe.Add(a, uint32(b)+160))
	Me = Fn3423(m, Md, fR)
	a = m.M
	if Me != 0 {
		kv = aQ
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	xL = *(*int32)(unsafe.Add(a, uint32(b)+156))
	ku = *(*int32)(unsafe.Add(a, uint32(b)+164))
	Mf = *(*int32)(unsafe.Add(a, uint32(ku)+8))
	if xL < Mf {
		kt = xL
		xE = ku
		xF = aQ
		goto im
	}
	xM = aQ
	fS = ku
il:
	xN = *(*int32)(unsafe.Add(a, uint32(fS)))
	if 1073741823 < xN {
		goto dt
	}
	xO = xN + -1
	*(*int32)(unsafe.Add(a, uint32(fS))) = xO
	if xO != 0 {
		goto dt
	}
	m.Env.X_Py_Dealloc(m, fS)
	a = m.M
dt:
	xP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = xP
	Fn3280(m, xM)
	a = m.M
	Mg = m.G1
	Mh = *(*int32)(unsafe.Add(a, uint32(Mg)+uint32(_consts[104])))
	Mi = *(*int32)(unsafe.Add(a, uint32(b)+160))
	xQ = m.Env.PyUnicode_Join(m, Mh, Mi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = xQ
	if xQ == 0 {
		lG = xP
		lH = 171
		goto aC
	}
	kw = *(*int32)(unsafe.Add(a, uint32(b)+160))
	xS = *(*int32)(unsafe.Add(a, uint32(kw)))
	if 1073741823 < xS {
		goto du
	}
	xT = xS + -1
	*(*int32)(unsafe.Add(a, uint32(kw))) = xT
	if xT != 0 {
		goto du
	}
	m.Env.X_Py_Dealloc(m, kw)
	a = m.M
du:
	kx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = kx
	fT = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = kx
	Mj = m.G1
	xU = *(*int32)(unsafe.Add(a, uint32(Mj)+uint32(_consts[103])))
	Mk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	xV = *(*int32)(unsafe.Add(a, uint32(Mk)+72))
	if xV == kx {
		goto iq
	}
	Ml = m.T0[xV].(func(*base.Module, int32, int32) int32)(m, c, xU)
	a = m.M
	aR = Ml
ir:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aR
	ky = 0
	kz = 173
	if aR == ky {
		lx = ky
		ly = kz
		goto aV
	}
	kA = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	Mn = m.G25
	if kA != Mn {
		goto is
	}
	xW = *(*int32)(unsafe.Add(a, uint32(aR)))
	if xW < 1073741824 {
		goto it
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aR
iu:
	kB = *(*int32)(unsafe.Add(a, uint32(b)+164))
	xX = *(*int32)(unsafe.Add(a, uint32(kB)))
	if 1073741823 < xX {
		goto dv
	}
	xY = xX + -1
	*(*int32)(unsafe.Add(a, uint32(kB))) = xY
	if xY != 0 {
		goto dv
	}
	m.Env.X_Py_Dealloc(m, kB)
	a = m.M
dv:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	MA = m.G5
	if fT != MA {
		fU = fT
		goto iv
	}
	MB = m.G1
	MC = *(*int32)(unsafe.Add(a, uint32(MB)+uint32(_consts[105])))
	fU = MC
iv:
	xZ = *(*int32)(unsafe.Add(a, uint32(fU)))
	if 1073741823 < xZ {
		goto iw
	}
	*(*int32)(unsafe.Add(a, uint32(fU))) = xZ + 1
iw:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fU
	MD = m.G1
	x0 = *(*int32)(unsafe.Add(a, uint32(MD)+uint32(_consts[103])))
	ME = *(*int32)(unsafe.Add(a, uint32(c)+4))
	x1 = *(*int32)(unsafe.Add(a, uint32(ME)+72))
	if x1 == 0 {
		goto ix
	}
	MF = m.T0[x1].(func(*base.Module, int32, int32) int32)(m, c, x0)
	a = m.M
	aS = MF
iy:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aS
	x2 = 0
	if aS != 0 {
		goto iz
	}
	lx = x2
	ly = 175
	goto aV
aX:
	Fn3280(m, kv)
	a = m.M
	xR = 0
	Ar = xR
	As = fP
	At = 171
	Au = xR
	goto dp
io:
	Mc = m.Env.PyObject_GetAttr(m, aQ, xJ)
	a = m.M
	fR = Mc
	goto ip
iq:
	Mm = m.Env.PyObject_GetAttr(m, c, xU)
	a = m.M
	aR = Mm
	goto ir
B:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dF
	if dF == 0 {
		lx = ky
		ly = kz
		goto aV
	}
	goto iu
is:
	Mp = m.G24
	if kA != Mp {
		goto iA
	}
	Mq = m.G24
	Mr = *(*int32)(unsafe.Add(a, uint32(Mq)+44))
	Ms = m.T0[Mr].(func(*base.Module, int32) int32)(m, aR)
	a = m.M
	dF = Ms
	goto B
it:
	*(*int32)(unsafe.Add(a, uint32(aR))) = xW + 1
	Mo = *(*int32)(unsafe.Add(a, uint32(b)+164))
	dF = Mo
	goto B
iA:
	Mt = m.G23
	if kA == Mt {
		Mu = m.G23
		Mv = *(*int32)(unsafe.Add(a, uint32(Mu)+44))
		Mw = m.T0[Mv].(func(*base.Module, int32) int32)(m, aR)
		a = m.M
		dF = Mw
		goto B
	}
	Mx = m.G1
	My = *(*int32)(unsafe.Add(a, uint32(Mx)+uint32(_consts[106])))
	Mz = m.Env.PyObject_Format(m, aR, My)
	a = m.M
	dF = Mz
	goto B
ix:
	MG = m.Env.PyObject_GetAttr(m, c, x0)
	a = m.M
	aS = MG
	goto iy
iz:
	kC = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	MH = m.G25
	if kC != MH {
		goto iB
	}
	x3 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < x3 {
		bf = aS
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = x3 + 1
	MI = *(*int32)(unsafe.Add(a, uint32(b)+168))
	dG = MI
aY:
	if dG != 0 {
		bf = dG
		goto dw
	}
	dH = 0
	lz = x2
	lA = dH
	lB = dH
	lC = 175
	lD = dH
	lE = dH
	lF = dH
	goto aU
dw:
	kD = *(*int32)(unsafe.Add(a, uint32(b)+168))
	x4 = *(*int32)(unsafe.Add(a, uint32(kD)))
	if 1073741823 < x4 {
		goto dx
	}
	x5 = x4 + -1
	*(*int32)(unsafe.Add(a, uint32(kD))) = x5
	if x5 != 0 {
		goto dx
	}
	m.Env.X_Py_Dealloc(m, kD)
	a = m.M
dx:
	x6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = x6
	kE = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = kE
	fV = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fV
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = fV
	fW = m.G1
	MU = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = MU
	MV = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = MV
	MW = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = MW
	MX = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = MX
	MY = *(*int32)(unsafe.Add(a, uint32(fV)+8))
	MZ = *(*int32)(unsafe.Add(a, uint32(kE)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bf
	M0 = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	x7 = MZ + MY<<1 + M0 + 179
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = x7
	x8 = *(*int32)(unsafe.Add(a, uint32(fV)+16))
	kF = 25
	kG = 31
	kH = 2
	kI = 7
	x9 = *(*int32)(unsafe.Add(a, uint32(kE)+16))
	ya = *(*int32)(unsafe.Add(a, uint32(bf)+16))
	yb = x8<<(uint(kF)%32)>>(uint(kG)%32) + int32(uint32(x8)>>(uint(kH)%32))&kI | (x9<<(uint(kF)%32)>>(uint(kG)%32) + int32(uint32(x9)>>(uint(kH)%32))&kI) | (ya<<(uint(kF)%32)>>(uint(kG)%32) + int32(uint32(ya)>>(uint(kH)%32))&kI)
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = yb
	yc = Fn3406(m, b+112, 8, x7, yb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = yc
	if yc != 0 {
		goto iC
	}
	fX = 0
	lz = fX
	lA = fX
	lB = fX
	lC = kz
	lD = bf
	lE = fX
	lF = x6
	goto aU
iB:
	MJ = m.G24
	if kC == MJ {
		MK = m.G24
		ML = *(*int32)(unsafe.Add(a, uint32(MK)+44))
		MM = m.T0[ML].(func(*base.Module, int32) int32)(m, aS)
		a = m.M
		dG = MM
		goto aY
	}
	MN = m.G23
	if kC == MN {
		MO = m.G23
		MP = *(*int32)(unsafe.Add(a, uint32(MO)+44))
		MQ = m.T0[MP].(func(*base.Module, int32) int32)(m, aS)
		a = m.M
		dG = MQ
		goto aY
	}
	MR = m.G1
	MS = *(*int32)(unsafe.Add(a, uint32(MR)+uint32(_consts[106])))
	MT = m.Env.PyObject_Format(m, aS, MS)
	a = m.M
	dG = MT
	goto aY
iC:
	kJ = *(*int32)(unsafe.Add(a, uint32(b)+160))
	yd = *(*int32)(unsafe.Add(a, uint32(kJ)))
	if 1073741823 < yd {
		goto dy
	}
	ye = yd + -1
	*(*int32)(unsafe.Add(a, uint32(kJ))) = ye
	if ye != 0 {
		goto dy
	}
	m.Env.X_Py_Dealloc(m, kJ)
	a = m.M
dy:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	kK = *(*int32)(unsafe.Add(a, uint32(b)+164))
	yf = *(*int32)(unsafe.Add(a, uint32(kK)))
	if 1073741823 < yf {
		goto dz
	}
	yg = yf + -1
	*(*int32)(unsafe.Add(a, uint32(kK))) = yg
	if yg != 0 {
		goto dz
	}
	m.Env.X_Py_Dealloc(m, kK)
	a = m.M
dz:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	yh = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < yh {
		goto dA
	}
	yi = yh + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = yi
	if yi != 0 {
		goto dA
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
dA:
	M1 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = M1
	kL = 0
	bg = kL
	bh = fT
	bi = kL
	bj = kL
	goto n
ij:
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cf
	yj = m.Env.PyList_New(m, cf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = yj
	if yj == cf {
		dO = cf
		dP = cf
		goto m
	}
	yk = *(*int32)(unsafe.Add(a, uint32(t)+4))
	M3 = m.G37
	if yk == M3 {
		goto iD
	}
	M4 = m.G32
	if yk != M4 {
		goto iE
	}
iD:
	yl = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < yl {
		goto iF
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = yl + 1
iF:
	ym = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ym
	aH = t
	kN = ym
iG:
	fZ = 0
iH:
	if kN != 0 {
		goto iI
	}
	M6 = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	M7 = m.G37
	yp = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	f0 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if M6 != M7 {
		goto iJ
	}
	if yp <= f0 {
		goto C
	}
	M8 = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	kO = *(*int32)(unsafe.Add(a, uint32(M8+f0<<2)))
	yq = *(*int32)(unsafe.Add(a, uint32(kO)))
	if yq < 1073741824 {
		kQ = kO
		ys = yq
		goto dB
	}
	f1 = kO
dC:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = f1
	M9 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = M9 + 1
	ba = f1
iK:
	Fn3280(m, fZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	Ob = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	Oc = m.G25
	if Ob != Oc {
		goto iL
	}
	z0 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < z0 {
		goto iM
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = z0 + 1
iM:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ba
	z1 = ba
iN:
	Od = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Oe = Fn3423(m, Od, z1)
	a = m.M
	if Oe != 0 {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	fZ = ba
	goto iH
iE:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = -1
	kM = 0
	fY = m.Env.PyObject_GetIter(m, t)
	a = m.M
	if fY == kM {
		dO = kM
		dP = kM
		goto m
	}
	yn = 0
	M5 = *(*int32)(unsafe.Add(a, uint32(fY)+4))
	yo = *(*int32)(unsafe.Add(a, uint32(M5)+112))
	if yo == yn {
		dO = yn
		dP = fY
		goto m
	}
	aH = fY
	kN = yo
	goto iG
iO:
	dO = ba
	dP = aH
	goto m
C:
	yu = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < yu {
		goto dE
	}
	yv = yu + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = yv
	if yv != 0 {
		goto dE
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
dE:
	Fn3280(m, fZ)
	a = m.M
	Nd = m.G1
	Ne = *(*int32)(unsafe.Add(a, uint32(Nd)+uint32(_consts[104])))
	Nf = *(*int32)(unsafe.Add(a, uint32(b)+168))
	ac = m.Env.PyUnicode_Join(m, Ne, Nf)
	a = m.M
	if ac != 0 {
		goto iP
	}
	kS = 0
	Am = kS
	An = kS
	Ao = 179
	Ap = kS
	goto dq
iI:
	kR = m.T0[kN].(func(*base.Module, int32) int32)(m, aH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = kR
	if kR != 0 {
		ba = kR
		goto iK
	}
	yt = m.Env.PyErr_Occurred(m)
	a = m.M
	if yt == 0 {
		goto C
	}
	Na = m.G27
	Nb = *(*int32)(unsafe.Add(a, uint32(Na)))
	Nc = Fn3326(m, yt, Nb)
	a = m.M
	if Nc != 0 {
		goto iQ
	}
	dO = fZ
	dP = aH
	goto m
dB:
	*(*int32)(unsafe.Add(a, uint32(kQ))) = ys + 1
	f1 = kQ
	goto dC
iJ:
	if yp <= f0 {
		goto C
	}
	kP = *(*int32)(unsafe.Add(a, uint32(aH+16+f0<<2)))
	yr = *(*int32)(unsafe.Add(a, uint32(kP)))
	if 1073741823 < yr {
		f1 = kP
		goto dC
	}
	kQ = kP
	ys = yr
	goto dB
iQ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto C
iP:
	kT = *(*int32)(unsafe.Add(a, uint32(b)+168))
	yw = *(*int32)(unsafe.Add(a, uint32(kT)))
	if 1073741823 < yw {
		goto dF
	}
	yx = yw + -1
	*(*int32)(unsafe.Add(a, uint32(kT))) = yx
	if yx != 0 {
		goto dF
	}
	m.Env.X_Py_Dealloc(m, kT)
	a = m.M
dF:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	Ng = m.G5
	if ac != Ng {
		aT = ac
		goto iR
	}
	Nh = m.G1
	Ni = *(*int32)(unsafe.Add(a, uint32(Nh)+uint32(_consts[105])))
	aT = Ni
iR:
	yy = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < yy {
		goto iS
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = yy + 1
iS:
	yz = m.G1
	Nj = *(*int32)(unsafe.Add(a, uint32(yz)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Nj
	Nk = *(*int32)(unsafe.Add(a, uint32(yz)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Nk
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aT
	Nl = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	yA = Nl + 16
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = yA
	yB = *(*int32)(unsafe.Add(a, uint32(aT)+16))
	yC = yB<<25>>31 + int32(uint32(yB)>>2)&7
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = yC
	yD = Fn3406(m, b+96, 3, yA, yC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = yD
	if yD == 0 {
		a9 = 0
		v = a9
		w = j
		x = k
		y = a9
		z = d
		A = ac
		B = a9
		C = l
		q = a9
		D = 180
		r = aT
		E = a9
		F = f
		G = a9
		H = e
		I = g
		J = a9
		K = a9
		L = a9
		N = t
		O = aG
		P = ab
		Q = c
		R = i
		S = h
		goto a
	}
	yE = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < yE {
		goto dG
	}
	yF = yE + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = yF
	if yF != 0 {
		goto dG
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
dG:
	X = *(*int32)(unsafe.Add(a, uint32(b)+168))
	yG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = yG
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = X
	yH = m.G1
	Nm = *(*int32)(unsafe.Add(a, uint32(yH)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Nm
	Nn = *(*int32)(unsafe.Add(a, uint32(yH)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Nn
	No = *(*int32)(unsafe.Add(a, uint32(X)+8))
	yI = No + 75
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = yI
	yJ = *(*int32)(unsafe.Add(a, uint32(X)+16))
	yK = yJ<<25>>31 + int32(uint32(yJ)>>2)&7
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = yK
	kU = Fn3406(m, b+96, 3, yI, yK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = kU
	if kU != 0 {
		goto iT
	}
	yL = 0
	zP = yG
	zQ = yL
	zR = 182
	zS = yL
iU:
	zT = 0
	zU = zT
	zV = zP
	zW = zQ
	zX = zR
	zY = zS
	zZ = zT
iV:
	lf = zU
	lg = zV
	lh = zW
	li = zX
	lj = zY
	lk = zZ
	ll = 0
dH:
	lm = 0
	v = lf
	w = j
	x = k
	y = lm
	z = d
	A = ac
	B = lg
	C = l
	q = lh
	D = li
	r = lj
	E = lk
	F = f
	G = lm
	H = e
	I = g
	J = ll
	K = lm
	L = X
	N = t
	O = aG
	P = ab
	Q = c
	R = i
	S = h
	goto a
iT:
	kV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = kV
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = kU
	Np = m.G1
	Nq = *(*int32)(unsafe.Add(a, uint32(Np)+uint32(_consts[40])))
	kW = Fn3294(m, Nq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = kW
	yM = 185
	if kW == kV {
		zH = kV
		zI = yM
		goto dI
	}
	yN = 0
	yO = m.Env.PySequence_Contains(m, l3, kW)
	a = m.M
	if yN <= yO {
		goto iW
	}
	dI = 0
	lf = dI
	lg = dI
	lh = dI
	li = yM
	lj = dI
	lk = dI
	ll = yN
	goto dH
dJ:
	zO = 0
	zU = zK
	zV = zO
	zW = zL
	zX = zM
	zY = zN
	zZ = zO
	goto iV
dI:
	zJ = 0
	zK = zH
	zL = zJ
	zM = zI
	zN = zJ
	goto dJ
iW:
	kX = *(*int32)(unsafe.Add(a, uint32(b)+168))
	yP = *(*int32)(unsafe.Add(a, uint32(kX)))
	if 1073741823 < yP {
		goto dK
	}
	yQ = yP + -1
	*(*int32)(unsafe.Add(a, uint32(kX))) = yQ
	if yQ != 0 {
		goto dK
	}
	m.Env.X_Py_Dealloc(m, kX)
	a = m.M
dK:
	yR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = yR
	if yO != 0 {
		bg = yR
		bh = ac
		bi = X
		bj = t
		goto n
	}
	dJ = 0
	yS = m.Env.PyList_New(m, dJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = yS
	if yS == dJ {
		dL = dJ
		dM = dJ
		goto o
	}
	yT = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	Nr = m.G37
	if yT == Nr {
		goto iX
	}
	Ns = m.G32
	if yT != Ns {
		goto iY
	}
iX:
	yU = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < yU {
		goto iZ
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = yU + 1
iZ:
	yV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = yV
	aI = l3
	kZ = yV
i0:
	f3 = 0
i1:
	if kZ != 0 {
		goto i2
	}
	Nu = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	Nv = m.G37
	yY = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	f4 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if Nu != Nv {
		goto i3
	}
	if yY <= f4 {
		goto D
	}
	Nw = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	k0 = *(*int32)(unsafe.Add(a, uint32(Nw+f4<<2)))
	yZ = *(*int32)(unsafe.Add(a, uint32(k0)))
	if yZ < 1073741824 {
		k2 = k0
		y1 = yZ
		goto dL
	}
	f5 = k0
dM:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = f5
	Nx = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = Nx + 1
	cg = f5
i4:
	Fn3280(m, f3)
	a = m.M
	zE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = zE
	N5 = m.G1
	zF = *(*int32)(unsafe.Add(a, uint32(N5)+uint32(_consts[103])))
	N6 = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	zG = *(*int32)(unsafe.Add(a, uint32(N6)+72))
	if zG == zE {
		goto i5
	}
	N7 = m.T0[zG].(func(*base.Module, int32, int32) int32)(m, cg, zF)
	a = m.M
	f8 = N7
i6:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = f8
	if f8 == 0 {
		goto dN
	}
	N9 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Oa = Fn3423(m, N9, f8)
	a = m.M
	if Oa != 0 {
		goto dN
	}
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	f3 = cg
	goto i1
o:
	Fn3280(m, dL)
	a = m.M
	zP = 0
	zQ = dJ
	zR = 190
	zS = dM
	goto iU
iY:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = -1
	kY = 0
	f2 = m.Env.PyObject_GetIter(m, l3)
	a = m.M
	if f2 == kY {
		dL = kY
		dM = kY
		goto o
	}
	yW = 0
	Nt = *(*int32)(unsafe.Add(a, uint32(f2)+4))
	yX = *(*int32)(unsafe.Add(a, uint32(Nt)+112))
	if yX == yW {
		dL = yW
		dM = f2
		goto o
	}
	aI = f2
	kZ = yX
	goto i0
i7:
	dL = cg
	dM = aI
	goto o
D:
	y3 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < y3 {
		goto dO
	}
	y4 = y3 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = y4
	if y4 != 0 {
		goto dO
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
dO:
	Fn3280(m, f3)
	a = m.M
	k4 = 0
	k5 = 190
	bB = m.Env.PyList_New(m, int32(1))
	a = m.M
	if bB == k4 {
		zH = k4
		zI = k5
		goto dI
	}
	y5 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < y5 {
		goto i8
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = y5 + 1
i8:
	NB = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	*(*int32)(unsafe.Add(a, uint32(NB))) = X
	NC = *(*int32)(unsafe.Add(a, uint32(b)+168))
	y6 = m.Env.PyNumber_Add(m, NC, bB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = y6
	if y6 != 0 {
		goto i9
	}
	zK = k4
	zL = 0
	zM = k5
	zN = bB
	goto dJ
i2:
	k3 = m.T0[kZ].(func(*base.Module, int32) int32)(m, aI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = k3
	if k3 != 0 {
		cg = k3
		goto i4
	}
	y2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if y2 == 0 {
		goto D
	}
	Ny = m.G27
	Nz = *(*int32)(unsafe.Add(a, uint32(Ny)))
	NA = Fn3326(m, y2, Nz)
	a = m.M
	if NA != 0 {
		goto ja
	}
	dL = f3
	dM = aI
	goto o
dL:
	*(*int32)(unsafe.Add(a, uint32(k2))) = y1 + 1
	f5 = k2
	goto dM
i3:
	if yY <= f4 {
		goto D
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(aI+16+f4<<2)))
	y0 = *(*int32)(unsafe.Add(a, uint32(k1)))
	if 1073741823 < y0 {
		f5 = k1
		goto dM
	}
	k2 = k1
	y1 = y0
	goto dL
ja:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto D
i9:
	k6 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	y7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	if 1073741823 < y7 {
		goto dP
	}
	y8 = y7 + -1
	*(*int32)(unsafe.Add(a, uint32(k6))) = y8
	if y8 != 0 {
		goto dP
	}
	m.Env.X_Py_Dealloc(m, k6)
	a = m.M
dP:
	y9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = y9
	za = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < za {
		goto dQ
	}
	zb = za + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = zb
	if zb != 0 {
		goto dQ
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
dQ:
	ND = m.G1
	NE = *(*int32)(unsafe.Add(a, uint32(ND)+uint32(_consts[104])))
	NF = *(*int32)(unsafe.Add(a, uint32(b)+164))
	aU = m.Env.PyUnicode_Join(m, NE, NF)
	a = m.M
	if aU == 0 {
		dK = 0
		lf = dK
		lg = dK
		lh = dK
		li = k5
		lj = dK
		lk = dK
		ll = y9
		goto dH
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	zc = *(*int32)(unsafe.Add(a, uint32(k7)))
	if 1073741823 < zc {
		goto dR
	}
	zd = zc + -1
	*(*int32)(unsafe.Add(a, uint32(k7))) = zd
	if zd != 0 {
		goto dR
	}
	m.Env.X_Py_Dealloc(m, k7)
	a = m.M
dR:
	ze = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ze
	NG = m.G1
	zf = *(*int32)(unsafe.Add(a, uint32(NG)+uint32(_consts[103])))
	NH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	zg = *(*int32)(unsafe.Add(a, uint32(NH)+72))
	if zg == ze {
		goto jb
	}
	NI = m.T0[zg].(func(*base.Module, int32, int32) int32)(m, c, zf)
	a = m.M
	ad = NI
jc:
	f6 = 0
	k8 = 192
	if ad == f6 {
		z4 = f6
		z5 = aU
		z6 = ac
		z7 = k8
		z8 = X
		z9 = t
		goto ds
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	NK = m.G25
	if k9 != NK {
		goto jd
	}
	zh = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < zh {
		goto je
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = zh + 1
je:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ad
jf:
	zi = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < zi {
		goto dS
	}
	zj = zi + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = zj
	if zj != 0 {
		goto dS
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
dS:
	NW = m.G5
	if aU != NW {
		aV = aU
		goto jg
	}
	NX = m.G1
	NY = *(*int32)(unsafe.Add(a, uint32(NX)+uint32(_consts[105])))
	aV = NY
jg:
	zk = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < zk {
		goto jh
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = zk + 1
jh:
	la = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = la
	lb = m.G1
	NZ = *(*int32)(unsafe.Add(a, uint32(lb)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = NZ
	N0 = *(*int32)(unsafe.Add(a, uint32(lb)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = N0
	N1 = *(*int32)(unsafe.Add(a, uint32(lb)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = N1
	N2 = *(*int32)(unsafe.Add(a, uint32(la)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aV
	N3 = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	zl = N2 + N3 + 54
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = zl
	zm = *(*int32)(unsafe.Add(a, uint32(aV)+16))
	zn = 25
	zo = 31
	zp = 2
	zq = 7
	zr = *(*int32)(unsafe.Add(a, uint32(la)+16))
	zs = zm<<(uint(zn)%32)>>(uint(zo)%32) + int32(uint32(zm)>>(uint(zp)%32))&zq | (zr<<(uint(zn)%32)>>(uint(zo)%32) + int32(uint32(zr)>>(uint(zp)%32))&zq)
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = zs
	zt = Fn3406(m, b+112, 5, zl, zs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = zt
	if zt != 0 {
		goto ji
	}
	lo = f6
	lp = aU
	lq = ac
	lr = 0
	ls = k8
	lt = aV
	lu = X
	lv = t
	goto aW
jb:
	NJ = m.Env.PyObject_GetAttr(m, c, zf)
	a = m.M
	ad = NJ
	goto jc
jd:
	NL = m.G24
	if k9 != NL {
		goto jj
	}
	NM = m.G24
	NN = *(*int32)(unsafe.Add(a, uint32(NM)+44))
	NO = m.T0[NN].(func(*base.Module, int32) int32)(m, ad)
	a = m.M
	f7 = NO
dT:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = f7
	if f7 != 0 {
		goto jf
	}
	lo = f6
	lp = aU
	lq = ac
	lr = 0
	ls = k8
	lt = ad
	lu = X
	lv = t
	goto aW
jj:
	NP = m.G23
	if k9 == NP {
		NQ = m.G23
		NR = *(*int32)(unsafe.Add(a, uint32(NQ)+44))
		NS = m.T0[NR].(func(*base.Module, int32) int32)(m, ad)
		a = m.M
		f7 = NS
		goto dT
	}
	NT = m.G1
	NU = *(*int32)(unsafe.Add(a, uint32(NT)+uint32(_consts[106])))
	NV = m.Env.PyObject_Format(m, ad, NU)
	a = m.M
	f7 = NV
	goto dT
ji:
	lc = *(*int32)(unsafe.Add(a, uint32(b)+164))
	zu = *(*int32)(unsafe.Add(a, uint32(lc)))
	if 1073741823 < zu {
		goto dU
	}
	zv = zu + -1
	*(*int32)(unsafe.Add(a, uint32(lc))) = zv
	if zv != 0 {
		goto dU
	}
	m.Env.X_Py_Dealloc(m, lc)
	a = m.M
dU:
	zw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = zw
	zx = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < zx {
		goto dV
	}
	zy = zx + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = zy
	if zy != 0 {
		goto dV
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
dV:
	N4 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	zz = Fn3424(m, b+172, N4)
	a = m.M
	if zz == 0 {
		ga = aU
		gb = ac
		gc = zw
		gd = 191
		ge = X
		gf = t
		goto A
	}
	ld = *(*int32)(unsafe.Add(a, uint32(b)+168))
	zA = *(*int32)(unsafe.Add(a, uint32(ld)))
	if 1073741823 < zA {
		goto dW
	}
	zB = zA + -1
	*(*int32)(unsafe.Add(a, uint32(ld))) = zB
	if zB != 0 {
		goto dW
	}
	m.Env.X_Py_Dealloc(m, ld)
	a = m.M
dW:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	le = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = zz
	zC = *(*int32)(unsafe.Add(a, uint32(le)))
	if 1073741823 < zC {
		bg = aU
		bh = ac
		bi = X
		bj = t
		goto n
	}
	zD = zC + -1
	*(*int32)(unsafe.Add(a, uint32(le))) = zD
	if zD != 0 {
		bg = aU
		bh = ac
		bi = X
		bj = t
		goto n
	}
	m.Env.X_Py_Dealloc(m, le)
	a = m.M
	bg = aU
	bh = ac
	bi = X
	bj = t
	goto n
i5:
	N8 = m.Env.PyObject_GetAttr(m, cg, zF)
	a = m.M
	f8 = N8
	goto i6
dN:
	goto i7
dD:
	goto iO
iL:
	ln = m.Env.PyObject_Str(m, ba)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ln
	if ln == 0 {
		goto dD
	}
	z1 = ln
	goto iN
a6:
	lZ = cx
	l9 = cy
	ma = cz
	mb = cI
	mc = cA
	md = cC
	me = cB
	mf = cD
	mg = cE
	mh = cF
	mi = cG
	mj = cH
	goto aj
}
func Fn4226(m *base.Module, l0 int32) int32 {
	a := m.M
	var sp, l, sq, fu, sr, ss, st, fv, fw, dV, eq, fx, fy, fz, fA, fB int32
	var fC, er, su, sv, sw, sx, es, fD, et, fE, sy, fF, eu, sz, fG, sA int32
	var fH, fI, fJ, fK, fL, fM, fN, ev, z, cN, fO, fP, ew, sB, sC, bV int32
	var dW, bl, sD, sE, fQ, fR, sF, fS, fT, ex, cO, sG, sH, ey, dX, ez int32
	var eA, dY, dZ, eB, eC, d0, eD, sI, sJ, fU, fV, d1, sK, d2, fW, fX int32
	var sL, fY, fZ, eE, d3, f0, f1, f2, eF, eG, f3, f4, f5, f6, f7, eH int32
	var f8, sM, sN, sO, f9, bW, sP, ga, d4, sQ, gb, sR, gc, sS, gd, sT int32
	var ge, sU, cP, cQ, gf, gg, gh, gi, gj, sV, gk, sW, sX, sY, gl, cR int32
	var gm, gn, gp, gq, sZ, s0, gr, s1, s2, eI, s3, gs, s4, s5, s6, eJ int32
	var s7, s8, s9, ta, eK, tb, tc, gt, td, te, tf, tg, th, ti, tj, tk int32
	var L, tl, tm, tn, gu, bX, gv, gw, to, tp, tq, gx, gy, eL, tr, ts int32
	var bY, gz, tt, tu, tv, gA, gB, eM, tw, tx, bZ, gC, ty, tz, tA, gD int32
	var gE, eN, tB, tC, b0, gF, tD, tE, tF, gG, gH, d5, tG, tH, b1, gI int32
	var tI, tJ, tK, gJ, gK, eO, tL, tM, tN, ae, gL, gM, d6, gN, b2, gO int32
	var tO, tP, tQ, gP, gQ, b3, gR, tR, tS, tT, gS, gT, gU, gV, gW, tU int32
	var tV, bm, gX, tW, gY, b4, gZ, tX, tY, tZ, g0, g1, g2, g3, d7, t0 int32
	var b5, eP, eQ, g4, b6, t1, t2, t3, g5, g6, g7, g8, g9, d8, t4, t5 int32
	var t6, w, d9, ha, hb, hc, ay, hd, b7, he, t7, t8, t9, hf, hg, b8 int32
	var hh, ua, ub, uc, hi, hj, b9, hk, ud, ue, uf, hl, hm, ca, hn, ug int32
	var uh, ui, ho, hp, hq, hr, hs, uj, af, ht, hu, ea, hv, cb, hw, uk int32
	var ul, um, hx, hy, cc, hz, un, uo, up, hA, hB, hC, hD, eR, uq, ur int32
	var A, eS, hE, hF, cd, hG, ce, hH, us, ut, uu, hI, hJ, cf, hK, uv int32
	var uw, ux, hL, hM, cg, hN, uy, uz, uA, hO, hP, hQ, hR, eT, uB, uC int32
	var uD, ag, hS, hT, eb, hU, ch, hV, uE, uF, uG, hW, hX, ci, hY, uH int32
	var uI, uJ, hZ, h0, h1, h2, h3, uK, uL, bn, h4, uM, h5, cj, h6, uN int32
	var uO, uP, h7, h8, h9, ia, ib, uQ, uR, bo, ic, uS, id, ck, ie, uT int32
	var uU, uV, ig, ih, ii, ij, ik, uW, uX, bp, il, uY, im, cl, in, uZ int32
	var u0, u1, io, ip, iq, ir, is, u2, u3, bq, it, u4, iu, cm, iv, u5 int32
	var u6, u7, iw, ix, iy, iz, B, iA, ec, iB, u8, u9, va, iC, iD, vb int32
	var vc, vd, iE, iF, ve, vf, vg, iG, cS, vh, vi, vj, vk, az, vl, cT int32
	var iH, iI, vm, vn, vo, iJ, iK, N, iL, eU, iM, vp, vq, vr, iN, iO int32
	var vs, vt, vu, iP, cU, vv, vw, vx, vy, aA, vz, cV, iQ, iR, vA, vB int32
	var vC, iS, iT, O, iU, eV, iV, vD, vE, vF, iW, iX, vG, vH, vI, iY int32
	var cW, vJ, vK, vL, vM, aB, vN, cX, iZ, i0, vO, vP, vQ, i1, i2, P int32
	var i3, eW, i4, vR, vS, vT, i5, i6, vU, vV, vW, i7, cY, vX, vY, vZ int32
	var v0, aC, v1, cZ, i8, i9, v2, v3, v4, ja, jb, Q, jc, eX, jd, v5 int32
	var v6, v7, je, jf, v8, v9, wa, jg, c0, wb, wc, wd, we, aD, wf, c1 int32
	var jh, ji, wg, wh, wi, jj, jk, R, jl, eY, jm, wj, wk, wl, jn, jo int32
	var wm, wn, wo, jp, c2, wp, wq, wr, ws, aE, wt, c3, jq, jr, wu, wv int32
	var ww, js, jt, ju, wx, wy, c4, wz, wA, wB, wC, cn, jv, jw, jx, jy int32
	var wD, wE, wF, jz, jA, S, jB, eZ, jC, wG, wH, wI, jD, jE, wJ, wK int32
	var wL, jF, c5, wM, wN, wO, wP, aF, wQ, c6, jG, jH, wR, wS, wT, jI int32
	var jJ, T, jK, e0, jL, wU, wV, wW, jM, jN, wX, wY, wZ, jO, c7, w0 int32
	var w1, w2, w3, aG, w4, c8, jP, jQ, w5, w6, w7, jR, jS, U, jT, e1 int32
	var jU, w8, w9, xa, jV, jW, xb, xc, xd, jX, c9, xe, xf, xg, xh, aH int32
	var xi, da, jY, jZ, xj, xk, xl, j0, j1, V, j2, e2, j3, xm, xn, xo int32
	var j4, j5, xp, xq, xr, j6, db, xs, xt, xu, xv, aI, xw, dc, j7, j8 int32
	var xx, xy, xz, j9, ka, W, kb, e3, kc, xA, xB, xC, kd, ke, xD, xE int32
	var xF, kf, dd, xG, xH, xI, xJ, aJ, xK, de, kg, kh, xL, xM, xN, ki int32
	var kj, X, kk, e4, kl, xO, xP, xQ, km, kn, xR, xS, xT, ko, df, xU int32
	var xV, xW, xX, aK, xY, dg, kp, kq, xZ, x0, x1, kr, ks, Y, kt, e5 int32
	var ku, x2, x3, x4, kv, kw, x5, x6, x7, kx, dh, x8, x9, ya, yb, aL int32
	var yc, di, ky, kz, yd, ye, yf, kA, kB, Z, kC, e6, kD, yg, yh, yi int32
	var kE, kF, yj, yk, yl, kG, dj, ym, yn, yo, yp, aM, yq, dk, kH, kI int32
	var yr, ys, yt, kJ, kK, aa, kL, e7, kM, yu, yv, yw, kN, kO, yx, yy int32
	var yz, kP, dl, yA, yB, yC, yD, aN, yE, dm, kQ, kR, yF, yG, yH, kS int32
	var kT, C, kU, ed, kV, yI, yJ, yK, kW, kX, yL, yM, yN, kY, kZ, yO int32
	var yP, yQ, k0, dn, yR, yS, yT, yU, aO, yV, do, k1, k2, yW, yX, yY int32
	var k3, k4, D, k5, ee, k6, yZ, y0, y1, k7, k8, y2, y3, y4, k9, la int32
	var y5, y6, y7, lb, dp, y8, y9, za, zb, aP, zc, dq, lc, ld, zd, ze int32
	var zf, le, lf, E, lg, ef, lh, zg, zh, zi, li, lj, zj, zk, zl, lk int32
	var ll, zm, zn, zo, lm, dr, zp, zq, zr, zs, aQ, zt, ds, ln, lo, zu int32
	var zv, zw, lp, lq, F, lr, eg, ls, zx, zy, zz, lt, lu, zA, zB, zC int32
	var lv, lw, zD, zE, zF, lx, dt, zG, zH, zI, zJ, aR, zK, du, ly, lz int32
	var zL, zM, zN, lA, lB, G, lC, eh, lD, zO, zP, zQ, lE, lF, zR, zS int32
	var zT, lG, lH, zU, zV, zW, lI, dv, zX, zY, zZ, z0, aS, z1, dw, lJ int32
	var lK, z2, z3, z4, lL, lM, H, lN, ei, lO, z5, z6, z7, lP, lQ, z8 int32
	var z9, Aa, lR, lS, Ab, Ac, Ad, lT, dx, Ae, Af, Ag, Ah, aT, Ai, dy int32
	var lU, lV, Aj, Ak, Al, lW, lX, I, lY, ej, lZ, Am, An, Ao, l1, l2 int32
	var Ap, Aq, Ar, l3, l4, As, At, Au, l5, dz, Av, Aw, Ax, Ay, aU, Az int32
	var dA, l6, l7, AA, AB, AC, l8, l9, J, ma, ek, mb, AD, AE, AF, mc int32
	var md, AG, AH, AI, me, mf, AJ, AK, AL, mg, dB, AM, AN, AO, AP, aV int32
	var AQ, dC, mh, mi, AR, AS, AT, mj, mk, ab, ml, e8, mm, AU, AV, AW int32
	var mn, mo, AX, AY, AZ, mp, dD, A0, A1, A2, A3, aW, A4, dE, mq, mr int32
	var A5, A6, A7, ms, mt, K, mu, el, mv, A8, A9, Ba, mw, mx, Bb, Bc int32
	var Bd, my, mz, Be, Bf, Bg, mA, dF, Bh, Bi, Bj, Bk, aX, Bl, dG, mB int32
	var mC, Bm, Bn, Bo, mD, mE, x, mF, dH, mG, Bp, Bq, Br, mH, mI, Bs int32
	var Bt, Bu, mJ, mK, Bv, Bw, Bx, mL, mM, By, Bz, BA, mN, dI, BB, BC int32
	var BD, BE, ah, BF, BG, e9, mO, dJ, mP, mQ, BH, BI, BJ, mR, mS, y int32
	var mT, dK, mU, BK, BL, BM, mV, mW, BN, BO, BP, mX, mY, BQ, BR, BS int32
	var mZ, m0, BT, BU, BV, m1, dL, BW, BX, BY, BZ, aY, B0, dM, m2, m3 int32
	var B1, B2, B3, m4, m5, k, m6, dN, m7, B4, m8, m9, B5, na, nb, B6 int32
	var nc, nd, B7, fa, ne, B8, B9, Ca, aZ, Cb, nf, Cc, ng, Cd, Ce, ai int32
	var nh, ni, Cf, nj, Cg, nk, Ch, Ci, br, nl, nm, nn, no, Cj, Ck, np int32
	var nq, Cl, Cm, a0, Cn, nr, Co, ns, Cp, Cq, aj, nt, nu, Cr, nv, Cs int32
	var nw, Ct, Cu, bs, nx, ny, nz, Cv, Cw, nA, nB, nC, nD, nE, Cx, fb int32
	var nF, Cy, Cz, CA, a1, CB, nG, CC, nH, CD, CE, ak, nI, nJ, CF, nK int32
	var CG, nL, CH, CI, bt, nM, nN, nO, CJ, CK, nP, nQ, fc, nR, CL, CM int32
	var CN, a2, CO, nS, CP, nT, CQ, CR, al, nU, nV, CS, nW, CT, nX, CU int32
	var CV, bu, nY, nZ, n0, CW, CX, n1, n2, fd, n3, CY, CZ, C0, a3, C1 int32
	var n4, C2, n5, C3, C4, am, n6, n7, C5, n8, C6, n9, C7, C8, bv, oa int32
	var ob, oc, od, C9, Da, oe, of, Db, Dc, a4, Dd, og, De, oh, Df, Dg int32
	var an, oi, oj, Dh, ok, Di, ol, Dj, Dk, bw, om, on, oo, Dl, Dm, op int32
	var oq, Dn, Do, a5, Dp, or, Dq, os, Dr, Ds, ao, ot, ou, Dt, Du, a6 int32
	var Dv, ov, Dw, ow, Dx, Dy, bx, ox, oy, Dz, oz, oA, oB, oC, oD, DA int32
	var DB, a7, DC, oE, DD, oF, DE, DF, ap, oG, oH, oI, DG, DH, a8, DI int32
	var oJ, DJ, oK, DK, DL, by, oL, oM, DM, oN, oO, oP, oQ, fe, oR, DN int32
	var DO, DP, oS, oT, DQ, DR, a9, DS, oU, DT, oV, DU, DV, bz, oW, oX int32
	var em, DW, DX, DY, oY, oZ, o0, DZ, D0, aq, en, D1, D2, ba, D3, o1 int32
	var D4, o2, D5, D6, ar, o3, o4, D7, o5, D8, o6, D9, Ea, bA, o7, o8 int32
	var o9, Eb, Ec, pa, pb, pc, pd, Ed, Ee, co, pe, pf, Ef, pg, ph, ac int32
	var pi, ff, pj, Eg, Eh, Ei, pk, pl, Ej, Ek, El, pm, dO, Em, En, Eo int32
	var Ep, bb, Eq, dP, pn, po, Er, Es, Et, pp, pq, ad, pr, fg, ps, Eu int32
	var Ev, Ew, pt, pu, Ex, Ey, Ez, pv, dQ, EA, EB, EC, ED, bc, EE, dR int32
	var fh, pw, EF, EG, EH, px, py, s, EI, EJ, cp, pz, as, EK, EL, EM int32
	var pA, pB, EN, EO, cq, pC, EP, EQ, ER, pD, pE, ES, ET, cr, pF, EU int32
	var EV, EW, pG, pH, EX, EY, cs, pI, EZ, E0, E1, pJ, pK, E2, E3, ct int32
	var pL, E4, E5, E6, pM, pN, E7, E8, cu, pO, E9, Fa, Fb, pP, pQ, Fc int32
	var Fd, cv, pR, Fe, Ff, Fg, pS, pT, Fh, Fi, cw, pU, Fj, Fk, Fl, pV int32
	var pW, Fm, Fn, cx, pX, Fo, Fp, Fq, pY, pZ, fi, p0, Fr, Fs, Ft, p1 int32
	var p2, Fu, Fv, bB, Fw, Fx, cy, bC, p3, p4, p5, p6, Fy, Fz, cz, bD int32
	var p7, p8, p9, qa, FA, FB, cA, bE, qb, qc, qd, qe, FC, FD, cB, bF int32
	var qf, qg, qh, qi, FE, FF, cC, cD, qj, qk, ql, qm, fj, qn, FG, FH int32
	var FI, qo, qp, t, FJ, FK, bG, bH, FL, FM, cE, FN, qq, qr, qs, qt int32
	var qu, FO, FP, bI, FQ, FR, cF, FS, qv, qw, qx, qy, FT, FU, bJ, FV int32
	var FW, cG, FX, qz, qA, qB, qC, qD, FY, FZ, bK, F0, F1, cH, F2, qE int32
	var qF, qG, qH, F3, F4, bL, F5, F6, cI, F7, qI, qJ, qK, qL, qM, F8 int32
	var F9, bM, Ga, Gb, cJ, Gc, qN, qO, qP, qQ, fk, qR, Gd, Ge, Gf, qS int32
	var qT, r, Gg, Gh, bd, Gi, qU, Gj, qV, Gk, Gl, at, qW, qX, Gm, Gn int32
	var be, Go, qY, Gp, qZ, Gq, Gr, bN, q0, q1, Gs, q2, q3, q4, q5, eo int32
	var q6, Gt, Gu, bf, Gv, q7, Gw, q8, Gx, Gy, au, q9, ra, Gz, GA, bg int32
	var GB, rb, GC, rc, GD, GE, bO, rd, re, GF, rf, rg, rh, ri, GG, GH int32
	var bh, GI, rj, GJ, rk, GK, GL, bP, rl, rm, rn, GM, GN, ro, rp, rq int32
	var rr, GO, GP, bi, GQ, rs, GR, rt, GS, GT, bQ, ru, rv, rw, fl, GU int32
	var GV, rx, ry, GW, GX, bj, GY, rz, GZ, rA, G2, G4, av, rB, rC, G5 int32
	var rD, G9, rE, Ha, Hb, bR, rF, rG, rH, Hc, Hd, rI, rJ, He, Hf, bk int32
	var Hg, rK, Hh, rL, Hi, Hj, aw, rM, rN, Hk, rO, Hl, rP, Hm, Hn, bS int32
	var rQ, rR, Ho, Hp, rS, rT, rU, rV, Hq, Hr, Hs, rW, rX, cK, rY, rZ int32
	var Ht, Hu, Hv, r0, r1, r2, r3, r4, r5, r6, cL, cM, r7, fm, fn, u int32
	var v, r8, c, b, d, e, r9, sa, fo, n, o, p, q, sb, sc, dS int32
	var dT, dU, f, g, h, sd, se, bT, bU, sf, sg, sh, Hw, Hx, Hy, fp int32
	var fq, si, sj, i, j, Hz, sk, HA, HB, fr, sl, ep, HC, sm, sn, HD int32
	var HE, HF, HG, ax, HH, HI, so, fs, ft int32
	var HJ, HK, HL, HM, HN, HO, HP, HQ, HR int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = sy, vl, vz, vN, v1, wf, wt, wQ, w4, xi, xw, xK, xY, yc, yq, yE
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = yV, zc, zt, zK, z1, Ai, Az, AQ, A4, Bl, BF, B0, Eq, EE
	sp = m.G0
	l = sp - 256
	m.G0 = l
	sq = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(sq)+uint32(_consts[118])))
	if fu == 0 {
		goto cG
	}
	if fu != l0 {
		goto cH
	}
	fs = 0
	ft = l
Q:
	m.G0 = ft + 256
	return fs
cG:
	fv = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < fv {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = fv + 1
cI:
	fw = m.G1
	*(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[118]))) = l0
	dV = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[119]))) = dV
	eq = 0
	if dV != 0 {
		goto cJ
	}
	i = eq
	j = 1
c:
	Hz = m.G1
	sk = *(*int32)(unsafe.Add(a, uint32(Hz)+uint32(_consts[118])))
	if sk == 0 {
		goto cK
	}
	HA = m.G1
	HB = *(*int32)(unsafe.Add(a, uint32(HA)+uint32(_consts[119])))
	if i^1|base.B2i32(HB == 0) != 0 {
		ep = sk
		goto cL
	}
	fr = m.G1
	Fn4242(m, fr+12916, j, fr+919)
	a = m.M
	sl = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[118])))
	if sl == 0 {
		ax = l
		goto g
	}
	ep = sl
cL:
	HC = m.G1
	*(*int32)(unsafe.Add(a, uint32(HC)+uint32(_consts[118]))) = 0
	sm = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < sm {
		ax = l
		goto g
	}
	sn = sm + -1
	*(*int32)(unsafe.Add(a, uint32(ep))) = sn
	if sn != 0 {
		ax = l
		goto g
	}
	m.Env.X_Py_Dealloc(m, ep)
	a = m.M
	ax = l
g:
	HH = m.G1
	HI = *(*int32)(unsafe.Add(a, uint32(HH)+uint32(_consts[118])))
	if HI != 0 {
		goto cM
	}
	so = -1
cN:
	fs = so
	ft = ax
	goto Q
cH:
	sr = m.G1
	ss = m.G6
	st = *(*int32)(unsafe.Add(a, uint32(ss)))
	m.Env.PyErr_SetString(m, st, sr+100163)
	a = m.M
	fs = -1
	ft = l
	goto Q
cJ:
	fx = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < fx {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(dV))) = fx + 1
cO:
	fy = m.G1
	fz = m.Env.PyImport_AddModuleRef(m, fy+14628)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[120]))) = fz
	if fz == 0 {
		i = eq
		j = 1
		goto c
	}
	fA = m.G1
	fB = m.Env.PyImport_AddModuleRef(m, fA+50455)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[121]))) = fB
	if fB == 0 {
		i = eq
		j = 1
		goto c
	}
	fC = 0
	er = m.G1
	su = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[118])))
	sv = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[120])))
	sw = m.Env.PyObject_SetAttrString(m, su, er+79008, sv)
	a = m.M
	if !(fC <= sw) {
		i = fC
		j = 1
		goto c
	}
	sx = m.G7
	es = *(*int32)(unsafe.Add(a, uint32(sx)))
	if es&-65536 == 51314688 {
		goto cP
	}
	fD = 16
	*(*int32)(unsafe.Add(a, uint32(l+32))) = int32(uint32(es) >> 24)
	*(*int32)(unsafe.Add(a, uint32(l+36))) = int32(uint32(es)>>(uint(fD)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = 64424509443
	et = m.G1
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = et + 12921
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = et + 43003
	fE = l + 48
	sy = m.Env.PyOS_snprintf(m, fE, int32(200), et+57353, l+fD)
	a = m.M
	fF = 1
	eu = 0
	sz = m.Env.PyErr_WarnEx(m, eu, fE, fF)
	a = m.M
	if sz < eu {
		i = eu
		j = fF
		goto c
	}
cP:
	fG = 0
	sA = m.G1
	fH = m.Env.PyTuple_New(m, fG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(sA)+uint32(_consts[122]))) = fH
	if fH == 0 {
		i = fG
		j = 1
		goto c
	}
	fI = 0
	fJ = m.G1
	fK = m.Env.PyBytes_FromStringAndSize(m, fJ+104795, fI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[123]))) = fK
	if fK == 0 {
		i = fI
		j = 1
		goto c
	}
	fL = 0
	fM = m.G1
	fN = m.Env.PyUnicode_FromStringAndSize(m, fM+104795, fL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[124]))) = fN
	if fN == 0 {
		i = fL
		j = 1
		goto c
	}
	ev = 0
	z = m.Env.PyBytes_FromStringAndSize(m, ev, int32(6884))
	a = m.M
	if z == ev {
		i = ev
		j = 1
		goto c
	}
	cN = z + 16
	fO = 0
	fP = fO
	ew = fO
cQ:
	sB = m.G1
	sC = int32(*(*uint8)(unsafe.Add(a, uint32(sB+321056+ew))))
	bV = fP
	dW = sC | 65280
	bl = ew + 1
cR:
	if dW&1 == 0 {
		goto cS
	}
	sD = m.G1
	sE = int32(*(*uint8)(unsafe.Add(a, uint32(sD+321056+bl))))
	*(*uint8)(unsafe.Add(a, uint32(cN+bV))) = uint8(sE)
	fQ = 1
	dY = bV + fQ
	dZ = bl + fQ
cT:
	if 6884 <= uint32(dY) {
		goto cU
	}
	if dW&512 == 0 {
		fP = dY
		ew = dZ
		goto cQ
	}
	bV = dY
	dW = int32(uint32(dW) >> 1)
	bl = dZ
	goto cR
cU:
	if dZ != 3977 {
		goto cV
	}
	eB = 0
	eC = eB
	d0 = eB
	eD = eB
cW:
	sI = m.G1
	sJ = int32(*(*uint8)(unsafe.Add(a, uint32(sI+319888+d0))))
	fU = sJ & 127
	fV = 0
	d1 = m.Env.PyUnicode_DecodeUTF8(m, cN+eC, fU, fV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+48)) = d1
	if d1 == fV {
		d2 = d1
		goto R
	}
	if uint32(eD) < 53 {
		d2 = d1
		goto R
	}
	m.Env.PyUnicode_InternInPlace(m, l+48)
	a = m.M
	sK = *(*int32)(unsafe.Add(a, uint32(l)+48))
	d2 = sK
R:
	if d2 != 0 {
		goto cX
	}
	fW = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fW {
		goto S
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fX
	if fX != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
S:
	i = 0
	j = 1
	goto c
cS:
	fR = bl + 2
	sF = m.G1
	fS = sF + 321056 + bl
	fT = int32(*(*int8)(unsafe.Add(a, uint32(fS))))
	ex = fT & 255
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(fS+1))))
	if fT <= -1 {
		goto cY
	}
	ey = fR
	dX = cO
	ez = ex
T:
	eA = dX + 3
	if eA == 0 {
		goto cZ
	}
	base.MemoryCopy(m, cN+bV, cN+(bV-(ez+dX))+-3, eA)
cZ:
	dY = eA + bV
	dZ = ey
	goto cT
cY:
	if !(base.I32_extend8_s(cO) < 0) {
		ey = fR
		dX = cO & 31
		ez = cO<<2&384 + ex
		goto T
	}
	sG = m.G1
	sH = int32(*(*uint8)(unsafe.Add(a, uint32(sG+321056+bl+2))))
	ey = bl + 3
	dX = sH
	ez = cO<<7&16256 + ex
	goto T
cV:
	Hw = m.G1
	Hx = m.G6
	Hy = *(*int32)(unsafe.Add(a, uint32(Hx)))
	m.Env.PyErr_SetString(m, Hy, Hw+56996)
	a = m.M
	fp = 0
	fq = 1
	si = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < si {
		i = fp
		j = fq
		goto c
	}
	sj = si + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = sj
	if sj != 0 {
		i = fp
		j = fq
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	i = fp
	j = fq
	goto c
c0:
	eE = fY
	d3 = -116
c1:
	f0 = m.G1
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(f0+320928+d3+116))))
	f2 = m.Env.PyBytes_FromStringAndSize(m, cN+eE, f1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f0+824964+d3+1444))) = f2
	if f2 != 0 {
		goto c2
	}
	eF = 0
	eG = 1
	f3 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < f3 {
		i = eF
		j = eG
		goto c
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = f4
	if f4 != 0 {
		i = eF
		j = eG
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	i = eF
	j = eG
	goto c
cX:
	sL = m.G1
	*(*int32)(unsafe.Add(a, uint32(sL+824964+d0+292))) = d2
	fY = eC + fU
	fZ = eD + 1
	if fZ != 259 {
		eC = fY
		d0 = d0 + 4
		eD = fZ
		goto cW
	}
	goto c0
c3:
	f6 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < f6 {
		goto U
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = f7
	if f7 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
U:
	eH = 292
c4:
	f8 = 1
	sM = m.G1
	sN = *(*int32)(unsafe.Add(a, uint32(sM+824964+eH)))
	sO = m.Env.PyObject_Hash(m, sN)
	a = m.M
	if sO == -1 {
		goto c5
	}
	f9 = eH + 4
	if f9 != 1444 {
		eH = f9
		goto c4
	}
	bW = 0
	sP = m.G1
	ga = m.Env.PyLong_FromLong(m, bW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(sP)+uint32(_consts[125]))) = ga
	if ga == bW {
		i = bW
		j = f8
		goto c
	}
	d4 = 1
	sQ = m.G1
	gb = m.Env.PyLong_FromLong(m, d4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(sQ)+uint32(_consts[126]))) = gb
	if gb == 0 {
		i = bW
		j = d4
		goto c
	}
	sR = m.G1
	gc = m.Env.PyLong_FromLong(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(sR)+uint32(_consts[127]))) = gc
	if gc == 0 {
		i = bW
		j = d4
		goto c
	}
	sS = m.G1
	gd = m.Env.PyLong_FromLong(m, int32(15))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(sS)+uint32(_consts[128]))) = gd
	if gd == 0 {
		i = bW
		j = d4
		goto c
	}
	sT = m.Env.PyErr_Occurred(m)
	a = m.M
	if sT != 0 {
		goto f
	}
	ge = m.Env.PyEval_GetBuiltins(m)
	a = m.M
	if ge == 0 {
		goto i
	}
	sU = m.G1
	cP = m.Env.PyUnicode_FromStringAndSize(m, sU+86943, int32(9))
	a = m.M
	if cP == 0 {
		goto i
	}
	cQ = m.Env.PyObject_GetItem(m, ge, cP)
	a = m.M
	gf = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < gf {
		goto V
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = gg
	if gg != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
V:
	if cQ == 0 {
		goto i
	}
	gh = m.Env.PyObject_IsTrue(m, cQ)
	a = m.M
	gi = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < gi {
		goto W
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = gj
	if gj != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
W:
	if gh == -1 {
		goto i
	}
	sV = m.G1
	*(*int32)(unsafe.Add(a, uint32(sV)+uint32(_consts[129]))) = gh
c6:
	sY = m.G8
	*(*int32)(unsafe.Add(a, uint32(l))) = sY
	gl = 1
	cR = m.Env.PyTuple_Pack(m, gl, l)
	a = m.M
	if cR == 0 {
		goto c7
	}
	gm = m.G1
	gn = Fn4227(m, 0, gm+702416, cR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[130]))) = gn
	gp = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < gp {
		gr = gn
		goto c8
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = gq
	if gq != 0 {
		goto c9
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
c9:
	sZ = m.G1
	s0 = *(*int32)(unsafe.Add(a, uint32(sZ)+uint32(_consts[130])))
	gr = s0
c8:
	if gr != 0 {
		goto X
	}
c7:
	s1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if s1 == 0 {
		goto X
	}
	i = 1
	j = gl
	goto c
c2:
	f5 = d3 + 4
	if f5 != 0 {
		eE = eE + f1
		d3 = f5
		goto c1
	}
	goto c3
f:
	sh = 1
	i = sh
	j = sh
	goto c
c5:
	i = 0
	j = f8
	goto c
i:
	gk = 1
	sW = m.G1
	*(*int32)(unsafe.Add(a, uint32(sW)+uint32(_consts[129]))) = gk
	sX = m.Env.PyErr_Occurred(m)
	a = m.M
	if sX == 0 {
		goto c6
	}
	i = 1
	j = gk
	goto c
X:
	s2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if s2 != 0 {
		goto f
	}
	eI = m.G1
	s3 = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[130])))
	gs = Fn4227(m, s3, eI+702504, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[131]))) = gs
	if gs != 0 {
		goto da
	}
	s4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if s4 != 0 {
		goto f
	}
da:
	s5 = m.G1
	s6 = *(*int32)(unsafe.Add(a, uint32(s5)+uint32(_consts[132])))
	if s6 == 0 {
		goto db
	}
	eJ = m.G1
	s7 = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[118])))
	s8 = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[133])))
	s9 = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[134])))
	ta = m.Env.PyObject_SetAttr(m, s7, s8, s9)
	a = m.M
	if ta < 0 {
		goto f
	}
db:
	eK = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if eK == 0 {
		goto f
	}
	tb = m.G1
	tc = m.Env.PyDict_GetItemString(m, eK, tb+12921)
	a = m.M
	if tc != 0 {
		goto dc
	}
	gt = m.G1
	td = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[118])))
	te = m.Env.PyDict_SetItemString(m, eK, gt+12921, td)
	a = m.M
	if te < 0 {
		goto f
	}
dc:
	tf = Fn4228(m)
	a = m.M
	if tf < 0 {
		goto f
	}
	tg = Fn4229(m)
	a = m.M
	if tg < 0 {
		goto f
	}
	th = Fn4230(m)
	a = m.M
	if th < 0 {
		goto f
	}
	ti = Fn4231(m)
	a = m.M
	if ti < 0 {
		goto f
	}
	tj = Fn4232(m)
	a = m.M
	if tj < 0 {
		goto f
	}
	tk = Fn4233(m)
	a = m.M
	if tk < 0 {
		goto f
	}
	L = 1
	tl = Fn4234(m)
	a = m.M
	if !(0 <= tl) {
		i = L
		j = 1
		goto c
	}
	tm = m.G1
	tn = *(*int32)(unsafe.Add(a, uint32(tm)+uint32(_consts[135])))
	gu = 0
	bX = Fn4235(m, tn, gu, gu)
	a = m.M
	if bX == 0 {
		i = L
		j = 8
		goto c
	}
	gv = 0
	gw = m.G1
	to = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[119])))
	tp = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[136])))
	tq = m.Env.PyDict_SetItem(m, to, tp, bX)
	a = m.M
	if gv <= tq {
		goto dd
	}
	c = 8
	b = bX
	d = gv
	e = 0
a:
	r9 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < r9 {
		goto Y
	}
	sa = r9 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = sa
	if sa != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
Y:
	fo = 0
	if e == fo {
		dS = c
		dT = d
		dU = fo
		goto k
	}
	n = c
	o = d
	p = e
	q = fo
d:
	sb = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < sb {
		dS = n
		dT = o
		dU = q
		goto k
	}
	sc = sb + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = sc
	if sc != 0 {
		dS = n
		dT = o
		dU = q
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	dS = n
	dT = o
	dU = q
k:
	if dT == 0 {
		bT = dS
		bU = dU
		goto l
	}
	f = dS
	g = dT
	h = dU
b:
	sd = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < sd {
		bT = f
		bU = h
		goto l
	}
	se = sd + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = se
	if se != 0 {
		bT = f
		bU = h
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	bT = f
	bU = h
l:
	if bU == 0 {
		i = L
		j = bT
		goto c
	}
	sf = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < sf {
		i = L
		j = bT
		goto c
	}
	sg = sf + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = sg
	if sg != 0 {
		i = L
		j = bT
		goto c
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
	i = L
	j = bT
	goto c
dd:
	gx = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < gx {
		goto Z
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = gy
	if gy != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
Z:
	eL = 0
	tr = m.G1
	ts = *(*int32)(unsafe.Add(a, uint32(tr)+uint32(_consts[137])))
	bY = Fn4235(m, ts, eL, eL)
	a = m.M
	if bY == 0 {
		i = L
		j = 9
		goto c
	}
	gz = m.G1
	tt = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[119])))
	tu = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[137])))
	tv = m.Env.PyDict_SetItem(m, tt, tu, bY)
	a = m.M
	if !(0 <= tv) {
		c = 9
		b = bY
		d = eL
		e = 0
		goto a
	}
	gA = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < gA {
		goto aa
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = gB
	if gB != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
aa:
	eM = 0
	tw = m.G1
	tx = *(*int32)(unsafe.Add(a, uint32(tw)+uint32(_consts[138])))
	bZ = Fn4235(m, tx, eM, eM)
	a = m.M
	if bZ == 0 {
		i = L
		j = 10
		goto c
	}
	gC = m.G1
	ty = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[119])))
	tz = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[138])))
	tA = m.Env.PyDict_SetItem(m, ty, tz, bZ)
	a = m.M
	if !(0 <= tA) {
		c = 10
		b = bZ
		d = eM
		e = 0
		goto a
	}
	gD = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < gD {
		goto ab
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = gE
	if gE != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
ab:
	eN = 0
	tB = m.G1
	tC = *(*int32)(unsafe.Add(a, uint32(tB)+uint32(_consts[139])))
	b0 = Fn4235(m, tC, eN, eN)
	a = m.M
	if b0 == 0 {
		i = L
		j = 11
		goto c
	}
	gF = m.G1
	tD = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[119])))
	tE = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[139])))
	tF = m.Env.PyDict_SetItem(m, tD, tE, b0)
	a = m.M
	if !(0 <= tF) {
		c = 11
		b = b0
		d = eN
		e = 0
		goto a
	}
	gG = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < gG {
		goto ac
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = gH
	if gH != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
ac:
	d5 = 0
	tG = m.G1
	tH = *(*int32)(unsafe.Add(a, uint32(tG)+uint32(_consts[140])))
	b1 = Fn4235(m, tH, d5, d5)
	a = m.M
	if b1 == 0 {
		i = L
		j = 12
		goto c
	}
	gI = m.G1
	tI = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[119])))
	tJ = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[140])))
	tK = m.Env.PyDict_SetItem(m, tI, tJ, b1)
	a = m.M
	if !(0 <= tK) {
		c = 12
		b = b1
		d = d5
		e = 0
		goto a
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < gJ {
		goto ad
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = gK
	if gK != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
ad:
	eO = m.G1
	tL = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(l)+48)) = tL
	tM = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(l)+52)) = tM
	tN = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[135])))
	ae = Fn4235(m, tN, l+48, 2)
	a = m.M
	if ae == 0 {
		i = L
		j = 13
		goto c
	}
	gL = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[142])))
	d6 = 13
	gN = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[141])))
	b2 = Fn4236(m, ae, gN)
	a = m.M
	if b2 == 0 {
		c = d6
		b = ae
		d = d5
		e = 0
		goto a
	}
	gO = 0
	tO = m.G1
	tP = *(*int32)(unsafe.Add(a, uint32(tO)+uint32(_consts[119])))
	tQ = m.Env.PyDict_SetItem(m, tP, gN, b2)
	a = m.M
	if tQ < gO {
		c = d6
		b = ae
		d = gO
		e = b2
		goto a
	}
	gP = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < gP {
		goto ae
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = gQ
	if gQ != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
ae:
	b3 = Fn4236(m, ae, gM)
	a = m.M
	if b3 == 0 {
		u = d6
		v = ae
		goto e
	}
	gR = 0
	tR = m.G1
	tS = *(*int32)(unsafe.Add(a, uint32(tR)+uint32(_consts[119])))
	tT = m.Env.PyDict_SetItem(m, tS, gM, b3)
	a = m.M
	if tT < gR {
		c = d6
		b = ae
		d = gR
		e = b3
		goto a
	}
	gS = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < gS {
		goto af
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = gT
	if gT != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
af:
	gU = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gU {
		goto ag
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = gV
	if gV != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
ag:
	gW = m.G1
	tU = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(l)+48)) = tU
	tV = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[144])))
	bm = Fn4235(m, tV, l+48, 1)
	a = m.M
	if bm != 0 {
		goto de
	}
	i = 1
	j = 14
	goto c
e:
	r8 = 0
	c = u
	b = v
	d = r8
	e = r8
	goto a
de:
	gX = 14
	tW = m.G1
	gY = *(*int32)(unsafe.Add(a, uint32(tW)+uint32(_consts[143])))
	b4 = Fn4236(m, bm, gY)
	a = m.M
	if b4 == 0 {
		u = gX
		v = bm
		goto e
	}
	gZ = 0
	tX = m.G1
	tY = *(*int32)(unsafe.Add(a, uint32(tX)+uint32(_consts[119])))
	tZ = m.Env.PyDict_SetItem(m, tY, gY, b4)
	a = m.M
	if tZ < gZ {
		c = gX
		b = bm
		d = gZ
		e = b4
		goto a
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < g0 {
		goto ah
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = g1
	if g1 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
ah:
	g2 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < g2 {
		goto ai
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = g3
	if g3 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
ai:
	d7 = m.G1
	HJ = *(*int64)(unsafe.Add(a, uint32(d7)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(l)+48)) = HJ
	HK = *(*int64)(unsafe.Add(a, uint32(d7)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(a, uint32(l)+56)) = HK
	HL = *(*int64)(unsafe.Add(a, uint32(d7)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(l)+64)) = HL
	t0 = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[148])))
	b5 = Fn4235(m, t0, l+48, 6)
	a = m.M
	if b5 == 0 {
		i = 1
		j = 15
		goto c
	}
	eP = m.G1
	HM = *(*int64)(unsafe.Add(a, uint32(eP)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(l)+48)) = HM
	HN = *(*int64)(unsafe.Add(a, uint32(eP)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(a, uint32(l)+56)) = HN
	HO = *(*int64)(unsafe.Add(a, uint32(eP)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(l)+64)) = HO
	eQ = 0
df:
	g4 = *(*int32)(unsafe.Add(a, uint32(l+48+eQ)))
	b6 = Fn4236(m, b5, g4)
	a = m.M
	if b6 == 0 {
		goto aj
	}
	t1 = m.G1
	t2 = *(*int32)(unsafe.Add(a, uint32(t1)+uint32(_consts[119])))
	t3 = m.Env.PyDict_SetItem(m, t2, g4, b6)
	a = m.M
	if t3 < 0 {
		goto aj
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < g5 {
		goto ak
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = g6
	if g6 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
ak:
	g7 = eQ + 4
	if g7 != 24 {
		eQ = g7
		goto df
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < g8 {
		goto al
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = g9
	if g9 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
al:
	d8 = m.G1
	t4 = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(l)+48)) = t4
	HP = *(*int64)(unsafe.Add(a, uint32(d8)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(l)+52)) = HP
	t5 = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(l)+60)) = t5
	t6 = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[140])))
	w = Fn4235(m, t6, l+48, 4)
	a = m.M
	if w != 0 {
		goto dg
	}
	i = 1
	j = 16
	goto c
m:
	c = 521
	b = fm
	d = fn
	e = 0
	goto a
h:
	r7 = 0
	n = cL
	o = r7
	p = cM
	q = r7
	goto d
am:
	cL = 521
	cM = r6
	goto h
an:
	c = 521
	b = r4
	d = 0
	e = r5
	goto a
ao:
	f = 521
	g = r3
	h = 0
	goto b
ap:
	n = 533
	o = r2
	p = r
	q = 0
	goto d
aj:
	c = 15
	b = b5
	d = 0
	e = b6
	goto a
dg:
	d9 = m.G1
	ha = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[151])))
	hb = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[152])))
	hc = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[150])))
	ay = 16
	hd = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[149])))
	b7 = Fn4236(m, w, hd)
	a = m.M
	if b7 == 0 {
		u = ay
		v = w
		goto e
	}
	he = 0
	t7 = m.G1
	t8 = *(*int32)(unsafe.Add(a, uint32(t7)+uint32(_consts[119])))
	t9 = m.Env.PyDict_SetItem(m, t8, hd, b7)
	a = m.M
	if t9 < he {
		c = ay
		b = w
		d = he
		e = b7
		goto a
	}
	hf = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < hf {
		goto aq
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = hg
	if hg != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
aq:
	b8 = Fn4236(m, w, hc)
	a = m.M
	if b8 == 0 {
		u = ay
		v = w
		goto e
	}
	hh = 0
	ua = m.G1
	ub = *(*int32)(unsafe.Add(a, uint32(ua)+uint32(_consts[119])))
	uc = m.Env.PyDict_SetItem(m, ub, hc, b8)
	a = m.M
	if uc < hh {
		c = ay
		b = w
		d = hh
		e = b8
		goto a
	}
	hi = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < hi {
		goto ar
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = hj
	if hj != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
ar:
	b9 = Fn4236(m, w, hb)
	a = m.M
	if b9 == 0 {
		u = ay
		v = w
		goto e
	}
	hk = 0
	ud = m.G1
	ue = *(*int32)(unsafe.Add(a, uint32(ud)+uint32(_consts[119])))
	uf = m.Env.PyDict_SetItem(m, ue, hb, b9)
	a = m.M
	if uf < hk {
		c = ay
		b = w
		d = hk
		e = b9
		goto a
	}
	hl = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < hl {
		goto as
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = hm
	if hm != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
as:
	ca = Fn4236(m, w, ha)
	a = m.M
	if ca == 0 {
		u = ay
		v = w
		goto e
	}
	hn = 0
	ug = m.G1
	uh = *(*int32)(unsafe.Add(a, uint32(ug)+uint32(_consts[119])))
	ui = m.Env.PyDict_SetItem(m, uh, ha, ca)
	a = m.M
	if ui < hn {
		c = ay
		b = w
		d = hn
		e = ca
		goto a
	}
	ho = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < ho {
		goto at
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = hp
	if hp != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
at:
	hq = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < hq {
		goto au
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = hr
	if hr != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
au:
	hs = m.G1
	HQ = *(*int64)(unsafe.Add(a, uint32(hs)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(l)+48)) = HQ
	uj = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[154])))
	af = Fn4235(m, uj, l+48, 2)
	a = m.M
	if af == 0 {
		i = 1
		j = 17
		goto c
	}
	ht = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[155])))
	ea = 17
	hv = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[153])))
	cb = Fn4236(m, af, hv)
	a = m.M
	if cb == 0 {
		u = ea
		v = af
		goto e
	}
	hw = 0
	uk = m.G1
	ul = *(*int32)(unsafe.Add(a, uint32(uk)+uint32(_consts[119])))
	um = m.Env.PyDict_SetItem(m, ul, hv, cb)
	a = m.M
	if um < hw {
		c = ea
		b = af
		d = hw
		e = cb
		goto a
	}
	hx = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < hx {
		goto av
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = hy
	if hy != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
av:
	cc = Fn4236(m, af, hu)
	a = m.M
	if cc == 0 {
		u = ea
		v = af
		goto e
	}
	hz = 0
	un = m.G1
	uo = *(*int32)(unsafe.Add(a, uint32(un)+uint32(_consts[119])))
	up = m.Env.PyDict_SetItem(m, uo, hu, cc)
	a = m.M
	if up < hz {
		c = ea
		b = af
		d = hz
		e = cc
		goto a
	}
	hA = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < hA {
		goto aw
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = hB
	if hB != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
aw:
	hC = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < hC {
		goto ax
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = hD
	if hD != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ax:
	eR = m.G1
	HR = *(*int64)(unsafe.Add(a, uint32(eR)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(l)+48)) = HR
	uq = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(l)+56)) = uq
	ur = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[158])))
	A = Fn4235(m, ur, l+48, 3)
	a = m.M
	if A == 0 {
		i = 1
		j = 19
		goto c
	}
	eS = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[157])))
	hF = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[159])))
	cd = 19
	hG = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[156])))
	ce = Fn4236(m, A, hG)
	a = m.M
	if ce == 0 {
		u = cd
		v = A
		goto e
	}
	hH = 0
	us = m.G1
	ut = *(*int32)(unsafe.Add(a, uint32(us)+uint32(_consts[119])))
	uu = m.Env.PyDict_SetItem(m, ut, hG, ce)
	a = m.M
	if uu < hH {
		c = cd
		b = A
		d = hH
		e = ce
		goto a
	}
	hI = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < hI {
		goto ay
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = hJ
	if hJ != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
ay:
	cf = Fn4236(m, A, hF)
	a = m.M
	if cf == 0 {
		u = cd
		v = A
		goto e
	}
	hK = 0
	uv = m.G1
	uw = *(*int32)(unsafe.Add(a, uint32(uv)+uint32(_consts[119])))
	ux = m.Env.PyDict_SetItem(m, uw, hF, cf)
	a = m.M
	if ux < hK {
		c = cd
		b = A
		d = hK
		e = cf
		goto a
	}
	hL = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < hL {
		goto az
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = hM
	if hM != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
az:
	cg = Fn4236(m, A, hE)
	a = m.M
	if cg == 0 {
		u = cd
		v = A
		goto e
	}
	hN = 0
	uy = m.G1
	uz = *(*int32)(unsafe.Add(a, uint32(uy)+uint32(_consts[119])))
	uA = m.Env.PyDict_SetItem(m, uz, hE, cg)
	a = m.M
	if uA < hN {
		c = cd
		b = A
		d = hN
		e = cg
		goto a
	}
	hO = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < hO {
		goto aA
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = hP
	if hP != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
aA:
	hQ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < hQ {
		goto aB
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = hR
	if hR != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aB:
	eT = m.G1
	uB = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(l)+48)) = uB
	uC = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(l)+52)) = uC
	uD = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[162])))
	ag = Fn4235(m, uD, l+48, 2)
	a = m.M
	if ag == 0 {
		i = 1
		j = 20
		goto c
	}
	hS = m.G1
	hT = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[161])))
	eb = 20
	hU = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[160])))
	ch = Fn4236(m, ag, hU)
	a = m.M
	if ch == 0 {
		u = eb
		v = ag
		goto e
	}
	hV = 0
	uE = m.G1
	uF = *(*int32)(unsafe.Add(a, uint32(uE)+uint32(_consts[119])))
	uG = m.Env.PyDict_SetItem(m, uF, hU, ch)
	a = m.M
	if uG < hV {
		c = eb
		b = ag
		d = hV
		e = ch
		goto a
	}
	hW = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < hW {
		goto aC
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = hX
	if hX != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
aC:
	ci = Fn4236(m, ag, hT)
	a = m.M
	if ci == 0 {
		u = eb
		v = ag
		goto e
	}
	hY = 0
	uH = m.G1
	uI = *(*int32)(unsafe.Add(a, uint32(uH)+uint32(_consts[119])))
	uJ = m.Env.PyDict_SetItem(m, uI, hT, ci)
	a = m.M
	if uJ < hY {
		c = eb
		b = ag
		d = hY
		e = ci
		goto a
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < hZ {
		goto aD
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = h0
	if h0 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
aD:
	h1 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < h1 {
		goto aE
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = h2
	if h2 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aE:
	h3 = m.G1
	uK = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(l)+48)) = uK
	uL = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[164])))
	bn = Fn4235(m, uL, l+48, 1)
	a = m.M
	if bn == 0 {
		i = 1
		j = 21
		goto c
	}
	h4 = 21
	uM = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(uM)+uint32(_consts[163])))
	cj = Fn4236(m, bn, h5)
	a = m.M
	if cj == 0 {
		u = h4
		v = bn
		goto e
	}
	h6 = 0
	uN = m.G1
	uO = *(*int32)(unsafe.Add(a, uint32(uN)+uint32(_consts[119])))
	uP = m.Env.PyDict_SetItem(m, uO, h5, cj)
	a = m.M
	if uP < h6 {
		c = h4
		b = bn
		d = h6
		e = cj
		goto a
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < h7 {
		goto aF
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = h8
	if h8 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
aF:
	h9 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < h9 {
		goto aG
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = ia
	if ia != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
aG:
	ib = m.G1
	uQ = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(l)+48)) = uQ
	uR = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[166])))
	bo = Fn4235(m, uR, l+48, 1)
	a = m.M
	if bo == 0 {
		i = 1
		j = 23
		goto c
	}
	ic = 23
	uS = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(uS)+uint32(_consts[165])))
	ck = Fn4236(m, bo, id)
	a = m.M
	if ck == 0 {
		u = ic
		v = bo
		goto e
	}
	ie = 0
	uT = m.G1
	uU = *(*int32)(unsafe.Add(a, uint32(uT)+uint32(_consts[119])))
	uV = m.Env.PyDict_SetItem(m, uU, id, ck)
	a = m.M
	if uV < ie {
		c = ic
		b = bo
		d = ie
		e = ck
		goto a
	}
	ig = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < ig {
		goto aH
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = ih
	if ih != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
aH:
	ii = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < ii {
		goto aI
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = ij
	if ij != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
aI:
	ik = m.G1
	uW = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(l)+48)) = uW
	uX = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[168])))
	bp = Fn4235(m, uX, l+48, 1)
	a = m.M
	if bp == 0 {
		i = 1
		j = 24
		goto c
	}
	il = 24
	uY = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(uY)+uint32(_consts[167])))
	cl = Fn4236(m, bp, im)
	a = m.M
	if cl == 0 {
		u = il
		v = bp
		goto e
	}
	in = 0
	uZ = m.G1
	u0 = *(*int32)(unsafe.Add(a, uint32(uZ)+uint32(_consts[119])))
	u1 = m.Env.PyDict_SetItem(m, u0, im, cl)
	a = m.M
	if u1 < in {
		c = il
		b = bp
		d = in
		e = cl
		goto a
	}
	io = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < io {
		goto aJ
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = ip
	if ip != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
aJ:
	iq = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < iq {
		goto aK
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = ir
	if ir != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
aK:
	is = m.G1
	u2 = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(l)+48)) = u2
	u3 = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[170])))
	bq = Fn4235(m, u3, l+48, 1)
	a = m.M
	if bq == 0 {
		i = 1
		j = 25
		goto c
	}
	it = 25
	u4 = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(u4)+uint32(_consts[169])))
	cm = Fn4236(m, bq, iu)
	a = m.M
	if cm == 0 {
		u = it
		v = bq
		goto e
	}
	iv = 0
	u5 = m.G1
	u6 = *(*int32)(unsafe.Add(a, uint32(u5)+uint32(_consts[119])))
	u7 = m.Env.PyDict_SetItem(m, u6, iu, cm)
	a = m.M
	if u7 < iv {
		c = it
		b = bq
		d = iv
		e = cm
		goto a
	}
	iw = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < iw {
		goto aL
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = ix
	if ix != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
aL:
	iy = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < iy {
		goto aM
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = iz
	if iz != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
aM:
	B = m.Env.PyDict_New(m)
	a = m.M
	if B == 0 {
		i = 1
		j = 28
		goto c
	}
	iA = 0
	ec = 28
	iB = m.G1
	u8 = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[171])))
	u9 = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[172])))
	va = m.Env.PyDict_SetItem(m, B, u8, u9)
	a = m.M
	if !(iA <= va) {
		c = ec
		b = B
		d = iA
		e = 0
		goto a
	}
	iC = 0
	iD = m.G1
	vb = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[173])))
	vc = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[174])))
	vd = m.Env.PyDict_SetItem(m, B, vb, vc)
	a = m.M
	if !(iC <= vd) {
		c = ec
		b = B
		d = iC
		e = 0
		goto a
	}
	iE = 0
	iF = m.G1
	ve = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[175])))
	vf = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[172])))
	vg = m.Env.PyDict_SetItem(m, B, ve, vf)
	a = m.M
	if !(iE <= vg) {
		c = ec
		b = B
		d = iE
		e = 0
		goto a
	}
	iG = 0
	cS = m.G1
	vh = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[176])))
	vi = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[177])))
	vj = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[119])))
	vk = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[178])))
	az = Fn4237(m, cS+701952, vh, iG, vi, vj, vk)
	a = m.M
	if az == 0 {
		c = ec
		b = B
		d = iG
		e = 0
		goto a
	}
	vl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, az)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(az)+76)) = B
	cT = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cT {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = cT + 1
	if cT == 1073741823 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = cT
	if cT != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
n:
	iH = 0
	iI = m.G1
	vm = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[119])))
	vn = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[176])))
	vo = m.Env.PyDict_SetItem(m, vm, vn, az)
	a = m.M
	if !(iH <= vo) {
		n = 28
		o = iH
		p = az
		q = 0
		goto d
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < iJ {
		goto aN
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = iK
	if iK != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aN:
	N = m.Env.PyDict_New(m)
	a = m.M
	if N == 0 {
		i = 1
		j = 70
		goto c
	}
	iL = 0
	eU = 70
	iM = m.G1
	vp = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[179])))
	vq = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[149])))
	vr = m.Env.PyDict_SetItem(m, N, vp, vq)
	a = m.M
	if !(iL <= vr) {
		n = eU
		o = 0
		p = N
		q = iL
		goto d
	}
	iN = 0
	iO = m.G1
	vs = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[175])))
	vt = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[149])))
	vu = m.Env.PyDict_SetItem(m, N, vs, vt)
	a = m.M
	if !(iN <= vu) {
		n = eU
		o = 0
		p = N
		q = iN
		goto d
	}
	iP = 0
	cU = m.G1
	vv = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[180])))
	vw = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[177])))
	vx = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[119])))
	vy = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[181])))
	aA = Fn4237(m, cU+701968, vv, iP, vw, vx, vy)
	a = m.M
	if aA == 0 {
		n = eU
		o = 0
		p = N
		q = iP
		goto d
	}
	vz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aA)+76)) = N
	cV = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cV {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = cV + 1
	if cV == 1073741823 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = cV
	if cV != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
o:
	iQ = 0
	iR = m.G1
	vA = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[119])))
	vB = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[180])))
	vC = m.Env.PyDict_SetItem(m, vA, vB, aA)
	a = m.M
	if !(iQ <= vC) {
		c = 70
		b = aA
		d = iQ
		e = 0
		goto a
	}
	iS = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < iS {
		goto aO
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = iT
	if iT != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aO:
	O = m.Env.PyDict_New(m)
	a = m.M
	if O == 0 {
		i = 1
		j = 81
		goto c
	}
	iU = 0
	eV = 81
	iV = m.G1
	vD = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[182])))
	vE = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[183])))
	vF = m.Env.PyDict_SetItem(m, O, vD, vE)
	a = m.M
	if !(iU <= vF) {
		c = eV
		b = O
		d = iU
		e = 0
		goto a
	}
	iW = 0
	iX = m.G1
	vG = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[175])))
	vH = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[149])))
	vI = m.Env.PyDict_SetItem(m, O, vG, vH)
	a = m.M
	if !(iW <= vI) {
		c = eV
		b = O
		d = iW
		e = 0
		goto a
	}
	iY = 0
	cW = m.G1
	vJ = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[184])))
	vK = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[177])))
	vL = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[119])))
	vM = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[185])))
	aB = Fn4237(m, cW+701984, vJ, iY, vK, vL, vM)
	a = m.M
	if aB == 0 {
		c = eV
		b = O
		d = iY
		e = 0
		goto a
	}
	vN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aB)+76)) = O
	cX = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cX {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = cX + 1
	if cX == 1073741823 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = cX
	if cX != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
p:
	iZ = 0
	i0 = m.G1
	vO = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[119])))
	vP = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[184])))
	vQ = m.Env.PyDict_SetItem(m, vO, vP, aB)
	a = m.M
	if !(iZ <= vQ) {
		n = 81
		o = iZ
		p = aB
		q = 0
		goto d
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < i1 {
		goto aP
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = i2
	if i2 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aP:
	P = m.Env.PyDict_New(m)
	a = m.M
	if P == 0 {
		i = 1
		j = 133
		goto c
	}
	i3 = 0
	eW = 133
	i4 = m.G1
	vR = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[171])))
	vS = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[149])))
	vT = m.Env.PyDict_SetItem(m, P, vR, vS)
	a = m.M
	if !(i3 <= vT) {
		n = eW
		o = 0
		p = P
		q = i3
		goto d
	}
	i5 = 0
	i6 = m.G1
	vU = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[175])))
	vV = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[186])))
	vW = m.Env.PyDict_SetItem(m, P, vU, vV)
	a = m.M
	if !(i5 <= vW) {
		n = eW
		o = 0
		p = P
		q = i5
		goto d
	}
	i7 = 0
	cY = m.G1
	vX = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[187])))
	vY = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[177])))
	vZ = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[119])))
	v0 = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[188])))
	aC = Fn4237(m, cY+702000, vX, i7, vY, vZ, v0)
	a = m.M
	if aC == 0 {
		n = eW
		o = 0
		p = P
		q = i7
		goto d
	}
	v1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aC)+76)) = P
	cZ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cZ {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = cZ + 1
	if cZ == 1073741823 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = cZ
	if cZ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
q:
	i8 = 0
	i9 = m.G1
	v2 = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[119])))
	v3 = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[187])))
	v4 = m.Env.PyDict_SetItem(m, v2, v3, aC)
	a = m.M
	if !(i8 <= v4) {
		c = 133
		b = aC
		d = i8
		e = 0
		goto a
	}
	ja = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ja {
		goto aQ
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = jb
	if jb != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aQ:
	Q = m.Env.PyDict_New(m)
	a = m.M
	if Q == 0 {
		i = 1
		j = 143
		goto c
	}
	jc = 0
	eX = 143
	jd = m.G1
	v5 = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[171])))
	v6 = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[149])))
	v7 = m.Env.PyDict_SetItem(m, Q, v5, v6)
	a = m.M
	if !(jc <= v7) {
		c = eX
		b = Q
		d = jc
		e = 0
		goto a
	}
	je = 0
	jf = m.G1
	v8 = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[175])))
	v9 = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[189])))
	wa = m.Env.PyDict_SetItem(m, Q, v8, v9)
	a = m.M
	if !(je <= wa) {
		c = eX
		b = Q
		d = je
		e = 0
		goto a
	}
	jg = 0
	c0 = m.G1
	wb = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[190])))
	wc = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[177])))
	wd = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[119])))
	we = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[191])))
	aD = Fn4237(m, c0+702016, wb, jg, wc, wd, we)
	a = m.M
	if aD == 0 {
		c = eX
		b = Q
		d = jg
		e = 0
		goto a
	}
	wf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aD)+76)) = Q
	c1 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < c1 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = c1 + 1
	if c1 == 1073741823 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = c1
	if c1 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
r:
	jh = 0
	ji = m.G1
	wg = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[119])))
	wh = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[190])))
	wi = m.Env.PyDict_SetItem(m, wg, wh, aD)
	a = m.M
	if !(jh <= wi) {
		n = 143
		o = jh
		p = aD
		q = 0
		goto d
	}
	jj = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < jj {
		goto aR
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = jk
	if jk != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aR:
	R = m.Env.PyDict_New(m)
	a = m.M
	if R == 0 {
		i = 1
		j = 157
		goto c
	}
	jl = 0
	eY = 157
	jm = m.G1
	wj = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[171])))
	wk = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[149])))
	wl = m.Env.PyDict_SetItem(m, R, wj, wk)
	a = m.M
	if !(jl <= wl) {
		n = eY
		o = 0
		p = R
		q = jl
		goto d
	}
	jn = 0
	jo = m.G1
	wm = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[175])))
	wn = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[192])))
	wo = m.Env.PyDict_SetItem(m, R, wm, wn)
	a = m.M
	if !(jn <= wo) {
		n = eY
		o = 0
		p = R
		q = jn
		goto d
	}
	jp = 0
	c2 = m.G1
	wp = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[193])))
	wq = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[177])))
	wr = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[119])))
	ws = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[194])))
	aE = Fn4237(m, c2+702032, wp, jp, wq, wr, ws)
	a = m.M
	if aE == 0 {
		n = eY
		o = 0
		p = R
		q = jp
		goto d
	}
	wt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aE)+76)) = R
	c3 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < c3 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = c3 + 1
	if c3 == 1073741823 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = c3
	if c3 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
s:
	jq = 0
	jr = m.G1
	wu = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[119])))
	wv = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[193])))
	ww = m.Env.PyDict_SetItem(m, wu, wv, aE)
	a = m.M
	if !(jq <= ww) {
		c = 157
		b = aE
		d = jq
		e = 0
		goto a
	}
	js = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < js {
		goto aS
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = jt
	if jt != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aS:
	ju = 171
	wx = m.G1
	wy = *(*int32)(unsafe.Add(a, uint32(wx)+uint32(_consts[152])))
	c4 = Fn4238(m, wy)
	a = m.M
	if c4 == 0 {
		i = 1
		j = ju
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l)+48)) = 0
	wz = m.G39
	*(*int32)(unsafe.Add(a, uint32(l)+60)) = wz
	wA = m.G25
	*(*int32)(unsafe.Add(a, uint32(l)+56)) = wA
	wB = m.G1
	wC = *(*int32)(unsafe.Add(a, uint32(wB)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(l)+52)) = wC
	cn = Fn4239(m, c4, l+48|4, -2147483645)
	a = m.M
	jv = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < jv {
		goto aT
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = jw
	if jw != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
aT:
	if cn == 0 {
		i = 1
		j = ju
		goto c
	}
	jx = 0
	jy = m.G1
	wD = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[119])))
	wE = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[195])))
	wF = m.Env.PyDict_SetItem(m, wD, wE, cn)
	a = m.M
	if !(jx <= wF) {
		c = 171
		b = cn
		d = jx
		e = 0
		goto a
	}
	jz = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < jz {
		goto aU
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = jA
	if jA != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
aU:
	S = m.Env.PyDict_New(m)
	a = m.M
	if S == 0 {
		i = 1
		j = 174
		goto c
	}
	jB = 0
	eZ = 174
	jC = m.G1
	wG = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[196])))
	wH = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[195])))
	wI = m.Env.PyDict_SetItem(m, S, wG, wH)
	a = m.M
	if !(jB <= wI) {
		c = eZ
		b = S
		d = jB
		e = 0
		goto a
	}
	jD = 0
	jE = m.G1
	wJ = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[175])))
	wK = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[197])))
	wL = m.Env.PyDict_SetItem(m, S, wJ, wK)
	a = m.M
	if !(jD <= wL) {
		c = eZ
		b = S
		d = jD
		e = 0
		goto a
	}
	jF = 0
	c5 = m.G1
	wM = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[198])))
	wN = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[177])))
	wO = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[119])))
	wP = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[199])))
	aF = Fn4237(m, c5+702048, wM, jF, wN, wO, wP)
	a = m.M
	if aF == 0 {
		c = eZ
		b = S
		d = 0
		e = jF
		goto a
	}
	wQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aF)+76)) = S
	c6 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < c6 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = c6 + 1
	if c6 == 1073741823 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = c6
	if c6 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
t:
	jG = 0
	jH = m.G1
	wR = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[119])))
	wS = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[198])))
	wT = m.Env.PyDict_SetItem(m, wR, wS, aF)
	a = m.M
	if !(jG <= wT) {
		f = 174
		g = aF
		h = jG
		goto b
	}
	jI = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < jI {
		goto aV
	}
	jJ = jI + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = jJ
	if jJ != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aV:
	T = m.Env.PyDict_New(m)
	a = m.M
	if T == 0 {
		i = 1
		j = 181
		goto c
	}
	jK = 0
	e0 = 181
	jL = m.G1
	wU = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[171])))
	wV = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[149])))
	wW = m.Env.PyDict_SetItem(m, T, wU, wV)
	a = m.M
	if !(jK <= wW) {
		f = e0
		g = T
		h = jK
		goto b
	}
	jM = 0
	jN = m.G1
	wX = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[175])))
	wY = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[145])))
	wZ = m.Env.PyDict_SetItem(m, T, wX, wY)
	a = m.M
	if !(jM <= wZ) {
		f = e0
		g = T
		h = jM
		goto b
	}
	jO = 0
	c7 = m.G1
	w0 = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[200])))
	w1 = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[177])))
	w2 = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[119])))
	w3 = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[201])))
	aG = Fn4237(m, c7+702064, w0, jO, w1, w2, w3)
	a = m.M
	if aG == 0 {
		f = e0
		g = T
		h = jO
		goto b
	}
	w4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aG)+76)) = T
	c8 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < c8 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = c8 + 1
	if c8 == 1073741823 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = c8
	if c8 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
u:
	jP = 0
	jQ = m.G1
	w5 = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[119])))
	w6 = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[200])))
	w7 = m.Env.PyDict_SetItem(m, w5, w6, aG)
	a = m.M
	if !(jP <= w7) {
		c = 181
		b = aG
		d = jP
		e = 0
		goto a
	}
	jR = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < jR {
		goto aW
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = jS
	if jS != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aW:
	U = m.Env.PyDict_New(m)
	a = m.M
	if U == 0 {
		i = 1
		j = 191
		goto c
	}
	jT = 0
	e1 = 191
	jU = m.G1
	w8 = *(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[171])))
	w9 = *(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[149])))
	xa = m.Env.PyDict_SetItem(m, U, w8, w9)
	a = m.M
	if !(jT <= xa) {
		c = e1
		b = U
		d = jT
		e = 0
		goto a
	}
	jV = 0
	jW = m.G1
	xb = *(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[175])))
	xc = *(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[202])))
	xd = m.Env.PyDict_SetItem(m, U, xb, xc)
	a = m.M
	if !(jV <= xd) {
		c = e1
		b = U
		d = jV
		e = 0
		goto a
	}
	jX = 0
	c9 = m.G1
	xe = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[203])))
	xf = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[177])))
	xg = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[119])))
	xh = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[204])))
	aH = Fn4237(m, c9+702080, xe, jX, xf, xg, xh)
	a = m.M
	if aH == 0 {
		c = e1
		b = U
		d = 0
		e = jX
		goto a
	}
	xi = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aH)+76)) = U
	da = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < da {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = da + 1
	if da == 1073741823 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = da
	if da != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
v:
	jY = 0
	jZ = m.G1
	xj = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[119])))
	xk = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[203])))
	xl = m.Env.PyDict_SetItem(m, xj, xk, aH)
	a = m.M
	if !(jY <= xl) {
		f = 191
		g = aH
		h = jY
		goto b
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < j0 {
		goto aX
	}
	j1 = j0 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = j1
	if j1 != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aX:
	V = m.Env.PyDict_New(m)
	a = m.M
	if V == 0 {
		i = 1
		j = 201
		goto c
	}
	j2 = 0
	e2 = 201
	j3 = m.G1
	xm = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[171])))
	xn = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[149])))
	xo = m.Env.PyDict_SetItem(m, V, xm, xn)
	a = m.M
	if !(j2 <= xo) {
		f = e2
		g = V
		h = j2
		goto b
	}
	j4 = 0
	j5 = m.G1
	xp = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[175])))
	xq = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[146])))
	xr = m.Env.PyDict_SetItem(m, V, xp, xq)
	a = m.M
	if !(j4 <= xr) {
		f = e2
		g = V
		h = j4
		goto b
	}
	j6 = 0
	db = m.G1
	xs = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[205])))
	xt = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[177])))
	xu = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[119])))
	xv = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[206])))
	aI = Fn4237(m, db+702096, xs, j6, xt, xu, xv)
	a = m.M
	if aI == 0 {
		f = e2
		g = V
		h = j6
		goto b
	}
	xw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aI)+76)) = V
	dc = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dc {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = dc + 1
	if dc == 1073741823 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = dc
	if dc != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
w:
	j7 = 0
	j8 = m.G1
	xx = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[119])))
	xy = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[205])))
	xz = m.Env.PyDict_SetItem(m, xx, xy, aI)
	a = m.M
	if !(j7 <= xz) {
		c = 201
		b = aI
		d = j7
		e = 0
		goto a
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < j9 {
		goto aY
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = ka
	if ka != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aY:
	W = m.Env.PyDict_New(m)
	a = m.M
	if W == 0 {
		i = 1
		j = 216
		goto c
	}
	kb = 0
	e3 = 216
	kc = m.G1
	xA = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[171])))
	xB = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[149])))
	xC = m.Env.PyDict_SetItem(m, W, xA, xB)
	a = m.M
	if !(kb <= xC) {
		c = e3
		b = W
		d = kb
		e = 0
		goto a
	}
	kd = 0
	ke = m.G1
	xD = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[175])))
	xE = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[207])))
	xF = m.Env.PyDict_SetItem(m, W, xD, xE)
	a = m.M
	if !(kd <= xF) {
		c = e3
		b = W
		d = kd
		e = 0
		goto a
	}
	kf = 0
	dd = m.G1
	xG = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[208])))
	xH = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[177])))
	xI = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[119])))
	xJ = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[209])))
	aJ = Fn4237(m, dd+702112, xG, kf, xH, xI, xJ)
	a = m.M
	if aJ == 0 {
		c = e3
		b = W
		d = 0
		e = kf
		goto a
	}
	xK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aJ)+76)) = W
	de = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < de {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = de + 1
	if de == 1073741823 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = de
	if de != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
x:
	kg = 0
	kh = m.G1
	xL = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[119])))
	xM = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[208])))
	xN = m.Env.PyDict_SetItem(m, xL, xM, aJ)
	a = m.M
	if !(kg <= xN) {
		f = 216
		g = aJ
		h = kg
		goto b
	}
	ki = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < ki {
		goto aZ
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = kj
	if kj != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aZ:
	X = m.Env.PyDict_New(m)
	a = m.M
	if X == 0 {
		i = 1
		j = 231
		goto c
	}
	kk = 0
	e4 = 231
	kl = m.G1
	xO = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[171])))
	xP = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[149])))
	xQ = m.Env.PyDict_SetItem(m, X, xO, xP)
	a = m.M
	if !(kk <= xQ) {
		f = e4
		g = X
		h = kk
		goto b
	}
	km = 0
	kn = m.G1
	xR = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[175])))
	xS = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[210])))
	xT = m.Env.PyDict_SetItem(m, X, xR, xS)
	a = m.M
	if !(km <= xT) {
		f = e4
		g = X
		h = km
		goto b
	}
	ko = 0
	df = m.G1
	xU = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[211])))
	xV = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[177])))
	xW = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[119])))
	xX = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[212])))
	aK = Fn4237(m, df+702128, xU, ko, xV, xW, xX)
	a = m.M
	if aK == 0 {
		f = e4
		g = X
		h = ko
		goto b
	}
	xY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aK)+76)) = X
	dg = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dg {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = dg + 1
	if dg == 1073741823 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = dg
	if dg != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
y:
	kp = 0
	kq = m.G1
	xZ = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[119])))
	x0 = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[211])))
	x1 = m.Env.PyDict_SetItem(m, xZ, x0, aK)
	a = m.M
	if !(kp <= x1) {
		c = 231
		b = aK
		d = kp
		e = 0
		goto a
	}
	kr = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < kr {
		goto a0
	}
	ks = kr + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = ks
	if ks != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
a0:
	Y = m.Env.PyDict_New(m)
	a = m.M
	if Y == 0 {
		i = 1
		j = 241
		goto c
	}
	kt = 0
	e5 = 241
	ku = m.G1
	x2 = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[171])))
	x3 = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[149])))
	x4 = m.Env.PyDict_SetItem(m, Y, x2, x3)
	a = m.M
	if !(kt <= x4) {
		c = e5
		b = Y
		d = kt
		e = 0
		goto a
	}
	kv = 0
	kw = m.G1
	x5 = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[175])))
	x6 = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[147])))
	x7 = m.Env.PyDict_SetItem(m, Y, x5, x6)
	a = m.M
	if !(kv <= x7) {
		c = e5
		b = Y
		d = kv
		e = 0
		goto a
	}
	kx = 0
	dh = m.G1
	x8 = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[213])))
	x9 = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[177])))
	ya = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[119])))
	yb = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[214])))
	aL = Fn4237(m, dh+702144, x8, kx, x9, ya, yb)
	a = m.M
	if aL == 0 {
		c = e5
		b = Y
		d = 0
		e = kx
		goto a
	}
	yc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aL)+76)) = Y
	di = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < di {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = di + 1
	if di == 1073741823 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = di
	if di != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
z:
	ky = 0
	kz = m.G1
	yd = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[119])))
	ye = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[213])))
	yf = m.Env.PyDict_SetItem(m, yd, ye, aL)
	a = m.M
	if !(ky <= yf) {
		f = 241
		g = aL
		h = ky
		goto b
	}
	kA = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < kA {
		goto a1
	}
	kB = kA + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = kB
	if kB != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
a1:
	Z = m.Env.PyDict_New(m)
	a = m.M
	if Z == 0 {
		i = 1
		j = 251
		goto c
	}
	kC = 0
	e6 = 251
	kD = m.G1
	yg = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[215])))
	yh = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[149])))
	yi = m.Env.PyDict_SetItem(m, Z, yg, yh)
	a = m.M
	if !(kC <= yi) {
		f = e6
		g = Z
		h = kC
		goto b
	}
	kE = 0
	kF = m.G1
	yj = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[175])))
	yk = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[149])))
	yl = m.Env.PyDict_SetItem(m, Z, yj, yk)
	a = m.M
	if !(kE <= yl) {
		f = e6
		g = Z
		h = kE
		goto b
	}
	kG = 0
	dj = m.G1
	ym = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[216])))
	yn = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[177])))
	yo = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[119])))
	yp = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[217])))
	aM = Fn4237(m, dj+702160, ym, kG, yn, yo, yp)
	a = m.M
	if aM == 0 {
		f = e6
		g = Z
		h = kG
		goto b
	}
	yq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aM)+76)) = Z
	dk = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dk {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = dk + 1
	if dk == 1073741823 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = dk
	if dk != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
A:
	kH = 0
	kI = m.G1
	yr = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[119])))
	ys = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[216])))
	yt = m.Env.PyDict_SetItem(m, yr, ys, aM)
	a = m.M
	if !(kH <= yt) {
		c = 251
		b = aM
		d = kH
		e = 0
		goto a
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < kJ {
		goto a2
	}
	kK = kJ + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = kK
	if kK != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
a2:
	aa = m.Env.PyDict_New(m)
	a = m.M
	if aa == 0 {
		i = 1
		j = 257
		goto c
	}
	kL = 0
	e7 = 257
	kM = m.G1
	yu = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[218])))
	yv = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[149])))
	yw = m.Env.PyDict_SetItem(m, aa, yu, yv)
	a = m.M
	if !(kL <= yw) {
		c = e7
		b = aa
		d = kL
		e = 0
		goto a
	}
	kN = 0
	kO = m.G1
	yx = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[175])))
	yy = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[219])))
	yz = m.Env.PyDict_SetItem(m, aa, yx, yy)
	a = m.M
	if !(kN <= yz) {
		c = e7
		b = aa
		d = kN
		e = 0
		goto a
	}
	kP = 0
	dl = m.G1
	yA = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[220])))
	yB = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[177])))
	yC = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[119])))
	yD = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[221])))
	aN = Fn4237(m, dl+702176, yA, kP, yB, yC, yD)
	a = m.M
	if aN == 0 {
		c = e7
		b = aa
		d = 0
		e = kP
		goto a
	}
	yE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aN)+76)) = aa
	dm = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dm {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = dm + 1
	if dm == 1073741823 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = dm
	if dm != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
B:
	kQ = 0
	kR = m.G1
	yF = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[119])))
	yG = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[220])))
	yH = m.Env.PyDict_SetItem(m, yF, yG, aN)
	a = m.M
	if !(kQ <= yH) {
		f = 257
		g = aN
		h = kQ
		goto b
	}
	kS = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < kS {
		goto a3
	}
	kT = kS + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = kT
	if kT != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
a3:
	C = m.Env.PyDict_New(m)
	a = m.M
	if C == 0 {
		i = 1
		j = 267
		goto c
	}
	kU = 0
	ed = 267
	kV = m.G1
	yI = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[215])))
	yJ = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[149])))
	yK = m.Env.PyDict_SetItem(m, C, yI, yJ)
	a = m.M
	if !(kU <= yK) {
		f = ed
		g = C
		h = kU
		goto b
	}
	kW = 0
	kX = m.G1
	yL = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[222])))
	yM = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[149])))
	yN = m.Env.PyDict_SetItem(m, C, yL, yM)
	a = m.M
	if !(kW <= yN) {
		f = ed
		g = C
		h = kW
		goto b
	}
	kY = 0
	kZ = m.G1
	yO = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[175])))
	yP = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[149])))
	yQ = m.Env.PyDict_SetItem(m, C, yO, yP)
	a = m.M
	if !(kY <= yQ) {
		f = ed
		g = C
		h = kY
		goto b
	}
	k0 = 0
	dn = m.G1
	yR = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[223])))
	yS = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[177])))
	yT = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[119])))
	yU = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[224])))
	aO = Fn4237(m, dn+702192, yR, k0, yS, yT, yU)
	a = m.M
	if aO == 0 {
		f = ed
		g = C
		h = k0
		goto b
	}
	yV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aO)+76)) = C
	do = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < do {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = do + 1
	if do == 1073741823 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = do
	if do != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
C:
	k1 = 0
	k2 = m.G1
	yW = *(*int32)(unsafe.Add(a, uint32(k2)+uint32(_consts[119])))
	yX = *(*int32)(unsafe.Add(a, uint32(k2)+uint32(_consts[223])))
	yY = m.Env.PyDict_SetItem(m, yW, yX, aO)
	a = m.M
	if !(k1 <= yY) {
		c = 267
		b = aO
		d = k1
		e = 0
		goto a
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < k3 {
		goto a4
	}
	k4 = k3 + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = k4
	if k4 != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
a4:
	D = m.Env.PyDict_New(m)
	a = m.M
	if D == 0 {
		i = 1
		j = 276
		goto c
	}
	k5 = 0
	ee = 276
	k6 = m.G1
	yZ = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[215])))
	y0 = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[149])))
	y1 = m.Env.PyDict_SetItem(m, D, yZ, y0)
	a = m.M
	if !(k5 <= y1) {
		c = ee
		b = D
		d = k5
		e = 0
		goto a
	}
	k7 = 0
	k8 = m.G1
	y2 = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[225])))
	y3 = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[149])))
	y4 = m.Env.PyDict_SetItem(m, D, y2, y3)
	a = m.M
	if !(k7 <= y4) {
		c = ee
		b = D
		d = k7
		e = 0
		goto a
	}
	k9 = 0
	la = m.G1
	y5 = *(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[175])))
	y6 = *(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[149])))
	y7 = m.Env.PyDict_SetItem(m, D, y5, y6)
	a = m.M
	if !(k9 <= y7) {
		c = ee
		b = D
		d = k9
		e = 0
		goto a
	}
	lb = 0
	dp = m.G1
	y8 = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[226])))
	y9 = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[177])))
	za = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[119])))
	zb = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[227])))
	aP = Fn4237(m, dp+702208, y8, lb, y9, za, zb)
	a = m.M
	if aP == 0 {
		c = ee
		b = D
		d = 0
		e = lb
		goto a
	}
	zc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aP)+76)) = D
	dq = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dq {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = dq + 1
	if dq == 1073741823 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = dq
	if dq != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
D:
	lc = 0
	ld = m.G1
	zd = *(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[119])))
	ze = *(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[226])))
	zf = m.Env.PyDict_SetItem(m, zd, ze, aP)
	a = m.M
	if !(lc <= zf) {
		f = 276
		g = aP
		h = lc
		goto b
	}
	le = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < le {
		goto a5
	}
	lf = le + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = lf
	if lf != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
a5:
	E = m.Env.PyDict_New(m)
	a = m.M
	if E == 0 {
		i = 1
		j = 285
		goto c
	}
	lg = 0
	ef = 285
	lh = m.G1
	zg = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[215])))
	zh = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[149])))
	zi = m.Env.PyDict_SetItem(m, E, zg, zh)
	a = m.M
	if !(lg <= zi) {
		f = ef
		g = E
		h = lg
		goto b
	}
	li = 0
	lj = m.G1
	zj = *(*int32)(unsafe.Add(a, uint32(lj)+uint32(_consts[228])))
	zk = *(*int32)(unsafe.Add(a, uint32(lj)+uint32(_consts[149])))
	zl = m.Env.PyDict_SetItem(m, E, zj, zk)
	a = m.M
	if !(li <= zl) {
		f = ef
		g = E
		h = li
		goto b
	}
	lk = 0
	ll = m.G1
	zm = *(*int32)(unsafe.Add(a, uint32(ll)+uint32(_consts[175])))
	zn = *(*int32)(unsafe.Add(a, uint32(ll)+uint32(_consts[149])))
	zo = m.Env.PyDict_SetItem(m, E, zm, zn)
	a = m.M
	if !(lk <= zo) {
		f = ef
		g = E
		h = lk
		goto b
	}
	lm = 0
	dr = m.G1
	zp = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[229])))
	zq = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[177])))
	zr = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[119])))
	zs = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[230])))
	aQ = Fn4237(m, dr+702224, zp, lm, zq, zr, zs)
	a = m.M
	if aQ == 0 {
		f = ef
		g = E
		h = lm
		goto b
	}
	zt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aQ)+76)) = E
	ds = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ds {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ds + 1
	if ds == 1073741823 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ds
	if ds != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
E:
	ln = 0
	lo = m.G1
	zu = *(*int32)(unsafe.Add(a, uint32(lo)+uint32(_consts[119])))
	zv = *(*int32)(unsafe.Add(a, uint32(lo)+uint32(_consts[229])))
	zw = m.Env.PyDict_SetItem(m, zu, zv, aQ)
	a = m.M
	if !(ln <= zw) {
		c = 285
		b = aQ
		d = ln
		e = 0
		goto a
	}
	lp = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < lp {
		goto a6
	}
	lq = lp + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = lq
	if lq != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
a6:
	F = m.Env.PyDict_New(m)
	a = m.M
	if F == 0 {
		i = 1
		j = 294
		goto c
	}
	lr = 0
	eg = 294
	ls = m.G1
	zx = *(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[215])))
	zy = *(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[149])))
	zz = m.Env.PyDict_SetItem(m, F, zx, zy)
	a = m.M
	if !(lr <= zz) {
		c = eg
		b = F
		d = lr
		e = 0
		goto a
	}
	lt = 0
	lu = m.G1
	zA = *(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[231])))
	zB = *(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[149])))
	zC = m.Env.PyDict_SetItem(m, F, zA, zB)
	a = m.M
	if !(lt <= zC) {
		c = eg
		b = F
		d = lt
		e = 0
		goto a
	}
	lv = 0
	lw = m.G1
	zD = *(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[175])))
	zE = *(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[149])))
	zF = m.Env.PyDict_SetItem(m, F, zD, zE)
	a = m.M
	if !(lv <= zF) {
		c = eg
		b = F
		d = lv
		e = 0
		goto a
	}
	lx = 0
	dt = m.G1
	zG = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[232])))
	zH = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[177])))
	zI = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[119])))
	zJ = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[233])))
	aR = Fn4237(m, dt+702240, zG, lx, zH, zI, zJ)
	a = m.M
	if aR == 0 {
		c = eg
		b = F
		d = 0
		e = lx
		goto a
	}
	zK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aR)+76)) = F
	du = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < du {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = du + 1
	if du == 1073741823 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = du
	if du != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
F:
	ly = 0
	lz = m.G1
	zL = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[119])))
	zM = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[232])))
	zN = m.Env.PyDict_SetItem(m, zL, zM, aR)
	a = m.M
	if !(ly <= zN) {
		f = 294
		g = aR
		h = ly
		goto b
	}
	lA = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < lA {
		goto a7
	}
	lB = lA + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = lB
	if lB != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
a7:
	G = m.Env.PyDict_New(m)
	a = m.M
	if G == 0 {
		i = 1
		j = 303
		goto c
	}
	lC = 0
	eh = 303
	lD = m.G1
	zO = *(*int32)(unsafe.Add(a, uint32(lD)+uint32(_consts[215])))
	zP = *(*int32)(unsafe.Add(a, uint32(lD)+uint32(_consts[149])))
	zQ = m.Env.PyDict_SetItem(m, G, zO, zP)
	a = m.M
	if !(lC <= zQ) {
		f = eh
		g = G
		h = lC
		goto b
	}
	lE = 0
	lF = m.G1
	zR = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[234])))
	zS = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[149])))
	zT = m.Env.PyDict_SetItem(m, G, zR, zS)
	a = m.M
	if !(lE <= zT) {
		f = eh
		g = G
		h = lE
		goto b
	}
	lG = 0
	lH = m.G1
	zU = *(*int32)(unsafe.Add(a, uint32(lH)+uint32(_consts[175])))
	zV = *(*int32)(unsafe.Add(a, uint32(lH)+uint32(_consts[149])))
	zW = m.Env.PyDict_SetItem(m, G, zU, zV)
	a = m.M
	if !(lG <= zW) {
		f = eh
		g = G
		h = lG
		goto b
	}
	lI = 0
	dv = m.G1
	zX = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[235])))
	zY = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[177])))
	zZ = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[119])))
	z0 = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[236])))
	aS = Fn4237(m, dv+702256, zX, lI, zY, zZ, z0)
	a = m.M
	if aS == 0 {
		f = eh
		g = G
		h = lI
		goto b
	}
	z1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aS)+76)) = G
	dw = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dw {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = dw + 1
	if dw == 1073741823 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = dw
	if dw != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
G:
	lJ = 0
	lK = m.G1
	z2 = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[119])))
	z3 = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[235])))
	z4 = m.Env.PyDict_SetItem(m, z2, z3, aS)
	a = m.M
	if !(lJ <= z4) {
		c = 303
		b = aS
		d = lJ
		e = 0
		goto a
	}
	lL = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < lL {
		goto a8
	}
	lM = lL + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = lM
	if lM != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
a8:
	H = m.Env.PyDict_New(m)
	a = m.M
	if H == 0 {
		i = 1
		j = 312
		goto c
	}
	lN = 0
	ei = 312
	lO = m.G1
	z5 = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[215])))
	z6 = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[149])))
	z7 = m.Env.PyDict_SetItem(m, H, z5, z6)
	a = m.M
	if !(lN <= z7) {
		c = ei
		b = H
		d = lN
		e = 0
		goto a
	}
	lP = 0
	lQ = m.G1
	z8 = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[237])))
	z9 = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[149])))
	Aa = m.Env.PyDict_SetItem(m, H, z8, z9)
	a = m.M
	if !(lP <= Aa) {
		c = ei
		b = H
		d = lP
		e = 0
		goto a
	}
	lR = 0
	lS = m.G1
	Ab = *(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[175])))
	Ac = *(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[149])))
	Ad = m.Env.PyDict_SetItem(m, H, Ab, Ac)
	a = m.M
	if !(lR <= Ad) {
		c = ei
		b = H
		d = lR
		e = 0
		goto a
	}
	lT = 0
	dx = m.G1
	Ae = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[238])))
	Af = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[177])))
	Ag = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[119])))
	Ah = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[239])))
	aT = Fn4237(m, dx+702272, Ae, lT, Af, Ag, Ah)
	a = m.M
	if aT == 0 {
		c = ei
		b = H
		d = 0
		e = lT
		goto a
	}
	Ai = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aT)+76)) = H
	dy = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dy {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = dy + 1
	if dy == 1073741823 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = dy
	if dy != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
H:
	lU = 0
	lV = m.G1
	Aj = *(*int32)(unsafe.Add(a, uint32(lV)+uint32(_consts[119])))
	Ak = *(*int32)(unsafe.Add(a, uint32(lV)+uint32(_consts[238])))
	Al = m.Env.PyDict_SetItem(m, Aj, Ak, aT)
	a = m.M
	if !(lU <= Al) {
		f = 312
		g = aT
		h = lU
		goto b
	}
	lW = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < lW {
		goto a9
	}
	lX = lW + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = lX
	if lX != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
a9:
	I = m.Env.PyDict_New(m)
	a = m.M
	if I == 0 {
		i = 1
		j = 323
		goto c
	}
	lY = 0
	ej = 323
	lZ = m.G1
	Am = *(*int32)(unsafe.Add(a, uint32(lZ)+uint32(_consts[215])))
	An = *(*int32)(unsafe.Add(a, uint32(lZ)+uint32(_consts[149])))
	Ao = m.Env.PyDict_SetItem(m, I, Am, An)
	a = m.M
	if !(lY <= Ao) {
		f = ej
		g = I
		h = lY
		goto b
	}
	l1 = 0
	l2 = m.G1
	Ap = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[240])))
	Aq = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[149])))
	Ar = m.Env.PyDict_SetItem(m, I, Ap, Aq)
	a = m.M
	if !(l1 <= Ar) {
		f = ej
		g = I
		h = l1
		goto b
	}
	l3 = 0
	l4 = m.G1
	As = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[175])))
	At = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[149])))
	Au = m.Env.PyDict_SetItem(m, I, As, At)
	a = m.M
	if !(l3 <= Au) {
		f = ej
		g = I
		h = l3
		goto b
	}
	l5 = 0
	dz = m.G1
	Av = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[241])))
	Aw = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[177])))
	Ax = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[119])))
	Ay = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[242])))
	aU = Fn4237(m, dz+702288, Av, l5, Aw, Ax, Ay)
	a = m.M
	if aU == 0 {
		f = ej
		g = I
		h = l5
		goto b
	}
	Az = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aU)+76)) = I
	dA = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dA {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = dA + 1
	if dA == 1073741823 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = dA
	if dA != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
I:
	l6 = 0
	l7 = m.G1
	AA = *(*int32)(unsafe.Add(a, uint32(l7)+uint32(_consts[119])))
	AB = *(*int32)(unsafe.Add(a, uint32(l7)+uint32(_consts[241])))
	AC = m.Env.PyDict_SetItem(m, AA, AB, aU)
	a = m.M
	if !(l6 <= AC) {
		c = 323
		b = aU
		d = l6
		e = 0
		goto a
	}
	l8 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < l8 {
		goto ba
	}
	l9 = l8 + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = l9
	if l9 != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
ba:
	J = m.Env.PyDict_New(m)
	a = m.M
	if J == 0 {
		i = 1
		j = 335
		goto c
	}
	ma = 0
	ek = 335
	mb = m.G1
	AD = *(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[243])))
	AE = *(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[244])))
	AF = m.Env.PyDict_SetItem(m, J, AD, AE)
	a = m.M
	if !(ma <= AF) {
		c = ek
		b = J
		d = ma
		e = 0
		goto a
	}
	mc = 0
	md = m.G1
	AG = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[245])))
	AH = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[244])))
	AI = m.Env.PyDict_SetItem(m, J, AG, AH)
	a = m.M
	if !(mc <= AI) {
		c = ek
		b = J
		d = mc
		e = 0
		goto a
	}
	me = 0
	mf = m.G1
	AJ = *(*int32)(unsafe.Add(a, uint32(mf)+uint32(_consts[175])))
	AK = *(*int32)(unsafe.Add(a, uint32(mf)+uint32(_consts[246])))
	AL = m.Env.PyDict_SetItem(m, J, AJ, AK)
	a = m.M
	if !(me <= AL) {
		c = ek
		b = J
		d = me
		e = 0
		goto a
	}
	mg = 0
	dB = m.G1
	AM = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[247])))
	AN = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[177])))
	AO = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[119])))
	AP = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[248])))
	aV = Fn4237(m, dB+702304, AM, mg, AN, AO, AP)
	a = m.M
	if aV == 0 {
		c = ek
		b = J
		d = 0
		e = mg
		goto a
	}
	AQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aV)+76)) = J
	dC = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dC {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = dC + 1
	if dC == 1073741823 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = dC
	if dC != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
J:
	mh = 0
	mi = m.G1
	AR = *(*int32)(unsafe.Add(a, uint32(mi)+uint32(_consts[119])))
	AS = *(*int32)(unsafe.Add(a, uint32(mi)+uint32(_consts[247])))
	AT = m.Env.PyDict_SetItem(m, AR, AS, aV)
	a = m.M
	if !(mh <= AT) {
		f = 335
		g = aV
		h = mh
		goto b
	}
	mj = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < mj {
		goto bb
	}
	mk = mj + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = mk
	if mk != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
bb:
	ab = m.Env.PyDict_New(m)
	a = m.M
	if ab == 0 {
		i = 1
		j = 351
		goto c
	}
	ml = 0
	e8 = 351
	mm = m.G1
	AU = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[144])))
	AV = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[143])))
	AW = m.Env.PyDict_SetItem(m, ab, AU, AV)
	a = m.M
	if !(ml <= AW) {
		f = e8
		g = ab
		h = ml
		goto b
	}
	mn = 0
	mo = m.G1
	AX = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[175])))
	AY = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[249])))
	AZ = m.Env.PyDict_SetItem(m, ab, AX, AY)
	a = m.M
	if !(mn <= AZ) {
		f = e8
		g = ab
		h = mn
		goto b
	}
	mp = 0
	dD = m.G1
	A0 = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[250])))
	A1 = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[177])))
	A2 = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[119])))
	A3 = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[251])))
	aW = Fn4237(m, dD+702320, A0, mp, A1, A2, A3)
	a = m.M
	if aW == 0 {
		f = e8
		g = ab
		h = mp
		goto b
	}
	A4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aW)+76)) = ab
	dE = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dE {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = dE + 1
	if dE == 1073741823 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = dE
	if dE != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
K:
	mq = 0
	mr = m.G1
	A5 = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[119])))
	A6 = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[250])))
	A7 = m.Env.PyDict_SetItem(m, A5, A6, aW)
	a = m.M
	if !(mq <= A7) {
		c = 351
		b = aW
		d = mq
		e = 0
		goto a
	}
	ms = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < ms {
		goto bc
	}
	mt = ms + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = mt
	if mt != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
bc:
	K = m.Env.PyDict_New(m)
	a = m.M
	if K == 0 {
		i = 1
		j = 388
		goto c
	}
	mu = 0
	el = 388
	mv = m.G1
	A8 = *(*int32)(unsafe.Add(a, uint32(mv)+uint32(_consts[215])))
	A9 = *(*int32)(unsafe.Add(a, uint32(mv)+uint32(_consts[149])))
	Ba = m.Env.PyDict_SetItem(m, K, A8, A9)
	a = m.M
	if !(mu <= Ba) {
		c = el
		b = K
		d = mu
		e = 0
		goto a
	}
	mw = 0
	mx = m.G1
	Bb = *(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[252])))
	Bc = *(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[149])))
	Bd = m.Env.PyDict_SetItem(m, K, Bb, Bc)
	a = m.M
	if !(mw <= Bd) {
		c = el
		b = K
		d = mw
		e = 0
		goto a
	}
	my = 0
	mz = m.G1
	Be = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[175])))
	Bf = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[149])))
	Bg = m.Env.PyDict_SetItem(m, K, Be, Bf)
	a = m.M
	if !(my <= Bg) {
		c = el
		b = K
		d = my
		e = 0
		goto a
	}
	mA = 0
	dF = m.G1
	Bh = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[253])))
	Bi = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[177])))
	Bj = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[119])))
	Bk = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[254])))
	aX = Fn4237(m, dF+702336, Bh, mA, Bi, Bj, Bk)
	a = m.M
	if aX == 0 {
		c = el
		b = K
		d = 0
		e = mA
		goto a
	}
	Bl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aX)+76)) = K
	dG = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dG {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = dG + 1
	if dG == 1073741823 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = dG
	if dG != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
L:
	mB = 0
	mC = m.G1
	Bm = *(*int32)(unsafe.Add(a, uint32(mC)+uint32(_consts[119])))
	Bn = *(*int32)(unsafe.Add(a, uint32(mC)+uint32(_consts[253])))
	Bo = m.Env.PyDict_SetItem(m, Bm, Bn, aX)
	a = m.M
	if !(mB <= Bo) {
		f = 388
		g = aX
		h = mB
		goto b
	}
	mD = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < mD {
		goto bd
	}
	mE = mD + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = mE
	if mE != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
bd:
	x = m.Env.PyDict_New(m)
	a = m.M
	if x == 0 {
		i = 1
		j = 401
		goto c
	}
	mF = 0
	dH = 401
	mG = m.G1
	Bp = *(*int32)(unsafe.Add(a, uint32(mG)+uint32(_consts[215])))
	Bq = *(*int32)(unsafe.Add(a, uint32(mG)+uint32(_consts[149])))
	Br = m.Env.PyDict_SetItem(m, x, Bp, Bq)
	a = m.M
	if !(mF <= Br) {
		f = dH
		g = x
		h = mF
		goto b
	}
	mH = 0
	mI = m.G1
	Bs = *(*int32)(unsafe.Add(a, uint32(mI)+uint32(_consts[255])))
	Bt = *(*int32)(unsafe.Add(a, uint32(mI)+uint32(_consts[149])))
	Bu = m.Env.PyDict_SetItem(m, x, Bs, Bt)
	a = m.M
	if !(mH <= Bu) {
		f = dH
		g = x
		h = mH
		goto b
	}
	mJ = 0
	mK = m.G1
	Bv = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[252])))
	Bw = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[149])))
	Bx = m.Env.PyDict_SetItem(m, x, Bv, Bw)
	a = m.M
	if !(mJ <= Bx) {
		f = dH
		g = x
		h = mJ
		goto b
	}
	mL = 0
	mM = m.G1
	By = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[175])))
	Bz = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[149])))
	BA = m.Env.PyDict_SetItem(m, x, By, Bz)
	a = m.M
	if !(mL <= BA) {
		f = dH
		g = x
		h = mL
		goto b
	}
	mN = 0
	dI = m.G1
	BB = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[256])))
	BC = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[177])))
	BD = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[119])))
	BE = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[257])))
	ah = Fn4237(m, dI+702352, BB, mN, BC, BD, BE)
	a = m.M
	if ah == 0 {
		f = dH
		g = x
		h = mN
		goto b
	}
	BF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ah)
	a = m.M
	BG = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(BG)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(ah)+64)) = e9
	mO = *(*int32)(unsafe.Add(a, uint32(e9)))
	if 1073741823 < mO {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(e9))) = mO + 1
dh:
	*(*int32)(unsafe.Add(a, uint32(ah)+76)) = x
	dJ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dJ {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = dJ + 1
	if dJ == 1073741823 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = dJ
	if dJ != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
M:
	mP = 0
	mQ = m.G1
	BH = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[119])))
	BI = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[256])))
	BJ = m.Env.PyDict_SetItem(m, BH, BI, ah)
	a = m.M
	if !(mP <= BJ) {
		c = 401
		b = ah
		d = mP
		e = 0
		goto a
	}
	mR = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < mR {
		goto be
	}
	mS = mR + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = mS
	if mS != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
be:
	y = m.Env.PyDict_New(m)
	a = m.M
	if y == 0 {
		i = 1
		j = 425
		goto c
	}
	mT = 0
	dK = 425
	mU = m.G1
	BK = *(*int32)(unsafe.Add(a, uint32(mU)+uint32(_consts[171])))
	BL = *(*int32)(unsafe.Add(a, uint32(mU)+uint32(_consts[149])))
	BM = m.Env.PyDict_SetItem(m, y, BK, BL)
	a = m.M
	if !(mT <= BM) {
		c = dK
		b = y
		d = mT
		e = 0
		goto a
	}
	mV = 0
	mW = m.G1
	BN = *(*int32)(unsafe.Add(a, uint32(mW)+uint32(_consts[259])))
	BO = *(*int32)(unsafe.Add(a, uint32(mW)+uint32(_consts[174])))
	BP = m.Env.PyDict_SetItem(m, y, BN, BO)
	a = m.M
	if !(mV <= BP) {
		c = dK
		b = y
		d = mV
		e = 0
		goto a
	}
	mX = 0
	mY = m.G1
	BQ = *(*int32)(unsafe.Add(a, uint32(mY)+uint32(_consts[260])))
	BR = *(*int32)(unsafe.Add(a, uint32(mY)+uint32(_consts[261])))
	BS = m.Env.PyDict_SetItem(m, y, BQ, BR)
	a = m.M
	if !(mX <= BS) {
		c = dK
		b = y
		d = mX
		e = 0
		goto a
	}
	mZ = 0
	m0 = m.G1
	BT = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[175])))
	BU = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[262])))
	BV = m.Env.PyDict_SetItem(m, y, BT, BU)
	a = m.M
	if !(mZ <= BV) {
		c = dK
		b = y
		d = mZ
		e = 0
		goto a
	}
	m1 = 0
	dL = m.G1
	BW = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[263])))
	BX = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[177])))
	BY = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[119])))
	BZ = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[264])))
	aY = Fn4237(m, dL+702368, BW, m1, BX, BY, BZ)
	a = m.M
	if aY == 0 {
		c = dK
		b = y
		d = 0
		e = m1
		goto a
	}
	B0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aY)+76)) = y
	dM = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dM {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = dM + 1
	if dM == 1073741823 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = dM
	if dM != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
N:
	m2 = 0
	m3 = m.G1
	B1 = *(*int32)(unsafe.Add(a, uint32(m3)+uint32(_consts[119])))
	B2 = *(*int32)(unsafe.Add(a, uint32(m3)+uint32(_consts[263])))
	B3 = m.Env.PyDict_SetItem(m, B1, B2, aY)
	a = m.M
	if !(m2 <= B3) {
		f = 425
		g = aY
		h = m2
		goto b
	}
	m4 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < m4 {
		goto bf
	}
	m5 = m4 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = m5
	if m5 != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
bf:
	k = m.Env.X_PyDict_NewPresized(m, int32(17))
	a = m.M
	if k == 0 {
		i = 1
		j = 436
		goto c
	}
	m6 = 0
	dN = 436
	m7 = m.G23
	B4 = m.Env.PyDict_SetItem(m, k, m7, m7)
	a = m.M
	if B4 < m6 {
		f = dN
		g = k
		h = m6
		goto b
	}
	m8 = 0
	m9 = m.G24
	B5 = m.Env.PyDict_SetItem(m, k, m9, m9)
	a = m.M
	if B5 < m8 {
		f = dN
		g = k
		h = m8
		goto b
	}
	na = 0
	nb = m.G25
	B6 = m.Env.PyDict_SetItem(m, k, nb, nb)
	a = m.M
	if B6 < na {
		f = dN
		g = k
		h = na
		goto b
	}
	nc = 0
	nd = m.G46
	B7 = m.Env.PyDict_SetItem(m, k, nd, nd)
	a = m.M
	if B7 < nc {
		f = dN
		g = k
		h = nc
		goto b
	}
	fa = 0
	ne = m.G32
	B8 = m.Env.PyDict_SetItem(m, k, ne, ne)
	a = m.M
	if B8 < fa {
		f = dN
		g = k
		h = fa
		goto b
	}
	B9 = m.G1
	Ca = *(*int32)(unsafe.Add(a, uint32(B9)+uint32(_consts[136])))
	aZ = Fn4238(m, Ca)
	a = m.M
	if aZ == 0 {
		f = 441
		g = k
		h = fa
		goto b
	}
	Cb = m.G1
	nf = *(*int32)(unsafe.Add(a, uint32(Cb)+uint32(_consts[265])))
	Cc = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	ng = *(*int32)(unsafe.Add(a, uint32(Cc)+72))
	if ng == 0 {
		goto di
	}
	Cd = m.T0[ng].(func(*base.Module, int32, int32) int32)(m, aZ, nf)
	a = m.M
	ai = Cd
dj:
	if ai != 0 {
		goto dk
	}
	c = 441
	b = aZ
	d = k
	e = 0
	goto a
di:
	Ce = m.Env.PyObject_GetAttr(m, aZ, nf)
	a = m.M
	ai = Ce
	goto dj
dk:
	nh = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < nh {
		goto bg
	}
	ni = nh + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ni
	if ni != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
bg:
	Cf = m.G1
	nj = *(*int32)(unsafe.Add(a, uint32(Cf)+uint32(_consts[142])))
	Cg = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	nk = *(*int32)(unsafe.Add(a, uint32(Cg)+72))
	if nk == 0 {
		goto dl
	}
	Ch = m.T0[nk].(func(*base.Module, int32, int32) int32)(m, ai, nj)
	a = m.M
	br = Ch
dm:
	if br != 0 {
		goto dn
	}
	n = 441
	o = k
	p = ai
	q = 0
	goto d
dl:
	Ci = m.Env.PyObject_GetAttr(m, ai, nj)
	a = m.M
	br = Ci
	goto dm
dn:
	nl = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < nl {
		goto bh
	}
	nm = nl + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = nm
	if nm != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
bh:
	nn = 0
	no = 436
	Cj = m.G32
	Ck = m.Env.PyDict_SetItem(m, k, br, Cj)
	a = m.M
	if Ck < nn {
		c = no
		b = br
		d = k
		e = nn
		goto a
	}
	np = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < np {
		goto bi
	}
	nq = np + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = nq
	if nq != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
bi:
	Cl = m.G1
	Cm = *(*int32)(unsafe.Add(a, uint32(Cl)+uint32(_consts[136])))
	a0 = Fn4238(m, Cm)
	a = m.M
	if a0 == 0 {
		f = 442
		g = k
		h = 0
		goto b
	}
	Cn = m.G1
	nr = *(*int32)(unsafe.Add(a, uint32(Cn)+uint32(_consts[265])))
	Co = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	ns = *(*int32)(unsafe.Add(a, uint32(Co)+72))
	if ns == 0 {
		goto do
	}
	Cp = m.T0[ns].(func(*base.Module, int32, int32) int32)(m, a0, nr)
	a = m.M
	aj = Cp
dp:
	if aj != 0 {
		goto dq
	}
	c = 442
	b = a0
	d = k
	e = 0
	goto a
do:
	Cq = m.Env.PyObject_GetAttr(m, a0, nr)
	a = m.M
	aj = Cq
	goto dp
dq:
	nt = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < nt {
		goto bj
	}
	nu = nt + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = nu
	if nu != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
bj:
	Cr = m.G1
	nv = *(*int32)(unsafe.Add(a, uint32(Cr)+uint32(_consts[266])))
	Cs = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	nw = *(*int32)(unsafe.Add(a, uint32(Cs)+72))
	if nw == 0 {
		goto dr
	}
	Ct = m.T0[nw].(func(*base.Module, int32, int32) int32)(m, aj, nv)
	a = m.M
	bs = Ct
ds:
	if bs != 0 {
		goto dt
	}
	n = 442
	o = k
	p = aj
	q = 0
	goto d
dr:
	Cu = m.Env.PyObject_GetAttr(m, aj, nv)
	a = m.M
	bs = Cu
	goto ds
dt:
	nx = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < nx {
		goto bk
	}
	ny = nx + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ny
	if ny != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
bk:
	nz = 0
	Cv = m.G37
	Cw = m.Env.PyDict_SetItem(m, k, bs, Cv)
	a = m.M
	if Cw < nz {
		c = no
		b = bs
		d = k
		e = nz
		goto a
	}
	nA = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < nA {
		goto bl
	}
	nB = nA + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = nB
	if nB != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
bl:
	nC = 0
	nD = 436
	nE = m.G37
	Cx = m.Env.PyDict_SetItem(m, k, nE, nE)
	a = m.M
	if Cx < nC {
		f = nD
		g = k
		h = nC
		goto b
	}
	fb = 0
	nF = m.G47
	Cy = m.Env.PyDict_SetItem(m, k, nF, nF)
	a = m.M
	if Cy < fb {
		f = nD
		g = k
		h = fb
		goto b
	}
	Cz = m.G1
	CA = *(*int32)(unsafe.Add(a, uint32(Cz)+uint32(_consts[136])))
	a1 = Fn4238(m, CA)
	a = m.M
	if a1 == 0 {
		f = 445
		g = k
		h = fb
		goto b
	}
	CB = m.G1
	nG = *(*int32)(unsafe.Add(a, uint32(CB)+uint32(_consts[265])))
	CC = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	nH = *(*int32)(unsafe.Add(a, uint32(CC)+72))
	if nH == 0 {
		goto du
	}
	CD = m.T0[nH].(func(*base.Module, int32, int32) int32)(m, a1, nG)
	a = m.M
	ak = CD
dv:
	if ak != 0 {
		goto dw
	}
	c = 445
	b = a1
	d = k
	e = 0
	goto a
du:
	CE = m.Env.PyObject_GetAttr(m, a1, nG)
	a = m.M
	ak = CE
	goto dv
dw:
	nI = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < nI {
		goto bm
	}
	nJ = nI + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = nJ
	if nJ != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
bm:
	CF = m.G1
	nK = *(*int32)(unsafe.Add(a, uint32(CF)+uint32(_consts[267])))
	CG = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	nL = *(*int32)(unsafe.Add(a, uint32(CG)+72))
	if nL == 0 {
		goto dx
	}
	CH = m.T0[nL].(func(*base.Module, int32, int32) int32)(m, ak, nK)
	a = m.M
	bt = CH
dy:
	if bt != 0 {
		goto dz
	}
	n = 445
	o = k
	p = ak
	q = 0
	goto d
dx:
	CI = m.Env.PyObject_GetAttr(m, ak, nK)
	a = m.M
	bt = CI
	goto dy
dz:
	nM = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < nM {
		goto bn
	}
	nN = nM + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = nN
	if nN != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
bn:
	nO = 0
	CJ = m.G47
	CK = m.Env.PyDict_SetItem(m, k, bt, CJ)
	a = m.M
	if !(nO <= CK) {
		c = 436
		b = bt
		d = k
		e = nO
		goto a
	}
	nP = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < nP {
		goto bo
	}
	nQ = nP + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = nQ
	if nQ != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
bo:
	fc = 0
	nR = m.G48
	CL = m.Env.PyDict_SetItem(m, k, nR, nR)
	a = m.M
	if !(fc <= CL) {
		f = 436
		g = k
		h = fc
		goto b
	}
	CM = m.G1
	CN = *(*int32)(unsafe.Add(a, uint32(CM)+uint32(_consts[136])))
	a2 = Fn4238(m, CN)
	a = m.M
	if a2 == 0 {
		f = 447
		g = k
		h = fc
		goto b
	}
	CO = m.G1
	nS = *(*int32)(unsafe.Add(a, uint32(CO)+uint32(_consts[265])))
	CP = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	nT = *(*int32)(unsafe.Add(a, uint32(CP)+72))
	if nT == 0 {
		goto dA
	}
	CQ = m.T0[nT].(func(*base.Module, int32, int32) int32)(m, a2, nS)
	a = m.M
	al = CQ
dB:
	if al != 0 {
		goto dC
	}
	c = 447
	b = a2
	d = k
	e = 0
	goto a
dA:
	CR = m.Env.PyObject_GetAttr(m, a2, nS)
	a = m.M
	al = CR
	goto dB
dC:
	nU = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < nU {
		goto bp
	}
	nV = nU + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = nV
	if nV != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
bp:
	CS = m.G1
	nW = *(*int32)(unsafe.Add(a, uint32(CS)+uint32(_consts[268])))
	CT = *(*int32)(unsafe.Add(a, uint32(al)+4))
	nX = *(*int32)(unsafe.Add(a, uint32(CT)+72))
	if nX == 0 {
		goto dD
	}
	CU = m.T0[nX].(func(*base.Module, int32, int32) int32)(m, al, nW)
	a = m.M
	bu = CU
dE:
	if bu != 0 {
		goto dF
	}
	n = 447
	o = k
	p = al
	q = 0
	goto d
dD:
	CV = m.Env.PyObject_GetAttr(m, al, nW)
	a = m.M
	bu = CV
	goto dE
dF:
	nY = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < nY {
		goto bq
	}
	nZ = nY + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = nZ
	if nZ != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
bq:
	n0 = 0
	CW = m.G48
	CX = m.Env.PyDict_SetItem(m, k, bu, CW)
	a = m.M
	if !(n0 <= CX) {
		c = 436
		b = bu
		d = k
		e = n0
		goto a
	}
	n1 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < n1 {
		goto br
	}
	n2 = n1 + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = n2
	if n2 != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
br:
	fd = 0
	n3 = m.G10
	CY = m.Env.PyDict_SetItem(m, k, n3, n3)
	a = m.M
	if !(fd <= CY) {
		f = 436
		g = k
		h = fd
		goto b
	}
	CZ = m.G1
	C0 = *(*int32)(unsafe.Add(a, uint32(CZ)+uint32(_consts[136])))
	a3 = Fn4238(m, C0)
	a = m.M
	if a3 == 0 {
		f = 449
		g = k
		h = fd
		goto b
	}
	C1 = m.G1
	n4 = *(*int32)(unsafe.Add(a, uint32(C1)+uint32(_consts[265])))
	C2 = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	n5 = *(*int32)(unsafe.Add(a, uint32(C2)+72))
	if n5 == 0 {
		goto dG
	}
	C3 = m.T0[n5].(func(*base.Module, int32, int32) int32)(m, a3, n4)
	a = m.M
	am = C3
dH:
	if am != 0 {
		goto dI
	}
	c = 449
	b = a3
	d = k
	e = 0
	goto a
dG:
	C4 = m.Env.PyObject_GetAttr(m, a3, n4)
	a = m.M
	am = C4
	goto dH
dI:
	n6 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < n6 {
		goto bs
	}
	n7 = n6 + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = n7
	if n7 != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
bs:
	C5 = m.G1
	n8 = *(*int32)(unsafe.Add(a, uint32(C5)+uint32(_consts[269])))
	C6 = *(*int32)(unsafe.Add(a, uint32(am)+4))
	n9 = *(*int32)(unsafe.Add(a, uint32(C6)+72))
	if n9 == 0 {
		goto dJ
	}
	C7 = m.T0[n9].(func(*base.Module, int32, int32) int32)(m, am, n8)
	a = m.M
	bv = C7
dK:
	if bv != 0 {
		goto dL
	}
	n = 449
	o = k
	p = am
	q = 0
	goto d
dJ:
	C8 = m.Env.PyObject_GetAttr(m, am, n8)
	a = m.M
	bv = C8
	goto dK
dL:
	oa = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < oa {
		goto bt
	}
	ob = oa + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = ob
	if ob != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
bt:
	oc = 0
	od = 436
	C9 = m.G10
	Da = m.Env.PyDict_SetItem(m, k, bv, C9)
	a = m.M
	if Da < oc {
		c = od
		b = bv
		d = k
		e = oc
		goto a
	}
	oe = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < oe {
		goto bu
	}
	of = oe + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = of
	if of != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
bu:
	Db = m.G1
	Dc = *(*int32)(unsafe.Add(a, uint32(Db)+uint32(_consts[136])))
	a4 = Fn4238(m, Dc)
	a = m.M
	if a4 == 0 {
		f = 450
		g = k
		h = 0
		goto b
	}
	Dd = m.G1
	og = *(*int32)(unsafe.Add(a, uint32(Dd)+uint32(_consts[265])))
	De = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	oh = *(*int32)(unsafe.Add(a, uint32(De)+72))
	if oh == 0 {
		goto dM
	}
	Df = m.T0[oh].(func(*base.Module, int32, int32) int32)(m, a4, og)
	a = m.M
	an = Df
dN:
	if an != 0 {
		goto dO
	}
	c = 450
	b = a4
	d = k
	e = 0
	goto a
dM:
	Dg = m.Env.PyObject_GetAttr(m, a4, og)
	a = m.M
	an = Dg
	goto dN
dO:
	oi = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < oi {
		goto bv
	}
	oj = oi + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = oj
	if oj != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
bv:
	Dh = m.G1
	ok = *(*int32)(unsafe.Add(a, uint32(Dh)+uint32(_consts[270])))
	Di = *(*int32)(unsafe.Add(a, uint32(an)+4))
	ol = *(*int32)(unsafe.Add(a, uint32(Di)+72))
	if ol == 0 {
		goto dP
	}
	Dj = m.T0[ol].(func(*base.Module, int32, int32) int32)(m, an, ok)
	a = m.M
	bw = Dj
dQ:
	if bw != 0 {
		goto dR
	}
	n = 450
	o = k
	p = an
	q = 0
	goto d
dP:
	Dk = m.Env.PyObject_GetAttr(m, an, ok)
	a = m.M
	bw = Dk
	goto dQ
dR:
	om = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < om {
		goto bw
	}
	on = om + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = on
	if on != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
bw:
	oo = 0
	Dl = m.G10
	Dm = m.Env.PyDict_SetItem(m, k, bw, Dl)
	a = m.M
	if Dm < oo {
		c = od
		b = bw
		d = k
		e = oo
		goto a
	}
	op = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < op {
		goto bx
	}
	oq = op + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = oq
	if oq != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
bx:
	Dn = m.G1
	Do = *(*int32)(unsafe.Add(a, uint32(Dn)+uint32(_consts[136])))
	a5 = Fn4238(m, Do)
	a = m.M
	if a5 == 0 {
		f = 451
		g = k
		h = 0
		goto b
	}
	Dp = m.G1
	or = *(*int32)(unsafe.Add(a, uint32(Dp)+uint32(_consts[271])))
	Dq = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	os = *(*int32)(unsafe.Add(a, uint32(Dq)+72))
	if os == 0 {
		goto dS
	}
	Dr = m.T0[os].(func(*base.Module, int32, int32) int32)(m, a5, or)
	a = m.M
	ao = Dr
dT:
	if ao != 0 {
		goto dU
	}
	c = 451
	b = a5
	d = k
	e = 0
	goto a
dS:
	Ds = m.Env.PyObject_GetAttr(m, a5, or)
	a = m.M
	ao = Ds
	goto dT
dU:
	ot = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < ot {
		goto by
	}
	ou = ot + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = ou
	if ou != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
by:
	Dt = m.G1
	Du = *(*int32)(unsafe.Add(a, uint32(Dt)+uint32(_consts[136])))
	a6 = Fn4238(m, Du)
	a = m.M
	if a6 == 0 {
		n = 451
		o = k
		p = ao
		q = 0
		goto d
	}
	Dv = m.G1
	ov = *(*int32)(unsafe.Add(a, uint32(Dv)+uint32(_consts[271])))
	Dw = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	ow = *(*int32)(unsafe.Add(a, uint32(Dw)+72))
	if ow == 0 {
		goto dV
	}
	Dx = m.T0[ow].(func(*base.Module, int32, int32) int32)(m, a6, ov)
	a = m.M
	bx = Dx
dW:
	if bx != 0 {
		goto dX
	}
	c = 451
	b = a6
	d = k
	e = ao
	goto a
dV:
	Dy = m.Env.PyObject_GetAttr(m, a6, ov)
	a = m.M
	bx = Dy
	goto dW
dX:
	ox = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < ox {
		goto bz
	}
	oy = ox + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = oy
	if oy != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
bz:
	Dz = m.Env.PyDict_SetItem(m, k, ao, bx)
	a = m.M
	if !(0 <= Dz) {
		n = 436
		o = k
		p = ao
		q = bx
		goto d
	}
	oz = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < oz {
		goto bA
	}
	oA = oz + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = oA
	if oA != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
bA:
	oB = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < oB {
		goto bB
	}
	oC = oB + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = oC
	if oC != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
bB:
	oD = 452
	DA = m.G1
	DB = *(*int32)(unsafe.Add(a, uint32(DA)+uint32(_consts[136])))
	a7 = Fn4238(m, DB)
	a = m.M
	if a7 == 0 {
		f = oD
		g = k
		h = 0
		goto b
	}
	DC = m.G1
	oE = *(*int32)(unsafe.Add(a, uint32(DC)+uint32(_consts[272])))
	DD = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	oF = *(*int32)(unsafe.Add(a, uint32(DD)+72))
	if oF == 0 {
		goto dY
	}
	DE = m.T0[oF].(func(*base.Module, int32, int32) int32)(m, a7, oE)
	a = m.M
	ap = DE
dZ:
	if ap == 0 {
		f = oD
		g = k
		h = a7
		goto b
	}
	oG = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < oG {
		goto bC
	}
	oH = oG + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = oH
	if oH != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
bC:
	oI = 452
	DG = m.G1
	DH = *(*int32)(unsafe.Add(a, uint32(DG)+uint32(_consts[136])))
	a8 = Fn4238(m, DH)
	a = m.M
	if a8 != 0 {
		goto d0
	}
	n = oI
	o = k
	p = ap
	q = 0
	goto d
dY:
	DF = m.Env.PyObject_GetAttr(m, a7, oE)
	a = m.M
	ap = DF
	goto dZ
d0:
	DI = m.G1
	oJ = *(*int32)(unsafe.Add(a, uint32(DI)+uint32(_consts[272])))
	DJ = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	oK = *(*int32)(unsafe.Add(a, uint32(DJ)+72))
	if oK == 0 {
		goto d1
	}
	DK = m.T0[oK].(func(*base.Module, int32, int32) int32)(m, a8, oJ)
	a = m.M
	by = DK
d2:
	if by == 0 {
		n = oI
		o = k
		p = ap
		q = a8
		goto d
	}
	oL = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < oL {
		goto bD
	}
	oM = oL + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = oM
	if oM != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
bD:
	DM = m.Env.PyDict_SetItem(m, k, ap, by)
	a = m.M
	if 0 <= DM {
		goto d3
	}
	c = 436
	b = by
	d = k
	e = ap
	goto a
d1:
	DL = m.Env.PyObject_GetAttr(m, a8, oJ)
	a = m.M
	by = DL
	goto d2
d3:
	oN = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < oN {
		goto bE
	}
	oO = oN + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = oO
	if oO != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
bE:
	oP = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < oP {
		goto bF
	}
	oQ = oP + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = oQ
	if oQ != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
bF:
	fe = 0
	oR = m.G1
	DN = *(*int32)(unsafe.Add(a, uint32(oR)+uint32(_consts[119])))
	DO = *(*int32)(unsafe.Add(a, uint32(oR)+uint32(_consts[273])))
	DP = m.Env.PyDict_SetItem(m, DN, DO, k)
	a = m.M
	if !(fe <= DP) {
		f = 435
		g = k
		h = fe
		goto b
	}
	oS = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < oS {
		goto bG
	}
	oT = oS + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = oT
	if oT != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
bG:
	DQ = m.G1
	DR = *(*int32)(unsafe.Add(a, uint32(DQ)+uint32(_consts[139])))
	a9 = Fn4238(m, DR)
	a = m.M
	if a9 == 0 {
		i = 1
		j = 455
		goto c
	}
	DS = m.G1
	oU = *(*int32)(unsafe.Add(a, uint32(DS)+uint32(_consts[274])))
	DT = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	oV = *(*int32)(unsafe.Add(a, uint32(DT)+72))
	if oV == 0 {
		goto d4
	}
	DU = m.T0[oV].(func(*base.Module, int32, int32) int32)(m, a9, oU)
	a = m.M
	bz = DU
d5:
	if bz != 0 {
		goto d6
	}
	f = 455
	g = a9
	h = fe
	goto b
d4:
	DV = m.Env.PyObject_GetAttr(m, a9, oU)
	a = m.M
	bz = DV
	goto d5
d6:
	oW = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < oW {
		goto bH
	}
	oX = oW + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = oX
	if oX != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
bH:
	em = 0
	DW = m.G1
	DX = *(*int32)(unsafe.Add(a, uint32(DW)+uint32(_consts[275])))
	DY = m.Env.PyObject_RichCompare(m, bz, DX, int32(5))
	a = m.M
	oY = Fn4240(m, DY)
	a = m.M
	if !(em <= oY) {
		c = 455
		b = bz
		d = 0
		e = em
		goto a
	}
	oZ = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < oZ {
		goto bI
	}
	o0 = oZ + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = o0
	if o0 != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
bI:
	if oY == 0 {
		goto j
	}
	DZ = m.G1
	D0 = *(*int32)(unsafe.Add(a, uint32(DZ)+uint32(_consts[273])))
	aq = Fn4238(m, D0)
	a = m.M
	if aq != 0 {
		goto d7
	}
	i = 1
	j = 456
	goto c
j:
	ac = m.Env.PyDict_New(m)
	a = m.M
	if ac != 0 {
		goto d8
	}
	i = 1
	j = 460
	goto c
d7:
	en = 456
	D1 = m.G1
	D2 = *(*int32)(unsafe.Add(a, uint32(D1)+uint32(_consts[136])))
	ba = Fn4238(m, D2)
	a = m.M
	if ba == 0 {
		c = en
		b = aq
		d = 0
		e = em
		goto a
	}
	D3 = m.G1
	o1 = *(*int32)(unsafe.Add(a, uint32(D3)+uint32(_consts[265])))
	D4 = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	o2 = *(*int32)(unsafe.Add(a, uint32(D4)+72))
	if o2 == 0 {
		goto d9
	}
	D5 = m.T0[o2].(func(*base.Module, int32, int32) int32)(m, ba, o1)
	a = m.M
	ar = D5
ea:
	if ar == 0 {
		c = en
		b = aq
		d = ba
		e = em
		goto a
	}
	o3 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < o3 {
		goto bJ
	}
	o4 = o3 + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = o4
	if o4 != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
bJ:
	D7 = m.G1
	o5 = *(*int32)(unsafe.Add(a, uint32(D7)+uint32(_consts[269])))
	D8 = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	o6 = *(*int32)(unsafe.Add(a, uint32(D8)+72))
	if o6 == 0 {
		goto eb
	}
	D9 = m.T0[o6].(func(*base.Module, int32, int32) int32)(m, ar, o5)
	a = m.M
	bA = D9
ec:
	if bA != 0 {
		goto ed
	}
	c = en
	b = aq
	d = 0
	e = ar
	goto a
d9:
	D6 = m.Env.PyObject_GetAttr(m, ba, o1)
	a = m.M
	ar = D6
	goto ea
eb:
	Ea = m.Env.PyObject_GetAttr(m, ar, o5)
	a = m.M
	bA = Ea
	goto ec
ed:
	o7 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < o7 {
		goto bK
	}
	o8 = o7 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = o8
	if o8 != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
bK:
	o9 = 0
	Eb = m.G38
	Ec = m.Env.PyObject_SetItem(m, aq, bA, Eb)
	a = m.M
	if !(o9 <= Ec) {
		c = en
		b = aq
		d = bA
		e = o9
		goto a
	}
	pa = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < pa {
		goto bL
	}
	pb = pa + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = pb
	if pb != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
bL:
	pc = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < pc {
		goto bM
	}
	pd = pc + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = pd
	if pd != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
bM:
	Ed = m.G1
	Ee = *(*int32)(unsafe.Add(a, uint32(Ed)+uint32(_consts[273])))
	co = Fn4238(m, Ee)
	a = m.M
	if co == 0 {
		i = 1
		j = 457
		goto c
	}
	pe = 0
	pf = m.G38
	Ef = m.Env.PyObject_SetItem(m, co, pf, pf)
	a = m.M
	if !(pe <= Ef) {
		f = 457
		g = co
		h = pe
		goto b
	}
	pg = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < pg {
		goto j
	}
	ph = pg + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = ph
	if ph != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
	goto j
d8:
	pi = 0
	ff = 460
	pj = m.G1
	Eg = *(*int32)(unsafe.Add(a, uint32(pj)+uint32(_consts[276])))
	Eh = *(*int32)(unsafe.Add(a, uint32(pj)+uint32(_consts[149])))
	Ei = m.Env.PyDict_SetItem(m, ac, Eg, Eh)
	a = m.M
	if !(pi <= Ei) {
		f = ff
		g = ac
		h = pi
		goto b
	}
	pk = 0
	pl = m.G1
	Ej = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[175])))
	Ek = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[261])))
	El = m.Env.PyDict_SetItem(m, ac, Ej, Ek)
	a = m.M
	if !(pk <= El) {
		f = ff
		g = ac
		h = pk
		goto b
	}
	pm = 0
	dO = m.G1
	Em = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[277])))
	En = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[177])))
	Eo = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[119])))
	Ep = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[278])))
	bb = Fn4237(m, dO+702384, Em, pm, En, Eo, Ep)
	a = m.M
	if bb == 0 {
		f = ff
		g = ac
		h = pm
		goto b
	}
	Eq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bb)+76)) = ac
	dP = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dP {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = dP + 1
	if dP == 1073741823 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = dP
	if dP != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
O:
	pn = 0
	po = m.G1
	Er = *(*int32)(unsafe.Add(a, uint32(po)+uint32(_consts[119])))
	Es = *(*int32)(unsafe.Add(a, uint32(po)+uint32(_consts[277])))
	Et = m.Env.PyDict_SetItem(m, Er, Es, bb)
	a = m.M
	if !(pn <= Et) {
		c = 460
		b = bb
		d = pn
		e = 0
		goto a
	}
	pp = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < pp {
		goto bN
	}
	pq = pp + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = pq
	if pq != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
bN:
	ad = m.Env.PyDict_New(m)
	a = m.M
	if ad == 0 {
		i = 1
		j = 500
		goto c
	}
	pr = 0
	fg = 500
	ps = m.G1
	Eu = *(*int32)(unsafe.Add(a, uint32(ps)+uint32(_consts[179])))
	Ev = *(*int32)(unsafe.Add(a, uint32(ps)+uint32(_consts[149])))
	Ew = m.Env.PyDict_SetItem(m, ad, Eu, Ev)
	a = m.M
	if !(pr <= Ew) {
		c = fg
		b = ad
		d = pr
		e = 0
		goto a
	}
	pt = 0
	pu = m.G1
	Ex = *(*int32)(unsafe.Add(a, uint32(pu)+uint32(_consts[175])))
	Ey = *(*int32)(unsafe.Add(a, uint32(pu)+uint32(_consts[153])))
	Ez = m.Env.PyDict_SetItem(m, ad, Ex, Ey)
	a = m.M
	if !(pt <= Ez) {
		c = fg
		b = ad
		d = pt
		e = 0
		goto a
	}
	pv = 0
	dQ = m.G1
	EA = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[279])))
	EB = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[177])))
	EC = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[119])))
	ED = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[280])))
	bc = Fn4237(m, dQ+702400, EA, pv, EB, EC, ED)
	a = m.M
	if bc == 0 {
		c = fg
		b = ad
		d = 0
		e = pv
		goto a
	}
	EE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bc)+76)) = ad
	dR = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dR {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = dR + 1
	if dR == 1073741823 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = dR
	if dR != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
P:
	fh = 0
	pw = m.G1
	EF = *(*int32)(unsafe.Add(a, uint32(pw)+uint32(_consts[119])))
	EG = *(*int32)(unsafe.Add(a, uint32(pw)+uint32(_consts[279])))
	EH = m.Env.PyDict_SetItem(m, EF, EG, bc)
	a = m.M
	if !(fh <= EH) {
		f = 500
		g = bc
		h = fh
		goto b
	}
	px = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < px {
		goto bO
	}
	py = px + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = py
	if py != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
bO:
	s = m.Env.X_PyDict_NewPresized(m, int32(9))
	a = m.M
	if s == 0 {
		i = 1
		j = 510
		goto c
	}
	EI = m.G1
	EJ = *(*int32)(unsafe.Add(a, uint32(EI)+uint32(_consts[223])))
	cp = Fn4238(m, EJ)
	a = m.M
	if cp == 0 {
		f = 510
		g = s
		h = fh
		goto b
	}
	pz = 0
	as = 510
	EK = m.G1
	EL = *(*int32)(unsafe.Add(a, uint32(EK)+uint32(_consts[222])))
	EM = m.Env.PyDict_SetItem(m, s, EL, cp)
	a = m.M
	if EM < pz {
		c = as
		b = cp
		d = s
		e = pz
		goto a
	}
	pA = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < pA {
		goto bP
	}
	pB = pA + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = pB
	if pB != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
bP:
	EN = m.G1
	EO = *(*int32)(unsafe.Add(a, uint32(EN)+uint32(_consts[226])))
	cq = Fn4238(m, EO)
	a = m.M
	if cq == 0 {
		f = 511
		g = s
		h = 0
		goto b
	}
	pC = 0
	EP = m.G1
	EQ = *(*int32)(unsafe.Add(a, uint32(EP)+uint32(_consts[225])))
	ER = m.Env.PyDict_SetItem(m, s, EQ, cq)
	a = m.M
	if ER < pC {
		c = as
		b = cq
		d = s
		e = pC
		goto a
	}
	pD = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < pD {
		goto bQ
	}
	pE = pD + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = pE
	if pE != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
bQ:
	ES = m.G1
	ET = *(*int32)(unsafe.Add(a, uint32(ES)+uint32(_consts[229])))
	cr = Fn4238(m, ET)
	a = m.M
	if cr == 0 {
		f = 512
		g = s
		h = 0
		goto b
	}
	pF = 0
	EU = m.G1
	EV = *(*int32)(unsafe.Add(a, uint32(EU)+uint32(_consts[228])))
	EW = m.Env.PyDict_SetItem(m, s, EV, cr)
	a = m.M
	if EW < pF {
		c = as
		b = cr
		d = s
		e = pF
		goto a
	}
	pG = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < pG {
		goto bR
	}
	pH = pG + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = pH
	if pH != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
bR:
	EX = m.G1
	EY = *(*int32)(unsafe.Add(a, uint32(EX)+uint32(_consts[232])))
	cs = Fn4238(m, EY)
	a = m.M
	if cs == 0 {
		f = 513
		g = s
		h = 0
		goto b
	}
	pI = 0
	EZ = m.G1
	E0 = *(*int32)(unsafe.Add(a, uint32(EZ)+uint32(_consts[231])))
	E1 = m.Env.PyDict_SetItem(m, s, E0, cs)
	a = m.M
	if E1 < pI {
		c = as
		b = cs
		d = s
		e = pI
		goto a
	}
	pJ = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < pJ {
		goto bS
	}
	pK = pJ + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = pK
	if pK != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
bS:
	E2 = m.G1
	E3 = *(*int32)(unsafe.Add(a, uint32(E2)+uint32(_consts[235])))
	ct = Fn4238(m, E3)
	a = m.M
	if ct == 0 {
		f = 514
		g = s
		h = 0
		goto b
	}
	pL = 0
	E4 = m.G1
	E5 = *(*int32)(unsafe.Add(a, uint32(E4)+uint32(_consts[234])))
	E6 = m.Env.PyDict_SetItem(m, s, E5, ct)
	a = m.M
	if E6 < pL {
		c = as
		b = ct
		d = s
		e = pL
		goto a
	}
	pM = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < pM {
		goto bT
	}
	pN = pM + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = pN
	if pN != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
bT:
	E7 = m.G1
	E8 = *(*int32)(unsafe.Add(a, uint32(E7)+uint32(_consts[238])))
	cu = Fn4238(m, E8)
	a = m.M
	if cu == 0 {
		f = 515
		g = s
		h = 0
		goto b
	}
	pO = 0
	E9 = m.G1
	Fa = *(*int32)(unsafe.Add(a, uint32(E9)+uint32(_consts[237])))
	Fb = m.Env.PyDict_SetItem(m, s, Fa, cu)
	a = m.M
	if Fb < pO {
		c = as
		b = cu
		d = s
		e = pO
		goto a
	}
	pP = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < pP {
		goto bU
	}
	pQ = pP + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = pQ
	if pQ != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
bU:
	Fc = m.G1
	Fd = *(*int32)(unsafe.Add(a, uint32(Fc)+uint32(_consts[241])))
	cv = Fn4238(m, Fd)
	a = m.M
	if cv == 0 {
		f = 516
		g = s
		h = 0
		goto b
	}
	pR = 0
	Fe = m.G1
	Ff = *(*int32)(unsafe.Add(a, uint32(Fe)+uint32(_consts[240])))
	Fg = m.Env.PyDict_SetItem(m, s, Ff, cv)
	a = m.M
	if Fg < pR {
		c = as
		b = cv
		d = s
		e = pR
		goto a
	}
	pS = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < pS {
		goto bV
	}
	pT = pS + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = pT
	if pT != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
bV:
	Fh = m.G1
	Fi = *(*int32)(unsafe.Add(a, uint32(Fh)+uint32(_consts[253])))
	cw = Fn4238(m, Fi)
	a = m.M
	if cw == 0 {
		f = 517
		g = s
		h = 0
		goto b
	}
	pU = 0
	Fj = m.G1
	Fk = *(*int32)(unsafe.Add(a, uint32(Fj)+uint32(_consts[252])))
	Fl = m.Env.PyDict_SetItem(m, s, Fk, cw)
	a = m.M
	if Fl < pU {
		c = as
		b = cw
		d = s
		e = pU
		goto a
	}
	pV = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < pV {
		goto bW
	}
	pW = pV + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = pW
	if pW != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
bW:
	Fm = m.G1
	Fn = *(*int32)(unsafe.Add(a, uint32(Fm)+uint32(_consts[256])))
	cx = Fn4238(m, Fn)
	a = m.M
	if cx == 0 {
		f = 518
		g = s
		h = 0
		goto b
	}
	pX = 0
	Fo = m.G1
	Fp = *(*int32)(unsafe.Add(a, uint32(Fo)+uint32(_consts[255])))
	Fq = m.Env.PyDict_SetItem(m, s, Fp, cx)
	a = m.M
	if Fq < pX {
		c = as
		b = cx
		d = s
		e = pX
		goto a
	}
	pY = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < pY {
		goto bX
	}
	pZ = pY + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = pZ
	if pZ != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
bX:
	fi = 0
	p0 = m.G1
	Fr = *(*int32)(unsafe.Add(a, uint32(p0)+uint32(_consts[119])))
	Fs = *(*int32)(unsafe.Add(a, uint32(p0)+uint32(_consts[281])))
	Ft = m.Env.PyDict_SetItem(m, Fr, Fs, s)
	a = m.M
	if !(fi <= Ft) {
		f = 509
		g = s
		h = fi
		goto b
	}
	p1 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < p1 {
		goto bY
	}
	p2 = p1 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = p2
	if p2 != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
bY:
	Fu = m.G1
	Fv = *(*int32)(unsafe.Add(a, uint32(Fu)+uint32(_consts[145])))
	bB = Fn4238(m, Fv)
	a = m.M
	if bB == 0 {
		i = 1
		j = 521
		goto c
	}
	Fw = m.G1
	Fx = *(*int32)(unsafe.Add(a, uint32(Fw)+uint32(_consts[202])))
	cy = Fn4238(m, Fx)
	a = m.M
	if cy == 0 {
		f = 521
		g = bB
		h = fi
		goto b
	}
	bC = Fn4241(m, bB, cy)
	a = m.M
	if bC == 0 {
		fm = cy
		fn = bB
		goto m
	}
	p3 = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < p3 {
		goto bZ
	}
	p4 = p3 + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = p4
	if p4 != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
bZ:
	p5 = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < p5 {
		goto b0
	}
	p6 = p5 + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = p6
	if p6 != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
b0:
	Fy = m.G1
	Fz = *(*int32)(unsafe.Add(a, uint32(Fy)+uint32(_consts[146])))
	cz = Fn4238(m, Fz)
	a = m.M
	if cz == 0 {
		r6 = bC
		goto am
	}
	bD = Fn4241(m, bC, cz)
	a = m.M
	if bD == 0 {
		r4 = cz
		r5 = bC
		goto an
	}
	p7 = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < p7 {
		goto b1
	}
	p8 = p7 + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = p8
	if p8 != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
b1:
	p9 = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < p9 {
		goto b2
	}
	qa = p9 + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = qa
	if qa != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
b2:
	FA = m.G1
	FB = *(*int32)(unsafe.Add(a, uint32(FA)+uint32(_consts[207])))
	cA = Fn4238(m, FB)
	a = m.M
	if cA == 0 {
		r3 = bD
		goto ao
	}
	bE = Fn4241(m, bD, cA)
	a = m.M
	if bE == 0 {
		fm = cA
		fn = bD
		goto m
	}
	qb = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < qb {
		goto b3
	}
	qc = qb + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = qc
	if qc != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
b3:
	qd = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < qd {
		goto b4
	}
	qe = qd + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = qe
	if qe != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
b4:
	FC = m.G1
	FD = *(*int32)(unsafe.Add(a, uint32(FC)+uint32(_consts[210])))
	cB = Fn4238(m, FD)
	a = m.M
	if cB == 0 {
		r6 = bE
		goto am
	}
	bF = Fn4241(m, bE, cB)
	a = m.M
	if bF == 0 {
		r4 = cB
		r5 = bE
		goto an
	}
	qf = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < qf {
		goto b5
	}
	qg = qf + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = qg
	if qg != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
b5:
	qh = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < qh {
		goto b6
	}
	qi = qh + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = qi
	if qi != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
b6:
	FE = m.G1
	FF = *(*int32)(unsafe.Add(a, uint32(FE)+uint32(_consts[147])))
	cC = Fn4238(m, FF)
	a = m.M
	if cC == 0 {
		r3 = bF
		goto ao
	}
	cD = Fn4241(m, bF, cC)
	a = m.M
	if cD == 0 {
		fm = cC
		fn = bF
		goto m
	}
	qj = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < qj {
		goto b7
	}
	qk = qj + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = qk
	if qk != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
b7:
	ql = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < ql {
		goto b8
	}
	qm = ql + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = qm
	if qm != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
b8:
	fj = 0
	qn = m.G1
	FG = *(*int32)(unsafe.Add(a, uint32(qn)+uint32(_consts[119])))
	FH = *(*int32)(unsafe.Add(a, uint32(qn)+uint32(_consts[282])))
	FI = m.Env.PyDict_SetItem(m, FG, FH, cD)
	a = m.M
	if !(fj <= FI) {
		n = 521
		o = fj
		p = cD
		q = 0
		goto d
	}
	qo = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < qo {
		goto b9
	}
	qp = qo + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = qp
	if qp != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
b9:
	t = m.Env.PyDict_New(m)
	a = m.M
	if t == 0 {
		i = 1
		j = 524
		goto c
	}
	FJ = m.G1
	FK = *(*int32)(unsafe.Add(a, uint32(FJ)+uint32(_consts[145])))
	bG = Fn4238(m, FK)
	a = m.M
	if bG == 0 {
		n = 524
		o = fj
		p = t
		q = 0
		goto d
	}
	bH = 524
	FL = m.G1
	FM = *(*int32)(unsafe.Add(a, uint32(FL)+uint32(_consts[200])))
	cE = Fn4238(m, FM)
	a = m.M
	if cE == 0 {
		c = bH
		b = bG
		d = 0
		e = t
		goto a
	}
	FN = m.Env.PyDict_SetItem(m, t, bG, cE)
	a = m.M
	if FN < 0 {
		c = bH
		b = bG
		d = cE
		e = t
		goto a
	}
	qq = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < qq {
		goto ca
	}
	qr = qq + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = qr
	if qr != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
ca:
	qs = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < qs {
		goto cb
	}
	qt = qs + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = qt
	if qt != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
cb:
	qu = 0
	FO = m.G1
	FP = *(*int32)(unsafe.Add(a, uint32(FO)+uint32(_consts[202])))
	bI = Fn4238(m, FP)
	a = m.M
	if bI == 0 {
		n = 525
		o = 0
		p = t
		q = qu
		goto d
	}
	FQ = m.G1
	FR = *(*int32)(unsafe.Add(a, uint32(FQ)+uint32(_consts[203])))
	cF = Fn4238(m, FR)
	a = m.M
	if cF == 0 {
		n = 525
		o = bI
		p = t
		q = qu
		goto d
	}
	FS = m.Env.PyDict_SetItem(m, t, bI, cF)
	a = m.M
	if FS < 0 {
		c = bH
		b = cF
		d = bI
		e = t
		goto a
	}
	qv = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < qv {
		goto cc
	}
	qw = qv + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = qw
	if qw != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
cc:
	qx = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < qx {
		goto cd
	}
	qy = qx + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = qy
	if qy != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
cd:
	FT = m.G1
	FU = *(*int32)(unsafe.Add(a, uint32(FT)+uint32(_consts[146])))
	bJ = Fn4238(m, FU)
	a = m.M
	if bJ == 0 {
		cL = 526
		cM = t
		goto h
	}
	FV = m.G1
	FW = *(*int32)(unsafe.Add(a, uint32(FV)+uint32(_consts[205])))
	cG = Fn4238(m, FW)
	a = m.M
	if cG == 0 {
		c = 526
		b = bJ
		d = 0
		e = t
		goto a
	}
	FX = m.Env.PyDict_SetItem(m, t, bJ, cG)
	a = m.M
	if FX < 0 {
		c = bH
		b = bJ
		d = cG
		e = t
		goto a
	}
	qz = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < qz {
		goto ce
	}
	qA = qz + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = qA
	if qA != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
ce:
	qB = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < qB {
		goto cf
	}
	qC = qB + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = qC
	if qC != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
cf:
	qD = 0
	FY = m.G1
	FZ = *(*int32)(unsafe.Add(a, uint32(FY)+uint32(_consts[207])))
	bK = Fn4238(m, FZ)
	a = m.M
	if bK == 0 {
		n = 527
		o = 0
		p = t
		q = qD
		goto d
	}
	F0 = m.G1
	F1 = *(*int32)(unsafe.Add(a, uint32(F0)+uint32(_consts[208])))
	cH = Fn4238(m, F1)
	a = m.M
	if cH == 0 {
		n = 527
		o = bK
		p = t
		q = qD
		goto d
	}
	F2 = m.Env.PyDict_SetItem(m, t, bK, cH)
	a = m.M
	if F2 < 0 {
		c = bH
		b = cH
		d = bK
		e = t
		goto a
	}
	qE = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < qE {
		goto cg
	}
	qF = qE + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = qF
	if qF != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
cg:
	qG = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < qG {
		goto ch
	}
	qH = qG + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = qH
	if qH != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
ch:
	F3 = m.G1
	F4 = *(*int32)(unsafe.Add(a, uint32(F3)+uint32(_consts[210])))
	bL = Fn4238(m, F4)
	a = m.M
	if bL == 0 {
		cL = 528
		cM = t
		goto h
	}
	F5 = m.G1
	F6 = *(*int32)(unsafe.Add(a, uint32(F5)+uint32(_consts[211])))
	cI = Fn4238(m, F6)
	a = m.M
	if cI == 0 {
		c = 528
		b = bL
		d = 0
		e = t
		goto a
	}
	F7 = m.Env.PyDict_SetItem(m, t, bL, cI)
	a = m.M
	if F7 < 0 {
		c = bH
		b = bL
		d = cI
		e = t
		goto a
	}
	qI = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < qI {
		goto ci
	}
	qJ = qI + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = qJ
	if qJ != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
ci:
	qK = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < qK {
		goto cj
	}
	qL = qK + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = qL
	if qL != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
cj:
	qM = 0
	F8 = m.G1
	F9 = *(*int32)(unsafe.Add(a, uint32(F8)+uint32(_consts[147])))
	bM = Fn4238(m, F9)
	a = m.M
	if bM == 0 {
		n = 529
		o = 0
		p = t
		q = qM
		goto d
	}
	Ga = m.G1
	Gb = *(*int32)(unsafe.Add(a, uint32(Ga)+uint32(_consts[213])))
	cJ = Fn4238(m, Gb)
	a = m.M
	if cJ == 0 {
		n = 529
		o = bM
		p = t
		q = qM
		goto d
	}
	Gc = m.Env.PyDict_SetItem(m, t, bM, cJ)
	a = m.M
	if !(0 <= Gc) {
		c = bH
		b = cJ
		d = bM
		e = t
		goto a
	}
	qN = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < qN {
		goto ck
	}
	qO = qN + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = qO
	if qO != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
ck:
	qP = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < qP {
		goto cl
	}
	qQ = qP + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = qQ
	if qQ != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
cl:
	fk = 0
	qR = m.G1
	Gd = *(*int32)(unsafe.Add(a, uint32(qR)+uint32(_consts[119])))
	Ge = *(*int32)(unsafe.Add(a, uint32(qR)+uint32(_consts[283])))
	Gf = m.Env.PyDict_SetItem(m, Gd, Ge, t)
	a = m.M
	if !(fk <= Gf) {
		n = 523
		o = fk
		p = t
		q = 0
		goto d
	}
	qS = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < qS {
		goto cm
	}
	qT = qS + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = qT
	if qT != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
cm:
	r = m.Env.PyDict_New(m)
	a = m.M
	if r == 0 {
		i = 1
		j = 533
		goto c
	}
	Gg = m.G1
	Gh = *(*int32)(unsafe.Add(a, uint32(Gg)+uint32(_consts[140])))
	bd = Fn4238(m, Gh)
	a = m.M
	if bd == 0 {
		r2 = fk
		goto ap
	}
	Gi = m.G1
	qU = *(*int32)(unsafe.Add(a, uint32(Gi)+uint32(_consts[284])))
	Gj = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	qV = *(*int32)(unsafe.Add(a, uint32(Gj)+72))
	if qV == 0 {
		goto ee
	}
	Gk = m.T0[qV].(func(*base.Module, int32, int32) int32)(m, bd, qU)
	a = m.M
	at = Gk
ef:
	if at != 0 {
		goto eg
	}
	c = 533
	b = bd
	d = 0
	e = r
	goto a
ee:
	Gl = m.Env.PyObject_GetAttr(m, bd, qU)
	a = m.M
	at = Gl
	goto ef
eg:
	qW = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < qW {
		goto cn
	}
	qX = qW + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = qX
	if qX != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
cn:
	Gm = m.G1
	Gn = *(*int32)(unsafe.Add(a, uint32(Gm)+uint32(_consts[136])))
	be = Fn4238(m, Gn)
	a = m.M
	if be == 0 {
		r2 = at
		goto ap
	}
	Go = m.G1
	qY = *(*int32)(unsafe.Add(a, uint32(Go)+uint32(_consts[285])))
	Gp = *(*int32)(unsafe.Add(a, uint32(be)+4))
	qZ = *(*int32)(unsafe.Add(a, uint32(Gp)+72))
	if qZ == 0 {
		goto eh
	}
	Gq = m.T0[qZ].(func(*base.Module, int32, int32) int32)(m, be, qY)
	a = m.M
	bN = Gq
ei:
	if bN != 0 {
		goto ej
	}
	c = 533
	b = be
	d = at
	e = r
	goto a
eh:
	Gr = m.Env.PyObject_GetAttr(m, be, qY)
	a = m.M
	bN = Gr
	goto ei
ej:
	q0 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < q0 {
		goto co
	}
	q1 = q0 + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = q1
	if q1 != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
co:
	Gs = m.Env.PyDict_SetItem(m, r, at, bN)
	a = m.M
	if !(0 <= Gs) {
		n = 533
		o = at
		p = r
		q = bN
		goto d
	}
	q2 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < q2 {
		goto cp
	}
	q3 = q2 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = q3
	if q3 != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
cp:
	q4 = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < q4 {
		goto cq
	}
	q5 = q4 + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = q5
	if q5 != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
cq:
	eo = 534
	q6 = 0
	Gt = m.G1
	Gu = *(*int32)(unsafe.Add(a, uint32(Gt)+uint32(_consts[136])))
	bf = Fn4238(m, Gu)
	a = m.M
	if bf == 0 {
		n = eo
		o = 0
		p = r
		q = q6
		goto d
	}
	Gv = m.G1
	q7 = *(*int32)(unsafe.Add(a, uint32(Gv)+uint32(_consts[285])))
	Gw = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	q8 = *(*int32)(unsafe.Add(a, uint32(Gw)+72))
	if q8 == 0 {
		goto ek
	}
	Gx = m.T0[q8].(func(*base.Module, int32, int32) int32)(m, bf, q7)
	a = m.M
	au = Gx
el:
	if au != 0 {
		goto em
	}
	n = eo
	o = 0
	p = r
	q = bf
	goto d
ek:
	Gy = m.Env.PyObject_GetAttr(m, bf, q7)
	a = m.M
	au = Gy
	goto el
em:
	q9 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < q9 {
		goto cr
	}
	ra = q9 + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = ra
	if ra != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
cr:
	Gz = m.G1
	GA = *(*int32)(unsafe.Add(a, uint32(Gz)+uint32(_consts[136])))
	bg = Fn4238(m, GA)
	a = m.M
	if bg == 0 {
		n = eo
		o = au
		p = r
		q = q6
		goto d
	}
	GB = m.G1
	rb = *(*int32)(unsafe.Add(a, uint32(GB)+uint32(_consts[285])))
	GC = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	rc = *(*int32)(unsafe.Add(a, uint32(GC)+72))
	if rc == 0 {
		goto en
	}
	GD = m.T0[rc].(func(*base.Module, int32, int32) int32)(m, bg, rb)
	a = m.M
	bO = GD
eo:
	if bO != 0 {
		goto ep
	}
	n = eo
	o = au
	p = r
	q = bg
	goto d
en:
	GE = m.Env.PyObject_GetAttr(m, bg, rb)
	a = m.M
	bO = GE
	goto eo
ep:
	rd = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < rd {
		goto cs
	}
	re = rd + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = re
	if re != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
cs:
	GF = m.Env.PyDict_SetItem(m, r, au, bO)
	a = m.M
	if !(0 <= GF) {
		c = 533
		b = bO
		d = au
		e = r
		goto a
	}
	rf = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < rf {
		goto ct
	}
	rg = rf + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = rg
	if rg != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
ct:
	rh = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < rh {
		goto cu
	}
	ri = rh + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = ri
	if ri != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
cu:
	GG = m.G1
	GH = *(*int32)(unsafe.Add(a, uint32(GG)+uint32(_consts[140])))
	bh = Fn4238(m, GH)
	a = m.M
	if bh == 0 {
		cL = 536
		cM = r
		goto h
	}
	GI = m.G1
	rj = *(*int32)(unsafe.Add(a, uint32(GI)+uint32(_consts[269])))
	GJ = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	rk = *(*int32)(unsafe.Add(a, uint32(GJ)+72))
	if rk == 0 {
		goto eq
	}
	GK = m.T0[rk].(func(*base.Module, int32, int32) int32)(m, bh, rj)
	a = m.M
	bP = GK
er:
	if bP != 0 {
		goto es
	}
	c = 536
	b = bh
	d = 0
	e = r
	goto a
eq:
	GL = m.Env.PyObject_GetAttr(m, bh, rj)
	a = m.M
	bP = GL
	goto er
es:
	rl = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < rl {
		goto cv
	}
	rm = rl + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = rm
	if rm != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
cv:
	rn = 0
	GM = m.G10
	GN = m.Env.PyDict_SetItem(m, r, bP, GM)
	a = m.M
	if !(rn <= GN) {
		n = 533
		o = bP
		p = r
		q = rn
		goto d
	}
	ro = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < ro {
		goto cw
	}
	rp = ro + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = rp
	if rp != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
cw:
	rq = 537
	rr = 0
	GO = m.G1
	GP = *(*int32)(unsafe.Add(a, uint32(GO)+uint32(_consts[140])))
	bi = Fn4238(m, GP)
	a = m.M
	if bi == 0 {
		n = rq
		o = 0
		p = r
		q = rr
		goto d
	}
	GQ = m.G1
	rs = *(*int32)(unsafe.Add(a, uint32(GQ)+uint32(_consts[270])))
	GR = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	rt = *(*int32)(unsafe.Add(a, uint32(GR)+72))
	if rt == 0 {
		goto et
	}
	GS = m.T0[rt].(func(*base.Module, int32, int32) int32)(m, bi, rs)
	a = m.M
	bQ = GS
eu:
	if bQ != 0 {
		goto ev
	}
	n = rq
	o = bi
	p = r
	q = rr
	goto d
et:
	GT = m.Env.PyObject_GetAttr(m, bi, rs)
	a = m.M
	bQ = GT
	goto eu
ev:
	ru = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < ru {
		goto cx
	}
	rv = ru + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = rv
	if rv != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
cx:
	rw = 0
	fl = 533
	GU = m.G10
	GV = m.Env.PyDict_SetItem(m, r, bQ, GU)
	a = m.M
	if GV < rw {
		c = fl
		b = bQ
		d = rw
		e = r
		goto a
	}
	rx = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < rx {
		goto cy
	}
	ry = rx + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = ry
	if ry != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
cy:
	GW = m.G1
	GX = *(*int32)(unsafe.Add(a, uint32(GW)+uint32(_consts[136])))
	bj = Fn4238(m, GX)
	a = m.M
	if bj == 0 {
		cL = 539
		cM = r
		goto h
	}
	GY = m.G1
	rz = *(*int32)(unsafe.Add(a, uint32(GY)+uint32(_consts[265])))
	GZ = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	rA = *(*int32)(unsafe.Add(a, uint32(GZ)+72))
	if rA == 0 {
		goto ew
	}
	G2 = m.T0[rA].(func(*base.Module, int32, int32) int32)(m, bj, rz)
	a = m.M
	av = G2
ex:
	if av != 0 {
		goto ey
	}
	c = 539
	b = bj
	d = 0
	e = r
	goto a
ew:
	G4 = m.Env.PyObject_GetAttr(m, bj, rz)
	a = m.M
	av = G4
	goto ex
ey:
	rB = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < rB {
		goto cz
	}
	rC = rB + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = rC
	if rC != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
cz:
	G5 = m.G1
	rD = *(*int32)(unsafe.Add(a, uint32(G5)+uint32(_consts[269])))
	G9 = *(*int32)(unsafe.Add(a, uint32(av)+4))
	rE = *(*int32)(unsafe.Add(a, uint32(G9)+72))
	if rE == 0 {
		goto ez
	}
	Ha = m.T0[rE].(func(*base.Module, int32, int32) int32)(m, av, rD)
	a = m.M
	bR = Ha
eA:
	if bR != 0 {
		goto eB
	}
	n = 539
	o = av
	p = r
	q = 0
	goto d
ez:
	Hb = m.Env.PyObject_GetAttr(m, av, rD)
	a = m.M
	bR = Hb
	goto eA
eB:
	rF = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < rF {
		goto cA
	}
	rG = rF + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = rG
	if rG != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
cA:
	rH = 0
	Hc = m.G10
	Hd = m.Env.PyDict_SetItem(m, r, bR, Hc)
	a = m.M
	if Hd < rH {
		c = fl
		b = bR
		d = rH
		e = r
		goto a
	}
	rI = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < rI {
		goto cB
	}
	rJ = rI + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = rJ
	if rJ != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
cB:
	He = m.G1
	Hf = *(*int32)(unsafe.Add(a, uint32(He)+uint32(_consts[136])))
	bk = Fn4238(m, Hf)
	a = m.M
	if bk == 0 {
		cL = 540
		cM = r
		goto h
	}
	Hg = m.G1
	rK = *(*int32)(unsafe.Add(a, uint32(Hg)+uint32(_consts[265])))
	Hh = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	rL = *(*int32)(unsafe.Add(a, uint32(Hh)+72))
	if rL == 0 {
		goto eC
	}
	Hi = m.T0[rL].(func(*base.Module, int32, int32) int32)(m, bk, rK)
	a = m.M
	aw = Hi
eD:
	if aw != 0 {
		goto eE
	}
	c = 540
	b = bk
	d = 0
	e = r
	goto a
eC:
	Hj = m.Env.PyObject_GetAttr(m, bk, rK)
	a = m.M
	aw = Hj
	goto eD
eE:
	rM = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < rM {
		goto cC
	}
	rN = rM + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = rN
	if rN != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
cC:
	Hk = m.G1
	rO = *(*int32)(unsafe.Add(a, uint32(Hk)+uint32(_consts[270])))
	Hl = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	rP = *(*int32)(unsafe.Add(a, uint32(Hl)+72))
	if rP == 0 {
		goto eF
	}
	Hm = m.T0[rP].(func(*base.Module, int32, int32) int32)(m, aw, rO)
	a = m.M
	bS = Hm
eG:
	if bS != 0 {
		goto eH
	}
	n = 540
	o = aw
	p = r
	q = 0
	goto d
eF:
	Hn = m.Env.PyObject_GetAttr(m, aw, rO)
	a = m.M
	bS = Hn
	goto eG
eH:
	rQ = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < rQ {
		goto cD
	}
	rR = rQ + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = rR
	if rR != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
cD:
	Ho = m.G10
	Hp = m.Env.PyDict_SetItem(m, r, bS, Ho)
	a = m.M
	if !(0 <= Hp) {
		c = fl
		b = bS
		d = 0
		e = r
		goto a
	}
	rS = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < rS {
		goto cE
	}
	rT = rS + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = rT
	if rT != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
cE:
	rU = 0
	rV = m.G1
	Hq = *(*int32)(unsafe.Add(a, uint32(rV)+uint32(_consts[119])))
	Hr = *(*int32)(unsafe.Add(a, uint32(rV)+uint32(_consts[286])))
	Hs = m.Env.PyDict_SetItem(m, Hq, Hr, r)
	a = m.M
	if !(rU <= Hs) {
		n = 532
		o = rU
		p = r
		q = 0
		goto d
	}
	rW = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < rW {
		goto cF
	}
	rX = rW + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = rX
	if rX != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
cF:
	cK = m.Env.PyDict_New(m)
	a = m.M
	if cK == 0 {
		goto f
	}
	rY = 0
	rZ = m.G1
	Ht = *(*int32)(unsafe.Add(a, uint32(rZ)+uint32(_consts[119])))
	Hu = *(*int32)(unsafe.Add(a, uint32(rZ)+uint32(_consts[287])))
	Hv = m.Env.PyDict_SetItem(m, Ht, Hu, cK)
	a = m.M
	if !(rY <= Hv) {
		n = 1
		o = rY
		p = cK
		q = 0
		goto d
	}
	r0 = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < r0 {
		ax = l
		goto g
	}
	r1 = r0 + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = r1
	if r1 != 0 {
		ax = l
		goto g
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
	ax = l
	goto g
cK:
	HD = m.Env.PyErr_Occurred(m)
	a = m.M
	if HD != 0 {
		ax = l
		goto g
	}
	HE = m.G1
	HF = m.G3
	HG = *(*int32)(unsafe.Add(a, uint32(HF)))
	m.Env.PyErr_SetString(m, HG, HE+12916)
	a = m.M
	ax = l
	goto g
cM:
	so = 0
	goto cN
}
