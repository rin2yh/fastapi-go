//go:build !arm64 && !amd64

package p64

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p63"
	"unsafe"
)

func Fn386(m *base.Module, l0 int32) int32 {
	Fn380(m, l0)
	return 0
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
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = a6 + 60762
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = a6 + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = a6 + 107542
	gT = m.G16
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	gV = m.Env.PyErr_Format(m, gU, a6+106922, b+176)
	a = m.M
d:
	gJ = m.G1
	Fn780(m, gJ+60735, 2472, gJ+2244)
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
	Fn780(m, gy+60735, g, gy+2244)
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
	Fn780(m, cG+60735, 2476, cG+2244)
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
	gN = Fn927(m, l3, l1+l2<<2, b+232, by, b+228, l2, bw, gM+60762, by)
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
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = a4 + 60762
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = a4 + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = a4 + 107542
	gO = m.G16
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	gQ = m.Env.PyErr_Format(m, gP, a4+106922, b+208)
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
	Fn780(m, gx+60735, bq, gx+2244)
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
	jD = m.Env.PyErr_Format(m, jC, gl+55781, b+160)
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
	hH = m.Env.PyErr_Format(m, hG, hE+107006, b+128)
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
	hM = m.Env.PyErr_Format(m, hL, dx+55781, b+144)
	a = m.M
	hN = m.G5
	q = hN
	r = j
	s = e
	t = bN
	u = dw
	goto b
bF:
	dy = 107542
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
	jy = m.Env.PyErr_Format(m, jx, ge+55781, b+112)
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
	iZ = m.Env.PyErr_Format(m, iY, fi+55781, b+64)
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
	iP = m.Env.PyErr_Format(m, iO, iM+107006, b+32)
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
	iS = m.Env.PyErr_Format(m, iR, eV+55781, b+48)
	a = m.M
	q = d
	r = k
	s = c
	t = b5
	u = eU
	goto b
cu:
	eW = 107542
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
	fj = 107542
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
	i8 = m.Env.PyErr_Format(m, i7, i5+107006, b+80)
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
	jb = m.Env.PyErr_Format(m, ja, fC+55781, b+96)
	a = m.M
	q = d
	r = l
	s = c
	t = cc
	u = fB
	goto b
cG:
	fD = 107542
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
	gf = 107542
	goto ca
a6:
	gm = 107542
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
	fV = m.Env.PyErr_Format(m, fU, H+106922, b)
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
	in = m.Env.PyErr_Format(m, im, aG+106922, b+64)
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
func Fn2355(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var H, eX, b, a3, a4, a5, bC, a6, bD, a7, bE, a8, bF, a9, bG, ba int32
	var eY, eZ, bH, e0, am, bI, bb, bJ, e1, an, bK, bc, bL, e2, ao, bM int32
	var bd, bN, e3, bO, e4, bP, be, e5, ap, e6, e7, e8, aq, bQ, bR, I int32
	var ar, bS, bT, as, bU, bV, bW, at, bX, bY, bZ, b0, au, b1, bf, bg int32
	var bh, bi, bj, b2, e9, av, b3, bk, fa, aw, b4, bl, fb, ax, b5, bm int32
	var fc, b6, fd, b7, d, u, e, z, v, b8, b9, ca, w, cb, cc, cd int32
	var ce, fe, cf, cg, ay, bn, ff, J, fg, ch, ci, cj, fh, fi, fj, az int32
	var ck, cl, aA, cm, cn, aB, co, cp, aC, cq, cr, cs, fk, fl, ct, cu int32
	var fm, fn, E, cv, cw, bo, fo, fp, c, cx, cy, cz, fq, fr, fs, ft int32
	var fu, aD, fv, cA, fw, cB, fx, cC, cD, fy, aE, fz, cE, fA, cF, fB int32
	var cG, cH, aF, fC, fD, aG, fE, fF, X, Y, cI, cJ, fG, cK, fH, fI int32
	var fJ, fK, cL, cM, cN, fL, fM, fN, fO, cO, cP, cQ, aH, fP, fQ, aI int32
	var fR, fS, Z, aa, cR, cS, cT, fT, bp, fU, ab, cU, cV, fV, fW, fX int32
	var cW, x, fY, cX, fZ, cY, f0, f1, y, cZ, c0, f2, f3, bq, br, c1 int32
	var c2, c3, c4, ac, c5, K, c6, c7, o, c8, c9, da, db, dc, f4, f5 int32
	var dd, de, aJ, df, f6, dg, bs, dh, di, ad, f7, f8, f9, ga, dj, dk int32
	var dl, gb, gc, gd, aK, dm, bt, dn, bu, do, dp, ae, af, dq, dr, p int32
	var ds, dt, du, ge, bv, A, ag, gf, gg, dv, dw, dx, dy, dz, g, f int32
	var gh, gi, gj, gk, dA, dB, gl, L, dC, gm, gn, B, dD, dE, dF, gp int32
	var gq, dG, gr, gs, gt, gu, dH, gv, gw, ah, dI, dJ, aL, dK, dL, dM int32
	var gx, dN, gy, dO, gz, gA, t, gB, gC, gD, gE, dP, dQ, dR, dS, gF int32
	var aM, gG, dT, gH, gI, F, dU, ai, dV, dW, dX, bw, dY, dZ, gJ, d0 int32
	var gK, gL, aN, d1, d2, gM, d3, gN, d4, gO, gP, bx, d5, d6, N, C int32
	var D, O, gQ, d7, gR, d8, gS, gT, d9, gU, ea, gV, eb, gW, gX, ec int32
	var gY, ed, gZ, ee, g0, g1, ef, eg, eh, ei, P, Q, R, S, ej, ek int32
	var el, em, en, eo, ep, g2, eq, er, g3, g4, g5, es, et, q, r, s int32
	var aO, by, bz, bA, eu, ev, ew, aP, aQ, aR, bB, ex, ey, aS, aT, aU int32
	var aV, aW, aX, G, ez, eA, h, i, j, k, l, n, eB, T, U, aj int32
	var ak, V, W, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, aY, eM, eN int32
	var aZ, eO, eP, a0, eQ, eR, a1, eS, eT, a2, eU, eV, al int32
	var eW, g6, g7, g8 int64
	_, _, _, _, _, _, _ = e8, fg, fj, ga, gd, gu, g5
	H = 0
	eX = m.G0
	b = eX - 192
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = H
	eW = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = eW
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = eW
	a3 = m.G1
	g6 = *(*int64)(unsafe.Add(a, uint32(a3)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(a3)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(a3)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = g8
	if l3 == H {
		goto A
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a4 < 0 {
		goto i
	}
	if a4 == 0 {
		goto A
	}
	switch l2 {
	case 0:
		goto B
	case 1:
		goto C
	case 2:
		goto D
	case 3:
		goto E
	case 4:
		goto F
	case 5:
		goto au
	default:
	}
av:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = J + 87399
	fg = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto aw
	}
	ch = J + 7868
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ch
	if l2 < 1 {
		goto ay
	}
	ci = 5
az:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ci
	if l2 < 1 {
		goto aA
	}
	cj = J + 29282
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cj
	fh = m.G16
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	fj = m.Env.PyErr_Format(m, fi, J+106922, b)
	a = m.M
c:
	az = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if az == 0 {
		goto j
	}
	ck = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < ck {
		goto j
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = cl
	if cl != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
j:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if aA == 0 {
		goto k
	}
	cm = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cm {
		goto k
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = cn
	if cn != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
k:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if aB == 0 {
		goto l
	}
	co = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < co {
		goto l
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = cp
	if cp != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
l:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if aC == 0 {
		goto m
	}
	cq = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cq {
		goto m
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = cr
	if cr != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
m:
	cs = m.G1
	Fn2266(m, cs+84030, 12, cs+777)
	a = m.M
	al = 0
d:
	m.G0 = b + 192
	return al
n:
	if U == 0 {
		goto o
	}
	eC = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < eC {
		goto o
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = eD
	if eD != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
o:
	if W == 0 {
		goto p
	}
	eE = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < eE {
		goto p
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = eF
	if eF != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
p:
	if T == 0 {
		goto q
	}
	eG = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eG {
		goto q
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = eH
	if eH != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
q:
	eI = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < eI {
		goto G
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = eJ
	if eJ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
G:
	eK = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < eK {
		goto H
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = eL
	if eL != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
H:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if aY == 0 {
		goto r
	}
	eM = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < eM {
		goto r
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = eN
	if eN != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
r:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if aZ == 0 {
		goto s
	}
	eO = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < eO {
		goto s
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = eP
	if eP != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
s:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if a0 == 0 {
		goto t
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < eQ {
		goto t
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = eR
	if eR != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
t:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if a1 == 0 {
		goto u
	}
	eS = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < eS {
		goto u
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = eT
	if eT != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
u:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if a2 == 0 {
		al = V
		goto d
	}
	eU = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < eU {
		al = V
		goto d
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = eV
	if eV != 0 {
		al = V
		goto d
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
	al = V
	goto d
a:
	eB = m.G1
	Fn2266(m, eB+84030, l, eB+777)
	a = m.M
	T = h
	U = i
	aj = j
	ak = k
	V = ca
	W = n
	goto n
aC:
	fo = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[39])))
	c = m.Env.PyUnicode_Join(m, fp, E)
	a = m.M
	if c != 0 {
		goto aD
	}
	cx = 0
	aO = E
	by = 29
	bz = cx
	bA = cx
aE:
	eu = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < eu {
		goto I
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = ev
	if ev != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
I:
	if bA != 0 {
		aP = by
		aQ = bz
		aR = bA
		goto J
	}
	ew = 0
	aV = ew
	aW = ew
	aX = by
	G = bz
v:
	if G == 0 {
		goto w
	}
	ez = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ez {
		goto w
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eA
	if eA != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
w:
	h = aV
	i = c
	j = d
	k = e
	l = aX
	n = aW
	goto a
K:
	bo = 0
	h = bo
	i = bo
	j = d
	k = e
	l = 29
	n = bo
	goto a
L:
	cv = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cv {
		goto M
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cw
	if cw != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
M:
	if E != 0 {
		goto aC
	}
	goto K
N:
	fn = m.Env.PyObject_VectorcallDict(m, ay, cf, int32(-2147483646), int32(0))
	a = m.M
	E = fn
	goto L
O:
	cu = *(*int32)(unsafe.Add(a, uint32(ay+ct)))
	if cu == 0 {
		goto N
	}
	fm = m.T0[cu].(func(*base.Module, int32, int32, int32, int32) int32)(m, ay, cf, -2147483646, 0)
	a = m.M
	E = fm
	goto L
aF:
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+85)))
	if fk&8 == 0 {
		goto N
	}
	fl = *(*int32)(unsafe.Add(a, uint32(bn)+28))
	ct = fl
	goto O
e:
	v = *(*int32)(unsafe.Add(a, uint32(b)+160))
	b8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b8 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = b8 + 1
aG:
	b9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b9 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = b9 + 1
aH:
	ca = 0
	w = m.Env.PyTuple_New(m, int32(4))
	a = m.M
	if w == ca {
		goto K
	}
	cb = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cb {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = cb + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = z
	cc = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cc {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cc + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = e
	cd = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cd {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cd + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = d
	ce = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ce {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ce + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = w
	fe = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = fe
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	cf = b + 132
	cg = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[40])))
	bn = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	ff = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[41])))
	if bn != ff {
		goto aF
	}
	ct = 24
	goto O
A:
	I = 0
	switch l2 + -1 {
	case 0:
		bf = I
		bg = H
		bh = I
		bi = I
		goto P
	case 1:
		bY = H
		bZ = I
		b0 = I
		goto Q
	case 2:
		bV = H
		bW = I
		goto R
	case 3:
		bT = H
		goto S
	case 4:
		goto aM
	default:
		goto av
	}
i:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if aq == 0 {
		goto c
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bQ {
		goto c
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = bR
	if bR != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	goto c
B:
	ba = 0
	eY = m.G1
	eZ = Fn2356(m, l3, l1+l2<<2, b+128, ba, b+160, l2, a4, eY+87399, ba)
	a = m.M
	if eZ < ba {
		goto i
	}
	bH = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if bH != 0 {
		bb = bH
		goto aN
	}
	e0 = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[39])))
	bI = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bI {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bI + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = am
	bb = am
aN:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if bJ != 0 {
		bc = bJ
		goto aP
	}
	e1 = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[39])))
	bK = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bK {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bK + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = an
	bc = an
aP:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if bL != 0 {
		bd = bL
		goto aR
	}
	e2 = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[39])))
	bM = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bM {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bM + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ao
	bd = ao
aR:
	bN = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if bN != 0 {
		be = bN
		goto aT
	}
	e3 = m.G5
	bO = *(*int32)(unsafe.Add(a, uint32(e3)))
	if 1073741823 < bO {
		goto aU
	}
	e4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(e4))) = bO + 1
aU:
	bP = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bP
	be = bP
aT:
	if l2 != 0 {
		d = bd
		u = be
		e = bc
		z = bb
		goto e
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if e5 != 0 {
		d = bd
		u = be
		e = bc
		z = bb
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+112))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 1
	ap = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ap + 87399
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ap + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ap + 107542
	e6 = m.G16
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	e8 = m.Env.PyErr_Format(m, e7, ap+106922, b+96)
	a = m.M
	goto i
C:
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bG = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < bG {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = bG + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = a9
	goto B
D:
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < bF {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = bF + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = a8
	goto C
E:
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < bE {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = bE + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = a7
	goto D
F:
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < bD {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = bD + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = a6
	goto E
au:
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bC = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < bC {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = bC + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = a5
	goto F
P:
	bj = *(*int32)(unsafe.Add(a, uint32(l1)))
	b2 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < b2 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = b2 + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bj
	if bi != 0 {
		bk = bi
		goto a1
	}
	e9 = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[39])))
	b3 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < b3 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = b3 + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = av
	bk = av
a1:
	if bh != 0 {
		bl = bh
		goto a3
	}
	fa = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[39])))
	b4 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < b4 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = b4 + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aw
	bl = aw
a3:
	if bf != 0 {
		bm = bf
		goto a5
	}
	fb = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[39])))
	b5 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < b5 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = b5 + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ax
	bm = ax
a5:
	if bg != 0 {
		d = bm
		u = bg
		e = bl
		z = bk
		goto e
	}
	fc = m.G5
	b6 = *(*int32)(unsafe.Add(a, uint32(fc)))
	if 1073741823 < b6 {
		goto a7
	}
	fd = m.G5
	*(*int32)(unsafe.Add(a, uint32(fd))) = b6 + 1
a7:
	b7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = b7
	d = bm
	u = b7
	e = bl
	z = bk
	goto e
Q:
	au = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < b1 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = b1 + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = au
	bf = bZ
	bg = bY
	bh = b0
	bi = au
	goto P
R:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bX = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bX {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bX + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = at
	bY = bV
	bZ = bW
	b0 = at
	goto Q
S:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bU {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bU + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = as
	bV = bT
	bW = as
	goto R
aM:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bS = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bS {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bS + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ar
	bT = ar
	goto S
aw:
	ch = J + 8549
	goto ax
ay:
	ci = 1
	goto az
aA:
	cj = J + 107542
	goto aB
f:
	aV = 0
	aW = aS
	aX = aT
	G = aU
	goto v
J:
	bB = 0
	ex = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ex {
		aS = bB
		aT = aP
		aU = aQ
		goto f
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = ey
	if ey != 0 {
		aS = bB
		aT = aP
		aU = aQ
		goto f
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	aV = 0
	aW = bB
	aX = aP
	G = aQ
	goto v
aD:
	cy = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cy {
		goto T
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cz
	if cz != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
T:
	fq = m.G5
	if c != fq {
		goto bc
	}
	fr = m.G1
	fs = m.G16
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	m.Env.PyErr_SetString(m, ft, fr+71687)
	a = m.M
	fu = m.G5
	q = 0
	r = fu
	s = 30
b:
	h = q
	i = r
	j = d
	k = e
	l = s
	n = 0
	goto a
bc:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if aD&28 != 4 {
		goto bd
	}
	fv = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aD&32 == 0 {
		goto be
	}
	if aD&64 != 0 {
		goto bf
	}
	cA = 28
bg:
	cB = c + cA
bh:
	fx = m.Env.Memchr(m, cB, int32(13), fv)
	a = m.M
	if fx == 0 {
		aE = aD
		goto U
	}
x:
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aF
	fC = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = fD
	aG = 31
	fE = m.G34
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	X = Fn2257(m, fF, b+132, -2147483647, aF)
	a = m.M
	if X == aF {
		q = aF
		r = c
		s = aG
		goto b
	}
	Y = 0
	Fn2299(m, X, Y, Y)
	a = m.M
	cI = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cI {
		q = Y
		r = c
		s = aG
		goto b
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cJ
	if cJ != 0 {
		q = Y
		r = c
		s = aG
		goto b
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	q = Y
	r = c
	s = aG
	goto b
V:
	q = et
	r = c
	s = 30
	goto b
W:
	fG = m.G5
	if u != fG {
		goto bi
	}
	cK = 0
	N = cK
	C = d
	D = e
	O = cK
bj:
	gQ = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[43])))
	gR = *(*int32)(unsafe.Add(a, uint32(v)+4))
	d8 = *(*int32)(unsafe.Add(a, uint32(gR)+76))
	if d8 == 0 {
		goto bk
	}
	gS = m.T0[d8].(func(*base.Module, int32, int32, int32) int32)(m, v, d7, z)
	a = m.M
	d9 = gS
bl:
	if 0 <= d9 {
		goto bm
	}
	h = N
	i = c
	j = C
	k = D
	l = 50
	n = O
	goto a
U:
	if aE&28 != 4 {
		goto bn
	}
	fz = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aE&32 == 0 {
		goto bo
	}
	if aE&64 != 0 {
		goto bp
	}
	cE = 28
bq:
	cF = c + cE
br:
	fB = m.Env.Memchr(m, cF, int32(10), fz)
	a = m.M
	if fB != 0 {
		goto x
	}
	goto W
bd:
	cC = 0
	cD = m.Env.PyUnicode_FindChar(m, c, int32(13), cC, int32(2147483647), int32(1))
	a = m.M
	if cD == -2 {
		et = cC
		goto V
	}
	if -1 < cD {
		goto x
	}
	fy = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aE = fy
	goto U
be:
	fw = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cB = fw
	goto bh
bf:
	cA = 20
	goto bg
bn:
	cG = 0
	cH = m.Env.PyUnicode_FindChar(m, c, int32(10), cG, int32(2147483647), int32(1))
	a = m.M
	if cH == -2 {
		et = cG
		goto V
	}
	if cH < 0 {
		goto W
	}
	goto x
bo:
	fA = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cF = fA
	goto br
bp:
	cE = 20
	goto bq
X:
	q = es
	r = c
	s = 38
	goto b
y:
	q = 0
	r = c
	s = 41
	goto b
Y:
	em = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < em {
		goto Z
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = en
	if en != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
Z:
	eo = 41
	ep = 0
	g2 = Fn2359(m)
	a = m.M
	if g2 != 0 {
		aS = ep
		aT = eo
		aU = A
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = el
	eq = m.G1
	if A != 0 {
		goto bs
	}
	er = 29282
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eq + er
	g3 = m.G34
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	g5 = m.Env.PyErr_Format(m, g4, eq+55781, b+80)
	a = m.M
	aS = ep
	aT = eo
	aU = A
	goto f
g:
	ej = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ej {
		h = P
		i = c
		j = d
		k = e
		l = Q
		n = R
		goto a
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ek
	if ek != 0 {
		h = P
		i = c
		j = d
		k = e
		l = Q
		n = R
		goto a
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	h = P
	i = c
	j = d
	k = e
	l = Q
	n = R
	goto a
bi:
	fH = m.G26
	if e == fH {
		goto aa
	}
	fI = m.G14
	if e == fI {
		goto aa
	}
	fJ = m.G5
	if e != fJ {
		goto bu
	}
aa:
	fK = m.G26
	cN = base.B2i32(e == fK)
bv:
	if cN != 0 {
		goto bw
	}
	fL = m.G26
	if d == fL {
		goto ab
	}
	fM = m.G14
	if d == fM {
		goto ab
	}
	fN = m.G5
	if d != fN {
		goto bx
	}
ab:
	fO = m.G26
	cQ = base.B2i32(d == fO)
by:
	if cQ == 0 {
		goto bz
	}
bw:
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aH
	fP = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = fQ
	aI = 39
	fR = m.G16
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	Z = Fn2257(m, fS, b+132, -2147483647, aH)
	a = m.M
	if Z == aH {
		q = aH
		r = c
		s = aI
		goto b
	}
	aa = 0
	Fn2299(m, Z, aa, aa)
	a = m.M
	cR = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cR {
		q = aa
		r = c
		s = aI
		goto b
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cS
	if cS != 0 {
		q = aa
		r = c
		s = aI
		goto b
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	q = aa
	r = c
	s = aI
	goto b
bu:
	cL = 0
	cM = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if cM < cL {
		es = cL
		goto X
	}
	cN = cM
	goto bv
bz:
	cT = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[45])))
	bp = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[46])))
	fU = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, fT, bp, fU)
	a = m.M
	if ab == 0 {
		goto bA
	}
	cU = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cU {
		x = ab
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = cU + 1
	x = ab
ac:
	fY = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[47])))
	fZ = *(*int32)(unsafe.Add(a, uint32(x)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(fZ)+72))
	if cY == 0 {
		goto bB
	}
	f0 = m.T0[cY].(func(*base.Module, int32, int32) int32)(m, x, cX)
	a = m.M
	y = f0
bC:
	if y != 0 {
		goto bD
	}
	aP = 41
	aQ = 0
	aR = x
	goto J
bx:
	cO = 0
	cP = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if cP < cO {
		es = cO
		goto X
	}
	cQ = cP
	goto by
bA:
	cV = m.Env.PyErr_Occurred(m)
	a = m.M
	if cV == 0 {
		goto bE
	}
	fV = m.G20
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	fX = m.Env.PyErr_GivenExceptionMatches(m, cV, fW)
	a = m.M
	if fX == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bE:
	cW = Fn2273(m, bp)
	a = m.M
	if cW == 0 {
		goto y
	}
	x = cW
	goto ac
bB:
	f1 = m.Env.PyObject_GetAttr(m, x, cX)
	a = m.M
	y = f1
	goto bC
bD:
	cZ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cZ {
		goto ad
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = c0
	if c0 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ad:
	f2 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	f3 = m.G32
	if f2 == f3 {
		goto bF
	}
	ac = y
	c5 = b + 132
	K = 0
	c6 = -2147483647
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = K
	c7 = 0
	o = Fn2257(m, ac, c5, c6, c7)
	a = m.M
	if K == c7 {
		goto z
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < c8 {
		goto z
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = c9
	if c9 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
z:
	da = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < da {
		goto ae
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = db
	if db != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ae:
	if o == 0 {
		goto y
	}
	dc = *(*int32)(unsafe.Add(a, uint32(o)+4))
	f4 = m.G13
	if dc == f4 {
		goto bH
	}
	f5 = m.G11
	if dc != f5 {
		goto bI
	}
	dd = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if dd != 2 {
		ad = dd
		goto af
	}
	de = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(de)))
	df = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < df {
		dg = de
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = df + 1
	f6 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	dg = f6
bJ:
	bs = *(*int32)(unsafe.Add(a, uint32(dg)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(bs)))
	if dh <= 1073741823 {
		bu = bs
		do = dh
		dp = aJ
		goto ag
	}
	ae = bs
	af = aJ
ah:
	dq = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dq {
		g = ae
		f = af
		goto h
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dr
	if dr == 0 {
		dx = ae
		dy = af
		dz = o
		goto ai
	}
	g = ae
	f = af
h:
	gh = m.G26
	if g == gh {
		goto aj
	}
	gi = m.G14
	if g == gi {
		goto aj
	}
	gj = m.G5
	if g != gj {
		goto bK
	}
aj:
	gk = m.G26
	dB = base.B2i32(g == gk)
bL:
	if dB == 0 {
		goto bM
	}
	gl = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[48])))
	dC = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dC {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = dC + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = f
	gm = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = L
	B = m.Env.PyObject_VectorcallMethod(m, gn, b+128, int32(-2147483645), int32(0))
	a = m.M
	dD = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dD {
		goto ak
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dE
	if dE != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ak:
	if B != 0 {
		goto bO
	}
	h = g
	i = c
	j = d
	k = e
	l = 44
	n = f
	goto a
bF:
	bq = *(*int32)(unsafe.Add(a, uint32(y)+8))
	br = *(*int32)(unsafe.Add(a, uint32(y)+12))
	c1 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < c1 {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = c1 + 1
bP:
	c2 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < c2 {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = c2 + 1
bQ:
	c3 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < c3 {
		goto al
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = c4
	if c4 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
al:
	ac = bq
	c5 = b + 128
	K = br
	c6 = 2
	goto bG
ai:
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
	g = dx
	f = dy
	goto h
bR:
	dt = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dt {
		goto am
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = du
	if du != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
am:
	ge = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(ge)+112))
	A = m.T0[bv].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	if A != 0 {
		goto bS
	}
	el = 0
	goto Y
an:
	ds = 0
	P = ds
	Q = 41
	R = ds
	S = o
	goto g
bI:
	p = m.Env.PyObject_GetIter(m, o)
	a = m.M
	if p != 0 {
		goto bR
	}
	goto an
ag:
	*(*int32)(unsafe.Add(a, uint32(bu))) = do + 1
	ae = bu
	af = dp
	goto ah
bT:
	aK = *(*int32)(unsafe.Add(a, uint32(o)+16))
	dm = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < dm {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = dm + 1
bU:
	bt = *(*int32)(unsafe.Add(a, uint32(o)+20))
	dn = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741824 <= dn {
		ae = bt
		af = aK
		goto ah
	}
	bu = bt
	do = dn
	dp = aK
	goto ag
af:
	if ad < 3 {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	f7 = m.G1
	f8 = m.G34
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	ga = m.Env.PyErr_Format(m, f9, f7+107006, b+48)
	a = m.M
	goto an
bH:
	di = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if di == 2 {
		goto bT
	}
	ad = di
	goto af
bV:
	dj = 0
	if ad < dj {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	dk = m.G1
	if ad != 0 {
		goto bX
	}
	dl = 29282
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dk + dl
	gb = m.G34
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	gd = m.Env.PyErr_Format(m, gc, dk+55781, b+64)
	a = m.M
bW:
	P = 0
	Q = 41
	R = dj
	S = o
	goto g
bX:
	dl = 107542
	goto bY
bS:
	ag = m.T0[bv].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	if ag == 0 {
		el = 1
		goto Y
	}
	gf = m.T0[bv].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	gg = Fn2357(m, gf)
	a = m.M
	if !(0 <= gg) {
		aO = ag
		by = 41
		bz = A
		bA = p
		goto aE
	}
	dv = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dv {
		g = ag
		f = A
		goto h
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dw
	if dw != 0 {
		g = ag
		f = A
		goto h
	}
	dx = ag
	dy = A
	dz = p
	goto ai
bK:
	dA = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= dA {
		dB = dA
		goto bL
	}
	h = g
	i = c
	j = d
	k = e
	l = 42
	n = f
	goto a
bM:
	gx = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[50])))
	gy = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dO = *(*int32)(unsafe.Add(a, uint32(gy)+72))
	if dO == 0 {
		goto bZ
	}
	gz = m.T0[dO].(func(*base.Module, int32, int32) int32)(m, f, dN)
	a = m.M
	t = gz
b0:
	if t != 0 {
		goto b1
	}
	h = g
	i = c
	j = d
	k = e
	l = 46
	n = f
	goto a
bO:
	dF = *(*int32)(unsafe.Add(a, uint32(B)+4))
	gp = m.G33
	if dF == gp {
		goto b2
	}
	gq = m.G5
	if B != gq {
		dG = m.G1
		gr = *(*int32)(unsafe.Add(a, uint32(dF)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = dG + 29556
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = gr
		gs = m.G16
		gt = *(*int32)(unsafe.Add(a, uint32(gs)))
		gu = m.Env.PyErr_Format(m, gt, dG+29047, b+32)
		a = m.M
		aV = g
		aW = f
		aX = 44
		G = B
		goto v
	}
b2:
	dH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dH
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = B
	gv = m.G34
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	ah = Fn2257(m, gw, b+132, -2147483647, dH)
	a = m.M
	dI = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dI {
		goto ao
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dJ
	if dJ != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ao:
	aL = 43
	if ah == 0 {
		h = g
		i = c
		j = d
		k = e
		l = aL
		n = f
		goto a
	}
	dK = 0
	Fn2299(m, ah, dK, dK)
	a = m.M
	dL = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dL {
		h = g
		i = c
		j = d
		k = e
		l = aL
		n = f
		goto a
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dM
	if dM != 0 {
		h = g
		i = c
		j = d
		k = e
		l = aL
		n = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	h = g
	i = c
	j = d
	k = e
	l = aL
	n = f
	goto a
bZ:
	gA = m.Env.PyObject_GetAttr(m, f, dN)
	a = m.M
	t = gA
	goto b0
b1:
	gB = m.G26
	if t == gB {
		goto ap
	}
	gC = m.G14
	if t == gC {
		goto ap
	}
	gD = m.G5
	if t != gD {
		goto b3
	}
ap:
	gE = m.G26
	dQ = base.B2i32(t == gE)
b4:
	dR = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dR {
		goto aq
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dS
	if dS != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aq:
	gF = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(gF)+72))
	if dQ == 0 {
		goto b5
	}
	gG = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[50])))
	if aM == 0 {
		goto b6
	}
	gH = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, f, dT)
	a = m.M
	F = gH
b7:
	if F != 0 {
		goto b8
	}
	h = g
	i = c
	j = d
	k = e
	l = 47
	n = f
	goto a
b3:
	dP = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	if 0 <= dP {
		dQ = dP
		goto b4
	}
	P = g
	Q = 46
	R = f
	S = t
	goto g
b5:
	gJ = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[51])))
	if aM == 0 {
		goto b9
	}
	gK = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, f, d0)
	a = m.M
	aN = gK
ca:
	if aN != 0 {
		goto cb
	}
	h = g
	i = c
	j = d
	k = e
	l = 48
	n = f
	goto a
b6:
	gI = m.Env.PyObject_GetAttr(m, f, dT)
	a = m.M
	F = gI
	goto b7
b8:
	dU = 0
	ai = Fn2358(m, F, dU, dU)
	a = m.M
	if ai == 0 {
		P = g
		Q = 47
		R = f
		S = F
		goto g
	}
	dV = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dV {
		goto ar
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dW
	if dW != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ar:
	dX = 0
	Fn2299(m, ai, dX, dX)
	a = m.M
	bw = 47
	dY = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dY {
		h = g
		i = c
		j = d
		k = e
		l = bw
		n = f
		goto a
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dZ
	if dZ != 0 {
		h = g
		i = c
		j = d
		k = e
		l = bw
		n = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	h = g
	i = c
	j = d
	k = e
	l = bw
	n = f
	goto a
b9:
	gL = m.Env.PyObject_GetAttr(m, f, d0)
	a = m.M
	aN = gL
	goto ca
cb:
	d1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < d1 {
		goto as
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = d2
	if d2 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
as:
	gM = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[52])))
	gN = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d4 = *(*int32)(unsafe.Add(a, uint32(gN)+72))
	if d4 == 0 {
		goto cc
	}
	gO = m.T0[d4].(func(*base.Module, int32, int32) int32)(m, f, d3)
	a = m.M
	bx = gO
cd:
	if bx != 0 {
		goto ce
	}
	h = g
	i = c
	j = d
	k = aN
	l = 49
	n = f
	goto a
cc:
	gP = m.Env.PyObject_GetAttr(m, f, d3)
	a = m.M
	bx = gP
	goto cd
ce:
	d5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < d5 {
		goto at
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = d6
	if d6 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
at:
	N = g
	C = bx
	D = aN
	O = f
	goto bj
bk:
	gT = m.Env.PyObject_SetAttr(m, v, d7, z)
	a = m.M
	d9 = gT
	goto bl
bm:
	gU = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[53])))
	gV = *(*int32)(unsafe.Add(a, uint32(v)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(gV)+76))
	if eb == 0 {
		goto cf
	}
	gW = m.T0[eb].(func(*base.Module, int32, int32, int32) int32)(m, v, ea, D)
	a = m.M
	ec = gW
cg:
	if 0 <= ec {
		goto ch
	}
	h = N
	i = c
	j = C
	k = D
	l = 51
	n = O
	goto a
cf:
	gX = m.Env.PyObject_SetAttr(m, v, ea, D)
	a = m.M
	ec = gX
	goto cg
ch:
	gY = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[54])))
	gZ = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ee = *(*int32)(unsafe.Add(a, uint32(gZ)+76))
	if ee == 0 {
		goto ci
	}
	g0 = m.T0[ee].(func(*base.Module, int32, int32, int32) int32)(m, v, ed, C)
	a = m.M
	ef = g0
cj:
	if 0 <= ef {
		goto ck
	}
	h = N
	i = c
	j = C
	k = D
	l = 52
	n = O
	goto a
ci:
	g1 = m.Env.PyObject_SetAttr(m, v, ed, C)
	a = m.M
	ef = g1
	goto cj
ck:
	eg = m.G5
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < eh {
		T = N
		U = c
		aj = C
		ak = D
		V = eg
		W = O
		goto n
	}
	ei = m.G5
	*(*int32)(unsafe.Add(a, uint32(ei))) = eh + 1
	T = N
	U = c
	aj = C
	ak = D
	V = ei
	W = O
	goto n
bs:
	er = 107542
	goto bt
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a7 + 18915
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a7 + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a7 + 107542
	hV = m.G16
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	hX = m.Env.PyErr_Format(m, hW, a7+106922, b+32)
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
	hY = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[56])))
	b6 = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[57])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a5 + 107542
	hS = m.G16
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	hU = m.Env.PyErr_Format(m, hT, a5+106922, b+64)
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
	ig = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[56])))
	ce = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[58])))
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
	cf = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[59])))
	d0 = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < d0 {
		n = cf
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = d0 + 1
	iu = m.G1
	iv = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[59])))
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
	iw = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[56])))
	cg = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[60])))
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
	iD = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[56])))
	ck = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[61])))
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
	iX = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[56])))
	cr = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[62])))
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
	i2 = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[56])))
	cs = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[63])))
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
	i7 = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[56])))
	ct = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[64])))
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
	L = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[65])))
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
	iI = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[56])))
	cl = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[57])))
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
	iW = m.Env.PyErr_Format(m, iV, eP+55781, b)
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
	ji = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[66])))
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
	bj = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[67])))
	fG = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[68])))
	if fG < 1 {
		goto aX
	}
	jj = *(*int32)(unsafe.Add(a, uint32(bj)+16))
	if jj != 28 {
		goto aX
	}
	fH = m.G1
	fI = fG + -1
	*(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[68]))) = fI
	N = *(*int32)(unsafe.Add(a, uint32(fH+946612+fI<<2)+3932))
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
	jn = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[69])))
	jo = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[70])))
	jp = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[71])))
	jq = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[72])))
	jr = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[73])))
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
	js = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[56])))
	cz = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[74])))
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
	f0 = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[75])))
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
	jD = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[56])))
	cE = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[61])))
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
	base.MemoryCopy(m, b+64, fd+818368, int32(72))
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
	g4 = m.Env.PyErr_Format(m, g3, B+106922, b)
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
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[78])))
	if g7 == 0 {
		goto I
	}
	g8 = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[81])))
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
	he = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[85])))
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
	ac = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[76])))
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
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[77])))
	if cV < 1 {
		goto K
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	if gZ != 92 {
		goto K
	}
	cW = m.G1
	cX = cV + -1
	*(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[77]))) = cX
	ad = *(*int32)(unsafe.Add(a, uint32(cW+962084+cX<<2)+uint32(_consts[86])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Z + 107542
	f6 = m.G16
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	f8 = m.Env.PyErr_Format(m, f7, Z+106922, b+32)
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
	c0 = B + 107542
	goto aL
I:
	dw = m.G1
	hh = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[79])))
	bh = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[80])))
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
	dA = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[81])))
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
	dU = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[87])))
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
	hL = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[79])))
	bm = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[82])))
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
	ek = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[88])))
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
	hA = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[79])))
	bl = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[89])))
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
	d0 = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[90])))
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
	hV = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[79])))
	bq = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[83])))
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
	h0 = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[79])))
	br = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[84])))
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
	h8 = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[79])))
	bu = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[82])))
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
	eT = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[88])))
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
	ii = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[91])))
	ij = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[92])))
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
	il = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[93])))
	im = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[94])))
	in = m.Env.PyDict_SetItem(m, g, il, im)
	a = m.M
	if in < by {
		u = bx
		o = g
		v = by
		goto b
	}
	T = m.G1
	io = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[95])))
	ip = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[96])))
	iq = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[79])))
	ir = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[97])))
	j = Fn6233(m, T+818440, 8, io, c, ip, iq, ir)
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
	Fn6255(m, fW+51882, t, fW+2714)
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
	iv = m.Env.PyErr_Format(m, iu, fM+55781, b+32)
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
	ft = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[98])))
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
	Fn6255(m, eQ+51842, aE, eQ+2714)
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
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[99])))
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
	hA = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[100])))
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
	cr = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[101])))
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
	f4 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[79])))
	be = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[102])))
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
	b4 = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[103])))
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
	ge = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[104])))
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
	gw = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = gw
	P = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[106])))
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
	gD = m.Env.PyErr_Format(m, gC, gA+107006, b+48)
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
	gG = m.Env.PyErr_Format(m, gF, cX+55781, b+64)
	a = m.M
	d = bo
	e = u
	goto a
