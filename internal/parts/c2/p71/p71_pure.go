//go:build !arm64 && !amd64

package p71

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p70"
	"unsafe"
)

func Fn3591(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fw, b, b5, fx, az, b6, a6, b7, a7, b8, a8, fy, fz, a9, b9, ba int32
	var ca, aA, fA, fB, fC, bb, fD, fE, cb, bc, bd, cc, fF, cd, ce, be int32
	var P, Q, fG, fH, fI, fJ, cf, cg, aB, c, bf, ch, fK, ci, cj, Y int32
	var fL, fM, ck, fN, cl, fO, cm, cn, co, d, cp, bg, cq, bh, fP, fQ int32
	var H, cr, cs, ct, cu, Z, cv, fR, fS, j, cw, cx, cy, cz, fT, fU int32
	var cA, cB, cC, cD, fV, aC, bi, cE, i, fW, fX, cF, bj, fY, fZ, bk int32
	var f0, cG, f1, f2, f3, f4, cH, f5, cI, t, cJ, cK, cL, aD, cM, f6 int32
	var cN, cO, I, f7, f8, cP, cQ, cR, cS, J, cT, cU, cV, cW, g, f9 int32
	var aE, cX, ga, bl, cY, gb, cZ, c0, u, gc, gd, ge, gf, gg, aF, c1 int32
	var c2, gh, aa, bm, c3, bn, c4, c5, c6, c7, ab, c8, bo, bp, bq, gi int32
	var gj, br, c9, gk, gl, ac, gm, gn, ad, da, aG, q, db, dc, K, dd int32
	var de, df, dg, dh, R, di, dj, dk, bs, aH, gp, gq, ae, bt, dl, dm int32
	var gr, gs, dn, L, do, dp, dq, dr, e, ds, gt, gu, dt, gv, du, dv int32
	var gw, gx, gy, gz, dw, dx, gA, gB, dy, gC, dz, gD, dA, gE, gF, dB int32
	var gG, gH, dC, gI, dD, dE, dF, gJ, dG, dH, gK, gL, dI, gM, dJ, dK int32
	var gN, gO, dL, dM, gP, dN, gQ, dO, gR, dP, gS, gT, gU, gV, gW, gX int32
	var gY, gZ, g0, g1, v, bu, af, dQ, dR, dS, dT, N, g2, dU, bv, g3 int32
	var dV, g4, g5, f, dW, g6, dX, bw, g7, dY, g8, g9, k, dZ, aI, ha int32
	var d0, bx, hb, d1, hc, hd, r, by, he, d2, bz, hf, d3, hg, hh, s int32
	var aJ, d4, h, d5, hi, hj, d6, bA, hk, d7, d8, hl, hm, hn, ho, hp int32
	var hq, hr, hs, d9, ea, ht, l, ag, ah, ai, aj, ak, eb, ec, ed, bB int32
	var hu, ee, al, hv, am, ef, eg, eh, ei, ej, ek, hw, hx, el, em, en int32
	var eo, ep, eq, er, es, et, eu, ev, hy, hz, hA, hB, hC, bC, n, o int32
	var ew, aK, aL, ex, ey, ez, eA, B, eB, eC, hD, an, hE, hF, hG, hH int32
	var hI, p, eD, eE, eF, eG, hJ, hK, eH, ao, bD, eI, eJ, eK, eL, eM int32
	var eN, hL, aM, bE, eO, S, T, U, V, bF, eP, eQ, eR, eS, eT, eU int32
	var eV, eW, bG, aN, bH, bI, bJ, bK, bL, bM, bN, bO, bP, eX, eY, ap int32
	var aq, ar, aO, eZ, e0, aP, bQ, bR, bS, bT, aQ, bU, bV, bW, bX, bY int32
	var bZ, e1, e2, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, e3, e4, as int32
	var at, au, C, av, D, E, F, G, e5, e6, e7, e8, e9, fa, fb, fc int32
	var fd, fe, ff, b0, b1, b2, w, x, y, z, fg, fh, O, A, W, fi int32
	var fj, a1, fk, fl, a2, fm, fn, aw, a3, hM, hN, hO, a4, fo, fp, a5 int32
	var fq, fr, fs, ax, ay int32
	var hP, b3, hQ, hR, ft, fu int64
	var X, fv, b4, hS, hT float64
	_, _, _, _, _, _ = fC, fL, f7, g0, hC, hO
	fw = m.G0
	b = fw - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	b5 = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fx
	hP = *(*int64)(unsafe.Add(a, uint32(b5)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = hP
	if l3 == 0 {
		goto L
	}
	az = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if az < 0 {
		goto i
	}
	if az == 0 {
		goto L
	}
	b6 = l1 + l2<<2
	switch l2 {
	case 0:
		goto aG
	case 1:
		goto M
	case 2:
		goto aH
	default:
	}
aI:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aA = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aA + 102296
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aA + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aA + 27635
	fA = m.G15
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	fC = m.Env.PyErr_Format(m, fB, aA+124861, b+32)
	a = m.M
j:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if a5 == 0 {
		goto t
	}
	fq = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fq {
		goto t
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = fr
	if fr != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
t:
	fs = m.G1
	Fn3457(m, fs+101978, 66, fs+4472)
	a = m.M
	ax = 0
	ay = b
k:
	m.G0 = ay + 112
	return ax
i:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if a4 == 0 {
		goto j
	}
	fo = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fo {
		goto j
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fp
	if fp != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
	goto j
f:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	a3 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a3 + 102296
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a3 + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a3 + 27635
	hM = m.G15
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	hO = m.Env.PyErr_Format(m, hN, a3+124861, b+64)
	a = m.M
	goto i
aJ:
	aw = P + 2
	goto f
aK:
	aw = P + 3
	goto f
l:
	cg = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[2])))
	c = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bf = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[3])))
	if ch < 1 {
		goto N
	}
	fK = *(*int32)(unsafe.Add(a, uint32(aB)+16))
	if fK != 12 {
		goto N
	}
	ci = m.G1
	cj = ch + -1
	*(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[3]))) = cj
	Y = *(*int32)(unsafe.Add(a, uint32(ci+977316+cj<<2)+3572))
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(Y))) = 0
	fL = m.Env.PyObject_Init(m, Y, aB)
	a = m.M
	m.Env.PyObject_GC_Track(m, Y)
	a = m.M
	d = Y
