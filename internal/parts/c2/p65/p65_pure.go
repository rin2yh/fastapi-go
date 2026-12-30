//go:build !arm64 && !amd64

package p65

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p64"
	"unsafe"
)

func Fn358(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aA + 84580
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aA + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aA + 21106
	fA = m.G13
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	fC = m.Env.PyErr_Format(m, fB, aA+104387, b+32)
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
	Fn225(m, fs+84365, 66, fs+2828)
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
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a3 + 84580
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a3 + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a3 + 21106
	hM = m.G13
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	hO = m.Env.PyErr_Format(m, hN, a3+104387, b+64)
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
	Y = *(*int32)(unsafe.Add(a, uint32(ci+783188+cj<<2)+3572))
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
	fQ = m.G31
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
	Fn225(m, ff+84365, av, ff+2828)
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
	fE = Fn351(m, l3, b6, b+96, bb, b+88, l2, az, fD+84580, bb)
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
	fz = Fn351(m, l3, b6, b+96, a8, b+88, l2, az, fy+84580, a8)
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
	Fn225(m, cm+84365, 66, cm+2828)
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
	Fn225(m, eI+28878, bD, eI+2828)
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
	p = Fn363(m, hE, hD+19, hF, B, hG, hH, hI)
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
	hK = m.G32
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
	Fn225(m, ex+84365, aL, ex+2828)
	a = m.M
	b0 = c
	b1 = b
	b2 = d
	goto P
a:
	ew = m.G1
	Fn225(m, ew+84365, o, ew+2828)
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
	fU = m.G32
	if fT != fU {
		goto bb
	}
	cA = *(*int32)(unsafe.Add(a, uint32(j)))
	if cA <= 1073741823 {
		goto bc
	}
	i = j
D:
	fW = m.G33
	fX = *(*int32)(unsafe.Add(a, uint32(fW)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(fX)+64))
	if cF == 0 {
		goto bd
	}
	bj = 68
	fY = m.G1
	fZ = m.Env.Py_EnterRecursiveCall(m, fY+8445)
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
	I = *(*int32)(unsafe.Add(a, uint32(cN+783188+cO<<2)+3608))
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
	f5 = m.G33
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
	f0 = m.G33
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
	f3 = m.G18
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	m.Env.PyErr_SetString(m, f4, f2+40250)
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
	ga = m.G23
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
	gl = Fn359(m, gk)
	a = m.M
	ac = gl
	goto o
bg:
	gh = m.G24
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
	gc = m.G12
	if u == gc {
		goto ap
	}
	gd = m.G11
	if u == gd {
		goto ap
	}
	ge = m.G5
	if u != ge {
		goto bs
	}
ap:
	gf = m.G12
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
	dn = Fn360(m, c, gs)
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
	gp = m.G16
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	ae = Fn236(m, gq, b+100, -2147483647, bs)
	a = m.M
	if ae == bs {
		n = c
		o = aH
		goto a
	}
	bt = 0
	Fn273(m, ae, bt, bt, bt)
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
	di = Fn360(m, c, R)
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
	gt = m.G23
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
	gG = m.G24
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
	gA = m.G34
	gB = m.G5
	dy = m.T0[dx].(func(*base.Module, int32, int32) int32)(m, c, gB)
	a = m.M
	if gA != dy {
		v = dy
		goto c
	}
	gC = m.G34
	dz = *(*int32)(unsafe.Add(a, uint32(gC)))
	if 1073741823 < dz {
		goto q
	}
	gD = m.G34
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(gD))) = dA
	if dA != 0 {
		goto q
	}
	gE = m.G34
	m.Env.X_Py_Dealloc(m, gE)
	a = m.M
q:
	gF = m.G1
	dB = m.G5
	Fn361(m, c, dB, gF+104340, 1)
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
	gP = m.G34
	dN = m.T0[dM].(func(*base.Module, int32, int32) int32)(m, c, e)
	a = m.M
	if gP != dN {
		v = dN
		goto c
	}
	gQ = m.G34
	dO = *(*int32)(unsafe.Add(a, uint32(gQ)))
	if 1073741823 < dO {
		goto r
	}
	gR = m.G34
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(gR))) = dP
	if dP != 0 {
		goto r
	}
	gS = m.G34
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
	gY = m.G13
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	g0 = m.Env.PyErr_Format(m, gZ, gX+104640, b+16)
	a = m.M
	bC = e
	goto G
av:
	gM = m.G24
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
	hi = m.G24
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
	hq = m.G23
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
	hm = m.G24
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
	hA = m.G13
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	hC = m.Env.PyErr_Format(m, hB, hz+52717, b)
	a = m.M
	goto K
a5:
	hL = *(*int32)(unsafe.Add(a, uint32(p)))
	aM = eN
	bE = hL
	goto W
}
func Fn455(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ff = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ff
	hC = *(*int64)(unsafe.Add(a, uint32(bF)+uint32(_consts[20])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = am + 8713
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = am + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = am + 104795
	ft = m.G13
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	fv = m.Env.PyErr_Format(m, fu, am+104387, b)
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
	Fn225(m, bT+8699, 634, bT+2828)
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
	Fn225(m, e9+8699, Q, e9+2828)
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
	bP = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[21])))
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
	fo = m.G12
	bN = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < bN {
		goto aI
	}
	fp = m.G12
	*(*int32)(unsafe.Add(a, uint32(fp))) = bN + 1
aI:
	bO = m.G12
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
	fh = Fn351(m, l3, l1+l2<<2, b+56, aT, b+72, l2, aR, fg+8713, aT)
	a = m.M
	if fh < aT {
		goto n
	}
	bH = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bH != 0 {
		aU = bH
		goto aJ
	}
	fi = m.G12
	bI = *(*int32)(unsafe.Add(a, uint32(fi)))
	if 1073741823 < bI {
		goto aK
	}
	fj = m.G12
	*(*int32)(unsafe.Add(a, uint32(fj))) = bI + 1
aK:
	bJ = m.G12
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aj + 8713
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aj + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aj + 104795
	fl = m.G13
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	fn = m.Env.PyErr_Format(m, fm, aj+104387, b+32)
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
	fx = m.G12
	if j == fx {
		goto Y
	}
	fy = m.G11
	if j == fy {
		goto Y
	}
	fz = m.G5
	if j != fz {
		goto aM
	}
Y:
	fA = m.G12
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
	bZ = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[21])))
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
	y = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[22])))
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
	fH = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[23])))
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
	fI = m.G12
	if x == fI {
		goto ad
	}
	fJ = m.G11
	if x == fJ {
		goto ad
	}
	fK = m.G5
	if x != fK {
		goto aT
	}
ad:
	fL = m.G12
	cb = base.B2i32(x == fL)
aU:
	fM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(fM)+72))
	if cb == 0 {
		goto aV
	}
	fN = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[24])))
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
	gT = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[25])))
	bn = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[26])))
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
	dK = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[23])))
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
	hh = m.G41
	O = *(*int32)(unsafe.Add(a, uint32(hh)))
	hi = m.G26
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
	ce = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[27])))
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
	fX = m.G12
	if l == fX {
		goto ah
	}
	fY = m.G11
	if l == fY {
		goto ah
	}
	fZ = m.G5
	if l != fZ {
		goto bh
	}
ah:
	f0 = m.G12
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
	f4 = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[25])))
	a1 = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[26])))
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
	cr = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[28])))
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
	gi = m.G22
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
	F = Fn236(m, E, aq, ar, cB)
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
	cJ = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[27])))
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
	cV = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[27])))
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
	fQ = m.G12
	if k == fQ {
		goto an
	}
	fR = m.G11
	if k == fR {
		goto an
	}
	fS = m.G5
	if k != fS {
		goto bz
	}
an:
	fT = m.G12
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
	dl = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[27])))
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
	gs = m.G41
	G = *(*int32)(unsafe.Add(a, uint32(gs)))
	gt = m.G26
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
	f6 = m.G17
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	f8 = m.Env.PyErr_GivenExceptionMatches(m, cq, f7)
	a = m.M
	if f8 != 0 {
		goto bL
	}
	r = 0
	goto d
ar:
	a2 = Fn244(m, a1)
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
	Fn225(m, aw+8699, 649, aw+2828)
	a = m.M
	Fn226(m, ap, b+80, b+84, b+92)
	a = m.M
	gC = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[25])))
	bg = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[29])))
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
	gx = m.G19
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
	gy = m.G19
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
	gz = m.G19
	h = base.B2i32(o == gz)
	goto c
bO:
	dk = m.Env.PyErr_Occurred(m)
	a = m.M
	if dk == 0 {
		goto as
	}
	gE = m.G17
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
	bh = Fn244(m, bg)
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
	Fn264(m, gM, gN, gO, gP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bj
	dq = b + 92
	dr = 652
	goto ao
f:
	hc = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[24])))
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
	gV = m.G17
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
	bo = Fn244(m, bn)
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
	g7 = m.G22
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
	N = Fn236(m, L, az, aA, dU)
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
	d1 = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[24])))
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
	Fn225(m, aG+8699, 641, aG+2828)
	a = m.M
	Fn226(m, ay, b+92, b+88, b+80)
	a = m.M
	hr = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[25])))
	bD = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[29])))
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
	eE = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[24])))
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
	hm = m.G19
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
	hn = m.G19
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
	ho = m.G19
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
	ht = m.G17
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
	bE = Fn244(m, bD)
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
func Fn515(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	gO = *(*int64)(unsafe.Add(a, uint32(aU)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(aU)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(aU)+uint32(_consts[32])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = F + 32548
	fx = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto aL
	}
	b7 = F + 4536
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
	b9 = F + 21106
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b9
	fy = m.G13
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	fA = m.Env.PyErr_Format(m, fz, F+104387, b)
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
	Fn225(m, ci+32535, 1205, ci+2828)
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
	fC = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[25])))
	bd = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[26])))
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
	cq = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[33])))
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
	fM = m.G22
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
	S = Fn236(m, y, an, ao, cy)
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
	fc = Fn351(m, l3, l1+l2<<2, b+64, a0, b+96, l2, aV, fb+32548, a0)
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
	ab = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[34])))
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
	fe = m.G11
	bE = *(*int32)(unsafe.Add(a, uint32(fe)))
	if 1073741823 < bE {
		goto a5
	}
	ff = m.G11
	*(*int32)(unsafe.Add(a, uint32(ff))) = bE + 1
a5:
	bF = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bF
	a2 = bF
a4:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bG != 0 {
		a3 = bG
		goto a6
	}
	fg = m.G11
	bH = *(*int32)(unsafe.Add(a, uint32(fg)))
	if 1073741823 < bH {
		goto a7
	}
	fh = m.G11
	*(*int32)(unsafe.Add(a, uint32(fh))) = bH + 1
a7:
	bI = m.G11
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ac + 32548
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ac + 5039
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ac + 104795
	fl = m.G13
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	fn = m.Env.PyErr_Format(m, fm, ac+104387, b+32)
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
	ah = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[34])))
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
	fp = m.G11
	bX = *(*int32)(unsafe.Add(a, uint32(fp)))
	if 1073741823 < bX {
		goto bi
	}
	fq = m.G11
	*(*int32)(unsafe.Add(a, uint32(fq))) = bX + 1
bi:
	bY = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bY
	bZ = bY
bh:
	if a6 != 0 {
		b2 = a6
		goto bj
	}
	fr = m.G11
	b0 = *(*int32)(unsafe.Add(a, uint32(fr)))
	if 1073741823 < b0 {
		goto bk
	}
	fs = m.G11
	*(*int32)(unsafe.Add(a, uint32(fs))) = b0 + 1
bk:
	b1 = m.G11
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
	b7 = F + 5039
	goto aM
aN:
	b8 = 1
	goto aO
aP:
	b9 = F + 104795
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
	Fn225(m, eY+32535, bw, eY+2828)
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
	fN = m.G42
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
	fP = Fn242(m, z, s)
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
	fY = m.G41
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
	f0 = Fn242(m, A, t)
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
	Fn225(m, c7+32535, 1210, c7+2828)
	a = m.M
	Fn226(m, v, b+120, b+116, b+124)
	a = m.M
	f8 = m.G12
	if p == f8 {
		goto ap
	}
	f9 = m.G11
	if p == f9 {
		goto ap
	}
	ga = m.G5
	if p != ga {
		goto bt
	}
ap:
	gb = m.G12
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
	gd = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[35])))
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
	ge = m.G12
	if k == ge {
		goto ar
	}
	gf = m.G11
	if k == gf {
		goto ar
	}
	gg = m.G5
	if k != gg {
		goto bx
	}
ar:
	gh = m.G12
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
	Fn264(m, gi, gj, gk, gl)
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
	fE = m.G17
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	fG = m.Env.PyErr_GivenExceptionMatches(m, co, fF)
	a = m.M
	if fG != 0 {
		goto bA
	}
	j = 0
	goto c
at:
	cp = Fn244(m, bd)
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
	Fn225(m, dq+32535, 1210, dq+2828)
	a = m.M
	Fn226(m, v, b+124, b+116, b+120)
	a = m.M
	gm = m.G12
	if u == gm {
		goto aw
	}
	gn = m.G11
	if u == gn {
		goto aw
	}
	gp = m.G5
	if u != gp {
		goto bD
	}
aw:
	gq = m.G12
	du = base.B2i32(u == gq)
bE:
	if du == 0 {
		goto bF
	}
	gr = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[36])))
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
	dz = Fn443(m, B, c)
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
	fV = m.G19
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
	f6 = m.G19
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
	aC = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[36])))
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
	dL = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dL
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dL
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	gC = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[37])))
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
	gE = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[33])))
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
	gK = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gK
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	gL = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[38])))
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
	dX = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dX
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dX
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	gH = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[38])))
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
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[33])))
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
	gN = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[33])))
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
func Fn1370(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	fE = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fE
	hd = *(*int64)(unsafe.Add(a, uint32(a2)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(a2)+uint32(_consts[41])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = ax + 40477
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ax + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ax + 21106
	fH = m.G13
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	fJ = m.Env.PyErr_Format(m, fI, ax+104387, b)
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
	Fn1282(m, fB+40436, 147, fB+2208)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aX + 40477
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aX + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aX + 21106
	ha = m.G13
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	hc = m.Env.PyErr_Format(m, hb, aX+104387, b+32)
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
	fR = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[42])))
	be = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[43])))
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
	fX = m.G22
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
	c = Fn1281(m, X, cj, ci)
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
	fY = m.G37
	if cp == fY {
		goto aP
	}
	fZ = m.G32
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
	f2 = m.G37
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
	gX = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[44])))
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
	g2 = m.G12
	if h == g2 {
		goto R
	}
	g3 = m.G11
	if h == g3 {
		goto R
	}
	g4 = m.G5
	if h != g4 {
		goto aZ
	}
R:
	g5 = m.G12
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
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[45])))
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
	Fn1282(m, e6+40436, p, e6+2208)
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
	fL = Fn1365(m, l3, bU, b+64, b+96, l2, aw, fK+40477)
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
	fG = Fn1365(m, l3, bU, b+64, b+96, l2, aw, fF+40477)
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
	fT = m.G17
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	fV = m.Env.PyErr_GivenExceptionMatches(m, cc, fU)
	a = m.M
	if fV == 0 {
		goto X
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bj:
	cd = Fn1285(m, be)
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
	f7 = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f7
	f8 = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[47])))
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
	f4 = m.G27
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	f6 = Fn1304(m, cB, f5)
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
	f9 = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f9
	ga = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[47])))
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
	gb = m.G12
	if g == gb {
		goto ae
	}
	gc = m.G11
	if g == gc {
		goto ae
	}
	gd = m.G5
	if g != gd {
		goto br
	}
ae:
	ge = m.G12
	cQ = base.B2i32(g == ge)
bs:
	if cQ == 0 {
		goto af
	}
	gf = m.G12
	if d == gf {
		goto ag
	}
	gg = m.G11
	if d == gg {
		goto ag
	}
	gh = m.G5
	if d != gh {
		goto bt
	}
ag:
	gi = m.G12
	cT = base.B2i32(d == gi)
bu:
	if cT == 0 {
		goto af
	}
	bp = 179
	gj = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[48])))
	H = Fn1276(m, gk)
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
	gC = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[49])))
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
	gq = m.G12
	if d == gq {
		goto ak
	}
	gr = m.G11
	if d == gr {
		goto ak
	}
	gs = m.G5
	if d != gs {
		goto bA
	}
