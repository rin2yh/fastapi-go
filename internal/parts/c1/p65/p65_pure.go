//go:build !arm64 && !amd64

package p65

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p64"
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
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = a7 + 51165
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = a7 + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = a7 + 107899
	gX = m.G16
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	gZ = m.Env.PyErr_Format(m, gY, a7+107279, b+160)
	a = m.M
b:
	gN = m.G1
	Fn780(m, gN+51138, 2337, gN+2244)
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
	Fn780(m, gE+51138, ae, gE+2244)
	a = m.M
	bx = 0
	by = ad
	ag = af
	goto r
k:
	gD = m.G1
	Fn780(m, gD+51138, bw, gD+2244)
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
	gh = 29282
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gg + gh
	jd = m.G34
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	jf = m.Env.PyErr_Format(m, je, gg+56102, b+80)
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
	Fn780(m, cG+51138, 2346, cG+2244)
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
	gR = Fn927(m, l3, l1+l2<<2, b+216, bE, b+212, l2, bC, gQ+51165, bE)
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
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = a5 + 51165
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = a5 + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = a5 + 107899
	gS = m.G16
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	gU = m.Env.PyErr_Format(m, gT, a5+107279, b+192)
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
	dF = 29282
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dE + dF
	hF = m.G34
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	hH = m.Env.PyErr_Format(m, hG, dE+56102, b+144)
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
	hr = m.Env.PyErr_Format(m, hq, ho+107363, b+112)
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
	df = 29282
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = de + df
	hs = m.G34
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	hu = m.Env.PyErr_Format(m, ht, de+56102, b+128)
	a = m.M
	bR = bN
	bS = dd
	goto E
bT:
	df = 107899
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
	dF = 107899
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
		*(*int32)(unsafe.Add(a, uint32(b)+96)) = d3 + 29556
		*(*int32)(unsafe.Add(a, uint32(b)+100)) = h2
		h3 = m.G16
		h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
		h5 = m.Env.PyErr_Format(m, h4, d3+29047, b+96)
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
	im = m.Env.PyErr_Format(m, il, ij+107363, b+48)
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
	eE = 29282
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eD + eE
	in = m.G34
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	ip = m.Env.PyErr_Format(m, io, eD+56102, b+64)
	a = m.M
	ch = b2
	ci = eC
	goto w
cq:
	eE = 107899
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
	f6 = 29282
cG:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f5 + f6
	i9 = m.G34
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	jb = m.Env.PyErr_Format(m, ja, f5+56102, b+32)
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
	iV = m.Env.PyErr_Format(m, iU, iS+107363, b)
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
	fE = 29282
cM:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fD + fE
	iW = m.G34
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	iY = m.Env.PyErr_Format(m, iX, fD+56102, b+16)
	a = m.M
	bm = fC
	goto q
cL:
	fE = 107899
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
	f6 = 107899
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
	gh = 107899
	goto bg
}
func Fn1135(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = a7 + 63279
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = a7 + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = a7 + 107899
	gX = m.G16
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	gZ = m.Env.PyErr_Format(m, gY, a7+107279, b+160)
	a = m.M
b:
	gN = m.G1
	Fn780(m, gN+63252, 2379, gN+2244)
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
	Fn780(m, gE+63252, ae, gE+2244)
	a = m.M
	bx = 0
	by = ad
	ag = af
	goto r
k:
	gD = m.G1
	Fn780(m, gD+63252, bw, gD+2244)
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
	aU = 2392
	aV = 0
	goto u
a:
	ad = B
	ae = C
	af = D
	goto c
v:
	B = c
	C = 2395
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
	gh = 29282
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gg + gh
	jd = m.G34
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	jf = m.Env.PyErr_Format(m, je, gg+56102, b+80)
	a = m.M
be:
	X = c
	Y = 0
	Z = f
	aa = K
	ab = 2395
	ac = 0
	goto f
x:
	ad = g
	ae = cg
	af = h
	goto c
U:
	cg = 2396
	goto x
d:
	bn = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if bn != 0 {
		goto bh
	}
	ad = u
	ae = 2400
	af = P
	goto c
V:
	u = g
	P = h
	goto d
W:
	cg = 2397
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
	bU = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[13])))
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
	aK = 2392
	aL = dO
	goto g
ac:
	c = e
	f = 0
	goto e
ad:
	ad = e
	ae = 2389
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
	gt = 2389
	goto P
y:
	cG = m.G1
	Fn780(m, cG+63252, 2388, cG+2244)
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
	bF = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[12])))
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
	gR = Fn927(m, l3, l1+l2<<2, b+216, bE, b+212, l2, bC, gQ+63279, bE)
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
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = a5 + 63279
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = a5 + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = a5 + 107899
	gS = m.G16
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	gU = m.Env.PyErr_Format(m, gT, a5+107279, b+192)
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
	ga = 2389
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
	ae = 2390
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
	dF = 29282
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dE + dF
	hF = m.G34
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	hH = m.Env.PyErr_Format(m, hG, dE+56102, b+144)
	a = m.M
bL:
	dG = 0
	X = e
	Y = dG
	Z = 0
	aa = H
	ab = 2390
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
	bS = 2390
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
	hr = m.Env.PyErr_Format(m, hq, ho+107363, b+112)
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
	dd = 2390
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
	df = 29282
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = de + df
	hs = m.G34
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	hu = m.Env.PyErr_Format(m, ht, de+56102, b+128)
	a = m.M
	bR = bN
	bS = dd
	goto E
bT:
	df = 107899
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
		gm = 2390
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
	C = 2391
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
	dF = 107899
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
	gm = 2397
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
	bY = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[14])))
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
	C = 2392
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
		C = 2393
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
	eP = 2393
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
		a2 = 2394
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
		*(*int32)(unsafe.Add(a, uint32(b)+96)) = d3 + 29556
		*(*int32)(unsafe.Add(a, uint32(b)+100)) = h2
		h3 = m.G16
		h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
		h5 = m.Env.PyErr_Format(m, h4, d3+29047, b+96)
		a = m.M
		X = c
		Y = 0
		Z = f
		aa = A
		ab = 2394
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
	bd = 2393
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
	ci = 2395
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
	im = m.Env.PyErr_Format(m, il, ij+107363, b+48)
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
	eC = 2395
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
	eE = 29282
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eD + eE
	in = m.G34
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	ip = m.Env.PyErr_Format(m, io, eD+56102, b+64)
	a = m.M
	ch = b2
	ci = eC
	goto w
cq:
	eE = 107899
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
	eP = 2395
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
	ga = 2397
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
	cg = 2398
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
	f6 = 29282
cG:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f5 + f6
	i9 = m.G34
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	jb = m.Env.PyErr_Format(m, ja, f5+56102, b+32)
	a = m.M
cE:
	X = g
	Y = 0
	Z = h
	aa = O
	ab = 2398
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
	bm = 2398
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
	iV = m.Env.PyErr_Format(m, iU, iS+107363, b)
	a = m.M
	bm = 2398
	goto q
cw:
	fB = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if fB == 2 {
		goto cI
	}
	aC = fB
	goto a0
cK:
	fC = 2398
	if aC < 0 {
		bm = fC
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aC
	fD = m.G1
	if aC == 1 {
		goto cL
	}
	fE = 29282
cM:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fD + fE
	iW = m.G34
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	iY = m.Env.PyErr_Format(m, iX, fD+56102, b+16)
	a = m.M
	bm = fC
	goto q
cL:
	fE = 107899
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
		aK = 2398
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
	ae = 2399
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
	f6 = 107899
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
	gh = 107899
	goto bg
}
func Fn1137(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = a7 + 63320
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = a7 + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = a7 + 107899
	gX = m.G16
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	gZ = m.Env.PyErr_Format(m, gY, a7+107279, b+160)
	a = m.M
b:
	gN = m.G1
	Fn780(m, gN+63293, 2420, gN+2244)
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
	Fn780(m, gE+63293, ae, gE+2244)
	a = m.M
	bx = 0
	by = ad
	ag = af
	goto r
k:
	gD = m.G1
	Fn780(m, gD+63293, bw, gD+2244)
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
	aU = 2432
	aV = 0
	goto u
a:
	ad = B
	ae = C
	af = D
	goto c
v:
	B = c
	C = 2435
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
	gh = 29282
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gg + gh
	jd = m.G34
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	jf = m.Env.PyErr_Format(m, je, gg+56102, b+80)
	a = m.M
be:
	X = c
	Y = 0
	Z = f
	aa = K
	ab = 2435
	ac = 0
	goto f
x:
	ad = g
	ae = cg
	af = h
	goto c
U:
	cg = 2436
	goto x
d:
	bn = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if bn != 0 {
		goto bh
	}
	ad = u
	ae = 2440
	af = P
	goto c
V:
	u = g
	P = h
	goto d
W:
	cg = 2437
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
	bU = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[15])))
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
	aK = 2432
	aL = dO
	goto g
ac:
	c = e
	f = 0
	goto e
ad:
	ad = e
	ae = 2429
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
	gt = 2429
	goto P
y:
	cG = m.G1
	Fn780(m, cG+63293, 2428, cG+2244)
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
	bF = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[12])))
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
	gR = Fn927(m, l3, l1+l2<<2, b+216, bE, b+212, l2, bC, gQ+63320, bE)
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
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = a5 + 63320
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = a5 + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = a5 + 107899
	gS = m.G16
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	gU = m.Env.PyErr_Format(m, gT, a5+107279, b+192)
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
	ga = 2429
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
	ae = 2430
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
	dF = 29282
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dE + dF
	hF = m.G34
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	hH = m.Env.PyErr_Format(m, hG, dE+56102, b+144)
	a = m.M
bL:
	dG = 0
	X = e
	Y = dG
	Z = 0
	aa = H
	ab = 2430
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
	bS = 2430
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
	hr = m.Env.PyErr_Format(m, hq, ho+107363, b+112)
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
	dd = 2430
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
	df = 29282
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = de + df
	hs = m.G34
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	hu = m.Env.PyErr_Format(m, ht, de+56102, b+128)
	a = m.M
	bR = bN
	bS = dd
	goto E
bT:
	df = 107899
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
		gm = 2430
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
	C = 2431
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
	dF = 107899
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
	gm = 2437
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
	bY = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[16])))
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
	C = 2432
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
		C = 2433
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
	eP = 2433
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
		a2 = 2434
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
		*(*int32)(unsafe.Add(a, uint32(b)+96)) = d3 + 29556
		*(*int32)(unsafe.Add(a, uint32(b)+100)) = h2
		h3 = m.G16
		h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
		h5 = m.Env.PyErr_Format(m, h4, d3+29047, b+96)
		a = m.M
		X = c
		Y = 0
		Z = f
		aa = A
		ab = 2434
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
	bd = 2433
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
	ci = 2435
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
	im = m.Env.PyErr_Format(m, il, ij+107363, b+48)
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
	eC = 2435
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
	eE = 29282
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eD + eE
	in = m.G34
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	ip = m.Env.PyErr_Format(m, io, eD+56102, b+64)
	a = m.M
	ch = b2
	ci = eC
	goto w
cq:
	eE = 107899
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
	eP = 2435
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
	ga = 2437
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
	cg = 2438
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
	f6 = 29282
cG:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f5 + f6
	i9 = m.G34
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	jb = m.Env.PyErr_Format(m, ja, f5+56102, b+32)
	a = m.M
cE:
	X = g
	Y = 0
	Z = h
	aa = O
	ab = 2438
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
	bm = 2438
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
	iV = m.Env.PyErr_Format(m, iU, iS+107363, b)
	a = m.M
	bm = 2438
	goto q
cw:
	fB = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if fB == 2 {
		goto cI
	}
	aC = fB
	goto a0
cK:
	fC = 2438
	if aC < 0 {
		bm = fC
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aC
	fD = m.G1
	if aC == 1 {
		goto cL
	}
	fE = 29282
cM:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fD + fE
	iW = m.G34
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	iY = m.Env.PyErr_Format(m, iX, fD+56102, b+16)
	a = m.M
	bm = fC
	goto q
cL:
	fE = 107899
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
		aK = 2438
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
	ae = 2439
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
	f6 = 107899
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
	gh = 107899
	goto bg
}
func Fn1295(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a1, e0, c, e1, aO, aP, a2, e2, e3, T, au, e4, e5, e6, av, a3 int32
	var b, d, aw, e7, e8, e9, a4, a5, fa, a6, fb, a7, fc, fd, y, fe int32
	var a8, ff, a9, fg, fh, U, ax, aQ, ba, bb, bc, Z, bd, be, bf, bg int32
	var bh, bi, fi, bj, fj, bk, fk, fl, r, fm, bl, fn, bm, fo, fp, B int32
	var bn, bo, bp, bq, fq, fr, fs, ft, C, br, bs, bt, bu, fu, bv, fv int32
	var bw, fw, fx, V, aR, bx, by, bz, bA, bB, fy, ay, fz, bC, fA, fB int32
	var p, bD, fC, fD, aa, aS, bE, bF, bG, fE, fF, fG, fH, fI, fJ, fK int32
	var fL, fM, bH, fN, fO, s, fP, bI, fQ, bJ, fR, fS, D, bK, bL, bM int32
	var bN, fT, fU, fV, fW, f, bO, bP, bQ, bR, bS, fX, bT, fY, fZ, f0 int32
	var f1, ag, aT, bU, bV, f2, bW, f3, f4, f5, f6, f7, bX, f8, bY, f9 int32
	var ah, bZ, ga, b0, b1, b2, gb, az, b3, b4, gc, aA, gd, b5, ge, gf int32
	var o, b6, b7, gg, gh, t, b8, b9, gi, gj, ca, aB, cb, gk, cc, gl int32
	var gm, gn, cd, aC, ce, cf, cg, ch, ci, cj, gp, ck, gq, gr, u, gs int32
	var cl, gt, cm, gu, gv, E, cn, co, cp, cq, cr, gw, gx, gy, gz, g int32
	var cs, ct, cu, cv, cw, gA, cx, gB, gC, gD, gE, ai, aU, cy, cz, gF int32
	var cA, gG, gH, gI, gJ, gK, cB, gL, cC, gM, aj, gN, cD, aD, cE, cF int32
	var cG, cH, gO, gP, F, cI, cJ, cK, aE, cL, gQ, gR, gS, cM, gT, cN int32
	var gU, gV, v, gW, cO, gX, cP, gY, gZ, G, cQ, cR, cS, cT, g0, g1 int32
	var g2, g3, h, cU, cV, cW, cX, cY, g4, cZ, g5, g6, g7, g8, ak, aV int32
	var c0, c1, g9, c2, ha, hb, hc, hd, he, c3, hf, c4, hg, al, c5, hh int32
	var c6, aF, c7, c8, hi, aG, hj, c9, hk, hl, q, da, hm, hn, ab, aW int32
	var db, dc, dd, ho, hp, hq, hr, hs, ht, hu, hv, hw, de, hx, hy, w int32
	var hz, df, hA, dg, hB, hC, H, dh, di, dj, dk, hD, hE, hF, hG, i int32
	var dl, dm, dn, do, dp, hH, dq, hI, hJ, hK, hL, am, aX, dr, ds, hM int32
	var dt, hN, hO, hP, hQ, hR, du, hS, dv, hT, an, hU, dw, dx, dy, hV int32
	var aH, dz, dA, hW, hX, dB, hY, dC, hZ, dD, h0, h1, x, h2, dE, h3 int32
	var dF, h4, h5, I, dG, dH, dI, dJ, h6, h7, h8, h9, J, dK, dL, dM int32
	var dN, ia, dO, ib, dP, ic, id, W, dQ, dR, dS, dT, dU, dV, dW, dX int32
	var ie, ig, K, dY, dZ, d0, aI, d1, ih, ii, d2, ij, aY, ik, ao, d3 int32
	var d4, il, im, in, d5, L, io, d6, ip, d7, iq, ir, N, d8, d9, is int32
	var it, aZ, a0, ea, eb, ec, ed, ac, ap, ee, ef, eg, eh, ei, ej, ek int32
	var el, em, ad, R, en, eo, iu, ep, iv, eq, iw, ix, er, es, et, eu int32
	var ev, aJ, iy, aK, ew, iz, iA, ex, ey, ae, aL, aM, ez, S, eA, eB int32
	var iB, eC, iC, eD, iD, iE, eE, eF, eG, eH, eI, eJ, j, k, l, n int32
	var eK, eL, aq, ar, as, O, P, Q, eM, eN, X, Y, z, A, eO, eP int32
	var e, eQ, af, eR, eS, aN, eT, eU, eV, at int32
	var iF, iG, iH, eW, eX, iI, iJ, eY, eZ int64
	var iK, iL float64
	_, _ = e6, e9
	a1 = 0
	e0 = m.G0
	c = e0 - 64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = a1
	e1 = m.G1
	iF = *(*int64)(unsafe.Add(a, uint32(e1)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = iF
	if l3 == a1 {
		goto C
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aO < 0 {
		goto f
	}
	if aO == 0 {
		goto C
	}
	switch l2 {
	case 0:
		goto D
	case 1:
		goto aK
	default:
	}
aL:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	aw = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw + 50357
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aw + 3522
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aw + 107899
	e7 = m.G16
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	e9 = m.Env.PyErr_Format(m, e8, aw+107279, c)
	a = m.M
f:
	eV = m.G1
	Fn1193(m, eV+50326, 403, eV+2429)
	a = m.M
	at = 0
j:
	m.G0 = c + 64
	return at
t:
	if d == 0 {
		goto u
	}
	eR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eR {
		goto u
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eS
	if eS != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	aN = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if aN == 0 {
		at = af
		goto j
	}
	eT = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < eT {
		at = af
		goto j
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = eU
	if eU != 0 {
		at = af
		goto j
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	at = af
	goto j
a:
	eQ = m.G1
	Fn1193(m, eQ+50326, e, eQ+2429)
	a = m.M
	af = 0
	goto t
b:
	fa = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[18])))
	fb = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(fb)+72))
	if a7 == 0 {
		goto aM
	}
	fc = m.T0[a7].(func(*base.Module, int32, int32) int32)(m, b, a6)
	a = m.M
	y = fc
aN:
	if y != 0 {
		goto aO
	}
	e = 406
	goto a
aP:
	if T == 0 {
		goto f
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < a4 {
		goto f
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = a5
	if a5 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	goto f
v:
	d = m.Env.PyList_New(m, int32(0))
	a = m.M
	if d != 0 {
		goto b
	}
	e = 405
	goto a
C:
	if l2 != 1 {
		goto aL
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < a3 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = a3 + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = av
	b = av
	goto v
D:
	e2 = m.G1
	e3 = Fn1234(m, l3, l1+l2<<2, c+56, c+52, l2, aO, e2+50357)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if e3 < 0 {
		goto aP
	}
	if l2 != 0 {
		b = T
		goto v
	}
	if T != 0 {
		b = T
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	au = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = au + 50357
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = au + 3522
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = au + 107899
	e4 = m.G16
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	e6 = m.Env.PyErr_Format(m, e5, au+107279, c+32)
	a = m.M
	goto f
aK:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < a2 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = a2 + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aP
	goto D
d:
	eO = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eO {
		e = A
		goto a
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eP
	if eP != 0 {
		e = A
		goto a
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	e = A
	goto a
g:
	if X == 0 {
		e = Y
		goto a
	}
	z = X
	A = Y
	goto d
e:
	eM = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eM {
		X = P
		Y = Q
		goto g
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eN
	if eN != 0 {
		X = P
		Y = Q
		goto g
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	X = P
	Y = Q
	goto g
k:
	if aq == 0 {
		X = ar
		Y = as
		goto g
	}
	O = aq
	P = ar
	Q = as
	goto e
c:
	eK = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eK {
		aq = j
		ar = l
		as = n
		goto k
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eL
	if eL != 0 {
		aq = j
		ar = l
		as = n
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	aq = j
	ar = l
	as = n
	goto k
aS:
	j = eH
	k = eI
	l = eJ
	n = 407
	goto c
aM:
	fd = m.Env.PyObject_GetAttr(m, b, a6)
	a = m.M
	y = fd
	goto aN
aO:
	fe = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[19])))
	ff = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(ff)+72))
	if a9 == 0 {
		goto aT
	}
	fg = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, b, a8)
	a = m.M
	U = fg
aU:
	ax = 406
	aQ = 0
	if U != 0 {
		goto aV
	}
	j = 0
	k = y
	l = aQ
	n = ax
	goto c
aT:
	fh = m.Env.PyObject_GetAttr(m, b, a8)
	a = m.M
	U = fh
	goto aU
aV:
	ba = m.Env.PyObject_Size(m, U)
	a = m.M
	if ba == -1 {
		j = U
		k = y
		l = aQ
		n = ax
		goto c
	}
	bb = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bb {
		goto E
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bc
	if bc != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
E:
	Z = m.Env.PyLong_FromSsize_t(m, ba)
	a = m.M
	if Z == 0 {
		j = 0
		k = y
		l = aQ
		n = ax
		goto c
	}
	bd = 0
	be = Fn1263(m, y, Z)
	a = m.M
	if be < bd {
		j = Z
		k = y
		l = bd
		n = ax
		goto c
	}
	bf = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bf {
		goto F
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bg
	if bg != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
F:
	bh = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bh {
		goto G
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bi
	if bi != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
G:
	if be == 0 {
		goto H
	}
	fi = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[19])))
	fj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(fj)+72))
	if bk == 0 {
		goto aW
	}
	fk = m.T0[bk].(func(*base.Module, int32, int32) int32)(m, b, bj)
	a = m.M
	r = fk
aX:
	if r != 0 {
		goto aY
	}
	e = 407
	goto a
I:
	goto aS
w:
	eA = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eA {
		goto J
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eB
	if eB != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
J:
	iB = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[18])))
	iC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	eD = *(*int32)(unsafe.Add(a, uint32(iC)+76))
	if eD == 0 {
		goto aZ
	}
	iD = m.T0[eD].(func(*base.Module, int32, int32, int32) int32)(m, b, eC, S)
	a = m.M
	eE = iD
a0:
	if 0 <= eE {
		goto a1
	}
	z = S
	A = 408
	goto d
l:
	ez = 0
	j = ez
	k = aL
	l = ez
	n = aM
	goto c
h:
	if ae != 0 {
		S = ae
		goto w
	}
	aL = p
	aM = 408
	goto l
K:
	ex = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ex {
		goto b
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ey
	if ey != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto b
x:
	en = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < en {
		goto L
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eo
	if eo != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
L:
	iu = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[18])))
	iv = *(*int32)(unsafe.Add(a, uint32(b)+4))
	eq = *(*int32)(unsafe.Add(a, uint32(iv)+76))
	if eq == 0 {
		goto a2
	}
	iw = m.T0[eq].(func(*base.Module, int32, int32, int32) int32)(m, b, ep, R)
	a = m.M
	er = iw
a3:
	es = 0
	if es <= er {
		goto a4
	}
	O = R
	P = es
	Q = 414
	goto e
i:
	if ad != 0 {
		R = ad
		goto x
	}
	aL = q
	aM = 414
	goto l
M:
	el = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < el {
		goto b
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = em
	if em != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto b
H:
	d2 = m.G1
	ij = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[20])))
	aY = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[21])))
	ik = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	ao = m.Env.X_PyDict_GetItem_KnownHash(m, ij, aY, ik)
	a = m.M
	if ao == 0 {
		goto a5
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < d3 {
		L = ao
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = d3 + 1
	L = ao
N:
	io = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[22])))
	ip = *(*int32)(unsafe.Add(a, uint32(L)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(ip)+72))
	if d7 == 0 {
		goto a6
	}
	iq = m.T0[d7].(func(*base.Module, int32, int32) int32)(m, L, d6)
	a = m.M
	N = iq