bA:
	cY = 107542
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
	gL = m.Env.PyErr_Format(m, gK, da+55781, b+80)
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
	db = 107542
	goto bF
bv:
	bv = 0
	df = 665
	dg = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[93])))
	gP = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[107])))
	gQ = m.Env.PyDict_SetItem(m, D, gO, gP)
	a = m.M
	if gQ < bv {
		d = bv
		e = df
		goto a
	}
	an = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[108])))
	gS = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[96])))
	gT = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[79])))
	gU = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[109])))
	bw = Fn6233(m, an+818600, 8, gR, c, gS, gT, gU)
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
	gW = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[102])))
	E = Fn6228(m, gW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = E
	if E == 0 {
		i = dh
		t = 671
		goto b
	}
	gX = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[101])))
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
	g4 = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g4
	F = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[106])))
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
	hi = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[93])))
	hj = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[107])))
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
	hb = m.Env.PyErr_Format(m, ha, g8+107006, b)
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
	he = m.Env.PyErr_Format(m, hd, dI+55781, b+16)
	a = m.M
	d = f
	e = dH
	goto a
bX:
	dJ = 107542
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
	hl = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[110])))
	hm = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[96])))
	hn = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[79])))
	ho = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[111])))
	aT = Fn6233(m, av+818616, 8, hl, c, hm, hn, ho)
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
	hq = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[102])))
	G = Fn6228(m, hq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = G
	if G == 0 {
		d = dX
		e = 689
		goto a
	}
	hr = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[112])))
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
	hy = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[113])))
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
	hN = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[99])))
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
	eH = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[114])))
	if eH != 0 {
		eI = m.G1
		eJ = eH + -1
		*(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[114]))) = eJ
		eK = *(*int32)(unsafe.Add(a, uint32(eI+962084+eJ<<2)+uint32(_consts[115])))
		m.Env.X_Py_NewReference(m, eK)
		a = m.M
		a1 = eK
		goto T
	}
	hQ = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[116])))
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
	m.Env.PyErr_SetString(m, h2, h0+53211)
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
	m.Env.PyErr_SetString(m, ip, in+53211)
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
	fN = 107542
	goto aO
}
func Fn8364(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	gw = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = gw
	iV = *(*int64)(unsafe.Add(a, uint32(cB)+uint32(_consts[118])))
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
	cO = U + 29282
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cO
	gK = m.G16
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	gM = m.Env.PyErr_Format(m, gL, U+106922, b)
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
	Fn8164(m, cR+14070, 50, cR+1010)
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
	Fn8164(m, gi+14070, f7, gi+1010)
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
	dp = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[119])))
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
	cv = 52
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
	cW = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[120])))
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
	X = 51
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
	bA = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[121])))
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
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[121])))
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
	gy = Fn8358(m, l3, l1+l2<<2, b+56, b+72, l2, bp, gx+14100)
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
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aN + 107542
	gC = m.G16
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	gE = m.Env.PyErr_Format(m, gD, aN+106922, b+32)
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
	cO = U + 107542
	goto aZ
n:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = W
	if W != 0 {
		o = W
		goto a7
	}
	O = 0
	P = 51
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
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[122])))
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
	P = 51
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
	df = Fn8365(m, hi)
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
	hn = Fn8366(m, b+80)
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
	hx = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[123])))
	bU = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[124])))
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
	fi = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[125])))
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
	bb = 53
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
	bh = 52
	goto o
bF:
	d = m.Env.PyList_New(m, int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	if d != 0 {
		goto bM
	}
	cu = bT
	cv = 55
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
	bh = 53
	goto o
at:
	bV = Fn8167(m, bU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bV
	if bV != 0 {
		L = bV
		goto bI
	}
	bg = 0
	bh = 53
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
	hF = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[123])))
	bZ = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[126])))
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
	dI = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[127])))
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
	aY = Fn8157(m, J, aX, aW, dQ)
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
	ic = Fn8367(m, K, D)
	a = m.M
	cc = ic
aw:
	if cc == 0 {
		ag = x
		goto g
	}
Q:
	cd = m.G1
	Fn8164(m, cd+14070, x, cd+1010)
	a = m.M
	Fn8368(m, aq, b+92, b+88, b+84)
	a = m.M
	eN = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[119])))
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
	ag = 62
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
	ae = 57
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
	x = 57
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
	b0 = Fn8167(m, bZ)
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
	hT = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[123])))
	b3 = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[126])))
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
	d6 = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[127])))
	hZ = *(*int32)(unsafe.Add(a, uint32(u)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(hZ)+72))
	if d7 == 0 {
		goto cg
	}
	h0 = m.T0[d7].(func(*base.Module, int32, int32) int32)(m, u, d6)
	a = m.M
	v = h0