ak:
	gt = m.G12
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
	gm = m.G22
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
	gn = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gn
	gp = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gp
	J = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[52])))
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
	Fn1265(m, I)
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
	Fn1315(m, aa, bt, bt, bt)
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
	gu = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[42])))
	bu = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[53])))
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
	gA = m.G22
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
	D = Fn1281(m, ac, dp, do)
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
	gw = m.G17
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
	dj = Fn1285(m, bu)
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
	gE = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[54])))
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
	gG = m.G37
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
	gV = m.G22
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
	ea = Fn1281(m, ah, d9, d8)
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
	gL = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[42])))
	bB = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[55])))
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
	gN = m.G17
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	gP = m.Env.PyErr_GivenExceptionMatches(m, dN, gO)
	a = m.M
	if gP == 0 {
		goto az
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b1:
	dO = Fn1285(m, bB)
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
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[56])))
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
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[49])))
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
func Fn4073(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	eA = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eA
	hA = *(*int64)(unsafe.Add(a, uint32(bV)+uint32(_consts[58])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = Y + 45707
	eN = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto aB
	}
	b9 = Y + 4536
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
	cb = Y + 21106
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cb
	eO = m.G13
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	eQ = m.Env.PyErr_Format(m, eP, Y+104387, b)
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
	Fn4018(m, ce+45677, 36, ce+1372)
	a = m.M
	at = 0
e:
	m.G0 = b + 112
	return at
K:
	eS = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[59])))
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
	eY = Fn4074(m, x, eX)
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
	Fn4077(m, x, p, q, r)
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
	Fn4018(m, em+45677, bT, em+1372)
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
	eC = Fn4064(m, l3, l1+l2<<2, b+64, b+56, l2, a7, eB+45707)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = au + 45707
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = au + 5039
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = au + 104795
	eG = m.G13
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	eI = m.Env.PyErr_Format(m, eH, au+104387, b+32)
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
	b9 = Y + 5039
	goto aC
aD:
	ca = 1
	goto aE
aF:
	cb = Y + 104795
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
	e6 = m.G25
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
	cz = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[60])))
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
	Fn4018(m, bg+45677, 39, bg+1372)
	a = m.M
	Fn4076(m, x, b+108, b+104, b+100)
	a = m.M
	cr = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[61])))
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
	eZ = m.G10
	e0 = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[62])))
	if cp == eZ {
		goto bb
	}
	e1 = m.G38
	if cp != e1 {
		goto a2
	}
bb:
	e2 = Fn4075(m, s, cq)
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
	e7 = m.G24
	if bh != e7 {
		goto bc
	}
	e8 = m.G24
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)+44))
	fa = m.T0[e9].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	az = fa
P:
	if az != 0 {
		goto bd
	}
	cx = 0
	Fn4077(m, x, p, q, r)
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
	fb = m.G23
	if bh == fb {
		fc = m.G23
		fd = *(*int32)(unsafe.Add(a, uint32(fc)+44))
		fe = m.T0[fd].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		az = fe
		goto P
	}
	ff = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[63])))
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
	fn = m.G25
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
	fB = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bl
	k = Fn4015(m, fB, b+68, -2147483647)
	a = m.M
	if k != 0 {
		goto bg
	}
	Fn4077(m, x, p, q, r)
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
	fo = m.G24
	if bj != fo {
		goto bh
	}
	fp = m.G24
	fq = *(*int32)(unsafe.Add(a, uint32(fp)+44))
	fr = m.T0[fq].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	aB = fr
R:
	if aB != 0 {
		goto bi
	}
	Fn4077(m, x, p, q, r)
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
	fs = m.G23
	if bj == fs {
		ft = m.G23
		fu = *(*int32)(unsafe.Add(a, uint32(ft)+44))
		fv = m.T0[fu].(func(*base.Module, int32) int32)(m, h)
		a = m.M
		aB = fv
		goto R
	}
	fw = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[63])))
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
	fC = m.G25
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
	fP = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fP
	fQ = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[66])))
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
	cL = Fn4066(m, b+64, 5, fR+fS+fT+aF, cJ<<(uint(bo)%32)>>(uint(bp)%32)+int32(uint32(cJ)>>(uint(aF)%32))&bq|(cI<<(uint(bo)%32)>>(uint(bp)%32)+int32(uint32(cI)>>(uint(aF)%32))&bq)|(cK<<(uint(bo)%32)>>(uint(bp)%32)+int32(uint32(cK)>>(uint(aF)%32))&bq))
	a = m.M
	if cL != 0 {
		goto bl
	}
	Fn4077(m, x, p, q, r)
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
	fD = m.G24
	if bm != fD {
		goto bm
	}
	fE = m.G24
	fF = *(*int32)(unsafe.Add(a, uint32(fE)+44))
	fG = m.T0[fF].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	aD = fG
T:
	if aD != 0 {
		goto bn
	}
	Fn4077(m, x, p, q, r)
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
	fH = m.G23
	if bm == fH {
		fI = m.G23
		fJ = *(*int32)(unsafe.Add(a, uint32(fI)+44))
		fK = m.T0[fJ].(func(*base.Module, int32) int32)(m, k)
		a = m.M
		aD = fK
		goto T
	}
	fL = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[63])))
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
	Fn4077(m, x, p, q, r)
	a = m.M
	B = cL
	goto f
a1:
	fV = m.G12
	if c == fV {
		goto aa
	}
	fW = m.G11
	if c == fW {
		goto aa
	}
	fX = m.G5
	if c != fX {
		goto bo
	}
aa:
	fY = m.G12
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
	fZ = m.G10
	f0 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[67])))
	if c3 == fZ {
		goto bs
	}
	f1 = m.G38
	if c3 != f1 {
		goto bt
	}
bs:
	f2 = Fn4075(m, s, c4)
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
	f4 = m.G12
	if i == f4 {
		goto ad
	}
	f5 = m.G11
	if i == f5 {
		goto ad
	}
	f6 = m.G5
	if i != f6 {
		goto bx
	}
ad:
	f7 = m.G12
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
	f9 = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[68])))
	bv = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[69])))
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
	gf = m.G25
	aa = m.Env.PyNumber_Or(m, gf, ge)
	a = m.M
	if aa == by {
		aq = l
		ar = bx
		as = by
		goto c
	}
	gg = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[61])))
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
	gb = m.G17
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
	bw = Fn4020(m, bv)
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
	gl = m.G22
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
	aI = Fn4015(m, aj, dn, dm)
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
	bB = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[70])))
	dw = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < dw {
		aJ = bB
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = dw + 1
	gp = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[70])))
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
	gu = m.G25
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
	dA = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[60])))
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
	gK = m.G25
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
	gY = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aN
	n = Fn4015(m, gY, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = n
	if n == aN {
		goto ak
	}
	bG = *(*int32)(unsafe.Add(a, uint32(n)+4))
	gZ = m.G25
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
	hc = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[68])))
	bI = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[71])))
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
	o = Fn4015(m, am, b+68, -2147483647)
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
	hh = m.G25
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
	hu = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hu
	hv = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[66])))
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
	bO = Fn4066(m, b+64, 6, hw+hx+hy+hz+ap, dS<<(uint(aQ)%32)>>(uint(aR)%32)+int32(uint32(dS)>>(uint(ap)%32))&aS|(dR<<(uint(aQ)%32)>>(uint(aR)%32)+int32(uint32(dR)>>(uint(ap)%32))&aS)|(dT<<(uint(aQ)%32)>>(uint(aR)%32)+int32(uint32(dT)>>(uint(ap)%32))&aS)|(dU<<(uint(aQ)%32)>>(uint(aR)%32)+int32(uint32(dU)>>(uint(ap)%32))&aS))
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
	gv = m.G24
	if bC != gv {
		goto b1
	}
	gw = m.G24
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
	gz = m.G23
	if bC == gz {
		gA = m.G23
		gB = *(*int32)(unsafe.Add(a, uint32(gA)+44))
		gC = m.T0[gB].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		aK = gC
		goto as
	}
	gD = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[63])))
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
	gL = m.G24
	if bE != gL {
		goto b2
	}
	gM = m.G24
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
	gP = m.G23
	if bE == gP {
		gQ = m.G23
		gR = *(*int32)(unsafe.Add(a, uint32(gQ)+44))
		gS = m.T0[gR].(func(*base.Module, int32) int32)(m, j)
		a = m.M
		aL = gS
		goto au
	}
	gT = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[63])))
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
	g0 = m.G24
	if bG != g0 {
		goto b3
	}
	g1 = m.G24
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
	g4 = m.G23
	if bG == g4 {
		g5 = m.G23
		g6 = *(*int32)(unsafe.Add(a, uint32(g5)+44))
		g7 = m.T0[g6].(func(*base.Module, int32) int32)(m, n)
		a = m.M
		aO = g7
		goto aw
	}
	g8 = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[63])))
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
	he = m.G17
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
	bK = Fn4020(m, bI)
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
	hi = m.G24
	if bL != hi {
		goto b5
	}
	hj = m.G24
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
	hm = m.G23
	if bL == hm {
		hn = m.G23
		ho = *(*int32)(unsafe.Add(a, uint32(hn)+44))
		hp = m.T0[ho].(func(*base.Module, int32) int32)(m, o)
		a = m.M
		ao = hp
		goto ay
	}
	hq = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[63])))
	hs = m.Env.PyObject_Format(m, o, hr)
	a = m.M
	ao = hs
	goto ay
}
func Fn5222(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fG, b, b1, fH, b2, be, bf, b3, bg, fI, fJ, b4, aC, b5, bh, fK int32
	var aD, fL, fM, fN, aE, b6, b7, bi, b8, aF, b9, bj, ca, ac, cb, I int32
	var fO, bk, J, fP, cc, bl, aG, fQ, fR, fS, aH, cd, ce, cf, cg, bm int32
	var ch, fT, W, x, y, ci, fU, bn, fV, ad, cj, ck, fW, fX, fY, bo int32
	var B, fZ, f0, aI, bp, cl, cm, cn, co, s, C, cp, cq, cr, f1, D int32
	var cs, ct, cu, cv, cw, cx, cy, cz, c, cA, cB, cC, cD, cE, cF, cG int32
	var f2, cH, f3, cI, f4, cJ, cK, cL, cM, cN, cO, cP, aJ, cQ, cR, E int32
	var bq, cS, X, cT, Y, cU, z, d, cV, f5, br, f6, ae, cW, cX, f7 int32
	var f8, f9, cY, ga, K, aK, bs, cZ, gb, bt, gc, af, c0, c1, gd, ge int32
	var gf, bu, ag, c2, c3, c4, c5, c6, gg, bv, gh, ah, c7, c8, gi, gj int32
	var gk, gl, gm, c9, gn, da, gp, gq, ai, f, db, gr, dc, gs, dd, gt int32
	var gu, L, aL, gv, gw, bw, de, aM, df, dg, gx, gy, j, dh, gz, di int32
	var gA, dj, gB, gC, i, bx, by, dk, gD, gE, gF, t, dl, gG, gH, dm int32
	var gI, dn, do, gJ, bz, gK, aj, dp, dq, gL, gM, gN, dr, bA, N, gO int32
	var ds, gP, dt, gQ, gR, u, bB, du, dv, dw, bC, gS, gT, aN, bD, dx int32
	var dy, dz, dA, ak, dB, dC, dD, gU, aO, dE, dF, bE, dG, dH, dI, dJ int32
	var bF, g, gV, dK, gW, dL, gX, gY, F, dM, gZ, dN, g0, dO, g1, g2 int32
	var dP, dQ, dR, dS, dT, g3, dU, g4, dV, g5, g6, g7, g8, dW, dX, dY int32
	var bG, bH, dZ, d0, d1, e, g9, ha, hb, hc, d2, hd, d3, bI, d4, bJ int32
	var bK, d5, d6, bL, d7, he, al, d8, bM, bN, d9, hf, ea, bO, Z, hg int32
	var hh, hi, aP, bP, eb, bQ, ec, hj, ed, bR, ee, hk, ef, am, bS, hl int32
	var aQ, eg, eh, hm, hn, aR, ei, ej, ek, el, em, en, bT, eo, G, ep int32
	var eq, ho, bU, hp, an, er, es, hq, hr, hs, et, v, ht, eu, hu, ev int32
	var hv, hw, aa, hx, hy, ao, ap, ew, ex, bV, bW, ey, ez, H, aS, aT int32
	var O, eA, aq, eB, eC, eD, eE, eF, eG, ar, eH, eI, eJ, w, as, aU int32
	var eK, eL, eM, A, eN, hz, eO, eP, eQ, bX, eR, at, eS, bY, eT, au int32
	var av, eU, eV, eW, eX, aV, eY, eZ, e0, e1, e2, e3, ab, aW, aX, hA int32
	var hB, aY, e4, e5, e6, e7, e8, e9, bZ, P, fa, aZ, fb, fc, fd, fe int32
	var aw, ff, fg, a0, a1, ax, ay, az, aA, k, l, h, n, o, r, p int32
	var q, a2, fh, fi, fj, fk, a3, fl, fm, a4, fn, fo, fp, b0, a5, a6 int32
	var a7, a8, a9, ba, bb, fq, fr, Q, R, S, T, U, V, fs, ft, fu int32
	var fv, fw, fx, fy, fz, fA, fB, bc, fC, fD, bd, fE, fF, aB int32
	var hC int64
	_, _, _, _ = fN, fS, hn, hB
	fG = m.G0
	b = fG - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	b1 = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fH
	hC = *(*int64)(unsafe.Add(a, uint32(b1)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hC
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto ab
	}
	be = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if be < 0 {
		goto l
	}
	if be == 0 {
		goto ab
	}
	switch l2 {
	case 0:
		goto ac
	case 1:
		goto aH
	default:
	}
aI:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	aG = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aG + 38154
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aG + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aG + 104795
	fQ = m.G13
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	fS = m.Env.PyErr_Format(m, fR, aG+104387, b)
	a = m.M
h:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aH == 0 {
		goto m
	}
	cd = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < cd {
		goto m
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = ce
	if ce != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
m:
	cf = m.G1
	Fn5078(m, cf+38128, 490, cf+1639)
	a = m.M
	aB = 0
i:
	m.G0 = b + 112
	return aB
ad:
	ci = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[74])))
	bn = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[75])))
	fV = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	ad = m.Env.X_PyDict_GetItem_KnownHash(m, fU, bn, fV)
	a = m.M
	if ad == 0 {
		goto aJ
	}
	cj = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cj {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = cj + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ad
	B = ad
aL:
	fZ = *(*int32)(unsafe.Add(a, uint32(B)+4))
	f0 = m.G22
	if fZ == f0 {
		goto aM
	}
	s = 0
	C = B
	cp = b + 64 | 4
	cq = -2147483647
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ca
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	cr = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f1
	D = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = D
	if D == 0 {
		goto aO
	}
	cs = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cs {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = cs + 1
aP:
	ct = m.Env.PyObject_Vectorcall(m, C, cp, cq, D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ct
	if s == 0 {
		goto n
	}
	cu = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cu {
		goto n
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cv
	if cv != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	cw = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cw {
		goto ae
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cx
	if cx != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	cy = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cy {
		goto af
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cz
	if cz != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
af:
	c = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ct == 0 {
		goto aQ
	}
	cA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cA
	if x == cA {
		goto o
	}
	cB = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cB {
		goto o
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cC
	if cC != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
o:
	if W == 0 {
		goto p
	}
	cD = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cD {
		goto p
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cE
	if cE != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
p:
	if y == 0 {
		goto q
	}
	cF = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cF {
		goto q
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cG
	if cG != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
q:
	f2 = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[78])))
	f3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(f3)+72))
	if cI == 0 {
		goto aR
	}
	f4 = m.T0[cI].(func(*base.Module, int32, int32) int32)(m, c, cH)
	a = m.M
	K = f4
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = K
	aK = 538
	bs = 0
	if K == bs {
		ax = bs
		ay = c
		az = aK
		goto d
	}
	cZ = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[74])))
	bt = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[79])))
	gc = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, gb, bt, gc)
	a = m.M
	if af == 0 {
		goto aT
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < c0 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = c0 + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = af
	ag = af
aV:
	c2 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < c2 {
		goto ag
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = c3
	if c3 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	c4 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < c4 {
		goto ah
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = c5
	if c5 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ah:
	if K != ag {
		goto aW
	}
	c6 = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[74])))
	bv = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[80])))
	gh = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	ah = m.Env.X_PyDict_GetItem_KnownHash(m, gg, bv, gh)
	a = m.M
	if ah == 0 {
		goto aX
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < c7 {
		f = ah
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = c7 + 1
	f = ah
ai:
	db = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = db
	gr = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[81])))
	gs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(gs)+72))
	if dd == db {
		goto aY
	}
	gt = m.T0[dd].(func(*base.Module, int32, int32) int32)(m, c, dc)
	a = m.M
	L = gt
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = L
	if L != 0 {
		goto a0
	}
	de = 0
a1:
	aM = 0
	k = aM
	l = f
	h = de
	n = c
	o = aM
	r = 539
	p = aM
	q = aM
a:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if a2 == 0 {
		goto r
	}
	fh = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < fh {
		goto r
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = fi
	if fi != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
r:
	if h == 0 {
		goto s
	}
	fj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fj {
		goto s
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fk
	if fk != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if a3 == 0 {
		goto t
	}
	fl = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < fl {
		goto t
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = fm
	if fm != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
t:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if a4 == 0 {
		goto u
	}
	fn = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fn {
		goto u
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fo
	if fo != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
u:
	fp = m.G1
	Fn5078(m, fp+38128, r, fp+1639)
	a = m.M
	b0 = 0
	if n == b0 {
		Q = k
		R = l
		S = b0
		T = o
		U = p
		V = q
		goto v
	}
	a5 = k
	a6 = l
	a7 = b0
	a8 = n
	a9 = o
	ba = p
	bb = q
a2:
	fq = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < fq {
		Q = a5
		R = a6
		S = a7
		T = a9
		U = ba
		V = bb
		goto v
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = fr
	if fr != 0 {
		Q = a5
		R = a6
		S = a7
		T = a9
		U = ba
		V = bb
		goto v
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
	Q = a5
	R = a6
	S = a7
	T = a9
	U = ba
	V = bb
v:
	if R == 0 {
		goto w
	}
	fs = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fs {
		goto w
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ft
	if ft != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
w:
	if V == 0 {
		goto x
	}
	fu = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fu {
		goto x
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fv
	if fv != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
x:
	if Q == 0 {
		goto y
	}
	fw = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fw {
		goto y
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fx
	if fx != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
y:
	if U == 0 {
		goto z
	}
	fy = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fy {
		goto z
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fz
	if fz != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
z:
	if T == 0 {
		goto A
	}
	fA = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fA {
		goto A
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fB
	if fB != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
A:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bc == 0 {
		goto B
	}
	fC = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fC {
		goto B
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = fD
	if fD != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
B:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bd == 0 {
		aB = S
		goto i
	}
	fE = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fE {
		aB = S
		goto i
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = fF
	if fF != 0 {
		aB = S
		goto i
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	aB = S
	goto i
a3:
	cg = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cg {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = cg + 1
a4:
	bm = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < ch {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = ch + 1
a5:
	fT = m.Env.PyException_GetTraceback(m, J)
	a = m.M
	W = J
	x = bm
	y = fT
	goto ad
C:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ac
	cb = b + 68
	I = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fO = *(*int32)(unsafe.Add(a, uint32(I)+92))
	bk = fO
a6:
	J = *(*int32)(unsafe.Add(a, uint32(bk)))
	if J == 0 {
		goto a7
	}
	fP = m.G5
	if J != fP {
		goto a3
	}
a7:
	cc = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	if cc != 0 {
		bk = cc
		goto a6
	}
	bl = 0
	W = bl
	x = bl
	y = bl
	goto ad
ab:
	if l2 != 1 {
		goto aI
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l1)))
	b8 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < b8 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = b8 + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bi
	aF = *(*int32)(unsafe.Add(a, uint32(b2)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < b9 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = b9 + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aF
	bj = aF
	goto C
l:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aE == 0 {
		goto h
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < b6 {
		goto h
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = b7
	if b7 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	goto h
ac:
	bg = 0
	fI = m.G1
	fJ = Fn5203(m, l3, l1+l2<<2, b+64, bg, b+56, l2, be, fI+38154, bg)
	a = m.M
	if fJ < bg {
		goto l
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if b4 != 0 {
		bh = b4
		goto ba
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b2)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < b5 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = b5 + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aC
	bh = aC
ba:
	if l2 != 0 {
		bj = bh
		goto C
	}
	fK = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if fK != 0 {
		bj = bh
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	aD = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aD + 38154
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aD + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aD + 104795
	fL = m.G13
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	fN = m.Env.PyErr_Format(m, fM, aD+104387, b+32)
	a = m.M
	goto l
aH:
	bf = *(*int32)(unsafe.Add(a, uint32(l1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < b3 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = b3 + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bf
	goto ac
d:
	aA = 0
	k = aA
	l = aA
	h = ax
	n = ay
	o = aA
	r = az
	p = aA
	q = aA
	goto a
j:
	ax = 0
	ay = a0
	az = a1
	goto d
k:
	fa = *(*int32)(unsafe.Add(a, uint32(I)+92))
	aZ = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = W
	if aZ == 0 {
		goto D
	}
	fb = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fb {
		goto D
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fc
	if fc != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
D:
	if x == 0 {
		goto E
	}
	fd = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fd {
		goto E
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fe
	if fe != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
E:
	aw = 0
	if y == aw {
		a0 = aw
		a1 = P
		goto j
	}
	ff = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ff {
		a0 = aw
		a1 = P
		goto j
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fg
	if fg != 0 {
		a0 = aw
		a1 = P
		goto j
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	ax = 0
	ay = aw
	az = P
	goto d
F:
	if d == e {
		aQ = 1
		goto G
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ha = *(*int32)(unsafe.Add(a, uint32(g9)+84))
	if -1 < ha {
		goto H
	}
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if hb&64 == 0 {
		goto H
	}
	hc = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d2 = *(*int32)(unsafe.Add(a, uint32(hc)+84))
	if -1 < d2 {
		goto aj
	}
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if hd&64 == 0 {
		goto aj
	}
	d3 = 1
	if d == e {
		al = d3
		goto e
	}
	bI = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if bI == 0 {
		goto bd
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(bI)+8))
	if 1 <= d4 {
		goto be
	}
	d8 = 0
bf:
	aQ = d8
G:
	eg = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eg {
		goto ak
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eh
	if eh != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ak:
	if E == 0 {
		goto al
	}
	hm = *(*int32)(unsafe.Add(a, uint32(E)+20))
	if hm == z {
		goto al
	}
	hn = m.Env.PyException_SetTraceback(m, E, z)
	a = m.M
al:
	aR = *(*int32)(unsafe.Add(a, uint32(I)+88))
	*(*int32)(unsafe.Add(a, uint32(I)+88)) = E
	if aR == 0 {
		goto I
	}
	ei = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ei {
		goto I
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = ej
	if ej != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
I:
	if d == 0 {
		goto J
	}
	ek = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ek {
		goto J
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = el
	if el != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
J:
	if z == 0 {
		goto K
	}
	em = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < em {
		goto K
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = en
	if en != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
K:
	bT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bT
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bT
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bT
	if aQ != 0 {
		goto bg
	}
	P = 525
	goto k
aR:
	ga = m.Env.PyObject_GetAttr(m, c, cH)
	a = m.M
	K = ga
	goto aS
b:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aJ == 0 {
		goto L
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < cQ {
		goto L
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = cR
	if cR != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
L:
	E = *(*int32)(unsafe.Add(a, uint32(I)+88))
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(I)+88)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = E
	if E != 0 {
		goto bh
	}
	cS = 0
	z = cS
	d = cS
M:
	cV = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[74])))
	br = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[82])))
	f6 = *(*int32)(unsafe.Add(a, uint32(br)+12))
	ae = m.Env.X_PyDict_GetItem_KnownHash(m, f5, br, f6)
	a = m.M
	if ae == 0 {
		goto bi
	}
	cW = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cW {
		e = ae
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = cW + 1
	e = ae
	goto F
aJ:
	ck = m.Env.PyErr_Occurred(m)
	a = m.M
	if ck == 0 {
		goto bj
	}
	fW = m.G17
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	fY = m.Env.PyErr_GivenExceptionMatches(m, ck, fX)
	a = m.M
	if fY == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bj:
	bo = Fn5081(m, bn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bo
	if bo == 0 {
		goto b
	}
	B = bo
	goto aL
aM:
	aI = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(B)+12))
	cl = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < cl {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = cl + 1
bk:
	cm = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < cm {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = cm + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aI
	cn = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cn {
		goto am
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = co
	if co != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
am:
	s = bp
	C = aI
	cp = b + 64
	cq = 2
	goto aN
an:
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
	goto b
aO:
	if s == 0 {
		goto N
	}
	cL = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cL {
		goto N
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cM
	if cM != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
N:
	cN = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cN {
		goto b
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cO
	if cO != 0 {
		goto b
	}
	cP = C
	goto an
aQ:
	if c == 0 {
		goto b
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cJ {
		goto b
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cK
	if cK == 0 {
		cP = c
		goto an
	}
	goto b
bh:
	X = *(*int32)(unsafe.Add(a, uint32(E)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = X
	cT = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cT {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = cT + 1
bm:
	Y = *(*int32)(unsafe.Add(a, uint32(E)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Y
	if Y == 0 {
		z = 0
		d = X
		goto M
	}
	cU = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cU {
		z = Y
		d = X
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = cU + 1
	z = Y
	d = X
	goto M
bi:
	cX = m.Env.PyErr_Occurred(m)
	a = m.M
	if cX == 0 {
		goto ao
	}
	f7 = m.G17
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	f9 = m.Env.PyErr_GivenExceptionMatches(m, cX, f8)
	a = m.M
	if f9 != 0 {
		goto bn
	}
	P = 530
	goto k
ao:
	cY = Fn5081(m, br)
	a = m.M
	if cY != 0 {
		e = cY
		goto F
	}
	P = 530
	goto k
bn:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ao
ap:
	d1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d1
	ax = d1
	ay = c
	az = aK
	goto d
aT:
	c1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c1 == 0 {
		goto bo
	}
	gd = m.G17
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	gf = m.Env.PyErr_GivenExceptionMatches(m, c1, ge)
	a = m.M
	if gf == 0 {
		goto ap
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bo:
	bu = Fn5081(m, bt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bu
	if bu == 0 {
		ax = bs
		ay = c
		az = aK
		goto d
	}
	ag = bu
	goto aV
O:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ai
	if ai == 0 {
		a0 = c
		a1 = aK
		goto j
	}
	f = ai
	goto ai
aW:
	gm = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[78])))
	gn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	da = *(*int32)(unsafe.Add(a, uint32(gn)+72))
	if da == 0 {
		goto bp
	}
	gp = m.T0[da].(func(*base.Module, int32, int32) int32)(m, c, c9)
	a = m.M
	ai = gp
	goto O
aX:
	c8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c8 == 0 {
		goto bq
	}
	gi = m.G17
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	gk = m.Env.PyErr_GivenExceptionMatches(m, c8, gj)
	a = m.M
	if gk == 0 {
		goto ap
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bq:
	gl = Fn5081(m, bv)
	a = m.M
	ai = gl
	goto O
bp:
	gq = m.Env.PyObject_GetAttr(m, c, c9)
	a = m.M
	ai = gq
	goto O
aY:
	gu = m.Env.PyObject_GetAttr(m, c, dc)
	a = m.M
	L = gu
	goto aZ
br:
	df = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < df {
		goto aq
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dg
	if dg != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aq:
	gx = m.G11
	gy = m.G12
	if bw == 1 {
		goto bs
	}
	j = gx
bt:
	dh = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dh {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = dh + 1
bu:
	gz = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[83])))
	gA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(gA)+72))
	if dj == 0 {
		goto bv
	}
	gB = m.T0[dj].(func(*base.Module, int32, int32) int32)(m, c, di)
	a = m.M
	i = gB
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = i
	if i != 0 {
		goto bx
	}
	bx = 0
	k = bx
	l = f
	h = aL
	n = c
	o = bx
	r = 540
	p = bx
	q = j
	goto a
a0:
	aL = 0
	gv = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[84])))
	bw = m.Env.PySequence_Contains(m, L, gw)
	a = m.M
	if aL <= bw {
		goto br
	}
	de = aL
	goto a1
bs:
	j = gy
	goto bt
bv:
	gC = m.Env.PyObject_GetAttr(m, c, di)
	a = m.M
	i = gC
	goto bw
bx:
	by = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = by
	if by == 0 {
		dZ = aL
		goto ar
	}
	dk = 0
	gD = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[85])))
	gF = m.Env.PyDict_SetItem(m, by, gE, f)
	a = m.M
	if gF < dk {
		dZ = dk
		goto ar
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+108))
	dl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dl
	if bw != 1 {
		goto as
	}
	gG = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[86])))
	dm = m.G12
	gI = m.Env.PyDict_SetItem(m, t, gH, dm)
	a = m.M
	if 0 <= gI {
		goto as
	}
	k = i
	l = f
	h = dl
	n = c
	o = 0
	r = 544
	p = t
	q = dm
	goto a
ar:
	d0 = 0
	k = i
	l = f
	h = dZ
	n = c
	o = d0
	r = 542
	p = d0
	q = j
	goto a
as:
	dn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dn
	do = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[74])))
	bz = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[87])))
	gK = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	aj = m.Env.X_PyDict_GetItem_KnownHash(m, gJ, bz, gK)
	a = m.M
	if aj == dn {
		goto by
	}
	dp = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dp {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = dp + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aj
	N = aj
bA:
	gO = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[88])))
	gP = *(*int32)(unsafe.Add(a, uint32(N)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(gP)+72))
	if dt == 0 {
		goto bB
	}
	gQ = m.T0[dt].(func(*base.Module, int32, int32) int32)(m, N, ds)
	a = m.M
	u = gQ
bC:
	bB = 545
	du = 0
	if u != 0 {
		goto bD
	}
	k = i
	l = f
	h = 0
	n = c
	o = du
	r = bB
	p = t
	q = j
	goto a
P:
	k = i
	l = f
	h = bG
	n = c
	o = 0
	r = bH
	p = t
	q = j
	goto a
by:
	dq = m.Env.PyErr_Occurred(m)
	a = m.M
	if dq == 0 {
		goto at
	}
	gL = m.G17
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	gN = m.Env.PyErr_GivenExceptionMatches(m, dq, gM)
	a = m.M
	if gN != 0 {
		goto bE
	}
	dr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dr
	bG = dr
	bH = 545
	goto P
at:
	bA = Fn5081(m, bz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bA
	if bA != 0 {
		N = bA
		goto bA
	}
	bG = 0
	bH = 545
	goto P
bE:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto at
bB:
	gR = m.Env.PyObject_GetAttr(m, N, ds)
	a = m.M
	u = gR
	goto bC
bD:
	dv = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dv {
		goto au
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dw
	if dw != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
au:
	bC = m.Env.PyDict_Copy(m, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bC
	if bC == 0 {
		k = i
		l = f
		h = u
		n = c
		o = du
		r = bB
		p = t
		q = j
		goto a
	}
	gS = *(*int32)(unsafe.Add(a, uint32(u)+4))
	gT = m.G22
	if gS == gT {
		goto bF
	}
	ak = u
	dB = 0
	dC = cb
	dD = -2147483647
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dB
	gU = m.Env.PyObject_VectorcallDict(m, ak, dC, dD, bC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = gU
	aO = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aO == 0 {
		goto Q
	}
	dE = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < dE {
		goto Q
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = dF
	if dF != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	bE = *(*int32)(unsafe.Add(a, uint32(b)+104))
	dG = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < dG {
		goto av
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = dH
	if dH != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
av:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	dI = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dI {
		goto aw
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dJ
	if dJ != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aw:
	bF = 0
	g = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if g == bF {
		bG = bF
		bH = bB
		goto P
	}
	gV = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[81])))
	gW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(gW)+72))
	if dL == 0 {
		goto bH
	}
	gX = m.T0[dL].(func(*base.Module, int32, int32) int32)(m, c, dK)
	a = m.M
	F = gX
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = F
	dM = 546
	if F == 0 {
		k = i
		l = f
		h = bF
		n = c
		o = g
		r = dM
		p = t
		q = j
		goto a
	}
	gZ = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[89])))
	g0 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dO = *(*int32)(unsafe.Add(a, uint32(g0)+76))
	if dO == 0 {
		goto bJ
	}
	g1 = m.T0[dO].(func(*base.Module, int32, int32, int32) int32)(m, g, dN, F)
	a = m.M
	dP = g1
bK:
	dQ = 0
	if dP < dQ {
		k = i
		l = f
		h = dQ
		n = c
		o = g
		r = dM
		p = t
		q = j
		goto a
	}
	dR = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dR {
		goto ax
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dS
	if dS != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ax:
	dT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dT
	g3 = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[90])))
	g4 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dV = *(*int32)(unsafe.Add(a, uint32(g4)+76))
	if dV == dT {
		goto bL
	}
	g5 = m.G12
	g6 = m.T0[dV].(func(*base.Module, int32, int32, int32) int32)(m, g, dU, g5)
	a = m.M
	dW = g6
bM:
	dX = 0
	if dX <= dW {
		goto bN
	}
	k = i
	l = f
	h = dX
	n = c
	o = g
	r = 547
	p = t
	q = j
	goto a
bF:
	aN = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aN
	bD = *(*int32)(unsafe.Add(a, uint32(u)+8))
	dx = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < dx {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = dx + 1
bO:
	dy = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < dy {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = dy + 1
bP:
	dz = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dz {
		goto ay
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dA
	if dA != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ay:
	ak = bD
	dB = aN
	dC = b + 64
	dD = 2
	goto bG
bH:
	gY = m.Env.PyObject_GetAttr(m, c, dK)
	a = m.M
	F = gY
	goto bI
bJ:
	g2 = m.Env.PyObject_SetAttr(m, g, dN, F)
	a = m.M
	dP = g2
	goto bK
bL:
	g7 = m.G12
	g8 = m.Env.PyObject_SetAttr(m, g, dU, g7)
	a = m.M
	dW = g8
	goto bM
bN:
	dY = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dY {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = dY + 1
bQ:
	a5 = i
	a6 = f
	a7 = g
	a8 = c
	a9 = g
	ba = t
	bb = j
	goto a2
H:
	hl = m.Env.PyErr_GivenExceptionMatches(m, d, e)
	a = m.M
	aQ = hl
	goto G
aj:
	if d2&67108864 == 0 {
		goto H
	}
	bM = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 1 <= bM {
		goto bR
	}
	bS = 0
az:
	aQ = bS
	goto G
e:
	d8 = al
	goto bf
bd:
	bL = d
bS:
	if bL == 0 {
		goto bT
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(bL)+128))
	if d7 != e {
		bL = d7
		goto bS
	}
	al = d3
	goto e
be:
	bJ = bI + 16
	bK = d4 + -1
bU:
	d5 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	d6 = base.B2i32(d5 == e)
	if d5 == e {
		al = d6
		goto e
	}
	if bK != 0 {
		bJ = bJ + 4
		bK = bK + -1
		goto bU
	}
	al = d6
	goto e
bT:
	he = m.G19
	al = base.B2i32(e == he)
	goto e
bR:
	bN = e + 16
	d9 = bM
bV:
	hf = *(*int32)(unsafe.Add(a, uint32(bN)))
	if d == hf {
		goto bW
	}
	ea = d9 + -1
	if ea != 0 {
		bN = bN + 4
		d9 = ea
		goto bV
	}
	bO = 0
bX:
	Z = *(*int32)(unsafe.Add(a, uint32(e+16+bO<<2)))
	hg = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	hh = *(*int32)(unsafe.Add(a, uint32(hg)+84))
	if -1 < hh {
		goto f
	}
	hi = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+87)))
	if hi&64 == 0 {
		goto f
	}
	aP = 1
	if d == Z {
		am = aP
		goto g
	}
	bP = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if bP == 0 {
		goto bY
	}
	eb = *(*int32)(unsafe.Add(a, uint32(bP)+8))
	if eb < 1 {
		goto f
	}
	bQ = bP + 16
	ec = eb
bZ:
	hj = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if hj == Z {
		am = aP
		goto g
	}
	ed = ec + -1
	if ed == 0 {
		goto f
	}
	bQ = bQ + 4
	ec = ed
	goto bZ
bW:
	bS = 1
	goto az
g:
	bS = am
	goto az
b0:
	am = 0
	goto g
f:
	ef = bO + 1
	if ef != bM {
		bO = ef
		goto bX
	}
	goto b0
bY:
	bR = d
b1:
	if bR == 0 {
		goto b2
	}
	ee = *(*int32)(unsafe.Add(a, uint32(bR)+128))
	if ee != Z {
		bR = ee
		goto b1
	}
	am = aP
	goto g
b2:
	hk = m.G19
	if Z == hk {
		am = aP
		goto g
	}
	goto f
bg:
	eo = m.G1
	Fn5078(m, eo+38128, 525, eo+1639)
	a = m.M
	Fn5223(m, I, b+100, b+104, b+108)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ep = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ep {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ep + 1
b3:
	eq = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[74])))
	bU = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[91])))
	hp = *(*int32)(unsafe.Add(a, uint32(bU)+12))
	an = m.Env.X_PyDict_GetItem_KnownHash(m, ho, bU, hp)
	a = m.M
	if an == 0 {
		goto b4
	}
	er = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < er {
		v = an
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = er + 1
	v = an
aA:
	ht = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[92])))
	hu = *(*int32)(unsafe.Add(a, uint32(G)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(hu)+72))
	if ev == 0 {
		goto b5
	}
	hv = m.T0[ev].(func(*base.Module, int32, int32) int32)(m, G, eu)
	a = m.M
	aa = hv
b6:
	if aa == 0 {
		w = v
		goto c
	}
	hx = *(*int32)(unsafe.Add(a, uint32(v)+4))
	hy = m.G22
	if hx == hy {
		goto b7
	}
	H = 0
	aS = cb
	aT = -2147483646
	O = v
R:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ca
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = H
	eA = 0
	aq = Fn5063(m, O, aS, aT, eA)
	a = m.M
	if H == eA {
		goto S
	}
	eB = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eB {
		goto S
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eC
	if eC != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
S:
	eD = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < eD {
		goto aB
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = eE
	if eE != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aB:
	eF = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eF {
		goto aC
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eG
	if eG != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aC:
	ar = 0
	if aq == ar {
		w = ar
		goto c
	}
	eH = 0
	Fn5112(m, aq, eH, eH)
	a = m.M
	eI = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < eI {
		w = ar
		goto c
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = eJ
	if eJ != 0 {
		w = ar
		goto c
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	w = ar
c:
	as = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aU
	if w == aU {
		goto T
	}
	eK = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eK {
		goto T
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eL
	if eL != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
T:
	eM = *(*int32)(unsafe.Add(a, uint32(as)+92))
	A = *(*int32)(unsafe.Add(a, uint32(eM)))
	eN = 0
	*(*int32)(unsafe.Add(a, uint32(eM))) = eN
	if A == eN {
		goto b8
	}
	hz = m.G5
	if A != hz {
		goto b9
	}
b8:
	eO = 0
	if A == eO {
		goto U
	}
	eP = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eP {
		goto U
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eQ
	if eQ != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
U:
	eT = 0
	au = eT
	av = eT
	eU = eO
ca:
	Fn5223(m, as, b+96, b+92, b+88)
	a = m.M
	eV = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eV {
		goto aD
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eW
	if eW != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aD:
	eX = *(*int32)(unsafe.Add(a, uint32(as)+92))
	aV = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eU
	if aV == 0 {
		goto V
	}
	eY = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < eY {
		goto V
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = eZ
	if eZ != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
V:
	if av == 0 {
		goto W
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < e0 {
		goto W
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = e1
	if e1 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
W:
	if au == 0 {
		goto X
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < e2 {
		goto X
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = e3
	if e3 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
X:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+88))
	aW = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aX = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aX == 0 {
		goto aE
	}
	hA = *(*int32)(unsafe.Add(a, uint32(aX)+20))
	if hA == ab {
		goto aE
	}
	hB = m.Env.PyException_SetTraceback(m, aX, ab)
	a = m.M
aE:
	aY = *(*int32)(unsafe.Add(a, uint32(as)+88))
	*(*int32)(unsafe.Add(a, uint32(as)+88)) = aX
	if aY == 0 {
		goto Y
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < e4 {
		goto Y
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = e5
	if e5 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
Y:
	if aW == 0 {
		goto Z
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < e6 {
		goto Z
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = e7
	if e7 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
Z:
	if ab == 0 {
		goto aa
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < e8 {
		goto aa
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = e9
	if e9 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aa:
	bZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bZ
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bZ
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bZ
	P = 531
	goto k
b4:
	es = m.Env.PyErr_Occurred(m)
	a = m.M
	if es == 0 {
		goto aF
	}
	hq = m.G17
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	hs = m.Env.PyErr_GivenExceptionMatches(m, es, hr)
	a = m.M
	if hs != 0 {
		goto cb
	}
	w = 0
	goto c
aF:
	et = Fn5081(m, bU)
	a = m.M
	if et != 0 {
		v = et
		goto aA
	}
	w = 0
	goto c
cb:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aF
b5:
	hw = m.Env.PyObject_GetAttr(m, G, eu)
	a = m.M
	aa = hw
	goto b6
b7:
	ao = *(*int32)(unsafe.Add(a, uint32(v)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(v)+12))
	ew = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ew {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = ew + 1
cc:
	ex = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ex {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = ex + 1
cd:
	bV = 3
	bW = b + 64
	ey = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ey {
		H = ap
		aS = bW
		aT = bV
		O = ao
		goto R
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ez
	if ez != 0 {
		H = ap
		aS = bW
		aT = bV
		O = ao
		goto R
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	H = ap
	aS = bW
	aT = bV
	O = ao
	goto R
b9:
	bX = *(*int32)(unsafe.Add(a, uint32(A)+4))
	eR = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < eR {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = eR + 1
ce:
	at = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if at != 0 {
		goto cf
	}
	bY = 0
aG:
	au = bY
	av = bX
	eU = A
	goto ca
cf:
	eS = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < eS {
		bY = at
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = eS + 1
	bY = at
	goto aG
}
func Fn7490(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn7346(m, fa+7095, 291, fa+1454)
	a = m.M
	ad = J
	goto d
N:
	*(*int32)(unsafe.Add(a, uint32(b+128))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 1
	aX = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aX + 7155
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aX + 5039
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aX + 104795
	g7 = m.G13
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	g9 = m.Env.PyErr_Format(m, g8, aX+104387, b+112)
	a = m.M
	goto a
K:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ad = e5
	goto d
aE:
	fc = m.G1
	ha = *(*int64)(unsafe.Add(a, uint32(fc)+uint32(_consts[93])))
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
	fe = Fn7464(m, l3, l1+l2<<2, b+144, c, b+140, bH, aY, fd+7155, 1)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bT + 44866
	fi = m.G14
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	fk = m.Env.PyErr_Format(m, fj, bT+50000, b+32)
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
	Fn7346(m, eU+7095, aD, eU+1454)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = aG + 7155
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aG + 5039
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aG + 104795
	ff = m.G13
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	fh = m.Env.PyErr_Format(m, fg, aG+104387, b)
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
	bU = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[94])))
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
	fp = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[95])))
	a1 = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[96])))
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
	bZ = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[97])))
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
	b4 = Fn7491(m, l, L)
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
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ca + 7168
	fz = m.G14
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	fB = m.Env.PyErr_Format(m, fA, ca+50000, b+96)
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
	fr = m.G17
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
	a2 = Fn7352(m, a1)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cS + 44866
	fY = m.G14
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	f0 = m.Env.PyErr_Format(m, fZ, cS+50000, b+48)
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
	cp = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[98])))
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
	fT = m.Env.Py_EnterRecursiveCall(m, fS+8445)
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
	m.Env.PyErr_SetString(m, fP, fN+38454)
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
	fW = m.G18
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	m.Env.PyErr_SetString(m, fX, fV+40250)
	a = m.M
	goto A
a2:
	f1 = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[94])))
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
	f5 = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[95])))
	bd = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[96])))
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
	cZ = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[99])))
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
	c3 = Fn7491(m, S, U)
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
	f7 = m.G17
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
	be = Fn7352(m, bd)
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
	gi = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = gi
	gj = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[101])))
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
	gk = m.G12
	if o == gk {
		goto as
	}
	gl = m.G11
	if o == gl {
		goto as
	}
	gm = m.G5
	if o != gm {
		goto bB
	}
as:
	gn = m.G12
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
	dt = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[102])))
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
	gu = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[103])))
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
	m.Env.PyErr_SetString(m, gz, gx+38454)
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
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ee + 7168
	gX = m.G14
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	gZ = m.Env.PyErr_Format(m, gY, ee+50000, b+64)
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dI + 7168
	gB = m.G14
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	gD = m.Env.PyErr_Format(m, gC, dI+50000, b+80)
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
	Fn7317(m, dO)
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
	dW = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[98])))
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
	Fn7317(m, at)
	a = m.M
	Fn7317(m, av)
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
	Fn7317(m, ag)
	a = m.M
	Fn7317(m, ah)
	a = m.M
	gU = *(*int32)(unsafe.Add(a, uint32(p)))
	if gU != 1 {
		goto bU
	}
	D = p