a7:
	if N != 0 {
		goto a8
	}
	z = L
	A = 424
	goto d
aW:
	fl = m.Env.PyObject_GetAttr(m, b, bj)
	a = m.M
	r = fl
	goto aX
aY:
	fm = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[18])))
	fn = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(fn)+72))
	if bm == 0 {
		goto a9
	}
	fo = m.T0[bm].(func(*base.Module, int32, int32) int32)(m, b, bl)
	a = m.M
	B = fo
ba:
	if B != 0 {
		goto bb
	}
	O = r
	P = 0
	Q = 407
	goto e
a9:
	fp = m.Env.PyObject_GetAttr(m, b, bl)
	a = m.M
	B = fp
	goto ba
bb:
	bn = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+52))
	bp = *(*int32)(unsafe.Add(a, uint32(bn)+56))
	if bp == 0 {
		goto O
	}
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	if bq == 0 {
		goto O
	}
	fq = m.T0[bq].(func(*base.Module, int32, int32) int32)(m, r, B)
	a = m.M
	C = fq
P:
	if C != 0 {
		goto bc
	}
	eH = r
	eI = B
	eJ = 0
	goto I
O:
	if bo == 0 {
		goto bd
	}
	fr = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	if fr != 0 {
		fs = Fn1275(m, r, B)
		a = m.M
		C = fs
		goto P
	}
bd:
	ft = Fn1276(m, r, B)
	a = m.M
	C = ft
	goto P
bc:
	br = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < br {
		goto Q
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bs
	if bs != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
Q:
	bt = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bt {
		goto R
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bu
	if bu != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
R:
	fu = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[23])))
	fv = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(fv)+72))
	if bw == 0 {
		goto be
	}
	fw = m.T0[bw].(func(*base.Module, int32, int32) int32)(m, b, bv)
	a = m.M
	V = fw
bf:
	if V != 0 {
		goto bg
	}
	z = C
	A = 407
	goto d
be:
	fx = m.Env.PyObject_GetAttr(m, b, bv)
	a = m.M
	V = fx
	goto bf
bg:
	aR = 0
	bx = m.Env.PySequence_Contains(m, V, C)
	a = m.M
	if bx < aR {
		eH = aR
		eI = V
		eJ = C
		goto I
	}
	by = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < by {
		goto S
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bz
	if bz != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
S:
	bA = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bA {
		goto T
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bB
	if bB != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
T:
	fy = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(fy)+72))
	if bx != 1 {
		goto bh
	}
	fz = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[18])))
	if ay == 0 {
		goto bi
	}
	fA = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, b, bC)
	a = m.M
	p = fA
bj:
	if p != 0 {
		goto bk
	}
	e = 408
	goto a
m:
	b3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b3 {
		goto U
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b4
	if b4 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
U:
	gc = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(gc)+72))
	if az == 0 {
		goto bl
	}
	gd = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[24])))
	if aA == 0 {
		goto bm
	}
	ge = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, b, b5)
	a = m.M
	o = ge
bn:
	if o != 0 {
		goto bo
	}
	e = 410
	goto a
bp:
	b1 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if bF != 0 {
		goto bq
	}
	b2 = b1
br:
	gb = m.Env.PyLong_FromLong(m, b2+1)
	a = m.M
	ae = gb
	goto h
bh:
	fM = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[19])))
	if ay == 0 {
		goto bs
	}
	fN = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, b, bH)
	a = m.M
	s = fN
bt:
	if s != 0 {
		goto bu
	}
	e = 409
	goto a
bi:
	fB = m.Env.PyObject_GetAttr(m, b, bC)
	a = m.M
	p = fB
	goto bj
bk:
	bD = *(*int32)(unsafe.Add(a, uint32(p)+4))
	fC = m.G27
	fD = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[25])))
	if bD != fC {
		goto bv
	}
	aS = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if aS&1 == 0 {
		goto bw
	}
	bE = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bE {
		S = aa
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bE + 1
	S = aa
	goto w
bv:
	fJ = m.G25
	if bD != fJ {
		goto bx
	}
	iK = *(*float64)(unsafe.Add(a, uint32(p)+8))
	fK = m.Env.PyFloat_FromDouble(m, base.F64_add(iK, float64(1)))
	a = m.M
	ae = fK
	goto h
bw:
	bF = aS & 2
	bG = int32(uint32(aS) >> 3)
	if bG == 1 {
		goto bp
	}
	if bG != 2 {
		goto by
	}
	iG = int64(*(*uint32)(unsafe.Add(a, uint32(p)+16)))
	iH = int64(*(*uint32)(unsafe.Add(a, uint32(p)+12)))
	eW = iG<<30 | iH
	if bF != 0 {
		goto bz
	}
	eX = eW
bA:
	fE = m.Env.PyLong_FromLongLong(m, eX+1)
	a = m.M
	ae = fE
	goto h
by:
	fF = m.G27
	fG = *(*int32)(unsafe.Add(a, uint32(fF)+48))
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	fI = m.T0[fH].(func(*base.Module, int32, int32) int32)(m, p, aa)
	a = m.M
	ae = fI
	goto h
bz:
	eX = 0 - eW
	goto bA
bx:
	fL = m.Env.PyNumber_InPlaceAdd(m, p, aa)
	a = m.M
	ae = fL
	goto h
bs:
	fO = m.Env.PyObject_GetAttr(m, b, bH)
	a = m.M
	s = fO
	goto bt
bu:
	fP = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[18])))
	fQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(fQ)+72))
	if bJ == 0 {
		goto bB
	}
	fR = m.T0[bJ].(func(*base.Module, int32, int32) int32)(m, b, bI)
	a = m.M
	D = fR
bC:
	if D != 0 {
		goto bD
	}
	z = s
	A = 409
	goto d
bB:
	fS = m.Env.PyObject_GetAttr(m, b, bI)
	a = m.M
	D = fS
	goto bC
bD:
	bK = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+52))
	bM = *(*int32)(unsafe.Add(a, uint32(bK)+56))
	if bM == 0 {
		goto V
	}
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	if bN == 0 {
		goto V
	}
	fT = m.T0[bN].(func(*base.Module, int32, int32) int32)(m, s, D)
	a = m.M
	f = fT
W:
	if f != 0 {
		goto bE
	}
	j = aR
	k = D
	l = s
	n = 409
	goto c
V:
	if bL == 0 {
		goto bF
	}
	fU = *(*int32)(unsafe.Add(a, uint32(bL)+12))
	if fU != 0 {
		fV = Fn1275(m, s, D)
		a = m.M
		f = fV
		goto W
	}
bF:
	fW = Fn1276(m, s, D)
	a = m.M
	f = fW
	goto W
bE:
	bO = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bO {
		goto X
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bP
	if bP != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
X:
	bQ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bQ {
		goto Y
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bR
	if bR != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
Y:
	bS = 1
	fX = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[26])))
	if f == bT {
		az = bS
		goto m
	}
	fY = m.G5
	if f == fY {
		goto Z
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	f0 = m.G33
	if fZ != f0 {
		goto bG
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if f1 != 1 {
		goto Z
	}
	ag = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aT = ag & 32
	bU = int32(uint32(ag)>>2) & 7
	if bU == 1 {
		goto bH
	}
	if bU != 2 {
		goto bI
	}
	if aT == 0 {
		goto bJ
	}
	if ag&64 != 0 {
		goto bK
	}
	bV = 28
bL:
	f2 = int32(*(*uint16)(unsafe.Add(a, uint32(f+bV))))
	ah = f2
n:
	if ah == 40 {
		az = bS
		goto m
	}
Z:
	az = 0
	goto m
bG:
	bZ = 0
	ga = m.Env.PyObject_RichCompare(m, f, bT, int32(2))
	a = m.M
	b0 = Fn1252(m, ga)
	a = m.M
	if bZ <= b0 {
		az = b0
		goto m
	}
	aq = f
	ar = bZ
	as = 409
	goto k
bI:
	if aT == 0 {
		goto bM
	}
	if ag&64 != 0 {
		goto bN
	}
	bX = 28
bO:
	bY = f + bX
bP:
	f9 = *(*int32)(unsafe.Add(a, uint32(bY)))
	ah = f9
	goto n
bJ:
	f6 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	f7 = int32(*(*uint16)(unsafe.Add(a, uint32(f6))))
	ah = f7
	goto n
bH:
	if aT == 0 {
		goto bQ
	}
	if ag&64 != 0 {
		goto bR
	}
	bW = 28
bS:
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(f+bW))))
	ah = f3
	goto n
bK:
	bV = 20
	goto bL
bQ:
	f4 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(f4))))
	ah = f5
	goto n
bR:
	bW = 20
	goto bS
bM:
	f8 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	bY = f8
	goto bP
bN:
	bX = 20
	goto bO
bq:
	b2 = 0 - b1
	goto br
bl:
	gp = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[19])))
	if aA == 0 {
		goto bT
	}
	gq = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, b, ck)
	a = m.M
	u = gq
bU:
	if u != 0 {
		goto bV
	}
	e = 411
	goto a
bm:
	gf = m.Env.PyObject_GetAttr(m, b, b5)
	a = m.M
	o = gf
	goto bn
bo:
	b6 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < b6 {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = b6 + 1
bW:
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = b7
	gg = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = b
	t = m.Env.PyObject_VectorcallMethod(m, gh, c+56, int32(-2147483647), b7)
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < b8 {
		goto aa
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = b9
	if b9 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
aa:
	if t == 0 {
		O = o
		P = 0
		Q = 410
		goto e
	}
	gi = *(*int32)(unsafe.Add(a, uint32(o)+4))
	gj = m.G11
	if gi != gj {
		goto bX
	}
	ca = *(*int32)(unsafe.Add(a, uint32(o)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if ca <= aB {
		goto ab
	}
	if aB <= ca>>1 {
		goto ab
	}
	cb = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cb {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = cb + 1
bY:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = aB + 1
	gk = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(gk+aB<<2))) = t
o:
	cg = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cg {
		goto ac
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ch
	if ch != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ac:
	ci = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ci {
		goto b
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cj
	if cj != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto b
bX:
	gm = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = o
	cd = 0
	aC = m.Env.PyObject_VectorcallMethod(m, gn, c+56, int32(-2147483646), cd)
	a = m.M
	if aC != 0 {
		goto bZ
	}
	j = o
	k = t
	l = cd
	n = 410
	goto c
ab:
	cc = 0
	gl = m.Env.PyList_Append(m, o, t)
	a = m.M
	if cc <= gl {
		goto o
	}
	j = o
	k = t
	l = cc
	n = 410
	goto c
bZ:
	ce = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ce {
		goto o
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = cf
	if cf != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	goto o
bT:
	gr = m.Env.PyObject_GetAttr(m, b, ck)
	a = m.M
	u = gr
	goto bU
bV:
	gs = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[18])))
	gt = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(gt)+72))
	if cm == 0 {
		goto b0
	}
	gu = m.T0[cm].(func(*base.Module, int32, int32) int32)(m, b, cl)
	a = m.M
	E = gu
b1:
	cn = 411
	if E == 0 {
		aL = u
		aM = cn
		goto l
	}
	co = *(*int32)(unsafe.Add(a, uint32(u)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(co)+52))
	cq = *(*int32)(unsafe.Add(a, uint32(co)+56))
	if cq == 0 {
		goto ad
	}
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+4))
	if cr == 0 {
		goto ad
	}
	gw = m.T0[cr].(func(*base.Module, int32, int32) int32)(m, u, E)
	a = m.M
	g = gw
ae:
	if g != 0 {
		goto b2
	}
	j = E
	k = u
	l = 0
	n = cn
	goto c
b0:
	gv = m.Env.PyObject_GetAttr(m, b, cl)
	a = m.M
	E = gv
	goto b1
ad:
	if cp == 0 {
		goto b3
	}
	gx = *(*int32)(unsafe.Add(a, uint32(cp)+12))
	if gx != 0 {
		gy = Fn1275(m, u, E)
		a = m.M
		g = gy
		goto ae
	}
b3:
	gz = Fn1276(m, u, E)
	a = m.M
	g = gz
	goto ae
b2:
	cs = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cs {
		goto af
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ct
	if ct != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
af:
	cu = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cu {
		goto ag
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cv
	if cv != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ag:
	cw = 1
	gA = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[29])))
	if g == cx {
		aD = cw
		goto y
	}
	gB = m.G5
	if g == gB {
		goto ah
	}
	gC = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gD = m.G33
	if gC != gD {
		goto b4
	}
	gE = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if gE != 1 {
		goto ah
	}
	ai = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aU = ai & 32
	cy = int32(uint32(ai)>>2) & 7
	if cy == 1 {
		goto b5
	}
	if cy != 2 {
		goto b6
	}
	if aU == 0 {
		goto b7
	}
	if ai&64 != 0 {
		goto b8
	}
	cz = 28
b9:
	gF = int32(*(*uint16)(unsafe.Add(a, uint32(g+cz))))
	aj = gF
p:
	if aj == 91 {
		aD = cw
		goto y
	}
ah:
	aD = 0
y:
	cE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cE {
		goto ai
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cF
	if cF != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ai:
	if aD == 0 {
		goto ca
	}
	cG = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < cG {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = cG + 1
cb:
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = cH
	gO = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = b
	F = m.Env.PyObject_VectorcallMethod(m, gP, c+56, int32(-2147483647), cH)
	a = m.M
	cI = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < cI {
		goto aj
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = cJ
	if cJ != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
aj:
	if F != 0 {
		goto cc
	}
	e = 412
	goto a
b4:
	gN = m.Env.PyObject_RichCompare(m, g, cx, int32(2))
	a = m.M
	cD = Fn1252(m, gN)
	a = m.M
	if 0 <= cD {
		aD = cD
		goto y
	}
	X = g
	Y = 411
	goto g
b6:
	if aU == 0 {
		goto cd
	}
	if ai&64 != 0 {
		goto ce
	}
	cB = 28
cf:
	cC = g + cB
cg:
	gM = *(*int32)(unsafe.Add(a, uint32(cC)))
	aj = gM
	goto p
b7:
	gJ = *(*int32)(unsafe.Add(a, uint32(g)+28))
	gK = int32(*(*uint16)(unsafe.Add(a, uint32(gJ))))
	aj = gK
	goto p
b5:
	if aU == 0 {
		goto ch
	}
	if ai&64 != 0 {
		goto ci
	}
	cA = 28
cj:
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(g+cA))))
	aj = gG
	goto p
b8:
	cz = 20
	goto b9
ch:
	gH = *(*int32)(unsafe.Add(a, uint32(g)+28))
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(gH))))
	aj = gI
	goto p
ci:
	cA = 20
	goto cj
cd:
	gL = *(*int32)(unsafe.Add(a, uint32(g)+28))
	cC = gL
	goto cg
ce:
	cB = 20
	goto cf
ca:
	gS = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[19])))
	gT = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(gT)+72))
	if cN == 0 {
		goto ck
	}
	gU = m.T0[cN].(func(*base.Module, int32, int32) int32)(m, b, cM)
	a = m.M
	v = gU
cl:
	if v != 0 {
		goto cm
	}
	e = 413
	goto a
cc:
	cK = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cK <= aE {
		goto ak
	}
	if aE <= cK>>1 {
		goto ak
	}
	cL = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cL {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = cL + 1
cn:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aE + 1
	gQ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(gQ+aE<<2))) = F
	goto K
ak:
	gR = m.Env.PyList_Append(m, d, F)
	a = m.M
	if gR != -1 {
		goto K
	}
	z = F
	A = 412
	goto d
ck:
	gV = m.Env.PyObject_GetAttr(m, b, cM)
	a = m.M
	v = gV
	goto cl
cm:
	gW = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[18])))
	gX = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(gX)+72))
	if cP == 0 {
		goto co
	}
	gY = m.T0[cP].(func(*base.Module, int32, int32) int32)(m, b, cO)
	a = m.M
	G = gY
cp:
	if G != 0 {
		goto cq
	}
	z = v
	A = 413
	goto d
co:
	gZ = m.Env.PyObject_GetAttr(m, b, cO)
	a = m.M
	G = gZ
	goto cp
cq:
	cQ = *(*int32)(unsafe.Add(a, uint32(v)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+52))
	cS = *(*int32)(unsafe.Add(a, uint32(cQ)+56))
	if cS == 0 {
		goto al
	}
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+4))
	if cT == 0 {
		goto al
	}
	g0 = m.T0[cT].(func(*base.Module, int32, int32) int32)(m, v, G)
	a = m.M
	h = g0
am:
	if h != 0 {
		goto cr
	}
	O = G
	P = v
	Q = 413
	goto e
al:
	if cR == 0 {
		goto cs
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(cR)+12))
	if g1 != 0 {
		g2 = Fn1275(m, v, G)
		a = m.M
		h = g2
		goto am
	}
cs:
	g3 = Fn1276(m, v, G)
	a = m.M
	h = g3
	goto am
cr:
	cU = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cU {
		goto an
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cV
	if cV != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
an:
	cW = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cW {
		goto ao
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cX
	if cX != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ao:
	cY = 1
	g4 = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[31])))
	if h == cZ {
		aF = cY
		goto z
	}
	g5 = m.G5
	if h == g5 {
		goto ap
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	g7 = m.G33
	if g6 != g7 {
		goto ct
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if g8 != 1 {
		goto ap
	}
	ak = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aV = ak & 32
	c0 = int32(uint32(ak)>>2) & 7
	if c0 == 1 {
		goto cu
	}
	if c0 != 2 {
		goto cv
	}
	if aV == 0 {
		goto cw
	}
	if ak&64 != 0 {
		goto cx
	}
	c1 = 28
cy:
	g9 = int32(*(*uint16)(unsafe.Add(a, uint32(h+c1))))
	al = g9
q:
	if al == 46 {
		aF = cY
		goto z
	}
ap:
	aF = 0
z:
	c7 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < c7 {
		goto aq
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = c8
	if c8 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aq:
	hi = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(hi)+72))
	if aF == 0 {
		goto cz
	}
	hj = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[18])))
	if aG == 0 {
		goto cA
	}
	hk = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, b, c9)
	a = m.M
	q = hk
cB:
	if q != 0 {
		goto cC
	}
	e = 414
	goto a
ct:
	c5 = 0
	hh = m.Env.PyObject_RichCompare(m, h, cZ, int32(2))
	a = m.M
	c6 = Fn1252(m, hh)
	a = m.M
	if c5 <= c6 {
		aF = c6
		goto z
	}
	j = c5
	k = h
	l = 0
	n = 413
	goto c
cv:
	if aV == 0 {
		goto cD
	}
	if ak&64 != 0 {
		goto cE
	}
	c3 = 28
cF:
	c4 = h + c3
cG:
	hg = *(*int32)(unsafe.Add(a, uint32(c4)))
	al = hg
	goto q
cw:
	hd = *(*int32)(unsafe.Add(a, uint32(h)+28))
	he = int32(*(*uint16)(unsafe.Add(a, uint32(hd))))
	al = he
	goto q
cu:
	if aV == 0 {
		goto cH
	}
	if ak&64 != 0 {
		goto cI
	}
	c2 = 28
cJ:
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(h+c2))))
	al = ha
	goto q
cx:
	c1 = 20
	goto cy
cH:
	hb = *(*int32)(unsafe.Add(a, uint32(h)+28))
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(hb))))
	al = hc
	goto q
cI:
	c2 = 20
	goto cJ
cD:
	hf = *(*int32)(unsafe.Add(a, uint32(h)+28))
	c4 = hf
	goto cG
cE:
	c3 = 20
	goto cF
r:
	dz = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dz {
		goto ar
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dA
	if dA != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ar:
	if aH == 0 {
		goto cK
	}
	hW = m.G1
	hX = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[21])))
	dB = Fn1190(m, hX)
	a = m.M
	if dB != 0 {
		af = dB
		goto t
	}
	e = 419
	goto a
cL:
	dx = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if dc != 0 {
		goto cM
	}
	dy = dx
cN:
	hV = m.Env.PyLong_FromLong(m, dy+1)
	a = m.M
	ad = hV
	goto i
cz:
	hw = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[19])))
	if aG == 0 {
		goto cO
	}
	hx = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, b, de)
	a = m.M
	w = hx
cP:
	if w != 0 {
		goto cQ
	}
	e = 416
	goto a
cA:
	hl = m.Env.PyObject_GetAttr(m, b, c9)
	a = m.M
	q = hl
	goto cB
cC:
	da = *(*int32)(unsafe.Add(a, uint32(q)+4))
	hm = m.G27
	hn = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[25])))
	if da != hm {
		goto cR
	}
	aW = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if aW&1 == 0 {
		goto cS
	}
	db = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < db {
		R = ab
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = db + 1
	R = ab
	goto x
cR:
	ht = m.G25
	if da != ht {
		goto cT
	}
	iL = *(*float64)(unsafe.Add(a, uint32(q)+8))
	hu = m.Env.PyFloat_FromDouble(m, base.F64_add(iL, float64(1)))
	a = m.M
	ad = hu
	goto i
cS:
	dc = aW & 2
	dd = int32(uint32(aW) >> 3)
	if dd == 1 {
		goto cL
	}
	if dd != 2 {
		goto cU
	}
	iI = int64(*(*uint32)(unsafe.Add(a, uint32(q)+16)))
	iJ = int64(*(*uint32)(unsafe.Add(a, uint32(q)+12)))
	eY = iI<<30 | iJ
	if dc != 0 {
		goto cV
	}
	eZ = eY
cW:
	ho = m.Env.PyLong_FromLongLong(m, eZ+1)
	a = m.M
	ad = ho
	goto i
cU:
	hp = m.G27
	hq = *(*int32)(unsafe.Add(a, uint32(hp)+48))
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	hs = m.T0[hr].(func(*base.Module, int32, int32) int32)(m, q, ab)
	a = m.M
	ad = hs
	goto i
cV:
	eZ = 0 - eY
	goto cW
cT:
	hv = m.Env.PyNumber_InPlaceAdd(m, q, ab)
	a = m.M
	ad = hv
	goto i
cO:
	hy = m.Env.PyObject_GetAttr(m, b, de)
	a = m.M
	w = hy
	goto cP
cQ:
	hz = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[18])))
	hA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(hA)+72))
	if dg == 0 {
		goto cX
	}
	hB = m.T0[dg].(func(*base.Module, int32, int32) int32)(m, b, df)
	a = m.M
	H = hB