ch:
	d8 = 60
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
	a3 = 59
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
	ae = 60
	af = as
	goto U
aA:
	d5 = Fn8167(m, b3)
	a = m.M
	if d5 != 0 {
		u = d5
		goto az
	}
	a2 = 0
	a3 = 60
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
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h5
	eh = 0
	b6 = Fn8157(m, au, eg, ef, eh)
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
	ag = 63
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
	ce = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[129])))
	fn = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < fn {
		cf = ce
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = fn + 1
	iB = m.G1
	iC = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[129])))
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
	aB = Fn8157(m, N, bf, be, fQ)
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
	iK = Fn8365(m, iJ)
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
	cv = 54
	goto ai
}
func Fn8778(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	gV = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(l)+88)) = gV
	kv = *(*int64)(unsafe.Add(a, uint32(c1)+uint32(_consts[131])))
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
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = bp + 53986
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = bp + 3522
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = bp + 29282
	gY = m.G16
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	g0 = m.Env.PyErr_Format(m, gZ, bp+106922, l+16)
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
	Fn8618(m, gT+53967, 461, gT+1614)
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
	*(*int32)(unsafe.Add(a, uint32(l)+48)) = bY + 53986
	*(*int32)(unsafe.Add(a, uint32(l)+52)) = bY + 3522
	*(*int32)(unsafe.Add(a, uint32(l)+60)) = bY + 29282
	ks = m.G16
	kt = *(*int32)(unsafe.Add(a, uint32(ks)))
	ku = m.Env.PyErr_Format(m, kt, bY+106922, l+48)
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
	dd = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[132])))
	if dc == g8 {
		goto a5
	}
	ha = m.G10
	if dc != ha {
		goto a6
	}