J:
	gV = *(*int32)(unsafe.Add(a, uint32(A)+16))
	aN = Fn7384(m, gV, af, D)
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
	m.Env.PyErr_SetString(m, gT, gR+38454)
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
	g2 = m.Env.Py_EnterRecursiveCall(m, g1+8445)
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
	g5 = m.G18
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	m.Env.PyErr_SetString(m, g6, g4+40250)
	a = m.M
	aO = bt
	aP = q
	aQ = bs
	aR = j
	goto j
}
func Fn8842(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bJ, b, t, bK, V, W, ag, X, ah, Y, bL, bM, ai, bN, aj, bO int32
	var ak, u, al, bP, v, am, w, an, bQ, ao, bR, ap, x, aq, bS, ar int32
	var bT, as, y, bU, Z, bV, aa, at, ab, au, bW, av, bX, bY, bZ, z int32
	var aw, b0, ax, b1, b2, b3, ay, b4, az, aA, A, b5, b6, b7, B, C int32
	var D, E, aB, b8, f, b9, ac, ca, p, aC, aD, cb, cc, cd, aE, c int32
	var ce, aF, cf, aG, cg, ch, g, aH, aI, ci, aJ, cj, aK, ck, cl, d int32
	var aL, aM, cm, cn, ad, ae, aN, aO, aP, aQ, h, e, aR, aS, co, l int32
	var aT, q, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, cp, cq, F, a4 int32
	var a5, a6, a7, a8, G, r, a9, ba, i, k, j, o, bb, bc, bd, be int32
	var bf, bg, bh, bi, n, H, bj, bk, I, bl, bm, J, bn, bo, K, bp int32
	var bq, L, br, bs, N, bt, bu, bv, O, cr, cs, ct, P, bw, bx, Q int32
	var by, bz, R, bA, bB, S, bC, bD, T, bE, bF, U, bG, bH, bI, s int32
	var af, cu, cv, cw int64
	_, _ = b7, ct
	bJ = m.G0
	b = bJ - 128
	m.G0 = b
	af = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = af
	t = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bK
	cu = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cw
	if l3 == 0 {
		goto t
	}
	V = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if V < 0 {
		goto e
	}
	if V == 0 {
		goto t
	}
	switch l2 {
	case 0:
		goto u
	case 1:
		goto v
	case 2:
		goto H
	default:
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 52478
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 21106
	b5 = m.G13
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = m.Env.PyErr_Format(m, b6, A+104387, b)
	a = m.M
b:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if Q == 0 {
		goto f
	}
	by = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < by {
		goto f
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bz
	if bz != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
f:
	R = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if R == 0 {
		goto g
	}
	bA = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bA {
		goto g
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bB
	if bB != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
g:
	S = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if S == 0 {
		goto h
	}
	bC = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bC {
		goto h
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bD
	if bD != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
h:
	T = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if T == 0 {
		goto i
	}
	bE = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bE {
		goto i
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bF
	if bF != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
i:
	U = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if U == 0 {
		goto j
	}
	bG = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bG {
		goto j
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bH
	if bH != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
j:
	bI = m.G1
	Fn8637(m, bI+52451, 574, bI+2181)
	a = m.M
	s = 0
c:
	m.G0 = b + 128
	return s
e:
	P = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if P == 0 {
		goto b
	}
	bw = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bw {
		goto b
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bx
	if bx != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	goto b
w:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = O + 52478
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = O + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = O + 21106
	cr = m.G13
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = m.Env.PyErr_Format(m, cs, O+104387, b+32)
	a = m.M
	goto e
d:
	aB = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	f = *(*int32)(unsafe.Add(a, uint32(b)+64))
	b9 = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[109])))
	ac = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[110])))
	ca = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, b9, ac, ca)
	a = m.M
	if p == 0 {
		goto J
	}
	aC = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aC {
		c = p
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aC + 1
	c = p
x:
	ce = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[111])))
	cf = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(cf)+72))
	if aG == 0 {
		goto K
	}
	cg = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, f, aF)
	a = m.M
	g = cg
L:
	aH = 590
	if g != 0 {
		goto M
	}
	aI = 0
	i = aI
	k = c
	j = aI
	o = aH