cY:
	if H != 0 {
		goto cZ
	}
	O = w
	P = 0
	Q = 416
	goto e
cX:
	hC = m.Env.PyObject_GetAttr(m, b, df)
	a = m.M
	H = hC
	goto cY
cZ:
	dh = *(*int32)(unsafe.Add(a, uint32(w)+4))
	di = *(*int32)(unsafe.Add(a, uint32(dh)+52))
	dj = *(*int32)(unsafe.Add(a, uint32(dh)+56))
	if dj == 0 {
		goto as
	}
	dk = *(*int32)(unsafe.Add(a, uint32(dj)+4))
	if dk == 0 {
		goto as
	}
	hD = m.T0[dk].(func(*base.Module, int32, int32) int32)(m, w, H)
	a = m.M
	i = hD
at:
	if i != 0 {
		goto c0
	}
	j = w
	k = H
	l = 0
	n = 416
	goto c
as:
	if di == 0 {
		goto c1
	}
	hE = *(*int32)(unsafe.Add(a, uint32(di)+12))
	if hE != 0 {
		hF = Fn1275(m, w, H)
		a = m.M
		i = hF
		goto at
	}
c1:
	hG = Fn1276(m, w, H)
	a = m.M
	i = hG
	goto at
c0:
	dl = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dl {
		goto au
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dm
	if dm != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
au:
	dn = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dn {
		goto av
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = do
	if do != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
av:
	dp = 1
	hH = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[32])))
	if i == dq {
		aH = dp
		goto r
	}
	hI = m.G5
	if i == hI {
		goto aw
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	hK = m.G33
	if hJ != hK {
		goto c2
	}
	hL = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if hL != 1 {
		goto aw
	}
	am = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aX = am & 32
	dr = int32(uint32(am)>>2) & 7
	if dr == 1 {
		goto c3
	}
	if dr != 2 {
		goto c4
	}
	if aX == 0 {
		goto c5
	}
	if am&64 != 0 {
		goto c6
	}
	ds = 28
c7:
	hM = int32(*(*uint16)(unsafe.Add(a, uint32(i+ds))))
	an = hM
s:
	if an == 64 {
		aH = dp
		goto r
	}
aw:
	aH = 0
	goto r
c2:
	hU = m.Env.PyObject_RichCompare(m, i, dq, int32(2))
	a = m.M
	dw = Fn1252(m, hU)
	a = m.M
	if 0 <= dw {
		aH = dw
		goto r
	}
	X = i
	Y = 416
	goto g
c4:
	if aX == 0 {
		goto c8
	}
	if am&64 != 0 {
		goto c9
	}
	du = 28
da:
	dv = i + du
db:
	hT = *(*int32)(unsafe.Add(a, uint32(dv)))
	an = hT
	goto s
c5:
	hQ = *(*int32)(unsafe.Add(a, uint32(i)+28))
	hR = int32(*(*uint16)(unsafe.Add(a, uint32(hQ))))
	an = hR
	goto s
c3:
	if aX == 0 {
		goto dc
	}
	if am&64 != 0 {
		goto dd
	}
	dt = 28
de:
	hN = int32(*(*uint8)(unsafe.Add(a, uint32(i+dt))))
	an = hN
	goto s
c6:
	ds = 20
	goto c7
dc:
	hO = *(*int32)(unsafe.Add(a, uint32(i)+28))
	hP = int32(*(*uint8)(unsafe.Add(a, uint32(hO))))
	an = hP
	goto s
dd:
	dt = 20
	goto de
c8:
	hS = *(*int32)(unsafe.Add(a, uint32(i)+28))
	dv = hS
	goto db
c9:
	du = 20
	goto da
cM:
	dy = 0 - dx
	goto cN
cK:
	hY = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[19])))
	hZ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(hZ)+72))
	if dD == 0 {
		goto df
	}
	h0 = m.T0[dD].(func(*base.Module, int32, int32) int32)(m, b, dC)
	a = m.M
	x = h0
dg:
	if x != 0 {
		goto dh
	}
	e = 420
	goto a
df:
	h1 = m.Env.PyObject_GetAttr(m, b, dC)
	a = m.M
	x = h1
	goto dg
dh:
	h2 = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[18])))
	h3 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(h3)+72))
	if dF == 0 {
		goto di
	}
	h4 = m.T0[dF].(func(*base.Module, int32, int32) int32)(m, b, dE)
	a = m.M
	I = h4
dj:
	if I != 0 {
		goto dk
	}
	z = x
	A = 420
	goto d
di:
	h5 = m.Env.PyObject_GetAttr(m, b, dE)
	a = m.M
	I = h5
	goto dj
dk:
	dG = *(*int32)(unsafe.Add(a, uint32(x)+4))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)+52))
	dI = *(*int32)(unsafe.Add(a, uint32(dG)+56))
	if dI == 0 {
		goto ax
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)+4))
	if dJ == 0 {
		goto ax
	}
	h6 = m.T0[dJ].(func(*base.Module, int32, int32) int32)(m, x, I)
	a = m.M
	J = h6
ay:
	if J != 0 {
		goto dl
	}
	j = 0
	k = I
	l = x
	n = 420
	goto c
ax:
	if dH == 0 {
		goto dm
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(dH)+12))
	if h7 != 0 {
		h8 = Fn1275(m, x, I)
		a = m.M
		J = h8
		goto ay
	}
dm:
	h9 = Fn1276(m, x, I)
	a = m.M
	J = h9
	goto ay
dl:
	dK = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dK {
		goto az
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dL
	if dL != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
az:
	dM = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dM {
		goto aA
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dN
	if dN != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aA:
	ia = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[33])))
	ib = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dP = *(*int32)(unsafe.Add(a, uint32(ib)+72))
	if dP == 0 {
		goto dn
	}
	ic = m.T0[dP].(func(*base.Module, int32, int32) int32)(m, b, dO)
	a = m.M
	W = ic
do:
	if W != 0 {
		goto dp
	}
	O = J
	P = 0
	Q = 420
	goto e
dn:
	id = m.Env.PyObject_GetAttr(m, b, dO)
	a = m.M
	W = id
	goto do
dp:
	dQ = 0
	dR = m.Env.PySequence_Contains(m, W, J)
	a = m.M
	if !(dQ <= dR) {
		j = J
		k = W
		l = dQ
		n = 420
		goto c
	}
	dS = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dS {
		goto aB
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dT
	if dT != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aB:
	dU = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dU {
		goto aC
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dV
	if dV != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aC:
	if dR == 1 {
		goto H
	}
	dW = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < dW {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = dW + 1
dq:
	dX = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = dX
	ie = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = b
	K = m.Env.PyObject_VectorcallMethod(m, ig, c+56, int32(-2147483647), dX)
	a = m.M
	dY = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < dY {
		goto aD
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = dZ
	if dZ != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
aD:
	if K == 0 {
		e = 423
		goto a
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if d0 <= aI {
		goto aE
	}
	if aI <= d0>>1 {
		goto aE
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < d1 {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = d1 + 1
dr:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aI + 1
	ih = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(ih+aI<<2))) = K
	goto M
aE:
	ii = m.Env.PyList_Append(m, d, K)
	a = m.M
	if ii != -1 {
		goto M
	}
	aL = K
	aM = 423
	goto l
A:
	e = 424
	goto a
a5:
	d4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d4 == 0 {
		goto ds
	}
	il = m.G20
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	in = m.Env.PyErr_GivenExceptionMatches(m, d4, im)
	a = m.M
	if in == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ds:
	d5 = Fn1199(m, aY)
	a = m.M
	if d5 == 0 {
		goto A
	}
	L = d5
	goto N
a6:
	ir = m.Env.PyObject_GetAttr(m, L, d6)
	a = m.M
	N = ir
	goto a7
a8:
	d8 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < d8 {
		goto aF
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = d9
	if d9 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aF:
	is = *(*int32)(unsafe.Add(a, uint32(N)+4))
	it = m.G32
	if is == it {
		goto dt
	}
	ac = 0
	ap = N
	ee = -2147483647
	ef = c + 60
du:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = ac
	eg = Fn1200(m, ap, ef, ee)
	a = m.M
	if ac == 0 {
		goto B
	}
	eh = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < eh {
		goto B
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ei
	if ei != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
B:
	ej = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ej {
		goto aG
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = ek
	if ek != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aG:
	if eg != 0 {
		af = eg
		goto t
	}
	goto A
dt:
	aZ = *(*int32)(unsafe.Add(a, uint32(N)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(N)+12))
	ea = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < ea {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = ea + 1
dv:
	eb = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < eb {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = eb + 1
dw:
	ec = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ec {
		goto aH
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ed
	if ed != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aH:
	ac = a0
	ap = aZ
	ee = 2
	ef = c + 56
	goto du
a2:
	ix = m.Env.PyObject_SetAttr(m, b, ep, R)
	a = m.M
	er = ix
	goto a3
a4:
	et = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < et {
		goto aI
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = eu
	if eu != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aI:
	ev = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	iy = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[31])))
	if ev <= aJ {
		goto aJ
	}
	if aJ <= ev>>1 {
		goto aJ
	}
	ew = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < ew {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = ew + 1
dx:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aJ + 1
	iz = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(iz+aJ<<2))) = aK
	goto b
aJ:
	iA = m.Env.PyList_Append(m, d, aK)
	a = m.M
	if iA != -1 {
		goto b
	}
	e = 415
	goto a
aZ:
	iE = m.Env.PyObject_SetAttr(m, b, eC, S)
	a = m.M
	eE = iE
	goto a0
a1:
	eF = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eF {
		goto b
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eG
	if eG != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	goto b
}
func Fn2825(m *base.Module, l0 int32) int32 {
	a := m.M
	var e9, c, fa, bz, fb, fc, fd, bA, bB, aF, aW, bC, bD, bE, bF, bG int32
	var bH, aX, fe, ff, fg, fh, aY, bI, aZ, bJ, fi, bK, a0, fj, bL, fk int32
	var bM, bN, bO, bP, bQ, bR, bS, a1, u, an, bT, bU, a2, fl, fm, Z int32
	var aG, N, fn, fo, bV, bW, fp, bX, bY, a3, ao, fq, fr, a4, aH, a5 int32
	var a6, aI, aJ, a7, a8, aK, a9, fs, ft, bZ, b0, aL, fu, aM, b1, b2 int32
	var fv, b3, b4, ba, aN, b5, fw, b6, b7, bb, bc, b8, b9, ca, cb, cc int32
	var bd, cd, ce, fx, fy, fz, cf, fA, cg, fB, ch, ap, ci, cj, ck, cl int32
	var fC, fD, cm, fE, fF, fG, fH, be, fI, fJ, fK, fL, bf, fM, fN, cn int32
	var fO, fP, y, bg, fQ, fR, fS, H, fT, aa, fU, fV, fW, fX, fY, fZ int32
	var ab, bh, co, f0, f1, f2, cp, cq, cr, f3, w, cs, ct, aO, cu, ac int32
	var cv, f4, f5, f6, cw, cx, ad, cy, f7, f8, f9, cz, cA, cB, cC, bi int32
	var ga, gb, gc, x, cD, cE, aP, cF, ae, cG, gd, ge, gf, cH, cI, af int32
	var cJ, gg, gh, gi, cK, cL, cM, cN, cO, gj, gk, O, cP, gl, cQ, ag int32
	var cR, gm, gn, gp, cS, cT, cU, cV, cW, bj, gq, cX, gr, j, aQ, aq int32
	var gs, gt, gu, gv, v, gw, bk, gx, gy, cY, gz, gA, cZ, gB, gC, gD int32
	var gE, gF, c0, gG, gH, c1, c2, c3, c4, c5, ar, gI, gJ, gK, gL, z int32
	var gM, gN, bl, c6, gO, gP, gQ, c7, gR, gS, c8, c9, da, db, dc, as int32
	var gT, gU, gV, gW, A, gX, gY, bm, dd, gZ, g0, g1, de, g2, g3, df int32
	var dg, dh, di, dj, g4, g5, dk, g6, P, g7, dl, dm, g8, g9, ha, dn int32
	var do, dp, dq, hb, hc, ah, bn, dr, o, ds, dt, du, p, dv, dw, s int32
	var aR, dx, dy, hd, l, he, hf, dz, dA, at, hg, hh, hi, hj, B, hk int32
	var hl, bo, dB, hm, hn, ho, dC, hp, hq, dD, dE, dF, au, hr, hs, ht int32
	var hu, C, hv, hw, bp, dG, hx, hy, hz, dH, hA, hB, dI, dJ, dK, hC int32
	var hD, Q, hE, dL, hF, hG, hH, dM, dN, dO, dP, dQ, dR, dS, dT, dU int32
	var bq, hI, dV, hJ, k, av, hK, hL, hM, hN, I, hO, hP, hQ, hR, dW int32
	var hS, hT, dX, dY, dZ, d0, aw, hU, hV, hW, hX, D, hY, hZ, br, d1 int32
	var h0, h1, h2, d2, h3, h4, d3, d4, d5, d6, ax, h5, h6, h7, h8, E int32
	var h9, ia, bs, d7, ib, ic, id, d8, ie, ig, d9, ea, eb, ec, ed, ih int32
	var ii, ij, R, ik, ee, ef, il, im, in, eg, eh, ei, ej, io, ip, ai int32
	var q, ek, el, em, aS, r, en, eo, ep, t, eq, er, iq, n, ir, is int32
	var es, et, ay, it, iu, iv, iw, F, ix, iy, bt, eu, iz, iA, iB, ev int32
	var iC, iD, ew, ex, ey, az, iE, iF, iG, iH, G, iI, iJ, bu, ez, iK int32
	var iL, iM, eA, iN, iO, eB, eC, eD, iP, iQ, S, iR, eE, iS, iT, iU int32
	var eF, eG, eH, eI, eJ, eK, eL, eM, aj, eN, iV, iW, iX, eO, eP, T int32
	var U, ak, al, am, eQ, b, d, e, f, g, eR, eS, V, W, X, Y int32
	var eT, eU, aA, aB, aC, J, K, L, eV, eW, aD, aE, aT, aU, eX, eY int32
	var eZ, iY, iZ, i0, bv, bw, e0, e1, e2, e3, h, i, i1, e4, i2, i3 int32
	var bx, e5, aV, i4, e6, e7, i5, i6, i7, i8, i9, ja, e8, by int32
	var jb int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = fi, gw, gM, gX, g7, hk, hv, hE, hO, hY, h9, ik, ix, iI, iR
	e9 = m.G0
	c = e9 - 256
	m.G0 = c
	fa = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[35])))
	if bz == 0 {
		goto ad
	}
	if bz != l0 {
		goto ae
	}
	by = 0
k:
	m.G0 = c + 256
	return by
ad:
	bA = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < bA {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bA + 1
af:
	bB = m.G1
	*(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[35]))) = l0
	aF = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[36]))) = aF
	aW = 0
	if aF != 0 {
		goto ag
	}
	h = aW
	i = 1
a:
	i1 = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[35])))
	if e4 == 0 {
		goto ah
	}
	i2 = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[36])))
	if h^1|base.B2i32(i3 == 0) != 0 {
		aV = e4
		goto ai
	}
	bx = m.G1
	Fn2841(m, bx+41480, i, bx+2281)
	a = m.M
	e5 = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[35])))
	if e5 == 0 {
		goto c
	}
	aV = e5
ai:
	i4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[35]))) = 0
	e6 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < e6 {
		goto c
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = e7
	if e7 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
c:
	i9 = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[35])))
	if ja != 0 {
		goto aj
	}
	e8 = -1
ak:
	by = e8
	goto k
ae:
	fb = m.G1
	fc = m.G6
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	m.Env.PyErr_SetString(m, fd, fb+103999)
	a = m.M
	by = -1
	goto k
ag:
	bC = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bC {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bC + 1
al:
	bD = m.G1
	bE = m.Env.PyImport_AddModuleRef(m, bD+21141)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[37]))) = bE
	if bE == 0 {
		h = aW
		i = 1
		goto a
	}
	bF = m.G1
	bG = m.Env.PyImport_AddModuleRef(m, bF+69297)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[38]))) = bG
	if bG == 0 {
		h = aW
		i = 1
		goto a
	}
	bH = 0
	aX = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[35])))
	ff = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[37])))
	fg = m.Env.PyObject_SetAttrString(m, fe, aX+89047, ff)
	a = m.M
	if !(bH <= fg) {
		h = bH
		i = 1
		goto a
	}
	fh = m.G7
	aY = *(*int32)(unsafe.Add(a, uint32(fh)))
	if aY&-65536 == 51314688 {
		goto am
	}
	bI = 16
	*(*int32)(unsafe.Add(a, uint32(c+32))) = int32(uint32(aY) >> 24)
	*(*int32)(unsafe.Add(a, uint32(c+36))) = int32(uint32(aY)>>(uint(bI)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 64424509443
	aZ = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aZ + 41485
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aZ + 58501
	bJ = c + 48
	fi = m.Env.PyOS_snprintf(m, bJ, int32(200), aZ+80033, c+bI)
	a = m.M
	bK = 1
	a0 = 0
	fj = m.Env.PyErr_WarnEx(m, a0, bJ, bK)
	a = m.M
	if fj < a0 {
		h = a0
		i = bK
		goto a
	}
am:
	bL = 0
	fk = m.G1
	bM = m.Env.PyTuple_New(m, bL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[39]))) = bM
	if bM == 0 {
		h = bL
		i = 1
		goto a
	}
	bN = 0
	bO = m.G1
	bP = m.Env.PyBytes_FromStringAndSize(m, bO+107899, bN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[40]))) = bP
	if bP == 0 {
		h = bN
		i = 1
		goto a
	}
	bQ = 0
	bR = m.G1
	bS = m.Env.PyUnicode_FromStringAndSize(m, bR+107899, bQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[41]))) = bS
	if bS == 0 {
		h = bQ
		i = 1
		goto a
	}
	a1 = 0
	u = m.Env.PyBytes_FromStringAndSize(m, a1, int32(1075))
	a = m.M
	if u == a1 {
		h = a1
		i = 1
		goto a
	}
	an = u + 16
	bT = 0
	bU = bT
	a2 = bT
an:
	fl = m.G1
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(fl+255392+a2))))
	Z = bU
	aG = fm | 65280
	N = a2 + 1
ao:
	if aG&1 == 0 {
		goto ap
	}
	fn = m.G1
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(fn+255392+N))))
	*(*uint8)(unsafe.Add(a, uint32(an+Z))) = uint8(fo)
	bV = 1
	aI = Z + bV
	aJ = N + bV
aq:
	if 1075 <= uint32(aI) {
		goto ar
	}
	if aG&512 == 0 {
		bU = aI
		a2 = aJ
		goto an
	}
	Z = aI
	aG = int32(uint32(aG) >> 1)
	N = aJ
	goto ao
ar:
	if aJ != 783 {
		goto as
	}
	a7 = 0
	a8 = a7
	aK = a7
	a9 = a7
at:
	fs = m.G1
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(fs+255040+aK))))
	bZ = ft & 31
	b0 = 0
	aL = m.Env.PyUnicode_DecodeUTF8(m, an+a8, bZ, b0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aL
	if aL == b0 {
		aM = aL
		goto l
	}
	if uint32(a9) < 7 {
		aM = aL
		goto l
	}
	m.Env.PyUnicode_InternInPlace(m, c+48)
	a = m.M
	fu = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aM = fu
l:
	if aM != 0 {
		goto au
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b1 {
		goto m
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = b2
	if b2 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
m:
	h = 0
	i = 1
	goto a
ap:
	bW = N + 2
	fp = m.G1
	bX = fp + 255392 + N
	bY = int32(*(*int8)(unsafe.Add(a, uint32(bX))))
	a3 = bY & 255
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(bX+1))))
	if bY <= -1 {
		goto av
	}
	a4 = bW
	aH = ao
	a5 = a3
n:
	a6 = aH + 3
	if a6 == 0 {
		goto aw
	}
	base.MemoryCopy(m, an+Z, an+(Z-(a5+aH))+-3, a6)
aw:
	aI = a6 + Z
	aJ = a4
	goto aq
av:
	if !(base.I32_extend8_s(ao) < 0) {
		a4 = bW
		aH = ao & 31
		a5 = ao<<2&384 + a3
		goto n
	}
	fq = m.G1
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(fq+255392+N+2))))
	a4 = N + 3
	aH = fr
	a5 = ao<<7&16256 + a3
	goto n
o:
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	h = e2
	i = e3
	goto a
as:
	iY = m.G1
	iZ = m.G6
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	m.Env.PyErr_SetString(m, i0, iY+78537)
	a = m.M
	bv = 0
	bw = 1
	e0 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < e0 {
		h = bv
		i = bw
		goto a
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = e1
	if e1 != 0 {
		h = bv
		i = bw
		goto a
	}
	e2 = bv
	e3 = bw
	goto o
ax:
	ba = b3
	aN = -40
ay:
	b5 = m.G1
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(b5+255344+aN+40))))
	b6 = fw & 127
	b7 = m.Env.PyBytes_FromStringAndSize(m, an+ba, b6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b5+936308+aN+504))) = b7
	if b7 != 0 {
		goto az
	}
	bb = 0
	bc = 1
	b8 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b8 {
		h = bb
		i = bc
		goto a
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = b9
	if b9 == 0 {
		e2 = bb
		e3 = bc
		goto o
	}
	h = bb
	i = bc
	goto a
au:
	fv = m.G1
	*(*int32)(unsafe.Add(a, uint32(fv+936308+aK+160))) = aM
	b3 = a8 + bZ
	b4 = a9 + 1
	if b4 != 76 {
		a8 = b3
		aK = aK + 4
		a9 = b4
		goto at
	}
	goto ax
aA:
	cb = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cb {
		goto p
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cc
	if cc != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
p:
	bd = 160
aB:
	cd = 0
	ce = 1
	fx = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(fx+936308+bd)))
	fz = m.Env.PyObject_Hash(m, fy)
	a = m.M
	if fz == -1 {
		h = cd
		i = ce
		goto a
	}
	cf = bd + 4
	if cf != 504 {
		bd = cf
		goto aB
	}
	fA = m.G1
	cg = m.Env.PyLong_FromLong(m, int32(8192))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[42]))) = cg
	if cg == 0 {
		h = cd
		i = ce
		goto a
	}
	fB = m.G8
	*(*int32)(unsafe.Add(a, uint32(c))) = fB
	ch = 1
	ap = m.Env.PyTuple_Pack(m, ch, c)
	a = m.M
	if ap == 0 {
		goto aC
	}
	ci = m.G1
	cj = Fn2826(m, 0, ci+747104, ap)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[43]))) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ck {
		cm = cj
		goto aD
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cl
	if cl != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aE:
	fC = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[43])))
	cm = fD