a5:
	hb = Fn8779(m, n, dd)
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
	Fn8618(m, gq+53967, v, gq+1614)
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
	g2 = Fn8719(m, l3, c2, l+80, l+72, l2, bo, g1+53986)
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
	gX = Fn8719(m, l3, c2, l+80, l+72, l2, bo, gW+53986)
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
	b9 = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[133])))
	di = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < di {
		e = b9
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = di + 1
	hi = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[133])))
	e = hj
Z:
	dj = *(*int32)(unsafe.Add(a, uint32(n)+4))
	hk = m.G9
	hl = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[134])))
	if dj == hk {
		goto bm
	}
	hm = m.G10
	if dj != hm {
		goto bn
	}
bm:
	hn = Fn8779(m, n, dk)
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
	ca = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[135])))
	du = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < du {
		b = ca
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = du + 1
	hu = m.G1
	hv = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[135])))
	b = hv
ac:
	dv = *(*int32)(unsafe.Add(a, uint32(n)+4))
	hw = m.G9
	hx = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[136])))
	if dv == hw {
		goto br
	}
	hy = m.G10
	if dv != hy {
		goto bs
	}
br:
	hz = Fn8779(m, n, dw)
	a = m.M
	o = hz
bt:
	if o == 0 {
		goto ad
	}
	hB = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[137])))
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
	cd = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[138])))
	dH = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < dH {
		g = cd
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = dH + 1
	hQ = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[138])))
	g = hR