a:
	bb = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bb {
		goto y
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bc
	if bc != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
y:
	if j == 0 {
		goto k
	}
	bd = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bd {
		goto k
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = be
	if be != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	if i == 0 {
		goto l
	}
	bf = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bf {
		goto l
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bg
	if bg != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
l:
	bh = m.G1
	Fn8637(m, bh+52451, o, bh+2181)
	a = m.M
z:
	n = 0
m:
	H = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if H == 0 {
		goto n
	}
	bj = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bj {
		goto n
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bk
	if bk != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
n:
	I = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if I == 0 {
		goto o
	}
	bl = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bl {
		goto o
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bm
	if bm != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
o:
	J = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if J == 0 {
		goto p
	}
	bn = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bn {
		goto p
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bo
	if bo != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
p:
	K = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if K == 0 {
		goto q
	}
	bp = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bp {
		goto q
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bq
	if bq != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
q:
	L = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if L == 0 {
		goto r
	}
	br = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < br {
		goto r
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bs
	if bs != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
r:
	N = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if N == 0 {
		s = n
		goto c
	}
	bt = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bt {
		s = n
		goto c
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bu
	if bu != 0 {
		s = n
		goto c
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	s = n
	goto c
t:
	if l2 != 2 {
		goto I
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < at {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = at + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < au {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = au + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ab
	bW = m.G5
	av = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < av {
		goto P
	}
	bX = m.G5
	*(*int32)(unsafe.Add(a, uint32(bX))) = av + 1
P:
	bY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bY
	bZ = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[108])))
	aw = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aw {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aw + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	b0 = m.G5
	ax = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < ax {
		goto R
	}
	b1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b1))) = ax + 1
R:
	b2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b2
	b3 = m.G11
	ay = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < ay {
		goto S
	}
	b4 = m.G11
	*(*int32)(unsafe.Add(a, uint32(b4))) = ay + 1
S:
	az = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = az
	aA = m.G5
	B = z
	C = aA
	D = aA
	E = az
	goto d
u:
	Y = 0
	bL = m.G1
	bM = Fn8768(m, l3, l1+l2<<2, b+96, Y, b+64, l2, V, bL+52478, Y)
	a = m.M
	if bM < Y {
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ai != 0 {
		u = ai
		goto T
	}
	bN = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < aj {
		goto U
	}
	bO = m.G5
	*(*int32)(unsafe.Add(a, uint32(bO))) = aj + 1
U:
	ak = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ak
	u = ak
T:
	al = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if al != 0 {
		w = al
		goto V
	}
	bP = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[108])))
	am = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < am {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = am + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	w = v
V:
	an = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if an != 0 {
		x = an
		goto X
	}
	bQ = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < ao {
		goto Y
	}
	bR = m.G5
	*(*int32)(unsafe.Add(a, uint32(bR))) = ao + 1
Y:
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ap
	x = ap
X:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aq != 0 {
		y = aq
		goto Z
	}
	bS = m.G11
	ar = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < ar {
		goto aa
	}
	bT = m.G11
	*(*int32)(unsafe.Add(a, uint32(bT))) = ar + 1
aa:
	as = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = as
	y = as
Z:
	if 1 < uint32(l2) {
		B = w
		C = u
		D = x
		E = y
		goto d
	}
	bU = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if bU == 0 {
		bv = l2
		goto w
	}
	Z = l2 + 1
	if Z == 2 {
		B = w
		C = u
		D = x
		E = y
		goto d
	}
	bV = *(*int32)(unsafe.Add(a, uint32(b+64+Z<<2)))
	if bV == 0 {
		bv = Z
		goto w
	}
	B = w
	C = u
	D = x
	E = y
	goto d
v:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ah {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ah + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = X
	goto u
H:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ag {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ag + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = W
	goto v
A:
	bi = m.G1
	Fn8637(m, bi+52451, 584, bi+2181)
	a = m.M
	goto z
J:
	aD = m.Env.PyErr_Occurred(m)
	a = m.M
	if aD == 0 {
		goto ad
	}
	cb = m.G17
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = m.Env.PyErr_GivenExceptionMatches(m, aD, cc)
	a = m.M
	if cd == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ad:
	aE = Fn8640(m, ac)
	a = m.M
	if aE == 0 {
		goto A
	}
	c = aE
	goto x
K:
	ch = m.Env.PyObject_GetAttr(m, f, aF)
	a = m.M
	g = ch
	goto L
M:
	ci = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[112])))
	cj = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(cj)+72))
	if aK == 0 {
		goto ae
	}
	ck = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, g, aJ)
	a = m.M
	d = ck
af:
	if d != 0 {
		goto ag
	}
	i = 0
	k = c
	j = g
	o = aH
	goto a
ae:
	cl = m.Env.PyObject_GetAttr(m, g, aJ)
	a = m.M
	d = cl
	goto af
ag:
	aL = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aL {
		goto B
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aM
	if aM != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
B:
	cm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cn = m.G22
	if cm == cn {
		goto ah
	}
	h = c
	e = 0
	aR = b + 96 | 4
	aS = -2147483647
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b8
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = e
	co = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[113])))
	if l == 0 {
		goto aj
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aT {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aT + 1
ak:
	q = m.Env.PyObject_Vectorcall(m, h, aR, aS, l)
	a = m.M
	if e == 0 {
		goto s
	}
	aU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aU {
		goto s
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aV
	if aV != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aW {
		goto C
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aX
	if aX != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
C:
	aY = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aY {
		goto D
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aZ
	if aZ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
D:
	a0 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a0 {
		goto E
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a1
	if a1 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
E:
	if q != 0 {
		goto al
	}
	a2 = m.G1
	Fn8637(m, a2+52451, 584, a2+2181)
	a = m.M
	goto z
ah:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aN {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aN + 1
am:
	aO = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aO {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aO + 1
an:
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aP {
		goto F
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ
	if aQ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
F:
	h = ad
	e = ae
	aR = b + 96
	aS = 2
	goto ai
aj:
	G = 584
	r = 0
	if e == r {
		i = d
		k = h
		j = r
		o = G
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a9 {
		i = d
		k = h
		j = r
		o = G
		goto a
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ba
	if ba != 0 {
		i = d
		k = h
		j = r
		o = G
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	i = d
	k = h
	j = r
	o = G
	goto a
al:
	a3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a3 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = a3 + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = q
	cp = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = f
	F = m.Env.PyObject_VectorcallMethod(m, cq, b+96, int32(-2147483646), int32(0))
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a4 {
		goto G
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a5
	if a5 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
G:
	if F != 0 {
		goto ap
	}
	a6 = m.G1
	Fn8637(m, a6+52451, 592, a6+2181)
	a = m.M
ap:
	a7 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a7 {
		n = F
		goto m
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a8
	if a8 != 0 {
		n = F
		goto m
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	n = F
	goto m
}
func Fn9187(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ep, b, ag, eq, a7, aH, aI, a8, er, es, a9, et, ba, eu, bb, aJ int32
	var bc, ev, ah, bd, aK, be, ew, bf, ex, bg, aL, bh, ey, bi, ez, bj int32
	var aM, bk, ai, bl, aN, eA, aj, eB, eC, eD, ak, bm, bn, aO, bo, eE int32
	var bp, eF, eG, eH, al, bq, eI, br, eJ, eK, eL, bs, eM, eN, am, bt int32
	var bu, eO, k, G, h, aP, i, c, bv, bw, eP, eQ, eR, eS, eT, an int32
	var eU, eV, eW, ao, bx, by, ap, bz, bA, aq, bB, bC, ar, bD, bE, as int32
	var bF, bG, bH, bI, eX, bJ, eY, bK, bL, eZ, e0, l, bM, bN, e1, e2 int32
	var e3, e4, e5, bO, e6, bP, bQ, bR, e7, e8, e9, fa, fb, bS, fc, bT int32
	var bU, bV, fd, fe, n, bW, bX, ff, fg, fh, fi, fj, bY, fk, bZ, b0 int32
	var b1, b2, fl, aQ, fm, L, b3, b4, fn, fo, fp, fq, fr, b5, aR, fs int32
	var b6, ft, fu, fv, fw, fx, fy, fz, fA, fB, fC, fD, at, fE, B, fF int32
	var fG, N, au, b7, fH, fI, O, b8, b9, fJ, ca, cb, fK, cc, cd, ce int32
	var fL, cf, cg, ch, p, fM, ci, fN, cj, fO, fP, P, fQ, ck, cl, fR int32
	var cm, fS, cn, fT, o, co, aS, fU, fV, cp, av, j, aT, cq, cr, cs int32
	var fW, aU, fX, Q, ct, cu, fY, fZ, f0, cv, q, f1, cw, f2, cx, f3 int32
	var f4, C, cy, cz, R, f5, aV, cA, cB, d, cC, f6, aW, f7, S, cD int32
	var cE, f8, f9, ga, cF, r, gb, cG, gc, cH, gd, ge, D, cI, cJ, cK int32
	var cL, cM, gf, gg, cN, gh, gi, aw, cO, cP, cQ, cR, H, cS, gj, gk int32
	var aX, aY, cT, cU, cV, cW, T, I, cX, cY, cZ, c0, c1, c2, c3, c4 int32
	var gl, aZ, gm, U, c5, c6, gn, gp, gq, c7, s, gr, c8, gs, c9, gt int32
	var gu, E, da, db, dc, dd, de, gv, gw, gx, gy, df, a0, gz, dg, gA int32
	var gB, gC, gD, gE, gF, gG, gH, gI, gJ, gK, ax, F, gL, gM, V, dh int32
	var di, gN, gO, W, dj, dk, dl, dm, dn, do, dp, dq, gP, gQ, dr, gR int32
	var gS, X, ds, dt, du, ay, gT, gU, dv, gV, gW, dw, dx, dy, J, dz int32
	var gX, a1, gY, Y, dA, dB, gZ, g0, g1, dC, t, g2, dD, g3, dE, g4 int32
	var g5, u, dF, dG, g6, g7, a2, a3, dH, dI, dJ, dK, Z, K, dL, dM int32
	var dN, dO, dP, dQ, dR, dS, az, dT, a4, dU, dV, dW, a5, aa, ab, dX int32
	var dY, aA, dZ, d0, d1, d2, d3, w, x, y, d4, d5, ac, ad, ae, e int32
	var f, g, d6, d7, d8, z, A, v, d9, ea, eb, ec, aB, ed, ee, aC int32
	var ef, eg, aD, eh, ei, aE, ej, ek, aF, el, em, aG, en, eo, af int32
	var a6, g8, g9, ha int64
	_, _ = eD, eW
	ep = m.G0
	b = ep - 128
	m.G0 = b
	a6 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a6
	ag = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eq
	g8 = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ha
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto C
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aH < 0 {
		goto h
	}
	if aH == 0 {
		goto C
	}
	switch l2 {
	case 0:
		goto D
	case 1:
		goto aB
	default:
	}
aC:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	an = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = an + 17836
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = an + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = an + 104795
	eU = m.G13
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	eW = m.Env.PyErr_Format(m, eV, an+104387, b)
	a = m.M
e:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ao == 0 {
		goto i
	}
	bx = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bx {
		goto i
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = by
	if by != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
i:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ap == 0 {
		goto j
	}
	bz = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bz {
		goto j
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = bA
	if bA != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
j:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aq == 0 {
		goto k
	}
	bB = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bB {
		goto k
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = bC
	if bC != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
k:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ar == 0 {
		goto l
	}
	bD = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bD {
		goto l
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = bE
	if bE != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
l:
	as = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if as == 0 {
		goto m
	}
	bF = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bF {
		goto m
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = bG
	if bG != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
m:
	bH = m.G1
	Fn9141(m, bH+17818, 15, bH+2379)
	a = m.M
	af = 0
f:
	m.G0 = b + 128
	return af
b:
	d9 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < d9 {
		goto E
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ea
	if ea != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
E:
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
	aB = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aB == 0 {
		goto n
	}
	ed = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ed {
		goto n
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = ee
	if ee != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
n:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aC == 0 {
		goto o
	}
	ef = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ef {
		goto o
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = eg
	if eg != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
o:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aD == 0 {
		goto p
	}
	eh = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eh {
		goto p
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = ei
	if ei != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
p:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aE == 0 {
		goto q
	}
	ej = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < ej {
		goto q
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = ek
	if ek != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
q:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aF == 0 {
		goto r
	}
	el = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < el {
		goto r
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = em
	if em != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
r:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aG == 0 {
		af = v
		goto f
	}
	en = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < en {
		af = v
		goto f
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = eo
	if eo != 0 {
		af = v
		goto f
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	af = v
	goto f
G:
	z = d7
	A = d8
	v = 0
	goto b
a:
	d6 = m.G1
	Fn9141(m, d6+17818, e, d6+2379)
	a = m.M
	d7 = f
	d8 = g
	goto G
d:
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	e = ac
	f = ad
	g = c
	goto a
c:
	d4 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < d4 {
		e = w
		f = x
		g = c
		goto a
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = d5
	if d5 != 0 {
		e = w
		f = x
		g = c
		goto a
	}
	ac = w
	ad = x
	ae = y
	goto d
H:
	d1 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < d1 {
		goto I
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = d2
	if d2 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
I:
	d3 = m.G1
	Fn9141(m, d3+17818, d0, d3+2379)
	a = m.M
	d7 = dZ
	d8 = c
	goto G
J:
	cC = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[120])))
	aW = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[121])))
	f7 = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, f6, aW, f7)
	a = m.M
	if S == 0 {
		goto aD
	}
	cD = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cD {
		r = S
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = cD + 1
	r = S
K:
	gb = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[122])))
	gc = *(*int32)(unsafe.Add(a, uint32(r)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(gc)+72))
	if cH == 0 {
		goto aE
	}
	gd = m.T0[cH].(func(*base.Module, int32, int32) int32)(m, r, cG)
	a = m.M
	D = gd
aF:
	if D != 0 {
		goto aG
	}
	az = r
	dT = 34
	a4 = 0
aH:
	dU = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dU {
		goto L
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dV
	if dV != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
L:
	dW = m.G1
	Fn9141(m, dW+17818, dT, dW+2379)
	a = m.M
	a5 = 0
	if a4 == a5 {
		z = d
		A = c
		v = a5
		goto b
	}
	aa = a5
	ab = a4
M:
	dX = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dX {
		z = d
		A = c
		v = aa
		goto b
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dY
	if dY != 0 {
		z = d
		A = c
		v = aa
		goto b
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	z = d
	A = c
	v = aa
	goto b
N:
	if 1073741823 < aV {
		goto O
	}
	cB = aV + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cB
	if cB != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
O:
	d = cA
	goto J
s:
	f1 = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[122])))
	f2 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(f2)+72))
	if cx == 0 {
		goto aI
	}
	f3 = m.T0[cx].(func(*base.Module, int32, int32) int32)(m, q, cw)
	a = m.M
	C = f3
aJ:
	if C != 0 {
		goto aK
	}
	aA = q
	dZ = j
	d0 = 32
	goto H
aL:
	e = 32
	f = o
	g = c
	goto a
t:
	if aT == 0 {
		goto aM
	}
	cq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cq {
		d = j
		goto J
	}
	cr = cq + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = cr
	aV = cr
	cA = j
	goto N
g:
	co = m.G12
	aS = base.B2i32(o == co)
	if o == co {
		av = aS
		goto u
	}
	fU = m.G11
	if o == fU {
		av = aS
		goto u
	}
	fV = m.G5
	if o == fV {
		av = aS
		goto u
	}
	cp = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if cp < 0 {
		goto aL
	}
	av = cp
u:
	j = o
	aT = av
	goto t
P:
	eY = m.G5
	if bJ != 0 {
		goto aN
	}
	j = eY
	aT = 0
	goto t
aO:
	bI = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	eX = m.G5
	if 0 <= bI {
		bJ = bI
		goto P
	}
	e = 24
	f = eX
	g = c
	goto a
v:
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bv = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bv {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bv + 1
aP:
	bw = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bw {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bw + 1
aQ:
	eP = m.G5
	if G != eP {
		o = G
		goto g
	}
	eQ = m.G12
	if h == eQ {
		goto Q
	}
	eR = m.G11
	if h == eR {
		goto Q
	}
	eS = m.G5
	if h != eS {
		goto aO
	}
Q:
	eT = m.G12
	bJ = base.B2i32(h == eT)
	goto P
C:
	if l2 != 1 {
		goto aC
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l1)))
	bo = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bo {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bo + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aO
	eE = m.G5
	bp = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < bp {
		goto aS
	}
	eF = m.G5
	*(*int32)(unsafe.Add(a, uint32(eF))) = bp + 1
aS:
	eG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = eG
	eH = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[119])))
	bq = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bq {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bq + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = al
	eI = m.G5
	br = *(*int32)(unsafe.Add(a, uint32(eI)))
	if 1073741823 < br {
		goto aU
	}
	eJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(eJ))) = br + 1
aU:
	eK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eK
	eL = m.G11
	bs = *(*int32)(unsafe.Add(a, uint32(eL)))
	if 1073741823 < bs {
		goto aV
	}
	eM = m.G11
	*(*int32)(unsafe.Add(a, uint32(eM))) = bs + 1
aV:
	eN = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = eN
	am = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bt {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bt + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = am
	bu = m.G5
	eO = m.G11
	k = am
	G = bu
	h = bu
	aP = al
	i = eO
	goto v
h:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ak == 0 {
		goto e
	}
	bm = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bm {
		goto e
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = bn
	if bn != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	goto e
D:
	er = m.G1
	es = Fn9188(m, l3, l1+l2<<2, b+64, b+96, l2, aH, er+17836)
	a = m.M
	if es < 0 {
		goto h
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if a9 != 0 {
		aJ = a9
		goto aX
	}
	et = m.G5
	ba = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < ba {
		goto aY
	}
	eu = m.G5
	*(*int32)(unsafe.Add(a, uint32(eu))) = ba + 1
aY:
	bb = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bb
	aJ = bb
aX:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bc != 0 {
		aK = bc
		goto aZ
	}
	ev = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[119])))
	bd = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bd {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bd + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ah
	aK = ah
aZ:
	be = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if be != 0 {
		aL = be
		goto a1
	}
	ew = m.G5
	bf = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < bf {
		goto a2
	}
	ex = m.G5
	*(*int32)(unsafe.Add(a, uint32(ex))) = bf + 1
a2:
	bg = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bg
	aL = bg
a1:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bh != 0 {
		aM = bh
		goto a3
	}
	ey = m.G11
	bi = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < bi {
		goto a4
	}
	ez = m.G11
	*(*int32)(unsafe.Add(a, uint32(ez))) = bi + 1
a4:
	bj = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bj
	aM = bj
a3:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bk != 0 {
		aN = bk
		goto a5
	}
	ai = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bl {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bl + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ai
	aN = ai
a5:
	if l2 != 0 {
		k = aN
		G = aL
		h = aJ
		aP = aK
		i = aM
		goto v
	}
	eA = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if eA != 0 {
		k = aN
		G = aL
		h = aJ
		aP = aK
		i = aM
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aj + 17836
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aj + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aj + 104795
	eB = m.G13
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = m.Env.PyErr_Format(m, eC, aj+104387, b+32)
	a = m.M
	goto h
aB:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)))
	a8 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < a8 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = a8 + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aI
	goto D
aN:
	bK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bK {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bK + 1
a8:
	bL = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eZ
	e0 = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	l = m.Env.PyObject_VectorcallMethod(m, e0, b+64, int32(-2147483646), int32(0))
	a = m.M
	bM = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bM {
		goto R
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bN
	if bN != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
R:
	e1 = m.G5
	if l == 0 {
		e = 25
		f = e1
		g = c
		goto a
	}
	e2 = m.G12
	if l == e2 {
		goto S
	}
	e3 = m.G11
	if l == e3 {
		goto S
	}
	e4 = m.G5
	if l != e4 {
		goto a9
	}
S:
	e5 = m.G12
	bP = base.B2i32(l == e5)
ba:
	bQ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bQ {
		goto T
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bR
	if bR != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
T:
	e7 = m.G5
	if bP == 0 {
		goto bb
	}
	j = e7
	aT = 0
	goto t
a9:
	bO = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	e6 = m.G5
	if 0 <= bO {
		bP = bO
		goto ba
	}
	w = 25
	x = e6
	y = l
	goto c
bb:
	e8 = m.G12
	if i == e8 {
		goto U
	}
	e9 = m.G11
	if i == e9 {
		goto U
	}
	fa = m.G5
	if i != fa {
		goto bc
	}
U:
	fb = m.G12
	bT = base.B2i32(i == fb)
bd:
	if bT == 0 {
		goto V
	}
	bU = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bU {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bU + 1
be:
	bV = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fd
	fe = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	n = m.Env.PyObject_VectorcallMethod(m, fe, b+64, int32(-2147483646), int32(0))
	a = m.M
	bW = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bW {
		goto W
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bX
	if bX != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
W:
	ff = m.G5
	if n != 0 {
		goto bf
	}
	e = 27
	f = ff
	g = c
	goto a
bc:
	bS = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	fc = m.G5
	if 0 <= bS {
		bT = bS
		goto bd
	}
	e = 27
	f = fc
	g = c
	goto a
w:
	fM = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[123])))
	fN = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(fN)+72))
	if cj == 0 {
		goto bg
	}
	fO = m.T0[cj].(func(*base.Module, int32, int32) int32)(m, p, ci)
	a = m.M
	P = fO
bh:
	fQ = m.G5
	if P != 0 {
		goto bi
	}
	w = 28
	x = fQ
	y = p
	goto c
V:
	aR = *(*int32)(unsafe.Add(a, uint32(h)+4))
	fs = m.G25
	if aR != fs {
		goto bj
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b6 {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = b6 + 1
bk:
	B = h
bl:
	fF = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[128])))
	N = m.Env.PyUnicode_Concat(m, fG, B)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(B)))
	if N == 0 {
		goto bm
	}
	if 1073741823 < au {
		goto X
	}
	b7 = au + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = b7
	if b7 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = N
	fH = m.G13
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	O = Fn9144(m, fI, b+68, -2147483647)
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b8 {
		goto Y
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = b9
	if b9 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
Y:
	fJ = m.G5
	ca = 30
	if O == 0 {
		e = ca
		f = fJ
		g = c
		goto a
	}
	Fn9189(m, O)
	a = m.M
	cb = *(*int32)(unsafe.Add(a, uint32(O)))
	fK = m.G5
	if 1073741823 < cb {
		e = ca
		f = fK
		g = c
		goto a
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cc
	cd = m.G5
	ce = 30
	if cc == 0 {
		ac = ce
		ad = cd
		ae = O
		goto d
	}
	e = ce
	f = cd
	g = c
	goto a
bf:
	fg = m.G12
	if n == fg {
		goto Z
	}
	fh = m.G11
	if n == fh {
		goto Z
	}
	fi = m.G5
	if n != fi {
		goto bn
	}
Z:
	fj = m.G12
	bZ = base.B2i32(n == fj)
bo:
	b0 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b0 {
		goto aa
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b1
	if b1 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aa:
	if bZ == 0 {
		goto V
	}
	b2 = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[120])))
	aQ = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[121])))
	fm = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, fl, aQ, fm)
	a = m.M
	if L == 0 {
		goto bp
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < b3 {
		p = L
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = b3 + 1
	p = L
	goto w
bn:
	bY = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	fk = m.G5
	if 0 <= bY {
		bZ = bY
		goto bo
	}
	w = 27
	x = fk
	y = n
	goto c
bp:
	b4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b4 == 0 {
		goto ab
	}
	fn = m.G17
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	fp = m.G5
	fq = m.Env.PyErr_GivenExceptionMatches(m, b4, fo)
	a = m.M
	if fq != 0 {
		goto bq
	}
	e = 28
	f = fp
	g = c
	goto a
ab:
	fr = m.G5
	b5 = Fn9143(m, aQ)
	a = m.M
	if b5 != 0 {
		p = b5
		goto w
	}
	e = 28
	f = fr
	g = c
	goto a
bq:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ab
bj:
	ft = m.G24
	if aR != ft {
		goto br
	}
	fu = m.G24
	fv = *(*int32)(unsafe.Add(a, uint32(fu)+44))
	fw = m.T0[fv].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	at = fw
ac:
	fE = m.G5
	if at != 0 {
		B = at
		goto bl
	}
	e = 30
	f = fE
	g = c
	goto a
br:
	fx = m.G23
	if aR == fx {
		fy = m.G23
		fz = *(*int32)(unsafe.Add(a, uint32(fy)+44))
		fA = m.T0[fz].(func(*base.Module, int32) int32)(m, h)
		a = m.M
		at = fA
		goto ac
	}
	fB = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[124])))
	fD = m.Env.PyObject_Format(m, h, fC)
	a = m.M
	at = fD
	goto ac
bm:
	fL = m.G5
	if !(au <= 1073741823) {
		e = 30
		f = fL
		g = c
		goto a
	}
	cf = au + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cf
	cg = m.G5
	ch = 30
	if cf != 0 {
		e = ch
		f = cg
		g = c
		goto a
	}
	ac = ch
	ad = cg
	ae = B
	goto d
bg:
	fP = m.Env.PyObject_GetAttr(m, p, ci)
	a = m.M
	P = fP
	goto bh
bi:
	ck = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ck {
		goto ad
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cl
	if cl != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ad:
	fR = m.G5
	cm = *(*int32)(unsafe.Add(a, uint32(fR)))
	if 1073741823 < cm {
		o = P
		goto g
	}
	fS = m.G5
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(fS))) = cn
	if cn != 0 {
		o = P
		goto g
	}
	fT = m.G5
	m.Env.X_Py_Dealloc(m, fT)
	a = m.M
	o = P
	goto g
aM:
	cs = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[120])))
	aU = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[121])))
	fX = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, fW, aU, fX)
	a = m.M
	if Q == 0 {
		goto bs
	}
	ct = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ct {
		q = Q
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ct + 1
	q = Q
	goto s
bs:
	cu = m.Env.PyErr_Occurred(m)
	a = m.M
	if cu == 0 {
		goto ae
	}
	fY = m.G17
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	f0 = m.Env.PyErr_GivenExceptionMatches(m, cu, fZ)
	a = m.M
	if f0 != 0 {
		goto bt
	}
	e = 32
	f = j
	g = c
	goto a
ae:
	cv = Fn9143(m, aU)
	a = m.M
	if cv != 0 {
		q = cv
		goto s
	}
	e = 32
	f = j
	g = c
	goto a
bt:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ae
aI:
	f4 = m.Env.PyObject_GetAttr(m, q, cw)
	a = m.M
	C = f4
	goto aJ
aK:
	cy = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cy {
		goto af
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cz
	if cz != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
af:
	R = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < R {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = R + 1
	if R == 1073741823 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = R
	if R != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
x:
	f5 = *(*int32)(unsafe.Add(a, uint32(j)))
	aV = f5
	cA = C
	goto N
aD:
	cE = m.Env.PyErr_Occurred(m)
	a = m.M
	if cE == 0 {
		goto ag
	}
	f8 = m.G17
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	ga = m.Env.PyErr_GivenExceptionMatches(m, cE, f9)
	a = m.M
	if ga != 0 {
		goto bu
	}
	e = 34
	f = d
	g = c
	goto a
ag:
	cF = Fn9143(m, aW)
	a = m.M
	if cF != 0 {
		r = cF
		goto K
	}
	e = 34
	f = d
	g = c
	goto a
bu:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ag
aE:
	ge = m.Env.PyObject_GetAttr(m, r, cG)
	a = m.M
	D = ge
	goto aF
aG:
	cI = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cI {
		goto ah
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cJ
	if cJ != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ah:
	cK = Fn9190(m, d, D)
	a = m.M
	if !(0 <= cK) {
		w = 34
		x = d
		y = D
		goto c
	}
	cL = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cL {
		goto ai
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cM
	if cM != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ai:
	if cK == 0 {
		goto bv
	}
	gf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(gf)+87)))
	if gg&8 != 0 {
		goto bw
	}
	H = c
y:
	cS = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cS {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = cS + 1
bx:
	gj = *(*int32)(unsafe.Add(a, uint32(k)+4))
	gk = m.G22
	if gj == gk {
		goto by
	}
	T = k
	I = 0
	cX = b + 68
	cY = -2147483647
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = I
	cZ = Fn9144(m, T, cX, cY)
	a = m.M
	if I == 0 {
		goto z
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < c0 {
		goto z
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = c1
	if c1 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
z:
	c2 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < c2 {
		goto aj
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = c3
	if c3 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aj:
	if cZ == 0 {
		goto bA
	}
	z = d
	A = H
	v = cZ
	goto b
bv:
	c4 = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[120])))
	aZ = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[121])))
	gm = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, gl, aZ, gm)
	a = m.M
	if U == 0 {
		goto bB
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < c5 {
		s = U
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = c5 + 1
	s = U
ak:
	gr = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[123])))
	gs = *(*int32)(unsafe.Add(a, uint32(s)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(gs)+72))
	if c9 == 0 {
		goto bC
	}
	gt = m.T0[c9].(func(*base.Module, int32, int32) int32)(m, s, c8)
	a = m.M
	E = gt
