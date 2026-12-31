//go:build !arm64 && !amd64

package p64

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p63"
	"unsafe"
)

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
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = a6 + 61083
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = a6 + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = a6 + 107899
	gT = m.G16
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	gV = m.Env.PyErr_Format(m, gU, a6+107279, b+176)
	a = m.M
d:
	gJ = m.G1
	Fn780(m, gJ+61056, 2472, gJ+2244)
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
	Fn780(m, gy+61056, g, gy+2244)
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
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[3])))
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
	Fn780(m, cG+61056, 2476, cG+2244)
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
	bz = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[2])))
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
	gN = Fn927(m, l3, l1+l2<<2, b+232, by, b+228, l2, bw, gM+61083, by)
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
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = a4 + 61083
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = a4 + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = a4 + 107899
	gO = m.G16
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	gQ = m.Env.PyErr_Format(m, gP, a4+107279, b+208)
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
	Fn780(m, gx+61056, bq, gx+2244)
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
	gm = 29282
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gl + gm
	jB = m.G34
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	jD = m.Env.PyErr_Format(m, jC, gl+56102, b+160)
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
	cJ = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[4])))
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
	he = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[5])))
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
	bI = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[6])))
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
	bJ = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[7])))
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
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[3])))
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
	hH = m.Env.PyErr_Format(m, hG, hE+107363, b+128)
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
	dy = 29282
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dx + dy
	hK = m.G34
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	hM = m.Env.PyErr_Format(m, hL, dx+56102, b+144)
	a = m.M
	hN = m.G5
	q = hN
	r = j
	s = e
	t = bN
	u = dw
	goto b
bF:
	dy = 107899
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
	dV = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[4])))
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
	ae = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[8])))
	dZ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dZ {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = dZ + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = d
	h7 = m.G1
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[9])))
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
		*(*int32)(unsafe.Add(a, uint32(b))) = d4 + 29556
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = ib
		ic = m.G16
		id = *(*int32)(unsafe.Add(a, uint32(ic)))
		ie = m.Env.PyErr_Format(m, id, d4+29047, b)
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
	en = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[10])))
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
	b0 = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[11])))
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
	gf = 29282
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ge + gf
	jw = m.G34
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	jy = m.Env.PyErr_Format(m, jx, ge+56102, b+112)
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
	b1 = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[12])))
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
	fj = 29282
co:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fi + fj
	iX = m.G34
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	iZ = m.Env.PyErr_Format(m, iY, fi+56102, b+64)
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
	iP = m.Env.PyErr_Format(m, iO, iM+107363, b+32)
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
	eW = 29282
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eV + eW
	iQ = m.G34
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	iS = m.Env.PyErr_Format(m, iR, eV+56102, b+48)
	a = m.M
	q = d
	r = k
	s = c
	t = b5
	u = eU
	goto b
cu:
	eW = 107899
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
	fj = 107899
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
	i8 = m.Env.PyErr_Format(m, i7, i5+107363, b+80)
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
	fD = 29282
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = fC + fD
	i9 = m.G34
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	jb = m.Env.PyErr_Format(m, ja, fC+56102, b+96)
	a = m.M
	q = d
	r = l
	s = c
	t = cc
	u = fB
	goto b
cG:
	fD = 107899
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
	jn = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[13])))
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
	ju = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[14])))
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
	gf = 107899
	goto ca