aD:
	if cm != 0 {
		goto q
	}
aC:
	fE = m.Env.PyErr_Occurred(m)
	a = m.M
	if fE == 0 {
		goto q
	}
	h = 1
	i = ch
	goto a
az:
	ca = aN + 4
	if ca != 0 {
		ba = ba + b6
		aN = ca
		goto ay
	}
	goto aA
q:
	fF = m.Env.PyErr_Occurred(m)
	a = m.M
	if fF != 0 {
		goto d
	}
	fG = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[44])))
	if fH == 0 {
		goto aF
	}
	be = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[35])))
	fJ = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[45])))
	fK = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[46])))
	fL = m.Env.PyObject_SetAttr(m, fI, fJ, fK)
	a = m.M
	if fL < 0 {
		goto d
	}
aF:
	bf = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if bf == 0 {
		goto d
	}
	fM = m.G1
	fN = m.Env.PyDict_GetItemString(m, bf, fM+41485)
	a = m.M
	if fN != 0 {
		goto aG
	}
	cn = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[35])))
	fP = m.Env.PyDict_SetItemString(m, bf, cn+41485, fO)
	a = m.M
	if fP < 0 {
		goto d
	}
aG:
	y = m.G1
	bg = m.G9
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[47]))) = bg
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[48]))) = bg
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[49]))) = bg
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[50]))) = y + 936768
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[51]))) = y + 936744
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[52]))) = y + 936716
	fQ = Fn2827(m)
	a = m.M
	if fQ < 0 {
		goto d
	}
	fR = Fn2828(m)
	a = m.M
	if fR < 0 {
		goto d
	}
	fS = Fn2829(m)
	a = m.M
	if fS < 0 {
		goto d
	}
	H = 1
	fT = Fn2830(m)
	a = m.M
	if 0 <= fT {
		goto aH
	}
	h = H
	i = 1
	goto a
d:
	eZ = 1
	h = eZ
	i = eZ
	goto a
aH:
	aa = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = fU
	fV = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = fV
	fW = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = fW
	fX = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = fX
	fY = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = fY
	fZ = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = fZ
	ab = Fn2831(m, c+48, 6)
	a = m.M
	if ab == 0 {
		h = H
		i = 7
		goto a
	}
	bh = 0
	co = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[36])))
	f1 = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[59])))
	f2 = m.Env.PyDict_SetItem(m, f0, f1, ab)
	a = m.M
	if bh <= f2 {
		goto aI
	}
	ak = ab
	al = 7
	am = bh
f:
	eQ = 0
	b = ak
	d = al
	e = eQ
	f = am
	g = eQ
b:
	eR = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < eR {
		goto r
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = eS
	if eS != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
r:
	if e == 0 {
		aA = d
		aB = f
		aC = g
		goto i
	}
	V = d
	W = e
	X = f
	Y = g
h:
	eT = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < eT {
		aA = V
		aB = X
		aC = Y
		goto i
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = eU
	if eU != 0 {
		aA = V
		aB = X
		aC = Y
		goto i
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	aA = V
	aB = X
	aC = Y
i:
	if aC == 0 {
		aD = aA
		aE = aB
		goto j
	}
	J = aA
	K = aB
	L = aC
g:
	eV = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < eV {
		aD = J
		aE = K
		goto j
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = eW
	if eW != 0 {
		aD = J
		aE = K
		goto j
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	aD = J
	aE = K
j:
	if aE == 0 {
		h = H
		i = aD
		goto a
	}
	aT = aD
	aU = aE
aJ:
	eX = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < eX {
		h = H
		i = aT
		goto a
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = eY
	if eY != 0 {
		h = H
		i = aT
		goto a
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	h = H
	i = aT
	goto a
aI:
	cp = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cp {
		goto s
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cq
	if cq != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
s:
	cr = m.G1
	jb = *(*int64)(unsafe.Add(a, uint32(cr)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = jb
	f3 = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[61])))
	w = Fn2832(m, f3, c+48, 2)
	a = m.M
	if w == 0 {
		h = H
		i = 10
		goto a
	}
	cs = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[62])))
	aO = 10
	cu = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[60])))
	ac = Fn2833(m, w, cu)
	a = m.M
	if ac == 0 {
		ak = w
		al = aO
		am = bh
		goto f
	}
	cv = 0
	f4 = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[36])))
	f6 = m.Env.PyDict_SetItem(m, f5, cu, ac)
	a = m.M
	if !(cv <= f6) {
		b = w
		d = aO
		e = ac
		f = cv
		g = 0
		goto b
	}
	cw = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cw {
		goto t
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cx
	if cx != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
t:
	ad = Fn2833(m, w, ct)
	a = m.M
	if ad == 0 {
		T = w
		U = aO
		goto e
	}
	cy = 0
	f7 = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[36])))
	f9 = m.Env.PyDict_SetItem(m, f8, ct, ad)
	a = m.M
	if cy <= f9 {
		goto aK
	}
	b = w
	d = aO
	e = ad
	f = cy
	g = 0
	goto b
e:
	ak = T
	al = U
	am = 0
	goto f
aK:
	cz = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cz {
		goto u
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cA
	if cA != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
u:
	cB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cB {
		goto v
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cC
	if cC != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
v:
	bi = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ga
	gb = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = gb
	gc = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[63])))
	x = Fn2832(m, gc, c+48, 2)
	a = m.M
	if x == 0 {
		h = H
		i = 12
		goto a
	}
	cD = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[58])))
	aP = 12
	cF = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[57])))
	ae = Fn2833(m, x, cF)
	a = m.M
	if ae == 0 {
		T = x
		U = aP
		goto e
	}
	cG = 0
	gd = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[36])))
	gf = m.Env.PyDict_SetItem(m, ge, cF, ae)
	a = m.M
	if !(cG <= gf) {
		b = x
		d = aP
		e = ae
		f = cG
		g = 0
		goto b
	}
	cH = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cH {
		goto w
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cI
	if cI != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
w:
	af = Fn2833(m, x, cE)
	a = m.M
	if af == 0 {
		T = x
		U = aP
		goto e
	}
	cJ = 0
	gg = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[36])))
	gi = m.Env.PyDict_SetItem(m, gh, cE, af)
	a = m.M
	if !(cJ <= gi) {
		b = x
		d = aP
		e = af
		f = cJ
		g = 0
		goto b
	}
	cK = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cK {
		goto x
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cL
	if cL != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
x:
	cM = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cM {
		goto y
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cN
	if cN != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
y:
	cO = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = gj
	gk = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[65])))
	O = Fn2832(m, gk, c+48, 1)
	a = m.M
	if O == 0 {
		h = 1
		i = 13
		goto a
	}
	cP = 13
	gl = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[64])))
	ag = Fn2833(m, O, cQ)
	a = m.M
	if ag == 0 {
		T = O
		U = cP
		goto e
	}
	cR = 0
	gm = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[36])))
	gp = m.Env.PyDict_SetItem(m, gn, cQ, ag)
	a = m.M
	if !(cR <= gp) {
		b = O
		d = cP
		e = ag
		f = cR
		g = 0
		goto b
	}
	cS = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cS {
		goto z
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cT
	if cT != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
z:
	cU = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cU {
		goto A
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cV
	if cV != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
A:
	cW = 0
	bj = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[39])))
	cX = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[53])))
	gr = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[66])))
	j = Fn2834(m, cW, gq, cX, cX, gr)
	a = m.M
	if j == 0 {
		h = 1
		i = 16
		goto a
	}
	aQ = 17
	aq = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[67])))
	gt = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[66])))
	gu = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[36])))
	gv = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[68])))
	v = Fn2835(m, aq+746944, gs, gt, gu, gv)
	a = m.M
	if v == 0 {
		ak = j
		al = aQ
		am = cW
		goto f
	}
	gw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, v)
	a = m.M
	bk = 0
	gx = m.G1
	gy = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[69])))
	cY = m.Env.PyObject_CallObject(m, gy, bk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+56)) = cY
	if cY == 0 {
		b = j
		d = aQ
		e = v
		f = bk
		g = 0
		goto b
	}
	gz = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[64])))
	cZ = Fn2836(m, gA)
	a = m.M
	if cZ == 0 {
		b = j
		d = aQ
		e = v
		f = bk
		g = 0
		goto b
	}
	gB = *(*int32)(unsafe.Add(a, uint32(v)+56))
	*(*int32)(unsafe.Add(a, uint32(gB)+8)) = cZ
	gC = m.G2
	*(*int32)(unsafe.Add(a, uint32(v)+72)) = gC + 1439
	gD = *(*int32)(unsafe.Add(a, uint32(j)+4))
	gE = m.G9
	gF = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[70])))
	if gD != gE {
		goto aL
	}
	gG = m.Env.PyDict_SetItem(m, j, c0, v)
	a = m.M
	c1 = gG
aM:
	c2 = 0
	if c2 <= c1 {
		goto aN
	}
	b = j
	d = aQ
	e = v
	f = c2
	g = 0
	goto b
aL:
	gH = m.Env.PyObject_SetItem(m, j, c0, v)
	a = m.M
	c1 = gH
	goto aM
aN:
	c3 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < c3 {
		goto B
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = c4
	if c4 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
B:
	c5 = 41
	ar = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[71])))
	gJ = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[66])))
	gK = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[36])))
	gL = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[72])))
	z = Fn2835(m, ar+746960, gI, gJ, gK, gL)
	a = m.M
	if z == 0 {
		T = j
		U = c5
		goto e
	}
	gM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, z)
	a = m.M
	gN = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(z)+64)) = bl
	c6 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < c6 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = c6 + 1
aO:
	gO = *(*int32)(unsafe.Add(a, uint32(j)+4))
	gP = m.G9
	gQ = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[74])))
	if gO != gP {
		goto aP
	}
	gR = m.Env.PyDict_SetItem(m, j, c7, z)
	a = m.M
	c8 = gR
aQ:
	c9 = 0
	if c9 <= c8 {
		goto aR
	}
	b = j
	d = c5
	e = z
	f = c9
	g = 0
	goto b
aP:
	gS = m.Env.PyObject_SetItem(m, j, c7, z)
	a = m.M
	c8 = gS
	goto aQ
aR:
	da = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < da {
		goto C
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = db
	if db != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
C:
	dc = 56
	as = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[75])))
	gU = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[66])))
	gV = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[36])))
	gW = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[76])))
	A = Fn2835(m, as+746976, gT, gU, gV, gW)
	a = m.M
	if A == 0 {
		T = j
		U = dc
		goto e
	}
	gX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, A)
	a = m.M
	gY = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(A)+64)) = bm
	dd = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < dd {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = dd + 1
aS:
	gZ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	g0 = m.G9
	g1 = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[77])))
	if gZ != g0 {
		goto aT
	}
	g2 = m.Env.PyDict_SetItem(m, j, de, A)
	a = m.M
	df = g2
aU:
	dg = 0
	if dg <= df {
		goto aV
	}
	b = j
	d = dc
	e = A
	f = dg
	g = 0
	goto b
aT:
	g3 = m.Env.PyObject_SetItem(m, j, de, A)
	a = m.M
	df = g3
	goto aU
aV:
	dh = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dh {
		goto D
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = di
	if di != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
D:
	dj = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[39])))
	g5 = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[53])))
	dk = 16
	g6 = m.G8
	P = Fn2838(m, g6, g5, g4, j)
	a = m.M
	if P == 0 {
		T = j
		U = dk
		goto e
	}
	g7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, P)
	a = m.M
	dl = 0
	dm = m.G1
	g8 = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[36])))
	g9 = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[53])))
	ha = m.Env.PyDict_SetItem(m, g8, g9, P)
	a = m.M
	if !(dl <= ha) {
		b = j
		d = dk
		e = P
		f = dl
		g = 0
		goto b
	}
	dn = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dn {
		goto E
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = do
	if do != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
E:
	dp = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dp {
		goto F
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dq
	if dq != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
F:
	hb = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[53])))
	ah = Fn2836(m, hc)
	a = m.M
	if ah == 0 {
		h = 1
		i = 67
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ah
	bn = 0
	dr = 67
	o = m.Env.PyTuple_FromArray(m, c+48, int32(1))
	a = m.M
	if o == bn {
		ak = ah
		al = dr
		am = bn
		goto f
	}
	ds = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ds {
		goto G
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dt
	if dt != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
G:
	du = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < du {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = du + 1
aW:
	p = Fn2839(m, o)
	a = m.M
	if p == 0 {
		b = o
		d = dr
		e = o
		f = bn
		g = 0
		goto b
	}
	dv = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dv {
		goto H
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dw
	if dw != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
H:
	s = Fn2840(m, p)
	a = m.M
	if s == 0 {
		V = 67
		W = o
		X = 0
		Y = p
		goto h
	}
	aR = 67
	dx = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[54])))
	hd = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[66])))
	l = Fn2834(m, s, p, dy, dy, hd)
	a = m.M
	if l == 0 {
		b = s
		d = aR
		e = o
		f = 0
		g = p
		goto b
	}
	if p == o {
		goto aX
	}
	he = m.G1
	hf = m.Env.PyDict_SetItemString(m, l, he+89379, o)
	a = m.M
	if hf < 0 {
		b = s
		d = aR
		e = o
		f = l
		g = p
		goto b
	}
aX:
	dz = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dz {
		goto I
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dA
	if dA != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
I:
	at = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[78])))
	hh = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[66])))
	hi = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[36])))
	hj = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[79])))
	B = Fn2835(m, at+746992, hg, hh, hi, hj)
	a = m.M
	if B == 0 {
		b = s
		d = 68
		e = 0
		f = l
		g = p
		goto b
	}
	hk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, B)
	a = m.M
	hl = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(B)+64)) = bo
	dB = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < dB {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = dB + 1
aY:
	hm = *(*int32)(unsafe.Add(a, uint32(l)+4))
	hn = m.G9
	ho = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[74])))
	if hm != hn {
		goto aZ
	}
	hp = m.Env.PyDict_SetItem(m, l, dC, B)
	a = m.M
	dD = hp
a0:
	if 0 <= dD {
		goto a1
	}
	b = s
	d = 68
	e = B
	f = l
	g = p
	goto b
aZ:
	hq = m.Env.PyObject_SetItem(m, l, dC, B)
	a = m.M
	dD = hq
	goto a0
a1:
	dE = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dE {
		goto J
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dF
	if dF != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
J:
	au = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[81])))
	hs = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[66])))
	ht = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[36])))
	hu = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[82])))
	C = Fn2835(m, au+747008, hr, hs, ht, hu)
	a = m.M
	if C == 0 {
		b = s
		d = 71
		e = 0
		f = l
		g = p
		goto b
	}
	hv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, C)
	a = m.M
	hw = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(C)+64)) = bp
	dG = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < dG {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = dG + 1
a2:
	hx = *(*int32)(unsafe.Add(a, uint32(l)+4))
	hy = m.G9
	hz = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[77])))
	if hx != hy {
		goto a3
	}
	hA = m.Env.PyDict_SetItem(m, l, dH, C)
	a = m.M
	dI = hA
a4:
	if 0 <= dI {
		goto a5
	}
	b = s
	d = 71
	e = C
	f = l
	g = p
	goto b
a3:
	hB = m.Env.PyObject_SetItem(m, l, dH, C)
	a = m.M
	dI = hB
	goto a4
a5:
	dJ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dJ {
		goto K
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dK
	if dK != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
K:
	hC = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[54])))
	Q = Fn2838(m, s, hD, p, l)
	a = m.M
	if Q == 0 {
		b = s
		d = aR
		e = 0
		f = l
		g = p
		goto b
	}
	hE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Q)
	a = m.M
	dL = m.G1
	hF = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[36])))
	hG = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[54])))
	hH = m.Env.PyDict_SetItem(m, hF, hG, Q)
	a = m.M
	if hH < 0 {
		b = s
		d = aR
		e = Q
		f = l
		g = p
		goto b
	}
	dM = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dM {
		goto L
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dN
	if dN != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
L:
	dO = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dO {
		goto M
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dP
	if dP != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
M:
	dQ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dQ {
		goto N
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dR
	if dR != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
N:
	dS = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dS {
		goto O
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dT
	if dT != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
O:
	dU = 0
	bq = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[39])))
	dV = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[55])))
	hJ = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[66])))
	k = Fn2834(m, dU, hI, dV, dV, hJ)
	a = m.M
	if k == 0 {
		h = 1
		i = 75
		goto a
	}
	av = m.G1
	hK = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[83])))
	hL = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[66])))
	hM = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[36])))
	hN = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[84])))
	I = Fn2835(m, av+747024, hK, hL, hM, hN)
	a = m.M
	if I == 0 {
		J = 77
		K = dU
		L = k
		goto g
	}
	hO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, I)
	a = m.M
	hP = *(*int32)(unsafe.Add(a, uint32(k)+4))
	hQ = m.G9
	hR = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[70])))
	if hP != hQ {
		goto a6
	}
	hS = m.Env.PyDict_SetItem(m, k, dW, I)
	a = m.M
	dX = hS
a7:
	dY = 0
	if dY <= dX {
		goto a8
	}
	b = I
	d = 77
	e = 0
	f = dY
	g = k
	goto b
a6:
	hT = m.Env.PyObject_SetItem(m, k, dW, I)
	a = m.M
	dX = hT
	goto a7
a8:
	dZ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dZ {
		goto P
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = d0
	if d0 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
P:
	aw = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[85])))
	hV = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[66])))
	hW = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[36])))
	hX = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[86])))
	D = Fn2835(m, aw+747040, hU, hV, hW, hX)
	a = m.M
	if D == 0 {
		J = 95
		K = 0
		L = k
		goto g
	}
	hY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, D)
	a = m.M
	hZ = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(D)+64)) = br
	d1 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < d1 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = d1 + 1
a9:
	h0 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	h1 = m.G9
	h2 = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[74])))
	if h0 != h1 {
		goto ba
	}
	h3 = m.Env.PyDict_SetItem(m, k, d2, D)
	a = m.M
	d3 = h3
bb:
	d4 = 0
	if d4 <= d3 {
		goto bc
	}
	b = D
	d = 95
	e = 0
	f = d4
	g = k
	goto b
ba:
	h4 = m.Env.PyObject_SetItem(m, k, d2, D)
	a = m.M
	d3 = h4
	goto bb
bc:
	d5 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < d5 {
		goto Q
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = d6
	if d6 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
Q:
	ax = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[87])))
	h6 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[66])))
	h7 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[36])))
	h8 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[88])))
	E = Fn2835(m, ax+747056, h5, h6, h7, h8)
	a = m.M
	if E == 0 {
		J = 110
		K = 0
		L = k
		goto g
	}
	h9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, E)
	a = m.M
	ia = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(E)+64)) = bs
	d7 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < d7 {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = d7 + 1
bd:
	ib = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ic = m.G9
	id = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[89])))
	if ib != ic {
		goto be
	}
	ie = m.Env.PyDict_SetItem(m, k, d8, E)
	a = m.M
	d9 = ie
bf:
	ea = 0
	if ea <= d9 {
		goto bg
	}
	b = E
	d = 110
	e = 0
	f = ea
	g = k
	goto b
be:
	ig = m.Env.PyObject_SetItem(m, k, d8, E)
	a = m.M
	d9 = ig
	goto bf
bg:
	eb = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eb {
		goto R
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ec
	if ec != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
R:
	ed = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[39])))
	ii = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[55])))
	ij = m.G8
	R = Fn2838(m, ij, ii, ih, k)
	a = m.M
	if R == 0 {
		J = 75
		K = 0
		L = k
		goto g
	}
	ik = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, R)
	a = m.M
	ee = 0
	ef = m.G1
	il = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[36])))
	im = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[55])))
	in = m.Env.PyDict_SetItem(m, il, im, R)
	a = m.M
	if !(ee <= in) {
		b = R
		d = 75
		e = 0
		f = ee
		g = k
		goto b
	}
	eg = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < eg {
		goto S
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = eh
	if eh != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
S:
	ei = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ei {
		goto T
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ej
	if ej != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
T:
	io = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[55])))
	ai = Fn2836(m, ip)
	a = m.M
	if ai == 0 {
		h = 1
		i = 122
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ai
	q = m.Env.PyTuple_FromArray(m, c+48, int32(1))
	a = m.M
	if q == 0 {
		J = 122
		K = 0
		L = ai
		goto g
	}
	ek = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ek {
		goto U
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = el
	if el != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
U:
	em = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < em {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = em + 1
bh:
	aS = 122
	r = Fn2839(m, q)
	a = m.M
	if r == 0 {
		en = 0
		b = q
		d = aS
		e = en
		f = en
		g = q
		goto b
	}
	eo = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eo {
		goto V
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ep
	if ep != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
V:
	t = Fn2840(m, r)
	a = m.M
	if t == 0 {
		ak = q
		al = aS
		am = r
		goto f
	}
	eq = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[56])))
	iq = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[66])))
	n = Fn2834(m, t, r, er, er, iq)
	a = m.M
	if n == 0 {
		b = q
		d = aS
		e = 0
		f = r
		g = t
		goto b
	}
	if r == q {
		goto bi
	}
	ir = m.G1
	is = m.Env.PyDict_SetItemString(m, n, ir+89379, q)
	a = m.M
	if is < 0 {
		b = q
		d = aS
		e = n
		f = r
		g = t
		goto b
	}