aL:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bf
	cp = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < cp {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = cp + 1
aM:
	bg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bg {
		bh = bg
		goto aN
	}
	cq = bg + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = cq
	bh = cq
aN:
	fP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fQ = m.G53
	if fP != fQ {
		goto aO
	}
	if 1073741823 < bh {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bh + 1
aP:
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cr = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cr {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = cr + 1
aQ:
	cs = m.Env.PyObject_Size(m, H)
	a = m.M
	if cs != -1 {
		goto aR
	}
	eZ = H
	e0 = 0
aS:
	aP = 0
	bQ = c
	bR = eZ
	bS = b
	bT = d
	aQ = c
	bU = aP
	bV = 68
	bW = e0
	bX = aP
	bY = aP
	bZ = aP
aT:
	e1 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < e1 {
		goto O
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = e2
	if e2 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
O:
	if bR == 0 {
		as = bQ
		at = bS
		au = bT
		C = bU
		av = bV
		D = bW
		E = bX
		F = bY
		G = bZ
		goto m
	}
	aR = bQ
	aS = bR
	aT = bS
	aU = bT
	aV = bU
	aW = bV
	aX = bW
	aY = bX
	aZ = bY
	a0 = bZ
aU:
	e3 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < e3 {
		as = aR
		at = aT
		au = aU
		C = aV
		av = aW
		D = aX
		E = aY
		F = aZ
		G = a0
		goto m
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = e4
	if e4 != 0 {
		as = aR
		at = aT
		au = aU
		C = aV
		av = aW
		D = aX
		E = aY
		F = aZ
		G = a0
		goto m
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	as = aR
	at = aT
	au = aU
	C = aV
	av = aW
	D = aX
	E = aY
	F = aZ
	G = a0
m:
	if F == 0 {
		goto u
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < e5 {
		goto u
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = e6
	if e6 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
u:
	if G == 0 {
		goto v
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < e7 {
		goto v
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = e8
	if e8 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
v:
	if E == 0 {
		goto w
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < e9 {
		goto w
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fa
	if fa != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
w:
	if C == 0 {
		goto x
	}
	fb = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fb {
		goto x
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fc
	if fc != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
x:
	if D == 0 {
		goto y
	}
	fd = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fd {
		goto y
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fe
	if fe != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
y:
	ff = m.G1
	Fn3457(m, ff+101978, av, ff+4472)
	a = m.M
	b0 = as
	b1 = at
	b2 = au
P:
	w = b0
	x = 0
	y = b1
	z = b2
d:
	fg = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fg {
		O = x
		A = y
		W = z
		goto z
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fh
	if fh != 0 {
		O = x
		A = y
		W = z
		goto z
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	O = x
	A = y
	W = z
z:
	fi = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fi {
		goto Q
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fj
	if fj != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
Q:
	a1 = *(*int32)(unsafe.Add(a, uint32(A)+88))
	if a1 == 0 {
		goto A
	}
	fk = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fk {
		goto A
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = fl
	if fl != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
A:
	a2 = *(*int32)(unsafe.Add(a, uint32(A)+92))
	if a2 == 0 {
		ax = O
		ay = A
		goto k
	}
	fm = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < fm {
		ax = O
		ay = A
		goto k
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = fn
	if fn != 0 {
		ax = O
		ay = A
		goto k
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
	ax = O
	ay = A
	goto k
R:
	cb = (2 - l2) & 3
	if cb == 0 {
		be = l2
		goto aV
	}
	bc = l2
	bd = b + 88 + l2<<2
	cc = cb
aW:
	fF = *(*int32)(unsafe.Add(a, uint32(bd)))
	if fF == 0 {
		aw = bc
		goto f
	}
	cd = bc + 1
	ce = cc + -1
	if ce != 0 {
		bc = cd
		bd = bd + 4
		cc = ce
		goto aW
	}
	be = cd
aV:
	if uint32(l2+1) < 3 {
		goto l
	}
	P = be
	Q = b + 88 + be<<2
aX:
	fG = *(*int32)(unsafe.Add(a, uint32(Q)))
	if fG == 0 {
		aw = P
		goto f
	}
	fH = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	if fH != 0 {
		goto aY
	}
	aw = P + 1
	goto f
aG:
	bb = 0
	fD = m.G1
	fE = Fn3584(m, l3, b6, b+96, bb, b+88, l2, az, fD+102296, bb)
	a = m.M
	if fE < bb {
		goto i
	}
	goto R
L:
	if l2 != 2 {
		goto aI
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	b9 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < b9 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = b9 + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < ca {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = ca + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ba
	goto l
M:
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	b8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < b8 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = b8 + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a7
	a8 = 0
	fy = m.G1
	fz = Fn3584(m, l3, b6, b+96, a8, b+88, l2, az, fy+102296, a8)
	a = m.M
	if fz < a8 {
		goto i
	}
	if 1 < uint32(l2) {
		goto l
	}
	goto R
aH:
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < b7 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = b7 + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a6
	goto M
aY:
	fI = *(*int32)(unsafe.Add(a, uint32(Q+8)))
	if fI == 0 {
		goto aJ
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(Q+12)))
	if fJ == 0 {
		goto aK
	}
	cf = P + 4
	if cf != 2 {
		P = cf
		Q = Q + 16
		goto aX
	}
	goto l
N:
	fM = *(*int32)(unsafe.Add(a, uint32(aB)+152))
	ck = m.T0[fM].(func(*base.Module, int32, int32) int32)(m, aB, 0)
	a = m.M
	if ck != 0 {
		d = ck
		goto aL
	}
	fN = m.G5
	cl = *(*int32)(unsafe.Add(a, uint32(fN)))
	if 1073741823 < cl {
		goto a3
	}
	fO = m.G5
	*(*int32)(unsafe.Add(a, uint32(fO))) = cl + 1
a3:
	cm = m.G1
	Fn3457(m, cm+101978, 66, cm+4472)
	a = m.M
	cn = 0
	co = m.G5
	if c != 0 {
		w = c
		x = cn
		y = b
		z = co
		goto d
	}
	O = cn
	A = b
	W = co
	goto z
g:
	aO = 0
	aR = c
	aS = ap
	aT = b
	aU = d
	aV = aq
	aW = ar
	aX = aO
	aY = aO
	aZ = aO
	a0 = aO
	goto aU
S:
	eX = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < eX {
		goto T
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = eY
	if eY != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
T:
	if bJ == 0 {
		as = bG
		at = bH
		au = bI
		C = bK
		av = bL
		D = bM
		E = bN
		F = bO
		G = bP
		goto m
	}
	bQ = bG
	bR = 0
	bS = bH
	bT = bI
	aQ = bJ
	bU = bK
	bV = bL
	bW = bM
	bX = bN
	bY = bO
	bZ = bP
	goto aT
U:
	bG = eP
	aN = eQ
	bH = b
	bI = d
	bJ = eR
	bK = eS
	bL = eT
	bM = 0
	bN = eU
	bO = eV
	bP = eW
	goto S
e:
	bF = 0
	eP = c
	eQ = S
	eR = bF
	eS = T
	eT = U
	eU = V
	eV = bF
	eW = bF
	goto U
V:
	S = t
	T = eJ
	U = bD
	V = 0
	goto e
W:
	if 1073741823 < bE {
		w = c
		x = aM
		y = b
		z = d
		goto d
	}
	eO = bE + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eO
	if eO != 0 {
		w = c
		x = aM
		y = b
		z = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	w = c
	x = aM
	y = b
	z = d
	goto d
a4:
	eN = m.Env.PySequence_Tuple(m, p)
	a = m.M
	if eN != 0 {
		goto a5
	}
	ap = p
	aq = 0
	ar = 68
	goto g
a6:
	eM = eH + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = eM
	aM = p
	bE = eM
	goto W
B:
	bD = 68
	eI = m.G1
	Fn3457(m, eI+35764, bD, eI+4472)
	a = m.M
	eJ = 0
	eK = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < eK {
		goto V
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = eL
	if eL != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	S = t
	T = eJ
	U = bD
	V = 0
	goto e
X:
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = d
	eB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eB {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eB + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = t
	eC = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eC {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = eC + 1
a8:
	hD = m.G2
	an = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[4])))
	hF = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[5])))
	hG = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[6])))
	hH = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[7])))
	hI = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[8])))
	p = Fn3596(m, hE, hD+1815, hF, B, hG, hH, hI)
	a = m.M
	if p == 0 {
		ao = B
		goto B
	}
	eD = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eD {
		goto Y
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eE
	if eE != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
Y:
	eF = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eF {
		goto Z
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eG
	if eG != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
Z:
	hJ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	hK = m.G13
	if hJ != hK {
		goto a4
	}
	eH = *(*int32)(unsafe.Add(a, uint32(p)))
	if eH <= 1073741823 {
		goto a6
	}
	w = c
	x = p
	y = b
	z = d
	goto d
aa:
	S = ez
	T = 0
	U = eA
	V = 0
	goto e
ab:
	ez = ey
	eA = 70
	goto aa
C:
	if aK != 0 {
		ez = aK
		eA = aL
		goto aa
	}
	ex = m.G1
	Fn3457(m, ex+101978, aL, ex+4472)
	a = m.M
	b0 = c
	b1 = b
	b2 = d
	goto P
a:
	ew = m.G1
	Fn3457(m, ew+101978, o, ew+4472)
	a = m.M
	b0 = n
	b1 = b
	b2 = d
	goto P
aO:
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cT = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cT {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = cT + 1
a9:
	cU = m.Env.PyObject_Size(m, J)
	a = m.M
	if cU == -1 {
		ey = J
		goto ab
	}
	cV = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cV {
		goto ac
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cW
	if cW != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ac:
	g = m.Env.PyLong_FromSsize_t(m, cU)
	a = m.M
	if g != 0 {
		goto ba
	}
	n = c
	o = 70
	goto a
aR:
	ct = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ct {
		goto ad
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cu
	if cu != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ad:
	Z = m.Env.PyLong_FromSsize_t(m, cs)
	a = m.M
	if Z == 0 {
		cv = 0
		eZ = cv
		e0 = cv
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Z
	fR = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	j = m.Env.PyObject_VectorcallMethod(m, fS, b+96, int32(-2147483646), int32(0))
	a = m.M
	cw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cw {
		goto ae
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cx
	if cx != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ae:
	cy = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cy {
		goto af
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cz
	if cz != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
af:
	if j == 0 {
		n = c
		o = 68
		goto a
	}
	fT = *(*int32)(unsafe.Add(a, uint32(j)+4))
	fU = m.G13
	if fT != fU {
		goto bb
	}
	cA = *(*int32)(unsafe.Add(a, uint32(j)))
	if cA <= 1073741823 {
		goto bc
	}
	i = j
D:
	fW = m.G46
	fX = *(*int32)(unsafe.Add(a, uint32(fW)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(fX)+64))
	if cF == 0 {
		goto bd
	}
	bj = 68
	fY = m.G1
	fZ = m.Env.Py_EnterRecursiveCall(m, fY+12782)
	a = m.M
	if fZ == 0 {
		goto be
	}
	ap = i
	aq = 0
	ar = bj
	goto g
ag:
	if 1073741823 < bi {
		i = aC
		goto D
	}
	cE = bi + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cE
	if cE != 0 {
		i = aC
		goto D
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	i = aC
	goto D
bb:
	cC = m.Env.PySequence_Tuple(m, j)
	a = m.M
	if cC != 0 {
		goto bf
	}
	cD = 0
	S = j
	T = cD
	U = 68
	V = cD
	goto e
bc:
	cB = cA + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = cB
	aC = j
	bi = cB
	goto ag
bf:
	fV = *(*int32)(unsafe.Add(a, uint32(j)))
	aC = cC
	bi = fV
	goto ag
ah:
	cJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cJ {
		goto ai
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cK
	if cK != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ai:
	cL = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[10])))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[11])))
	if cM < 1 {
		goto aj
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(aD)+16))
	if f6 != 28 {
		goto aj
	}
	cN = m.G1
	cO = cM + -1
	*(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[11]))) = cO
	I = *(*int32)(unsafe.Add(a, uint32(cN+977316+cO<<2)+3608))
	*(*int32)(unsafe.Add(a, uint32(I)+24)) = 0
	b3 = 0
	*(*int64)(unsafe.Add(a, uint32(I)+16)) = b3
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = b3
	*(*int64)(unsafe.Add(a, uint32(I))) = b3
	f7 = m.Env.PyObject_Init(m, I, aD)
	a = m.M
	m.Env.PyObject_GC_Track(m, I)
	a = m.M
	B = I
	goto X
bd:
	cH = 0
	f5 = m.G46
	cI = m.Env.PyObject_Call(m, f5, i, cH)
	a = m.M
	if cI != 0 {
		t = cI
		goto ah
	}
	ap = i
	aq = cH
	ar = 68
	goto g
be:
	bk = 0
	f0 = m.G46
	cG = m.T0[cF].(func(*base.Module, int32, int32, int32) int32)(m, f0, i, bk)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cG != 0 {
		t = cG
		goto ah
	}
	f1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f1 != 0 {
		ap = i
		aq = bk
		ar = bj
		goto g
	}
	f2 = m.G1
	f3 = m.G20
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	m.Env.PyErr_SetString(m, f4, f2+51519)
	a = m.M
	ap = i
	aq = bk
	ar = bj
	goto g
aj:
	f8 = *(*int32)(unsafe.Add(a, uint32(aD)+152))
	cP = m.T0[f8].(func(*base.Module, int32, int32) int32)(m, aD, 0)
	a = m.M
	if cP != 0 {
		B = cP
		goto X
	}
	cQ = m.G5
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < cR {
		ao = cQ
		goto B
	}
	cS = m.G5
	*(*int32)(unsafe.Add(a, uint32(cS))) = cR + 1
	ao = cS
	goto B
ba:
	f9 = m.G5
	if g == f9 {
		goto ak
	}
	aE = 1
	if c == g {
		q = aE
		goto b
	}
	cX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ga = m.G10
	if cX != ga {
		goto bg
	}
	X = *(*float64)(unsafe.Add(a, uint32(c)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 15 < uint32(bl) {
		goto bh
	}
	cY = 1
	gb = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if base.F64_ge(X, base.F64_convert_i32_s(gb*(cY-bl&3))) != 0 {
		q = cY
		goto b
	}
E:
	q = 0
b:
	db = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < db {
		goto al
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dc
	if dc != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
al:
	if q != 0 {
		goto am
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dd = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dd {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = dd + 1
bi:
	de = m.Env.PyObject_Size(m, K)
	a = m.M
	if de == -1 {
		ey = K
		goto ab
	}
	df = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < df {
		goto an
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dg
	if dg != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
an:
	dh = 0
	R = m.Env.PyLong_FromSsize_t(m, dh-de)
	a = m.M
	if R != 0 {
		goto bj
	}
	n = c
	o = 70
	goto a
ao:
	aK = g
	aL = 70
	goto C
n:
	q = int32(uint32(aG^-1) >> 31)
	goto b
F:
	if ad != 0 {
		goto bk
	}
	q = 1
	goto b
bl:
	gm = *(*int32)(unsafe.Add(a, uint32(c)+12))
	gn = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ad = gm - gn
	goto F
o:
	if ac < 0 {
		goto ao
	}
	q = ac
	goto b
ak:
	gk = m.Env.PyObject_RichCompare(m, c, g, int32(5))
	a = m.M
	gl = Fn3592(m, gk)
	a = m.M
	ac = gl
	goto o
bg:
	gh = m.G26
	if cX != gh {
		goto ak
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if aa != bm {
		goto bm
	}
	ab = int32(uint32(aa) >> 3)
bn:
	if ab == 0 {
		q = aE
		goto b
	}
	if ab == 1 {
		goto bl
	}
	c8 = ab<<2 + 8
	bo = ab
	bp = c + c8
	bq = g + c8
bo:
	gi = *(*int32)(unsafe.Add(a, uint32(bp)))
	gj = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = gi - gj
	if uint32(bo) < 2 {
		ad = br
		goto F
	}
	c9 = -4
	if br == 0 {
		bo = bo + -1
		bp = bp + c9
		bq = bq + c9
		goto bo
	}
	ad = br
	goto F
bh:
	if uint64(base.I64_reinterpret_f64(X)<<1) < 18437736874454810624 {
		goto bp
	}
	if base.F64_ge(X, float64(0)) == 0 {
		goto E
	}
	q = aE
	goto b
bp:
	cZ = bl & 3
	if base.F64_ge(X, float64(0)) == 0 {
		goto bq
	}
	c0 = 1
	if uint32(c0) < uint32(cZ) {
		q = c0
		goto b
	}
	if base.F64_lt(X, float64(1.073741824e+09)) != 0 {
		goto E
	}
br:
	u = m.Env.PyObject_RichCompare(m, c, g, int32(5))
	a = m.M
	if u == 0 {
		goto ao
	}
	gc = m.G18
	if u == gc {
		goto ap
	}
	gd = m.G17
	if u == gd {
		goto ap
	}
	ge = m.G5
	if u != ge {
		goto bs
	}
ap:
	gf = m.G18
	aF = base.B2i32(u == gf)
bt:
	c1 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < c1 {
		ac = aF
		goto o
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = c2
	if c2 != 0 {
		ac = aF
		goto o
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	ac = aF
	goto o
bq:
	if cZ == 0 {
		goto E
	}
	if base.F64_gt(X, float64(-1.073741824e+09)) != 0 {
		q = aE
		goto b
	}
	goto br
bs:
	gg = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	aF = gg
	goto bt
bm:
	c3 = 3
	bn = aa & c3
	c4 = bm & c3
	if !(uint32(bn) <= uint32(c4)) {
		aG = -1
		goto n
	}
	if !(uint32(c4) <= uint32(bn)) {
		aG = 1
		goto n
	}
	c5 = 3
	c6 = int32(uint32(aa) >> (uint(c5) % 32))
	c7 = (c6 - int32(uint32(bm)>>(uint(c5)%32))) * (1 - bn)
	if c7 != 0 {
		aG = c7
		goto n
	}
	ab = c6
	goto bn
bk:
	if aa&2 != 0 {
		goto bu
	}
	da = ad
bv:
	aG = da
	goto n
bu:
	da = 0 - ad
	goto bv
bw:
	gr = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[12])))
	dn = Fn3593(m, c, gs)
	a = m.M
	if 0 <= dn {
		goto bx
	}
	n = c
	o = 72
	goto a
am:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bs
	aH = 71
	gp = m.G21
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	ae = Fn3468(m, gq, b+100, -2147483647, bs)
	a = m.M
	if ae == bs {
		n = c
		o = aH
		goto a
	}
	bt = 0
	Fn3505(m, ae, bt, bt, bt)
	a = m.M
	dl = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dl {
		n = c
		o = aH
		goto a
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dm
	if dm != 0 {
		n = c
		o = aH
		goto a
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	n = c
	o = aH
	goto a
bj:
	di = Fn3593(m, c, R)
	a = m.M
	if !(0 <= di) {
		S = R
		T = dh
		U = 70
		V = 0
		goto e
	}
	dj = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dj {
		goto aq
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dk
	if dk != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aq:
	if di == 0 {
		goto bw
	}
	goto am
bx:
	if dn == 0 {
		N = c
		goto ar
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)+8))
	do = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < do {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = do + 1
by:
	dp = m.Env.PyObject_Size(m, L)
	a = m.M
	if dp == -1 {
		bC = L
		goto G
	}
	dq = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dq {
		goto as
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dr
	if dr != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
as:
	e = m.Env.PyLong_FromSsize_t(m, dp)
	a = m.M
	if e != 0 {
		goto bz
	}
	n = c
	o = 73
	goto a
G:
	S = bC
	T = 0
	U = 73
	V = 0
	goto e
ar:
	g2 = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[13])))
	bv = *(*int32)(unsafe.Add(a, uint32(d)+8))
	g3 = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	dV = *(*int32)(unsafe.Add(a, uint32(g3)+72))
	if dV == 0 {
		goto bA
	}
	g4 = m.T0[dV].(func(*base.Module, int32, int32) int32)(m, bv, dU)
	a = m.M
	f = g4
bB:
	if f != 0 {
		goto bC
	}
	n = N
	o = 74
	goto a
bz:
	ds = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gt = m.G10
	if ds != gt {
		goto bD
	}
	gu = m.G5
	if e == gu {
		goto bE
	}
	dt = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(dt) {
		goto bF
	}
	gv = *(*int32)(unsafe.Add(a, uint32(e)+12))
	du = gv * (1 - dt&3)
	if du != 0 {
		goto bG
	}
	dv = *(*int32)(unsafe.Add(a, uint32(c)))
	if dv < 1073741824 {
		bu = dv
		goto H
	}
	af = c
p:
	dQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dQ {
		goto at
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dR
	if dR != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
at:
	dS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dS {
		goto au
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dT
	if dT != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
au:
	N = af
	goto ar
H:
	*(*int32)(unsafe.Add(a, uint32(c))) = bu + 1
	af = c
	goto p
c:
	if v != 0 {
		af = v
		goto p
	}
	aK = e
	aL = 73
	goto C
bD:
	gG = m.G26
	if ds != gG {
		goto bH
	}
	gH = m.G5
	if e == gH {
		goto I
	}
	dC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(dC) {
		goto bI
	}
	gI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dD = gI * (1 - dC&3)
	if dD != 0 {
		goto bJ
	}
	dE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dE {
		v = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = dE + 1
	v = e
	goto c
bE:
	gy = m.G5
	gz = *(*int32)(unsafe.Add(a, uint32(gy)+4))
	dw = *(*int32)(unsafe.Add(a, uint32(gz)+48))
	if dw == 0 {
		goto q
	}
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	if dx == 0 {
		goto q
	}
	gA = m.G33
	gB = m.G5
	dy = m.T0[dx].(func(*base.Module, int32, int32) int32)(m, c, gB)
	a = m.M
	if gA != dy {
		v = dy
		goto c
	}
	gC = m.G33
	dz = *(*int32)(unsafe.Add(a, uint32(gC)))
	if 1073741823 < dz {
		goto q
	}
	gD = m.G33
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(gD))) = dA
	if dA != 0 {
		goto q
	}
	gE = m.G33
	m.Env.X_Py_Dealloc(m, gE)
	a = m.M
q:
	gF = m.G1
	dB = m.G5
	Fn3594(m, c, dB, gF+124814, 1)
	a = m.M
	bC = dB
	goto G
J:
	hS = *(*float64)(unsafe.Add(a, uint32(c)+8))
	gx = m.Env.PyFloat_FromDouble(m, base.F64_add(b4, hS))
	a = m.M
	v = gx
	goto c
bG:
	b4 = base.F64_convert_i32_s(du)
	goto J
bF:
	fv = m.Env.PyLong_AsDouble(m, e)
	a = m.M
	if base.F64_ne(fv, float64(-1)) != 0 {
		b4 = fv
		goto J
	}
	gw = m.Env.PyErr_Occurred(m)
	a = m.M
	if gw == 0 {
		b4 = float64(-1)
		goto J
	}
	aK = e
	aL = 73
	goto C
bH:
	g1 = m.Env.PyNumber_InPlaceAdd(m, c, e)
	a = m.M
	v = g1
	goto c
I:
	gO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(gO)+48))
	if dL == 0 {
		goto r
	}
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	if dM == 0 {
		goto r
	}
	gP = m.G33
	dN = m.T0[dM].(func(*base.Module, int32, int32) int32)(m, c, e)
	a = m.M
	if gP != dN {
		v = dN
		goto c
	}
	gQ = m.G33
	dO = *(*int32)(unsafe.Add(a, uint32(gQ)))
	if 1073741823 < dO {
		goto r
	}
	gR = m.G33
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(gR))) = dP
	if dP != 0 {
		goto r
	}
	gS = m.G33
	m.Env.X_Py_Dealloc(m, gS)
	a = m.M
r:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 15659
	gT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gU = *(*int32)(unsafe.Add(a, uint32(gT)+12))
	gV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gW = *(*int32)(unsafe.Add(a, uint32(gV)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gW
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = gU
	gX = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 96
	gY = m.G15
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	g0 = m.Env.PyErr_Format(m, gZ, gX+125165, b+16)
	a = m.M
	bC = e
	goto G
av:
	gM = m.G26
	dJ = *(*int32)(unsafe.Add(a, uint32(gM)+48))
	if dJ == 0 {
		goto I
	}
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if dK == 0 {
		goto I
	}
	gN = m.T0[dK].(func(*base.Module, int32, int32) int32)(m, c, e)
	a = m.M
	v = gN
	goto c
bI:
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if gL&1 == 0 {
		goto av
	}
	dI = *(*int32)(unsafe.Add(a, uint32(c)))
	if dI < 1073741824 {
		bu = dI
		goto H
	}
	af = c
	goto p
bJ:
	dF = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(dF) {
		goto av
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dG = gJ * (1 - dF&3)
	if dG != 0 {
		goto bK
	}
	dH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= dH {
		af = c
		goto p
	}
	bu = dH
	goto H
bK:
	gK = m.Env.PyLong_FromSsize_t(m, dG+dD)
	a = m.M
	v = gK
	goto c
bA:
	g5 = m.Env.PyObject_GetAttr(m, bv, dU)
	a = m.M
	f = g5
	goto bB
bC:
	dW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dW {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = dW + 1
bL:
	g6 = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[14])))
	bw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	g7 = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	dY = *(*int32)(unsafe.Add(a, uint32(g7)+72))
	if dY == 0 {
		goto bM
	}
	g8 = m.T0[dY].(func(*base.Module, int32, int32) int32)(m, bw, dX)
	a = m.M
	k = g8
bN:
	dZ = 74
	if k != 0 {
		goto bO
	}
	aI = 0
	ag = aI
	ah = dZ
	ai = aI
	aj = aI
	ak = aI
s:
	eP = N
	eQ = f
	eR = f
	eS = ag
	eT = ah
	eU = ai
	eV = aj
	eW = ak
	goto U
bM:
	g9 = m.Env.PyObject_GetAttr(m, bw, dX)
	a = m.M
	k = g9
	goto bN
bP:
	eb = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eb {
		goto aw
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ec
	if ec != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aw:
	ed = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(ed)+56))
	if bB == 0 {
		goto ax
	}
	hu = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	if hu == 0 {
		goto ax
	}
	ee = m.G5
	al = m.Env.PySlice_New(m, ee, l, ee)
	a = m.M
	if al == 0 {
		goto K
	}
	hv = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	am = m.T0[hv].(func(*base.Module, int32, int32) int32)(m, s, al)
	a = m.M
	ef = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ef {
		goto ay
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = eg
	if eg != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
ay:
	if am == 0 {
		goto K
	}
	eh = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eh {
		goto az
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ei
	if ei != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
az:
	ej = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ej {
		goto aA
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ek
	if ek != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = k
	hw = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = f
	el = m.Env.PyObject_VectorcallMethod(m, hx, b+96, int32(-2147483644), int32(0))
	a = m.M
	em = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < em {
		goto aB
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = en
	if en != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aB:
	eo = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eo {
		goto aC
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ep
	if ep != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aC:
	eq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eq {
		goto aD
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = er
	if er != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aD:
	es = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < es {
		goto aE
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = et
	if et != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aE:
	eu = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eu {
		goto aF
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ev
	if ev != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aF:
	if el != 0 {
		w = N
		x = el
		y = b
		z = d
		goto d
	}
	n = N
	o = 74
	goto a
bO:
	ha = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[16])))
	bx = *(*int32)(unsafe.Add(a, uint32(d)+8))
	hb = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	d1 = *(*int32)(unsafe.Add(a, uint32(hb)+72))
	if d1 == 0 {
		goto bQ
	}
	hc = m.T0[d1].(func(*base.Module, int32, int32) int32)(m, bx, d0)
	a = m.M
	r = hc
bR:
	if r != 0 {
		goto bS
	}
	by = 0
	ag = by
	ah = dZ
	ai = by
	aj = k
	ak = by
	goto s
bQ:
	hd = m.Env.PyObject_GetAttr(m, bx, d0)
	a = m.M
	r = hd
	goto bR
bS:
	he = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[17])))
	bz = *(*int32)(unsafe.Add(a, uint32(d)+8))
	hf = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	d3 = *(*int32)(unsafe.Add(a, uint32(hf)+72))
	if d3 == 0 {
		goto bT
	}
	hg = m.T0[d3].(func(*base.Module, int32, int32) int32)(m, bz, d2)
	a = m.M
	s = hg
bU:
	aJ = 75
	if s != 0 {
		goto bV
	}
	d4 = 0
	ag = d4
	ah = aJ
	ai = d4
	aj = k
	ak = r
	goto s
bT:
	hh = m.Env.PyObject_GetAttr(m, bz, d2)
	a = m.M
	s = hh
	goto bU
bV:
	h = m.Env.PyNumber_Negative(m, N)
	a = m.M
	if h == 0 {
		ag = 0
		ah = aJ
		ai = s
		aj = k
		ak = r
		goto s
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	hi = m.G26
	hj = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[18])))
	if d5 != hi {
		goto bW
	}
	bA = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if bA&1 == 0 {
		goto bX
	}
	hk = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	l = hk
h:
	if l != 0 {
		goto bP
	}
	ag = h
	ah = aJ
	ai = s
	aj = k
	ak = r
	goto s
bY:
	d9 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if d7 != 0 {
		goto bZ
	}
	ea = d9
b0:
	ht = m.Env.PyLong_FromLong(m, ea+-1)
	a = m.M
	l = ht
	goto h
bW:
	hq = m.G10
	if d5 != hq {
		goto b1
	}
	hT = *(*float64)(unsafe.Add(a, uint32(h)+8))
	hr = m.Env.PyFloat_FromDouble(m, base.F64_add(hT, float64(-1)))
	a = m.M
	l = hr
	goto h
bX:
	d7 = bA & 2
	d8 = int32(uint32(bA) >> 3)
	if d8 == 1 {
		goto bY
	}
	if d8 != 2 {
		goto b2
	}
	hQ = int64(*(*uint32)(unsafe.Add(a, uint32(h)+16)))
	hR = int64(*(*uint32)(unsafe.Add(a, uint32(h)+12)))
	ft = hQ<<30 | hR
	if d7 != 0 {
		goto b3
	}
	fu = ft
b4:
	hl = m.Env.PyLong_FromLongLong(m, fu+-1)
	a = m.M
	l = hl
	goto h
b2:
	hm = m.G26
	hn = *(*int32)(unsafe.Add(a, uint32(hm)+48))
	ho = *(*int32)(unsafe.Add(a, uint32(hn)+4))
	hp = m.T0[ho].(func(*base.Module, int32, int32) int32)(m, h, d6)
	a = m.M
	l = hp
	goto h
b3:
	fu = 0 - ft
	goto b4
b1:
	hs = m.Env.PyNumber_Subtract(m, h, d6)
	a = m.M
	l = hs
	goto h
bZ:
	ea = 0 - d9
	goto b0
K:
	bG = N
	aN = f
	bH = b
	bI = d
	bJ = f
	bK = 0
	bL = aJ
	bM = l
	bN = s
	bO = k
	bP = r
	goto S
ax:
	hy = *(*int32)(unsafe.Add(a, uint32(ed)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = hy
	hz = m.G1
	hA = m.G15
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	hC = m.Env.PyErr_Format(m, hB, hz+65850, b)
	a = m.M
	goto K
a5:
	hL = *(*int32)(unsafe.Add(a, uint32(p)))
	aM = eN
	bE = hL
	goto W
}
func Fn3685(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cL, gU, b, cM, ce, cf, cN, cg, cO, ch, gV, gW, cP, gX, cQ, gY int32
	var cR, bp, gZ, ci, g0, cj, cS, ck, cT, g1, cU, g2, cV, bq, g3, g4 int32
	var g5, D, z, cW, k, cX, ad, g6, g7, g8, cY, g9, ha, cZ, c0, c1 int32
	var c2, c3, c4, f, hb, hc, c5, hd, c6, he, hf, ae, hg, c7, hh, cl int32
	var hi, a0, c8, c9, hj, hk, hl, hm, hn, da, aI, db, dc, dd, de, ho int32
	var hp, aJ, df, hq, dg, hr, dh, hs, e, ht, di, hu, dj, hv, hw, A int32
	var hx, cm, dk, dl, dm, dn, hy, hz, hA, hB, d, aK, do, dp, hC, dq int32
	var hD, dr, hE, hF, B, hG, cn, ds, dt, du, dv, hH, hI, hJ, hK, c int32
	var dw, dx, dy, hL, hM, hN, hO, dz, dA, dB, br, hP, hQ, dC, hR, hS int32
	var a1, bs, dD, dE, dF, a2, dG, aL, dH, dI, dJ, dK, co, dL, dM, hT int32
	var dN, hU, dO, hV, hW, x, hX, hY, hZ, h0, dP, dQ, bt, dR, dS, dT int32
	var dU, dV, dW, dX, cp, bu, dY, h1, cq, h2, a3, dZ, d0, h3, h4, h5 int32
	var d1, y, h6, d2, h7, d3, h8, h9, E, d4, d5, cr, ia, d6, ib, d7 int32
	var ic, id, aM, bv, d8, d9, ie, ig, cs, ct, ea, eb, ec, ed, ee, aN int32
	var ef, a4, eg, h, eh, ei, ej, ek, el, em, en, eo, bw, cu, ih, ii int32
	var ij, ep, eq, ik, il, v, er, im, in, es, et, eu, bx, io, ev, ew int32
	var ex, ip, cv, by, bz, bA, ey, bB, g, a5, cw, j, af, l, n, iq int32
	var ir, ez, is, cx, eA, cy, eB, cz, eC, cA, eD, eE, it, iu, iv, eF int32
	var eG, eH, eI, eJ, i, eK, eL, iw, ix, eM, eN, bC, eO, iy, eP, cB int32
	var eQ, eR, a6, iz, iA, iB, iC, eS, eT, eU, iD, iE, iF, bD, eV, cC int32
	var eW, eX, cD, eY, a7, a8, eZ, e0, w, e1, e2, iG, cE, Q, a9, iH int32
	var iI, e3, e4, e5, e6, e7, F, G, e8, e9, fa, fb, fc, iJ, iK, o int32
	var fd, fe, ff, fg, fh, fi, iL, iM, ba, bb, fj, fk, cF, cG, fl, fm int32
	var bE, R, bF, ag, fn, bc, fo, fp, fq, fr, fs, ft, fu, iN, iO, fv int32
	var iP, fw, iQ, fx, iR, iS, cH, fy, fz, fA, fB, cI, iT, fC, fD, iU int32
	var iV, iW, H, I, J, K, L, N, O, P, fE, fF, bG, fG, fH, fI int32
	var fJ, fK, fL, fM, fN, cJ, fO, fP, fQ, fR, fS, fT, aO, bH, bI, bJ int32
	var bK, bL, bM, bN, bO, bP, bQ, bR, bS, fU, fV, fW, fX, fY, fZ, f0 int32
	var f1, f2, f3, f4, f5, f6, f7, ah, ai, aj, ak, al, am, an, ao, ap int32
	var aq, ar, S, T, U, V, W, X, Y, Z, aa, ab, ac, f8, f9, as int32
	var at, au, av, aw, ax, ay, az, aA, aB, ga, gb, gc, gd, ge, gf, gg int32
	var gh, gi, gj, gk, gl, gm, bT, bU, bV, bW, gn, p, q, r, s, t int32
	var u, cK, aP, aQ, aR, aS, aT, aU, aV, aW, aX, gp, bd, be, bf, bg int32
	var bh, bi, bj, bk, bl, bm, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6 int32
	var gq, gr, aC, aD, C, aY, aE, aF, aZ, aG, aH, gs, gt, gu, gv, gw int32
	var gx, gy, gz, gA, gB, gC, gD, gE, gF, b7, gG, gH, b8, gI, gJ, b9 int32
	var gK, gL, gM, ca, iX, iY, iZ, cb, gN, gO, cc, gP, gQ, cd, gR, gS int32
	var gT, bn, bo int32
	var i0, i1 int64
	_, _, _, _, _ = g5, iC, iF, iW, iZ
	cL = 0
	gU = m.G0
	b = gU - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = 0
	cM = m.G1
	i0 = *(*int64)(unsafe.Add(a, uint32(cM)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(cM)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = i1
	if l3 == cL {
		goto H
	}
	ce = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ce < 0 {
		goto m
	}
	if ce == 0 {
		goto H
	}
	switch l2 {
	case 0:
		goto I
	case 1:
		goto J
	case 2:
		goto aG
	default:
	}
aH:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	bq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bq + 54384
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bq + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bq + 27635
	g3 = m.G15
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	g5 = m.Env.PyErr_Format(m, g4, bq+124861, b+48)
	a = m.M
f:
	cc = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if cc == 0 {
		goto n
	}
	gP = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < gP {
		goto n
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = gQ
	if gQ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
n:
	cd = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if cd == 0 {
		goto o
	}
	gR = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < gR {
		goto o
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = gS
	if gS != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
o:
	gT = m.G1
	Fn3457(m, gT+54352, 564, gT+4472)
	a = m.M
	bn = b
	bo = 0
g:
	m.G0 = bn + 144
	return bo
m:
	cb = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if cb == 0 {
		goto f
	}
	gN = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < gN {
		goto f
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = gO
	if gO != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
	goto f
K:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = gM
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	ca = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ca + 54384
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ca + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ca + 27635
	iX = m.G15
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	iZ = m.Env.PyErr_Format(m, iY, ca+124861, b+80)
	a = m.M
	goto m
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+132))
	cW = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cW {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = cW + 1
aI:
	k = *(*int32)(unsafe.Add(a, uint32(b)+128))
	cX = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cX {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = cX + 1
aJ:
	ad = 0
	g6 = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[21])))
	g8 = m.Env.PyObject_HasAttrWithError(m, z, g7)
	a = m.M
	switch g8 + 1 {
	case 0:
		aP = ad
		aQ = ad
		aR = z
		aS = ad
		aT = ad
		aU = D
		aV = 571
		aW = ad
		aX = ad
		goto e
	case 1:
		goto aK
	default:
		f = z
	}
aL:
	hb = m.G5
	if D != hb {
		e = D
		goto i
	}
	hc = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[22])))
	hd = *(*int32)(unsafe.Add(a, uint32(k)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(hd)+72))
	if c6 == 0 {
		goto aM
	}
	he = m.T0[c6].(func(*base.Module, int32, int32) int32)(m, k, c5)
	a = m.M
	ae = he
aN:
	hg = m.G5
	if ae != 0 {
		goto aO
	}
	bT = f
	bU = hg
	bV = 574
	bW = 0
p:
	gn = 0
	p = gn
	q = gn
	r = bT
	s = bU
	t = bV
	u = bW
a:
	cK = 0
	aP = p
	aQ = q
	aR = r
	aS = cK
	aT = cK
	aU = s
	aV = t
	aW = u
	aX = cK
e:
	gp = m.G1
	Fn3457(m, gp+54352, aV, gp+4472)
	a = m.M
	bd = aP
	be = aQ
	bf = b
	bg = aR
	bh = aS
	bi = aT
	bj = aU
	bk = ad
	bl = aW
	bm = aX
q:
	if bl == 0 {
		aC = bd
		aD = be
		C = bf
		aY = bg
		aE = bh
		aF = bi
		aZ = bj
		aG = bk
		aH = bm
		goto r
	}
	bX = bd
	bY = be
	bZ = bf
	b0 = bg
	b1 = bh
	b2 = bi
	b3 = bj
	b4 = bk
	b5 = bl
	b6 = bm
aP:
	gq = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < gq {
		aC = bX
		aD = bY
		C = bZ
		aY = b0
		aE = b1
		aF = b2
		aZ = b3
		aG = b4
		aH = b6
		goto r
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = gr
	if gr != 0 {
		aC = bX
		aD = bY
		C = bZ
		aY = b0
		aE = b1
		aF = b2
		aZ = b3
		aG = b4
		aH = b6
		goto r
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
	aC = bX
	aD = bY
	C = bZ
	aY = b0
	aE = b1
	aF = b2
	aZ = b3
	aG = b4
	aH = b6
r:
	if aC == 0 {
		goto s
	}
	gs = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < gs {
		goto s
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = gt
	if gt != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
s:
	if aD == 0 {
		goto t
	}
	gu = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < gu {
		goto t
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = gv
	if gv != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
t:
	if aE == 0 {
		goto u
	}
	gw = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < gw {
		goto u
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = gx
	if gx != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
u:
	if aF == 0 {
		goto v
	}
	gy = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < gy {
		goto v
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = gz
	if gz != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
v:
	if aH == 0 {
		goto w
	}
	gA = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < gA {
		goto w
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = gB
	if gB != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
w:
	gC = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < gC {
		goto L
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = gD
	if gD != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
L:
	gE = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < gE {
		goto M
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = gF
	if gF != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
M:
	b7 = *(*int32)(unsafe.Add(a, uint32(C)+128))
	if b7 == 0 {
		goto x
	}
	gG = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < gG {
		goto x
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = gH
	if gH != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
x:
	b8 = *(*int32)(unsafe.Add(a, uint32(C)+132))
	if b8 == 0 {
		goto y
	}
	gI = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < gI {
		goto y
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = gJ
	if gJ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
y:
	b9 = *(*int32)(unsafe.Add(a, uint32(C)+136))
	if b9 == 0 {
		bn = C
		bo = aG
		goto g
	}
	gK = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < gK {
		bn = C
		bo = aG
		goto g
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = gL
	if gL != 0 {
		bn = C
		bo = aG
		goto g
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
	bn = C
	bo = aG
	goto g
H:
	if l2 != 2 {
		goto aH
	}
	cj = *(*int32)(unsafe.Add(a, uint32(l1)))
	cS = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < cS {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = cS + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < cT {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = cT + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ck
	g1 = m.G5
	cU = *(*int32)(unsafe.Add(a, uint32(g1)))
	if 1073741823 < cU {
		goto aS
	}
	g2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(g2))) = cU + 1
aS:
	cV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cV
	D = cV
	goto h
I:
	ch = 0
	gV = m.G1
	gW = Fn3584(m, l3, l1+l2<<2, b+112, ch, b+128, l2, ce, gV+54384, ch)
	a = m.M
	if gW < ch {
		goto m
	}
	cP = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if cP != 0 {
		bp = cP
		goto aT
	}
	gX = m.G5
	cQ = *(*int32)(unsafe.Add(a, uint32(gX)))
	if 1073741823 < cQ {
		goto aU
	}
	gY = m.G5
	*(*int32)(unsafe.Add(a, uint32(gY))) = cQ + 1
aU:
	cR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cR
	bp = cR
aT:
	if 1 < uint32(l2) {
		D = bp
		goto h
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(b+128+l2<<2)))
	if gZ == 0 {
		gM = l2
		goto K
	}
	ci = l2 + 1
	if ci == 2 {
		D = bp
		goto h
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(b+128+ci<<2)))
	if g0 == 0 {
		gM = ci
		goto K
	}
	D = bp
	goto h
J:
	cg = *(*int32)(unsafe.Add(a, uint32(l1)))
	cO = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < cO {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = cO + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cg
	goto I
aG:
	cf = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < cN {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = cN + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cf
	goto J
aK:
	cY = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cY {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = cY + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = z
	g9 = m.G1
	ha = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = k
	cZ = 0
	c0 = m.Env.PyObject_VectorcallMethod(m, ha, b+112, int32(-2147483646), cZ)
	a = m.M
	c1 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < c1 {
		goto N
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = c2
	if c2 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
N:
	if c0 == 0 {
		bT = z
		bU = D
		bV = 572
		bW = cZ
		goto p
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < c3 {
		goto O
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = c4
	if c4 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
O:
	f = c0
	goto aL
P:
	m.Env.X_Py_Dealloc(m, gm)
	a = m.M
	aP = ge
	aQ = gf
	aR = f
	aS = gg
	aT = gh
	aU = gi
	aV = gj
	aW = gk
	aX = gl
	goto e
j:
	if aB == 0 {
		goto z
	}
	ga = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ga {
		goto z
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = gb
	if gb != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
z:
	if aA == 0 {
		aP = as
		aQ = at
		aR = f
		aS = au
		aT = av
		aU = aw
		aV = ax
		aW = ay
		aX = az
		goto e
	}
	gc = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < gc {
		aP = as
		aQ = at
		aR = f
		aS = au
		aT = av
		aU = aw
		aV = ax
		aW = ay
		aX = az
		goto e
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = gd
	if gd != 0 {
		aP = as
		aQ = at
		aR = f
		aS = au
		aT = av
		aU = aw
		aV = ax
		aW = ay
		aX = az
		goto e
	}
	ge = as
	gf = at
	gg = au
	gh = av
	gi = aw
	gj = ax
	gk = ay
	gl = az
	gm = aA
	goto P
b:
	f8 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < f8 {
		as = S
		at = T
		au = U
		av = V
		aw = W
		ax = X
		ay = Y
		az = Z
		aA = aa
		aB = ac
		goto j
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = f9
	if f9 != 0 {
		as = S
		at = T
		au = U
		av = V
		aw = W
		ax = X
		ay = Y
		az = Z
		aA = aa
		aB = ac
		goto j
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	as = S
	at = T
	au = U
	av = V
	aw = W
	ax = X
	ay = Y
	az = Z
	aA = aa
	aB = ac
	goto j
c:
	if aq == 0 {
		as = ah
		at = ai
		au = aj
		av = ak
		aw = al
		ax = am
		ay = an
		az = ao
		aA = ap
		aB = ar
		goto j
	}
	S = ah
	T = ai
	U = aj
	V = ak
	W = al
	X = am
	Y = an
	Z = ao
	aa = ap
	ab = aq
	ac = ar
	goto b
Q:
	m.Env.X_Py_Dealloc(m, fX)
	a = m.M
	ah = fW
	ai = fY
	aj = fZ
	ak = f0
	al = f1
	am = f2
	an = f3
	ao = f4
	ap = f5
	aq = f6
	ar = f7
	goto c
R:
	fU = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < fU {
		ah = bH
		ai = bJ
		aj = bK
		ak = bL
		al = bM
		am = bN
		an = bO
		ao = bP
		ap = bQ
		aq = bR
		ar = bS
		goto c
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = fV
	if fV != 0 {
		ah = bH
		ai = bJ
		aj = bK
		ak = bL
		al = bM
		am = bN
		an = bO
		ao = bP
		ap = bQ
		aq = bR
		ar = bS
		goto c
	}
	fW = bH
	fX = bI
	fY = bJ
	fZ = bK
	f0 = bL
	f1 = bM
	f2 = bN
	f3 = bO
	f4 = bP
	f5 = bQ
	f6 = bR
	f7 = bS
	goto Q
S:
	aO = 0
	bH = fO
	bI = fP
	bJ = fQ
	bK = aO
	bL = aO
	bM = fR
	bN = fS
	bO = fT
	bP = aO
	bQ = aO
	bR = aO
	bS = aO
	goto R
T:
	cJ = 0
	fO = cJ
	fP = ae
	fQ = cJ
	fR = fN
	fS = 574
	fT = cJ
	goto S
i:
	ht = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[23])))
	hu = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(hu)+72))
	if dj == 0 {
		goto aY
	}
	hv = m.T0[dj].(func(*base.Module, int32, int32) int32)(m, k, di)
	a = m.M
	A = hv
aZ:
	if A != 0 {
		goto a0
	}
	bT = f
	bU = e
	bV = 575
	bW = 0
	goto p
aM:
	hf = m.Env.PyObject_GetAttr(m, k, c5)
	a = m.M
	ae = hf
	goto aN
aO:
	c7 = m.G1
	hh = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[24])))
	cl = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[25])))
	hi = *(*int32)(unsafe.Add(a, uint32(cl)+12))
	a0 = m.Env.X_PyDict_GetItem_KnownHash(m, hh, cl, hi)
	a = m.M
	if a0 == 0 {
		goto a1
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < c8 {
		aI = a0
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = c8 + 1
	aI = a0
U:
	db = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < db {
		goto V
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dc
	if dc != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
V:
	dd = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dd {
		goto W
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = de
	if de != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
W:
	ho = m.G17
	hp = m.G18
	if ae == aI {
		goto a2
	}
	aJ = ho
a3:
	df = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < df {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = df + 1
a4:
	hq = m.G5
	dg = *(*int32)(unsafe.Add(a, uint32(hq)))
	if 1073741823 < dg {
		e = aJ
		goto i
	}
	hr = m.G5
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(hr))) = dh
	if dh != 0 {
		e = aJ
		goto i
	}
	hs = m.G5
	m.Env.X_Py_Dealloc(m, hs)
	a = m.M
	e = aJ
	goto i
a1:
	c9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c9 == 0 {
		goto a5
	}
	hj = m.G22
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	hl = m.G5
	hm = m.Env.PyErr_GivenExceptionMatches(m, c9, hk)
	a = m.M
	if hm == 0 {
		fN = hl
		goto T
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a5:
	hn = m.G5
	da = Fn3476(m, cl)
	a = m.M
	if da == 0 {
		fN = hn
		goto T
	}
	aI = da
	goto U
a2:
	aJ = hp
	goto a3
aY:
	hw = m.Env.PyObject_GetAttr(m, k, di)
	a = m.M
	A = hw
	goto aZ
a0:
	hx = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[26])))
	dk = *(*int32)(unsafe.Add(a, uint32(A)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+52))
	dm = *(*int32)(unsafe.Add(a, uint32(dk)+56))
	if dm == 0 {
		goto X
	}
	dn = *(*int32)(unsafe.Add(a, uint32(dm)+4))
	if dn == 0 {
		goto X
	}
	hy = m.T0[dn].(func(*base.Module, int32, int32) int32)(m, A, cm)
	a = m.M
	d = hy
Y:
	if d != 0 {
		goto a6
	}
	aK = 0
	H = aK
	I = A
	J = aK
	K = aK
	L = aK
	N = 575
	O = aK
	P = aK
d:
	fE = *(*int32)(unsafe.Add(a, uint32(I)))
	if fE <= 1073741823 {
		goto a7
	}
	ah = H
	ai = J
	aj = K
	ak = L
	al = e
	am = N
	an = d
	ao = O
	ap = 0
	aq = P
	ar = 0
	goto c
X:
	if dl == 0 {
		goto a8
	}
	hz = *(*int32)(unsafe.Add(a, uint32(dl)+12))
	if hz != 0 {
		hA = Fn3597(m, A, cm)
		a = m.M
		d = hA
		goto Y
	}
a8:
	hB = Fn3598(m, A, cm)
	a = m.M
	d = hB
	goto Y
Z:
	p = c
	q = aL
	r = f
	s = e
	t = 583
	u = d
	goto a
aa:
	fM = 0
	S = c
	T = fG
	U = fH
	V = fI
	W = e
	X = fJ
	Y = d
	Z = fK
	aa = fM
	ab = fL
	ac = fM
	goto b
a6:
	do = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < do {
		goto ab
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dp
	if dp != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ab:
	hC = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[23])))
	hD = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(hD)+72))
	if dr == 0 {
		goto a9
	}
	hE = m.T0[dr].(func(*base.Module, int32, int32) int32)(m, f, dq)
	a = m.M
	B = hE
ba:
	if B != 0 {
		goto bb
	}
	bT = f
	bU = e
	bV = 576
	bW = d
	goto p
a9:
	hF = m.Env.PyObject_GetAttr(m, f, dq)
	a = m.M
	B = hF
	goto ba
bb:
	hG = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[26])))
	ds = *(*int32)(unsafe.Add(a, uint32(B)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)+52))
	du = *(*int32)(unsafe.Add(a, uint32(ds)+56))
	if du == 0 {
		goto ac
	}
	dv = *(*int32)(unsafe.Add(a, uint32(du)+4))
	if dv == 0 {
		goto ac
	}
	hH = m.T0[dv].(func(*base.Module, int32, int32) int32)(m, B, cn)
	a = m.M
	c = hH
ad:
	if c != 0 {
		goto bc
	}
	dw = 0
	fO = dw
	fP = B
	fQ = dw
	fR = e
	fS = 576
	fT = d
	goto S
ac:
	if dt == 0 {
		goto bd
	}
	hI = *(*int32)(unsafe.Add(a, uint32(dt)+12))
	if hI != 0 {
		hJ = Fn3597(m, B, cn)
		a = m.M
		c = hJ
		goto ad
	}
bd:
	hK = Fn3598(m, B, cn)
	a = m.M
	c = hK
	goto ad
bc:
	dx = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dx {
		goto ae
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dy
	if dy != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ae:
	hL = m.G18
	if c == hL {
		goto af
	}
	hM = m.G17
	if c == hM {
		goto af
	}
	hN = m.G5
	if c != hN {
		goto be
	}
af:
	hO = m.G18
	dB = base.B2i32(c == hO)
bf:
	if dB != 0 {
		goto bg
	}
	br = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = br
	hP = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = hQ
	dC = 578
	hR = m.G9
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	a1 = Fn3468(m, hS, b+116, -2147483647, br)
	a = m.M
	if a1 == br {
		p = c
		q = br
		r = f
		s = e
		t = dC
		u = d
		goto a
	}
	bs = 0
	Fn3505(m, a1, bs, bs, bs)
	a = m.M
	dD = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < dD {
		p = c
		q = bs
		r = f
		s = e
		t = dC
		u = d
		goto a
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = dE
	dF = 578
	a2 = 0
	if dE != 0 {
		p = c
		q = a2
		r = f
		s = e
		t = dF
		u = d
		goto a
	}
	ge = c
	gf = a2
	gg = a2
	gh = a2
	gi = e
	gj = dF
	gk = d
	gl = a2
	gm = a1
	goto P
be:
	dz = 0
	dA = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if dz <= dA {
		dB = dA
		goto bf
	}
	p = c
	q = dz
	r = f
	s = e
	t = 577
	u = d
	goto a
bg:
	dG = 579
	aL = 0
	dH = m.Env.PyObject_Size(m, d)
	a = m.M
	if dH == -1 {
		p = c
		q = aL
		r = f
		s = e
		t = dG
		u = d
		goto a
	}
	dI = m.Env.PyObject_Size(m, c)
	a = m.M
	if dI == -1 {
		p = c
		q = aL
		r = f
		s = e
		t = dG
		u = d
		goto a
	}
	if dI <= dH {
		goto bh
	}
	dJ = m.G17
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if dK < 1073741824 {
		dW = dK
		goto ag
	}
	cp = dJ
ah:
	bu = 0
	bX = c
	bY = bu
	bZ = b
	b0 = f
	b1 = bu
	b2 = bu
	b3 = e
	b4 = cp
	b5 = d
	b6 = bu
	goto aP
ai:
	dY = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[24])))
	cq = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[28])))
	h2 = *(*int32)(unsafe.Add(a, uint32(cq)+12))
	a3 = m.Env.X_PyDict_GetItem_KnownHash(m, h1, cq, h2)
	a = m.M
	if a3 == 0 {
		goto bi
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < dZ {
		y = a3
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = dZ + 1
	y = a3
aj:
	h6 = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[22])))
	h7 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	d3 = *(*int32)(unsafe.Add(a, uint32(h7)+72))
	if d3 == 0 {
		goto bj
	}
	h8 = m.T0[d3].(func(*base.Module, int32, int32) int32)(m, k, d2)
	a = m.M
	E = h8
bk:
	d4 = 583
	d5 = 0
	if E != 0 {
		goto bl
	}
	cr = 0
	fG = d5
	fH = cr
	fI = cr
	fJ = d4
	fK = cr
	fL = y
	goto aa
ag:
	dX = m.G17
	*(*int32)(unsafe.Add(a, uint32(dX))) = dW + 1
	cp = dX
	goto ah
bh:
	co = 581
	dL = m.Env.PyObject_Size(m, d)
	a = m.M
	if dL == -1 {
		p = c
		q = aL
		r = f
		s = e
		t = co
		u = d
		goto a
	}
	dM = m.Env.PyObject_Size(m, c)
	a = m.M
	if dM == -1 {
		p = c
		q = aL
		r = f
		s = e
		t = co
		u = d
		goto a
	}
	if dL <= dM {
		goto ai
	}
	hT = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[29])))
	hU = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dO = *(*int32)(unsafe.Add(a, uint32(hU)+72))
	if dO == 0 {
		goto bm
	}
	hV = m.T0[dO].(func(*base.Module, int32, int32) int32)(m, f, dN)
	a = m.M
	x = hV
bn:
	if x == 0 {
		p = c
		q = aL
		r = f
		s = e
		t = co
		u = d
		goto a
	}
	hX = m.G18
	if x == hX {
		goto ak
	}
	hY = m.G17
	if x == hY {
		goto ak
	}
	hZ = m.G5
	if x != hZ {
		goto bo
	}
ak:
	h0 = m.G18
	dR = base.B2i32(x == h0)
bp:
	dS = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dS {
		goto al
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dT
	if dT != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
al:
	if dR == 0 {
		goto ai
	}
	dU = m.G17
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741824 <= dV {
		cp = dU
		goto ah
	}
	dW = dV
	goto ag
bm:
	hW = m.Env.PyObject_GetAttr(m, f, dN)
	a = m.M
	x = hW
	goto bn
bo:
	dP = 0
	dQ = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	if dP <= dQ {
		dR = dQ
		goto bp
	}
	bt = 0
	H = c
	I = x
	J = bt
	K = bt
	L = bt
	N = 581
	O = bt
	P = dP
	goto d
bi:
	d0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d0 == 0 {
		goto bq
	}
	h3 = m.G22
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	h5 = m.Env.PyErr_GivenExceptionMatches(m, d0, h4)
	a = m.M
	if h5 == 0 {
		goto Z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bq:
	d1 = Fn3476(m, cq)
	a = m.M
	if d1 == 0 {
		goto Z
	}
	y = d1
	goto aj
bj:
	h9 = m.Env.PyObject_GetAttr(m, k, d2)
	a = m.M
	E = h9
	goto bk
bl:
	ia = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[30])))
	ib = *(*int32)(unsafe.Add(a, uint32(E)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(ib)+72))
	if d7 == 0 {
		goto br
	}
	ic = m.T0[d7].(func(*base.Module, int32, int32) int32)(m, E, d6)
	a = m.M
	aM = ic
bs:
	if aM != 0 {
		goto bt
	}
	bv = 0
	S = c
	T = d5
	U = bv
	V = bv
	W = e
	X = d4
	Y = d
	Z = bv
	aa = bv
	ab = y
	ac = E
	goto b
br:
	id = m.Env.PyObject_GetAttr(m, E, d6)
	a = m.M
	aM = id
	goto bs
bt:
	d8 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < d8 {
		goto am
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = d9
	if d9 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
am:
	ie = *(*int32)(unsafe.Add(a, uint32(y)+4))
	ig = m.G12
	if ie == ig {
		goto bu
	}
	ee = b + 116
	aN = 0
	ef = -2147483646
	a4 = y
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aN
	eg = 0
	h = Fn3468(m, a4, ee, ef, eg)
	a = m.M
	if aN == eg {
		goto A
	}
	eh = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < eh {
		goto A
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = ei
	if ei != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
A:
	ej = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < ej {
		goto an
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = ek
	if ek != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
an:
	el = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < el {
		goto ao
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = em
	if em != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
ao:
	if h != 0 {
		goto bw
	}
	p = c
	q = 0
	r = f
	s = e
	t = 583
	u = d
	goto a
bu:
	cs = *(*int32)(unsafe.Add(a, uint32(y)+8))
	ct = *(*int32)(unsafe.Add(a, uint32(y)+12))
	ea = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < ea {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = ea + 1
bx:
	eb = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < eb {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = eb + 1
by:
	ec = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ec {
		goto ap
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ed
	if ed != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ap:
	ee = b + 112
	aN = ct
	ef = 3
	a4 = cs
	goto bv
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	en = b + 116
	eo = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[31])))
	cu = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	ih = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[32])))
	if cu != ih {
		goto bz
	}
	ep = 24
bA:
	eq = *(*int32)(unsafe.Add(a, uint32(bw+ep)))
	if eq == 0 {
		goto aq
	}
	ik = m.T0[eq].(func(*base.Module, int32, int32, int32, int32) int32)(m, bw, en, -2147483646, 0)
	a = m.M
	v = ik
bB:
	if v != 0 {
		goto bC
	}
	p = c
	q = h
	r = f
	s = e
	t = 584
	u = d
	goto a
aq:
	il = m.Env.PyObject_VectorcallDict(m, bw, en, int32(-2147483646), int32(0))
	a = m.M
	v = il
	goto bB
bz:
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(cu)+85)))
	if ii&8 == 0 {
		goto aq
	}
	ij = *(*int32)(unsafe.Add(a, uint32(cu)+28))
	ep = ij
	goto bA
bC:
	er = *(*int32)(unsafe.Add(a, uint32(v)+4))
	im = m.G14
	if er == im {
		goto bD
	}
	in = m.G13
	if er != in {
		goto bE
	}
bD:
	es = *(*int32)(unsafe.Add(a, uint32(v)))
	if es <= 1073741823 {
		goto bF
	}
	bB = 0
	g = v
	a5 = 0
B:
	cw = 0
	j = cw
	af = bB
	l = cw
	n = cw
bG:
	if a5 != 0 {
		goto bH
	}
	iq = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ir = m.G14
	ez = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if iq != ir {
		goto bI
	}
	if ez <= af {
		goto k
	}
	is = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cx = *(*int32)(unsafe.Add(a, uint32(is+af<<2)))
	eA = *(*int32)(unsafe.Add(a, uint32(cx)))
	if eA < 1073741824 {
		cz = cx
		eC = eA
		goto ar
	}
	cA = cx
as:
	i = cA
	eK = af + 1
bJ:
	eL = *(*int32)(unsafe.Add(a, uint32(i)+4))
	iw = m.G13
	if eL == iw {
		goto bK
	}
	ix = m.G14
	if eL != ix {
		goto bL
	}
	eM = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if eM != 2 {
		a6 = eM
		goto at
	}
	eN = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(eN)))
	eO = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < eO {
		eP = eN
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = eO + 1
	iy = *(*int32)(unsafe.Add(a, uint32(i)+12))
	eP = iy
bM:
	cB = *(*int32)(unsafe.Add(a, uint32(eP)+4))
	eQ = *(*int32)(unsafe.Add(a, uint32(cB)))
	if eQ <= 1073741823 {
		eX = eQ
		cD = cB
		eY = bC
		goto au
	}
	a7 = cB
	a8 = bC
av:
	eZ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eZ {
		F = a7
		G = a8
		goto l
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = e0
	if e0 == 0 {
		e5 = i
		e6 = a7
		e7 = a8
		goto aw
	}
	F = a7
	G = a8
l:
	if n == 0 {
		goto C
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < e8 {
		goto C
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = e9
	if e9 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
C:
	if l == 0 {
		goto D
	}
	fa = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fa {
		goto D
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fb
	if fb != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
D:
	fc = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fc {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = fc + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = F
	iJ = m.G1
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = h
	o = m.Env.PyObject_VectorcallMethod(m, iK, b+112, int32(-2147483646), int32(0))
	a = m.M
	fd = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fd {
		goto ax
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fe
	if fe != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ax:
	if o != 0 {
		goto bO
	}
	ff = 0
	S = c
	T = h
	U = G
	V = F
	W = e
	X = 585
	Y = d
	Z = j
	aa = ff
	ab = g
	ac = ff
	goto b
ay:
	if 1073741823 < cv {
		bB = by
		g = bz
		a5 = bA
		goto B
	}
	ey = cv + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ey
	if ey != 0 {
		bB = by
		g = bz
		a5 = bA
		goto B
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	bB = by
	g = bz
	a5 = bA
	goto B
bE:
	bx = m.Env.PyObject_GetIter(m, v)
	a = m.M
	if bx != 0 {
		goto bP
	}
	ew = 0
bQ:
	ex = 0
	H = c
	I = v
	J = h
	K = ex
	L = ex
	N = 584
	O = 0
	P = ew
	goto d
bF:
	et = es + 1
	*(*int32)(unsafe.Add(a, uint32(v))) = et
	eu = 0
	cv = et
	by = eu
	bz = v
	bA = eu
	goto ay
bR:
	ip = *(*int32)(unsafe.Add(a, uint32(v)))
	cv = ip
	by = -1
	bz = bx
	bA = ev
	goto ay
bP:
	io = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(io)+112))
	if ev != 0 {
		goto bR
	}
	ew = bx
	goto bQ
az:
	fz = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fz {
		goto aA
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fA
	if fA != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aA:
	fB = 584
	cI = 0
	iT = Fn3653(m)
	a = m.M
	if iT == cI {
		goto bS
	}
	S = c
	T = h
	U = n
	V = l
	W = e
	X = fB
	Y = d
	Z = j
	aa = Q
	ab = g
	ac = cI
	goto b
bT:
	iO = m.G17
	fv = *(*int32)(unsafe.Add(a, uint32(iO)))
	if 1073741823 < fv {
		goto bU
	}
	iP = m.G17
	*(*int32)(unsafe.Add(a, uint32(iP))) = fv + 1
bU:
	fw = *(*int32)(unsafe.Add(a, uint32(g)))
	iQ = m.G17
	if 1073741823 < fw {
		cH = iQ
		goto aB
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fx
	iR = m.G17
	if fx != 0 {
		cH = iR
		goto aB
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	iS = m.G17
	cH = iS
aB:
	bd = c
	be = h
	bf = b
	bg = f
	bh = G
	bi = F
	bj = e
	bk = cH
	bl = d
	bm = o
	goto q
k:
	eF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eF {
		goto aC
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eG
	if eG != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aC:
	eH = m.G18
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < eI {
		bd = c
		be = h
		bf = b
		bg = f
		bh = n
		bi = l
		bj = e
		bk = eH
		bl = d
		bm = j
		goto q
	}
	eJ = m.G18
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eI + 1
	bd = c
	be = h
	bf = b
	bg = f
	bh = n
	bi = l
	bj = e
	bk = eJ
	bl = d
	bm = j
	goto q
bH:
	eD = m.T0[a5].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if eD != 0 {
		i = eD
		eK = af
		goto bJ
	}
	eE = m.Env.PyErr_Occurred(m)
	a = m.M
	if eE == 0 {
		goto k
	}
	it = m.G25
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	iv = Fn3495(m, eE, iu)
	a = m.M
	if iv != 0 {
		goto bV
	}
	fG = h
	fH = n
	fI = l
	fJ = 584
	fK = j
	fL = g
	goto aa
ar:
	*(*int32)(unsafe.Add(a, uint32(cz))) = eC + 1
	cA = cz
	goto as
bI:
	if ez <= af {
		goto k
	}
	cy = *(*int32)(unsafe.Add(a, uint32(g+16+af<<2)))
	eB = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < eB {
		cA = cy
		goto as
	}
	cz = cy
	eC = eB
	goto ar
bV:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
aw:
	m.Env.X_Py_Dealloc(m, e5)
	a = m.M
	F = e6
	G = e7
	goto l
bL:
	w = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if w != 0 {
		goto bW
	}
	H = c
	I = i
	J = h
	K = n
	L = l
	N = 584
	O = j
	P = g
	goto d
au:
	*(*int32)(unsafe.Add(a, uint32(cD))) = eX + 1
	a7 = cD
	a8 = eY
	goto av
bX:
	bD = *(*int32)(unsafe.Add(a, uint32(i)+16))
	eV = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < eV {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = eV + 1
bY:
	cC = *(*int32)(unsafe.Add(a, uint32(i)+20))
	eW = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741824 <= eW {
		a7 = cC
		a8 = bD
		goto av
	}
	eX = eW
	cD = cC
	eY = bD
	goto au
at:
	if a6 < 3 {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	iz = m.G1
	iA = m.G9
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	iC = m.Env.PyErr_Format(m, iB, iz+124945, b)
	a = m.M
	H = c
	I = i
	J = h
	K = n
	L = l
	N = 584
	O = j
	P = g
	goto d
bK:
	eR = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if eR == 2 {
		goto bX
	}
	a6 = eR
	goto at
bZ:
	eS = 584
	if a6 < 0 {
		H = c
		I = i
		J = h
		K = n
		L = l
		N = eS
		O = j
		P = g
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a6
	eT = m.G1
	if a6 == 1 {
		goto b0
	}
	eU = 27635
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eT + eU
	iD = m.G9
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	iF = m.Env.PyErr_Format(m, iE, eT+53039, b+16)
	a = m.M
	H = c
	I = i
	J = h
	K = n
	L = l
	N = eS
	O = j
	P = g
	goto d
b0:
	eU = 125320
	goto b1
bW:
	e1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < e1 {
		goto aD
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = e2
	if e2 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aD:
	iG = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(iG)+112))
	Q = m.T0[cE].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	if Q == 0 {
		fy = 0
		goto az
	}
	a9 = m.T0[cE].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	if a9 == 0 {
		fy = 1
		goto az
	}
	iH = m.T0[cE].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	iI = Fn3652(m, iH, 2)
	a = m.M
	if !(0 <= iI) {
		bH = c
		bI = a9
		bJ = h
		bK = n
		bL = l
		bM = e
		bN = 584
		bO = d
		bP = j
		bQ = Q
		bR = g
		bS = w
		goto R
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < e3 {
		F = a9
		G = Q
		goto l
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = e4
	if e4 != 0 {
		F = a9
		G = Q
		goto l
	}
	e5 = w
	e6 = a9
	e7 = Q
	goto aw
bO:
	if j == 0 {
		goto E
	}
	fg = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fg {
		goto E
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fh
	if fh != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
E:
	fi = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fi {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = fi + 1
b2:
	iL = *(*int32)(unsafe.Add(a, uint32(o)+4))
	iM = m.G12
	if iL == iM {
		goto b3
	}
	bE = -2147483647
	R = 0
	bF = b + 116
	ag = o
F:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = R
	fn = 0
	bc = Fn3468(m, ag, bF, bE, fn)
	a = m.M
	if R == fn {
		goto G
	}
	fo = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fo {
		goto G
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fp
	if fp != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
G:
	fq = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < fq {
		goto aE
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = fr
	if fr != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aE:
	if bc != 0 {
		goto b4
	}
	fs = 0
	ah = c
	ai = h
	aj = G
	ak = F
	al = e
	am = 586
	an = d
	ao = o
	ap = fs
	aq = g
	ar = fs
	goto c
b3:
	ba = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(o)+12))
	fj = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < fj {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = fj + 1
b5:
	fk = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < fk {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = fk + 1
b6:
	cF = 2
	cG = b + 112
	fl = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fl {
		bE = cF
		R = bb
		bF = cG
		ag = ba
		goto F
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fm
	if fm != 0 {
		bE = cF
		R = bb
		bF = cG
		ag = ba
		goto F
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	bE = cF
	R = bb
	bF = cG
	ag = ba
	goto F
b4:
	ft = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < ft {
		goto aF
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = fu
	if fu != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
aF:
	iN = m.G5
	if bc != iN {
		j = o
		af = eK
		l = F
		n = G
		goto bG
	}
	goto bT
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fy
	fC = m.G1
	if Q != 0 {
		goto b7
	}
	fD = 27635
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fC + fD
	iU = m.G9
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	iW = m.Env.PyErr_Format(m, iV, fC+53039, b+32)
	a = m.M
	S = c
	T = h
	U = n
	V = l
	W = e
	X = fB
	Y = d
	Z = j
	aa = Q
	ab = g
	ac = cI
	goto b
b7:
	fD = 125320
	goto b8
a7:
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fF
	bG = 0
	if fF != 0 {
		ah = H
		ai = J
		aj = K
		ak = L
		al = e
		am = N
		an = d
		ao = O
		ap = bG
		aq = P
		ar = bG
		goto c
	}
	fW = H
	fX = I
	fY = J
	fZ = K
	f0 = L
	f1 = e
	f2 = N
	f3 = d
	f4 = O
	f5 = bG
	f6 = P
	f7 = bG
	goto Q
}
func Fn3688(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fe, b, bF, ff, aR, aS, bG, aT, fg, fh, bH, fi, bI, fj, bJ, aU int32
	var fk, aj, fl, fm, fn, ak, bK, bL, aV, bM, fo, bN, fp, bO, x, c int32
	var al, fq, bP, fr, bQ, fs, am, ft, fu, fv, an, bR, bS, bT, fw, j int32
	var fx, fy, fz, fA, bU, bV, bW, bX, bY, fB, bZ, fC, b0, fD, fE, g int32
	var aW, b1, fF, y, b2, fG, fH, aX, b3, b4, b5, b6, b7, b8, b9, fI int32
	var fJ, fK, fL, ca, cb, fM, ao, fN, cc, fO, fP, k, fQ, fR, fS, fT int32
	var cd, fU, ce, fV, fW, l, cf, fX, fY, fZ, f0, cg, ch, ci, cj, ap int32
	var f1, aY, B, f2, ck, aZ, cl, a0, cm, f3, S, s, t, cn, co, f4 int32
	var a1, f5, ab, cp, cq, f6, f7, f8, a2, C, f9, cr, ga, cs, gb, gc int32
	var n, ct, cu, gd, cv, ge, cw, gf, gg, D, gh, gi, T, U, cx, cy int32
	var a3, a4, cz, cA, z, E, aq, ar, cB, F, cC, cD, cE, cF, cG, cH int32
	var cI, gj, cJ, gk, cK, gl, gm, cL, cM, cN, cO, cP, cQ, cR, cS, cT int32
	var cU, gn, cV, gp, cW, gq, ac, as, cX, cY, r, cZ, at, c0, c1, c2 int32
	var c3, c4, a5, au, c5, c6, c7, c8, gr, e, gs, G, gt, o, gu, gv int32
	var gw, ad, a6, a7, c9, da, a8, a9, db, ba, gx, bb, dc, gy, dd, bc int32
	var de, bd, be, df, dg, bf, dh, gz, h, av, gA, gB, di, aw, gC, bg int32
	var gD, ae, dj, dk, gE, gF, gG, bh, gH, bi, V, gI, dl, gJ, dm, gK int32
	var gL, dn, do, dp, bj, gM, gN, gO, gP, dq, dr, H, ds, ax, dt, du int32
	var dv, dw, dx, dy, dz, dA, dB, ay, gQ, bk, I, gR, dC, bl, dD, bm int32
	var dE, gS, W, u, v, dF, dG, gT, bn, gU, af, dH, dI, gV, gW, gX int32
	var dJ, bo, J, gY, dK, gZ, dL, g0, g1, p, dM, dN, g2, dO, g3, dP int32
	var g4, g5, K, g6, g7, X, Y, dQ, dR, bp, bq, dS, dT, A, L, az int32
	var aA, dU, N, dV, dW, dX, dY, dZ, d0, br, g8, d1, g9, d2, ha, hb int32
	var d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, hc, ee, hd, ef, he int32
	var hf, aB, w, aC, eg, eh, ei, ej, ek, el, aD, em, en, bs, aE, eo int32
	var ep, eq, er, hg, f, hh, O, hi, q, hj, hk, hl, ag, bt, bu, es int32
	var et, bv, bw, eu, bx, hm, by, ev, hn, ew, bz, ex, bA, bB, ey, ez int32
	var bC, eA, ho, i, aF, hp, hq, eB, aG, hr, bD, hs, ah, eC, eD, ht int32
	var hu, hv, bE, Z, hw, eE, hx, eF, hy, hz, eG, eH, eI, eJ, eK, aa int32
	var aH, aI, hA, hB, aJ, eL, eM, eN, eO, eP, eQ, eR, eS, eT, P, eU int32
	var aK, eV, eW, eX, eY, eZ, e0, d, aL, e1, e2, Q, aM, e3, e4, aN int32
	var e5, e6, aO, e7, e8, e9, R, aP, fa, fb, aQ, fc, fd, ai int32
	var hC int64
	_, _, _ = fn, fv, hB
	fe = m.G0
	b = fe - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	bF = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ff
	hC = *(*int64)(unsafe.Add(a, uint32(bF)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = hC
	if l3 == 0 {
		goto V
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aR < 0 {
		goto n
	}
	if aR == 0 {
		goto V
	}
	switch l2 {
	case 0:
		goto W
	case 1:
		goto aD
	default:
	}
aE:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	am = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = am + 13352
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = am + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = am + 125320
	ft = m.G15
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	fv = m.Env.PyErr_Format(m, fu, am+124861, b)
	a = m.M
h:
	an = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if an == 0 {
		goto o
	}
	bR = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bR {
		goto o
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = bS
	if bS != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
o:
	bT = m.G1
	Fn3457(m, bT+13338, 634, bT+4472)
	a = m.M
	ai = 0
i:
	m.G0 = b + 96
	return ai
X:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = j
	if j != 0 {
		goto aF
	}
	Q = 636
e:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aM == 0 {
		goto p
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < e3 {
		goto p
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = e4
	if e4 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
p:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aN == 0 {
		goto q
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < e5 {
		goto q
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = e6
	if e6 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
q:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aO == 0 {
		goto r
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < e7 {
		goto r
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = e8
	if e8 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
r:
	e9 = m.G1
	Fn3457(m, e9+13338, Q, e9+4472)
	a = m.M
	R = 0
s:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aP == 0 {
		goto t
	}
	fa = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < fa {
		goto t
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = fb
	if fb != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
t:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aQ == 0 {
		ai = R
		goto i
	}
	fc = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fc {
		ai = R
		goto i
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fd
	if fd != 0 {
		ai = R
		goto i
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	ai = R
	goto i
aG:
	fw = m.Env.PyObject_GetAttr(m, c, bP)
	a = m.M
	j = fw
	goto X
u:
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = al
	fq = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[36])))
	fr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(fr)+72))
	if bQ == al {
		goto aG
	}
	fs = m.T0[bQ].(func(*base.Module, int32, int32) int32)(m, c, bP)
	a = m.M
	j = fs
	goto X
V:
	if l2 != 1 {
		goto aE
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l1)))
	bM = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bM {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bM + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aV
	fo = m.G18
	bN = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < bN {
		goto aI
	}
	fp = m.G18
	*(*int32)(unsafe.Add(a, uint32(fp))) = bN + 1
aI:
	bO = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bO
	x = bO
	goto u
n:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ak == 0 {
		goto h
	}
	bK = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bK {
		goto h
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = bL
	if bL != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	goto h
W:
	aT = 0
	fg = m.G1
	fh = Fn3584(m, l3, l1+l2<<2, b+56, aT, b+72, l2, aR, fg+13352, aT)
	a = m.M
	if fh < aT {
		goto n
	}
	bH = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bH != 0 {
		aU = bH
		goto aJ
	}
	fi = m.G18
	bI = *(*int32)(unsafe.Add(a, uint32(fi)))
	if 1073741823 < bI {
		goto aK
	}
	fj = m.G18
	*(*int32)(unsafe.Add(a, uint32(fj))) = bI + 1
aK:
	bJ = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bJ
	aU = bJ
aJ:
	if l2 != 0 {
		x = aU
		goto u
	}
	fk = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if fk != 0 {
		x = aU
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aj + 13352
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aj + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aj + 125320
	fl = m.G15
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	fn = m.Env.PyErr_Format(m, fm, aj+124861, b+32)
	a = m.M
	goto n
aD:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)))
	bG = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < bG {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = bG + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aS
	goto W
aF:
	fx = m.G18
	if j == fx {
		goto Y
	}
	fy = m.G17
	if j == fy {
		goto Y
	}
	fz = m.G5
	if j != fz {
		goto aM
	}
Y:
	fA = m.G18
	bV = base.B2i32(j == fA)
aN:
	bW = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bW {
		goto Z
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bX
	if bX != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
Z:
	bY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bY
	if bV == bY {
		goto aO
	}
	fB = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[36])))
	fC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(fC)+72))
	if b0 == 0 {
		goto aP
	}
	fD = m.T0[b0].(func(*base.Module, int32, int32) int32)(m, c, bZ)
	a = m.M
	g = fD
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	aW = 637
	if g == 0 {
		d = aW
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g
	b1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b1 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = b1 + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	fF = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
	if y == 0 {
		d = aW
		goto a
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b2 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = b2 + 1
aS:
	fG = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[38])))
	aX = m.Env.PyObject_VectorcallMethod(m, fH, b+56, int32(-2147483647), y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aX
	b3 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b3 {
		goto aa
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b4
	if b4 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	b5 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b5 {
		goto ab
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = b6
	if b6 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	b7 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b7 {
		goto ac
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b8
	if b8 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ac:
	b9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b9
	if aX == b9 {
		d = aW
		goto a
	}
	R = aX
	goto s
a:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aL == 0 {
		Q = d
		goto e
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < e1 {
		Q = d
		goto e
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = e2
	if e2 != 0 {
		Q = d
		goto e
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	Q = d
	goto e
aM:
	bU = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if 0 <= bU {
		bV = bU
		goto aN
	}
	d = 636
	goto a
aO:
	fI = m.G18
	if x == fI {
		goto ad
	}
	fJ = m.G17
	if x == fJ {
		goto ad
	}
	fK = m.G5
	if x != fK {
		goto aT
	}
ad:
	fL = m.G18
	cb = base.B2i32(x == fL)
aU:
	fM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(fM)+72))
	if cb == 0 {
		goto aV
	}
	fN = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[39])))
	if ao == 0 {
		goto aW
	}
	fO = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, c, cc)
	a = m.M
	k = fO
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = k
	if k != 0 {
		goto aY
	}
	Q = 639
	goto e
aP:
	fE = m.Env.PyObject_GetAttr(m, c, bZ)
	a = m.M
	g = fE
	goto aQ
aT:
	ca = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	if 0 <= ca {
		cb = ca
		goto aU
	}
	d = 638
	goto a
ae:
	dA = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dA {
		goto af
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dB
	if dB != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	if dz != 0 {
		goto f
	}
	ay = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	gQ = *(*int32)(unsafe.Add(a, uint32(ay)+92))
	bk = gQ
aZ:
	I = *(*int32)(unsafe.Add(a, uint32(bk)))
	if I == 0 {
		goto a0
	}
	gR = m.G5
	if I != gR {
		goto a1
	}
a0:
	dC = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	if dC != 0 {
		bk = dC
		goto aZ
	}
	bl = 0
	W = bl
	u = bl
	v = bl
a2:
	dF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dF
	dG = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[24])))
	bn = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[40])))
	gU = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, gT, bn, gU)
	a = m.M
	if af == dF {
		goto a3
	}
	dH = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dH {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = dH + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = af
	J = af
a5:
	gY = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[38])))
	gZ = *(*int32)(unsafe.Add(a, uint32(J)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(gZ)+72))
	if dL == 0 {
		goto a6
	}
	g0 = m.T0[dL].(func(*base.Module, int32, int32) int32)(m, J, dK)
	a = m.M
	p = g0
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = p
	if p != 0 {
		goto a8
	}
	w = 0
g:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aC == 0 {
		goto v
	}
	eg = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < eg {
		goto v
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = eh
	if eh != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
v:
	ei = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ei
	if w == ei {
		goto w
	}
	ej = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ej {
		goto w
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ek
	if ek != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
w:
	el = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = el
	aD = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aD == el {
		goto x
	}
	em = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < em {
		goto x
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = en
	if en != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
x:
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bs
	aE = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aE == bs {
		goto y
	}
	eo = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < eo {
		goto y
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = ep
	if ep != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
y:
	eq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(ay)+88))
	if er == eq {
		f = bs
		goto a9
	}
	hg = *(*int32)(unsafe.Add(a, uint32(er)+4))
	f = hg
a9:
	hh = m.G42
	O = *(*int32)(unsafe.Add(a, uint32(hh)))
	hi = m.G9
	if f == O {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(hi)))
	if f == q {
		goto j
	}
	hj = *(*int32)(unsafe.Add(a, uint32(f)+4))
	hk = *(*int32)(unsafe.Add(a, uint32(hj)+84))
	if -1 < hk {
		goto ag
	}
	hl = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if hl&64 == 0 {
		goto ag
	}
	if O == 0 {
		goto ba
	}
	ag = 1
	if f == O {
		i = ag
		goto b
	}
	if f == q {
		i = ag
		goto b
	}
	bt = *(*int32)(unsafe.Add(a, uint32(f)+172))
	if bt != 0 {
		goto bb
	}
	bu = f
bc:
	if bu == 0 {
		goto bd
	}
	es = *(*int32)(unsafe.Add(a, uint32(bu)+128))
	if es != O {
		bu = es
		goto bc
	}
	i = ag
b:
	aF = i
z:
	eB = aF
be:
	if eB != 0 {
		goto j
	}
	P = 641
A:
	eU = *(*int32)(unsafe.Add(a, uint32(ay)+92))
	aK = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = W
	if aK == 0 {
		goto B
	}
	eV = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eV {
		goto B
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = eW
	if eW != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
B:
	if v == 0 {
		goto C
	}
	eX = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eX {
		goto C
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eY
	if eY != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
C:
	if u == 0 {
		d = P
		goto a
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eZ {
		d = P
		goto a
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = e0
	if e0 != 0 {
		d = P
		goto a
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	d = P
	goto a
aV:
	fU = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[41])))
	if ao == 0 {
		goto bf
	}
	fV = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, c, ce)
	a = m.M
	l = fV
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l
	cf = 647
	if l == 0 {
		d = cf
		goto a
	}
	fX = m.G18
	if l == fX {
		goto ah
	}
	fY = m.G17
	if l == fY {
		goto ah
	}
	fZ = m.G5
	if l != fZ {
		goto bh
	}
ah:
	f0 = m.G18
	ch = base.B2i32(l == f0)
bi:
	ci = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ci {
		goto ai
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cj
	if cj != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	if ch != 0 {
		goto k
	}
	ap = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	f1 = *(*int32)(unsafe.Add(a, uint32(ap)+92))
	aY = f1
bj:
	B = *(*int32)(unsafe.Add(a, uint32(aY)))
	if B == 0 {
		goto bk
	}
	f2 = m.G5
	if B != f2 {
		goto bl
	}
bk:
	ck = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	if ck != 0 {
		aY = ck
		goto bj
	}
	aZ = 0
	S = aZ
	s = aZ
	t = aZ
bm:
	cn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cn
	co = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[24])))
	a1 = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[40])))
	f5 = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, f4, a1, f5)
	a = m.M
	if ab == cn {
		goto bn
	}
	cp = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cp {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = cp + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ab
	C = ab
bp:
	f9 = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[42])))
	ga = *(*int32)(unsafe.Add(a, uint32(C)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(ga)+72))
	if cs == 0 {
		goto bq
	}
	gb = m.T0[cs].(func(*base.Module, int32, int32) int32)(m, C, cr)
	a = m.M
	n = gb
br:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = n
	if n == 0 {
		goto D
	}
	ct = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ct {
		goto aj
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cu
	if cu != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aj:
	gd = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[13])))
	ge = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(ge)+72))
	if cw == 0 {
		goto bs
	}
	gf = m.T0[cw].(func(*base.Module, int32, int32) int32)(m, c, cv)
	a = m.M
	D = gf
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = D
	if D == 0 {
		r = n
		goto d
	}
	gh = *(*int32)(unsafe.Add(a, uint32(n)+4))
	gi = m.G12
	if gh == gi {
		goto bu
	}
	z = 0
	E = n
	aq = b + 60
	ar = -2147483647
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = z
	cB = 0
	F = Fn3468(m, E, aq, ar, cB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = F
	if z == cB {
		goto F
	}
	cC = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cC {
		goto F
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cD
	if cD != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
F:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	cE = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cE {
		goto ak
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cF
	if cF != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	cG = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cG {
		goto al
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cH
	if cH != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
al:
	cI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cI
	if F == cI {
		goto D
	}
	gj = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[41])))
	gk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(gk)+76))
	if cK == 0 {
		goto bv
	}
	gl = m.T0[cK].(func(*base.Module, int32, int32, int32) int32)(m, c, cJ, F)
	a = m.M
	cL = gl
bw:
	if cL < 0 {
		goto D
	}
	cM = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cM {
		goto am
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cN
	if cN != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
am:
	cO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cO
	if s == cO {
		goto G
	}
	cP = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cP {
		goto G
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cQ
	if cQ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
G:
	if S == 0 {
		goto H
	}
	cR = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cR {
		goto H
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cS
	if cS != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
H:
	if t == 0 {
		goto k
	}
	cT = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cT {
		goto k
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cU
	if cU != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
k:
	gn = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[41])))
	gp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(gp)+72))
	if cW == 0 {
		goto bx
	}
	gq = m.T0[cW].(func(*base.Module, int32, int32) int32)(m, c, cV)
	a = m.M
	bi = gq
by:
	if bi != 0 {
		R = bi
		goto s
	}
	Q = 653
	goto e
aW:
	fP = m.Env.PyObject_GetAttr(m, c, cc)
	a = m.M
	k = fP
	goto aX
aY:
	fQ = m.G18
	if k == fQ {
		goto an
	}
	fR = m.G17
	if k == fR {
		goto an
	}
	fS = m.G5
	if k != fS {
		goto bz
	}
an:
	fT = m.G18
	dz = base.B2i32(k == fT)
	goto ae
bz:
	cd = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if 0 <= cd {
		dz = cd
		goto ae
	}
	d = 639
	goto a
bf:
	fW = m.Env.PyObject_GetAttr(m, c, ce)
	a = m.M
	l = fW
	goto bg
bh:
	cg = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if cg < 0 {
		d = cf
		goto a
	}
	ch = cg
	goto bi
l:
	ds = *(*int32)(unsafe.Add(a, uint32(ap)+92))
	ax = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = S
	if ax == 0 {
		goto I
	}
	dt = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dt {
		goto I
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = du
	if du != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
I:
	if s == 0 {
		goto J
	}
	dv = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dv {
		goto J
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dw
	if dw != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
J:
	if t == 0 {
		d = H
		goto a
	}
	dx = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dx {
		d = H
		goto a
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dy
	if dy != 0 {
		d = H
		goto a
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	d = H
	goto a
ao:
	*(*int32)(unsafe.Add(a, uint32(dq))) = 0
	H = dr
	goto l
ap:
	gI = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[41])))
	gJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dm = *(*int32)(unsafe.Add(a, uint32(gJ)+76))
	if dm == 0 {
		goto bA
	}
	gK = m.T0[dm].(func(*base.Module, int32, int32, int32) int32)(m, c, dl, V)
	a = m.M
	dn = gK
bB:
	if 0 <= dn {
		goto bC
	}
	H = 651
	goto l
bx:
	gH = m.Env.PyObject_GetAttr(m, c, cV)
	a = m.M
	bi = gH
	goto by
d:
	cZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cZ
	at = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if at == cZ {
		goto K
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < c0 {
		goto K
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = c1
	if c1 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
K:
	c2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c2
	if r == c2 {
		goto L
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < c3 {
		goto L
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = c4
	if c4 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
L:
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a5
	au = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if au == a5 {
		goto M
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < c5 {
		goto M
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = c6
	if c6 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
M:
	c7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(ap)+88))
	if c8 == c7 {
		e = a5
		goto bD
	}
	gr = *(*int32)(unsafe.Add(a, uint32(c8)+4))
	e = gr
bD:
	gs = m.G42
	G = *(*int32)(unsafe.Add(a, uint32(gs)))
	gt = m.G9
	if e == G {
		goto m
	}
	o = *(*int32)(unsafe.Add(a, uint32(gt)))
	if e == o {
		goto m
	}
	gu = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gv = *(*int32)(unsafe.Add(a, uint32(gu)+84))
	if -1 < gv {
		goto aq
	}
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if gw&64 == 0 {
		goto aq
	}
	if G == 0 {
		goto bE
	}
	ad = 1
	if e == G {
		h = ad
		goto c
	}
	if e == o {
		h = ad
		goto c
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if a6 != 0 {
		goto bF
	}
	a7 = e
bG:
	if a7 == 0 {
		goto bH
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(a7)+128))
	if c9 != G {
		a7 = c9
		goto bG
	}
	h = ad
c:
	av = h
N:
	di = av
bI:
	if di != 0 {
		goto m
	}
	H = 649
	goto l
D:
	ac = 0
	as = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if as == ac {
		r = ac
		goto d
	}
	cX = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cX {
		r = ac
		goto d
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cY
	if cY != 0 {
		r = ac
		goto d
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	r = ac
	goto d
bl:
	cl = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cl {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = cl + 1
bJ:
	a0 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < cm {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = cm + 1
bK:
	f3 = m.Env.PyException_GetTraceback(m, B)
	a = m.M
	S = B
	s = a0
	t = f3
	goto bm
bn:
	cq = m.Env.PyErr_Occurred(m)
	a = m.M
	if cq == 0 {
		goto ar
	}
	f6 = m.G22
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	f8 = m.Env.PyErr_GivenExceptionMatches(m, cq, f7)
	a = m.M
	if f8 != 0 {
		goto bL
	}
	r = 0
	goto d
ar:
	a2 = Fn3476(m, a1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a2
	if a2 != 0 {
		C = a2
		goto bp
	}
	r = 0
	goto d
bL:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ar
bq:
	gc = m.Env.PyObject_GetAttr(m, C, cr)
	a = m.M
	n = gc
	goto br
bs:
	gg = m.Env.PyObject_GetAttr(m, c, cv)
	a = m.M
	D = gg
	goto bt
bu:
	T = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = T
	U = *(*int32)(unsafe.Add(a, uint32(n)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cx {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = cx + 1
bM:
	cy = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cy {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = cy + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = U
	a3 = 2
	a4 = b + 56
	cz = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cz {
		z = T
		E = U
		aq = a4
		ar = a3
		goto E
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cA
	if cA != 0 {
		z = T
		E = U
		aq = a4
		ar = a3
		goto E
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	z = T
	E = U
	aq = a4
	ar = a3
	goto E
bv:
	gm = m.Env.PyObject_SetAttr(m, c, cJ, F)
	a = m.M
	cL = gm
	goto bw
m:
	aw = m.G1
	Fn3457(m, aw+13338, 649, aw+4472)
	a = m.M
	Fn3458(m, ap, b+80, b+84, b+92)
	a = m.M
	gC = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[24])))
	bg = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[43])))
	gD = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	ae = m.Env.X_PyDict_GetItem_KnownHash(m, gC, bg, gD)
	a = m.M
	if ae == 0 {
		goto bO
	}
	dj = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dj {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = dj + 1
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ae
	V = ae
	goto ap
aq:
	gA = m.Env.PyErr_GivenExceptionMatches(m, e, G)
	a = m.M
	if gA != 0 {
		goto m
	}
	gB = m.Env.PyErr_GivenExceptionMatches(m, e, o)
	a = m.M
	di = gB
	goto bI
bE:
	dd = 1
	if e == o {
		h = dd
		goto c
	}
	bc = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if bc == 0 {
		goto bQ
	}
	de = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	if 1 <= de {
		goto bR
	}
	av = 0
	goto N
bH:
	gx = m.G24
	if G == gx {
		h = ad
		goto c
	}
	bb = e
bS:
	if bb == 0 {
		goto bT
	}
	dc = *(*int32)(unsafe.Add(a, uint32(bb)+128))
	if dc != o {
		bb = dc
		goto bS
	}
	h = ad
	goto c
bF:
	da = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	if !(1 <= da) {
		av = 0
		goto N
	}
	a8 = a6 + 16
	a9 = da + -1
bU:
	db = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = base.B2i32(db == G) | base.B2i32(db == o)
	if ba != 0 {
		h = ba
		goto c
	}
	if a9 != 0 {
		a8 = a8 + 4
		a9 = a9 + -1
		goto bU
	}
	h = ba
	goto c
bT:
	gy = m.G24
	av = base.B2i32(o == gy)
	goto N
bQ:
	bf = e
bV:
	if bf == 0 {
		goto bW
	}
	dh = *(*int32)(unsafe.Add(a, uint32(bf)+128))
	if dh != o {
		bf = dh
		goto bV
	}
	h = dd
	goto c
bR:
	bd = bc + 16
	be = de + -1
bX:
	df = *(*int32)(unsafe.Add(a, uint32(bd)))
	dg = base.B2i32(df == o)
	if df == o {
		h = dg
		goto c
	}
	if be != 0 {
		bd = bd + 4
		be = be + -1
		goto bX
	}
	h = dg
	goto c
bW:
	gz = m.G24
	h = base.B2i32(o == gz)
	goto c
bO:
	dk = m.Env.PyErr_Occurred(m)
	a = m.M
	if dk == 0 {
		goto as
	}
	gE = m.G22
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	gG = m.Env.PyErr_GivenExceptionMatches(m, dk, gF)
	a = m.M
	if gG != 0 {
		goto bY
	}
	dq = b + 88
	dr = 651
	goto ao
as:
	bh = Fn3476(m, bg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bh
	if bh != 0 {
		V = bh
		goto ap
	}
	H = 651
	goto l
bY:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto as
bA:
	gL = m.Env.PyObject_SetAttr(m, c, dl, V)
	a = m.M
	dn = gL
	goto bB
bC:
	do = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < do {
		goto at
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dp
	if dp != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
at:
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bj
	gM = m.Env.PyThreadState_Get(m)
	a = m.M
	gN = *(*int32)(unsafe.Add(a, uint32(b)+80))
	gO = *(*int32)(unsafe.Add(a, uint32(b)+84))
	gP = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn3496(m, gM, gN, gO, gP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bj
	dq = b + 92
	dr = 652
	goto ao
f:
	hc = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[39])))
	hd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(hd)+72))
	if ef == 0 {
		goto bZ
	}
	he = m.T0[ef].(func(*base.Module, int32, int32) int32)(m, c, ee)
	a = m.M
	aB = he
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aB
	if aB != 0 {
		R = aB
		goto s
	}
	d = 645
	goto a
a1:
	dD = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dD {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = dD + 1
b1:
	bm = *(*int32)(unsafe.Add(a, uint32(I)+4))
	dE = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < dE {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = dE + 1
b2:
	gS = m.Env.PyException_GetTraceback(m, I)
	a = m.M
	W = I
	u = gS
	v = bm
	goto a2
a3:
	dI = m.Env.PyErr_Occurred(m)
	a = m.M
	if dI == 0 {
		goto au
	}
	gV = m.G22
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	gX = m.Env.PyErr_GivenExceptionMatches(m, dI, gW)
	a = m.M
	if gX != 0 {
		goto b3
	}
	dJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dJ
	w = dJ
	goto g
au:
	bo = Fn3476(m, bn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bo
	if bo != 0 {
		J = bo
		goto a5
	}
	w = 0
	goto g
b3:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto au
a6:
	g1 = m.Env.PyObject_GetAttr(m, J, dK)
	a = m.M
	p = g1
	goto a7
a8:
	dM = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dM {
		goto av
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dN
	if dN != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
av:
	g2 = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[13])))
	g3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dP = *(*int32)(unsafe.Add(a, uint32(g3)+72))
	if dP == 0 {
		goto b4
	}
	g4 = m.T0[dP].(func(*base.Module, int32, int32) int32)(m, c, dO)
	a = m.M
	K = g4
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = K
	if K == 0 {
		w = p
		goto g
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	g7 = m.G12
	if g6 == g7 {
		goto b6
	}
	A = 0
	L = p
	az = b + 60
	aA = -2147483647
O:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = A
	dU = 0
	N = Fn3468(m, L, az, aA, dU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = N
	if A == dU {
		goto P
	}
	dV = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dV {
		goto P
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dW
	if dW != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	dX = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dX {
		goto aw
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dY
	if dY != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	dZ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dZ {
		goto ax
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = d0
	if d0 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ax:
	br = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = br
	if N == br {
		w = br
		goto g
	}
	g8 = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[39])))
	g9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d2 = *(*int32)(unsafe.Add(a, uint32(g9)+76))
	if d2 == 0 {
		goto b7
	}
	ha = m.T0[d2].(func(*base.Module, int32, int32, int32) int32)(m, c, d1, N)
	a = m.M
	d3 = ha
b8:
	d4 = 0
	if d3 < d4 {
		w = d4
		goto g
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < d5 {
		goto ay
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = d6
	if d6 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ay:
	d7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d7
	if v == d7 {
		goto Q
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < d8 {
		goto Q
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = d9
	if d9 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
Q:
	if W == 0 {
		goto R
	}
	ea = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ea {
		goto R
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = eb
	if eb != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
R:
	if u == 0 {
		goto f
	}
	ec = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ec {
		goto f
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ed
	if ed != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto f
b4:
	g5 = m.Env.PyObject_GetAttr(m, c, dO)
	a = m.M
	K = g5
	goto b5
b6:
	X = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(p)+8))
	dQ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dQ {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = dQ + 1
b9:
	dR = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dR {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = dR + 1
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Y
	bp = 2
	bq = b + 56
	dS = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dS {
		A = X
		L = Y
		az = bq
		aA = bp
		goto O
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dT
	if dT != 0 {
		A = X
		L = Y
		az = bq
		aA = bp
		goto O
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	A = X
	L = Y
	az = bq
	aA = bp
	goto O
b7:
	hb = m.Env.PyObject_SetAttr(m, c, d1, N)
	a = m.M
	d3 = hb
	goto b8
bZ:
	hf = m.Env.PyObject_GetAttr(m, c, ee)
	a = m.M
	aB = hf
	goto b0
j:
	aG = m.G1
	Fn3457(m, aG+13338, 641, aG+4472)
	a = m.M
	Fn3458(m, ay, b+92, b+88, b+80)
	a = m.M
	hr = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[24])))
	bD = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[43])))
	hs = *(*int32)(unsafe.Add(a, uint32(bD)+12))
	ah = m.Env.X_PyDict_GetItem_KnownHash(m, hr, bD, hs)
	a = m.M
	if ah == 0 {
		goto cb
	}
	eC = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < eC {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = eC + 1
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ah
	Z = ah
cd:
	hw = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[39])))
	hx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eF = *(*int32)(unsafe.Add(a, uint32(hx)+76))
	if eF == 0 {
		goto ce
	}
	hy = m.T0[eF].(func(*base.Module, int32, int32, int32) int32)(m, c, eE, Z)
	a = m.M
	eG = hy
cf:
	if 0 <= eG {
		goto cg
	}
	P = 643
	goto A
ag:
	hp = m.Env.PyErr_GivenExceptionMatches(m, f, O)
	a = m.M
	if hp != 0 {
		goto j
	}
	hq = m.Env.PyErr_GivenExceptionMatches(m, f, q)
	a = m.M
	eB = hq
	goto be
ba:
	ew = 1
	if f == q {
		i = ew
		goto b
	}
	bz = *(*int32)(unsafe.Add(a, uint32(f)+172))
	if bz == 0 {
		goto ch
	}
	ex = *(*int32)(unsafe.Add(a, uint32(bz)+8))
	if 1 <= ex {
		goto ci
	}
	aF = 0
	goto z
bd:
	hm = m.G24
	if O == hm {
		i = ag
		goto b
	}
	by = f
cj:
	if by == 0 {
		goto ck
	}
	ev = *(*int32)(unsafe.Add(a, uint32(by)+128))
	if ev != q {
		by = ev
		goto cj
	}
	i = ag
	goto b
bb:
	et = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	if !(1 <= et) {
		aF = 0
		goto z
	}
	bv = bt + 16
	bw = et + -1
cl:
	eu = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = base.B2i32(eu == O) | base.B2i32(eu == q)
	if bx != 0 {
		i = bx
		goto b
	}
	if bw != 0 {
		bv = bv + 4
		bw = bw + -1
		goto cl
	}
	i = bx
	goto b
ck:
	hn = m.G24
	aF = base.B2i32(q == hn)
	goto z
ch:
	bC = f
cm:
	if bC == 0 {
		goto cn
	}
	eA = *(*int32)(unsafe.Add(a, uint32(bC)+128))
	if eA != q {
		bC = eA
		goto cm
	}
	i = ew
	goto b
ci:
	bA = bz + 16
	bB = ex + -1
co:
	ey = *(*int32)(unsafe.Add(a, uint32(bA)))
	ez = base.B2i32(ey == q)
	if ey == q {
		i = ez
		goto b
	}
	if bB != 0 {
		bA = bA + 4
		bB = bB + -1
		goto co
	}
	i = ez
	goto b
cn:
	ho = m.G24
	i = base.B2i32(q == ho)
	goto b
az:
	*(*int32)(unsafe.Add(a, uint32(eS))) = 0
	P = eT
	goto A
cb:
	eD = m.Env.PyErr_Occurred(m)
	a = m.M
	if eD == 0 {
		goto aA
	}
	ht = m.G22
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	hv = m.Env.PyErr_GivenExceptionMatches(m, eD, hu)
	a = m.M
	if hv != 0 {
		goto cp
	}
	eS = b + 84
	eT = 643
	goto az
aA:
	bE = Fn3476(m, bD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bE
	if bE != 0 {
		Z = bE
		goto cd
	}
	P = 643
	goto A
cp:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aA
ce:
	hz = m.Env.PyObject_SetAttr(m, c, eE, Z)
	a = m.M
	eG = hz
	goto cf
cg:
	eH = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < eH {
		goto aB
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = eI
	if eI != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aB:
	eJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eJ
	eK = m.Env.PyThreadState_Get(m)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aH = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aI = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aI == eJ {
		goto aC
	}
	hA = *(*int32)(unsafe.Add(a, uint32(aI)+20))
	if hA == aa {
		goto aC
	}
	hB = m.Env.PyException_SetTraceback(m, aI, aa)
	a = m.M
aC:
	aJ = *(*int32)(unsafe.Add(a, uint32(eK)+88))
	*(*int32)(unsafe.Add(a, uint32(eK)+88)) = aI
	if aJ == 0 {
		goto S
	}
	eL = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < eL {
		goto S
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eM
	if eM != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
S:
	if aH == 0 {
		goto T
	}
	eN = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eN {
		goto T
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = eO
	if eO != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
T:
	if aa == 0 {
		goto U
	}
	eP = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < eP {
		goto U
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = eQ
	if eQ != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
U:
	eR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eR
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = eR
	eS = b + 80
	eT = 644
	goto az
}
func Fn3748(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var P, fa, b, aU, aV, aW, bx, aX, by, aY, bz, aZ, bA, a0, fb, fc int32
	var bB, fd, ab, bC, a1, bD, fe, bE, ff, bF, a2, bG, fg, bH, fh, bI int32
	var a3, bJ, fi, bK, fj, bL, a4, fk, ac, fl, fm, fn, ad, bM, bN, a5 int32
	var ae, bO, bP, af, bQ, bR, bS, ag, bT, a6, a7, a8, a9, bU, fo, ah int32
	var bV, bW, fp, bX, fq, bY, bZ, fr, b0, fs, b1, b2, ft, b3, fu, b4 int32
	var p, ai, u, Q, c, b5, v, fv, ba, w, fw, b6, bb, F, fx, b7 int32
	var b8, b9, fy, fz, fA, aj, ca, cb, ak, cc, cd, al, ce, cf, am, cg int32
	var ch, ci, cj, bc, ck, fB, x, d, e, cl, cm, fC, bd, fD, R, cn int32
	var co, fE, fF, fG, cp, o, fH, cq, fI, cr, fJ, fK, i, cs, ct, fL int32
	var fM, G, H, cu, cv, be, bf, cw, cx, q, y, an, ao, cy, S, cz int32
	var cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, T, ap, cM, cN int32
	var j, cO, aq, cP, cQ, cR, cS, cT, ar, cU, cV, r, as, fN, U, z int32
	var s, fO, cW, fP, fQ, fR, fS, fT, bg, cX, bh, cY, fU, cZ, bi, c0 int32
	var fV, fW, bj, fX, bk, c1, fY, A, t, fZ, c2, f0, f1, f2, f3, f4 int32
	var bl, c3, bm, c4, f5, c5, bn, c6, f6, f7, bo, at, c7, f8, f9, ga int32
	var gb, c8, c9, da, db, bp, gc, gd, k, dc, dd, de, ge, gf, gg, gh int32
	var df, dg, dh, di, dj, gi, gj, gk, gl, au, av, dk, dl, aw, dm, dn int32
	var ax, do, dp, dq, gm, gn, gp, gq, dr, ds, dt, du, gr, dv, gs, dw int32
	var gt, gu, B, dx, dy, dz, dA, dB, dC, I, ay, az, gv, gw, aA, dD int32
	var dE, dF, dG, dH, dI, aB, gx, gy, aC, gz, aD, gA, gB, f, dJ, bq int32
	var dK, dL, gC, C, dM, gD, gE, aE, dN, dO, dP, dQ, dR, dS, br, dT int32
	var dU, gF, gG, g, dV, bs, dW, dX, gH, D, dY, gI, gJ, aF, dZ, d0 int32
	var d1, d2, d3, d4, bt, d5, d6, d7, d8, gK, gL, E, d9, gM, gN, aG int32
	var ea, eb, ec, ed, ee, ef, aH, eg, eh, aI, ei, ej, aJ, ek, el, em int32
	var en, eo, ep, eq, er, aK, es, et, eu, ev, ew, ex, ey, ez, eA, bu int32
	var bv, eB, l, n, eC, V, W, X, Y, J, K, L, N, bw, eD, aL int32
	var eE, eF, eG, eH, eI, eJ, aM, eK, eL, aN, eM, eN, eO, eP, aO, eQ int32
	var eR, eS, eT, eU, eV, eW, eX, eY, O, h, aP, eZ, e0, aQ, e1, e2 int32
	var aR, e3, e4, aS, e5, e6, aT, e7, e8, Z, aa int32
	var e9, gO, gP, gQ int64
	_, _, _, _ = fn, fx, fA, gw
	P = 0
	fa = m.G0
	b = fa - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = P
	e9 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e9
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = e9
	aU = m.G1
	gO = *(*int64)(unsafe.Add(a, uint32(aU)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(aU)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(aU)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gQ
	if l3 == P {
		goto Y
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aV < 0 {
		goto l
	}
	if aV == 0 {
		goto Y
	}
	switch l2 {
	case 0:
		goto Z
	case 1:
		goto aa
	case 2:
		goto ab
	case 3:
		goto ac
	case 4:
		goto aJ
	default:
	}
aK:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = F + 39543
	fx = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto aL
	}
	b7 = F + 6745
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b7
	if l2 < 1 {
		goto aN
	}
	b8 = 4
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b8
	if l2 < 1 {
		goto aP
	}
	b9 = F + 27635
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b9
	fy = m.G15
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	fA = m.Env.PyErr_Format(m, fz, F+124861, b)
	a = m.M
g:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aj == 0 {
		goto m
	}
	ca = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ca {
		goto m
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cb
	if cb != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
m:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ak == 0 {
		goto n
	}
	cc = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cc {
		goto n
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cd
	if cd != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
n:
	al = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if al == 0 {
		goto o
	}
	ce = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ce {
		goto o
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cf
	if cf != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
o:
	am = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if am == 0 {
		goto p
	}
	cg = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cg {
		goto p
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = ch
	if ch != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
p:
	ci = m.G1
	Fn3457(m, ci+39530, 1205, ci+4472)
	a = m.M
	Z = 0
	aa = b
h:
	m.G0 = aa + 128
	return Z
ad:
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cl
	cm = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[24])))
	bd = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[40])))
	fD = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, fC, bd, fD)
	a = m.M
	if R == cl {
		goto aR
	}
	cn = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cn {
		o = R
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = cn + 1
	o = R
ae:
	fH = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[47])))
	fI = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(fI)+72))
	if cr == 0 {
		goto aS
	}
	fJ = m.T0[cr].(func(*base.Module, int32, int32) int32)(m, o, cq)
	a = m.M
	i = fJ
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = i
	if i == 0 {
		j = o
		goto c
	}
	cs = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cs {
		goto af
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ct
	if ct != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
af:
	fL = *(*int32)(unsafe.Add(a, uint32(i)+4))
	fM = m.G12
	if fL == fM {
		goto aU
	}
	q = 0
	y = i
	an = b + 68
	ao = -2147483646
q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	cy = 0
	S = Fn3468(m, y, an, ao, cy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = S
	if q == cy {
		goto r
	}
	cz = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cz {
		goto r
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cA
	if cA != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
r:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	cB = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cB {
		goto ag
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cC
	if cC != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ag:
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cD
	if S == cD {
		goto aV
	}
	cE = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cE {
		goto ah
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cF
	if cF != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ah:
	if d == 0 {
		goto s
	}
	cG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cG {
		goto s
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cH
	if cH != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	if x == 0 {
		goto t
	}
	cI = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cI {
		goto t
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cJ
	if cJ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
t:
	if e == 0 {
		goto d
	}
	cK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cK {
		goto d
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cL
	if cL == 0 {
		goto ai
	}
d:
	ey = m.G5
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < ez {
		O = ey
		h = b
		goto aj
	}
	eA = m.G5
	*(*int32)(unsafe.Add(a, uint32(eA))) = ez + 1
	O = eA
	h = b
aj:
	aP = *(*int32)(unsafe.Add(a, uint32(h)+96))
	if aP == 0 {
		goto u
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eZ {
		goto u
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = e0
	if e0 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
u:
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+100))
	if aQ == 0 {
		goto v
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < e1 {
		goto v
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = e2
	if e2 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
v:
	aR = *(*int32)(unsafe.Add(a, uint32(h)+104))
	if aR == 0 {
		goto w
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < e3 {
		goto w
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = e4
	if e4 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
w:
	aS = *(*int32)(unsafe.Add(a, uint32(h)+108))
	if aS == 0 {
		goto x
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < e5 {
		goto x
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = e6
	if e6 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
x:
	aT = *(*int32)(unsafe.Add(a, uint32(h)+112))
	if aT == 0 {
		Z = O
		aa = h
		goto h
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < e7 {
		Z = O
		aa = h
		goto h
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = e8
	if e8 != 0 {
		Z = O
		aa = h
		goto h
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	Z = O
	aa = h
	goto h
aW:
	cj = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cj {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = cj + 1
aX:
	bc = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < ck {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = ck + 1
aY:
	fB = m.Env.PyException_GetTraceback(m, w)
	a = m.M
	x = w
	d = bc
	e = fB
	goto ad
y:
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	b5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b5
	v = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fv = *(*int32)(unsafe.Add(a, uint32(v)+92))
	ba = fv
aZ:
	w = *(*int32)(unsafe.Add(a, uint32(ba)))
	if w == 0 {
		goto a0
	}
	fw = m.G5
	if w != fw {
		goto aW
	}
a0:
	b6 = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	if b6 != 0 {
		ba = b6
		goto aZ
	}
	bb = 0
	x = bb
	d = bb
	e = bb
	goto ad
Y:
	a5 = 0
	switch l2 + -1 {
	case 0:
		a6 = P
		a7 = a5
		a8 = a5
		goto ak
	case 1:
		bR = a5
		bS = P
		goto al
	case 2:
		bP = P
		goto am
	case 3:
		goto a1
	default:
		goto aK
	}
l:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ad == 0 {
		goto g
	}
	bM = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bM {
		goto g
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = bN
	if bN != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	goto g
Z:
	a0 = 0
	fb = m.G1
	fc = Fn3584(m, l3, l1+l2<<2, b+64, a0, b+96, l2, aV, fb+39543, a0)
	a = m.M
	if fc < a0 {
		goto l
	}
	bB = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bB != 0 {
		a1 = bB
		goto a2
	}
	fd = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[48])))
	bC = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bC {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bC + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ab
	a1 = ab
a2:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bD != 0 {
		a2 = bD
		goto a4
	}
	fe = m.G17
	bE = *(*int32)(unsafe.Add(a, uint32(fe)))
	if 1073741823 < bE {
		goto a5
	}
	ff = m.G17
	*(*int32)(unsafe.Add(a, uint32(ff))) = bE + 1
a5:
	bF = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bF
	a2 = bF
a4:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bG != 0 {
		a3 = bG
		goto a6
	}
	fg = m.G17
	bH = *(*int32)(unsafe.Add(a, uint32(fg)))
	if 1073741823 < bH {
		goto a7
	}
	fh = m.G17
	*(*int32)(unsafe.Add(a, uint32(fh))) = bH + 1
a7:
	bI = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bI
	a3 = bI
a6:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bJ != 0 {
		a4 = bJ
		goto a8
	}
	fi = m.G5
	bK = *(*int32)(unsafe.Add(a, uint32(fi)))
	if 1073741823 < bK {
		goto a9
	}
	fj = m.G5
	*(*int32)(unsafe.Add(a, uint32(fj))) = bK + 1
a9:
	bL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bL
	a4 = bL
a8:
	if l2 != 0 {
		p = a3
		ai = a1
		u = a2
		Q = a4
		goto y
	}
	fk = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if fk != 0 {
		p = a3
		ai = a1
		u = a2
		Q = a4
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ac + 39543
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ac + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ac + 125320
	fl = m.G15
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	fn = m.Env.PyErr_Format(m, fm, ac+124861, b+32)
	a = m.M
	goto l
aa:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	bA = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < bA {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = bA + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aZ
	goto Z
ab:
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < bz {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = bz + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aY
	goto aa
ac:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	by = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < by {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = by + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aX
	goto ab
aJ:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bx {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bx + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aW
	goto ac
ak:
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bU = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < bU {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = bU + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a9
	if a7 != 0 {
		bW = a7
		goto bf
	}
	fo = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[48])))
	bV = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bV {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bV + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ah
	bW = ah
bf:
	if a8 != 0 {
		bZ = a8
		goto bh
	}
	fp = m.G17
	bX = *(*int32)(unsafe.Add(a, uint32(fp)))
	if 1073741823 < bX {
		goto bi
	}
	fq = m.G17
	*(*int32)(unsafe.Add(a, uint32(fq))) = bX + 1
bi:
	bY = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bY
	bZ = bY
bh:
	if a6 != 0 {
		b2 = a6
		goto bj
	}
	fr = m.G17
	b0 = *(*int32)(unsafe.Add(a, uint32(fr)))
	if 1073741823 < b0 {
		goto bk
	}
	fs = m.G17
	*(*int32)(unsafe.Add(a, uint32(fs))) = b0 + 1
bk:
	b1 = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b1
	b2 = b1
bj:
	ft = m.G5
	b3 = *(*int32)(unsafe.Add(a, uint32(ft)))
	if 1073741823 < b3 {
		goto bl
	}
	fu = m.G5
	*(*int32)(unsafe.Add(a, uint32(fu))) = b3 + 1
bl:
	b4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b4
	p = b2
	ai = bW
	u = bZ
	Q = b4
	goto y
al:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bT {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bT + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ag
	a6 = bS
	a7 = ag
	a8 = bR
	goto ak
am:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bQ {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bQ + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = af
	bR = af
	bS = bP
	goto al
a1:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bO {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bO + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ae
	bP = ae
	goto am
aL:
	b7 = F + 7219
	goto aM
aN:
	b8 = 1
	goto aO
aP:
	b9 = F + 125320
	goto aQ
z:
	eD = *(*int32)(unsafe.Add(a, uint32(v)+92))
	aL = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = x
	if aL == 0 {
		goto A
	}
	eE = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < eE {
		goto A
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = eF
	if eF != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
A:
	if d == 0 {
		goto B
	}
	eG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eG {
		goto B
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eH
	if eH != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
B:
	if e == 0 {
		goto C
	}
	eI = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eI {
		goto C
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eJ
	if eJ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
C:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aM == 0 {
		goto D
	}
	eK = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eK {
		goto D
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = eL
	if eL != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
D:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aN == 0 {
		goto E
	}
	eM = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < eM {
		goto E
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = eN
	if eN != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
E:
	if J == 0 {
		goto F
	}
	eO = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < eO {
		goto F
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eP
	if eP != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
F:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aO == 0 {
		goto G
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < eQ {
		goto G
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = eR
	if eR != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
G:
	if N == 0 {
		goto H
	}
	eS = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eS {
		goto H
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eT
	if eT != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
H:
	if K == 0 {
		goto I
	}
	eU = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eU {
		goto I
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = eV
	if eV != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
I:
	if L == 0 {
		goto J
	}
	eW = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < eW {
		goto J
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = eX
	if eX != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
J:
	eY = m.G1
	Fn3457(m, eY+39530, bw, eY+4472)
	a = m.M
	O = 0
	h = b
	goto aj
e:
	J = 0
	K = V
	L = W
	N = X
	bw = Y
	goto z
a:
	eC = 0
	V = eC
	W = eC
	X = l
	Y = n
	goto e
K:
	eB = 0
	V = eB
	W = bu
	X = eB
	Y = bv
	goto e
ai:
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto d
c:
	cO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cO
	aq = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aq == cO {
		goto L
	}
	cP = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cP {
		goto L
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cQ
	if cQ != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
L:
	cR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cR
	if j == cR {
		goto M
	}
	cS = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cS {
		goto M
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cT
	if cT != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
M:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ar == 0 {
		goto N
	}
	cU = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cU {
		goto N
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = cV
	if cV != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
N:
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = r
	as = *(*int32)(unsafe.Add(a, uint32(v)+88))
	fN = m.G54
	U = 1210
	if as == r {
		l = r
		n = U
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(as)+4))
	s = *(*int32)(unsafe.Add(a, uint32(fN)))
	if z == s {
		goto i
	}
	fO = *(*int32)(unsafe.Add(a, uint32(s)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(fO)+84))
	if cW&67108864 == 0 {
		goto bp
	}
	fP = Fn3474(m, z, s)
	a = m.M
	bj = fP
an:
	if bj != 0 {
		goto i
	}
	fX = *(*int32)(unsafe.Add(a, uint32(v)+88))
	bk = fX
bq:
	if bk == 0 {
		l = r
		n = U
		goto a
	}
	c1 = bk
br:
	fY = m.G42
	A = *(*int32)(unsafe.Add(a, uint32(c1)+4))
	t = *(*int32)(unsafe.Add(a, uint32(fY)))
	if A == t {
		goto O
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(t)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(fZ)+84))
	if c2&67108864 == 0 {
		goto bs
	}
	f0 = Fn3474(m, A, t)
	a = m.M
	bo = f0
ao:
	at = 0
	if bo == at {
		J = at
		K = at
		L = at
		N = r
		bw = U
		goto z
	}
O:
	c7 = m.G1
	Fn3457(m, c7+39530, 1210, c7+4472)
	a = m.M
	Fn3458(m, v, b+120, b+116, b+124)
	a = m.M
	f8 = m.G18
	if p == f8 {
		goto ap
	}
	f9 = m.G17
	if p == f9 {
		goto ap
	}
	ga = m.G5
	if p != ga {
		goto bt
	}
ap:
	gb = m.G18
	da = base.B2i32(p == gb)
bu:
	if da == 0 {
		goto bv
	}
	db = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < db {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = db + 1
bw:
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bp
	gc = m.G1
	gd = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	k = m.Env.PyObject_VectorcallMethod(m, gd, b+64, int32(-2147483647), bp)
	a = m.M
	dc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dc {
		goto aq
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dd
	if dd != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aq:
	de = 1223
	if k == 0 {
		l = bp
		n = de
		goto a
	}
	ge = m.G18
	if k == ge {
		goto ar
	}
	gf = m.G17
	if k == gf {
		goto ar
	}
	gg = m.G5
	if k != gg {
		goto bx
	}
ar:
	gh = m.G18
	dh = base.B2i32(k == gh)
by:
	di = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < di {
		goto as
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dj
	if dj != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
as:
	if dh != 0 {
		goto bz
	}
bv:
	gi = m.Env.PyThreadState_Get(m)
	a = m.M
	gj = *(*int32)(unsafe.Add(a, uint32(b)+120))
	gk = *(*int32)(unsafe.Add(a, uint32(b)+116))
	gl = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn3496(m, gi, gj, gk, gl)
	a = m.M
	au = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = au
	l = au
	n = 1224
	goto a
aR:
	co = m.Env.PyErr_Occurred(m)
	a = m.M
	if co == 0 {
		goto at
	}
	fE = m.G22
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	fG = m.Env.PyErr_GivenExceptionMatches(m, co, fF)
	a = m.M
	if fG != 0 {
		goto bA
	}
	j = 0
	goto c
at:
	cp = Fn3476(m, bd)
	a = m.M
	if cp != 0 {
		o = cp
		goto ae
	}
	j = 0
	goto c
bA:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto at
aS:
	fK = m.Env.PyObject_GetAttr(m, o, cq)
	a = m.M
	i = fK
	goto aT
aU:
	G = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = G
	H = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cu = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cu {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = cu + 1
bB:
	cv = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cv {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = cv + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = H
	be = 3
	bf = b + 64
	cw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cw {
		q = G
		y = H
		an = bf
		ao = be
		goto q
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cx
	if cx != 0 {
		q = G
		y = H
		an = bf
		ao = be
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	q = G
	y = H
	an = bf
	ao = be
	goto q
aV:
	T = 0
	ap = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ap == T {
		j = T
		goto c
	}
	cM = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cM {
		j = T
		goto c
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cN
	if cN != 0 {
		j = T
		goto c
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	j = T
	goto c
b:
	er = *(*int32)(unsafe.Add(a, uint32(v)+92))
	aK = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(er))) = x
	if aK == 0 {
		goto P
	}
	es = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < es {
		goto P
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = et
	if et != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
P:
	if d == 0 {
		goto Q
	}
	eu = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eu {
		goto Q
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ev
	if ev != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
Q:
	if e == 0 {
		goto d
	}
	ew = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ew {
		goto d
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ex
	if ex != 0 {
		goto d
	}
	goto ai
au:
	m.Env.X_Py_Dealloc(m, eq)
	a = m.M
	goto b
av:
	ep = 0
	J = em
	K = ep
	L = ep
	N = en
	bw = eo
	goto z
i:
	dq = m.G1
	Fn3457(m, dq+39530, 1210, dq+4472)
	a = m.M
	Fn3458(m, v, b+124, b+116, b+120)
	a = m.M
	gm = m.G18
	if u == gm {
		goto aw
	}
	gn = m.G17
	if u == gn {
		goto aw
	}
	gp = m.G5
	if u != gp {
		goto bD
	}
aw:
	gq = m.G18
	du = base.B2i32(u == gq)
bE:
	if du == 0 {
		goto bF
	}
	gr = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[50])))
	gs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dw = *(*int32)(unsafe.Add(a, uint32(gs)+72))
	if dw == 0 {
		goto bG
	}
	gt = m.T0[dw].(func(*base.Module, int32, int32) int32)(m, c, dv)
	a = m.M
	B = gt
bH:
	dx = 1212
	if B == 0 {
		l = r
		n = dx
		goto a
	}
	dy = 0
	dz = Fn3676(m, B, c)
	a = m.M
	if dz < dy {
		em = B
		en = dy
		eo = dx
		goto av
	}
	dA = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dA {
		goto ax
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dB
	if dB != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ax:
	if dz == 0 {
		goto bI
	}
bF:
	dC = m.Env.PyThreadState_Get(m)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(b)+120))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+124))
	az = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if az == 0 {
		goto ay
	}
	gv = *(*int32)(unsafe.Add(a, uint32(az)+20))
	if gv == I {
		goto ay
	}
	gw = m.Env.PyException_SetTraceback(m, az, I)
	a = m.M
ay:
	aA = *(*int32)(unsafe.Add(a, uint32(dC)+88))
	*(*int32)(unsafe.Add(a, uint32(dC)+88)) = az
	if aA == 0 {
		goto R
	}
	dD = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dD {
		goto R
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dE
	if dE != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
R:
	if ay == 0 {
		goto S
	}
	dF = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dF {
		goto S
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dG
	if dG != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
S:
	if I == 0 {
		goto T
	}
	dH = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dH {
		goto T
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dI
	if dI != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
T:
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aB
	l = aB
	n = 1213
	goto a
bp:
	fQ = *(*int32)(unsafe.Add(a, uint32(z)+4))
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)+84))
	if -1 < fR {
		goto j
	}
	if -1 < cW {
		goto j
	}
	fS = *(*int32)(unsafe.Add(a, uint32(z)+84))
	if fS&1073741824 == 0 {
		goto j
	}
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(s)+87)))
	if fT&64 == 0 {
		goto j
	}
	bg = *(*int32)(unsafe.Add(a, uint32(z)+172))
	if bg == 0 {
		goto bJ
	}
	cX = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	if cX < 1 {
		c1 = as
		goto br
	}
	bh = bg + 16
	cY = cX
bK:
	fU = *(*int32)(unsafe.Add(a, uint32(bh)))
	if fU == s {
		goto i
	}
	cZ = cY + -1
	if cZ == 0 {
		bk = as
		goto bq
	}
	bh = bh + 4
	cY = cZ
	goto bK
j:
	fW = m.Env.PyErr_GivenExceptionMatches(m, z, s)
	a = m.M
	bj = fW
	goto an
bJ:
	bi = z
bL:
	if bi == 0 {
		goto bM
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(bi)+128))
	if c0 == s {
		goto i
	}
	bi = c0
	goto bL
bM:
	fV = m.G24
	bj = base.B2i32(s == fV)
	goto an
bs:
	f1 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)+84))
	if -1 < f2 {
		goto k
	}
	if -1 < c2 {
		goto k
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(A)+84))
	if f3&1073741824 == 0 {
		goto k
	}
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+87)))
	if f4&64 == 0 {
		goto k
	}
	bl = *(*int32)(unsafe.Add(a, uint32(A)+172))
	if bl == 0 {
		goto bN
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	if c3 < 1 {
		l = r
		n = U
		goto a
	}
	bm = bl + 16
	c4 = c3
bO:
	f5 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if f5 == t {
		goto O
	}
	c5 = c4 + -1
	if c5 == 0 {
		l = r
		n = U
		goto a
	}
	bm = bm + 4
	c4 = c5
	goto bO
k:
	f7 = m.Env.PyErr_GivenExceptionMatches(m, A, t)
	a = m.M
	bo = f7
	goto ao
bN:
	bn = A
bP:
	if bn == 0 {
		goto bQ
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(bn)+128))
	if c6 != t {
		bn = c6
		goto bP
	}
	goto O
bQ:
	f6 = m.G24
	bo = base.B2i32(t == f6)
	goto ao
bt:
	c8 = 0
	c9 = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if c8 <= c9 {
		da = c9
		goto bu
	}
	l = c8
	n = 1223
	goto a
bz:
	av = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if av == 0 {
		goto U
	}
	dk = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dk {
		goto U
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dl
	if dl != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
U:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aw == 0 {
		goto V
	}
	dm = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dm {
		goto V
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dn
	if dn != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
V:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ax == 0 {
		goto b
	}
	do = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < do {
		goto b
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dp
	if dp != 0 {
		goto b
	}
	eq = ax
	goto au
bx:
	df = 0
	dg = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if dg < df {
		em = k
		en = df
		eo = de
		goto av
	}
	dh = dg
	goto by
bD:
	dr = 0
	ds = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	if dr <= ds {
		du = ds
		goto bE
	}
	dt = 0
	V = dr
	W = dt
	X = dt
	Y = 1212
	goto e
bI:
	gx = m.G5
	gy = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[50])))
	gz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(gz)+72))
	if Q == gx {
		goto bR
	}
	if aD == 0 {
		goto bS
	}
	gA = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, c, aC)
	a = m.M
	f = gA
bT:
	dJ = 1215
	bq = 0
	if f == bq {
		bu = bq
		bv = dJ
		goto K
	}
	dK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dK {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = dK + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Q
	dL = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dL
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dL
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	gC = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[51])))
	if C == 0 {
		br = f
		goto bV
	}
	dM = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dM {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = dM + 1
bW:
	gD = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[47])))
	aE = m.Env.PyObject_VectorcallMethod(m, gE, b+64, int32(-2147483647), C)
	a = m.M
	dN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dN {
		goto az
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dO
	if dO != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
az:
	dP = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dP {
		goto aA
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dQ
	if dQ != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aA:
	dR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dR {
		goto aB
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dS
	if dS != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aB:
	if aE != 0 {
		goto bX
	}
	br = 0
bV:
	V = br
	W = bq
	X = br
	Y = dJ
	goto e
bG:
	gu = m.Env.PyObject_GetAttr(m, c, dv)
	a = m.M
	B = gu
	goto bH
f:
	d8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d8 {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = d8 + 1
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	gK = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gK
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	gL = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[52])))
	if E != 0 {
		goto bZ
	}
	bu = c
	bv = 1219
	goto K
aC:
	m.Env.X_Py_Dealloc(m, d7)
	a = m.M
	goto f
bR:
	if aD == 0 {
		goto b0
	}
	gF = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, c, aC)
	a = m.M
	g = gF
b1:
	dV = 1218
	bs = 0
	if g == bs {
		l = bs
		n = dV
		goto a
	}
	dW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dW {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = dW + 1
b2:
	dX = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dX
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dX
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	gH = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[52])))
	if D == 0 {
		bt = g
		goto b3
	}
	dY = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dY {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = dY + 1
b4:
	gI = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[47])))
	aF = m.Env.PyObject_VectorcallMethod(m, gJ, b+64, int32(-2147483647), D)
	a = m.M
	dZ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dZ {
		goto aD
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = d0
	if d0 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aD:
	d1 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < d1 {
		goto aE
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = d2
	if d2 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aE:
	d3 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < d3 {
		goto aF
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = d4
	if d4 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aF:
	if aF != 0 {
		goto b5
	}
	bt = 0
b3:
	V = bt
	W = bt
	X = bs
	Y = dV
	goto e
bS:
	gB = m.Env.PyObject_GetAttr(m, c, aC)
	a = m.M
	f = gB
	goto bT
bX:
	dT = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dT {
		goto f
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dU
	if dU == 0 {
		d7 = aE
		goto aC
	}
	goto f
b0:
	gG = m.Env.PyObject_GetAttr(m, c, aC)
	a = m.M
	g = gG
	goto b1
b5:
	d5 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < d5 {
		goto f
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = d6
	if d6 != 0 {
		goto f
	}
	d7 = aF
	goto aC
bZ:
	d9 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < d9 {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = d9 + 1
b6:
	gM = m.G1
	gN = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[47])))
	aG = m.Env.PyObject_VectorcallMethod(m, gN, b+64, int32(-2147483646), E)
	a = m.M
	ea = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ea {
		goto aG
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eb
	if eb != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aG:
	ec = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ec {
		goto aH
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ed
	if ed != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aH:
	if aG == 0 {
		bu = 0
		bv = 1219
		goto K
	}
	ee = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < ee {
		goto aI
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = ef
	if ef != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aI:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aH == 0 {
		goto W
	}
	eg = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eg {
		goto W
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = eh
	if eh != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
W:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aI == 0 {
		goto X
	}
	ei = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < ei {
		goto X
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = ej
	if ej != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
X:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aJ == 0 {
		goto b
	}
	ek = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < ek {
		goto b
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = el
	if el == 0 {
		eq = aJ
		goto au
	}
	goto b
	goto b
}
func Fn4607(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fD, b, a2, fE, aw, bU, a3, bV, a4, bW, a5, bX, a6, bY, fF, fG int32
	var a7, bZ, a8, b0, a9, b1, ba, b2, ax, fH, fI, fJ, fK, fL, b3, b4 int32
	var bb, b5, bc, fM, b6, b7, bd, L, N, fN, fO, fP, fQ, b8, b9, ca int32
	var v, w, V, A, fR, be, fS, W, cb, cc, fT, fU, fV, cd, B, fW int32
	var fX, bf, bg, ce, cf, cg, ch, X, ci, cj, O, ck, c, cl, cm, cn int32
	var co, bh, cp, fY, fZ, cq, cr, ay, Y, f0, cs, ct, cu, t, bi, bj int32
	var cv, e, f, y, f1, f2, cw, f3, bk, cx, bl, cy, cz, bm, bn, cA int32
	var cB, f4, f5, f6, cC, cD, cE, cF, f7, f8, cG, g, cH, cI, bo, cJ int32
	var cK, f9, ga, Z, d, cL, cM, cN, gb, gc, gd, ge, cO, cP, cQ, gf int32
	var gg, gh, gi, cR, cS, cT, bp, gj, gk, H, gl, gm, bq, br, cU, cV int32
	var cW, cX, cY, P, I, cZ, bs, gn, gp, J, c0, aa, c1, c2, c3, c4 int32
	var c5, bt, c6, c7, az, c8, gq, gr, gs, gt, c9, da, db, dc, dd, de int32
	var df, dg, gu, bu, gv, ab, dh, di, gw, gx, gy, dj, C, gz, gA, bv int32
	var bw, dk, dl, dm, dn, Q, ac, do, dp, D, dq, dr, ds, dt, ad, s int32
	var du, gB, gC, dv, aA, dw, dx, dy, dz, dA, bx, gD, gE, x, dB, dC int32
	var gF, gG, gH, dD, dE, dF, gI, by, E, dG, ae, u, gJ, bz, af, bA int32
	var dH, gK, z, dI, dJ, dK, dL, gL, bB, gM, ag, dM, dN, gN, gO, gP int32
	var dO, K, dP, dQ, dR, dS, dT, gQ, gR, R, dU, dV, dW, dX, gS, dY int32
	var dZ, d0, gT, bC, d1, d2, d3, gU, gV, bD, bE, d4, d5, d6, d7, d8 int32
	var S, ah, d9, ea, eb, ec, ed, ee, ef, bF, eg, F, ai, eh, ei, gW int32
	var gX, gY, gZ, ej, g0, g1, ek, h, el, em, g2, g3, g4, g5, en, eo int32
	var ep, eq, er, es, g6, g7, aj, et, eu, ev, aB, g8, g9, aC, ew, ex int32
	var ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, bG, bH, bI, bJ, bK, eI int32
	var eJ, eK, eL, eM, eN, eO, eP, eQ, bL, bM, bN, bO, bP, bQ, bR, bS int32
	var bT, aD, aE, aF, aG, aH, ak, T, aI, aJ, aK, eR, eS, eT, eU, aL int32
	var aM, aN, aO, aP, aQ, aR, aS, eV, eW, eX, eY, eZ, e0, e1, e2, e3 int32
	var e4, e5, U, i, j, k, l, n, o, p, q, r, e6, al, am, an int32
	var G, ao, ap, aq, ar, as, e7, e8, e9, fa, fb, fc, fd, fe, ff, fg int32
	var fh, fi, fj, fk, aT, fl, fm, aU, fn, fo, aV, fp, fq, aW, fr, fs int32
	var at, aX, ha, hb, hc, aY, ft, fu, aZ, fv, fw, a0, fx, fy, a1, fz int32
	var fA, fB, au, av int32
	var fC, hd, he int64
	_, _ = fJ, hc
	fD = m.G0
	b = fD - 112
	m.G0 = b
	fC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fC
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fC
	a2 = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fE
	hd = *(*int64)(unsafe.Add(a, uint32(a2)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(a2)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = he
	if l3 == 0 {
		goto I
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aw < 0 {
		goto d
	}
	if aw == 0 {
		goto I
	}
	bU = l1 + l2<<2
	switch l2 {
	case 0:
		goto aH
	case 1:
		goto J
	case 2:
		goto K
	case 3:
		goto L
	case 4:
		goto aI
	default:
	}
aJ:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	ax = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ax + 51710
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ax + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ax + 27635
	fH = m.G15
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	fJ = m.Env.PyErr_Format(m, fI, ax+124861, b)
	a = m.M
e:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aZ == 0 {
		goto l
	}
	fv = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fv {
		goto l
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fw
	if fw != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
l:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if a0 == 0 {
		goto m
	}
	fx = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fx {
		goto m
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fy
	if fy != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
m:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if a1 == 0 {
		goto n
	}
	fz = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fz {
		goto n
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = fA
	if fA != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
n:
	fB = m.G1
	Fn4518(m, fB+51669, 147, fB+3249)
	a = m.M
	au = b
	av = 0
f:
	m.G0 = au + 112
	return av
d:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aY == 0 {
		goto e
	}
	ft = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < ft {
		goto e
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = fu
	if fu != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	aX = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aX + 51710
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aX + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aX + 27635
	ha = m.G15
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	hc = m.Env.PyErr_Format(m, hb, aX+124861, b+32)
	a = m.M
	goto d
aK:
	at = N + 2
	goto b
aL:
	at = N + 3
	goto b
g:
	ca = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(b)+108))
	w = *(*int32)(unsafe.Add(a, uint32(b)+104))
	V = *(*int32)(unsafe.Add(a, uint32(b)+100))
	A = *(*int32)(unsafe.Add(a, uint32(b)+96))
	fR = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[56])))
	be = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[57])))
	fS = *(*int32)(unsafe.Add(a, uint32(be)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, fR, be, fS)
	a = m.M
	if W == 0 {
		goto aM
	}
	cb = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cb {
		B = W
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = cb + 1
	B = W
M:
	fW = *(*int32)(unsafe.Add(a, uint32(B)+4))
	fX = m.G12
	if fW == fX {
		goto aN
	}
	X = B
	ci = -2147483648
	cj = b + 68
	O = 0
aO:
	ck = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ck
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = O
	c = Fn4517(m, X, cj, ci)
	a = m.M
	if O == ck {
		goto o
	}
	cl = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cl {
		goto o
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cm
	if cm != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
o:
	cn = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cn {
		goto N
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = co
	if co != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
N:
	bh = 0
	if c == bh {
		e5 = bh
		goto O
	}
	cp = *(*int32)(unsafe.Add(a, uint32(V)+4))
	fY = m.G14
	if cp == fY {
		goto aP
	}
	fZ = m.G13
	if cp != fZ {
		goto aQ
	}
aP:
	cq = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cq {
		cr = 0
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = cq + 1
	cr = 0
aR:
	cu = 0
	t = V
	bi = cr
aS:
	bj = b + 68
	cv = 0
	e = cv
	f = cv
	y = cu
h:
	if bi != 0 {
		goto aT
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	f2 = m.G14
	cw = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if f1 != f2 {
		goto aU
	}
	if cw <= y {
		goto i
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(f3+y<<2)))
	cx = *(*int32)(unsafe.Add(a, uint32(bk)))
	if cx < 1073741824 {
		cz = cx
		bm = bk
		goto P
	}
	bn = bk
Q:
	F = bn
	ai = y + 1
aV:
	if f == 0 {
		goto p
	}
	eh = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eh {
		goto p
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ei
	if ei != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	gW = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[58])))
	gY = m.Env.PyObject_GetOptionalAttr(m, F, gX, b+64)
	a = m.M
	if gY != 0 {
		goto aW
	}
	gZ = m.G5
	ej = *(*int32)(unsafe.Add(a, uint32(gZ)))
	if 1073741823 < ej {
		goto aX
	}
	g0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(g0))) = ej + 1
aX:
	g1 = m.G5
	h = g1
aY:
	if e == 0 {
		goto q
	}
	el = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < el {
		goto q
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = em
	if em != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	g2 = m.G18
	if h == g2 {
		goto R
	}
	g3 = m.G17
	if h == g3 {
		goto R
	}
	g4 = m.G5
	if h != g4 {
		goto aZ
	}
R:
	g5 = m.G18
	ep = base.B2i32(h == g5)
a0:
	if ep == 0 {
		e = h
		f = F
		y = ai
		goto h
	}
	eq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eq {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eq + 1
a1:
	er = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < er {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = er + 1
a2:
	es = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = es
	g6 = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	aj = m.Env.PyObject_VectorcallMethod(m, g7, b+64, int32(-2147483647), es)
	a = m.M
	et = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < et {
		goto S
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eu
	if eu != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
S:
	ev = 173
	if aj != 0 {
		goto a3
	}
	aB = 0
	bL = aB
	bM = h
	bN = F
	bO = aB
	bP = t
	bQ = c
	bR = ev
	bS = aB
	bT = aB
T:
	aD = bL
	aE = bM
	aF = bN
	aG = 0
	aH = bO
	ak = bP
	T = bQ
	aI = bR
	aJ = bS
	aK = bT
U:
	eR = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < eR {
		goto V
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = eS
	if eS != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
V:
	if T == 0 {
		goto r
	}
	eT = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eT {
		goto r
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = eU
	if eU != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
r:
	if aG == 0 {
		i = aD
		j = aE
		k = aF
		l = b
		n = aH
		o = c
		p = aI
		q = aJ
		r = aK
		goto a
	}
	aL = aD
	aM = aE
	aN = aF
	aO = aG
	aP = aH
	aQ = aI
	aR = aJ
	aS = aK
a4:
	eV = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < eV {
		i = aL
		j = aM
		k = aN
		l = b
		n = aP
		o = c
		p = aQ
		q = aR
		r = aS
		goto a
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = eW
	if eW != 0 {
		i = aL
		j = aM
		k = aN
		l = b
		n = aP
		o = c
		p = aQ
		q = aR
		r = aS
		goto a
	}
	eX = aL
	eY = aM
	eZ = aN
	e0 = aO
	e1 = aP
	e2 = aQ
	e3 = aR
	e4 = aS
a5:
	m.Env.X_Py_Dealloc(m, e0)
	a = m.M
	i = eX
	j = eY
	k = eZ
	l = b
	n = e1
	o = c
	p = e2
	q = e3
	r = e4
a:
	e6 = m.G1
	Fn4518(m, e6+51669, p, e6+3249)
	a = m.M
	al = i
	am = j
	an = k
	G = l
	ao = 0
	ap = n
	aq = o
	ar = q
	as = r
a6:
	if aq == 0 {
		goto s
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < e7 {
		goto s
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = e8
	if e8 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
s:
	if an == 0 {
		goto t
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < e9 {
		goto t
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = fa
	if fa != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
t:
	if am == 0 {
		goto u
	}
	fb = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < fb {
		goto u
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = fc
	if fc != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
u:
	if as == 0 {
		goto v
	}
	fd = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < fd {
		goto v
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = fe
	if fe != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
v:
	if ap == 0 {
		goto w
	}
	ff = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ff {
		goto w
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fg
	if fg != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
w:
	if ar == 0 {
		goto x
	}
	fh = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < fh {
		goto x
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = fi
	if fi != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
x:
	if al == 0 {
		goto y
	}
	fj = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fj {
		goto y
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = fk
	if fk != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
y:
	aT = *(*int32)(unsafe.Add(a, uint32(G)+96))
	if aT == 0 {
		goto z
	}
	fl = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fl {
		goto z
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = fm
	if fm != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
z:
	aU = *(*int32)(unsafe.Add(a, uint32(G)+100))
	if aU == 0 {
		goto A
	}
	fn = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < fn {
		goto A
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = fo
	if fo != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
A:
	aV = *(*int32)(unsafe.Add(a, uint32(G)+104))
	if aV == 0 {
		goto B
	}
	fp = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < fp {
		goto B
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = fq
	if fq != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
B:
	aW = *(*int32)(unsafe.Add(a, uint32(G)+108))
	if aW == 0 {
		au = G
		av = ao
		goto f
	}
	fr = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < fr {
		au = G
		av = ao
		goto f
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = fs
	if fs != 0 {
		au = G
		av = ao
		goto f
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
	au = G
	av = ao
	goto f
W:
	b3 = 0
	b4 = (b3 - l2) & 3
	if b4 == b3 {
		bd = l2
		goto a7
	}
	bb = b + 96 + l2<<2
	b5 = b4
	bc = l2
a8:
	fM = *(*int32)(unsafe.Add(a, uint32(bb)))
	if fM == 0 {
		at = bc
		goto b
	}
	b6 = bc + 1
	b7 = b5 + -1
	if b7 != 0 {
		bb = bb + 4
		b5 = b7
		bc = b6
		goto a8
	}
	bd = b6
a7:
	if uint32(l2+-1) < 3 {
		goto g
	}
	L = b + 96 + bd<<2
	N = bd
a9:
	fN = *(*int32)(unsafe.Add(a, uint32(L)))
	if fN == 0 {
		at = N
		goto b
	}
	fO = *(*int32)(unsafe.Add(a, uint32(L+4)))
	if fO != 0 {
		goto ba
	}
	at = N + 1
	goto b
aH:
	fK = m.G1
	fL = Fn4602(m, l3, bU, b+64, b+96, l2, aw, fK+51710)
	a = m.M
	if fL < 0 {
		goto d
	}
	goto W
I:
	if l2 != 4 {
		goto aJ
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bZ = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < bZ {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = bZ + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < b0 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = b0 + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < b1 {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = b1 + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < b2 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = b2 + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ba
	goto g
J:
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bY = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < bY {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = bY + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a6
	fF = m.G1
	fG = Fn4602(m, l3, bU, b+64, b+96, l2, aw, fF+51710)
	a = m.M
	if fG < 0 {
		goto d
	}
	if 3 < uint32(l2) {
		goto g
	}
	goto W
K:
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < bX {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = bX + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a5
	goto J
L:
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < bW {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = bW + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a4
	goto K
aI:
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bV = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < bV {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = bV + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a3
	goto L
ba:
	fP = *(*int32)(unsafe.Add(a, uint32(L+8)))
	if fP == 0 {
		goto aK
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(L+12)))
	if fQ == 0 {
		goto aL
	}
	b8 = 4
	b9 = N + b8
	if b9 != b8 {
		L = L + 16
		N = b9
		goto a9
	}
	goto g
O:
	U = 0
	i = e5
	j = U
	k = U
	l = b
	n = U
	o = U
	p = 169
	q = U
	r = U
	goto a
X:
	e5 = 0
	goto O
aM:
	cc = m.Env.PyErr_Occurred(m)
	a = m.M
	if cc == 0 {
		goto bj
	}
	fT = m.G22
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	fV = m.Env.PyErr_GivenExceptionMatches(m, cc, fU)
	a = m.M
	if fV == 0 {
		goto X
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bj:
	cd = Fn4521(m, be)
	a = m.M
	if cd == 0 {
		goto X
	}
	B = cd
	goto M
aN:
	bf = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(B)+12))
	ce = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < ce {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = ce + 1
bk:
	cf = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < cf {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = cf + 1
bl:
	cg = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cg {
		goto Y
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ch
	if ch != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
Y:
	X = bf
	ci = 1
	cj = b + 64
	O = bg
	goto aO
Z:
	eQ = 0
	bL = eQ
	bM = eJ
	bN = eK
	bO = eL
	bP = eM
	bQ = eQ
	bR = eN
	bS = eO
	bT = eP
	goto T
C:
	eI = 0
	eJ = bG
	eK = bH
	eL = eI
	eM = bI
	eN = bJ
	eO = eI
	eP = bK
	goto Z
aa:
	bG = eE
	bH = eF
	bI = eG
	bJ = eH
	bK = 0
	goto C
aQ:
	ay = m.Env.PyObject_GetIter(m, V)
	a = m.M
	if ay == 0 {
		Y = 0
		i = bh
		j = Y
		k = Y
		l = b
		n = Y
		o = c
		p = 170
		q = Y
		r = Y
		goto a
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(f0)+112))
	if cs != 0 {
		cu = -1
		t = ay
		bi = cs
		goto aS
	}
	ct = 0
	eE = ct
	eF = ct
	eG = ay
	eH = 170
	goto aa
bm:
	bG = h
	bH = F
	bI = t
	bJ = eC
	bK = eD
	goto C
i:
	cC = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cC {
		goto ab
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cD
	if cD != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ab:
	cE = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cE {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = cE + 1
bn:
	cF = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f7
	f8 = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w
	cG = 0
	g = m.Env.PyObject_VectorcallMethod(m, f8, b+64, int32(-2147483646), cG)
	a = m.M
	cH = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cH {
		goto ac
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cI
	if cI != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ac:
	if g != 0 {
		goto bo
	}
	bo = 0
	i = cG
	j = e
	k = f
	l = b
	n = bo
	o = c
	p = 175
	q = bo
	r = bo
	goto a
aT:
	cA = m.T0[bi].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	if cA != 0 {
		F = cA
		ai = y
		goto aV
	}
	cB = m.Env.PyErr_Occurred(m)
	a = m.M
	if cB == 0 {
		goto i
	}
	f4 = m.G25
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	f6 = Fn4540(m, cB, f5)
	a = m.M
	if f6 != 0 {
		goto bp
	}
	eE = e
	eF = f
	eG = t
	eH = 170
	goto aa
P:
	*(*int32)(unsafe.Add(a, uint32(bm))) = cz + 1
	bn = bm
	goto Q
aU:
	if cw <= y {
		goto i
	}
	bl = *(*int32)(unsafe.Add(a, uint32(t+16+y<<2)))
	cy = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < cy {
		bn = bl
		goto Q
	}
	cz = cy
	bm = bl
	goto P
bp:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto i
bo:
	cJ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cJ {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = cJ + 1
bq:
	cK = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f9
	ga = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w
	Z = 0
	d = m.Env.PyObject_VectorcallMethod(m, ga, b+64, int32(-2147483646), Z)
	a = m.M
	cL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cL {
		goto ad
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cM
	if cM != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ad:
	if d == 0 {
		cN = 0
		i = Z
		j = e
		k = f
		l = b
		n = cN
		o = c
		p = 176
		q = cN
		r = g
		goto a
	}
	gb = m.G18
	if g == gb {
		goto ae
	}
	gc = m.G17
	if g == gc {
		goto ae
	}
	gd = m.G5
	if g != gd {
		goto br
	}
ae:
	ge = m.G18
	cQ = base.B2i32(g == ge)
bs:
	if cQ == 0 {
		goto af
	}
	gf = m.G18
	if d == gf {
		goto ag
	}
	gg = m.G17
	if d == gg {
		goto ag
	}
	gh = m.G5
	if d != gh {
		goto bt
	}
ag:
	gi = m.G18
	cT = base.B2i32(d == gi)
bu:
	if cT == 0 {
		goto af
	}
	bp = 179
	gj = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[62])))
	H = Fn4512(m, gk)
	a = m.M
	if H != 0 {
		goto bv
	}
	i = Z
	j = e
	k = f
	l = b
	n = d
	o = c
	p = bp
	q = 0
	r = g
	goto a
ah:
	i = 0
	j = e
	k = f
	l = b
	n = d
	o = c
	p = 178
	q = eg
	r = g
	goto a
br:
	cO = 0
	cP = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if cP < cO {
		eg = cO
		goto ah
	}
	cQ = cP
	goto bs
ai:
	if de == 0 {
		goto bw
	}
	df = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < df {
		s = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = df + 1
	s = d
c:
	du = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < du {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = du + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	gB = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	dv = 0
	aA = m.Env.PyObject_VectorcallMethod(m, gC, b+64, int32(-2147483646), dv)
	a = m.M
	dw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dw {
		goto aj
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dx
	if dx != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aj:
	if aA != 0 {
		goto by
	}
	i = dv
	j = e
	k = f
	l = b
	n = d
	o = c
	p = 183
	q = s
	r = g
	goto a
bz:
	db = 0
	if I == db {
		goto D
	}
	dc = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dc {
		goto D
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dd
	if dd != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
D:
	aL = db
	aM = e
	aN = f
	aO = P
	aP = d
	aQ = 179
	aR = 0
	aS = g
	goto a4
af:
	gq = m.G18
	if d == gq {
		goto ak
	}
	gr = m.G17
	if d == gr {
		goto ak
	}
	gs = m.G5
	if d != gs {
		goto bA
	}
ak:
	gt = m.G18
	de = base.B2i32(d == gt)
	goto ai
bt:
	cR = 0
	cS = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if cS < cR {
		eg = cR
		goto ah
	}
	cT = cS
	goto bu
bv:
	gl = *(*int32)(unsafe.Add(a, uint32(H)+4))
	gm = m.G12
	if gl == gm {
		goto bB
	}
	cY = -2147483647
	P = H
	I = 0
	cZ = bj
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = I
	bs = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gn
	gp = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gp
	J = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[66])))
	if J == 0 {
		goto bz
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < c0 {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = c0 + 1
bD:
	aa = m.Env.PyObject_Vectorcall(m, P, cZ, cY, J)
	a = m.M
	Fn4501(m, I)
	a = m.M
	c1 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < c1 {
		goto al
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = c2
	if c2 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
al:
	c3 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < c3 {
		goto am
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = c4
	if c4 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
am:
	c5 = 0
	if aa != 0 {
		goto bE
	}
	i = c5
	j = e
	k = f
	l = b
	n = d
	o = c
	p = bp
	q = 0
	r = g
	goto a
bB:
	bq = *(*int32)(unsafe.Add(a, uint32(H)+8))
	br = *(*int32)(unsafe.Add(a, uint32(H)+12))
	cU = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < cU {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = cU + 1
bF:
	cV = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < cV {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = cV + 1
bG:
	cW = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cW {
		goto an
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cX
	if cX != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
an:
	cY = 2
	P = bq
	I = br
	cZ = b + 64
	goto bC
bE:
	bt = 0
	Fn4551(m, aa, bt, bt, bt)
	a = m.M
	c6 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if !(c6 <= 1073741823) {
		i = c5
		j = e
		k = f
		l = b
		n = d
		o = c
		p = bp
		q = 0
		r = g
		goto a
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = c7
	az = 0
	c8 = 179
	if c7 == az {
		eX = az
		eY = e
		eZ = f
		e0 = aa
		e1 = d
		e2 = c8
		e3 = az
		e4 = g
		goto a5
	}
	i = az
	j = e
	k = f
	l = b
	n = d
	o = c
	p = c8
	q = 0
	r = g
	goto a
bA:
	c9 = 0
	da = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if c9 <= da {
		de = da
		goto ai
	}
	i = 0
	j = e
	k = f
	l = b
	n = d
	o = c
	p = 181
	q = c9
	r = g
	goto a
E:
	i = bF
	j = e
	k = f
	l = b
	n = d
	o = c
	p = 181
	q = 0
	r = g
	goto a
bw:
	dg = m.G1
	gu = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[56])))
	bu = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[67])))
	gv = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, gu, bu, gv)
	a = m.M
	if ab == 0 {
		goto bH
	}
	dh = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dh {
		C = ab
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = dh + 1
	C = ab
ao:
	gz = *(*int32)(unsafe.Add(a, uint32(C)+4))
	gA = m.G12
	if gz == gA {
		goto bI
	}
	Q = 0
	ac = C
	do = -2147483647
	dp = bj
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Q
	D = Fn4517(m, ac, dp, do)
	a = m.M
	if Q == 0 {
		goto F
	}
	dq = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dq {
		goto F
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dr
	if dr != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
F:
	ds = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ds {
		goto ap
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dt
	if dt != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ap:
	if D != 0 {
		goto bK
	}
	bF = 0
	goto E
bH:
	di = m.Env.PyErr_Occurred(m)
	a = m.M
	if di == 0 {
		goto bL
	}
	gw = m.G22
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	gy = m.Env.PyErr_GivenExceptionMatches(m, di, gx)
	a = m.M
	if gy == 0 {
		bF = Z
		goto E
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bL:
	dj = Fn4521(m, bu)
	a = m.M
	if dj == 0 {
		bF = Z
		goto E
	}
	C = dj
	goto ao
bI:
	bv = *(*int32)(unsafe.Add(a, uint32(C)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(C)+12))
	dk = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < dk {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = dk + 1
bM:
	dl = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < dl {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = dl + 1
bN:
	dm = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dm {
		goto aq
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dn
	if dn != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aq:
	Q = bw
	ac = bv
	do = 2
	dp = b + 64
	goto bJ
bK:
	ad = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ad {
		s = D
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ad + 1
	if ad == 1073741823 {
		s = D
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ad
	if ad != 0 {
		s = D
		goto c
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	s = D
	goto c
by:
	dy = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dy {
		goto ar
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dz
	if dz != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
ar:
	dA = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dA {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = dA + 1
bO:
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bx
	gD = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
	x = m.Env.PyObject_VectorcallMethod(m, gE, b+64, int32(-2147483647), bx)
	a = m.M
	dB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dB {
		goto as
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dC
	if dC != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
as:
	if x == 0 {
		i = bx
		j = e
		k = f
		l = b
		n = d
		o = c
		p = 185
		q = s
		r = g
		goto a
	}
	gF = *(*int32)(unsafe.Add(a, uint32(x)+4))
	gG = m.G14
	if gF != gG {
		goto at
	}
	gH = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, x)
	a = m.M
	if gH == 0 {
		goto at
	}
	dD = *(*int32)(unsafe.Add(a, uint32(x)))
	if dD <= 1073741823 {
		goto bP
	}
	u = x
j:
	gJ = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if 1 <= gJ {
		goto bQ
	}
	bC = 0
bR:
	d1 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < d1 {
		goto au
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = d2
	if d2 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
au:
	d3 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < d3 {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = d3 + 1
bS:
	gU = *(*int32)(unsafe.Add(a, uint32(A)+4))
	gV = m.G12
	if gU == gV {
		goto bT
	}
	d8 = -2147483647
	S = 0
	ah = A
	d9 = bj
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	ea = Fn4517(m, ah, d9, d8)
	a = m.M
	if S == 0 {
		goto G
	}
	eb = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eb {
		goto G
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ec
	if ec != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
G:
	ed = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ed {
		goto av
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ee
	if ee != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
av:
	if ea != 0 {
		al = bC
		am = e
		an = f
		G = b
		ao = ea
		ap = d
		aq = c
		ar = s
		as = g
		goto a6
	}
	i = bC
	j = e
	k = f
	l = b
	n = d
	o = c
	p = 189
	q = s
	r = g
	goto a
aw:
	if 1073741823 < by {
		goto ax
	}
	dG = by + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dG
	if dG != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ax:
	ae = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ae {
		u = E
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ae + 1
	if ae == 1073741823 {
		u = E
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ae
	if ae != 0 {
		u = E
		goto j
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	u = E
	goto j
at:
	dF = m.Env.PySequence_List(m, x)
	a = m.M
	if dF != 0 {
		goto bV
	}
	eJ = e
	eK = f
	eL = d
	eM = x
	eN = 185
	eO = s
	eP = g
	goto Z
bP:
	dE = dD + 1
	*(*int32)(unsafe.Add(a, uint32(x))) = dE
	by = dE
	E = x
	goto aw
bV:
	gI = *(*int32)(unsafe.Add(a, uint32(x)))
	by = gI
	E = dF
	goto aw
ay:
	bL = z
	bM = e
	bN = f
	bO = d
	bP = u
	bQ = 0
	bR = ef
	bS = s
	bT = g
	goto T
az:
	ef = 186
	goto ay
bQ:
	bz = 0
	af = bz
	bA = bz
	dH = bz
bW:
	gK = *(*int32)(unsafe.Add(a, uint32(u)+12))
	z = *(*int32)(unsafe.Add(a, uint32(gK+bA)))
	dI = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dI {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = dI + 1
bX:
	if af == 0 {
		goto H
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dJ {
		goto H
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dK
	if dK != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
H:
	dL = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[56])))
	bB = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[69])))
	gM = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, gL, bB, gM)
	a = m.M
	if ag == 0 {
		goto bY
	}
	dM = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dM {
		K = ag
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = dM + 1
	K = ag
aA:
	dP = 0
	dQ = m.Env.PySequence_Contains(m, K, z)
	a = m.M
	if dP <= dQ {
		goto bZ
	}
	aD = z
	aE = e
	aF = f
	aG = K
	aH = d
	ak = u
	T = dP
	aI = 186
	aJ = s
	aK = g
	goto U
b0:
	bC = z
	goto bR
bY:
	dN = m.Env.PyErr_Occurred(m)
	a = m.M
	if dN == 0 {
		goto b1
	}
	gN = m.G22
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	gP = m.Env.PyErr_GivenExceptionMatches(m, dN, gO)
	a = m.M
	if gP == 0 {
		goto az
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b1:
	dO = Fn4521(m, bB)
	a = m.M
	if dO == 0 {
		goto az
	}
	K = dO
	goto aA
bZ:
	dR = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dR {
		goto aB
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dS
	if dS != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aB:
	if dQ != 1 {
		goto k
	}
	dT = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dT {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = dT + 1
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = z
	gQ = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
	R = m.Env.PyObject_VectorcallMethod(m, gR, b+64, int32(-2147483646), int32(0))
	a = m.M
	dU = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dU {
		goto aC
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dV
	if dV != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aC:
	dW = 187
	if R == 0 {
		ef = dW
		goto ay
	}
	dX = 0
	gS = m.Env.PyObject_SetItem(m, c, z, R)
	a = m.M
	if dX <= gS {
		goto b3
	}
	aD = z
	aE = e
	aF = f
	aG = R
	aH = d
	ak = u
	T = dX
	aI = dW
	aJ = s
	aK = g
	goto U
k:
	d0 = dH + 1
	gT = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if d0 < gT {
		af = z
		bA = bA + 4
		dH = d0
		goto bW
	}
	goto b0
b3:
	dY = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dY {
		goto k
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dZ
	if dZ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto k
bT:
	bD = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(A)+12))
	d4 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < d4 {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = d4 + 1
b4:
	d5 = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < d5 {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = d5 + 1
b5:
	d6 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < d6 {
		goto aD
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = d7
	if d7 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aD:
	d8 = 2
	S = bE
	ah = bD
	d9 = b + 64
	goto bU
aW:
	ek = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ek != 0 {
		h = ek
		goto aY
	}
	bG = e
	bH = F
	bI = t
	bJ = 171
	bK = 0
	goto C
aE:
	goto bm
aZ:
	en = 0
	eo = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if en <= eo {
		ep = eo
		goto a0
	}
	eC = 172
	eD = en
	goto aE
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aj
	g8 = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aC = m.Env.PyObject_VectorcallMethod(m, g9, b+64, int32(-2147483646), int32(0))
	a = m.M
	ew = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ew {
		goto aF
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ex
	if ex != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aF:
	ey = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ey {
		goto aG
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ez
	if ez != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aG:
	if aC == 0 {
		eC = ev
		eD = 0
		goto aE
	}
	eA = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < eA {
		e = h
		f = F
		y = ai
		goto h
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = eB
	if eB != 0 {
		e = h
		f = F
		y = ai
		goto h
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	e = h
	f = F
	y = ai
	goto h
}
func Fn6031(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fq, b, bT, fr, az, bU, a0, bV, a1, bW, fs, ft, a2, bX, a3, bY int32
	var aA, fu, fv, fw, fx, fy, bZ, a4, a5, b0, fz, b1, b2, a6, J, K int32
	var fA, fB, fC, fD, b3, b4, d, c, fE, a7, fF, W, b5, b6, fG, fH int32
	var fI, b7, t, fJ, fK, a8, a9, b8, b9, ca, cb, X, cc, L, cd, h int32
	var ce, cf, cg, ch, ci, cj, fL, fM, fN, fO, ck, cl, cm, cn, co, fP int32
	var cp, fQ, ba, fR, Y, cq, cr, fS, fT, fU, cs, j, fV, ct, fW, cu int32
	var fX, fY, u, cv, cw, fZ, cx, f0, cy, f1, f2, v, cz, cA, cB, f3 int32
	var cC, f4, cD, f5, f6, k, cE, cF, cG, cH, f7, f8, f9, ga, l, bb int32
	var bc, cI, cJ, gb, gc, bd, be, cK, cL, cM, cN, Z, N, cO, cP, aa int32
	var cQ, cR, cS, cT, bf, gd, ge, bg, bh, cU, cV, cW, cX, O, cY, cZ int32
	var ab, c0, c1, c2, c3, c4, c5, c6, c7, c8, gf, bi, gg, ac, c9, da int32
	var gh, gi, gj, db, w, gk, gl, bj, bk, dc, dd, de, df, P, ad, dg int32
	var dh, e, di, dj, dk, dl, dm, bl, gm, dn, gn, gp, bm, gq, gr, do int32
	var bn, dp, dq, dr, gs, ds, gt, dt, gu, gv, gw, bo, gx, gy, du, aB int32
	var dv, dw, gz, gA, dx, gB, dy, gC, f, dz, gD, bp, gE, ae, dA, dB int32
	var gF, gG, gH, dC, x, gI, dD, dE, bq, dF, Q, gJ, gK, br, bs, dG int32
	var dH, dI, dJ, af, R, dK, dL, z, dM, dN, dO, dP, dQ, dR, gL, dS int32
	var gM, bt, gN, ag, dT, dU, gO, gP, gQ, dV, n, gR, dW, gS, dX, gT int32
	var gU, S, dY, gV, gW, bu, bv, dZ, d0, d1, d2, T, d3, d4, ah, g int32
	var d5, d6, d7, d8, d9, ea, gX, gY, gZ, g0, eb, bw, ec, ed, ee, A int32
	var ef, eg, g1, g2, aC, eh, ei, ej, ek, B, el, g3, bx, g4, ai, em int32
	var en, g5, g6, g7, eo, i, g8, ep, g9, eq, ha, hb, y, er, hc, es int32
	var hd, et, he, hf, U, eu, ev, ew, hg, hh, by, bz, ex, ey, ez, eA int32
	var aj, V, eB, eC, ak, eD, eE, eF, eG, eH, eI, eJ, eK, eL, aD, aE int32
	var eM, eN, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, aF, bK, bL, bM int32
	var eO, eP, aG, aH, aI, aJ, aK, aL, aM, aN, eQ, eR, al, am, an, ao int32
	var ap, aq, ar, aO, aP, aQ, aR, aS, aT, aU, eS, eT, D, E, F, G int32
	var H, I, eU, eV, eW, eX, eY, eZ, e0, e1, bN, bO, bP, bQ, bR, bS int32
	var e2, e3, e4, e5, e6, e7, o, p, q, r, s, e8, as, at, au, av int32
	var aw, e9, fa, fb, fc, fd, fe, ff, fg, C, aV, fh, fi, aW, fj, fk int32
	var ax, aX, hi, hj, hk, aY, fl, fm, aZ, fn, fo, fp, ay int32
	var hl int64
	_, _ = fw, hk
	fq = m.G0
	b = fq - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	bT = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fr
	hl = *(*int64)(unsafe.Add(a, uint32(bT)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hl
	if l3 == 0 {
		goto B
	}
	az = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if az < 0 {
		goto d
	}
	if az == 0 {
		goto B
	}
	bU = l1 + l2<<2
	switch l2 {
	case 0:
		goto aF
	case 1:
		goto C
	case 2:
		goto aG
	default:
	}
aH:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	aA = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aA + 82747
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aA + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aA + 27635
	fu = m.G15
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	fw = m.Env.PyErr_Format(m, fv, aA+124861, b)
	a = m.M
e:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aZ == 0 {
		goto k
	}
	fn = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fn {
		goto k
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fo
	if fo != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
k:
	fp = m.G1
	Fn5700(m, fp+82696, 834, fp+3818)
	a = m.M
	ay = 0
f:
	m.G0 = b + 80
	return ay
d:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aY == 0 {
		goto e
	}
	fl = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fl {
		goto e
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = fm
	if fm != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aX = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aX + 82747
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aX + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aX + 27635
	hi = m.G15
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	hk = m.Env.PyErr_Format(m, hj, aX+124861, b+32)
	a = m.M
	goto d
aI:
	ax = J + 2
	goto b
aJ:
	ax = J + 3
	goto b
g:
	b4 = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(b)+60))
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	fE = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[73])))
	a7 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[74])))
	fF = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, fE, a7, fF)
	a = m.M
	if W == 0 {
		goto aK
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < b5 {
		t = W
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = b5 + 1
	t = W
D:
	fJ = *(*int32)(unsafe.Add(a, uint32(t)+4))
	fK = m.G12
	if fJ == fK {
		goto aL
	}
	X = t
	cc = b + 68
	L = 0
	cd = -2147483647
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = L
	h = Fn5687(m, X, cc, cd)
	a = m.M
	if L == 0 {
		goto l
	}
	ce = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ce {
		goto l
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cf
	if cf != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
l:
	cg = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cg {
		goto E
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ch
	if ch != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
E:
	ci = 858
	cj = 0
	if h == cj {
		bS = ci
		goto m
	}
	fL = m.G18
	if h == fL {
		goto F
	}
	fM = m.G17
	if h == fM {
		goto F
	}
	fN = m.G5
	if h != fN {
		goto aN
	}
F:
	fO = m.G18
	cm = base.B2i32(h == fO)
aO:
	cn = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cn {
		goto G
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = co
	if co != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
G:
	fP = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[73])))
	if cm == 0 {
		goto aP
	}
	fQ = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[75])))
	fR = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, cp, ba, fR)
	a = m.M
	if Y == 0 {
		goto aQ
	}
	cq = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cq {
		j = Y
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = cq + 1
	j = Y
H:
	fV = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[76])))
	fW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(fW)+72))
	if cu == 0 {
		goto aR
	}
	fX = m.T0[cu].(func(*base.Module, int32, int32) int32)(m, c, ct)
	a = m.M
	u = fX
aS:
	cv = 0
	if u != 0 {
		goto aT
	}
	cw = 0
	bb = cw
	bc = cw
I:
	bA = 0
	bB = bb
	bC = cv
	bD = bc
J:
	bE = 0
	bF = bA
	bG = bE
	bH = bB
	bI = bE
	bJ = 860
	aF = j
	bK = bC
	bL = bD
	bM = bE
aU:
	eO = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < eO {
		goto K
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = eP
	if eP != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
K:
	if bF == 0 {
		al = bG
		am = bH
		an = bI
		ao = bJ
		ap = bK
		aq = bL
		ar = bM
		goto n
	}
	aG = bF
	aH = bG
	aI = bH
	aJ = bI
	aK = bJ
	aL = bK
	aM = bL
	aN = bM
aV:
	eQ = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < eQ {
		al = aH
		am = aI
		an = aJ
		ao = aK
		ap = aL
		aq = aM
		ar = aN
		goto n
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = eR
	if eR != 0 {
		al = aH
		am = aI
		an = aJ
		ao = aK
		ap = aL
		aq = aM
		ar = aN
		goto n
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	al = aH
	am = aI
	an = aJ
	ao = aK
	ap = aL
	aq = aM
	ar = aN
n:
	if aq == 0 {
		D = al
		E = am
		F = an
		G = ao
		H = ap
		I = ar
		goto o
	}
	aO = al
	aP = am
	aQ = an
	aR = ao
	aS = ap
	aT = aq
	aU = ar
aW:
	eS = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eS {
		D = aO
		E = aP
		F = aQ
		G = aR
		H = aS
		I = aU
		goto o
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = eT
	if eT != 0 {
		D = aO
		E = aP
		F = aQ
		G = aR
		H = aS
		I = aU
		goto o
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	D = aO
	E = aP
	F = aQ
	G = aR
	H = aS
	I = aU
o:
	if E == 0 {
		bN = D
		bO = F
		bP = G
		bQ = H
		bR = I
		goto L
	}
	eU = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eU {
		bN = D
		bO = F
		bP = G
		bQ = H
		bR = I
		goto L
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eV
	if eV != 0 {
		o = I
		p = F
		q = D
		r = H
		s = G
		goto a
	}
	eW = D
	eX = E
	eY = F
	eZ = G
	e0 = H
	e1 = I
aX:
	m.Env.X_Py_Dealloc(m, eX)
	a = m.M
	bN = eW
	bO = eY
	bP = eZ
	bQ = e0
	bR = e1
L:
	o = bR
	p = bO
	q = bN
	r = bQ
	s = bP
a:
	e8 = m.G1
	Fn5700(m, e8+82696, s, e8+3818)
	a = m.M
	as = o
	at = 0
	au = p
	av = q
	aw = r
aY:
	if au == 0 {
		goto p
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < e9 {
		goto p
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = fa
	if fa != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
p:
	if as == 0 {
		goto q
	}
	fb = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < fb {
		goto q
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = fc
	if fc != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
q:
	if av == 0 {
		goto r
	}
	fd = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < fd {
		goto r
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = fe
	if fe != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
r:
	if aw == 0 {
		C = at
		goto h
	}
	ff = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ff {
		C = at
		goto h
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = fg
	if fg != 0 {
		C = at
		goto h
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	C = at
h:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aV == 0 {
		goto s
	}
	fh = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < fh {
		goto s
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = fi
	if fi != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
s:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aW == 0 {
		ay = C
		goto f
	}
	fj = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < fj {
		ay = C
		goto f
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = fk
	if fk != 0 {
		ay = C
		goto f
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
	ay = C
	goto f
M:
	bZ = (2 - l2) & 3
	if bZ == 0 {
		a6 = l2
		goto aZ
	}
	a4 = l2
	a5 = b + 56 + l2<<2
	b0 = bZ
a0:
	fz = *(*int32)(unsafe.Add(a, uint32(a5)))
	if fz == 0 {
		ax = a4
		goto b
	}
	b1 = a4 + 1
	b2 = b0 + -1
	if b2 != 0 {
		a4 = b1
		a5 = a5 + 4
		b0 = b2
		goto a0
	}
	a6 = b1
aZ:
	if uint32(l2+1) < 3 {
		goto g
	}
	J = a6
	K = b + 56 + a6<<2
a1:
	fA = *(*int32)(unsafe.Add(a, uint32(K)))
	if fA == 0 {
		ax = J
		goto b
	}
	fB = *(*int32)(unsafe.Add(a, uint32(K+4)))
	if fB != 0 {
		goto a2
	}
	ax = J + 1
	goto b
aF:
	fx = m.G1
	fy = Fn5903(m, l3, bU, b+64, b+56, l2, az, fx+82747)
	a = m.M
	if fy < 0 {
		goto d
	}
	goto M
B:
	if l2 != 2 {
		goto aH
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bX = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < bX {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = bX + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < bY {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = bY + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a3
	goto g
C:
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bW = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < bW {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = bW + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a1
	fs = m.G1
	ft = Fn5903(m, l3, bU, b+64, b+56, l2, az, fs+82747)
	a = m.M
	if ft < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto M
aG:
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < bV {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = bV + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a0
	goto C
a2:
	fC = *(*int32)(unsafe.Add(a, uint32(K+8)))
	if fC == 0 {
		goto aI
	}
	fD = *(*int32)(unsafe.Add(a, uint32(K+12)))
	if fD == 0 {
		goto aJ
	}
	b3 = J + 4
	if b3 != 2 {
		J = b3
		K = K + 16
		goto a1
	}
	goto g
N:
	e7 = 0
	o = e4
	p = e5
	q = e7
	r = e7
	s = e6
	goto a
O:
	e3 = 0
	e4 = e3
	e5 = e3
	e6 = e2
	goto N
P:
	e2 = 858
	goto O
aK:
	b6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b6 == 0 {
		goto a7
	}
	fG = m.G22
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	fI = m.Env.PyErr_GivenExceptionMatches(m, b6, fH)
	a = m.M
	if fI == 0 {
		goto P
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a7:
	b7 = Fn5703(m, a7)
	a = m.M
	if b7 == 0 {
		goto P
	}
	t = b7
	goto D
aL:
	a8 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	b8 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < b8 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = b8 + 1
a8:
	b9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < b9 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = b9 + 1
a9:
	ca = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ca {
		goto Q
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cb
	if cb != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
Q:
	X = a8
	cc = b + 64
	L = a9
	cd = 2
	goto aM
m:
	e4 = cj
	e5 = 0
	e6 = bS
	goto N
R:
	bS = 859
	goto m
S:
	bS = 863
	goto m
T:
	o = f
	p = e
	q = eM
	r = 0
	s = eN
	goto a
U:
	eM = dm
	eN = 874
	goto T
i:
	o = f
	p = e
	q = z
	r = aD
	s = aE
	goto a
t:
	aD = 0
	aE = 876
	goto i
c:
	el = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[73])))
	bx = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[75])))
	g4 = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	ai = m.Env.X_PyDict_GetItem_KnownHash(m, g3, bx, g4)
	a = m.M
	if ai == 0 {
		goto ba
	}
	em = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < em {
		i = ai
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = em + 1
	i = ai
V:
	g8 = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[76])))
	g9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eq = *(*int32)(unsafe.Add(a, uint32(g9)+72))
	if eq == 0 {
		goto bb
	}
	ha = m.T0[eq].(func(*base.Module, int32, int32) int32)(m, c, ep)
	a = m.M
	y = ha
bc:
	if y != 0 {
		goto bd
	}
	er = 0
	aG = i
	aH = z
	aI = er
	aJ = e
	aK = 880
	aL = B
	aM = er
	aN = f
	goto aV
W:
	if ef == 0 {
		B = g
		goto c
	}
	eg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eg {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eg + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	g1 = m.G1
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aC = m.Env.PyObject_VectorcallMethod(m, g2, b+64, int32(-2147483645), int32(0))
	a = m.M
	eh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eh {
		goto X
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ei
	if ei != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
X:
	if aC != 0 {
		goto bf
	}
	aD = g
	aE = 878
	goto i
bg:
	bw = 0
	ec = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ec {
		o = bw
		p = ck
		q = bw
		r = bw
		s = ci
		goto a
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ed
	ee = 858
	A = 0
	if ed != 0 {
		o = A
		p = A
		q = A
		r = A
		s = ee
		goto a
	}
	eW = A
	eX = h
	eY = A
	eZ = ee
	e0 = A
	e1 = A
	goto aX
aN:
	ck = 0
	cl = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if cl < ck {
		goto bg
	}
	cm = cl
	goto aO
aP:
	gf = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[78])))
	gg = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	ac = m.Env.X_PyDict_GetItem_KnownHash(m, cp, bi, gg)
	a = m.M
	if ac == 0 {
		goto bh
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < c9 {
		w = ac
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = c9 + 1
	w = ac
Y:
	gk = *(*int32)(unsafe.Add(a, uint32(w)+4))
	gl = m.G12
	if gk == gl {
		goto bi
	}
	P = 0
	ad = w
	dg = b + 68
	dh = -2147483647
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = P
	e = Fn5687(m, ad, dg, dh)
	a = m.M
	if P == 0 {
		goto u
	}
	di = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < di {
		goto u
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dj
	if dj != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
u:
	dk = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dk {
		goto Z
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dl
	if dl != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
Z:
	dm = 0
	if e != 0 {
		goto bk
	}
	bl = 0
	o = bl
	p = bl
	q = dm
	r = bl
	s = 863
	goto a
aQ:
	cr = m.Env.PyErr_Occurred(m)
	a = m.M
	if cr == 0 {
		goto bl
	}
	fS = m.G22
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	fU = m.Env.PyErr_GivenExceptionMatches(m, cr, fT)
	a = m.M
	if fU == 0 {
		goto R
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bl:
	cs = Fn5703(m, ba)
	a = m.M
	if cs == 0 {
		goto R
	}
	j = cs
	goto H
aR:
	fY = m.Env.PyObject_GetAttr(m, c, ct)
	a = m.M
	u = fY
	goto aS
bm:
	cI = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cI {
		goto aa
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cJ
	if cJ != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aa:
	gb = *(*int32)(unsafe.Add(a, uint32(l)+4))
	gc = m.G12
	if gb == gc {
		goto bn
	}
	Z = l
	N = 0
	cO = b + 68
	cP = -2147483646
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = N
	aa = Fn5687(m, Z, cO, cP)
	a = m.M
	if N == 0 {
		goto v
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cQ {
		goto v
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cR
	if cR != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
v:
	cS = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cS {
		goto ab
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cT
	if cT != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ab:
	if aa != 0 {
		goto bp
	}
	bf = 0
	bA = bf
	bB = bf
	bC = bf
	bD = v
	goto J
aT:
	fZ = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[79])))
	f0 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(f0)+72))
	if cy == 0 {
		goto bq
	}
	f1 = m.T0[cy].(func(*base.Module, int32, int32) int32)(m, u, cx)
	a = m.M
	v = f1
br:
	if v != 0 {
		goto bs
	}
	cz = 0
	bA = u
	bB = cz
	bC = cv
	bD = cz
	goto J
bq:
	f2 = m.Env.PyObject_GetAttr(m, u, cx)
	a = m.M
	v = f2
	goto br
bs:
	cA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cA {
		goto ac
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cB
	if cB != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ac:
	f3 = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[80])))
	f4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(f4)+72))
	if cD == 0 {
		goto bt
	}
	f5 = m.T0[cD].(func(*base.Module, int32, int32) int32)(m, c, cC)
	a = m.M
	k = f5
bu:
	if k != 0 {
		goto bv
	}
	bb = 0
	bc = v
	goto I
bt:
	f6 = m.Env.PyObject_GetAttr(m, c, cC)
	a = m.M
	k = f6
	goto bu
bv:
	cE = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)+52))
	cG = *(*int32)(unsafe.Add(a, uint32(cE)+56))
	if cG == 0 {
		goto ad
	}
	cH = *(*int32)(unsafe.Add(a, uint32(cG)+4))
	if cH == 0 {
		goto ad
	}
	f7 = m.T0[cH].(func(*base.Module, int32, int32) int32)(m, k, d)
	a = m.M
	l = f7
ae:
	if l != 0 {
		goto bm
	}
	bb = k
	bc = v
	goto I
ad:
	if cF == 0 {
		goto bw
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(cF)+12))
	if f8 != 0 {
		f9 = Fn5704(m, k, d)
		a = m.M
		l = f9
		goto ae
	}
bw:
	ga = Fn5705(m, k, d)
	a = m.M
	l = ga
	goto ae
bn:
	bd = *(*int32)(unsafe.Add(a, uint32(l)+8))
	be = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cK = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < cK {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = cK + 1
bx:
	cL = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < cL {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = cL + 1
by:
	cM = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cM {
		goto af
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cN
	if cN != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
af:
	Z = bd
	N = be
	cO = b + 64
	cP = 3
	goto bo
bp:
	gd = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ge = m.G12
	if gd == ge {
		goto bz
	}
	O = 0
	cY = -2147483645
	cZ = b + 64 | 4
	ab = j
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = O
	c0 = Fn5687(m, ab, cZ, cY)
	a = m.M
	if O == 0 {
		goto w
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < c1 {
		goto w
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = c2
	if c2 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
w:
	c3 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < c3 {
		goto ag
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = c4
	if c4 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ag:
	c5 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < c5 {
		goto ah
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = c6
	if c6 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
ah:
	c7 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < c7 {
		goto ai
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = c8
	if c8 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ai:
	if c0 != 0 {
		C = c0
		goto h
	}
	e2 = 859
	goto O
bz:
	bg = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cU = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < cU {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = cU + 1
bB:
	cV = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < cV {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = cV + 1
bC:
	cW = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cW {
		goto aj
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cX
	if cX != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aj:
	O = bh
	cY = 4
	cZ = b + 64
	ab = bg
	goto bA
bh:
	da = m.Env.PyErr_Occurred(m)
	a = m.M
	if da == 0 {
		goto bD
	}
	gh = m.G22
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	gj = m.Env.PyErr_GivenExceptionMatches(m, da, gi)
	a = m.M
	if gj == 0 {
		goto S
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bD:
	db = Fn5703(m, bi)
	a = m.M
	if db == 0 {
		goto S
	}
	w = db
	goto Y
bi:
	bj = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(w)+12))
	dc = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < dc {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = dc + 1
bE:
	dd = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < dd {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = dd + 1
bF:
	de = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < de {
		goto ak
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = df
	if df != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ak:
	P = bk
	ad = bj
	dg = b + 64
	dh = 2
	goto bj
bk:
	gm = m.G5
	dn = *(*int32)(unsafe.Add(a, uint32(gm)))
	if 1073741823 < dn {
		goto bG
	}
	gn = m.G5
	*(*int32)(unsafe.Add(a, uint32(gn))) = dn + 1
bG:
	gp = m.G5
	bm = *(*int32)(unsafe.Add(a, uint32(c)))
	if e != gp {
		bo = bm
		goto al
	}
	if 1073741823 < bm {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bm + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	gq = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	do = 0
	bn = m.Env.PyObject_VectorcallMethod(m, gr, b+64, int32(-2147483645), do)
	a = m.M
	dp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dp {
		goto am
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dq
	if dq != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
am:
	dr = m.G5
	if bn != 0 {
		goto bI
	}
	o = dr
	p = dr
	q = 0
	r = do
	s = 868
	goto a
j:
	dz = m.G1
	gD = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[73])))
	bp = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[82])))
	gE = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	ae = m.Env.X_PyDict_GetItem_KnownHash(m, gD, bp, gE)
	a = m.M
	if ae == 0 {
		goto bJ
	}
	dA = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dA {
		x = ae
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = dA + 1
	x = ae
an:
	gI = m.G5
	if e == gI {
		goto bK
	}
	dD = *(*int32)(unsafe.Add(a, uint32(e)))
	if dD < 1073741824 {
		bq = e
		dF = dD
		goto ao
	}
	Q = e
ap:
	gJ = *(*int32)(unsafe.Add(a, uint32(x)+4))
	gK = m.G12
	if gJ == gK {
		goto bL
	}
	af = x
	R = 0
	dK = b + 68
	dL = -2147483647
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	z = Fn5687(m, af, dK, dL)
	a = m.M
	if R == 0 {
		goto x
	}
	dM = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dM {
		goto x
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dN
	if dN != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
x:
	dO = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dO {
		goto aq
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dP
	if dP != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aq:
	dQ = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dQ {
		goto ar
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dR
	if dR != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ar:
	if z != 0 {
		goto bN
	}
	eM = 0
	eN = 874
	goto T
al:
	if 1073741823 < bo {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bo + 1
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	gx = m.G1
	gy = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	du = 0
	aB = m.Env.PyObject_VectorcallMethod(m, gy, b+64, int32(-2147483645), du)
	a = m.M
	dv = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dv {
		goto as
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dw
	if dw != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
as:
	gz = m.G5
	if aB != 0 {
		goto bP
	}
	o = gz
	p = e
	q = 0
	r = du
	s = 871
	goto a
bI:
	gs = m.G5
	ds = *(*int32)(unsafe.Add(a, uint32(gs)))
	if 1073741823 < ds {
		goto at
	}
	gt = m.G5
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(gt))) = dt
	if dt != 0 {
		goto at
	}
	gu = m.G5
	m.Env.X_Py_Dealloc(m, gu)
	a = m.M
at:
	gv = m.G5
	if bn != gv {
		f = bn
		goto j
	}
	gw = *(*int32)(unsafe.Add(a, uint32(c)))
	bo = gw
	goto al
bP:
	gA = m.G5
	dx = *(*int32)(unsafe.Add(a, uint32(gA)))
	if 1073741823 < dx {
		f = aB
		goto j
	}
	gB = m.G5
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(gB))) = dy
	if dy != 0 {
		f = aB
		goto j
	}
	gC = m.G5
	m.Env.X_Py_Dealloc(m, gC)
	a = m.M
	f = aB
	goto j
bJ:
	dB = m.Env.PyErr_Occurred(m)
	a = m.M
	if dB == 0 {
		goto bQ
	}
	gF = m.G22
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	gH = m.Env.PyErr_GivenExceptionMatches(m, dB, gG)
	a = m.M
	if gH == 0 {
		goto U
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bQ:
	dC = Fn5703(m, bp)
	a = m.M
	if dC == 0 {
		goto U
	}
	x = dC
	goto an
ao:
	*(*int32)(unsafe.Add(a, uint32(bq))) = dF + 1
	Q = bq
	goto ap
bK:
	dE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dE {
		Q = d
		goto ap
	}
	bq = d
	dF = dE
	goto ao
bL:
	br = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(x)+12))
	dG = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < dG {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = dG + 1
bR:
	dH = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < dH {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = dH + 1
bS:
	dI = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dI {
		goto au
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dJ
	if dJ != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
au:
	af = br
	R = bs
	dK = b + 64
	dL = 2
	goto bM
bN:
	gL = m.G5
	if z == gL {
		B = 0
		goto c
	}
	dS = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[73])))
	bt = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[84])))
	gN = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, gM, bt, gN)
	a = m.M
	if ag == 0 {
		goto bT
	}
	dT = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dT {
		n = ag
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = dT + 1
	n = ag
av:
	gR = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[85])))
	gS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dX = *(*int32)(unsafe.Add(a, uint32(gS)+72))
	if dX == 0 {
		goto bU
	}
	gT = m.T0[dX].(func(*base.Module, int32, int32) int32)(m, c, dW)
	a = m.M
	S = gT
bV:
	if S != 0 {
		goto bW
	}
	dY = 0
	aO = z
	aP = dY
	aQ = e
	aR = 876
	aS = dY
	aT = n
	aU = f
	goto aW
bT:
	dU = m.Env.PyErr_Occurred(m)
	a = m.M
	if dU == 0 {
		goto bX
	}
	gO = m.G22
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	gQ = m.Env.PyErr_GivenExceptionMatches(m, dU, gP)
	a = m.M
	if gQ == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bX:
	dV = Fn5703(m, bt)
	a = m.M
	if dV == 0 {
		goto t
	}
	n = dV
	goto av
bU:
	gU = m.Env.PyObject_GetAttr(m, c, dW)
	a = m.M
	S = gU
	goto bV
bW:
	gV = *(*int32)(unsafe.Add(a, uint32(n)+4))
	gW = m.G12
	if gV == gW {
		goto bY
	}
	T = 0
	d3 = b + 68
	d4 = -2147483646
	ah = n
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = T
	g = Fn5687(m, ah, d3, d4)
	a = m.M
	if T == 0 {
		goto y
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < d5 {
		goto y
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = d6
	if d6 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
y:
	d7 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < d7 {
		goto aw
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = d8
	if d8 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aw:
	d9 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < d9 {
		goto ax
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ea
	if ea != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
ax:
	if g == 0 {
		goto t
	}
	gX = m.G18
	if g == gX {
		goto ay
	}
	gY = m.G17
	if g == gY {
		goto ay
	}
	gZ = m.G5
	if g != gZ {
		goto b0
	}
ay:
	g0 = m.G18
	ef = base.B2i32(g == g0)
	goto W
bY:
	bu = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(n)+12))
	dZ = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < dZ {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = dZ + 1
b1:
	d0 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < d0 {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = d0 + 1
b2:
	d1 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < d1 {
		goto az
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = d2
	if d2 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
az:
	T = bv
	d3 = b + 64
	d4 = 3
	ah = bu
	goto bZ
b0:
	eb = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= eb {
		ef = eb
		goto W
	}
	aD = g
	aE = 877
	goto i
bf:
	ej = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ej {
		B = g
		goto c
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = ek
	if ek != 0 {
		B = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	B = g
	goto c
z:
	aD = B
	aE = 880
	goto i
ba:
	en = m.Env.PyErr_Occurred(m)
	a = m.M
	if en == 0 {
		goto b3
	}
	g5 = m.G22
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	g7 = m.Env.PyErr_GivenExceptionMatches(m, en, g6)
	a = m.M
	if g7 == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b3:
	eo = Fn5703(m, bx)
	a = m.M
	if eo == 0 {
		goto z
	}
	i = eo
	goto V
bb:
	hb = m.Env.PyObject_GetAttr(m, c, ep)
	a = m.M
	y = hb
	goto bc
bd:
	hc = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[79])))
	hd = *(*int32)(unsafe.Add(a, uint32(y)+4))
	et = *(*int32)(unsafe.Add(a, uint32(hd)+72))
	if et == 0 {
		goto b4
	}
	he = m.T0[et].(func(*base.Module, int32, int32) int32)(m, y, es)
	a = m.M
	U = he
b5:
	if U != 0 {
		goto b6
	}
	eu = 0
	bF = i
	bG = z
	bH = eu
	bI = e
	bJ = 880
	aF = y
	bK = B
	bL = eu
	bM = f
	goto aU
b4:
	hf = m.Env.PyObject_GetAttr(m, y, es)
	a = m.M
	U = hf
	goto b5
b6:
	ev = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ev {
		goto aA
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ew
	if ew != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aA:
	hg = *(*int32)(unsafe.Add(a, uint32(i)+4))
	hh = m.G12
	if hg == hh {
		goto b7
	}
	aj = i
	V = 0
	eB = b + 64 | 4
	eC = -2147483645
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V
	ak = Fn5687(m, aj, eB, eC)
	a = m.M
	if V == 0 {
		goto A
	}
	eD = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < eD {
		goto A
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = eE
	if eE != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
A:
	eF = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < eF {
		goto aB
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = eG
	if eG != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aB:
	eH = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < eH {
		goto aC
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = eI
	if eI != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aC:
	if ak == 0 {
		goto z
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eJ {
		goto aD
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eK
	if eK != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aD:
	eL = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < eL {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = eL + 1
b9:
	as = ak
	at = ak
	au = e
	av = z
	aw = B
	goto aY
b7:
	by = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ex = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < ex {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = ex + 1
ca:
	ey = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < ey {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = ey + 1
cb:
	ez = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ez {
		goto aE
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eA
	if eA != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aE:
	aj = by
	V = bz
	eB = b + 64
	eC = 4
	goto b8
}
func Fn7318(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ez, b, bV, eA, a7, a8, bW, a9, bX, eB, eC, bY, eD, bZ, eE, b0 int32
	var ba, eF, au, eG, eH, eI, av, b1, b2, aw, b3, bb, bc, b4, eJ, b5 int32
	var eK, b6, C, e, b7, x, eL, bd, D, eM, b8, be, Y, eN, b9, ca int32
	var cb, eO, eP, eQ, ax, cc, cd, ce, cf, bf, cg, eR, p, q, r, eS int32
	var ch, eT, ci, eU, eV, s, ay, eW, eX, eY, cj, ck, cl, cm, cn, co int32
	var cp, eZ, e0, cq, e1, e2, bg, cr, e3, cs, e4, e5, f, E, ct, cu int32
	var bh, e6, cv, cw, e7, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, az int32
	var cx, fi, bi, aA, cy, g, fj, cz, fk, cA, fl, fm, h, bj, fn, cB int32
	var cC, fo, fp, fq, fr, fs, ft, fu, fv, fw, fx, fy, aB, fz, bk, aC int32
	var cD, t, fA, fB, bl, k, bm, fC, cE, cF, fD, fE, fF, fG, fH, fI int32
	var fJ, fK, fL, fM, fN, aD, fO, bn, aE, cG, y, cH, fP, fQ, cI, fR int32
	var fS, fT, aF, cJ, bo, bp, bq, cK, cL, cM, cN, cO, cP, cQ, cR, br int32
	var cS, cT, bs, cU, cV, bt, cW, cX, fU, c, cY, bu, fV, fW, fX, fY int32
	var z, cZ, c0, F, c1, c2, v, c3, fZ, f0, c4, f1, f2, f3, i, Z int32
	var f4, f5, f6, f7, c5, c6, c7, f8, c8, c9, da, l, db, dc, f9, bv int32
	var ga, ai, dd, de, gb, gc, gd, df, bw, A, bx, by, ge, gf, aa, gg int32
	var dg, gh, dh, gi, gj, ab, bz, gk, gl, aG, aH, di, dj, dk, dl, dm int32
	var aj, dn, ac, aI, do, dp, dq, dr, ds, dt, du, dv, bA, gm, gn, bB int32
	var dw, gp, gq, aJ, gr, dx, gs, dy, gt, d, bC, gu, dz, gv, gw, gx int32
	var gy, gz, gA, gB, gC, gD, gE, gF, aK, gG, dA, gH, dB, gI, gJ, j int32
	var ak, bD, bE, gK, dC, dD, gL, gM, gN, gO, gP, gQ, gR, gS, gT, gU int32
	var gV, aL, gW, bF, aM, dE, u, gX, gY, aN, n, bG, gZ, dF, dG, g0 int32
	var g1, g2, g3, g4, g5, g6, g7, g8, g9, ha, aO, hb, aP, bH, dH, w int32
	var dI, hc, bI, hd, al, dJ, dK, he, hf, hg, bJ, bK, am, an, o, dL int32
	var dM, bL, hh, bM, dN, dO, hi, hj, hk, hl, hm, hn, ho, hp, hq, hr int32
	var hs, ao, ht, G, bN, dP, ad, dQ, hu, hv, dR, hw, hx, hy, hz, ap int32
	var dS, aQ, aR, aS, dT, dU, bO, dV, dW, dX, dY, dZ, d0, d1, d2, d3 int32
	var aT, d4, bP, bQ, bR, aq, ar, as, aU, H, I, J, K, L, N, O int32
	var d5, d6, d7, P, Q, R, S, T, bS, ae, aV, aW, aX, af, bT, ag int32
	var ah, aY, d8, d9, aZ, ea, eb, a0, ec, ed, ee, ef, eg, eh, ei, ej int32
	var ek, el, em, bU, a1, a2, a3, a4, en, eo, U, V, W, X, ep, eq int32
	var er, es, et, eu, B, a5, ev, ew, a6, ex, ey, at int32
	var hA int64
	_, _, _ = eI, eN, eQ
	ez = m.G0
	b = ez - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	bV = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eA
	hA = *(*int64)(unsafe.Add(a, uint32(bV)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hA
	if l3 == 0 {
		goto H
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a7 < 0 {
		goto i
	}
	if a7 == 0 {
		goto H
	}
	switch l2 {
	case 0:
		goto I
	case 1:
		goto J
	case 2:
		goto az
	default:
	}
aA:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	Y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Y + 57761
	eN = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto aB
	}
	b9 = Y + 6745
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b9
	if l2 < 1 {
		goto aD
	}
	ca = 2
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ca
	if l2 < 1 {
		goto aF
	}
	cb = Y + 27635
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cb
	eO = m.G15
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	eQ = m.Env.PyErr_Format(m, eP, Y+124861, b)
	a = m.M
d:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ax == 0 {
		goto j
	}
	cc = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < cc {
		goto j
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = cd
	if cd != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
j:
	ce = m.G1
	Fn7263(m, ce+57731, 36, ce+2193)
	a = m.M
	at = 0
e:
	m.G0 = b + 112
	return at
K:
	eS = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[88])))
	eT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(eT)+72))
	if ci == 0 {
		goto aH
	}
	eU = m.T0[ci].(func(*base.Module, int32, int32) int32)(m, e, ch)
	a = m.M
	s = eU
aI:
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ay
	if s != 0 {
		goto aJ
	}
	eW = m.G4
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	eY = Fn7319(m, x, eX)
	a = m.M
	if eY != 0 {
		goto aK
	}
	ct = 39
aL:
	cu = 0
	d5 = ct
	d6 = cu
	d7 = cu
aM:
	Fn7322(m, x, p, q, r)
	a = m.M
	P = 0
	Q = ay
	R = d5
	S = d6
	T = d7
a:
	bS = 0
	ae = P
	aV = bS
	aW = bS
	aX = bS
	af = Q
	bT = R
	ag = S
	ah = T
L:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aY == 0 {
		goto k
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < d8 {
		goto k
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = d9
	if d9 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
k:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aZ == 0 {
		goto l
	}
	ea = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < ea {
		goto l
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = eb
	if eb != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
l:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if a0 == 0 {
		goto m
	}
	ec = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < ec {
		goto m
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = ed
	if ed != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
m:
	if ae == 0 {
		goto n
	}
	ee = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ee {
		goto n
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ef
	if ef != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
n:
	if ah == 0 {
		goto o
	}
	eg = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < eg {
		goto o
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = eh
	if eh != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
o:
	if af == 0 {
		goto p
	}
	ei = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ei {
		goto p
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ej
	if ej != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
p:
	if ag == 0 {
		goto q
	}
	ek = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ek {
		goto q
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = el
	if el != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
q:
	em = m.G1
	Fn7263(m, em+57731, bT, em+2193)
	a = m.M
	bU = 0
	if s == bU {
		U = aV
		V = aW
		W = bU
		X = aX
		goto r
	}
	a1 = aV
	a2 = aW
	a3 = bU
	a4 = aX
aN:
	en = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < en {
		U = a1
		V = a2
		W = a3
		X = a4
		goto r
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eo
	if eo != 0 {
		U = a1
		V = a2
		W = a3
		X = a4
		goto r
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	U = a1
	V = a2
	W = a3
	X = a4
r:
	if X == 0 {
		goto s
	}
	ep = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ep {
		goto s
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = eq
	if eq != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
s:
	if U == 0 {
		goto t
	}
	er = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < er {
		goto t
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = es
	if es != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
t:
	if V == 0 {
		B = W
		goto f
	}
	et = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < et {
		B = W
		goto f
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = eu
	if eu != 0 {
		B = W
		goto f
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	B = W
f:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if a5 == 0 {
		goto u
	}
	ev = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < ev {
		goto u
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = ew
	if ew != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
u:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if a6 == 0 {
		at = B
		goto e
	}
	ex = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < ex {
		at = B
		goto e
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = ey
	if ey != 0 {
		at = B
		goto e
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
	at = B
	goto e
aO:
	cf = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cf {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = cf + 1
aP:
	bf = *(*int32)(unsafe.Add(a, uint32(D)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < cg {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = cg + 1
aQ:
	eR = m.Env.PyException_GetTraceback(m, D)
	a = m.M
	p = bf
	q = D
	r = eR
	goto K
g:
	e = *(*int32)(unsafe.Add(a, uint32(b)+56))
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b7
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b7
	x = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	eL = *(*int32)(unsafe.Add(a, uint32(x)+92))
	bd = eL
aR:
	D = *(*int32)(unsafe.Add(a, uint32(bd)))
	if D == 0 {
		goto aS
	}
	eM = m.G5
	if D != eM {
		goto aO
	}
aS:
	b8 = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	if b8 != 0 {
		bd = b8
		goto aR
	}
	be = 0
	p = be
	q = be
	r = be
	goto K
H:
	switch l2 + -1 {
	case 0:
		bb = 0
		goto M
	case 1:
		goto aT
	default:
		goto aA
	}
i:
	av = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if av == 0 {
		goto d
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < b1 {
		goto d
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = b2
	if b2 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	goto d
I:
	eB = m.G1
	eC = Fn7309(m, l3, l1+l2<<2, b+64, b+56, l2, a7, eB+57761)
	a = m.M
	if eC < 0 {
		goto i
	}
	bY = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bY != 0 {
		ba = bY
		goto aU
	}
	eD = m.G5
	bZ = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < bZ {
		goto aV
	}
	eE = m.G5
	*(*int32)(unsafe.Add(a, uint32(eE))) = bZ + 1
aV:
	b0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b0
	ba = b0
aU:
	if l2 != 0 {
		C = ba
		goto g
	}
	eF = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if eF != 0 {
		C = ba
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	au = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = au + 57761
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = au + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = au + 125320
	eG = m.G15
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	eI = m.Env.PyErr_Format(m, eH, au+124861, b+32)
	a = m.M
	goto i
J:
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bX = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < bX {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = bX + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a9
	goto I
az:
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < bW {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = bW + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a8
	goto J
M:
	bc = *(*int32)(unsafe.Add(a, uint32(l1)))
	b4 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < b4 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = b4 + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bc
	if bb != 0 {
		C = bb
		goto g
	}
	eJ = m.G5
	b5 = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if 1073741823 < b5 {
		goto aZ
	}
	eK = m.G5
	*(*int32)(unsafe.Add(a, uint32(eK))) = b5 + 1
aZ:
	b6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b6
	C = b6
	goto g
aT:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < b3 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = b3 + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aw
	bb = aw
	goto M
aB:
	b9 = Y + 7219
	goto aC
aD:
	ca = 1
	goto aE
aF:
	cb = Y + 125320
	goto aG
aH:
	eV = m.Env.PyObject_GetAttr(m, e, ch)
	a = m.M
	s = eV
	goto aI
N:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	cY = 44
	if c != 0 {
		goto a1
	}
	bu = 0
	P = bu
	Q = bu
	R = cY
	S = bu
	T = 0
	goto a
a2:
	fU = m.Env.PyObject_GetItem(m, s, cq)
	a = m.M
	c = fU
	goto N
a3:
	bh = *(*int32)(unsafe.Add(a, uint32(f)+4))
	e6 = m.G27
	if bh != e6 {
		goto a4
	}
	cv = *(*int32)(unsafe.Add(a, uint32(f)))
	if cv <= 1073741823 {
		goto a5
	}
	g = f
v:
	fj = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[89])))
	fk = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(fk)+72))
	if cA == 0 {
		goto a6
	}
	fl = m.T0[cA].(func(*base.Module, int32, int32) int32)(m, e, cz)
	a = m.M
	h = fl
a7:
	if h != 0 {
		goto a8
	}
	d5 = E
	d6 = 0
	d7 = g
	goto aM
aK:
	bg = m.G1
	Fn7263(m, bg+57731, 39, bg+2193)
	a = m.M
	Fn7321(m, x, b+108, b+104, b+100)
	a = m.M
	cr = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[90])))
	e3 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(e3)+72))
	if cs == 0 {
		goto a9
	}
	e4 = m.T0[cs].(func(*base.Module, int32, int32) int32)(m, e, cr)
	a = m.M
	f = e4
ba:
	E = 42
	if f != 0 {
		goto a3
	}
	ct = E
	goto aL
aJ:
	if p == 0 {
		goto w
	}
	cj = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cj {
		goto w
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ck
	if ck != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
w:
	if q == 0 {
		goto x
	}
	cl = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cl {
		goto x
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cm
	if cm != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
x:
	if r == 0 {
		goto y
	}
	cn = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cn {
		goto y
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = co
	if co != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
y:
	cp = *(*int32)(unsafe.Add(a, uint32(s)+4))
	eZ = m.G16
	e0 = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[91])))
	if cp == eZ {
		goto bb
	}
	e1 = m.G35
	if cp != e1 {
		goto a2
	}
bb:
	e2 = Fn7320(m, s, cq)
	a = m.M
	c = e2
	goto N
a9:
	e5 = m.Env.PyObject_GetAttr(m, e, cr)
	a = m.M
	f = e5
	goto ba
O:
	if 1073741823 < bi {
		g = aA
		goto v
	}
	cy = bi + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cy
	if cy != 0 {
		g = aA
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	g = aA
	goto v
a4:
	e7 = m.G26
	if bh != e7 {
		goto bc
	}
	e8 = m.G26
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)+44))
	fa = m.T0[e9].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	az = fa
P:
	if az != 0 {
		goto bd
	}
	cx = 0
	Fn7322(m, x, p, q, r)
	a = m.M
	P = f
	Q = ay
	R = E
	S = cx
	T = cx
	goto a
a5:
	cw = cv + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = cw
	bi = cw
	aA = f
	goto O
bc:
	fb = m.G10
	if bh == fb {
		fc = m.G10
		fd = *(*int32)(unsafe.Add(a, uint32(fc)+44))
		fe = m.T0[fd].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		az = fe
		goto P
	}
	ff = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[92])))
	fh = m.Env.PyObject_Format(m, f, fg)
	a = m.M
	az = fh
	goto P
bd:
	fi = *(*int32)(unsafe.Add(a, uint32(f)))
	bi = fi
	aA = az
	goto O
a6:
	fm = m.Env.PyObject_GetAttr(m, e, cz)
	a = m.M
	h = fm
	goto a7
a8:
	bj = *(*int32)(unsafe.Add(a, uint32(h)+4))
	fn = m.G27
	if bj != fn {
		goto be
	}
	cB = *(*int32)(unsafe.Add(a, uint32(h)))
	if cB <= 1073741823 {
		goto bf
	}
	t = h
z:
	fA = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bl
	k = Fn7260(m, fB, b+68, -2147483647)
	a = m.M
	if k != 0 {
		goto bg
	}
	Fn7322(m, x, p, q, r)
	a = m.M
	P = bl
	Q = t
	R = E
	S = 0
	T = g
	goto a
Q:
	if 1073741823 < bk {
		t = aC
		goto z
	}
	cD = bk + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cD
	if cD != 0 {
		t = aC
		goto z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	t = aC
	goto z
be:
	fo = m.G26
	if bj != fo {
		goto bh
	}
	fp = m.G26
	fq = *(*int32)(unsafe.Add(a, uint32(fp)+44))
	fr = m.T0[fq].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	aB = fr
R:
	if aB != 0 {
		goto bi
	}
	Fn7322(m, x, p, q, r)
	a = m.M
	P = h
	Q = ay
	R = E
	S = 0
	T = g
	goto a
bf:
	cC = cB + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = cC
	bk = cC
	aC = h
	goto Q
bh:
	fs = m.G10
	if bj == fs {
		ft = m.G10
		fu = *(*int32)(unsafe.Add(a, uint32(ft)+44))
		fv = m.T0[fu].(func(*base.Module, int32) int32)(m, h)
		a = m.M
		aB = fv
		goto R
	}
	fw = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[92])))
	fy = m.Env.PyObject_Format(m, h, fx)
	a = m.M
	aB = fy
	goto R
bi:
	fz = *(*int32)(unsafe.Add(a, uint32(h)))
	bk = fz
	aC = aB
	goto Q
bg:
	bm = *(*int32)(unsafe.Add(a, uint32(k)+4))
	fC = m.G27
	if bm != fC {
		goto bj
	}
	cE = *(*int32)(unsafe.Add(a, uint32(k)))
	if cE <= 1073741823 {
		goto bk
	}
	y = k
A:
	cH = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fP
	fQ = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fQ
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	cI = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	fR = *(*int32)(unsafe.Add(a, uint32(g)+8))
	fS = *(*int32)(unsafe.Add(a, uint32(t)+8))
	fT = *(*int32)(unsafe.Add(a, uint32(y)+8))
	aF = 2
	cJ = *(*int32)(unsafe.Add(a, uint32(t)+16))
	bo = 25
	bp = 31
	bq = 7
	cK = *(*int32)(unsafe.Add(a, uint32(y)+16))
	cL = Fn7311(m, b+64, 5, fR+fS+fT+aF, cJ<<(uint(bo)%32)>>(uint(bp)%32)+int32(uint32(cJ)>>(uint(aF)%32))&bq|(cI<<(uint(bo)%32)>>(uint(bp)%32)+int32(uint32(cI)>>(uint(aF)%32))&bq)|(cK<<(uint(bo)%32)>>(uint(bp)%32)+int32(uint32(cK)>>(uint(aF)%32))&bq))
	a = m.M
	if cL != 0 {
		goto bl
	}
	Fn7322(m, x, p, q, r)
	a = m.M
	P = bl
	Q = t
	R = E
	S = y
	T = g
	goto a
S:
	if 1073741823 < bn {
		y = aE
		goto A
	}
	cG = bn + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cG
	if cG != 0 {
		y = aE
		goto A
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	y = aE
	goto A
bj:
	fD = m.G26
	if bm != fD {
		goto bm
	}
	fE = m.G26
	fF = *(*int32)(unsafe.Add(a, uint32(fE)+44))
	fG = m.T0[fF].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	aD = fG
T:
	if aD != 0 {
		goto bn
	}
	Fn7322(m, x, p, q, r)
	a = m.M
	P = k
	Q = t
	R = E
	S = 0
	T = g
	goto a
bk:
	cF = cE + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = cF
	bn = cF
	aE = k
	goto S
bm:
	fH = m.G10
	if bm == fH {
		fI = m.G10
		fJ = *(*int32)(unsafe.Add(a, uint32(fI)+44))
		fK = m.T0[fJ].(func(*base.Module, int32) int32)(m, k)
		a = m.M
		aD = fK
		goto T
	}
	fL = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[92])))
	fN = m.Env.PyObject_Format(m, k, fM)
	a = m.M
	aD = fN
	goto T
bn:
	fO = *(*int32)(unsafe.Add(a, uint32(k)))
	bn = fO
	aE = aD
	goto S
bl:
	cM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cM {
		goto U
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cN
	if cN != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
U:
	cO = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cO {
		goto V
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cP
	if cP != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
V:
	cQ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cQ {
		goto W
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cR
	if cR != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
W:
	br = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cS = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < cS {
		goto X
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = cT
	if cT != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
X:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cU = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < cU {
		goto Y
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = cV
	if cV != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
Y:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+100))
	cW = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < cW {
		goto Z
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = cX
	if cX != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
Z:
	Fn7322(m, x, p, q, r)
	a = m.M
	B = cL
	goto f
a1:
	fV = m.G18
	if c == fV {
		goto aa
	}
	fW = m.G17
	if c == fW {
		goto aa
	}
	fX = m.G5
	if c != fX {
		goto bo
	}
aa:
	fY = m.G18
	c0 = base.B2i32(c == fY)
bp:
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if c0 != 0 {
		goto bq
	}
	if 1073741823 < F {
		goto ab
	}
	c1 = F + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c1
	if c1 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	c2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if c2 <= 1073741823 {
		goto br
	}
	v = e
ac:
	c3 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	fZ = m.G16
	f0 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[96])))
	if c3 == fZ {
		goto bs
	}
	f1 = m.G35
	if c3 != f1 {
		goto bt
	}
bs:
	f2 = Fn7320(m, s, c4)
	a = m.M
	i = f2
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = i
	if i != 0 {
		goto bv
	}
	Z = 0
	H = Z
	I = Z
	J = Z
	K = Z
	L = 45
	N = Z
	O = Z
b:
	ae = H
	aV = I
	aW = J
	aX = v
	af = K
	bT = L
	ag = N
	ah = O
	goto L
bo:
	z = 0
	cZ = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if cZ < z {
		ae = z
		aV = z
		aW = z
		aX = z
		af = z
		bT = cY
		ag = z
		ah = z
		goto L
	}
	c0 = cZ
	goto bp
bq:
	if F < 1073741824 {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
B:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	v = c
	goto ac
br:
	*(*int32)(unsafe.Add(a, uint32(e))) = c2 + 1
	v = e
	goto ac
bw:
	*(*int32)(unsafe.Add(a, uint32(c))) = F + 1
	if F == 1073741823 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	if F != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto B
bt:
	f3 = m.Env.PyObject_GetItem(m, s, c4)
	a = m.M
	i = f3
	goto bu
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	f4 = m.G18
	if i == f4 {
		goto ad
	}
	f5 = m.G17
	if i == f5 {
		goto ad
	}
	f6 = m.G5
	if i != f6 {
		goto bx
	}
ad:
	f7 = m.G18
	c7 = base.B2i32(i == f7)
by:
	f8 = m.G5
	if C == f8 {
		l = i
		goto ae
	}
	if c7 != 0 {
		l = i
		goto ae
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < c8 {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = c8 + 1
bz:
	c9 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < c9 {
		goto af
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = da
	if da != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
af:
	l = C
ae:
	db = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = db
	dc = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[97])))
	bv = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[98])))
	ga = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	ai = m.Env.X_PyDict_GetItem_KnownHash(m, f9, bv, ga)
	a = m.M
	if ai == db {
		goto bA
	}
	dd = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dd {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = dd + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ai
	A = ai
bC:
	bx = 50
	by = 0
	ge = m.G5
	gf = m.G27
	aa = m.Env.PyNumber_Or(m, gf, ge)
	a = m.M
	if aa == by {
		aq = l
		ar = bx
		as = by
		goto c
	}
	gg = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[90])))
	gh = *(*int32)(unsafe.Add(a, uint32(v)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(gh)+72))
	if dh == 0 {
		goto bD
	}
	gi = m.T0[dh].(func(*base.Module, int32, int32) int32)(m, v, dg)
	a = m.M
	ab = gi
bE:
	if ab != 0 {
		goto bF
	}
	bz = 0
	H = aa
	I = l
	J = bz
	K = bz
	L = bx
	N = bz
	O = by
	goto b
c:
	aU = 0
	H = aU
	I = aq
	J = aU
	K = aU
	L = ar
	N = aU
	O = as
	goto b
bx:
	c5 = 0
	c6 = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if c5 <= c6 {
		c7 = c6
		goto by
	}
	aq = i
	ar = 46
	as = c5
	goto c
bA:
	de = m.Env.PyErr_Occurred(m)
	a = m.M
	if de == 0 {
		goto ag
	}
	gb = m.G22
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	gd = m.Env.PyErr_GivenExceptionMatches(m, de, gc)
	a = m.M
	if gd != 0 {
		goto bG
	}
	df = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = df
	aq = l
	ar = 50
	as = df
	goto c
ag:
	bw = Fn7265(m, bv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bw
	if bw != 0 {
		A = bw
		goto bC
	}
	aq = l
	ar = 50
	as = 0
	goto c
bG:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ag
bD:
	gj = m.Env.PyObject_GetAttr(m, v, dg)
	a = m.M
	ab = gj
	goto bE
bF:
	gk = *(*int32)(unsafe.Add(a, uint32(A)+4))
	gl = m.G12
	if gk == gl {
		goto bH
	}
	dm = -2147483646
	aj = A
	dn = b + 68
	ac = 0
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ac
	aI = Fn7260(m, aj, dn, dm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aI
	if ac == 0 {
		goto C
	}
	do = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < do {
		goto C
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dp
	if dp != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
C:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	dq = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dq {
		goto ah
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dr
	if dr != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
ah:
	ds = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ds {
		goto ai
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dt
	if dt != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ai:
	du = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < du {
		goto aj
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dv
	if dv != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aj:
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bA
	if aI == bA {
		aq = l
		ar = bx
		as = bA
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	gm = m.G5
	if aI != gm {
		d = aI
		goto D
	}
	gn = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[99])))
	dw = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < dw {
		aJ = bB
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = dw + 1
	gp = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[99])))
	aJ = gq
bJ:
	gr = m.G5
	dx = *(*int32)(unsafe.Add(a, uint32(gr)))
	if 1073741823 < dx {
		d = aJ
		goto D
	}
	gs = m.G5
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(gs))) = dy
	if dy != 0 {
		d = aJ
		goto D
	}
	gt = m.G5
	m.Env.X_Py_Dealloc(m, gt)
	a = m.M
	d = aJ
D:
	bC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gu = m.G27
	if bC != gu {
		goto bK
	}
	dz = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dz {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dz + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
bM:
	gG = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[89])))
	gH = *(*int32)(unsafe.Add(a, uint32(v)+4))
	dB = *(*int32)(unsafe.Add(a, uint32(gH)+72))
	if dB == 0 {
		goto bN
	}
	gI = m.T0[dB].(func(*base.Module, int32, int32) int32)(m, v, dA)
	a = m.M
	j = gI
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = j
	ak = 54
	bD = 0
	if j == bD {
		bP = ak
		bQ = bD
		goto E
	}
	bE = *(*int32)(unsafe.Add(a, uint32(j)+4))
	gK = m.G27
	if bE != gK {
		goto bP
	}
	dC = *(*int32)(unsafe.Add(a, uint32(j)))
	if dC <= 1073741823 {
		goto bQ
	}
	u = j
F:
	gX = m.G1
	gY = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aN
	n = Fn7260(m, gY, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = n
	if n == aN {
		goto ak
	}
	bG = *(*int32)(unsafe.Add(a, uint32(n)+4))
	gZ = m.G27
	if bG != gZ {
		goto bR
	}
	dF = *(*int32)(unsafe.Add(a, uint32(n)))
	if dF <= 1073741823 {
		goto bS
	}
	w = n
G:
	dI = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[97])))
	bI = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[100])))
	hd = *(*int32)(unsafe.Add(a, uint32(bI)+12))
	al = m.Env.X_PyDict_GetItem_KnownHash(m, hc, bI, hd)
	a = m.M
	if al == 0 {
		goto bT
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dJ {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = dJ + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = al
	am = al
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	an = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = an
	o = Fn7260(m, am, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = o
	if o == an {
		aT = an
		goto h
	}
	dL = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dL {
		goto al
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dM
	if dM != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
al:
	bL = *(*int32)(unsafe.Add(a, uint32(o)+4))
	hh = m.G27
	if bL != hh {
		goto bW
	}
	bM = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bM {
		dO = bM
		goto bX
	}
	dN = bM + 1
	*(*int32)(unsafe.Add(a, uint32(o))) = dN
	dO = dN
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = o
	G = o
	bN = dO
bY:
	if 1073741823 < bN {
		goto am
	}
	dP = bN + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dP
	if dP != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
am:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	dQ = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hu
	hv = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = hv
	dR = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	hw = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	hx = *(*int32)(unsafe.Add(a, uint32(u)+8))
	hy = *(*int32)(unsafe.Add(a, uint32(w)+8))
	hz = *(*int32)(unsafe.Add(a, uint32(G)+8))
	ap = 2
	dS = *(*int32)(unsafe.Add(a, uint32(u)+16))
	aQ = 25
	aR = 31
	aS = 7
	dT = *(*int32)(unsafe.Add(a, uint32(w)+16))
	dU = *(*int32)(unsafe.Add(a, uint32(G)+16))
	bO = Fn7311(m, b+64, 6, hw+hx+hy+hz+ap, dS<<(uint(aQ)%32)>>(uint(aR)%32)+int32(uint32(dS)>>(uint(ap)%32))&aS|(dR<<(uint(aQ)%32)>>(uint(aR)%32)+int32(uint32(dR)>>(uint(ap)%32))&aS)|(dT<<(uint(aQ)%32)>>(uint(aR)%32)+int32(uint32(dT)>>(uint(ap)%32))&aS)|(dU<<(uint(aQ)%32)>>(uint(aR)%32)+int32(uint32(dU)>>(uint(ap)%32))&aS))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bO
	if bO == 0 {
		aT = an
		goto h
	}
	dV = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dV {
		goto an
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dW
	if dW != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	dX = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dX {
		goto ao
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dY
	if dY != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ao:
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
	d1 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < d1 {
		goto aq
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = d2
	if d2 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aq:
	d3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d3
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = d3
	a1 = l
	a2 = d
	a3 = bO
	a4 = v
	goto aN
bH:
	aG = *(*int32)(unsafe.Add(a, uint32(A)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(A)+8))
	di = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < di {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = di + 1
bZ:
	dj = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dj {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = dj + 1
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aH
	dk = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dk {
		goto ar
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dl
	if dl != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ar:
	dm = 3
	aj = aH
	dn = b + 64
	ac = aG
	goto bI
E:
	bR = 0
	H = bR
	I = l
	J = d
	K = bR
	L = bP
	N = bR
	O = bQ
	goto b
bK:
	gv = m.G26
	if bC != gv {
		goto b1
	}
	gw = m.G26
	gx = *(*int32)(unsafe.Add(a, uint32(gw)+44))
	gy = m.T0[gx].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	aK = gy
as:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aK
	if aK != 0 {
		goto bM
	}
	bP = 54
	bQ = 0
	goto E
b1:
	gz = m.G10
	if bC == gz {
		gA = m.G10
		gB = *(*int32)(unsafe.Add(a, uint32(gA)+44))
		gC = m.T0[gB].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		aK = gC
		goto as
	}
	gD = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[92])))
	gF = m.Env.PyObject_Format(m, d, gE)
	a = m.M
	aK = gF
	goto as
bN:
	gJ = m.Env.PyObject_GetAttr(m, v, dA)
	a = m.M
	j = gJ
	goto bO
at:
	if 1073741823 < bF {
		u = aM
		goto F
	}
	dE = bF + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dE
	if dE != 0 {
		u = aM
		goto F
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	u = aM
	goto F
bP:
	gL = m.G26
	if bE != gL {
		goto b2
	}
	gM = m.G26
	gN = *(*int32)(unsafe.Add(a, uint32(gM)+44))
	gO = m.T0[gN].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	aL = gO
au:
	if aL == 0 {
		bP = ak
		bQ = bD
		goto E
	}
	gW = *(*int32)(unsafe.Add(a, uint32(j)))
	bF = gW
	aM = aL
	goto at
bQ:
	dD = dC + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = dD
	bF = dD
	aM = j
	goto at
b2:
	gP = m.G10
	if bE == gP {
		gQ = m.G10
		gR = *(*int32)(unsafe.Add(a, uint32(gQ)+44))
		gS = m.T0[gR].(func(*base.Module, int32) int32)(m, j)
		a = m.M
		aL = gS
		goto au
	}
	gT = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[92])))
	gV = m.Env.PyObject_Format(m, j, gU)
	a = m.M
	aL = gV
	goto au
ak:
	d4 = 0
	H = d4
	I = l
	J = d
	K = d4
	L = ak
	N = u
	O = aN
	goto b
av:
	if 1073741823 < bH {
		w = aP
		goto G
	}
	dH = bH + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dH
	if dH != 0 {
		w = aP
		goto G
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	w = aP
	goto G
bR:
	g0 = m.G26
	if bG != g0 {
		goto b3
	}
	g1 = m.G26
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)+44))
	g3 = m.T0[g2].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	aO = g3
aw:
	if aO == 0 {
		goto ak
	}
	hb = *(*int32)(unsafe.Add(a, uint32(n)))
	aP = aO
	bH = hb
	goto av
bS:
	dG = dF + 1
	*(*int32)(unsafe.Add(a, uint32(n))) = dG
	aP = n
	bH = dG
	goto av
b3:
	g4 = m.G10
	if bG == g4 {
		g5 = m.G10
		g6 = *(*int32)(unsafe.Add(a, uint32(g5)+44))
		g7 = m.T0[g6].(func(*base.Module, int32) int32)(m, n)
		a = m.M
		aO = g7
		goto aw
	}
	g8 = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[92])))
	ha = m.Env.PyObject_Format(m, n, g9)
	a = m.M
	aO = ha
	goto aw
h:
	H = w
	I = l
	J = d
	K = 0
	L = ak
	N = u
	O = aT
	goto b
bT:
	dK = m.Env.PyErr_Occurred(m)
	a = m.M
	if dK == 0 {
		goto ax
	}
	he = m.G22
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	hg = m.Env.PyErr_GivenExceptionMatches(m, dK, hf)
	a = m.M
	if hg != 0 {
		goto b4
	}
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bJ
	H = w
	I = l
	J = d
	K = bJ
	L = ak
	N = u
	O = bJ
	goto b
ax:
	bK = Fn7265(m, bI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bK
	if bK == 0 {
		aT = aN
		goto h
	}
	am = bK
	goto bV
b4:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ax
bW:
	hi = m.G26
	if bL != hi {
		goto b5
	}
	hj = m.G26
	hk = *(*int32)(unsafe.Add(a, uint32(hj)+44))
	hl = m.T0[hk].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	ao = hl
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ao
	if ao == 0 {
		aT = an
		goto h
	}
	ht = *(*int32)(unsafe.Add(a, uint32(o)))
	G = ao
	bN = ht
	goto bY
b5:
	hm = m.G10
	if bL == hm {
		hn = m.G10
		ho = *(*int32)(unsafe.Add(a, uint32(hn)+44))
		hp = m.T0[ho].(func(*base.Module, int32) int32)(m, o)
		a = m.M
		ao = hp
		goto ay
	}
	hq = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[92])))
	hs = m.Env.PyObject_Format(m, o, hr)
	a = m.M
	ao = hs
	goto ay
}
func Fn9778(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ch, b, X, ci, Y, Z, am, cj, ck, an, cl, ao, cm, ap, aq, ar int32
	var cn, as, co, at, au, av, cp, aw, cq, ax, ay, cr, G, cs, ct, cu int32
	var H, az, aA, aa, aB, cv, w, cw, aC, cx, aD, cy, ab, cz, I, cA int32
	var cB, cC, J, aE, aF, K, aG, aH, L, aI, aJ, aK, cD, cE, ac, cF int32
	var cG, j, cH, cI, ad, ae, aL, aM, aN, aO, p, aP, x, aQ, af, cJ int32
	var cK, q, aR, B, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3 int32
	var N, e, a4, a5, a6, cL, ag, cM, C, a7, a8, cN, cO, cP, a9, c int32
	var cQ, ba, bb, bc, bd, cR, cS, cT, cU, cV, cW, cX, f, ah, be, bf int32
	var cY, ai, cZ, D, bg, bh, c0, c1, c2, bi, i, c3, bj, c4, bk, c5 int32
	var c6, d, bl, bm, c7, c8, c9, da, bn, bo, bp, bq, br, bs, y, db int32
	var dc, aj, ak, bt, bu, bv, bw, bx, z, E, by, al, bz, bA, bB, bC int32
	var bD, bE, bF, bG, g, bH, bI, bJ, bK, dd, de, df, dg, A, bL, bM int32
	var bN, bO, bP, bQ, bR, bS, bT, k, l, n, o, bU, bV, bW, O, P int32
	var Q, R, S, bX, bY, r, s, t, u, bZ, b0, b1, b2, b3, b4, b5 int32
	var b6, h, b7, v, T, b8, b9, U, ca, cb, V, cc, cd, W, ce, cf int32
	var F int32
	var cg, dh, di int64
	_, _ = cu, cC
	ch = m.G0
	b = ch - 112
	m.G0 = b
	cg = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cg
	X = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ci
	dh = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = di
	if l3 == 0 {
		goto r
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Y < 0 {
		goto g
	}
	if Y == 0 {
		goto r
	}
	switch l2 {
	case 0:
		goto s
	case 1:
		goto R
	default:
	}
S:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = I + 7072
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = I + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = I + 125320
	cA = m.G15
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = m.Env.PyErr_Format(m, cB, I+124861, b)
	a = m.M
c:
	J = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if J == 0 {
		goto h
	}
	aE = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aE {
		goto h
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = aF
	if aF != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
h:
	K = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if K == 0 {
		goto i
	}
	aG = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aG {
		goto i
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = aH
	if aH != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
i:
	L = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if L == 0 {
		goto j
	}
	aI = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aI {
		goto j
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = aJ
	if aJ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
j:
	aK = m.G1
	Fn9657(m, aK+7057, 887, aK+2429)
	a = m.M
	F = 0
d:
	m.G0 = b + 112
	return F
e:
	T = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if T == 0 {
		goto k
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < b8 {
		goto k
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = b9
	if b9 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
k:
	U = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if U == 0 {
		goto l
	}
	ca = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ca {
		goto l
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cb
	if cb != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
l:
	V = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if V == 0 {
		goto m
	}
	cc = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cc {
		goto m
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cd
	if cd != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
m:
	W = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if W == 0 {
		F = v
		goto d
	}
	ce = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ce {
		F = v
		goto d
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cf
	if cf != 0 {
		F = v
		goto d
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	F = v
	goto d
a:
	b7 = m.G1
	Fn9657(m, b7+7057, h, b7+2429)
	a = m.M
	v = 0
	goto e
t:
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
	h = b5
	goto a
f:
	if r == 0 {
		goto n
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bZ {
		goto n
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b0
	if b0 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
n:
	if s == 0 {
		goto o
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b1 {
		goto o
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b2
	if b2 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
o:
	if u == 0 {
		h = t
		goto a
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b3 {
		h = t
		goto a
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = b4
	if b4 != 0 {
		h = t
		goto a
	}
	b5 = t
	b6 = u
	goto t
u:
	bX = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bX {
		r = O
		s = P
		t = Q
		u = R
		goto f
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bY
	if bY != 0 {
		r = O
		s = P
		t = Q
		u = R
		goto f
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	r = O
	s = P
	t = Q
	u = R
	goto f
v:
	a6 = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[104])))
	ag = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[105])))
	cM = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, cL, ag, cM)
	a = m.M
	if C == 0 {
		goto T
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a7 {
		c = C
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = a7 + 1
	c = C
w:
	cQ = m.G14
	ba = *(*int32)(unsafe.Add(a, uint32(cQ)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+52))
	bc = *(*int32)(unsafe.Add(a, uint32(ba)+56))
	if bc == 0 {
		goto x
	}
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	if bd == 0 {
		goto x
	}
	cR = m.G14
	cS = m.T0[bd].(func(*base.Module, int32, int32) int32)(m, cR, N)
	a = m.M
	f = cS
y:
	ah = 0
	if f != 0 {
		goto U
	}
	be = 0
	bM = ah
	bN = be
	bO = be
V:
	k = bM
	l = bN
	n = bO
	o = 0
b:
	bU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bU {
		goto z
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bV
	if bV != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	bW = 916
	if o == 0 {
		r = k
		s = l
		t = bW
		u = n
		goto f
	}
	O = k
	P = l
	Q = bW
	R = n
	S = o
	goto u
A:
	cD = m.G5
	if ay != cD {
		goto W
	}
	cE = *(*int32)(unsafe.Add(a, uint32(b)+96))
	N = cE
	e = aq
	a4 = au
	a5 = b + 68
	goto v
r:
	if l2 != 1 {
		goto S
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	aB = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aB {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aB + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aa
	cv = m.G5
	w = *(*int32)(unsafe.Add(a, uint32(cv)))
	if w < 1073741824 {
		goto Y
	}
	cw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cw
Z:
	cx = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cx
B:
	ab = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ab
	cz = *(*int32)(unsafe.Add(a, uint32(b)+96))
	N = cz
	e = ab
	a4 = ab
	a5 = b + 68
	goto v
g:
	H = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if H == 0 {
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < az {
		goto c
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aA
	if aA != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto c
s:
	cj = m.G1
	ck = Fn9762(m, l3, l1+l2<<2, b+64, b+96, l2, Y, cj+7072)
	a = m.M
	if ck < 0 {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if an != 0 {
		aq = an
		goto aa
	}
	cl = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < ao {
		goto ab
	}
	cm = m.G5
	*(*int32)(unsafe.Add(a, uint32(cm))) = ao + 1
ab:
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ap
	aq = ap
aa:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ar != 0 {
		au = ar
		goto ac
	}
	cn = m.G5
	as = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < as {
		goto ad
	}
	co = m.G5
	*(*int32)(unsafe.Add(a, uint32(co))) = as + 1
ad:
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = at
	au = at
ac:
	av = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if av != 0 {
		ay = av
		goto ae
	}
	cp = m.G5
	aw = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < aw {
		goto af
	}
	cq = m.G5
	*(*int32)(unsafe.Add(a, uint32(cq))) = aw + 1
af:
	ax = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ax
	ay = ax
ae:
	if l2 != 0 {
		goto A
	}
	cr = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if cr != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G + 7072
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G + 125320
	cs = m.G15
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = m.Env.PyErr_Format(m, ct, G+124861, b+32)
	a = m.M
	goto g
R:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < am {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = am + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Z
	goto s
ah:
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(aD))) = w + 2
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aD
	if 1073741821 < w {
		goto B
	}
	cy = m.G5
	*(*int32)(unsafe.Add(a, uint32(cy))) = w + 3
	goto B
Y:
	aC = m.G5
	*(*int32)(unsafe.Add(a, uint32(aC))) = w + 1
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aC
	if w != 1073741823 {
		goto ah
	}
	goto Z
W:
	ac = 909
	cF = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[106])))
	j = Fn9642(m, cG)
	a = m.M
	if j == 0 {
		h = ac
		goto a
	}
	cH = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cI = m.G12
	if cH == cI {
		goto ai
	}
	p = 0
	aP = b + 68
	x = j
	aQ = -2147483647
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	af = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cK
	q = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[109])))
	if q == 0 {
		goto ak
	}
	aR = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aR {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aR + 1
al:
	B = m.Env.PyObject_Vectorcall(m, x, aP, aQ, q)
	a = m.M
	Fn9629(m, p)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aS {
		goto C
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aT
	if aT != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
C:
	aU = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aU {
		goto D
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aV
	if aV != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
D:
	if B == 0 {
		h = ac
		goto a
	}
	aW = 0
	Fn9698(m, B, aW, aW)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aX {
		h = ac
		goto a
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aY
	aZ = 909
	if aY != 0 {
		h = aZ
		goto a
	}
	b5 = aZ
	b6 = B
	goto t
ai:
	ad = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aL {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aL + 1
am:
	aM = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aM {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aM + 1
an:
	aN = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aN {
		goto E
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aO
	if aO != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
E:
	p = ae
	aP = b + 64
	x = ad
	aQ = 2
	goto aj
ak:
	a0 = 0
	if p == a0 {
		goto p
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a1 {
		goto p
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a2
	if a2 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
p:
	a3 = 0
	O = a3
	P = a3
	Q = 909
	R = a0
	S = x
	goto u
T:
	a8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a8 == 0 {
		goto F
	}
	cN = m.G22
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = m.Env.PyErr_GivenExceptionMatches(m, a8, cO)
	a = m.M
	if cP != 0 {
		goto ao
	}
	h = 916
	goto a
F:
	a9 = Fn9660(m, ag)
	a = m.M
	if a9 != 0 {
		c = a9
		goto w
	}
	h = 916
	goto a
ao:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto F
x:
	if bb == 0 {
		goto ap
	}
	cT = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	if cT != 0 {
		cU = m.G14
		cV = Fn9665(m, cU, N)
		a = m.M
		f = cV
		goto y
	}
ap:
	cW = m.G14
	cX = Fn9666(m, cW, N)
	a = m.M
	f = cX
	goto y
G:
	bT = 0
	k = ah
	l = bT
	n = bT
	o = f
	goto b
aq:
	bP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bP {
		goto H
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bQ
	if bQ != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
H:
	bR = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bR {
		v = A
		goto e
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bS
	if bS != 0 {
		v = A
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	v = A
	goto e
U:
	bf = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[104])))
	ai = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[110])))
	cZ = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, cY, ai, cZ)
	a = m.M
	if D == 0 {
		goto ar
	}
	bg = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bg {
		i = D
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bg + 1
	i = D
I:
	c3 = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[111])))
	c4 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(c4)+72))
	if bk == 0 {
		goto as
	}
	c5 = m.T0[bk].(func(*base.Module, int32, int32) int32)(m, i, bj)
	a = m.M
	d = c5
at:
	if d != 0 {
		goto au
	}
	k = ah
	l = i
	n = 0
	o = f
	goto b
ar:
	bh = m.Env.PyErr_Occurred(m)
	a = m.M
	if bh == 0 {
		goto av
	}
	c0 = m.G22
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = m.Env.PyErr_GivenExceptionMatches(m, bh, c1)
	a = m.M
	if c2 == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
av:
	bi = Fn9660(m, ai)
	a = m.M
	if bi == 0 {
		goto G
	}
	i = bi
	goto I
as:
	c6 = m.Env.PyObject_GetAttr(m, i, bj)
	a = m.M
	d = c6
	goto at
au:
	bl = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bl {
		goto J
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bm
	if bm != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
J:
	c7 = m.G18
	if e == c7 {
		goto K
	}
	c8 = m.G17
	if e == c8 {
		goto K
	}
	c9 = m.G5
	if e != c9 {
		goto aw
	}
K:
	da = m.G18
	bp = base.B2i32(e == da)
ax:
	if bp == 0 {
		goto ay
	}
	bq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bq {
		y = e
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bq + 1
	y = e
L:
	db = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dc = m.G12
	if db == dc {
		goto az
	}
	bx = -2147483646
	z = 0
	E = d
	by = a5
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = z
	al = Fn9643(m, E, by, bx)
	a = m.M
	if z == 0 {
		goto q
	}
	bz = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bz {
		goto q
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bA
	if bA != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
q:
	bB = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bB {
		goto M
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bC
	if bC != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
M:
	bD = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bD {
		goto N
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bE
	if bE != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
N:
	bF = 0
	if al != 0 {
		goto aB
	}
	bG = 0
	k = bG
	l = bF
	n = bG
	o = f
	goto b
aw:
	bn = 0
	bo = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if bn <= bo {
		bp = bo
		goto ax
	}
	k = bn
	l = 0
	n = d
	o = f
	goto b
ay:
	br = 0
	bs = m.Env.PyLong_FromLong(m, br)
	a = m.M
	if bs != 0 {
		y = bs
		goto L
	}
	k = br
	l = 0
	n = d
	o = f
	goto b
az:
	aj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bt {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bt + 1
aC:
	bu = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bu {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bu + 1
aD:
	bv = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bv {
		goto O
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bw
	if bw != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
O:
	bx = 3
	z = ak
	E = aj
	by = b + 64
	goto aA
aB:
	g = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if g == 0 {
		k = al
		l = bF
		n = 0
		o = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = al
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = f
	bH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+52))
	bJ = *(*int32)(unsafe.Add(a, uint32(bH)+56))
	if bJ == 0 {
		goto P
	}
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	if bK == 0 {
		goto P
	}
	dd = m.T0[bK].(func(*base.Module, int32, int32) int32)(m, c, g)
	a = m.M
	A = dd
Q:
	if A != 0 {
		goto aq
	}
	bL = 0
	bM = bL
	bN = bL
	bO = g
	goto V
P:
	if bI == 0 {
		goto aE
	}
	de = *(*int32)(unsafe.Add(a, uint32(bI)+12))
	if de != 0 {
		df = Fn9665(m, c, g)
		a = m.M
		A = df
		goto Q
	}
aE:
	dg = Fn9666(m, c, g)
	a = m.M
	A = dg
	goto Q
}
func Fn9793(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bD, e9, b, bE, aC, bF, aV, bG, aW, bH, aX, bI, fa, fb, aY, bJ int32
	var aZ, bK, a0, bL, aD, fc, fd, fe, ff, fg, bM, bN, a1, a2, fh, a3 int32
	var a4, D, E, fi, fj, fk, fl, bO, p, fm, c, d, bP, bQ, fn, a5 int32
	var fo, U, bR, bS, fp, fq, fr, bT, i, bU, fs, a6, ft, V, bV, bW int32
	var fu, fv, fw, bX, q, fx, bY, fy, bZ, fz, fA, w, aE, b0, b1, b2 int32
	var fB, b3, fC, b4, fD, fE, F, fF, fG, a7, a8, b5, b6, b7, b8, W int32
	var b9, G, ca, H, cb, cc, cd, ce, cf, cg, ch, ci, cj, fH, fI, fJ int32
	var ck, cl, cm, fK, a9, fL, X, cn, co, fM, fN, fO, cp, e, cq, fP int32
	var ba, fQ, Y, cr, cs, fR, fS, fT, ct, r, fU, cu, fV, cv, fW, fX int32
	var x, cw, cx, cy, fY, cz, fZ, cA, f0, f1, I, cB, f2, f3, bb, bc int32
	var cC, cD, cE, cF, Z, J, cG, cH, K, cI, cJ, cK, cL, cM, cN, cO int32
	var cP, cQ, f4, f5, f6, cR, cS, cT, f7, bd, f8, aa, cU, cV, f9, ga int32
	var gb, cW, f, cX, gc, be, gd, ab, cY, cZ, ge, gf, gg, c0, s, gh int32
	var c1, gi, c2, gj, gk, y, c3, c4, c5, gl, c6, gm, c7, gn, gp, L int32
	var c8, gq, gr, bf, bg, c9, da, db, dc, ac, dd, N, de, O, df, dg int32
	var dh, di, dj, dk, dl, dm, dn, gs, gt, gu, do, dp, dq, gv, bh, gw int32
	var ad, dr, ds, gx, gy, gz, dt, g, du, gA, bi, gB, ae, dv, dw, gC int32
	var gD, gE, dx, t, gF, dy, gG, dz, gH, gI, z, dA, dB, dC, gJ, dD int32
	var gK, dE, gL, gM, P, dF, gN, gO, bj, bk, dG, dH, dI, dJ, Q, dK int32
	var af, dL, R, dM, dN, dO, dP, dQ, dR, dS, dT, dU, gP, gQ, gR, dV int32
	var dW, dX, gS, bl, gT, ag, dY, dZ, gU, gV, gW, d0, u, gX, d1, gY int32
	var d2, gZ, g0, h, d3, d4, g1, d5, g2, d6, g3, g4, A, d7, S, d8 int32
	var d9, ea, eb, ec, ed, ee, g5, g6, bm, bn, ef, eg, eh, ei, T, ej int32
	var ek, ah, ai, el, em, en, eo, g7, g8, bo, bp, ep, eq, er, es, aj int32
	var et, bq, eu, ev, ew, ex, ey, ez, eA, eB, eC, br, aF, aG, bs, eD int32
	var eE, eF, ak, al, bt, bu, bv, eG, j, k, l, n, o, bw, bx, by int32
	var am, bz, bA, eH, eI, eJ, eK, bB, aH, aI, aJ, aK, aL, aM, eL, eM int32
	var an, ao, ap, aq, ar, as, at, au, av, aw, eN, eO, B, C, ax, aN int32
	var eP, eQ, eR, eS, eT, bC, ay, az, eU, eV, v, aO, eW, eX, aP, eY int32
	var eZ, aQ, e0, e1, aA, aR, g9, ha, hb, aS, e2, e3, aT, e4, e5, aU int32
	var e6, e7, e8, aB int32
	var hc, hd int64
	_, _ = fe, hb
	bD = 0
	e9 = m.G0
	b = e9 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	bE = m.G1
	hc = *(*int64)(unsafe.Add(a, uint32(bE)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(bE)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hd
	if l3 == bD {
		goto C
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aC < 0 {
		goto d
	}
	if aC == 0 {
		goto C
	}
	bF = l1 + l2<<2
	switch l2 {
	case 0:
		goto aE
	case 1:
		goto D
	case 2:
		goto E
	case 3:
		goto aF
	default:
	}
aG:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	aD = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aD + 109833
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aD + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aD + 27635
	fc = m.G15
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	fe = m.Env.PyErr_Format(m, fd, aD+124861, b)
	a = m.M
e:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aT == 0 {
		goto j
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < e4 {
		goto j
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = e5
	if e5 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
j:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aU == 0 {
		goto k
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < e6 {
		goto k
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = e7
	if e7 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
k:
	e8 = m.G1
	Fn9657(m, e8+109457, 1304, e8+2429)
	a = m.M
	aB = 0
f:
	m.G0 = b + 96
	return aB
d:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aS == 0 {
		goto e
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < e2 {
		goto e
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = e3
	if e3 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	aR = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aR + 109833
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aR + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aR + 27635
	g9 = m.G15
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	hb = m.Env.PyErr_Format(m, ha, aR+124861, b+32)
	a = m.M
	goto d
aH:
	aA = E + 2
	goto b
aI:
	aA = E + 3
	goto b
aJ:
	aA = l2 + a2
	goto b
g:
	p = *(*int32)(unsafe.Add(a, uint32(b)+88))
	fm = *(*int32)(unsafe.Add(a, uint32(b)+84))
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	d = m.Env.PyDict_New(m)
	a = m.M
	if d != 0 {
		goto aK
	}
	bP = m.G1
	Fn9657(m, bP+109457, 1306, bP+2429)
	a = m.M
	v = 0
h:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aO == 0 {
		goto l
	}
	eW = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < eW {
		goto l
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = eX
	if eX != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
l:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aP == 0 {
		goto m
	}
	eY = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eY {
		goto m
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = eZ
	if eZ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
m:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aQ == 0 {
		aB = v
		goto f
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < e0 {
		aB = v
		goto f
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = e1
	if e1 != 0 {
		aB = v
		goto f
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	aB = v
	goto f
F:
	bM = 3
	bN = l2 & bM
	if bN == bM {
		a4 = l2
		goto aL
	}
	a1 = b + 80 + l2<<2
	a2 = 0
aM:
	fh = *(*int32)(unsafe.Add(a, uint32(a1)))
	if fh == 0 {
		goto aJ
	}
	a3 = a2 + 1
	if bN^a3 != 3 {
		a1 = a1 + 4
		a2 = a3
		goto aM
	}
	a4 = l2 + a3
aL:
	if uint32(l2) < 3 {
		goto g
	}
	D = b + 80 + a4<<2
	E = a4
aN:
	fi = *(*int32)(unsafe.Add(a, uint32(D)))
	if fi == 0 {
		aA = E
		goto b
	}
	fj = *(*int32)(unsafe.Add(a, uint32(D+4)))
	if fj != 0 {
		goto aO
	}
	aA = E + 1
	goto b
aE:
	ff = m.G1
	fg = Fn9762(m, l3, bF, b+64, b+80, l2, aC, ff+109833)
	a = m.M
	if fg < 0 {
		goto d
	}
	goto F
C:
	if l2 != 3 {
		goto aG
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l1)))
	bJ = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < bJ {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = bJ + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < bK {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = bK + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < bL {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = bL + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a0
	goto g
D:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)))
	bI = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bI {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bI + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aX
	fa = m.G1
	fb = Fn9762(m, l3, bF, b+64, b+80, l2, aC, fa+109833)
	a = m.M
	if fb < 0 {
		goto d
	}
	if 2 < uint32(l2) {
		goto g
	}
	goto F
E:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bH {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bH + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aW
	goto D
aF:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bG {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bG + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aV
	goto E
aO:
	fk = *(*int32)(unsafe.Add(a, uint32(D+8)))
	if fk == 0 {
		goto aH
	}
	fl = *(*int32)(unsafe.Add(a, uint32(D+12)))
	if fl == 0 {
		goto aI
	}
	bO = E + 4
	if bO != 3 {
		D = D + 16
		E = bO
		goto aN
	}
	goto g
aK:
	bQ = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[104])))
	a5 = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[114])))
	fo = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, fn, a5, fo)
	a = m.M
	if U == 0 {
		goto aV
	}
	bR = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bR {
		i = U
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bR + 1
	i = U
G:
	bU = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[104])))
	a6 = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[115])))
	ft = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, fs, a6, ft)
	a = m.M
	if V == 0 {
		goto aW
	}
	bV = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bV {
		q = V
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bV + 1
	q = V
H:
	fx = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[116])))
	fy = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(fy)+72))
	if bZ == 0 {
		goto aX
	}
	fz = m.T0[bZ].(func(*base.Module, int32, int32) int32)(m, q, bY)
	a = m.M
	w = fz
aY:
	aE = 1306
	if w != 0 {
		goto aZ
	}
	b0 = 0
	j = q
	k = i
	l = b0
	n = b0
	o = aE
a:
	bw = j
	bx = k
	by = l
	am = 0
	bz = n
	bA = o
a0:
	eH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eH {
		goto I
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eI
	if eI != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
I:
	if am == 0 {
		goto n
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < eJ {
		goto n
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = eK
	if eK != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
n:
	bB = 0
	if bz == bB {
		an = bw
		ao = bx
		ap = by
		aq = bB
		ar = bA
		goto o
	}
	aH = bw
	aI = bx
	aJ = by
	aK = bB
	aL = bz
	aM = bA
a1:
	eL = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < eL {
		an = aH
		ao = aI
		ap = aJ
		aq = aK
		ar = aM
		goto o
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = eM
	if eM != 0 {
		an = aH
		ao = aI
		ap = aJ
		aq = aK
		ar = aM
		goto o
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	an = aH
	ao = aI
	ap = aJ
	aq = aK
	ar = aM
o:
	if ao == 0 {
		B = an
		C = ap
		ax = aq
		aN = ar
		goto p
	}
	as = an
	at = ao
	au = ap
	av = aq
	aw = ar
J:
	eN = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < eN {
		B = as
		C = au
		ax = av
		aN = aw
		goto p
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = eO
	if eO != 0 {
		B = as
		C = au
		ax = av
		aN = aw
		goto p
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	B = as
	C = au
	ax = av
	aN = aw
p:
	if B == 0 {
		goto q
	}
	eP = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eP {
		goto q
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eQ
	if eQ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
q:
	if C == 0 {
		goto r
	}
	eR = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eR {
		goto r
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eS
	if eS != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
r:
	eT = m.G1
	Fn9657(m, eT+109457, aN, eT+2429)
	a = m.M
	bC = 0
	if ax == bC {
		v = bC
		goto h
	}
	ay = bC
	az = ax
K:
	eU = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < eU {
		v = ay
		goto h
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = eV
	if eV != 0 {
		v = ay
		goto h
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	v = ay
	goto h
s:
	eG = 0
	j = bt
	k = eG
	l = bu
	n = eG
	o = bv
	goto a
c:
	bt = 0
	bu = ak
	bv = al
	goto s
L:
	ak = 0
	al = 1306
	goto c
aV:
	bS = m.Env.PyErr_Occurred(m)
	a = m.M
	if bS == 0 {
		goto a2
	}
	fp = m.G22
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	fr = m.Env.PyErr_GivenExceptionMatches(m, bS, fq)
	a = m.M
	if fr == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a2:
	bT = Fn9660(m, a5)
	a = m.M
	if bT == 0 {
		goto L
	}
	i = bT
	goto G
M:
	eF = 0
	j = eF
	k = i
	l = eD
	n = eF
	o = eE
	goto a
N:
	eD = 0
	eE = 1306
	goto M
aW:
	bW = m.Env.PyErr_Occurred(m)
	a = m.M
	if bW == 0 {
		goto a3
	}
	fu = m.G22
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	fw = m.Env.PyErr_GivenExceptionMatches(m, bW, fv)
	a = m.M
	if fw == 0 {
		goto N
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a3:
	bX = Fn9660(m, a6)
	a = m.M
	if bX == 0 {
		goto N
	}
	q = bX
	goto H
aX:
	fA = m.Env.PyObject_GetAttr(m, q, bY)
	a = m.M
	w = fA
	goto aY
aZ:
	b1 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b1 {
		goto O
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b2
	if b2 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
O:
	fB = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[117])))
	fC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(fC)+72))
	if b4 == 0 {
		goto a4
	}
	fD = m.T0[b4].(func(*base.Module, int32, int32) int32)(m, c, b3)
	a = m.M
	F = fD
a5:
	if F == 0 {
		eD = w
		eE = aE
		goto M
	}
	fF = *(*int32)(unsafe.Add(a, uint32(i)+4))
	fG = m.G12
	if fF == fG {
		goto a6
	}
	W = i
	b9 = b + 68
	G = 0
	ca = -2147483646
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = G
	H = Fn9643(m, W, b9, ca)
	a = m.M
	if G == 0 {
		goto t
	}
	cb = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cb {
		goto t
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cc
	if cc != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
t:
	cd = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cd {
		goto P
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ce
	if ce != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
P:
	cf = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cf {
		goto Q
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cg
	if cg != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
Q:
	ch = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ch {
		goto R
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ci
	if ci != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
R:
	if H != 0 {
		goto a8
	}
	ak = 0
	al = aE
	goto c
a4:
	fE = m.Env.PyObject_GetAttr(m, c, b3)
	a = m.M
	F = fE
	goto a5
a6:
	a7 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	b5 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < b5 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = b5 + 1
a9:
	b6 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < b6 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = b6 + 1
ba:
	b7 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b7 {
		goto S
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b8
	if b8 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
S:
	W = a7
	b9 = b + 64
	G = a8
	ca = 3
	goto a7
a8:
	cj = 0
	fH = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[118])))
	fJ = m.Env.PyDict_SetItem(m, d, fI, H)
	a = m.M
	if fJ < cj {
		aF = cj
		aG = H
		goto i
	}
	ck = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ck {
		goto T
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cl
	if cl != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
T:
	cm = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[104])))
	a9 = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[114])))
	fL = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	X = m.Env.X_PyDict_GetItem_KnownHash(m, fK, a9, fL)
	a = m.M
	if X == 0 {
		goto bb
	}
	cn = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cn {
		e = X
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = cn + 1
	e = X
U:
	cq = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[104])))
	ba = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[115])))
	fQ = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, fP, ba, fQ)
	a = m.M
	if Y == 0 {
		goto bc
	}
	cr = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cr {
		r = Y
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = cr + 1
	r = Y
V:
	fU = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[116])))
	fV = *(*int32)(unsafe.Add(a, uint32(r)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(fV)+72))
	if cv == 0 {
		goto bd
	}
	fW = m.T0[cv].(func(*base.Module, int32, int32) int32)(m, r, cu)
	a = m.M
	x = fW
be:
	if x != 0 {
		goto bf
	}
	cw = 0
	j = e
	k = cw
	l = r
	n = cw
	o = 1307
	goto a
i:
	bs = 0
	bw = bs
	bx = bs
	by = aF
	am = aG
	bz = bs
	bA = aE
	goto a0
u:
	ak = 0
	al = 1307
	goto c
bb:
	co = m.Env.PyErr_Occurred(m)
	a = m.M
	if co == 0 {
		goto bg
	}
	fM = m.G22
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	fO = m.Env.PyErr_GivenExceptionMatches(m, co, fN)
	a = m.M
	if fO == 0 {
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bg:
	cp = Fn9660(m, a9)
	a = m.M
	if cp == 0 {
		goto u
	}
	e = cp
	goto U
W:
	bt = e
	bu = 0
	bv = 1307
	goto s
bc:
	cs = m.Env.PyErr_Occurred(m)
	a = m.M
	if cs == 0 {
		goto bh
	}
	fR = m.G22
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	fT = m.Env.PyErr_GivenExceptionMatches(m, cs, fS)
	a = m.M
	if fT == 0 {
		goto W
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bh:
	ct = Fn9660(m, ba)
	a = m.M
	if ct == 0 {
		goto W
	}
	r = ct
	goto V
bd:
	fX = m.Env.PyObject_GetAttr(m, r, cu)
	a = m.M
	x = fX
	goto be
bf:
	cx = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cx {
		goto X
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cy
	if cy != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
X:
	fY = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[119])))
	fZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(fZ)+72))
	if cA == 0 {
		goto bi
	}
	f0 = m.T0[cA].(func(*base.Module, int32, int32) int32)(m, c, cz)
	a = m.M
	I = f0
bj:
	if I != 0 {
		goto bk
	}
	cB = 0
	j = e
	k = cB
	l = cB
	n = x
	o = 1307
	goto a
bi:
	f1 = m.Env.PyObject_GetAttr(m, c, cz)
	a = m.M
	I = f1
	goto bj
bk:
	f2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f3 = m.G12
	if f2 == f3 {
		goto bl
	}
	Z = e
	J = 0
	cG = b + 68
	cH = -2147483646
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = J
	K = Fn9643(m, Z, cG, cH)
	a = m.M
	if J == 0 {
		goto v
	}
	cI = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cI {
		goto v
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cJ
	if cJ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
v:
	cK = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cK {
		goto Y
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cL
	if cL != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
Y:
	cM = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cM {
		goto Z
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cN
	if cN != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
Z:
	cO = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cO {
		goto aa
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cP
	if cP != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aa:
	if K == 0 {
		goto u
	}
	cQ = 0
	f4 = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[120])))
	f6 = m.Env.PyDict_SetItem(m, d, f5, K)
	a = m.M
	if f6 < cQ {
		aF = cQ
		aG = K
		goto i
	}
	cR = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cR {
		goto ab
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cS
	if cS != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ab:
	cT = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[104])))
	bd = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[114])))
	f8 = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, f7, bd, f8)
	a = m.M
	if aa == 0 {
		goto bn
	}
	cU = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cU {
		f = aa
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = cU + 1
	f = aa
ac:
	cX = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[104])))
	be = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[115])))
	gd = *(*int32)(unsafe.Add(a, uint32(be)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, gc, be, gd)
	a = m.M
	if ab == 0 {
		goto bo
	}
	cY = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cY {
		s = ab
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = cY + 1
	s = ab
ad:
	gh = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[116])))
	gi = *(*int32)(unsafe.Add(a, uint32(s)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(gi)+72))
	if c2 == 0 {
		goto bp
	}
	gj = m.T0[c2].(func(*base.Module, int32, int32) int32)(m, s, c1)
	a = m.M
	y = gj
bq:
	if y != 0 {
		goto br
	}
	c3 = 0
	j = c3
	k = c3
	l = f
	n = s
	o = 1308
	goto a
bl:
	bb = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cC = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < cC {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = cC + 1
bs:
	cD = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < cD {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = cD + 1
bt:
	cE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cE {
		goto ae
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cF
	if cF != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ae:
	Z = bb
	J = bc
	cG = b + 64
	cH = 3
	goto bm
w:
	ak = 0
	al = 1308
	goto c
bn:
	cV = m.Env.PyErr_Occurred(m)
	a = m.M
	if cV == 0 {
		goto bu
	}
	f9 = m.G22
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	gb = m.Env.PyErr_GivenExceptionMatches(m, cV, ga)
	a = m.M
	if gb == 0 {
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bu:
	cW = Fn9660(m, bd)
	a = m.M
	if cW == 0 {
		goto w
	}
	f = cW
	goto ac
af:
	bt = 0
	bu = f
	bv = 1308
	goto s
bo:
	cZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cZ == 0 {
		goto bv
	}
	ge = m.G22
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	gg = m.Env.PyErr_GivenExceptionMatches(m, cZ, gf)
	a = m.M
	if gg == 0 {
		goto af
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bv:
	c0 = Fn9660(m, be)
	a = m.M
	if c0 == 0 {
		goto af
	}
	s = c0
	goto ad
bp:
	gk = m.Env.PyObject_GetAttr(m, s, c1)
	a = m.M
	y = gk
	goto bq
br:
	c4 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < c4 {
		goto ag
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = c5
	if c5 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ag:
	gl = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[121])))
	gm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(gm)+72))
	if c7 == 0 {
		goto bw
	}
	gn = m.T0[c7].(func(*base.Module, int32, int32) int32)(m, c, c6)
	a = m.M
	L = gn
bx:
	if L != 0 {
		goto by
	}
	c8 = 0
	j = c8
	k = y
	l = f
	n = c8
	o = 1308
	goto a
bw:
	gp = m.Env.PyObject_GetAttr(m, c, c6)
	a = m.M
	L = gp
	goto bx
by:
	gq = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gr = m.G12
	if gq == gr {
		goto bz
	}
	ac = f
	dd = b + 68
	N = 0
	de = -2147483646
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = N
	O = Fn9643(m, ac, dd, de)
	a = m.M
	if N == 0 {
		goto x
	}
	df = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < df {
		goto x
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dg
	if dg != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
x:
	dh = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dh {
		goto ah
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = di
	if di != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ah:
	dj = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dj {
		goto ai
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dk
	if dk != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ai:
	dl = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dl {
		goto aj
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dm
	if dm != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aj:
	if O == 0 {
		goto w
	}
	dn = 0
	gs = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[122])))
	gu = m.Env.PyDict_SetItem(m, d, gt, O)
	a = m.M
	if gu < dn {
		aF = dn
		aG = O
		goto i
	}
	do = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < do {
		goto ak
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dp
	if dp != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ak:
	dq = m.G1
	gv = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[104])))
	bh = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[114])))
	gw = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	ad = m.Env.X_PyDict_GetItem_KnownHash(m, gv, bh, gw)
	a = m.M
	if ad == 0 {
		goto bB
	}
	dr = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dr {
		g = ad
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = dr + 1
	g = ad
al:
	du = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[104])))
	bi = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[115])))
	gB = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	ae = m.Env.X_PyDict_GetItem_KnownHash(m, gA, bi, gB)
	a = m.M
	if ae == 0 {
		goto bC
	}
	dv = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dv {
		t = ae
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = dv + 1
	t = ae
am:
	gF = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[116])))
	gG = *(*int32)(unsafe.Add(a, uint32(t)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(gG)+72))
	if dz == 0 {
		goto bD
	}
	gH = m.T0[dz].(func(*base.Module, int32, int32) int32)(m, t, dy)
	a = m.M
	z = gH
bE:
	if z != 0 {
		goto bF
	}
	dA = 0
	j = dA
	k = t
	l = dA
	n = g
	o = 1309
	goto a
bz:
	bf = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(f)+12))
	c9 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < c9 {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = c9 + 1
bG:
	da = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < da {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = da + 1
bH:
	db = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < db {
		goto an
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dc
	if dc != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
an:
	ac = bf
	dd = b + 64
	N = bg
	de = 3
	goto bA
y:
	ak = 0
	al = 1309
	goto c
bB:
	ds = m.Env.PyErr_Occurred(m)
	a = m.M
	if ds == 0 {
		goto bI
	}
	gx = m.G22
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	gz = m.Env.PyErr_GivenExceptionMatches(m, ds, gy)
	a = m.M
	if gz == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bI:
	dt = Fn9660(m, bh)
	a = m.M
	if dt == 0 {
		goto y
	}
	g = dt
	goto al
ao:
	br = 0
	j = br
	k = br
	l = br
	n = g
	o = 1309
	goto a
bC:
	dw = m.Env.PyErr_Occurred(m)
	a = m.M
	if dw == 0 {
		goto bJ
	}
	gC = m.G22
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	gE = m.Env.PyErr_GivenExceptionMatches(m, dw, gD)
	a = m.M
	if gE == 0 {
		goto ao
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bJ:
	dx = Fn9660(m, bi)
	a = m.M
	if dx == 0 {
		goto ao
	}
	t = dx
	goto am
bD:
	gI = m.Env.PyObject_GetAttr(m, t, dy)
	a = m.M
	z = gI
	goto bE
bF:
	dB = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dB {
		goto ap
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dC
	if dC != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ap:
	gJ = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[123])))
	gK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dE = *(*int32)(unsafe.Add(a, uint32(gK)+72))
	if dE == 0 {
		goto bK
	}
	gL = m.T0[dE].(func(*base.Module, int32, int32) int32)(m, c, dD)
	a = m.M
	P = gL
bL:
	if P != 0 {
		goto bM
	}
	dF = 0
	j = z
	k = dF
	l = dF
	n = g
	o = 1309
	goto a
bK:
	gM = m.Env.PyObject_GetAttr(m, c, dD)
	a = m.M
	P = gM
	goto bL
bM:
	gN = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gO = m.G12
	if gN == gO {
		goto bN
	}
	Q = 0
	dK = b + 68
	af = g
	dL = -2147483646
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Q
	R = Fn9643(m, af, dK, dL)
	a = m.M
	if Q == 0 {
		goto z
	}
	dM = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dM {
		goto z
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dN
	if dN != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
z:
	dO = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dO {
		goto aq
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dP
	if dP != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aq:
	dQ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dQ {
		goto ar
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dR
	if dR != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ar:
	dS = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dS {
		goto as
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dT
	if dT != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
as:
	if R == 0 {
		goto y
	}
	dU = 0
	gP = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[124])))
	gR = m.Env.PyDict_SetItem(m, d, gQ, R)
	a = m.M
	if gR < dU {
		aF = dU
		aG = R
		goto i
	}
	dV = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dV {
		goto at
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dW
	if dW != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
at:
	dX = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[104])))
	bl = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[115])))
	gT = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, gS, bl, gT)
	a = m.M
	if ag == 0 {
		goto bP
	}
	dY = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dY {
		u = ag
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = dY + 1
	u = ag
au:
	gX = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[125])))
	gY = *(*int32)(unsafe.Add(a, uint32(u)+4))
	d2 = *(*int32)(unsafe.Add(a, uint32(gY)+72))
	if d2 == 0 {
		goto bQ
	}
	gZ = m.T0[d2].(func(*base.Module, int32, int32) int32)(m, u, d1)
	a = m.M
	h = gZ
bR:
	if h != 0 {
		goto bS
	}
	d8 = 0
	d9 = u
	ea = 1312
bT:
	eb = 0
	aH = eb
	aI = d8
	aJ = eb
	aK = d
	aL = d9
	aM = ea
	goto a1
bN:
	bj = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(g)+12))
	dG = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < dG {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = dG + 1
bU:
	dH = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < dH {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = dH + 1
bV:
	dI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dI {
		goto av
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dJ
	if dJ != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
av:
	Q = bk
	dK = b + 64
	af = bj
	dL = 3
	goto bO
A:
	eC = m.G1
	Fn9657(m, eC+109457, 1312, eC+2429)
	a = m.M
	ay = 0
	az = d
	goto K
bP:
	dZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if dZ == 0 {
		goto bW
	}
	gU = m.G22
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	gW = m.Env.PyErr_GivenExceptionMatches(m, dZ, gV)
	a = m.M
	if gW == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bW:
	d0 = Fn9660(m, bl)
	a = m.M
	if d0 == 0 {
		goto A
	}
	u = d0
	goto au
bQ:
	g0 = m.Env.PyObject_GetAttr(m, u, d1)
	a = m.M
	h = g0
	goto bR
bX:
	ec = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ec {
		goto aw
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ed
	if ed != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aw:
	ee = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ee {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ee + 1
bY:
	g5 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	g6 = m.G12
	if g5 == g6 {
		goto bZ
	}
	T = 0
	ej = b + 68
	ek = -2147483647
	ah = p
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fm
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = T
	ai = Fn9643(m, ah, ej, ek)
	a = m.M
	if T == 0 {
		goto B
	}
	el = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < el {
		goto B
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = em
	if em != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
B:
	en = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < en {
		goto ax
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = eo
	if eo != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
ax:
	if ai != 0 {
		goto b1
	}
	as = S
	at = h
	au = 0
	av = d
	aw = 1314
	goto J
bS:
	d3 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < d3 {
		goto ay
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = d4
	if d4 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ay:
	g1 = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[126])))
	g2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(g2)+72))
	if d6 == 0 {
		goto b2
	}
	g3 = m.T0[d6].(func(*base.Module, int32, int32) int32)(m, c, d5)
	a = m.M
	A = g3
b3:
	if A != 0 {
		goto b4
	}
	d7 = 0
	as = d7
	at = h
	au = d7
	av = d
	aw = 1313
	goto J
b2:
	g4 = m.Env.PyObject_GetAttr(m, c, d5)
	a = m.M
	A = g4
	goto b3
b4:
	S = Fn9790(m, d, A)
	a = m.M
	if S != 0 {
		goto bX
	}
	d8 = h
	d9 = A
	ea = 1313
	goto bT
bZ:
	bm = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(p)+12))
	ef = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < ef {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = ef + 1
b5:
	eg = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < eg {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = eg + 1
b6:
	eh = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eh {
		goto az
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ei
	if ei != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
az:
	T = bn
	ej = b + 64
	ek = 2
	ah = bm
	goto b0
b1:
	g7 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	g8 = m.G12
	if g7 == g8 {
		goto b7
	}
	aj = h
	et = b + 68
	bq = 0
	eu = -2147483646
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = S
	ev = Fn9643(m, aj, et, eu)
	a = m.M
	Fn9629(m, bq)
	a = m.M
	ew = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ew {
		goto aA
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ex
	if ex != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aA:
	ey = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ey {
		goto aB
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ez
	if ez != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aB:
	eA = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < eA {
		goto aC
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = eB
	if eB != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aC:
	if ev != 0 {
		ay = ev
		az = d
		goto K
	}
	goto A
b7:
	bo = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ep = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < ep {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = ep + 1
b9:
	eq = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < eq {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = eq + 1
ca:
	er = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < er {
		goto aD
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = es
	if es != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aD:
	aj = bo
	et = b + 64
	bq = bp
	eu = 3
	goto b8
}
func Fn10746(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var J, fb, b, c, bB, bC, k, bD, bE, fc, aY, aZ, bF, bG, bH, fd int32
	var fe, x, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, aF, bS, aG, ff int32
	var fg, fh, d, a0, A, aH, bT, fi, fj, fk, fl, bU, fm, bV, fn, fo int32
	var l, bW, fp, a1, fq, am, bX, bY, fr, fs, ft, a2, K, fu, bZ, fv int32
	var b0, fw, fx, L, b1, b2, b3, a3, b4, b5, b6, b7, b8, b9, fy, ca int32
	var fz, fA, fB, N, cb, a4, cc, an, g, cd, ce, a5, n, ao, cf, cg int32
	var ch, fC, ci, y, z, fD, a6, cj, fE, B, a7, ck, fF, O, cl, cm int32
	var cn, co, fG, cp, fH, cq, fI, fJ, P, a8, cr, cs, ct, fK, fL, fM int32
	var cu, cv, fN, fO, fP, aI, Q, R, cw, cx, cy, cz, cA, cB, cC, cD int32
	var fQ, cE, cF, a9, cG, cH, ae, ba, fR, cI, fS, fT, bb, fU, fV, fW int32
	var fX, cJ, bc, aJ, cK, cL, cM, cN, cO, cP, cQ, cR, aK, cS, fY, fZ int32
	var f0, f1, cT, f2, cU, f3, f4, S, ap, cV, f5, bd, f6, aq, cW, cX int32
	var f7, f8, f9, cY, be, T, ga, cZ, gb, c0, gc, gd, U, c1, c2, bf int32
	var c3, c4, c5, c6, c7, c8, c9, da, db, ge, dc, e, f, gf, bg, dd int32
	var gg, h, bh, de, gh, ar, df, dg, dh, di, dj, dk, gi, gj, o, dl int32
	var dm, dn, do, gk, gl, gm, gn, dp, dq, dr, ds, gp, dt, gq, du, gr int32
	var gs, i, dv, dw, gt, gu, aL, dx, bi, dy, dz, dA, dB, dC, gv, gw int32
	var dD, dE, bj, gx, gy, gz, dF, dG, dH, gA, dI, gB, gC, gD, V, bk int32
	var dJ, af, dK, dL, as, p, dM, gE, dN, dO, gF, gG, dP, ag, ah, gH int32
	var bl, dQ, gI, C, bm, dR, gJ, W, dS, dT, dU, dV, gK, dW, gL, dX int32
	var gM, gN, X, bn, dY, dZ, d0, gO, gP, gQ, d1, d2, gR, gS, gT, at int32
	var au, av, d3, d4, d5, gU, aM, d6, d7, D, gV, aN, d8, d9, ea, eb int32
	var ec, ed, gW, ee, gX, gY, gZ, ef, bo, Y, eg, j, bp, eh, ei, ej int32
	var bq, q, br, g0, ek, bs, bt, g1, g2, bu, g3, g4, g5, g6, aO, aP int32
	var aQ, aR, el, bv, em, en, eo, ep, eq, aS, er, es, et, eu, ev, ew int32
	var bw, ai, aj, ex, ey, ez, eA, eB, bx, eC, eD, eE, eF, eG, eH, E int32
	var F, aT, by, bz, Z, aa, ab, bA, aw, ax, ay, az, aA, ac, eI, eJ int32
	var r, s, t, u, v, w, aU, eK, eL, G, aB, aC, H, I, aD, aV int32
	var eM, eN, eO, eP, eQ, eR, eS, eT, eU, ak, al, aE, eV, eW, eX, eY int32
	var aW, eZ, e0, e1, e2, e3, e4, e5, aX, g7, g8, g9, e6, e7, e8, e9 int32
	var fa, ad int32
	var ha int64
	_, _, _, _, _, _, _ = fh, fk, fB, f0, gD, gZ, g9
	J = 0
	fb = m.G0
	b = fb - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = J
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == J {
		ad = J
		goto d
	}
	bB = 1
	if bB < l2 {
		goto aC
	}
	bC = bB
aD:
	k = m.Env.PyTuple_FromArray(m, l1+4, bC+-1)
	a = m.M
	if k != 0 {
		goto aE
	}
	bD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bD {
		ad = J
		goto d
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bE
	if bE == 0 {
		e5 = J
		goto K
	}
	ad = J
d:
	m.G0 = b + 176
	return ad
a:
	e6 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < e6 {
		goto L
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = e7
	if e7 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
L:
	e8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e8 {
		goto M
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = e9
	if e9 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
M:
	fa = m.G1
	Fn10601(m, fa+10437, 291, fa+2275)
	a = m.M
	ad = J
	goto d
N:
	*(*int32)(unsafe.Add(a, uint32(b+128))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 1
	aX = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aX + 10497
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aX + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aX + 125320
	g7 = m.G15
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	g9 = m.Env.PyErr_Format(m, g8, aX+124861, b+112)
	a = m.M
	goto a
K:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ad = e5
	goto d
aE:
	fc = m.G1
	ha = *(*int64)(unsafe.Add(a, uint32(fc)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ha
	if l3 == 0 {
		goto O
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aY < 0 {
		goto a
	}
	if aY == 0 {
		goto O
	}
	if l2 == 0 {
		goto aF
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	bF = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < bF {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = bF + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aZ
aF:
	bG = 1
	if l2 < bG {
		goto aH
	}
	bH = bG
aI:
	fd = m.G1
	fe = Fn10720(m, l3, l1+l2<<2, b+144, c, b+140, bH, aY, fd+10497, 1)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if fe < 0 {
		goto aJ
	}
	if 0 < l2 {
		d = x
		goto l
	}
	bI = (1 - l2) & 7
	if bI == 0 {
		bN = l2
		goto aK
	}
	bJ = l2
	bK = bI
aL:
	if x == 0 {
		goto N
	}
	bL = bJ + 1
	bM = bK + -1
	if bM != 0 {
		bJ = bL
		bK = bM
		goto aL
	}
	bN = bL
aK:
	if uint32(l2+6) < 7 {
		d = x
		goto l
	}
	bO = bN + -1
aM:
	if x == 0 {
		goto N
	}
	bP = bO + 8
	if bP != 0 {
		bO = bP
		goto aM
	}
	d = x
l:
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = a0
	A = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	aH = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if aH != 0 {
		goto aN
	}
	bT = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bT + 56856
	fi = m.G11
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	fk = m.Env.PyErr_Format(m, fj, bT+62705, b+32)
	a = m.M
	E = a0
	F = 293
b:
	aT = 0
	r = aT
	s = aT
	t = aT
	u = E
	v = aT
	w = F
e:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if aU == 0 {
		G = r
		aB = s
		aC = t
		H = u
		I = v
		aD = w
		goto h
	}
	eK = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < eK {
		G = r
		aB = s
		aC = t
		H = u
		I = v
		aD = w
		goto h
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = eL
	if eL != 0 {
		G = r
		aB = s
		aC = t
		H = u
		I = v
		aD = w
		goto h
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	G = r
	aB = s
	aC = t
	H = u
	I = v
	aD = w
h:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if aV == 0 {
		goto m
	}
	eM = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < eM {
		goto m
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = eN
	if eN != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
m:
	if I == 0 {
		goto n
	}
	eO = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eO {
		goto n
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eP
	if eP != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
n:
	if H == 0 {
		goto o
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eQ {
		goto o
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eR
	if eR != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
o:
	if G == 0 {
		goto p
	}
	eS = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eS {
		goto p
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eT
	if eT != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
p:
	eU = m.G1
	Fn10601(m, eU+10437, aD, eU+2275)
	a = m.M
	ak = aB
	al = aC
	aE = 0
P:
	if ak == 0 {
		goto q
	}
	eV = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < eV {
		goto q
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = eW
	if eW != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
q:
	if al == 0 {
		goto r
	}
	eX = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < eX {
		goto r
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = eY
	if eY != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
r:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aW == 0 {
		goto s
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < eZ {
		goto s
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = e0
	if e0 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
s:
	e1 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < e1 {
		goto Q
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = e2
	if e2 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
Q:
	e3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e3 {
		ad = aE
		goto d
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = e4
	if e4 != 0 {
		ad = aE
		goto d
	}
	e5 = aE
	goto K
aC:
	bC = l2
	goto aD
O:
	if l2 < 1 {
		goto aO
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l1)))
	bS = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bS {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bS + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aF
	d = aF
	goto l
aH:
	bH = l2
	goto aI
aJ:
	if x == 0 {
		goto a
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bQ {
		goto a
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bR
	if bR != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto a
aO:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	aG = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aG + 10497
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aG + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aG + 125320
	ff = m.G15
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	fh = m.Env.PyErr_Format(m, fg, aG+124861, b)
	a = m.M
	goto a
f:
	eI = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < eI {
		goto R
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = eJ
	if eJ != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
R:
	r = aw
	s = ax
	t = ay
	u = 0
	v = az
	w = aA
	goto e
c:
	bA = 0
	aw = Z
	ax = bA
	ay = bA
	az = bA
	aA = aa
	ac = ab
	goto f
t:
	Z = 0
	aa = by
	ab = bz
	goto c
aN:
	fl = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[128])))
	fm = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(fm)+72))
	if bV == 0 {
		goto aQ
	}
	fn = m.T0[bV].(func(*base.Module, int32, int32) int32)(m, aH, bU)
	a = m.M
	l = fn
aR:
	if l != 0 {
		goto aS
	}
	E = 0
	F = 293
	goto b
aQ:
	fo = m.Env.PyObject_GetAttr(m, aH, bU)
	a = m.M
	l = fo
	goto aR
aS:
	bW = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[129])))
	a1 = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[130])))
	fq = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	am = m.Env.X_PyDict_GetItem_KnownHash(m, fp, a1, fq)
	a = m.M
	if am == 0 {
		goto aT
	}
	bX = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bX {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bX + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = am
	K = am
aV:
	fu = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[131])))
	fv = *(*int32)(unsafe.Add(a, uint32(K)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(fv)+72))
	if b0 == 0 {
		goto aW
	}
	fw = m.T0[b0].(func(*base.Module, int32, int32) int32)(m, K, bZ)
	a = m.M
	L = fw
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = L
	b1 = 293
	if L == 0 {
		by = b1
		bz = l
		goto t
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < b2 {
		goto S
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = b3
	if b3 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
S:
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = a3
	b4 = Fn10747(m, l, L)
	a = m.M
	if b4 < a3 {
		Z = a3
		aa = b1
		ab = l
		goto c
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b5 {
		goto T
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b6
	if b6 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
T:
	b7 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < b7 {
		goto U
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = b8
	if b8 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
U:
	b9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = b9
	if b4 == b9 {
		goto aY
	}
	fy = *(*int32)(unsafe.Add(a, uint32(A)+16))
	if fy != 0 {
		goto aZ
	}
	ca = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ca + 10525
	fz = m.G11
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	fB = m.Env.PyErr_Format(m, fA, ca+62705, b+96)
	a = m.M
	E = 0
	F = 294
	goto b
i:
	aw = aI
	ax = 0
	ay = 0
	az = c
	aA = ao
	ac = g
	goto f
u:
	E = 0
	F = 296
	goto b
V:
	aw = eE
	ax = eF
	ay = eG
	az = 0
	aA = eH
	ac = c
	goto f
W:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eC
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	eE = do
	eF = h
	eG = ar
	eH = eD
	goto V
v:
	eC = 0
	eD = bx
	goto W
X:
	eB = 0
	aw = eB
	ax = e
	ay = f
	az = eB
	aA = 301
	ac = eA
	goto f
g:
	ex = m.G5
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < ey {
		ak = ai
		al = aj
		aE = ex
		goto P
	}
	ez = m.G5
	*(*int32)(unsafe.Add(a, uint32(ez))) = ey + 1
	ak = ai
	al = aj
	aE = ez
	goto P
Y:
	er = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < er {
		goto Z
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = es
	if es != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
Z:
	et = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < et {
		goto aa
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eu
	if eu != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aa:
	ev = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ev {
		goto ab
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = ew
	if ew != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
ab:
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bw
	ai = bw
	aj = bw
	goto g
ac:
	eq = 0
	aw = em
	ax = eq
	ay = eq
	az = en
	aA = eo
	ac = ep
	goto f
a0:
	bv = m.Env.PyObject_Call(m, br, j, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bv
	if bv != 0 {
		aS = bv
		goto Y
	}
	em = bq
	en = q
	eo = ej
	ep = j
	goto ac
j:
	el = 0
	*(*int32)(unsafe.Add(a, uint32(aO))) = el
	em = el
	en = aP
	eo = aQ
	ep = aR
	goto ac
aT:
	bY = m.Env.PyErr_Occurred(m)
	a = m.M
	if bY == 0 {
		goto ad
	}
	fr = m.G22
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	ft = m.Env.PyErr_GivenExceptionMatches(m, bY, fs)
	a = m.M
	if ft != 0 {
		goto a1
	}
	aO = b + 168
	aP = 0
	aQ = 293
	aR = l
	goto j
ad:
	a2 = Fn10607(m, a1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = a2
	if a2 != 0 {
		K = a2
		goto aV
	}
	Z = 0
	aa = 293
	ab = l
	goto c
a1:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ad
aW:
	fx = m.Env.PyObject_GetAttr(m, K, bZ)
	a = m.M
	L = fx
	goto aX
aY:
	aK = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if aK != 0 {
		goto a2
	}
	cS = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cS + 56856
	fY = m.G11
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	f0 = m.Env.PyErr_Format(m, fZ, cS+62705, b+48)
	a = m.M
	goto u
aZ:
	N = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = N
	cb = 294
	a4 = 0
	if N == a4 {
		E = a4
		F = cb
		goto b
	}
	cc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cc {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cc + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = d
	an = 0
	g = m.Env.PyNumber_Add(m, N, k)
	a = m.M
	if g == an {
		r = an
		s = an
		t = an
		u = a4
		v = an
		w = cb
		goto e
	}
	cd = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cd {
		goto ae
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ce
	if ce != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ae:
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = a5
	n = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = n
	ao = 294
	if n == a5 {
		Z = a5
		aa = ao
		ab = g
		goto c
	}
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cf
	cg = m.Env.PyDict_Size(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ch {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ch + 1
a4:
	fC = m.Env.PyDict_Size(m, c)
	a = m.M
	if cg != fC {
		cu = 0
		cv = cf
		goto af
	}
	ci = 0
	y = ci
	z = ci
a5:
	fD = m.Env.PyDict_Next(m, c, b+160, b+144, b+172)
	a = m.M
	if fD == 0 {
		goto a6
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	cj = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < cj {
		B = a6
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = cj + 1
	fE = *(*int32)(unsafe.Add(a, uint32(b)+144))
	B = fE
a7:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	ck = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < ck {
		O = a7
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = ck + 1
	fF = *(*int32)(unsafe.Add(a, uint32(b)+172))
	O = fF
a8:
	if y == 0 {
		goto w
	}
	cl = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cl {
		goto w
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cm
	if cm != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
w:
	if z == 0 {
		goto x
	}
	cn = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cn {
		goto x
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = co
	if co != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
x:
	fG = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[132])))
	fH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(fH)+72))
	if cq == 0 {
		goto a9
	}
	fI = m.T0[cq].(func(*base.Module, int32, int32) int32)(m, d, cp)
	a = m.M
	P = fI
ba:
	a8 = 0
	if P == a8 {
		aI = a8
		Q = B
		R = O
		goto y
	}
	cr = m.Env.PySequence_Contains(m, P, B)
	a = m.M
	if 0 <= cr {
		goto bb
	}
	aI = P
	Q = B
	R = O
y:
	if Q == 0 {
		goto z
	}
	cw = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cw {
		goto z
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cx
	if cx != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
z:
	if R != 0 {
		goto bc
	}
	goto i
ag:
	ba = *(*int32)(unsafe.Add(a, uint32(A)+16))
	fR = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(fR)+64))
	if cI == 0 {
		goto bd
	}
	fS = m.G1
	fT = m.Env.Py_EnterRecursiveCall(m, fS+12782)
	a = m.M
	if fT != 0 {
		goto A
	}
	bb = m.T0[cI].(func(*base.Module, int32, int32, int32) int32)(m, ba, g, ae)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bb == 0 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bb
	aJ = bb
bf:
	cK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cK {
		goto ah
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cL
	if cL != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ah:
	cM = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cM {
		goto ai
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cN
	if cN != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
ai:
	cO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < cP {
		goto aj
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = cQ
	if cQ != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aj:
	cR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cR
	ai = cR
	aj = cO
	goto g
bg:
	a9 = m.Env.PyDict_Copy(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = a9
	if a9 == 0 {
		by = ao
		bz = g
		goto t
	}
	cG = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cG {
		goto ak
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cH
	if cH != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ak:
	ae = a9
	goto ag
bc:
	cE = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cE {
		goto i
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cF
	if cF != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto i
a6:
	cy = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cy {
		goto al
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cz
	if cz != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
al:
	if y == 0 {
		goto B
	}
	cA = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cA {
		goto B
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cB
	if cB != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
B:
	if z == 0 {
		goto C
	}
	cC = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cC {
		goto C
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cD
	if cD != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
C:
	fQ = *(*int32)(unsafe.Add(a, uint32(n)))
	if fQ != 1 {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = n
	ae = n
	goto ag
af:
	fN = m.G1
	fO = m.G6
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	m.Env.PyErr_SetString(m, fP, fN+48711)
	a = m.M
	aI = 0
	Q = cu
	R = cv
	goto y
bh:
	cu = B
	cv = O
	goto af
a9:
	fJ = m.Env.PyObject_GetAttr(m, d, cp)
	a = m.M
	P = fJ
	goto ba
bb:
	cs = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cs {
		goto am
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ct
	if ct != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
am:
	if cr != 1 {
		goto bi
	}
	fK = m.Env.PyDict_SetItem(m, n, B, O)
	a = m.M
	if fK != 0 {
		aI = a8
		Q = B
		R = O
		goto y
	}
bi:
	fL = *(*int32)(unsafe.Add(a, uint32(b)+156))
	fM = m.Env.PyDict_Size(m, c)
	a = m.M
	if fL == fM {
		y = B
		z = O
		goto a5
	}
	goto bh
bd:
	bc = m.Env.PyObject_Call(m, ba, g, ae)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bc
	if bc == 0 {
		by = ao
		bz = g
		goto t
	}
	aJ = bc
	goto bf
A:
	cJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cJ
	Z = cJ
	aa = ao
	ab = g
	goto c
be:
	fU = m.Env.PyErr_Occurred(m)
	a = m.M
	if fU != 0 {
		goto A
	}
	fV = m.G1
	fW = m.G20
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	m.Env.PyErr_SetString(m, fX, fV+51519)
	a = m.M
	goto A
a2:
	f1 = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[128])))
	f2 = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(f2)+72))
	if cU == 0 {
		goto bj
	}
	f3 = m.T0[cU].(func(*base.Module, int32, int32) int32)(m, aK, cT)
	a = m.M
	S = f3
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = S
	if S != 0 {
		goto bl
	}
	ap = 0
	G = ap
	aB = ap
	aC = ap
	H = ap
	I = ap
	aD = 296
	goto h
bj:
	f4 = m.Env.PyObject_GetAttr(m, aK, cT)
	a = m.M
	S = f4
	goto bk
bl:
	cV = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[129])))
	bd = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[130])))
	f6 = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	aq = m.Env.X_PyDict_GetItem_KnownHash(m, f5, bd, f6)
	a = m.M
	if aq == 0 {
		goto bm
	}
	cW = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cW {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = cW + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aq
	T = aq
bo:
	ga = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[133])))
	gb = *(*int32)(unsafe.Add(a, uint32(T)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(gb)+72))
	if c0 == 0 {
		goto bp
	}
	gc = m.T0[c0].(func(*base.Module, int32, int32) int32)(m, T, cZ)
	a = m.M
	U = gc
bq:
	if U == 0 {
		goto u
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < c1 {
		goto an
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = c2
	if c2 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
an:
	bf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bf
	c3 = Fn10747(m, S, U)
	a = m.M
	if bf <= c3 {
		goto br
	}
	Z = bf
	aa = 296
	ab = U
	goto c
bm:
	cX = m.Env.PyErr_Occurred(m)
	a = m.M
	if cX == 0 {
		goto ao
	}
	f7 = m.G22
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	f9 = m.Env.PyErr_GivenExceptionMatches(m, cX, f8)
	a = m.M
	if f9 != 0 {
		goto bs
	}
	cY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cY
	E = cY
	F = 296
	goto b
ao:
	be = Fn10607(m, bd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = be
	if be == 0 {
		goto u
	}
	T = be
	goto bo
bs:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ao
bp:
	gd = m.Env.PyObject_GetAttr(m, T, cZ)
	a = m.M
	U = gd
	goto bq
br:
	c4 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < c4 {
		goto ap
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = c5
	if c5 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	c6 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < c6 {
		goto aq
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = c7
	if c7 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aq:
	if c3 == 0 {
		goto bt
	}
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = c8
	c9 = m.Env.PyDict_Size(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < da {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = da + 1
bu:
	db = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = db
	ge = m.Env.PyDict_Size(m, c)
	a = m.M
	if c9 != ge {
		dD = db
		dE = c8
		goto bv
	}
	dc = 0
	e = dc
	f = dc
bw:
	gf = m.Env.PyDict_Next(m, c, b+156, b+144, b+172)
	a = m.M
	if gf == 0 {
		goto bx
	}
	bg = *(*int32)(unsafe.Add(a, uint32(b)+144))
	dd = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < dd {
		h = bg
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = dd + 1
	gg = *(*int32)(unsafe.Add(a, uint32(b)+144))
	h = gg
by:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+172))
	de = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < de {
		ar = bh
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = de + 1
	gh = *(*int32)(unsafe.Add(a, uint32(b)+172))
	ar = gh
bz:
	if e == 0 {
		goto D
	}
	df = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < df {
		goto D
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dg
	if dg != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
D:
	if f == 0 {
		goto E
	}
	dh = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dh {
		goto E
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = di
	if di != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
E:
	dj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dj {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = dj + 1
bA:
	dk = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = gi
	gj = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = h
	o = m.Env.PyObject_VectorcallMethod(m, gj, b+144, int32(-2147483646), int32(0))
	a = m.M
	dl = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dl {
		goto ar
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dm
	if dm != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ar:
	dn = 299
	do = 0
	if o == do {
		bx = dn
		goto v
	}
	gk = m.G18
	if o == gk {
		goto as
	}
	gl = m.G17
	if o == gl {
		goto as
	}
	gm = m.G5
	if o != gm {
		goto bB
	}
as:
	gn = m.G18
	dq = base.B2i32(o == gn)
bC:
	dr = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dr {
		goto at
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ds
	if ds != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
at:
	if dq != 0 {
		goto F
	}
	gp = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[136])))
	gq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	du = *(*int32)(unsafe.Add(a, uint32(gq)+72))
	if du == 0 {
		goto bD
	}
	gr = m.T0[du].(func(*base.Module, int32, int32) int32)(m, d, dt)
	a = m.M
	i = gr
bE:
	dv = 300
	if i == 0 {
		bx = dv
		goto v
	}
	dw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dw {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = dw + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = h
	gt = m.G1
	gu = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = i
	aL = m.Env.PyObject_VectorcallMethod(m, gu, b+144, int32(-2147483645), int32(0))
	a = m.M
	dx = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dx {
		goto G
	}
	bi = dx + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bi
	if bi != 0 {
		dz = bi
		goto bG
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	dy = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dy {
		goto G
	}
	dz = dy
bG:
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dA
	if dA != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
G:
	if aL == 0 {
		bx = dv
		goto v
	}
	dB = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < dB {
		goto F
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = dC
	if dC != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
F:
	gv = *(*int32)(unsafe.Add(a, uint32(b)+160))
	gw = m.Env.PyDict_Size(m, c)
	a = m.M
	if gv == gw {
		e = h
		f = ar
		goto bw
	}
	dD = h
	dE = ar
bv:
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bj
	gx = m.G1
	gy = m.G6
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	m.Env.PyErr_SetString(m, gz, gx+48711)
	a = m.M
	eE = bj
	eF = dD
	eG = dE
	eH = 297
	goto V
bt:
	gW = *(*int32)(unsafe.Add(a, uint32(A)+16))
	if gW != 0 {
		goto bH
	}
	ee = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ee + 10525
	gX = m.G11
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	gZ = m.Env.PyErr_Format(m, gY, ee+62705, b+64)
	a = m.M
	E = 0
	F = 304
	goto b
bx:
	dF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dF
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dG {
		goto au
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dH
	if dH != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
au:
	gA = *(*int32)(unsafe.Add(a, uint32(A)+16))
	if gA != 0 {
		goto bI
	}
	dI = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dI + 10525
	gB = m.G11
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	gD = m.Env.PyErr_Format(m, gC, dI+62705, b+80)
	a = m.M
bJ:
	bk = 0
	r = bk
	s = e
	t = f
	u = bk
	v = bk
	w = 301
	goto e
bB:
	dp = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if dp < 0 {
		eC = o
		eD = dn
		goto W
	}
	dq = dp
	goto bC
bD:
	gs = m.Env.PyObject_GetAttr(m, d, dt)
	a = m.M
	i = gs
	goto bE
bK:
	dJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dJ {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dJ + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = d
	af = m.Env.PyNumber_Add(m, V, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = af
	if af == 0 {
		eA = V
		goto X
	}
	dK = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dK {
		goto av
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dL
	if dL != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
av:
	as = 0
	p = m.Env.PyDict_New(m)
	a = m.M
	if p == as {
		at = as
		au = as
		av = as
		goto k
	}
	dM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dM
	gE = m.Env.PyDict_Size(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = gE
	dN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dN {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dN + 1
bM:
	dO = 0
	Fn10572(m, dO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = c
	gF = *(*int32)(unsafe.Add(a, uint32(b)+156))
	gG = m.Env.PyDict_Size(m, c)
	a = m.M
	if gF != gG {
		d1 = dO
		d2 = dM
		goto aw
	}
	dP = 0
	ag = dP
	ah = dP
bN:
	gH = m.Env.PyDict_Next(m, c, b+160, b+144, b+172)
	a = m.M
	if gH == 0 {
		goto bO
	}
	bl = *(*int32)(unsafe.Add(a, uint32(b)+144))
	dQ = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < dQ {
		C = bl
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = dQ + 1
	gI = *(*int32)(unsafe.Add(a, uint32(b)+144))
	C = gI
bP:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+172))
	dR = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < dR {
		W = bm
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = dR + 1
	gJ = *(*int32)(unsafe.Add(a, uint32(b)+172))
	W = gJ
bQ:
	if ag == 0 {
		goto H
	}
	dS = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dS {
		goto H
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dT
	if dT != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
H:
	if ah == 0 {
		goto I
	}
	dU = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dU {
		goto I
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dV
	if dV != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
I:
	gK = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[132])))
	gL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dX = *(*int32)(unsafe.Add(a, uint32(gL)+72))
	if dX == 0 {
		goto bR
	}
	gM = m.T0[dX].(func(*base.Module, int32, int32) int32)(m, d, dW)
	a = m.M
	X = gM
bS:
	bn = 0
	if X == bn {
		at = C
		au = bn
		av = W
		goto k
	}
	dY = m.Env.PySequence_Contains(m, X, C)
	a = m.M
	if 0 <= dY {
		goto bT
	}
	at = C
	au = X
	av = W
k:
	Fn10572(m, at)
	a = m.M
	Fn10572(m, av)
	a = m.M
	r = as
	s = e
	t = f
	u = au
	v = p
	w = 301
	goto e
bI:
	V = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if V != 0 {
		goto bK
	}
	goto bJ
bO:
	d3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d3 {
		goto ax
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = d4
	if d4 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ax:
	d5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = d5
	Fn10572(m, ag)
	a = m.M
	Fn10572(m, ah)
	a = m.M
	gU = *(*int32)(unsafe.Add(a, uint32(p)))
	if gU != 1 {
		goto bU
	}
	D = p
J:
	gV = *(*int32)(unsafe.Add(a, uint32(A)+16))
	aN = Fn10639(m, gV, af, D)
	a = m.M
	if aN == 0 {
		eA = D
		goto X
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < d8 {
		goto ay
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = d9
	if d9 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	ea = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ea {
		goto az
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eb
	if eb != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
az:
	ec = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ec {
		ai = e
		aj = f
		goto g
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = ed
	if ed != 0 {
		ai = e
		aj = f
		goto g
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	ai = e
	aj = f
	goto g
aw:
	gR = m.G1
	gS = m.G6
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	m.Env.PyErr_SetString(m, gT, gR+48711)
	a = m.M
	at = d1
	au = 0
	av = d2
	goto k
bV:
	d1 = C
	d2 = W
	goto aw
bR:
	gN = m.Env.PyObject_GetAttr(m, d, dW)
	a = m.M
	X = gN
	goto bS
bT:
	dZ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dZ {
		goto aA
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = d0
	if d0 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aA:
	if dY != 1 {
		goto bW
	}
	gO = m.Env.PyDict_SetItem(m, p, C, W)
	a = m.M
	if gO != 0 {
		at = C
		au = bn
		av = W
		goto k
	}
bW:
	gP = *(*int32)(unsafe.Add(a, uint32(b)+156))
	gQ = m.Env.PyDict_Size(m, c)
	a = m.M
	if gP == gQ {
		ag = C
		ah = W
		goto bN
	}
	goto bV
bU:
	aM = m.Env.PyDict_Copy(m, p)
	a = m.M
	if aM == 0 {
		r = 0
		s = e
		t = f
		u = d5
		v = p
		w = 301
		goto e
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < d6 {
		D = aM
		goto J
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = d7
	if d7 != 0 {
		D = aM
		goto J
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	D = aM
	goto J
bH:
	ef = 304
	bo = 0
	Y = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if Y == bo {
		E = bo
		F = ef
		goto b
	}
	eg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eg {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eg + 1
bX:
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = d
	j = m.Env.PyNumber_Add(m, Y, k)
	a = m.M
	if j == 0 {
		bp = 0
		r = bp
		s = bp
		t = bp
		u = bo
		v = Y
		w = ef
		goto e
	}
	eh = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < eh {
		goto aB
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ei
	if ei != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aB:
	ej = 304
	bq = 0
	q = m.Env.PyDict_Copy(m, c)
	a = m.M
	if q == bq {
		Z = bq
		aa = ej
		ab = j
		goto c
	}
	br = *(*int32)(unsafe.Add(a, uint32(A)+16))
	g0 = *(*int32)(unsafe.Add(a, uint32(br)+4))
	ek = *(*int32)(unsafe.Add(a, uint32(g0)+64))
	if ek == 0 {
		goto a0
	}
	bs = 304
	bt = b + 164
	g1 = m.G1
	g2 = m.Env.Py_EnterRecursiveCall(m, g1+12782)
	a = m.M
	if g2 != 0 {
		aO = bt
		aP = q
		aQ = bs
		aR = j
		goto j
	}
	bu = m.T0[ek].(func(*base.Module, int32, int32, int32) int32)(m, br, j, q)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bu != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+164)) = bu
		aS = bu
		goto Y
	}
	g3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g3 != 0 {
		aO = bt
		aP = q
		aQ = bs
		aR = j
		goto j
	}
	g4 = m.G1
	g5 = m.G20
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	m.Env.PyErr_SetString(m, g6, g4+51519)
	a = m.M
	aO = bt
	aP = q
	aQ = bs
	aR = j
	goto j
}