ag:
	dK = *(*int32)(unsafe.Add(a, uint32(n)+4))
	hX = m.G9
	hY = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[139])))
	if dK == hX {
		goto bB
	}
	hZ = m.G10
	if dK != hZ {
		goto bC
	}
bB:
	h0 = Fn8779(m, n, dL)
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
	dE = Fn8726(m, hO)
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
	dJ = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[136])))
	if dI == hS {
		goto bN
	}
	hU = m.G10
	if dI != hU {
		goto bO
	}
bN:
	hV = Fn8779(m, n, dJ)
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
	dS = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[140])))
	if dR == h6 {
		goto bS
	}
	h8 = m.G10
	if dR != h8 {
		goto bT
	}
bS:
	h9 = Fn8779(m, n, dS)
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
	cf = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[141])))
	dX = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < dX {
		P = cf
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = dX + 1
	ih = m.G1
	ii = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[141])))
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
	d3 = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[142])))
	if d2 == im {
		goto b1
	}
	io = m.G10
	if d2 != io {
		goto b2
	}
b1:
	ip = Fn8779(m, n, d3)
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
	ch = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[138])))
	d8 = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < d8 {
		c = ch
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = d8 + 1
	iw = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[138])))
	c = ix
au:
	iy = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[143])))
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
	eb = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[144])))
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
	iH = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[145])))
	ed = Fn8780(m, h, iH)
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
	jv = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[146])))
	eG = Fn8749(m, d, jv)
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
	iK = Fn8721(m, d)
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
	iO = Fn8721(m, d)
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
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[147])))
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
	jc = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[147])))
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
	jo = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[147])))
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
	jr = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[148])))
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
	bx = Fn8756(m, l+80, 3, js+jt+1, ev<<(uint(ew)%32)>>(uint(ex)%32)+int32(uint32(ev)>>(uint(ey)%32))&ez|(eu<<(uint(ew)%32)>>(uint(ex)%32)+int32(uint32(eu)>>(uint(ey)%32))&ez))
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
	cp = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[137])))
	eH = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < eH {
		j = cp
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = eH + 1
	jx = m.G1
	jy = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[137])))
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
	aJ = Fn8781(m, f, aI)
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
	aL = Fn8781(m, aJ, aK)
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
	k = Fn8782(m, e, aL)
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
	eV = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[135])))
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
	e4 = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[149])))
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
	fd = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[150])))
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
	aR = Fn8736(m, j, k)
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
	jO = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[149])))
	jP = m.G5
	if jO == jP {
		goto r
	}
	jQ = m.G1
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[150])))
	jS = m.G5
	if jR != jS {
		goto Q
	}
	goto t
P:
	aM = Fn8736(m, k, j)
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
	e1 = Fn8726(m, jM)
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
	fa = Fn8726(m, j5)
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
	bA = Fn8736(m, aN, k)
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
	fj = Fn8726(m, ki)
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
	aP = Fn8736(m, aO, j)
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
	kr = m.Env.PyErr_Format(m, kq, ko+71878, l)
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
	bB = Fn8736(m, S, aQ)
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