bi:
	es = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < es {
		goto W
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = et
	if et != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
W:
	ay = m.G1
	it = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[90])))
	iu = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[66])))
	iv = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[36])))
	iw = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[91])))
	F = Fn2835(m, ay+747072, it, iu, iv, iw)
	a = m.M
	if F == 0 {
		V = 123
		W = n
		X = r
		Y = t
		goto h
	}
	ix = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, F)
	a = m.M
	iy = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(F)+64)) = bt
	eu = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < eu {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = eu + 1
bj:
	iz = *(*int32)(unsafe.Add(a, uint32(n)+4))
	iA = m.G9
	iB = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[74])))
	if iz != iA {
		goto bk
	}
	iC = m.Env.PyDict_SetItem(m, n, ev, F)
	a = m.M
	ew = iC
bl:
	if 0 <= ew {
		goto bm
	}
	b = F
	d = 123
	e = n
	f = r
	g = t
	goto b
bk:
	iD = m.Env.PyObject_SetItem(m, n, ev, F)
	a = m.M
	ew = iD
	goto bl
bm:
	ex = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ex {
		goto X
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ey
	if ey != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
X:
	az = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[92])))
	iF = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[66])))
	iG = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[36])))
	iH = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[93])))
	G = Fn2835(m, az+747088, iE, iF, iG, iH)
	a = m.M
	if G == 0 {
		V = 126
		W = n
		X = r
		Y = t
		goto h
	}
	iI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, G)
	a = m.M
	iJ = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(G)+64)) = bu
	ez = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < ez {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = ez + 1
bn:
	iK = *(*int32)(unsafe.Add(a, uint32(n)+4))
	iL = m.G9
	iM = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[89])))
	if iK != iL {
		goto bo
	}
	iN = m.Env.PyDict_SetItem(m, n, eA, G)
	a = m.M
	eB = iN
bp:
	if 0 <= eB {
		goto bq
	}
	b = G
	d = 126
	e = n
	f = r
	g = t
	goto b
bo:
	iO = m.Env.PyObject_SetItem(m, n, eA, G)
	a = m.M
	eB = iO
	goto bp
bq:
	eC = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eC {
		goto Y
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eD
	if eD != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
Y:
	iP = m.G1
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[56])))
	S = Fn2838(m, t, iQ, r, n)
	a = m.M
	if S == 0 {
		V = 122
		W = n
		X = r
		Y = t
		goto h
	}
	iR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, S)
	a = m.M
	eE = m.G1
	iS = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[36])))
	iT = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[56])))
	iU = m.Env.PyDict_SetItem(m, iS, iT, S)
	a = m.M
	if !(0 <= iU) {
		b = S
		d = 122
		e = n
		f = r
		g = t
		goto b
	}
	eF = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eF {
		goto Z
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eG
	if eG != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
Z:
	eH = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eH {
		goto aa
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eI
	if eI != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aa:
	eJ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eJ {
		goto ab
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eK
	if eK != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ab:
	eL = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eL {
		goto ac
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eM
	if eM != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ac:
	aj = m.Env.PyDict_New(m)
	a = m.M
	if aj == 0 {
		goto d
	}
	eN = m.G1
	iV = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[36])))
	iW = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[94])))
	iX = m.Env.PyDict_SetItem(m, iV, iW, aj)
	a = m.M
	if !(0 <= iX) {
		aT = 1
		aU = aj
		goto aJ
	}
	eO = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < eO {
		goto c
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = eP
	if eP != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	goto c
ah:
	i5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if i5 != 0 {
		goto c
	}
	i6 = m.G1
	i7 = m.G3
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	m.Env.PyErr_SetString(m, i8, i6+41480)
	a = m.M
	goto c
aj:
	e8 = 0
	goto ak
}
func Fn3281(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	if 1073741823 < a {
	} else {
		*(*int32)(unsafe.Add(b, uint32(l0))) = a + 1
	}
	return l0
}
func Fn4969(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cB, gy, b, gz, bC, bD, cC, gA, gB, O, a8, gC, gD, gE, a9, cD int32
	var i, cE, cF, gF, bE, gG, am, cG, ba, gH, gI, gJ, cH, cI, cJ, gK int32
	var gL, gM, cK, u, gN, cL, gO, cM, gP, gQ, n, bb, cN, cO, bF, an int32
	var gR, gS, gT, gU, aa, cP, gV, gW, bG, bH, cQ, cR, cS, cT, ab, cU int32
	var P, cV, gX, Q, cW, c, cX, cY, cZ, c0, c1, c2, c3, c4, bI, c5 int32
	var c6, c7, bJ, c8, c9, da, gY, bK, gZ, ao, db, dc, g0, g1, g2, dd int32
	var v, g3, de, g4, df, g5, g6, w, dg, dh, g7, g8, bL, bM, di, dj int32
	var dk, dl, dm, ac, ap, dn, do, o, dp, dq, dr, ds, bc, g9, ha, hb int32
	var hc, dt, du, dv, dw, dx, hd, dy, he, dz, hf, hg, bN, hh, hi, hj int32
	var hk, bO, hl, dA, dB, hm, bP, hn, bQ, bd, dC, ho, dD, dE, hp, bR int32
	var hq, aq, dF, dG, hr, hs, ht, dH, R, dI, dJ, dK, dL, hu, bS, hv int32
	var ar, dM, dN, hw, hx, hy, dO, p, hz, dP, hA, dQ, hB, hC, ad, hD int32
	var hE, bT, bU, dR, dS, dT, dU, ae, dV, as, dW, dX, dY, dZ, d0, d1 int32
	var d2, d3, d4, hF, hG, E, hH, d5, hI, d6, hJ, hK, x, d7, d8, hL int32
	var hM, bV, bW, d9, ea, eb, ec, ed, bX, at, ee, q, ef, eg, eh, hN int32
	var hO, hP, hQ, ei, ej, ek, el, em, en, hR, hS, F, hT, eo, hU, ep int32
	var hV, hW, y, eq, er, hX, hY, bY, bZ, es, et, eu, ev, ew, b0, au int32
	var ex, r, ey, ez, hZ, h0, h1, h2, eA, eB, eC, eD, eE, h3, eF, b1 int32
	var h4, eG, h5, h6, S, h7, eH, h8, h9, eI, ia, ib, ic, id, af, eJ int32
	var eK, eL, eM, ie, eN, ig, eO, ih, ii, g, eP, ij, ik, eQ, eR, eS int32
	var be, il, eT, eU, im, bf, b2, bg, bh, eV, d, bi, av, b3, eW, G int32
	var z, A, in, io, eX, ip, b4, eY, b5, eZ, e0, b6, b7, e1, e2, iq int32
	var ir, is, e3, e4, f, bj, it, e, e5, h, e6, e7, iu, iv, b8, bk int32
	var iw, ix, ag, e8, e9, fa, fb, j, fc, fd, iy, iz, fe, ff, b9, iA int32
	var iB, ah, fg, fh, fi, fj, ai, ca, cb, iC, iD, B, aw, iE, iF, ax int32
	var ay, fk, fl, cc, cd, fm, fn, T, az, bl, bm, fo, fp, fq, fr, fs int32
	var ft, fu, fv, fw, fx, fy, fz, fA, fB, fC, fD, fE, fF, fG, fH, fI int32
	var iG, iH, iI, iJ, fJ, fK, fL, fM, aj, ak, iK, iL, C, iM, fN, ce int32
	var iN, fO, iO, iP, al, fP, iQ, iR, cf, cg, fQ, fR, fS, fT, ch, aA int32
	var fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4, ci, aB, aC, aD, f5 int32
	var f6, f7, f8, f9, ga, gb, s, H, I, J, K, L, N, gc, gd, cj int32
	var ck, ge, k, l, cl, cm, cn, co, aE, cp, cq, cr, gf, gg, aF, aG int32
	var aH, aI, aJ, aK, aL, gh, gi, aM, aN, aO, aP, aQ, aR, aS, aT, aU int32
	var aV, aW, aX, gj, gk, aY, aZ, a0, a1, a2, bn, bo, bp, bq, br, bs int32
	var gl, gm, gn, U, V, W, X, Y, gp, cs, ct, cu, cv, cw, bt, bu int32
	var bv, bw, bx, gq, gr, a3, a4, a5, Z, gs, gt, by, cx, cy, iS, cz int32
	var cA, bz, bA, gu, t, D, bB, gv, gw, gx, a6, a7 int32
	var iT int64
	_, _, _ = gE, gJ, iJ
	cB = 0
	gy = m.G0
	b = gy - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cB
	gz = m.G1
	iT = *(*int64)(unsafe.Add(a, uint32(gz)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = iT
	if l3 == cB {
		goto y
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bC < 0 {
		goto d
	}
	if bC == 0 {
		goto y
	}
	switch l2 {
	case 0:
		goto z
	case 1:
		goto aJ
	default:
	}
aK:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	ba = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ba + 42077
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ba + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ba + 107899
	gH = m.G16
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	gJ = m.Env.PyErr_Format(m, gI, ba+107279, b+16)
	a = m.M
d:
	gx = m.G1
	Fn4659(m, gx+42050, 348, gx+1823)
	a = m.M
	a6 = b
	a7 = 0
g:
	m.G0 = a6 + 96
	return a7
e:
	bB = *(*int32)(unsafe.Add(a, uint32(t)+76))
	if bB == 0 {
		a6 = t
		a7 = D
		goto g
	}
	gv = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < gv {
		a6 = t
		a7 = D
		goto g
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = gw
	if gw != 0 {
		a6 = t
		a7 = D
		goto g
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
	a6 = t
	a7 = D
	goto g
A:
	if 1073741823 < cA {
		t = bz
		D = bA
		goto e
	}
	gu = cA + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = gu
	if gu != 0 {
		t = bz
		D = bA
		goto e
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
	t = bz
	D = bA
	goto e
k:
	iS = *(*int32)(unsafe.Add(a, uint32(by)))
	cz = by
	cA = iS
	bz = cx
	bA = cy
	goto A
h:
	if Z == 0 {
		goto l
	}
	gs = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < gs {
		goto l
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = gt
	if gt != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
l:
	if a3 == 0 {
		t = a4
		D = a5
		goto e
	}
	by = a3
	cx = a4
	cy = a5
	goto k
B:
	gq = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < gq {
		a3 = bt
		a4 = bu
		a5 = bv
		Z = bx
		goto h
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = gr
	if gr != 0 {
		a3 = bt
		a4 = bu
		a5 = bv
		Z = bx
		goto h
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
	a3 = bt
	a4 = bu
	a5 = bv
	Z = bx
	goto h
C:
	if cv == 0 {
		a3 = cs
		a4 = ct
		a5 = cu
		Z = cw
		goto h
	}
	bt = cs
	bu = ct
	bv = cu
	bw = cv
	bx = cw
	goto B
c:
	gp = m.G1
	Fn4659(m, gp+42050, W, gp+1823)
	a = m.M
	cs = U
	ct = V
	cu = 0
	cv = X
	cw = Y
	goto C
D:
	gn = 0
	U = i
	V = b
	W = 350
	X = gn
	Y = gn
	goto c
m:
	gN = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[96])))
	gO = *(*int32)(unsafe.Add(a, uint32(u)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(gO)+72))
	if cM == 0 {
		goto aL
	}
	gP = m.T0[cM].(func(*base.Module, int32, int32) int32)(m, u, cL)
	a = m.M
	n = gP
aM:
	if n != 0 {
		goto aN
	}
	bb = 0
	aF = i
	aG = bb
	aH = u
	aI = bb
	aJ = 350
	aK = bb
	aL = bb
E:
	gh = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < gh {
		aM = aF
		aN = aG
		aO = aI
		aP = aJ
		aQ = aK
		aR = aL
		goto n
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = gi
	if gi != 0 {
		aM = aF
		aN = aG
		aO = aI
		aP = aJ
		aQ = aK
		aR = aL
		goto n
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	aM = aF
	aN = aG
	aO = aI
	aP = aJ
	aQ = aK
	aR = aL
n:
	if aO == 0 {
		aY = aM
		aZ = aN
		a0 = aP
		a1 = aQ
		a2 = aR
		goto o
	}
	aS = aM
	aT = aN
	aU = aO
	aV = aP
	aW = aQ
	aX = aR
F:
	gj = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < gj {
		aY = aS
		aZ = aT
		a0 = aV
		a1 = aW
		a2 = aX
		goto o
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = gk
	if gk != 0 {
		aY = aS
		aZ = aT
		a0 = aV
		a1 = aW
		a2 = aX
		goto o
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	aY = aS
	aZ = aT
	a0 = aV
	a1 = aW
	a2 = aX
o:
	if aZ == 0 {
		U = aY
		V = b
		W = a0
		X = a1
		Y = a2
		goto c
	}
	bn = aY
	bo = aZ
	bp = b
	bq = a0
	br = a1
	bs = a2
aO:
	gl = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < gl {
		U = bn
		V = bp
		W = bq
		X = br
		Y = bs
		goto c
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = gm
	if gm != 0 {
		U = bn
		V = bp
		W = bq
		X = br
		Y = bs
		goto c
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
	U = bn
	V = bp
	W = bq
	X = br
	Y = bs
	goto c
aP:
	cJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cJ == 0 {
		goto aQ
	}
	gK = m.G20
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	gM = m.Env.PyErr_GivenExceptionMatches(m, cJ, gL)
	a = m.M
	if gM == 0 {
		goto D
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aQ:
	cK = Fn4666(m, bE)
	a = m.M
	if cK == 0 {
		goto D
	}
	u = cK
	goto m
aR:
	if O == 0 {
		goto d
	}
	cH = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cH {
		goto d
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cI
	if cI != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	goto d
p:
	cE = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cE {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = cE + 1
aS:
	cF = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[97])))
	bE = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[98])))
	gG = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	am = m.Env.X_PyDict_GetItem_KnownHash(m, gF, bE, gG)
	a = m.M
	if am == 0 {
		goto aP
	}
	cG = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cG {
		u = am
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = cG + 1
	u = am
	goto m
y:
	if l2 != 1 {
		goto aK
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	cD = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < cD {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = cD + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a9
	i = a9
	goto p
z:
	gA = m.G1
	gB = Fn4926(m, l3, l1+l2<<2, b+80, b+76, l2, bC, gA+42077)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if gB < 0 {
		goto aR
	}
	if l2 != 0 {
		i = O
		goto p
	}
	if O != 0 {
		i = O
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	a8 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a8 + 42077
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a8 + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a8 + 107899
	gC = m.G16
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	gE = m.Env.PyErr_Format(m, gD, a8+107279, b+48)
	a = m.M
	goto d
aJ:
	bD = *(*int32)(unsafe.Add(a, uint32(l1)))
	cC = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < cC {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = cC + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bD
	goto z
aL:
	gQ = m.Env.PyObject_GetAttr(m, u, cL)
	a = m.M
	n = gQ
	goto aM
aN:
	cN = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cN {
		goto G
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cO
	if cO != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
G:
	bF = 0
	an = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[99])))
	gS = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[100])))
	gT = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[97])))
	gU = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[101])))
	aa = Fn4653(m, an+785848, bF, gR, bF, gS, gT, gU)
	a = m.M
	if aa == 0 {
		cP = 0
		aS = i
		aT = bF
		aU = n
		aV = 350
		aW = cP
		aX = cP
		goto F
	}
	gV = *(*int32)(unsafe.Add(a, uint32(n)+4))
	gW = m.G32
	if gV == gW {
		goto aV
	}
	ab = n
	cU = b + 84
	P = 0
	cV = -2147483647
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = P
	gX = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[102])))
	if Q == 0 {
		c5 = aa
		c6 = ab
		c7 = P
		goto aX
	}
	cW = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cW {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = cW + 1
aY:
	c = m.Env.PyObject_Vectorcall(m, ab, cU, cV, Q)
	a = m.M
	if P == 0 {
		goto q
	}
	cX = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cX {
		goto q
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cY
	if cY != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
q:
	cZ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cZ {
		goto H
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = c0
	if c0 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
H:
	c1 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < c1 {
		goto I
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = c2
	if c2 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
I:
	c3 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < c3 {
		goto J
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = c4
	if c4 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
J:
	if c != 0 {
		goto aZ
	}
	bI = 0
	c5 = bI
	c6 = bI
	c7 = bI
aX:
	bJ = 0
	cl = i
	cm = bJ
	cn = c5
	co = c6
	aE = c7
	cp = 350
	cq = bJ
	cr = bJ
a0:
	if aE == 0 {
		goto r
	}
	gf = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < gf {
		goto r
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = gg
	if gg != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
r:
	if cn == 0 {
		aM = cl
		aN = cm
		aO = co
		aP = cp
		aQ = cq
		aR = cr
		goto n
	}
	aF = cl
	aG = cm
	aH = cn
	aI = co
	aJ = cp
	aK = cq
	aL = cr
	goto E
aV:
	bG = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cQ = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < cQ {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = cQ + 1
a1:
	cR = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < cR {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = cR + 1
a2:
	cS = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cS {
		goto K
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cT
	if cT != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
K:
	ab = bG
	cU = b + 80
	P = bH
	cV = 2
	goto aW
aZ:
	c8 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < c8 {
		goto L
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = c9
	if c9 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
L:
	da = m.G1
	gY = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[97])))
	bK = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[98])))
	gZ = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	ao = m.Env.X_PyDict_GetItem_KnownHash(m, gY, bK, gZ)
	a = m.M
	if ao == 0 {
		goto a3
	}
	db = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < db {
		v = ao
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = db + 1
	v = ao
M:
	g3 = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[103])))
	g4 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	df = *(*int32)(unsafe.Add(a, uint32(g4)+72))
	if df == 0 {
		goto a4
	}
	g5 = m.T0[df].(func(*base.Module, int32, int32) int32)(m, v, de)
	a = m.M
	w = g5
a5:
	if w != 0 {
		goto a6
	}
	cj = v
	ck = 351
N:
	ge = 0
	bn = c
	bo = cj
	bp = b
	bq = ck
	br = ge
	bs = ge
	goto aO
a:
	U = c
	V = b
	W = k
	X = l
	Y = 0
	goto c
O:
	k = 351
	l = 0
	goto a
a3:
	dc = m.Env.PyErr_Occurred(m)
	a = m.M
	if dc == 0 {
		goto a7
	}
	g0 = m.G20
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	g2 = m.Env.PyErr_GivenExceptionMatches(m, dc, g1)
	a = m.M
	if g2 == 0 {
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a7:
	dd = Fn4666(m, bK)
	a = m.M
	if dd == 0 {
		goto O
	}
	v = dd
	goto M
a4:
	g6 = m.Env.PyObject_GetAttr(m, v, de)
	a = m.M
	w = g6
	goto a5
a6:
	dg = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dg {
		goto P
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dh
	if dh != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
P:
	g7 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	g8 = m.G32
	if g7 == g8 {
		goto a8
	}
	dm = b + 84
	ac = 0
	ap = w
	dn = -2147483647
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ac
	do = 0
	o = Fn4655(m, ap, dm, dn, do)
	a = m.M
	if ac == do {
		goto s
	}
	dp = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dp {
		goto s
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dq
	if dq != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
s:
	dr = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dr {
		goto Q
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = ds
	if ds != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
Q:
	bc = 0
	if o != 0 {
		goto ba
	}
	k = 351
	l = bc
	goto a
a8:
	bL = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(w)+12))
	di = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < di {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = di + 1
bb:
	dj = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < dj {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = dj + 1
bc:
	dk = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dk {
		goto R
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dl
	if dl != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
R:
	dm = b + 80
	ac = bM
	ap = bL
	dn = 2
	goto a9
ba:
	g9 = m.G26
	if o == g9 {
		goto S
	}
	ha = m.G14
	if o == ha {
		goto S
	}
	hb = m.G5
	if o != hb {
		goto bd
	}
S:
	hc = m.G26
	dv = base.B2i32(o == hc)
be:
	dw = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dw {
		goto T
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dx
	if dx != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
T:
	if dv == 0 {
		goto bf
	}
	hd = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[104])))
	he = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(he)+72))
	if dz == 0 {
		goto bg
	}
	hf = m.T0[dz].(func(*base.Module, int32, int32) int32)(m, c, dy)
	a = m.M
	bN = hf
bh:
	if bN == 0 {
		goto bi
	}
	by = c
	cx = b
	cy = bN
	goto k
b:
	gc = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < gc {
		goto U
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = gd
	if gd != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
U:
	cl = c
	cm = H
	cn = I
	co = 0
	aE = J
	cp = K
	cq = N
	cr = L
	goto a0
V:
	gb = 0
	s = f6
	H = gb
	I = gb
	J = f7
	K = f8
	L = f9
	N = ga
	goto b
f:
	f5 = 0
	f6 = aB
	f7 = f5
	f8 = aC
	f9 = f5
	ga = aD
	goto V
bd:
	dt = 0
	du = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if dt <= du {
		dv = du
		goto be
	}
	aB = o
	aC = 351
	aD = dt
	goto f
bf:
	hh = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[105])))
	hj = m.Env.PyObject_GetOptionalAttr(m, c, hi, b+80)
	a = m.M
	if hj != 0 {
		goto bj
	}
	hk = m.G5
	bO = *(*int32)(unsafe.Add(a, uint32(hk)))
	if 1073741823 < bO {
		dB = bO
		goto bk
	}
	hl = m.G5
	dA = bO + 1
	*(*int32)(unsafe.Add(a, uint32(hl))) = dA
	dB = dA
bk:
	hm = m.G5
	bQ = dB
	bd = hm
bl:
	if 1073741823 < bQ {
		goto W
	}
	dC = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = dC
	if dC != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
W:
	ho = m.G5
	if bd == ho {
		goto bm
	}
	dD = *(*int32)(unsafe.Add(a, uint32(c)))
	if dD <= 1073741823 {
		goto bn
	}
	t = b
	D = c
	goto e
bg:
	hg = m.Env.PyObject_GetAttr(m, c, dy)
	a = m.M
	bN = hg
	goto bh
bi:
	k = 352
	l = bc
	goto a
bj:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bP == 0 {
		k = 353
		l = bc
		goto a
	}
	hn = *(*int32)(unsafe.Add(a, uint32(bP)))
	bQ = hn
	bd = bP
	goto bl
X:
	*(*int32)(unsafe.Add(a, uint32(c))) = ci
	cz = c
	cA = ci
	bz = b
	bA = c
	goto A
bm:
	dE = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[97])))
	bR = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[106])))
	hq = *(*int32)(unsafe.Add(a, uint32(bR)+12))
	aq = m.Env.X_PyDict_GetItem_KnownHash(m, hp, bR, hq)
	a = m.M
	if aq == 0 {
		goto bo
	}
	dF = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dF {
		R = aq
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = dF + 1
	R = aq
Y:
	dI = m.Env.PyObject_IsInstance(m, c, R)
	a = m.M
	if dI != -1 {
		goto bp
	}
	aB = R
	aC = 355
	aD = 0
	goto f
bn:
	ci = dD + 1
	goto X
Z:
	k = 355
	l = bc
	goto a
bo:
	dG = m.Env.PyErr_Occurred(m)
	a = m.M
	if dG == 0 {
		goto bq
	}
	hr = m.G20
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	ht = m.Env.PyErr_GivenExceptionMatches(m, dG, hs)
	a = m.M
	if ht == 0 {
		goto Z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bq:
	dH = Fn4666(m, bR)
	a = m.M
	if dH == 0 {
		goto Z
	}
	R = dH
	goto Y
bp:
	dJ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dJ {
		goto aa
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dK
	if dK != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aa:
	if dI == 0 {
		goto br
	}
	dL = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[97])))
	bS = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[107])))
	hv = *(*int32)(unsafe.Add(a, uint32(bS)+12))
	ar = m.Env.X_PyDict_GetItem_KnownHash(m, hu, bS, hv)
	a = m.M
	if ar == 0 {
		goto bs
	}
	dM = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dM {
		p = ar
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = dM + 1
	p = ar
ab:
	hz = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[108])))
	hA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dQ = *(*int32)(unsafe.Add(a, uint32(hA)+72))
	if dQ == 0 {
		goto bt
	}
	hB = m.T0[dQ].(func(*base.Module, int32, int32) int32)(m, c, dP)
	a = m.M
	ad = hB