bD:
	if E != 0 {
		goto bE
	}
	w = 38
	x = d
	y = s
	goto c
bw:
	cN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cN {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cN + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aP
	gh = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aw = m.Env.PyObject_VectorcallMethod(m, gi, b+64, int32(-2147483646), int32(0))
	a = m.M
	cO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cO {
		goto al
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cP
	if cP != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
al:
	if aw == 0 {
		e = 36
		f = d
		g = c
		goto a
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cQ {
		H = aw
		goto y
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cR
	if cR != 0 {
		H = aw
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	H = aw
	goto y
by:
	aX = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cT = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < cT {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = cT + 1
bG:
	cU = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < cU {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = cU + 1
bH:
	cV = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cV {
		goto am
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cW
	if cW != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
am:
	T = aX
	I = aY
	cX = b + 64
	cY = 2
	goto bz
bA:
	e = 37
	f = d
	g = H
	goto a
bB:
	c6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c6 == 0 {
		goto an
	}
	gn = m.G17
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	gq = m.Env.PyErr_GivenExceptionMatches(m, c6, gp)
	a = m.M
	if gq != 0 {
		goto bI
	}
	e = 38
	f = d
	g = c
	goto a
an:
	c7 = Fn9143(m, aZ)
	a = m.M
	if c7 != 0 {
		s = c7
		goto ak
	}
	e = 38
	f = d
	g = c
	goto a
bI:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto an
bC:
	gu = m.Env.PyObject_GetAttr(m, s, c8)
	a = m.M
	E = gu
	goto bD
bE:
	da = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < da {
		goto ao
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = db
	if db != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ao:
	dc = Fn9190(m, d, E)
	a = m.M
	if !(0 <= dc) {
		aA = E
		dZ = d
		d0 = 38
		goto H
	}
	dd = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dd {
		goto ap
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = de
	if de != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ap:
	if dc == 0 {
		goto bJ
	}
	gv = m.G12
	if i == gv {
		goto aq
	}
	gw = m.G11
	if i == gw {
		goto aq
	}
	gx = m.G5
	if i != gx {
		goto bK
	}
aq:
	gy = m.G12
	dp = base.B2i32(i == gy)
bL:
	if dp != 0 {
		goto bM
	}
	dq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dq
	gP = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gQ
	dr = 40
	gR = m.G6
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	X = Fn9144(m, gS, b+68, -2147483647)
	a = m.M
	if X == dq {
		e = dr
		f = d
		g = c
		goto a
	}
	Fn9189(m, X)
	a = m.M
	ds = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ds {
		e = dr
		f = d
		g = c
		goto a
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dt
	du = 40
	if dt == 0 {
		ac = du
		ad = d
		ae = X
		goto d
	}
	e = du
	f = d
	g = c
	goto a
bJ:
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gz = m.G25
	if a0 != gz {
		goto bN
	}
	dg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dg {
		F = d
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dg + 1
	F = d
ar:
	gL = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[125])))
	V = m.Env.PyUnicode_Concat(m, gM, F)
	a = m.M
	if V != 0 {
		goto bO
	}
	w = 44
	x = d
	y = F
	goto c
bK:
	df = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= df {
		dp = df
		goto bL
	}
	e = 39
	f = d
	g = c
	goto a
bN:
	gA = m.G24
	if a0 != gA {
		goto bP
	}
	gB = m.G24
	gC = *(*int32)(unsafe.Add(a, uint32(gB)+44))
	gD = m.T0[gC].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	ax = gD
as:
	if ax != 0 {
		F = ax
		goto ar
	}
	e = 44
	f = d
	g = c
	goto a
bP:
	gE = m.G23
	if a0 == gE {
		gF = m.G23
		gG = *(*int32)(unsafe.Add(a, uint32(gF)+44))
		gH = m.T0[gG].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		ax = gH
		goto as
	}
	gI = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[124])))
	gK = m.Env.PyObject_Format(m, d, gJ)
	a = m.M
	ax = gK
	goto as
bO:
	dh = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dh {
		goto at
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = di
	if di != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = V
	gN = m.G13
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	W = Fn9144(m, gO, b+68, -2147483647)
	a = m.M
	dj = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dj {
		goto au
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dk
	if dk != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
au:
	dl = 44
	if W == 0 {
		e = dl
		f = d
		g = c
		goto a
	}
	Fn9189(m, W)
	a = m.M
	dm = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dm {
		e = dl
		f = d
		g = c
		goto a
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dn
	do = 44
	if dn == 0 {
		ac = do
		ad = d
		ae = W
		goto d
	}
	e = do
	f = d
	g = c
	goto a
bM:
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	gT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(gT)+87)))
	if gU&8 == 0 {
		goto bQ
	}
	if 1073741823 < ay {
		J = c
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ay + 1
	J = c
av:
	dz = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[120])))
	a1 = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[123])))
	gY = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, gX, a1, gY)
	a = m.M
	if Y == 0 {
		goto bR
	}
	dA = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dA {
		t = Y
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = dA + 1
	t = Y
aw:
	g2 = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[131])))
	g3 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	dE = *(*int32)(unsafe.Add(a, uint32(g3)+72))
	if dE == 0 {
		goto bS
	}
	g4 = m.T0[dE].(func(*base.Module, int32, int32) int32)(m, t, dD)
	a = m.M
	u = g4
bT:
	if u != 0 {
		goto bU
	}
	az = t
	dT = 42
	a4 = J
	goto aH