a6:
	gm = 107899
	goto a7
}
func Fn1754(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bJ, fn, b, G, aR, aS, bK, aT, bL, aU, bM, aV, bN, aW, bO, aX int32
	var bP, aY, bQ, aZ, bR, a0, bS, a1, fo, fp, bT, fq, af, bU, ag, bV int32
	var fr, bW, fs, bX, ah, bY, ft, bZ, fu, b0, ai, b1, fv, b2, fw, b3 int32
	var aj, b4, fx, b5, fy, b6, ak, b7, fz, b8, fA, b9, al, ca, fB, cb int32
	var fC, cc, am, fD, a2, fE, a3, cd, a4, ce, a5, cf, a6, cg, a7, ch int32
	var a8, ci, a9, cj, ba, ck, bb, cl, cm, fF, an, cn, bc, co, fG, cp int32
	var fH, cq, bd, cr, fI, cs, fJ, ct, be, cu, fK, cv, fL, cw, bf, cx int32
	var fM, cy, fN, cz, bg, cA, fO, cB, fP, cC, bh, cD, fQ, cE, fR, cF int32
	var H, fS, cG, cH, fT, fU, fV, c, f, I, J, K, L, N, bi, i int32
	var cI, fW, O, fX, fY, bj, fZ, f0, f1, f2, cJ, k, f3, f4, f5, f6 int32
	var f7, bk, cK, cL, cM, cN, f8, f9, cO, ga, gb, P, cP, cQ, cR, gc int32
	var Q, gd, ge, bl, gf, gg, gh, gi, cS, l, gj, gk, gl, gm, gn, bm int32
	var cT, cU, cV, cW, v, cX, gp, R, gq, gr, bn, gs, gt, gu, gv, gw int32
	var S, gx, gy, bo, gz, gA, gB, gC, cY, n, gD, gE, gF, gG, gH, bp int32
	var cZ, c0, c1, c2, bq, c3, gI, T, gJ, gK, br, gL, gM, gN, gO, o int32
	var gP, gQ, gR, gS, gT, bs, c4, c5, U, c6, c7, gU, w, c8, gV, gW int32
	var j, c9, da, db, dc, gX, gY, gZ, g0, V, dd, de, df, dg, dh, di int32
	var dj, dk, g1, bt, dl, g2, g3, ao, dm, dn, g4, g5, bu, do, g6, g7 int32
	var ap, g8, dp, g9, dq, dr, ha, hb, hc, hd, ds, dt, du, p, he, hf int32
	var hg, hh, hi, bv, dv, dw, dx, hj, W, hk, hl, bw, hm, hn, ho, hp int32
	var q, hq, hr, hs, ht, hu, bx, dy, dz, dA, hv, X, hw, hx, by, hy int32
	var hz, hA, hB, r, hC, hD, hE, hF, hG, bz, dB, dC, Y, dD, dE, hH int32
	var x, dF, hI, hJ, u, dG, dH, dI, hK, hL, hM, hN, Z, dJ, dK, dL int32
	var dM, dN, dO, h, dP, dQ, dR, hO, hP, hQ, hR, dS, dT, hS, hT, bA int32
	var dU, hU, hV, dV, hW, hX, dW, dX, bB, aq, dY, bC, g, dZ, hY, bD int32
	var hZ, aa, d0, d1, h0, h1, h2, d2, s, h3, h4, bE, bF, d3, d4, d5 int32
	var d6, ab, y, d7, d8, h5, h6, ar, d9, ea, eb, ec, ed, ee, ef, z int32
	var eg, h7, h8, h9, as, eh, ei, ej, ek, el, em, ia, ib, ic, en, id int32
	var bG, ie, ac, eo, ep, ig, ih, ii, eq, t, ij, ik, bH, bI, er, es int32
	var et, eu, ad, ev, A, ew, at, ex, ey, ez, eA, eB, eC, eD, eE, eF int32
	var au, av, aw, eG, eH, B, C, D, d, e, eI, E, F, eJ, eK, ax int32
	var eL, eM, ay, eN, eO, az, eP, eQ, aA, eR, eS, aB, eT, eU, aC, eV int32
	var eW, aD, eX, eY, aE, eZ, e0, aF, e1, e2, e3, aG, il, im, in, aH int32
	var e4, e5, aI, e6, e7, aJ, e8, e9, aK, fa, fb, aL, fc, fd, aM, fe int32
	var ff, aN, fg, fh, aO, fi, fj, aP, fk, fl, fm, ae int32
	var aQ, io, ip, iq, ir, is int64
	_, _, _, _, _ = fS, fV, hd, hR, in
	bJ = 0
	fn = m.G0
	b = fn - 192
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bJ
	aQ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aQ
	G = m.G1
	io = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = is
	if l3 == bJ {
		goto S
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aR < 0 {
		goto r
	}
	if aR == 0 {
		goto S
	}
	switch l2 {
	case 0:
		goto T
	case 1:
		goto U
	case 2:
		goto V
	case 3:
		goto W
	case 4:
		goto X
	case 5:
		goto Y
	case 6:
		goto Z
	case 7:
		goto aa
	case 8:
		goto ab
	case 9:
		goto aV
	default:
	}
aW:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = H + 10232
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H + 29282
	fS = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto aX
	}
	cG = H + 7868
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cG
	if l2 < 2 {
		goto aZ
	}
	cH = 9
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cH
	fT = m.G16
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	fV = m.Env.PyErr_Format(m, fU, H+107279, b)
	a = m.M
g:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if aI == 0 {
		goto s
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < e6 {
		goto s
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = e7
	if e7 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
s:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if aJ == 0 {
		goto t
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < e8 {
		goto t
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = e9
	if e9 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
t:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if aK == 0 {
		goto u
	}
	fa = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fa {
		goto u
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = fb
	if fb != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
u:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if aL == 0 {
		goto v
	}
	fc = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < fc {
		goto v
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = fd
	if fd != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
v:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if aM == 0 {
		goto w
	}
	fe = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < fe {
		goto w
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = ff
	if ff != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
w:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if aN == 0 {
		goto x
	}
	fg = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fg {
		goto x
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = fh
	if fh != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
x:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if aO == 0 {
		goto y
	}
	fi = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fi {
		goto y
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = fj
	if fj != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
y:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if aP == 0 {
		goto z
	}
	fk = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < fk {
		goto z
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = fl
	if fl != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
z:
	fm = m.G1
	Fn1659(m, fm+10211, 187, fm+2352)
	a = m.M
	ae = 0
h:
	m.G0 = b + 192
	return ae
r:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if aH == 0 {
		goto g
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < e4 {
		goto g
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = e5
	if e5 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	goto g
ac:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = e3
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	aG = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aG + 10232
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aG + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aG + 29282
	il = m.G16
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	in = m.Env.PyErr_Format(m, im, aG+107279, b+64)
	a = m.M
	goto r
f:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+148))
	i = *(*int32)(unsafe.Add(a, uint32(b)+144))
	cI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cI {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cI + 1
a1:
	fW = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[21])))
	fX = m.G5
	if O != fX {
		goto a2
	}
	fY = m.G5
	if f != fY {
		goto i
	}
A:
	cN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cN
	f8 = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f9
	cO = 191
	ga = m.G34
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	P = Fn1658(m, gb, b+100, -2147483647)
	a = m.M
	if P == cN {
		d = c
		e = cO
		goto a
	}
	Fn1715(m, P, 0)
	a = m.M
	cP = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cP {
		d = c
		e = cO
		goto a
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cQ
	cR = 191
	if cQ == 0 {
		B = c
		C = P
		D = cR
		goto e
	}
	d = c
	e = cR
a:
	eI = m.G1
	Fn1659(m, eI+10211, e, eI+2352)
	a = m.M
	E = d
	F = 0
ad:
	if E == 0 {
		goto B
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eJ {
		goto B
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eK
	if eK != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
B:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if ax == 0 {
		goto C
	}
	eL = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < eL {
		goto C
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = eM
	if eM != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
C:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if ay == 0 {
		goto D
	}
	eN = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < eN {
		goto D
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = eO
	if eO != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
D:
	az = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if az == 0 {
		goto E
	}
	eP = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < eP {
		goto E
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = eQ
	if eQ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
E:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if aA == 0 {
		goto F
	}
	eR = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < eR {
		goto F
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = eS
	if eS != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
F:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if aB == 0 {
		goto G
	}
	eT = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < eT {
		goto G
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = eU
	if eU != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
G:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if aC == 0 {
		goto H
	}
	eV = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < eV {
		goto H
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = eW
	if eW != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
H:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if aD == 0 {
		goto I
	}
	eX = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eX {
		goto I
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = eY
	if eY != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
I:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if aE == 0 {
		goto J
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < eZ {
		goto J
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = e0
	if e0 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
J:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if aF == 0 {
		ae = F
		goto h
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < e1 {
		ae = F
		goto h
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = e2
	if e2 != 0 {
		ae = F
		goto h
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	ae = F
	goto h
S:
	switch l2 + -2 {
	case 0:
		goto ae
	case 1:
		goto af
	case 2:
		goto ag
	case 3:
		goto ah
	case 4:
		goto ai
	case 5:
		goto aj
	case 6:
		goto ak
	case 7:
		goto a3
	default:
		goto aW
	}
T:
	a1 = 0
	fo = m.G1
	fp = Fn1705(m, l3, l1+l2<<2, b+96, a1, b+144, l2, aR, fo+10232, a1)
	a = m.M
	if fp < a1 {
		goto r
	}
	bT = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bT != 0 {
		ag = bT
		goto a4
	}
	fq = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[20])))
	bU = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bU {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bU + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = af
	ag = af
a4:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bV != 0 {
		ah = bV
		goto a6
	}
	fr = m.G5
	bW = *(*int32)(unsafe.Add(a, uint32(fr)))
	if 1073741823 < bW {
		goto a7
	}
	fs = m.G5
	*(*int32)(unsafe.Add(a, uint32(fs))) = bW + 1
a7:
	bX = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bX
	ah = bX
a6:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if bY != 0 {
		ai = bY
		goto a8
	}
	ft = m.G5
	bZ = *(*int32)(unsafe.Add(a, uint32(ft)))
	if 1073741823 < bZ {
		goto a9
	}
	fu = m.G5
	*(*int32)(unsafe.Add(a, uint32(fu))) = bZ + 1
a9:
	b0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b0
	ai = b0
a8:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if b1 != 0 {
		aj = b1
		goto ba
	}
	fv = m.G5
	b2 = *(*int32)(unsafe.Add(a, uint32(fv)))
	if 1073741823 < b2 {
		goto bb
	}
	fw = m.G5
	*(*int32)(unsafe.Add(a, uint32(fw))) = b2 + 1
bb:
	b3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = b3
	aj = b3
ba:
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if b4 != 0 {
		ak = b4
		goto bc
	}
	fx = m.G5
	b5 = *(*int32)(unsafe.Add(a, uint32(fx)))
	if 1073741823 < b5 {
		goto bd
	}
	fy = m.G5
	*(*int32)(unsafe.Add(a, uint32(fy))) = b5 + 1
bd:
	b6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = b6
	ak = b6
bc:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if b7 != 0 {
		al = b7
		goto be
	}
	fz = m.G5
	b8 = *(*int32)(unsafe.Add(a, uint32(fz)))
	if 1073741823 < b8 {
		goto bf
	}
	fA = m.G5
	*(*int32)(unsafe.Add(a, uint32(fA))) = b8 + 1
bf:
	b9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = b9
	al = b9
be:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if ca != 0 {
		am = ca
		goto bg
	}
	fB = m.G5
	cb = *(*int32)(unsafe.Add(a, uint32(fB)))
	if 1073741823 < cb {
		goto bh
	}
	fC = m.G5
	*(*int32)(unsafe.Add(a, uint32(fC))) = cb + 1
bh:
	cc = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cc
	am = cc
bg:
	if 1 < uint32(l2) {
		c = ah
		f = ag
		I = ai
		J = aj
		K = ak
		L = al
		N = am
		goto f
	}
	fD = *(*int32)(unsafe.Add(a, uint32(b+144+l2<<2)))
	if fD == 0 {
		e3 = l2
		goto ac
	}
	a2 = l2 + 1
	if a2 == 2 {
		c = ah
		f = ag
		I = ai
		J = aj
		K = ak
		L = al
		N = am
		goto f
	}
	fE = *(*int32)(unsafe.Add(a, uint32(b+144+a2<<2)))
	if fE == 0 {
		e3 = a2
		goto ac
	}
	c = ah
	f = ag
	I = ai
	J = aj
	K = ak
	L = al
	N = am
	goto f
U:
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bS = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < bS {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = bS + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a0
	goto T
V:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < bR {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = bR + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aZ
	goto U
W:
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < bQ {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = bQ + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aY
	goto V
X:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bP {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bP + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aX
	goto W
Y:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bO = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bO {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bO + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aW
	goto X
Z:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bN = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bN {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bN + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aV
	goto Y
aa:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bM = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bM {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bM + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aU
	goto Z
ab:
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	bL = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < bL {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = bL + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aT
	goto aa
aV:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	bK = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < bK {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = bK + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aS
	goto ab
ae:
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < ck {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = ck + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(l1)))
	cl = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < cl {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = cl + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bb
	cm = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if cm != 0 {
		bc = cm
		goto bt
	}
	fF = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[20])))
	cn = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cn {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = cn + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = an
	bc = an
bt:
	co = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if co != 0 {
		bd = co
		goto bv
	}
	fG = m.G5
	cp = *(*int32)(unsafe.Add(a, uint32(fG)))
	if 1073741823 < cp {
		goto bw
	}
	fH = m.G5
	*(*int32)(unsafe.Add(a, uint32(fH))) = cp + 1
bw:
	cq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cq
	bd = cq
bv:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if cr != 0 {
		be = cr
		goto bx
	}
	fI = m.G5
	cs = *(*int32)(unsafe.Add(a, uint32(fI)))
	if 1073741823 < cs {
		goto by
	}
	fJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(fJ))) = cs + 1
by:
	ct = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ct
	be = ct
bx:
	cu = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if cu != 0 {
		bf = cu
		goto bz
	}
	fK = m.G5
	cv = *(*int32)(unsafe.Add(a, uint32(fK)))
	if 1073741823 < cv {
		goto bA
	}
	fL = m.G5
	*(*int32)(unsafe.Add(a, uint32(fL))) = cv + 1
bA:
	cw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cw
	bf = cw
bz:
	cx = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if cx != 0 {
		bg = cx
		goto bB
	}
	fM = m.G5
	cy = *(*int32)(unsafe.Add(a, uint32(fM)))
	if 1073741823 < cy {
		goto bC
	}
	fN = m.G5
	*(*int32)(unsafe.Add(a, uint32(fN))) = cy + 1
bC:
	cz = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cz
	bg = cz
bB:
	cA = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if cA != 0 {
		bh = cA
		goto bD
	}
	fO = m.G5
	cB = *(*int32)(unsafe.Add(a, uint32(fO)))
	if 1073741823 < cB {
		goto bE
	}
	fP = m.G5
	*(*int32)(unsafe.Add(a, uint32(fP))) = cB + 1
bE:
	cC = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cC
	bh = cC
bD:
	cD = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if cD != 0 {
		c = bd
		f = bc
		I = be
		J = bf
		K = bg
		L = bh
		N = cD
		goto f
	}
	fQ = m.G5
	cE = *(*int32)(unsafe.Add(a, uint32(fQ)))
	if 1073741823 < cE {
		goto bF
	}
	fR = m.G5
	*(*int32)(unsafe.Add(a, uint32(fR))) = cE + 1
bF:
	cF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cF
	c = bd
	f = bc
	I = be
	J = bf
	K = bg
	L = bh
	N = cF
	goto f
af:
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cj = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < cj {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = cj + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = a9
	goto ae
ag:
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < ci {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = ci + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = a8
	goto af
ah:
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ch = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < ch {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = ch + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = a7
	goto ag
ai:
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	cg = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < cg {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = cg + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = a6
	goto ah
aj:
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	cf = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < cf {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = cf + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = a5
	goto ai
ak:
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	ce = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < ce {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = ce + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = a4
	goto aj
a3:
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	cd = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < cd {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = cd + 1
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = a3
	goto ak
aX:
	cG = H + 8549
	goto aY
aZ:
	cH = 2
	goto a0
K:
	d = g
	e = 213
	goto a
L:
	d = g
	e = 216
	goto a
e:
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	d = B
	e = D
	goto a
bN:
	gc = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[20])))
	gd = m.G5
	if Q != gd {
		goto bO
	}
	ge = m.G5
	if f != ge {
		goto j
	}
M:
	cW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cW {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cW + 1
bP:
	v = 193
	cX = Fn1755(m, c)
	a = m.M
	if cX < 0 {
		h = v
		goto b
	}
	if cX == 0 {
		goto c
	}
	gp = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[23])))
	gq = m.G5
	if R != gq {
		goto bQ
	}
	gr = m.G5
	if c != gr {
		goto k
	}
c:
	dS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dS {
		goto N
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dT
	if dT != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
N:
	hS = m.G5
	if c != hS {
		goto bR
	}
	hT = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[24])))
	dU = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < dU {
		dV = bA
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = dU + 1
	hU = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[24])))
	dV = hV
bS:
	hW = m.G5
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	bB = hX
	aq = dV
bT:
	if 1073741823 < bB {
		g = aq
		goto d
	}
	dY = bB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dY
	if dY != 0 {
		g = aq
		goto d
	}
	bC = aq
al:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = bC
d:
	dZ = m.G1
	hY = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[25])))
	bD = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[26])))
	hZ = *(*int32)(unsafe.Add(a, uint32(bD)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, hY, bD, hZ)
	a = m.M
	if aa == 0 {
		goto bU
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < d0 {
		s = aa
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = d0 + 1
	s = aa
am:
	h3 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	h4 = m.G32
	if h3 == h4 {
		goto bV
	}
	ab = s
	y = 0
	d7 = b + 96 | 4
	d8 = -2147483644
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = f
	h5 = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = h6
	ar = Fn1658(m, ab, d7, d8)
	a = m.M
	if y == 0 {
		goto O
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < d9 {
		goto O
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ea
	if ea != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
O:
	eb = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eb {
		goto an
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ec
	if ec != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
an:
	if ar == 0 {
		goto K
	}
	ed = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ed {
		goto ao
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = ee
	if ee != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
ao:
	ef = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ef {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ef + 1
bX:
	z = m.Env.PyList_New(m, int32(1))
	a = m.M
	if z != 0 {
		goto bY
	}
	au = g
	av = i
	aw = 214
bZ:
	eG = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < eG {
		d = au
		e = aw
		goto a
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = eH
	if eH != 0 {
		d = au
		e = aw
		goto a
	}
	B = au
	C = av
	D = aw
	goto e
ap:
	if cM == 0 {
		goto bN
	}
	goto A
i:
	cJ = 190
	k = m.Env.PyObject_RichCompare(m, f, O, int32(2))
	a = m.M
	if k == 0 {
		d = c
		e = cJ
		goto a
	}
	f3 = m.G26
	if k == f3 {
		goto aq
	}
	f4 = m.G14
	if k == f4 {
		goto aq
	}
	f5 = m.G5
	if k != f5 {
		goto b0
	}
aq:
	f6 = m.G26
	bk = base.B2i32(k == f6)
b1:
	cK = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cK {
		goto ar
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cL
	if cL != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ar:
	if bk < 0 {
		d = c
		e = cJ
		goto a
	}
	cM = bk
	goto ap
a2:
	bj = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fZ = m.G25
	if bj == fZ {
		goto i
	}
	f0 = m.G27
	if bj != f0 {
		goto b2
	}
	if f == O {
		goto A
	}
	goto i
b2:
	f1 = m.G33
	if bj != f1 {
		goto i
	}
	if f == O {
		goto A
	}
	f2 = m.Env.PyUnicode_Equal(m, f, O)
	a = m.M
	cM = base.B2i32(f2 != 0)
	goto ap
b0:
	f7 = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	bk = f7
	goto b1
b3:
	dR = m.G1
	hO = *(*int32)(unsafe.Add(a, uint32(dI)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dR + 29556
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = hO
	hP = m.G16
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	hR = m.Env.PyErr_Format(m, hQ, dR+29047, b+32)
	a = m.M
	au = c
	av = u
	aw = 196
	goto bZ
b:
	dP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dP {
		d = c
		e = h
		goto a
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dQ
	if dQ == 0 {
		B = c
		C = c
		D = h
		goto e
	}
	d = c
	e = h
	goto a
as:
	if dx == 0 {
		goto c
	}
	hj = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[24])))
	hk = m.G5
	if W != hk {
		goto b4
	}
	hl = m.G5
	if c == hl {
		goto c
	}
P:
	q = m.Env.PyObject_RichCompare(m, c, W, int32(3))
	a = m.M
	if q == 0 {
		h = v
		goto b
	}
	hq = m.G26
	if q == hq {
		goto at
	}
	hr = m.G14
	if q == hr {
		goto at
	}
	hs = m.G5
	if q != hs {
		goto b5
	}
at:
	ht = m.G26
	bx = base.B2i32(q == ht)
b6:
	dy = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dy {
		goto au
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dz
	if dz != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
au:
	if bx < 0 {
		h = v
		goto b
	}
	dA = bx
b7:
	if dA == 0 {
		goto c
	}
	hv = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[28])))
	hw = m.G5
	if X != hw {
		goto b8
	}
	hx = m.G5
	if c != hx {
		goto l
	}
	Y = 0
m:
	dD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dD {
		goto av
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dE
	if dE != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
av:
	if Y == 0 {
		goto N
	}
	hH = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[29])))
	dF = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dF {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = dF + 1
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	hI = m.G1
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = x
	u = m.Env.PyObject_VectorcallMethod(m, hJ, b+96, int32(-2147483646), int32(0))
	a = m.M
	dG = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dG {
		goto aw
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dH
	if dH != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aw:
	if u != 0 {
		goto ca
	}
	d = c
	e = 196
	goto a
k:
	p = m.Env.PyObject_RichCompare(m, c, R, int32(3))
	a = m.M
	if p == 0 {
		h = v
		goto b
	}
	he = m.G26
	if p == he {
		goto ax
	}
	hf = m.G14
	if p == hf {
		goto ax
	}
	hg = m.G5
	if p != hg {
		goto cb
	}
ax:
	hh = m.G26
	bv = base.B2i32(p == hh)
cc:
	dv = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dv {
		goto ay
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dw
	if dw != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ay:
	if bv < 0 {
		h = v
		goto b
	}
	dx = bv
	goto as
cd:
	gw = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[31])))
	gx = m.G5
	if S != gx {
		goto ce
	}
	gy = m.G5
	if f != gy {
		goto n
	}
Q:
	c2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c2 {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = c2 + 1
cf:
	bq = 204
	c3 = Fn1755(m, c)
	a = m.M
	if c3 < 0 {
		h = bq
		goto b
	}
	if c3 == 0 {
		goto cg
	}
	gI = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[23])))
	gJ = m.G5
	if T != gJ {
		goto ch
	}
	gK = m.G5
	if c != gK {
		goto o
	}
	U = 0
p:
	c6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c6 {
		goto az
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c7
	if c7 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
az:
	if U == 0 {
		goto q
	}
	gU = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[32])))
	c8 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < c8 {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = c8 + 1
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	gV = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = w
	j = m.Env.PyObject_VectorcallMethod(m, gW, b+96, int32(-2147483646), int32(0))
	a = m.M
	c9 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < c9 {
		goto aA
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = da
	if da != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aA:
	db = 207
	if j == 0 {
		d = c
		e = db
		goto a
	}
	dc = *(*int32)(unsafe.Add(a, uint32(j)+4))
	gX = m.G33
	if dc == gX {
		goto cj
	}
	gY = m.G5
	if j != gY {
		goto ck
	}
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = j
	gZ = m.G34
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	V = Fn1658(m, g0, b+100, -2147483647)
	a = m.M
	dd = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dd {
		goto aB
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = de
	if de != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aB:
	df = 206
	if V == 0 {
		d = c
		e = df
		goto a
	}
	Fn1715(m, V, 0)
	a = m.M
	dg = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dg {
		d = c
		e = df
		goto a
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dh
	di = 206
	if dh == 0 {
		B = c
		C = V
		D = di
		goto e
	}
	d = c
	e = di
	goto a
aC:
	if cV == 0 {
		goto cd
	}
	goto M
j:
	cS = 192
	l = m.Env.PyObject_RichCompare(m, f, Q, int32(2))
	a = m.M
	if l == 0 {
		d = c
		e = cS
		goto a
	}
	gj = m.G26
	if l == gj {
		goto aD
	}
	gk = m.G14
	if l == gk {
		goto aD
	}
	gl = m.G5
	if l != gl {
		goto cl
	}
aD:
	gm = m.G26
	bm = base.B2i32(l == gm)
cm:
	cT = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cT {
		goto aE
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cU
	if cU != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aE:
	if bm < 0 {
		d = c
		e = cS
		goto a
	}
	cV = bm
	goto aC
bO:
	bl = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gf = m.G25
	if bl == gf {
		goto j
	}
	gg = m.G27
	if bl != gg {
		goto cn
	}
	if f == Q {
		goto M
	}
	goto j
cn:
	gh = m.G33
	if bl != gh {
		goto j
	}
	if f == Q {
		goto M
	}
	gi = m.Env.PyUnicode_Equal(m, f, Q)
	a = m.M
	cV = base.B2i32(gi != 0)
	goto aC
cl:
	gn = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	bm = gn
	goto cm
bQ:
	bn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gs = m.G25
	if bn == gs {
		goto k
	}
	gt = m.G27
	if bn != gt {
		goto co
	}
	if c == R {
		goto c
	}
	goto k
co:
	gu = m.G33
	if bn != gu {
		goto k
	}
	if c == R {
		goto c
	}
	gv = m.Env.PyUnicode_Equal(m, c, R)
	a = m.M
	dx = base.B2i32(gv == 0)
	goto as
ck:
	dr = m.G1
	ha = *(*int32)(unsafe.Add(a, uint32(dc)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dr + 29556
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ha
	hb = m.G16
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	hd = m.Env.PyErr_Format(m, hc, dr+29047, b+48)
	a = m.M
	ds = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ds {
		d = c
		e = db
		goto a
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dt
	du = 207
	if dt == 0 {
		B = c
		C = j
		D = du
		goto e
	}
	d = c
	e = du
	goto a
cp:
	g4 = m.G5
	if c == g4 {
		goto cq
	}
	g = c
	goto d
aF:
	if c1 == 0 {
		goto cp
	}
	goto Q
n:
	cY = 203
	n = m.Env.PyObject_RichCompare(m, f, S, int32(2))
	a = m.M
	if n == 0 {
		d = c
		e = cY
		goto a
	}
	gD = m.G26
	if n == gD {
		goto aG
	}
	gE = m.G14
	if n == gE {
		goto aG
	}
	gF = m.G5
	if n != gF {
		goto cr
	}
aG:
	gG = m.G26
	bp = base.B2i32(n == gG)
cs:
	cZ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cZ {
		goto aH
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = c0
	if c0 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aH:
	if bp < 0 {
		d = c
		e = cY
		goto a
	}
	c1 = bp
	goto aF
ce:
	bo = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gz = m.G25
	if bo == gz {
		goto n
	}
	gA = m.G27
	if bo != gA {
		goto ct
	}
	if f == S {
		goto Q
	}
	goto n
ct:
	gB = m.G33
	if bo != gB {
		goto n
	}
	if f == S {
		goto Q
	}
	gC = m.Env.PyUnicode_Equal(m, f, S)
	a = m.M
	c1 = base.B2i32(gC != 0)
	goto aF
cr:
	gH = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	bp = gH
	goto cs
q:
	g1 = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[23])))
	dl = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < dl {
		ao = bt
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = dl + 1
	g2 = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[23])))
	ao = g3
cu:
	dm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dm {
		g = ao
		goto d
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dn
	if dn == 0 {
		bC = ao
		goto al
	}
	g = ao
	goto d
cg:
	dj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dj {
		goto q
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dk
	if dk != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto q
o:
	o = m.Env.PyObject_RichCompare(m, c, T, int32(3))
	a = m.M
	if o == 0 {
		h = bq
		goto b
	}
	gP = m.G26
	if o == gP {
		goto aI
	}
	gQ = m.G14
	if o == gQ {
		goto aI
	}
	gR = m.G5
	if o != gR {
		goto cv
	}
aI:
	gS = m.G26
	bs = base.B2i32(o == gS)
cw:
	c4 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < c4 {
		goto aJ
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = c5
	if c5 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aJ:
	if bs < 0 {
		h = bq
		goto b
	}
	U = bs
	goto p
ch:
	br = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gL = m.G25
	if br == gL {
		goto o
	}
	gM = m.G27
	if br != gM {
		goto cx
	}
	if c != T {
		goto o
	}
	U = 0
	goto p
cx:
	gN = m.G33
	if br != gN {
		goto o
	}
	if c == T {
		U = 0
		goto p
	}
	gO = m.Env.PyUnicode_Equal(m, c, T)
	a = m.M
	U = base.B2i32(gO == 0)
	goto p
cv:
	gT = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	bs = gT
	goto cw
cq:
	g5 = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[23])))
	do = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < do {
		ap = bu
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = do + 1
	g6 = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[23])))
	ap = g7
cy:
	g8 = m.G5
	dp = *(*int32)(unsafe.Add(a, uint32(g8)))
	if 1073741823 < dp {
		g = ap
		goto d
	}
	g9 = m.G5
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(g9))) = dq
	if dq != 0 {
		g = ap
		goto d
	}
	bC = ap
	goto al
cb:
	hi = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	bv = hi
	goto cc
b4:
	bw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hm = m.G25
	if bw == hm {
		goto P
	}
	hn = m.G27
	if bw != hn {
		goto cz
	}
	if c == W {
		goto c
	}
	goto P
cz:
	ho = m.G33
	if bw != ho {
		goto P
	}
	if c == W {
		goto c
	}
	hp = m.Env.PyUnicode_Equal(m, c, W)
	a = m.M
	dA = base.B2i32(hp == 0)
	goto b7
b5:
	hu = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	bx = hu
	goto b6
l:
	r = m.Env.PyObject_RichCompare(m, c, X, int32(3))
	a = m.M
	if r == 0 {
		h = v
		goto b
	}
	hC = m.G26
	if r == hC {
		goto aK
	}
	hD = m.G14
	if r == hD {
		goto aK
	}
	hE = m.G5
	if r != hE {
		goto cA
	}
aK:
	hF = m.G26
	bz = base.B2i32(r == hF)
cB:
	dB = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dB {
		goto aL
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dC
	if dC != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aL:
	if bz < 0 {
		h = v
		goto b
	}
	Y = bz
	goto m
b8:
	by = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hy = m.G25
	if by == hy {
		goto l
	}
	hz = m.G27
	if by != hz {
		goto cC
	}
	if c != X {
		goto l
	}
	Y = 0
	goto m
cC:
	hA = m.G33
	if by != hA {
		goto l
	}
	if c == X {
		Y = 0
		goto m
	}
	hB = m.Env.PyUnicode_Equal(m, c, X)
	a = m.M
	Y = base.B2i32(hB == 0)
	goto m
cA:
	hG = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	bz = hG
	goto cB
ca:
	dI = *(*int32)(unsafe.Add(a, uint32(u)+4))
	hK = m.G33
	if dI == hK {
		goto cD
	}
	hL = m.G5
	if u != hL {
		goto b3
	}
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = u
	hM = m.G34
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	Z = Fn1658(m, hN, b+100, -2147483647)
	a = m.M
	dJ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dJ {
		goto aM
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dK
	if dK != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aM:
	dL = 195
	if Z == 0 {
		d = c
		e = dL
		goto a
	}
	Fn1715(m, Z, 0)
	a = m.M
	dM = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dM {
		d = c
		e = dL
		goto a
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dN
	dO = 195
	if dN == 0 {
		B = c
		C = Z
		D = dO
		goto e
	}
	d = c
	e = dO
	goto a
bR:
	dW = *(*int32)(unsafe.Add(a, uint32(c)))
	if !(dW <= 1073741823) {
		g = c
		goto d
	}
	dX = dW + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = dX
	bB = dX
	aq = c
	goto bT
bU:
	d1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d1 == 0 {
		goto cE
	}
	h0 = m.G20
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	h2 = m.Env.PyErr_GivenExceptionMatches(m, d1, h1)
	a = m.M
	if h2 == 0 {
		goto K
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cE:
	d2 = Fn1665(m, bD)
	a = m.M
	if d2 == 0 {
		goto K
	}
	s = d2
	goto am
bV:
	bE = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(s)+12))
	d3 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < d3 {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = d3 + 1
cF:
	d4 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < d4 {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = d4 + 1
cG:
	d5 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < d5 {
		goto aN
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = d6
	if d6 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aN:
	ab = bE
	y = bF
	d7 = b + 96
	d8 = 5
	goto bW
bY:
	eg = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < eg {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = eg + 1
cH:
	h7 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	*(*int32)(unsafe.Add(a, uint32(h7))) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = z
	h8 = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = i
	as = m.Env.PyObject_VectorcallMethod(m, h9, b+96, int32(-2147483646), int32(0))
	a = m.M
	eh = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eh {
		goto aO
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ei
	if ei != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aO:
	ej = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ej {
		goto aP
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ek
	if ek != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aP:
	if as == 0 {
		d = g
		e = 214
		goto a
	}
	el = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < el {
		goto aQ
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = em
	if em != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aQ:
	ia = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[34])))
	ic = m.Env.PyObject_SetItem(m, i, ib, g)
	a = m.M
	if !(0 <= ic) {
		d = g
		e = 215
		goto a
	}
	en = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[25])))
	bG = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[35])))
	ie = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	ac = m.Env.X_PyDict_GetItem_KnownHash(m, id, bG, ie)
	a = m.M
	if ac == 0 {
		goto cI
	}
	eo = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < eo {
		t = ac
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = eo + 1
	t = ac
aR:
	ij = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ik = m.G32
	if ij == ik {
		goto cJ
	}
	ad = t
	ev = b + 96 | 4
	A = 0
	ew = -2147483643
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = A
	at = Fn1658(m, ad, ev, ew)
	a = m.M
	if A == 0 {
		goto R
	}
	ex = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ex {
		goto R
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ey
	if ey != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
R:
	ez = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ez {
		goto aS
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = eA
	if eA != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aS:
	if at == 0 {
		goto L
	}
	eB = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < eB {
		goto aT
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = eC
	if eC != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aT:
	eD = m.G5
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	if eE <= 1073741823 {
		goto cL
	}
	E = g
	F = eD
	goto ad
cI:
	ep = m.Env.PyErr_Occurred(m)
	a = m.M
	if ep == 0 {
		goto cM
	}
	ig = m.G20
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	ii = m.Env.PyErr_GivenExceptionMatches(m, ep, ih)
	a = m.M
	if ii == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cM:
	eq = Fn1665(m, bG)
	a = m.M
	if eq == 0 {
		goto L
	}
	t = eq
	goto aR
cJ:
	bH = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(t)+12))
	er = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < er {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = er + 1
cN:
	es = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < es {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = es + 1
cO:
	et = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < et {
		goto aU
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eu
	if eu != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aU:
	ad = bH
	ev = b + 96
	A = bI
	ew = 6
	goto cK
cL:
	eF = m.G5
	*(*int32)(unsafe.Add(a, uint32(eF))) = eE + 1
	E = g
	F = eF
	goto ad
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
	jT = *(*int64)(unsafe.Add(a, uint32(hP)+uint32(_consts[36])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a7 + 18915
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a7 + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a7 + 107899
	hV = m.G16
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	hX = m.Env.PyErr_Format(m, hW, a7+107279, b+32)
	a = m.M
a:
	hN = m.G1
	Fn4659(m, hN+18888, 1123, hN+1823)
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
	hY = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[37])))
	b6 = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[38])))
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
	Fn4659(m, c8+18888, 1124, c8+1823)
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
	hR = Fn4926(m, l3, l1+l2<<2, b+96, b+92, l2, b3, hQ+18915)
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
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a5 + 18915
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a5 + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a5 + 107899
	hS = m.G16
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	hU = m.Env.PyErr_Format(m, hT, a5+107279, b+64)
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
	Fn4659(m, hy+18888, hs, hy+1823)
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
	Fn4659(m, hr+18888, bX, hr+1823)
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
	ig = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[37])))
	ce = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[39])))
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
	cf = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[40])))
	d0 = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < d0 {
		n = cf
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = d0 + 1
	iu = m.G1
	iv = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[40])))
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
	iw = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[37])))
	cg = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[41])))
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
	iD = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[37])))
	ck = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[42])))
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
	iX = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[37])))
	cr = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[43])))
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
	i2 = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[37])))
	cs = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[44])))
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
	i7 = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[37])))
	ct = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[45])))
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
	L = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[46])))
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
	iI = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[37])))
	cl = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[38])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eP + 29282
	iU = m.G34
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	iW = m.Env.PyErr_Format(m, iV, eP+56102, b)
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
	ji = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[47])))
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
	bj = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[48])))
	fG = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[49])))
	if fG < 1 {
		goto aX
	}
	jj = *(*int32)(unsafe.Add(a, uint32(bj)+16))
	if jj != 28 {
		goto aX
	}
	fH = m.G1
	fI = fG + -1
	*(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[49]))) = fI
	N = *(*int32)(unsafe.Add(a, uint32(fH+950452+fI<<2)+3932))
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
	jn = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[50])))
	jo = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[51])))
	jp = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[52])))
	jq = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[53])))
	jr = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[54])))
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
	js = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[37])))
	cz = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[55])))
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
	f0 = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[56])))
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
	Fn4659(m, fV+34303, fU, fV+1823)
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
	jD = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[37])))
	cE = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[42])))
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
	jS = m.Env.PyErr_Format(m, jR, jP+38654, b+16)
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
func Fn5033(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var cF, hw, c, b, cG, hx, hy, cH, hz, hA, hB, cI, hC, bF, hD, aA int32
	var cJ, cK, hE, hF, hG, cL, bG, cM, cN, cO, cP, cQ, a3, cR, hH, hI int32
	var hJ, hK, cS, cT, bH, hL, hM, z, hN, hO, bI, bJ, cU, cV, cW, cX int32
	var aB, cY, Y, cZ, hP, hQ, c0, r, c1, c2, c3, c4, c5, hR, hS, c6 int32
	var c7, c8, c9, da, a4, db, hT, dc, hU, bK, a5, a6, a7, dd, A, aC int32
	var Z, I, aa, hV, hW, de, hX, bL, df, bM, dg, dh, bN, bO, di, dj int32
	var hY, hZ, h0, ab, dk, dl, dm, dn, h1, j, d, J, K, do, h2, h3 int32
	var dp, dq, a8, dr, h4, bP, a9, ds, h5, dt, bQ, du, dv, aD, h6, h7 int32
	var h8, h9, bR, dw, dx, dy, ia, ib, ic, ba, dz, bb, dA, bS, dB, dC int32
	var dD, dE, bT, aE, aF, aG, dF, dG, q, dH, dI, id, dJ, ie, bc, ac int32
	var ig, ad, ih, aH, ii, ij, dK, dL, dM, dN, dO, dP, aI, aJ, S, bd int32
	var dQ, dR, be, dS, dT, bf, dU, dV, ik, ae, il, im, dW, in, dX, io int32
	var ip, B, dY, iq, bU, ir, aK, dZ, d0, is, it, iu, d1, C, iv, d2 int32
	var iw, d3, ix, iy, T, d4, d5, d6, d7, d8, d9, ea, eb, ec, iz, bV int32
	var iA, aL, ed, ee, iB, iC, iD, ef, s, iE, eg, bW, iF, eh, iG, iH int32
	var t, ei, iI, ej, iJ, ek, iK, iL, af, el, em, en, iM, iN, bX, bY int32
	var eo, ep, eq, er, es, ag, et, aM, eu, u, ev, ew, ex, ey, ez, eA int32
	var U, eB, iO, iP, iQ, iR, eC, eD, eE, eF, eG, eH, iS, iT, ah, iU int32
	var eI, eJ, eK, bZ, iV, iW, L, iX, iY, b0, b1, eL, eM, eN, eO, aN int32
	var eP, b2, eQ, iZ, aO, eR, eS, b3, eT, eU, eV, i0, b4, aP, aQ, aR int32
	var b5, eW, eX, b6, i1, i2, v, i3, eY, b7, i4, eZ, i5, i6, D, i7 int32
	var e0, i8, e1, i9, ja, ai, e2, e3, jb, jc, b8, b9, e4, e5, e6, e7 int32
	var ca, e8, e9, aS, w, fa, fb, fc, fd, cb, jd, je, jf, jg, fe, ff int32
	var fg, fh, fi, cc, jh, ji, N, jj, jk, cd, ce, fj, fk, fl, fm, aT int32
	var fn, fo, cf, jl, x, fp, fq, bg, jm, jn, jo, jp, fr, fs, ft, fu int32
	var fv, jq, jr, cg, js, jt, aj, ju, fw, fx, fy, bh, jv, jw, bi, fz int32
	var jx, ak, fA, jy, jz, fB, fC, fD, bj, fE, jA, fF, ch, ci, cj, fG int32
	var fH, p, aU, aV, o, bk, fI, al, fJ, ck, O, jB, jC, fK, jD, cl int32
	var fL, cm, fM, fN, cn, co, fO, fP, jE, jF, jG, fQ, fR, fS, jH, jI int32
	var P, jJ, jK, cp, cq, fT, fU, fV, fW, bl, fX, am, fY, jL, jM, jN int32
	var V, fZ, f0, f1, f2, f3, f4, f5, f6, f7, cr, f8, f9, aW, ga, bm int32
	var gb, gc, gd, jO, cs, jP, aX, ge, gf, jQ, jR, jS, gg, W, jT, gh int32
	var gi, gj, gk, gl, jU, ct, jV, aY, gm, gn, jW, jX, jY, gp, E, jZ int32
	var j0, aZ, a0, gq, gr, cu, cv, gs, gt, bn, X, Q, bo, j1, gu, a1 int32
	var gv, gw, gx, gy, gz, gA, gB, gC, gD, bp, gE, gF, j2, bq, a2, gG int32
	var br, gH, j3, j4, gI, j5, j6, gJ, gK, gL, gM, gN, gO, y, F, G int32
	var R, gP, gQ, cw, gR, j7, gS, cx, gT, j8, gU, cy, gV, j9, gW, bs int32
	var gX, gY, ka, gZ, g0, g1, g2, kb, kc, g3, cz, g4, g5, bt, g6, g7 int32
	var g8, g9, k, l, n, ha, hb, hc, hd, cA, cB, cC, he, hf, kd, ke int32
	var kf, kg, kh, bu, bv, bw, bx, by, cD, an, ao, ap, aq, ar, as, hg int32
	var hh, hi, hj, hk, bz, bA, bB, bC, at, au, av, aw, ax, cE, hl, hm int32
	var e, f, g, h, i, hn, ho, hp, hq, hr, hs, ht, hu, H, ki, hv int32
	var bD, bE, kj, ay, az int32
	_, _, _ = h9, ic, kh
	cF = 0
	hw = m.G0
	c = hw - 64
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = cF
	cG = c + 52
	hx = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch hx {
	case 0:
		goto aY
	case 1:
		goto aZ
	case 2:
		goto a0
	case 3:
		goto a1
	default:
		ay = c
		az = cF
	}
e:
	m.G0 = ay + 64
	return az
n:
	kj = *(*int32)(unsafe.Add(a, uint32(bE)+60))
	ay = bE
	az = kj
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn4670(m, l0)
	a = m.M
	bE = bD
	goto n
c:
	ki = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if ki == 0 {
		bD = c
		goto f
	}
	Fn4949(m, 1)
	a = m.M
	hv = m.G1
	Fn4659(m, hv+4224, H, hv+1823)
	a = m.M
	bD = c
	goto f
a:
	if f == 0 {
		goto o
	}
	hn = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < hn {
		goto o
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ho
	if ho != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	if h == 0 {
		goto p
	}
	hp = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < hp {
		goto p
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = hq
	if hq != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	if i == 0 {
		goto q
	}
	hr = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < hr {
		goto q
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = hs
	if hs != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
q:
	if g == 0 {
		H = e
		goto c
	}
	ht = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ht {
		H = e
		goto c
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = hu
	if hu != 0 {
		H = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	H = e
	goto c
g:
	cE = 0
	hl = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < hl {
		e = au
		f = av
		g = cE
		h = aw
		i = ax
		goto a
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = hm
	if hm != 0 {
		e = au
		f = av
		g = cE
		h = aw
		i = ax
		goto a
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	e = au
	f = av
	g = cE
	h = aw
	i = ax
	goto a
h:
	at = bz
	au = bA
	av = bB
	aw = bC
	ax = 0
	goto g
E:
	hk = 0
	at = hi
	au = hj
	av = d
	aw = hk
	ax = hk
	goto g
i:
	hg = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < hg {
		e = ao
		f = ap
		g = aq
		h = ar
		i = as
		goto a
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = hh
	if hh != 0 {
		e = ao
		f = ap
		g = aq
		h = ar
		i = as
		goto a
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	e = ao
	f = ap
	g = aq
	h = ar
	i = as
	goto a
r:
	cD = 0
	if bu == cD {
		e = bv
		f = bw
		g = bx
		h = by
		i = cD
		goto a
	}
	an = bu
	ao = bv
	ap = bw
	aq = bx
	ar = by
	as = cD
	goto i
s:
	he = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < he {
		goto F
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = hf
	if hf != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
F:
	kd = Fn4931(m)
	a = m.M
	if kd != 0 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = cB
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = cA
	ke = m.G1
	kf = m.G34
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	kh = m.Env.PyErr_Format(m, kg, ke+56102, c+32)
	a = m.M
a2:
	bu = ac
	bv = 1247
	bw = d
	bx = 0
	by = cC
	goto r
G:
	hi = B
	hj = 1248
	goto E
H:
	at = hb
	au = hc
	av = d
	aw = 0
	ax = hd
	goto g
b:
	ha = 0
	e = k
	f = l
	g = n
	h = ha
	i = ha
	goto a
I:
	k = 1249
	l = d
	n = 0
	goto b
J:
	g9 = 0
	e = 1259
	f = p
	g = g9
	h = o
	i = g9
	goto a
K:
	e = 1260
	f = g6
	g = g7
	h = g8
	i = 0
	goto a
L:
	g6 = p
	g7 = 0
	g8 = o
	goto K
a3:
	cw = *(*int32)(unsafe.Add(a, uint32(b)+8))
	gR = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < gR {
		gS = cw
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = gR + 1
	j7 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	gS = j7
a4:
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = gS
	cx = *(*int32)(unsafe.Add(a, uint32(b)+32))
	gT = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < gT {
		gU = cx
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = gT + 1
	j8 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	gU = j8
a5:
	*(*int32)(unsafe.Add(a, uint32(R)+20)) = gU
	cy = *(*int32)(unsafe.Add(a, uint32(b)+16))
	gV = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < gV {
		gW = cy
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = gV + 1
	j9 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	gW = j9
a6:
	*(*int32)(unsafe.Add(a, uint32(R)+24)) = gW
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = F
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bs == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	gX = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < gX {
		goto t
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = gY
	if gY != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	ka = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[57])))
	if gZ == 0 {
		goto a7
	}
	g0 = m.G1
	g1 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[57]))) = g1
	g2 = *(*int32)(unsafe.Add(a, uint32(g0+950452+g1<<2)+uint32(_consts[58])))
	m.Env.X_Py_NewReference(m, g2)
	a = m.M
	bt = g2
a8:
	*(*int32)(unsafe.Add(a, uint32(bt)+8)) = R
	m.Env.PyObject_GC_Track(m, bt)
	a = m.M
	ay = c
	az = bt
	goto e
M:
	k = 1264
	l = gP
	n = gQ
	goto b
d:
	R = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if R != 0 {
		goto a3
	}
	gP = y
	gQ = 0
	goto M
N:
	m.Env.X_Py_Dealloc(m, gL)
	a = m.M
	y = gM
	F = gN
	G = gO
	goto d
O:
	al = fG
	fJ = fH
	ck = fI
P:
	switch ck {
	case 0:
		goto a9
	default:
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	j6 = Fn4952(m, j5, al)
	a = m.M
	if j6 != -1 {
		goto ba
	}
	bu = al
	bv = 1260
	bw = p
	bx = 0
	by = o
	goto r
Q:
	b6 = 1253
	i1 = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[59])))
	v = Fn4654(m, i2)
	a = m.M
	if v == 0 {
		k = b6
		l = d
		n = U
		goto b
	}
	i3 = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[60])))
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	i4 = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	eZ = *(*int32)(unsafe.Add(a, uint32(i4)+72))
	if eZ == 0 {
		goto bb
	}
	i5 = m.T0[eZ].(func(*base.Module, int32, int32) int32)(m, b7, eY)
	a = m.M
	D = i5
bc:
	if D != 0 {
		goto bd
	}
	e = 1254
	f = d
	g = U
	h = 0
	i = v
	goto a
u:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b4
	eW = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < eW {
		y = aP
		F = aQ
		G = aR
		goto d
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = eX
	if eX == 0 {
		gL = b5
		gM = aP
		gN = aQ
		gO = aR
		goto N
	}
	y = aP
	F = aQ
	G = aR
	goto d
R:
	do = *(*int32)(unsafe.Add(a, uint32(j)+4))
	h2 = m.G13
	if do == h2 {
		goto be
	}
	h3 = m.G11
	if do != h3 {
		goto bf
	}
	dp = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if dp != 3 {
		aD = dp
		goto S
	}
	dq = *(*int32)(unsafe.Add(a, uint32(j)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(dq)))
	dr = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < dr {
		bP = dq
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = dr + 1
	h4 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bP = h4
bg:
	a9 = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < ds {
		dt = bP
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = ds + 1
	h5 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	dt = h5
bh:
	bQ = *(*int32)(unsafe.Add(a, uint32(dt)+8))
	du = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if du <= 1073741823 {
		dC = a8
		dD = du
		dE = a9
		bT = bQ
		goto T
	}
	aE = a8
	aF = a9
	aG = bQ
U:
	dF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dF {
		aI = aE
		aJ = aF
		S = aG
		goto j
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dG
	if dG == 0 {
		dM = aE
		dN = j
		dO = aF
		dP = aG
		goto V
	}
	aI = aE
	aJ = aF
	S = aG
j:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aI
	if bd == 0 {
		goto v
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < dQ {
		goto v
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = dR
	if dR != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
v:
	be = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aJ
	if be == 0 {
		goto w
	}
	dS = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < dS {
		goto w
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = dT
	if dT != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
w:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = S
	if bf == 0 {
		ae = S
		goto W
	}
	dU = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < dU {
		ae = S
		goto W
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = dV
	if dV != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
bi:
	ik = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ae = ik
W:
	il = m.G5
	if ae == il {
		y = d
		F = J
		G = K
		goto d
	}
	im = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[60])))
	in = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	dX = *(*int32)(unsafe.Add(a, uint32(in)+72))
	if dX == 0 {
		goto bj
	}
	io = m.T0[dX].(func(*base.Module, int32, int32) int32)(m, ae, dW)
	a = m.M
	B = io
bk:
	if B != 0 {
		goto bl
	}
	k = 1248
	l = d
	n = 0
	goto b
k:
	dk = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dk {
		goto X
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dl
	if dl != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
X:
	dm = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < dn {
		bD = c
		goto f
	}
	h1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(h1))) = dn + 1
	bD = c
	goto f
bm:
	di = m.T0[Z].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	if di != 0 {
		j = di
		d = A
		J = aC
		K = Z
		goto R
	}
	dj = m.Env.PyErr_Occurred(m)
	a = m.M
	if dj == 0 {
		ab = A
		goto k
	}
	hY = m.G15
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	h0 = Fn4694(m, dj, hZ)
	a = m.M
	if h0 != 0 {
		goto bn
	}
	k = 1247
	l = A
	n = 0
	goto b
Y:
	hV = *(*int32)(unsafe.Add(a, uint32(I)+4))
	hW = m.G11
	de = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if hV != hW {
		goto bo
	}
	if de <= aa {
		ab = I
		goto k
	}
	hX = *(*int32)(unsafe.Add(a, uint32(I)+12))
	bL = *(*int32)(unsafe.Add(a, uint32(hX+aa<<2)))
	df = *(*int32)(unsafe.Add(a, uint32(bL)))
	if df < 1073741824 {
		dh = df
		bN = bL
		goto Z
	}
	bO = bL
aa:
	j = bO
	d = I
	J = aa + 1
	K = 0
	goto R
l:
	if Z != 0 {
		goto bm
	}
	I = A
	aa = aC
	goto Y
x:
	hN = *(*int32)(unsafe.Add(a, uint32(z)+4))
	hO = m.G32
	if hN == hO {
		goto bp
	}
	aB = z
	cY = c + 52
	Y = 0
	cZ = -2147483646
bq:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = Y
	hP = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = hP
	hQ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = hQ
	c0 = 0
	r = Fn4655(m, aB, cY, cZ, c0)
	a = m.M
	if Y == c0 {
		goto y
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < c1 {
		goto y
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = c2
	if c2 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
y:
	c3 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < c3 {
		goto ab
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = c4
	if c4 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
ab:
	if r != 0 {
		goto br
	}
	H = 1247
	goto c
ac:
	fG = l2
	fH = hJ
	p = cQ
	aU = hI
	aV = hH
	o = cR
	bk = hK
	fI = 1
	goto O
a1:
	cT = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bH
	if l2 == bH {
		gP = cT
		gQ = bH
		goto M
	}
	hL = *(*int32)(unsafe.Add(a, uint32(b)+44))
	hM = *(*int32)(unsafe.Add(a, uint32(b)+40))
	A = cT
	aC = hM
	Z = hL
	goto l
a0:
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+36))
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a3
	cR = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a3
	if l2 == a3 {
		g6 = cQ
		g7 = a3
		g8 = cR
		goto K
	}
	hH = *(*int32)(unsafe.Add(a, uint32(b)+44))
	hI = *(*int32)(unsafe.Add(a, uint32(b)+40))
	hJ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	hK = *(*int32)(unsafe.Add(a, uint32(b)+56))
	cS = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < cS {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = cS + 1
	goto ac
aZ:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+36))
	cM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cM
	if l2 != 0 {
		goto bs
	}
	k = 1252
	l = bG
	n = cM
	goto b
aY:
	hy = m.G5
	if l2 == hy {
		goto bt
	}
	cH = 1243
	if l2 == 0 {
		H = cH
		goto c
	}
	hz = m.G1
	hA = m.G16
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	m.Env.PyErr_SetString(m, hB, hz+39036)
	a = m.M
	H = cH
	goto c
bt:
	cI = m.G1
	hC = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[37])))
	bF = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[61])))
	hD = *(*int32)(unsafe.Add(a, uint32(bF)+12))
	aA = m.Env.X_PyDict_GetItem_KnownHash(m, hC, bF, hD)
	a = m.M
	if aA == 0 {
		goto bu
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cJ {
		z = aA
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = cJ + 1
	z = aA
	goto x
bu:
	cK = m.Env.PyErr_Occurred(m)
	a = m.M
	if cK == 0 {
		goto ad
	}
	hE = m.G20
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	hG = m.Env.PyErr_GivenExceptionMatches(m, cK, hF)
	a = m.M
	if hG != 0 {
		goto bv
	}
	H = 1247
	goto c
ad:
	cL = Fn4666(m, bF)
	a = m.M
	if cL != 0 {
		z = cL
		goto x
	}
	H = 1247
	goto c
bv:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ad
bs:
	cN = *(*int32)(unsafe.Add(a, uint32(b)+40))
	cO = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cP = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < cP {
		b4 = l2
		aP = bG
		aQ = cN
		aR = cO
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = cP + 1
	b4 = l2
	aP = bG
	aQ = cN
	aR = cO
	goto u
bp:
	bI = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(z)+12))
	cU = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < cU {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = cU + 1
bw:
	cV = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < cV {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = cV + 1
bx:
	cW = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cW {
		goto ae
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cX
	if cX != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ae:
	aB = bI
	cY = c + 48
	Y = bJ
	cZ = 3
	goto bq
br:
	c5 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	hR = m.G11
	if c5 == hR {
		goto by
	}
	hS = m.G13
	if c5 != hS {
		goto bz
	}
by:
	c6 = *(*int32)(unsafe.Add(a, uint32(r)))
	if c6 <= 1073741823 {
		goto bA
	}
	I = r
	aa = 0
	goto Y
af:
	if 1073741823 < bK {
		A = a5
		aC = a6
		Z = a7
		goto l
	}
	dd = bK + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dd
	if dd != 0 {
		A = a5
		aC = a6
		Z = a7
		goto l
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	A = a5
	aC = a6
	Z = a7
	goto l
bz:
	c9 = 1247
	da = 0
	a4 = m.Env.PyObject_GetIter(m, r)
	a = m.M
	if a4 != 0 {
		goto bB
	}
	db = 0
	at = r
	au = c9
	av = db
	aw = da
	ax = db
	goto g
bA:
	c7 = c6 + 1
	*(*int32)(unsafe.Add(a, uint32(r))) = c7
	c8 = 0
	bK = c7
	a5 = r
	a6 = c8
	a7 = c8
	goto af
bB:
	hT = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(hT)+112))
	if dc == 0 {
		bz = r
		bA = c9
		bB = a4
		bC = da
		goto h
	}
	hU = *(*int32)(unsafe.Add(a, uint32(r)))
	bK = hU
	a5 = a4
	a6 = -1
	a7 = dc
	goto af
Z:
	*(*int32)(unsafe.Add(a, uint32(bN))) = dh + 1
	bO = bN
	goto aa
bo:
	if de <= aa {
		ab = I
		goto k
	}
	bM = *(*int32)(unsafe.Add(a, uint32(I+aa<<2+16)))
	dg = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < dg {
		bO = bM
		goto aa
	}
	dh = dg
	bN = bM
	goto Z
bn:
	m.Env.PyErr_Clear(m)
	a = m.M
	ab = A
	goto k
V:
	m.Env.X_Py_Dealloc(m, dN)
	a = m.M
	aI = dM
	aJ = dO
	S = dP
	goto j
bC:
	dH = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dH {
		goto ag
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dI
	if dI != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ag:
	id = m.G1
	dJ = 0
	ie = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(ie)+112))
	ac = m.T0[bc].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	if ac != 0 {
		goto bD
	}
	cA = id + 29282
	cB = 0
	cC = dJ
	goto s
ah:
	hi = j
	hj = 1247
	goto E
bf:
	q = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if q != 0 {
		goto bC
	}
	goto ah
T:
	*(*int32)(unsafe.Add(a, uint32(bT))) = dD + 1
	aE = dC
	aF = dE
	aG = bT
	goto U
bE:
	ba = *(*int32)(unsafe.Add(a, uint32(j)+16))
	dz = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < dz {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = dz + 1
bF:
	bb = *(*int32)(unsafe.Add(a, uint32(j)+20))
	dA = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < dA {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = dA + 1
bG:
	bS = *(*int32)(unsafe.Add(a, uint32(j)+24))
	dB = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741824 <= dB {
		aE = ba
		aF = bb
		aG = bS
		goto U
	}
	dC = ba
	dD = dB
	dE = bb
	bT = bS
	goto T
S:
	if aD < 4 {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 3
	h6 = m.G1
	h7 = m.G34
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	h9 = m.Env.PyErr_Format(m, h8, h6+107363, c)
	a = m.M
	goto ah
be:
	dv = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if dv == 3 {
		goto bE
	}
	aD = dv
	goto S
bH:
	bR = 0
	dw = 1247
	if aD < bR {
		bz = j
		bA = dw
		bB = d
		bC = bR
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aD
	dx = m.G1
	if aD == 1 {
		goto bI
	}
	dy = 29282
bJ:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = dx + dy
	ia = m.G34
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	ic = m.Env.PyErr_Format(m, ib, dx+56102, c+16)
	a = m.M
	bz = j
	bA = dw
	bB = d
	bC = bR
	goto h
bI:
	dy = 107899
	goto bJ
bD:
	ig = m.G1
	ad = m.T0[bc].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	if ad == 0 {
		cA = ig + 107899
		cB = 1
		cC = dJ
		goto s
	}
	ih = m.G1
	aH = m.T0[bc].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	if aH == 0 {
		cA = ih + 29282
		cB = 2
		cC = ad
		goto s
	}
	ii = m.T0[bc].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	ij = Fn4934(m, ii, 3)
	a = m.M
	if !(0 <= ij) {
		an = ac
		ao = 1247
		ap = d
		aq = q
		ar = ad
		as = aH
		goto i
	}
	dK = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dK {
		aI = ac
		aJ = ad
		S = aH
		goto j
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dL
	if dL != 0 {
		aI = ac
		aJ = ad
		S = aH
		goto j
	}
	dM = ac
	dN = q
	dO = ad
	dP = aH
	goto V
bj:
	ip = m.Env.PyObject_GetAttr(m, ae, dW)
	a = m.M
	B = ip
	goto bk
bl:
	dY = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[37])))
	bU = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[62])))
	ir = *(*int32)(unsafe.Add(a, uint32(bU)+12))
	aK = m.Env.X_PyDict_GetItem_KnownHash(m, iq, bU, ir)
	a = m.M
	if aK == 0 {
		goto bK
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < dZ {
		C = aK
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = dZ + 1
	C = aK
ai:
	iv = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[63])))
	iw = *(*int32)(unsafe.Add(a, uint32(C)+4))
	d3 = *(*int32)(unsafe.Add(a, uint32(iw)+72))
	if d3 == 0 {
		goto bL
	}
	ix = m.T0[d3].(func(*base.Module, int32, int32) int32)(m, C, d2)
	a = m.M
	T = ix
bM:
	d4 = 1248
	if T == 0 {
		hb = B
		hc = d4
		hd = C
		goto H
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < d5 {
		goto aj
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = d6
	if d6 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aj:
	d7 = m.Env.PyObject_IsInstance(m, B, T)
	a = m.M
	if d7 == -1 {
		bz = B
		bA = d4
		bB = d
		bC = T
		goto h
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < d8 {
		goto ak
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = d9
	if d9 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ak:
	ea = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ea {
		goto al
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = eb
	if eb != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
al:
	if d7 == 0 {
		y = d
		F = J
		G = K
		goto d
	}
	ec = m.G1
	iz = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[37])))
	bV = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[64])))
	iA = *(*int32)(unsafe.Add(a, uint32(bV)+12))
	aL = m.Env.X_PyDict_GetItem_KnownHash(m, iz, bV, iA)
	a = m.M
	if aL == 0 {
		goto bN
	}
	ed = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ed {
		s = aL
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = ed + 1
	s = aL
am:
	iE = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[60])))
	bW = *(*int32)(unsafe.Add(a, uint32(b)+16))
	iF = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	eh = *(*int32)(unsafe.Add(a, uint32(iF)+72))
	if eh == 0 {
		goto bO
	}
	iG = m.T0[eh].(func(*base.Module, int32, int32) int32)(m, bW, eg)
	a = m.M
	t = iG