bu:
	if ad != 0 {
		goto bv
	}
	f1 = 0
	f2 = p
	f3 = 356
bw:
	f4 = 0
	aS = c
	aT = f1
	aU = f2
	aV = f3
	aW = f4
	aX = f4
	goto F
t:
	k = 356
	l = 0
	goto a
br:
	hF = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[98])))
	E = Fn4654(m, hG)
	a = m.M
	if E != 0 {
		goto bx
	}
	k = 357
	l = 0
	goto a
bs:
	dN = m.Env.PyErr_Occurred(m)
	a = m.M
	if dN == 0 {
		goto by
	}
	hw = m.G20
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	hy = m.Env.PyErr_GivenExceptionMatches(m, dN, hx)
	a = m.M
	if hy == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
by:
	dO = Fn4666(m, bS)
	a = m.M
	if dO == 0 {
		goto t
	}
	p = dO
	goto ab
bt:
	hC = m.Env.PyObject_GetAttr(m, c, dP)
	a = m.M
	ad = hC
	goto bu
bv:
	hD = *(*int32)(unsafe.Add(a, uint32(p)+4))
	hE = m.G32
	if hD == hE {
		goto bz
	}
	ae = 0
	dV = b + 84
	as = p
	dW = -2147483647
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ae
	dX = 0
	dY = Fn4655(m, as, dV, dW, dX)
	a = m.M
	if ae == dX {
		goto u
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dZ {
		goto u
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = d0
	if d0 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
u:
	d1 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < d1 {
		goto ac
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = d2
	if d2 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ac:
	d3 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < d3 {
		goto ad
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = d4
	if d4 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
ad:
	if dY == 0 {
		goto t
	}
	by = c
	cx = b
	cy = dY
	goto k
bz:
	bT = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(p)+12))
	dR = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < dR {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = dR + 1
bB:
	dS = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < dS {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = dS + 1
bC:
	dT = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dT {
		goto ae
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dU
	if dU != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ae:
	ae = bU
	dV = b + 80
	as = bT
	dW = 2
	goto bA
bx:
	hH = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[109])))
	hI = *(*int32)(unsafe.Add(a, uint32(E)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(hI)+72))
	if d6 == 0 {
		goto bD
	}
	hJ = m.T0[d6].(func(*base.Module, int32, int32) int32)(m, E, d5)
	a = m.M
	x = hJ
bE:
	if x != 0 {
		goto bF
	}
	cj = E
	ck = 357
	goto N
bD:
	hK = m.Env.PyObject_GetAttr(m, E, d5)
	a = m.M
	x = hK
	goto bE
bF:
	d7 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < d7 {
		goto af
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = d8
	if d8 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
af:
	hL = *(*int32)(unsafe.Add(a, uint32(x)+4))
	hM = m.G32
	if hL == hM {
		goto bG
	}
	ed = b + 84
	bX = 0
	at = x
	ee = -2147483647
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bX
	q = Fn4655(m, at, ed, ee, 0)
	a = m.M
	Fn4616(m, bX)
	a = m.M
	ef = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ef {
		goto ag
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = eg
	if eg != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
ag:
	eh = 0
	if q != 0 {
		goto bI
	}
	k = 357
	l = eh
	goto a
bG:
	bV = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(x)+12))
	d9 = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < d9 {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = d9 + 1
bJ:
	ea = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < ea {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = ea + 1
bK:
	eb = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eb {
		goto ah
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ec
	if ec != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ah:
	ed = b + 80
	bX = bW
	at = bV
	ee = 2
	goto bH
bI:
	hN = m.G26
	if q == hN {
		goto ai
	}
	hO = m.G14
	if q == hO {
		goto ai
	}
	hP = m.G5
	if q != hP {
		goto bL
	}
ai:
	hQ = m.G26
	ek = base.B2i32(q == hQ)
bM:
	el = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < el {
		goto aj
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = em
	if em != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aj:
	if ek == 0 {
		goto bN
	}
	en = *(*int32)(unsafe.Add(a, uint32(c)))
	if en <= 1073741823 {
		goto bO
	}
	t = b
	D = c
	goto e
bL:
	ei = 0
	ej = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if ei <= ej {
		ek = ej
		goto bM
	}
	aB = q
	aC = 357
	aD = ei
	goto f
bN:
	hR = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[98])))
	F = Fn4654(m, hS)
	a = m.M
	if F != 0 {
		goto bP
	}
	k = 359
	l = eh
	goto a
bO:
	ci = en + 1
	goto X
bP:
	hT = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[110])))
	hU = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ep = *(*int32)(unsafe.Add(a, uint32(hU)+72))
	if ep == 0 {
		goto bQ
	}
	hV = m.T0[ep].(func(*base.Module, int32, int32) int32)(m, F, eo)
	a = m.M
	y = hV
bR:
	if y != 0 {
		goto bS
	}
	f1 = 0
	f2 = F
	f3 = 359
	goto bw
bQ:
	hW = m.Env.PyObject_GetAttr(m, F, eo)
	a = m.M
	y = hW
	goto bR
bS:
	eq = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eq {
		goto ak
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = er
	if er != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ak:
	hX = *(*int32)(unsafe.Add(a, uint32(y)+4))
	hY = m.G32
	if hX == hY {
		goto bT
	}
	ew = b + 84
	b0 = 0
	au = y
	ex = -2147483647
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b0
	r = Fn4655(m, au, ew, ex, 0)
	a = m.M
	Fn4616(m, b0)
	a = m.M
	ey = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < ey {
		goto al
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = ez
	if ez != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
al:
	if r == 0 {
		goto am
	}
	hZ = m.G26
	if r == hZ {
		goto an
	}
	h0 = m.G14
	if r == h0 {
		goto an
	}
	h1 = m.G5
	if r != h1 {
		goto bV
	}
an:
	h2 = m.G26
	eC = base.B2i32(r == h2)
bW:
	eD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eD {
		goto ao
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eE
	if eE != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ao:
	if eC == 0 {
		goto ap
	}
	h3 = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[111])))
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h4 = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	eG = *(*int32)(unsafe.Add(a, uint32(h4)+72))
	if eG == 0 {
		goto bX
	}
	h5 = m.T0[eG].(func(*base.Module, int32, int32) int32)(m, b1, eF)
	a = m.M
	S = h5
bY:
	if S == 0 {
		goto am
	}
	h7 = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[111])))
	h8 = m.G8
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)+4))
	eI = *(*int32)(unsafe.Add(a, uint32(h9)+72))
	if eI == 0 {
		goto bZ
	}
	ia = m.G8
	ib = m.T0[eI].(func(*base.Module, int32, int32) int32)(m, ia, eH)
	a = m.M
	af = ib
b0:
	if af != 0 {
		goto b1
	}
	aB = S
	aC = 359
	aD = 0
	goto f
bT:
	bY = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(y)+12))
	es = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < es {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = es + 1
b2:
	et = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < et {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = et + 1
b3:
	eu = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eu {
		goto aq
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ev
	if ev != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aq:
	ew = b + 80
	b0 = bZ
	au = bY
	ex = 2
	goto bU
am:
	k = 359
	l = 0
	goto a
bV:
	eA = 0
	eB = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if eA <= eB {
		eC = eB
		goto bW
	}
	aB = r
	aC = 359
	aD = eA
	goto f
i:
	iK = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[107])))
	C = Fn4654(m, iL)
	a = m.M
	if C == 0 {
		goto ar
	}
	iM = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[111])))
	ce = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iN = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	fO = *(*int32)(unsafe.Add(a, uint32(iN)+72))
	if fO == 0 {
		goto b4
	}
	iO = m.T0[fO].(func(*base.Module, int32, int32) int32)(m, ce, fN)
	a = m.M
	al = iO
b5:
	if al != 0 {
		goto b6
	}
	fP = 0
	aF = c
	aG = fP
	aH = C
	aI = fP
	aJ = 365
	aK = aj
	aL = ak
	goto E
ap:
	fM = 0
	aj = fM
	ak = fM
	goto i
bX:
	h6 = m.Env.PyObject_GetAttr(m, b1, eF)
	a = m.M
	S = h6
	goto bY
bZ:
	ic = m.G8
	id = m.Env.PyObject_GetAttr(m, ic, eH)
	a = m.M
	af = id
	goto b0
b1:
	eJ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eJ {
		goto as
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eK
	if eK != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
as:
	eL = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < eL {
		goto at
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = eM
	if eM != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
at:
	if S != af {
		goto ap
	}
	ie = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[112])))
	ig = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eO = *(*int32)(unsafe.Add(a, uint32(ig)+72))
	if eO == 0 {
		goto b7
	}
	ih = m.T0[eO].(func(*base.Module, int32, int32) int32)(m, c, eN)
	a = m.M
	g = ih
b8:
	if g != 0 {
		goto b9
	}
	k = 361
	l = 0
	goto a
b7:
	ii = m.Env.PyObject_GetAttr(m, c, eN)
	a = m.M
	g = ii
	goto b8
b9:
	eP = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ij = m.G11
	if eP == ij {
		goto ca
	}
	ik = m.G13
	if eP != ik {
		goto cb
	}
ca:
	eQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if eQ <= 1073741823 {
		goto cc
	}
	d = g
	bi = 0
	av = 0
v:
	b3 = b + 84
	eW = 0
	G = eW
	z = eW
	A = bi
w:
	if av != 0 {
		goto cd
	}
	in = *(*int32)(unsafe.Add(a, uint32(d)+4))
	io = m.G11
	eX = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if in != io {
		goto ce
	}
	if eX <= A {
		goto j
	}
	ip = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b4 = *(*int32)(unsafe.Add(a, uint32(ip+A<<2)))
	eY = *(*int32)(unsafe.Add(a, uint32(b4)))
	if eY < 1073741824 {
		e0 = eY
		b6 = b4
		goto au
	}
	b7 = b4
av:
	f = b7
	bj = A + 1
cf:
	Fn4616(m, G)
	a = m.M
	it = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[113])))
	e5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < e5 {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = e5 + 1
cg:
	h = *(*int32)(unsafe.Add(a, uint32(e)+16))
	e6 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < e6 {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = e6 + 1
ch:
	e7 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	iu = m.G33
	if e7 == iu {
		goto aw
	}
	iv = m.G5
	if h == iv {
		goto aw
	}
	fF = h
	fG = e7
	fH = z
ci:
	fI = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(fG)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = fI + 29556
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = iG
	iH = m.G16
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	iJ = m.Env.PyErr_Format(m, iI, fI+29047, b)
	a = m.M
	fJ = fF
	fK = 362
	fL = fH
cj:
	s = d
	H = e
	I = fJ
	J = 0
	K = fK
	L = fL
	N = f
	goto b
ax:
	fE = 0
	s = fz
	H = fA
	I = fE
	J = fE
	K = fB
	L = fC
	N = fD
	goto b
ay:
	if 1073741823 < b2 {
		d = bf
		bi = bg
		av = bh
		goto v
	}
	eV = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eV
	if eV != 0 {
		d = bf
		bi = bg
		av = bh
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	d = bf
	bi = bg
	av = bh
	goto v
cb:
	be = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if be != 0 {
		goto ck
	}
	cj = g
	ck = 361
	goto N
cc:
	eR = eQ + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = eR
	eS = 0
	bf = g
	b2 = eR
	bg = eS
	bh = eS
	goto ay
ck:
	il = *(*int32)(unsafe.Add(a, uint32(be)+4))
	eT = *(*int32)(unsafe.Add(a, uint32(il)+112))
	if eT == 0 {
		eU = 0
		fz = be
		fA = g
		fB = 361
		fC = eU
		fD = eU
		goto ax
	}
	im = *(*int32)(unsafe.Add(a, uint32(g)))
	bf = be
	b2 = im
	bg = -1
	bh = eT
	goto ay
cl:
	bt = c
	bu = b
	bv = fo
	bw = f
	bx = ai
	goto B
j:
	e3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < e3 {
		aj = G
		ak = z
		goto i
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = e4
	if e4 != 0 {
		aj = G
		ak = z
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	aj = G
	ak = z
	goto i
cd:
	e1 = m.T0[av].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if e1 != 0 {
		f = e1
		bj = A
		goto cf
	}
	e2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e2 == 0 {
		goto j
	}
	iq = m.G15
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	is = Fn4694(m, e2, ir)
	a = m.M
	if is != 0 {
		goto cm
	}
	f6 = d
	f7 = 0
	f8 = 361
	f9 = z
	ga = G
	goto V
au:
	*(*int32)(unsafe.Add(a, uint32(b6))) = e0 + 1
	b7 = b6
	goto av
ce:
	if eX <= A {
		goto j
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(d+16+A<<2)))
	eZ = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < eZ {
		b7 = b5
		goto av
	}
	e0 = eZ
	b6 = b5
	goto au
cm:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto j
aw:
	Fn4616(m, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	b8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b8
	bk = 363
	iw = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[114])))
	ag = Fn4655(m, ix, b3, -2147483647, b8)
	a = m.M
	if ag == 0 {
		s = d
		H = e
		I = 0
		J = b8
		K = bk
		L = h
		N = f
		goto b
	}
	e8 = 0
	e9 = m.Env.PySequence_Contains(m, ag, h)
	a = m.M
	if !(e8 <= e9) {
		s = d
		H = e
		I = ag
		J = e8
		K = bk
		L = h
		N = f
		goto b
	}
	fa = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < fa {
		goto az
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = fb
	if fb != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
az:
	if e9 != 1 {
		goto cn
	}
	ai = h
co:
	ca = 364
	cb = 0
	iC = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[107])))
	B = Fn4654(m, iD)
	a = m.M
	if B == cb {
		fJ = cb
		fK = ca
		fL = ai
		goto cj
	}
	aw = Fn4970(m, f, ai)
	a = m.M
	if aw == 0 {
		s = d
		H = e
		I = cb
		J = B
		K = ca
		L = ai
		N = f
		goto b
	}
	iE = *(*int32)(unsafe.Add(a, uint32(B)+4))
	iF = m.G32
	if iE == iF {
		goto cp
	}
	T = B
	az = 0
	bl = -2147483647
	bm = b3
x:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aw
	fo = Fn4655(m, T, bm, bl, 0)
	a = m.M
	Fn4616(m, az)
	a = m.M
	fp = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < fp {
		goto aA
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = fq
	if fq != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aA:
	fr = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fr {
		goto aB
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fs
	if fs != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aB:
	if fo == 0 {
		fz = d
		fA = e
		fB = ca
		fC = ai
		fD = f
		goto ax
	}
	ft = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ft {
		goto aC
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fu
	if fu != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aC:
	fv = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fv {
		goto aD
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fw
	if fw != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aD:
	goto cl
cq:
	fx = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fx {
		G = f
		z = j
		A = bj
		goto w
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fy
	if fy != 0 {
		G = f
		z = j
		A = bj
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	G = f
	z = j
	A = bj
	goto w
cn:
	j = *(*int32)(unsafe.Add(a, uint32(e)+20))
	fc = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fc {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = fc + 1
cr:
	fd = *(*int32)(unsafe.Add(a, uint32(j)+4))
	iy = m.G33
	if fd == iy {
		goto cs
	}
	iz = m.G5
	if j != iz {
		fF = j
		fG = fd
		fH = h
		goto ci
	}
cs:
	fe = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fe {
		goto aE
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ff
	if ff != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	b9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b9
	iA = m.G1
	iB = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[114])))
	ah = Fn4655(m, iB, b3, -2147483647, b9)
	a = m.M
	if ah == 0 {
		s = d
		H = e
		I = 0
		J = b9
		K = bk
		L = j
		N = f
		goto b
	}
	fg = 0
	fh = m.Env.PySequence_Contains(m, ah, j)
	a = m.M
	if fh < fg {
		s = d
		H = e
		I = ah
		J = fg
		K = bk
		L = j
		N = f
		goto b
	}
	fi = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fi {
		goto aF
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = fj
	if fj != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aF:
	if fh != 1 {
		goto cq
	}
	ai = j
	goto co
cp:
	ax = *(*int32)(unsafe.Add(a, uint32(B)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(B)+12))
	fk = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < fk {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = fk + 1
ct:
	fl = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < fl {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = fl + 1
cu:
	cc = 2
	cd = b + 80
	fm = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fm {
		T = ax
		az = ay
		bl = cc
		bm = cd
		goto x
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fn
	if fn != 0 {
		T = ax
		az = ay
		bl = cc
		bm = cd
		goto x
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	T = ax
	az = ay
	bl = cc
	bm = cd
	goto x
ar:
	U = c
	V = b
	W = 365
	X = aj
	Y = ak
	goto c
b4:
	iP = m.Env.PyObject_GetAttr(m, ce, fN)
	a = m.M
	al = iP
	goto b5
b6:
	iQ = *(*int32)(unsafe.Add(a, uint32(C)+4))
	iR = m.G32
	if iQ == iR {
		goto cv
	}
	ch = 0
	aA = C
	fU = b + 84
	fV = -2147483647
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ch
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = al
	fW = Fn4655(m, aA, fU, fV, 0)
	a = m.M
	Fn4616(m, ch)
	a = m.M
	fX = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fX {
		goto aG
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = fY
	if fY != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aG:
	fZ = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < fZ {
		goto aH
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = f0
	if f0 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aH:
	if fW == 0 {
		goto ar
	}
	cs = c
	ct = b
	cu = fW
	cv = aj
	cw = ak
	goto C
cv:
	cf = *(*int32)(unsafe.Add(a, uint32(C)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(C)+12))
	fQ = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < fQ {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = fQ + 1
cx:
	fR = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < fR {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = fR + 1
cy:
	fS = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fS {
		goto aI
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fT
	if fT != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aI:
	ch = cg
	aA = cf
	fU = b + 80
	fV = 2
	goto cw
}
func Fn6934(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Q, hq, b, c, hr, hs, cY, ht, hu, hv, hw, hx, hy, hz, hA, b3 int32
	var hB, cZ, c0, hC, bq, hD, br, b4, hE, c1, hF, c2, hG, bs, c3, c4 int32
	var hH, c5, c6, c7, c8, hI, hJ, c9, hK, da, hL, db, hM, dc, dd, hN int32
	var de, df, dg, hO, b5, hP, aW, dh, di, hQ, hR, hS, dj, b6, b7, dk int32
	var dl, dm, dn, do, aX, aY, aZ, a0, dp, dq, dr, ds, dt, du, dv, hT int32
	var b8, hU, b9, ca, hV, dw, dx, dy, H, hW, hX, cb, cc, dz, dA, dB int32
	var dC, aF, a1, dD, dE, cd, hY, dF, dG, dH, dI, aG, hZ, dJ, dK, af int32
	var h0, dL, dM, dN, R, h1, dO, dP, ag, dQ, dR, dS, bt, h2, ah, dT int32
	var h3, bu, ce, dU, dV, dW, dX, a2, aH, dY, dZ, cf, a3, d0, d1, d2 int32
	var d3, d4, d5, d6, d7, h4, h5, v, a4, h, d8, d9, ea, h6, cg, ai int32
	var h7, eb, ch, ec, ci, ed, h8, k, l, n, ee, h9, ef, cj, ia, eg int32
	var ib, ic, aI, id, ie, a5, eh, ei, ej, ek, el, em, en, eo, ig, ck int32
	var ih, a6, ep, eq, ii, ij, ik, cl, il, im, aj, cm, er, es, in, io int32
	var a7, et, ip, cn, iq, a8, eu, ev, ir, is, it, ew, w, aJ, ex, bv int32
	var iu, iv, p, ey, ez, eA, iw, ix, iy, eB, eC, eD, iz, co, bw, eE int32
	var S, iA, iB, cp, cq, eF, eG, eH, eI, aK, eJ, eK, ak, iC, a9, eL int32
	var al, eM, eN, eO, eP, cr, eQ, eR, eS, eT, cs, iD, eU, eV, eW, eX int32
	var eY, iE, eZ, ct, iF, e0, iG, iH, am, T, bx, iI, iJ, aL, ba, e1 int32
	var e2, cu, e3, e4, U, aM, by, bz, iK, iL, iM, iN, iO, V, e5, aN int32
	var e6, e7, e8, e9, fa, fb, fc, fd, fe, bA, ff, fg, fh, fi, fj, bB int32
	var bC, bD, bE, bF, bG, bH, fk, fl, fm, cv, fn, fo, x, y, z, A int32
	var bI, cw, fp, iP, cx, iQ, bb, fq, fr, iR, iS, iT, cy, an, W, fs int32
	var cz, ft, iU, fu, cA, fv, iV, fw, fx, iW, fy, fz, fA, fB, fC, iX int32
	var iY, aO, cB, fD, iZ, cC, i0, bc, fE, fF, i1, i2, i3, cD, aP, fG int32
	var i4, i5, fH, fI, fJ, fK, fL, X, bJ, fM, fN, i6, fO, fP, fQ, fR int32
	var i7, i8, fS, cE, fT, fU, bK, q, r, s, t, u, bL, cF, cG, cH int32
	var cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, fV, fW, fX, fY int32
	var fZ, f0, f1, bM, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, f2 int32
	var f3, ao, ap, aq, ar, as, at, au, av, aw, ax, f4, f5, f6, f7, f8 int32
	var I, J, B, K, bo, Y, Z, aa, bN, f9, ga, gb, gc, gd, ge, gf int32
	var gg, gh, bO, gi, gj, gk, i9, ja, jb, aQ, jc, gl, jd, je, jf, gm int32
	var jg, jh, ji, jj, ay, gn, gp, gq, gr, gs, gt, gu, jk, gv, gw, jl int32
	var jm, jn, C, ab, bp, aR, ac, jo, jp, jq, jr, js, cU, gx, gy, jt int32
	var ju, jv, jw, cV, L, D, N, O, aS, P, gz, bP, gA, gB, gC, gD int32
	var bQ, gE, gF, bR, gG, gH, gI, bS, gJ, gK, gL, bT, gM, gN, gO, bU int32
	var gP, gQ, gR, gS, gT, gU, gV, gW, gX, gY, gZ, g0, g1, i, ad, j int32
	var az, o, jx, g2, jy, g3, jz, jA, jB, g4, jC, jD, jE, jF, aA, g5 int32
	var g6, g7, g8, g9, ha, hb, jG, bV, hc, hd, bW, cW, bX, cX, he, aT int32
	var aB, hf, hg, jH, e, f, d, g, bY, hh, hi, ae, aC, E, aD, bZ int32
	var hj, hk, b0, hl, hm, jI, hn, aE, aU, aV, jJ, b1, jK, F, G int32
	var ho, hp, b2 int64
	Q = 0
	hq = m.G0
	b = hq - 48
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q
	hr = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch hr {
	case 0:
		goto aP
	case 1:
		goto aQ
	case 2:
		goto aR
	case 3:
		goto aS
	case 4:
		goto aT
	case 5:
		goto aU
	case 6:
		goto aV
	default:
		F = b
		G = Q
	}
c:
	m.G0 = F + 48
	return G
T:
	jK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b1)+8)) = jK
	m.Env.PyObject_GC_Track(m, b1)
	a = m.M
	F = b
	G = b1
	goto c
h:
	jJ = *(*int32)(unsafe.Add(a, uint32(aV)+44))
	F = aV
	G = jJ
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(aE)+56)) = -1
	Fn6268(m, aE)
	a = m.M
	aV = aU
	goto h
d:
	bZ = *(*int32)(unsafe.Add(a, uint32(E)+36))
	if bZ == 0 {
		goto o
	}
	hj = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < hj {
		goto o
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = hk
	if hk != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
o:
	b0 = *(*int32)(unsafe.Add(a, uint32(E)+32))
	if b0 == 0 {
		goto p
	}
	hl = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < hl {
		goto p
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = hm
	if hm != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
p:
	jI = *(*int32)(unsafe.Add(a, uint32(aC)+88))
	if jI == 0 {
		aE = ae
		aU = E
		goto f
	}
	Fn6696(m, 1)
	a = m.M
	hn = m.G1
	Fn6255(m, hn+26913, aD, hn+2714)
	a = m.M
	aE = ae
	aU = E
	goto f
a:
	bY = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if bY == 0 {
		ae = e
		aC = f
		E = d
		aD = g
		goto d
	}
	hh = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < hh {
		ae = e
		aC = f
		E = d
		aD = g
		goto d
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = hi
	if hi != 0 {
		ae = e
		aC = f
		E = d
		aD = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
	ae = e
	aC = f
	E = d
	aD = g
	goto d
i:
	hf = m.G5
	*(*int32)(unsafe.Add(a, uint32(aB)+44)) = hf
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	if 1073741823 < hg {
		aE = aT
		aU = aB
		goto f
	}
	jH = m.G5
	*(*int32)(unsafe.Add(a, uint32(jH))) = hg + 1
	aE = aT
	aU = aB
	goto f
U:
	if 1073741823 < cX {
		aT = bW
		aB = bX
		goto i
	}
	he = cX + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = he
	if he != 0 {
		aT = bW
		aB = bX
		goto i
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
	aT = bW
	aB = bX
	goto i
e:
	if o == 0 {
		aT = i
		aB = j
		goto i
	}
	jx = m.G1
	g2 = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[115])))
	jy = *(*int32)(unsafe.Add(a, uint32(o)+4))
	g3 = *(*int32)(unsafe.Add(a, uint32(jy)+64))
	if g3 != 0 {
		goto aW
	}
	jz = m.Env.PyObject_Call(m, o, g2, int32(0))
	a = m.M
	aA = jz
V:
	g5 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < g5 {
		goto W
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = g6
	if g6 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
W:
	g7 = 2999
	if aA == 0 {
		e = i
		f = ad
		d = j
		g = g7
		goto a
	}
	g8 = Fn6701(m, i, aA, j+44)
	a = m.M
	g9 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < g9 {
		goto X
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = ha
	if ha != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
X:
	if g8 == 1 {
		goto aX
	}
	if g8 != 0 {
		e = i
		f = ad
		d = j
		g = g7
		goto a
	}
	hb = *(*int32)(unsafe.Add(a, uint32(j)+44))
	*(*int32)(unsafe.Add(a, uint32(j)+44)) = 0
	jG = *(*int32)(unsafe.Add(a, uint32(hb)))
	bW = i
	cW = hb
	bX = j
	cX = jG
	goto U
Y:
	m.Env.X_Py_Dealloc(m, g1)
	a = m.M
	i = gW
	ad = gX
	j = gY
	az = gZ
	o = g0
	goto e
aY:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if bR == 0 {
		goto q
	}
	gG = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < gG {
		goto q
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = gH
	if gH != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
q:
	gI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = gI
	bS = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if bS == gI {
		goto r
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < gJ {
		goto r
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = gK
	if gK != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
r:
	gL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = gL
	bT = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bT == gL {
		goto s
	}
	gM = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < gM {
		goto s
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = gN
	if gN != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
s:
	gO = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	bU = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = bp
	gP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = gP
	if bU == gP {
		goto t
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < gQ {
		goto t
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = gR
	if gR != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
t:
	if ab == 0 {
		goto u
	}
	gS = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < gS {
		goto u
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = gT
	if gT != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
u:
	if ac == 0 {
		i = l0
		ad = l1
		j = b
		az = c
		o = aR
		goto e
	}
	gU = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < gU {
		i = l0
		ad = l1
		j = b
		az = c
		o = aR
		goto e
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = gV
	if gV != 0 {
		i = l0
		ad = l1
		j = b
		az = c
		o = aR
		goto e
	}
	gW = l0
	gX = l1
	gY = b
	gZ = c
	g0 = aR
	g1 = ac
	goto Y
g:
	gz = *(*int32)(unsafe.Add(a, uint32(D)+92))
	bP = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = aS
	if bP == 0 {
		goto v
	}
	gA = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < gA {
		goto v
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = gB
	if gB != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
v:
	if O == 0 {
		goto w
	}
	gC = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gC {
		goto w
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = gD
	if gD != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
w:
	bQ = 2999
	if P == 0 {
		e = L
		f = D
		d = N
		g = bQ
		goto a
	}
	gE = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < gE {
		e = L
		f = D
		d = N
		g = bQ
		goto a
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = gF
	if gF != 0 {
		e = L
		f = D
		d = N
		g = bQ
		goto a
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	e = L
	f = D
	d = N
	g = bQ
	goto a
x:
	jo = m.G26
	if C == jo {
		goto Z
	}
	jp = m.G14
	if C == jp {
		goto Z
	}
	jq = m.G5
	if C != jq {
		goto aZ
	}
Z:
	jr = m.G26
	cU = base.B2i32(C == jr)
a0:
	gx = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < gx {
		goto aa
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = gy
	if gy != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aa:
	if cU < 0 {
		L = l0
		D = l1
		N = b
		O = ab
		aS = bp
		P = ac
		goto g
	}
	if cU != 0 {
		goto aY
	}
	jt = m.Env.PyThreadState_Get(m)
	a = m.M
	ju = *(*int32)(unsafe.Add(a, uint32(b)+36))
	jv = *(*int32)(unsafe.Add(a, uint32(b)+32))
	jw = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn6286(m, jt, ju, jv, jw)
	a = m.M
	cV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cV
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cV
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cV
	L = l0
	D = l1
	N = b
	O = ab
	aS = bp
	P = ac
	goto g
j:
	bN = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if bN == 0 {
		goto y
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < f9 {
		goto y
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = ga
	if ga != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
y:
	gb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = gb
	if aa == gb {
		goto z
	}
	gc = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < gc {
		goto z
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = gd
	if gd != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
z:
	if Y == 0 {
		goto A
	}
	ge = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ge {
		goto A
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = gf
	if gf != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
A:
	if Z == 0 {
		goto B
	}
	gg = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < gg {
		goto B
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = gh
	if gh != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
B:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if bO == 0 {
		goto C
	}
	gi = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < gi {
		goto C
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = gj
	if gj != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
C:
	gk = m.G1
	Fn6255(m, gk+26887, bo, gk+2714)
	a = m.M
	Fn6697(m, l1, b+36, b+32, b+40)
	a = m.M
	i9 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b))) = i9
	ja = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ja
	jb = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = jb
	aQ = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	if aQ == 0 {
		L = l0
		D = l1
		N = b
		O = I
		aS = J
		P = K
		goto g
	}
	jc = *(*int32)(unsafe.Add(a, uint32(B)+4))
	gl = *(*int32)(unsafe.Add(a, uint32(jc)+64))
	if gl != 0 {
		goto a1
	}
	jd = m.Env.PyObject_Call(m, B, aQ, int32(0))
	a = m.M
	ay = jd
ab:
	gn = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < gn {
		goto ac
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = gp
	if gp != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ac:
	gq = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < gq {
		goto ad
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = gr
	if gr != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
ad:
	if ay == 0 {
		L = l0
		D = l1
		N = b
		O = I
		aS = J
		P = K
		goto g
	}
	gs = Fn6701(m, l0, ay, b+44)
	a = m.M
	gt = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < gt {
		goto ae
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = gu
	if gu != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
ae:
	if gs == 1 {
		goto a2
	}
	if gs != 0 {
		L = l0
		D = l1
		N = b
		O = I
		aS = J
		P = K
		goto g
	}
	jk = *(*int32)(unsafe.Add(a, uint32(b)+44))
	gv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gv
	C = jk
	ab = I
	bp = J
	aR = gv
	ac = K
	goto x
n:
	f4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f4
	if ax == f4 {
		goto D
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < f5 {
		goto D
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = f6
	if f6 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
D:
	if at == 0 {
		I = ao
		J = ap
		B = aq
		K = ar
		bo = as
		Y = au
		Z = av
		aa = aw
		goto j
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < f7 {
		I = ao
		J = ap
		B = aq
		K = ar
		bo = as
		Y = au
		Z = av
		aa = aw
		goto j
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = f8
	if f8 != 0 {
		I = ao
		J = ap
		B = aq
		K = ar
		bo = as
		Y = au
		Z = av
		aa = aw
		goto j
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	I = ao
	J = ap
	B = aq
	K = ar
	bo = as
	Y = au
	Z = av
	aa = aw
	goto j
E:
	f2 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < f2 {
		ao = be
		ap = bf
		aq = bg
		ar = bh
		as = bi
		at = bj
		au = bk
		av = bl
		aw = bm
		ax = bn
		goto n
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = f3
	if f3 != 0 {
		ao = be
		ap = bf
		aq = bg
		ar = bh
		as = bi
		at = bj
		au = bk
		av = bl
		aw = bm
		ax = bn
		goto n
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	ao = be
	ap = bf
	aq = bg
	ar = bh
	as = bi
	at = bj
	au = bk
	av = bl
	aw = bm
	ax = bn
	goto n
af:
	bM = 0
	bd = fV
	be = fW
	bf = fX
	bg = fY
	bh = fZ
	bi = f0
	bj = bM
	bk = f1
	bl = bM
	bm = bM
	bn = bM
	goto E
F:
	fV = cO
	fW = cP
	fX = cQ
	fY = cR
	fZ = cS
	f0 = cT
	f1 = 0
	goto af
ag:
	cO = a7
	cP = k
	cQ = l
	cR = h
	cS = n
	cT = 3003
	goto F
G:
	cN = 0
	bd = cF
	be = cG
	bf = cH
	bg = cI
	bh = cJ
	bi = cK
	bj = cL
	bk = cM
	bl = cN
	bm = cN
	bn = cN
	goto E
b:
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bL
	I = q
	J = r
	B = s
	K = t
	bo = u
	Y = bL
	Z = bL
	aa = bL
	goto j
ah:
	bI = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bI
	cw = 3010
	if bI == 0 {
		q = x
		r = y
		s = z
		t = A
		u = cw
		goto b
	}
	fp = m.G1
	iP = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[116])))
	cx = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[117])))
	iQ = *(*int32)(unsafe.Add(a, uint32(cx)+12))
	bb = m.Env.X_PyDict_GetItem_KnownHash(m, iP, cx, iQ)
	a = m.M
	if bb == 0 {
		goto a3
	}
	fq = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < fq {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = fq + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bb
	an = bb
a5:
	W = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = W
	fs = 3010
	if W == 0 {
		cO = an
		cP = x
		cQ = y
		cR = z
		cS = A
		cT = fs
		goto F
	}
	cz = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ft = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < ft {
		fu = cz
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = ft + 1
	iU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fu = iU
a6:
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = fu
	cA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fv = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < fv {
		fw = cA
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = fv + 1
	iV = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fw = iV
a7:
	*(*int32)(unsafe.Add(a, uint32(W)+20)) = fw
	fx = 0
	iW = m.Env.PyDict_SetItem(m, bI, an, W)
	a = m.M
	if fx <= iW {
		goto a8
	}
	cF = an
	cG = x
	cH = y
	cI = z
	cJ = A
	cK = fs
	cL = fx
	cM = 0
	goto G
ai:
	et = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[116])))
	cn = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[118])))
	iq = *(*int32)(unsafe.Add(a, uint32(cn)+12))
	a8 = m.Env.X_PyDict_GetItem_KnownHash(m, ip, cn, iq)
	a = m.M
	if a8 == 0 {
		goto a9
	}
	eu = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < eu {
		w = a8
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = eu + 1
	w = a8
aj:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ex = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < ex {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ex + 1
ba:
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bv
	iu = m.G1
	iv = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aJ
	p = m.Env.PyObject_VectorcallMethod(m, iv, b, int32(-2147483647), bv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p
	ey = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < ey {
		goto ak
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ez
	if ez != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
ak:
	eA = 3003
	if p == 0 {
		cF = a7
		cG = k
		cH = l
		cI = h
		cJ = n
		cK = eA
		cL = w
		cM = bv
		goto G
	}
	iw = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ix = m.G11
	if iw != ix {
		goto al
	}
	iy = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, p)
	a = m.M
	if iy == 0 {
		goto al
	}
	eB = *(*int32)(unsafe.Add(a, uint32(p)))
	if eB <= 1073741823 {
		goto bb
	}
	S = p
H:
	iA = *(*int32)(unsafe.Add(a, uint32(w)+4))
	iB = m.G32
	if iA == iB {
		goto bc
	}
	aK = w
	eJ = -2147483648
	eK = b + ea
	ak = 0
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(b))) = ak
	iC = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a9
	if a9 == 0 {
		eU = a7
		eV = aK
		eW = S
		eX = ak
		goto be
	}
	eL = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < eL {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = eL + 1
bf:
	al = m.Env.PyObject_Vectorcall(m, aK, eK, eJ, a9)
	a = m.M
	if ak == 0 {
		goto I
	}
	eM = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < eM {
		goto I
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = eN
	if eN != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
I:
	eO = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eO {
		goto am
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eP
	if eP != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
am:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+32))
	eQ = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < eQ {
		goto an
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = eR
	if eR != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	eS = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eS {
		goto ao
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = eT
	if eT != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
ao:
	if al != 0 {
		goto bg
	}
	cs = 0
	iD = *(*int32)(unsafe.Add(a, uint32(b)+40))
	eU = iD
	eV = cs
	eW = cs
	eX = cs
be:
	eY = 0
	bB = eU
	bC = 3003
	bD = eV
	bE = eY
	bF = eY
	bG = eW
	bH = eX
ap:
	if bB == 0 {
		ao = k
		ap = l
		aq = h
		ar = n
		as = bC
		at = bD
		au = bE
		av = bF
		aw = bG
		ax = bH
		goto n
	}
	bd = bB
	be = k
	bf = l
	bg = h
	bh = n
	bi = bC
	bj = bD
	bk = bE
	bl = bF
	bm = bG
	bn = bH
	goto E
k:
	e = l0
	f = l1
	d = b
	g = 2999
	goto a
bh:
	in = m.G4
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	m.Env.PyErr_SetObject(m, io, dK)
	a = m.M
	goto k
l:
	cm = 2999
	er = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < er {
		e = l0
		f = l1
		d = b
		g = cm
		goto a
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = es
	if es != 0 {
		e = l0
		f = l1
		d = b
		g = cm
		goto a
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	e = l0
	f = l1
	d = b
	g = cm
	goto a
bi:
	il = m.G4
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	m.Env.PyErr_SetObject(m, im, dP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	aj = R
	goto l
J:
	d8 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < d8 {
		goto aq
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = d9
	if d9 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
aq:
	ea = 4
	h6 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	cg = h6
bj:
	ai = *(*int32)(unsafe.Add(a, uint32(cg)))
	if ai == 0 {
		goto bk
	}
	h7 = m.G5
	if ai != h7 {
		goto bl
	}
bk:
	eb = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	if eb != 0 {
		cg = eb
		goto bj
	}
	ch = 0
	k = ch
	l = ch
	n = ch
bm:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = v
	ee = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ee {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ee + 1
bn:
	h9 = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[121])))
	cj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ia = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	eg = *(*int32)(unsafe.Add(a, uint32(ia)+72))
	if eg == 0 {
		goto bo
	}
	ib = m.T0[eg].(func(*base.Module, int32, int32) int32)(m, cj, ef)
	a = m.M
	aI = ib
bp:
	if aI != 0 {
		goto bq
	}
	cO = v
	cP = k
	cQ = l
	cR = h
	cS = n
	cT = 3000
	goto F
K:
	hW = *(*int32)(unsafe.Add(a, uint32(H)+4))
	hX = m.G32
	if hW == hX {
		goto br
	}
	aF = 0
	a1 = H
	dD = b + 4
	dE = -2147483648
bs:
	cd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cd
	*(*int32)(unsafe.Add(a, uint32(b))) = aF
	hY = Fn6235(m, a1, dD, dE, cd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = hY
	if aF == cd {
		goto L
	}
	dF = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dF {
		goto L
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dG
	if dG != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
L:
	dH = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < dH {
		goto ar
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = dI
	if dI != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
ar:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aG != 0 {
		goto bt
	}
	ae = l0
	aC = l1
	E = b
	aD = 2999
	goto d
aV:
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = 0
	if l2 == 0 {
		goto k
	}
	dx = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < dx {
		aT = l0
		aB = b
		goto i
	}
	dy = dx + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = dy
	bW = l0
	cW = l2
	bX = b
	cX = dy
	goto U
aU:
	dv = *(*int32)(unsafe.Add(a, uint32(c)+32))
	hT = *(*int32)(unsafe.Add(a, uint32(c)+28))
	b2 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = b2
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	hU = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = b2
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	ca = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = b2
	hV = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = hT
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = hU
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = hV
	if l2 == 0 {
		L = l0
		D = l1
		N = b
		O = b8
		aS = ca
		P = b9
		goto g
	}
	dw = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < dw {
		C = l2
		ab = b8
		bp = ca
		aR = dv
		ac = b9
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = dw + 1
	C = l2
	ab = b8
	bp = ca
	aR = dv
	ac = b9
	goto x
aT:
	aX = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+28))
	hp = 0
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = hp
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+40))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = hp
	if l2 != 0 {
		goto bu
	}
	q = aX
	r = a0
	s = aY
	t = aZ
	u = 3011
	goto b
aS:
	dl = *(*int32)(unsafe.Add(a, uint32(c)+32))
	dm = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ho = 0
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = ho
	dn = *(*int32)(unsafe.Add(a, uint32(c)+40))
	do = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = ho
	if l2 != 0 {
		x = dl
		y = do
		z = dm
		A = dn
		goto ah
	}
	q = dl
	r = do
	s = dm
	t = dn
	u = 3001
	goto b
aR:
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b7
	if l2 == 0 {
		aj = b6
		goto l
	}
	dk = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < dk {
		v = l2
		a4 = b7
		h = b6
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = dk + 1
	v = l2
	a4 = b7
	h = b6
	goto J
bv:
	de = m.Env.PyDict_New(m)
	a = m.M
	if de != 0 {
		goto bw
	}
	ae = l0
	aC = l1
	E = b
	aD = 2998
	goto d
aQ:
	if l2 != 0 {
		goto bx
	}
	e = l0
	f = l1
	d = b
	g = 2996
	goto a
aP:
	hs = m.G5
	if l2 == hs {
		goto by
	}
	cY = 2990
	if l2 == 0 {
		e = l0
		f = l1
		d = b
		g = cY
		goto a
	}
	ht = m.G1
	hu = m.G16
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	m.Env.PyErr_SetString(m, hv, ht+39036)
	a = m.M
	e = l0
	f = l1
	d = b
	g = cY
	goto a
by:
	hw = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(c)+8))
	hy = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[122])))
	hz = m.Env.PyObject_GetOptionalAttr(m, hx, hy, b)
	a = m.M
	if hz != 0 {
		goto bz
	}
	hA = m.G5
	b3 = *(*int32)(unsafe.Add(a, uint32(hA)))
	if 1073741823 < b3 {
		c0 = b3
		goto bA
	}
	hB = m.G5
	cZ = b3 + 1
	*(*int32)(unsafe.Add(a, uint32(hB))) = cZ
	c0 = cZ
bA:
	hC = m.G5
	br = hC
	b4 = c0
bB:
	hE = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if 1073741823 < b4 {
		goto as
	}
	c1 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = c1
	if c1 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
as:
	if br == hE {
		goto bv
	}
	hF = m.G5
	c2 = *(*int32)(unsafe.Add(a, uint32(hF)))
	if 1073741823 < c2 {
		goto bC
	}
	hG = m.G5
	*(*int32)(unsafe.Add(a, uint32(hG))) = c2 + 1
bC:
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bs == 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	c3 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < c3 {
		goto M
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = c4
	if c4 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	hH = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[123])))
	if c5 == 0 {
		goto bD
	}
	c6 = m.G1
	c7 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[123]))) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(c6+965924+c7<<2)+uint32(_consts[124])))
	m.Env.X_Py_NewReference(m, c8)
	a = m.M
	b1 = c8
	goto T
bz:
	bq = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bq
	if bq == 0 {
		ae = l0
		aC = l1
		E = b
		aD = 2995
		goto d
	}
	hD = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = bq
	b4 = hD
	goto bB
bD:
	hI = m.G1
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[125])))
	c9 = m.Env.X_PyObject_GC_New(m, hJ)
	a = m.M
	if c9 != 0 {
		b1 = c9
		goto T
	}
	hK = m.G5
	da = *(*int32)(unsafe.Add(a, uint32(hK)))
	if 1073741823 < da {
		F = b
		G = Q
		goto c
	}
	hL = m.G5
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(hL))) = db
	if db != 0 {
		F = b
		G = Q
		goto c
	}
	hM = m.G5
	m.Env.X_Py_Dealloc(m, hM)
	a = m.M
	F = b
	G = Q
	goto c
bx:
	dc = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < dd {
		aE = l0
		aU = b
		goto f
	}
	hN = m.G5
	*(*int32)(unsafe.Add(a, uint32(hN))) = dd + 1
	aE = l0
	aU = b
	goto f
bw:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = de
	df = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = df
	dg = m.G1
	hO = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[116])))
	b5 = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[126])))
	hP = *(*int32)(unsafe.Add(a, uint32(b5)+12))
	aW = m.Env.X_PyDict_GetItem_KnownHash(m, hO, b5, hP)
	a = m.M
	if aW == df {
		goto bE
	}
	dh = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < dh {
		H = aW
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = dh + 1
	H = aW
	goto K
bE:
	di = m.Env.PyErr_Occurred(m)
	a = m.M
	if di == 0 {
		goto bF
	}
	hQ = m.G20
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	hS = m.Env.PyErr_GivenExceptionMatches(m, di, hR)
	a = m.M
	if hS == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bF:
	dj = Fn6258(m, b5)
	a = m.M
	if dj != 0 {
		H = dj
		goto K
	}
	goto k
bu:
	if aX == 0 {
		goto N
	}
	dp = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < dp {
		goto N
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = dq
	if dq != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
N:
	if a0 == 0 {
		goto O
	}
	dr = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < dr {
		goto O
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = ds
	if ds != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
O:
	if aZ == 0 {
		i = l0
		ad = l1
		j = b
		az = c
		o = aY
		goto e
	}
	dt = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < dt {
		i = l0
		ad = l1
		j = b
		az = c
		o = aY
		goto e
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = du
	if du == 0 {
		gW = l0
		gX = l1
		gY = b
		gZ = c
		g0 = aY
		g1 = aZ
		goto Y
	}
	i = l0
	ad = l1
	j = b
	az = c
	o = aY
	goto e
br:
	cb = *(*int32)(unsafe.Add(a, uint32(H)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(H)+12))
	dz = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < dz {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = dz + 1
bG:
	dA = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < dA {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = dA + 1
bH:
	dB = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dB {
		goto at
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dC
	if dC != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
at:
	aF = cc
	a1 = cb
	dD = b
	dE = 1
	goto bs
bt:
	hZ = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[127])))
	af = m.Env.X_PyType_Lookup(m, dJ, dK)
	a = m.M
	if af == 0 {
		goto bh
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(af)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(h0)+136))
	if dL != 0 {
		goto bI
	}
	dM = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dM {
		R = af
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = dM + 1
	R = af
au:
	h1 = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	dP = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[128])))
	ag = m.Env.X_PyType_Lookup(m, dO, dP)
	a = m.M
	if ag == 0 {
		goto bi
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+136))
	if dR != 0 {
		goto bJ
	}
	dS = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dS {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = dS + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ag
	ah = ag
	dT = dQ
bL:
	h3 = m.G32
	if dT == h3 {
		goto bM
	}
	a2 = ah
	aH = 0
	dY = b + 4
	dZ = -2147483648
bN:
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cf
	*(*int32)(unsafe.Add(a, uint32(b))) = aH
	a3 = Fn6235(m, a2, dY, dZ, cf)
	a = m.M
	if aH == cf {
		goto P
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < d0 {
		goto P
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = d1
	if d1 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
P:
	d2 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < d2 {
		goto av
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = d3
	if d3 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
av:
	d4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d4
	if a3 == d4 {
		aj = R
		goto l
	}
	d5 = Fn6701(m, l0, a3, b+44)
	a = m.M
	d6 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < d6 {
		goto aw
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = d7
	if d7 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
aw:
	if d5 == 1 {
		goto bO
	}
	if d5 != 0 {
		aj = R
		goto l
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	h5 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	v = h4
	a4 = h5
	h = R
	goto J
bI:
	dN = m.T0[dL].(func(*base.Module, int32, int32, int32) int32)(m, af, aG, dJ)
	a = m.M
	if dN == 0 {
		goto k
	}
	R = dN
	goto au
bJ:
	bt = m.T0[dR].(func(*base.Module, int32, int32, int32) int32)(m, ag, aG, dO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bt
	if bt == 0 {
		aj = R
		goto l
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	ah = bt
	dT = h2
	goto bL
bM:
	bu = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	dU = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < dU {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = dU + 1
bP:
	dV = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < dV {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = dV + 1
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bu
	dW = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dW {
		goto ax
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dX
	if dX != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
ax:
	a2 = bu
	aH = ce
	dY = b
	dZ = 1
	goto bN
bO:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = R
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aG
	Fn6279(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	aV = b
	goto h
bl:
	ec = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ec {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = ec + 1
bR:
	ci = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < ed {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = ed + 1
bS:
	h8 = m.Env.PyException_GetTraceback(m, ai)
	a = m.M
	k = ci
	l = ai
	n = h8
	goto bm
bo:
	ic = m.Env.PyObject_GetAttr(m, cj, ef)
	a = m.M
	aI = ic
	goto bp
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aI
	id = m.G1
	ie = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	a5 = m.Env.PyObject_VectorcallMethod(m, ie, b, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a5
	eh = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eh {
		goto ay
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ei
	if ei != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ay:
	ej = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < ej {
		goto az
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = ek
	if ek != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
az:
	if a5 == 0 {
		q = k
		r = l
		s = h
		t = n
		u = 3000
		goto b
	}
	el = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < el {
		goto aA
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = em
	if em != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
aA:
	en = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = en
	eo = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[116])))
	ck = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[130])))
	ih = *(*int32)(unsafe.Add(a, uint32(ck)+12))
	a6 = m.Env.X_PyDict_GetItem_KnownHash(m, ig, ck, ih)
	a = m.M
	if a6 == en {
		goto bT
	}
	ep = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < ep {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = ep + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a6
	a7 = a6
	goto ai
bT:
	eq = m.Env.PyErr_Occurred(m)
	a = m.M
	if eq == 0 {
		goto aB
	}
	ii = m.G20
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	ik = m.Env.PyErr_GivenExceptionMatches(m, eq, ij)
	a = m.M
	if ik != 0 {
		goto bV
	}
	q = k
	r = l
	s = h
	t = n
	u = 3001
	goto b
aB:
	cl = Fn6258(m, ck)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cl
	if cl != 0 {
		a7 = cl
		goto ai
	}
	q = k
	r = l
	s = h
	t = n
	u = 3001
	goto b
bV:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aB
a9:
	ev = m.Env.PyErr_Occurred(m)
	a = m.M
	if ev == 0 {
		goto bW
	}
	ir = m.G20
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	it = m.Env.PyErr_GivenExceptionMatches(m, ev, is)
	a = m.M
	if it == 0 {
		goto ag
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bW:
	ew = Fn6258(m, cn)
	a = m.M
	if ew == 0 {
		goto ag
	}
	w = ew
	goto aj
aC:
	if 1073741823 < co {
		S = bw
		goto H
	}
	eE = co + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eE
	if eE != 0 {
		S = bw
		goto H
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	S = bw
	goto H
al:
	eD = m.Env.PySequence_List(m, p)
	a = m.M
	if eD == 0 {
		cF = a7
		cG = k
		cH = l
		cI = h
		cJ = n
		cK = eA
		cL = w
		cM = bv
		goto G
	}
	iz = *(*int32)(unsafe.Add(a, uint32(p)))
	co = iz
	bw = eD
	goto aC
bb:
	eC = eB + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = eC
	co = eC
	bw = p
	goto aC
bc:
	cp = *(*int32)(unsafe.Add(a, uint32(w)+8))
	cq = *(*int32)(unsafe.Add(a, uint32(w)+12))
	eF = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < eF {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = eF + 1
bX:
	eG = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < eG {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = eG + 1
bY:
	eH = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eH {
		goto aD
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eI
	if eI != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aD:
	aK = cp
	eJ = 1
	eK = b
	ak = cq
	goto bd
bZ:
	fk = Fn6701(m, l0, aN, b+44)
	a = m.M
	fl = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fl {
		goto aE
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = fm
	if fm != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	if fk == 1 {
		goto b0
	}
	if fk == 0 {
		goto b1
	}
	q = k
	r = l
	s = h
	t = n
	u = 3001
	goto b
bg:
	iE = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[131])))
	ct = *(*int32)(unsafe.Add(a, uint32(c)+20))
	iF = *(*int32)(unsafe.Add(a, uint32(ct)+4))
	e0 = *(*int32)(unsafe.Add(a, uint32(iF)+72))
	if e0 == 0 {
		goto b2
	}
	iG = m.T0[e0].(func(*base.Module, int32, int32) int32)(m, ct, eZ)
	a = m.M
	am = iG
b3:
	T = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if am != 0 {
		goto b4
	}
	bx = 0
	bB = T
	bC = 3004
	bD = bx
	bE = al
	bF = bx
	bG = bx
	bH = bx
	goto ap
b2:
	iH = m.Env.PyObject_GetAttr(m, ct, eZ)
	a = m.M
	am = iH
	goto b3
b4:
	iI = *(*int32)(unsafe.Add(a, uint32(T)+4))
	iJ = m.G32
	if iI == iJ {
		goto b5
	}
	U = T
	aM = 0
	by = b | ea
	bz = -2147483648
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = al
	iK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = iK
	*(*int32)(unsafe.Add(a, uint32(b))) = aM
	iL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = iL
	iM = *(*int32)(unsafe.Add(a, uint32(c)+24))
	iN = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = iN
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = iM
	iO = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = V
	if V != 0 {
		goto b6
	}
	ff = U
	fg = am
	fh = al
	fi = aM
b7:
	fj = 0
	bB = ff
	bC = 3001
	bD = fg
	bE = fh
	bF = fi
	bG = fj
	bH = fj
	goto ap
b5:
	aL = *(*int32)(unsafe.Add(a, uint32(T)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(T)+12))
	e1 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < e1 {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = e1 + 1
b8:
	e2 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < e2 {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = e2 + 1
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aL
	cu = 1
	e3 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < e3 {
		U = aL
		aM = ba
		by = b
		bz = cu
		goto Q
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = e4
	if e4 != 0 {
		U = aL
		aM = ba
		by = b
		bz = cu
		goto Q
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	U = aL
	aM = ba
	by = b
	bz = cu
	goto Q
b6:
	e5 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < e5 {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = e5 + 1
ca:
	aN = m.Env.PyObject_Vectorcall(m, U, by, bz, V)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aN
	Fn6160(m, aM)
	a = m.M
	e6 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < e6 {
		goto aF
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = e7
	if e7 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aF:
	e8 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < e8 {
		goto aG
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = e9
	if e9 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aG:
	fa = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fa {
		goto aH
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fb
	if fb != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aH:
	fc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fc
	fd = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fd {
		goto aI
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fe
	if fe != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aI:
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bA
	if aN != 0 {
		goto bZ
	}
	ff = fc
	fg = bA
	fh = bA
	fi = bA
	goto b7
b1:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+44))
	fn = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < fn {
		goto aJ
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = fo
	if fo != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	x = k
	y = l
	z = h
	A = n
	goto ah
b0:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = h
	Fn6279(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	aV = b
	goto h
a3:
	fr = m.Env.PyErr_Occurred(m)
	a = m.M
	if fr == 0 {
		goto cb
	}
	iR = m.G20
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	iT = m.Env.PyErr_GivenExceptionMatches(m, fr, iS)
	a = m.M
	if iT == 0 {
		q = x
		r = y
		s = z
		t = A
		u = cw
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cb:
	cy = Fn6258(m, cx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cy
	if cy == 0 {
		q = x
		r = y
		s = z
		t = A
		u = cw
		goto b
	}
	an = cy
	goto a5
a8:
	fy = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < fy {
		goto aK
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = fz
	if fz != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aK:
	fA = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fA {
		goto aL
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fB
	if fB != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aL:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bI
	fC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fC
	iX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	iY = *(*int32)(unsafe.Add(a, uint32(iX)+8))
	if iY == fC {
		goto cc
	}
	aO = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aO
	cB = 3011
	if aO == 0 {
		q = x
		r = y
		s = z
		t = A
		u = cB
		goto b
	}
	fD = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[116])))
	cC = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[133])))
	i0 = *(*int32)(unsafe.Add(a, uint32(cC)+12))
	bc = m.Env.X_PyDict_GetItem_KnownHash(m, iZ, cC, i0)
	a = m.M
	if bc == 0 {
		goto cd
	}
	fE = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fE {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = fE + 1
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bc
	aP = bc
cf:
	fG = 0
	i4 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	i5 = m.Env.PyDict_SetItem(m, aO, aP, i4)
	a = m.M
	if fG <= i5 {
		goto cg
	}
	fV = aP
	fW = x
	fX = y
	fY = z
	fZ = A
	f0 = 3011
	f1 = fG
	goto af
m:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = z
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bJ == 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	fM = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < fM {
		goto R
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = fN
	if fN != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	i6 = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[123])))
	if fO == 0 {
		goto ch
	}
	fP = m.G1
	fQ = fO + -1
	*(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[123]))) = fQ
	fR = *(*int32)(unsafe.Add(a, uint32(fP+965924+fQ<<2)+uint32(_consts[124])))
	m.Env.X_Py_NewReference(m, fR)
	a = m.M
	bK = fR
ci:
	*(*int32)(unsafe.Add(a, uint32(bK)+8)) = X
	m.Env.PyObject_GC_Track(m, bK)
	a = m.M
	F = b
	G = bK
	goto c
cc:
	fJ = m.G5
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	if 1073741823 < fK {
		X = fJ
		goto m
	}
	fL = m.G5
	*(*int32)(unsafe.Add(a, uint32(fL))) = fK + 1
	X = fL
	goto m
cd:
	fF = m.Env.PyErr_Occurred(m)
	a = m.M
	if fF == 0 {
		goto aM
	}
	i1 = m.G20
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	i3 = m.Env.PyErr_GivenExceptionMatches(m, fF, i2)
	a = m.M
	if i3 != 0 {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	q = x
	r = y
	s = z
	t = A
	u = cB
	goto b
aM:
	cD = Fn6258(m, cC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cD
	if cD == 0 {
		q = x
		r = y
		s = z
		t = A
		u = cB
		goto b
	}
	aP = cD
	goto cf
cj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aM
cg:
	fH = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < fH {
		X = aO
		goto m
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = fI
	if fI != 0 {
		X = aO
		goto m
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	X = aO
	goto m
ch:
	i7 = m.G1
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[125])))
	fS = m.Env.X_PyObject_GC_New(m, i8)
	a = m.M
	if fS != 0 {
		bK = fS
		goto ci
	}
	cE = 0
	fT = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fT {
		F = b
		G = cE
		goto c
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fU
	if fU != 0 {
		F = b
		G = cE
		goto c
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	F = b
	G = cE
	goto c
a1:
	je = m.G1
	jf = m.Env.Py_EnterRecursiveCall(m, je+14230)
	a = m.M
	if jf != 0 {
		goto aN
	}
	gm = m.T0[gl].(func(*base.Module, int32, int32, int32) int32)(m, B, aQ, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if gm != 0 {
		ay = gm
		goto ab
	}
	jg = m.Env.PyErr_Occurred(m)
	a = m.M
	if jg != 0 {
		goto aN
	}
	jh = m.G1
	ji = m.G24
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	m.Env.PyErr_SetString(m, jj, jh+53532)
	a = m.M
aN:
	ay = 0
	goto ab
a2:
	gw = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = gw
	jl = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = jl
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = J
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = I
	jm = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = jm
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = gw
	jn = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = jn
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 5
	aV = b
	goto h
aZ:
	js = m.Env.PyObject_IsTrue(m, C)
	a = m.M
	cU = js
	goto a0
aW:
	jA = m.G1
	jB = m.Env.Py_EnterRecursiveCall(m, jA+14230)
	a = m.M
	if jB != 0 {
		goto aO
	}
	g4 = m.T0[g3].(func(*base.Module, int32, int32, int32) int32)(m, o, g2, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if g4 != 0 {
		aA = g4
		goto V
	}
	jC = m.Env.PyErr_Occurred(m)
	a = m.M
	if jC != 0 {
		goto aO
	}
	jD = m.G1
	jE = m.G24
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	m.Env.PyErr_SetString(m, jF, jD+53532)
	a = m.M
aO:
	aA = 0
	goto V
aX:
	*(*int64)(unsafe.Add(a, uint32(az)+28)) = 0
	bV = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if bV == 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 0
	hc = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < hc {
		goto S
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = hd
	if hd != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = 6
	aV = j
	goto h
}
func Fn8837(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	gV = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(l)+88)) = gV
	kv = *(*int64)(unsafe.Add(a, uint32(c1)+uint32(_consts[135])))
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
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = bp + 54307
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = bp + 3522
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = bp + 29282
	gY = m.G16
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	g0 = m.Env.PyErr_Format(m, gZ, bp+107279, l+16)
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
	Fn8677(m, gT+54288, 461, gT+1614)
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
	*(*int32)(unsafe.Add(a, uint32(l)+48)) = bY + 54307
	*(*int32)(unsafe.Add(a, uint32(l)+52)) = bY + 3522
	*(*int32)(unsafe.Add(a, uint32(l)+60)) = bY + 29282
	ks = m.G16
	kt = *(*int32)(unsafe.Add(a, uint32(ks)))
	ku = m.Env.PyErr_Format(m, kt, bY+107279, l+48)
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
	dd = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[136])))
	if dc == g8 {
		goto a5
	}
	ha = m.G10
	if dc != ha {
		goto a6
	}
a5:
	hb = Fn8838(m, n, dd)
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
	Fn8677(m, gq+54288, v, gq+1614)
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
	g2 = Fn8778(m, l3, c2, l+80, l+72, l2, bo, g1+54307)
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
	gX = Fn8778(m, l3, c2, l+80, l+72, l2, bo, gW+54307)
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
	b9 = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[137])))
	di = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < di {
		e = b9
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = di + 1
	hi = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[137])))
	e = hj
Z:
	dj = *(*int32)(unsafe.Add(a, uint32(n)+4))
	hk = m.G9
	hl = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[138])))
	if dj == hk {
		goto bm
	}
	hm = m.G10
	if dj != hm {
		goto bn
	}
bm:
	hn = Fn8838(m, n, dk)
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
	ca = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[139])))
	du = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < du {
		b = ca
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = du + 1
	hu = m.G1
	hv = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[139])))
	b = hv
ac:
	dv = *(*int32)(unsafe.Add(a, uint32(n)+4))
	hw = m.G9
	hx = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[140])))
	if dv == hw {
		goto br
	}
	hy = m.G10
	if dv != hy {
		goto bs
	}
br:
	hz = Fn8838(m, n, dw)
	a = m.M
	o = hz
bt:
	if o == 0 {
		goto ad
	}
	hB = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[141])))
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
	cd = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[142])))
	dH = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < dH {
		g = cd
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = dH + 1
	hQ = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[142])))
	g = hR
ag:
	dK = *(*int32)(unsafe.Add(a, uint32(n)+4))
	hX = m.G9
	hY = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[143])))
	if dK == hX {
		goto bB
	}
	hZ = m.G10
	if dK != hZ {
		goto bC
	}
bB:
	h0 = Fn8838(m, n, dL)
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
	dE = Fn8785(m, hO)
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
	dJ = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[140])))
	if dI == hS {
		goto bN
	}
	hU = m.G10
	if dI != hU {
		goto bO
	}
bN:
	hV = Fn8838(m, n, dJ)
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
	dS = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[144])))
	if dR == h6 {
		goto bS
	}
	h8 = m.G10
	if dR != h8 {
		goto bT
	}
bS:
	h9 = Fn8838(m, n, dS)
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
	cf = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[145])))
	dX = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < dX {
		P = cf
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = dX + 1
	ih = m.G1
	ii = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[145])))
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
	d3 = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[146])))
	if d2 == im {
		goto b1
	}
	io = m.G10
	if d2 != io {
		goto b2
	}
