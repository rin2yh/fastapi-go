//go:build !arm64 && !amd64

package p64

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p63"
	"unsafe"
)

func Fn1133(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cj, gO, b, gP, bC, bD, ck, bE, gQ, gR, E, a5, gS, gT, gU, a6 int32
	var cl, e, cm, cn, gV, bF, gW, ah, co, a7, gX, gY, gZ, cp, cq, cr int32
	var g0, g1, g2, cs, v, g3, g4, bG, bH, ct, cu, cv, cw, cx, ai, S int32
	var cy, cz, d, cA, cB, cC, cD, g5, g6, g7, g8, cE, cF, cG, cH, a8 int32
	var F, cI, g9, bI, ha, aj, cJ, cK, hb, hc, hd, cL, G, cM, cN, cO int32
	var cP, cQ, cR, cS, he, bJ, hf, ak, cT, cU, hg, hh, hi, cV, w, hj int32
	var hk, bK, bL, cW, cX, cY, cZ, al, c0, T, c1, i, c2, c3, c4, c5 int32
	var c6, hl, hm, c7, c8, a9, c9, hn, da, bM, db, dc, am, ho, hp, hq int32
	var hr, bN, dd, de, df, hs, ht, hu, ba, dg, bO, dh, bP, di, dj, an int32
	var ao, dk, dl, o, dm, dn, hv, bQ, H, ap, do, hw, hx, dp, dq, dr int32
	var ds, dt, s, l, du, dv, hy, hz, dw, bb, dx, hA, hB, hC, hD, dy int32
	var bc, dz, dA, dB, dC, dD, hE, dE, dF, hF, hG, hH, dG, bR, bS, dH int32
	var c, f, hI, hJ, hK, hL, dI, dJ, bT, I, dK, hM, bU, hN, aq, dL int32
	var dM, hO, hP, hQ, dN, J, dO, dP, dQ, dR, dS, dT, hR, hS, z, hT int32
	var dU, hU, dV, hV, hW, r, dW, dX, dY, hX, U, dZ, hY, hZ, A, d0 int32
	var d1, d2, h0, h1, d3, h2, h3, h4, h5, h6, h7, bV, bW, d4, d5, d6 int32
	var d7, d8, bX, d9, ar, as, ea, eb, ec, ed, bd, ee, ef, eg, eh, h8 int32
	var bY, h9, at, ei, ej, ia, ib, ic, ek, x, id, ie, bZ, b0, el, em int32
	var en, eo, au, V, ep, eq, j, er, es, et, eu, ev, ig, ih, ew, ex int32
	var be, ey, ii, ez, b1, eA, eB, av, ij, ik, il, im, b2, eC, eD, eE int32
	var in, io, ip, bf, eF, b3, eG, eH, b4, eI, aw, ax, eJ, eK, p, eL int32
	var eM, iq, b5, K, ay, ir, is, eN, eO, eP, eQ, eR, eS, eT, eU, eV int32
	var g, h, eW, eX, eY, eZ, it, iu, e0, bg, e1, iv, iw, ix, iy, e2 int32
	var bh, e3, e4, iz, iA, iB, iC, e5, e6, b6, L, e7, iD, b7, iE, az int32
	var e8, e9, iF, iG, iH, fa, N, fb, fc, fd, fe, ff, fg, fh, iI, b8 int32
	var iJ, aA, fi, fj, iK, iL, iM, fk, y, iN, iO, b9, ca, fl, fm, fn int32
	var fo, W, aB, fp, fq, k, fr, fs, ft, fu, fv, iP, iQ, fw, fx, bi int32
	var fy, iR, fz, cb, fA, fB, aC, iS, iT, iU, iV, fC, fD, fE, iW, iX int32
	var iY, bj, fF, cc, fG, fH, cd, fI, aD, aE, fJ, fK, q, fL, fM, iZ int32
	var ce, O, aF, fN, i0, i1, fO, fP, fQ, fR, fS, t, n, fT, fU, fV int32
	var fW, i2, i3, fX, bk, fY, i4, i5, i6, i7, fZ, bl, f0, f1, f2, f3 int32
	var f4, i8, f5, f6, i9, ja, jb, bm, f7, f8, f9, ga, cf, u, P, bn int32
	var gb, gc, cg, gd, ge, gf, jc, gg, gh, jd, je, jf, ch, ci, B, C int32
	var D, gi, gj, gk, gl, gm, gn, gp, gq, gr, gs, gt, gu, Q, aG, aH int32
	var aI, aJ, aK, aL, gv, gw, X, Y, Z, aa, ab, ac, bo, bp, bq, br int32
	var bs, bt, gx, gy, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, gz, gA int32
	var aW, aX, aY, aZ, a0, a1, a2, a3, gB, gC, bu, bv, bw, gD, ad, ae int32
	var af, gE, bx, by, ag, gF, gG, gH, gI, bz, bA, gJ, gK, R, bB, gL int32
	var gM, gN, a4 int32
	var jg int64
	_, _, _, _, _, _, _, _, _, _, _, _ = gU, gZ, hr, hu, hH, h5, im, ip, iV, iY, jb, jf
	cj = 0
	gO = m.G0
	b = gO - 224
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = cj
	gP = m.G1
	jg = *(*int64)(unsafe.Add(a, uint32(gP)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = jg
	if l3 == cj {
		goto J
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bC < 0 {
		goto b
	}
	if bC == 0 {
		goto J
	}
	switch l2 {
	case 0:
		goto K
	case 1:
		goto bc
	default:
	}
bd:
	*(*int32)(unsafe.Add(a, uint32(b+176))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 1
	a7 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = a7 + 50675
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = a7 + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = a7 + 107070
	gX = m.G16
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	gZ = m.Env.PyErr_Format(m, gY, a7+106450, b+160)
	a = m.M
b:
	gN = m.G1
	Fn780(m, gN+50648, 2337, gN+2244)
	a = m.M
	a4 = 0
i:
	m.G0 = b + 224
	return a4
j:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if bB == 0 {
		a4 = R
		goto i
	}
	gL = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < gL {
		a4 = R
		goto i
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = gM
	if gM != 0 {
		a4 = R
		goto i
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
	a4 = R
	goto i
L:
	gJ = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < gJ {
		R = bz
		goto j
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = gK
	if gK != 0 {
		R = bz
		goto j
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
	R = bz
	goto j
r:
	gF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gF {
		goto M
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gG
	if gG != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
M:
	if ag == 0 {
		goto s
	}
	gH = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < gH {
		goto s
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = gI
	if gI != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
s:
	if by == 0 {
		R = bx
		goto j
	}
	bz = bx
	bA = by
	goto L
c:
	gE = m.G1
	Fn780(m, gE+50648, ae, gE+2244)
	a = m.M
	bx = 0
	by = ad
	ag = af
	goto r
k:
	gD = m.G1
	Fn780(m, gD+50648, bw, gD+2244)
	a = m.M
	bx = 0
	by = bu
	ag = bv
	goto r
t:
	gB = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < gB {
		bu = a0
		bv = a1
		bw = a2
		goto k
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = gC
	if gC != 0 {
		bu = a0
		bv = a1
		bw = a2
		goto k
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
	bu = a0
	bv = a1
	bw = a2
	goto k
l:
	if aZ == 0 {
		bu = aW
		bv = aX
		bw = aY
		goto k
	}
	a0 = aW
	a1 = aX
	a2 = aY
	a3 = aZ
	goto t
u:
	gz = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < gz {
		aW = aR
		aX = aT
		aY = aU
		aZ = aV
		goto l
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = gA
	if gA != 0 {
		aW = aR
		aX = aT
		aY = aU
		aZ = aV
		goto l
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	aW = aR
	aX = aT
	aY = aU
	aZ = aV
	goto l
m:
	if aN == 0 {
		aW = aM
		aX = aO
		aY = aP
		aZ = aQ
		goto l
	}
	aR = aM
	aS = aN
	aT = aO
	aU = aP
	aV = aQ
	goto u
N:
	gx = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < gx {
		aM = bo
		aN = bp
		aO = bq
		aP = bs
		aQ = bt
		goto m
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = gy
	if gy != 0 {
		aM = bo
		aN = bp
		aO = bq
		aP = bs
		aQ = bt
		goto m
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
	aM = bo
	aN = bp
	aO = bq
	aP = bs
	aQ = bt
	goto m
f:
	if aa == 0 {
		aM = X
		aN = Y
		aO = Z
		aP = ab
		aQ = ac
		goto m
	}
	bo = X
	bp = Y
	bq = Z
	br = aa
	bs = ab
	bt = ac
	goto N
g:
	gv = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < gv {
		goto O
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = gw
	if gw != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
O:
	X = aI
	Y = aG
	Z = aJ
	aa = aH
	ab = aK
	ac = aL
	goto f
P:
	gu = 0
	Q = gp
	aG = gq
	aH = gu
	aI = gr
	aJ = gs
	aK = gt
	aL = gu
	goto g
Q:
	Q = gi
	aG = 0
	aH = gj
	aI = gk
	aJ = gl
	aK = gm
	aL = gn
	goto g
R:
	aR = c
	aS = I
	aT = f
	aU = 2350
	aV = 0
	goto u
a:
	ad = B
	ae = C
	af = D
	goto c
v:
	B = c
	C = 2353
	D = f
	goto a
w:
	gp = j
	gq = ch
	gr = c
	gs = f
	gt = ci
	goto P
S:
	ge = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ge {
		goto T
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = gf
	if gf != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
T:
	jc = Fn1035(m)
	a = m.M
	if jc != 0 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = gd
	gg = m.G1
	if K != 0 {
		goto bf
	}
	gh = 29262
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gg + gh
	jd = m.G34
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	jf = m.Env.PyErr_Format(m, je, gg+55352, b+80)
	a = m.M
be:
	X = c
	Y = 0
	Z = f
	aa = K
	ab = 2353
	ac = 0
	goto f
x:
	ad = g
	ae = cg
	af = h
	goto c
U:
	cg = 2354
	goto x
d:
	bn = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if bn != 0 {
		goto bh
	}
	ad = u
	ae = 2358
	af = P
	goto c
V:
	u = g
	P = h
	goto d
W:
	cg = 2355
	goto x
X:
	cf = 0
	Q = f7
	aG = cf
	aH = cf
	aI = f8
	aJ = f9
	aK = ga
	aL = cf
	goto g
e:
	hI = m.G26
	if c == hI {
		goto Y
	}
	hJ = m.G14
	if c == hJ {
		goto Y
	}
	hK = m.G5
	if c != hK {
		goto bi
	}
Y:
	hL = m.G26
	dJ = base.B2i32(c == hL)
bj:
	if dJ == 0 {
		goto Z
	}
	bT = 0
	I = Fn948(m, c, bT, bT)
	a = m.M
	if I == bT {
		goto aa
	}
	dK = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[1])))
	bU = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[3])))
	hN = *(*int32)(unsafe.Add(a, uint32(bU)+12))
	aq = m.Env.X_PyDict_GetItem_KnownHash(m, hM, bU, hN)
	a = m.M
	if aq == 0 {
		goto bk
	}
	dL = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dL {
		J = aq
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = dL + 1
	J = aq
ab:
	dO = 0
	dP = m.Env.PySequence_Contains(m, J, I)
	a = m.M
	if dO <= dP {
		goto bl
	}
	Q = J
	aG = I
	aH = 0
	aI = c
	aJ = f
	aK = 2350
	aL = dO
	goto g
ac:
	c = e
	f = 0
	goto e
ad:
	ad = e
	ae = 2347
	af = dH
	goto c
ae:
	if cH == 0 {
		goto ac
	}
	a8 = 0
	F = Fn948(m, e, a8, a8)
	a = m.M
	if F == a8 {
		dH = a8
		goto ad
	}
	cI = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[1])))
	bI = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[4])))
	ha = *(*int32)(unsafe.Add(a, uint32(bI)+12))
	aj = m.Env.X_PyDict_GetItem_KnownHash(m, g9, bI, ha)
	a = m.M
	if aj == 0 {
		goto bm
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cJ {
		G = aj
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = cJ + 1
	G = aj
af:
	cM = 0
	cN = m.Env.PySequence_Contains(m, G, F)
	a = m.M
	if cM <= cN {
		goto bn
	}
	gp = F
	gq = G
	gr = e
	gs = cM
	gt = 2347
	goto P
y:
	cG = m.G1
	Fn780(m, cG+50648, 2346, cG+2244)
	a = m.M
	bz = 0
	bA = e
	goto L
z:
	g3 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	g4 = m.G32
	if g3 == g4 {
		goto bo
	}
	cx = b + 220
	ai = v
	S = 0
	cy = -2147483648
bp:
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = cz
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = S
	d = Fn772(m, ai, cx, cy)
	a = m.M
	if S == cz {
		goto A
	}
	cA = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cA {
		goto A
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cB
	if cB != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
A:
	cC = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cC {
		goto ag
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cD
	if cD != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
ag:
	if d == 0 {
		goto y
	}
	g5 = m.G26
	if e == g5 {
		goto ah
	}
	g6 = m.G14
	if e == g6 {
		goto ah
	}
	g7 = m.G5
	if e != g7 {
		goto bq
	}
ah:
	g8 = m.G26
	cH = base.B2i32(e == g8)
	goto ae
br:
	cr = m.Env.PyErr_Occurred(m)
	a = m.M
	if cr == 0 {
		goto bs
	}
	g0 = m.G20
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	g2 = m.Env.PyErr_GivenExceptionMatches(m, cr, g1)
	a = m.M
	if g2 == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bs:
	cs = Fn783(m, bF)
	a = m.M
	if cs == 0 {
		goto y
	}
	v = cs
	goto z
bt:
	if E == 0 {
		goto b
	}
	cp = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cp {
		goto b
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cq
	if cq != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto b
B:
	cm = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cm {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cm + 1
bu:
	cn = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[1])))
	bF = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[2])))
	gW = *(*int32)(unsafe.Add(a, uint32(bF)+12))
	ah = m.Env.X_PyDict_GetItem_KnownHash(m, gV, bF, gW)
	a = m.M
	if ah == 0 {
		goto br
	}
	co = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < co {
		v = ah
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = co + 1
	v = ah
	goto z
J:
	if l2 != 1 {
		goto bd
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	cl = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < cl {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = cl + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = a6
	e = a6
	goto B
K:
	bE = 0
	gQ = m.G1
	gR = Fn927(m, l3, l1+l2<<2, b+216, bE, b+212, l2, bC, gQ+50675, bE)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if gR < bE {
		goto bt
	}
	if l2 != 0 {
		e = E
		goto B
	}
	if E != 0 {
		e = E
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b+208))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 1
	a5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = a5 + 50675
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = a5 + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = a5 + 107070
	gS = m.G16
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	gU = m.Env.PyErr_Format(m, gT, a5+106450, b+192)
	a = m.M
	goto b
bc:
	bD = *(*int32)(unsafe.Add(a, uint32(l1)))
	ck = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < ck {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = ck + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bD
	goto K
bo:
	bG = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(v)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < ct {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = ct + 1
bx:
	cu = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < cu {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = cu + 1
by:
	cv = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cv {
		goto ai
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cw
	if cw != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ai:
	cx = b + 216
	ai = bG
	S = bH
	cy = 1
	goto bp
bq:
	cE = 0
	cF = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if cE <= cF {
		cH = cF
		goto ae
	}
	dH = cE
	goto ad
aj:
	f7 = F
	f8 = e
	f9 = 0
	ga = 2347
	goto X
bm:
	cK = m.Env.PyErr_Occurred(m)
	a = m.M
	if cK == 0 {
		goto bz
	}
	hb = m.G20
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	hd = m.Env.PyErr_GivenExceptionMatches(m, cK, hc)
	a = m.M
	if hd == 0 {
		goto aj
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bz:
	cL = Fn783(m, bI)
	a = m.M
	if cL == 0 {
		goto aj
	}
	G = cL
	goto af
bn:
	cO = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cO {
		goto ak
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cP
	if cP != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ak:
	cQ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cQ {
		goto al
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cR
	if cR != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
al:
	if cN != 1 {
		goto ac
	}
	cS = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[1])))
	bJ = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[5])))
	hf = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	ak = m.Env.X_PyDict_GetItem_KnownHash(m, he, bJ, hf)
	a = m.M
	if ak == 0 {
		goto bA
	}
	cT = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cT {
		w = ak
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = cT + 1
	w = ak
am:
	hj = *(*int32)(unsafe.Add(a, uint32(w)+4))
	hk = m.G32
	if hj == hk {
		goto bB
	}
	al = w
	c0 = b + 220
	T = 0
	c1 = -2147483647
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = T
	i = Fn772(m, al, c0, c1)
	a = m.M
	if T == 0 {
		goto C
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < c2 {
		goto C
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = c3
	if c3 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
C:
	c4 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < c4 {
		goto an
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = c5
	if c5 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
an:
	if i == 0 {
		goto D
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	hl = m.G13
	if c6 == hl {
		goto bD
	}
	hm = m.G11
	if c6 != hm {
		goto bE
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if c7 != 2 {
		am = c7
		goto ao
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	c9 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < c9 {
		da = c8
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = c9 + 1
	hn = *(*int32)(unsafe.Add(a, uint32(i)+12))
	da = hn
bF:
	bM = *(*int32)(unsafe.Add(a, uint32(da)+4))
	db = *(*int32)(unsafe.Add(a, uint32(bM)))
	if db <= 1073741823 {
		bP = bM
		di = db
		dj = a9
		goto ap
	}
	an = bM
	ao = a9
aq:
	dk = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dk {
		s = an
		l = ao
		goto n
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dl
	if dl == 0 {
		dr = an
		ds = i
		dt = ao
		goto ar
	}
	s = an
	l = ao
n:
	du = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < du {
		goto as
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dv
	if dv != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
as:
	hy = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hz = m.G11
	if hy != hz {
		goto bG
	}
	dw = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bb = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dw <= bb {
		goto at
	}
	if bb <= dw>>1 {
		goto at
	}
	dx = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dx {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = dx + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bb + 1
	hA = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(hA+bb<<2))) = l
	c = s
	f = l
	goto e
D:
	ad = e
	ae = 2348
	af = 0
	goto c
bA:
	cU = m.Env.PyErr_Occurred(m)
	a = m.M
	if cU == 0 {
		goto bI
	}
	hg = m.G20
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	hi = m.Env.PyErr_GivenExceptionMatches(m, cU, hh)
	a = m.M
	if hi == 0 {
		goto D
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bI:
	cV = Fn783(m, bJ)
	a = m.M
	if cV == 0 {
		goto D
	}
	w = cV
	goto am
bB:
	bK = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(w)+12))
	cW = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < cW {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = cW + 1
bJ:
	cX = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < cX {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = cX + 1
bK:
	cY = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cY {
		goto au
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cZ
	if cZ != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
au:
	al = bK
	c0 = b + 216
	T = bL
	c1 = 2
	goto bC
E:
	aR = e
	aS = i
	aT = bR
	aU = bS
	aV = 0
	goto u
av:
	dC = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dC {
		goto aw
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dD
	if dD != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aw:
	hE = Fn1035(m)
	a = m.M
	if hE != 0 {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dB
	dE = m.G1
	if H != 0 {
		goto bM
	}
	dF = 29262
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dE + dF
	hF = m.G34
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	hH = m.Env.PyErr_Format(m, hG, dE+55352, b+144)
	a = m.M
bL:
	dG = 0
	X = e
	Y = dG
	Z = 0
	aa = H
	ab = 2348
	ac = dG
	goto f
ar:
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
	s = dr
	l = dt
	goto n
bO:
	dm = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dm {
		goto ax
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dn
	if dn != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ax:
	hv = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(hv)+112))
	H = m.T0[bQ].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if H != 0 {
		goto bP
	}
	dB = 0
	goto av
ay:
	bR = 0
	bS = 2348
	goto E
bE:
	o = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if o != 0 {
		goto bO
	}
	goto ay
ap:
	*(*int32)(unsafe.Add(a, uint32(bP))) = di + 1
	an = bP
	ao = dj
	goto aq
bQ:
	ba = *(*int32)(unsafe.Add(a, uint32(i)+16))
	dg = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < dg {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = dg + 1
bR:
	bO = *(*int32)(unsafe.Add(a, uint32(i)+20))
	dh = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741824 <= dh {
		an = bO
		ao = ba
		goto aq
	}
	bP = bO
	di = dh
	dj = ba
	goto ap
ao:
	if am < 3 {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 2
	ho = m.G1
	hp = m.G34
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	hr = m.Env.PyErr_Format(m, hq, ho+106534, b+112)
	a = m.M
	goto ay
bD:
	dc = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if dc == 2 {
		goto bQ
	}
	am = dc
	goto ao
bS:
	bN = 0
	dd = 2348
	if am < bN {
		bR = bN
		bS = dd
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = am
	de = m.G1
	if am == 1 {
		goto bT
	}
	df = 29262
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = de + df
	hs = m.G34
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	hu = m.Env.PyErr_Format(m, ht, de+55352, b+128)
	a = m.M
	bR = bN
	bS = dd
	goto E
bT:
	df = 107070
	goto bU
bP:
	ap = m.T0[bQ].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if ap == 0 {
		dB = 1
		goto av
	}
	do = 0
	hw = m.T0[bQ].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	hx = Fn1038(m, hw, 2)
	a = m.M
	if !(do <= hx) {
		gi = ap
		gj = H
		gk = e
		gl = do
		gm = 2348
		gn = o
		goto Q
	}
	dp = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dp {
		s = ap
		l = H
		goto n
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dq
	if dq != 0 {
		s = ap
		l = H
		goto n
	}
	dr = ap
	ds = o
	dt = H
	goto ar
az:
	B = s
	C = 2349
	D = l
	goto a
bG:
	hC = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = d
	dy = 0
	bc = m.Env.PyObject_VectorcallMethod(m, hD, b+216, int32(-2147483646), dy)
	a = m.M
	if bc == dy {
		goto az
	}
	dz = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < dz {
		c = s
		f = l
		goto e
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = dA
	if dA != 0 {
		c = s
		f = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
	c = s
	f = l
	goto e
at:
	hB = m.Env.PyList_Append(m, d, l)
	a = m.M
	if 0 <= hB {
		c = s
		f = l
		goto e
	}
	goto az
bM:
	dF = 107070
	goto bN
h:
	if f == 0 {
		goto F
	}
	eW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eW {
		goto F
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eX
	if eX != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
F:
	eY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eY {
		goto aA
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eZ
	if eZ != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aA:
	it = *(*int32)(unsafe.Add(a, uint32(d)+4))
	iu = m.G11
	if it != iu {
		goto bV
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bg = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e0 <= bg {
		goto aB
	}
	if bg <= e0>>1 {
		goto aB
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < e1 {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = e1 + 1
bW:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bg + 1
	iv = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(iv+bg<<2))) = h
o:
	iz = m.G26
	if g == iz {
		goto aC
	}
	iA = m.G14
	if g == iA {
		goto aC
	}
	iB = m.G5
	if g != iB {
		goto bX
	}
aC:
	iC = m.G26
	e6 = base.B2i32(g == iC)
bY:
	if e6 == 0 {
		goto V
	}
	b6 = 0
	L = Fn948(m, g, b6, b6)
	a = m.M
	if L == b6 {
		goto W
	}
	e7 = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[1])))
	b7 = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[4])))
	iE = *(*int32)(unsafe.Add(a, uint32(b7)+12))
	az = m.Env.X_PyDict_GetItem_KnownHash(m, iD, b7, iE)
	a = m.M
	if az == 0 {
		goto bZ
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < e8 {
		N = az
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = e8 + 1
	N = az
aD:
	fb = 0
	fc = m.Env.PySequence_Contains(m, N, L)
	a = m.M
	if fb <= fc {
		goto b0
	}
	gi = L
	gj = fb
	gk = g
	gl = h
	gm = 2355
	gn = N
	goto Q
aE:
	m.Env.X_Py_Dealloc(m, eT)
	a = m.M
	g = eU
	h = eV
	goto h
b1:
	eR = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eR {
		g = ay
		h = K
		goto h
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eS
	if eS != 0 {
		g = ay
		h = K
		goto h
	}
	eT = p
	eU = ay
	eV = K
	goto aE
aF:
	bo = c
	bp = eN
	bq = f
	br = eO
	bs = eP
	bt = eQ
	goto N
Z:
	eh = m.G1
	h8 = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[1])))
	bY = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[7])))
	h9 = *(*int32)(unsafe.Add(a, uint32(bY)+12))
	at = m.Env.X_PyDict_GetItem_KnownHash(m, h8, bY, h9)
	a = m.M
	if at == 0 {
		goto b2
	}
	ei = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ei {
		x = at
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = ei + 1
	x = at
aG:
	id = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ie = m.G32
	if id == ie {
		goto b3
	}
	au = x
	V = 0
	ep = b + 220
	eq = -2147483647
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = V
	j = Fn772(m, au, ep, eq)
	a = m.M
	if V == 0 {
		goto G
	}
	er = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < er {
		goto G
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = es
	if es != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
G:
	et = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < et {
		goto aH
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = eu
	if eu != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aH:
	if j == 0 {
		goto v
	}
	ev = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ig = m.G13
	if ev == ig {
		goto b5
	}
	ih = m.G11
	if ev != ih {
		goto b6
	}
	ew = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if ew != 2 {
		av = ew
		goto aI
	}
	ex = *(*int32)(unsafe.Add(a, uint32(j)+12))
	be = *(*int32)(unsafe.Add(a, uint32(ex)))
	ey = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < ey {
		ez = ex
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = ey + 1
	ii = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ez = ii
b7:
	b1 = *(*int32)(unsafe.Add(a, uint32(ez)+4))
	eA = *(*int32)(unsafe.Add(a, uint32(b1)))
	if eA <= 1073741823 {
		eH = eA
		b4 = b1
		eI = be
		goto aJ
	}
	aw = b1
	ax = be
aK:
	eJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eJ {
		g = aw
		h = ax
		goto h
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eK
	if eK == 0 {
		eT = j
		eU = aw
		eV = ax
		goto aE
	}
	g = aw
	h = ax
	goto h
bk:
	dM = m.Env.PyErr_Occurred(m)
	a = m.M
	if dM == 0 {
		goto b8
	}
	hO = m.G20
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	hQ = m.Env.PyErr_GivenExceptionMatches(m, dM, hP)
	a = m.M
	if hQ == 0 {
		goto R
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b8:
	dN = Fn783(m, bU)
	a = m.M
	if dN == 0 {
		goto R
	}
	J = dN
	goto ab
aa:
	B = c
	C = 2350
	D = f
	goto a
bi:
	dI = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if dI < 0 {
		goto aa
	}
	dJ = dI
	goto bj
bl:
	dQ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dQ {
		goto aL
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dR
	if dR != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aL:
	dS = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dS {
		goto aM
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dT
	if dT != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aM:
	if dP != 1 {
		goto Z
	}
	hR = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[8])))
	z = Fn769(m, hS)
	a = m.M
	if z == 0 {
		B = c
		C = 2351
		D = f
		goto a
	}
	hT = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[9])))
	hU = *(*int32)(unsafe.Add(a, uint32(z)+4))
	dV = *(*int32)(unsafe.Add(a, uint32(hU)+72))
	if dV == 0 {
		goto b9
	}
	hV = m.T0[dV].(func(*base.Module, int32, int32) int32)(m, z, dU)
	a = m.M
	r = hV
ca:
	if r != 0 {
		goto cb
	}
	dW = 0
	eN = dW
	eO = z
	eP = 2351
	eQ = dW
	goto aF
b9:
	hW = m.Env.PyObject_GetAttr(m, z, dU)
	a = m.M
	r = hW
	goto ca
cb:
	dX = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dX {
		goto aN
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dY
	if dY != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aN:
	hX = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[10])))
	dZ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dZ {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = dZ + 1
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = c
	hY = m.G1
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = U
	A = m.Env.PyObject_VectorcallMethod(m, hZ, b+216, int32(-2147483646), int32(0))
	a = m.M
	d0 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < d0 {
		goto aO
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = d1
	if d1 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aO:
	if A == 0 {
		a0 = c
		a1 = f
		a2 = 2352
		a3 = r
		goto t
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	h0 = m.G33
	if d2 == h0 {
		goto cd
	}
	h1 = m.G5
	if A != h1 {
		d3 = m.G1
		h2 = *(*int32)(unsafe.Add(a, uint32(d2)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+96)) = d3 + 29536
		*(*int32)(unsafe.Add(a, uint32(b)+100)) = h2
		h3 = m.G16
		h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
		h5 = m.Env.PyErr_Format(m, h4, d3+29027, b+96)
		a = m.M
		X = c
		Y = 0
		Z = f
		aa = A
		ab = 2352
		ac = r
		goto f
	}
cd:
	h6 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	h7 = m.G32
	if h6 == h7 {
		goto ce
	}
	d8 = b + 220
	bX = 0
	d9 = -2147483647
	ar = r
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bX
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = A
	as = Fn772(m, ar, d8, d9)
	a = m.M
	Fn746(m, bX)
	a = m.M
	ea = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ea {
		goto aP
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eb
	if eb != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aP:
	ec = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ec {
		goto aQ
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = ed
	if ed != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aQ:
	bd = 2351
	if as == 0 {
		B = c
		C = bd
		D = f
		goto a
	}
	ee = 0
	Fn815(m, as, ee, ee)
	a = m.M
	ef = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < ef {
		B = c
		C = bd
		D = f
		goto a
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = eg
	if eg != 0 {
		B = c
		C = bd
		D = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	B = c
	C = bd
	D = f
	goto a
ce:
	bV = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(r)+12))
	d4 = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < d4 {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = d4 + 1
cg:
	d5 = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < d5 {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = d5 + 1
ch:
	d6 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < d6 {
		goto aR
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = d7
	if d7 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aR:
	d8 = b + 216
	bX = bW
	d9 = 2
	ar = bV
	goto cf
b2:
	ej = m.Env.PyErr_Occurred(m)
	a = m.M
	if ej == 0 {
		goto ci
	}
	ia = m.G20
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	ic = m.Env.PyErr_GivenExceptionMatches(m, ej, ib)
	a = m.M
	if ic == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ci:
	ek = Fn783(m, bY)
	a = m.M
	if ek == 0 {
		goto v
	}
	x = ek
	goto aG
b3:
	bZ = *(*int32)(unsafe.Add(a, uint32(x)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	el = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < el {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = el + 1
cj:
	em = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < em {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = em + 1
ck:
	en = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < en {
		goto aS
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = eo
	if eo != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aS:
	au = bZ
	V = b0
	ep = b + 216
	eq = 2
	goto b4
cl:
	eL = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eL {
		goto aT
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eM
	if eM != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aT:
	iq = *(*int32)(unsafe.Add(a, uint32(p)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(iq)+112))
	K = m.T0[b5].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	if K != 0 {
		goto cm
	}
	gd = 0
	goto S
aU:
	ch = 0
	ci = 2353
	goto w
b6:
	p = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if p != 0 {
		goto cl
	}
	goto aU
aJ:
	*(*int32)(unsafe.Add(a, uint32(b4))) = eH + 1
	aw = b4
	ax = eI
	goto aK
cn:
	bf = *(*int32)(unsafe.Add(a, uint32(j)+16))
	eF = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < eF {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = eF + 1
co:
	b3 = *(*int32)(unsafe.Add(a, uint32(j)+20))
	eG = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741824 <= eG {
		aw = b3
		ax = bf
		goto aK
	}
	eH = eG
	b4 = b3
	eI = bf
	goto aJ
aI:
	if av < 3 {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	ij = m.G1
	ik = m.G34
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	im = m.Env.PyErr_Format(m, il, ij+106534, b+48)
	a = m.M
	goto aU
b5:
	eB = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if eB == 2 {
		goto cn
	}
	av = eB
	goto aI
cp:
	b2 = 0
	eC = 2353
	if av < b2 {
		ch = b2
		ci = eC
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = av
	eD = m.G1
	if av == 1 {
		goto cq
	}
	eE = 29262
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eD + eE
	in = m.G34
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	ip = m.Env.PyErr_Format(m, io, eD+55352, b+64)
	a = m.M
	ch = b2
	ci = eC
	goto w
cq:
	eE = 107070
	goto cr
cm:
	ay = m.T0[b5].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	if ay == 0 {
		gd = 1
		goto S
	}
	ir = m.T0[b5].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	is = Fn1038(m, ir, 2)
	a = m.M
	if 0 <= is {
		goto b1
	}
	eN = p
	eO = K
	eP = 2353
	eQ = ay
	goto aF
bV:
	ix = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = d
	e2 = 0
	bh = m.Env.PyObject_VectorcallMethod(m, iy, b+216, int32(-2147483646), e2)
	a = m.M
	if bh == e2 {
		goto U
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < e3 {
		goto o
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = e4
	if e4 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
	goto o
aB:
	iw = m.Env.PyList_Append(m, d, h)
	a = m.M
	if 0 <= iw {
		goto o
	}
	goto U
bX:
	e5 = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if e5 < 0 {
		goto W
	}
	e6 = e5
	goto bY
aV:
	f7 = L
	f8 = g
	f9 = h
	ga = 2355
	goto X
bZ:
	e9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e9 == 0 {
		goto cs
	}
	iF = m.G20
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	iH = m.Env.PyErr_GivenExceptionMatches(m, e9, iG)
	a = m.M
	if iH == 0 {
		goto aV
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cs:
	fa = Fn783(m, b7)
	a = m.M
	if fa == 0 {
		goto aV
	}
	N = fa
	goto aD
b0:
	fd = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fd {
		goto aW
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fe
	if fe != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aW:
	ff = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ff {
		goto aX
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fg
	if fg != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aX:
	if fc != 1 {
		goto V
	}
	fh = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[1])))
	b8 = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[5])))
	iJ = *(*int32)(unsafe.Add(a, uint32(b8)+12))
	aA = m.Env.X_PyDict_GetItem_KnownHash(m, iI, b8, iJ)
	a = m.M
	if aA == 0 {
		goto ct
	}
	fi = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < fi {
		y = aA
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = fi + 1
	y = aA
aY:
	iN = *(*int32)(unsafe.Add(a, uint32(y)+4))
	iO = m.G32
	if iN == iO {
		goto cu
	}
	W = 0
	aB = y
	fp = b + 220
	fq = -2147483647
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = W
	k = Fn772(m, aB, fp, fq)
	a = m.M
	if W == 0 {
		goto H
	}
	fr = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fr {
		goto H
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fs
	if fs != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
H:
	ft = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ft {
		goto aZ
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = fu
	if fu != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aZ:
	if k == 0 {
		goto I
	}
	fv = *(*int32)(unsafe.Add(a, uint32(k)+4))
	iP = m.G13
	if fv == iP {
		goto cw
	}
	iQ = m.G11
	if fv != iQ {
		goto cx
	}
	fw = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if fw != 2 {
		aC = fw
		goto a0
	}
	fx = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(fx)))
	fy = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < fy {
		fz = fx
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = fy + 1
	iR = *(*int32)(unsafe.Add(a, uint32(k)+12))
	fz = iR
cy:
	cb = *(*int32)(unsafe.Add(a, uint32(fz)+4))
	fA = *(*int32)(unsafe.Add(a, uint32(cb)))
	if fA <= 1073741823 {
		fH = fA
		cd = cb
		fI = bi
		goto a1
	}
	aD = cb
	aE = bi
a2:
	fJ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fJ {
		t = aD
		n = aE
		goto p
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fK
	if fK == 0 {
		fQ = aD
		fR = aE
		fS = k
		goto a3
	}
	t = aD
	n = aE
p:
	fT = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fT {
		goto a4
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fU
	if fU != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
a4:
	fV = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fV {
		goto a5
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fW
	if fW != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
a5:
	i2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i3 = m.G11
	if i2 != i3 {
		goto cz
	}
	fX = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bk = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if fX <= bk {
		goto a6
	}
	if bk <= fX>>1 {
		goto a6
	}
	fY = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fY {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = fY + 1
cA:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bk + 1
	i4 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(i4+bk<<2))) = n
	u = t
	P = n
	goto d
I:
	cg = 2356
	goto x
ct:
	fj = m.Env.PyErr_Occurred(m)
	a = m.M
	if fj == 0 {
		goto cB
	}
	iK = m.G20
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	iM = m.Env.PyErr_GivenExceptionMatches(m, fj, iL)
	a = m.M
	if iM == 0 {
		goto I
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cB:
	fk = Fn783(m, b8)
	a = m.M
	if fk == 0 {
		goto I
	}
	y = fk
	goto aY
cu:
	b9 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(y)+12))
	fl = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < fl {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = fl + 1
cC:
	fm = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < fm {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = fm + 1
cD:
	fn = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fn {
		goto a7
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fo
	if fo != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
a7:
	W = ca
	aB = b9
	fp = b + 216
	fq = 2
	goto cv
q:
	a0 = g
	a1 = h
	a2 = bm
	a3 = k
	goto t
a8:
	f3 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < f3 {
		goto a9
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = f4
	if f4 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
a9:
	i8 = Fn1035(m)
	a = m.M
	if i8 != 0 {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f2
	f5 = m.G1
	if O != 0 {
		goto cF
	}
	f6 = 29262
cG:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f5 + f6
	i9 = m.G34
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	jb = m.Env.PyErr_Format(m, ja, f5+55352, b+32)
	a = m.M
cE:
	X = g
	Y = 0
	Z = h
	aa = O
	ab = 2356
	ac = 0
	goto f
a3:
	m.Env.X_Py_Dealloc(m, fS)
	a = m.M
	t = fQ
	n = fR
	goto p
cx:
	q = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if q != 0 {
		goto cH
	}
	bm = 2356
	goto q
a1:
	*(*int32)(unsafe.Add(a, uint32(cd))) = fH + 1
	aD = cd
	aE = fI
	goto a2
cI:
	bj = *(*int32)(unsafe.Add(a, uint32(k)+16))
	fF = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fF {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = fF + 1
cJ:
	cc = *(*int32)(unsafe.Add(a, uint32(k)+20))
	fG = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741824 <= fG {
		aD = cc
		aE = bj
		goto a2
	}
	fH = fG
	cd = cc
	fI = bj
	goto a1
a0:
	if aC < 3 {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	iS = m.G1
	iT = m.G34
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	iV = m.Env.PyErr_Format(m, iU, iS+106534, b)
	a = m.M
	bm = 2356
	goto q
cw:
	fB = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if fB == 2 {
		goto cI
	}
	aC = fB
	goto a0
cK:
	fC = 2356
	if aC < 0 {
		bm = fC
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aC
	fD = m.G1
	if aC == 1 {
		goto cL
	}
	fE = 29262
cM:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fD + fE
	iW = m.G34
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	iY = m.Env.PyErr_Format(m, iX, fD+55352, b+16)
	a = m.M
	bm = fC
	goto q
cL:
	fE = 107070
	goto cM
cH:
	fL = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fL {
		goto ba
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fM
	if fM != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ba:
	iZ = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(iZ)+112))
	O = m.T0[ce].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	if O == 0 {
		f2 = 0
		goto a8
	}
	aF = m.T0[ce].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	if aF == 0 {
		f2 = 1
		goto a8
	}
	fN = 0
	i0 = m.T0[ce].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	i1 = Fn1038(m, i0, 2)
	a = m.M
	if !(fN <= i1) {
		Q = aF
		aG = q
		aH = O
		aI = g
		aJ = h
		aK = 2356
		aL = fN
		goto g
	}
	fO = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fO {
		t = aF
		n = O
		goto p
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fP
	if fP != 0 {
		t = aF
		n = O
		goto p
	}
	fQ = aF
	fR = O
	fS = q
	goto a3
bb:
	ad = t
	ae = 2357
	af = n
	goto c
cz:
	i6 = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = d
	fZ = 0
	bl = m.Env.PyObject_VectorcallMethod(m, i7, b+216, int32(-2147483646), fZ)
	a = m.M
	if bl == fZ {
		goto bb
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < f0 {
		u = t
		P = n
		goto d
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = f1
	if f1 != 0 {
		u = t
		P = n
		goto d
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
	u = t
	P = n
	goto d
a6:
	i5 = m.Env.PyList_Append(m, d, n)
	a = m.M
	if 0 <= i5 {
		u = t
		P = n
		goto d
	}
	goto bb
cF:
	f6 = 107070
	goto cG
bh:
	gb = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gb {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = gb + 1
cN:
	*(*int32)(unsafe.Add(a, uint32(bn)+16)) = d
	gc = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < gc {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = gc + 1
cO:
	*(*int32)(unsafe.Add(a, uint32(bn)+20)) = u
	bx = bn
	by = u
	ag = P
	goto r
bf:
	gh = 107070
	goto bg
}
func Fn1139(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cj, gK, b, gL, bw, bx, ck, by, gM, gN, R, a4, gO, gP, gQ, a5 int32
	var cl, e, cm, cn, gR, bz, gS, aA, co, a6, gT, gU, gV, cp, cq, cr int32
	var gW, gX, gY, cs, F, gZ, g0, bA, bB, ct, cu, cv, cw, ac, aB, cx int32
	var cy, cz, p, cA, cB, cC, cD, g1, g2, g3, g4, cE, cF, cG, cH, g5 int32
	var g6, K, cI, g7, cJ, g8, cK, g9, ha, G, bC, cL, cM, hb, hc, bD int32
	var bE, cN, cO, cP, cQ, bF, aC, cR, cS, hd, he, aD, cT, cU, cV, cW int32
	var bG, cX, cY, cZ, a7, hf, c0, hg, bH, hh, S, c1, hi, bI, hj, aE int32
	var c2, c3, hk, hl, hm, hn, ho, c4, T, c5, c6, hp, c7, c8, c9, da int32
	var hq, db, hr, bJ, hs, aF, dc, dd, ht, hu, hv, hw, hx, de, H, hy int32
	var hz, bK, bL, df, dg, dh, di, ad, dj, aG, dk, j, dl, dm, dn, do int32
	var hA, dp, hB, hC, dq, dr, a8, ds, hD, dt, bM, du, dv, aH, hE, hF int32
	var hG, hH, hI, bN, hJ, dw, dx, dy, hK, hL, hM, hN, a9, dz, bO, dA int32
	var dB, dC, bP, aI, aJ, dD, dE, hO, v, dF, dG, dH, hP, bQ, L, aK int32
	var dI, hQ, hR, hS, dJ, dK, dL, dM, dN, aL, aM, hT, dO, hU, dP, hV int32
	var dQ, dR, d, c, hW, hX, hY, hZ, dS, dT, dU, h0, h1, N, h2, dV int32
	var h3, dW, h4, h5, z, dX, dY, h6, ae, dZ, h7, h8, bR, O, d0, d1 int32
	var d2, d3, h9, ia, d4, ib, ic, id, ie, ig, ih, bS, bT, d5, d6, d7 int32
	var d8, bU, d9, aN, ea, aO, eb, ec, ed, ee, ef, ba, eg, eh, ei, ej int32
	var ek, el, em, bV, bW, bX, U, n, ii, en, bY, ij, ik, il, im, aP int32
	var bZ, eo, ep, in, eq, io, ip, iq, ir, is, er, it, es, iu, aQ, iv int32
	var et, af, eu, ev, iw, ew, ix, b0, iy, aR, ex, ey, iz, iA, iB, ez int32
	var iC, b1, iD, aS, eA, eB, iE, iF, iG, eC, I, iH, iI, b2, b3, eD int32
	var eE, eF, eG, eH, ag, aT, eI, k, eJ, eK, eL, eM, eN, iJ, iK, eO int32
	var eP, bb, eQ, iL, eR, b4, eS, eT, aU, iM, iN, iO, iP, b5, eU, eV int32
	var eW, iQ, iR, iS, bc, eX, b6, eY, eZ, e0, b7, aV, aW, e1, e2, w int32
	var e3, e4, iT, b8, P, aX, e5, iU, iV, e6, e7, e8, e9, fa, V, W int32
	var fb, fc, fd, fe, ff, fg, fh, iW, fi, fj, iX, iY, iZ, J, i0, i1 int32
	var b9, ca, fk, fl, fm, fn, fo, ah, aY, fp, l, fq, fr, fs, ft, fu int32
	var i2, i3, fv, fw, bd, fx, i4, fy, cb, fz, fA, aZ, i5, i6, i7, i8 int32
	var cc, fB, fC, fD, i9, ja, jb, be, fE, cd, fF, fG, fH, ce, a0, a1 int32
	var fI, fJ, x, fK, fL, jc, cf, Q, a2, fM, jd, je, fN, fO, fP, fQ int32
	var fR, X, Y, fS, fT, fU, fV, o, y, jf, Z, fW, jg, fX, fY, fZ int32
	var jh, ji, jj, jk, jl, jm, jn, jo, f0, f1, jp, jq, f2, bf, f3, jr int32
	var js, jt, ju, f4, bg, f5, f6, bh, f7, f8, f9, ga, gb, gc, gd, jv int32
	var ge, gf, jw, jx, jy, gg, gh, gi, jz, gj, gk, jA, gl, gm, jB, jC int32
	var jD, jE, cg, gn, ch, ai, aj, ak, al, aa, am, an, gp, gq, ao, ap int32
	var aq, ar, as, at, gr, gs, A, B, C, D, E, bi, bj, bk, bl, bm int32
	var gt, gu, au, av, aw, ax, ci, q, r, s, t, u, gv, gw, bn, bo int32
	var bp, bq, gx, f, g, h, i, gy, ay, br, bs, az, gz, gA, gB, gC int32
	var gD, gE, bt, bu, gF, gG, ab, bv, gH, gI, gJ, a3 int32
	var jF int64
	_, _, _, _, _, _, _, _, _, _, _, _, _ = gQ, gV, hH, hM, ie, iP, iS, iZ, i8, jb, jl, jy, jD
	cj = 0
	gK = m.G0
	b = gK - 240
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = cj
	gL = m.G1
	jF = *(*int64)(unsafe.Add(a, uint32(gL)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = jF
	if l3 == cj {
		goto E
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bw < 0 {
		goto d
	}
	if bw == 0 {
		goto E
	}
	switch l2 {
	case 0:
		goto F
	case 1:
		goto aR
	default:
	}
aS:
	*(*int32)(unsafe.Add(a, uint32(b+192))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 1
	a6 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = a6 + 60333
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = a6 + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = a6 + 107070
	gT = m.G16
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	gV = m.Env.PyErr_Format(m, gU, a6+106450, b+176)
	a = m.M
d:
	gJ = m.G1
	Fn780(m, gJ+60306, 2472, gJ+2244)
	a = m.M
	a3 = 0
i:
	m.G0 = b + 240
	return a3
j:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if bv == 0 {
		a3 = ab
		goto i
	}
	gH = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < gH {
		a3 = ab
		goto i
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = gI
	if gI != 0 {
		a3 = ab
		goto i
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
	a3 = ab
	goto i
G:
	gF = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < gF {
		ab = bt
		goto j
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = gG
	if gG != 0 {
		ab = bt
		goto j
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
	ab = bt
	goto j
s:
	gz = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < gz {
		goto H
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = gA
	if gA != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
H:
	if ay == 0 {
		goto t
	}
	gB = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < gB {
		goto t
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = gC
	if gC != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
t:
	if az == 0 {
		goto u
	}
	gD = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < gD {
		goto u
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = gE
	if gE != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
u:
	if bs == 0 {
		ab = br
		goto j
	}
	bt = br
	bu = bs
	goto G
a:
	gy = m.G1
	Fn780(m, gy+60306, g, gy+2244)
	a = m.M
	ay = f
	br = 0
	bs = h
	az = i
	goto s
I:
	if cH != 0 {
		goto aT
	}
	g5 = m.G1
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[8])))
	K = Fn769(m, g6)
	a = m.M
	if K != 0 {
		goto aU
	}
	cI = 0
	f = cI
	g = 2478
	h = e
	i = cI
	goto a
v:
	cG = m.G1
	Fn780(m, cG+60306, 2476, cG+2244)
	a = m.M
	bt = 0
	bu = e
	goto G
w:
	gZ = *(*int32)(unsafe.Add(a, uint32(F)+4))
	g0 = m.G32
	if gZ == g0 {
		goto aV
	}
	ac = 0
	aB = F
	cx = b + 236
	cy = -2147483648
aW:
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = cz
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = ac
	p = Fn772(m, aB, cx, cy)
	a = m.M
	if ac == cz {
		goto x
	}
	cA = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cA {
		goto x
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cB
	if cB != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
x:
	cC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < cC {
		goto J
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = cD
	if cD != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
J:
	if p == 0 {
		goto v
	}
	g1 = m.G26
	if e == g1 {
		goto K
	}
	g2 = m.G14
	if e == g2 {
		goto K
	}
	g3 = m.G5
	if e != g3 {
		goto aX
	}
K:
	g4 = m.G26
	cH = base.B2i32(e == g4)
	goto I
aY:
	cr = m.Env.PyErr_Occurred(m)
	a = m.M
	if cr == 0 {
		goto aZ
	}
	gW = m.G20
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	gY = m.Env.PyErr_GivenExceptionMatches(m, cr, gX)
	a = m.M
	if gY == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aZ:
	cs = Fn783(m, bz)
	a = m.M
	if cs == 0 {
		goto v
	}
	F = cs
	goto w
a0:
	if R == 0 {
		goto d
	}
	cp = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cp {
		goto d
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cq
	if cq != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto d
y:
	cm = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cm {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cm + 1
a1:
	cn = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[1])))
	bz = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[12])))
	gS = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	aA = m.Env.X_PyDict_GetItem_KnownHash(m, gR, bz, gS)
	a = m.M
	if aA == 0 {
		goto aY
	}
	co = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < co {
		F = aA
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = co + 1
	F = aA
	goto w
E:
	if l2 != 1 {
		goto aS
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	cl = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < cl {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = cl + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = a5
	e = a5
	goto y
F:
	by = 0
	gM = m.G1
	gN = Fn927(m, l3, l1+l2<<2, b+232, by, b+228, l2, bw, gM+60333, by)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if gN < by {
		goto a0
	}
	if l2 != 0 {
		e = R
		goto y
	}
	if R != 0 {
		e = R
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b+224))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 1
	a4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = a4 + 60333
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = a4 + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = a4 + 107070
	gO = m.G16
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	gQ = m.Env.PyErr_Format(m, gP, a4+106450, b+208)
	a = m.M
	goto d
aR:
	bx = *(*int32)(unsafe.Add(a, uint32(l1)))
	ck = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < ck {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = ck + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bx
	goto F
aV:
	bA = *(*int32)(unsafe.Add(a, uint32(F)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(F)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < ct {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = ct + 1
a4:
	cu = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < cu {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = cu + 1
a5:
	cv = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cv {
		goto L
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cw
	if cw != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
L:
	ac = bB
	aB = bA
	cx = b + 232
	cy = 1
	goto aW
aX:
	cE = 0
	cF = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if cE <= cF {
		cH = cF
		goto I
	}
	f = cE
	g = 2477
	h = e
	i = 0
	goto a
k:
	gx = m.G1
	Fn780(m, gx+60306, bq, gx+2244)
	a = m.M
	ay = bn
	br = 0
	bs = bo
	az = bp
	goto s
b:
	gv = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gv {
		bn = q
		bo = s
		bp = t
		bq = u
		goto k
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gw
	if gw != 0 {
		bn = q
		bo = s
		bp = t
		bq = u
		goto k
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	bn = q
	bo = s
	bp = t
	bq = u
	goto k
e:
	ci = 0
	if av == ci {
		bn = au
		bo = aw
		bp = ci
		bq = ax
		goto k
	}
	q = au
	r = av
	s = aw
	t = ci
	u = ax
	goto b
M:
	gt = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < gt {
		au = bi
		av = bj
		aw = bk
		ax = bm
		goto e
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = gu
	if gu != 0 {
		au = bi
		av = bj
		aw = bk
		ax = bm
		goto e
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
	au = bi
	av = bj
	aw = bk
	ax = bm
	goto e
c:
	if D == 0 {
		au = A
		av = B
		aw = C
		ax = E
		goto e
	}
	bi = A
	bj = B
	bk = C
	bl = D
	bm = E
	goto M
l:
	gr = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < gr {
		A = ao
		B = ap
		C = aq
		D = ar
		E = at
		goto c
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = gs
	if gs != 0 {
		A = ao
		B = ap
		C = aq
		D = ar
		E = at
		goto c
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	A = ao
	B = ap
	C = aq
	D = ar
	E = at
	goto c
f:
	gp = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < gp {
		goto N
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = gq
	if gq != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
N:
	if am == 0 {
		A = ai
		B = aj
		C = ak
		D = al
		E = an
		goto c
	}
	ao = ai
	ap = aj
	aq = ak
	ar = al
	as = am
	at = an
	goto l
O:
	ch = 0
	ai = gn
	aj = ch
	ak = e
	al = ch
	aa = S
	am = ch
	an = 2480
	goto f
z:
	f = cg
	g = 2481
	h = e
	i = 0
	goto a
P:
	gh = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gh {
		goto Q
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gi
	if gi != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
Q:
	jz = m.G5
	gj = 0
	gk = 2481
	jA = Fn1035(m)
	a = m.M
	if jA != 0 {
		A = jz
		B = gj
		C = e
		D = L
		E = gk
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = gg
	gl = m.G1
	if L != 0 {
		goto a6
	}
	gm = 29262
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gl + gm
	jB = m.G34
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	jD = m.Env.PyErr_Format(m, jC, gl+55352, b+160)
	a = m.M
	jE = m.G5
	A = jE
	B = gj
	C = e
	D = L
	E = gk
	goto c
a8:
	U = 0
	n = Fn948(m, c, U, U)
	a = m.M
	if n != 0 {
		goto a9
	}
	f = d
	g = 2485
	h = c
	i = U
	goto a
A:
	f = bV
	g = bW
	h = bX
	i = 0
	goto a
R:
	m.Env.X_Py_Dealloc(m, em)
	a = m.M
	bV = ej
	bW = ek
	bX = el
	goto A
aT:
	hf = m.G5
	c0 = *(*int32)(unsafe.Add(a, uint32(hf)))
	if 1073741823 < c0 {
		goto ba
	}
	hg = m.G5
	*(*int32)(unsafe.Add(a, uint32(hg))) = c0 + 1
ba:
	bH = 0
	hh = m.G5
	S = Fn948(m, e, bH, bH)
	a = m.M
	if S != 0 {
		goto bb
	}
	f = hh
	g = 2480
	h = e
	i = bH
	goto a
aU:
	g7 = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[9])))
	g8 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(g8)+72))
	if cK == 0 {
		goto bc
	}
	g9 = m.T0[cK].(func(*base.Module, int32, int32) int32)(m, K, cJ)
	a = m.M
	G = g9
bd:
	if G != 0 {
		goto be
	}
	bC = 0
	ao = bC
	ap = bC
	aq = e
	ar = bC
	as = K
	at = 2478
	goto l
bc:
	ha = m.Env.PyObject_GetAttr(m, K, cJ)
	a = m.M
	G = ha
	goto bd
be:
	cL = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cL {
		goto S
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cM
	if cM != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
S:
	hb = *(*int32)(unsafe.Add(a, uint32(G)+4))
	hc = m.G32
	if hb == hc {
		goto bf
	}
	bF = 0
	aC = G
	cR = b + 236
	cS = -2147483647
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = bF
	hd = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = he
	aD = Fn772(m, aC, cR, cS)
	a = m.M
	Fn746(m, bF)
	a = m.M
	cT = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cT {
		goto T
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = cU
	if cU != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
T:
	cV = 2478
	if aD != 0 {
		goto bh
	}
	cW = 0
	f = cW
	g = cV
	h = e
	i = cW
	goto a
bf:
	bD = *(*int32)(unsafe.Add(a, uint32(G)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(G)+12))
	cN = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < cN {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = cN + 1
bi:
	cO = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < cO {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = cO + 1
bj:
	cP = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cP {
		goto U
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cQ
	if cQ != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
U:
	bF = bE
	aC = bD
	cR = b + 232
	cS = 2
	goto bg
bh:
	bG = 0
	Fn815(m, aD, bG, bG)
	a = m.M
	cX = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < cX {
		bV = bG
		bW = cV
		bX = e
		goto A
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = cY
	cZ = 2478
	a7 = 0
	if cY == a7 {
		ej = a7
		ek = cZ
		el = e
		em = aD
		goto R
	}
	f = a7
	g = cZ
	h = e
	i = a7
	goto a
bb:
	c1 = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[1])))
	bI = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[4])))
	hj = *(*int32)(unsafe.Add(a, uint32(bI)+12))
	aE = m.Env.X_PyDict_GetItem_KnownHash(m, hi, bI, hj)
	a = m.M
	if aE == 0 {
		goto bk
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < c2 {
		T = aE
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = c2 + 1
	T = aE
V:
	c5 = 0
	c6 = m.Env.PySequence_Contains(m, T, S)
	a = m.M
	hp = m.G5
	if c5 <= c6 {
		goto bl
	}
	ai = hp
	aj = T
	ak = e
	al = 0
	aa = S
	am = c5
	an = 2480
	goto f
bk:
	c3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c3 == 0 {
		goto bm
	}
	hk = m.G20
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	hm = m.G5
	hn = m.Env.PyErr_GivenExceptionMatches(m, c3, hl)
	a = m.M
	if hn == 0 {
		gn = hm
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bm:
	ho = m.G5
	c4 = Fn783(m, bI)
	a = m.M
	if c4 == 0 {
		gn = ho
		goto O
	}
	T = c4
	goto V
bl:
	c7 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < c7 {
		goto W
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = c8
	if c8 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
W:
	c9 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < c9 {
		goto X
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = da
	if da != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
X:
	hq = m.G5
	if c6 != 1 {
		d = hq
		c = e
		goto bn
	}
	db = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[1])))
	bJ = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[5])))
	hs = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	aF = m.Env.X_PyDict_GetItem_KnownHash(m, hr, bJ, hs)
	a = m.M
	if aF == 0 {
		goto bo
	}
	dc = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dc {
		H = aF
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = dc + 1
	H = aF
Y:
	hy = *(*int32)(unsafe.Add(a, uint32(H)+4))
	hz = m.G32
	if hy == hz {
		goto bp
	}
	ad = 0
	dj = b + 236
	aG = H
	dk = -2147483647
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = ad
	j = Fn772(m, aG, dj, dk)
	a = m.M
	if ad == 0 {
		goto B
	}
	dl = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dl {
		goto B
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dm
	if dm != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
B:
	dn = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dn {
		goto Z
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = do
	if do != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
Z:
	hA = m.G5
	if j == 0 {
		cg = hA
		goto z
	}
	dp = *(*int32)(unsafe.Add(a, uint32(j)+4))
	hB = m.G13
	if dp == hB {
		goto br
	}
	hC = m.G11
	if dp != hC {
		goto bs
	}
	dq = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if dq != 2 {
		aH = dq
		goto aa
	}
	dr = *(*int32)(unsafe.Add(a, uint32(j)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(dr)))
	ds = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < ds {
		dt = dr
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = ds + 1
	hD = *(*int32)(unsafe.Add(a, uint32(j)+12))
	dt = hD
bt:
	bM = *(*int32)(unsafe.Add(a, uint32(dt)+4))
	du = *(*int32)(unsafe.Add(a, uint32(bM)))
	if du <= 1073741823 {
		dB = du
		dC = a8
		bP = bM
		goto ab
	}
	aI = a8
	aJ = bM
ac:
	dD = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dD {
		aL = aI
		aM = aJ
		goto m
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dE
	if dE == 0 {
		dL = j
		dM = aI
		dN = aJ
		goto ad
	}
	aL = aI
	aM = aJ
m:
	hT = m.G5
	dO = *(*int32)(unsafe.Add(a, uint32(hT)))
	if 1073741823 < dO {
		goto ae
	}
	hU = m.G5
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(hU))) = dP
	if dP != 0 {
		goto ae
	}
	hV = m.G5
	m.Env.X_Py_Dealloc(m, hV)
	a = m.M
ae:
	dQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dQ {
		goto af
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dR
	if dR != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
af:
	d = aL
	c = aM
bn:
	hW = m.G26
	if c == hW {
		goto ag
	}
	hX = m.G14
	if c == hX {
		goto ag
	}
	hY = m.G5
	if c != hY {
		goto bu
	}
ag:
	hZ = m.G26
	dU = base.B2i32(c == hZ)
bv:
	if dU != 0 {
		goto a8
	}
	h0 = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[8])))
	N = Fn769(m, h1)
	a = m.M
	if N != 0 {
		goto bw
	}
	f = d
	g = 2483
	h = c
	i = 0
	goto a
bo:
	dd = m.Env.PyErr_Occurred(m)
	a = m.M
	if dd == 0 {
		goto bx
	}
	ht = m.G20
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	hv = m.G5
	hw = m.Env.PyErr_GivenExceptionMatches(m, dd, hu)
	a = m.M
	if hw == 0 {
		cg = hv
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bx:
	hx = m.G5
	de = Fn783(m, bJ)
	a = m.M
	if de == 0 {
		cg = hx
		goto z
	}
	H = de
	goto Y
bp:
	bK = *(*int32)(unsafe.Add(a, uint32(H)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(H)+12))
	df = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < df {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = df + 1
by:
	dg = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < dg {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = dg + 1
bz:
	dh = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dh {
		goto ah
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = di
	if di != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ah:
	ad = bL
	dj = b + 232
	aG = bK
	dk = 2
	goto bq
ad:
	m.Env.X_Py_Dealloc(m, dL)
	a = m.M
	aL = dM
	aM = dN
	goto m
bA:
	dG = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dG {
		goto ai
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dH
	if dH != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ai:
	hP = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(hP)+112))
	L = m.T0[bQ].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	if L != 0 {
		goto bB
	}
	gg = 0
	goto P
aj:
	q = dF
	r = j
	s = e
	t = 0
	u = 2481
	goto b
bs:
	hO = m.G5
	v = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if v != 0 {
		goto bA
	}
	dF = hO
	goto aj
ab:
	*(*int32)(unsafe.Add(a, uint32(bP))) = dB + 1
	aI = dC
	aJ = bP
	goto ac
bC:
	a9 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	dz = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < dz {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = dz + 1
bD:
	bO = *(*int32)(unsafe.Add(a, uint32(j)+20))
	dA = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741824 <= dA {
		aI = a9
		aJ = bO
		goto ac
	}
	dB = dA
	dC = a9
	bP = bO
	goto ab
aa:
	if aH < 3 {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 2
	hE = m.G1
	hF = m.G34
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	hH = m.Env.PyErr_Format(m, hG, hE+106534, b+128)
	a = m.M
	hI = m.G5
	dF = hI
	goto aj
br:
	dv = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if dv == 2 {
		goto bC
	}
	aH = dv
	goto aa
bE:
	bN = 0
	hJ = m.G5
	dw = 2481
	if aH < bN {
		q = hJ
		r = j
		s = e
		t = bN
		u = dw
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aH
	dx = m.G1
	if aH == 1 {
		goto bF
	}
	dy = 29262
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dx + dy
	hK = m.G34
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	hM = m.Env.PyErr_Format(m, hL, dx+55352, b+144)
	a = m.M
	hN = m.G5
	q = hN
	r = j
	s = e
	t = bN
	u = dw
	goto b
bF:
	dy = 107070
	goto bG
bB:
	aK = m.T0[bQ].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	if aK == 0 {
		gg = 1
		goto P
	}
	dI = 0
	hQ = m.T0[bQ].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	hR = Fn1038(m, hQ, 2)
	a = m.M
	hS = m.G5
	if !(dI <= hR) {
		ai = hS
		aj = dI
		ak = e
		al = L
		aa = aK
		am = v
		an = 2481
		goto f
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dJ {
		aL = L
		aM = aK
		goto m
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dK
	if dK != 0 {
		aL = L
		aM = aK
		goto m
	}
	dL = v
	dM = L
	dN = aK
	goto ad
bu:
	dS = 0
	dT = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if dS <= dT {
		dU = dT
		goto bv
	}
	f = d
	g = 2482
	h = c
	i = dS
	goto a
bw:
	h2 = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[9])))
	h3 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	dW = *(*int32)(unsafe.Add(a, uint32(h3)+72))
	if dW == 0 {
		goto bH
	}
	h4 = m.T0[dW].(func(*base.Module, int32, int32) int32)(m, N, dV)
	a = m.M
	z = h4
bI:
	if z != 0 {
		goto bJ
	}
	bi = d
	bj = 0
	bk = c
	bl = N
	bm = 2483
	goto M
bH:
	h5 = m.Env.PyObject_GetAttr(m, N, dV)
	a = m.M
	z = h5
	goto bI
bJ:
	dX = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dX {
		goto ak
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dY
	if dY != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ak:
	h6 = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[14])))
	dZ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dZ {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = dZ + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = d
	h7 = m.G1
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = ae
	bR = 0
	O = m.Env.PyObject_VectorcallMethod(m, h8, b+232, int32(-2147483646), bR)
	a = m.M
	d0 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < d0 {
		goto al
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = d1
	if d1 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
al:
	d2 = 2484
	if O == 0 {
		ao = d
		ap = bR
		aq = c
		ar = 0
		as = z
		at = d2
		goto l
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	h9 = m.G33
	if d3 == h9 {
		goto bL
	}
	ia = m.G5
	if O != ia {
		d4 = m.G1
		ib = *(*int32)(unsafe.Add(a, uint32(d3)+12))
		*(*int32)(unsafe.Add(a, uint32(b))) = d4 + 29536
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = ib
		ic = m.G16
		id = *(*int32)(unsafe.Add(a, uint32(ic)))
		ie = m.Env.PyErr_Format(m, id, d4+29027, b)
		a = m.M
		ao = d
		ap = bR
		aq = c
		ar = O
		as = z
		at = d2
		goto l
	}
bL:
	ig = *(*int32)(unsafe.Add(a, uint32(z)+4))
	ih = m.G32
	if ig == ih {
		goto bM
	}
	bU = 0
	d9 = b + 236
	aN = z
	ea = -2147483647
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = bU
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = O
	aO = Fn772(m, aN, d9, ea)
	a = m.M
	Fn746(m, bU)
	a = m.M
	eb = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eb {
		goto am
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ec
	if ec != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
am:
	ed = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ed {
		goto an
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = ee
	if ee != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
an:
	ef = 2483
	if aO == 0 {
		bV = d
		bW = ef
		bX = c
		goto A
	}
	ba = 0
	Fn815(m, aO, ba, ba)
	a = m.M
	eg = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < eg {
		f = d
		g = ef
		h = c
		i = ba
		goto a
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = eh
	ei = 2483
	if eh != 0 {
		f = d
		g = ei
		h = c
		i = ba
		goto a
	}
	ej = d
	ek = ei
	el = c
	em = aO
	goto R
bM:
	bS = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(z)+12))
	d5 = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < d5 {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = d5 + 1
bO:
	d6 = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < d6 {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = d6 + 1
bP:
	d7 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < d7 {
		goto ao
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = d8
	if d8 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ao:
	bU = bT
	d9 = b + 232
	aN = bS
	ea = 2
	goto bN
a9:
	ii = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[15])))
	if n != en {
		goto bQ
	}
	af = 1
g:
	eu = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eu {
		goto ap
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ev
	if ev != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ap:
	iw = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[1])))
	if af == 0 {
		goto bR
	}
	ix = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[16])))
	iy = *(*int32)(unsafe.Add(a, uint32(b0)+12))
	aR = m.Env.X_PyDict_GetItem_KnownHash(m, ew, b0, iy)
	a = m.M
	if aR == 0 {
		goto bS
	}
	ex = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ex {
		J = aR
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = ex + 1
	J = aR
aq:
	i0 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	i1 = m.G32
	if i0 == i1 {
		goto bT
	}
	fo = b + 236
	ah = 0
	aY = J
	fp = -2147483647
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = ah
	l = Fn772(m, aY, fo, fp)
	a = m.M
	if ah == 0 {
		goto C
	}
	fq = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fq {
		goto C
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = fr
	if fr != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
C:
	fs = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fs {
		goto ar
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = ft
	if ft != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
ar:
	if l != 0 {
		goto bV
	}
	f = d
	g = 2486
	h = c
	i = 0
	goto a
bQ:
	bY = 0
	ij = m.G5
	if n == ij {
		af = bY
		goto g
	}
	ik = *(*int32)(unsafe.Add(a, uint32(n)+4))
	il = m.G33
	if ik != il {
		goto bW
	}
	im = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if im != 1 {
		af = bY
		goto g
	}
	aP = *(*int32)(unsafe.Add(a, uint32(n)+16))
	bZ = aP & 32
	eo = int32(uint32(aP)>>2) & 7
	if eo == 1 {
		goto bX
	}
	if eo != 2 {
		goto bY
	}
	if bZ == 0 {
		goto bZ
	}
	if aP&64 != 0 {
		goto b0
	}
	ep = 28
b1:
	in = int32(*(*uint16)(unsafe.Add(a, uint32(n+ep))))
	aQ = in
n:
	if aQ != 34 {
		af = bY
		goto g
	}
	af = 1
	goto g
bW:
	iv = m.Env.PyObject_RichCompare(m, n, en, int32(2))
	a = m.M
	et = Fn963(m, iv)
	a = m.M
	if et < 0 {
		au = d
		av = n
		aw = c
		ax = 2485
		goto e
	}
	af = et
	goto g
bY:
	if bZ == 0 {
		goto b2
	}
	if aP&64 != 0 {
		goto b3
	}
	er = 28
b4:
	es = n + er
b5:
	iu = *(*int32)(unsafe.Add(a, uint32(es)))
	aQ = iu
	goto n
bZ:
	ir = *(*int32)(unsafe.Add(a, uint32(n)+28))
	is = int32(*(*uint16)(unsafe.Add(a, uint32(ir))))
	aQ = is
	goto n
bX:
	if bZ == 0 {
		goto b6
	}
	if aP&64 != 0 {
		goto b7
	}
	eq = 28
b8:
	io = int32(*(*uint8)(unsafe.Add(a, uint32(n+eq))))
	aQ = io
	goto n
b0:
	ep = 20
	goto b1
b6:
	ip = *(*int32)(unsafe.Add(a, uint32(n)+28))
	iq = int32(*(*uint8)(unsafe.Add(a, uint32(ip))))
	aQ = iq
	goto n
b7:
	eq = 20
	goto b8
b2:
	it = *(*int32)(unsafe.Add(a, uint32(n)+28))
	es = it
	goto b5
b3:
	er = 20
	goto b4
as:
	ga = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ga {
		goto at
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = gb
	if gb != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
at:
	gc = 0
	gd = 2486
	jv = Fn1035(m)
	a = m.M
	if jv != 0 {
		A = d
		B = gc
		C = c
		D = Q
		E = gd
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = f9
	ge = m.G1
	if Q != 0 {
		goto b9
	}
	gf = 29262
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ge + gf
	jw = m.G34
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	jy = m.Env.PyErr_Format(m, jx, ge+55352, b+112)
	a = m.M
	A = d
	B = gc
	C = c
	D = Q
	E = gd
	goto c
h:
	jf = m.G5
	if d == jf {
		goto o
	}
	Z = m.Env.PyList_New(m, int32(1))
	a = m.M
	if Z != 0 {
		goto cb
	}
	f = d
	g = 2490
	h = y
	i = o
	goto a
au:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	o = fU
	y = fV
	goto h
bR:
	iC = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[17])))
	iD = *(*int32)(unsafe.Add(a, uint32(b1)+12))
	aS = m.Env.X_PyDict_GetItem_KnownHash(m, ew, b1, iD)
	a = m.M
	if aS == 0 {
		goto cc
	}
	eA = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eA {
		I = aS
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = eA + 1
	I = aS
av:
	iH = *(*int32)(unsafe.Add(a, uint32(I)+4))
	iI = m.G32
	if iH == iI {
		goto cd
	}
	eH = b + 236
	ag = 0
	aT = I
	eI = -2147483647
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = ag
	k = Fn772(m, aT, eH, eI)
	a = m.M
	if ag == 0 {
		goto D
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < eJ {
		goto D
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = eK
	if eK != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
D:
	eL = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eL {
		goto aw
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = eM
	if eM != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aw:
	if k != 0 {
		goto cf
	}
	f = d
	g = 2488
	h = c
	i = 0
	goto a
bS:
	ey = m.Env.PyErr_Occurred(m)
	a = m.M
	if ey == 0 {
		goto ax
	}
	iz = m.G20
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	iB = m.Env.PyErr_GivenExceptionMatches(m, ey, iA)
	a = m.M
	if iB != 0 {
		goto cg
	}
	f = d
	g = 2486
	h = c
	i = U
	goto a
ax:
	ez = Fn783(m, b0)
	a = m.M
	if ez != 0 {
		J = ez
		goto aq
	}
	f = d
	g = 2486
	h = c
	i = U
	goto a
cg:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ax
cc:
	eB = m.Env.PyErr_Occurred(m)
	a = m.M
	if eB == 0 {
		goto ay
	}
	iE = m.G20
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	iG = m.Env.PyErr_GivenExceptionMatches(m, eB, iF)
	a = m.M
	if iG != 0 {
		goto ch
	}
	f = d
	g = 2488
	h = c
	i = U
	goto a
ay:
	eC = Fn783(m, b1)
	a = m.M
	if eC != 0 {
		I = eC
		goto av
	}
	f = d
	g = 2488
	h = c
	i = U
	goto a
ch:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ay
cd:
	b2 = *(*int32)(unsafe.Add(a, uint32(I)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(I)+12))
	eD = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < eD {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = eD + 1
ci:
	eE = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < eE {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = eE + 1
cj:
	eF = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eF {
		goto az
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eG
	if eG != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
az:
	eH = b + 232
	ag = b3
	aT = b2
	eI = 2
	goto ce
cf:
	eN = *(*int32)(unsafe.Add(a, uint32(k)+4))
	iJ = m.G13
	if eN == iJ {
		goto ck
	}
	iK = m.G11
	if eN != iK {
		goto cl
	}
	eO = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if eO != 2 {
		aU = eO
		goto aA
	}
	eP = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(eP)))
	eQ = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < eQ {
		eR = eP
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = eQ + 1
	iL = *(*int32)(unsafe.Add(a, uint32(k)+12))
	eR = iL
cm:
	b4 = *(*int32)(unsafe.Add(a, uint32(eR)+4))
	eS = *(*int32)(unsafe.Add(a, uint32(b4)))
	if eS <= 1073741823 {
		eZ = bb
		e0 = eS
		b7 = b4
		goto aB
	}
	aV = bb
	aW = b4
aC:
	e1 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < e1 {
		V = aV
		W = aW
		goto p
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = e2
	if e2 == 0 {
		e8 = k
		e9 = aV
		fa = aW
		goto aD
	}
	V = aV
	W = aW
p:
	fb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fb {
		o = V
		y = W
		goto h
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fc
	if fc != 0 {
		o = V
		y = W
		goto h
	}
	fU = V
	fV = W
	goto au
aE:
	fe = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fe {
		goto aF
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ff
	if ff != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aF:
	fg = 0
	fh = 2488
	iW = Fn1035(m)
	a = m.M
	if iW != 0 {
		A = d
		B = fg
		C = c
		D = P
		E = fh
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fd
	fi = m.G1
	if P != 0 {
		goto cn
	}
	fj = 29262
co:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fi + fj
	iX = m.G34
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	iZ = m.Env.PyErr_Format(m, iY, fi+55352, b+64)
	a = m.M
	A = d
	B = fg
	C = c
	D = P
	E = fh
	goto c
aD:
	m.Env.X_Py_Dealloc(m, e8)
	a = m.M
	V = e9
	W = fa
	goto p
cp:
	e3 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < e3 {
		goto aG
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = e4
	if e4 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aG:
	iT = *(*int32)(unsafe.Add(a, uint32(w)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(iT)+112))
	P = m.T0[b8].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	if P != 0 {
		goto cq
	}
	fd = 0
	goto aE
aH:
	q = d
	r = k
	s = c
	t = 0
	u = 2488
	goto b
cl:
	w = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if w != 0 {
		goto cp
	}
	goto aH
aB:
	*(*int32)(unsafe.Add(a, uint32(b7))) = e0 + 1
	aV = eZ
	aW = b7
	goto aC
cr:
	bc = *(*int32)(unsafe.Add(a, uint32(k)+16))
	eX = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < eX {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = eX + 1
cs:
	b6 = *(*int32)(unsafe.Add(a, uint32(k)+20))
	eY = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741824 <= eY {
		aV = bc
		aW = b6
		goto aC
	}
	eZ = bc
	e0 = eY
	b7 = b6
	goto aB
aA:
	if aU < 3 {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	iM = m.G1
	iN = m.G34
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	iP = m.Env.PyErr_Format(m, iO, iM+106534, b+32)
	a = m.M
	goto aH
ck:
	eT = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if eT == 2 {
		goto cr
	}
	aU = eT
	goto aA
ct:
	b5 = 0
	eU = 2488
	if aU < b5 {
		q = d
		r = k
		s = c
		t = b5
		u = eU
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aU
	eV = m.G1
	if aU == 1 {
		goto cu
	}
	eW = 29262
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eV + eW
	iQ = m.G34
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	iS = m.Env.PyErr_Format(m, iR, eV+55352, b+48)
	a = m.M
	q = d
	r = k
	s = c
	t = b5
	u = eU
	goto b
cu:
	eW = 107070
	goto cv
cq:
	aX = m.T0[b8].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	if aX == 0 {
		fd = 1
		goto aE
	}
	e5 = 0
	iU = m.T0[b8].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	iV = Fn1038(m, iU, 2)
	a = m.M
	if !(e5 <= iV) {
		ai = d
		aj = e5
		ak = c
		al = P
		aa = w
		am = aX
		an = 2488
		goto f
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < e6 {
		V = P
		W = aX
		goto p
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = e7
	if e7 != 0 {
		V = P
		W = aX
		goto p
	}
	e8 = w
	e9 = P
	fa = aX
	goto aD
cn:
	fj = 107070
	goto co
bT:
	b9 = *(*int32)(unsafe.Add(a, uint32(J)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(J)+12))
	fk = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < fk {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = fk + 1
cw:
	fl = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < fl {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = fl + 1
cx:
	fm = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fm {
		goto aI
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fn
	if fn != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aI:
	fo = b + 232
	ah = ca
	aY = b9
	fp = 2
	goto bU
bV:
	fu = *(*int32)(unsafe.Add(a, uint32(l)+4))
	i2 = m.G13
	if fu == i2 {
		goto cy
	}
	i3 = m.G11
	if fu != i3 {
		goto cz
	}
	fv = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if fv != 2 {
		aZ = fv
		goto aJ
	}
	fw = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(fw)))
	fx = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fx {
		fy = fw
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = fx + 1
	i4 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	fy = i4
cA:
	cb = *(*int32)(unsafe.Add(a, uint32(fy)+4))
	fz = *(*int32)(unsafe.Add(a, uint32(cb)))
	if fz <= 1073741823 {
		fG = bd
		fH = fz
		ce = cb
		goto aK
	}
	a0 = bd
	a1 = cb
aL:
	fI = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fI {
		X = a0
		Y = a1
		goto q
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fJ
	if fJ == 0 {
		fP = l
		fQ = a0
		fR = a1
		goto aM
	}
	X = a0
	Y = a1
q:
	fS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fS {
		o = X
		y = Y
		goto h
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fT
	if fT != 0 {
		o = X
		y = Y
		goto h
	}
	fU = X
	fV = Y
	goto au
aM:
	m.Env.X_Py_Dealloc(m, fP)
	a = m.M
	X = fQ
	Y = fR
	goto q
cB:
	fK = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fK {
		goto aN
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fL
	if fL != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aN:
	jc = *(*int32)(unsafe.Add(a, uint32(x)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(jc)+112))
	Q = m.T0[cf].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	if Q != 0 {
		goto cC
	}
	f9 = 0
	goto as
aO:
	q = d
	r = l
	s = c
	t = 0
	u = 2486
	goto b
cz:
	x = m.Env.PyObject_GetIter(m, l)
	a = m.M
	if x != 0 {
		goto cB
	}
	goto aO
aK:
	*(*int32)(unsafe.Add(a, uint32(ce))) = fH + 1
	a0 = fG
	a1 = ce
	goto aL
cD:
	be = *(*int32)(unsafe.Add(a, uint32(l)+16))
	fE = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < fE {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = fE + 1
cE:
	cd = *(*int32)(unsafe.Add(a, uint32(l)+20))
	fF = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741824 <= fF {
		a0 = be
		a1 = cd
		goto aL
	}
	fG = be
	fH = fF
	ce = cd
	goto aK
aJ:
	if aZ < 3 {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 2
	i5 = m.G1
	i6 = m.G34
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	i8 = m.Env.PyErr_Format(m, i7, i5+106534, b+80)
	a = m.M
	goto aO
cy:
	fA = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if fA == 2 {
		goto cD
	}
	aZ = fA
	goto aJ
cF:
	cc = 0
	fB = 2486
	if aZ < cc {
		q = d
		r = l
		s = c
		t = cc
		u = fB
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aZ
	fC = m.G1
	if aZ == 1 {
		goto cG
	}
	fD = 29262
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = fC + fD
	i9 = m.G34
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	jb = m.Env.PyErr_Format(m, ja, fC+55352, b+96)
	a = m.M
	q = d
	r = l
	s = c
	t = cc
	u = fB
	goto b
cG:
	fD = 107070
	goto cH
cC:
	a2 = m.T0[cf].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	if a2 == 0 {
		f9 = 1
		goto as
	}
	fM = 0
	jd = m.T0[cf].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	je = Fn1038(m, jd, 2)
	a = m.M
	if !(fM <= je) {
		ai = d
		aj = fM
		ak = c
		al = Q
		aa = x
		am = a2
		an = 2486
		goto f
	}
	fN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fN {
		X = Q
		Y = a2
		goto q
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fO
	if fO != 0 {
		X = Q
		Y = a2
		goto q
	}
	fP = x
	fQ = Q
	fR = a2
	goto aM
o:
	jp = *(*int32)(unsafe.Add(a, uint32(p)+4))
	jq = m.G11
	if jp != jq {
		goto cI
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	bf = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if f2 <= bf {
		goto aP
	}
	if bf <= f2>>1 {
		goto aP
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < f3 {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = f3 + 1
cJ:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = bf + 1
	jr = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(jr+bf<<2))) = o
r:
	bh = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if bh != 0 {
		goto cK
	}
	f = d
	g = 2492
	h = y
	i = o
	goto a
cb:
	fW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fW {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fW + 1
cL:
	jg = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	*(*int32)(unsafe.Add(a, uint32(jg))) = d
	fX = *(*int32)(unsafe.Add(a, uint32(o)+4))
	fY = *(*int32)(unsafe.Add(a, uint32(fX)+56))
	if fY == 0 {
		goto cM
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)+8))
	if fZ != 0 {
		goto cN
	}
cM:
	jh = *(*int32)(unsafe.Add(a, uint32(fX)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = jh
	ji = m.G1
	jj = m.G16
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	jl = m.Env.PyErr_Format(m, jk, ji+10760, b+16)
	a = m.M
cO:
	q = d
	r = Z
	s = y
	t = o
	u = 2490
	goto b
cP:
	f0 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < f0 {
		goto o
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = f1
	if f1 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	goto o
cN:
	jm = m.G1
	jn = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[18])))
	jo = m.T0[fZ].(func(*base.Module, int32, int32, int32) int32)(m, o, jn, Z)
	a = m.M
	if 0 <= jo {
		goto cP
	}
	goto cO
aQ:
	f = d
	g = 2491
	h = y
	i = o
	goto a
cI:
	jt = m.G1
	ju = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = p
	f4 = 0
	bg = m.Env.PyObject_VectorcallMethod(m, ju, b+232, int32(-2147483646), f4)
	a = m.M
	if bg == f4 {
		goto aQ
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < f5 {
		goto r
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = f6
	if f6 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
	goto r
aP:
	js = m.Env.PyList_Append(m, p, o)
	a = m.M
	if 0 <= js {
		goto r
	}
	goto aQ
cK:
	f7 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < f7 {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = f7 + 1
cQ:
	*(*int32)(unsafe.Add(a, uint32(bh)+16)) = p
	f8 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < f8 {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = f8 + 1
cR:
	*(*int32)(unsafe.Add(a, uint32(bh)+20)) = y
	ay = d
	br = bh
	bs = y
	az = o
	goto s
b9:
	gf = 107070
	goto ca
a6:
	gm = 107070
	goto a7
}
func Fn2197(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cH, gI, c, gJ, b6, b7, cI, gK, gL, at, bz, gM, gN, gO, bA, cJ int32
	var h, cK, cL, gP, gQ, bB, cM, cN, bC, gR, gS, gT, cO, cP, cQ, cR int32
	var j, gU, bD, gV, gW, gX, cS, gY, cT, gZ, g0, t, cU, aY, cV, g1 int32
	var g2, cW, cX, cY, cZ, c0, c1, bE, aZ, g3, c2, c3, bF, g4, b8, bG int32
	var bH, bI, c4, bJ, g, a0, a1, c5, n, d, o, f, p, k, i, V int32
	var g5, g6, c6, g7, b9, c7, ca, c8, c9, cb, cc, da, db, g8, g9, ha int32
	var cd, dc, dd, de, hb, ce, hc, a2, df, dg, hd, he, hf, dh, B, hg int32
	var di, hh, dj, hi, hj, C, dk, dl, hk, hl, cf, cg, dm, dn, do, dp int32
	var a3, aM, dq, dr, ds, dt, du, dv, dw, l, ch, dx, hm, hn, dy, dz int32
	var bK, dA, ho, dB, ci, dC, dD, a4, hp, hq, hr, hs, dE, dF, dG, ht int32
	var hu, hv, bL, dH, cj, dI, dJ, ck, dK, a5, a6, dL, dM, u, dN, dO int32
	var hw, cl, au, a7, hx, hy, dP, dQ, dR, dS, dT, b, s, dU, dV, dW int32
	var dX, dY, dZ, d0, d1, hz, cm, hA, a8, d2, d3, hB, hC, hD, d4, D int32
	var hE, d5, hF, d6, hG, hH, av, d7, d8, d9, ea, eb, ec, hI, ed, hJ int32
	var ee, hK, hL, v, a9, ba, hM, ef, hN, eg, hO, hP, eh, hQ, hR, hS int32
	var hT, ei, ej, aw, ek, el, em, en, hU, eo, hV, ep, hW, hX, E, eq int32
	var hY, er, hZ, es, cn, h0, h1, et, h2, h3, h4, h5, eu, ev, ew, ex int32
	var ey, ez, e, w, h6, h7, h8, h9, ia, eA, eB, eC, eD, eE, co, eF int32
	var bb, ib, ic, F, eG, eH, eI, eJ, bc, q, eK, eL, eM, cp, id, eN int32
	var ie, bd, ig, ih, cq, ii, ij, ik, G, il, im, in, io, ip, cr, eO int32
	var eP, eQ, iq, be, eR, eS, eT, bM, bN, ir, eU, is, bf, it, iu, cs int32
	var iv, iw, ix, H, iy, iz, iA, iB, iC, ct, eV, eW, eX, iD, bg, eY int32
	var eZ, e0, e1, iE, iF, iG, iH, e2, e3, e4, e5, e6, cu, bO, iI, e7 int32
	var iJ, bh, iK, iL, cv, iM, iN, iO, I, iP, iQ, iR, iS, iT, cw, e8 int32
	var e9, fa, iU, bi, fb, fc, iV, iW, iX, iY, fd, fe, ff, fg, fh, fi int32
	var iZ, cx, i0, bj, fj, fk, i1, i2, i3, fl, y, fm, bP, fn, i4, i5 int32
	var fo, fp, fq, fr, fs, i6, cy, i7, bk, ft, fu, i8, i9, ja, fv, z int32
	var fw, bQ, fx, jb, jc, fy, fz, jd, fA, je, fB, jf, fC, fD, cz, cA int32
	var A, r, jg, jh, ji, jj, fE, fF, fG, fH, fI, fJ, bl, jk, jl, J int32
	var fK, fL, fM, fN, fO, bm, W, fP, fQ, fR, fS, fT, fU, bR, fV, jm int32
	var jn, fW, fX, bn, bo, cB, ax, ay, az, fY, fZ, f0, f1, f2, f3, f4 int32
	var bS, f5, aN, aO, aP, cC, cD, cE, cF, cG, f6, f7, f8, jo, f9, ga int32
	var jp, jq, jr, K, x, L, N, O, P, Q, R, S, T, gb, gc, aA int32
	var aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, bT, bU, bV, bW, bX, bY int32
	var bZ, b0, b1, b2, b3, b4, X, Y, Z, aa, ab, ac, ad, ae, af, aL int32
	var ag, ah, gd, ge, gf, gg, ai, aj, ak, al, am, an, ao, ap, aq, ar int32
	var gh, gi, gj, gk, aQ, aR, aS, aT, aU, aV, aW, aX, gl, bp, bq, br int32
	var bs, bt, bu, bv, bw, gm, gn, gp, gq, gr, gs, gt, gu, gv, gw, gx int32
	var gy, gz, gA, gB, gC, gD, gE, gF, U, as, b5, gG, gH, bx, by int32
	var js int64
	_, _, _, _, _ = gO, gT, hs, hv, jr
	cH = 0
	gI = m.G0
	c = gI - 112
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = cH
	gJ = m.G1
	js = *(*int64)(unsafe.Add(a, uint32(gJ)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = js
	if l3 == cH {
		goto U
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if b6 < 0 {
		goto d
	}
	if b6 == 0 {
		goto U
	}
	switch l2 {
	case 0:
		goto V
	case 1:
		goto a7
	default:
	}
a8:
	*(*int32)(unsafe.Add(a, uint32(c+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 1
	bC = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bC + 89616
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = bC + 3522
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bC + 107070
	gR = m.G16
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	gT = m.Env.PyErr_Format(m, gS, bC+106450, c+48)
	a = m.M
d:
	gD = m.G1
	Fn2071(m, gD+89230, 232, gD+2406)
	a = m.M
	bx = c
	by = 0
m:
	m.G0 = bx + 112
	return by
f:
	b5 = *(*int32)(unsafe.Add(a, uint32(U)+100))
	if b5 == 0 {
		bx = U
		by = as
		goto m
	}
	gG = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < gG {
		bx = U
		by = as
		goto m
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = gH
	if gH != 0 {
		bx = U
		by = as
		goto m
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
	bx = U
	by = as
	goto m
W:
	gF = m.G1
	Fn2071(m, gF+89230, gE, gF+2406)
	a = m.M
	U = c
	as = 0
	goto f
a9:
	cQ = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < cQ {
		goto X
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = cR
	if cR != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
X:
	j = m.Env.PyList_New(m, int32(0))
	a = m.M
	if j != 0 {
		goto ba
	}
	gE = 235
	goto W
bb:
	if at == 0 {
		goto d
	}
	cO = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cO {
		goto d
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = cP
	if cP != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	goto d
B:
	cK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cK {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = cK + 1
bc:
	cL = 0
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = cL
	gP = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = h
	bB = m.Env.PyObject_VectorcallMethod(m, gQ, c+104, int32(-2147483647), cL)
	a = m.M
	cM = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cM {
		goto Y
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cN
	if cN != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
Y:
	if bB != 0 {
		goto a9
	}
	gE = 234
	goto W
U:
	if l2 != 1 {
		goto a8
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l1)))
	cJ = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < cJ {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = cJ + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = bA
	h = bA
	goto B
V:
	gK = m.G1
	gL = Fn2161(m, l3, l1+l2<<2, c+104, c+100, l2, b6, gK+89616)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(c)+100))
	if gL < 0 {
		goto bb
	}
	if l2 != 0 {
		h = at
		goto B
	}
	if at != 0 {
		h = at
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 1
	bz = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = bz + 89616
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = bz + 3522
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = bz + 107070
	gM = m.G16
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	gO = m.Env.PyErr_Format(m, gN, bz+106450, c+80)
	a = m.M
	goto d
a7:
	b7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	cI = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < cI {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = cI + 1
be:
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = b7
	goto V
ba:
	gU = m.G5
	bD = *(*int32)(unsafe.Add(a, uint32(gU)))
	if 1073741823 < bD {
		goto Z
	}
	gV = m.G5
	*(*int32)(unsafe.Add(a, uint32(gV))) = bD + 1
	if bD == 1073741823 {
		goto Z
	}
	gW = m.G5
	*(*int32)(unsafe.Add(a, uint32(gW))) = bD + 2
Z:
	gX = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[21])))
	gY = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(gY)+72))
	if cT == 0 {
		goto bf
	}
	gZ = m.T0[cT].(func(*base.Module, int32, int32) int32)(m, h, cS)
	a = m.M
	t = gZ
bg:
	cU = m.G5
	if t != 0 {
		goto bh
	}
	aY = 0
	aQ = aY
	aR = cU
	aS = aY
	aT = 238
	aU = cU
	aV = aY
	aW = aY
	aX = aY
g:
	gl = m.G1
	Fn2071(m, gl+89230, aT, gl+2406)
	a = m.M
	bp = aQ
	bq = aR
	br = aS
	bs = 0
	bt = aU
	bu = aV
	bv = aW
	bw = aX
bi:
	gm = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gm {
		goto aa
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = gn
	if gn != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aa:
	if bq == 0 {
		goto C
	}
	gp = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < gp {
		goto C
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = gq
	if gq != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
C:
	if bt == 0 {
		goto D
	}
	gr = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < gr {
		goto D
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = gs
	if gs != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
D:
	if bp == 0 {
		goto E
	}
	gt = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < gt {
		goto E
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = gu
	if gu != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
E:
	if bu == 0 {
		goto F
	}
	gv = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < gv {
		goto F
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = gw
	if gw != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
F:
	if br == 0 {
		goto G
	}
	gx = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < gx {
		goto G
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = gy
	if gy != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
G:
	if bv == 0 {
		goto H
	}
	gz = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < gz {
		goto H
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = gA
	if gA != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
H:
	if bw == 0 {
		U = c
		as = bs
		goto f
	}
	gB = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < gB {
		U = c
		as = bs
		goto f
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = gC
	if gC != 0 {
		U = c
		as = bs
		goto f
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
	U = c
	as = bs
	goto f
bf:
	g0 = m.Env.PyObject_GetAttr(m, h, cS)
	a = m.M
	t = g0
	goto bg
bh:
	cV = *(*int32)(unsafe.Add(a, uint32(t)+4))
	g1 = m.G11
	if cV == g1 {
		goto bj
	}
	g2 = m.G13
	if cV != g2 {
		goto bk
	}
bj:
	cW = *(*int32)(unsafe.Add(a, uint32(t)))
	if cW <= 1073741823 {
		goto bl
	}
	bJ = 0
	g = t
	a0 = 0
I:
	a1 = 0
	c5 = m.G5
	n = a1
	d = c5
	o = a1
	f = c5
	p = a1
	k = a1
	i = a1
	V = bJ
ab:
	if a0 != 0 {
		goto bm
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	g6 = m.G11
	c6 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if g5 != g6 {
		goto bn
	}
	if c6 <= V {
		goto n
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	b9 = *(*int32)(unsafe.Add(a, uint32(g7+V<<2)))
	c7 = *(*int32)(unsafe.Add(a, uint32(b9)))
	if c7 < 1073741824 {
		c9 = c7
		cb = b9
		goto ac
	}
	cc = b9
ad:
	l = cc
	ch = V + 1
bo:
	dx = *(*int32)(unsafe.Add(a, uint32(l)+4))
	hm = m.G13
	if dx == hm {
		goto bp
	}
	hn = m.G11
	if dx != hn {
		goto bq
	}
	dy = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if dy != 2 {
		a4 = dy
		goto ae
	}
	dz = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(dz)))
	dA = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < dA {
		dB = dz
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = dA + 1
	ho = *(*int32)(unsafe.Add(a, uint32(l)+12))
	dB = ho
br:
	ci = *(*int32)(unsafe.Add(a, uint32(dB)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(ci)))
	if dC <= 1073741823 {
		dJ = dC
		ck = ci
		dK = bK
		goto af
	}
	a5 = ci
	a6 = bK
ag:
	dL = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dL {
		b = a5
		s = a6
		goto o
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dM
	if dM == 0 {
		dR = l
		dS = a5
		dT = a6
		goto ah
	}
	b = a5
	s = a6
o:
	if n == 0 {
		goto J
	}
	dU = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dU {
		goto J
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dV
	if dV != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
J:
	if p == 0 {
		goto K
	}
	dW = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dW {
		goto K
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dX
	if dX != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
K:
	dY = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < dY {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = dY + 1
bs:
	if o == 0 {
		goto L
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dZ {
		goto L
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = d0
	if d0 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
L:
	d1 = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[22])))
	cm = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[23])))
	hA = *(*int32)(unsafe.Add(a, uint32(cm)+12))
	a8 = m.Env.X_PyDict_GetItem_KnownHash(m, hz, cm, hA)
	a = m.M
	if a8 == 0 {
		goto bt
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < d2 {
		D = a8
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = d2 + 1
	D = a8
ai:
	hE = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[24])))
	hF = *(*int32)(unsafe.Add(a, uint32(D)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(hF)+72))
	if d6 == 0 {
		goto bu
	}
	hG = m.T0[d6].(func(*base.Module, int32, int32) int32)(m, D, d5)
	a = m.M
	av = hG
bv:
	if av != 0 {
		goto bw
	}
	K = s
	x = D
	L = d
	N = b
	O = 246
	P = f
	Q = b
	R = k
	S = i
	T = g
a:
	gb = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gb {
		goto aj
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = gc
	if gc != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aj:
	aA = 0
	aB = K
	aC = S
	aD = Q
	aE = L
	aF = N
	aG = 0
	aH = O
	aI = P
	aJ = R
	aK = T
h:
	if aK != 0 {
		goto bx
	}
	ai = aA
	aj = aB
	ak = aE
	al = aF
	am = aH
	an = aI
	ao = aD
	ap = aJ
	aq = aC
	ar = aG
p:
	if ai == 0 {
		goto M
	}
	gh = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gh {
		goto M
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gi
	if gi != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
M:
	if ar == 0 {
		aQ = aj
		aR = ak
		aS = al
		aT = am
		aU = an
		aV = ao
		aW = ap
		aX = aq
		goto g
	}
	gj = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < gj {
		aQ = aj
		aR = ak
		aS = al
		aT = am
		aU = an
		aV = ao
		aW = ap
		aX = aq
		goto g
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = gk
	if gk != 0 {
		aQ = aj
		aR = ak
		aS = al
		aT = am
		aU = an
		aV = ao
		aW = ap
		aX = aq
		goto g
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	aQ = aj
	aR = ak
	aS = al
	aT = am
	aU = an
	aV = ao
	aW = ap
	aX = aq
	goto g
i:
	gd = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < gd {
		goto ak
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = ge
	if ge != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
ak:
	if ah == 0 {
		ai = X
		aj = Y
		ak = Z
		al = aa
		am = ab
		an = ac
		ao = ad
		ap = ae
		aq = af
		ar = ag
		goto p
	}
	gf = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gf {
		ai = X
		aj = Y
		ak = Z
		al = aa
		am = ab
		an = ac
		ao = ad
		ap = ae
		aq = af
		ar = ag
		goto p
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = gg
	if gg != 0 {
		ai = X
		aj = Y
		ak = Z
		al = aa
		am = ab
		an = ac
		ao = ad
		ap = ae
		aq = af
		ar = ag
		goto p
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	ai = X
	aj = Y
	ak = Z
	al = aa
	am = ab
	an = ac
	ao = ad
	ap = ae
	aq = af
	ar = ag
	goto p
q:
	X = bT
	Y = bU
	Z = bW
	aa = bX
	ab = bY
	ac = bZ
	ad = bV
	ae = b0
	af = b1
	aL = b2
	ag = b3
	ah = b4
	goto i
al:
	if 1073741823 < b8 {
		bJ = bG
		g = bH
		a0 = bI
		goto I
	}
	c4 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = c4
	if c4 != 0 {
		bJ = bG
		g = bH
		a0 = bI
		goto I
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	bJ = bG
	g = bH
	a0 = bI
	goto I
bk:
	cZ = 238
	c0 = 0
	c1 = m.G5
	bE = m.Env.PyObject_GetIter(m, t)
	a = m.M
	if bE != 0 {
		goto by
	}
	aZ = 0
	K = c0
	x = t
	L = c1
	N = aZ
	O = cZ
	P = c1
	Q = aZ
	R = aZ
	S = aZ
	T = aZ
	goto a
bl:
	cX = cW + 1
	*(*int32)(unsafe.Add(a, uint32(t))) = cX
	cY = 0
	b8 = cX
	bG = cY
	bH = t
	bI = cY
	goto al
by:
	g3 = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(g3)+112))
	c3 = m.G5
	if c2 == 0 {
		bF = 0
		K = c0
		x = t
		L = c3
		N = bF
		O = cZ
		P = c3
		Q = bF
		R = bF
		S = bF
		T = bE
		goto a
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(t)))
	b8 = g4
	bG = -1
	bH = bE
	bI = c2
	goto al
am:
	f7 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < f7 {
		goto an
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = f8
	if f8 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
an:
	jo = Fn2165(m)
	a = m.M
	if jo != 0 {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = f6
	f9 = m.G1
	if au != 0 {
		goto bA
	}
	ga = 29262
bB:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = f9 + ga
	jp = m.G34
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	jr = m.Env.PyErr_Format(m, jq, f9+55352, c+32)
	a = m.M
bz:
	X = 0
	Y = n
	Z = d
	aa = o
	ab = 238
	ac = f
	ad = p
	ae = k
	af = i
	aL = g
	ag = 0
	ah = au
	goto i
N:
	X = cC
	Y = s
	Z = d
	aa = b
	ab = cD
	ac = f
	ad = b
	ae = cE
	af = i
	aL = g
	ag = cF
	ah = cG
	goto i
e:
	cC = aN
	cD = aO
	cE = k
	cF = aP
	cG = 0
	goto N
ao:
	f5 = 0
	aN = f5
	aO = 246
	aP = f5
	goto e
r:
	K = s
	x = E
	L = d
	N = b
	O = bS
	P = f
	Q = b
	R = aw
	S = i
	T = g
	goto a
ap:
	f4 = 0
	bT = f4
	bU = e
	bV = b
	bW = d
	bX = b
	bY = f2
	bZ = f
	b0 = w
	b1 = i
	b2 = g
	b3 = f3
	b4 = f4
	goto q
aq:
	bT = fY
	bU = e
	bV = b
	bW = d
	bX = b
	bY = fZ
	bZ = f
	b0 = w
	b1 = q
	b2 = g
	b3 = f0
	b4 = f1
	goto q
b:
	fY = ax
	fZ = ay
	f0 = az
	f1 = 0
	goto aq
O:
	ax = d
	ay = 251
	az = cB
	goto b
j:
	ax = b
	ay = bn
	az = bo
	goto b
ar:
	fX = 0
	ax = fX
	ay = 253
	az = fX
	goto b
bC:
	fW = 0
	aA = fW
	aB = e
	aC = A
	aD = b
	aE = r
	aF = r
	aG = fW
	aH = 259
	aI = W
	aJ = w
	aK = g
	goto h
n:
	dc = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dc {
		goto as
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dd
	if dd != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
as:
	de = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[22])))
	ce = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[25])))
	hc = *(*int32)(unsafe.Add(a, uint32(ce)+12))
	a2 = m.Env.X_PyDict_GetItem_KnownHash(m, hb, ce, hc)
	a = m.M
	if a2 == 0 {
		goto bD
	}
	df = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < df {
		B = a2
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = df + 1
	B = a2
at:
	hg = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[26])))
	hh = *(*int32)(unsafe.Add(a, uint32(B)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(hh)+72))
	if dj == 0 {
		goto bE
	}
	hi = m.T0[dj].(func(*base.Module, int32, int32) int32)(m, B, di)
	a = m.M
	C = hi
bF:
	if C != 0 {
		goto bG
	}
	K = n
	x = B
	L = d
	N = o
	O = 260
	P = f
	Q = p
	R = k
	S = i
	T = 0
	goto a
bm:
	da = m.T0[a0].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if da != 0 {
		l = da
		ch = V
		goto bo
	}
	db = m.Env.PyErr_Occurred(m)
	a = m.M
	if db == 0 {
		goto n
	}
	g8 = m.G15
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	ha = Fn2093(m, db, g9)
	a = m.M
	if ha != 0 {
		goto bH
	}
	cd = 0
	X = cd
	Y = n
	Z = d
	aa = o
	ab = 238
	ac = f
	ad = p
	ae = k
	af = i
	aL = g
	ag = cd
	ah = cd
	goto i
ac:
	*(*int32)(unsafe.Add(a, uint32(cb))) = c9 + 1
	cc = cb
	goto ad
bn:
	if c6 <= V {
		goto n
	}
	ca = *(*int32)(unsafe.Add(a, uint32(g+16+V<<2)))
	c8 = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < c8 {
		cc = ca
		goto ad
	}
	c9 = c8
	cb = ca
	goto ac
bH:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
P:
	aQ = n
	aR = d
	aS = o
	aT = 260
	aU = f
	aV = p
	aW = k
	aX = i
	goto g
bD:
	dg = m.Env.PyErr_Occurred(m)
	a = m.M
	if dg == 0 {
		goto bI
	}
	hd = m.G20
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	hf = m.Env.PyErr_GivenExceptionMatches(m, dg, he)
	a = m.M
	if hf == 0 {
		goto P
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bI:
	dh = Fn2074(m, ce)
	a = m.M
	if dh == 0 {
		goto P
	}
	B = dh
	goto at
bE:
	hj = m.Env.PyObject_GetAttr(m, B, di)
	a = m.M
	C = hj
	goto bF
bG:
	dk = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dk {
		goto au
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dl
	if dl != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
au:
	hk = *(*int32)(unsafe.Add(a, uint32(C)+4))
	hl = m.G32
	if hk == hl {
		goto bJ
	}
	a3 = C
	aM = 0
	dq = -2147483647
	dr = c + 108
bK:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = aM
	ds = Fn2063(m, a3, dr, dq)
	a = m.M
	if aM == 0 {
		goto Q
	}
	dt = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < dt {
		goto Q
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = du
	if du != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
Q:
	dv = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < dv {
		goto av
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = dw
	if dw != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
av:
	if ds == 0 {
		goto P
	}
	bp = n
	bq = d
	br = o
	bs = ds
	bt = f
	bu = p
	bv = k
	bw = i
	goto bi
bJ:
	cf = *(*int32)(unsafe.Add(a, uint32(C)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(C)+12))
	dm = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < dm {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = dm + 1
bL:
	dn = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < dn {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = dn + 1
bM:
	do = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < do {
		goto aw
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dp
	if dp != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aw:
	a3 = cf
	aM = cg
	dq = 2
	dr = c + 104
	goto bK
ah:
	m.Env.X_Py_Dealloc(m, dR)
	a = m.M
	b = dS
	s = dT
	goto o
bq:
	u = m.Env.PyObject_GetIter(m, l)
	a = m.M
	if u != 0 {
		goto bN
	}
	K = n
	x = l
	L = d
	N = o
	O = 238
	P = f
	Q = p
	R = k
	S = i
	T = g
	goto a
af:
	*(*int32)(unsafe.Add(a, uint32(ck))) = dJ + 1
	a5 = ck
	a6 = dK
	goto ag
bO:
	bL = *(*int32)(unsafe.Add(a, uint32(l)+16))
	dH = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < dH {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = dH + 1
bP:
	cj = *(*int32)(unsafe.Add(a, uint32(l)+20))
	dI = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741824 <= dI {
		a5 = cj
		a6 = bL
		goto ag
	}
	dJ = dI
	ck = cj
	dK = bL
	goto af
ae:
	if a4 < 3 {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 2
	hp = m.G1
	hq = m.G34
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	hs = m.Env.PyErr_Format(m, hr, hp+106534, c)
	a = m.M
	K = n
	x = l
	L = d
	N = o
	O = 238
	P = f
	Q = p
	R = k
	S = i
	T = g
	goto a
bp:
	dD = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if dD == 2 {
		goto bO
	}
	a4 = dD
	goto ae
bQ:
	dE = 238
	if a4 < 0 {
		K = n
		x = l
		L = d
		N = o
		O = dE
		P = f
		Q = p
		R = k
		S = i
		T = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = a4
	dF = m.G1
	if a4 == 1 {
		goto bR
	}
	dG = 29262
bS:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = dF + dG
	ht = m.G34
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	hv = m.Env.PyErr_Format(m, hu, dF+55352, c+16)
	a = m.M
	K = n
	x = l
	L = d
	N = o
	O = dE
	P = f
	Q = p
	R = k
	S = i
	T = g
	goto a
bR:
	dG = 107070
	goto bS
bN:
	dN = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dN {
		goto ax
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dO
	if dO != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ax:
	hw = *(*int32)(unsafe.Add(a, uint32(u)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(hw)+112))
	au = m.T0[cl].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	if au == 0 {
		f6 = 0
		goto am
	}
	a7 = m.T0[cl].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	if a7 == 0 {
		f6 = 1
		goto am
	}
	hx = m.T0[cl].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	hy = Fn2166(m, hx, 2)
	a = m.M
	if !(0 <= hy) {
		X = a7
		Y = n
		Z = d
		aa = o
		ab = 238
		ac = f
		ad = p
		ae = k
		af = i
		aL = g
		ag = u
		ah = au
		goto i
	}
	dP = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dP {
		b = a7
		s = au
		goto o
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dQ
	if dQ != 0 {
		b = a7
		s = au
		goto o
	}
	dR = u
	dS = a7
	dT = au
	goto ah
bt:
	d3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d3 == 0 {
		goto bT
	}
	hB = m.G20
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	hD = m.Env.PyErr_GivenExceptionMatches(m, d3, hC)
	a = m.M
	if hD == 0 {
		goto ao
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bT:
	d4 = Fn2074(m, cm)
	a = m.M
	if d4 == 0 {
		goto ao
	}
	D = d4
	goto ai
bu:
	hH = m.Env.PyObject_GetAttr(m, D, d5)
	a = m.M
	av = hH
	goto bv
bw:
	d7 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < d7 {
		goto ay
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = d8
	if d8 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ay:
	d9 = 0
	ea = Fn2198(m, b, av)
	a = m.M
	if !(d9 <= ea) {
		aN = av
		aO = 246
		aP = d9
		goto e
	}
	eb = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < eb {
		goto az
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = ec
	if ec != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
az:
	if ea != 0 {
		goto bU
	}
	e = s
	w = k
bV:
	h6 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if h6 != 0 {
		goto bW
	}
	A = i
	r = b
s:
	jg = m.G26
	if e == jg {
		goto aA
	}
	jh = m.G14
	if e == jh {
		goto aA
	}
	ji = m.G5
	if e != ji {
		goto bX
	}
aA:
	jj = m.G26
	fG = base.B2i32(e == jj)
bY:
	if fG != 0 {
		goto bZ
	}
	fH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fH {
		W = e
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = fH + 1
	W = e
k:
	fP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fP {
		goto aB
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fQ
	if fQ != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aB:
	fR = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fR {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = fR + 1
b0:
	fS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fS {
		goto aC
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fT
	if fT != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aC:
	fU = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bR = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if fU <= bR {
		goto aD
	}
	if bR <= fU>>1 {
		goto aD
	}
	fV = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fV {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = fV + 1
b1:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = bR + 1
	jm = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(jm+bR<<2))) = e
	n = e
	d = r
	o = r
	f = W
	p = b
	k = w
	i = A
	V = ch
	goto ab
bU:
	hI = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[27])))
	hJ = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ee = *(*int32)(unsafe.Add(a, uint32(hJ)+72))
	if ee == 0 {
		goto b2
	}
	hK = m.T0[ee].(func(*base.Module, int32, int32) int32)(m, s, ed)
	a = m.M
	v = hK
b3:
	a9 = 0
	ba = 247
	if v != 0 {
		goto b4
	}
	aN = 0
	aO = ba
	aP = a9
	goto e
b2:
	hL = m.Env.PyObject_GetAttr(m, s, ed)
	a = m.M
	v = hL
	goto b3
b4:
	hM = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[28])))
	hN = *(*int32)(unsafe.Add(a, uint32(v)+4))
	eg = *(*int32)(unsafe.Add(a, uint32(hN)+64))
	if eg == 0 {
		goto b5
	}
	hO = m.G1
	hP = m.Env.Py_EnterRecursiveCall(m, hO+14230)
	a = m.M
	if hP != 0 {
		aN = v
		aO = ba
		aP = a9
		goto e
	}
	eh = m.T0[eg].(func(*base.Module, int32, int32, int32) int32)(m, v, ef, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if eh != 0 {
		aw = eh
		goto aE
	}
	hQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if hQ != 0 {
		aN = v
		aO = ba
		aP = a9
		goto e
	}
	hR = m.G1
	hS = m.G24
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	m.Env.PyErr_SetString(m, hT, hR+53042)
	a = m.M
	aN = v
	aO = ba
	aP = a9
	goto e
aE:
	ek = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ek {
		goto aF
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = el
	if el != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aF:
	if k == 0 {
		goto R
	}
	em = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < em {
		goto R
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = en
	if en != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
R:
	hU = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[29])))
	hV = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	ep = *(*int32)(unsafe.Add(a, uint32(hV)+72))
	if ep == 0 {
		goto b6
	}
	hW = m.T0[ep].(func(*base.Module, int32, int32) int32)(m, aw, eo)
	a = m.M
	E = hW
b7:
	if E != 0 {
		goto b8
	}
	eq = 0
	cC = eq
	cD = 248
	cE = aw
	cF = a9
	cG = eq
	goto N
b5:
	ei = 0
	ej = m.Env.PyObject_Call(m, v, ef, ei)
	a = m.M
	if ej != 0 {
		aw = ej
		goto aE
	}
	cC = v
	cD = ba
	cE = k
	cF = 0
	cG = ei
	goto N
b6:
	hX = m.Env.PyObject_GetAttr(m, aw, eo)
	a = m.M
	E = hX
	goto b7
b8:
	hY = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[30])))
	hZ = *(*int32)(unsafe.Add(a, uint32(E)+4))
	es = *(*int32)(unsafe.Add(a, uint32(hZ)+64))
	if es == 0 {
		goto b9
	}
	cn = 248
	h0 = m.G1
	h1 = m.Env.Py_EnterRecursiveCall(m, h0+14230)
	a = m.M
	if h1 != 0 {
		bS = cn
		goto r
	}
	et = m.T0[es].(func(*base.Module, int32, int32, int32) int32)(m, E, er, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if et != 0 {
		ev = et
		goto aG
	}
	h2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h2 != 0 {
		bS = cn
		goto r
	}
	h3 = m.G1
	h4 = m.G24
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	m.Env.PyErr_SetString(m, h5, h3+53042)
	a = m.M
	bS = cn
	goto r
aG:
	ew = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ew {
		goto aH
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ex
	if ex != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aH:
	ey = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ey {
		goto aI
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ez
	if ez != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aI:
	e = ev
	w = aw
	goto bV
b9:
	eu = m.Env.PyObject_Call(m, E, er, int32(0))
	a = m.M
	if eu != 0 {
		ev = eu
		goto aG
	}
	bS = 248
	goto r
bW:
	h7 = m.G26
	if e == h7 {
		goto aJ
	}
	h8 = m.G14
	if e == h8 {
		goto aJ
	}
	h9 = m.G5
	if e != h9 {
		goto ca
	}
aJ:
	ia = m.G26
	eC = base.B2i32(e == ia)
cb:
	if eC != 0 {
		goto cc
	}
	eD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eD {
		q = e
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = eD + 1
	q = e
l:
	if i == 0 {
		goto S
	}
	eK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eK {
		goto S
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eL
	if eL != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
S:
	eM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eM {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eM + 1
cd:
	cp = 0
	id = m.G5
	eN = Fn2181(m, d, id)
	a = m.M
	if eN < cp {
		cB = cp
		goto O
	}
	if eN == 0 {
		goto ce
	}
	ie = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[31])))
	ig = m.G5
	if bd != ig {
		goto cf
	}
	ih = m.G5
	if d != ih {
		goto t
	}
	be = 0
u:
	eR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eR {
		goto aK
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eS
	if eS != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aK:
	if be == 0 {
		goto v
	}
	eT = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < eT {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = eT + 1
cg:
	bM = 0
	bN = 252
	ir = m.G5
	eU = Fn2198(m, b, ir)
	a = m.M
	if eU < bM {
		bn = bN
		bo = bM
		goto j
	}
	if eU != 0 {
		goto ch
	}
	is = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[31])))
	it = m.G5
	if bf != it {
		goto ci
	}
	iu = m.G5
	if b != iu {
		goto w
	}
	bg = 1
x:
	eY = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < eY {
		goto aL
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = eZ
	if eZ != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
aL:
	if bg != 0 {
		goto y
	}
c:
	A = q
	r = b
	goto s
ca:
	eA = 0
	eB = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if eA <= eB {
		eC = eB
		goto cb
	}
	f2 = 250
	f3 = eA
	goto ap
cc:
	eE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eE {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = eE + 1
cj:
	co = 0
	eF = 250
	bb = Fn2168(m, e, co, co)
	a = m.M
	if bb == 0 {
		bT = 0
		bU = e
		bV = b
		bW = d
		bX = b
		bY = eF
		bZ = f
		b0 = w
		b1 = i
		b2 = g
		b3 = co
		b4 = h
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = bb
	ib = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = h
	F = m.Env.PyObject_VectorcallMethod(m, ic, c+104, int32(-2147483646), int32(0))
	a = m.M
	eG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eG {
		goto aM
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eH
	if eH != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aM:
	eI = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < eI {
		goto aN
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = eJ
	if eJ != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
aN:
	if F == 0 {
		f2 = eF
		f3 = 0
		goto ap
	}
	bc = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bc {
		q = F
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bc + 1
	if bc == 1073741823 {
		q = F
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bc
	if bc != 0 {
		q = F
		goto l
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	q = F
	goto l
T:
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
	A = q
	r = cA
	goto s
aO:
	fy = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fy {
		goto aP
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fz
	if fz != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aP:
	jd = m.G5
	fA = *(*int32)(unsafe.Add(a, uint32(jd)))
	if 1073741823 < fA {
		goto ck
	}
	je = m.G5
	*(*int32)(unsafe.Add(a, uint32(je))) = fA + 1
ck:
	fB = *(*int32)(unsafe.Add(a, uint32(b)))
	jf = m.G5
	if 1073741823 < fB {
		A = q
		r = jf
		goto s
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = fC
	fD = m.G5
	if fC != 0 {
		A = q
		r = fD
		goto s
	}
	cz = b
	cA = fD
	goto T
aQ:
	if fr != 0 {
		goto c
	}
	fs = m.G1
	i6 = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[22])))
	cy = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[33])))
	i7 = *(*int32)(unsafe.Add(a, uint32(cy)+12))
	bk = m.Env.X_PyDict_GetItem_KnownHash(m, i6, cy, i7)
	a = m.M
	if bk == 0 {
		goto cl
	}
	ft = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < ft {
		z = bk
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = ft + 1
	z = bk
aR:
	fw = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bQ = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if fw <= bQ {
		goto aS
	}
	if bQ <= fw>>1 {
		goto aS
	}
	fx = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fx {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = fx + 1
cm:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = bQ + 1
	jb = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(jb+bQ<<2))) = z
	goto aO
v:
	e6 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e6 {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e6 + 1
cn:
	cu = 0
	bO = 255
	iI = m.G5
	e7 = Fn2181(m, b, iI)
	a = m.M
	if e7 < cu {
		bn = bO
		bo = cu
		goto j
	}
	if e7 == 0 {
		goto co
	}
	iJ = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[31])))
	iK = m.G5
	if bh != iK {
		goto cp
	}
	iL = m.G5
	if b != iL {
		goto z
	}
	bi = 0
A:
	fb = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < fb {
		goto aT
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = fc
	if fc != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
aT:
	if bi == 0 {
		goto c
	}
	iV = m.G26
	if f == iV {
		goto aU
	}
	iW = m.G14
	if f == iW {
		goto aU
	}
	iX = m.G5
	if f != iX {
		goto cq
	}
aU:
	iY = m.G26
	fh = base.B2i32(f == iY)
cr:
	if fh != 0 {
		goto c
	}
	fi = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[22])))
	cx = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[33])))
	i0 = *(*int32)(unsafe.Add(a, uint32(cx)+12))
	bj = m.Env.X_PyDict_GetItem_KnownHash(m, iZ, cx, i0)
	a = m.M
	if bj == 0 {
		goto cs
	}
	fj = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fj {
		y = bj
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = fj + 1
	y = bj
aV:
	fm = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bP = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if fm <= bP {
		goto aW
	}
	if bP <= fm>>1 {
		goto aW
	}
	fn = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fn {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = fn + 1
ct:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = bP + 1
	i4 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(i4+bP<<2))) = y
cu:
	fo = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fo {
		goto c
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fp
	if fp == 0 {
		cz = y
		cA = b
		goto T
	}
	goto c
ce:
	e4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < e4 {
		goto v
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = e5
	if e5 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto v
cv:
	iq = m.Env.PyUnicode_Equal(m, d, bd)
	a = m.M
	be = base.B2i32(iq == 0)
	goto u
t:
	G = m.Env.PyObject_RichCompare(m, d, bd, int32(3))
	a = m.M
	if G == 0 {
		cB = cp
		goto O
	}
	il = m.G26
	if G == il {
		goto aX
	}
	im = m.G14
	if G == im {
		goto aX
	}
	in = m.G5
	if G != in {
		goto cw
	}
aX:
	io = m.G26
	cr = base.B2i32(G == io)
cx:
	eO = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eO {
		goto aY
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eP
	if eP != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aY:
	eQ = 0
	if cr < eQ {
		cB = eQ
		goto O
	}
	be = cr
	goto u
cf:
	cq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ii = m.G25
	if cq == ii {
		goto t
	}
	ij = m.G27
	if cq != ij {
		goto cy
	}
	if d != bd {
		goto t
	}
	be = 0
	goto u
cy:
	ik = m.G33
	if cq != ik {
		goto t
	}
	if d != bd {
		goto cv
	}
	be = 0
	goto u
cw:
	ip = m.Env.PyObject_IsTrue(m, G)
	a = m.M
	cr = ip
	goto cx
y:
	iE = m.G26
	if q == iE {
		goto aZ
	}
	iF = m.G14
	if q == iF {
		goto aZ
	}
	iG = m.G5
	if q != iG {
		goto cz
	}
aZ:
	iH = m.G26
	fr = base.B2i32(q == iH)
	goto aQ
ch:
	e0 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e0 {
		goto y
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e1
	if e1 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto y
cA:
	iD = m.Env.PyUnicode_Equal(m, b, bf)
	a = m.M
	bg = base.B2i32(iD != 0)
	goto x
w:
	H = m.Env.PyObject_RichCompare(m, b, bf, int32(2))
	a = m.M
	if H == 0 {
		bn = bN
		bo = bM
		goto j
	}
	iy = m.G26
	if H == iy {
		goto a0
	}
	iz = m.G14
	if H == iz {
		goto a0
	}
	iA = m.G5
	if H != iA {
		goto cB
	}
a0:
	iB = m.G26
	ct = base.B2i32(H == iB)
cC:
	eV = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eV {
		goto a1
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eW
	if eW != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
a1:
	eX = 0
	if eX <= ct {
		bg = ct
		goto x
	}
	fY = b
	fZ = bN
	f0 = 0
	f1 = eX
	goto aq
ci:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+4))
	iv = m.G25
	if cs == iv {
		goto w
	}
	iw = m.G27
	if cs != iw {
		goto cD
	}
	if b != bf {
		goto w
	}
	bg = 1
	goto x
cD:
	ix = m.G33
	if cs != ix {
		goto w
	}
	if b != bf {
		goto cA
	}
	bg = 1
	goto x
cB:
	iC = m.Env.PyObject_IsTrue(m, H)
	a = m.M
	ct = iC
	goto cC
cz:
	e2 = 0
	e3 = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if e2 <= e3 {
		fr = e3
		goto aQ
	}
	ax = e2
	ay = bN
	az = 0
	goto b
cq:
	ff = 0
	fg = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if ff <= fg {
		fh = fg
		goto cr
	}
	ax = 0
	ay = bO
	az = ff
	goto b
co:
	fd = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < fd {
		goto c
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = fe
	if fe == 0 {
		cz = b
		cA = b
		goto T
	}
	goto c
cE:
	iU = m.Env.PyUnicode_Equal(m, b, bh)
	a = m.M
	bi = base.B2i32(iU == 0)
	goto A
z:
	I = m.Env.PyObject_RichCompare(m, b, bh, int32(3))
	a = m.M
	if I == 0 {
		bn = bO
		bo = cu
		goto j
	}
	iP = m.G26
	if I == iP {
		goto a2
	}
	iQ = m.G14
	if I == iQ {
		goto a2
	}
	iR = m.G5
	if I != iR {
		goto cF
	}
a2:
	iS = m.G26
	cw = base.B2i32(I == iS)
cG:
	e8 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < e8 {
		goto a3
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = e9
	if e9 != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
a3:
	fa = 0
	if cw < fa {
		bn = bO
		bo = fa
		goto j
	}
	bi = cw
	goto A
cp:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+4))
	iM = m.G25
	if cv == iM {
		goto z
	}
	iN = m.G27
	if cv != iN {
		goto cH
	}
	if b != bh {
		goto z
	}
	bi = 0
	goto A
cH:
	iO = m.G33
	if cv != iO {
		goto z
	}
	if b != bh {
		goto cE
	}
	bi = 0
	goto A
cF:
	iT = m.Env.PyObject_IsTrue(m, I)
	a = m.M
	cw = iT
	goto cG
a4:
	fq = 0
	ax = fq
	ay = 256
	az = fq
	goto b
cs:
	fk = m.Env.PyErr_Occurred(m)
	a = m.M
	if fk == 0 {
		goto cI
	}
	i1 = m.G20
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	i3 = m.Env.PyErr_GivenExceptionMatches(m, fk, i2)
	a = m.M
	if i3 == 0 {
		goto a4
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cI:
	fl = Fn2074(m, cx)
	a = m.M
	if fl == 0 {
		goto a4
	}
	y = fl
	goto aV
aW:
	i5 = m.Env.PyList_Append(m, j, y)
	a = m.M
	if i5 != -1 {
		goto cu
	}
	aA = y
	aB = e
	aC = q
	aD = b
	aE = d
	aF = b
	aG = 0
	aH = 256
	aI = f
	aJ = w
	aK = g
	goto h
cl:
	fu = m.Env.PyErr_Occurred(m)
	a = m.M
	if fu == 0 {
		goto cJ
	}
	i8 = m.G20
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	ja = m.Env.PyErr_GivenExceptionMatches(m, fu, i9)
	a = m.M
	if ja == 0 {
		goto ar
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cJ:
	fv = Fn2074(m, cy)
	a = m.M
	if fv == 0 {
		goto ar
	}
	z = fv
	goto aR
aS:
	jc = m.Env.PyList_Append(m, j, z)
	a = m.M
	if jc != -1 {
		goto aO
	}
	ax = z
	ay = 253
	az = bM
	goto b
bX:
	fE = 0
	fF = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if fE <= fF {
		fG = fF
		goto bY
	}
	aA = fE
	aB = e
	aC = A
	aD = b
	aE = d
	aF = r
	aG = 0
	aH = 257
	aI = f
	aJ = w
	aK = g
	goto h
bZ:
	fI = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fI {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = fI + 1
cK:
	fJ = 257
	bl = Fn2168(m, e, -1, 1)
	a = m.M
	if bl == 0 {
		aA = 0
		aB = e
		aC = A
		aD = b
		aE = d
		aF = r
		aG = h
		aH = fJ
		aI = f
		aJ = w
		aK = g
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = bl
	jk = m.G1
	jl = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = h
	J = m.Env.PyObject_VectorcallMethod(m, jl, c+104, int32(-2147483646), int32(0))
	a = m.M
	fK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fK {
		goto a5
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fL
	if fL != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
a5:
	fM = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < fM {
		goto a6
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = fN
	if fN != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
a6:
	if J == 0 {
		fO = 0
		aA = fO
		aB = e
		aC = A
		aD = b
		aE = d
		aF = r
		aG = fO
		aH = fJ
		aI = f
		aJ = w
		aK = g
		goto h
	}
	bm = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bm {
		W = J
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bm + 1
	if bm == 1073741823 {
		W = J
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bm
	if bm != 0 {
		W = J
		goto k
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	W = J
	goto k
aD:
	jn = m.Env.PyList_Append(m, j, e)
	a = m.M
	if jn != -1 {
		n = e
		d = r
		o = r
		f = W
		p = b
		k = w
		i = A
		V = ch
		goto ab
	}
	goto bC
bA:
	ga = 107070
	goto bB
bx:
	bT = aA
	bU = aB
	bV = aD
	bW = aE
	bX = aF
	bY = aH
	bZ = aI
	b0 = aJ
	b1 = aC
	b2 = aK
	b3 = aG
	b4 = 0
	goto q
}
func Fn4933(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var gZ, b, cW, g0, bR, cX, g1, g2, c, cY, cZ, c0, g3, g4, g5, g6 int32
	var g7, c1, c2, bS, g8, g9, ha, hb, c3, c4, hc, bT, hd, aC, c5, c6 int32
	var he, hf, hg, c7, x, hh, c8, hi, c9, hj, hk, V, a9, da, db, dc int32
	var y, dd, de, df, dg, dh, hl, bU, hm, aD, di, dj, hn, ho, hp, dk int32
	var z, hq, hr, bV, bW, dl, dm, dn, do, au, dp, aE, dq, dr, w, ds int32
	var dt, du, dv, bX, hs, ht, hu, hv, dw, dx, T, ba, hw, hx, hy, dy int32
	var dz, dA, hz, dB, hA, dC, dD, dE, dF, e, dG, hB, bY, hC, aF, dH int32
	var dI, hD, hE, hF, dJ, A, hG, hH, bZ, b0, dK, dL, dM, dN, dO, aG int32
	var av, dP, dQ, f, dR, dS, dT, dU, b1, dV, dW, hI, hJ, dX, dY, bb int32
	var dZ, hK, d0, b2, d1, d2, aH, hL, hM, hN, hO, b3, d3, d4, d5, hP int32
	var hQ, hR, bc, d6, b4, d7, d8, b5, d9, aI, aJ, ea, eb, n, ec, ed int32
	var hS, b6, W, aK, ee, hT, hU, b7, ef, eg, eh, ei, ej, h, g, ek int32
	var hV, b8, hW, aL, el, em, hX, hY, hZ, en, B, h0, eo, h1, ep, h2 int32
	var h3, X, aw, eq, er, es, et, eu, bd, h4, h5, be, h6, h7, aM, ax int32
	var ev, ew, ex, h8, b9, h9, aN, ey, ez, ia, ib, ic, eA, C, id, ie int32
	var ca, cb, eB, eC, eD, eE, aO, ay, eF, eG, eH, eI, eJ, eK, eL, eM int32
	var eN, eO, d, j, k, l, ig, ih, ii, eP, ij, eQ, ik, il, az, eR int32
	var im, in, eS, eT, io, ip, cc, iq, ir, eU, i, eV, is, cd, it, aP int32
	var eW, eX, iu, iv, iw, eY, D, ix, eZ, iy, e0, iz, iA, Y, ce, cf int32
	var cg, ch, ci, cj, ck, cl, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa int32
	var cm, fb, fc, fd, fe, ff, iB, fg, iC, fh, iD, iE, p, iF, iG, iH int32
	var iI, fi, fj, fk, fl, fm, iJ, fn, iK, fo, iL, iM, Z, iN, fp, fq int32
	var fr, iO, cn, iP, aQ, fs, ft, iQ, iR, iS, fu, o, iT, fv, iU, fw int32
	var iV, iW, E, co, bf, iX, fx, iY, fy, iZ, i0, F, i1, fz, i2, fA int32
	var i3, i4, U, fB, fC, fD, i5, fE, i6, fF, i7, i8, aa, i9, ja, cp int32
	var cq, fG, fH, fI, fJ, ab, fK, aA, fL, jb, ac, fM, fN, fO, fP, fQ int32
	var fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1, aB, f2, f3, f4, f5 int32
	var f6, f7, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, bg int32
	var bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, f8, f9, aR, aS int32
	var aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, ga, gb, gc, cE, cF, gd int32
	var ge, gf, jc, gg, gh, jd, je, jf, cG, gi, gj, gk, gl, gm, gn, gp int32
	var gq, gr, cH, cI, ad, G, H, I, J, K, L, N, O, P, Q, R int32
	var S, gs, gt, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, ae, gu, gv int32
	var cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, bD, bE, bF, bG, bH, bI int32
	var bJ, bK, bL, bM, gw, gx, af, ag, ah, ai, aj, ak, al, am, an, gy int32
	var gz, gA, gB, gC, gD, ao, ap, aq, ar, as, at, gE, gF, cT, cU, cV int32
	var gG, q, r, s, t, u, v, gH, a3, bN, a4, a5, a6, a7, gI, gJ int32
	var gK, gL, gM, gN, gO, gP, gQ, gR, bO, gS, gT, bP, gU, gV, bQ, gW int32
	var gX, gY, a8 int32
	var jg int64
	_, _, _, _, _, _ = g7, hb, hy, hO, hR, jf
	gZ = m.G0
	b = gZ - 144
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	cW = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = g0
	jg = *(*int64)(unsafe.Add(a, uint32(cW)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = jg
	if l3 == 0 {
		goto F
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bR < 0 {
		goto d
	}
	if bR == 0 {
		goto F
	}
	if l2 != 0 {
		goto G
	}
	cX = 0
	g1 = m.G1
	g2 = Fn4926(m, l3, l1+l2<<2, b+112, b+104, cX, bR, g1+11126)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if g2 < cX {
		goto aN
	}
	if c != 0 {
		goto aO
	}
	cZ = b + 112
aP:
	c0 = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c0 + 11126
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = g4
	g5 = m.G16
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	g7 = m.Env.PyErr_Format(m, g6, c0+96562, b+48)
	a = m.M
aN:
	if c == 0 {
		goto d
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c1 {
		goto d
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c2
	if c2 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
d:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bQ == 0 {
		goto k
	}
	gW = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < gW {
		goto k
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = gX
	if gX != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
k:
	gY = m.G1
	Fn4659(m, gY+11099, 171, gY+1823)
	a = m.M
	a8 = 0
f:
	m.G0 = b + 144
	return a8
H:
	if a6 == 0 {
		goto l
	}
	gI = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < gI {
		goto l
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = gJ
	if gJ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
l:
	if a3 == 0 {
		goto m
	}
	gK = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < gK {
		goto m
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = gL
	if gL != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
m:
	if a4 == 0 {
		goto n
	}
	gM = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < gM {
		goto n
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = gN
	if gN != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
n:
	if a7 == 0 {
		goto o
	}
	gO = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < gO {
		goto o
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = gP
	if gP != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
o:
	gQ = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < gQ {
		goto I
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = gR
	if gR != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
I:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bO == 0 {
		goto p
	}
	gS = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < gS {
		goto p
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = gT
	if gT != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
p:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bP == 0 {
		a8 = a5
		goto f
	}
	gU = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < gU {
		a8 = a5
		goto f
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = gV
	if gV != 0 {
		a8 = a5
		goto f
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
	a8 = a5
	goto f
a:
	gH = m.G1
	Fn4659(m, gH+11099, t, gH+1823)
	a = m.M
	a3 = q
	bN = r
	a4 = s
	a5 = 0
	a6 = u
	a7 = v
	goto H
q:
	gG = 0
	q = cT
	r = c
	s = gG
	t = cU
	u = cV
	v = gG
	goto a
J:
	gF = 0
	cT = gF
	cU = gE
	cV = gF
	goto q
K:
	gE = 174
	goto J
L:
	gE = 175
	goto J
r:
	cT = bX
	cU = 175
	cV = 0
	goto q
M:
	cT = bX
	cU = 176
	cV = e
	goto q
b:
	q = ar
	r = ao
	s = as
	t = ap
	u = aq
	v = at
	goto a
g:
	if al == 0 {
		goto s
	}
	gy = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < gy {
		goto s
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = gz
	if gz != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
s:
	if am == 0 {
		goto t
	}
	gA = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < gA {
		goto t
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = gB
	if gB != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
t:
	if an == 0 {
		ao = af
		ap = ag
		aq = ah
		ar = ai
		as = aj
		at = ak
		goto b
	}
	gC = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < gC {
		ao = af
		ap = ag
		aq = ah
		ar = ai
		as = aj
		at = ak
		goto b
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = gD
	if gD != 0 {
		ao = af
		ap = ag
		aq = ah
		ar = ai
		as = aj
		at = ak
		goto b
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	ao = af
	ap = ag
	aq = ah
	ar = ai
	as = aj
	at = ak
	goto b
N:
	gw = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < gw {
		af = bE
		ag = bF
		ah = bG
		ai = bH
		aj = bI
		ak = bJ
		al = bK
		am = bL
		an = bM
		goto g
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = gx
	if gx != 0 {
		af = bE
		ag = bF
		ah = bG
		ai = bH
		aj = bI
		ak = bJ
		al = bK
		am = bL
		an = bM
		goto g
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
	af = bE
	ag = bF
	ah = bG
	ai = bH
	aj = bI
	ak = bJ
	al = bK
	am = bL
	an = bM
	goto g
O:
	if cJ == 0 {
		af = cK
		ag = cL
		ah = cM
		ai = cN
		aj = cO
		ak = cP
		al = cQ
		am = cR
		an = cS
		goto g
	}
	bD = cJ
	bE = cK
	bF = cL
	bG = cM
	bH = cN
	bI = cO
	bJ = cP
	bK = cQ
	bL = cR
	bM = cS
	goto N
h:
	if ae == 0 {
		goto u
	}
	gu = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gu {
		goto u
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = gv
	if gv != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
u:
	cJ = bC
	cK = bt
	cL = bu
	cM = bv
	cN = bw
	cO = bx
	cP = by
	cQ = bz
	cR = bA
	cS = bB
	goto O
c:
	gs = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < gs {
		bt = G
		bu = H
		bv = J
		bw = K
		bx = L
		by = N
		bz = O
		bA = P
		bB = Q
		bC = R
		ae = S
		goto h
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = gt
	if gt != 0 {
		bt = G
		bu = H
		bv = J
		bw = K
		bx = L
		by = N
		bz = O
		bA = P
		bB = Q
		bC = R
		ae = S
		goto h
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	bt = G
	bu = H
	bv = J
	bw = K
	bx = L
	by = N
	bz = O
	bA = P
	bB = Q
	bC = R
	ae = S
	goto h
v:
	ad = 0
	G = c
	H = cH
	I = f
	J = e
	K = ad
	L = ad
	N = ad
	O = cI
	P = ad
	Q = ad
	R = ad
	S = ad
	goto c
P:
	gr = 0
	cJ = gi
	cK = gj
	cL = gk
	cM = gl
	cN = gm
	cO = gn
	cP = gp
	cQ = gr
	cR = gr
	cS = gq
	goto O
Q:
	ge = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ge {
		goto R
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = gf
	if gf != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
R:
	jc = Fn4931(m)
	a = m.M
	if jc != 0 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = gd
	gg = m.G1
	if W != 0 {
		goto aR
	}
	gh = 29262
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = gg + gh
	jd = m.G34
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	jf = m.Env.PyErr_Format(m, je, gg+55352, b+96)
	a = m.M
aQ:
	cG = 0
	gi = W
	gj = c
	gk = 176
	gl = e
	gm = 0
	gn = cG
	gp = cG
	gq = cG
	goto P
w:
	q = h
	r = c
	s = g
	t = 181
	u = e
	v = 0
	goto a
x:
	q = k
	r = d
	s = l
	t = cE
	u = j
	v = cF
	goto a
y:
	ao = d
	ap = 186
	aq = j
	ar = k
	as = l
	at = i
	goto b
S:
	gc = 0
	bD = ga
	bE = d
	bF = gb
	bG = j
	bH = k
	bI = l
	bJ = i
	bK = 0
	bL = gc
	bM = gc
	goto N
T:
	ao = d
	ap = 188
	aq = j
	ar = k
	as = l
	at = i
	goto b
aT:
	a3 = k
	bN = d
	a4 = l
	a5 = fN
	a6 = j
	a7 = i
	goto H
i:
	if aT == 0 {
		bt = aR
		bu = aS
		bv = aU
		bw = aV
		bx = aW
		by = aX
		bz = aY
		bA = aZ
		bB = a0
		bC = a1
		ae = a2
		goto h
	}
	G = aR
	H = aS
	I = aT
	J = aU
	K = aV
	L = aW
	N = aX
	O = aY
	P = aZ
	Q = a0
	R = a1
	S = a2
	goto c
U:
	f8 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < f8 {
		aR = bg
		aS = bi
		aT = bj
		aU = bk
		aV = bl
		aW = bm
		aX = bn
		aY = bo
		aZ = bp
		a0 = bq
		a1 = br
		a2 = bs
		goto i
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = f9
	if f9 != 0 {
		aR = bg
		aS = bi
		aT = bj
		aU = bk
		aV = bl
		aW = bm
		aX = bn
		aY = bo
		aZ = bp
		a0 = bq
		a1 = br
		a2 = bs
		goto i
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
	aR = bg
	aS = bi
	aT = bj
	aU = bk
	aV = bl
	aW = bm
	aX = bn
	aY = bo
	aZ = bp
	a0 = bq
	a1 = br
	a2 = bs
	goto i
V:
	cD = 0
	if cs == cD {
		aR = cr
		aS = ct
		aT = cu
		aU = cv
		aV = cw
		aW = cx
		aX = cy
		aY = cz
		aZ = cA
		a0 = cB
		a1 = cD
		a2 = cC
		goto i
	}
	bg = cr
	bh = cs
	bi = ct
	bj = cu
	bk = cv
	bl = cw
	bm = cx
	bn = cy
	bo = cz
	bp = cA
	bq = cB
	br = cD
	bs = cC
	goto U
aU:
	fb = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fb {
		goto W
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fc
	if fc != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
W:
	fd = m.Env.PyObject_IsInstance(m, d, Y)
	a = m.M
	if fd != -1 {
		goto aV
	}
	ga = Y
	gb = 186
	goto S
X:
	cm = 0
	bg = e1
	bh = e2
	bi = e3
	bj = e4
	bk = e5
	bl = e6
	bm = e7
	bn = e8
	bo = cm
	bp = cm
	bq = cm
	br = e9
	bs = fa
	goto U
z:
	cl = 0
	e1 = ce
	e2 = cf
	e3 = cg
	e4 = cl
	e5 = ch
	e6 = ci
	e7 = cj
	e8 = ck
	e9 = cl
	fa = cl
	goto X
Y:
	ig = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[37])))
	if ih == 0 {
		goto Z
	}
	ii = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[38])))
	ij = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eQ = *(*int32)(unsafe.Add(a, uint32(ij)+72))
	if eQ == 0 {
		goto aW
	}
	ik = m.T0[eQ].(func(*base.Module, int32, int32) int32)(m, d, eP)
	a = m.M
	az = ik
aX:
	eR = 182
	if az != 0 {
		goto aY
	}
	cE = eR
	cF = 0
	goto x
aa:
	dz = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dz {
		goto ab
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dA
	if dA != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ab:
	if dy == 0 {
		goto aZ
	}
	hz = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[39])))
	hA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(hA)+72))
	if dC == 0 {
		goto a0
	}
	dD = m.T0[dC].(func(*base.Module, int32, int32) int32)(m, c, dB)
	a = m.M
	if dD == 0 {
		goto r
	}
	e = dD
A:
	dG = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[40])))
	bY = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[41])))
	hC = *(*int32)(unsafe.Add(a, uint32(bY)+12))
	aF = m.Env.X_PyDict_GetItem_KnownHash(m, hB, bY, hC)
	a = m.M
	if aF == 0 {
		goto a1
	}
	dH = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dH {
		A = aF
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = dH + 1
	A = aF
ac:
	hG = *(*int32)(unsafe.Add(a, uint32(A)+4))
	hH = m.G32
	if hG == hH {
		goto a2
	}
	dO = b + 116
	aG = A
	av = 0
	dP = -2147483647
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = av
	dQ = 0
	f = Fn4655(m, aG, dO, dP, dQ)
	a = m.M
	if av == dQ {
		goto B
	}
	dR = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dR {
		goto B
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dS
	if dS != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
B:
	dT = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dT {
		goto ad
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dU
	if dU != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
ad:
	b1 = 0
	if f != 0 {
		goto a4
	}
	dV = 0
	q = dV
	r = c
	s = dV
	t = 176
	u = e
	v = b1
	goto a
G:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	ba = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ba + 11126
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ba + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ba + 29262
	hw = m.G16
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	hy = m.Env.PyErr_Format(m, hx, ba+106450, b+16)
	a = m.M
	goto d
a5:
	c3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= c3 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = c3 + 1
a6:
	c4 = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[40])))
	bT = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[42])))
	hd = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	aC = m.Env.X_PyDict_GetItem_KnownHash(m, hc, bT, hd)
	a = m.M
	if aC == 0 {
		goto a7
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < c5 {
		x = aC
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = c5 + 1
	x = aC
ae:
	hh = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[43])))
	hi = *(*int32)(unsafe.Add(a, uint32(x)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(hi)+72))
	if c9 == 0 {
		goto a8
	}
	hj = m.T0[c9].(func(*base.Module, int32, int32) int32)(m, x, c8)
	a = m.M
	V = hj
a9:
	if V != 0 {
		goto ba
	}
	a9 = 0
	ce = c
	cf = x
	cg = 174
	ch = a9
	ci = a9
	cj = a9
	ck = a9
	goto z
F:
	if l2 != 0 {
		goto G
	}
	bS = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bS + 11126
	g8 = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g8
	g9 = m.G16
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	hb = m.Env.PyErr_Format(m, ha, bS+96562, b)
	a = m.M
	goto d
aO:
	cY = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if cY != 0 {
		goto a5
	}
	cZ = b + 112 | 4
	goto aP
a7:
	c6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c6 == 0 {
		goto bb
	}
	he = m.G20
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	hg = m.Env.PyErr_GivenExceptionMatches(m, c6, hf)
	a = m.M
	if hg == 0 {
		goto K
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bb:
	c7 = Fn4666(m, bT)
	a = m.M
	if c7 == 0 {
		goto K
	}
	x = c7
	goto ae
a8:
	hk = m.Env.PyObject_GetAttr(m, x, c8)
	a = m.M
	V = hk
	goto a9
ba:
	da = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < da {
		goto af
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = db
	if db != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
af:
	dc = m.Env.PyObject_IsInstance(m, c, V)
	a = m.M
	if dc == -1 {
		y = 0
		G = c
		H = 174
		I = V
		J = y
		K = y
		L = y
		N = y
		O = y
		P = y
		Q = y
		R = y
		S = y
		goto c
	}
	dd = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dd {
		goto ag
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = de
	if de != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ag:
	df = 0
	if dc != df {
		dg = 0
		d = c
		j = dg
		k = dg
		l = df
		goto Y
	}
	dh = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[40])))
	bU = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[44])))
	hm = *(*int32)(unsafe.Add(a, uint32(bU)+12))
	aD = m.Env.X_PyDict_GetItem_KnownHash(m, hl, bU, hm)
	a = m.M
	if aD == 0 {
		goto bc
	}
	di = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < di {
		z = aD
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = di + 1
	z = aD
ah:
	hq = *(*int32)(unsafe.Add(a, uint32(z)+4))
	hr = m.G32
	if hq == hr {
		goto bd
	}
	au = 0
	dp = b + 116
	aE = z
	dq = -2147483647
be:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = au
	dr = 0
	w = Fn4655(m, aE, dp, dq, dr)
	a = m.M
	if au == dr {
		goto C
	}
	ds = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < ds {
		goto C
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dt
	if dt != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
C:
	du = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < du {
		goto ai
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dv
	if dv != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
ai:
	bX = 0
	if w == bX {
		goto r
	}
	hs = m.G26
	if w == hs {
		goto aj
	}
	ht = m.G14
	if w == ht {
		goto aj
	}
	hu = m.G5
	if w != hu {
		goto bf
	}
aj:
	hv = m.G26
	dy = base.B2i32(w == hv)
	goto aa
bc:
	dj = m.Env.PyErr_Occurred(m)
	a = m.M
	if dj == 0 {
		goto bg
	}
	hn = m.G20
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	hp = m.Env.PyErr_GivenExceptionMatches(m, dj, ho)
	a = m.M
	if hp == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bg:
	dk = Fn4666(m, bU)
	a = m.M
	if dk == 0 {
		goto L
	}
	z = dk
	goto ah
bd:
	bV = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(z)+12))
	dl = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < dl {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = dl + 1
bh:
	dm = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < dm {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = dm + 1
bi:
	dn = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dn {
		goto ak
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = do
	if do != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ak:
	au = bW
	dp = b + 112
	aE = bV
	dq = 2
	goto be
bf:
	dw = 0
	dx = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	if dw <= dx {
		dy = dx
		goto aa
	}
	T = 0
	cr = c
	cs = w
	ct = 175
	cu = T
	cv = T
	cw = T
	cx = T
	cy = T
	cz = dw
	cA = T
	cB = T
	cC = T
	goto V
aZ:
	dF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dF {
		e = c
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dF + 1
	e = c
	goto A
a0:
	dE = m.Env.PyObject_GetAttr(m, c, dB)
	a = m.M
	if dE == 0 {
		goto r
	}
	e = dE
	goto A
a1:
	dI = m.Env.PyErr_Occurred(m)
	a = m.M
	if dI == 0 {
		goto bj
	}
	hD = m.G20
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	hF = m.Env.PyErr_GivenExceptionMatches(m, dI, hE)
	a = m.M
	if hF == 0 {
		goto M
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bj:
	dJ = Fn4666(m, bY)
	a = m.M
	if dJ == 0 {
		goto M
	}
	A = dJ
	goto ac
a2:
	bZ = *(*int32)(unsafe.Add(a, uint32(A)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	dK = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < dK {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = dK + 1
bk:
	dL = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < dL {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = dL + 1
bl:
	dM = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dM {
		goto al
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dN
	if dN != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
al:
	dO = b + 112
	aG = bZ
	av = b0
	dP = 2
	goto a3
a4:
	dW = *(*int32)(unsafe.Add(a, uint32(f)+4))
	hI = m.G13
	if dW == hI {
		goto bm
	}
	hJ = m.G11
	if dW != hJ {
		goto bn
	}
	dX = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if dX != 2 {
		aH = dX
		goto am
	}
	dY = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(dY)))
	dZ = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < dZ {
		d0 = dY
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = dZ + 1
	hK = *(*int32)(unsafe.Add(a, uint32(f)+12))
	d0 = hK
bo:
	b2 = *(*int32)(unsafe.Add(a, uint32(d0)+4))
	d1 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if d1 <= 1073741823 {
		d8 = bb
		b5 = b2
		d9 = d1
		goto an
	}
	aI = bb
	aJ = b2
ao:
	ea = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ea {
		h = aI
		g = aJ
		goto j
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eb
	if eb == 0 {
		eh = aI
		ei = aJ
		ej = f
		goto ap
	}
	h = aI
	g = aJ
j:
	ek = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[40])))
	b8 = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[42])))
	hW = *(*int32)(unsafe.Add(a, uint32(b8)+12))
	aL = m.Env.X_PyDict_GetItem_KnownHash(m, hV, b8, hW)
	a = m.M
	if aL == 0 {
		goto bp
	}
	el = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < el {
		B = aL
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = el + 1
	B = aL
aq:
	h0 = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[43])))
	h1 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	ep = *(*int32)(unsafe.Add(a, uint32(h1)+72))
	if ep == 0 {
		goto bq
	}
	h2 = m.T0[ep].(func(*base.Module, int32, int32) int32)(m, B, eo)
	a = m.M
	X = h2
br:
	if X != 0 {
		goto bs
	}
	aw = 0
	G = c
	H = 177
	I = B
	J = e
	K = h
	L = g
	N = aw
	O = aw
	P = aw
	Q = aw
	R = aw
	S = aw
	goto c
ap:
	m.Env.X_Py_Dealloc(m, ej)
	a = m.M
	h = eh
	g = ei
	goto j
bt:
	ec = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ec {
		goto ar
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ed
	if ed != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ar:
	hS = *(*int32)(unsafe.Add(a, uint32(n)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(hS)+112))
	W = m.T0[b6].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if W != 0 {
		goto bu
	}
	gd = 0
	goto Q
as:
	cH = 176
	cI = 0
	goto v
bn:
	n = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if n != 0 {
		goto bt
	}
	goto as
an:
	*(*int32)(unsafe.Add(a, uint32(b5))) = d9 + 1
	aI = d8
	aJ = b5
	goto ao
bv:
	bc = *(*int32)(unsafe.Add(a, uint32(f)+16))
	d6 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < d6 {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = d6 + 1
bw:
	b4 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	d7 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741824 <= d7 {
		aI = bc
		aJ = b4
		goto ao
	}
	d8 = bc
	b5 = b4
	d9 = d7
	goto an
am:
	if aH < 3 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 2
	hL = m.G1
	hM = m.G34
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	hO = m.Env.PyErr_Format(m, hN, hL+106534, b+64)
	a = m.M
	goto as
bm:
	d2 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if d2 == 2 {
		goto bv
	}
	aH = d2
	goto am
bx:
	b3 = 0
	d3 = 176
	if aH < b3 {
		cH = d3
		cI = b3
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aH
	d4 = m.G1
	if aH == 1 {
		goto by
	}
	d5 = 29262
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d4 + d5
	hP = m.G34
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	hR = m.Env.PyErr_Format(m, hQ, d4+55352, b+80)
	a = m.M
	cH = d3
	cI = b3
	goto v
by:
	d5 = 107070
	goto bz
bu:
	aK = m.T0[b6].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if aK == 0 {
		gd = 1
		goto Q
	}
	ee = 0
	hT = m.T0[b6].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	hU = Fn4934(m, hT, 2)
	a = m.M
	if !(ee <= hU) {
		b7 = 0
		e1 = c
		e2 = aK
		e3 = 176
		e4 = b7
		e5 = e
		e6 = ee
		e7 = b7
		e8 = b7
		e9 = W
		fa = n
		goto X
	}
	ef = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ef {
		h = W
		g = aK
		goto j
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eg
	if eg != 0 {
		h = W
		g = aK
		goto j
	}
	eh = W
	ei = aK
	ej = n
	goto ap
bp:
	em = m.Env.PyErr_Occurred(m)
	a = m.M
	if em == 0 {
		goto at
	}
	hX = m.G20
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	hZ = m.Env.PyErr_GivenExceptionMatches(m, em, hY)
	a = m.M
	if hZ != 0 {
		goto bA
	}
	q = h
	r = c
	s = g
	t = 177
	u = e
	v = b1
	goto a
at:
	en = Fn4666(m, b8)
	a = m.M
	if en != 0 {
		B = en
		goto aq
	}
	q = h
	r = c
	s = g
	t = 177
	u = e
	v = b1
	goto a
bA:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto at
bq:
	h3 = m.Env.PyObject_GetAttr(m, B, eo)
	a = m.M
	X = h3
	goto br
bs:
	eq = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eq {
		goto au
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = er
	if er != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
au:
	es = m.Env.PyObject_IsInstance(m, g, X)
	a = m.M
	if es == -1 {
		ce = c
		cf = X
		cg = 177
		ch = e
		ci = h
		cj = g
		ck = 0
		goto z
	}
	et = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < et {
		goto av
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = eu
	if eu != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
av:
	if es != 0 {
		goto bB
	}
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bd
	h4 = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = h5
	be = 178
	h6 = m.G16
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	aM = Fn4655(m, h7, b+116, -2147483647, bd)
	a = m.M
	if aM == bd {
		q = h
		r = c
		s = g
		t = be
		u = e
		v = bd
		goto a
	}
	ax = 0
	Fn4693(m, aM, ax, ax, ax)
	a = m.M
	ev = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < ev {
		q = h
		r = c
		s = g
		t = be
		u = e
		v = ax
		goto a
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = ew
	if ew != 0 {
		q = h
		r = c
		s = g
		t = be
		u = e
		v = ax
		goto a
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	q = h
	r = c
	s = g
	t = be
	u = e
	v = ax
	goto a
bB:
	ex = m.G1
	h8 = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[40])))
	b9 = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[46])))
	h9 = *(*int32)(unsafe.Add(a, uint32(b9)+12))
	aN = m.Env.X_PyDict_GetItem_KnownHash(m, h8, b9, h9)
	a = m.M
	if aN == 0 {
		goto bC
	}
	ey = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ey {
		C = aN
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = ey + 1
	C = aN
aw:
	id = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ie = m.G32
	if id == ie {
		goto bD
	}
	aO = C
	ay = 0
	eF = b + 116
	eG = -2147483646
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ay
	eH = 0
	eI = Fn4655(m, aO, eF, eG, eH)
	a = m.M
	if ay == eH {
		goto D
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < eJ {
		goto D
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = eK
	if eK != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
D:
	eL = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < eL {
		goto ax
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = eM
	if eM != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
ax:
	if eI == 0 {
		goto w
	}
	eN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eN {
		goto ay
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eO
	if eO != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ay:
	d = eI
	j = e
	k = h
	l = g
	goto Y
bC:
	ez = m.Env.PyErr_Occurred(m)
	a = m.M
	if ez == 0 {
		goto bF
	}
	ia = m.G20
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	ic = m.Env.PyErr_GivenExceptionMatches(m, ez, ib)
	a = m.M
	if ic == 0 {
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bF:
	eA = Fn4666(m, b9)
	a = m.M
	if eA == 0 {
		goto w
	}
	C = eA
	goto aw
bD:
	ca = *(*int32)(unsafe.Add(a, uint32(C)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(C)+12))
	eB = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < eB {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = eB + 1
bG:
	eC = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < eC {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = eC + 1
bH:
	eD = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eD {
		goto az
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eE
	if eE != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
az:
	aO = ca
	ay = cb
	eF = b + 112
	eG = 3
	goto bE
Z:
	eU = 0
	i = m.Env.PyList_New(m, eU)
	a = m.M
	if i != 0 {
		goto bI
	}
	cE = 185
	cF = eU
	goto x
aW:
	il = m.Env.PyObject_GetAttr(m, d, eP)
	a = m.M
	az = il
	goto aX
aY:
	im = *(*int32)(unsafe.Add(a, uint32(az)+4))
	in = *(*int32)(unsafe.Add(a, uint32(im)+64))
	eS = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < eS {
		goto aA
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = eT
	if eT != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aA:
	if in != 0 {
		goto Z
	}
	io = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[47])))
	cc = 0
	iq = m.G12
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	Fn4693(m, ir, ip, cc, cc)
	a = m.M
	cE = eR
	cF = cc
	goto x
bI:
	eV = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[40])))
	cd = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[42])))
	it = *(*int32)(unsafe.Add(a, uint32(cd)+12))
	aP = m.Env.X_PyDict_GetItem_KnownHash(m, is, cd, it)
	a = m.M
	if aP == 0 {
		goto bJ
	}
	eW = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eW {
		D = aP
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = eW + 1
	D = aP
aB:
	ix = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[48])))
	iy = *(*int32)(unsafe.Add(a, uint32(D)+4))
	e0 = *(*int32)(unsafe.Add(a, uint32(iy)+72))
	if e0 == 0 {
		goto bK
	}
	iz = m.T0[e0].(func(*base.Module, int32, int32) int32)(m, D, eZ)
	a = m.M
	Y = iz
bL:
	if Y != 0 {
		goto aU
	}
	ce = d
	cf = D
	cg = 186
	ch = j
	ci = k
	cj = l
	ck = i
	goto z
bJ:
	eX = m.Env.PyErr_Occurred(m)
	a = m.M
	if eX == 0 {
		goto bM
	}
	iu = m.G20
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	iw = m.Env.PyErr_GivenExceptionMatches(m, eX, iv)
	a = m.M
	if iw == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bM:
	eY = Fn4666(m, cd)
	a = m.M
	if eY == 0 {
		goto y
	}
	D = eY
	goto aB
bK:
	iA = m.Env.PyObject_GetAttr(m, D, eZ)
	a = m.M
	Y = iA
	goto bL
aV:
	fe = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fe {
		goto aC
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ff
	if ff != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aC:
	if fd == 0 {
		goto e
	}
	iB = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[49])))
	iC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fh = *(*int32)(unsafe.Add(a, uint32(iC)+72))
	if fh == 0 {
		goto bN
	}
	iD = m.T0[fh].(func(*base.Module, int32, int32) int32)(m, d, fg)
	a = m.M
	p = iD
bO:
	if p == 0 {
		goto y
	}
	iF = m.G26
	if p == iF {
		goto aD
	}
	iG = m.G14
	if p == iG {
		goto aD
	}
	iH = m.G5
	if p != iH {
		goto bP
	}
aD:
	iI = m.G26
	fk = base.B2i32(p == iI)
bQ:
	fl = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fl {
		goto aE
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fm
	if fm != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aE:
	if fk == 0 {
		goto e
	}
	iJ = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[49])))
	iK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fo = *(*int32)(unsafe.Add(a, uint32(iK)+72))
	if fo == 0 {
		goto bR
	}
	iL = m.T0[fo].(func(*base.Module, int32, int32) int32)(m, d, fn)
	a = m.M
	Z = iL
bS:
	if Z != 0 {
		goto bT
	}
	ao = d
	ap = 187
	aq = j
	ar = k
	as = l
	at = i
	goto b
e:
	fr = m.G1
	iO = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[40])))
	cn = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[50])))
	iP = *(*int32)(unsafe.Add(a, uint32(cn)+12))
	aQ = m.Env.X_PyDict_GetItem_KnownHash(m, iO, cn, iP)
	a = m.M
	if aQ == 0 {
		goto bU
	}
	fs = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fs {
		o = aQ
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fs + 1
	o = aQ
aF:
	iT = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[38])))
	iU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fw = *(*int32)(unsafe.Add(a, uint32(iU)+72))
	if fw == 0 {
		goto bV
	}
	iV = m.T0[fw].(func(*base.Module, int32, int32) int32)(m, d, fv)
	a = m.M
	E = iV
bW:
	co = 0
	if E != 0 {
		goto bX
	}
	bf = 0
	G = d
	H = 190
	I = o
	J = j
	K = k
	L = l
	N = i
	O = bf
	P = bf
	Q = co
	R = bf
	S = bf
	goto c
bN:
	iE = m.Env.PyObject_GetAttr(m, d, fg)
	a = m.M
	p = iE
	goto bO
bP:
	fi = 0
	fj = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if fi <= fj {
		fk = fj
		goto bQ
	}
	gi = p
	gj = d
	gk = 186
	gl = j
	gm = k
	gn = l
	gp = i
	gq = fi
	goto P
bR:
	iM = m.Env.PyObject_GetAttr(m, d, fn)
	a = m.M
	Z = iM
	goto bS
bT:
	iN = m.Env.PyList_Extend(m, i, Z)
	a = m.M
	if iN == -1 {
		ga = Z
		gb = 187
		goto S
	}
	fp = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fp {
		goto e
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fq
	if fq != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	goto e
bU:
	ft = m.Env.PyErr_Occurred(m)
	a = m.M
	if ft == 0 {
		goto bY
	}
	iQ = m.G20
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	iS = m.Env.PyErr_GivenExceptionMatches(m, ft, iR)
	a = m.M
	if iS == 0 {
		goto T
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bY:
	fu = Fn4666(m, cn)
	a = m.M
	if fu == 0 {
		goto T
	}
	o = fu
	goto aF
bV:
	iW = m.Env.PyObject_GetAttr(m, d, fv)
	a = m.M
	E = iW
	goto bW
bX:
	iX = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[51])))
	iY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fy = *(*int32)(unsafe.Add(a, uint32(iY)+72))
	if fy == 0 {
		goto bZ
	}
	iZ = m.T0[fy].(func(*base.Module, int32, int32) int32)(m, d, fx)
	a = m.M
	F = iZ
b0:
	if F != 0 {
		goto b1
	}
	fB = 191
	fC = 0
b2:
	fD = 0
	G = d
	H = fB
	I = o
	J = j
	K = k
	L = l
	N = i
	O = fC
	P = fD
	Q = co
	R = fD
	S = E
	goto c
bZ:
	i0 = m.Env.PyObject_GetAttr(m, d, fx)
	a = m.M
	F = i0
	goto b0
b3:
	i5 = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[52])))
	i6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fF = *(*int32)(unsafe.Add(a, uint32(i6)+72))
	if fF == 0 {
		goto b4
	}
	i7 = m.T0[fF].(func(*base.Module, int32, int32) int32)(m, d, fE)
	a = m.M
	aa = i7
b5:
	if aa != 0 {
		goto b6
	}
	G = d
	H = 193
	I = o
	J = j
	K = k
	L = l
	N = i
	O = F
	P = U
	Q = co
	R = 0
	S = E
	goto c
b1:
	i1 = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[53])))
	i2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fA = *(*int32)(unsafe.Add(a, uint32(i2)+72))
	if fA == 0 {
		goto b7
	}
	i3 = m.T0[fA].(func(*base.Module, int32, int32) int32)(m, d, fz)
	a = m.M
	U = i3
b8:
	if U != 0 {
		goto b3
	}
	fB = 192
	fC = F
	goto b2
b7:
	i4 = m.Env.PyObject_GetAttr(m, d, fz)
	a = m.M
	U = i4
	goto b8
b4:
	i8 = m.Env.PyObject_GetAttr(m, d, fE)
	a = m.M
	aa = i8
	goto b5
b6:
	i9 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ja = m.G32
	if i9 == ja {
		goto b9
	}
	ab = 0
	fK = b + 112 | 4
	aA = o
	fL = -2147483648
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cY
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ab
	jb = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[54])))
	if ac != 0 {
		goto cb
	}
	f2 = ab
	f3 = aA
	f4 = F
	f5 = U
	f6 = aa
	f7 = E
cc:
	cr = d
	cs = f2
	ct = 188
	cu = f3
	cv = j
	cw = k
	cx = l
	cy = i
	cz = f4
	cA = f5
	cB = f6
	cC = f7
	goto V
b9:
	cp = *(*int32)(unsafe.Add(a, uint32(o)+8))
	cq = *(*int32)(unsafe.Add(a, uint32(o)+12))
	fG = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < fG {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = fG + 1
cd:
	fH = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < fH {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = fH + 1
ce:
	fI = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fI {
		goto aG
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fJ
	if fJ != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aG:
	ab = cq
	fK = b + 112
	aA = cp
	fL = 1
	goto ca
cb:
	fM = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fM {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = fM + 1
cf:
	fN = m.Env.PyObject_Vectorcall(m, aA, fK, fL, ac)
	a = m.M
	if ab == 0 {
		goto E
	}
	fO = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fO {
		goto E
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fP
	if fP != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
E:
	fQ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fQ {
		goto aH
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fR
	if fR != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aH:
	fS = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fS {
		goto aI
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fT
	if fT != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aI:
	fU = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fU {
		goto aJ
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fV
	if fV != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aJ:
	fW = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fW {
		goto aK
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fX
	if fX != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aK:
	fY = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fY {
		goto aL
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fZ
	if fZ != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aL:
	f0 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < f0 {
		goto aM
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = f1
	if f1 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aM:
	if fN != 0 {
		goto aT
	}
	aB = 0
	f2 = aB
	f3 = aB
	f4 = aB
	f5 = aB
	f6 = aB
	f7 = aB
	goto cc
aR:
	gh = 107070
	goto aS
}
func Fn5021(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c4, hO, b, hP, b3, b4, c5, hQ, hR, I, a5, hS, hT, hU, a6, c6 int32
	var b5, c7, h, c8, a7, hV, hW, hX, c9, da, db, hY, b6, hZ, aw, dc int32
	var dd, h0, h1, h2, de, B, h3, h4, b7, b8, df, dg, dh, di, U, ax int32
	var dj, dk, dl, p, dm, dn, do, dp, dq, h5, h6, dr, ds, dt, a8, h7 int32
	var du, dv, a9, h8, ba, b9, bb, bc, dw, bd, d, ay, V, az, q, j int32
	var e, f, k, l, h9, ia, dx, ib, ca, dy, cb, dz, cc, dA, cd, dB int32
	var dC, ic, id, ie, dD, dE, dF, ig, ce, ih, aA, dG, dH, ii, ij, ik int32
	var dI, r, E, dJ, dK, dL, dM, il, im, in, io, be, aB, dN, dO, dP int32
	var dQ, dR, dS, W, c, dT, dU, ip, iq, dV, bf, dW, ir, is, dX, dY int32
	var dZ, it, cf, d0, iu, iv, n, d1, d2, d3, iw, cg, ix, aC, d4, d5 int32
	var iy, iz, iA, d6, C, iB, iC, ch, ci, d7, d8, d9, ea, eb, aD, X int32
	var ec, ed, Y, ee, ef, eg, eh, cj, ei, iD, ck, iE, aE, ej, ek, iF int32
	var iG, iH, el, Z, em, en, eo, ep, eq, iI, cl, iJ, aF, er, es, iK int32
	var iL, iM, et, D, iN, iO, cm, cn, eu, ev, ew, ex, aG, ey, aa, ez int32
	var eA, ab, eB, eC, eD, eE, co, cp, s, eF, eG, iP, iQ, aH, bg, eH int32
	var eI, cq, eJ, eK, iR, iS, iT, bh, eL, eM, eN, eO, eP, iU, iV, iW int32
	var eQ, eR, eS, eT, eU, eV, g, i, eW, iX, cr, iY, aI, eX, eY, iZ int32
	var i0, i1, eZ, w, e0, i2, cs, i3, aJ, e1, e2, i4, i5, i6, e3, x int32
	var e4, i7, ct, i8, aK, e5, e6, i9, ja, jb, e7, J, jc, jd, cu, cv int32
	var e8, e9, fa, fb, fc, fd, ac, K, je, L, fe, aL, ff, fg, fh, fi int32
	var fj, fk, fl, fm, cw, fn, fo, fp, jf, jg, cx, cy, fq, fr, fs, ft int32
	var ad, aM, fu, fv, fw, o, fx, fy, fz, fA, fB, fC, fD, fE, bi, jh int32
	var ji, F, fF, bj, fG, jj, fH, fI, N, jk, jl, fJ, fK, fL, fM, O int32
	var fN, jm, aN, jn, jo, jp, jq, jr, G, fO, fP, fQ, fR, fS, js, cz int32
	var jt, aO, fT, aP, fU, fV, fW, fX, fY, ju, jv, jw, fZ, y, jx, f0 int32
	var jy, f1, jz, jA, ae, f2, cA, jB, jC, cB, cC, f3, f4, f5, f6, af int32
	var f7, f8, aQ, f9, ag, ga, gb, gc, gd, ge, gf, cD, gg, gh, gi, gj int32
	var z, gk, gl, gm, gn, gp, gq, gr, jD, cE, jE, aR, gs, gt, jF, jG int32
	var jH, gu, A, t, cF, gv, gw, gx, gy, gz, gA, gB, jI, jJ, jK, jL int32
	var u, gC, gD, gE, gF, gG, gH, gI, gJ, gK, bk, gL, jM, jN, aS, jO int32
	var jP, jQ, jR, jS, gM, gN, cG, gO, gP, cH, gQ, gR, gS, gT, gU, cI int32
	var cJ, cK, cL, cM, cN, cO, cP, gV, gW, gX, gY, gZ, g0, g1, g2, g3 int32
	var g4, g5, g6, g7, cQ, bl, cR, cS, cT, cU, cV, aT, g8, g9, v, bm int32
	var bn, ah, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, ha, hb, by, bz int32
	var bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, hc, hd, he, cW, cX, cY int32
	var cZ, c0, c1, ai, aj, ak, al, am, an, ao, ap, aU, aV, aW, aX, aY int32
	var aZ, a0, a1, a2, c2, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU int32
	var bV, hf, hg, P, bW, Q, R, bX, bY, bZ, b0, b1, S, T, hh, hi int32
	var hj, hk, hl, hm, hn, ho, hp, hq, hr, a3, hs, ht, hu, hv, hw, hx int32
	var hy, aq, ar, as, at, au, av, hz, hA, hB, hC, hD, hE, hF, hG, hH int32
	var hI, hJ, hK, H, b2, hL, hM, hN, a4 int32
	var jT, c3 int64
	_, _, _, _, _ = hU, hX, iW, jk, jS
	c4 = 0
	hO = m.G0
	b = hO - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c4
	hP = m.G1
	jT = *(*int64)(unsafe.Add(a, uint32(hP)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = jT
	if l3 == c4 {
		goto O
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if b3 < 0 {
		goto a
	}
	if b3 == 0 {
		goto O
	}
	switch l2 {
	case 0:
		goto P
	case 1:
		goto be
	default:
	}
bf:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	a7 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a7 + 18895
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a7 + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a7 + 107070
	hV = m.G16
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	hX = m.Env.PyErr_Format(m, hW, a7+106450, b+32)
	a = m.M
a:
	hN = m.G1
	Fn4659(m, hN+18868, 1123, hN+1823)
	a = m.M
	a4 = 0
g:
	m.G0 = b + 112
	return a4
c:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if b2 == 0 {
		a4 = H
		goto g
	}
	hL = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < hL {
		a4 = H
		goto g
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = hM
	if hM != 0 {
		a4 = H
		goto g
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
	a4 = H
	goto g
bg:
	db = m.G1
	hY = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[40])))
	b6 = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[56])))
	hZ = *(*int32)(unsafe.Add(a, uint32(b6)+12))
	aw = m.Env.X_PyDict_GetItem_KnownHash(m, hY, b6, hZ)
	a = m.M
	if aw == 0 {
		goto bh
	}
	dc = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dc {
		B = aw
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = dc + 1
	B = aw
Q:
	h3 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	h4 = m.G32
	if h3 == h4 {
		goto bi
	}
	U = 0
	ax = B
	dj = b + 100
	dk = -2147483647
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = U
	dl = 0
	p = Fn4655(m, ax, dj, dk, dl)
	a = m.M
	if U == dl {
		goto k
	}
	dm = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dm {
		goto k
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dn
	if dn != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
k:
	do = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < do {
		goto R
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dp
	if dp != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
R:
	if p == 0 {
		goto l
	}
	dq = *(*int32)(unsafe.Add(a, uint32(p)+4))
	h5 = m.G11
	if dq == h5 {
		goto bk
	}
	h6 = m.G13
	if dq != h6 {
		goto bl
	}
bk:
	dr = *(*int32)(unsafe.Add(a, uint32(p)))
	if dr <= 1073741823 {
		goto bm
	}
	bd = 0
	d = p
	ay = 0
m:
	V = b + 100
	az = 0
	q = bd
	j = az
	e = az
	f = az
	k = az
	l = az
d:
	if ay != 0 {
		goto bn
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ia = m.G11
	dx = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if h9 != ia {
		goto bo
	}
	if dx <= q {
		goto h
	}
	ib = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ca = *(*int32)(unsafe.Add(a, uint32(ib+q<<2)))
	dy = *(*int32)(unsafe.Add(a, uint32(ca)))
	if dy < 1073741824 {
		cc = ca
		dA = dy
		goto S
	}
	cd = ca
T:
	W = q + 1
	c = cd
bp:
	if j == 0 {
		goto n
	}
	dT = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dT {
		goto n
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dU
	if dU != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
n:
	ip = m.G5
	iq = *(*int32)(unsafe.Add(a, uint32(ip)+4))
	if c != iq {
		goto bq
	}
	dV = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bf = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if dV <= bf {
		goto U
	}
	if bf <= dV>>1 {
		goto U
	}
	dW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dW {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dW + 1
br:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = bf + 1
	ir = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(ir+bf<<2))) = c
	q = W
	j = c
	goto d
bs:
	if I == 0 {
		goto a
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < c9 {
		goto a
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = da
	if da != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	goto a
o:
	c7 = 0
	h = m.Env.PyList_New(m, c7)
	a = m.M
	if h != 0 {
		goto bg
	}
	c8 = m.G1
	Fn4659(m, c8+18868, 1124, c8+1823)
	a = m.M
	H = c7
	goto c
O:
	if l2 != 1 {
		goto bf
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	c6 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < c6 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = c6 + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a6
	b5 = a6
	goto o
P:
	hQ = m.G1
	hR = Fn4926(m, l3, l1+l2<<2, b+96, b+92, l2, b3, hQ+18895)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if hR < 0 {
		goto bs
	}
	if l2 != 0 {
		b5 = I
		goto o
	}
	if I != 0 {
		b5 = I
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	a5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a5 + 18895
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a5 + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a5 + 107070
	hS = m.G16
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	hU = m.Env.PyErr_Format(m, hT, a5+106450, b+64)
	a = m.M
	goto a
be:
	b4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	c5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < c5 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = c5 + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b4
	goto P
p:
	hz = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < hz {
		goto V
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = hA
	if hA != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
V:
	if ar == 0 {
		goto q
	}
	hB = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < hB {
		goto q
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = hC
	if hC != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
q:
	if av == 0 {
		goto r
	}
	hD = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < hD {
		goto r
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = hE
	if hE != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
r:
	if au == 0 {
		goto s
	}
	hF = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < hF {
		goto s
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = hG
	if hG != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
s:
	if at == 0 {
		goto t
	}
	hH = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < hH {
		goto t
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = hI
	if hI != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
t:
	if as == 0 {
		H = aq
		goto c
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < hJ {
		H = aq
		goto c
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = hK
	if hK != 0 {
		H = aq
		goto c
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	H = aq
	goto c
W:
	hy = m.G1
	Fn4659(m, hy+18868, hs, hy+1823)
	a = m.M
	aq = 0
	ar = ht
	as = hu
	at = hv
	au = hw
	av = hx
	goto p
l:
	a3 = 0
	hs = 1125
	ht = a3
	hu = a3
	hv = a3
	hw = a3
	hx = a3
	goto W
bh:
	dd = m.Env.PyErr_Occurred(m)
	a = m.M
	if dd == 0 {
		goto bv
	}
	h0 = m.G20
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	h2 = m.Env.PyErr_GivenExceptionMatches(m, dd, h1)
	a = m.M
	if h2 == 0 {
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bv:
	de = Fn4666(m, b6)
	a = m.M
	if de == 0 {
		goto l
	}
	B = de
	goto Q
bi:
	b7 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	df = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < df {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = df + 1
bw:
	dg = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < dg {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = dg + 1
bx:
	dh = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dh {
		goto X
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = di
	if di != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
X:
	U = b8
	ax = b7
	dj = b + 96
	dk = 2
	goto bj
i:
	if R == 0 {
		goto u
	}
	hh = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < hh {
		goto u
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = hi
	if hi != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
u:
	if T == 0 {
		goto v
	}
	hj = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < hj {
		goto v
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = hk
	if hk != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
v:
	if P == 0 {
		goto w
	}
	hl = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < hl {
		goto w
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = hm
	if hm != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
w:
	if Q == 0 {
		goto x
	}
	hn = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < hn {
		goto x
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ho
	if ho != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
x:
	if S == 0 {
		goto y
	}
	hp = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < hp {
		goto y
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = hq
	if hq != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
y:
	hr = m.G1
	Fn4659(m, hr+18868, bX, hr+1823)
	a = m.M
	aq = 0
	ar = bW
	as = bY
	at = bZ
	au = b0
	av = b1
	goto p
Y:
	hf = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < hf {
		P = bK
		bW = bL
		Q = bN
		R = bO
		bX = bP
		bY = bQ
		bZ = bR
		b0 = bS
		b1 = bT
		S = bU
		T = bV
		goto i
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = hg
	if hg != 0 {
		P = bK
		bW = bL
		Q = bN
		R = bO
		bX = bP
		bY = bQ
		bZ = bR
		b0 = bS
		b1 = bT
		S = bU
		T = bV
		goto i
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
	P = bK
	bW = bL
	Q = bN
	R = bO
	bX = bP
	bY = bQ
	bZ = bR
	b0 = bS
	b1 = bT
	S = bU
	T = bV
	goto i
e:
	c2 = 0
	bK = c2
	bL = aU
	bM = aV
	bN = c2
	bO = aW
	bP = aX
	bQ = aY
	bR = aZ
	bS = a0
	bT = a1
	bU = c2
	bV = a2
	goto Y
b:
	aU = ai
	aV = aj
	aW = ak
	aX = al
	aY = am
	aZ = an
	a0 = ao
	a1 = ap
	a2 = 0
	goto e
z:
	ai = cW
	aj = cX
	ak = cY
	al = cZ
	am = e
	an = f
	ao = c1
	ap = c0
	goto b
Z:
	cW = c
	cX = d
	cY = 0
	cZ = hc
	c0 = hd
	c1 = he
	goto z
aa:
	ai = c
	aj = d
	ak = 0
	al = 1131
	am = e
	an = f
	ao = n
	ap = c
	goto b
A:
	if bA == 0 {
		P = by
		bW = bz
		Q = bB
		R = bC
		bX = bD
		bY = bE
		bZ = bF
		b0 = bG
		b1 = bH
		S = bI
		T = bJ
		goto i
	}
	bK = by
	bL = bz
	bM = bA
	bN = bB
	bO = bC
	bP = bD
	bQ = bE
	bR = bF
	bS = bG
	bT = bH
	bU = bI
	bV = bJ
	goto Y
j:
	ha = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ha {
		goto ab
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = hb
	if hb != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
ab:
	by = bv
	bz = bm
	bA = bn
	bB = bu
	bC = bx
	bD = bo
	bE = bp
	bF = bq
	bG = br
	bH = bs
	bI = bt
	bJ = bw
	goto A
ac:
	g8 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < g8 {
		goto ad
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = g9
	if g9 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
ad:
	v = 0
	if cR == v {
		by = v
		bz = aT
		bA = cQ
		bB = v
		bC = v
		bD = cS
		bE = cT
		bF = cU
		bG = cV
		bH = aT
		bI = v
		bJ = v
		goto A
	}
	bm = aT
	bn = cQ
	ah = cR
	bo = cS
	bp = cT
	bq = cU
	br = cV
	bs = aT
	bt = v
	bu = v
	bv = v
	bw = v
	bx = v
	goto j
ae:
	if 1073741823 < b9 {
		bd = ba
		d = bb
		ay = bc
		goto m
	}
	dw = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dw
	if dw != 0 {
		bd = ba
		d = bb
		ay = bc
		goto m
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	bd = ba
	d = bb
	ay = bc
	goto m
bl:
	a8 = m.Env.PyObject_GetIter(m, p)
	a = m.M
	if a8 != 0 {
		goto by
	}
	dv = 0
bz:
	a9 = 0
	cQ = dv
	bl = p
	cR = 0
	cS = 1125
	cT = a9
	cU = a9
	cV = a9
	aT = a9
	goto ac
bm:
	ds = dr + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = ds
	dt = 0
	ba = dt
	b9 = ds
	bb = p
	bc = dt
	goto ae
bA:
	h8 = *(*int32)(unsafe.Add(a, uint32(p)))
	ba = -1
	b9 = h8
	bb = a8
	bc = du
	goto ae
by:
	h7 = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	du = *(*int32)(unsafe.Add(a, uint32(h7)+112))
	if du != 0 {
		goto bA
	}
	dv = a8
	goto bz
af:
	cQ = d
	bl = g5
	cR = g6
	cS = g7
	cT = e
	cU = f
	cV = n
	aT = c
	goto ac
ag:
	g5 = Y
	g6 = 0
	g7 = 1131
	goto af
ah:
	ai = c
	aj = d
	ak = cj
	al = 1132
	am = e
	an = f
	ao = n
	ap = c
	goto b
ai:
	aU = c
	aV = d
	aW = 0
	aX = co
	aY = e
	aZ = f
	a0 = n
	a1 = c
	a2 = cp
	goto e
aj:
	cW = c
	cX = d
	cY = cj
	cZ = 1133
	c0 = g
	c1 = i
	goto z
ak:
	bm = c
	bn = d
	ah = w
	bo = g0
	bp = e
	bq = f
	br = i
	bs = g
	bt = g1
	bu = g2
	bv = g3
	bw = g4
	bx = 0
	goto j
al:
	gZ = 0
	g0 = gW
	g1 = gX
	g2 = gY
	g3 = gZ
	g4 = gZ
	goto ak
am:
	gV = 0
	gW = 1133
	gX = gV
	gY = gV
	goto al
an:
	gW = 1133
	gX = 0
	gY = x
	goto al
B:
	aU = c
	aV = d
	aW = F
	aX = fU
	aY = e
	aZ = o
	a0 = i
	a1 = g
	a2 = bi
	goto e
C:
	bm = c
	bn = d
	ah = cI
	bo = cJ
	bp = cK
	bq = o
	br = i
	bs = g
	bt = cL
	bu = cM
	bv = cN
	bw = cO
	bx = cP
	goto j
ao:
	cI = G
	cJ = gQ
	cK = e
	cL = gR
	cM = gS
	cN = gT
	cO = gU
	cP = 0
	goto C
ap:
	cH = 0
	gQ = gO
	gR = gP
	gS = cH
	gT = cH
	gU = cH
	goto ao
aq:
	gO = 1137
	gP = 0
	goto ap
ar:
	cG = 0
	cI = G
	cJ = 1135
	cK = e
	cL = cD
	cM = cG
	cN = cG
	cO = cG
	cP = ag
	goto C
bB:
	ai = c
	aj = d
	ak = 0
	al = 1139
	am = z
	an = o
	ao = i
	ap = g
	goto b
as:
	cW = j
	cX = dR
	cY = 0
	cZ = dS
	c0 = k
	c1 = l
	goto z
h:
	dD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dD {
		goto at
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dE
	if dE != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
at:
	dF = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[40])))
	ce = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[57])))
	ih = *(*int32)(unsafe.Add(a, uint32(ce)+12))
	aA = m.Env.X_PyDict_GetItem_KnownHash(m, ig, ce, ih)
	a = m.M
	if aA == 0 {
		goto bC
	}
	dG = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dG {
		r = aA
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = dG + 1
	r = aA
au:
	E = m.Env.PyList_AsTuple(m, h)
	a = m.M
	if E != 0 {
		goto bD
	}
	dR = r
	dS = 1140
	goto as
bn:
	dB = m.T0[ay].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if dB != 0 {
		W = q
		c = dB
		goto bp
	}
	dC = m.Env.PyErr_Occurred(m)
	a = m.M
	if dC == 0 {
		goto h
	}
	ic = m.G15
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	ie = Fn4694(m, dC, id)
	a = m.M
	if ie != 0 {
		goto bE
	}
	dR = d
	dS = 1125
	goto as
S:
	*(*int32)(unsafe.Add(a, uint32(cc))) = dA + 1
	cd = cc
	goto T
bo:
	if dx <= q {
		goto h
	}
	cb = *(*int32)(unsafe.Add(a, uint32(d+16+q<<2)))
	dz = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < dz {
		cd = cb
		goto T
	}
	cc = cb
	dA = dz
	goto S
bE:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
av:
	hs = 1140
	ht = j
	hu = e
	hv = f
	hw = l
	hx = k
	goto W
bC:
	dH = m.Env.PyErr_Occurred(m)
	a = m.M
	if dH == 0 {
		goto bF
	}
	ii = m.G20
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	ik = m.Env.PyErr_GivenExceptionMatches(m, dH, ij)
	a = m.M
	if ik == 0 {
		goto av
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bF:
	dI = Fn4666(m, ce)
	a = m.M
	if dI == 0 {
		goto av
	}
	r = dI
	goto au
bD:
	dJ = *(*int32)(unsafe.Add(a, uint32(r)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)+52))
	dL = *(*int32)(unsafe.Add(a, uint32(dJ)+56))
	if dL == 0 {
		goto aw
	}
	dM = *(*int32)(unsafe.Add(a, uint32(dL)+4))
	if dM == 0 {
		goto aw
	}
	il = m.T0[dM].(func(*base.Module, int32, int32) int32)(m, r, E)
	a = m.M
	be = il
ax:
	if be != 0 {
		goto bG
	}
	aB = 0
	bm = j
	bn = r
	ah = E
	bo = 1140
	bp = e
	bq = f
	br = l
	bs = k
	bt = aB
	bu = aB
	bv = aB
	bw = aB
	bx = aB
	goto j
aw:
	if dK == 0 {
		goto bH
	}
	im = *(*int32)(unsafe.Add(a, uint32(dK)+12))
	if im != 0 {
		in = Fn4973(m, r, E)
		a = m.M
		be = in
		goto ax
	}
bH:
	io = Fn4974(m, r, E)
	a = m.M
	be = io
	goto ax
bG:
	dN = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dN {
		goto ay
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dO
	if dO != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ay:
	dP = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dP {
		goto az
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dQ
	if dQ != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
az:
	aq = be
	ar = j
	as = e
	at = f
	au = l
	av = k
	goto p
bq:
	dX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dX {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dX + 1
bI:
	if k == 0 {
		goto D
	}
	dY = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dY {
		goto D
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dZ
	if dZ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
D:
	it = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[58])))
	d0 = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < d0 {
		n = cf
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = d0 + 1
	iu = m.G1
	iv = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[58])))
	n = iv
bJ:
	if l == 0 {
		goto E
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < d1 {
		goto E
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = d2
	if d2 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
E:
	d3 = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[40])))
	cg = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[59])))
	ix = *(*int32)(unsafe.Add(a, uint32(cg)+12))
	aC = m.Env.X_PyDict_GetItem_KnownHash(m, iw, cg, ix)
	a = m.M
	if aC == 0 {
		goto bK
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < d4 {
		C = aC
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = d4 + 1
	C = aC
aA:
	iB = *(*int32)(unsafe.Add(a, uint32(C)+4))
	iC = m.G32
	if iB == iC {
		goto bL
	}
	eb = -2147483647
	aD = C
	X = 0
	ec = V
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = X
	ed = 0
	Y = Fn4655(m, aD, ec, eb, ed)
	a = m.M
	if X == ed {
		goto F
	}
	ee = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ee {
		goto F
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ef
	if ef != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
F:
	eg = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eg {
		goto aB
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = eh
	if eh != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aB:
	cj = 0
	if Y != 0 {
		goto bN
	}
	ai = c
	aj = d
	ak = cj
	al = 1131
	am = e
	an = f
	ao = n
	ap = c
	goto b
U:
	is = m.Env.PyList_Append(m, h, c)
	a = m.M
	if is != -1 {
		q = W
		j = c
		goto d
	}
	hc = 1127
	hd = k
	he = l
	goto Z
bK:
	d5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d5 == 0 {
		goto bO
	}
	iy = m.G20
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	iA = m.Env.PyErr_GivenExceptionMatches(m, d5, iz)
	a = m.M
	if iA == 0 {
		goto aa
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bO:
	d6 = Fn4666(m, cg)
	a = m.M
	if d6 == 0 {
		goto aa
	}
	C = d6
	goto aA
bL:
	ch = *(*int32)(unsafe.Add(a, uint32(C)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(C)+12))
	d7 = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < d7 {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = d7 + 1
bP:
	d8 = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < d8 {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = d8 + 1
bQ:
	d9 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < d9 {
		goto aC
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ea
	if ea != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aC:
	eb = 2
	aD = ch
	X = ci
	ec = b + 96
	goto bM
bN:
	ei = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[40])))
	ck = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[60])))
	iE = *(*int32)(unsafe.Add(a, uint32(ck)+12))
	aE = m.Env.X_PyDict_GetItem_KnownHash(m, iD, ck, iE)
	a = m.M
	if aE == 0 {
		goto bR
	}
	ej = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < ej {
		Z = aE
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = ej + 1
	Z = aE
aD:
	em = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < em {
		goto aE
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = en
	if en != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aE:
	eo = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < eo {
		goto aF
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ep
	if ep != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aF:
	if Y == Z {
		goto bS
	}
	g = c
	i = n
G:
	eW = m.G1
	iX = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[40])))
	cr = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[61])))
	iY = *(*int32)(unsafe.Add(a, uint32(cr)+12))
	aI = m.Env.X_PyDict_GetItem_KnownHash(m, iX, cr, iY)
	a = m.M
	if aI == 0 {
		goto bT
	}
	eX = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < eX {
		w = aI
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = eX + 1
	w = aI
aG:
	e0 = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[40])))
	cs = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[62])))
	i3 = *(*int32)(unsafe.Add(a, uint32(cs)+12))
	aJ = m.Env.X_PyDict_GetItem_KnownHash(m, i2, cs, i3)
	a = m.M
	if aJ == 0 {
		goto bU
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < e1 {
		x = aJ
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = e1 + 1
	x = aJ
aH:
	e4 = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[40])))
	ct = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[63])))
	i8 = *(*int32)(unsafe.Add(a, uint32(ct)+12))
	aK = m.Env.X_PyDict_GetItem_KnownHash(m, i7, ct, i8)
	a = m.M
	if aK == 0 {
		goto bV
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < e5 {
		J = aK
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = e5 + 1
	J = aK
aI:
	jc = *(*int32)(unsafe.Add(a, uint32(x)+4))
	jd = m.G32
	if jc == jd {
		goto bW
	}
	fc = -2147483647
	fd = V
	ac = x
	K = 0
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = K
	je = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[64])))
	if L == 0 {
		fn = J
		fo = ac
		fp = K
		goto bY
	}
	fe = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fe {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = fe + 1
bZ:
	aL = m.Env.PyObject_Vectorcall(m, ac, fd, fc, L)
	a = m.M
	if K == 0 {
		goto H
	}
	ff = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ff {
		goto H
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fg
	if fg != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
H:
	fh = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fh {
		goto aJ
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fi
	if fi != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aJ:
	fj = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fj {
		goto aK
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fk
	if fk != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aK:
	fl = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fl {
		goto aL
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fm
	if fm != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aL:
	if aL != 0 {
		goto b0
	}
	cw = 0
	fn = cw
	fo = cw
	fp = cw
bY:
	g0 = 1133
	g1 = fn
	g2 = fo
	g3 = fp
	g4 = 0
	goto ak
bR:
	ek = m.Env.PyErr_Occurred(m)
	a = m.M
	if ek == 0 {
		goto b1
	}
	iF = m.G20
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	iH = m.Env.PyErr_GivenExceptionMatches(m, ek, iG)
	a = m.M
	if iH == 0 {
		goto ag
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b1:
	el = Fn4666(m, ck)
	a = m.M
	if el == 0 {
		goto ag
	}
	Z = el
	goto aD
bS:
	eq = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[40])))
	cl = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[56])))
	iJ = *(*int32)(unsafe.Add(a, uint32(cl)+12))
	aF = m.Env.X_PyDict_GetItem_KnownHash(m, iI, cl, iJ)
	a = m.M
	if aF == 0 {
		goto b2
	}
	er = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < er {
		D = aF
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = er + 1
	D = aF
aM:
	iN = *(*int32)(unsafe.Add(a, uint32(D)+4))
	iO = m.G32
	if iN == iO {
		goto b3
	}
	aG = D
	ey = -2147483647
	aa = 0
	ez = V
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aa
	eA = 0
	ab = Fn4655(m, aG, ez, ey, eA)
	a = m.M
	if aa == eA {
		goto I
	}
	eB = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < eB {
		goto I
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = eC
	if eC != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
I:
	eD = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < eD {
		goto aN
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = eE
	if eE != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aN:
	co = 1132
	cp = 0
	if ab == cp {
		goto ai
	}
	s = m.Env.PyObject_GetIter(m, ab)
	a = m.M
	if s != 0 {
		goto b5
	}
	aU = c
	aV = d
	aW = ab
	aX = co
	aY = e
	aZ = f
	a0 = n
	a1 = c
	a2 = cp
	goto e
b2:
	es = m.Env.PyErr_Occurred(m)
	a = m.M
	if es == 0 {
		goto b6
	}
	iK = m.G20
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	iM = m.Env.PyErr_GivenExceptionMatches(m, es, iL)
	a = m.M
	if iM == 0 {
		goto ah
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b6:
	et = Fn4666(m, cl)
	a = m.M
	if et == 0 {
		goto ah
	}
	D = et
	goto aM
b3:
	cm = *(*int32)(unsafe.Add(a, uint32(D)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(D)+12))
	eu = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < eu {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = eu + 1
b7:
	ev = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < ev {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = ev + 1
b8:
	ew = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ew {
		goto aO
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ex
	if ex != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aO:
	aG = cm
	ey = 2
	aa = cn
	ez = b + 96
	goto b4
b5:
	eF = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eF {
		goto aP
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = eG
	if eG != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aP:
	iP = *(*int32)(unsafe.Add(a, uint32(s)+4))
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)+112))
	aH = m.T0[iQ].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	if aH == 0 {
		goto b9
	}
	bg = m.Env.PySequence_List(m, s)
	a = m.M
	if bg == 0 {
		g5 = s
		g6 = aH
		g7 = 1132
		goto af
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eQ {
		goto aQ
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eR
	if eR != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aQ:
	eS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eS {
		goto aR
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eT
	if eT != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aR:
	eU = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eU {
		g = aH
		i = bg
		goto G
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eV
	if eV != 0 {
		g = aH
		i = bg
		goto G
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	g = aH
	i = bg
	goto G
b9:
	eH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eH {
		goto aS
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eI
	if eI != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aS:
	cq = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	eJ = *(*int32)(unsafe.Add(a, uint32(cq)+88))
	if eJ == 0 {
		goto f
	}
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)+4))
	if eK == 0 {
		goto f
	}
	iR = m.G15
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	iT = Fn4694(m, eK, iS)
	a = m.M
	if iT == 0 {
		goto ai
	}
	bh = *(*int32)(unsafe.Add(a, uint32(cq)+88))
	eL = 0
	*(*int32)(unsafe.Add(a, uint32(cq)+88)) = eL
	if bh == eL {
		goto f
	}
	eM = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < eM {
		goto f
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = eN
	if eN != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
f:
	eO = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = eO
	eP = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eP + 29262
	iU = m.G34
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	iW = m.Env.PyErr_Format(m, iV, eP+55352, b)
	a = m.M
	ai = c
	aj = d
	ak = eO
	al = co
	am = e
	an = f
	ao = n
	ap = c
	goto b
bT:
	eY = m.Env.PyErr_Occurred(m)
	a = m.M
	if eY == 0 {
		goto ca
	}
	iZ = m.G20
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	i1 = m.Env.PyErr_GivenExceptionMatches(m, eY, i0)
	a = m.M
	if i1 == 0 {
		goto aj
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ca:
	eZ = Fn4666(m, cr)
	a = m.M
	if eZ == 0 {
		goto aj
	}
	w = eZ
	goto aG
bU:
	e2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e2 == 0 {
		goto cb
	}
	i4 = m.G20
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	i6 = m.Env.PyErr_GivenExceptionMatches(m, e2, i5)
	a = m.M
	if i6 == 0 {
		goto am
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cb:
	e3 = Fn4666(m, cs)
	a = m.M
	if e3 == 0 {
		goto am
	}
	x = e3
	goto aH
bV:
	e6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e6 == 0 {
		goto cc
	}
	i9 = m.G20
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	jb = m.Env.PyErr_GivenExceptionMatches(m, e6, ja)
	a = m.M
	if jb == 0 {
		goto an
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cc:
	e7 = Fn4666(m, ct)
	a = m.M
	if e7 == 0 {
		goto an
	}
	J = e7
	goto aI
bW:
	cu = *(*int32)(unsafe.Add(a, uint32(x)+8))
	cv = *(*int32)(unsafe.Add(a, uint32(x)+12))
	e8 = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < e8 {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = e8 + 1
cd:
	e9 = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < e9 {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = e9 + 1
ce:
	fa = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fa {
		goto aT
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fb
	if fb != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aT:
	fc = 2
	fd = b + 96
	ac = cu
	K = cv
	goto bX
b0:
	jf = *(*int32)(unsafe.Add(a, uint32(w)+4))
	jg = m.G32
	if jf == jg {
		goto cf
	}
	ad = 0
	aM = w
	fu = -2147483647
	fv = V
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ad
	fw = 0
	o = Fn4655(m, aM, fv, fu, fw)
	a = m.M
	if ad == fw {
		goto J
	}
	fx = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fx {
		goto J
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = fy
	if fy != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
J:
	fz = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < fz {
		goto aU
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = fA
	if fA != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aU:
	fB = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < fB {
		goto aV
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = fC
	if fC != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aV:
	if o != 0 {
		goto ch
	}
	hc = 1133
	hd = g
	he = i
	goto Z
cf:
	cx = *(*int32)(unsafe.Add(a, uint32(w)+8))
	cy = *(*int32)(unsafe.Add(a, uint32(w)+12))
	fq = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < fq {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = fq + 1
ci:
	fr = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < fr {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = fr + 1
cj:
	fs = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fs {
		goto aW
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ft
	if ft != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aW:
	ad = cy
	aM = cx
	fu = 2
	fv = b + 96
	goto cg
ch:
	if f == 0 {
		goto K
	}
	fD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fD {
		goto K
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fE
	if fE != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = i
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bi
	jh = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[65])))
	F = Fn4655(m, ji, V, -2147483647, bi)
	a = m.M
	if F == 0 {
		aU = c
		aV = d
		aW = 0
		aX = 1136
		aY = e
		aZ = o
		a0 = i
		a1 = g
		a2 = bi
		goto e
	}
	fF = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[66])))
	fG = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[67])))
	if fG < 1 {
		goto aX
	}
	jj = *(*int32)(unsafe.Add(a, uint32(bj)+16))
	if jj != 28 {
		goto aX
	}
	fH = m.G1
	fI = fG + -1
	*(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[67]))) = fI
	N = *(*int32)(unsafe.Add(a, uint32(fH+943364+fI<<2)+3932))
	*(*int32)(unsafe.Add(a, uint32(N)+24)) = 0
	c3 = 0
	*(*int64)(unsafe.Add(a, uint32(N)+16)) = c3
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = c3
	*(*int64)(unsafe.Add(a, uint32(N))) = c3
	jk = m.Env.PyObject_Init(m, N, bj)
	a = m.M
	m.Env.PyObject_GC_Track(m, N)
	a = m.M
	O = N
ck:
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = F
	fN = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fN {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = fN + 1
cl:
	jm = m.G2
	aN = m.G1
	jn = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[68])))
	jo = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[69])))
	jp = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[70])))
	jq = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[71])))
	jr = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[72])))
	G = Fn4943(m, jn, jm+2560, jo, O, jp, jq, jr)
	a = m.M
	if G == 0 {
		aP = O
		goto L
	}
	fO = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fO {
		goto aY
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fP
	if fP != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aY:
	fQ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fQ {
		goto aZ
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fR
	if fR != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aZ:
	fS = m.G1
	js = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[40])))
	cz = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[73])))
	jt = *(*int32)(unsafe.Add(a, uint32(cz)+12))
	aO = m.Env.X_PyDict_GetItem_KnownHash(m, js, cz, jt)
	a = m.M
	if aO == 0 {
		goto cm
	}
	fT = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fT {
		y = aO
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = fT + 1
	y = aO
a0:
	jx = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[74])))
	jy = *(*int32)(unsafe.Add(a, uint32(g)+4))
	f1 = *(*int32)(unsafe.Add(a, uint32(jy)+72))
	if f1 == 0 {
		goto cn
	}
	jz = m.T0[f1].(func(*base.Module, int32, int32) int32)(m, g, f0)
	a = m.M
	ae = jz
co:
	f2 = 1137
	if ae != 0 {
		goto cp
	}
	cA = 0
	gQ = f2
	gR = cA
	gS = cA
	gT = cA
	gU = y
	goto ao
cm:
	fY = m.Env.PyErr_Occurred(m)
	a = m.M
	if fY == 0 {
		goto cq
	}
	ju = m.G20
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	jw = m.Env.PyErr_GivenExceptionMatches(m, fY, jv)
	a = m.M
	if jw == 0 {
		goto aq
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cq:
	fZ = Fn4666(m, cz)
	a = m.M
	if fZ == 0 {
		goto aq
	}
	y = fZ
	goto a0
L:
	fU = 1136
	fV = m.G1
	Fn4659(m, fV+34237, fU, fV+1823)
	a = m.M
	fW = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < fW {
		goto B
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = fX
	if fX != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	goto B
aX:
	jl = *(*int32)(unsafe.Add(a, uint32(bj)+152))
	fJ = m.T0[jl].(func(*base.Module, int32, int32) int32)(m, bj, 0)
	a = m.M
	if fJ != 0 {
		O = fJ
		goto ck
	}
	fK = m.G5
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	if 1073741823 < fL {
		aP = fK
		goto L
	}
	fM = m.G5
	*(*int32)(unsafe.Add(a, uint32(fM))) = fL + 1
	aP = fM
	goto L
cn:
	jA = m.Env.PyObject_GetAttr(m, g, f0)
	a = m.M
	ae = jA
	goto co
cp:
	jB = *(*int32)(unsafe.Add(a, uint32(y)+4))
	jC = m.G32
	if jB == jC {
		goto cr
	}
	af = 0
	f7 = -2147483647
	f8 = V
	aQ = y
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = af
	f9 = 0
	ag = Fn4655(m, aQ, f8, f7, f9)
	a = m.M
	if af == f9 {
		goto M
	}
	ga = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ga {
		goto M
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gb
	if gb != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
M:
	gc = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gc {
		goto a1
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = gd
	if gd != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
a1:
	ge = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < ge {
		goto a2
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = gf
	if gf != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
a2:
	cD = 0
	if ag == cD {
		gO = f2
		gP = cD
		goto ap
	}
	gg = *(*int32)(unsafe.Add(a, uint32(G)+4))
	gh = *(*int32)(unsafe.Add(a, uint32(gg)+112))
	if gh == 0 {
		goto ct
	}
	gi = m.T0[gh].(func(*base.Module, int32) int32)(m, G)
	a = m.M
	if gi != 0 {
		z = gi
		goto cu
	}
	gj = Fn4944(m, ag)
	a = m.M
	if gj == 0 {
		goto ar
	}
	z = gj
cu:
	gk = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < gk {
		goto a3
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = gl
	if gl != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
a3:
	gm = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < gm {
		goto a4
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = gn
	if gn != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
a4:
	if e == 0 {
		goto N
	}
	gp = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < gp {
		goto N
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = gq
	if gq != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
N:
	gr = m.G1
	jD = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[40])))
	cE = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[60])))
	jE = *(*int32)(unsafe.Add(a, uint32(cE)+12))
	aR = m.Env.X_PyDict_GetItem_KnownHash(m, jD, cE, jE)
	a = m.M
	if aR == 0 {
		goto cv
	}
	gs = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < gs {
		A = aR
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = gs + 1
	A = aR
a5:
	t = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if t != 0 {
		goto cw
	}
	cF = 0
	gD = cF
	gE = cF
	gF = cF
cx:
	by = gD
	bz = c
	bA = d
	bB = gE
	bC = gF
	bD = 1139
	bE = z
	bF = o
	bG = i
	bH = g
	bI = 0
	bJ = A
	goto A
cr:
	cB = *(*int32)(unsafe.Add(a, uint32(y)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(y)+12))
	f3 = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < f3 {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = f3 + 1
cy:
	f4 = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < f4 {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = f4 + 1
cz:
	f5 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < f5 {
		goto a6
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = f6
	if f6 != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
a6:
	af = cC
	f7 = 2
	f8 = b + 96
	aQ = cB
	goto cs
a7:
	goto bB
a8:
	gM = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < gM {
		q = W
		j = c
		e = z
		f = o
		k = g
		l = i
		goto d
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = gN
	if gN != 0 {
		q = W
		j = c
		e = z
		f = o
		k = g
		l = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	q = W
	j = c
	e = z
	f = o
	k = g
	l = i
	goto d
ct:
	jO = *(*int32)(unsafe.Add(a, uint32(gg)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = jO
	jP = m.G1
	jQ = m.G16
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	jS = m.Env.PyErr_Format(m, jR, jP+38550, b+16)
	a = m.M
	goto ar
cv:
	gt = m.Env.PyErr_Occurred(m)
	a = m.M
	if gt == 0 {
		goto cA
	}
	jF = m.G20
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	jH = m.Env.PyErr_GivenExceptionMatches(m, gt, jG)
	a = m.M
	if jH == 0 {
		goto a7
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cA:
	gu = Fn4666(m, cE)
	a = m.M
	if gu == 0 {
		goto a7
	}
	A = gu
	goto a5
cB:
	gG = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < gG {
		goto a9
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = gH
	if gH != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
a9:
	gI = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gI {
		goto ba
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gJ
	if gJ != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ba:
	gK = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bk = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if gK <= bk {
		goto bb
	}
	if bk <= gK>>1 {
		goto bb
	}
	gL = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < gL {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = gL + 1
cC:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = bk + 1
	jM = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(jM+bk<<2))) = u
	goto a8
cw:
	gv = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gv {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gv + 1
cD:
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = c
	gw = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < gw {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = gw + 1
cE:
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = o
	gx = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < gx {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = gx + 1
cF:
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = z
	gy = *(*int32)(unsafe.Add(a, uint32(A)+4))
	gz = *(*int32)(unsafe.Add(a, uint32(gy)+52))
	gA = *(*int32)(unsafe.Add(a, uint32(gy)+56))
	if gA == 0 {
		goto bc
	}
	gB = *(*int32)(unsafe.Add(a, uint32(gA)+4))
	if gB == 0 {
		goto bc
	}
	jI = m.T0[gB].(func(*base.Module, int32, int32) int32)(m, A, t)
	a = m.M
	u = jI
bd:
	if u != 0 {
		goto cB
	}
	gC = 0
	gD = gC
	gE = gC
	gF = t
	goto cx
bc:
	if gz == 0 {
		goto cG
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(gz)+12))
	if jJ != 0 {
		jK = Fn4973(m, A, t)
		a = m.M
		u = jK
		goto bd
	}
cG:
	jL = Fn4974(m, A, t)
	a = m.M
	u = jL
	goto bd
bb:
	jN = m.Env.PyList_Append(m, h, u)
	a = m.M
	if jN != -1 {
		goto a8
	}
	aS = 0
	cI = u
	cJ = 1139
	cK = z
	cL = aS
	cM = aS
	cN = aS
	cO = aS
	cP = aS
	goto C
}
func Fn6747(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aj, fc, b, fd, X, ak, al, bA, am, bB, an, bC, ao, bD, ap, bE int32
	var aq, bF, ar, bG, as, bH, at, bI, au, bJ, av, bK, aw, bL, ax, bM int32
	var ay, bN, az, bO, aA, bP, aB, bQ, aC, fe, ff, fg, fh, bR, fi, fj int32
	var fk, fl, bS, fm, fn, fo, aD, bT, fp, fq, bU, fr, fs, ft, fu, bV int32
	var fv, fw, fx, fy, bW, fz, fA, fB, fC, bX, fD, fE, fF, fG, bY, fH int32
	var fI, fJ, fK, bZ, fL, fM, fN, fO, b0, fP, fQ, fR, fS, b1, fT, fU int32
	var fV, fW, b2, fX, fY, b3, Y, b4, aE, b5, fZ, b6, f0, b7, aF, b8 int32
	var f1, b9, f2, ca, aG, cb, f3, cc, f4, cd, aH, f5, Z, f6, f7, f8 int32
	var aI, ce, aJ, cf, aK, cg, aL, ch, aM, ci, aN, cj, aO, ck, aP, cl int32
	var aQ, cm, aR, cn, aS, co, aT, cp, aU, cq, aV, cr, aW, cs, aa, ct int32
	var cu, aX, cv, f9, cw, ga, cx, gb, gc, gd, ge, cy, gf, gg, gh, aY int32
	var cz, gi, gj, cA, gk, gl, gm, gn, cB, gp, gq, gr, gs, cC, gt, gu int32
	var gv, gw, cD, gx, gy, gz, gA, cE, gB, gC, gD, gE, cF, gF, gG, gH int32
	var gI, cG, gJ, gK, gL, gM, cH, gN, gO, gP, gQ, cI, gR, gS, cJ, ab int32
	var cK, aZ, cL, gT, cM, gU, cN, a0, cO, gV, cP, gW, cQ, a1, cR, gX int32
	var cS, gY, cT, y, z, A, f, cU, ac, a2, a3, a4, a5, a6, a7, a8 int32
	var a9, ba, bb, bc, bd, be, cV, gZ, cW, cX, ad, g0, B, g1, cY, cZ int32
	var c0, g2, g3, g4, bf, ae, c1, c2, c3, c4, g5, c5, c6, c7, c8, c9 int32
	var c, da, db, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, do int32
	var dp, g6, g7, g8, dq, bg, g9, dr, ha, hb, C, ds, dt, du, hc, hd int32
	var he, hf, hg, dv, dw, hh, bh, hi, J, dx, dy, hj, hk, hl, dz, h int32
	var hm, dA, bi, hn, dB, ho, hp, D, hq, hr, bj, bk, dC, dD, dE, dF int32
	var E, dG, K, dH, dI, dJ, dK, dL, dM, dN, dO, dP, F, hs, ht, hu int32
	var dQ, dR, dS, af, dT, hv, ag, hw, dU, hx, dV, hy, hz, k, dW, hA int32
	var bl, hB, L, dX, dY, hC, hD, hE, dZ, l, hF, d0, hG, d1, hH, hI int32
	var r, d2, d3, d4, d5, d6, d7, d8, hJ, hK, N, d9, ah, n, ea, eb int32
	var hL, bm, hM, O, ec, ed, hN, hO, hP, ee, s, ef, eg, eh, ei, ej int32
	var G, hQ, ek, hR, el, hS, bn, em, en, eo, hT, bo, ep, hU, bp, eq int32
	var hV, bq, hW, P, er, es, hX, hY, hZ, et, i, eu, h0, br, h1, Q int32
	var ev, ew, h2, h3, h4, ex, H, h5, h6, bs, bt, ey, ez, eA, eB, I int32
	var eC, R, eD, h7, eE, eF, eG, eH, eI, eJ, eK, eL, eM, h8, bu, h9 int32
	var S, eN, eO, ia, ib, ic, eP, t, eQ, eR, eS, id, eT, ie, eU, ig int32
	var ih, bv, eV, bw, g, eW, bx, eX, ii, ij, ik, by, eY, il, im, in int32
	var T, io, ip, iq, ir, j, U, V, u, o, v, eZ, e0, p, q, w int32
	var e1, e2, e3, e4, d, e, e5, W, x, e6, e7, bz, ai, e8, e9, fa int32
	var fb int32
	_, _, _, _ = f8, g0, g1, g4
	aj = 0
	fc = m.G0
	b = fc - 224
	m.G0 = b
	base.MemoryFill(m, b+144, aj, int32(68))
	fd = m.G1
	base.MemoryCopy(m, b+64, fd+816544, int32(72))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == aj {
		goto o
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ak < 0 {
		goto g
	}
	if ak == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto s
	case 4:
		goto t
	case 5:
		goto u
	case 6:
		goto v
	case 7:
		goto w
	case 8:
		goto x
	case 9:
		goto y
	case 10:
		goto z
	case 11:
		goto A
	case 12:
		goto B
	case 13:
		goto C
	case 14:
		goto D
	case 15:
		goto E
	case 16:
		goto F
	case 17:
		goto aE
	default:
	}
aF:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 42208
	g1 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto aG
	}
	cY = B + 7868
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cY
	if l2 < 1 {
		goto aI
	}
	cZ = 17
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cZ
	if l2 < 1 {
		goto aK
	}
	c0 = B + 29262
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c0
	g2 = m.G16
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	g4 = m.Env.PyErr_Format(m, g3, B+106450, b)
	a = m.M
g:
	bf = 0
aM:
	ae = *(*int32)(unsafe.Add(a, uint32(b+144+bf)))
	if ae == 0 {
		goto h
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < c1 {
		goto h
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = c2
	if c2 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
h:
	c3 = bf + 4
	if c3 != 68 {
		bf = c3
		goto aM
	}
	c4 = m.G1
	Fn6255(m, c4+42192, 435, c4+2714)
	a = m.M
	fb = 0
aN:
	m.G0 = b + 224
	return fb
c:
	e6 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < e6 {
		goto G
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = e7
	if e7 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
G:
	bz = 0
aO:
	ai = *(*int32)(unsafe.Add(a, uint32(b+144+bz)))
	if ai == 0 {
		goto i
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < e8 {
		goto i
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = e9
	if e9 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
i:
	fa = bz + 4
	if fa != 68 {
		bz = fa
		goto aO
	}
	fb = W
	goto aN
a:
	e5 = m.G1
	Fn6255(m, e5+42192, e, e5+2714)
	a = m.M
	W = 0
	x = d
	goto c
H:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = be
	da = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < da {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = da + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bd
	db = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < db {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = db + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = bc
	dc = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < dc {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = dc + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = bb
	dd = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < dd {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = dd + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = ba
	de = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < de {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = de + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = a9
	df = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < df {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = df + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = a8
	dg = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < dg {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = dg + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = a7
	dh = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < dh {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = dh + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = a6
	di = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < di {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = di + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = a5
	dj = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < dj {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = dj + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = a4
	dk = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < dk {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = dk + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = a3
	dl = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < dl {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = dl + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = a2
	dm = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < dm {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = dm + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = A
	dn = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dn {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = dn + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = z
	do = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < do {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = do + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = y
	dp = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dp {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = dp + 1
a4:
	g6 = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[77])))
	if g7 == 0 {
		goto I
	}
	g8 = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[80])))
	bg = *(*int32)(unsafe.Add(a, uint32(c)+20))
	g9 = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(g9)+72))
	if dr == 0 {
		goto a5
	}
	ha = m.T0[dr].(func(*base.Module, int32, int32) int32)(m, bg, dq)
	a = m.M
	C = ha
a6:
	ds = 454
	if C == 0 {
		d = c
		e = ds
		goto a
	}
	dt = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dt {
		goto J
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = du
	if du != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
J:
	hc = m.G5
	if C != hc {
		goto I
	}
	hd = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[84])))
	hf = m.G12
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	dv = 0
	Fn6291(m, hg, he, dv, dv)
	a = m.M
	d = c
	e = ds
	goto a
K:
	g5 = *(*int32)(unsafe.Add(a, uint32(ac)+152))
	c5 = m.T0[g5].(func(*base.Module, int32, int32) int32)(m, ac, 0)
	a = m.M
	if c5 != 0 {
		c = c5
		goto H
	}
	c6 = 435
	c7 = m.G5
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < c8 {
		d = c7
		e = c6
		goto a
	}
	c9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c9))) = c8 + 1
	d = c9
	e = c6
	goto a
d:
	cU = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[75])))
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+192))
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+180))
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+176))
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	ba = *(*int32)(unsafe.Add(a, uint32(b)+160))
	bb = *(*int32)(unsafe.Add(a, uint32(b)+156))
	bc = *(*int32)(unsafe.Add(a, uint32(b)+152))
	bd = *(*int32)(unsafe.Add(a, uint32(b)+148))
	be = *(*int32)(unsafe.Add(a, uint32(b)+144))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[76])))
	if cV < 1 {
		goto K
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	if gZ != 92 {
		goto K
	}
	cW = m.G1
	cX = cV + -1
	*(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[76]))) = cX
	ad = *(*int32)(unsafe.Add(a, uint32(cW+958836+cX<<2)+uint32(_consts[85])))
	base.MemoryFill(m, ad, int32(0), int32(92))
	g0 = m.Env.PyObject_Init(m, ad, ac)
	a = m.M
	m.Env.PyObject_GC_Track(m, ad)
	a = m.M
	c = ad
	goto H
o:
	switch l2 + -1 {
	case 0:
		cu = aj
		goto L
	case 1:
		goto M
	case 2:
		goto N
	case 3:
		goto O
	case 4:
		goto P
	case 5:
		goto Q
	case 6:
		goto R
	case 7:
		goto S
	case 8:
		goto T
	case 9:
		goto U
	case 10:
		goto V
	case 11:
		goto W
	case 12:
		goto X
	case 13:
		goto Y
	case 14:
		goto Z
	case 15:
		goto aa
	case 16:
		goto a7
	default:
		goto aF
	}
p:
	aC = 0
	fe = m.G1
	ff = Fn6687(m, l3, l1+l2<<2, b+64, aC, b+144, l2, ak, fe+42208, aC)
	a = m.M
	if ff < aC {
		goto g
	}
	fg = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if fg != 0 {
		goto a8
	}
	fh = m.G5
	bR = *(*int32)(unsafe.Add(a, uint32(fh)))
	if 1073741823 < bR {
		goto a9
	}
	fi = m.G5
	*(*int32)(unsafe.Add(a, uint32(fi))) = bR + 1
a9:
	fj = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = fj
a8:
	fk = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if fk != 0 {
		goto ba
	}
	fl = m.G5
	bS = *(*int32)(unsafe.Add(a, uint32(fl)))
	if 1073741823 < bS {
		goto bb
	}
	fm = m.G5
	*(*int32)(unsafe.Add(a, uint32(fm))) = bS + 1
bb:
	fn = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = fn
ba:
	fo = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if fo != 0 {
		goto bc
	}
	aD = *(*int32)(unsafe.Add(a, uint32(X)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bT {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bT + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aD
bc:
	fp = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if fp != 0 {
		goto be
	}
	fq = m.G5
	bU = *(*int32)(unsafe.Add(a, uint32(fq)))
	if 1073741823 < bU {
		goto bf
	}
	fr = m.G5
	*(*int32)(unsafe.Add(a, uint32(fr))) = bU + 1
bf:
	fs = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fs
be:
	ft = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if ft != 0 {
		goto bg
	}
	fu = m.G5
	bV = *(*int32)(unsafe.Add(a, uint32(fu)))
	if 1073741823 < bV {
		goto bh
	}
	fv = m.G5
	*(*int32)(unsafe.Add(a, uint32(fv))) = bV + 1
bh:
	fw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fw
bg:
	fx = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if fx != 0 {
		goto bi
	}
	fy = m.G5
	bW = *(*int32)(unsafe.Add(a, uint32(fy)))
	if 1073741823 < bW {
		goto bj
	}
	fz = m.G5
	*(*int32)(unsafe.Add(a, uint32(fz))) = bW + 1
bj:
	fA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fA
bi:
	fB = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if fB != 0 {
		goto bk
	}
	fC = m.G26
	bX = *(*int32)(unsafe.Add(a, uint32(fC)))
	if 1073741823 < bX {
		goto bl
	}
	fD = m.G26
	*(*int32)(unsafe.Add(a, uint32(fD))) = bX + 1
bl:
	fE = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fE
bk:
	fF = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if fF != 0 {
		goto bm
	}
	fG = m.G14
	bY = *(*int32)(unsafe.Add(a, uint32(fG)))
	if 1073741823 < bY {
		goto bn
	}
	fH = m.G14
	*(*int32)(unsafe.Add(a, uint32(fH))) = bY + 1
bn:
	fI = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = fI
bm:
	fJ = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if fJ != 0 {
		goto bo
	}
	fK = m.G14
	bZ = *(*int32)(unsafe.Add(a, uint32(fK)))
	if 1073741823 < bZ {
		goto bp
	}
	fL = m.G14
	*(*int32)(unsafe.Add(a, uint32(fL))) = bZ + 1
bp:
	fM = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = fM
bo:
	fN = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if fN != 0 {
		goto bq
	}
	fO = m.G14
	b0 = *(*int32)(unsafe.Add(a, uint32(fO)))
	if 1073741823 < b0 {
		goto br
	}
	fP = m.G14
	*(*int32)(unsafe.Add(a, uint32(fP))) = b0 + 1
br:
	fQ = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = fQ
bq:
	fR = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if fR != 0 {
		goto bs
	}
	fS = m.G5
	b1 = *(*int32)(unsafe.Add(a, uint32(fS)))
	if 1073741823 < b1 {
		goto bt
	}
	fT = m.G5
	*(*int32)(unsafe.Add(a, uint32(fT))) = b1 + 1
bt:
	fU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = fU
bs:
	fV = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if fV != 0 {
		goto bu
	}
	fW = m.G14
	b2 = *(*int32)(unsafe.Add(a, uint32(fW)))
	if 1073741823 < b2 {
		goto bv
	}
	fX = m.G14
	*(*int32)(unsafe.Add(a, uint32(fX))) = b2 + 1
bv:
	fY = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = fY
bu:
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if b3 != 0 {
		aE = b3
		goto bw
	}
	Y = *(*int32)(unsafe.Add(a, uint32(X)+12))
	b4 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < b4 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = b4 + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = Y
	aE = Y
bw:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if b5 != 0 {
		aF = b5
		goto by
	}
	fZ = m.G5
	b6 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	if 1073741823 < b6 {
		goto bz
	}
	f0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(f0))) = b6 + 1
bz:
	b7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = b7
	aF = b7
by:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if b8 != 0 {
		aG = b8
		goto bA
	}
	f1 = m.G14
	b9 = *(*int32)(unsafe.Add(a, uint32(f1)))
	if 1073741823 < b9 {
		goto bB
	}
	f2 = m.G14
	*(*int32)(unsafe.Add(a, uint32(f2))) = b9 + 1
bB:
	ca = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ca
	aG = ca
bA:
	cb = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if cb != 0 {
		aH = cb
		goto bC
	}
	f3 = m.G5
	cc = *(*int32)(unsafe.Add(a, uint32(f3)))
	if 1073741823 < cc {
		goto bD
	}
	f4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(f4))) = cc + 1
bD:
	cd = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cd
	aH = cd
bC:
	if l2 != 0 {
		y = aH
		z = aG
		A = aF
		f = aE
		goto d
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if f5 != 0 {
		y = aH
		z = aG
		A = aF
		f = aE
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	Z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Z + 42208
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Z + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Z + 107070
	f6 = m.G16
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	f8 = m.Env.PyErr_Format(m, f7, Z+106450, b+32)
	a = m.M
	goto g
q:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	bQ = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bQ {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bQ + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aB
	goto p
r:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bP {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bP + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aA
	goto q
s:
	az = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bO {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bO + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = az
	goto r
t:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bN {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bN + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ay
	goto s
u:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bM = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bM {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bM + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ax
	goto t
v:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bL = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bL {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bL + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aw
	goto u
w:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bK = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bK {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bK + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = av
	goto v
x:
	au = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	bJ = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bJ {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bJ + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = au
	goto w
y:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	bI = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bI {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bI + 1
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = at
	goto x
z:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	bH = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bH {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bH + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = as
	goto y
A:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	bG = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bG {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bG + 1
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ar
	goto z
B:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	bF = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bF {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bF + 1
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aq
	goto A
C:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	bE = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bE {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bE + 1
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ap
	goto B
D:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	bD = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bD {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bD + 1
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ao
	goto C
E:
	an = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	bC = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bC {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bC + 1
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = an
	goto D
F:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	bB = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bB {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bB + 1
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = am
	goto E
aE:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	bA = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bA {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bA + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = al
	goto F
L:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)))
	cv = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < cv {
		cw = cu
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = cv + 1
	f9 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	cw = f9
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aX
	if cw != 0 {
		goto bW
	}
	ga = m.G5
	cx = *(*int32)(unsafe.Add(a, uint32(ga)))
	if 1073741823 < cx {
		goto bX
	}
	gb = m.G5
	*(*int32)(unsafe.Add(a, uint32(gb))) = cx + 1
bX:
	gc = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = gc
bW:
	gd = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if gd != 0 {
		goto bY
	}
	ge = m.G5
	cy = *(*int32)(unsafe.Add(a, uint32(ge)))
	if 1073741823 < cy {
		goto bZ
	}
	gf = m.G5
	*(*int32)(unsafe.Add(a, uint32(gf))) = cy + 1
bZ:
	gg = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = gg
bY:
	gh = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if gh != 0 {
		goto b0
	}
	aY = *(*int32)(unsafe.Add(a, uint32(X)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < cz {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = cz + 1
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aY
b0:
	gi = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if gi != 0 {
		goto b2
	}
	gj = m.G5
	cA = *(*int32)(unsafe.Add(a, uint32(gj)))
	if 1073741823 < cA {
		goto b3
	}
	gk = m.G5
	*(*int32)(unsafe.Add(a, uint32(gk))) = cA + 1
b3:
	gl = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = gl
b2:
	gm = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if gm != 0 {
		goto b4
	}
	gn = m.G5
	cB = *(*int32)(unsafe.Add(a, uint32(gn)))
	if 1073741823 < cB {
		goto b5
	}
	gp = m.G5
	*(*int32)(unsafe.Add(a, uint32(gp))) = cB + 1
b5:
	gq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gq
b4:
	gr = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if gr != 0 {
		goto b6
	}
	gs = m.G5
	cC = *(*int32)(unsafe.Add(a, uint32(gs)))
	if 1073741823 < cC {
		goto b7
	}
	gt = m.G5
	*(*int32)(unsafe.Add(a, uint32(gt))) = cC + 1
b7:
	gu = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = gu
b6:
	gv = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if gv != 0 {
		goto b8
	}
	gw = m.G26
	cD = *(*int32)(unsafe.Add(a, uint32(gw)))
	if 1073741823 < cD {
		goto b9
	}
	gx = m.G26
	*(*int32)(unsafe.Add(a, uint32(gx))) = cD + 1
b9:
	gy = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = gy
b8:
	gz = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if gz != 0 {
		goto ca
	}
	gA = m.G14
	cE = *(*int32)(unsafe.Add(a, uint32(gA)))
	if 1073741823 < cE {
		goto cb
	}
	gB = m.G14
	*(*int32)(unsafe.Add(a, uint32(gB))) = cE + 1
cb:
	gC = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = gC
ca:
	gD = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if gD != 0 {
		goto cc
	}
	gE = m.G14
	cF = *(*int32)(unsafe.Add(a, uint32(gE)))
	if 1073741823 < cF {
		goto cd
	}
	gF = m.G14
	*(*int32)(unsafe.Add(a, uint32(gF))) = cF + 1
cd:
	gG = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = gG
cc:
	gH = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if gH != 0 {
		goto ce
	}
	gI = m.G14
	cG = *(*int32)(unsafe.Add(a, uint32(gI)))
	if 1073741823 < cG {
		goto cf
	}
	gJ = m.G14
	*(*int32)(unsafe.Add(a, uint32(gJ))) = cG + 1
cf:
	gK = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = gK
ce:
	gL = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if gL != 0 {
		goto cg
	}
	gM = m.G5
	cH = *(*int32)(unsafe.Add(a, uint32(gM)))
	if 1073741823 < cH {
		goto ch
	}
	gN = m.G5
	*(*int32)(unsafe.Add(a, uint32(gN))) = cH + 1
ch:
	gO = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = gO
cg:
	gP = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if gP != 0 {
		goto ci
	}
	gQ = m.G14
	cI = *(*int32)(unsafe.Add(a, uint32(gQ)))
	if 1073741823 < cI {
		goto cj
	}
	gR = m.G14
	*(*int32)(unsafe.Add(a, uint32(gR))) = cI + 1
cj:
	gS = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = gS
ci:
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if cJ != 0 {
		aZ = cJ
		goto ck
	}
	ab = *(*int32)(unsafe.Add(a, uint32(X)+12))
	cK = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cK {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = cK + 1
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ab
	aZ = ab
ck:
	cL = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if cL != 0 {
		a0 = cL
		goto cm
	}
	gT = m.G5
	cM = *(*int32)(unsafe.Add(a, uint32(gT)))
	if 1073741823 < cM {
		goto cn
	}
	gU = m.G5
	*(*int32)(unsafe.Add(a, uint32(gU))) = cM + 1
cn:
	cN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cN
	a0 = cN
cm:
	cO = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if cO != 0 {
		a1 = cO
		goto co
	}
	gV = m.G14
	cP = *(*int32)(unsafe.Add(a, uint32(gV)))
	if 1073741823 < cP {
		goto cp
	}
	gW = m.G14
	*(*int32)(unsafe.Add(a, uint32(gW))) = cP + 1
cp:
	cQ = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cQ
	a1 = cQ
co:
	cR = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if cR != 0 {
		y = cR
		z = a1
		A = a0
		f = aZ
		goto d
	}
	gX = m.G5
	cS = *(*int32)(unsafe.Add(a, uint32(gX)))
	if 1073741823 < cS {
		goto cq
	}
	gY = m.G5
	*(*int32)(unsafe.Add(a, uint32(gY))) = cS + 1
cq:
	cT = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cT
	y = cT
	z = a1
	A = a0
	f = aZ
	goto d
M:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ct {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = ct + 1
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aa
	cu = aa
	goto L
N:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cs = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < cs {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = cs + 1
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aW
	goto M
O:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cr = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < cr {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = cr + 1
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aV
	goto N
P:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	cq = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < cq {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = cq + 1
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aU
	goto O
Q:
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	cp = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < cp {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = cp + 1
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aT
	goto P
R:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	co = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < co {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = co + 1
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aS
	goto Q
S:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	cn = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < cn {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = cn + 1
cx:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aR
	goto R
T:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	cm = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < cm {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = cm + 1
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aQ
	goto S
U:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	cl = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < cl {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = cl + 1
cz:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aP
	goto T
V:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	ck = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ck {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = ck + 1
cA:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aO
	goto U
W:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	cj = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < cj {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = cj + 1
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aN
	goto V
X:
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	ci = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < ci {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = ci + 1
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aM
	goto W
Y:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	ch = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ch {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = ch + 1
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = aL
	goto X
Z:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	cg = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < cg {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = cg + 1
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aK
	goto Y
aa:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	cf = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < cf {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = cf + 1
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = aJ
	goto Z
a7:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	ce = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < ce {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = ce + 1
cG:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = aI
	goto aa
aG:
	cY = B + 8549
	goto aH
aI:
	cZ = 1
	goto aJ
aK:
	c0 = B + 107070
	goto aL
I:
	dw = m.G1
	hh = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[78])))
	bh = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[79])))
	hi = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, hh, bh, hi)
	a = m.M
	if J == 0 {
		goto cH
	}
	dx = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dx {
		h = J
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = dx + 1
	h = J
ab:
	hm = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[80])))
	bi = *(*int32)(unsafe.Add(a, uint32(c)+20))
	hn = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	dB = *(*int32)(unsafe.Add(a, uint32(hn)+72))
	if dB == 0 {
		goto cI
	}
	ho = m.T0[dB].(func(*base.Module, int32, int32) int32)(m, bi, dA)
	a = m.M
	D = ho
cJ:
	if D != 0 {
		goto cK
	}
	p = 0
	q = 455
	w = h
e:
	e1 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < e1 {
		goto ac
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = e2
	if e2 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ac:
	if p == 0 {
		d = c
		e = q
		goto a
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < e3 {
		d = c
		e = q
		goto a
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = e4
	if e4 != 0 {
		d = c
		e = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	d = c
	e = q
	goto a
a5:
	hb = m.Env.PyObject_GetAttr(m, bg, dq)
	a = m.M
	C = hb
	goto a6
cH:
	dy = m.Env.PyErr_Occurred(m)
	a = m.M
	if dy == 0 {
		goto ad
	}
	hj = m.G20
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	hl = m.Env.PyErr_GivenExceptionMatches(m, dy, hk)
	a = m.M
	if hl != 0 {
		goto cL
	}
	d = c
	e = 455
	goto a
ad:
	dz = Fn6258(m, bh)
	a = m.M
	if dz != 0 {
		h = dz
		goto ab
	}
	d = c
	e = 455
	goto a
cL:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ad
cI:
	hp = m.Env.PyObject_GetAttr(m, bi, dA)
	a = m.M
	D = hp
	goto cJ
cK:
	hq = *(*int32)(unsafe.Add(a, uint32(h)+4))
	hr = m.G32
	if hq == hr {
		goto cM
	}
	E = 0
	dG = b + 68
	K = h
	dH = -2147483647
cN:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = E
	dI = 0
	dJ = Fn6235(m, K, dG, dH, dI)
	a = m.M
	if E == dI {
		goto j
	}
	dK = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dK {
		goto j
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dL
	if dL != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
j:
	dM = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dM {
		goto ae
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dN
	if dN != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ae:
	dO = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dO {
		goto af
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dP
	if dP != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
af:
	if dJ != 0 {
		goto cO
	}
	d = c
	e = 455
	goto a
cM:
	bj = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(h)+12))
	dC = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < dC {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = dC + 1
cP:
	dD = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < dD {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = dD + 1
cQ:
	dE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dE {
		goto ag
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dF
	if dF != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ag:
	E = bk
	dG = b + 64
	K = bj
	dH = 2
	goto cN
cO:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = dJ
	F = *(*int32)(unsafe.Add(a, uint32(c)+16))
	hs = m.G26
	if F == hs {
		goto ah
	}
	ht = m.G14
	if F == ht {
		goto ah
	}
	hu = m.G5
	if F != hu {
		goto cR
	}
ah:
	dQ = m.G26
	if F != dQ {
		af = F
		goto ai
	}
	ag = dQ
cS:
	hw = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[86])))
	hx = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	dV = *(*int32)(unsafe.Add(a, uint32(hx)+72))
	if dV == 0 {
		goto cT
	}
	hy = m.T0[dV].(func(*base.Module, int32, int32) int32)(m, ag, dU)
	a = m.M
	k = hy
cU:
	if k != 0 {
		goto cV
	}
	d = c
	e = 456
	goto a
aj:
	p = 0
	q = 456
	w = k
	goto e
b:
	eZ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eZ {
		goto ak
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = e0
	if e0 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ak:
	if v == 0 {
		d = c
		e = u
		goto a
	}
	p = 0
	q = u
	w = v
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ah
	n = *(*int32)(unsafe.Add(a, uint32(c)+52))
	ea = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ea {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ea + 1
cW:
	eb = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[78])))
	bm = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[81])))
	hM = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, hL, bm, hM)
	a = m.M
	if O == 0 {
		goto cX
	}
	ec = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ec {
		s = O
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ec + 1
	s = O
al:
	ef = m.Env.PyObject_IsInstance(m, n, s)
	a = m.M
	if ef == -1 {
		bn = s
		goto am
	}
	eg = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eg {
		goto an
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eh
	if eh != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
an:
	ei = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ei {
		goto ao
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ej
	if ej != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ao:
	G = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if ef == 0 {
		goto cY
	}
	hQ = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[87])))
	hR = *(*int32)(unsafe.Add(a, uint32(G)+4))
	el = *(*int32)(unsafe.Add(a, uint32(hR)+72))
	if el == 0 {
		goto cZ
	}
	hS = m.T0[el].(func(*base.Module, int32, int32) int32)(m, G, ek)
	a = m.M
	bo = hS
c0:
	if bo != 0 {
		bp = bo
		goto k
	}
	d = c
	e = 458
	goto a
ai:
	dT = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dT {
		ah = af
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = dT + 1
	hv = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ah = hv
	goto f
cR:
	dR = m.Env.PyObject_IsTrue(m, F)
	a = m.M
	if !(0 <= dR) {
		d = c
		e = 456
		goto a
	}
	dS = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if dR != 0 {
		ag = dS
		goto cS
	}
	af = dS
	goto ai
cT:
	hz = m.Env.PyObject_GetAttr(m, ag, dU)
	a = m.M
	k = hz
	goto cU
cV:
	dW = m.G1
	hA = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[78])))
	bl = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[88])))
	hB = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, hA, bl, hB)
	a = m.M
	if L == 0 {
		goto c1
	}
	dX = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dX {
		l = L
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = dX + 1
	l = L
ap:
	hF = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[89])))
	hG = *(*int32)(unsafe.Add(a, uint32(l)+4))
	d1 = *(*int32)(unsafe.Add(a, uint32(hG)+72))
	if d1 == 0 {
		goto c2
	}
	hH = m.T0[d1].(func(*base.Module, int32, int32) int32)(m, l, d0)
	a = m.M
	r = hH
c3:
	if r != 0 {
		goto c4
	}
	p = l
	q = 456
	w = k
	goto e
c1:
	dY = m.Env.PyErr_Occurred(m)
	a = m.M
	if dY == 0 {
		goto c5
	}
	hC = m.G20
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	hE = m.Env.PyErr_GivenExceptionMatches(m, dY, hD)
	a = m.M
	if hE == 0 {
		goto aj
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c5:
	dZ = Fn6258(m, bl)
	a = m.M
	if dZ == 0 {
		goto aj
	}
	l = dZ
	goto ap
c2:
	hI = m.Env.PyObject_GetAttr(m, l, d0)
	a = m.M
	r = hI
	goto c3
c4:
	d2 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < d2 {
		goto aq
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = d3
	if d3 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aq:
	d4 = m.Env.PyObject_IsInstance(m, k, r)
	a = m.M
	if d4 == -1 {
		u = 456
		o = r
		v = k
		goto b
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < d5 {
		goto ar
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = d6
	if d6 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ar:
	d7 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < d7 {
		goto as
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = d8
	if d8 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
as:
	hJ = m.G14
	hK = m.G26
	if d4 != 0 {
		goto c6
	}
	N = hJ
c7:
	d9 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < d9 {
		ah = N
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = d9 + 1
	ah = N
	goto f
c6:
	N = hK
	goto c7
k:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bp
	eq = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[78])))
	bq = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[82])))
	hW = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, hV, bq, hW)
	a = m.M
	if P == 0 {
		goto c8
	}
	er = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < er {
		i = P
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = er + 1
	i = P
at:
	eu = m.G1
	h0 = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[78])))
	br = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[83])))
	h1 = *(*int32)(unsafe.Add(a, uint32(br)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, h0, br, h1)
	a = m.M
	if Q == 0 {
		goto c9
	}
	ev = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ev {
		H = Q
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ev + 1
	H = Q
au:
	h5 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	h6 = m.G32
	if h5 == h6 {
		goto da
	}
	I = 0
	eC = b + 68
	R = i
	eD = -2147483646
db:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = I
	h7 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h7
	eE = 0
	eF = Fn6235(m, R, eC, eD, eE)
	a = m.M
	if I == eE {
		goto l
	}
	eG = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eG {
		goto l
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eH
	if eH != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
l:
	eI = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eI {
		goto av
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eJ
	if eJ != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
av:
	eK = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < eK {
		goto aw
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = eL
	if eL != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aw:
	if eF != 0 {
		goto dc
	}
	d = c
	e = 461
	goto a
cY:
	ep = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ep {
		bp = G
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ep + 1
	hU = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bp = hU
	goto k
cZ:
	hT = m.Env.PyObject_GetAttr(m, G, ek)
	a = m.M
	bo = hT
	goto c0
am:
	em = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < em {
		goto ax
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = en
	if en != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ax:
	eo = 457
	if bn == 0 {
		d = c
		e = eo
		goto a
	}
	u = eo
	o = bn
	v = 0
	goto b
cX:
	ed = m.Env.PyErr_Occurred(m)
	a = m.M
	if ed == 0 {
		goto dd
	}
	hN = m.G20
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	hP = m.Env.PyErr_GivenExceptionMatches(m, ed, hO)
	a = m.M
	if hP == 0 {
		goto de
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dd:
	ee = Fn6258(m, bm)
	a = m.M
	if ee != 0 {
		s = ee
		goto al
	}
de:
	bn = 0
	goto am
c8:
	es = m.Env.PyErr_Occurred(m)
	a = m.M
	if es == 0 {
		goto ay
	}
	hX = m.G20
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	hZ = m.Env.PyErr_GivenExceptionMatches(m, es, hY)
	a = m.M
	if hZ != 0 {
		goto df
	}
	d = c
	e = 461
	goto a
ay:
	et = Fn6258(m, bq)
	a = m.M
	if et != 0 {
		i = et
		goto at
	}
	d = c
	e = 461
	goto a
df:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ay
az:
	p = 0
	q = 461
	w = i
	goto e
c9:
	ew = m.Env.PyErr_Occurred(m)
	a = m.M
	if ew == 0 {
		goto dg
	}
	h2 = m.G20
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	h4 = m.Env.PyErr_GivenExceptionMatches(m, ew, h3)
	a = m.M
	if h4 == 0 {
		goto az
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dg:
	ex = Fn6258(m, br)
	a = m.M
	if ex == 0 {
		goto az
	}
	H = ex
	goto au
da:
	bs = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ey = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < ey {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = ey + 1
dh:
	ez = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < ez {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = ez + 1
di:
	eA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eA {
		goto aA
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eB
	if eB != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aA:
	I = bt
	eC = b + 64
	R = bs
	eD = 3
	goto db
dc:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = eF
	eM = m.G1
	h8 = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[78])))
	bu = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[81])))
	h9 = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, h8, bu, h9)
	a = m.M
	if S == 0 {
		goto dj
	}
	eN = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eN {
		t = S
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = eN + 1
	t = S
aB:
	eQ = m.Env.PyObject_IsInstance(m, f, t)
	a = m.M
	if eQ != -1 {
		goto dk
	}
	u = 462
	o = t
	v = 0
	goto b
dj:
	eO = m.Env.PyErr_Occurred(m)
	a = m.M
	if eO == 0 {
		goto aC
	}
	ia = m.G20
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	ic = m.Env.PyErr_GivenExceptionMatches(m, eO, ib)
	a = m.M
	if ic != 0 {
		goto dl
	}
	d = c
	e = 462
	goto a
aC:
	eP = Fn6258(m, bu)
	a = m.M
	if eP != 0 {
		t = eP
		goto aB
	}
	d = c
	e = 462
	goto a
dl:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aC
dk:
	eR = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eR {
		goto aD
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eS
	if eS != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aD:
	if eQ == 0 {
		goto dm
	}
	id = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[87])))
	ie = *(*int32)(unsafe.Add(a, uint32(f)+4))
	eU = *(*int32)(unsafe.Add(a, uint32(ie)+72))
	if eU == 0 {
		goto dn
	}
	ig = m.T0[eU].(func(*base.Module, int32, int32) int32)(m, f, eT)
	a = m.M
	bv = ig
do:
	if bv != 0 {
		bw = bv
		goto m
	}
	d = c
	e = 463
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bw
	g = m.Env.PyDict_New(m)
	a = m.M
	if g != 0 {
		goto dp
	}
	d = c
	e = 467
	goto a
dm:
	eV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eV {
		bw = f
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = eV + 1
	bw = f
	goto m
dn:
	ih = m.Env.PyObject_GetAttr(m, f, eT)
	a = m.M
	bv = ih
	goto do
dp:
	eW = 0
	bx = 467
	eX = m.G1
	ii = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[90])))
	ij = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[91])))
	ik = m.Env.PyDict_SetItem(m, g, ii, ij)
	a = m.M
	if ik < eW {
		u = bx
		o = g
		v = eW
		goto b
	}
	by = 0
	eY = m.G1
	il = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[92])))
	im = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[93])))
	in = m.Env.PyDict_SetItem(m, g, il, im)
	a = m.M
	if in < by {
		u = bx
		o = g
		v = by
		goto b
	}
	T = m.G1
	io = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[94])))
	ip = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[95])))
	iq = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[78])))
	ir = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[96])))
	j = Fn6233(m, T+816616, 8, io, c, ip, iq, ir)
	a = m.M
	if j == 0 {
		u = bx
		o = g
		v = by
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j)+76)) = g
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < U {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = U + 1
	if U == 1073741823 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = U
	if U != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	V = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741824 <= V {
		W = j
		x = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = V + 1
	if V == 1073741823 {
		W = j
		x = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = V
	if V != 0 {
		W = j
		x = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	W = j
	x = c
	goto c
}
func Fn8335(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var gv, b, cB, gw, bp, bq, cC, br, cD, gx, gy, cE, gz, cF, gA, cG int32
	var bs, gB, aN, gC, gD, gE, aO, cH, cI, aP, cJ, bt, bu, cK, gF, cL int32
	var gG, gH, gI, aQ, bv, U, gJ, cM, cN, cO, gK, gL, gM, aR, cP, cQ int32
	var cR, f, cS, aS, V, gN, bw, bx, by, bz, gO, bA, cT, gP, cU, gQ int32
	var gR, gS, cV, gT, gU, cW, bB, cX, cY, cZ, gV, gW, gX, gY, gZ, g0 int32
	var g1, g2, W, o, c0, g3, g4, g5, g6, bC, g7, g8, c1, g9, ha, i int32
	var bD, X, c2, c3, hb, hc, bE, c4, c5, bF, hd, bG, g, c6, aT, k int32
	var he, hf, bH, ak, bI, c7, bJ, c8, c9, da, db, al, dc, bK, bL, bM int32
	var hg, hh, bN, dd, de, hi, df, hj, hk, am, dg, aU, an, dh, di, bO int32
	var dj, dk, aV, hl, hm, Y, hn, ho, dl, dm, dn, Z, ao, do, c, bP int32
	var B, bQ, bR, bS, p, hp, dp, hq, dq, hr, hs, l, ht, hu, hv, hw int32
	var dr, ds, dt, du, dv, bT, dw, dx, hx, bU, hy, ap, dy, dz, hz, hA int32
	var hB, dA, bV, d, aq, hC, bW, G, hD, dB, bX, dC, bY, dD, hE, H int32
	var h, j, dE, dF, hF, bZ, hG, ar, dG, dH, hH, hI, hJ, b0, I, hK int32
	var dI, hL, dJ, hM, hN, q, dK, dL, hO, hP, aa, ab, dM, dN, b1, b2 int32
	var dO, dP, C, J, aW, aX, dQ, aY, dR, dS, dT, dU, dV, hQ, dW, dX int32
	var dY, r, as, dZ, aZ, d0, hR, hS, d1, hT, b3, hU, at, d2, d3, hV int32
	var hW, hX, d4, d5, u, hY, d6, hZ, d7, h0, h1, v, d8, d9, ea, h2 int32
	var h3, b4, b5, eb, ec, ed, ee, ac, au, ef, eg, h4, h5, eh, b6, ei int32
	var ej, ek, el, em, en, eo, a0, h6, ep, eq, b7, er, es, et, eu, h7 int32
	var ev, h8, ew, ex, ey, a1, ez, eA, h9, a2, a3, av, ad, ae, af, eB int32
	var eC, eD, w, x, b8, a4, eE, eF, eG, eH, ia, K, D, ib, eI, ic int32
	var id, ie, ig, ih, b9, eJ, ca, eK, ii, eL, cb, eM, ij, ik, cc, cd int32
	var eN, il, eO, im, in, io, ip, eP, eQ, a5, iq, eR, ir, is, it, iu int32
	var iv, ag, eS, a6, eT, eU, eV, eW, eX, eY, eZ, a7, e0, e1, e2, a8 int32
	var e3, e4, e5, a9, e6, e7, e8, ba, e9, fa, fb, fc, fd, fe, ff, fg int32
	var E, fh, L, iw, fi, ix, fj, iy, iz, s, bb, fk, fl, fm, iA, ce int32
	var fn, iB, iC, cf, fo, fp, e, iD, cg, fq, iE, ch, fr, iF, fs, ft int32
	var iG, aw, ci, fu, cj, fv, fw, fx, fy, ax, fz, ck, cl, cm, iH, iI int32
	var cn, fA, iJ, iK, iL, iM, ay, fB, bc, y, iN, iO, iP, iQ, iR, bd int32
	var fC, fD, az, fE, co, cp, t, fF, fG, fH, fI, fJ, fK, iS, n, cq int32
	var fL, aA, z, iT, iU, ah, ai, fM, fN, cr, cs, fO, fP, F, N, be int32
	var bf, fQ, aB, fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0, ct, cu, cv int32
	var cw, cx, bg, bh, cy, cz, cA, f1, O, P, bi, aC, aD, aE, aF, aG int32
	var aH, bj, f2, f3, f4, f5, aI, f6, f7, aJ, bk, f8, f9, bl, ga, gb int32
	var bm, gc, gd, ge, gf, gg, gh, gi, Q, R, S, A, T, gj, gk, gl int32
	var gm, gn, gp, bn, gq, gr, bo, gs, gt, aK, aL int32
	var iV int64
	var iW, iX, gu, aM, aj float64
	_, _, _ = gE, gJ, gM
	gv = m.G0
	b = gv - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	cB = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = gw
	iV = *(*int64)(unsafe.Add(a, uint32(cB)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = iV
	if l3 == 0 {
		goto ae
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bp < 0 {
		goto u
	}
	if bp == 0 {
		goto ae
	}
	switch l2 {
	case 0:
		goto af
	case 1:
		goto ag
	case 2:
		goto aS
	default:
	}
aT:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = U + 14100
	gJ = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto aU
	}
	cM = U + 7868
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cM
	if l2 < 1 {
		goto aW
	}
	cN = 2
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cN
	if l2 < 1 {
		goto aY
	}
	cO = U + 29262
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cO
	gK = m.G16
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	gM = m.Env.PyErr_Format(m, gL, U+106450, b)
	a = m.M
i:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aR == 0 {
		goto v
	}
	cP = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < cP {
		goto v
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = cQ
	if cQ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
v:
	cR = m.G1
	Fn8160(m, cR+14070, 47, cR+1010)
	a = m.M
	aK = 0
	aL = b
j:
	m.G0 = aL + 96
	return aK
k:
	if T == 0 {
		goto w
	}
	gj = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < gj {
		goto w
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = gk
	if gk != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
w:
	if R == 0 {
		goto x
	}
	gl = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < gl {
		goto x
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = gm
	if gm != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
x:
	if S == 0 {
		goto y
	}
	gn = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < gn {
		goto y
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = gp
	if gp != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
y:
	bn = *(*int32)(unsafe.Add(a, uint32(A)+72))
	if bn == 0 {
		goto z
	}
	gq = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < gq {
		goto z
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = gr
	if gr != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
z:
	bo = *(*int32)(unsafe.Add(a, uint32(A)+76))
	if bo == 0 {
		aK = Q
		aL = A
		goto j
	}
	gs = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < gs {
		aK = Q
		aL = A
		goto j
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = gt
	if gt != 0 {
		aK = Q
		aL = A
		goto j
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
	aK = Q
	aL = A
	goto j
ah:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bk == 0 {
		goto A
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < f8 {
		goto A
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = f9
	if f9 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
A:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bl == 0 {
		goto B
	}
	ga = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < ga {
		goto B
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = gb
	if gb != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
B:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bm == 0 {
		goto C
	}
	gc = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < gc {
		goto C
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = gd
	if gd != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
C:
	if aJ == 0 {
		goto D
	}
	ge = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < ge {
		goto D
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = gf
	if gf != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
D:
	if aI == 0 {
		goto E
	}
	gg = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < gg {
		goto E
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = gh
	if gh != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
E:
	gi = m.G1
	Fn8160(m, gi+14070, f7, gi+1010)
	a = m.M
	Q = 0
	R = f4
	S = f5
	A = b
	T = f6
	goto k
d:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bj == 0 {
		goto F
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < f2 {
		goto F
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = f3
	if f3 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
F:
	f4 = aC
	f5 = aD
	aI = aE
	f6 = aF
	f7 = aG
	aJ = aH
	goto ah
b:
	bi = 0
	aC = bi
	aD = bi
	aE = O
	aF = bi
	aG = P
	aH = bi
	goto d
G:
	hp = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[99])))
	hq = *(*int32)(unsafe.Add(a, uint32(B)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(hq)+72))
	if dq == 0 {
		goto a0
	}
	hr = m.T0[dq].(func(*base.Module, int32, int32) int32)(m, B, dp)
	a = m.M
	l = hr
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l
	if l != 0 {
		goto a2
	}
	cu = 0
	cv = 49
ai:
	cw = 0
	f4 = cu
	f5 = cw
	aI = cw
	f6 = p
	f7 = cv
	aJ = cw
	goto ah
a3:
	cV = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gT = m.G27
	gU = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[100])))
	if cV != gT {
		goto a4
	}
	bB = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bB&1 == 0 {
		goto a5
	}
	cX = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cX {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cX + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	o = f
a7:
	c0 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	g3 = m.G25
	g4 = m.G1
	if c0 != g3 {
		goto a8
	}
	iX = *(*float64)(unsafe.Add(a, uint32(o)+8))
	aM = iX
l:
	ha = m.Env.PyFloat_FromDouble(m, base.F64_add(aM, float64(0.999)))
	a = m.M
	i = ha
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i
	bD = 0
	X = 48
	if i == bD {
		O = bD
		P = X
		goto b
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < c2 {
		goto aj
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = c3
	if c3 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aj:
	hb = *(*int32)(unsafe.Add(a, uint32(i)+4))
	hc = m.G27
	if hb != hc {
		goto ba
	}
	bE = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bE {
		c5 = bE
		goto bb
	}
	c4 = bE + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = c4
	c5 = c4
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = i
	bG = c5
	g = i
bc:
	if 1073741823 < bG {
		goto ak
	}
	c6 = bG + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = c6
	if c6 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ak:
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aT
	k = m.Env.PyLong_FromLong(m, aT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = k
	if k == aT {
		O = aT
		P = X
		goto b
	}
	he = m.G5
	if g == he {
		goto al
	}
	hf = m.G5
	if k == hf {
		goto al
	}
	bH = 0
	if g == k {
		an = bH
		goto m
	}
	ak = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if ak != bI {
		goto bd
	}
	al = int32(uint32(ak) >> 3)
be:
	if al == 0 {
		an = bH
		goto m
	}
	if al == 1 {
		goto bf
	}
	dc = al<<2 + 8
	bK = k + dc
	bL = al
	bM = g + dc
bg:
	hg = *(*int32)(unsafe.Add(a, uint32(bM)))
	hh = *(*int32)(unsafe.Add(a, uint32(bK)))
	bN = hg - hh
	if uint32(bL) < 2 {
		am = bN
		goto am
	}
	dd = -4
	if bN == 0 {
		bK = bK + dd
		bL = bL + -1
		bM = bM + dd
		goto bg
	}
	am = bN
am:
	if am == 0 {
		an = bH
		goto m
	}
	if ak&2 != 0 {
		goto bh
	}
	dg = am
bi:
	aU = dg
H:
	an = base.B2i32(0 < aU)
m:
	dh = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dh {
		goto an
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = di
	if di != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
an:
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bO
	if an == bO {
		goto bj
	}
	dj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dj {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = dj + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
bl:
	dm = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dm {
		goto ao
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dn
	if dn != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	Z = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ao = *(*int32)(unsafe.Add(a, uint32(Z)))
	if ao < 1073741824 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Z
I:
	do = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = do
	c = f
	bP = do
	B = cS
	bQ = V
	bR = V
	bS = V
	p = Z
	goto G
ap:
	gO = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[101])))
	cT = *(*int32)(unsafe.Add(a, uint32(bA)))
	gP = m.G5
	if 1073741823 < cT {
		c = gP
		bP = 1
		B = bw
		bQ = bx
		bR = by
		bS = bz
		p = bA
		goto G
	}
	cU = 1
	*(*int32)(unsafe.Add(a, uint32(bA))) = cT + cU
	gQ = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[101])))
	gS = m.G5
	c = gS
	bP = cU
	B = bw
	bQ = bx
	bR = by
	bS = bz
	p = gR
	goto G
J:
	cS = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aS
	V = b + 60
	gN = m.G5
	if f != gN {
		goto a3
	}
	bw = cS
	bx = V
	by = V
	bz = V
	goto ap
ae:
	switch l2 + -1 {
	case 0:
		bt = 0
		goto aq
	case 1:
		goto bn
	default:
		goto aT
	}
u:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aO == 0 {
		goto i
	}
	cH = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < cH {
		goto i
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = cI
	if cI != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	goto i
af:
	gx = m.G1
	gy = Fn8329(m, l3, l1+l2<<2, b+56, b+72, l2, bp, gx+14100)
	a = m.M
	if gy < 0 {
		goto u
	}
	cE = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if cE != 0 {
		bs = cE
		goto bo
	}
	gz = m.G5
	cF = *(*int32)(unsafe.Add(a, uint32(gz)))
	if 1073741823 < cF {
		goto bp
	}
	gA = m.G5
	*(*int32)(unsafe.Add(a, uint32(gA))) = cF + 1
bp:
	cG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cG
	bs = cG
bo:
	if l2 != 0 {
		f = bs
		goto J
	}
	gB = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if gB != 0 {
		f = bs
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	aN = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aN + 14100
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aN + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aN + 107070
	gC = m.G16
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	gE = m.Env.PyErr_Format(m, gD, aN+106450, b+32)
	a = m.M
	goto u
ag:
	br = *(*int32)(unsafe.Add(a, uint32(l1)))
	cD = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < cD {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = cD + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = br
	goto af
aS:
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < cC {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = cC + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bq
	goto ag
aq:
	bu = *(*int32)(unsafe.Add(a, uint32(l1)))
	cK = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < cK {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = cK + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bu
	if bt != 0 {
		f = bt
		goto J
	}
	gF = m.G5
	cL = *(*int32)(unsafe.Add(a, uint32(gF)))
	if 1073741823 < cL {
		goto bt
	}
	gG = m.G5
	*(*int32)(unsafe.Add(a, uint32(gG))) = cL + 1
bt:
	gH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = gH
	gI = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aQ
	bv = b + 60
	bw = gI
	bx = bv
	by = bv
	bz = bv
	goto ap
bn:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < cJ {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = cJ + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aP
	bt = aP
	goto aq
aU:
	cM = U + 8549
	goto aV
aW:
	cN = 1
	goto aX
aY:
	cO = U + 107070
	goto aZ
n:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = W
	if W != 0 {
		o = W
		goto a7
	}
	O = 0
	P = 48
	goto b
bv:
	gZ = m.G27
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)+48))
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)+8))
	g2 = m.T0[g1].(func(*base.Module, int32, int32) int32)(m, f, cW)
	a = m.M
	W = g2
	goto n
a4:
	gW = m.G25
	if cV != gW {
		goto bw
	}
	iW = *(*float64)(unsafe.Add(a, uint32(f)+8))
	gX = m.Env.PyFloat_FromDouble(m, base.F64_mul(iW, float64(1000)))
	a = m.M
	W = gX
	goto n
a5:
	if bB&-8 != 8 {
		goto bv
	}
	cY = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if bB&2 != 0 {
		goto bx
	}
	cZ = cY
by:
	gV = m.Env.PyLong_FromLongLong(m, base.I64_extend_i32_s(cZ)*1000)
	a = m.M
	W = gV
	goto n
bx:
	cZ = 0 - cY
	goto by
bw:
	gY = m.Env.PyNumber_Multiply(m, f, cW)
	a = m.M
	W = gY
	goto n
a8:
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[102])))
	g6 = m.G27
	if c0 != g6 {
		goto bz
	}
	bC = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if bC&1 != 0 {
		aM = float64(0)
		goto l
	}
	if 15 < uint32(bC) {
		goto bA
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aM = base.F64_convert_i32_s(g7 * (1 - bC&2))
	goto l
bz:
	g9 = m.Env.PyNumber_Add(m, o, g5)
	a = m.M
	i = g9
	goto a9
bA:
	gu = m.Env.PyLong_AsDouble(m, o)
	a = m.M
	if base.F64_ne(gu, float64(-1)) != 0 {
		aM = gu
		goto l
	}
	g8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g8 == 0 {
		aM = float64(-1)
		goto l
	}
	c1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c1
	O = c1
	P = 48
	goto b
ba:
	bF = m.Env.PyNumber_Long(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bF
	if bF == 0 {
		O = bD
		P = X
		goto b
	}
	hd = *(*int32)(unsafe.Add(a, uint32(i)))
	bG = hd
	g = bF
	goto bc
bf:
	hj = *(*int32)(unsafe.Add(a, uint32(g)+12))
	hk = *(*int32)(unsafe.Add(a, uint32(k)+12))
	am = hj - hk
	goto am
al:
	de = 0
	hi = m.Env.PyObject_RichCompare(m, g, k, int32(4))
	a = m.M
	df = Fn8336(m, hi)
	a = m.M
	if df < de {
		O = de
		P = X
		goto b
	}
	an = df
	goto m
bd:
	c7 = 3
	bJ = ak & c7
	c8 = bI & c7
	if !(uint32(bJ) <= uint32(c8)) {
		aU = -1
		goto H
	}
	if !(uint32(c8) <= uint32(bJ)) {
		aU = 1
		goto H
	}
	c9 = 3
	da = int32(uint32(ak) >> (uint(c9) % 32))
	db = (da - int32(uint32(bI)>>(uint(c9)%32))) * (1 - bJ)
	if db != 0 {
		aU = db
		goto H
	}
	al = da
	goto be
bh:
	dg = 0 - am
	goto bi
bj:
	dk = 0
	aV = m.Env.PyLong_FromLong(m, dk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aV
	if aV == dk {
		O = bO
		P = X
		goto b
	}
	hl = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	hm = m.G27
	if hl == hm {
		dl = aV
		goto bB
	}
	Y = 0
	hn = Fn8337(m, b+80)
	a = m.M
	if hn < Y {
		aC = Y
		aD = Y
		aE = Y
		aF = Y
		aG = X
		aH = Y
		goto d
	}
	ho = *(*int32)(unsafe.Add(a, uint32(b)+80))
	dl = ho
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dl
	goto bl
bm:
	*(*int32)(unsafe.Add(a, uint32(Z))) = ao + 1
	if ao == 1073741823 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = ao
	if ao != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	goto I
a0:
	hs = m.Env.PyObject_GetAttr(m, B, dp)
	a = m.M
	l = hs
	goto a1
K:
	f1 = 0
	aC = f1
	aD = f1
	aE = cy
	aF = p
	aG = cz
	aH = cA
	goto d
o:
	cy = bg
	cz = bh
	cA = 0
	goto K
bC:
	cx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cx
	Q = ct
	R = cx
	S = cx
	A = b
	T = p
	goto k
a2:
	ht = m.G26
	if l == ht {
		goto ar
	}
	hu = m.G14
	if l == hu {
		goto ar
	}
	hv = m.G5
	if l != hv {
		goto bD
	}
ar:
	hw = m.G26
	dt = base.B2i32(l == hw)
bE:
	du = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < du {
		goto as
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dv
	if dv != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
as:
	bT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bT
	if dt == bT {
		goto bF
	}
	dw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dw
	dx = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[103])))
	bU = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[104])))
	hy = *(*int32)(unsafe.Add(a, uint32(bU)+12))
	ap = m.Env.X_PyDict_GetItem_KnownHash(m, hx, bU, hy)
	a = m.M
	if ap == dw {
		goto bG
	}
	dy = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dy {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = dy + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ap
	L = ap
bI:
	iw = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[105])))
	ix = *(*int32)(unsafe.Add(a, uint32(L)+4))
	fj = *(*int32)(unsafe.Add(a, uint32(ix)+72))
	if fj == 0 {
		goto bJ
	}
	iy = m.T0[fj].(func(*base.Module, int32, int32) int32)(m, L, fi)
	a = m.M
	s = iy
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s
	bb = 50
	if s != 0 {
		goto bL
	}
	bg = 0
	bh = bb
	goto o
bD:
	dr = 0
	ds = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if dr <= ds {
		dt = ds
		goto bE
	}
	bg = dr
	bh = 49
	goto o
bF:
	d = m.Env.PyList_New(m, int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	if d != 0 {
		goto bM
	}
	cu = bT
	cv = 52
	goto ai
bG:
	dz = m.Env.PyErr_Occurred(m)
	a = m.M
	if dz == 0 {
		goto at
	}
	hz = m.G20
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	hB = m.Env.PyErr_GivenExceptionMatches(m, dz, hA)
	a = m.M
	if hB != 0 {
		goto bN
	}
	dA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dA
	bg = dA
	bh = 50
	goto o
at:
	bV = Fn8163(m, bU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bV
	if bV != 0 {
		L = bV
		goto bI
	}
	bg = 0
	bh = 50
	goto o
bN:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto at
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	aq = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	hC = *(*int32)(unsafe.Add(a, uint32(aq)+92))
	bW = hC
bO:
	G = *(*int32)(unsafe.Add(a, uint32(bW)))
	if G == 0 {
		goto bP
	}
	hD = m.G5
	if G != hD {
		goto bQ
	}
bP:
	dB = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	if dB != 0 {
		bW = dB
		goto bO
	}
	bX = 0
	H = bX
	h = bX
	j = bX
bR:
	dE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dE
	dF = m.G1
	hF = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[103])))
	bZ = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[106])))
	hG = *(*int32)(unsafe.Add(a, uint32(bZ)+12))
	ar = m.Env.X_PyDict_GetItem_KnownHash(m, hF, bZ, hG)
	a = m.M
	if ar == dE {
		goto bS
	}
	dG = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dG {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = dG + 1
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ar
	I = ar
bU:
	hK = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[107])))
	hL = *(*int32)(unsafe.Add(a, uint32(I)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(hL)+72))
	if dJ == 0 {
		goto bV
	}
	hM = m.T0[dJ].(func(*base.Module, int32, int32) int32)(m, I, dI)
	a = m.M
	q = hM
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = q
	if q == 0 {
		goto e
	}
	dK = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dK {
		goto au
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dL
	if dL != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	hO = *(*int32)(unsafe.Add(a, uint32(q)+4))
	hP = m.G32
	if hO == hP {
		goto bX
	}
	C = 0
	J = q
	aW = -2147483647
	aX = bR
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = C
	dQ = 0
	aY = Fn8153(m, J, aX, aW, dQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aY
	if C == dQ {
		goto M
	}
	dR = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dR {
		goto M
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dS
	if dS != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	dT = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dT {
		goto av
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dU
	if dU != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
av:
	dV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dV
	if aY == dV {
		goto bY
	}
	hQ = m.G5
	dW = *(*int32)(unsafe.Add(a, uint32(b)+88))
	dX = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aY != hQ {
		goto bZ
	}
	ep = dW
	eq = dX
b0:
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b7
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b7
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eq
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ep
	if h == b7 {
		goto N
	}
	er = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < er {
		goto N
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = es
	if es != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
N:
	if H == 0 {
		goto O
	}
	et = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < et {
		goto O
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eu
	if eu != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
O:
	h7 = m.G5
	if j == 0 {
		E = h7
		goto c
	}
	ev = *(*int32)(unsafe.Add(a, uint32(j)))
	h8 = m.G5
	if 1073741823 < ev {
		E = h8
		goto c
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ew
	ex = m.G5
	if ew != 0 {
		E = ex
		goto c
	}
	fg = ex
b1:
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	E = fg
c:
	fh = *(*int32)(unsafe.Add(a, uint32(d)))
	if fh <= 1073741823 {
		goto b2
	}
	Q = d
	R = d
	S = E
	A = b
	T = p
	goto k
bQ:
	dC = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dC {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = dC + 1
b3:
	bY = *(*int32)(unsafe.Add(a, uint32(G)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < dD {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = dD + 1
b4:
	hE = m.Env.PyException_GetTraceback(m, G)
	a = m.M
	H = G
	h = bY
	j = hE
	goto bR
f:
	b8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b8
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b8
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if a4 == b8 {
		goto P
	}
	eE = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < eE {
		goto P
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = eF
	if eF != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
P:
	eG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eG
	eH = *(*int32)(unsafe.Add(a, uint32(aq)+88))
	ia = m.G73
	if eH == eG {
		ag = x
		goto g
	}
	K = *(*int32)(unsafe.Add(a, uint32(eH)+4))
	D = *(*int32)(unsafe.Add(a, uint32(ia)))
	if K == D {
		goto Q
	}
	ib = *(*int32)(unsafe.Add(a, uint32(D)+4))
	eI = *(*int32)(unsafe.Add(a, uint32(ib)+84))
	if eI&67108864 == 0 {
		goto b5
	}
	ic = Fn8338(m, K, D)
	a = m.M
	cc = ic
aw:
	if cc == 0 {
		ag = x
		goto g
	}
Q:
	cd = m.G1
	Fn8160(m, cd+14070, x, cd+1010)
	a = m.M
	Fn8339(m, aq, b+92, b+88, b+84)
	a = m.M
	eN = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[99])))
	il = *(*int32)(unsafe.Add(a, uint32(B)+4))
	eO = *(*int32)(unsafe.Add(a, uint32(il)+76))
	if eO == 0 {
		goto b6
	}
	im = m.G26
	in = m.T0[eO].(func(*base.Module, int32, int32, int32) int32)(m, B, eN, im)
	a = m.M
	eP = in
b7:
	if 0 <= eP {
		goto b8
	}
	ag = 59
g:
	eS = *(*int32)(unsafe.Add(a, uint32(aq)+92))
	a6 = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = H
	if a6 == 0 {
		goto R
	}
	eT = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < eT {
		goto R
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = eU
	if eU != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
R:
	if h == 0 {
		goto S
	}
	eV = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eV {
		goto S
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eW
	if eW != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
S:
	eX = 0
	if j == eX {
		goto T
	}
	eY = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eY {
		goto T
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eZ
	if eZ != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
T:
	aC = d
	aD = w
	aE = eX
	aF = p
	aG = ag
	aH = 0
	goto d
U:
	eB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = eB
	if af == eB {
		w = ad
		x = ae
		goto f
	}
	eC = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < eC {
		w = ad
		x = ae
		goto f
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = eD
	if eD != 0 {
		w = ad
		x = ae
		goto f
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	w = ad
	x = ae
	goto f
p:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = av
	ad = r
	ae = a3
	af = av
	goto U
e:
	h9 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ad = 0
	ae = 54
	af = h9
	goto U
bY:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if a1 == 0 {
		goto e
	}
	ez = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < ez {
		goto e
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = eA
	if eA != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
	goto e
ax:
	ey = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ey
	w = ey
	x = 54
	goto f
bS:
	dH = m.Env.PyErr_Occurred(m)
	a = m.M
	if dH == 0 {
		goto b9
	}
	hH = m.G20
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	hJ = m.Env.PyErr_GivenExceptionMatches(m, dH, hI)
	a = m.M
	if hJ == 0 {
		goto ax
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b9:
	b0 = Fn8163(m, bZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b0
	if b0 == 0 {
		goto ax
	}
	I = b0
	goto bU
bV:
	hN = m.Env.PyObject_GetAttr(m, I, dI)
	a = m.M
	q = hN
	goto bW
bX:
	aa = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(q)+8))
	dM = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dM {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = dM + 1
ca:
	dN = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dN {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = dN + 1
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ab
	b1 = 2
	b2 = b + 56
	dO = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dO {
		C = aa
		J = ab
		aW = b1
		aX = b2
		goto L
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dP
	if dP != 0 {
		C = aa
		J = ab
		aW = b1
		aX = b2
		goto L
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	C = aa
	J = ab
	aW = b1
	aX = b2
	goto L
bZ:
	dY = dX
	r = aY
	as = dW
cc:
	dZ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dZ <= aZ {
		goto ay
	}
	if aZ <= dZ>>1 {
		goto ay
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < d0 {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = d0 + 1
cd:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aZ + 1
	hR = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(hR+aZ<<2))) = r
ce:
	d1 = m.G1
	hT = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[103])))
	b3 = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[106])))
	hU = *(*int32)(unsafe.Add(a, uint32(b3)+12))
	at = m.Env.X_PyDict_GetItem_KnownHash(m, hT, b3, hU)
	a = m.M
	if at == 0 {
		goto cf
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < d2 {
		u = at
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = d2 + 1
	u = at
az:
	hY = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[107])))
	hZ = *(*int32)(unsafe.Add(a, uint32(u)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(hZ)+72))
	if d7 == 0 {
		goto cg
	}
	h0 = m.T0[d7].(func(*base.Module, int32, int32) int32)(m, u, d6)
	a = m.M
	v = h0
ch:
	d8 = 57
	if v != 0 {
		goto ci
	}
	a2 = u
	a3 = d8
	av = 0
	goto p
cj:
	ep = a0
	eq = a0
	goto b0
ay:
	hS = m.Env.PyList_Append(m, d, r)
	a = m.M
	if hS != -1 {
		goto ce
	}
	a2 = dY
	a3 = 56
	av = as
	goto p
cf:
	d3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d3 == 0 {
		goto aA
	}
	hV = m.G20
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	hX = m.Env.PyErr_GivenExceptionMatches(m, d3, hW)
	a = m.M
	if hX != 0 {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = as
	d4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d4
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d4
	ad = r
	ae = 57
	af = as
	goto U
aA:
	d5 = Fn8163(m, b3)
	a = m.M
	if d5 != 0 {
		u = d5
		goto az
	}
	a2 = 0
	a3 = 57
	av = as
	goto p
ck:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aA
cg:
	h1 = m.Env.PyObject_GetAttr(m, u, d6)
	a = m.M
	v = h1
	goto ch
ci:
	d9 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < d9 {
		goto aB
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ea
	if ea != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aB:
	h2 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	h3 = m.G32
	if h2 == h3 {
		goto cl
	}
	ac = 0
	au = v
	ef = -2147483647
	eg = bS
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ac
	h4 = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h5
	eh = 0
	b6 = Fn8153(m, au, eg, ef, eh)
	a = m.M
	if ac == eh {
		goto V
	}
	ei = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ei {
		goto V
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ej
	if ej != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
V:
	ek = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < ek {
		goto aC
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = el
	if el != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aC:
	if b6 != 0 {
		goto cn
	}
	em = 0
	a2 = em
	a3 = d8
	av = em
	goto p
cl:
	b4 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	eb = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < eb {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = eb + 1
co:
	ec = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < ec {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = ec + 1
cp:
	ed = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ed {
		goto aD
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ee
	if ee != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aD:
	ac = b5
	au = b4
	ef = 2
	eg = b + 56
	goto cm
cn:
	en = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < en {
		goto aE
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eo
	if eo != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aE:
	a0 = 0
	h6 = m.G5
	if b6 != h6 {
		dY = a0
		r = b6
		as = a0
		goto cc
	}
	goto cj
aF:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if a7 == 0 {
		goto W
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < e0 {
		goto W
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = e1
	if e1 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
W:
	e2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = e2
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if a8 == e2 {
		goto X
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < e3 {
		goto X
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = e4
	if e4 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
X:
	e5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e5
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if a9 == e5 {
		goto Y
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < e6 {
		goto Y
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = e7
	if e7 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
Y:
	e8 = *(*int32)(unsafe.Add(a, uint32(aq)+92))
	ba = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = H
	e9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e9
	if ba == e9 {
		goto Z
	}
	fa = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < fa {
		goto Z
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = fb
	if fb != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
Z:
	if h == 0 {
		goto aa
	}
	fc = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fc {
		goto aa
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fd
	if fd != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aa:
	if j == 0 {
		E = w
		goto c
	}
	fe = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fe {
		E = w
		goto c
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ff
	if ff != 0 {
		E = w
		goto c
	}
	fg = w
	goto b1
b5:
	id = *(*int32)(unsafe.Add(a, uint32(K)+4))
	ie = *(*int32)(unsafe.Add(a, uint32(id)+84))
	if -1 < ie {
		goto q
	}
	if -1 < eI {
		goto q
	}
	ig = *(*int32)(unsafe.Add(a, uint32(K)+84))
	if ig&1073741824 == 0 {
		goto q
	}
	ih = int32(*(*uint8)(unsafe.Add(a, uint32(D)+87)))
	if ih&64 == 0 {
		goto q
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(K)+172))
	if b9 == 0 {
		goto cq
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(b9)+8))
	if eJ < 1 {
		ag = x
		goto g
	}
	ca = b9 + 16
	eK = eJ
cr:
	ii = *(*int32)(unsafe.Add(a, uint32(ca)))
	if ii == D {
		goto Q
	}
	eL = eK + -1
	if eL == 0 {
		ag = x
		goto g
	}
	ca = ca + 4
	eK = eL
	goto cr
q:
	ik = m.Env.PyErr_GivenExceptionMatches(m, K, D)
	a = m.M
	cc = ik
	goto aw
cq:
	cb = K
cs:
	if cb == 0 {
		goto ct
	}
	eM = *(*int32)(unsafe.Add(a, uint32(cb)+128))
	if eM != D {
		cb = eM
		goto cs
	}
	goto Q
ct:
	ij = m.G23
	cc = base.B2i32(D == ij)
	goto aw
b6:
	io = m.G26
	ip = m.Env.PyObject_SetAttr(m, B, eN, io)
	a = m.M
	eP = ip
	goto b7
b8:
	eQ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if eQ <= a5 {
		goto aG
	}
	if a5 <= eQ>>1 {
		goto aG
	}
	iq = m.G5
	eR = *(*int32)(unsafe.Add(a, uint32(iq)))
	if 1073741823 < eR {
		goto cu
	}
	ir = m.G5
	*(*int32)(unsafe.Add(a, uint32(ir))) = eR + 1
cu:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = a5 + 1
	is = *(*int32)(unsafe.Add(a, uint32(d)+12))
	it = m.G5
	*(*int32)(unsafe.Add(a, uint32(is+a5<<2))) = it
	goto aF
aG:
	iu = m.G5
	iv = m.Env.PyList_Append(m, d, iu)
	a = m.M
	if iv != -1 {
		goto aF
	}
	ag = 60
	goto g
b2:
	*(*int32)(unsafe.Add(a, uint32(d))) = fh + 1
	Q = d
	R = d
	S = E
	A = b
	T = p
	goto k
bJ:
	iz = m.Env.PyObject_GetAttr(m, L, fi)
	a = m.M
	s = iz
	goto bK
bL:
	fk = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fk {
		goto aH
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fl
	if fl != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aH:
	fm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fm
	if bP == fm {
		goto cv
	}
	iA = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[109])))
	fn = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < fn {
		cf = ce
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = fn + 1
	iB = m.G1
	iC = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[109])))
	cf = iC
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cf
	z = cf
h:
	iT = *(*int32)(unsafe.Add(a, uint32(s)+4))
	iU = m.G32
	if iT == iU {
		goto cx
	}
	F = 0
	N = s
	be = -2147483647
	bf = bQ
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = F
	fQ = 0
	aB = Fn8153(m, N, bf, be, fQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aB
	if F == fQ {
		goto ac
	}
	fR = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fR {
		goto ac
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fS
	if fS != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	fT = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fT {
		goto aI
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fU
	if fU != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	fV = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fV {
		goto aJ
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fW
	if fW != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aJ:
	fX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fX
	if aB != 0 {
		goto cy
	}
	cy = 0
	cz = bb
	cA = fX
	goto K
cv:
	fo = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fo {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fo + 1
cz:
	fp = 0
	e = m.Env.PyLong_FromLong(m, fp)
	a = m.M
	if e != 0 {
		goto cA
	}
	co = fp
	cp = 0
aK:
	aC = 0
	aD = co
	aE = cp
	aF = p
	aG = bb
	aH = c
	goto d
a:
	fF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fF {
		goto aL
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fG
	if fG != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aL:
	if t == 0 {
		goto cB
	}
	fH = *(*int32)(unsafe.Add(a, uint32(c)))
	if fH <= 1073741823 {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	z = c
	goto h
r:
	t = 0
	goto a
cA:
	iD = m.G5
	if e == iD {
		goto aM
	}
	cg = 0
	if c == e {
		t = cg
		goto a
	}
	fq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iE = m.G25
	if fq != iE {
		goto cD
	}
	aj = *(*float64)(unsafe.Add(a, uint32(c)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(ch) {
		goto cE
	}
	fr = 1
	iF = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if base.F64_gt(aj, base.F64_convert_i32_s(iF*(fr-ch&3))) != 0 {
		t = fr
		goto a
	}
	goto r
s:
	fE = 0
	if fE <= az {
		t = az
		goto a
	}
	co = fE
	cp = e
	goto aK
aN:
	y = m.Env.PyObject_RichCompare(m, c, e, int32(4))
	a = m.M
	if y != 0 {
		goto cF
	}
	co = 0
	cp = e
	goto aK
t:
	t = base.B2i32(0 < bc)
	goto a
ad:
	if ay == 0 {
		t = cg
		goto a
	}
	if aw&2 != 0 {
		goto cG
	}
	fB = ay
cH:
	bc = fB
	goto t
cI:
	iL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	iM = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ay = iL - iM
	goto ad
aM:
	iJ = m.Env.PyObject_RichCompare(m, c, e, int32(4))
	a = m.M
	iK = Fn8336(m, iJ)
	a = m.M
	az = iK
	goto s
cD:
	iG = m.G27
	if fq != iG {
		goto aM
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aw != ci {
		goto cJ
	}
	ax = int32(uint32(aw) >> 3)
cK:
	if ax == 0 {
		t = cg
		goto a
	}
	if ax == 1 {
		goto cI
	}
	fz = ax<<2 + 8
	ck = ax
	cl = c + fz
	cm = e + fz
cL:
	iH = *(*int32)(unsafe.Add(a, uint32(cl)))
	iI = *(*int32)(unsafe.Add(a, uint32(cm)))
	cn = iH - iI
	if uint32(ck) < 2 {
		ay = cn
		goto ad
	}
	fA = -4
	if cn == 0 {
		ck = ck + -1
		cl = cl + fA
		cm = cm + fA
		goto cL
	}
	ay = cn
	goto ad
cE:
	if uint64(base.I64_reinterpret_f64(aj)<<1) < 18437736874454810624 {
		goto cM
	}
	if base.F64_gt(aj, float64(0)) == 0 {
		goto r
	}
	t = 1
	goto a
cM:
	fs = ch & 3
	if base.F64_ge(aj, float64(0)) == 0 {
		goto cN
	}
	ft = 1
	if uint32(ft) < uint32(fs) {
		t = ft
		goto a
	}
	if base.F64_lt(aj, float64(1.073741824e+09)) != 0 {
		goto r
	}
	goto aN
cN:
	if fs == 0 {
		goto r
	}
	if base.F64_gt(aj, float64(-1.073741824e+09)) == 0 {
		goto aN
	}
	t = 1
	goto a
cJ:
	fu = 3
	cj = aw & fu
	fv = ci & fu
	if !(uint32(cj) <= uint32(fv)) {
		bc = -1
		goto t
	}
	if !(uint32(fv) <= uint32(cj)) {
		bc = 1
		goto t
	}
	fw = 3
	fx = int32(uint32(aw) >> (uint(fw) % 32))
	fy = (fx - int32(uint32(ci)>>(uint(fw)%32))) * (1 - cj)
	if fy != 0 {
		bc = fy
		goto t
	}
	ax = fx
	goto cK
cG:
	fB = 0 - ay
	goto cH
cF:
	iN = m.G26
	if y == iN {
		goto aO
	}
	iO = m.G14
	if y == iO {
		goto aO
	}
	iP = m.G5
	if y != iP {
		goto cO
	}
aO:
	iQ = m.G26
	bd = base.B2i32(y == iQ)
cP:
	fC = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fC {
		az = bd
		goto s
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fD
	if fD != 0 {
		az = bd
		goto s
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	az = bd
	goto s
cO:
	iR = m.Env.PyObject_IsTrue(m, y)
	a = m.M
	bd = iR
	goto cP
aP:
	if 1073741823 < cq {
		goto aQ
	}
	fL = cq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fL
	if fL != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aQ:
	aA = *(*int32)(unsafe.Add(a, uint32(n)))
	if aA < 1073741824 {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = n
	z = n
	goto h
cB:
	fJ = 0
	fK = m.Env.PyLong_FromLong(m, fJ)
	a = m.M
	if fK != 0 {
		goto cR
	}
	cy = fJ
	cz = bb
	cA = c
	goto K
cC:
	fI = fH + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = fI
	n = c
	cq = fI
	goto aP
cR:
	iS = *(*int32)(unsafe.Add(a, uint32(c)))
	n = fK
	cq = iS
	goto aP
cQ:
	*(*int32)(unsafe.Add(a, uint32(n))) = aA + 1
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = n
	if aA == 1073741823 {
		z = n
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aA
	if aA != 0 {
		z = n
		goto h
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	z = n
	goto h
cx:
	ah = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(s)+8))
	fM = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fM {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = fM + 1
cS:
	fN = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < fN {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = fN + 1
cT:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ai
	cr = 2
	cs = b + 56
	fO = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fO {
		F = ah
		N = ai
		be = cr
		bf = cs
		goto ab
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fP
	if fP != 0 {
		F = ah
		N = ai
		be = cr
		bf = cs
		goto ab
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	F = ah
	N = ai
	be = cr
	bf = cs
	goto ab
cy:
	fY = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < fY {
		goto aR
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = fZ
	if fZ != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aR:
	f0 = 0
	ct = m.Env.PyList_New(m, f0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ct
	if ct != 0 {
		goto bC
	}
	cu = f0
	cv = 51
	goto ai
}
func Fn8739(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var gU, l, c1, gV, bo, c2, b1, c3, b2, c4, gW, gX, b3, c5, b4, c6 int32
	var bp, gY, gZ, g0, g1, g2, c7, b5, b6, c8, g3, c9, da, b7, aE, aF int32
	var g4, g5, g6, g7, db, aG, n, dc, g8, g9, dd, ha, hb, hc, N, b8 int32
	var hd, he, hf, hg, de, df, dg, aw, dh, hh, b9, di, hi, hj, e, dj int32
	var hk, hl, dk, hm, hn, ho, O, dl, hp, hq, hr, hs, dm, dn, do, dp int32
	var dq, dr, ds, ax, dt, ht, ca, du, hu, hv, b, dv, hw, hx, dw, hy int32
	var hz, hA, o, hB, dx, cb, hC, hD, hE, hF, a4, cc, dy, dz, hG, dA int32
	var hH, hI, hJ, hK, hL, dB, hM, dC, hN, a5, dD, hO, dE, a6, dF, dG int32
	var hP, cd, dH, hQ, hR, dI, hS, hT, dJ, hU, hV, hW, ce, g, dK, hX int32
	var hY, dL, hZ, h0, h1, R, h2, h3, h4, h5, dM, dN, dO, dP, dQ, dR int32
	var h6, h7, dS, h8, h9, ia, p, ib, ic, id, ie, dT, dU, dV, ay, dW int32
	var ig, cf, dX, ih, ii, P, ij, ik, dY, dZ, d0, il, cg, bq, d1, f int32
	var d2, im, in, d3, io, ip, iq, Q, ir, is, it, iu, d4, d5, d6, az int32
	var d7, iv, ch, d8, iw, ix, c, iy, d9, iz, ea, iA, iB, d, iC, eb int32
	var iD, ec, iE, iF, h, aH, br, iG, iH, ed, ee, iI, iJ, ef, iK, iL int32
	var ci, iM, iN, eg, iO, iP, cj, at, ck, iQ, eh, iR, iS, iT, iU, iV int32
	var iW, iX, iY, iZ, i0, i1, bs, bt, aA, bu, ei, ej, ek, el, au, cl int32
	var i2, em, i3, i4, i5, i6, i7, i8, i9, ja, jb, jc, jd, bv, aB, T int32
	var en, eo, ep, eq, cm, je, er, jf, jg, jh, ji, jj, jk, jl, jm, jn int32
	var jo, jp, bw, cn, aC, av, co, es, et, jq, jr, eu, js, jt, ev, ew int32
	var ex, ey, ez, bx, eA, eB, eC, eD, eE, eF, i, by, ju, jv, eG, jw int32
	var cp, eH, jx, jy, eI, j, eJ, eK, aI, aJ, eL, eM, eN, aK, aL, eO int32
	var eP, eQ, eR, eS, k, eT, eU, jz, eV, jA, jB, jC, jD, a7, cq, eW int32
	var eX, jE, eY, jF, jG, jH, jI, jJ, eZ, jK, e0, jL, a8, jM, e1, aM int32
	var bz, e2, e3, jN, jO, jP, jQ, jR, jS, jT, e4, jU, jV, jW, a9, cr int32
	var e5, e6, jX, e7, jY, jZ, j0, j1, j2, e8, j3, e9, j4, ba, j5, fa int32
	var aN, bA, fb, fc, j6, fd, j7, j8, j9, bb, cs, fe, ff, ka, fg, kb int32
	var kc, kd, ke, kf, fh, kg, fi, kh, bc, ki, fj, ct, fk, cu, cv, cw int32
	var kj, cx, fl, bd, fm, be, fn, fo, kk, aO, fp, fq, aP, fr, fs, S int32
	var ft, fu, cy, cz, kl, cA, bf, fv, bg, fw, fx, km, aQ, fy, fz, bB int32
	var fA, fB, fC, fD, bC, bD, kn, ko, kp, kq, kr, aR, bE, fE, fF, fG int32
	var fH, fI, fJ, fK, fL, fM, fN, fO, cB, fP, fQ, fR, fS, fT, fU, fV int32
	var bF, bG, bH, bI, bJ, bK, bL, bM, cC, cD, cE, bh, cF, cG, cH, cI int32
	var cJ, cK, cL, cM, fW, fX, bi, bj, bk, bl, fY, fZ, f0, f1, f2, f3 int32
	var f4, f5, f6, f7, f8, cN, bN, bO, bP, bQ, bR, bS, bT, bU, bV, f9 int32
	var ga, gb, gc, gd, ge, gf, gg, gh, gi, gj, gk, aD, cO, cP, cQ, cR int32
	var cS, cT, cU, cV, cW, cX, cY, cZ, c0, U, V, W, X, Y, Z, aa int32
	var ab, ac, ad, ae, af, ag, gl, gm, aS, aT, aU, aV, aW, aX, aY, aZ int32
	var a0, a1, a2, a3, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as int32
	var gn, gp, q, r, s, t, u, v, w, x, y, z, A, gq, B, C int32
	var D, E, F, G, H, I, J, K, L, gr, gs, gt, gu, gv, gw, gx int32
	var gy, gz, gA, gB, gC, gD, gE, gF, gG, gH, gI, gJ, gK, bW, gL, gM int32
	var bX, gN, gO, bm, bY, ks, kt, ku, bZ, gP, gQ, b0, gR, gS, gT, bn int32
	var kv int64
	_, _, _ = g0, kr, ku
	gU = m.G0
	l = gU - 96
	m.G0 = l
	*(*int64)(unsafe.Add(a, uint32(l)+72)) = 0
	c1 = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(l)+88)) = gV
	kv = *(*int64)(unsafe.Add(a, uint32(c1)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(l)+80)) = kv
	if l3 == 0 {
		goto R
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bo < 0 {
		goto i
	}
	if bo == 0 {
		goto R
	}
	c2 = l1 + l2<<2
	switch l2 {
	case 0:
		goto a0
	case 1:
		goto S
	case 2:
		goto a1
	default:
	}
a2:
	*(*int32)(unsafe.Add(a, uint32(l+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = 2
	bp = m.G1
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = bp + 53817
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = bp + 3522
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = bp + 29262
	gY = m.G16
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	g0 = m.Env.PyErr_Format(m, gZ, bp+106450, l+16)
	a = m.M
j:
	b0 = *(*int32)(unsafe.Add(a, uint32(l)+76))
	if b0 == 0 {
		goto w
	}
	gR = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < gR {
		goto w
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = gS
	if gS != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
w:
	gT = m.G1
	Fn8579(m, gT+53798, 461, gT+1614)
	a = m.M
	bn = 0
k:
	m.G0 = l + 96
	return bn
i:
	bZ = *(*int32)(unsafe.Add(a, uint32(l)+72))
	if bZ == 0 {
		goto j
	}
	gP = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < gP {
		goto j
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = gQ
	if gQ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
	goto j
e:
	*(*int32)(unsafe.Add(a, uint32(l+64))) = bm
	*(*int32)(unsafe.Add(a, uint32(l)+56)) = 2
	bY = m.G1
	*(*int32)(unsafe.Add(a, uint32(l)+48)) = bY + 53817
	*(*int32)(unsafe.Add(a, uint32(l)+52)) = bY + 3522
	*(*int32)(unsafe.Add(a, uint32(l)+60)) = bY + 29262
	ks = m.G16
	kt = *(*int32)(unsafe.Add(a, uint32(ks)))
	ku = m.Env.PyErr_Format(m, kt, bY+106450, l+48)
	a = m.M
	goto i
a3:
	bm = aE + 2
	goto e
a4:
	bm = aE + 3
	goto e
l:
	aG = *(*int32)(unsafe.Add(a, uint32(l)+72))
	n = *(*int32)(unsafe.Add(a, uint32(l)+76))
	dc = *(*int32)(unsafe.Add(a, uint32(n)+4))
	g8 = m.G9
	g9 = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[112])))
	if dc == g8 {
		goto a5
	}
	ha = m.G10
	if dc != ha {
		goto a6
	}
a5:
	hb = Fn8740(m, n, dd)
	a = m.M
	N = hb
a7:
	if N != 0 {
		goto a8
	}
	b8 = 0
	bi = b8
	bj = 468
	bk = b8
	bl = b8
m:
	fY = bi
	fZ = bj
	f0 = bk
	f1 = bl
	f2 = 0
a9:
	f3 = 0
	f4 = fY
	f5 = fZ
	f6 = f0
	f7 = f1
	f8 = f2
ba:
	cN = 0
	bN = cN
	bO = f3
	bP = f4
	bQ = cN
	bR = f5
	bS = f6
	bT = f7
	bU = cN
	bV = f8
x:
	f9 = 0
	q = bN
	r = bO
	s = bP
	t = bQ
	u = f9
	v = bR
	w = bS
	x = bT
	y = bU
	z = bV
	A = f9
a:
	gq = m.G1
	Fn8579(m, gq+53798, v, gq+1614)
	a = m.M
	B = q
	C = r
	D = s
	E = t
	F = u
	G = 0
	H = w
	I = x
	J = y
	K = z
	L = A
b:
	if H == 0 {
		goto y
	}
	gr = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < gr {
		goto y
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = gs
	if gs != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
y:
	if D == 0 {
		goto z
	}
	gt = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < gt {
		goto z
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = gu
	if gu != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
z:
	if I == 0 {
		goto A
	}
	gv = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < gv {
		goto A
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = gw
	if gw != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
A:
	if K == 0 {
		goto B
	}
	gx = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < gx {
		goto B
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = gy
	if gy != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
B:
	if C == 0 {
		goto C
	}
	gz = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < gz {
		goto C
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = gA
	if gA != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
C:
	if B == 0 {
		goto D
	}
	gB = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < gB {
		goto D
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = gC
	if gC != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
D:
	if J == 0 {
		goto E
	}
	gD = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < gD {
		goto E
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = gE
	if gE != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
E:
	if E == 0 {
		goto F
	}
	gF = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < gF {
		goto F
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = gG
	if gG != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
F:
	if F == 0 {
		goto G
	}
	gH = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < gH {
		goto G
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = gI
	if gI != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
G:
	if L == 0 {
		goto H
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < gJ {
		goto H
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = gK
	if gK != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
H:
	bW = *(*int32)(unsafe.Add(a, uint32(l)+72))
	if bW == 0 {
		goto I
	}
	gL = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < gL {
		goto I
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = gM
	if gM != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
I:
	bX = *(*int32)(unsafe.Add(a, uint32(l)+76))
	if bX == 0 {
		bn = G
		goto k
	}
	gN = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < gN {
		bn = G
		goto k
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = gO
	if gO != 0 {
		bn = G
		goto k
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
	bn = G
	goto k
T:
	c7 = (2 - l2) & 3
	if c7 == 0 {
		b7 = l2
		goto bb
	}
	b5 = l2
	b6 = l + 72 + l2<<2
	c8 = c7
bc:
	g3 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if g3 == 0 {
		bm = b5
		goto e
	}
	c9 = b5 + 1
	da = c8 + -1
	if da != 0 {
		b5 = c9
		b6 = b6 + 4
		c8 = da
		goto bc
	}
	b7 = c9
bb:
	if uint32(l2+1) < 3 {
		goto l
	}
	aE = b7
	aF = l + 72 + b7<<2
bd:
	g4 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if g4 == 0 {
		bm = aE
		goto e
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(aF+4)))
	if g5 != 0 {
		goto be
	}
	bm = aE + 1
	goto e
a0:
	g1 = m.G1
	g2 = Fn8680(m, l3, c2, l+80, l+72, l2, bo, g1+53817)
	a = m.M
	if g2 < 0 {
		goto i
	}
	goto T
R:
	if l2 != 2 {
		goto a2
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	c5 = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < c5 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = c5 + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(l)+72)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < c6 {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = c6 + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(l)+76)) = b4
	goto l
S:
	b2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	c4 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < c4 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = c4 + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(l)+72)) = b2
	gW = m.G1
	gX = Fn8680(m, l3, c2, l+80, l+72, l2, bo, gW+53817)
	a = m.M
	if gX < 0 {
		goto i
	}
	if 1 < uint32(l2) {
		goto l
	}
	goto T
a1:
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c3 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < c3 {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = c3 + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(l)+76)) = b1
	goto S
be:
	g6 = *(*int32)(unsafe.Add(a, uint32(aF+8)))
	if g6 == 0 {
		goto a3
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(aF+12)))
	if g7 == 0 {
		goto a4
	}
	db = aE + 4
	if db != 2 {
		aE = db
		aF = aF + 16
		goto bd
	}
	goto l
a6:
	hc = m.Env.PyObject_GetItem(m, n, dd)
	a = m.M
	N = hc
	goto a7
c:
	gn = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gn {
		q = ai
		r = aj
		s = ak
		t = al
		u = am
		v = an
		w = ao
		x = ap
		y = aq
		z = ar
		A = as
		goto a
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = gp
	if gp != 0 {
		q = ai
		r = aj
		s = ak
		t = al
		u = am
		v = an
		w = ao
		x = ap
		y = aq
		z = ar
		A = as
		goto a
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	q = ai
	r = aj
	s = ak
	t = al
	u = am
	v = an
	w = ao
	x = ap
	y = aq
	z = ar
	A = as
	goto a
f:
	if aS == 0 {
		q = aT
		r = aU
		s = aV
		t = aW
		u = aX
		v = aY
		w = aZ
		x = a0
		y = a1
		z = a2
		A = a3
		goto a
	}
	ah = aS
	ai = aT
	aj = aU
	ak = aV
	al = aW
	am = aX
	an = aY
	ao = aZ
	ap = a0
	aq = a1
	ar = a2
	as = a3
	goto c
d:
	gl = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gl {
		aS = U
		aT = V
		aU = X
		aV = Y
		aW = Z
		aX = aa
		aY = ab
		aZ = ac
		a0 = ad
		a1 = ae
		a2 = af
		a3 = ag
		goto f
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = gm
	if gm != 0 {
		aS = U
		aT = V
		aU = X
		aV = Y
		aW = Z
		aX = aa
		aY = ab
		aZ = ac
		a0 = ad
		a1 = ae
		a2 = af
		a3 = ag
		goto f
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	aS = U
	aT = V
	aU = X
	aV = Y
	aW = Z
	aX = aa
	aY = ab
	aZ = ac
	a0 = ad
	a1 = ae
	a2 = af
	a3 = ag
	goto f
U:
	if cQ == 0 {
		aS = cO
		aT = cP
		aU = cR
		aV = cS
		aW = cT
		aX = cU
		aY = cV
		aZ = cW
		a0 = cX
		a1 = cY
		a2 = cZ
		a3 = c0
		goto f
	}
	U = cO
	V = cP
	W = cQ
	X = cR
	Y = cS
	Z = cT
	aa = cU
	ab = cV
	ac = cW
	ad = cX
	ae = cY
	af = cZ
	ag = c0
	goto d
V:
	aD = 0
	cO = aD
	cP = aD
	cQ = gf
	cR = aD
	cS = gg
	cT = aD
	cU = aD
	cV = gh
	cW = gi
	cX = gj
	cY = aD
	cZ = gk
	c0 = aD
	goto U
W:
	gf = ga
	gg = gb
	gh = gc
	gi = gd
	gj = ge
	gk = 0
	goto V
a8:
	hd = m.G26
	if N == hd {
		goto X
	}
	he = m.G14
	if N == he {
		goto X
	}
	hf = m.G5
	if N != hf {
		goto bj
	}
X:
	hg = m.G26
	dg = base.B2i32(N == hg)
bk:
	aw = *(*int32)(unsafe.Add(a, uint32(N)))
	if dg != 0 {
		goto bl
	}
	if 1073741823 < aw {
		goto Y
	}
	dh = aw + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dh
	if dh != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
Y:
	hh = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[113])))
	di = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < di {
		e = b9
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = di + 1
	hi = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[113])))
	e = hj
Z:
	dj = *(*int32)(unsafe.Add(a, uint32(n)+4))
	hk = m.G9
	hl = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[114])))
	if dj == hk {
		goto bm
	}
	hm = m.G10
	if dj != hm {
		goto bn
	}
bm:
	hn = Fn8740(m, n, dk)
	a = m.M
	O = hn
bo:
	if O != 0 {
		goto bp
	}
	dl = 0
	bi = dl
	bj = 469
	bk = e
	bl = dl
	goto m
aa:
	ax = *(*int32)(unsafe.Add(a, uint32(O)))
	if ds != 0 {
		goto bq
	}
	if 1073741823 < ax {
		goto ab
	}
	dt = ax + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dt
	if dt != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ab:
	ht = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[115])))
	du = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < du {
		b = ca
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = du + 1
	hu = m.G1
	hv = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[115])))
	b = hv
ac:
	dv = *(*int32)(unsafe.Add(a, uint32(n)+4))
	hw = m.G9
	hx = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[116])))
	if dv == hw {
		goto br
	}
	hy = m.G10
	if dv != hy {
		goto bs
	}
br:
	hz = Fn8740(m, n, dw)
	a = m.M
	o = hz
bt:
	if o == 0 {
		goto ad
	}
	hB = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[117])))
	if o == dx {
		goto ae
	}
	cb = 0
	hC = m.G5
	if o == hC {
		a6 = cb
		goto n
	}
	hD = *(*int32)(unsafe.Add(a, uint32(o)+4))
	hE = m.G33
	if hD != hE {
		goto bu
	}
	hF = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if hF != 1 {
		a6 = cb
		goto n
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	cc = a4 & 32
	dy = int32(uint32(a4)>>2) & 7
	if dy == 1 {
		goto bv
	}
	if dy != 2 {
		goto bw
	}
	if cc == 0 {
		goto bx
	}
	if a4&64 != 0 {
		goto by
	}
	dz = 28
bz:
	hG = int32(*(*uint16)(unsafe.Add(a, uint32(o+dz))))
	a5 = hG
o:
	if a5 == 45 {
		goto ae
	}
	a6 = cb
n:
	dF = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dF {
		goto af
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dG
	if dG != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
af:
	if a6 == 0 {
		goto bA
	}
	hP = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[118])))
	dH = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < dH {
		g = cd
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = dH + 1
	hQ = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[118])))
	g = hR
ag:
	dK = *(*int32)(unsafe.Add(a, uint32(n)+4))
	hX = m.G9
	hY = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[119])))
	if dK == hX {
		goto bB
	}
	hZ = m.G10
	if dK != hZ {
		goto bC
	}
bB:
	h0 = Fn8740(m, n, dL)
	a = m.M
	R = h0
bD:
	if R != 0 {
		goto bE
	}
	bi = b
	bj = 471
	bk = e
	bl = g
	goto m
ah:
	ga = do
	gb = dp
	gc = dq
	gd = dr
	ge = 0
	goto W
bj:
	de = 0
	df = m.Env.PyObject_IsTrue(m, N)
	a = m.M
	if de <= df {
		dg = df
		goto bk
	}
	do = N
	dp = 0
	dq = 468
	dr = de
	goto ah
bl:
	if 1073741823 < aw {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aw + 1
	if aw == 1073741823 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aw
	if aw != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
J:
	e = N
	goto Z
bn:
	ho = m.Env.PyObject_GetItem(m, n, dk)
	a = m.M
	O = ho
	goto bo
bp:
	hp = m.G26
	if O == hp {
		goto ai
	}
	hq = m.G14
	if O == hq {
		goto ai
	}
	hr = m.G5
	if O != hr {
		goto bF
	}
ai:
	hs = m.G26
	ds = base.B2i32(O == hs)
	goto aa
bF:
	dm = 0
	dn = m.Env.PyObject_IsTrue(m, O)
	a = m.M
	if dm <= dn {
		ds = dn
		goto aa
	}
	do = O
	dp = dm
	dq = 469
	dr = e
	goto ah
bq:
	if 1073741823 < ax {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ax + 1
	if ax == 1073741823 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ax
	if ax != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
K:
	b = O
	goto ac
bs:
	hA = m.Env.PyObject_GetItem(m, n, dw)
	a = m.M
	o = hA
	goto bt
ad:
	bi = b
	bj = 470
	bk = e
	bl = 0
	goto m
ae:
	a6 = 1
	goto n
bu:
	dD = 0
	hO = m.Env.PyObject_RichCompare(m, o, dx, int32(2))
	a = m.M
	dE = Fn8687(m, hO)
	a = m.M
	if dD <= dE {
		a6 = dE
		goto n
	}
	ga = o
	gb = b
	gc = 470
	gd = e
	ge = dD
	goto W
bw:
	if cc == 0 {
		goto bG
	}
	if a4&64 != 0 {
		goto bH
	}
	dB = 28
bI:
	dC = o + dB
bJ:
	hN = *(*int32)(unsafe.Add(a, uint32(dC)))
	a5 = hN
	goto o
bx:
	hK = *(*int32)(unsafe.Add(a, uint32(o)+28))
	hL = int32(*(*uint16)(unsafe.Add(a, uint32(hK))))
	a5 = hL
	goto o
bv:
	if cc == 0 {
		goto bK
	}
	if a4&64 != 0 {
		goto bL
	}
	dA = 28
bM:
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(o+dA))))
	a5 = hH
	goto o
by:
	dz = 20
	goto bz
bK:
	hI = *(*int32)(unsafe.Add(a, uint32(o)+28))
	hJ = int32(*(*uint8)(unsafe.Add(a, uint32(hI))))
	a5 = hJ
	goto o
bL:
	dA = 20
	goto bM
bG:
	hM = *(*int32)(unsafe.Add(a, uint32(o)+28))
	dC = hM
	goto bJ
bH:
	dB = 20
	goto bI
bA:
	dI = *(*int32)(unsafe.Add(a, uint32(n)+4))
	hS = m.G9
	hT = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[116])))
	if dI == hS {
		goto bN
	}
	hU = m.G10
	if dI != hU {
		goto bO
	}
bN:
	hV = Fn8740(m, n, dJ)
	a = m.M
	ce = hV
bP:
	if ce == 0 {
		goto ad
	}
	g = ce
	goto ag
bO:
	hW = m.Env.PyObject_GetItem(m, n, dJ)
	a = m.M
	ce = hW
	goto bP
bC:
	h1 = m.Env.PyObject_GetItem(m, n, dL)
	a = m.M
	R = h1
	goto bD
bE:
	h2 = m.G26
	if R == h2 {
		goto aj
	}
	h3 = m.G14
	if R == h3 {
		goto aj
	}
	h4 = m.G5
	if R != h4 {
		goto bQ
	}
aj:
	h5 = m.G26
	dO = base.B2i32(R == h5)
bR:
	dP = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dP {
		goto ak
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dQ
	if dQ != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ak:
	dR = *(*int32)(unsafe.Add(a, uint32(n)+4))
	h6 = m.G9
	h7 = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[120])))
	if dR == h6 {
		goto bS
	}
	h8 = m.G10
	if dR != h8 {
		goto bT
	}
bS:
	h9 = Fn8740(m, n, dS)
	a = m.M
	p = h9
bU:
	if p != 0 {
		goto bV
	}
	bi = b
	bj = 472
	bk = e
	bl = g
	goto m
L:
	fW = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < fW {
		goto al
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = fX
	if fX != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
al:
	cO = cD
	cP = cE
	cQ = cM
	cR = cF
	cS = b
	cT = cG
	cU = cH
	cV = cI
	cW = e
	cX = g
	cY = cJ
	cZ = cK
	c0 = cL
	goto U
p:
	cC = 0
	cD = bF
	cE = bG
	bh = bH
	cF = bI
	cG = cC
	cH = cC
	cI = bJ
	cJ = bK
	cK = bL
	cL = cC
	cM = bM
	goto L
am:
	bF = fP
	bG = fQ
	bH = fR
	bI = fS
	bJ = fT
	bK = fU
	bL = fV
	bM = 0
	goto p
an:
	cB = 0
	fP = cB
	fQ = cB
	fR = fL
	fS = fM
	fT = fN
	fU = cB
	fV = fO
	goto am
ao:
	fL = fI
	fM = 0
	fN = fJ
	fO = fK
	goto an
bQ:
	dM = 0
	dN = m.Env.PyObject_IsTrue(m, R)
	a = m.M
	if dM <= dN {
		dO = dN
		goto bR
	}
	fI = R
	fJ = 471
	fK = dM
	goto ao
bT:
	ia = m.Env.PyObject_GetItem(m, n, dS)
	a = m.M
	p = ia
	goto bU
bV:
	ib = m.G26
	if p == ib {
		goto ap
	}
	ic = m.G14
	if p == ic {
		goto ap
	}
	id = m.G5
	if p != id {
		goto bW
	}
ap:
	ie = m.G26
	dV = base.B2i32(p == ie)
bX:
	ay = *(*int32)(unsafe.Add(a, uint32(p)))
	if dV != 0 {
		goto bY
	}
	if 1073741823 < ay {
		goto aq
	}
	dW = ay + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dW
	if dW != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aq:
	ig = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[121])))
	dX = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < dX {
		P = cf
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = dX + 1
	ih = m.G1
	ii = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[121])))
	P = ii
g:
	ij = *(*int32)(unsafe.Add(a, uint32(P)+4))
	ik = m.G27
	if ij != ik {
		goto bZ
	}
	dY = *(*int32)(unsafe.Add(a, uint32(P)))
	if dY <= 1073741823 {
		goto b0
	}
	f = P
M:
	d2 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	im = m.G9
	in = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[122])))
	if d2 == im {
		goto b1
	}
	io = m.G10
	if d2 != io {
		goto b2
	}
b1:
	ip = Fn8740(m, n, d3)
	a = m.M
	Q = ip
b3:
	if Q != 0 {
		goto b4
	}
	fY = b
	fZ = 473
	f0 = e
	f1 = g
	f2 = f
	goto a9
bW:
	dT = 0
	dU = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if dT <= dU {
		dV = dU
		goto bX
	}
	gf = p
	gg = b
	gh = 472
	gi = e
	gj = g
	gk = dT
	goto V
bY:
	if 1073741823 < ay {
		P = p
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ay + 1
	if ay == 1073741823 {
		P = p
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ay
	if ay != 0 {
		P = p
		goto g
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	P = p
	goto g
ar:
	if 1073741823 < cg {
		f = bq
		goto M
	}
	d1 = cg + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = d1
	if d1 != 0 {
		f = bq
		goto M
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	f = bq
	goto M
bZ:
	d0 = m.Env.PyNumber_Long(m, P)
	a = m.M
	if d0 != 0 {
		goto b5
	}
	fI = P
	fJ = 472
	fK = 0
	goto ao
b0:
	dZ = dY + 1
	*(*int32)(unsafe.Add(a, uint32(P))) = dZ
	cg = dZ
	bq = P
	goto ar
b5:
	il = *(*int32)(unsafe.Add(a, uint32(P)))
	cg = il
	bq = d0
	goto ar
b2:
	iq = m.Env.PyObject_GetItem(m, n, d3)
	a = m.M
	Q = iq
	goto b3
b4:
	ir = m.G26
	if Q == ir {
		goto as
	}
	is = m.G14
	if Q == is {
		goto as
	}
	it = m.G5
	if Q != it {
		goto b6
	}
as:
	iu = m.G26
	d6 = base.B2i32(Q == iu)
b7:
	az = *(*int32)(unsafe.Add(a, uint32(Q)))
	if d6 != 0 {
		goto b8
	}
	if 1073741823 < az {
		goto at
	}
	d7 = az + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = d7
	if d7 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
at:
	iv = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[118])))
	d8 = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < d8 {
		c = ch
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = d8 + 1
	iw = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[118])))
	c = ix
au:
	iy = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[123])))
	iz = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	ea = *(*int32)(unsafe.Add(a, uint32(iz)+72))
	if ea == 0 {
		goto b9
	}
	iA = m.T0[ea].(func(*base.Module, int32, int32) int32)(m, aG, d9)
	a = m.M
	d = iA
ca:
	if d != 0 {
		goto cb
	}
	f3 = c
	f4 = b
	f5 = 476
	f6 = e
	f7 = g
	f8 = f
	goto ba
b6:
	d4 = 0
	d5 = m.Env.PyObject_IsTrue(m, Q)
	a = m.M
	if d4 <= d5 {
		d6 = d5
		goto b7
	}
	fL = Q
	fM = d4
	fN = 473
	fO = f
	goto an
b8:
	if 1073741823 < az {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = az + 1
	if az == 1073741823 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = az
	if az != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
N:
	c = Q
	goto au
b9:
	iB = m.Env.PyObject_GetAttr(m, aG, d9)
	a = m.M
	d = iB
	goto ca
cb:
	iC = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[124])))
	iD = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	ec = *(*int32)(unsafe.Add(a, uint32(iD)+72))
	if ec == 0 {
		goto cc
	}
	iE = m.T0[ec].(func(*base.Module, int32, int32) int32)(m, aG, eb)
	a = m.M
	h = iE
cd:
	if h != 0 {
		goto ce
	}
	aH = 0
	U = aH
	V = aH
	W = d
	X = c
	Y = b
	Z = aH
	aa = aH
	ab = 476
	ac = e
	ad = g
	ae = aH
	af = f
	ag = aH
	goto d
cc:
	iF = m.Env.PyObject_GetAttr(m, aG, eb)
	a = m.M
	h = iF
	goto cd
ce:
	br = 0
	iG = m.G1
	iH = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[125])))
	ed = Fn8741(m, h, iH)
	a = m.M
	if !(br <= ed) {
		bN = d
		bO = c
		bP = b
		bQ = br
		bR = 477
		bS = e
		bT = g
		bU = h
		bV = f
		goto x
	}
	ee = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ed|dO == 0 {
		goto cf
	}
	iI = m.G27
	if ee != iI {
		goto cg
	}
	iJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if iJ&2 != 0 {
		goto ch
	}
	ef = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ef {
		au = d
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ef + 1
	au = d
av:
	cl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i2 = m.G33
	if cl != i2 {
		goto ci
	}
	em = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < em {
		aB = c
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = em + 1
	aB = c
aw:
	T = m.Env.PyObject_Format(m, au, aB)
	a = m.M
	if T != 0 {
		goto cj
	}
	bF = 0
	bG = d
	bH = au
	bI = c
	bJ = 478
	bK = h
	bL = f
	bM = aB
	goto p
h:
	by = 0
	ju = m.G1
	jv = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[126])))
	eG = Fn8710(m, d, jv)
	a = m.M
	if by <= eG {
		goto ck
	}
	q = d
	r = c
	s = b
	t = i
	u = 0
	v = 481
	w = e
	x = g
	y = h
	z = f
	A = by
	goto a
ax:
	m.Env.X_Py_Dealloc(m, eF)
	a = m.M
	i = eE
	goto h
cf:
	iM = m.G27
	if ee != iM {
		goto cl
	}
	iN = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if iN&2 != 0 {
		goto cm
	}
	eg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eg {
		at = d
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eg + 1
	at = d
ay:
	ck = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iQ = m.G33
	if ck != iQ {
		goto cn
	}
	eh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eh {
		aA = c
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eh + 1
	aA = c
az:
	bu = m.Env.PyObject_Format(m, at, aA)
	a = m.M
	if bu != 0 {
		goto co
	}
	bF = 0
	bG = d
	bH = aA
	bI = c
	bJ = 480
	bK = h
	bL = f
	bM = at
	goto p
aA:
	if ci != 0 {
		au = ci
		goto av
	}
	bN = d
	bO = c
	bP = b
	bQ = br
	bR = 478
	bS = e
	bT = g
	bU = h
	bV = f
	goto x
cg:
	iL = m.Env.PyNumber_Absolute(m, d)
	a = m.M
	ci = iL
	goto aA
ch:
	iK = Fn8682(m, d)
	a = m.M
	ci = iK
	goto aA
aB:
	if cj != 0 {
		at = cj
		goto ay
	}
	bN = d
	bO = c
	bP = b
	bQ = br
	bR = 480
	bS = e
	bT = g
	bU = h
	bV = f
	goto x
cl:
	iP = m.Env.PyNumber_Absolute(m, d)
	a = m.M
	cj = iP
	goto aB
cm:
	iO = Fn8682(m, d)
	a = m.M
	cj = iO
	goto aB
cn:
	iR = m.G27
	if ck != iR {
		goto cp
	}
	iS = m.G27
	iT = *(*int32)(unsafe.Add(a, uint32(iS)+44))
	iU = m.T0[iT].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	bs = iU
aC:
	if bs != 0 {
		aA = bs
		goto az
	}
	bt = 0
	U = bt
	V = d
	W = at
	X = c
	Y = b
	Z = bt
	aa = bt
	ab = 480
	ac = e
	ad = g
	ae = h
	af = f
	ag = bt
	goto d
cp:
	iV = m.G25
	if ck == iV {
		iW = m.G25
		iX = *(*int32)(unsafe.Add(a, uint32(iW)+44))
		iY = m.T0[iX].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		bs = iY
		goto aC
	}
	iZ = m.G1
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[127])))
	i1 = m.Env.PyObject_Format(m, c, i0)
	a = m.M
	bs = i1
	goto aC
co:
	ei = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ei {
		goto aD
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = ej
	if ej != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aD:
	ek = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < ek {
		i = bu
		goto h
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = el
	if el != 0 {
		i = bu
		goto h
	}
	eE = bu
	eF = aA
	goto ax
ci:
	i3 = m.G27
	if cl != i3 {
		goto cq
	}
	i4 = m.G27
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)+44))
	i6 = m.T0[i5].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	bv = i6
aE:
	if bv != 0 {
		aB = bv
		goto aw
	}
	fP = 0
	fQ = d
	fR = au
	fS = c
	fT = 478
	fU = h
	fV = f
	goto am
cq:
	i7 = m.G25
	if cl == i7 {
		i8 = m.G25
		i9 = *(*int32)(unsafe.Add(a, uint32(i8)+44))
		ja = m.T0[i9].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		bv = ja
		goto aE
	}
	jb = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[127])))
	jd = m.Env.PyObject_Format(m, c, jc)
	a = m.M
	bv = jd
	goto aE
cj:
	en = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < en {
		goto aF
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = eo
	if eo != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aF:
	ep = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ep {
		goto aG
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = eq
	if eq != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aG:
	cm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	je = m.G33
	if cm != je {
		goto cr
	}
	er = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < er {
		aC = c
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = er + 1
	aC = c
aH:
	av = m.Env.PyObject_Format(m, h, aC)
	a = m.M
	if av != 0 {
		goto cs
	}
	co = 0
	U = T
	V = d
	W = aC
	X = c
	Y = b
	Z = co
	aa = co
	ab = 478
	ac = e
	ad = g
	ae = h
	af = f
	ag = co
	goto d
cr:
	jf = m.G27
	if cm != jf {
		goto ct
	}
	jg = m.G27
	jh = *(*int32)(unsafe.Add(a, uint32(jg)+44))
	ji = m.T0[jh].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	bw = ji
aI:
	if bw != 0 {
		aC = bw
		goto aH
	}
	cn = 0
	ah = T
	ai = d
	aj = c
	ak = b
	al = cn
	am = cn
	an = 478
	ao = e
	ap = g
	aq = h
	ar = f
	as = cn
	goto c
ct:
	jj = m.G25
	if cm == jj {
		jk = m.G25
		jl = *(*int32)(unsafe.Add(a, uint32(jk)+44))
		jm = m.T0[jl].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		bw = jm
		goto aI
	}
	jn = m.G1
	jo = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[127])))
	jp = m.Env.PyObject_Format(m, c, jo)
	a = m.M
	bw = jp
	goto aI
cs:
	es = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < es {
		goto aJ
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = et
	if et != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aJ:
	jq = m.G1
	jr = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(l)+84)) = jr
	*(*int32)(unsafe.Add(a, uint32(l)+80)) = T
	eu = *(*int32)(unsafe.Add(a, uint32(T)+16))
	*(*int32)(unsafe.Add(a, uint32(l)+88)) = av
	js = *(*int32)(unsafe.Add(a, uint32(T)+8))
	jt = *(*int32)(unsafe.Add(a, uint32(av)+8))
	ev = *(*int32)(unsafe.Add(a, uint32(av)+16))
	ew = 25
	ex = 31
	ey = 2
	ez = 7
	bx = Fn8717(m, l+80, 3, js+jt+1, ev<<(uint(ew)%32)>>(uint(ex)%32)+int32(uint32(ev)>>(uint(ey)%32))&ez|(eu<<(uint(ew)%32)>>(uint(ex)%32)+int32(uint32(eu)>>(uint(ey)%32))&ez))
	a = m.M
	if bx == 0 {
		bF = T
		bG = d
		bH = av
		bI = c
		bJ = 478
		bK = h
		bL = f
		bM = 0
		goto p
	}
	eA = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eA {
		goto aK
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = eB
	if eB != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aK:
	eC = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < eC {
		i = bx
		goto h
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = eD
	if eD != 0 {
		i = bx
		goto h
	}
	eE = bx
	eF = av
	goto ax
ck:
	if eG == 0 {
		goto cu
	}
	jw = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[117])))
	eH = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < eH {
		j = cp
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = eH + 1
	jx = m.G1
	jy = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[117])))
	j = jy
O:
	eJ = 484
	eK = m.Env.PyObject_Size(m, j)
	a = m.M
	if eK == -1 {
		q = d
		r = c
		s = b
		t = i
		u = j
		v = eJ
		w = e
		x = g
		y = h
		z = f
		A = by
		goto a
	}
	aI = m.Env.PyLong_FromSsize_t(m, eK)
	a = m.M
	if aI == 0 {
		q = d
		r = c
		s = b
		t = i
		u = j
		v = eJ
		w = e
		x = g
		y = h
		z = f
		A = by
		goto a
	}
	aJ = Fn8742(m, f, aI)
	a = m.M
	if aJ != 0 {
		goto cv
	}
	ah = aI
	ai = d
	aj = c
	ak = b
	al = i
	am = j
	an = 484
	ao = e
	ap = g
	aq = h
	ar = f
	as = 0
	goto c
cu:
	eI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eI {
		j = g
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = eI + 1
	j = g
	goto O
cv:
	eL = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < eL {
		goto aL
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = eM
	if eM != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aL:
	eN = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if eN == -1 {
		goto aM
	}
	aK = m.Env.PyLong_FromSsize_t(m, eN)
	a = m.M
	if aK == 0 {
		goto aM
	}
	aL = Fn8742(m, aJ, aK)
	a = m.M
	if aL == 0 {
		fH = aK
		goto aN
	}
	eO = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < eO {
		goto aO
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eP
	if eP != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aO:
	eQ = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eQ {
		goto aP
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = eR
	if eR != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aP:
	eS = 0
	k = Fn8743(m, e, aL)
	a = m.M
	if k != 0 {
		goto cw
	}
	U = eS
	V = d
	W = aL
	X = c
	Y = b
	Z = i
	aa = j
	ab = 484
	ac = e
	ad = g
	ae = h
	af = f
	ag = 0
	goto d
aN:
	cD = fH
	cE = d
	bh = aJ
	cF = c
	cG = i
	cH = j
	cI = 484
	cJ = h
	cK = f
	cL = 0
	cM = 0
	goto L
aM:
	fH = 0
	goto aN
cw:
	eT = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < eT {
		goto aQ
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = eU
	if eU != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aQ:
	jz = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[115])))
	if b == eV {
		goto P
	}
	jA = m.G5
	if b == jA {
		goto cx
	}
	jB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jC = m.G33
	if jB != jC {
		goto cy
	}
	jD = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if jD != 1 {
		goto aR
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cq = a7 & 32
	eW = int32(uint32(a7)>>2) & 7
	if eW == 1 {
		goto cz
	}
	if eW != 2 {
		goto cA
	}
	if cq == 0 {
		goto cB
	}
	if a7&64 != 0 {
		goto cC
	}
	eX = 28
cD:
	jE = int32(*(*uint16)(unsafe.Add(a, uint32(b+eX))))
	a8 = jE
q:
	if a8 == 62 {
		goto P
	}
aR:
	jT = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[129])))
	if b == e4 {
		goto r
	}
	jU = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jV = m.G33
	if jU != jV {
		goto cE
	}
	jW = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if jW != 1 {
		goto aS
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cr = a9 & 32
	e5 = int32(uint32(a9)>>2) & 7
	if e5 == 1 {
		goto cF
	}
	if e5 != 2 {
		goto cG
	}
	if cr == 0 {
		goto cH
	}
	if a9&64 != 0 {
		goto cI
	}
	e6 = 28
cJ:
	jX = int32(*(*uint16)(unsafe.Add(a, uint32(b+e6))))
	ba = jX
s:
	if ba == 60 {
		goto r
	}
aS:
	j6 = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[130])))
	if b == fd {
		goto t
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	j8 = m.G33
	if j7 != j8 {
		goto cK
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if j9 != 1 {
		goto Q
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cs = bb & 32
	fe = int32(uint32(bb)>>2) & 7
	if fe == 1 {
		goto cL
	}
	if fe != 2 {
		goto cM
	}
	if cs == 0 {
		goto cN
	}
	if bb&64 != 0 {
		goto cO
	}
	ff = 28
cP:
	ka = int32(*(*uint16)(unsafe.Add(a, uint32(b+ff))))
	bc = ka
u:
	if bc == 94 {
		goto t
	}
Q:
	aR = Fn8697(m, j, k)
	a = m.M
	if aR != 0 {
		goto cQ
	}
	q = d
	r = c
	s = b
	t = i
	u = j
	v = 493
	w = e
	x = g
	y = h
	z = f
	A = k
	goto a
t:
	ct = m.Env.PyObject_Size(m, k)
	a = m.M
	if ct != -1 {
		goto cR
	}
	q = d
	r = c
	s = b
	t = i
	u = j
	v = 490
	w = e
	x = g
	y = h
	z = f
	A = k
	goto a
r:
	aN = m.Env.PyNumber_Add(m, j, i)
	a = m.M
	if aN != 0 {
		goto cS
	}
	q = d
	r = c
	s = b
	t = i
	u = j
	v = 488
	w = e
	x = g
	y = h
	z = f
	A = k
	goto a
cx:
	jN = m.G1
	jO = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[129])))
	jP = m.G5
	if jO == jP {
		goto r
	}
	jQ = m.G1
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[130])))
	jS = m.G5
	if jR != jS {
		goto Q
	}
	goto t
P:
	aM = Fn8697(m, k, j)
	a = m.M
	if aM != 0 {
		goto cT
	}
	q = d
	r = c
	s = b
	t = i
	u = j
	v = 486
	w = e
	x = g
	y = h
	z = f
	A = k
	goto a
cy:
	jM = m.Env.PyObject_RichCompare(m, b, eV, int32(2))
	a = m.M
	e1 = Fn8687(m, jM)
	a = m.M
	if 0 <= e1 {
		goto cU
	}
	q = d
	r = c
	s = b
	t = i
	u = j
	v = 485
	w = e
	x = g
	y = h
	z = f
	A = k
	goto a
cA:
	if cq == 0 {
		goto cV
	}
	if a7&64 != 0 {
		goto cW
	}
	eZ = 28
cX:
	e0 = b + eZ
cY:
	jL = *(*int32)(unsafe.Add(a, uint32(e0)))
	a8 = jL
	goto q
cB:
	jI = *(*int32)(unsafe.Add(a, uint32(b)+28))
	jJ = int32(*(*uint16)(unsafe.Add(a, uint32(jI))))
	a8 = jJ
	goto q
cz:
	if cq == 0 {
		goto cZ
	}
	if a7&64 != 0 {
		goto c0
	}
	eY = 28
c1:
	jF = int32(*(*uint8)(unsafe.Add(a, uint32(b+eY))))
	a8 = jF
	goto q
cC:
	eX = 20
	goto cD
cZ:
	jG = *(*int32)(unsafe.Add(a, uint32(b)+28))
	jH = int32(*(*uint8)(unsafe.Add(a, uint32(jG))))
	a8 = jH
	goto q
c0:
	eY = 20
	goto c1
cV:
	jK = *(*int32)(unsafe.Add(a, uint32(b)+28))
	e0 = jK
	goto cY
cW:
	eZ = 20
	goto cX
cU:
	if e1 == 0 {
		goto aR
	}
	goto P
cT:
	bz = m.Env.PyNumber_Add(m, aM, i)
	a = m.M
	if bz == 0 {
		ah = aM
		ai = d
		aj = c
		ak = b
		al = i
		am = j
		an = 486
		ao = e
		ap = g
		aq = h
		ar = f
		as = k
		goto c
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if !(e2 <= 1073741823) {
		B = d
		C = c
		D = b
		E = i
		F = j
		G = bz
		H = e
		I = g
		J = h
		K = f
		L = k
		goto b
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = e3
	if e3 != 0 {
		B = d
		C = c
		D = b
		E = i
		F = j
		G = bz
		H = e
		I = g
		J = h
		K = f
		L = k
		goto b
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	B = d
	C = c
	D = b
	E = i
	F = j
	G = bz
	H = e
	I = g
	J = h
	K = f
	L = k
	goto b
cE:
	j5 = m.Env.PyObject_RichCompare(m, b, e4, int32(2))
	a = m.M
	fa = Fn8687(m, j5)
	a = m.M
	if 0 <= fa {
		goto c2
	}
	q = d
	r = c
	s = b
	t = i
	u = j
	v = 487
	w = e
	x = g
	y = h
	z = f
	A = k
	goto a
cG:
	if cr == 0 {
		goto c3
	}
	if a9&64 != 0 {
		goto c4
	}
	e8 = 28
c5:
	e9 = b + e8
c6:
	j4 = *(*int32)(unsafe.Add(a, uint32(e9)))
	ba = j4
	goto s
cH:
	j1 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	j2 = int32(*(*uint16)(unsafe.Add(a, uint32(j1))))
	ba = j2
	goto s
cF:
	if cr == 0 {
		goto c7
	}
	if a9&64 != 0 {
		goto c8
	}
	e7 = 28
c9:
	jY = int32(*(*uint8)(unsafe.Add(a, uint32(b+e7))))
	ba = jY
	goto s
cI:
	e6 = 20
	goto cJ
c7:
	jZ = *(*int32)(unsafe.Add(a, uint32(b)+28))
	j0 = int32(*(*uint8)(unsafe.Add(a, uint32(jZ))))
	ba = j0
	goto s
c8:
	e7 = 20
	goto c9
c3:
	j3 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	e9 = j3
	goto c6
c4:
	e8 = 20
	goto c5
c2:
	if fa == 0 {
		goto aS
	}
	goto r
cS:
	bA = Fn8697(m, aN, k)
	a = m.M
	if bA == 0 {
		U = eS
		V = d
		W = aN
		X = c
		Y = b
		Z = i
		aa = j
		ab = 488
		ac = e
		ad = g
		ae = h
		af = f
		ag = k
		goto d
	}
	fb = *(*int32)(unsafe.Add(a, uint32(aN)))
	if !(fb <= 1073741823) {
		B = d
		C = c
		D = b
		E = i
		F = j
		G = bA
		H = e
		I = g
		J = h
		K = f
		L = k
		goto b
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = fc
	if fc != 0 {
		B = d
		C = c
		D = b
		E = i
		F = j
		G = bA
		H = e
		I = g
		J = h
		K = f
		L = k
		goto b
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	B = d
	C = c
	D = b
	E = i
	F = j
	G = bA
	H = e
	I = g
	J = h
	K = f
	L = k
	goto b
cK:
	ki = m.Env.PyObject_RichCompare(m, b, fd, int32(2))
	a = m.M
	fj = Fn8687(m, ki)
	a = m.M
	if 0 <= fj {
		goto da
	}
	q = d
	r = c
	s = b
	t = i
	u = j
	v = 489
	w = e
	x = g
	y = h
	z = f
	A = k
	goto a
cM:
	if cs == 0 {
		goto db
	}
	if bb&64 != 0 {
		goto dc
	}
	fh = 28
dd:
	fi = b + fh
de:
	kh = *(*int32)(unsafe.Add(a, uint32(fi)))
	bc = kh
	goto u
cN:
	ke = *(*int32)(unsafe.Add(a, uint32(b)+28))
	kf = int32(*(*uint16)(unsafe.Add(a, uint32(ke))))
	bc = kf
	goto u
cL:
	if cs == 0 {
		goto df
	}
	if bb&64 != 0 {
		goto dg
	}
	fg = 28
dh:
	kb = int32(*(*uint8)(unsafe.Add(a, uint32(b+fg))))
	bc = kb
	goto u
cO:
	ff = 20
	goto cP
df:
	kc = *(*int32)(unsafe.Add(a, uint32(b)+28))
	kd = int32(*(*uint8)(unsafe.Add(a, uint32(kc))))
	bc = kd
	goto u
dg:
	fg = 20
	goto dh
db:
	kg = *(*int32)(unsafe.Add(a, uint32(b)+28))
	fi = kg
	goto de
dc:
	fh = 20
	goto dd
da:
	if fj == 0 {
		goto Q
	}
	goto t
cR:
	fk = base.I32_div_s(ct, int32(2))
	cu = 0
	cv = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+56))
	if cw == cu {
		bC = cu
		bD = cv
		goto v
	}
	kj = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	if kj == 0 {
		bC = cu
		bD = cv
		goto v
	}
	cx = 491
	fl = fk - base.B2i32(ct < fk<<1)
	bd = m.Env.PyLong_FromSsize_t(m, fl)
	a = m.M
	if bd == 0 {
		q = d
		r = c
		s = b
		t = i
		u = j
		v = cx
		w = e
		x = g
		y = h
		z = f
		A = k
		goto a
	}
	fm = m.G5
	be = m.Env.PySlice_New(m, fm, bd, fm)
	a = m.M
	fn = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fn {
		goto aT
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = fo
	if fo != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
aT:
	if be == 0 {
		q = d
		r = c
		s = b
		t = i
		u = j
		v = cx
		w = e
		x = g
		y = h
		z = f
		A = k
		goto a
	}
	kk = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	aO = m.T0[kk].(func(*base.Module, int32, int32) int32)(m, k, be)
	a = m.M
	fp = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < fp {
		goto aU
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = fq
	if fq != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
aU:
	if aO == 0 {
		q = d
		r = c
		s = b
		t = i
		u = j
		v = cx
		w = e
		x = g
		y = h
		z = f
		A = k
		goto a
	}
	aP = Fn8697(m, aO, j)
	a = m.M
	if aP != 0 {
		goto di
	}
	ah = aO
	ai = d
	aj = c
	ak = b
	al = i
	am = j
	an = 491
	ao = e
	ap = g
	aq = h
	ar = f
	as = k
	goto c
v:
	kn = *(*int32)(unsafe.Add(a, uint32(bD)+12))
	*(*int32)(unsafe.Add(a, uint32(l))) = kn
	ko = m.G1
	kp = m.G16
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	kr = m.Env.PyErr_Format(m, kq, ko+71406, l)
	a = m.M
	aS = bC
	aT = d
	aU = c
	aV = b
	aW = i
	aX = j
	aY = 491
	aZ = e
	a0 = g
	a1 = h
	a2 = f
	a3 = k
	goto f
di:
	fr = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fr {
		goto aV
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = fs
	if fs != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
aV:
	S = m.Env.PyNumber_Add(m, aP, i)
	a = m.M
	if S == 0 {
		U = 0
		V = d
		W = aP
		X = c
		Y = b
		Z = i
		aa = j
		ab = 491
		ac = e
		ad = g
		ae = h
		af = f
		ag = k
		goto d
	}
	ft = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ft {
		goto aW
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = fu
	if fu != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
aW:
	cy = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+56))
	if cz == 0 {
		bC = S
		bD = cy
		goto v
	}
	kl = *(*int32)(unsafe.Add(a, uint32(cz)+4))
	if kl == 0 {
		bC = S
		bD = cy
		goto v
	}
	cA = 491
	bf = m.Env.PyLong_FromSsize_t(m, fl)
	a = m.M
	if bf == 0 {
		ah = S
		ai = d
		aj = c
		ak = b
		al = i
		am = j
		an = cA
		ao = e
		ap = g
		aq = h
		ar = f
		as = k
		goto c
	}
	fv = m.G5
	bg = m.Env.PySlice_New(m, bf, fv, fv)
	a = m.M
	fw = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < fw {
		goto aX
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = fx
	if fx != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
aX:
	if bg == 0 {
		ah = S
		ai = d
		aj = c
		ak = b
		al = i
		am = j
		an = cA
		ao = e
		ap = g
		aq = h
		ar = f
		as = k
		goto c
	}
	km = *(*int32)(unsafe.Add(a, uint32(cz)+4))
	aQ = m.T0[km].(func(*base.Module, int32, int32) int32)(m, k, bg)
	a = m.M
	fy = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < fy {
		goto aY
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = fz
	if fz != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
aY:
	if aQ == 0 {
		ah = S
		ai = d
		aj = c
		ak = b
		al = i
		am = j
		an = cA
		ao = e
		ap = g
		aq = h
		ar = f
		as = k
		goto c
	}
	bB = Fn8697(m, S, aQ)
	a = m.M
	if bB == 0 {
		U = S
		V = d
		W = aQ
		X = c
		Y = b
		Z = i
		aa = j
		ab = 491
		ac = e
		ad = g
		ae = h
		af = f
		ag = k
		goto d
	}
	fA = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fA {
		goto aZ
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fB
	if fB != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aZ:
	fC = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if !(fC <= 1073741823) {
		B = d
		C = c
		D = b
		E = i
		F = j
		G = bB
		H = e
		I = g
		J = h
		K = f
		L = k
		goto b
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fD
	if fD != 0 {
		B = d
		C = c
		D = b
		E = i
		F = j
		G = bB
		H = e
		I = g
		J = h
		K = f
		L = k
		goto b
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	B = d
	C = c
	D = b
	E = i
	F = j
	G = bB
	H = e
	I = g
	J = h
	K = f
	L = k
	goto b
cQ:
	bE = m.Env.PyNumber_Add(m, aR, i)
	a = m.M
	if bE == 0 {
		fE = 0
		cD = fE
		cE = d
		bh = aR
		cF = c
		cG = i
		cH = j
		cI = 493
		cJ = h
		cK = f
		cL = k
		cM = fE
		goto L
	}
	fF = *(*int32)(unsafe.Add(a, uint32(aR)))
	if !(fF <= 1073741823) {
		B = d
		C = c
		D = b
		E = i
		F = j
		G = bE
		H = e
		I = g
		J = h
		K = f
		L = k
		goto b
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = fG
	if fG != 0 {
		B = d
		C = c
		D = b
		E = i
		F = j
		G = bE
		H = e
		I = g
		J = h
		K = f
		L = k
		goto b
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	B = d
	C = c
	D = b
	E = i
	F = j
	G = bE
	H = e
	I = g
	J = h
	K = f
	L = k
	goto b
}