bP:
	if t != 0 {
		goto bQ
	}
	ei = 0
	e = 1250
	f = d
	g = ei
	h = ei
	i = s
	goto a
bK:
	d0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d0 == 0 {
		goto bR
	}
	is = m.G20
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	iu = m.Env.PyErr_GivenExceptionMatches(m, d0, it)
	a = m.M
	if iu == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bR:
	d1 = Fn4666(m, bU)
	a = m.M
	if d1 == 0 {
		goto G
	}
	C = d1
	goto ai
bL:
	iy = m.Env.PyObject_GetAttr(m, C, d2)
	a = m.M
	T = iy
	goto bM
bN:
	ee = m.Env.PyErr_Occurred(m)
	a = m.M
	if ee == 0 {
		goto bS
	}
	iB = m.G20
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	iD = m.Env.PyErr_GivenExceptionMatches(m, ee, iC)
	a = m.M
	if iD == 0 {
		goto I
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bS:
	ef = Fn4666(m, bV)
	a = m.M
	if ef == 0 {
		goto I
	}
	s = ef
	goto am
bO:
	iH = m.Env.PyObject_GetAttr(m, bW, eg)
	a = m.M
	t = iH
	goto bP
bQ:
	iI = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[65])))
	iJ = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ek = *(*int32)(unsafe.Add(a, uint32(iJ)+72))
	if ek == 0 {
		goto bT
	}
	iK = m.T0[ek].(func(*base.Module, int32, int32) int32)(m, t, ej)
	a = m.M
	af = iK
bU:
	if af != 0 {
		goto bV
	}
	el = 0
	an = t
	ao = 1250
	ap = d
	aq = el
	ar = el
	as = s
	goto i
bT:
	iL = m.Env.PyObject_GetAttr(m, t, ej)
	a = m.M
	af = iL
	goto bU