b1:
	ip = Fn8838(m, n, d3)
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
	ch = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[142])))
	d8 = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < d8 {
		c = ch
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = d8 + 1
	iw = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[142])))
	c = ix
au:
	iy = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[147])))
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
	eb = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[148])))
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
	iH = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[149])))
	ed = Fn8839(m, h, iH)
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
	jv = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[150])))
	eG = Fn8808(m, d, jv)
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
	iK = Fn8780(m, d)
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
	iO = Fn8780(m, d)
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
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[151])))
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
	jc = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[151])))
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
	jo = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[151])))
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
	jr = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[152])))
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
	bx = Fn8815(m, l+80, 3, js+jt+1, ev<<(uint(ew)%32)>>(uint(ex)%32)+int32(uint32(ev)>>(uint(ey)%32))&ez|(eu<<(uint(ew)%32)>>(uint(ex)%32)+int32(uint32(eu)>>(uint(ey)%32))&ez))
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
	cp = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[141])))
	eH = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < eH {
		j = cp
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = eH + 1
	jx = m.G1
	jy = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[141])))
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
	aJ = Fn8840(m, f, aI)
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
	aL = Fn8840(m, aJ, aK)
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
	k = Fn8841(m, e, aL)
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
	eV = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[139])))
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
	e4 = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[153])))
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
	fd = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[154])))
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
	aR = Fn8795(m, j, k)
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
	jO = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[153])))
	jP = m.G5
	if jO == jP {
		goto r
	}
	jQ = m.G1
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[154])))
	jS = m.G5
	if jR != jS {
		goto Q
	}
	goto t
P:
	aM = Fn8795(m, k, j)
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
	e1 = Fn8785(m, jM)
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
	fa = Fn8785(m, j5)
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
	bA = Fn8795(m, aN, k)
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
	fj = Fn8785(m, ki)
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
	aP = Fn8795(m, aO, j)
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
	kr = m.Env.PyErr_Format(m, kq, ko+72199, l)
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
	bB = Fn8795(m, S, aQ)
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