bQ:
	if 1073741823 < ay {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ay + 1
bV:
	dv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dv
	gV = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	dw = m.Env.PyObject_VectorcallMethod(m, gW, b+64, int32(-2147483647), dv)
	a = m.M
	dx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dx {
		goto ax
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dy
	if dy != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ax:
	if dw != 0 {
		J = dw
		goto av
	}
	e = 41
	f = d
	g = c
	goto a
A:
	dS = m.G1
	Fn9141(m, dS+17818, 42, dS+2379)
	a = m.M
	aa = 0
	ab = J
	goto M
bR:
	dB = m.Env.PyErr_Occurred(m)
	a = m.M
	if dB == 0 {
		goto bW
	}
	gZ = m.G17
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g1 = m.Env.PyErr_GivenExceptionMatches(m, dB, g0)
	a = m.M
	if g1 == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bW:
	dC = Fn9143(m, a1)
	a = m.M
	if dC == 0 {
		goto A
	}
	t = dC
	goto aw
bS:
	g5 = m.Env.PyObject_GetAttr(m, t, dD)
	a = m.M
	u = g5
	goto bT
bU:
	dF = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dF {
		goto ay
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dG
	if dG != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ay:
	g6 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	g7 = m.G22
	if g6 == g7 {
		goto bX
	}
	Z = u
	K = 0
	dL = b + 68
	dM = -2147483647
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = K
	dN = Fn9144(m, Z, dL, dM)
	a = m.M
	if K == 0 {
		goto B
	}
	dO = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dO {
		goto B
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dP
	if dP != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
B:
	dQ = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dQ {
		goto az
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dR
	if dR != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
az:
	if dN != 0 {
		aa = dN
		ab = J
		goto M
	}
	goto A
bX:
	a2 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	dH = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < dH {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = dH + 1
bZ:
	dI = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < dI {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = dI + 1
b0:
	dJ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dJ {
		goto aA
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dK
	if dK != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aA:
	Z = a2
	K = a3
	dL = b + 64
	dM = 2
	goto bY
}
func Fn9431(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b2, fq, b, fr, bf, bg, b3, fs, ft, G, aS, fu, fv, fw, aT, b4 int32
	var f, bh, b5, b6, fx, fy, U, bi, aU, fz, fA, fB, b7, b8, fC, fD int32
	var H, b9, bj, fE, ca, bk, aV, cb, d, cc, cd, ah, fF, ce, fG, bl int32
	var fH, ai, cf, cg, fI, fJ, fK, ch, bm, A, fL, fM, aW, bn, ci, cj int32
	var ck, cl, aj, cm, V, cn, o, co, cp, cq, cr, cs, ct, fN, fO, fP int32
	var fQ, cu, cv, cw, cx, cy, cz, cA, fR, bo, fS, ak, cB, cC, fT, fU int32
	var fV, cD, p, cE, fW, bp, fX, al, cF, cG, fY, fZ, f0, cH, t, f1 int32
	var f2, bq, br, cI, cJ, cK, cL, W, am, cM, cN, f3, cO, cP, cQ, cR int32
	var cS, f4, f5, f6, aX, bs, cT, cU, cV, cW, cX, cY, cZ, an, f7, f8 int32
	var c0, aY, c1, c2, bt, c3, c4, c5, c6, c7, c8, c, f9, ga, q, c9 int32
	var gb, da, gc, gd, ge, gf, db, gg, gh, dc, gi, dd, de, df, dg, I int32
	var dh, di, gj, gk, bu, bv, dj, dk, gl, aZ, a0, ao, bw, bx, dl, gm int32
	var by, gn, ap, dm, dn, gp, gq, gr, do, J, dp, dq, dr, gs, ds, gt int32
	var dt, gu, gv, bz, bA, gw, gx, gy, gz, du, dv, dw, gA, dx, dy, gB int32
	var gC, e, dz, g, gD, gE, u, dA, gF, gG, a1, bB, dB, dC, dD, dE int32
	var aq, bC, dF, dG, r, dH, dI, bD, gH, gI, gJ, gK, dJ, dK, gL, dL int32
	var dM, dN, dO, gM, gN, B, gO, gP, bE, bF, dP, dQ, dR, dS, bG, dT int32
	var ar, dU, dV, dW, dX, bH, dY, dZ, d0, gQ, gR, d1, d2, d3, gS, gT int32
	var as, at, d4, d5, bI, bJ, d6, d7, a2, K, a3, au, d8, d9, ea, gU int32
	var bK, L, eb, av, ec, ed, a4, v, ee, ef, eg, X, w, x, gV, aw int32
	var eh, ei, ax, ej, ek, bL, el, gW, bM, gX, ay, em, en, gY, gZ, g0 int32
	var eo, y, g1, g2, a5, bN, ep, eq, er, es, az, et, eu, ev, g3, a6 int32
	var ew, ex, ey, ez, g4, eA, eB, g5, bO, g6, aA, eC, eD, g7, g8, g9 int32
	var eE, z, ha, hb, a7, bP, eF, eG, eH, eI, aB, eJ, eK, eL, Y, a8 int32
	var eM, eN, eO, eP, a9, hc, eQ, eR, eS, eT, eU, eV, bQ, eW, ba, aC int32
	var aD, aE, eX, eY, bb, eZ, e0, Z, aa, ab, ac, ad, N, aF, aG, aH int32
	var aI, aJ, e1, e2, e3, bR, bS, bT, bU, bV, bW, bX, bY, aK, aL, aM int32
	var aN, aO, aP, aQ, e4, e5, ae, af, ag, e6, h, i, j, k, l, n int32
	var bc, e7, e8, bZ, b0, b1, e9, O, P, s, Q, R, S, bd, fa, fb int32
	var fc, fd, fe, C, D, T, E, F, ff, fg, fh, fi, fj, fk, fl, fm int32
	var be, fn, fo, fp, aR int32
	var hd int64
	_, _, _ = fw, fB, ge
	b2 = 0
	fq = m.G0
	b = fq - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b2
	fr = m.G1
	hd = *(*int64)(unsafe.Add(a, uint32(fr)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = hd
	if l3 == b2 {
		goto I
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bf < 0 {
		goto c
	}
	if bf == 0 {
		goto I
	}
	switch l2 {
	case 0:
		goto J
	case 1:
		goto aA
	default:
	}
aB:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	aU = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aU + 6600
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aU + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aU + 104795
	fz = m.G13
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	fB = m.Env.PyErr_Format(m, fA, aU+104387, b+16)
	a = m.M
c:
	fp = m.G1
	Fn9234(m, fp+6526, 976, fp+2736)
	a = m.M
	aR = 0
g:
	m.G0 = b + 96
	return aR
e:
	if E == 0 {
		goto l
	}
	ff = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ff {
		goto l
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fg
	if fg != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
l:
	if C == 0 {
		goto m
	}
	fh = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fh {
		goto m
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fi
	if fi != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
m:
	if F == 0 {
		goto n
	}
	fj = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fj {
		goto n
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fk
	if fk != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
n:
	fl = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fl {
		goto K
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fm
	if fm != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
K:
	be = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if be == 0 {
		aR = D
		goto g
	}
	fn = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < fn {
		aR = D
		goto g
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = fo
	if fo != 0 {
		aR = D
		goto g
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
	aR = D
	goto g
b:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bd == 0 {
		goto o
	}
	fa = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fa {
		goto o
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = fb
	if fb != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
o:
	if s == 0 {
		goto p
	}
	fc = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fc {
		goto p
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fd
	if fd != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
p:
	fe = m.G1
	Fn9234(m, fe+6526, S, fe+2736)
	a = m.M
	C = O
	D = 0
	T = P
	E = Q
	F = R
	goto e
q:
	e9 = 0
	O = bZ
	P = b0
	s = e9
	Q = d
	R = e9
	S = b1
	goto b
a:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bc == 0 {
		O = h
		P = i
		s = j
		Q = k
		R = l
		S = n
		goto b
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < e7 {
		O = h
		P = i
		s = j
		Q = k
		R = l
		S = n
		goto b
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = e8
	if e8 != 0 {
		O = h
		P = i
		s = j
		Q = k
		R = l
		S = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
	O = h
	P = i
	s = j
	Q = k
	R = l
	S = n
	goto b
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	fC = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[134])))
	H = Fn9221(m, U, fD)
	a = m.M
	if H != 0 {
		goto aD
	}
	b9 = 0
	Z = U
	aa = f
	ab = b9
	ac = 977
	ad = b9
f:
	N = Z
	aF = aa
	aG = 0
	aH = ab
	aI = ac
	aJ = ad
h:
	e1 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < e1 {
		goto L
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = e2
	if e2 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
L:
	e3 = 0
	bR = e3
	bS = aF
	bT = aG
	bU = aH
	bV = e3
	bW = aI
	bX = aJ
aE:
	if bX == 0 {
		h = bR
		i = bS
		j = bT
		k = bU
		l = bV
		n = bW
		goto a
	}
	aK = bR
	aL = bS
	aM = bT
	aN = bU
	aO = bV
	aP = bW
	aQ = bX
M:
	e4 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < e4 {
		h = aK
		i = aL
		j = aM
		k = aN
		l = aO
		n = aP
		goto a
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = e5
	if e5 != 0 {
		h = aK
		i = aL
		j = aM
		k = aN
		l = aO
		n = aP
		goto a
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	h = aK
	i = aL
	j = aM
	k = aN
	l = aO
	n = aP
	goto a
aF:
	if G == 0 {
		goto c
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < b7 {
		goto c
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = b8
	if b8 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto c
r:
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bh
	b5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b5 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = b5 + 1
aG:
	b6 = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fx
	fy = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[135])))
	U = Fn9220(m, fy, b+72, 1)
	a = m.M
	if U != 0 {
		goto aC
	}
	bi = 0
	h = bi
	i = f
	j = bh
	k = bi
	l = bi
	n = 977
	goto a
I:
	if l2 != 1 {
		goto aB
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l1)))
	b4 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < b4 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = b4 + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aT
	f = aT
	goto r
J:
	fs = m.G1
	ft = Fn9374(m, l3, l1+l2<<2, b+72, b+68, l2, bf, fs+6600)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ft < 0 {
		goto aF
	}
	if l2 != 0 {
		f = G
		goto r
	}
	if G != 0 {
		f = G
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	aS = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aS + 6600
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aS + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aS + 104795
	fu = m.G13
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	fw = m.Env.PyErr_Format(m, fv, aS+104387, b+48)
	a = m.M
	goto c
aA:
	bg = *(*int32)(unsafe.Add(a, uint32(l1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < b3 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = b3 + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bg
	goto J
d:
	e6 = 0
	h = e6
	i = ae
	j = af
	k = d
	l = e6
	n = ag
	goto a
s:
	ae = f
	af = 0
	ag = 980
	goto d
t:
	bY = 0
	aK = bY
	aL = f
	aM = bY
	aN = d
	aO = bY
	aP = 980
	aQ = p
	goto M
aD:
	bj = *(*int32)(unsafe.Add(a, uint32(H)))
	fE = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if fE != 0 {
		bk = bj
		aV = 0
		goto N
	}
	if bj <= 1073741823 {
		goto aJ
	}
	d = H
u:
	cc = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cc {
		goto O
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cd
	if cd != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
O:
	ah = 0
	fF = m.Env.PyObject_IsInstance(m, f, d)
	a = m.M
	switch fF + 1 {
	case 0:
		h = ah
		i = f
		j = ah
		k = d
		l = ah
		n = 979
		goto a
	case 1:
		goto aK
	default:
	}
aL:
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cz
	cA = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[136])))
	bo = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[137])))
	fS = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	ak = m.Env.X_PyDict_GetItem_KnownHash(m, fR, bo, fS)
	a = m.M
	if ak == cz {
		goto aM
	}
	cB = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cB {
		p = ak
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = cB + 1
	p = ak
P:
	cE = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[136])))
	bp = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[138])))
	fX = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	al = m.Env.X_PyDict_GetItem_KnownHash(m, fW, bp, fX)
	a = m.M
	if al == 0 {
		goto aN
	}
	cF = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cF {
		t = al
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = cF + 1
	t = al
Q:
	f1 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	f2 = m.G22
	if f1 == f2 {
		goto aO
	}
	W = 0
	am = t
	cM = b + 76
	cN = -2147483647
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = W
	f3 = Fn9244(m, am, cM, cN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f3
	if W == 0 {
		goto v
	}
	cO = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cO {
		goto v
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cP
	if cP != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
v:
	cQ = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cQ {
		goto R
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cR
	if cR != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
R:
	cS = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if cS == 0 {
		goto t
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	f5 = m.G22
	if f4 == f5 {
		goto aQ
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	cX = f6
	cY = b + 76
	cZ = -2147483646
	an = p
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cX
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cS
	f7 = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f8
	c0 = Fn9244(m, an, cY, cZ)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aY == 0 {
		goto w
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < c1 {
		goto w
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = c2
	if c2 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	bt = *(*int32)(unsafe.Add(a, uint32(b)+84))
	c3 = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < c3 {
		goto S
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = c4
	if c4 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	c5 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < c5 {
		goto T
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = c6
	if c6 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
T:
	if c0 == 0 {
		goto s
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < c7 {
		goto U
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = c8
	if c8 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
U:
	c = c0
aS:
	f9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(f9)+87)))
	if ga&32 == 0 {
		goto aT
	}
	q = m.Env.PyDict_New(m)
	a = m.M
	if q != 0 {
		goto aU
	}
	ae = c
	af = ah
	ag = 983
	goto d
N:
	if 1073741823 < bk {
		d = aV
		goto u
	}
	cb = bk + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cb
	if cb != 0 {
		d = aV
		goto u
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	d = aV
	goto u
aJ:
	ca = bj + 1
	*(*int32)(unsafe.Add(a, uint32(H))) = ca
	bk = ca
	aV = H
	goto N
aK:
	ce = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[136])))
	bl = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[140])))
	fH = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	ai = m.Env.X_PyDict_GetItem_KnownHash(m, fG, bl, fH)
	a = m.M
	if ai == 0 {
		goto aV
	}
	cf = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cf {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = cf + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ai
	A = ai
aX:
	fL = *(*int32)(unsafe.Add(a, uint32(A)+4))
	fM = m.G22
	if fL == fM {
		goto aY
	}
	aj = A
	cm = b + 76
	V = 0
	cn = -2147483647
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = V
	o = Fn9244(m, aj, cm, cn)
	a = m.M
	if V == 0 {
		goto x
	}
	co = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < co {
		goto x
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cp
	if cp != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
x:
	cq = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cq {
		goto V
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cr
	if cr != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
V:
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cs
	if o != 0 {
		goto a0
	}
	ct = cs
a1:
	bZ = ct
	b0 = f
	b1 = 979
	goto q
a0:
	fN = m.G12
	if o == fN {
		goto W
	}
	fO = m.G11
	if o == fO {
		goto W
	}
	fP = m.G5
	if o != fP {
		goto a2
	}
W:
	fQ = m.G12
	cw = base.B2i32(o == fQ)
a3:
	cx = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cx {
		goto X
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cy
	if cy != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
X:
	if cw == 0 {
		c = f
		goto aS
	}
	goto aL
aV:
	cg = m.Env.PyErr_Occurred(m)
	a = m.M
	if cg == 0 {
		goto Y
	}
	fI = m.G17
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	fK = m.Env.PyErr_GivenExceptionMatches(m, cg, fJ)
	a = m.M
	if fK != 0 {
		goto a4
	}
	ch = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ch
	ct = ch
	goto a1
Y:
	bm = Fn9237(m, bl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bm
	if bm != 0 {
		A = bm
		goto aX
	}
	bZ = 0
	b0 = f
	b1 = 979
	goto q
a4:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Y
aY:
	aW = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(A)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < ci {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = ci + 1
a5:
	cj = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < cj {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = cj + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aW
	ck = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ck {
		goto Z
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cl
	if cl != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
Z:
	aj = aW
	cm = b + 72
	V = bn
	cn = 2
	goto aZ
a2:
	cu = 0
	cv = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if cu <= cv {
		cw = cv
		goto a3
	}
	Z = o
	aa = f
	ab = d
	ac = 979
	ad = cu
	goto f
aM:
	cC = m.Env.PyErr_Occurred(m)
	a = m.M
	if cC == 0 {
		goto a7
	}
	fT = m.G17
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	fV = m.Env.PyErr_GivenExceptionMatches(m, cC, fU)
	a = m.M
	if fV == 0 {
		goto s
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a7:
	cD = Fn9237(m, bo)
	a = m.M
	if cD == 0 {
		goto s
	}
	p = cD
	goto P
aN:
	cG = m.Env.PyErr_Occurred(m)
	a = m.M
	if cG == 0 {
		goto a8
	}
	fY = m.G17
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	f0 = m.Env.PyErr_GivenExceptionMatches(m, cG, fZ)
	a = m.M
	if f0 == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a8:
	cH = Fn9237(m, bp)
	a = m.M
	if cH == 0 {
		goto t
	}
	t = cH
	goto Q
aO:
	bq = *(*int32)(unsafe.Add(a, uint32(t)+8))
	br = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cI = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < cI {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = cI + 1
a9:
	cJ = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < cJ {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = cJ + 1
ba:
	cK = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cK {
		goto aa
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cL
	if cL != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aa:
	W = br
	am = bq
	cM = b + 72
	cN = 2
	goto aP
aQ:
	aX = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aX
	bs = *(*int32)(unsafe.Add(a, uint32(p)+8))
	cT = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < cT {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = cT + 1
bb:
	cU = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < cU {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = cU + 1
bc:
	cV = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cV {
		goto ab
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cW
	if cW != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ab:
	cX = aX
	cY = b + 72
	cZ = 3
	an = bs
	goto aR
ac:
	if aE == 0 {
		goto y
	}
	eX = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < eX {
		goto y
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = eY
	if eY != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
y:
	bb = 983
	if aC == 0 {
		N = q
		aF = c
		aG = aD
		aH = d
		aI = bb
		aJ = v
		goto h
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < eZ {
		N = q
		aF = c
		aG = aD
		aH = d
		aI = bb
		aJ = v
		goto h
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = e0
	if e0 != 0 {
		N = q
		aF = c
		aG = aD
		aH = d
		aI = bb
		aJ = v
		goto h
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	N = q
	aF = c
	aG = aD
	aH = d
	aI = bb
	aJ = v
	goto h
i:
	aC = ax
	aD = ba
	aE = aw
	goto ac
z:
	eW = 0
	C = eW
	D = bQ
	T = c
	E = d
	F = eW
	goto e
ad:
	eg = b + 76
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = X
	w = X
	x = X
A:
	gV = Fn9392(m, v, ef, b+92, b+84, b+88, ee)
	a = m.M
	switch gV + 1 {
	case 0:
		aC = w
		aD = X
		aE = x
		goto ac
	case 1:
		goto bd
	default:
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if x == 0 {
		goto B
	}
	eh = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eh {
		goto B
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ei
	if ei != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
B:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if w == 0 {
		goto C
	}
	ej = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ej {
		goto C
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ek
	if ek != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
C:
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bL
	el = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[136])))
	bM = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[141])))
	gX = *(*int32)(unsafe.Add(a, uint32(bM)+12))
	ay = m.Env.X_PyDict_GetItem_KnownHash(m, gW, bM, gX)
	a = m.M
	if ay == bL {
		goto be
	}
	em = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < em {
		y = ay
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = em + 1
	y = ay
ae:
	g1 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	g2 = m.G22
	if g1 == g2 {
		goto bf
	}
	az = y
	et = 0
	eu = -2147483647
	ev = eg
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = et
	g3 = Fn9244(m, az, ev, eu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g3
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if a6 == 0 {
		goto D
	}
	ew = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < ew {
		goto D
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = ex
	if ex != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	ey = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < ey {
		goto af
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = ez
	if ez != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
af:
	g4 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if g4 == 0 {
		goto E
	}
	eA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eA
	eB = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[136])))
	bO = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[141])))
	g6 = *(*int32)(unsafe.Add(a, uint32(bO)+12))
	aA = m.Env.X_PyDict_GetItem_KnownHash(m, g5, bO, g6)
	a = m.M
	if aA == eA {
		goto bh
	}
	eC = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < eC {
		z = aA
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = eC + 1
	z = aA
ag:
	ha = *(*int32)(unsafe.Add(a, uint32(z)+4))
	hb = m.G22
	if ha == hb {
		goto bi
	}
	aB = z
	eJ = 0
	eK = -2147483647
	eL = eg
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eJ
	Y = Fn9244(m, aB, eL, eK)
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if a8 == 0 {
		goto F
	}
	eM = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < eM {
		goto F
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = eN
	if eN != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
F:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	eO = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < eO {
		goto ah
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = eP
	if eP != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
ah:
	if Y != 0 {
		goto bk
	}
E:
	ba = 0
	goto i
ai:
	v = I
	ee = dg
	ef = 0
	goto ad
aT:
	dl = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[136])))
	by = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[142])))
	gn = *(*int32)(unsafe.Add(a, uint32(by)+12))
	ap = m.Env.X_PyDict_GetItem_KnownHash(m, gm, by, gn)
	a = m.M
	if ap == 0 {
		goto bl
	}
	dm = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dm {
		J = ap
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = dm + 1
	J = ap
aj:
	dp = m.Env.PyObject_IsInstance(m, c, J)
	a = m.M
	if dp != -1 {
		goto bm
	}
	Z = J
	aa = c
	ab = d
	ac = 984
	ad = 0
	goto f
aU:
	c9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c9
	gb = m.G5
	if c == gb {
		da = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = da + 14935
		gc = m.G4
		gd = *(*int32)(unsafe.Add(a, uint32(gc)))
		ge = m.Env.PyErr_Format(m, gd, da+104551, b)
		a = m.M
		gf = m.G5
		Z = q
		aa = gf
		ab = d
		ac = 983
		ad = c9
		goto f
	}
	db = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gg = m.G10
	gh = m.G1
	if db == gg {
		goto bn
	}
	dc = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[143])))
	gi = m.G38
	if db != gi {
		goto bo
	}
bn:
	dd = m.Env.PyDict_Size(m, c)
	a = m.M
	de = *(*int32)(unsafe.Add(a, uint32(c)))
	if de <= 1073741823 {
		goto bp
	}
	ao = c
	bw = 1
	bx = dd
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ao
	if ao != 0 {
		v = ao
		ee = bw
		ef = bx
		goto ad
	}
	Z = q
	aa = c
	ab = d
	ac = 983
	ad = 0
	goto f
bo:
	if dc == 0 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	dg = 0
	I = m.Env.PyObject_VectorcallMethod(m, dc, b+72, int32(-2147483647), dg)
	a = m.M
	if I != 0 {
		goto br
	}
	dh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dh
	Z = q
	aa = c
	ab = d
	ac = 983
	ad = dh
	goto f
bp:
	df = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = de + df
	ao = c
	bw = df
	bx = dd
	goto ak
j:
	ao = aZ
	bw = 0
	bx = a0
	goto ak
bq:
	gl = m.Env.PyObject_GetIter(m, c)
	a = m.M
	aZ = gl
	a0 = 0
	goto j
br:
	di = *(*int32)(unsafe.Add(a, uint32(I)+4))
	gj = m.G32
	if di == gj {
		goto ai
	}
	gk = m.G37
	if di == gk {
		goto ai
	}
	bu = m.Env.PyObject_GetIter(m, I)
	a = m.M
	bv = 0
	dj = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dj {
		aZ = bu
		a0 = bv
		goto j
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dk
	if dk != 0 {
		aZ = bu
		a0 = bv
		goto j
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	aZ = bu
	a0 = bv
	goto j
al:
	ae = c
	af = ah
	ag = 984
	goto d
bl:
	dn = m.Env.PyErr_Occurred(m)
	a = m.M
	if dn == 0 {
		goto bs
	}
	gp = m.G17
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	gr = m.Env.PyErr_GivenExceptionMatches(m, dn, gq)
	a = m.M
	if gr == 0 {
		goto al
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bs:
	do = Fn9237(m, by)
	a = m.M
	if do == 0 {
		goto al
	}
	J = do
	goto aj
bm:
	dq = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dq {
		goto am
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dr
	if dr != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
am:
	if dp == 0 {
		goto bt
	}
	gs = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[144])))
	gt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(gt)+72))
	if dt == 0 {
		goto bu
	}
	gu = m.T0[dt].(func(*base.Module, int32, int32) int32)(m, c, ds)
	a = m.M
	bz = gu
bv:
	if bz != 0 {
		bQ = bz
		goto z
	}
	ae = c
	af = 0
	ag = 985
	goto d
bt:
	bA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gw = *(*int32)(unsafe.Add(a, uint32(bA)+84))
	gx = m.G23
	if bA == gx {
		goto G
	}
	if gw&16777216 != 0 {
		goto G
	}
	gy = m.G23
	gz = m.Env.PyType_IsSubtype(m, bA, gy)
	a = m.M
	if gz != 0 {
		goto G
	}
	du = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(du)+84))
	if dv&268435456 == 0 {
		goto bw
	}
G:
	dw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dw {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dw + 1
bx:
	C = 0
	D = c
	T = c
	E = d
	F = 0
	goto e
bu:
	gv = m.Env.PyObject_GetAttr(m, c, ds)
	a = m.M
	bz = gv
	goto bv
bw:
	if dv&100663296 == 0 {
		goto by
	}
	gA = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[145])))
	dy = *(*int32)(unsafe.Add(a, uint32(du)+72))
	if dy == 0 {
		goto bz
	}
	gB = m.T0[dy].(func(*base.Module, int32, int32) int32)(m, c, dx)
	a = m.M
	e = gB
bA:
	dz = 0
	if e != 0 {
		goto bB
	}
	ae = c
	af = dz
	ag = 989
	goto d
an:
	dZ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dZ {
		goto ao
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = d0
	if d0 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ao:
	if dY == 0 {
		goto bC
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gR = m.G32
	if gQ != gR {
		goto bD
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < d1 {
		L = g
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = d1 + 1
	L = g
ap:
	eb = 0
	av = Fn9264(m, e, L, eb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = av
	if av != 0 {
		goto bE
	}
	aK = e
	aL = c
	aM = eb
	aN = d
	aO = g
	aP = 991
	aQ = L
	goto M
by:
	gL = m.G5
	if c != gL {
		goto bF
	}
	dL = m.G5
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < dM {
		bH = dL
		goto bG
	}
	dN = m.G5
	*(*int32)(unsafe.Add(a, uint32(dN))) = dM + 1
	bH = dN
bG:
	C = 0
	D = bH
	T = bH
	E = d
	F = 0
	goto e
bz:
	gC = m.Env.PyObject_GetAttr(m, c, dx)
	a = m.M
	e = gC
	goto bA
bB:
	g = Fn9432(m, c)
	a = m.M
	if g == 0 {
		h = e
		i = c
		j = dz
		k = d
		l = 0
		n = 990
		goto a
	}
	gD = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[146])))
	u = Fn9222(m, gE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = u
	dA = 991
	if u == 0 {
		O = e
		P = c
		s = 0
		Q = d
		R = g
		S = dA
		goto b
	}
	gF = *(*int32)(unsafe.Add(a, uint32(u)+4))
	gG = m.G22
	if gF == gG {
		goto bH
	}
	aq = u
	bC = 0
	dF = b + 76
	dG = -2147483647
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bC
	r = Fn9244(m, aq, dF, dG)
	a = m.M
	Fn9202(m, bC)
	a = m.M
	dH = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dH {
		goto aq
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dI
	if dI != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aq:
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bD
	if r == bD {
		O = e
		P = c
		s = bD
		Q = d
		R = g
		S = dA
		goto b
	}
	gH = m.G12
	if r == gH {
		goto ar
	}
	gI = m.G11
	if r == gI {
		goto ar
	}
	gJ = m.G5
	if r != gJ {
		goto bJ
	}
ar:
	gK = m.G12
	dY = base.B2i32(r == gK)
	goto an
bH:
	a1 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(u)+12))
	dB = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < dB {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = dB + 1
bK:
	dC = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < dC {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = dC + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a1
	dD = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dD {
		goto as
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dE
	if dE != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
as:
	aq = a1
	bC = bB
	dF = b + 72
	dG = 2
	goto bI
bJ:
	dJ = 0
	dK = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if dJ <= dK {
		dY = dK
		goto an
	}
	bR = e
	bS = c
	bT = dJ
	bU = d
	bV = g
	bW = 991
	bX = r
	goto aE
bF:
	dO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dO
	gM = m.G1
	gN = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[138])))
	B = Fn9222(m, gN)
	a = m.M
	if B == 0 {
		bZ = dO
		b0 = c
		b1 = 995
		goto q
	}
	gO = *(*int32)(unsafe.Add(a, uint32(B)+4))
	gP = m.G22
	if gO == gP {
		goto bM
	}
	bG = 0
	dT = b + 76
	ar = B
	dU = -2147483647
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bG
	dV = Fn9244(m, ar, dT, dU)
	a = m.M
	Fn9202(m, bG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	dW = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dW {
		goto at
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dX
	if dX != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
at:
	if dV != 0 {
		bQ = dV
		goto z
	}
	ae = c
	af = 0
	ag = 995
	goto d
bM:
	bE = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(B)+12))
	dP = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < dP {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = dP + 1
bO:
	dQ = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < dQ {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = dQ + 1
bP:
	dR = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dR {
		goto au
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dS
	if dS != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
au:
	bG = bF
	dT = b + 72
	ar = bE
	dU = 2
	goto bN
k:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	C = e
	D = a4
	T = c
	E = d
	F = g
	goto e
av:
	h = e
	i = c
	j = 0
	k = d
	l = g
	n = 991
	goto a
bC:
	d3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < d3 {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = d3 + 1
bQ:
	gS = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gT = m.G22
	if gS == gT {
		goto bR
	}
	a2 = b + 76
	K = e
	a3 = -2147483647
	au = 0
H:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = au
	d8 = Fn9244(m, K, a2, a3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d8
	Fn9202(m, au)
	a = m.M
	d9 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < d9 {
		bK = d8
		goto bS
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ea
	if ea != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
bT:
	gU = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bK = gU
bS:
	if bK != 0 {
		a4 = bK
		goto k
	}
	goto av
bD:
	d2 = m.Env.PySequence_Tuple(m, g)
	a = m.M
	if d2 != 0 {
		L = d2
		goto ap
	}
	goto av
bR:
	as = *(*int32)(unsafe.Add(a, uint32(e)+8))
	at = *(*int32)(unsafe.Add(a, uint32(e)+12))
	d4 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < d4 {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = d4 + 1
bU:
	d5 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < d5 {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = d5 + 1
bV:
	bI = 2
	bJ = b + 72
	d6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < d6 {
		a2 = bJ
		K = as
		a3 = bI
		au = at
		goto H
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = d7
	if d7 != 0 {
		a2 = bJ
		K = as
		a3 = bI
		au = at
		goto H
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	a2 = bJ
	K = as
	a3 = bI
	au = at
	goto H
bE:
	ec = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ec {
		a4 = av
		goto k
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ed
	if ed != 0 {
		a4 = av
		goto k
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	a4 = av
	goto k
bd:
	eU = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eU {
		goto aw
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eV
	if eV != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aw:
	Fn9202(m, x)
	a = m.M
	Fn9202(m, w)
	a = m.M
	bQ = q
	goto z
be:
	en = m.Env.PyErr_Occurred(m)
	a = m.M
	if en == 0 {
		goto bW
	}
	gY = m.G17
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	g0 = m.Env.PyErr_GivenExceptionMatches(m, en, gZ)
	a = m.M
	if g0 == 0 {
		ba = X
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bW:
	eo = Fn9237(m, bM)
	a = m.M
	if eo == 0 {
		ba = X
		goto i
	}
	y = eo
	goto ae
bf:
	a5 = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a5
	bN = *(*int32)(unsafe.Add(a, uint32(y)+8))
	ep = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < ep {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = ep + 1
bX:
	eq = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < eq {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = eq + 1
bY:
	er = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < er {
		goto ax
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = es
	if es != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ax:
	az = bN
	et = a5
	eu = 2
	ev = b + 72
	goto bg
bk:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	hc = m.Env.PyDict_SetItem(m, q, a9, Y)
	a = m.M
	if hc == 0 {
		goto bZ
	}
	ba = Y
	goto i
bh:
	eD = m.Env.PyErr_Occurred(m)
	a = m.M
	if eD == 0 {
		goto b0
	}
	g7 = m.G17
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	g9 = m.Env.PyErr_GivenExceptionMatches(m, eD, g8)
	a = m.M
	if g9 == 0 {
		goto E
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b0:
	eE = Fn9237(m, bO)
	a = m.M
	if eE == 0 {
		goto E
	}
	z = eE
	goto ag
bi:
	a7 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a7
	bP = *(*int32)(unsafe.Add(a, uint32(z)+8))
	eF = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < eF {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = eF + 1
b1:
	eG = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < eG {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = eG + 1
b2:
	eH = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eH {
		goto ay
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eI
	if eI != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ay:
	aB = bP
	eJ = a7
	eK = 2
	eL = b + 72
	goto bj
bZ:
	eQ = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < eQ {
		goto az
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = eR
	if eR != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
az:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	eS = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < eS {
		w = ax
		x = aw
		goto A
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = eT
	if eT != 0 {
		w = ax
		x = aw
		goto A
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	w = ax
	x = aw
	goto A
}