bV:
	em = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < em {
		goto an
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = en
	if en != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
an:
	iM = *(*int32)(unsafe.Add(a, uint32(s)+4))
	iN = m.G32
	if iM == iN {
		goto bW
	}
	es = -2147483647
	ag = 0
	et = c + 52
	aM = s
bX:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = af
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ag
	eu = 0
	u = Fn4655(m, aM, et, es, eu)
	a = m.M
	if ag == eu {
		goto z
	}
	ev = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ev {
		goto z
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ew
	if ew != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
z:
	ex = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ex {
		goto ao
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ey
	if ey != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ao:
	ez = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < ez {
		goto ap
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = eA
	if eA != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
ap:
	U = 0
	eB = 1249
	if u == U {
		k = eB
		l = d
		n = U
		goto b
	}
	iO = m.G26
	if u == iO {
		goto aq
	}
	iP = m.G14
	if u == iP {
		goto aq
	}
	iQ = m.G5
	if u != iQ {
		goto bY
	}
aq:
	iR = m.G26
	eE = base.B2i32(u == iR)
bZ:
	eF = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eF {
		goto ar
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eG
	if eG != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ar:
	if eE == 0 {
		goto Q
	}
	eH = 1251
	iS = m.G1
	iT = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[66])))
	ah = Fn4654(m, iT)
	a = m.M
	if ah == 0 {
		k = eH
		l = d
		n = U
		goto b
	}
	iU = *(*int32)(unsafe.Add(a, uint32(b)+32))
	eI = m.Env.PyObject_IsInstance(m, iU, ah)
	a = m.M
	if eI != -1 {
		goto b0
	}
	e = eH
	f = d
	g = U
	h = ah
	i = 0
	goto a
bW:
	bX = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(s)+12))
	eo = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < eo {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = eo + 1
b1:
	ep = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < ep {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = ep + 1
b2:
	eq = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eq {
		goto as
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = er
	if er != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
as:
	es = 2
	ag = bY
	et = c + 48
	aM = bX
	goto bX
bY:
	eC = 0
	eD = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	if eC <= eD {
		eE = eD
		goto bZ
	}
	e = eB
	f = d
	g = 0
	h = u
	i = eC
	goto a
b0:
	eJ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < eJ {
		goto at
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = eK
	if eK != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
at:
	if eI == 0 {
		goto Q
	}
	bZ = 1252
	iV = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[67])))
	L = Fn4654(m, iW)
	a = m.M
	if L == 0 {
		k = bZ
		l = d
		n = U
		goto b
	}
	iX = *(*int32)(unsafe.Add(a, uint32(L)+4))
	iY = m.G32
	if iX == iY {
		goto b3
	}
	aN = L
	eP = c + 52
	b2 = 0
	eQ = -2147483647
b4:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = b2
	iZ = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = iZ
	aO = Fn4655(m, aN, eP, eQ, 0)
	a = m.M
	Fn4616(m, b2)
	a = m.M
	eR = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < eR {
		goto au
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = eS
	if eS != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
au:
	b3 = 0
	if aO == b3 {
		k = bZ
		l = d
		n = b3
		goto b
	}
	eT = Fn4994(m, l0, aO, c+60)
	a = m.M
	eU = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < eU {
		goto av
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = eV
	if eV != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
av:
	if eT == 1 {
		goto b5
	}
	if eT != 0 {
		k = bZ
		l = d
		n = b3
		goto b
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = 0
	b4 = i0
	aP = d
	aQ = J
	aR = K
	goto u
b3:
	b0 = *(*int32)(unsafe.Add(a, uint32(L)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(L)+12))
	eL = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < eL {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = eL + 1
b6:
	eM = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < eM {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = eM + 1
b7:
	eN = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < eN {
		goto aw
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = eO
	if eO != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aw:
	aN = b0
	eP = c + 48
	b2 = b1
	eQ = 2
	goto b4
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	Fn4681(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	bE = c
	goto n
bb:
	i6 = m.Env.PyObject_GetAttr(m, b7, eY)
	a = m.M
	D = i6
	goto bc
bd:
	i7 = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[65])))
	i8 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	e1 = *(*int32)(unsafe.Add(a, uint32(i8)+72))
	if e1 == 0 {
		goto b8
	}
	i9 = m.T0[e1].(func(*base.Module, int32, int32) int32)(m, D, e0)
	a = m.M
	ai = i9
b9:
	if ai != 0 {
		goto ca
	}
	hb = D
	hc = 1254
	hd = v
	goto H
b8:
	ja = m.Env.PyObject_GetAttr(m, D, e0)
	a = m.M
	ai = ja
	goto b9
ca:
	e2 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < e2 {
		goto ax
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = e3
	if e3 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ax:
	jb = *(*int32)(unsafe.Add(a, uint32(v)+4))
	jc = m.G32
	if jb == jc {
		goto cb
	}
	ca = 0
	e8 = c + 52
	e9 = -2147483647
	aS = v
cc:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ca
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ai
	w = Fn4655(m, aS, e8, e9, 0)
	a = m.M
	Fn4616(m, ca)
	a = m.M
	fa = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < fa {
		goto ay
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = fb
	if fb != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
ay:
	fc = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < fc {
		goto az
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = fd
	if fd != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
az:
	cb = 0
	if w == cb {
		k = b6
		l = d
		n = cb
		goto b
	}
	jd = m.G26
	if w == jd {
		goto aA
	}
	je = m.G14
	if w == je {
		goto aA
	}
	jf = m.G5
	if w != jf {
		goto cd
	}
aA:
	jg = m.G26
	fg = base.B2i32(w == jg)
ce:
	fh = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fh {
		goto aB
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fi
	if fi != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aB:
	if fg == 0 {
		y = d
		F = J
		G = K
		goto d
	}
	cc = 1255
	jh = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[68])))
	N = Fn4654(m, ji)
	a = m.M
	if N == 0 {
		k = cc
		l = d
		n = cb
		goto b
	}
	jj = *(*int32)(unsafe.Add(a, uint32(N)+4))
	jk = m.G32
	if jj == jk {
		goto cf
	}
	aT = N
	fn = -2147483647
	fo = c + 52
	cf = 0
cg:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = cf
	jl = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = jl
	x = Fn4655(m, aT, fo, fn, 0)
	a = m.M
	Fn4616(m, cf)
	a = m.M
	fp = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fp {
		goto aC
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = fq
	if fq != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aC:
	bg = 0
	if x == bg {
		k = cc
		l = d
		n = bg
		goto b
	}
	jm = m.G26
	if x == jm {
		goto aD
	}
	jn = m.G14
	if x == jn {
		goto aD
	}
	jo = m.G5
	if x != jo {
		goto ch
	}
aD:
	jp = m.G26
	ft = base.B2i32(x == jp)
ci:
	fu = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fu {
		goto aE
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fv
	if fv != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aE:
	if ft == 0 {
		y = d
		F = J
		G = K
		goto d
	}
	jq = m.G1
	jr = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[69])))
	if jr == 0 {
		goto aF
	}
	cg = 1256
	js = m.G1
	jt = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[70])))
	aj = Fn4654(m, jt)
	a = m.M
	if aj == 0 {
		k = cg
		l = d
		n = bg
		goto b
	}
	ju = *(*int32)(unsafe.Add(a, uint32(b)+32))
	fw = m.Env.PyObject_IsInstance(m, ju, aj)
	a = m.M
	if fw != -1 {
		goto cj
	}
	e = cg
	f = d
	g = bg
	h = aj
	i = 0
	goto a
cb:
	b8 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	e4 = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < e4 {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = e4 + 1
ck:
	e5 = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < e5 {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = e5 + 1
cl:
	e6 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < e6 {
		goto aG
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = e7
	if e7 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aG:
	ca = b9
	e8 = c + 48
	e9 = 2
	aS = b8
	goto cc
cd:
	fe = 0
	ff = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	if fe <= ff {
		fg = ff
		goto ce
	}
	e = b6
	f = d
	g = 0
	h = w
	i = fe
	goto a
cf:
	cd = *(*int32)(unsafe.Add(a, uint32(N)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(N)+12))
	fj = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < fj {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = fj + 1
cm:
	fk = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < fk {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = fk + 1
cn:
	fl = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fl {
		goto aH
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fm
	if fm != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aH:
	aT = cd
	fn = 2
	fo = c + 48
	cf = ce
	goto cg
ch:
	fr = 0
	fs = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	if fr <= fs {
		ft = fs
		goto ci
	}
	e = cc
	f = d
	g = 0
	h = x
	i = fr
	goto a
aF:
	bi = 0
	fz = m.Env.PyList_New(m, bi)
	a = m.M
	if fz != 0 {
		goto co
	}
	k = 1257
	l = d
	n = bi
	goto b
cj:
	fx = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < fx {
		goto aI
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = fy
	if fy != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aI:
	if fw != 0 {
		goto aF
	}
	bh = 0
	jv = m.G12
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	Fn4693(m, jw, bh, bh, bh)
	a = m.M
	k = cg
	l = d
	n = bh
	goto b
co:
	jx = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fz
	Fn4616(m, jx)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(b)+32))
	fA = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	jy = m.G11
	if fA == jy {
		goto cp
	}
	jz = m.G13
	if fA != jz {
		goto cq
	}
cp:
	fB = *(*int32)(unsafe.Add(a, uint32(ak)))
	if fB <= 1073741823 {
		goto cr
	}
	ch = 0
	ci = ak
	cj = 0
aJ:
	fG = t
	fH = ch
	p = d
	aU = J
	aV = K
	o = ci
	bk = cj
	fI = 0
	goto O
cq:
	fD = 1258
	bj = m.Env.PyObject_GetIter(m, ak)
	a = m.M
	if bj == 0 {
		k = fD
		l = d
		n = bi
		goto b
	}
	fE = 0
	jA = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	fF = *(*int32)(unsafe.Add(a, uint32(jA)+112))
	if fF == fE {
		e = fD
		f = d
		g = bi
		h = bj
		i = fE
		goto a
	}
	ch = -1
	ci = bj
	cj = fF
	goto aJ
cr:
	*(*int32)(unsafe.Add(a, uint32(ak))) = fB + 1
	fC = 0
	ch = fC
	ci = ak
	cj = fC
	goto aJ
a9:
	O = fJ
aK:
	if bk != 0 {
		goto cs
	}
	jB = *(*int32)(unsafe.Add(a, uint32(o)+4))
	jC = m.G11
	fK = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if jB != jC {
		goto ct
	}
	if fK <= O {
		goto m
	}
	jD = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cl = *(*int32)(unsafe.Add(a, uint32(jD+O<<2)))
	fL = *(*int32)(unsafe.Add(a, uint32(cl)))
	if fL < 1073741824 {
		fN = fL
		cn = cl
		goto aL
	}
	co = cl
aM:
	aW = O + 1
	ga = co
cu:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ga
	if bm == 0 {
		goto A
	}
	gb = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < gb {
		goto A
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = gc
	if gc != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
A:
	gd = m.G1
	jO = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[37])))
	cs = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[66])))
	jP = *(*int32)(unsafe.Add(a, uint32(cs)+12))
	aX = m.Env.X_PyDict_GetItem_KnownHash(m, jO, cs, jP)
	a = m.M
	if aX == 0 {
		goto cv
	}
	ge = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < ge {
		W = aX
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = ge + 1
	W = aX
aN:
	jT = *(*int32)(unsafe.Add(a, uint32(b)+28))
	gh = m.Env.PyObject_IsInstance(m, jT, W)
	a = m.M
	if gh != -1 {
		goto cw
	}
	gi = 0
	an = W
	ao = 1259
	ap = p
	aq = gi
	ar = o
	as = gi
	goto i
cx:
	gI = 0
	e = 1262
	f = p
	g = gI
	h = o
	i = gI
	goto a
m:
	fR = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fR {
		goto aO
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fS
	if fS != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aO:
	jH = m.G1
	jI = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[71])))
	P = Fn4654(m, jI)
	a = m.M
	if P != 0 {
		goto cy
	}
	k = 1263
	l = p
	n = 0
	goto b
cs:
	fO = m.T0[bk].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if fO != 0 {
		aW = O
		ga = fO
		goto cu
	}
	fP = m.Env.PyErr_Occurred(m)
	a = m.M
	if fP == 0 {
		goto m
	}
	jE = m.G15
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	jG = Fn4694(m, fP, jF)
	a = m.M
	if jG != 0 {
		goto cz
	}
	fQ = 0
	e = 1258
	f = p
	g = fQ
	h = o
	i = fQ
	goto a
aL:
	*(*int32)(unsafe.Add(a, uint32(cn))) = fN + 1
	co = cn
	goto aM
ct:
	if fK <= O {
		goto m
	}
	cm = *(*int32)(unsafe.Add(a, uint32(o+16+O<<2)))
	fM = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < fM {
		co = cm
		goto aM
	}
	fN = fM
	cn = cm
	goto aL
cz:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto m
cy:
	jJ = *(*int32)(unsafe.Add(a, uint32(P)+4))
	jK = m.G32
	if jJ == jK {
		goto cA
	}
	bl = 0
	fX = cG
	am = P
	fY = -2147483648
cB:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bl
	jL = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = jL
	jM = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = jM
	jN = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[72])))
	if V == 0 {
		f6 = bl
		f7 = am
		goto cC
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fZ {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = fZ + 1
cD:
	f0 = m.Env.PyObject_Vectorcall(m, am, fX, fY, V)
	a = m.M
	Fn4616(m, bl)
	a = m.M
	f1 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < f1 {
		goto aP
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = f2
	if f2 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aP:
	f3 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < f3 {
		goto aQ
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = f4
	if f4 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aQ:
	if f0 != 0 {
		goto cE
	}
	f5 = 0
	f6 = f5
	f7 = f5
cC:
	bu = f6
	bv = 1263
	bw = p
	bx = f7
	by = 0
	goto r
cA:
	cp = *(*int32)(unsafe.Add(a, uint32(P)+8))
	cq = *(*int32)(unsafe.Add(a, uint32(P)+12))
	fT = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < fT {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = fT + 1
cF:
	fU = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < fU {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = fU + 1
cG:
	fV = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fV {
		goto aR
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fW
	if fW != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aR:
	bl = cq
	fX = c + 48
	am = cp
	fY = 1
	goto cB
cE:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f0
	f8 = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < f8 {
		y = p
		F = aU
		G = aV
		goto d
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = f9
	if f9 != 0 {
		y = p
		F = aU
		G = aV
		goto d
	}
	gL = cr
	gM = p
	gN = aU
	gO = aV
	goto N
cv:
	gf = m.Env.PyErr_Occurred(m)
	a = m.M
	if gf == 0 {
		goto cH
	}
	jQ = m.G20
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	jS = m.Env.PyErr_GivenExceptionMatches(m, gf, jR)
	a = m.M
	if jS == 0 {
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cH:
	gg = Fn4666(m, cs)
	a = m.M
	if gg == 0 {
		goto J
	}
	W = gg
	goto aN
cw:
	gj = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gj {
		goto aS
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = gk
	if gk != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aS:
	if gh == 0 {
		goto cI
	}
	gl = m.G1
	jU = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[37])))
	ct = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[67])))
	jV = *(*int32)(unsafe.Add(a, uint32(ct)+12))
	aY = m.Env.X_PyDict_GetItem_KnownHash(m, jU, ct, jV)
	a = m.M
	if aY == 0 {
		goto cJ
	}
	gm = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < gm {
		E = aY
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = gm + 1
	E = aY
aT:
	jZ = *(*int32)(unsafe.Add(a, uint32(E)+4))
	j0 = m.G32
	if jZ == j0 {
		goto cK
	}
	bn = -2147483647
	X = E
	Q = 0
	bo = cG
B:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = Q
	j1 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = j1
	gu = 0
	a1 = Fn4655(m, X, bo, bn, gu)
	a = m.M
	if Q == gu {
		goto C
	}
	gv = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < gv {
		goto C
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = gw
	if gw != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
C:
	gx = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gx {
		goto aU
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = gy
	if gy != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aU:
	gz = 0
	gA = 1260
	if a1 != 0 {
		goto cL
	}
	e = gA
	f = p
	g = gz
	h = o
	i = 0
	goto a
cI:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+28))
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	gG = *(*int32)(unsafe.Add(a, uint32(a2)+16))
	br = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	if gG <= br {
		goto aV
	}
	if br <= gG>>1 {
		goto aV
	}
	gH = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < gH {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = gH + 1
cM:
	*(*int32)(unsafe.Add(a, uint32(a2)+8)) = br + 1
	j3 = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	*(*int32)(unsafe.Add(a, uint32(j3+br<<2))) = bq
	O = aW
	goto aK
cJ:
	gn = m.Env.PyErr_Occurred(m)
	a = m.M
	if gn == 0 {
		goto cN
	}
	jW = m.G20
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	jY = m.Env.PyErr_GivenExceptionMatches(m, gn, jX)
	a = m.M
	if jY == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cN:
	gp = Fn4666(m, ct)
	a = m.M
	if gp == 0 {
		goto L
	}
	E = gp
	goto aT
cK:
	aZ = *(*int32)(unsafe.Add(a, uint32(E)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	gq = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < gq {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = gq + 1
cO:
	gr = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < gr {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = gr + 1
cP:
	cu = 2
	cv = c + 48
	gs = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < gs {
		bn = cu
		X = aZ
		Q = a0
		bo = cv
		goto B
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = gt
	if gt != 0 {
		bn = cu
		X = aZ
		Q = a0
		bo = cv
		goto B
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	bn = cu
	X = aZ
	Q = a0
	bo = cv
	goto B
cL:
	gB = Fn4994(m, l0, a1, c+60)
	a = m.M
	gC = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < gC {
		goto aW
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = gD
	if gD != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
aW:
	if gB == 1 {
		goto cQ
	}
	if gB != 0 {
		e = gA
		f = p
		g = gz
		h = o
		i = 0
		goto a
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = 0
	al = j2
	fJ = aW
	ck = 1
	goto P
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aW
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bp == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	gE = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < gE {
		goto D
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = gF
	if gF != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	bE = c
	goto n
aV:
	j4 = m.Env.PyList_Append(m, a2, bq)
	a = m.M
	if j4 != -1 {
		O = aW
		goto aK
	}
	goto cx
ba:
	gJ = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < gJ {
		goto aX
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = gK
	if gK != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aX:
	ck = 0
	goto P
a7:
	kb = m.G1
	kc = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[73])))
	g3 = m.Env.X_PyObject_GC_New(m, kc)
	a = m.M
	if g3 != 0 {
		bt = g3
		goto a8
	}
	cz = 0
	g4 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < g4 {
		ay = c
		az = cz
		goto e
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = g5
	if g5 != 0 {
		ay = c
		az = cz
		goto e
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	ay = c
	az = cz
	goto e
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
	base.MemoryCopy(m, b+64, fd+820640, int32(72))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 42320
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
	c0 = B + 29282
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c0
	g2 = m.G16
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	g4 = m.Env.PyErr_Format(m, g3, B+107279, b)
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
	Fn6255(m, c4+42304, 435, c4+2714)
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
	Fn6255(m, e5+42304, e, e5+2714)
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
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[76])))
	if g7 == 0 {
		goto I
	}
	g8 = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[79])))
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
	he = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[83])))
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
	ac = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[74])))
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
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[75])))
	if cV < 1 {
		goto K
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	if gZ != 92 {
		goto K
	}
	cW = m.G1
	cX = cV + -1
	*(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[75]))) = cX
	ad = *(*int32)(unsafe.Add(a, uint32(cW+965924+cX<<2)+uint32(_consts[84])))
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
	ff = Fn6687(m, l3, l1+l2<<2, b+64, aC, b+144, l2, ak, fe+42320, aC)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Z + 42320
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Z + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Z + 107899
	f6 = m.G16
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	f8 = m.Env.PyErr_Format(m, f7, Z+107279, b+32)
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
	c0 = B + 107899
	goto aL
I:
	dw = m.G1
	hh = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[77])))
	bh = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[78])))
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
	dA = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[79])))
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
	dU = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[85])))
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
	hL = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[77])))
	bm = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[80])))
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
	ek = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[86])))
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
	hA = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[77])))
	bl = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[87])))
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
	d0 = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[88])))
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
	hV = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[77])))
	bq = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[81])))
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
	h0 = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[77])))
	br = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[82])))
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
	h8 = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[77])))
	bu = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[80])))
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
	eT = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[86])))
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
	ii = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[89])))
	ij = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[90])))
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
	il = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[91])))
	im = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[92])))
	in = m.Env.PyDict_SetItem(m, g, il, im)
	a = m.M
	if in < by {
		u = bx
		o = g
		v = by
		goto b
	}
	T = m.G1
	io = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[93])))
	ip = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[94])))
	iq = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[77])))
	ir = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[95])))
	j = Fn6233(m, T+820712, 8, io, c, ip, iq, ir)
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
func Fn6771(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ae, fY, b, c, fZ, f0, bd, bX, f1, f2, f3, bY, bZ, f4, be, f5 int32
	var af, b0, b1, f6, f7, f8, b2, bf, bg, bh, b3, J, K, L, N, f9 int32
	var b4, bi, ga, b5, gb, gc, l, b6, b7, b8, gd, ge, ag, b9, bj, ca int32
	var cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, gf, gg, cn, gh int32
	var bk, bl, bm, co, cp, cq, O, gi, cr, gj, cs, gk, gl, o, u, ct int32
	var cu, cv, cw, cx, cy, gm, gn, gp, gq, gr, gs, gt, n, cz, cA, gu int32
	var gv, aI, aJ, cB, cC, cD, cE, V, ah, cF, cG, cH, gw, P, cI, cJ int32
	var cK, cL, cM, cN, cO, cP, g, cQ, gx, gy, cR, cS, ai, cT, gz, cU int32
	var bn, cV, cW, aj, gA, gB, gC, gD, bo, cX, cY, gE, gF, gG, ak, cZ int32
	var bp, c0, c1, bq, c2, al, am, c3, c4, j, c5, c6, br, gH, bs, aK int32
	var bt, c7, c8, c9, bu, gI, da, db, gJ, gK, gL, gM, gN, dc, dd, aL int32
	var aM, de, D, bv, df, dg, gO, gP, gQ, an, gR, gS, gT, gU, bw, ao int32
	var dh, gV, gW, E, gX, di, gY, dj, gZ, g0, Q, bx, by, dk, dl, g1 int32
	var v, dm, dn, g2, g3, aN, aO, do, dp, dq, dr, bz, ap, ds, dt, du int32
	var g4, F, dv, f, dw, dx, dy, dz, dA, g5, g6, dB, dC, aq, dD, g7 int32
	var dE, bA, dF, dG, ar, g8, g9, ha, hb, dH, dI, dJ, hc, hd, he, as int32
	var dK, bB, dL, bC, dM, dN, at, au, dO, dP, k, dQ, dR, dS, hf, bD int32
	var aP, bE, dT, hg, hh, dU, dV, aQ, aR, aS, bF, w, dW, hi, hj, hk int32
	var av, hl, hm, hn, ho, aT, aw, dX, hp, hq, G, hr, dY, hs, dZ, ht int32
	var hu, p, d0, d1, d2, hv, hw, aU, bG, d3, d4, d5, d6, bH, ax, d7 int32
	var d8, d9, ay, ea, eb, bI, hx, hy, W, hz, hA, x, hB, hC, aV, bJ int32
	var ec, ed, ee, ef, az, eg, bK, eh, ei, X, ej, ek, el, em, en, eo int32
	var hD, hE, q, aA, aB, ep, eq, hF, bL, R, hG, er, bM, es, bN, et int32
	var hH, aW, aX, aY, eu, hI, hJ, hK, aZ, ev, ew, ex, ey, S, ez, hL int32
	var hM, hN, aC, eA, eB, eC, eD, bO, eE, hO, aD, a0, eF, eG, hP, eH int32
	var eI, eJ, eK, hQ, hR, eL, bP, eM, eN, Y, bQ, bR, eO, eP, a1, y int32
	var z, r, A, aE, eQ, hS, hT, hU, Z, hV, eR, hW, hX, hY, eS, hZ int32
	var h0, h1, h2, T, eT, eU, eV, eW, eX, eY, eZ, h3, e0, h4, h5, e1 int32
	var h6, s, H, aF, aa, I, h7, h8, h9, ia, ib, bS, e2, e3, ic, id int32
	var ie, ig, bT, B, ab, C, e4, a2, e5, e6, e7, e8, aG, a3, e9, fa int32
	var a4, fb, fc, fd, a5, fe, ff, fg, a6, fh, fi, fj, a7, fk, fl, fm int32
	var fn, fo, fp, fq, fr, fs, h, ih, ft, ii, fu, ij, ik, il, fv, im int32
	var in, io, ip, U, fw, fx, bU, fy, fz, fA, fB, fC, iq, a8, fD, fE int32
	var bV, bW, fF, fG, fH, ir, fI, fJ, fK, fL, is, fM, fN, it, iu, iv int32
	var d, e, a9, fO, fP, i, t, ba, fQ, fR, bb, fS, fT, fU, fV, iw int32
	var fW, aH, ix, ac, ad int32
	var fX, bc int64
	_, _, _, _, _, _ = gD, gG, gL, hb, he, iv
	ae = 0
	fY = m.G0
	b = fY - 128
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ae
	fZ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch fZ {
	case 0:
		goto aI
	case 1:
		goto aJ
	case 2:
		goto aK
	case 3:
		goto aL
	case 4:
		goto aM
	default:
		ac = b
		ad = ae
	}
e:
	m.G0 = ac + 128
	return ad
h:
	ix = *(*int32)(unsafe.Add(a, uint32(aH)+124))
	ac = aH
	ad = ix
	goto e
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6268(m, l0)
	a = m.M
	aH = b
	goto h
b:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ba == 0 {
		goto k
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < fQ {
		goto k
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = fR
	if fR != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
k:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bb == 0 {
		goto l
	}
	fS = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < fS {
		goto l
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = fT
	if fT != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
l:
	if i == 0 {
		goto m
	}
	fU = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fU {
		goto m
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fV
	if fV != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
m:
	iw = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if iw == 0 {
		goto i
	}
	Fn6696(m, 1)
	a = m.M
	fW = m.G1
	Fn6255(m, fW+52203, t, fW+2714)
	a = m.M
	goto i
a:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if a9 == 0 {
		i = d
		t = e
		goto b
	}
	fO = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < fO {
		i = d
		t = e
		goto b
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = fP
	if fP != 0 {
		i = d
		t = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
	i = d
	t = e
	goto b
G:
	fJ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fJ {
		goto H
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fK
	if fK != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
H:
	fL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fL
	is = Fn6738(m)
	a = m.M
	if is != 0 {
		i = fL
		t = dQ
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fI
	fM = m.G1
	if aP != 0 {
		goto aN
	}
	fN = 29282
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fM + fN
	it = m.G34
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	iv = m.Env.PyErr_Format(m, iu, fM+56102, b+32)
	a = m.M
	d = 0
	e = 670
	goto a
f:
	fG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fG
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	if 1073741823 < fH {
		goto i
	}
	ir = m.G5
	*(*int32)(unsafe.Add(a, uint32(ir))) = fH + 1
	goto i
I:
	if 1073741823 < bW {
		goto f
	}
	fF = bW + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = fF
	if fF != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
	goto f
c:
	if h == 0 {
		goto f
	}
	ih = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[96])))
	ii = *(*int32)(unsafe.Add(a, uint32(h)+4))
	fu = *(*int32)(unsafe.Add(a, uint32(ii)+64))
	if fu != 0 {
		goto aP
	}
	ij = m.Env.PyObject_Call(m, h, ft, int32(0))
	a = m.M
	U = ij
J:
	fw = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fw {
		goto K
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fx
	if fx != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
K:
	bU = 0
	fy = 689
	if U == bU {
		d = bU
		e = fy
		goto a
	}
	fz = Fn6701(m, l0, U, b+124)
	a = m.M
	fA = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fA {
		goto L
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fB
	if fB != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
L:
	if fz == 1 {
		goto aQ
	}
	if fz != 0 {
		d = bU
		e = fy
		goto a
	}
	fC = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	iq = *(*int32)(unsafe.Add(a, uint32(fC)))
	bV = fC
	bW = iq
	goto I
M:
	m.Env.X_Py_Dealloc(m, fs)
	a = m.M
	h = fr
	goto c
aR:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if a4 == 0 {
		goto n
	}
	fb = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fb {
		goto n
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fc
	if fc != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
n:
	fd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = fd
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if a5 == fd {
		goto o
	}
	fe = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fe {
		goto o
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = ff
	if ff != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
o:
	fg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fg
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if a6 == fg {
		goto p
	}
	fh = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < fh {
		goto p
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = fi
	if fi != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
p:
	fj = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	a7 = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = aF
	fk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fk
	if a7 == fk {
		goto q
	}
	fl = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < fl {
		goto q
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = fm
	if fm != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
q:
	if H == 0 {
		goto r
	}
	fn = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fn {
		goto r
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fo
	if fo != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
r:
	if I == 0 {
		h = aa
		goto c
	}
	fp = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fp {
		h = aa
		goto c
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fq
	if fq != 0 {
		h = aa
		goto c
	}
	fr = aa
	fs = I
	goto M
d:
	e4 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	a2 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = ab
	if a2 == 0 {
		goto s
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < e5 {
		goto s
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = e6
	if e6 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
s:
	if B == 0 {
		goto t
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < e7 {
		goto t
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = e8
	if e8 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
t:
	aG = 0
	a3 = 689
	if C == aG {
		d = aG
		e = a3
		goto a
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < e9 {
		d = aG
		e = a3
		goto a
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fa
	if fa != 0 {
		d = aG
		e = a3
		goto a
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	d = aG
	e = a3
	goto a
u:
	h7 = m.G26
	if s == h7 {
		goto N
	}
	h8 = m.G14
	if s == h8 {
		goto N
	}
	h9 = m.G5
	if s != h9 {
		goto aS
	}
N:
	ia = m.G26
	bS = base.B2i32(s == ia)
aT:
	e2 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < e2 {
		goto O
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = e3
	if e3 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
O:
	if bS < 0 {
		B = H
		ab = aF
		C = I
		goto d
	}
	if bS != 0 {
		goto aR
	}
	ic = m.Env.PyThreadState_Get(m)
	a = m.M
	id = *(*int32)(unsafe.Add(a, uint32(b)+112))
	ie = *(*int32)(unsafe.Add(a, uint32(b)+120))
	ig = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn6286(m, ic, id, ie, ig)
	a = m.M
	bT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bT
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bT
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bT
	B = H
	ab = aF
	C = I
	goto d
g:
	eQ = m.G1
	Fn6255(m, eQ+52163, aE, eQ+2714)
	a = m.M
	Fn6697(m, l1, b+112, b+120, b+116)
	a = m.M
	hS = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = hS
	hT = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = hT
	hU = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = hU
	Z = m.Env.PyTuple_FromArray(m, b+100, int32(3))
	a = m.M
	if Z == 0 {
		B = y
		ab = z
		C = A
		goto d
	}
	hV = *(*int32)(unsafe.Add(a, uint32(r)+4))
	eR = *(*int32)(unsafe.Add(a, uint32(hV)+64))
	if eR != 0 {
		goto aU
	}
	hW = m.Env.PyObject_Call(m, r, Z, int32(0))
	a = m.M
	T = hW
P:
	eT = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eT {
		goto Q
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eU
	if eU != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
Q:
	eV = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < eV {
		goto R
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = eW
	if eW != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
R:
	if T == 0 {
		B = y
		ab = z
		C = A
		goto d
	}
	eX = Fn6701(m, l0, T, b+124)
	a = m.M
	eY = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eY {
		goto S
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = eZ
	if eZ != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
S:
	if eX == 1 {
		goto aV
	}
	if eX != 0 {
		B = y
		ab = z
		C = A
		goto d
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	e0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = e0
	s = h3
	H = y
	aF = z
	aa = e0
	I = A
	goto u
T:
	*(*int32)(unsafe.Add(a, uint32(a1)+8)) = aD
	m.Env.PyObject_GC_Track(m, a1)
	a = m.M
	ac = b
	ad = a1
	goto e
j:
	bQ = 0
	bR = 689
	eO = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < eO {
		d = bQ
		e = bR
		goto a
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = eP
	if eP != 0 {
		d = bQ
		e = bR
		goto a
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	d = bQ
	e = bR
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	ep = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < ep {
		goto U
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = eq
	if eq != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
U:
	hF = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	bL = hF
aW:
	R = *(*int32)(unsafe.Add(a, uint32(bL)))
	if R == 0 {
		goto aX
	}
	hG = m.G5
	if R != hG {
		goto aY
	}
aX:
	er = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	if er != 0 {
		bL = er
		goto aW
	}
	bM = 0
	aW = bM
	aX = bM
	aY = bM
aZ:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = q
	eu = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eu {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = eu + 1
a0:
	hI = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = hI
	hJ = m.G1
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = q
	aZ = m.Env.PyObject_VectorcallMethod(m, hK, b+100, int32(-2147483646), int32(0))
	a = m.M
	ev = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ev {
		goto V
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ew
	if ew != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
V:
	if aZ != 0 {
		goto a1
	}
	y = aW
	z = aX
	r = aB
	A = aY
	aE = 690
	goto g
a2:
	hz = m.G1
	hA = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[98])))
	x = Fn6705(m, ay, hA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = x
	if x == 0 {
		Y = W
		goto j
	}
	hB = *(*int32)(unsafe.Add(a, uint32(x)+4))
	hC = m.G32
	if hB == hC {
		goto a3
	}
	az = x
	eg = b + 104
	bK = 0
	eh = -2147483648
a4:
	ei = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ei
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bK
	X = Fn6235(m, az, eg, eh, ei)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = X
	Fn6160(m, bK)
	a = m.M
	ej = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < ej {
		goto W
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = ek
	if ek != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
W:
	el = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = el
	if X == el {
		Y = W
		goto j
	}
	em = Fn6701(m, l0, X, b+124)
	a = m.M
	en = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < en {
		goto X
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = eo
	if eo != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	if em == 1 {
		goto a5
	}
	if em != 0 {
		Y = W
		goto j
	}
	hD = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	hE = *(*int32)(unsafe.Add(a, uint32(b)+116))
	q = hD
	aA = hE
	aB = W
	goto v
Y:
	d = 0
	e = 689
	goto a
Z:
	gi = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[99])))
	gj = *(*int32)(unsafe.Add(a, uint32(O)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(gj)+72))
	if cs == 0 {
		goto a6
	}
	gk = m.T0[cs].(func(*base.Module, int32, int32) int32)(m, O, cr)
	a = m.M
	o = gk
a7:
	u = 661
	if o != 0 {
		goto a8
	}
	d = 0
	e = u
	goto a
aM:
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 0
	if l2 == 0 {
		goto Y
	}
	cp = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < cp {
		goto f
	}
	cq = cp + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = cq
	bV = l2
	bW = cq
	goto I
aL:
	gf = *(*int32)(unsafe.Add(a, uint32(c)+44))
	gg = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bc = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = bc
	cn = *(*int32)(unsafe.Add(a, uint32(c)+52))
	gh = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = bc
	bk = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bl = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = bc
	bm = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = gg
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = gf
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = gh
	if l2 == 0 {
		B = bl
		ab = bk
		C = bm
		goto d
	}
	co = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < co {
		s = l2
		H = bl
		aF = bk
		aa = cn
		I = bm
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = co + 1
	s = l2
	H = bl
	aF = bk
	aa = cn
	I = bm
	goto u
aK:
	J = *(*int32)(unsafe.Add(a, uint32(c)+44))
	K = *(*int32)(unsafe.Add(a, uint32(c)+40))
	fX = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = fX
	L = *(*int32)(unsafe.Add(a, uint32(c)+52))
	N = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = fX
	if l2 != 0 {
		goto a9
	}
	y = J
	z = N
	r = K
	A = L
	aE = 692
	goto g
aJ:
	bg = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bh = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bh
	if l2 == 0 {
		Y = bg
		goto j
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < b3 {
		q = l2
		aA = bh
		aB = bg
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = b3 + 1
	q = l2
	aA = bh
	aB = bg
	goto v
aI:
	f0 = m.G5
	if l2 == f0 {
		goto ba
	}
	bd = 0
	bX = 643
	if l2 == bd {
		d = bd
		e = bX
		goto a
	}
	f1 = m.G1
	f2 = m.G16
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	m.Env.PyErr_SetString(m, f3, f1+39036)
	a = m.M
	d = bd
	e = bX
	goto a
ba:
	bY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bY
	bZ = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[77])))
	be = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[100])))
	f5 = *(*int32)(unsafe.Add(a, uint32(be)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, f4, be, f5)
	a = m.M
	if af == bY {
		goto bb
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < b0 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = b0 + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = af
	O = af
	goto Z
bb:
	b1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b1 == 0 {
		goto aa
	}
	f6 = m.G20
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	f8 = m.Env.PyErr_GivenExceptionMatches(m, b1, f7)
	a = m.M
	if f8 != 0 {
		goto bd
	}
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b2
	d = b2
	e = 661
	goto a
aa:
	bf = Fn6258(m, be)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bf
	if bf != 0 {
		O = bf
		goto Z
	}
	d = 0
	e = 661
	goto a
bd:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aa
a9:
	f9 = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[101])))
	bi = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ga = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(ga)+72))
	if b5 == 0 {
		goto be
	}
	gb = m.T0[b5].(func(*base.Module, int32, int32) int32)(m, bi, b4)
	a = m.M
	l = gb
bf:
	b6 = 693
	if l == 0 {
		y = J
		z = N
		r = K
		A = L
		aE = b6
		goto g
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b7 {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = b7 + 1
bg:
	b8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b8
	gd = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l
	ag = m.Env.PyObject_VectorcallMethod(m, ge, b+100, int32(-2147483647), b8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ag
	b9 = *(*int32)(unsafe.Add(a, uint32(l)))
	if b9 < 1073741824 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
w:
	cd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cd
	if ag == cd {
		y = J
		z = N
		r = K
		A = L
		aE = b6
		goto g
	}
	ce = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ce {
		goto ab
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cf
	if cf != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ab:
	cg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cg
	if J == cg {
		goto x
	}
	ch = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ch {
		goto x
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ci
	if ci != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
x:
	if N == 0 {
		goto y
	}
	cj = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cj {
		goto y
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ck
	if ck != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
y:
	if L == 0 {
		h = K
		goto c
	}
	cl = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cl {
		h = K
		goto c
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cm
	if cm == 0 {
		fr = K
		fs = L
		goto M
	}
	h = K
	goto c
be:
	gc = m.Env.PyObject_GetAttr(m, bi, b4)
	a = m.M
	l = gc
	goto bf
bh:
	bj = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bj
	if bj == 0 {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	cb = bj
bj:
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cc
	if cc != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto w
bi:
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	ca = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ca {
		goto w
	}
	cb = ca
	goto bj
a6:
	gl = m.Env.PyObject_GetAttr(m, O, cr)
	a = m.M
	o = gl
	goto a7
a8:
	ct = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ct {
		goto ac
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cu
	if cu != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ac:
	cv = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+52))
	cx = *(*int32)(unsafe.Add(a, uint32(cv)+56))
	if cx == 0 {
		goto ad
	}
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+4))
	if cy == 0 {
		goto ad
	}
	gm = m.G42
	gn = m.T0[cy].(func(*base.Module, int32, int32) int32)(m, o, gm)
	a = m.M
	n = gn
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = n
	if n == 0 {
		d = o
		e = u
		goto a
	}
	cz = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cz {
		goto af
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cA
	if cA != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
af:
	gu = *(*int32)(unsafe.Add(a, uint32(n)+4))
	gv = m.G32
	if gu == gv {
		goto bk
	}
	V = 0
	ah = n
	cF = b + 104
	cG = -2147483648
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = V
	cH = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = gw
	P = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[104])))
	if P == 0 {
		goto bm
	}
	cI = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cI {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = cI + 1
bn:
	cJ = m.Env.PyObject_Vectorcall(m, ah, cF, cG, P)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cJ
	if V == 0 {
		goto z
	}
	cK = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cK {
		goto z
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cL
	if cL != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	cM = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cM {
		goto ag
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cN
	if cN != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ag:
	cO = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cO {
		goto ah
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cP
	if cP != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	if cJ != 0 {
		goto bo
	}
bm:
	d = 0
	e = 663
	goto a
ad:
	if cw == 0 {
		goto bp
	}
	gp = *(*int32)(unsafe.Add(a, uint32(cw)+12))
	if gp != 0 {
		gq = m.G42
		gr = Fn6259(m, o, gq)
		a = m.M
		n = gr
		goto ae
	}
bp:
	gs = m.G42
	gt = Fn6260(m, o, gs)
	a = m.M
	n = gt
	goto ae
bk:
	aI = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(n)+8))
	cB = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < cB {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = cB + 1
bq:
	cC = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < cC {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = cC + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aJ
	cD = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cD {
		goto ai
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cE
	if cE != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ai:
	V = aI
	ah = aJ
	cF = b + 100
	cG = 1
	goto bl
bo:
	g = *(*int32)(unsafe.Add(a, uint32(b)+120))
	cQ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gx = m.G13
	if cQ == gx {
		goto bs
	}
	gy = m.G11
	if cQ != gy {
		goto bt
	}
	cR = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if cR != 2 {
		aj = cR
		goto aj
	}
	cS = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(cS)))
	cT = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cT {
		cU = cS
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = cT + 1
	gz = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cU = gz
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ai
	bn = *(*int32)(unsafe.Add(a, uint32(cU)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(bn)))
	if cV <= 1073741823 {
		c1 = ai
		bq = bn
		c2 = cV
		goto ak
	}
	al = ai
	am = bn
al:
	c3 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < c3 {
		aL = al
		aM = am
		goto A
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = c4
	if c4 != 0 {
		aL = al
		aM = am
		goto A
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	aL = al
	aM = am
A:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aL
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aM
	de = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = de
	D = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = D
	if D != 0 {
		goto bv
	}
	i = de
	t = 665
	goto b
bt:
	j = m.Env.PyObject_GetIter(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = j
	if j != 0 {
		goto bw
	}
	d = 0
	e = u
	goto a
ak:
	*(*int32)(unsafe.Add(a, uint32(bq))) = c2 + 1
	al = c1
	am = bq
	goto al
bx:
	ak = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ak
	cZ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cZ {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = cZ + 1
by:
	bp = *(*int32)(unsafe.Add(a, uint32(g)+20))
	c0 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741824 <= c0 {
		al = ak
		am = bp
		goto al
	}
	c1 = ak
	bq = bp
	c2 = c0
	goto ak
aj:
	if aj < 3 {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	gA = m.G1
	gB = m.G34
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	gD = m.Env.PyErr_Format(m, gC, gA+107363, b+48)
	a = m.M
	d = 0
	e = u
	goto a
bs:
	cW = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if cW == 2 {
		goto bx
	}
	aj = cW
	goto aj
bz:
	bo = 0
	if aj < bo {
		d = bo
		e = u
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aj
	cX = m.G1
	if aj == 1 {
		goto bA
	}
	cY = 29282
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cX + cY
	gE = m.G34
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	gG = m.Env.PyErr_Format(m, gF, cX+56102, b+64)
	a = m.M
	d = bo
	e = u
	goto a
bA:
	cY = 107899
	goto bB
bw:
	c5 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < c5 {
		goto am
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = c6
	if c6 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
am:
	br = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = br
	gH = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(gH)+112))
	aK = m.T0[bs].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aK
	if aK == br {
		c7 = br
		goto bC
	}
	bt = m.T0[bs].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if bt != 0 {
		goto bD
	}
	c7 = 1
bC:
	c8 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < c8 {
		goto an
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = c9
	if c9 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
an:
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bu
	gI = Fn6738(m)
	a = m.M
	if gI != 0 {
		d = bu
		e = u
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c7
	da = m.G1
	if aK != 0 {
		goto bE
	}
	db = 29282
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = da + db
	gJ = m.G34
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	gL = m.Env.PyErr_Format(m, gK, da+56102, b+80)
	a = m.M
	d = bu
	e = u
	goto a
bD:
	gM = m.T0[bs].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	gN = Fn6741(m, gM, 2)
	a = m.M
	if gN < 0 {
		d = bt
		e = u
		goto a
	}
	dc = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dc {
		goto ao
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dd
	if dd != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	aL = aK
	aM = bt
	goto A
bE:
	db = 107899
	goto bF
bv:
	bv = 0
	df = 665
	dg = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[91])))
	gP = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[105])))
	gQ = m.Env.PyDict_SetItem(m, D, gO, gP)
	a = m.M
	if gQ < bv {
		d = bv
		e = df
		goto a
	}
	an = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[106])))
	gS = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[94])))
	gT = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[77])))
	gU = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[107])))
	bw = Fn6233(m, an+820872, 8, gR, c, gS, gT, gU)
	a = m.M
	if bw == 0 {
		d = bv
		e = df
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bw)+76)) = D
	ao = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ao {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ao + 1
	if ao == 1073741823 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ao
	if ao != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bw
	dh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dh
	gV = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[100])))
	E = Fn6228(m, gW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = E
	if E == 0 {
		i = dh
		t = 671
		goto b
	}
	gX = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[99])))
	gY = *(*int32)(unsafe.Add(a, uint32(E)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(gY)+72))
	if dj == 0 {
		goto bG
	}
	gZ = m.T0[dj].(func(*base.Module, int32, int32) int32)(m, E, di)
	a = m.M
	Q = gZ
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Q
	bx = 0
	by = 671
	if Q == bx {
		d = bx
		e = by
		goto a
	}
	dk = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dk {
		goto ap
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dl
	if dl != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ap:
	g1 = m.G42
	v = Fn6229(m, Q, g1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = v
	if v == 0 {
		d = bx
		e = by
		goto a
	}
	dm = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dm {
		goto aq
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dn
	if dn != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aq:
	g2 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	g3 = m.G32
	if g2 == g3 {
		goto bI
	}
	bz = 0
	ap = v
	ds = b + 104
	dt = -2147483648
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bz
	du = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g4
	F = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = F
	if F == 0 {
		goto bK
	}
	dv = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dv {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = dv + 1
bL:
	f = m.Env.PyObject_Vectorcall(m, ap, ds, dt, F)
	a = m.M
	Fn6160(m, bz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	dw = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dw {
		goto ar
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dx
	if dx != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	dy = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dy {
		goto as
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dz
	if dz != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
as:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	if f != 0 {
		goto bM
	}
bK:
	d = 0
	e = by
	goto a
bG:
	g0 = m.Env.PyObject_GetAttr(m, E, di)
	a = m.M
	Q = g0
	goto bH
bI:
	aN = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(v)+8))
	do = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < do {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = do + 1
bN:
	dp = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < dp {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = dp + 1
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aO
	dq = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dq {
		goto at
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dr
	if dr != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
at:
	bz = aN
	ap = aO
	ds = b + 100
	dt = 1
	goto bJ
bM:
	dA = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g5 = m.G13
	if dA == g5 {
		goto bP
	}
	g6 = m.G11
	if dA != g6 {
		goto bQ
	}
	dB = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if dB != 2 {
		ar = dB
		goto au
	}
	dC = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(dC)))
	dD = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dD {
		dE = dC
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = dD + 1
	g7 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	dE = g7
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aq
	bA = *(*int32)(unsafe.Add(a, uint32(dE)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(bA)))
	if dF <= 1073741823 {
		bC = bA
		dM = aq
		dN = dF
		goto av
	}
	at = bA
	au = aq
aw:
	dO = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dO {
		aQ = at
		aR = au
		goto C
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dP
	if dP != 0 {
		aQ = at
		aR = au
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	aQ = at
	aR = au
C:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aR
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aQ
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aS
	bF = 674
	w = m.Env.PyDict_New(m)
	a = m.M
	if w == aS {
		d = aS
		e = bF
		goto a
	}
	dW = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[91])))
	hj = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[105])))
	hk = m.Env.PyDict_SetItem(m, w, hi, hj)
	a = m.M
	if 0 <= hk {
		goto bS
	}
	d = w
	e = bF
	goto a
bQ:
	k = m.Env.PyObject_GetIter(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = k
	dQ = 670
	if k == 0 {
		i = f
		t = dQ
		goto b
	}
	dR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dR {
		goto ax
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dS
	if dS != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ax:
	hf = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(hf)+112))
	aP = m.T0[bD].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aP
	if aP != 0 {
		goto bT
	}
	fI = 0
	goto G
av:
	*(*int32)(unsafe.Add(a, uint32(bC))) = dN + 1
	at = bC
	au = dM
	goto aw
bU:
	as = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = as
	dK = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dK {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = dK + 1
bV:
	bB = *(*int32)(unsafe.Add(a, uint32(f)+20))
	dL = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741824 <= dL {
		at = bB
		au = as
		goto aw
	}
	bC = bB
	dM = as
	dN = dL
	goto av
au:
	if ar < 3 {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	g8 = m.G1
	g9 = m.G34
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	hb = m.Env.PyErr_Format(m, ha, g8+107363, b)
	a = m.M
	d = f
	e = 670
	goto a
bP:
	dG = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if dG == 2 {
		goto bU
	}
	ar = dG
	goto au
bW:
	dH = 670
	if ar < 0 {
		d = f
		e = dH
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ar
	dI = m.G1
	if ar == 1 {
		goto bX
	}
	dJ = 29282
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dI + dJ
	hc = m.G34
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	he = m.Env.PyErr_Format(m, hd, dI+56102, b+16)
	a = m.M
	d = f
	e = dH
	goto a
bX:
	dJ = 107899
	goto bY
bT:
	bE = m.T0[bD].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bE
	if bE == 0 {
		fI = 1
		goto G
	}
	dT = 0
	hg = m.T0[bD].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	hh = Fn6741(m, hg, 2)
	a = m.M
	if !(dT <= hh) {
		d = dT
		e = 670
		goto a
	}
	dU = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dU {
		goto ay
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dV
	if dV != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	aQ = bE
	aR = aP
	goto C
bS:
	av = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[108])))
	hm = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[94])))
	hn = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[77])))
	ho = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[109])))
	aT = Fn6233(m, av+820888, 8, hl, c, hm, hn, ho)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aT
	if aT == 0 {
		d = w
		e = bF
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aT)+76)) = w
	aw = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aw {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aw + 1
	if aw == 1073741823 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aw
	if aw != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aT
	dX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dX
	hp = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[100])))
	G = Fn6228(m, hq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = G
	if G == 0 {
		d = dX
		e = 689
		goto a
	}
	hr = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[110])))
	hs = *(*int32)(unsafe.Add(a, uint32(G)+4))
	dZ = *(*int32)(unsafe.Add(a, uint32(hs)+72))
	if dZ == 0 {
		goto bZ
	}
	ht = m.T0[dZ].(func(*base.Module, int32, int32) int32)(m, G, dY)
	a = m.M
	p = ht
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = p
	d0 = 689
	if p != 0 {
		goto b1
	}
	i = 0
	t = d0
	goto b
bZ:
	hu = m.Env.PyObject_GetAttr(m, G, dY)
	a = m.M
	p = hu
	goto b0
b1:
	d1 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < d1 {
		goto az
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = d2
	if d2 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
az:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	hv = *(*int32)(unsafe.Add(a, uint32(p)+4))
	hw = m.G32
	if hv == hw {
		goto b2
	}
	bH = 0
	ax = p
	d7 = b + 104
	d8 = -2147483648
b3:
	d9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d9
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bH
	ay = Fn6235(m, ax, d7, d8, d9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ay
	Fn6160(m, bH)
	a = m.M
	ea = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ea {
		goto aA
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = eb
	if eb != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aA:
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bI
	if ay == bI {
		i = bI
		t = d0
		goto b
	}
	hx = m.G1
	hy = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[111])))
	W = Fn6705(m, ay, hy)
	a = m.M
	if W != 0 {
		goto a2
	}
	goto Y
b2:
	aU = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(p)+12))
	d3 = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < d3 {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = d3 + 1
b4:
	d4 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < d4 {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = d4 + 1
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aU
	d5 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < d5 {
		goto aB
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = d6
	if d6 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aB:
	bH = bG
	ax = aU
	d7 = b + 100
	d8 = 1
	goto b3
a3:
	aV = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(x)+12))
	ec = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < ec {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = ec + 1
b6:
	ed = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < ed {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = ed + 1
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aV
	ee = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ee {
		goto aC
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ef
	if ef != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aC:
	az = aV
	eg = b + 100
	bK = bJ
	eh = 1
	goto a4
a5:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = W
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ay
	Fn6279(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	aH = b
	goto h
aY:
	es = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < es {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = es + 1
b8:
	bN = *(*int32)(unsafe.Add(a, uint32(R)+4))
	et = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < et {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = et + 1
b9:
	hH = m.Env.PyException_GetTraceback(m, R)
	a = m.M
	aW = bN
	aX = R
	aY = hH
	goto aZ
a1:
	ex = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < ex {
		goto aD
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ey
	if ey != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
aD:
	S = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = S
	ez = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ez {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ez + 1
ca:
	hL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = hL
	hM = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = S
	aC = m.Env.PyObject_VectorcallMethod(m, hN, b+100, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aC
	eA = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eA {
		goto aE
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eB
	if eB != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aE:
	if aC == 0 {
		y = aW
		z = aX
		r = aB
		A = aY
		aE = 691
		goto g
	}
	eC = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < eC {
		goto aF
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = eD
	if eD != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aF:
	bO = *(*int32)(unsafe.Add(a, uint32(c)+20))
	eE = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < eE {
		aD = bO
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = eE + 1
	hO = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aD = hO
cb:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aY
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aX
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aW
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aB
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if a0 == 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	eF = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < eF {
		goto E
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = eG
	if eG != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	hP = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[112])))
	if eH != 0 {
		eI = m.G1
		eJ = eH + -1
		*(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[112]))) = eJ
		eK = *(*int32)(unsafe.Add(a, uint32(eI+965924+eJ<<2)+uint32(_consts[113])))
		m.Env.X_Py_NewReference(m, eK)
		a = m.M
		a1 = eK
		goto T
	}
	hQ = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[114])))
	eL = m.Env.X_PyObject_GC_New(m, hR)
	a = m.M
	if eL != 0 {
		a1 = eL
		goto T
	}
	bP = 0
	eM = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eM {
		ac = b
		ad = bP
		goto e
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = eN
	if eN != 0 {
		ac = b
		ad = bP
		goto e
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	ac = b
	ad = bP
	goto e
aU:
	hX = m.G1
	hY = m.Env.Py_EnterRecursiveCall(m, hX+14230)
	a = m.M
	if hY != 0 {
		goto aG
	}
	eS = m.T0[eR].(func(*base.Module, int32, int32, int32) int32)(m, r, Z, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if eS != 0 {
		T = eS
		goto P
	}
	hZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if hZ != 0 {
		goto aG
	}
	h0 = m.G1
	h1 = m.G24
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	m.Env.PyErr_SetString(m, h2, h0+53532)
	a = m.M
aG:
	T = 0
	goto P
aV:
	h4 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = h4
	h5 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = h5
	e1 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = e1
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = e1
	h6 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = h6
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	aH = b
	goto h
aS:
	ib = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	bS = ib
	goto aT
aP:
	ik = m.G1
	il = m.Env.Py_EnterRecursiveCall(m, ik+14230)
	a = m.M
	if il != 0 {
		goto aH
	}
	fv = m.T0[fu].(func(*base.Module, int32, int32, int32) int32)(m, h, ft, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if fv != 0 {
		U = fv
		goto J
	}
	im = m.Env.PyErr_Occurred(m)
	a = m.M
	if im != 0 {
		goto aH
	}
	in = m.G1
	io = m.G24
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	m.Env.PyErr_SetString(m, ip, in+53532)
	a = m.M
aH:
	U = 0
	goto J
aQ:
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 0
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if a8 == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	fD = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < fD {
		goto F
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = fE
	if fE != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	aH = b
	goto h
aN:
	fN = 107899
	goto aO
}
func Fn8411(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var gw, b, cC, gx, bp, bq, cD, br, cE, bs, gy, gz, cF, gA, cG, gB int32
	var cH, bt, gC, aN, gD, gE, gF, aO, cI, cJ, aP, cK, bu, bv, cL, gG int32
	var cM, gH, gI, gJ, aQ, bw, U, gK, cN, cO, cP, gL, gM, gN, aR, cQ int32
	var cR, cS, f, cT, aS, V, gO, bx, by, bz, bA, gP, bB, cU, gQ, cV int32
	var gR, gS, gT, cW, gU, gV, cX, bC, cY, cZ, c0, gW, gX, gY, gZ, g0 int32
	var g1, g2, g3, W, o, c1, g4, g5, g6, g7, bD, g8, g9, c2, ha, hb int32
	var i, bE, X, c3, c4, hc, hd, bF, c5, c6, bG, he, bH, g, c7, aT int32
	var k, hf, hg, bI, ak, bJ, c8, bK, c9, da, db, dc, al, dd, bL, bM int32
	var bN, hh, hi, bO, de, df, hj, dg, hk, hl, am, dh, aU, an, di, dj int32
	var bP, dk, dl, aV, hm, hn, Y, ho, hp, dm, dn, do, Z, ao, dp, c int32
	var bQ, B, bR, bS, bT, p, hq, dq, hr, dr, hs, ht, l, hu, hv, hw int32
	var hx, ds, dt, du, dv, dw, bU, dx, dy, hy, bV, hz, ap, dz, dA, hA int32
	var hB, hC, dB, bW, d, aq, hD, bX, G, hE, dC, bY, dD, bZ, dE, hF int32
	var H, h, j, dF, dG, hG, b0, hH, ar, dH, dI, hI, hJ, hK, b1, I int32
	var hL, dJ, hM, dK, hN, hO, q, dL, dM, hP, hQ, aa, ab, dN, dO, b2 int32
	var b3, dP, dQ, C, J, aW, aX, dR, aY, dS, dT, dU, dV, dW, hR, dX int32
	var dY, dZ, r, as, d0, aZ, d1, hS, hT, d2, hU, b4, hV, at, d3, d4 int32
	var hW, hX, hY, d5, d6, u, hZ, d7, h0, d8, h1, h2, v, d9, ea, eb int32
	var h3, h4, b5, b6, ec, ed, ee, ef, ac, au, eg, eh, h5, h6, ei, b7 int32
	var ej, ek, el, em, en, eo, ep, a0, h7, eq, er, b8, es, et, eu, ev int32
	var h8, ew, h9, ex, ey, ez, a1, eA, eB, ia, a2, a3, av, ad, ae, af int32
	var eC, eD, eE, w, x, b9, a4, eF, eG, eH, eI, ib, K, D, ic, eJ int32
	var id, ie, ig, ih, ii, ca, eK, cb, eL, ij, eM, cc, eN, ik, il, cd int32
	var ce, eO, im, eP, in, io, ip, iq, eQ, eR, a5, ir, eS, is, it, iu int32
	var iv, iw, ag, eT, a6, eU, eV, eW, eX, eY, eZ, e0, a7, e1, e2, e3 int32
	var a8, e4, e5, e6, a9, e7, e8, e9, ba, fa, fb, fc, fd, fe, ff, fg int32
	var fh, E, fi, L, ix, fj, iy, fk, iz, iA, s, bb, fl, fm, fn, iB int32
	var cf, fo, iC, iD, cg, fp, fq, e, iE, ch, fr, iF, ci, fs, iG, ft int32
	var fu, iH, aw, cj, fv, ck, fw, fx, fy, fz, ax, fA, cl, cm, cn, iI int32
	var iJ, co, fB, iK, iL, iM, iN, ay, fC, bc, y, iO, iP, iQ, iR, iS int32
	var bd, fD, fE, az, fF, cp, cq, t, fG, fH, fI, fJ, fK, fL, iT, n int32
	var cr, fM, aA, z, iU, iV, ah, ai, fN, fO, cs, ct, fP, fQ, F, N int32
	var be, bf, fR, aB, fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1, cu, cv int32
	var cw, cx, cy, bg, bh, cz, cA, cB, f2, O, P, bi, aC, aD, aE, aF int32
	var aG, aH, bj, f3, f4, f5, f6, aI, f7, f8, aJ, bk, f9, ga, bl, gb int32
	var gc, bm, gd, ge, gf, gg, gh, gi, gj, Q, R, S, A, T, gk, gl int32
	var gm, gn, gp, gq, bn, gr, gs, bo, gt, gu, aK, aL int32
	var iW int64
	var iX, iY, gv, aM, aj float64
	_, _, _ = gF, gK, gN
	gw = m.G0
	b = gw - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	cC = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = gx
	iW = *(*int64)(unsafe.Add(a, uint32(cC)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = iW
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
	gK = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto aU
	}
	cN = U + 7868
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cN
	if l2 < 1 {
		goto aW
	}
	cO = 2
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cO
	if l2 < 1 {
		goto aY
	}
	cP = U + 29282
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cP
	gL = m.G16
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	gN = m.Env.PyErr_Format(m, gM, U+107279, b)
	a = m.M
i:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aR == 0 {
		goto v
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < cQ {
		goto v
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = cR
	if cR != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
v:
	cS = m.G1
	Fn8167(m, cS+14070, 59, cS+1010)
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
	gk = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < gk {
		goto w
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = gl
	if gl != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
w:
	if R == 0 {
		goto x
	}
	gm = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < gm {
		goto x
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = gn
	if gn != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
x:
	if S == 0 {
		goto y
	}
	gp = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < gp {
		goto y
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = gq
	if gq != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
y:
	bn = *(*int32)(unsafe.Add(a, uint32(A)+72))
	if bn == 0 {
		goto z
	}
	gr = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < gr {
		goto z
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = gs
	if gs != 0 {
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
	gt = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < gt {
		aK = Q
		aL = A
		goto j
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = gu
	if gu != 0 {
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
	f9 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < f9 {
		goto A
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = ga
	if ga != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
A:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bl == 0 {
		goto B
	}
	gb = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < gb {
		goto B
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = gc
	if gc != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
B:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bm == 0 {
		goto C
	}
	gd = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < gd {
		goto C
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = ge
	if ge != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
C:
	if aJ == 0 {
		goto D
	}
	gf = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < gf {
		goto D
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = gg
	if gg != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
D:
	if aI == 0 {
		goto E
	}
	gh = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < gh {
		goto E
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = gi
	if gi != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
E:
	gj = m.G1
	Fn8167(m, gj+14070, f8, gj+1010)
	a = m.M
	Q = 0
	R = f5
	S = f6
	A = b
	T = f7
	goto k
d:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bj == 0 {
		goto F
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < f3 {
		goto F
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = f4
	if f4 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
F:
	f5 = aC
	f6 = aD
	aI = aE
	f7 = aF
	f8 = aG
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
	hq = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[117])))
	hr = *(*int32)(unsafe.Add(a, uint32(B)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(hr)+72))
	if dr == 0 {
		goto a0
	}
	hs = m.T0[dr].(func(*base.Module, int32, int32) int32)(m, B, dq)
	a = m.M
	l = hs
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l
	if l != 0 {
		goto a2
	}
	cv = 0
	cw = 61
ai:
	cx = 0
	f5 = cv
	f6 = cx
	aI = cx
	f7 = p
	f8 = cw
	aJ = cx
	goto ah
a3:
	cW = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gU = m.G27
	gV = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[118])))
	if cW != gU {
		goto a4
	}
	bC = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bC&1 == 0 {
		goto a5
	}
	cY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cY {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cY + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	o = f
a7:
	c1 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	g4 = m.G25
	g5 = m.G1
	if c1 != g4 {
		goto a8
	}
	iY = *(*float64)(unsafe.Add(a, uint32(o)+8))
	aM = iY
l:
	hb = m.Env.PyFloat_FromDouble(m, base.F64_add(aM, float64(0.999)))
	a = m.M
	i = hb
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i
	bE = 0
	X = 60
	if i == bE {
		O = bE
		P = X
		goto b
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < c3 {
		goto aj
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = c4
	if c4 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aj:
	hc = *(*int32)(unsafe.Add(a, uint32(i)+4))
	hd = m.G27
	if hc != hd {
		goto ba
	}
	bF = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bF {
		c6 = bF
		goto bb
	}
	c5 = bF + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = c5
	c6 = c5
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = i
	bH = c6
	g = i
bc:
	if 1073741823 < bH {
		goto ak
	}
	c7 = bH + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = c7
	if c7 != 0 {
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
	hf = m.G5
	if g == hf {
		goto al
	}
	hg = m.G5
	if k == hg {
		goto al
	}
	bI = 0
	if g == k {
		an = bI
		goto m
	}
	ak = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if ak != bJ {
		goto bd
	}
	al = int32(uint32(ak) >> 3)
be:
	if al == 0 {
		an = bI
		goto m
	}
	if al == 1 {
		goto bf
	}
	dd = al<<2 + 8
	bL = k + dd
	bM = al
	bN = g + dd
bg:
	hh = *(*int32)(unsafe.Add(a, uint32(bN)))
	hi = *(*int32)(unsafe.Add(a, uint32(bL)))
	bO = hh - hi
	if uint32(bM) < 2 {
		am = bO
		goto am
	}
	de = -4
	if bO == 0 {
		bL = bL + de
		bM = bM + -1
		bN = bN + de
		goto bg
	}
	am = bO
am:
	if am == 0 {
		an = bI
		goto m
	}
	if ak&2 != 0 {
		goto bh
	}
	dh = am
bi:
	aU = dh
H:
	an = base.B2i32(0 < aU)
m:
	di = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < di {
		goto an
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dj
	if dj != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
an:
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bP
	if an == bP {
		goto bj
	}
	dk = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dk {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = dk + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
bl:
	dn = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dn {
		goto ao
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = do
	if do != 0 {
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
	dp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dp
	c = f
	bQ = dp
	B = cT
	bR = V
	bS = V
	bT = V
	p = Z
	goto G
ap:
	gP = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[119])))
	cU = *(*int32)(unsafe.Add(a, uint32(bB)))
	gQ = m.G5
	if 1073741823 < cU {
		c = gQ
		bQ = 1
		B = bx
		bR = by
		bS = bz
		bT = bA
		p = bB
		goto G
	}
	cV = 1
	*(*int32)(unsafe.Add(a, uint32(bB))) = cU + cV
	gR = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[119])))
	gT = m.G5
	c = gT
	bQ = cV
	B = bx
	bR = by
	bS = bz
	bT = bA
	p = gS
	goto G
J:
	cT = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aS
	V = b + 60
	gO = m.G5
	if f != gO {
		goto a3
	}
	bx = cT
	by = V
	bz = V
	bA = V
	goto ap
ae:
	switch l2 + -1 {
	case 0:
		bu = 0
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
	cI = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < cI {
		goto i
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = cJ
	if cJ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	goto i
af:
	bs = 0
	gy = m.G1
	gz = Fn8404(m, l3, l1+l2<<2, b+56, bs, b+72, l2, bp, gy+14100, bs)
	a = m.M
	if gz < bs {
		goto u
	}
	cF = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if cF != 0 {
		bt = cF
		goto bo
	}
	gA = m.G5
	cG = *(*int32)(unsafe.Add(a, uint32(gA)))
	if 1073741823 < cG {
		goto bp
	}
	gB = m.G5
	*(*int32)(unsafe.Add(a, uint32(gB))) = cG + 1
bp:
	cH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cH
	bt = cH
bo:
	if l2 != 0 {
		f = bt
		goto J
	}
	gC = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if gC != 0 {
		f = bt
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	aN = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aN + 14100
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aN + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aN + 107899
	gD = m.G16
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	gF = m.Env.PyErr_Format(m, gE, aN+107279, b+32)
	a = m.M
	goto u
ag:
	br = *(*int32)(unsafe.Add(a, uint32(l1)))
	cE = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < cE {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = cE + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = br
	goto af
aS:
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < cD {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = cD + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bq
	goto ag
aq:
	bv = *(*int32)(unsafe.Add(a, uint32(l1)))
	cL = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < cL {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = cL + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bv
	if bu != 0 {
		f = bu
		goto J
	}
	gG = m.G5
	cM = *(*int32)(unsafe.Add(a, uint32(gG)))
	if 1073741823 < cM {
		goto bt
	}
	gH = m.G5
	*(*int32)(unsafe.Add(a, uint32(gH))) = cM + 1
bt:
	gI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = gI
	gJ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aQ
	bw = b + 60
	bx = gJ
	by = bw
	bz = bw
	bA = bw
	goto ap
bn:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < cK {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = cK + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aP
	bu = aP
	goto aq
aU:
	cN = U + 8549
	goto aV
aW:
	cO = 1
	goto aX
aY:
	cP = U + 107899
	goto aZ
n:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = W
	if W != 0 {
		o = W
		goto a7
	}
	O = 0
	P = 60
	goto b
bv:
	g0 = m.G27
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)+48))
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)+8))
	g3 = m.T0[g2].(func(*base.Module, int32, int32) int32)(m, f, cX)
	a = m.M
	W = g3
	goto n
a4:
	gX = m.G25
	if cW != gX {
		goto bw
	}
	iX = *(*float64)(unsafe.Add(a, uint32(f)+8))
	gY = m.Env.PyFloat_FromDouble(m, base.F64_mul(iX, float64(1000)))
	a = m.M
	W = gY
	goto n
a5:
	if bC&-8 != 8 {
		goto bv
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if bC&2 != 0 {
		goto bx
	}
	c0 = cZ
by:
	gW = m.Env.PyLong_FromLongLong(m, base.I64_extend_i32_s(c0)*1000)
	a = m.M
	W = gW
	goto n
bx:
	c0 = 0 - cZ
	goto by
bw:
	gZ = m.Env.PyNumber_Multiply(m, f, cX)
	a = m.M
	W = gZ
	goto n
a8:
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[120])))
	g7 = m.G27
	if c1 != g7 {
		goto bz
	}
	bD = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if bD&1 != 0 {
		aM = float64(0)
		goto l
	}
	if 15 < uint32(bD) {
		goto bA
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aM = base.F64_convert_i32_s(g8 * (1 - bD&2))
	goto l
bz:
	ha = m.Env.PyNumber_Add(m, o, g6)
	a = m.M
	i = ha
	goto a9
bA:
	gv = m.Env.PyLong_AsDouble(m, o)
	a = m.M
	if base.F64_ne(gv, float64(-1)) != 0 {
		aM = gv
		goto l
	}
	g9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g9 == 0 {
		aM = float64(-1)
		goto l
	}
	c2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c2
	O = c2
	P = 60
	goto b
ba:
	bG = m.Env.PyNumber_Long(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bG
	if bG == 0 {
		O = bE
		P = X
		goto b
	}
	he = *(*int32)(unsafe.Add(a, uint32(i)))
	bH = he
	g = bG
	goto bc
bf:
	hk = *(*int32)(unsafe.Add(a, uint32(g)+12))
	hl = *(*int32)(unsafe.Add(a, uint32(k)+12))
	am = hk - hl
	goto am
al:
	df = 0
	hj = m.Env.PyObject_RichCompare(m, g, k, int32(4))
	a = m.M
	dg = Fn8412(m, hj)
	a = m.M
	if dg < df {
		O = df
		P = X
		goto b
	}
	an = dg
	goto m
bd:
	c8 = 3
	bK = ak & c8
	c9 = bJ & c8
	if !(uint32(bK) <= uint32(c9)) {
		aU = -1
		goto H
	}
	if !(uint32(c9) <= uint32(bK)) {
		aU = 1
		goto H
	}
	da = 3
	db = int32(uint32(ak) >> (uint(da) % 32))
	dc = (db - int32(uint32(bJ)>>(uint(da)%32))) * (1 - bK)
	if dc != 0 {
		aU = dc
		goto H
	}
	al = db
	goto be
bh:
	dh = 0 - am
	goto bi
bj:
	dl = 0
	aV = m.Env.PyLong_FromLong(m, dl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aV
	if aV == dl {
		O = bP
		P = X
		goto b
	}
	hm = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	hn = m.G27
	if hm == hn {
		dm = aV
		goto bB
	}
	Y = 0
	ho = Fn8413(m, b+80)
	a = m.M
	if ho < Y {
		aC = Y
		aD = Y
		aE = Y
		aF = Y
		aG = X
		aH = Y
		goto d
	}
	hp = *(*int32)(unsafe.Add(a, uint32(b)+80))
	dm = hp
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dm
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
	ht = m.Env.PyObject_GetAttr(m, B, dq)
	a = m.M
	l = ht
	goto a1
K:
	f2 = 0
	aC = f2
	aD = f2
	aE = cz
	aF = p
	aG = cA
	aH = cB
	goto d
o:
	cz = bg
	cA = bh
	cB = 0
	goto K
bC:
	cy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cy
	Q = cu
	R = cy
	S = cy
	A = b
	T = p
	goto k
a2:
	hu = m.G26
	if l == hu {
		goto ar
	}
	hv = m.G14
	if l == hv {
		goto ar
	}
	hw = m.G5
	if l != hw {
		goto bD
	}
ar:
	hx = m.G26
	du = base.B2i32(l == hx)
bE:
	dv = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dv {
		goto as
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dw
	if dw != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
as:
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bU
	if du == bU {
		goto bF
	}
	dx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dx
	dy = m.G1
	hy = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[121])))
	bV = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[122])))
	hz = *(*int32)(unsafe.Add(a, uint32(bV)+12))
	ap = m.Env.X_PyDict_GetItem_KnownHash(m, hy, bV, hz)
	a = m.M
	if ap == dx {
		goto bG
	}
	dz = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dz {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = dz + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ap
	L = ap
bI:
	ix = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[123])))
	iy = *(*int32)(unsafe.Add(a, uint32(L)+4))
	fk = *(*int32)(unsafe.Add(a, uint32(iy)+72))
	if fk == 0 {
		goto bJ
	}
	iz = m.T0[fk].(func(*base.Module, int32, int32) int32)(m, L, fj)
	a = m.M
	s = iz
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s
	bb = 62
	if s != 0 {
		goto bL
	}
	bg = 0
	bh = bb
	goto o
bD:
	ds = 0
	dt = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if ds <= dt {
		du = dt
		goto bE
	}
	bg = ds
	bh = 61
	goto o
bF:
	d = m.Env.PyList_New(m, int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	if d != 0 {
		goto bM
	}
	cv = bU
	cw = 64
	goto ai
bG:
	dA = m.Env.PyErr_Occurred(m)
	a = m.M
	if dA == 0 {
		goto at
	}
	hA = m.G20
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	hC = m.Env.PyErr_GivenExceptionMatches(m, dA, hB)
	a = m.M
	if hC != 0 {
		goto bN
	}
	dB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dB
	bg = dB
	bh = 62
	goto o
at:
	bW = Fn8170(m, bV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bW
	if bW != 0 {
		L = bW
		goto bI
	}
	bg = 0
	bh = 62
	goto o
bN:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto at
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	aq = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	hD = *(*int32)(unsafe.Add(a, uint32(aq)+92))
	bX = hD
bO:
	G = *(*int32)(unsafe.Add(a, uint32(bX)))
	if G == 0 {
		goto bP
	}
	hE = m.G5
	if G != hE {
		goto bQ
	}
bP:
	dC = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	if dC != 0 {
		bX = dC
		goto bO
	}
	bY = 0
	H = bY
	h = bY
	j = bY
bR:
	dF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dF
	dG = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[121])))
	b0 = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[124])))
	hH = *(*int32)(unsafe.Add(a, uint32(b0)+12))
	ar = m.Env.X_PyDict_GetItem_KnownHash(m, hG, b0, hH)
	a = m.M
	if ar == dF {
		goto bS
	}
	dH = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dH {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = dH + 1
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ar
	I = ar
bU:
	hL = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[125])))
	hM = *(*int32)(unsafe.Add(a, uint32(I)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(hM)+72))
	if dK == 0 {
		goto bV
	}
	hN = m.T0[dK].(func(*base.Module, int32, int32) int32)(m, I, dJ)
	a = m.M
	q = hN
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = q
	if q == 0 {
		goto e
	}
	dL = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dL {
		goto au
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dM
	if dM != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	hP = *(*int32)(unsafe.Add(a, uint32(q)+4))
	hQ = m.G32
	if hP == hQ {
		goto bX
	}
	C = 0
	J = q
	aW = -2147483647
	aX = bS
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = C
	dR = 0
	aY = Fn8160(m, J, aX, aW, dR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aY
	if C == dR {
		goto M
	}
	dS = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dS {
		goto M
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dT
	if dT != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	dU = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dU {
		goto av
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dV
	if dV != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
av:
	dW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dW
	if aY == dW {
		goto bY
	}
	hR = m.G5
	dX = *(*int32)(unsafe.Add(a, uint32(b)+88))
	dY = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aY != hR {
		goto bZ
	}
	eq = dX
	er = dY
b0:
	b8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b8
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b8
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = er
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eq
	if h == b8 {
		goto N
	}
	es = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < es {
		goto N
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = et
	if et != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
N:
	if H == 0 {
		goto O
	}
	eu = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eu {
		goto O
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ev
	if ev != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
O:
	h8 = m.G5
	if j == 0 {
		E = h8
		goto c
	}
	ew = *(*int32)(unsafe.Add(a, uint32(j)))
	h9 = m.G5
	if 1073741823 < ew {
		E = h9
		goto c
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ex
	ey = m.G5
	if ex != 0 {
		E = ey
		goto c
	}
	fh = ey
b1:
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	E = fh
c:
	fi = *(*int32)(unsafe.Add(a, uint32(d)))
	if fi <= 1073741823 {
		goto b2
	}
	Q = d
	R = d
	S = E
	A = b
	T = p
	goto k
bQ:
	dD = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dD {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = dD + 1
b3:
	bZ = *(*int32)(unsafe.Add(a, uint32(G)+4))
	dE = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < dE {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = dE + 1
b4:
	hF = m.Env.PyException_GetTraceback(m, G)
	a = m.M
	H = G
	h = bZ
	j = hF
	goto bR
f:
	b9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b9
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b9
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if a4 == b9 {
		goto P
	}
	eF = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < eF {
		goto P
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = eG
	if eG != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
P:
	eH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eH
	eI = *(*int32)(unsafe.Add(a, uint32(aq)+88))
	ib = m.G73
	if eI == eH {
		ag = x
		goto g
	}
	K = *(*int32)(unsafe.Add(a, uint32(eI)+4))
	D = *(*int32)(unsafe.Add(a, uint32(ib)))
	if K == D {
		goto Q
	}
	ic = *(*int32)(unsafe.Add(a, uint32(D)+4))
	eJ = *(*int32)(unsafe.Add(a, uint32(ic)+84))
	if eJ&67108864 == 0 {
		goto b5
	}
	id = Fn8414(m, K, D)
	a = m.M
	cd = id
aw:
	if cd == 0 {
		ag = x
		goto g
	}
Q:
	ce = m.G1
	Fn8167(m, ce+14070, x, ce+1010)
	a = m.M
	Fn8415(m, aq, b+92, b+88, b+84)
	a = m.M
	eO = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[117])))
	im = *(*int32)(unsafe.Add(a, uint32(B)+4))
	eP = *(*int32)(unsafe.Add(a, uint32(im)+76))
	if eP == 0 {
		goto b6
	}
	in = m.G26
	io = m.T0[eP].(func(*base.Module, int32, int32, int32) int32)(m, B, eO, in)
	a = m.M
	eQ = io
b7:
	if 0 <= eQ {
		goto b8
	}
	ag = 71
g:
	eT = *(*int32)(unsafe.Add(a, uint32(aq)+92))
	a6 = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = H
	if a6 == 0 {
		goto R
	}
	eU = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < eU {
		goto R
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = eV
	if eV != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
R:
	if h == 0 {
		goto S
	}
	eW = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eW {
		goto S
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eX
	if eX != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
S:
	eY = 0
	if j == eY {
		goto T
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eZ {
		goto T
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = e0
	if e0 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
T:
	aC = d
	aD = w
	aE = eY
	aF = p
	aG = ag
	aH = 0
	goto d
U:
	eC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = eC
	if af == eC {
		w = ad
		x = ae
		goto f
	}
	eD = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < eD {
		w = ad
		x = ae
		goto f
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = eE
	if eE != 0 {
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
	ia = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ad = 0
	ae = 66
	af = ia
	goto U
bY:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if a1 == 0 {
		goto e
	}
	eA = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < eA {
		goto e
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = eB
	if eB != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
	goto e
ax:
	ez = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ez
	w = ez
	x = 66
	goto f
bS:
	dI = m.Env.PyErr_Occurred(m)
	a = m.M
	if dI == 0 {
		goto b9
	}
	hI = m.G20
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	hK = m.Env.PyErr_GivenExceptionMatches(m, dI, hJ)
	a = m.M
	if hK == 0 {
		goto ax
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b9:
	b1 = Fn8170(m, b0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b1
	if b1 == 0 {
		goto ax
	}
	I = b1
	goto bU
bV:
	hO = m.Env.PyObject_GetAttr(m, I, dJ)
	a = m.M
	q = hO
	goto bW
bX:
	aa = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(q)+8))
	dN = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dN {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = dN + 1
ca:
	dO = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dO {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = dO + 1
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ab
	b2 = 2
	b3 = b + 56
	dP = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dP {
		C = aa
		J = ab
		aW = b2
		aX = b3
		goto L
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dQ
	if dQ != 0 {
		C = aa
		J = ab
		aW = b2
		aX = b3
		goto L
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	C = aa
	J = ab
	aW = b2
	aX = b3
	goto L
bZ:
	dZ = dY
	r = aY
	as = dX
cc:
	d0 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if d0 <= aZ {
		goto ay
	}
	if aZ <= d0>>1 {
		goto ay
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < d1 {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = d1 + 1
cd:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aZ + 1
	hS = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(hS+aZ<<2))) = r
ce:
	d2 = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[121])))
	b4 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[124])))
	hV = *(*int32)(unsafe.Add(a, uint32(b4)+12))
	at = m.Env.X_PyDict_GetItem_KnownHash(m, hU, b4, hV)
	a = m.M
	if at == 0 {
		goto cf
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < d3 {
		u = at
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = d3 + 1
	u = at
az:
	hZ = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[125])))
	h0 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	d8 = *(*int32)(unsafe.Add(a, uint32(h0)+72))
	if d8 == 0 {
		goto cg
	}
	h1 = m.T0[d8].(func(*base.Module, int32, int32) int32)(m, u, d7)
	a = m.M
	v = h1
ch:
	d9 = 69
	if v != 0 {
		goto ci
	}
	a2 = u
	a3 = d9
	av = 0
	goto p
cj:
	eq = a0
	er = a0
	goto b0
ay:
	hT = m.Env.PyList_Append(m, d, r)
	a = m.M
	if hT != -1 {
		goto ce
	}
	a2 = dZ
	a3 = 68
	av = as
	goto p
cf:
	d4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d4 == 0 {
		goto aA
	}
	hW = m.G20
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	hY = m.Env.PyErr_GivenExceptionMatches(m, d4, hX)
	a = m.M
	if hY != 0 {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = as
	d5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d5
	ad = r
	ae = 69
	af = as
	goto U
aA:
	d6 = Fn8170(m, b4)
	a = m.M
	if d6 != 0 {
		u = d6
		goto az
	}
	a2 = 0
	a3 = 69
	av = as
	goto p
ck:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aA
cg:
	h2 = m.Env.PyObject_GetAttr(m, u, d7)
	a = m.M
	v = h2
	goto ch
ci:
	ea = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ea {
		goto aB
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eb
	if eb != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aB:
	h3 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	h4 = m.G32
	if h3 == h4 {
		goto cl
	}
	ac = 0
	au = v
	eg = -2147483647
	eh = bT
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ac
	h5 = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h6
	ei = 0
	b7 = Fn8160(m, au, eh, eg, ei)
	a = m.M
	if ac == ei {
		goto V
	}
	ej = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ej {
		goto V
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ek
	if ek != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
V:
	el = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < el {
		goto aC
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = em
	if em != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aC:
	if b7 != 0 {
		goto cn
	}
	en = 0
	a2 = en
	a3 = d9
	av = en
	goto p
cl:
	b5 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	ec = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < ec {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = ec + 1
co:
	ed = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < ed {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = ed + 1
cp:
	ee = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ee {
		goto aD
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ef
	if ef != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aD:
	ac = b6
	au = b5
	eg = 2
	eh = b + 56
	goto cm
cn:
	eo = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eo {
		goto aE
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ep
	if ep != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aE:
	a0 = 0
	h7 = m.G5
	if b7 != h7 {
		dZ = a0
		r = b7
		as = a0
		goto cc
	}
	goto cj
aF:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if a7 == 0 {
		goto W
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < e1 {
		goto W
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = e2
	if e2 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
W:
	e3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = e3
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if a8 == e3 {
		goto X
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < e4 {
		goto X
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = e5
	if e5 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
X:
	e6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e6
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if a9 == e6 {
		goto Y
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < e7 {
		goto Y
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = e8
	if e8 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
Y:
	e9 = *(*int32)(unsafe.Add(a, uint32(aq)+92))
	ba = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = H
	fa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fa
	if ba == fa {
		goto Z
	}
	fb = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < fb {
		goto Z
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = fc
	if fc != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
Z:
	if h == 0 {
		goto aa
	}
	fd = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fd {
		goto aa
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fe
	if fe != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aa:
	if j == 0 {
		E = w
		goto c
	}
	ff = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ff {
		E = w
		goto c
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fg
	if fg != 0 {
		E = w
		goto c
	}
	fh = w
	goto b1
b5:
	ie = *(*int32)(unsafe.Add(a, uint32(K)+4))
	ig = *(*int32)(unsafe.Add(a, uint32(ie)+84))
	if -1 < ig {
		goto q
	}
	if -1 < eJ {
		goto q
	}
	ih = *(*int32)(unsafe.Add(a, uint32(K)+84))
	if ih&1073741824 == 0 {
		goto q
	}
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(D)+87)))
	if ii&64 == 0 {
		goto q
	}
	ca = *(*int32)(unsafe.Add(a, uint32(K)+172))
	if ca == 0 {
		goto cq
	}
	eK = *(*int32)(unsafe.Add(a, uint32(ca)+8))
	if eK < 1 {
		ag = x
		goto g
	}
	cb = ca + 16
	eL = eK
cr:
	ij = *(*int32)(unsafe.Add(a, uint32(cb)))
	if ij == D {
		goto Q
	}
	eM = eL + -1
	if eM == 0 {
		ag = x
		goto g
	}
	cb = cb + 4
	eL = eM
	goto cr
q:
	il = m.Env.PyErr_GivenExceptionMatches(m, K, D)
	a = m.M
	cd = il
	goto aw
cq:
	cc = K
cs:
	if cc == 0 {
		goto ct
	}
	eN = *(*int32)(unsafe.Add(a, uint32(cc)+128))
	if eN != D {
		cc = eN
		goto cs
	}
	goto Q
ct:
	ik = m.G23
	cd = base.B2i32(D == ik)
	goto aw
b6:
	ip = m.G26
	iq = m.Env.PyObject_SetAttr(m, B, eO, ip)
	a = m.M
	eQ = iq
	goto b7
b8:
	eR = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if eR <= a5 {
		goto aG
	}
	if a5 <= eR>>1 {
		goto aG
	}
	ir = m.G5
	eS = *(*int32)(unsafe.Add(a, uint32(ir)))
	if 1073741823 < eS {
		goto cu
	}
	is = m.G5
	*(*int32)(unsafe.Add(a, uint32(is))) = eS + 1
cu:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = a5 + 1
	it = *(*int32)(unsafe.Add(a, uint32(d)+12))
	iu = m.G5
	*(*int32)(unsafe.Add(a, uint32(it+a5<<2))) = iu
	goto aF
aG:
	iv = m.G5
	iw = m.Env.PyList_Append(m, d, iv)
	a = m.M
	if iw != -1 {
		goto aF
	}
	ag = 72
	goto g
b2:
	*(*int32)(unsafe.Add(a, uint32(d))) = fi + 1
	Q = d
	R = d
	S = E
	A = b
	T = p
	goto k
bJ:
	iA = m.Env.PyObject_GetAttr(m, L, fj)
	a = m.M
	s = iA
	goto bK
bL:
	fl = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fl {
		goto aH
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fm
	if fm != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aH:
	fn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fn
	if bQ == fn {
		goto cv
	}
	iB = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[127])))
	fo = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < fo {
		cg = cf
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = fo + 1
	iC = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[127])))
	cg = iD
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cg
	z = cg
h:
	iU = *(*int32)(unsafe.Add(a, uint32(s)+4))
	iV = m.G32
	if iU == iV {
		goto cx
	}
	F = 0
	N = s
	be = -2147483647
	bf = bR
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = F
	fR = 0
	aB = Fn8160(m, N, bf, be, fR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aB
	if F == fR {
		goto ac
	}
	fS = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fS {
		goto ac
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fT
	if fT != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	fU = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fU {
		goto aI
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fV
	if fV != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	fW = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fW {
		goto aJ
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fX
	if fX != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aJ:
	fY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fY
	if aB != 0 {
		goto cy
	}
	cz = 0
	cA = bb
	cB = fY
	goto K
cv:
	fp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fp {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fp + 1
cz:
	fq = 0
	e = m.Env.PyLong_FromLong(m, fq)
	a = m.M
	if e != 0 {
		goto cA
	}
	cp = fq
	cq = 0
aK:
	aC = 0
	aD = cp
	aE = cq
	aF = p
	aG = bb
	aH = c
	goto d
a:
	fG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fG {
		goto aL
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fH
	if fH != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aL:
	if t == 0 {
		goto cB
	}
	fI = *(*int32)(unsafe.Add(a, uint32(c)))
	if fI <= 1073741823 {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	z = c
	goto h
r:
	t = 0
	goto a
cA:
	iE = m.G5
	if e == iE {
		goto aM
	}
	ch = 0
	if c == e {
		t = ch
		goto a
	}
	fr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iF = m.G25
	if fr != iF {
		goto cD
	}
	aj = *(*float64)(unsafe.Add(a, uint32(c)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(ci) {
		goto cE
	}
	fs = 1
	iG = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if base.F64_gt(aj, base.F64_convert_i32_s(iG*(fs-ci&3))) != 0 {
		t = fs
		goto a
	}
	goto r
s:
	fF = 0
	if fF <= az {
		t = az
		goto a
	}
	cp = fF
	cq = e
	goto aK
aN:
	y = m.Env.PyObject_RichCompare(m, c, e, int32(4))
	a = m.M
	if y != 0 {
		goto cF
	}
	cp = 0
	cq = e
	goto aK
t:
	t = base.B2i32(0 < bc)
	goto a
ad:
	if ay == 0 {
		t = ch
		goto a
	}
	if aw&2 != 0 {
		goto cG
	}
	fC = ay
cH:
	bc = fC
	goto t
cI:
	iM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	iN = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ay = iM - iN
	goto ad
aM:
	iK = m.Env.PyObject_RichCompare(m, c, e, int32(4))
	a = m.M
	iL = Fn8412(m, iK)
	a = m.M
	az = iL
	goto s
cD:
	iH = m.G27
	if fr != iH {
		goto aM
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cj = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aw != cj {
		goto cJ
	}
	ax = int32(uint32(aw) >> 3)
cK:
	if ax == 0 {
		t = ch
		goto a
	}
	if ax == 1 {
		goto cI
	}
	fA = ax<<2 + 8
	cl = ax
	cm = c + fA
	cn = e + fA
cL:
	iI = *(*int32)(unsafe.Add(a, uint32(cm)))
	iJ = *(*int32)(unsafe.Add(a, uint32(cn)))
	co = iI - iJ
	if uint32(cl) < 2 {
		ay = co
		goto ad
	}
	fB = -4
	if co == 0 {
		cl = cl + -1
		cm = cm + fB
		cn = cn + fB
		goto cL
	}
	ay = co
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
	ft = ci & 3
	if base.F64_ge(aj, float64(0)) == 0 {
		goto cN
	}
	fu = 1
	if uint32(fu) < uint32(ft) {
		t = fu
		goto a
	}
	if base.F64_lt(aj, float64(1.073741824e+09)) != 0 {
		goto r
	}
	goto aN
cN:
	if ft == 0 {
		goto r
	}
	if base.F64_gt(aj, float64(-1.073741824e+09)) == 0 {
		goto aN
	}
	t = 1
	goto a
cJ:
	fv = 3
	ck = aw & fv
	fw = cj & fv
	if !(uint32(ck) <= uint32(fw)) {
		bc = -1
		goto t
	}
	if !(uint32(fw) <= uint32(ck)) {
		bc = 1
		goto t
	}
	fx = 3
	fy = int32(uint32(aw) >> (uint(fx) % 32))
	fz = (fy - int32(uint32(cj)>>(uint(fx)%32))) * (1 - ck)
	if fz != 0 {
		bc = fz
		goto t
	}
	ax = fy
	goto cK
cG:
	fC = 0 - ay
	goto cH
cF:
	iO = m.G26
	if y == iO {
		goto aO
	}
	iP = m.G14
	if y == iP {
		goto aO
	}
	iQ = m.G5
	if y != iQ {
		goto cO
	}
aO:
	iR = m.G26
	bd = base.B2i32(y == iR)
cP:
	fD = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fD {
		az = bd
		goto s
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fE
	if fE != 0 {
		az = bd
		goto s
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	az = bd
	goto s
cO:
	iS = m.Env.PyObject_IsTrue(m, y)
	a = m.M
	bd = iS
	goto cP
aP:
	if 1073741823 < cr {
		goto aQ
	}
	fM = cr + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fM
	if fM != 0 {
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
	fK = 0
	fL = m.Env.PyLong_FromLong(m, fK)
	a = m.M
	if fL != 0 {
		goto cR
	}
	cz = fK
	cA = bb
	cB = c
	goto K
cC:
	fJ = fI + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = fJ
	n = c
	cr = fJ
	goto aP
cR:
	iT = *(*int32)(unsafe.Add(a, uint32(c)))
	n = fL
	cr = iT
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
	fN = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fN {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = fN + 1
cS:
	fO = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < fO {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = fO + 1
cT:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ai
	cs = 2
	ct = b + 56
	fP = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fP {
		F = ah
		N = ai
		be = cs
		bf = ct
		goto ab
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fQ
	if fQ != 0 {
		F = ah
		N = ai
		be = cs
		bf = ct
		goto ab
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	F = ah
	N = ai
	be = cs
	bf = ct
	goto ab
cy:
	fZ = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < fZ {
		goto aR
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = f0
	if f0 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aR:
	f1 = 0
	cu = m.Env.PyList_New(m, f1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cu
	if cu != 0 {
		goto bC
	}
	cv = f1
	cw = 63
	goto ai
}
func Fn8509(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dG, b, a3, dH, al, a4, aw, a5, ax, a6, ay, dI, dJ, az, a7, aA int32
	var a8, am, dK, dL, dM, aB, dN, dO, a9, aC, aD, ba, dP, bb, bc, aE int32
	var B, C, dQ, dR, dS, dT, bd, f, g, be, dU, dV, bf, dW, dX, dY int32
	var c, dZ, U, d0, d1, aF, d2, d3, d4, d5, bg, bh, q, d6, d7, d8 int32
	var d9, ea, aG, bi, bj, bk, bl, bm, eb, ec, bn, ed, ee, ef, D, bo int32
	var eg, eh, v, bp, bq, br, bs, ei, bt, bu, bv, bw, ej, ek, el, em int32
	var en, eo, ep, E, bx, by, eq, V, er, es, aH, et, eu, ev, ew, bz int32
	var r, ex, ey, ez, eA, eB, aI, bA, bB, bC, bD, bE, eC, eD, bF, eE int32
	var eF, eG, F, aJ, eH, eI, aK, bG, bH, bI, bJ, o, eJ, bK, eK, eL int32
	var eM, bL, bM, bN, bO, eN, eO, eP, eQ, eR, eS, eT, G, bP, bQ, bR int32
	var eU, W, eV, eW, aL, eX, eY, eZ, e0, bS, s, e1, e2, e3, e4, e5 int32
	var aM, bT, bU, bV, bW, bX, e6, e7, bY, e8, e9, fa, H, bZ, fb, fc int32
	var h, b0, b1, b2, b3, fd, fe, ff, b4, fg, b5, fh, b6, b7, b8, b9 int32
	var fi, ca, fj, fk, cb, cc, fl, fm, fn, cd, fo, ce, cf, fp, fq, cg int32
	var ch, fr, fs, ci, ft, cj, fu, ck, fv, fw, fx, fy, fz, fA, fB, fC int32
	var fD, fE, fF, fG, X, fH, Y, fI, fJ, aN, fK, fL, fM, fN, cl, t int32
	var fO, fP, fQ, fR, fS, aO, cm, cn, co, cp, fT, aP, fU, Z, cq, cr int32
	var fV, fW, fX, cs, fY, fZ, ct, f0, cu, f1, cv, f2, f3, j, cw, cx int32
	var f4, f5, cy, f6, f7, f8, I, cz, f9, ga, i, cA, cB, cC, cD, cE int32
	var cF, an, gb, gc, gd, ge, cG, cH, gf, gg, J, ao, cI, cJ, cK, w int32
	var cL, gh, gi, n, cM, gj, gk, cN, gl, gm, gn, K, gp, gq, aQ, aR int32
	var cO, cP, cQ, cR, aS, cS, cT, aa, u, cU, cV, cW, cX, ab, cY, cZ int32
	var c0, k, c1, gr, gs, c2, gt, gu, gv, l, aT, aU, c3, c4, c5, c6 int32
	var gw, gx, c7, c8, c9, gy, aV, ap, da, p, db, dc, dd, de, gz, gA int32
	var gB, gC, L, df, dg, dh, di, aW, aX, gD, aY, aq, dj, x, ac, ad int32
	var ae, af, dk, dl, aZ, a0, a1, a2, N, O, P, Q, dm, dn, ag, ah int32
	var ai, R, S, T, do, dp, y, z, dq, dr, ds, dt, d, du, e, dv int32
	var dw, A, ar, dx, dy, as, dz, dA, aj, at, gE, gF, gG, au, dB, dC int32
	var av, dD, dE, dF, ak int32
	var gH int64
	_, _, _ = dM, fE, gG
	dG = m.G0
	b = dG - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	a3 = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dH
	gH = *(*int64)(unsafe.Add(a, uint32(a3)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gH
	if l3 == 0 {
		goto D
	}
	al = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if al < 0 {
		goto e
	}
	if al == 0 {
		goto D
	}
	a4 = l1 + l2<<2
	switch l2 {
	case 0:
		goto ay
	case 1:
		goto E
	case 2:
		goto az
	default:
	}
aA:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	am = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = am + 50885
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = am + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = am + 29282
	dK = m.G16
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = m.Env.PyErr_Format(m, dL, am+107279, b+16)
	a = m.M
f:
	av = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if av == 0 {
		goto o
	}
	dD = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dD {
		goto o
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dE
	if dE != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
o:
	dF = m.G1
	Fn8167(m, dF+50860, 504, dF+1010)
	a = m.M
	ak = 0
g:
	m.G0 = b + 96
	return ak
e:
	au = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if au == 0 {
		goto f
	}
	dB = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dB {
		goto f
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dC
	if dC != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	at = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = at + 50885
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = at + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = at + 29282
	gE = m.G16
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	gG = m.Env.PyErr_Format(m, gF, at+107279, b+48)
	a = m.M
	goto e
aB:
	aj = B + 2
	goto c
aC:
	aj = B + 3
	goto c
h:
	f = *(*int32)(unsafe.Add(a, uint32(b)+88))
	g = *(*int32)(unsafe.Add(a, uint32(b)+92))
	be = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dU = m.G9
	dV = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[130])))
	if be == dU {
		goto aD
	}
	dW = m.G10
	if be != dW {
		goto aE
	}
aD:
	dX = Fn8438(m, g, bf)
	a = m.M
	c = dX
aF:
	if c == 0 {
		goto aG
	}
	dZ = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[131])))
	d0 = m.G5
	if U != d0 {
		goto aH
	}
	d1 = m.G5
	if c != d1 {
		goto i
	}
p:
	bl = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bl {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bl + 1
aI:
	bm = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eb = m.G9
	ec = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[132])))
	if bm == eb {
		goto aJ
	}
	ed = m.G10
	if bm != ed {
		goto aK
	}
aJ:
	ee = Fn8438(m, g, bn)
	a = m.M
	D = ee
aL:
	if D != 0 {
		goto aM
	}
	bo = 0
	N = f
	O = bo
	P = 507
	Q = bo
q:
	dm = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dm {
		ag = O
		ah = P
		ai = Q
		goto r
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dn
	if dn != 0 {
		ag = O
		ah = P
		ai = Q
		goto r
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	ag = O
	ah = P
	ai = Q
r:
	if ag == 0 {
		y = ah
		z = ai
		goto s
	}
	R = ag
	S = ah
	T = ai
t:
	do = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < do {
		y = S
		z = T
		goto s
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dp
	if dp != 0 {
		y = S
		z = T
		goto s
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	y = S
	z = T
s:
	if z == 0 {
		d = y
		goto a
	}
	dq = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dq {
		d = y
		goto a
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dr
	if dr != 0 {
		d = y
		goto a
	}
	ds = y
	dt = z
aN:
	m.Env.X_Py_Dealloc(m, dt)
	a = m.M
	d = ds
a:
	du = m.G1
	Fn8167(m, du+50860, d, du+1010)
	a = m.M
	e = 0
b:
	dv = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dv {
		A = e
		goto u
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dw
	if dw != 0 {
		A = e
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	A = e
u:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ar == 0 {
		goto v
	}
	dx = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dx {
		goto v
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dy
	if dy != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
v:
	as = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if as == 0 {
		ak = A
		goto g
	}
	dz = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dz {
		ak = A
		goto g
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dA
	if dA != 0 {
		ak = A
		goto g
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	ak = A
	goto g
F:
	a9 = (2 - l2) & 3
	if a9 == 0 {
		aE = l2
		goto aO
	}
	aC = l2
	aD = b + 88 + l2<<2
	ba = a9
aP:
	dP = *(*int32)(unsafe.Add(a, uint32(aD)))
	if dP == 0 {
		aj = aC
		goto c
	}
	bb = aC + 1
	bc = ba + -1
	if bc != 0 {
		aC = bb
		aD = aD + 4
		ba = bc
		goto aP
	}
	aE = bb
aO:
	if uint32(l2+1) < 3 {
		goto h
	}
	B = aE
	C = b + 88 + aE<<2
aQ:
	dQ = *(*int32)(unsafe.Add(a, uint32(C)))
	if dQ == 0 {
		aj = B
		goto c
	}
	dR = *(*int32)(unsafe.Add(a, uint32(C+4)))
	if dR != 0 {
		goto aR
	}
	aj = B + 1
	goto c
ay:
	aB = 0
	dN = m.G1
	dO = Fn8404(m, l3, a4, b+72, aB, b+88, l2, al, dN+50885, aB)
	a = m.M
	if dO < aB {
		goto e
	}
	goto F
D:
	if l2 != 2 {
		goto aA
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	a7 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < a7 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = a7 + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < a8 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = a8 + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aA
	goto h
E:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)))
	a6 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < a6 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = a6 + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ax
	ay = 0
	dI = m.G1
	dJ = Fn8404(m, l3, a4, b+72, ay, b+88, l2, al, dI+50885, ay)
	a = m.M
	if dJ < ay {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto F
az:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < a5 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = a5 + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aw
	goto E
aR:
	dS = *(*int32)(unsafe.Add(a, uint32(C+8)))
	if dS == 0 {
		goto aB
	}
	dT = *(*int32)(unsafe.Add(a, uint32(C+12)))
	if dT == 0 {
		goto aC
	}
	bd = B + 4
	if bd != 2 {
		B = bd
		C = C + 16
		goto aQ
	}
	goto h
aE:
	dY = m.Env.PyObject_GetItem(m, g, bf)
	a = m.M
	c = dY
	goto aF
G:
	if aZ == 0 {
		ag = a0
		ah = a1
		ai = a2
		goto r
	}
	N = aZ
	O = a0
	P = a1
	Q = a2
	goto q
d:
	dk = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dk {
		goto H
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dl
	if dl != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
H:
	aZ = af
	a0 = ac
	a1 = ad
	a2 = ae
	goto G
I:
	if 1073741823 < aY {
		e = aq
		goto b
	}
	dj = aY + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dj
	if dj != 0 {
		e = aq
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	e = aq
	goto b
w:
	gD = *(*int32)(unsafe.Add(a, uint32(h)))
	aY = gD
	aq = aX
	goto I
J:
	*(*int32)(unsafe.Add(a, uint32(h))) = aW
	aY = aW
	aq = h
	goto I
aW:
	gw = *(*int32)(unsafe.Add(a, uint32(l)+4))
	gx = m.G13
	if gw != gx {
		goto aX
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(l)))
	if c7 <= 1073741823 {
		goto aY
	}
	p = l
x:
	db = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(db)+52))
	dd = *(*int32)(unsafe.Add(a, uint32(db)+56))
	if dd == 0 {
		goto K
	}
	de = *(*int32)(unsafe.Add(a, uint32(dd)+4))
	if de == 0 {
		goto K
	}
	gz = m.T0[de].(func(*base.Module, int32, int32) int32)(m, k, p)
	a = m.M
	L = gz
L:
	if L != 0 {
		goto aZ
	}
	x = k
	ac = 0
	ad = aU
	ae = aT
	af = p
	goto d
M:
	c6 = 0
	x = c3
	ac = c6
	ad = c4
	ae = c5
	af = c6
	goto d
a0:
	eq = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[133])))
	er = m.G5
	if V != er {
		goto a1
	}
	es = m.G5
	if c != es {
		goto j
	}
y:
	bD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bD {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bD + 1
a2:
	bE = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eC = m.G9
	eD = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[132])))
	if bE == eC {
		goto a3
	}
	eE = m.G10
	if bE != eE {
		goto a4
	}
a3:
	eF = Fn8438(m, g, bF)
	a = m.M
	F = eF
a5:
	if F != 0 {
		goto a6
	}
	aJ = 0
	x = f
	ac = aJ
	ad = 509
	ae = aJ
	af = aJ
	goto d
N:
	if bk == 0 {
		goto a0
	}
	goto p
i:
	bh = 506
	q = m.Env.PyObject_RichCompare(m, c, U, int32(2))
	a = m.M
	if q == 0 {
		d = bh
		goto a
	}
	d6 = m.G26
	if q == d6 {
		goto O
	}
	d7 = m.G14
	if q == d7 {
		goto O
	}
	d8 = m.G5
	if q != d8 {
		goto a7
	}
O:
	d9 = m.G26
	aG = base.B2i32(q == d9)
a8:
	bi = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bi {
		goto P
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bj
	if bj != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
P:
	if aG < 0 {
		d = bh
		goto a
	}
	bk = aG
	goto N
aG:
	bg = m.G1
	Fn8167(m, bg+50860, 505, bg+1010)
	a = m.M
	A = 0
	goto u
aH:
	aF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d2 = m.G25
	if aF == d2 {
		goto i
	}
	d3 = m.G27
	if aF != d3 {
		goto a9
	}
	if c == U {
		goto p
	}
	goto i
a9:
	d4 = m.G33
	if aF != d4 {
		goto i
	}
	if c == U {
		goto p
	}
	d5 = m.Env.PyUnicode_Equal(m, c, U)
	a = m.M
	bk = base.B2i32(d5 != 0)
	goto N
a7:
	ea = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	aG = ea
	goto a8
aK:
	ef = m.Env.PyObject_GetItem(m, g, bn)
	a = m.M
	D = ef
	goto aL
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	eg = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	v = m.Env.PyObject_VectorcallMethod(m, eh, b+72, int32(-2147483646), int32(0))
	a = m.M
	bp = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bp {
		goto Q
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bq
	if bq != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
Q:
	br = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < br {
		goto R
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bs
	if bs != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
R:
	if v == 0 {
		d = 507
		goto a
	}
	ei = m.G11
	bt = *(*int32)(unsafe.Add(a, uint32(ei)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+52))
	bv = *(*int32)(unsafe.Add(a, uint32(bt)+56))
	if bv == 0 {
		goto S
	}
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	if bw == 0 {
		goto S
	}
	ej = m.G11
	ek = m.T0[bw].(func(*base.Module, int32, int32) int32)(m, ej, v)
	a = m.M
	E = ek
T:
	if E != 0 {
		goto ba
	}
	c3 = v
	c4 = 507
	c5 = 0
	goto M
S:
	if bu == 0 {
		goto bb
	}
	el = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	if el != 0 {
		em = m.G11
		en = Fn8498(m, em, v)
		a = m.M
		E = en
		goto T
	}
bb:
	eo = m.G11
	ep = Fn8499(m, eo, v)
	a = m.M
	E = ep
	goto T
ba:
	bx = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bx {
		e = E
		goto b
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = by
	if by != 0 {
		e = E
		goto b
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	e = E
	goto b
bc:
	eU = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[135])))
	eV = m.G5
	if W != eV {
		goto bd
	}
	eW = m.G5
	if c != eW {
		goto k
	}
z:
	bW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bW {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bW + 1
be:
	bX = *(*int32)(unsafe.Add(a, uint32(g)+4))
	e6 = m.G9
	e7 = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[132])))
	if bX == e6 {
		goto bf
	}
	e8 = m.G10
	if bX != e8 {
		goto bg
	}
bf:
	e9 = Fn8438(m, g, bY)
	a = m.M
	H = e9
bh:
	if H != 0 {
		goto bi
	}
	bZ = 0
	N = f
	O = bZ
	P = 511
	Q = bZ
	goto q
U:
	if bC == 0 {
		goto bc
	}
	goto y
j:
	bz = 508
	r = m.Env.PyObject_RichCompare(m, c, V, int32(2))
	a = m.M
	if r == 0 {
		d = bz
		goto a
	}
	ex = m.G26
	if r == ex {
		goto V
	}
	ey = m.G14
	if r == ey {
		goto V
	}
	ez = m.G5
	if r != ez {
		goto bj
	}
V:
	eA = m.G26
	aI = base.B2i32(r == eA)
bk:
	bA = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bA {
		goto W
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bB
	if bB != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
W:
	if aI < 0 {
		d = bz
		goto a
	}
	bC = aI
	goto U
a1:
	aH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	et = m.G25
	if aH == et {
		goto j
	}
	eu = m.G27
	if aH != eu {
		goto bl
	}
	if c == V {
		goto y
	}
	goto j
bl:
	ev = m.G33
	if aH != ev {
		goto j
	}
	if c == V {
		goto y
	}
	ew = m.Env.PyUnicode_Equal(m, c, V)
	a = m.M
	bC = base.B2i32(ew != 0)
	goto U
bj:
	eB = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	aI = eB
	goto bk
a4:
	eG = m.Env.PyObject_GetItem(m, g, bF)
	a = m.M
	F = eG
	goto a5
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	eH = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	aK = m.Env.PyObject_VectorcallMethod(m, eI, b+72, int32(-2147483646), int32(0))
	a = m.M
	bG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bG {
		goto X
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bH
	if bH != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
X:
	bI = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bI {
		goto Y
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bJ
	if bJ != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
Y:
	if aK == 0 {
		d = 509
		goto a
	}
	o = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if o == 0 {
		R = aK
		S = 509
		T = 0
		goto t
	}
	eJ = m.G33
	bK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if 1073741823 < bK {
		goto bm
	}
	eK = m.G33
	*(*int32)(unsafe.Add(a, uint32(eK))) = bK + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = aK
	eL = m.G33
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = eL
	eM = m.G9
	bL = *(*int32)(unsafe.Add(a, uint32(eM)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+52))
	bN = *(*int32)(unsafe.Add(a, uint32(bL)+56))
	if bN == 0 {
		goto Z
	}
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	if bO == 0 {
		goto Z
	}
	eN = m.G9
	eO = m.T0[bO].(func(*base.Module, int32, int32) int32)(m, eN, o)
	a = m.M
	G = eO
aa:
	if G != 0 {
		goto bn
	}
	bP = 0
	N = o
	O = bP
	P = 509
	Q = bP
	goto q
Z:
	if bM == 0 {
		goto bo
	}
	eP = *(*int32)(unsafe.Add(a, uint32(bM)+12))
	if eP != 0 {
		eQ = m.G9
		eR = Fn8498(m, eQ, o)
		a = m.M
		G = eR
		goto aa
	}
bo:
	eS = m.G9
	eT = Fn8499(m, eS, o)
	a = m.M
	G = eT
	goto aa
bn:
	bQ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bQ {
		e = G
		goto b
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bR
	if bR != 0 {
		e = G
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	e = G
	goto b
bp:
	fH = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[136])))
	fI = m.G5
	if Y != fI {
		goto bq
	}
	fJ = m.G5
	if c != fJ {
		goto l
	}
A:
	cp = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[121])))
	aP = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[137])))
	fU = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, fT, aP, fU)
	a = m.M
	if Z == 0 {
		goto br
	}
	cq = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cq {
		k = Z
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = cq + 1
	k = Z
ab:
	c1 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gr = m.G9
	gs = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[138])))
	if c1 == gr {
		goto bs
	}
	gt = m.G10
	if c1 != gt {
		goto bt
	}
bs:
	gu = Fn8438(m, g, c2)
	a = m.M
	l = gu
bu:
	aT = 0
	aU = 513
	if l != 0 {
		goto aW
	}
	c3 = k
	c4 = aU
	c5 = aT
	goto M
ac:
	if bV == 0 {
		goto bp
	}
	goto z
k:
	bS = 510
	s = m.Env.PyObject_RichCompare(m, c, W, int32(2))
	a = m.M
	if s == 0 {
		d = bS
		goto a
	}
	e1 = m.G26
	if s == e1 {
		goto ad
	}
	e2 = m.G14
	if s == e2 {
		goto ad
	}
	e3 = m.G5
	if s != e3 {
		goto bv
	}
ad:
	e4 = m.G26
	aM = base.B2i32(s == e4)
bw:
	bT = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bT {
		goto ae
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bU
	if bU != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ae:
	if aM < 0 {
		d = bS
		goto a
	}
	bV = aM
	goto ac
bd:
	aL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eX = m.G25
	if aL == eX {
		goto k
	}
	eY = m.G27
	if aL != eY {
		goto bx
	}
	if c == W {
		goto z
	}
	goto k
bx:
	eZ = m.G33
	if aL != eZ {
		goto k
	}
	if c == W {
		goto z
	}
	e0 = m.Env.PyUnicode_Equal(m, c, W)
	a = m.M
	bV = base.B2i32(e0 != 0)
	goto ac
bv:
	e5 = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	aM = e5
	goto bw
bg:
	fa = m.Env.PyObject_GetItem(m, g, bY)
	a = m.M
	H = fa
	goto bh
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	fb = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	h = m.Env.PyObject_VectorcallMethod(m, fc, b+72, int32(-2147483646), int32(0))
	a = m.M
	b0 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b0 {
		goto af
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b1
	if b1 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
af:
	b2 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < b2 {
		goto ag
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = b3
	if b3 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ag:
	if h == 0 {
		d = 511
		goto a
	}
	fd = *(*int32)(unsafe.Add(a, uint32(h)+4))
	fe = m.G27
	if fd != fe {
		goto by
	}
	ff = m.G5
	b4 = *(*int32)(unsafe.Add(a, uint32(ff)+4))
	fg = m.G27
	if b4 != fg {
		goto B
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if 15 < uint32(b5) {
		goto bz
	}
	fh = *(*int32)(unsafe.Add(a, uint32(h)+12))
	b6 = fh * (1 - b5&3)
	if b6 != 0 {
		goto bA
	}
	b7 = m.G5
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < b8 {
		aX = b7
		goto w
	}
	b9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b9))) = b8 + 1
	aX = b9
	goto w
ah:
	R = h
	S = 511
	T = 0
	goto t
m:
	if X != 0 {
		aX = X
		goto w
	}
	goto ah
by:
	fF = m.G5
	fG = m.Env.PyNumber_Or(m, h, fF)
	a = m.M
	X = fG
	goto m
B:
	cg = *(*int32)(unsafe.Add(a, uint32(b4)+48))
	if cg == 0 {
		goto n
	}
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+60))
	if ch == 0 {
		goto n
	}
	fr = m.G39
	fs = m.G5
	ci = m.T0[ch].(func(*base.Module, int32, int32) int32)(m, h, fs)
	a = m.M
	if fr != ci {
		X = ci
		goto m
	}
	ft = m.G39
	cj = *(*int32)(unsafe.Add(a, uint32(ft)))
	if 1073741823 < cj {
		goto n
	}
	fu = m.G39
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(fu))) = ck
	if ck != 0 {
		goto n
	}
	fv = m.G39
	m.Env.X_Py_Dealloc(m, fv)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 124
	fw = *(*int32)(unsafe.Add(a, uint32(h)+4))
	fx = *(*int32)(unsafe.Add(a, uint32(fw)+12))
	fy = m.G5
	fz = *(*int32)(unsafe.Add(a, uint32(fy)+4))
	fA = *(*int32)(unsafe.Add(a, uint32(fz)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fA
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fx
	fB = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 72
	fC = m.G16
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	fE = m.Env.PyErr_Format(m, fD, fB+107679, b)
	a = m.M
	goto ah
ai:
	fo = m.G27
	ce = *(*int32)(unsafe.Add(a, uint32(fo)+48))
	if ce == 0 {
		goto B
	}
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+60))
	if cf == 0 {
		goto B
	}
	fp = m.G5
	fq = m.T0[cf].(func(*base.Module, int32, int32) int32)(m, h, fp)
	a = m.M
	X = fq
	goto m
bz:
	fm = m.G5
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(fm)+8)))
	if fn&1 == 0 {
		goto ai
	}
	cd = *(*int32)(unsafe.Add(a, uint32(h)))
	if cd <= 1073741823 {
		goto bB
	}
	e = h
	goto b
bA:
	fi = m.G5
	ca = *(*int32)(unsafe.Add(a, uint32(fi)+8))
	if 15 < uint32(ca) {
		goto ai
	}
	fj = m.G5
	fk = *(*int32)(unsafe.Add(a, uint32(fj)+12))
	cb = fk * (1 - ca&3)
	if cb != 0 {
		goto bC
	}
	cc = *(*int32)(unsafe.Add(a, uint32(h)))
	if cc <= 1073741823 {
		goto bD
	}
	e = h
	goto b
bC:
	fl = m.Env.PyLong_FromSsize_t(m, cb|b6)
	a = m.M
	X = fl
	goto m
bD:
	aW = cc + 1
	goto J
bB:
	aW = cd + 1
	goto J
bE:
	fY = m.G1
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[139])))
	ct = Fn8451(m, c, fZ)
	a = m.M
	if 0 <= ct {
		goto bF
	}
	d = 514
	goto a
aj:
	if co == 0 {
		goto bE
	}
	goto A
l:
	cl = 512
	t = m.Env.PyObject_RichCompare(m, c, Y, int32(2))
	a = m.M
	if t == 0 {
		d = cl
		goto a
	}
	fO = m.G26
	if t == fO {
		goto ak
	}
	fP = m.G14
	if t == fP {
		goto ak
	}
	fQ = m.G5
	if t != fQ {
		goto bG
	}
ak:
	fR = m.G26
	aO = base.B2i32(t == fR)
bH:
	cm = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cm {
		goto al
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cn
	if cn != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
al:
	if aO < 0 {
		d = cl
		goto a
	}
	co = aO
	goto aj
bq:
	aN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fK = m.G25
	if aN == fK {
		goto l
	}
	fL = m.G27
	if aN != fL {
		goto bI
	}
	if c == Y {
		goto A
	}
	goto l
bI:
	fM = m.G33
	if aN != fM {
		goto l
	}
	if c == Y {
		goto A
	}
	fN = m.Env.PyUnicode_Equal(m, c, Y)
	a = m.M
	co = base.B2i32(fN != 0)
	goto aj
bG:
	fS = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	aO = fS
	goto bH
br:
	cr = m.Env.PyErr_Occurred(m)
	a = m.M
	if cr == 0 {
		goto am
	}
	fV = m.G20
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	fX = m.Env.PyErr_GivenExceptionMatches(m, cr, fW)
	a = m.M
	if fX != 0 {
		goto bJ
	}
	d = 513
	goto a
am:
	cs = Fn8170(m, aP)
	a = m.M
	if cs != 0 {
		k = cs
		goto ab
	}
	d = 513
	goto a
bJ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto am
bF:
	if ct == 0 {
		goto bK
	}
	f0 = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[140])))
	f1 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(f1)+72))
	if cv == 0 {
		goto bL
	}
	f2 = m.T0[cv].(func(*base.Module, int32, int32) int32)(m, f, cu)
	a = m.M
	j = f2
bM:
	if j != 0 {
		goto bN
	}
	d = 515
	goto a
an:
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	if cK != 0 {
		goto bO
	}
	if 1073741823 < w {
		goto ao
	}
	cL = w + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cL
	if cL != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ao:
	gh = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[141])))
	n = Fn8159(m, gi)
	a = m.M
	if n == 0 {
		d = an
		goto a
	}
	cM = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gj = m.G9
	gk = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[142])))
	if cM == gj {
		goto bP
	}
	gl = m.G10
	if cM != gl {
		goto bQ
	}
bP:
	gm = Fn8438(m, g, cN)
	a = m.M
	K = gm
bR:
	if K == 0 {
		goto bS
	}
	gp = *(*int32)(unsafe.Add(a, uint32(n)+4))
	gq = m.G32
	if gp == gq {
		goto bT
	}
	aS = 0
	cS = b + 76
	cT = -2147483647
	aa = n
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = K
	u = Fn8160(m, aa, cS, cT, 0)
	a = m.M
	Fn8127(m, aS)
	a = m.M
	cU = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cU {
		goto ap
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cV
	if cV != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ap:
	cW = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cW {
		goto aq
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cX
	if cX != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aq:
	if u == 0 {
		d = an
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ab {
		e = u
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ab + 1
	if ab == 1073741823 {
		e = u
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ab
	if ab != 0 {
		e = u
		goto b
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	e = u
	goto b
bK:
	gf = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[143])))
	J = Fn8159(m, gg)
	a = m.M
	if J != 0 {
		goto bV
	}
	d = 516
	goto a
bL:
	f3 = m.Env.PyObject_GetAttr(m, f, cu)
	a = m.M
	j = f3
	goto bM
bN:
	cw = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cw {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = cw + 1
bW:
	cx = *(*int32)(unsafe.Add(a, uint32(g)+4))
	f4 = m.G9
	f5 = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[142])))
	if cx == f4 {
		goto bX
	}
	f6 = m.G10
	if cx != f6 {
		goto bY
	}
bX:
	f7 = Fn8438(m, g, cy)
	a = m.M
	I = f7
bZ:
	if I != 0 {
		goto b0
	}
	cz = 0
	x = j
	ac = cz
	ad = 515
	ae = j
	af = cz
	goto d
bY:
	f8 = m.Env.PyObject_GetItem(m, g, cy)
	a = m.M
	I = f8
	goto bZ
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = I
	f9 = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	i = m.Env.PyObject_VectorcallMethod(m, ga, b+72, int32(-2147483646), int32(0))
	a = m.M
	cA = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cA {
		goto ar
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cB
	if cB != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ar:
	cC = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cC {
		goto as
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cD
	if cD != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
as:
	cE = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cE {
		goto at
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cF
	if cF != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
at:
	an = 515
	if i == 0 {
		d = an
		goto a
	}
	gb = m.G26
	if i == gb {
		goto au
	}
	gc = m.G14
	if i == gc {
		goto au
	}
	gd = m.G5
	if i != gd {
		goto b1
	}
au:
	ge = m.G26
	cK = base.B2i32(i == ge)
	goto an
b1:
	cG = 0
	cH = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if cG <= cH {
		cK = cH
		goto an
	}
	aZ = i
	a0 = cG
	a1 = 515
	a2 = 0
	goto G
bV:
	ao = Fn8500(m, J, c)
	a = m.M
	if ao == 0 {
		R = J
		S = 516
		T = 0
		goto t
	}
	cI = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cI {
		e = ao
		goto b
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cJ
	if cJ != 0 {
		e = ao
		goto b
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	e = ao
	goto b
bQ:
	gn = m.Env.PyObject_GetItem(m, g, cN)
	a = m.M
	K = gn
	goto bR
bO:
	if 1073741823 < w {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = w + 1
	if w == 1073741823 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = w
	if w != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
C:
	e = i
	goto b
bS:
	cY = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cY {
		d = an
		goto a
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cZ
	c0 = 515
	if cZ != 0 {
		d = c0
		goto a
	}
	ds = c0
	dt = n
	goto aN
bT:
	aQ = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cO = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < cO {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = cO + 1
b2:
	cP = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < cP {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = cP + 1
b3:
	cQ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cQ {
		goto av
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cR
	if cR != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
av:
	aS = aR
	cS = b + 72
	cT = 2
	aa = aQ
	goto bU
bt:
	gv = m.Env.PyObject_GetItem(m, g, c2)
	a = m.M
	l = gv
	goto bu
aw:
	if 1073741823 < aV {
		p = ap
		goto x
	}
	da = aV + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = da
	if da != 0 {
		p = ap
		goto x
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	p = ap
	goto x
aX:
	c9 = m.Env.PySequence_Tuple(m, l)
	a = m.M
	if c9 != 0 {
		goto b4
	}
	x = k
	ac = l
	ad = aU
	ae = aT
	af = 0
	goto d
aY:
	c8 = c7 + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = c8
	aV = c8
	ap = l
	goto aw
b4:
	gy = *(*int32)(unsafe.Add(a, uint32(l)))
	aV = gy
	ap = c9
	goto aw
K:
	if dc == 0 {
		goto b5
	}
	gA = *(*int32)(unsafe.Add(a, uint32(dc)+12))
	if gA != 0 {
		gB = Fn8498(m, k, p)
		a = m.M
		L = gB
		goto L
	}
b5:
	gC = Fn8499(m, k, p)
	a = m.M
	L = gC
	goto L
aZ:
	df = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < df {
		goto ax
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dg
	if dg != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ax:
	dh = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dh {
		e = L
		goto b
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = di
	if di != 0 {
		e = L
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	e = L
	goto b
}
