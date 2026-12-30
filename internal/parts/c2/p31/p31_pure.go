//go:build !arm64 && !amd64

package p31

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p30"
	"unsafe"
)

func Fn1818(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f9, b, cc, ga, bu, bv, cd, bw, ce, gb, gc, cf, gd, cg, ge, ch int32
	var bx, gf, aQ, gg, gh, gi, aR, ci, cj, aS, ck, by, bz, cl, gj, cm int32
	var gk, cn, p, s, R, E, S, gl, co, cp, cq, gm, gn, gp, aT, cr int32
	var cs, ct, gq, cu, gr, cv, gs, gt, cw, cx, cy, cz, gu, cA, cB, cC int32
	var cD, aU, cE, i, cF, gv, bA, gw, aa, cG, cH, gx, gy, gz, cI, j int32
	var gA, bB, cJ, gB, ab, bC, cK, bD, cL, cM, cN, cO, ac, cP, bE, bF int32
	var bG, gC, gD, bH, cQ, gE, gF, gG, gH, bI, cR, gI, gJ, ad, cS, aV int32
	var ae, cT, cU, cV, cW, cX, gK, bJ, gL, af, cY, cZ, gM, gN, gO, c0 int32
	var t, gP, c1, gQ, c2, gR, gS, q, aW, c3, c4, c5, gT, bK, gU, ag int32
	var c6, c7, gV, gW, gX, c8, T, gY, gZ, bL, bM, c9, da, db, dc, U int32
	var ah, dd, de, g0, g1, aX, df, dg, dh, di, dj, dk, dl, dm, dn, do int32
	var dp, dq, g2, g3, dr, ds, aY, g4, dt, h, du, bN, dv, dw, f, g int32
	var k, g5, g6, dx, g7, bO, dy, bP, dz, bQ, dA, bR, dB, dC, g8, g9 int32
	var ha, dD, dE, dF, dG, dH, dI, dJ, c, z, dK, hb, hc, dL, dM, aZ int32
	var dN, hd, dO, bS, dP, dQ, ai, he, hf, hg, hh, bT, dR, dS, dT, hi int32
	var hj, hk, a0, dU, bU, dV, bV, dW, dX, aj, ak, dY, dZ, d0, n, d1 int32
	var d2, hl, bW, F, al, hm, hn, d3, d4, d5, d6, d7, e, d, d8, d9 int32
	var ea, eb, ec, ho, bX, hp, am, ed, ee, hq, hr, hs, ef, u, ht, hu int32
	var bY, bZ, eg, eh, ei, ej, an, ek, V, el, r, em, en, eo, ep, a1 int32
	var eq, hv, hw, hx, hy, er, es, et, eu, ev, hz, ew, hA, ex, hB, hC int32
	var G, ey, ez, eA, eB, eC, eD, hD, b0, hE, ao, eE, eF, hF, hG, hH int32
	var eG, v, hI, eH, hJ, eI, hK, hL, w, eJ, eK, eL, hM, hN, b1, b2 int32
	var eM, eN, eO, eP, ap, eQ, W, eR, hO, hP, a2, eS, eT, eU, eV, eW int32
	var eX, hQ, eY, hR, eZ, hS, hT, H, e0, e1, hU, e2, e3, e4, hV, b3 int32
	var hW, aq, e5, e6, hX, hY, hZ, e7, x, h0, e8, h1, e9, h2, h3, y int32
	var fa, fb, fc, h4, h5, b4, b5, fd, fe, ff, fg, ar, fh, X, fi, h6 int32
	var h7, a3, fj, fk, fl, fm, fn, fo, b6, fp, fq, b7, b8, fr, fs, ft int32
	var fu, fv, b9, A, B, C, D, fw, fx, fy, h8, fz, fA, h9, ia, ib int32
	var as, at, au, av, ca, Y, Z, fB, fC, fD, fE, fF, fG, fH, fI, fJ int32
	var fK, a4, aw, a5, a6, a7, a8, a9, fL, fM, cb, I, J, K, L, N int32
	var O, P, fN, fO, ax, ay, az, aA, aB, aC, ba, bb, bc, bd, be, bf int32
	var fP, fQ, aD, aE, aF, aG, aH, aI, aJ, bg, bh, bi, bj, bk, bl, bm int32
	var fR, fS, bn, bo, bp, bq, br, Q, fT, fU, fV, fW, fX, fY, fZ, f0 int32
	var aK, aL, aM, aN, f1, f2, f3, f4, l, o, bs, f5, f6, bt, f7, f8 int32
	var aO, aP int32
	var ic int64
	_, _, _, _, _, _ = gi, gl, gp, hh, hk, ib
	f9 = m.G0
	b = f9 - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	cc = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ga
	ic = *(*int64)(unsafe.Add(a, uint32(cc)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ic
	if l3 == 0 {
		goto E
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bu < 0 {
		goto p
	}
	if bu == 0 {
		goto E
	}
	switch l2 {
	case 0:
		goto F
	case 1:
		goto G
	case 2:
		goto aJ
	default:
	}
aK:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = S + 92332
	gl = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto aL
	}
	co = S + 6388
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = co
	if l2 < 1 {
		goto aN
	}
	cp = 2
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cp
	if l2 < 1 {
		goto aP
	}
	cq = S + 27185
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cq
	gm = m.G10
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	gp = m.Env.PyErr_Format(m, gn, S+122245, b)
	a = m.M
g:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aT == 0 {
		goto q
	}
	cr = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < cr {
		goto q
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = cs
	if cs != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
q:
	ct = m.G1
	Fn1707(m, ct+91372, 245, ct+3009)
	a = m.M
	aO = b
	aP = 0
h:
	m.G0 = aO + 128
	return aP
a:
	bs = *(*int32)(unsafe.Add(a, uint32(l)+104))
	if bs == 0 {
		goto r
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < f5 {
		goto r
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = f6
	if f6 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
r:
	bt = *(*int32)(unsafe.Add(a, uint32(l)+108))
	if bt == 0 {
		aO = l
		aP = o
		goto h
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < f7 {
		aO = l
		aP = o
		goto h
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = f8
	if f8 != 0 {
		aO = l
		aP = o
		goto h
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
	aO = l
	aP = o
	goto h
H:
	if aN == 0 {
		goto s
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < f1 {
		goto s
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = f2
	if f2 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
s:
	if aK == 0 {
		l = aL
		o = aM
		goto a
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < f3 {
		l = aL
		o = aM
		goto a
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = f4
	if f4 != 0 {
		l = aL
		o = aM
		goto a
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	l = aL
	o = aM
	goto a
I:
	f0 = m.G1
	Fn1707(m, f0+91372, fY, f0+3009)
	a = m.M
	aK = fV
	aL = fW
	aM = fX
	aN = fZ
	goto H
i:
	if Q == 0 {
		goto t
	}
	fT = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fT {
		goto t
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fU
	if fU != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
t:
	fV = bn
	fW = bo
	fX = bq
	fY = br
	fZ = bp
	goto I
J:
	fR = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < fR {
		bn = bg
		bo = bi
		bp = bj
		bq = bk
		br = bl
		Q = bm
		goto i
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = fS
	if fS != 0 {
		bn = bg
		bo = bi
		bp = bj
		bq = bk
		br = bl
		Q = bm
		goto i
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
	bn = bg
	bo = bi
	bp = bj
	bq = bk
	br = bl
	Q = bm
	goto i
j:
	if aE == 0 {
		bn = aD
		bo = aF
		bp = aG
		bq = aH
		br = aI
		Q = aJ
		goto i
	}
	bg = aD
	bh = aE
	bi = aF
	bj = aG
	bk = aH
	bl = aI
	bm = aJ
	goto J
K:
	fP = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < fP {
		aD = ba
		aE = bb
		aF = b
		aG = bc
		aH = R
		aI = bd
		aJ = bf
		goto j
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = fQ
	if fQ != 0 {
		aD = ba
		aE = bb
		aF = b
		aG = bc
		aH = R
		aI = bd
		aJ = bf
		goto j
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
	aD = ba
	aE = bb
	aF = b
	aG = bc
	aH = R
	aI = bd
	aJ = bf
	goto j
k:
	if aB == 0 {
		aD = ax
		aE = ay
		aF = b
		aG = az
		aH = R
		aI = aA
		aJ = aC
		goto j
	}
	ba = ax
	bb = ay
	bc = az
	bd = aA
	be = aB
	bf = aC
	goto K
e:
	fN = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fN {
		ax = I
		ay = J
		az = K
		aA = L
		aB = O
		aC = P
		goto k
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fO
	if fO != 0 {
		ax = I
		ay = J
		az = K
		aA = L
		aB = O
		aC = P
		goto k
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	ax = I
	ay = J
	az = K
	aA = L
	aB = O
	aC = P
	goto k
u:
	fL = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < fL {
		goto L
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = fM
	if fM != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
L:
	cb = 0
	if a7 == cb {
		ax = a4
		ay = cb
		az = a5
		aA = a6
		aB = a8
		aC = a9
		goto k
	}
	I = a4
	J = cb
	K = a5
	L = a6
	N = a7
	O = a8
	P = a9
	goto e
M:
	fK = 0
	a4 = fF
	aw = fG
	a5 = fH
	a6 = fI
	a7 = fJ
	a8 = fK
	a9 = fK
	goto u
N:
	fE = 0
	fF = fE
	fG = fB
	fH = fC
	fI = fD
	fJ = fE
	goto M
O:
	fB = i
	fC = 0
	fD = 252
	goto N
d:
	fV = 0
	fW = b
	fX = R
	fY = Y
	fZ = Z
	goto I
aR:
	gq = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[2])))
	gr = *(*int32)(unsafe.Add(a, uint32(s)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(gr)+76))
	if cv == 0 {
		goto aS
	}
	gs = m.T0[cv].(func(*base.Module, int32, int32, int32) int32)(m, s, cu, E)
	a = m.M
	cw = gs
aT:
	cx = 0
	if cx <= cw {
		goto aU
	}
	fB = E
	fC = cx
	fD = 249
	goto N
l:
	s = *(*int32)(unsafe.Add(a, uint32(b)+104))
	R = 0
	E = m.Env.PyDict_New(m)
	a = m.M
	if E != 0 {
		goto aR
	}
	Y = 249
	Z = 0
	goto d
E:
	switch l2 + -1 {
	case 0:
		by = 0
		goto P
	case 1:
		goto aV
	default:
		goto aK
	}
p:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aR == 0 {
		goto g
	}
	ci = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ci {
		goto g
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = cj
	if cj != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	goto g
F:
	gb = m.G1
	gc = Fn1792(m, l3, l1+l2<<2, b+112, b+104, l2, bu, gb+92332)
	a = m.M
	if gc < 0 {
		goto p
	}
	cf = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if cf != 0 {
		bx = cf
		goto aW
	}
	gd = m.G5
	cg = *(*int32)(unsafe.Add(a, uint32(gd)))
	if 1073741823 < cg {
		goto aX
	}
	ge = m.G5
	*(*int32)(unsafe.Add(a, uint32(ge))) = cg + 1
aX:
	ch = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ch
	bx = ch
aW:
	if l2 != 0 {
		p = bx
		goto l
	}
	gf = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if gf != 0 {
		p = bx
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	aQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aQ + 92332
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aQ + 6849
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aQ + 122704
	gg = m.G10
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	gi = m.Env.PyErr_Format(m, gh, aQ+122245, b+80)
	a = m.M
	goto p
G:
	bw = *(*int32)(unsafe.Add(a, uint32(l1)))
	ce = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < ce {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = ce + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bw
	goto F
aJ:
	bv = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < cd {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = cd + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bv
	goto G
P:
	bz = *(*int32)(unsafe.Add(a, uint32(l1)))
	cl = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < cl {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = cl + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bz
	if by != 0 {
		p = by
		goto l
	}
	gj = m.G5
	cm = *(*int32)(unsafe.Add(a, uint32(gj)))
	if 1073741823 < cm {
		goto a1
	}
	gk = m.G5
	*(*int32)(unsafe.Add(a, uint32(gk))) = cm + 1
a1:
	cn = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cn
	p = cn
	goto l
aV:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ck {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = ck + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aS
	by = aS
	goto P
aL:
	co = S + 6849
	goto aM
aN:
	cp = 1
	goto aO
aP:
	cq = S + 122704
	goto aQ
aS:
	gt = m.Env.PyObject_SetAttr(m, s, cu, E)
	a = m.M
	cw = gt
	goto aT
aU:
	cy = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cy {
		goto Q
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cz
	if cz != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
Q:
	gu = m.G5
	if p != gu {
		goto a3
	}
	cA = m.G5
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < cB {
		l = b
		o = cA
		goto a
	}
	cC = m.G5
	*(*int32)(unsafe.Add(a, uint32(cC))) = cB + 1
	l = b
	o = cC
	goto a
a3:
	cD = 252
	aU = 0
	cE = m.Env.PyObject_Size(m, p)
	a = m.M
	if cE == -1 {
		Y = cD
		Z = aU
		goto d
	}
	i = m.Env.PyLong_FromSsize_t(m, cE)
	a = m.M
	if i == 0 {
		Y = cD
		Z = aU
		goto d
	}
	cF = m.G1
	gv = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[3])))
	bA = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[4])))
	gw = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, gv, bA, gw)
	a = m.M
	if aa == 0 {
		goto a4
	}
	cG = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cG {
		j = aa
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = cG + 1
	j = aa
R:
	gA = m.G5
	if i == gA {
		goto S
	}
	bB = 0
	if i == j {
		ae = bB
		goto m
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	gB = m.G24
	if cJ != gB {
		goto a5
	}
	ab = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if ab != bC {
		goto a6
	}
	ac = int32(uint32(ab) >> 3)
a7:
	if ac == 0 {
		ae = bB
		goto m
	}
	if ac == 1 {
		goto a8
	}
	cP = ac<<2 + 8
	bE = i + cP
	bF = ac
	bG = j + cP
a9:
	gC = *(*int32)(unsafe.Add(a, uint32(bE)))
	gD = *(*int32)(unsafe.Add(a, uint32(bG)))
	bH = gC - gD
	if uint32(bF) < 2 {
		ad = bH
		goto T
	}
	cQ = -4
	if bH == 0 {
		bE = bE + cQ
		bF = bF + -1
		bG = bG + cQ
		goto a9
	}
	ad = bH
T:
	if ad == 0 {
		ae = bB
		goto m
	}
	if ab&2 != 0 {
		goto ba
	}
	cS = ad
bb:
	aV = cS
v:
	ae = base.B2i32(0 < aV)
m:
	cT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cT {
		goto U
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cU
	if cU != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
U:
	cV = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cV {
		goto V
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cW
	if cW != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
V:
	if ae == 0 {
		goto bc
	}
	cX = m.G1
	gK = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[3])))
	bJ = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[5])))
	gL = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, gK, bJ, gL)
	a = m.M
	if af == 0 {
		goto bd
	}
	cY = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cY {
		t = af
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = cY + 1
	t = af
W:
	gP = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[6])))
	gQ = *(*int32)(unsafe.Add(a, uint32(t)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(gQ)+72))
	if c2 == 0 {
		goto be
	}
	gR = m.T0[c2].(func(*base.Module, int32, int32) int32)(m, t, c1)
	a = m.M
	q = gR
bf:
	if q != 0 {
		goto bg
	}
	aW = 0
	ba = aW
	bb = aW
	bc = aW
	bd = 253
	be = t
	bf = aW
	goto K
a4:
	cH = m.Env.PyErr_Occurred(m)
	a = m.M
	if cH == 0 {
		goto bh
	}
	gx = m.G13
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	gz = m.Env.PyErr_GivenExceptionMatches(m, cH, gy)
	a = m.M
	if gz == 0 {
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bh:
	cI = Fn1710(m, bA)
	a = m.M
	if cI == 0 {
		goto O
	}
	j = cI
	goto R
a8:
	gI = *(*int32)(unsafe.Add(a, uint32(i)+12))
	gJ = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ad = gI - gJ
	goto T
X:
	cR = 0
	if cR <= bI {
		ae = bI
		goto m
	}
	fF = 0
	fG = i
	fH = cR
	fI = 252
	fJ = j
	goto M
S:
	gG = m.Env.PyObject_RichCompare(m, i, j, int32(4))
	a = m.M
	gH = Fn1820(m, gG)
	a = m.M
	bI = gH
	goto X
a5:
	gE = m.G25
	if cJ != gE {
		goto S
	}
	gF = Fn1819(m, i, j)
	a = m.M
	bI = gF
	goto X
a6:
	cK = 3
	bD = ab & cK
	cL = bC & cK
	if !(uint32(bD) <= uint32(cL)) {
		aV = -1
		goto v
	}
	if !(uint32(cL) <= uint32(bD)) {
		aV = 1
		goto v
	}
	cM = 3
	cN = int32(uint32(ab) >> (uint(cM) % 32))
	cO = (cN - int32(uint32(bC)>>(uint(cM)%32))) * (1 - bD)
	if cO != 0 {
		aV = cO
		goto v
	}
	ac = cN
	goto a7
ba:
	cS = 0 - ad
	goto bb
Y:
	Y = 253
	Z = aU
	goto d
Z:
	ca = 0
	bg = ca
	bh = q
	bi = b
	bj = ca
	bk = R
	bl = 255
	bm = ca
	goto J
bc:
	dq = *(*int32)(unsafe.Add(a, uint32(p)+4))
	g2 = m.G28
	if dq == g2 {
		goto bi
	}
	g3 = m.G29
	if dq != g3 {
		goto bj
	}
bi:
	dr = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dr {
		ds = 0
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = dr + 1
	ds = 0
bk:
	h = p
	du = 0
	bN = ds
bl:
	dv = b + 116
	dw = 0
	f = dw
	g = dw
	k = du
c:
	if bN != 0 {
		goto bm
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	g6 = m.G28
	dx = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if g5 != g6 {
		goto bn
	}
	if dx <= k {
		goto n
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(g7+k<<2)))
	dy = *(*int32)(unsafe.Add(a, uint32(bO)))
	if dy < 1073741824 {
		bQ = bO
		dA = dy
		goto aa
	}
	bR = bO
ab:
	c = bR
	z = k + 1
bo:
	dK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hb = m.G29
	if dK == hb {
		goto bp
	}
	hc = m.G28
	if dK != hc {
		goto bq
	}
	dL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if dL != 2 {
		ai = dL
		goto ac
	}
	dM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(dM)))
	dN = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < dN {
		dO = dM
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = dN + 1
	hd = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dO = hd
br:
	bS = *(*int32)(unsafe.Add(a, uint32(dO)+4))
	dP = *(*int32)(unsafe.Add(a, uint32(bS)))
	if dP <= 1073741823 {
		bV = bS
		dW = aZ
		dX = dP
		goto ad
	}
	aj = bS
	ak = aZ
ae:
	dY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dY {
		e = aj
		d = ak
		goto o
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dZ
	if dZ == 0 {
		d5 = c
		d6 = aj
		d7 = ak
		goto af
	}
	e = aj
	d = ak
o:
	if g == 0 {
		goto w
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < d8 {
		goto w
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = d9
	if d9 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	if f == 0 {
		goto x
	}
	ea = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ea {
		goto x
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eb
	if eb != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	ec = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[3])))
	bX = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[7])))
	hp = *(*int32)(unsafe.Add(a, uint32(bX)+12))
	am = m.Env.X_PyDict_GetItem_KnownHash(m, ho, bX, hp)
	a = m.M
	if am == 0 {
		goto bs
	}
	ed = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < ed {
		u = am
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = ed + 1
	u = am
ag:
	ht = *(*int32)(unsafe.Add(a, uint32(u)+4))
	hu = m.G27
	if ht == hu {
		goto bt
	}
	an = u
	ek = -2147483646
	V = 0
	el = dv
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = V
	r = Fn1696(m, an, el, ek)
	a = m.M
	if V == 0 {
		goto y
	}
	em = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < em {
		goto y
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = en
	if en != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
y:
	eo = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < eo {
		goto ah
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = ep
	if ep != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
ah:
	a1 = 0
	eq = 260
	if r == a1 {
		fu = eq
		goto ai
	}
	hv = m.G22
	if r == hv {
		goto aj
	}
	hw = m.G21
	if r == hw {
		goto aj
	}
	hx = m.G5
	if r != hx {
		goto bv
	}
aj:
	hy = m.G22
	et = base.B2i32(r == hy)
bw:
	eu = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eu {
		goto ak
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ev
	if ev != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ak:
	if et == 0 {
		goto bx
	}
	hz = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[2])))
	hA = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ex = *(*int32)(unsafe.Add(a, uint32(hA)+72))
	if ex == 0 {
		goto by
	}
	hB = m.T0[ex].(func(*base.Module, int32, int32) int32)(m, s, ew)
	a = m.M
	G = hB
bz:
	ey = 261
	if G == 0 {
		fu = ey
		goto ai
	}
	ez = 0
	eA = m.Env.PySequence_Contains(m, G, d)
	a = m.M
	if eA < ez {
		fr = G
		fs = ey
		ft = ez
		goto al
	}
	eB = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eB {
		goto am
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eC
	if eC != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
am:
	if eA != 1 {
		goto bA
	}
	eD = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[3])))
	b0 = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[5])))
	hE = *(*int32)(unsafe.Add(a, uint32(b0)+12))
	ao = m.Env.X_PyDict_GetItem_KnownHash(m, hD, b0, hE)
	a = m.M
	if ao == 0 {
		goto bB
	}
	eE = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < eE {
		v = ao
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = eE + 1
	v = ao
an:
	hI = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[6])))
	hJ = *(*int32)(unsafe.Add(a, uint32(v)+4))
	eI = *(*int32)(unsafe.Add(a, uint32(hJ)+72))
	if eI == 0 {
		goto bC
	}
	hK = m.T0[eI].(func(*base.Module, int32, int32) int32)(m, v, eH)
	a = m.M
	w = hK
bD:
	if w != 0 {
		goto bE
	}
	eJ = 0
	a4 = e
	aw = v
	a5 = d
	a6 = 262
	a7 = h
	a8 = eJ
	a9 = eJ
	goto u
bd:
	cZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cZ == 0 {
		goto bF
	}
	gM = m.G13
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	gO = m.Env.PyErr_GivenExceptionMatches(m, cZ, gN)
	a = m.M
	if gO == 0 {
		goto Y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bF:
	c0 = Fn1710(m, bJ)
	a = m.M
	if c0 == 0 {
		goto Y
	}
	t = c0
	goto W
be:
	gS = m.Env.PyObject_GetAttr(m, t, c1)
	a = m.M
	q = gS
	goto bf
bg:
	c3 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < c3 {
		goto ao
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = c4
	if c4 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ao:
	c5 = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[3])))
	bK = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[4])))
	gU = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, gT, bK, gU)
	a = m.M
	if ag == 0 {
		goto bG
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < c6 {
		T = ag
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = c6 + 1
	T = ag
ap:
	gY = *(*int32)(unsafe.Add(a, uint32(q)+4))
	gZ = m.G27
	if gY == gZ {
		goto bH
	}
	U = 0
	ah = q
	dd = b + 116
	de = -2147483646
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = T
	g0 = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g1
	aX = Fn1696(m, ah, dd, de)
	a = m.M
	if U == 0 {
		goto z
	}
	df = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < df {
		goto z
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dg
	if dg != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
z:
	dh = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dh {
		goto aq
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = di
	if di != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aq:
	dj = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dj {
		goto ar
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dk
	if dk != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
ar:
	if aX != 0 {
		goto bJ
	}
	Y = 253
	Z = 0
	goto d
bG:
	c7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c7 == 0 {
		goto bK
	}
	gV = m.G13
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	gX = m.Env.PyErr_GivenExceptionMatches(m, c7, gW)
	a = m.M
	if gX == 0 {
		goto Z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bK:
	c8 = Fn1710(m, bK)
	a = m.M
	if c8 == 0 {
		goto Z
	}
	T = c8
	goto ap
bH:
	bL = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(q)+12))
	c9 = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < c9 {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = c9 + 1
bL:
	da = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < da {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = da + 1
bM:
	db = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < db {
		goto as
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dc
	if dc != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
as:
	U = bM
	ah = bL
	dd = b + 112
	de = 3
	goto bI
bJ:
	dl = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < dl {
		goto at
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = dm
	if dm != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
at:
	dn = m.G5
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < do {
		l = b
		o = dn
		goto a
	}
	dp = m.G5
	*(*int32)(unsafe.Add(a, uint32(dp))) = do + 1
	l = b
	o = dp
	goto a
bN:
	av = 0
	I = av
	J = av
	K = av
	L = 259
	N = aY
	O = av
	P = av
	goto e
bj:
	aY = m.Env.PyObject_GetIter(m, p)
	a = m.M
	if aY == 0 {
		Y = 259
		Z = aU
		goto d
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(g4)+112))
	if dt == 0 {
		goto bN
	}
	h = aY
	du = -1
	bN = dt
	goto bl
f:
	I = f
	J = as
	K = g
	L = at
	N = h
	O = 0
	P = au
	goto e
au:
	fx = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fx {
		goto av
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fy
	if fy != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
av:
	h8 = Fn1822(m)
	a = m.M
	if h8 != 0 {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fw
	fz = m.G1
	if F != 0 {
		goto bP
	}
	fA = 27185
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fz + fA
	h9 = m.G17
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	ib = m.Env.PyErr_Format(m, ia, fz+52540, b+64)
	a = m.M
bO:
	I = f
	J = 0
	K = g
	L = d0
	N = h
	O = F
	P = 0
	goto e
b:
	I = e
	J = A
	K = d
	L = B
	N = h
	O = C
	P = D
	goto e
aw:
	b9 = 0
	A = b9
	B = 260
	C = b9
	D = b9
	goto b
ai:
	fv = 0
	A = fv
	B = fu
	C = fv
	D = a1
	goto b
al:
	A = fr
	B = fs
	C = 0
	D = ft
	goto b
A:
	b8 = 0
	A = b8
	B = 262
	C = b8
	D = b8
	goto b
ax:
	b7 = 0
	A = b7
	B = fq
	C = b7
	D = b7
	goto b
bR:
	fp = 0
	A = fp
	B = 266
	C = fp
	D = a1
	goto b
n:
	dE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dE {
		goto ay
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dF
	if dF != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ay:
	dG = m.G5
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < dH {
		dJ = dG
		goto bS
	}
	dI = m.G5
	*(*int32)(unsafe.Add(a, uint32(dI))) = dH + 1
	dJ = dI
bS:
	aK = f
	aL = b
	aM = dJ
	aN = g
	goto H
bm:
	dB = m.T0[bN].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if dB != 0 {
		c = dB
		z = k
		goto bo
	}
	dC = m.Env.PyErr_Occurred(m)
	a = m.M
	if dC == 0 {
		goto n
	}
	g8 = m.G18
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	ha = Fn1731(m, dC, g9)
	a = m.M
	if ha != 0 {
		goto bT
	}
	dD = 0
	as = dD
	at = 259
	au = dD
	goto f
aa:
	*(*int32)(unsafe.Add(a, uint32(bQ))) = dA + 1
	bR = bQ
	goto ab
bn:
	if dx <= k {
		goto n
	}
	bP = *(*int32)(unsafe.Add(a, uint32(h+16+k<<2)))
	dz = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < dz {
		bR = bP
		goto ab
	}
	bQ = bP
	dA = dz
	goto aa
bT:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
af:
	m.Env.X_Py_Dealloc(m, d5)
	a = m.M
	e = d6
	d = d7
	goto o
bq:
	d0 = 259
	n = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if n != 0 {
		goto bU
	}
	as = c
	at = d0
	au = 0
	goto f
ad:
	*(*int32)(unsafe.Add(a, uint32(bV))) = dX + 1
	aj = bV
	ak = dW
	goto ae
bV:
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dU = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < dU {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = dU + 1
bW:
	bU = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dV = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741824 <= dV {
		aj = bU
		ak = a0
		goto ae
	}
	bV = bU
	dW = a0
	dX = dV
	goto ad
ac:
	if ai < 3 {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	he = m.G1
	hf = m.G17
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	hh = m.Env.PyErr_Format(m, hg, he+122329, b+32)
	a = m.M
	as = c
	at = 259
	au = 0
	goto f
bp:
	dQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if dQ == 2 {
		goto bV
	}
	ai = dQ
	goto ac
bX:
	bT = 0
	dR = 259
	if ai < bT {
		as = c
		at = dR
		au = bT
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ai
	dS = m.G1
	if ai == 1 {
		goto bY
	}
	dT = 27185
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dS + dT
	hi = m.G17
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	hk = m.Env.PyErr_Format(m, hj, dS+52540, b+48)
	a = m.M
	as = c
	at = dR
	au = bT
	goto f
bY:
	dT = 122704
	goto bZ
bU:
	d1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d1 {
		goto az
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = d2
	if d2 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
az:
	hl = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(hl)+112))
	F = m.T0[bW].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if F == 0 {
		fw = 0
		goto au
	}
	al = m.T0[bW].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if al == 0 {
		fw = 1
		goto au
	}
	hm = m.T0[bW].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	hn = Fn1821(m, hm)
	a = m.M
	if !(0 <= hn) {
		a4 = f
		aw = al
		a5 = g
		a6 = 259
		a7 = h
		a8 = F
		a9 = n
		goto u
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < d3 {
		e = al
		d = F
		goto o
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = d4
	if d4 != 0 {
		e = al
		d = F
		goto o
	}
	d5 = n
	d6 = al
	d7 = F
	goto af
bs:
	ee = m.Env.PyErr_Occurred(m)
	a = m.M
	if ee == 0 {
		goto b0
	}
	hq = m.G13
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	hs = m.Env.PyErr_GivenExceptionMatches(m, ee, hr)
	a = m.M
	if hs == 0 {
		goto aw
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b0:
	ef = Fn1710(m, bX)
	a = m.M
	if ef == 0 {
		goto aw
	}
	u = ef
	goto ag
bt:
	bY = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(u)+12))
	eg = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < eg {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = eg + 1
b1:
	eh = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < eh {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = eh + 1
b2:
	ei = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ei {
		goto aA
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ej
	if ej != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aA:
	an = bY
	ek = 3
	V = bZ
	el = b + 112
	goto bu
bv:
	er = 0
	es = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if er <= es {
		et = es
		goto bw
	}
	A = r
	B = eq
	C = er
	D = 0
	goto b
aB:
	goto bR
B:
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
	f = e
	g = d
	k = z
	goto c
bx:
	e4 = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[3])))
	b3 = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[5])))
	hW = *(*int32)(unsafe.Add(a, uint32(b3)+12))
	aq = m.Env.X_PyDict_GetItem_KnownHash(m, hV, b3, hW)
	a = m.M
	if aq == 0 {
		goto b3
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < e5 {
		x = aq
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = e5 + 1
	x = aq
aC:
	h0 = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[6])))
	h1 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	e9 = *(*int32)(unsafe.Add(a, uint32(h1)+72))
	if e9 == 0 {
		goto b4
	}
	h2 = m.T0[e9].(func(*base.Module, int32, int32) int32)(m, x, e8)
	a = m.M
	y = h2
b5:
	fa = 266
	if y != 0 {
		goto b6
	}
	A = 0
	B = fa
	C = x
	D = a1
	goto b
by:
	hC = m.Env.PyObject_GetAttr(m, s, ew)
	a = m.M
	G = hC
	goto bz
bA:
	hQ = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[2])))
	hR = *(*int32)(unsafe.Add(a, uint32(s)+4))
	eZ = *(*int32)(unsafe.Add(a, uint32(hR)+72))
	if eZ == 0 {
		goto b7
	}
	hS = m.T0[eZ].(func(*base.Module, int32, int32) int32)(m, s, eY)
	a = m.M
	H = hS
b8:
	e0 = 264
	if H == 0 {
		fq = e0
		goto ax
	}
	e1 = 0
	hU = m.Env.PyObject_SetItem(m, H, d, e)
	a = m.M
	if hU < e1 {
		fr = H
		fs = e0
		ft = e1
		goto al
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < e2 {
		f = e
		g = d
		k = z
		goto c
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = e3
	if e3 != 0 {
		f = e
		g = d
		k = z
		goto c
	}
	b6 = H
	goto B
bB:
	eF = m.Env.PyErr_Occurred(m)
	a = m.M
	if eF == 0 {
		goto b9
	}
	hF = m.G13
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	hH = m.Env.PyErr_GivenExceptionMatches(m, eF, hG)
	a = m.M
	if hH == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b9:
	eG = Fn1710(m, b0)
	a = m.M
	if eG == 0 {
		goto A
	}
	v = eG
	goto an
bC:
	hL = m.Env.PyObject_GetAttr(m, v, eH)
	a = m.M
	w = hL
	goto bD
bE:
	eK = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eK {
		goto aD
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eL
	if eL != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aD:
	hM = *(*int32)(unsafe.Add(a, uint32(w)+4))
	hN = m.G27
	if hM == hN {
		goto ca
	}
	ap = w
	eQ = -2147483646
	W = 0
	eR = dv
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d
	hO = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = hP
	a2 = Fn1696(m, ap, eR, eQ)
	a = m.M
	if W == 0 {
		goto C
	}
	eS = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < eS {
		goto C
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = eT
	if eT != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
C:
	eU = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < eU {
		goto aE
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = eV
	if eV != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aE:
	if a2 == 0 {
		goto A
	}
	eW = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < eW {
		f = e
		g = d
		k = z
		goto c
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = eX
	if eX != 0 {
		f = e
		g = d
		k = z
		goto c
	}
	b6 = a2
	goto B
ca:
	b1 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	eM = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < eM {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = eM + 1
cc:
	eN = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < eN {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = eN + 1
cd:
	eO = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eO {
		goto aF
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eP
	if eP != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aF:
	ap = b1
	eQ = 3
	W = b2
	eR = b + 112
	goto cb
b7:
	hT = m.Env.PyObject_GetAttr(m, s, eY)
	a = m.M
	H = hT
	goto b8
b3:
	e6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e6 == 0 {
		goto ce
	}
	hX = m.G13
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	hZ = m.Env.PyErr_GivenExceptionMatches(m, e6, hY)
	a = m.M
	if hZ == 0 {
		goto aB
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ce:
	e7 = Fn1710(m, b3)
	a = m.M
	if e7 == 0 {
		goto aB
	}
	x = e7
	goto aC
b4:
	h3 = m.Env.PyObject_GetAttr(m, x, e8)
	a = m.M
	y = h3
	goto b5
b6:
	fb = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fb {
		goto aG
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fc
	if fc != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aG:
	h4 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	h5 = m.G27
	if h4 == h5 {
		goto cf
	}
	ar = y
	fh = -2147483645
	X = 0
	fi = b + 112 | 4
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d
	h6 = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = h7
	a3 = Fn1696(m, ar, fi, fh)
	a = m.M
	if X == 0 {
		goto D
	}
	fj = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fj {
		goto D
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fk
	if fk != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
D:
	fl = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < fl {
		goto aH
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = fm
	if fm != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aH:
	if a3 == 0 {
		fq = fa
		goto ax
	}
	fn = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < fn {
		f = e
		g = d
		k = z
		goto c
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = fo
	if fo != 0 {
		f = e
		g = d
		k = z
		goto c
	}
	b6 = a3
	goto B
cf:
	b4 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(y)+12))
	fd = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < fd {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = fd + 1
ch:
	fe = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < fe {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = fe + 1
ci:
	ff = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ff {
		goto aI
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fg
	if fg != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aI:
	ar = b4
	fh = 4
	X = b5
	fi = b + 112
	goto cg
bP:
	fA = 122704
	goto bQ
}
func Fn3567(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var y, pI, b, pJ, fZ, pK, f0, pL, pM, f, f1, pN, f2, pO, f3, pP int32
	var pQ, c, pR, f4, pS, f5, pT, pU, D, f6, pV, pW, pX, pY, f7, f8 int32
	var f9, ga, gb, pZ, bN, cA, p0, p1, gc, gd, p2, p3, ge, gf, gg, ei int32
	var ej, gh, p4, gi, cB, ek, gj, gk, au, av, aw, aa, p5, p6, gl, p7 int32
	var el, gm, em, gn, gp, en, cC, eo, gq, p8, p9, qa, cD, gr, gs, gt int32
	var ep, gu, gv, gw, gx, gy, gz, gA, cE, gB, gC, gD, r, gE, gF, gG int32
	var gH, qb, qc, bb, eq, gI, gJ, gK, qd, qe, qf, qg, qh, qi, qj, qk int32
	var gL, gM, ql, ax, er, gN, gO, cF, qm, es, ay, qn, gP, et, gQ, eu int32
	var gR, qo, bc, J, K, gS, qp, qq, bd, be, gT, gU, ev, ew, gV, gW int32
	var az, ab, cG, cH, bO, gX, gY, gZ, g0, g1, g2, g3, g4, g5, g6, g7 int32
	var g8, g9, ha, hb, qr, ex, qs, bP, hc, cI, hd, qt, cJ, aA, ac, qu int32
	var he, qv, qw, qx, qy, qz, ey, hf, ez, hg, qA, hh, eA, hi, qB, qC int32
	var eB, hj, u, cK, hk, qD, eC, qE, bQ, hl, hm, qF, qG, qH, hn, aB int32
	var ho, cL, z, hp, hq, eD, qI, hr, hs, qJ, qK, qL, qM, qN, qO, qP int32
	var qQ, qR, qS, qT, cM, qU, cN, eE, ht, E, eF, qV, hu, qW, qX, qY int32
	var qZ, q0, q1, q2, q3, q4, q5, q6, cO, L, hv, q7, q8, hw, q9, ra int32
	var hx, hy, hz, hA, hB, bR, hC, hD, hE, hF, rb, rc, bS, hG, hH, hI int32
	var hJ, hK, hL, hM, cP, rd, bf, re, cQ, hN, hO, hP, hQ, hR, hS, cR int32
	var hT, hU, hV, hW, rf, rg, rh, hX, eG, hY, hZ, h0, aC, cS, aD, aE int32
	var bT, aF, cT, h1, h2, h3, h4, h5, h6, h7, h8, h9, ia, N, ri, rj int32
	var ib, ic, id, eH, ie, bU, ig, eI, ih, bg, bh, eJ, ii, ij, ik, cU int32
	var il, im, in, io, ip, iq, bi, cV, cW, rk, rl, cX, ir, is, it, iu int32
	var iv, iw, bj, ad, ix, cY, iy, iz, iA, iB, bV, iC, iD, bW, rm, rn int32
	var bk, bl, iE, iF, eK, eL, iG, iH, aG, ae, cZ, c0, bX, iI, iJ, iK int32
	var iL, iM, iN, iO, iP, iQ, ro, rp, eM, iR, iS, rq, eN, rr, bY, iT int32
	var iU, rs, rt, ru, iV, eO, af, rv, iW, rw, iX, rx, ry, aH, bZ, rz int32
	var rA, c1, c2, iY, iZ, i0, i1, b0, bm, i2, i3, H, i4, i5, i6, i7 int32
	var i8, i9, b1, ja, rB, rC, jb, jc, jd, je, eP, rD, jf, rE, eQ, c3 int32
	var c4, jg, c5, b2, b3, b4, s, t, aI, ag, d, aJ, ah, rF, rG, jh int32
	var rH, eR, ji, eS, jj, jk, eT, c6, eU, jl, rI, rJ, rK, jm, jn, jo int32
	var jp, jq, jr, h, js, jt, ju, eV, jv, c7, rL, rM, jw, rN, rO, e int32
	var jx, jy, rP, jz, jA, rQ, rR, rS, rT, jB, rU, jC, eW, jD, jE, rV int32
	var eX, rW, b5, jF, jG, rX, rY, rZ, jH, eY, c8, r0, eZ, aK, r1, jI int32
	var e0, jJ, e1, jK, r2, bn, O, P, jL, e2, b6, r3, r4, r5, r6, bo int32
	var bp, jM, jN, e3, e4, jO, jP, aL, ai, c9, da, b7, jQ, jR, jS, jT int32
	var jU, jV, jW, jX, jY, jZ, j0, j1, j2, j3, j4, j5, j6, j7, r7, e5 int32
	var r8, b8, j8, db, j9, ka, kb, dc, kc, kd, e6, dd, ke, kf, kg, de int32
	var kh, ki, kj, kk, r9, df, aM, aj, sa, kl, sb, sc, sd, se, sf, e7 int32
	var km, e8, kn, sg, ko, e9, kp, sh, si, fa, kq, ak, dg, kr, sj, fb int32
	var sk, b9, ks, kt, sl, sm, sn, ku, aN, ca, A, kv, kw, fc, so, kx int32
	var ky, sp, sq, sr, ss, st, su, sv, sw, sx, sy, sz, dh, sA, di, fd int32
	var kz, F, fe, sB, kA, sC, sD, sE, sF, sG, sH, sI, sJ, sK, sL, sM int32
	var dj, kB, sN, sO, sP, kC, ff, Q, kD, sQ, sR, kE, sS, sT, kF, kG int32
	var kH, kI, kJ, cb, kK, kL, kM, kN, cc, sU, sV, kO, cd, kP, kQ, kR int32
	var kS, kT, kU, kV, kW, bq, dk, dl, sW, sX, dm, kX, kY, kZ, k0, k1 int32
	var k2, dn, do, dp, aO, dq, aP, ce, aQ, dr, k3, k4, k5, k6, k7, k8 int32
	var k9, ds, la, lb, lc, R, sY, fg, sZ, ld, le, fh, lf, cf, lg, fi int32
	var lh, br, bs, fj, li, lj, lk, dt, ll, lm, ln, lo, lp, lq, bt, du int32
	var dv, s0, s1, dw, lr, ls, lt, lu, lv, lw, bu, al, lx, dx, ly, lz int32
	var lA, lB, cg, lC, lD, ch, s2, s3, bv, bw, lE, lF, fk, fl, lG, lH int32
	var aR, am, dy, dz, ci, lI, lJ, lK, lL, lM, lN, lO, lP, lQ, lR, cj int32
	var s4, s5, bx, by, lS, lT, fm, fn, lU, lV, aS, an, dA, dB, ck, lW int32
	var lX, lY, lZ, l3, l4, dC, l5, l6, l7, l8, s6, s7, l9, ma, mb, fo int32
	var s8, mc, fp, dD, v, S, w, T, I, U, g, V, ao, s9, ta, md int32
	var tb, fq, me, fr, mf, mg, fs, dE, ft, mh, tc, td, te, mi, mj, mk int32
	var ml, mm, mn, tf, fu, tg, cl, mo, mp, th, ti, tj, mq, fv, cm, tk int32
	var tl, bz, bA, mr, ms, fw, fx, mt, mu, aT, ap, dF, dG, cn, mv, mw int32
	var mx, my, mz, mA, mB, mC, mD, mE, aU, co, mF, mG, mH, mI, mJ, mK int32
	var tm, tn, cp, fy, mL, mM, mN, to, tp, tq, tr, ts, tt, tu, tv, mO int32
	var mP, tw, bB, mQ, mR, cq, dH, tx, fz, aV, ty, mS, fA, mT, fB, mU int32
	var tz, bC, W, X, mV, tA, tB, bD, bE, mW, mX, fC, fD, mY, mZ, aW int32
	var aq, dI, dJ, cr, m0, m1, m2, m3, m4, m5, m6, m7, m8, m9, na, nb int32
	var nc, nd, dK, ne, nf, cs, ng, tC, dL, aX, ar, tD, nh, tE, tF, tG int32
	var tH, tI, fE, ni, fF, nj, tJ, nk, fG, nl, tK, tL, fH, nm, x, dM int32
	var nn, tM, fI, tN, ct, no, np, tO, tP, tQ, nq, aY, nr, dN, B, ns int32
	var nt, fJ, tR, nu, nv, tS, tT, tU, tV, tW, tX, tY, tZ, t0, t1, t2 int32
	var dO, t3, dP, fK, nw, G, fL, t4, nx, t5, t6, t7, t8, t9, ua, ub int32
	var uc, ud, ue, uf, dQ, Y, ny, ug, uh, nz, ui, uj, nA, nB, nC, nD int32
	var nE, cu, nF, nG, nH, nI, uk, ul, cv, nJ, nK, nL, nM, nN, nO, nP int32
	var nQ, bF, dR, dS, um, un, dT, nR, nS, nT, nU, nV, nW, dU, nX, nY int32
	var nZ, n0, n1, n2, aZ, cw, a0, uo, up, n3, uq, n4, n5, n6, ur, n7 int32
	var n8, us, ut, n9, uu, oa, ob, uv, uw, oc, od, ux, oe, uy, of, uz int32
	var og, uA, uB, uC, uD, uE, uF, uG, uH, uI, oh, uJ, uK, C, oi, oj int32
	var ok, ol, om, on, a1, dV, a2, a3, cx, a4, dW, oo, op, oq, or, os int32
	var ot, ou, ov, ow, ox, Z, uL, uM, oy, oz, oA, fM, oB, cy, oC, fN int32
	var oD, bG, fO, bH, oE, oF, oG, dX, oH, oI, oJ, oK, oL, oM, bI, dY int32
	var dZ, uN, uO, d0, oN, oO, oP, oQ, oR, oS, bJ, cz, oT, d1, oU, oV int32
	var oW, oX, oY, oZ, o0, o1, o2, fP, bK, bL, o3, as, at, fQ, d2, d3 int32
	var fR, o4, o5, o6, o7, o8, o9, pa, bM, j, k, i, l, n, o, p int32
	var q, d4, pb, pc, d5, pd, pe, d6, pf, pg, d7, ph, pi, d8, pj, pk int32
	var d9, pl, pm, pn, po, pp, fS, fT, fU, fV, fW, fX, fY, ea, eb, ec int32
	var ed, ee, ef, eg, pq, pr, a5, eh, a6, a7, a8, a9, ba, ps, pt, pu int32
	var pv, pw, px, py, pz, pA, pB, pC, pD int32
	var uP, uQ, pE, pF, uR, uS, pG, pH int64
	var uT, uU, uV float64
	_, _, _, _, _, _, _ = re, rl, sX, s1, un, uI, uO
	y = 0
	pI = m.G0
	b = pI - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = y
	pJ = m.G1
	fZ = *(*int32)(unsafe.Add(a, uint32(pJ)+uint32(_consts[11])))
	pK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f0 = *(*int32)(unsafe.Add(a, uint32(pK)+72))
	if f0 == y {
		goto da
	}
	pL = m.T0[f0].(func(*base.Module, int32, int32) int32)(m, l0, fZ)
	a = m.M
	f = pL
db:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = f
	f1 = 0
	if f != 0 {
		goto dc
	}
	pa = 1033
dd:
	bM = 0
	j = bM
	k = bM
	i = f1
	l = pa
	n = bM
	o = bM
	p = bM
	q = bM
a:
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if d4 == 0 {
		goto y
	}
	pb = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < pb {
		goto y
	}
	pc = pb + -1
	*(*int32)(unsafe.Add(a, uint32(d4))) = pc
	if pc != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d4)
	a = m.M
y:
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if d5 == 0 {
		goto z
	}
	pd = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < pd {
		goto z
	}
	pe = pd + -1
	*(*int32)(unsafe.Add(a, uint32(d5))) = pe
	if pe != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d5)
	a = m.M
z:
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if d6 == 0 {
		goto A
	}
	pf = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < pf {
		goto A
	}
	pg = pf + -1
	*(*int32)(unsafe.Add(a, uint32(d6))) = pg
	if pg != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, d6)
	a = m.M
A:
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if d7 == 0 {
		goto B
	}
	ph = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < ph {
		goto B
	}
	pi = ph + -1
	*(*int32)(unsafe.Add(a, uint32(d7))) = pi
	if pi != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, d7)
	a = m.M
B:
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if d8 == 0 {
		goto C
	}
	pj = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < pj {
		goto C
	}
	pk = pj + -1
	*(*int32)(unsafe.Add(a, uint32(d8))) = pk
	if pk != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, d8)
	a = m.M
C:
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if d9 == 0 {
		goto D
	}
	pl = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < pl {
		goto D
	}
	pm = pl + -1
	*(*int32)(unsafe.Add(a, uint32(d9))) = pm
	if pm != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, d9)
	a = m.M
D:
	if i == 0 {
		goto E
	}
	pn = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < pn {
		goto E
	}
	po = pn + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = po
	if po != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
E:
	pp = m.G1
	Fn3370(m, pp+25507, l, pp+3301)
	a = m.M
	fS = j
	fT = 0
	fU = k
	fV = n
	fW = o
	fX = p
	fY = q
de:
	if f == 0 {
		a5 = fS
		eh = fT
		a6 = fU
		a7 = fV
		a8 = fW
		a9 = fX
		ba = fY
		goto F
	}
	ea = fS
	eb = fT
	ec = fU
	ed = fV
	ee = fW
	ef = fX
	eg = fY
df:
	pq = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < pq {
		a5 = ea
		eh = eb
		a6 = ec
		a7 = ed
		a8 = ee
		a9 = ef
		ba = eg
		goto F
	}
	pr = pq + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = pr
	if pr != 0 {
		a5 = ea
		eh = eb
		a6 = ec
		a7 = ed
		a8 = ee
		a9 = ef
		ba = eg
		goto F
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	a5 = ea
	eh = eb
	a6 = ec
	a7 = ed
	a8 = ee
	a9 = ef
	ba = eg
F:
	if a7 == 0 {
		goto G
	}
	ps = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < ps {
		goto G
	}
	pt = ps + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = pt
	if pt != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
G:
	if a6 == 0 {
		goto H
	}
	pu = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < pu {
		goto H
	}
	pv = pu + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = pv
	if pv != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
H:
	if a5 == 0 {
		goto I
	}
	pw = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < pw {
		goto I
	}
	px = pw + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = px
	if px != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
I:
	if a8 == 0 {
		goto J
	}
	py = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < py {
		goto J
	}
	pz = py + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = pz
	if pz != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
J:
	if a9 == 0 {
		goto K
	}
	pA = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < pA {
		goto K
	}
	pB = pA + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = pB
	if pB != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
K:
	if ba == 0 {
		goto L
	}
	pC = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < pC {
		goto L
	}
	pD = pC + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = pD
	if pD != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
L:
	m.G0 = b + 96
	return eh
da:
	pM = m.Env.PyObject_GetAttr(m, l0, fZ)
	a = m.M
	f = pM
	goto db
dc:
	pN = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(pN)+uint32(_consts[12])))
	pO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f3 = *(*int32)(unsafe.Add(a, uint32(pO)+72))
	if f3 == 0 {
		goto dg
	}
	pP = m.T0[f3].(func(*base.Module, int32, int32) int32)(m, l0, f2)
	a = m.M
	c = pP
dh:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c
	if c != 0 {
		goto di
	}
	pa = 1034
	goto dd
dg:
	pQ = m.Env.PyObject_GetAttr(m, l0, f2)
	a = m.M
	c = pQ
	goto dh
di:
	pR = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(pR)+uint32(_consts[13])))
	pS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f5 = *(*int32)(unsafe.Add(a, uint32(pS)+72))
	if f5 == 0 {
		goto dj
	}
	pT = m.T0[f5].(func(*base.Module, int32, int32) int32)(m, l0, f4)
	a = m.M
	D = pT
dk:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = D
	f6 = 1036
	if D == 0 {
		d2 = f1
		d3 = f6
		goto l
	}
	pV = m.G22
	if D == pV {
		goto br
	}
	pW = m.G21
	if D == pW {
		goto br
	}
	pX = m.G5
	if D != pX {
		goto dl
	}
br:
	pY = m.G22
	f9 = base.B2i32(D == pY)
dm:
	ga = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ga {
		goto bs
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = gb
	if gb != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	pZ = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(pZ)+uint32(_consts[14])))
	cA = *(*int32)(unsafe.Add(a, uint32(bN)))
	if f9 != 0 {
		goto dn
	}
	if 1073741823 < cA {
		gc = bN
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = cA + 1
	p0 = m.G1
	p1 = *(*int32)(unsafe.Add(a, uint32(p0)+uint32(_consts[14])))
	gc = p1
do:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = gc
	gd = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p2 = m.G28
	if gd == p2 {
		goto dp
	}
	p3 = m.G29
	if gd != p3 {
		goto dq
	}
dp:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l1
	ge = 0
	gf = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < gf {
		cB = ge
		ek = ge
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = gf + 1
	gg = 0
	cB = gg
	ek = gg
bt:
	gj = b + 52
	gk = 0
	au = gk
	av = gk
	aw = ek
dr:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if cB != 0 {
		goto ds
	}
	p5 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	p6 = m.G28
	gl = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if p5 != p6 {
		goto dt
	}
	if gl <= aw {
		goto m
	}
	p7 = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	el = *(*int32)(unsafe.Add(a, uint32(p7+aw<<2)))
	gm = *(*int32)(unsafe.Add(a, uint32(el)))
	if gm < 1073741824 {
		gp = gm
		en = el
		goto bu
	}
	cC = el
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cC
	cE = cC
	gB = aw + 1
du:
	if au == 0 {
		goto M
	}
	gC = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < gC {
		goto M
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = gD
	if gD != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
M:
	r = *(*int32)(unsafe.Add(a, uint32(b)+92))
	gE = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gE {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = gE + 1
dv:
	if av == 0 {
		goto N
	}
	gF = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < gF {
		goto N
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = gG
	if gG != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
N:
	gH = *(*int32)(unsafe.Add(a, uint32(r)+4))
	qb = m.G24
	qc = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(qc)+uint32(_consts[15])))
	if gH != qb {
		goto dw
	}
	eq = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if eq&1 == 0 {
		goto dx
	}
	gI = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < gI {
		er = bb
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = gI + 1
	er = bb
bw:
	gN = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gN {
		goto bx
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gO
	if gO != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = er
	cF = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	qm = *(*int32)(unsafe.Add(a, uint32(cF)+92))
	es = qm
dy:
	ay = *(*int32)(unsafe.Add(a, uint32(es)))
	if ay == 0 {
		goto dz
	}
	qn = m.G5
	if ay != qn {
		goto dA
	}
dz:
	gP = *(*int32)(unsafe.Add(a, uint32(es)+4))
	if gP != 0 {
		es = gP
		goto dy
	}
	et = 0
	bc = et
	J = et
	K = et
dB:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	gS = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gS {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = gS + 1
dC:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	qp = *(*int32)(unsafe.Add(a, uint32(f)+4))
	qq = m.G27
	if qp == qq {
		goto dD
	}
	az = f
	ab = 0
	cG = -2147483647
	cH = gj
O:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cE
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ab
	bO = Fn3379(m, az, cH, cG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bO
	if ab == 0 {
		goto P
	}
	gX = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < gX {
		goto P
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = gY
	if gY != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	gZ = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < gZ {
		goto by
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = g0
	if g0 != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
by:
	if bO == 0 {
		goto dE
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < g1 {
		goto bz
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = g2
	if g2 != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
bz:
	g3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g3
	if J == g3 {
		goto Q
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < g4 {
		goto Q
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = g5
	if g5 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
Q:
	if bc == 0 {
		goto R
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < g6 {
		goto R
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = g7
	if g7 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
R:
	if K == 0 {
		goto S
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < g8 {
		goto S
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = g9
	if g9 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	ha = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ha {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ha + 1
dF:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	hb = m.G1
	qr = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[16])))
	ex = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[17])))
	qs = *(*int32)(unsafe.Add(a, uint32(ex)+12))
	bP = m.Env.X_PyDict_GetItem_KnownHash(m, qr, ex, qs)
	a = m.M
	if bP == 0 {
		goto dG
	}
	hc = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < hc {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = hc + 1
dH:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bP
	bW = bP
dI:
	rm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	rn = m.G27
	if rm == rn {
		goto dJ
	}
	aG = c
	ae = 0
	cZ = -2147483647
	c0 = gj
T:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ae
	bX = Fn3379(m, aG, c0, cZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bX
	if ae == 0 {
		goto U
	}
	iI = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < iI {
		goto U
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = iJ
	if iJ != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	iK = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < iK {
		goto bA
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = iL
	if iL != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	iM = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < iM {
		goto bB
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = iN
	if iN != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
bB:
	iO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = iO
	if bX != 0 {
		goto dK
	}
	as = iO
	at = 1043
c:
	fQ = 0
	j = cE
	k = r
	i = as
	l = at
	n = c
	o = fQ
	p = fQ
	q = fQ
	goto a
dj:
	pU = m.Env.PyObject_GetAttr(m, l0, f4)
	a = m.M
	D = pU
	goto dk
bC:
	o9 = 0
	j = o9
	k = o9
	i = o4
	l = o5
	n = c
	o = o6
	p = o7
	q = o8
	goto a
l:
	fR = 0
	o4 = d2
	o5 = d3
	o6 = fR
	o7 = fR
	o8 = fR
	goto bC
dl:
	f7 = 0
	f8 = m.Env.PyObject_IsTrue(m, D)
	a = m.M
	if f8 < f7 {
		d2 = f7
		d3 = f6
		goto l
	}
	f9 = f8
	goto dm
dn:
	if 1073741823 < cA {
		eM = bN
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = cA + 1
	ro = m.G1
	rp = *(*int32)(unsafe.Add(a, uint32(ro)+uint32(_consts[14])))
	eM = rp
dL:
	iR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = iR
	iS = m.G1
	rq = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[16])))
	eN = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[18])))
	rr = *(*int32)(unsafe.Add(a, uint32(eN)+12))
	bY = m.Env.X_PyDict_GetItem_KnownHash(m, rq, eN, rr)
	a = m.M
	if bY == iR {
		goto dM
	}
	iT = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < iT {
		goto dN
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = iT + 1
dN:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bY
	af = bY
dO:
	rv = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(rv)+uint32(_consts[19])))
	rw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iX = *(*int32)(unsafe.Add(a, uint32(rw)+72))
	if iX == 0 {
		goto dP
	}
	rx = m.T0[iX].(func(*base.Module, int32, int32) int32)(m, l0, iW)
	a = m.M
	aH = rx
dQ:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aH
	bZ = 1047
	if aH != 0 {
		goto dR
	}
	bK = 0
	bL = bZ
d:
	o3 = 0
	o4 = bK
	o5 = bL
	o6 = eM
	o7 = o3
	o8 = o3
	goto bC
dq:
	ei = m.Env.PyObject_GetIter(m, l1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ei
	ej = 0
	gh = 1037
	if ei == ej {
		d2 = ej
		d3 = gh
		goto l
	}
	p4 = *(*int32)(unsafe.Add(a, uint32(ei)+4))
	gi = *(*int32)(unsafe.Add(a, uint32(p4)+112))
	if gi == 0 {
		d2 = ej
		d3 = gh
		goto l
	}
	cB = gi
	ek = -1
	goto bt
m:
	gr = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < gr {
		goto bD
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = gs
	if gs != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
bD:
	gt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = gt
	ep = *(*int32)(unsafe.Add(a, uint32(b)+92))
	gu = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < gu {
		goto bE
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(ep))) = gv
	if gv != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, ep)
	a = m.M
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	gw = m.G5
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	if 1073741823 < gx {
		gz = gw
		goto dS
	}
	gy = m.G5
	*(*int32)(unsafe.Add(a, uint32(gy))) = gx + 1
	gz = gy
dS:
	gA = 0
	ea = au
	eb = gz
	ec = av
	ed = c
	ee = gt
	ef = gA
	eg = gA
	goto df
ds:
	eo = m.T0[cB].(func(*base.Module, int32) int32)(m, aa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eo
	if eo != 0 {
		cE = eo
		gB = aw
		goto du
	}
	gq = m.Env.PyErr_Occurred(m)
	a = m.M
	if gq == 0 {
		goto m
	}
	p8 = m.G18
	p9 = *(*int32)(unsafe.Add(a, uint32(p8)))
	qa = Fn3408(m, gq, p9)
	a = m.M
	if qa != 0 {
		goto dT
	}
	cD = 0
	j = au
	k = av
	i = cD
	l = 1037
	n = c
	o = cD
	p = cD
	q = cD
	goto a
bu:
	*(*int32)(unsafe.Add(a, uint32(en))) = gp + 1
	cC = en
	goto bv
dt:
	if gl <= aw {
		goto m
	}
	em = *(*int32)(unsafe.Add(a, uint32(aa+aw<<2+16)))
	gn = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < gn {
		cC = em
		goto bv
	}
	gp = gn
	en = em
	goto bu
dT:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto m
e:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ax
	if ax != 0 {
		er = ax
		goto bw
	}
	as = 0
	at = 1037
	goto c
dU:
	gL = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if gJ != 0 {
		goto dV
	}
	gM = gL
dW:
	ql = m.Env.PyLong_FromLong(m, gM+1)
	a = m.M
	ax = ql
	goto e
dw:
	qi = m.G25
	if gH != qi {
		goto dX
	}
	uT = *(*float64)(unsafe.Add(a, uint32(r)+8))
	qj = m.Env.PyFloat_FromDouble(m, base.F64_add(uT, float64(1)))
	a = m.M
	ax = qj
	goto e
dx:
	gJ = eq & 2
	gK = int32(uint32(eq) >> 3)
	if gK == 1 {
		goto dU
	}
	if gK != 2 {
		goto dY
	}
	uP = int64(*(*uint32)(unsafe.Add(a, uint32(r)+16)))
	uQ = int64(*(*uint32)(unsafe.Add(a, uint32(r)+12)))
	pE = uP<<30 | uQ
	if gJ != 0 {
		goto dZ
	}
	pF = pE
d0:
	qd = m.Env.PyLong_FromLongLong(m, pF+1)
	a = m.M
	ax = qd
	goto e
dY:
	qe = m.G24
	qf = *(*int32)(unsafe.Add(a, uint32(qe)+48))
	qg = *(*int32)(unsafe.Add(a, uint32(qf)))
	qh = m.T0[qg].(func(*base.Module, int32, int32) int32)(m, r, bb)
	a = m.M
	ax = qh
	goto e
dZ:
	pF = 0 - pE
	goto d0
dX:
	qk = m.Env.PyNumber_Add(m, r, bb)
	a = m.M
	ax = qk
	goto e
dV:
	gM = 0 - gL
	goto dW
dA:
	gQ = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < gQ {
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = gQ + 1
d1:
	eu = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	gR = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741823 < gR {
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(eu))) = gR + 1
d2:
	qo = m.Env.PyException_GetTraceback(m, ay)
	a = m.M
	bc = ay
	J = eu
	K = qo
	goto dB
dD:
	bd = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(f)+8))
	gT = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < gT {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = gT + 1
d3:
	gU = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < gU {
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = gU + 1
d4:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = be
	ev = 2
	ew = b + 48
	gV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gV {
		az = be
		ab = bd
		cG = ev
		cH = ew
		goto O
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = gW
	if gW != 0 {
		az = be
		ab = bd
		cG = ev
		cH = ew
		goto O
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	az = be
	ab = bd
	cG = ev
	cH = ew
	goto O
f:
	ix = *(*int32)(unsafe.Add(a, uint32(cF)+92))
	cY = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(ix))) = bc
	if cY == 0 {
		goto V
	}
	iy = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < iy {
		goto V
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = iz
	if iz != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
V:
	if J == 0 {
		goto W
	}
	iA = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < iA {
		goto W
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = iB
	if iB != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
W:
	bV = 0
	if K == bV {
		as = bV
		at = ad
		goto c
	}
	iC = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < iC {
		as = bV
		at = ad
		goto c
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = iD
	if iD != 0 {
		as = bV
		at = ad
		goto c
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	as = bV
	at = ad
	goto c
n:
	bT = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aF
	cT = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cT == aF {
		goto X
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < h1 {
		goto X
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = h2
	if h2 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
X:
	h3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h3
	if aE == h3 {
		goto Y
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < h4 {
		goto Y
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = h5
	if h5 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
Y:
	if aD == 0 {
		goto Z
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < h6 {
		goto Z
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = h7
	if h7 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
Z:
	if aC == 0 {
		goto aa
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < h8 {
		goto aa
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = h9
	if h9 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aa:
	ia = *(*int32)(unsafe.Add(a, uint32(bT)+92))
	N = *(*int32)(unsafe.Add(a, uint32(ia)))
	ri = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(ia))) = ri
	if N == 0 {
		goto d5
	}
	rj = m.G5
	if N != rj {
		goto d6
	}
d5:
	ib = 0
	if N == ib {
		goto ab
	}
	ic = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ic {
		goto ab
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = id
	if id != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ab:
	ih = 0
	bg = ih
	bh = ih
	eJ = ib
d7:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = eJ
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bg
	Fn3371(m, bT, b+44, b+40, b+36)
	a = m.M
	ii = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ii {
		goto bF
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ij
	if ij != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
bF:
	ik = *(*int32)(unsafe.Add(a, uint32(bT)+92))
	cU = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(ik))) = eJ
	if cU == 0 {
		goto ac
	}
	il = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < il {
		goto ac
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = im
	if im != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
ac:
	if bh == 0 {
		goto ad
	}
	in = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < in {
		goto ad
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = io
	if io != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
ad:
	if bg == 0 {
		goto ae
	}
	ip = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < ip {
		goto ae
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = iq
	if iq != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
ae:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+36))
	cV = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cW = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if cW == 0 {
		goto bG
	}
	rk = *(*int32)(unsafe.Add(a, uint32(cW)+20))
	if rk == bi {
		goto bG
	}
	rl = m.Env.PyException_SetTraceback(m, cW, bi)
	a = m.M
bG:
	cX = *(*int32)(unsafe.Add(a, uint32(bT)+88))
	*(*int32)(unsafe.Add(a, uint32(bT)+88)) = cW
	if cX == 0 {
		goto af
	}
	ir = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < ir {
		goto af
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = is
	if is != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
af:
	if cV == 0 {
		goto ag
	}
	it = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < it {
		goto ag
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = iu
	if iu != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
ag:
	if bi == 0 {
		goto ah
	}
	iv = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < iv {
		goto ah
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = iw
	if iw != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
ah:
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bj
	ad = cS
	goto f
bH:
	aC = hZ
	cS = h0
	aD = 0
	aE = u
	goto n
bI:
	hZ = 0
	h0 = 1041
	goto bH
bJ:
	aC = 0
	cS = cL
	aD = hY
	aE = u
	goto n
dG:
	hW = m.Env.PyErr_Occurred(m)
	a = m.M
	if hW == 0 {
		goto bK
	}
	rf = m.G13
	rg = *(*int32)(unsafe.Add(a, uint32(rf)))
	rh = m.Env.PyErr_GivenExceptionMatches(m, hW, rg)
	a = m.M
	if rh != 0 {
		goto d8
	}
	hX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = hX
	as = hX
	at = 1043
	goto c
dE:
	cI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cI
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cI
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cI
	hd = *(*int32)(unsafe.Add(a, uint32(cF)+88))
	qt = m.G56
	cJ = 1039
	if hd == cI {
		ad = cJ
		goto f
	}
	aA = *(*int32)(unsafe.Add(a, uint32(hd)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(qt)))
	if aA == ac {
		goto ai
	}
	qu = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	he = *(*int32)(unsafe.Add(a, uint32(qu)+84))
	if he&67108864 == 0 {
		goto d9
	}
	qv = Fn3384(m, aA, ac)
	a = m.M
	eB = qv
bL:
	if eB == 0 {
		ad = cJ
		goto f
	}
ai:
	hj = m.G1
	Fn3370(m, hj+25507, 1039, hj+3301)
	a = m.M
	Fn3371(m, cF, b+84, b+76, b+80)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	cK = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cK {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = cK + 1
	if cK == 1073741823 {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = cK + 2
bM:
	hk = m.G1
	qD = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[16])))
	eC = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[20])))
	qE = *(*int32)(unsafe.Add(a, uint32(eC)+12))
	bQ = m.Env.X_PyDict_GetItem_KnownHash(m, qD, eC, qE)
	a = m.M
	if bQ == 0 {
		goto ea
	}
	hl = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < hl {
		aB = bQ
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = hl + 1
	aB = bQ
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l2
	ho = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ho
	cL = 1041
	z = Fn3379(m, aB, b+52, -2147483647)
	a = m.M
	if z == ho {
		hY = aB
		goto bJ
	}
	hp = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < hp {
		goto bO
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = hq
	if hq != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
bO:
	eD = *(*int32)(unsafe.Add(a, uint32(z)+4))
	qI = m.G26
	if eD != qI {
		goto eb
	}
	hr = *(*int32)(unsafe.Add(a, uint32(z)))
	if hr <= 1073741823 {
		goto ec
	}
	E = z
aj:
	eF = *(*int32)(unsafe.Add(a, uint32(r)+4))
	qV = m.G26
	if eF != qV {
		goto ed
	}
	hu = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < hu {
		L = r
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = hu + 1
	L = r
bP:
	hv = m.G1
	q7 = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = q7
	q8 = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = q8
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = E
	hw = *(*int32)(unsafe.Add(a, uint32(E)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = L
	q9 = *(*int32)(unsafe.Add(a, uint32(E)+8))
	ra = *(*int32)(unsafe.Add(a, uint32(L)+8))
	hx = *(*int32)(unsafe.Add(a, uint32(L)+16))
	hy = 25
	hz = 31
	hA = 2
	hB = 7
	bR = Fn3509(m, b+48, 4, q9+ra+23, hx<<(uint(hy)%32)>>(uint(hz)%32)+int32(uint32(hx)>>(uint(hA)%32))&hB|(hw<<(uint(hy)%32)>>(uint(hz)%32)+int32(uint32(hw)>>(uint(hA)%32))&hB))
	a = m.M
	if bR != 0 {
		goto ee
	}
	aC = L
	cS = cL
	aD = E
	aE = u
	goto n
d9:
	qw = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	qx = *(*int32)(unsafe.Add(a, uint32(qw)+84))
	if -1 < qx {
		goto o
	}
	if -1 < he {
		goto o
	}
	qy = *(*int32)(unsafe.Add(a, uint32(aA)+84))
	if qy&1073741824 == 0 {
		goto o
	}
	qz = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+87)))
	if qz&64 == 0 {
		goto o
	}
	ey = *(*int32)(unsafe.Add(a, uint32(aA)+172))
	if ey == 0 {
		goto ef
	}
	hf = *(*int32)(unsafe.Add(a, uint32(ey)+8))
	if hf < 1 {
		ad = cJ
		goto f
	}
	ez = ey + 16
	hg = hf
eg:
	qA = *(*int32)(unsafe.Add(a, uint32(ez)))
	if qA == ac {
		goto ai
	}
	hh = hg + -1
	if hh == 0 {
		ad = cJ
		goto f
	}
	ez = ez + 4
	hg = hh
	goto eg
o:
	qC = m.Env.PyErr_GivenExceptionMatches(m, aA, ac)
	a = m.M
	eB = qC
	goto bL
ef:
	eA = aA
eh:
	if eA == 0 {
		goto ei
	}
	hi = *(*int32)(unsafe.Add(a, uint32(eA)+128))
	if hi != ac {
		eA = hi
		goto eh
	}
	goto ai
ei:
	qB = m.G15
	eB = base.B2i32(ac == qB)
	goto bL
ea:
	hm = m.Env.PyErr_Occurred(m)
	a = m.M
	if hm == 0 {
		goto ej
	}
	qF = m.G13
	qG = *(*int32)(unsafe.Add(a, uint32(qF)))
	qH = m.Env.PyErr_GivenExceptionMatches(m, hm, qG)
	a = m.M
	if qH == 0 {
		goto bI
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ej:
	hn = Fn3383(m, eC)
	a = m.M
	if hn == 0 {
		goto bI
	}
	aB = hn
	goto bN
bQ:
	if 1073741823 < eE {
		E = cN
		goto aj
	}
	ht = eE + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ht
	if ht != 0 {
		E = cN
		goto aj
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	E = cN
	goto aj
eb:
	qJ = m.G24
	if eD != qJ {
		goto ek
	}
	qK = m.G24
	qL = *(*int32)(unsafe.Add(a, uint32(qK)+44))
	qM = m.T0[qL].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	cM = qM
bR:
	if cM == 0 {
		hZ = z
		h0 = cL
		goto bH
	}
	qU = *(*int32)(unsafe.Add(a, uint32(z)))
	cN = cM
	eE = qU
	goto bQ
ec:
	hs = hr + 1
	*(*int32)(unsafe.Add(a, uint32(z))) = hs
	cN = z
	eE = hs
	goto bQ
ek:
	qN = m.G25
	if eD == qN {
		qO = m.G25
		qP = *(*int32)(unsafe.Add(a, uint32(qO)+44))
		qQ = m.T0[qP].(func(*base.Module, int32) int32)(m, z)
		a = m.M
		cM = qQ
		goto bR
	}
	qR = m.G1
	qS = *(*int32)(unsafe.Add(a, uint32(qR)+uint32(_consts[23])))
	qT = m.Env.PyObject_Format(m, z, qS)
	a = m.M
	cM = qT
	goto bR
ed:
	qW = m.G24
	if eF != qW {
		goto el
	}
	qX = m.G24
	qY = *(*int32)(unsafe.Add(a, uint32(qX)+44))
	qZ = m.T0[qY].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	cO = qZ
bS:
	if cO == 0 {
		hY = E
		goto bJ
	}
	L = cO
	goto bP
el:
	q0 = m.G25
	if eF == q0 {
		q1 = m.G25
		q2 = *(*int32)(unsafe.Add(a, uint32(q1)+44))
		q3 = m.T0[q2].(func(*base.Module, int32) int32)(m, r)
		a = m.M
		cO = q3
		goto bS
	}
	q4 = m.G1
	q5 = *(*int32)(unsafe.Add(a, uint32(q4)+uint32(_consts[23])))
	q6 = m.Env.PyObject_Format(m, r, q5)
	a = m.M
	cO = q6
	goto bS
ee:
	hC = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < hC {
		goto bT
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = hD
	if hD != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
bT:
	hE = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < hE {
		goto bU
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = hF
	if hF != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bR
	rb = m.G1
	rc = *(*int32)(unsafe.Add(a, uint32(rb)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
	bS = m.Env.PyObject_VectorcallMethod(m, rc, b+16, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bS
	hG = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < hG {
		goto bV
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = hH
	if hH != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
bV:
	hI = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < hI {
		goto bW
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = hJ
	if hJ != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
bW:
	if bS != 0 {
		goto em
	}
	hT = 0
	hU = cL
en:
	hV = 0
	aC = hT
	cS = hU
	aD = hV
	aE = hV
	goto n
em:
	hK = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < hK {
		goto bX
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = hL
	if hL != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	hM = m.Env.PyThreadState_Get(m)
	a = m.M
	cP = *(*int32)(unsafe.Add(a, uint32(b)+84))
	rd = *(*int32)(unsafe.Add(a, uint32(u)+20))
	bf = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if rd == bf {
		goto eo
	}
	re = m.Env.PyException_SetTraceback(m, u, bf)
	a = m.M
eo:
	cQ = *(*int32)(unsafe.Add(a, uint32(hM)+88))
	*(*int32)(unsafe.Add(a, uint32(hM)+88)) = u
	if cQ == 0 {
		goto ak
	}
	hN = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < hN {
		goto ak
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = hO
	if hO != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
ak:
	if cP == 0 {
		goto al
	}
	hP = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < hP {
		goto al
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = hQ
	if hQ != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
al:
	if bf == 0 {
		goto am
	}
	hR = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < hR {
		goto am
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = hS
	if hS != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
am:
	cR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cR
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cR
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cR
	hT = cR
	hU = 1042
	goto en
bK:
	eG = Fn3383(m, ex)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eG
	if eG != 0 {
		bW = eG
		goto dI
	}
	as = 0
	at = 1043
	goto c
d8:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bK
d6:
	eH = *(*int32)(unsafe.Add(a, uint32(N)+4))
	ie = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < ie {
		goto ep
	}
	*(*int32)(unsafe.Add(a, uint32(eH))) = ie + 1
ep:
	bU = *(*int32)(unsafe.Add(a, uint32(N)+20))
	if bU != 0 {
		goto eq
	}
	eI = 0
bY:
	bg = eI
	bh = eH
	eJ = N
	goto d7
eq:
	ig = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < ig {
		eI = bU
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = ig + 1
	eI = bU
	goto bY
dJ:
	bk = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(c)+8))
	iE = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < iE {
		goto er
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = iE + 1
er:
	iF = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < iF {
		goto es
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = iF + 1
es:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bl
	eK = 2
	eL = b + 48
	iG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < iG {
		aG = bl
		ae = bk
		cZ = eK
		c0 = eL
		goto T
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = iH
	if iH != 0 {
		aG = bl
		ae = bk
		cZ = eK
		c0 = eL
		goto T
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aG = bl
	ae = bk
	cZ = eK
	c0 = eL
	goto T
dK:
	iP = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < iP {
		goto bZ
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = iQ
	if iQ != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	au = cE
	av = r
	aw = gB
	goto dr
dM:
	iU = m.Env.PyErr_Occurred(m)
	a = m.M
	if iU == 0 {
		goto b0
	}
	rs = m.G13
	rt = *(*int32)(unsafe.Add(a, uint32(rs)))
	ru = m.Env.PyErr_GivenExceptionMatches(m, iU, rt)
	a = m.M
	if ru != 0 {
		goto et
	}
	iV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = iV
	bK = iV
	bL = 1047
	goto d
b0:
	eO = Fn3383(m, eN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eO
	if eO != 0 {
		af = eO
		goto dO
	}
	bK = 0
	bL = 1047
	goto d
et:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b0
dP:
	ry = m.Env.PyObject_GetAttr(m, l0, iW)
	a = m.M
	aH = ry
	goto dQ
dR:
	rz = *(*int32)(unsafe.Add(a, uint32(af)+4))
	rA = m.G27
	if rz == rA {
		goto eu
	}
	b0 = af
	bm = 0
	i2 = b + 52
	i3 = -2147483646
ev:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bm
	H = Fn3379(m, b0, i2, i3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = H
	if bm == 0 {
		goto an
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < i4 {
		goto an
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = i5
	if i5 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	i6 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < i6 {
		goto b1
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = i7
	if i7 != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	i8 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < i8 {
		goto b2
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = i9
	if i9 != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
b2:
	b1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b1
	if H == b1 {
		bK = b1
		bL = bZ
		goto d
	}
	ja = *(*int32)(unsafe.Add(a, uint32(H)+4))
	rB = m.G28
	if ja == rB {
		goto ew
	}
	rC = m.G29
	if ja != rC {
		goto ex
	}
ew:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = H
	jb = 0
	jc = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < jc {
		c5 = jb
		b2 = jb
		goto ao
	}
	jd = jc + 1
	*(*int32)(unsafe.Add(a, uint32(H))) = jd
	je = 0
	eQ = jd
	c3 = je
	c4 = je
ey:
	if 1073741823 < eQ {
		c5 = c3
		b2 = c4
		goto ao
	}
	jg = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = jg
	if jg != 0 {
		c5 = c3
		b2 = c4
		goto ao
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	c5 = c3
	b2 = c4
ao:
	b3 = b + 52
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b4
	s = b4
	t = b4
	aI = b4
	ag = b4
	d = eM
	aJ = c5
ez:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if b2 != 0 {
		goto eA
	}
	rF = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	rG = m.G28
	jh = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	if rF != rG {
		goto eB
	}
	if jh <= aJ {
		goto p
	}
	rH = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	eR = *(*int32)(unsafe.Add(a, uint32(rH+aJ<<2)))
	ji = *(*int32)(unsafe.Add(a, uint32(eR)))
	if ji < 1073741824 {
		jk = ji
		eT = eR
		goto b3
	}
	c6 = eR
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c6
	h = c6
	js = aJ + 1
eC:
	if aI == 0 {
		goto ap
	}
	jt = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < jt {
		goto ap
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = ju
	if ju != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
ap:
	eV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = eV
	jv = m.Env.PyObject_Size(m, h)
	a = m.M
	if jv == -1 {
		fP = eV
		goto aq
	}
	c7 = m.Env.PyLong_FromSsize_t(m, jv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c7
	if c7 == 0 {
		fP = eV
		goto aq
	}
	rL = *(*int32)(unsafe.Add(a, uint32(c7)+4))
	rM = m.G24
	if rL == rM {
		e = c7
		goto eD
	}
	jw = 0
	rN = Fn3554(m, b+92)
	a = m.M
	if rN < jw {
		fP = jw
		goto aq
	}
	rO = *(*int32)(unsafe.Add(a, uint32(b)+92))
	e = rO
eD:
	if ag == 0 {
		goto ar
	}
	jx = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < jx {
		goto ar
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = jy
	if jy != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	rP = m.G1
	jz = *(*int32)(unsafe.Add(a, uint32(rP)+uint32(_consts[15])))
	if e == jz {
		goto b5
	}
	jA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	rQ = m.G24
	if jA != rQ {
		goto eE
	}
	rR = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if rR&-6 != 8 {
		goto eF
	}
	rS = *(*int32)(unsafe.Add(a, uint32(e)+12))
	eW = base.B2i32(rS != 1)
b6:
	if eW == 0 {
		goto b5
	}
eF:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	jD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < jD {
		goto eG
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = jD + 1
eG:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	jE = m.G1
	rV = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[16])))
	eX = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[25])))
	rW = *(*int32)(unsafe.Add(a, uint32(eX)+12))
	b5 = m.Env.X_PyDict_GetItem_KnownHash(m, rV, eX, rW)
	a = m.M
	if b5 == 0 {
		goto eH
	}
	jF = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < jF {
		goto eI
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = jF + 1
eI:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b5
	cj = b5
eJ:
	s4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s5 = m.G27
	if s4 == s5 {
		goto eK
	}
	aS = c
	an = 0
	dA = -2147483647
	dB = b3
as:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cj
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = an
	ck = Fn3379(m, aS, dB, dA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ck
	if an == 0 {
		goto at
	}
	lW = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < lW {
		goto at
	}
	lX = lW + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = lX
	if lX != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	lY = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < lY {
		goto b7
	}
	lZ = lY + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = lZ
	if lZ != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	l3 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < l3 {
		goto b8
	}
	l4 = l3 + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = l4
	if l4 != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
b8:
	dC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dC
	if ck == dC {
		o2 = dC
		goto b9
	}
	l5 = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < l5 {
		goto ca
	}
	l6 = l5 + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = l6
	if l6 != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	l7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < l7 {
		goto eL
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = l7 + 1
eL:
	l8 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	s6 = m.G28
	if l8 == s6 {
		goto eM
	}
	s7 = m.G29
	if l8 != s7 {
		goto eN
	}
eM:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = h
	l9 = 0
	ma = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ma {
		fp = l9
		dD = l9
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ma + 1
	mb = 0
	fp = mb
	dD = mb
cb:
	S = s
	T = t
	U = fp
	V = d
	v = S
	w = T
	I = U
	g = V
q:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if dD != 0 {
		goto eO
	}
	s9 = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	ta = m.G28
	md = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	if s9 != ta {
		goto eP
	}
	if md <= I {
		goto r
	}
	tb = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	fq = *(*int32)(unsafe.Add(a, uint32(tb+I<<2)))
	me = *(*int32)(unsafe.Add(a, uint32(fq)))
	if me < 1073741824 {
		mg = me
		fs = fq
		goto cc
	}
	dE = fq
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dE
	aU = dE
	co = I + 1
eQ:
	if v == 0 {
		goto au
	}
	mF = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < mF {
		goto au
	}
	mG = mF + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = mG
	if mG != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	mH = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < mH {
		goto eR
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = mH + 1
eR:
	if w == 0 {
		goto av
	}
	mI = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < mI {
		goto av
	}
	mJ = mI + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = mJ
	if mJ != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
av:
	mK = *(*int32)(unsafe.Add(a, uint32(g)+4))
	tm = m.G24
	tn = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(tn)+uint32(_consts[15])))
	if mK != tm {
		goto eS
	}
	fy = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if fy&1 == 0 {
		goto eT
	}
	mL = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < mL {
		goto eU
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = mL + 1
eU:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cp
eV:
	mQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < mQ {
		goto ce
	}
	mR = mQ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = mR
	if mR != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ce:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	dH = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	tx = *(*int32)(unsafe.Add(a, uint32(dH)+92))
	fz = tx
eW:
	aV = *(*int32)(unsafe.Add(a, uint32(fz)))
	if aV == 0 {
		goto eX
	}
	ty = m.G5
	if aV != ty {
		goto eY
	}
eX:
	mS = *(*int32)(unsafe.Add(a, uint32(fz)+4))
	if mS != 0 {
		fz = mS
		goto eW
	}
	fA = 0
	bC = fA
	W = fA
	X = fA
eZ:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	mV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < mV {
		goto e0
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = mV + 1
e0:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	tA = *(*int32)(unsafe.Add(a, uint32(f)+4))
	tB = m.G27
	if tA == tB {
		goto e1
	}
	aW = f
	aq = 0
	dI = -2147483647
	dJ = b3
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aq
	cr = Fn3379(m, aW, dJ, dI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cr
	if aq == 0 {
		goto ax
	}
	m0 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < m0 {
		goto ax
	}
	m1 = m0 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = m1
	if m1 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	m2 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < m2 {
		goto cf
	}
	m3 = m2 + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = m3
	if m3 != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
cf:
	m4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = m4
	if cr == m4 {
		goto e2
	}
	m5 = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < m5 {
		goto cg
	}
	m6 = m5 + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = m6
	if m6 != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
cg:
	m7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = m7
	if W == m7 {
		goto ay
	}
	m8 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < m8 {
		goto ay
	}
	m9 = m8 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = m9
	if m9 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ay:
	if bC == 0 {
		goto az
	}
	na = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < na {
		goto az
	}
	nb = na + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = nb
	if nb != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
az:
	if X == 0 {
		S = aU
		T = g
		U = co
		V = cq
		v = S
		w = T
		I = U
		g = V
		goto q
	}
	nc = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < nc {
		S = aU
		T = g
		U = co
		V = cq
		v = S
		w = T
		I = U
		g = V
		goto q
	}
	nd = nc + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = nd
	if nd != 0 {
		S = aU
		T = g
		U = co
		V = cq
		v = S
		w = T
		I = U
		g = V
		goto q
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	S = aU
	T = g
	U = co
	V = cq
	v = S
	w = T
	I = U
	g = V
	goto q
eu:
	c1 = *(*int32)(unsafe.Add(a, uint32(af)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(af)+8))
	iY = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < iY {
		goto e3
	}
	*(*int32)(unsafe.Add(a, uint32(c1))) = iY + 1
e3:
	iZ = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < iZ {
		goto e4
	}
	*(*int32)(unsafe.Add(a, uint32(c2))) = iZ + 1
e4:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c2
	i0 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < i0 {
		goto ch
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = i1
	if i1 != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ch:
	b0 = c2
	bm = c1
	i2 = b + 48
	i3 = 3
	goto ev
ex:
	eP = m.Env.PyObject_GetIter(m, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eP
	if eP == 0 {
		bK = b1
		bL = bZ
		goto d
	}
	rD = *(*int32)(unsafe.Add(a, uint32(eP)+4))
	jf = *(*int32)(unsafe.Add(a, uint32(rD)+112))
	if jf == 0 {
		bK = b1
		bL = bZ
		goto d
	}
	rE = *(*int32)(unsafe.Add(a, uint32(H)))
	eQ = rE
	c3 = -1
	c4 = jf
	goto ey
aq:
	j = s
	k = t
	i = fP
	l = 1048
	n = c
	o = d
	p = h
	q = ag
	goto a
b9:
	j = s
	k = t
	i = o2
	l = 1050
	n = c
	o = d
	p = h
	q = e
	goto a
ci:
	j = s
	k = t
	i = d
	l = 1051
	n = c
	o = d
	p = h
	q = e
	goto a
cj:
	j = aU
	k = g
	i = o0
	l = o1
	n = c
	o = d
	p = h
	q = e
	goto a
g:
	oT = *(*int32)(unsafe.Add(a, uint32(dH)+92))
	d1 = *(*int32)(unsafe.Add(a, uint32(oT)))
	*(*int32)(unsafe.Add(a, uint32(oT))) = bC
	if d1 == 0 {
		goto aA
	}
	oU = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < oU {
		goto aA
	}
	oV = oU + -1
	*(*int32)(unsafe.Add(a, uint32(d1))) = oV
	if oV != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, d1)
	a = m.M
aA:
	if W == 0 {
		goto aB
	}
	oW = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < oW {
		goto aB
	}
	oX = oW + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = oX
	if oX != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aB:
	if X == 0 {
		goto aC
	}
	oY = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < oY {
		goto aC
	}
	oZ = oY + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = oZ
	if oZ != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aC:
	o0 = cq
	o1 = cz
	goto cj
s:
	cx = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a4
	dW = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if dW == a4 {
		goto aD
	}
	oo = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < oo {
		goto aD
	}
	op = oo + -1
	*(*int32)(unsafe.Add(a, uint32(dW))) = op
	if op != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, dW)
	a = m.M
aD:
	oq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = oq
	if a2 == oq {
		goto aE
	}
	or = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < or {
		goto aE
	}
	os = or + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = os
	if os != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
aE:
	if a1 == 0 {
		goto aF
	}
	ot = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < ot {
		goto aF
	}
	ou = ot + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = ou
	if ou != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
aF:
	if a3 == 0 {
		goto aG
	}
	ov = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < ov {
		goto aG
	}
	ow = ov + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = ow
	if ow != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
aG:
	ox = *(*int32)(unsafe.Add(a, uint32(cx)+92))
	Z = *(*int32)(unsafe.Add(a, uint32(ox)))
	uL = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(ox))) = uL
	if Z == 0 {
		goto e5
	}
	uM = m.G5
	if Z != uM {
		goto e6
	}
e5:
	oy = 0
	if Z == oy {
		goto aH
	}
	oz = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < oz {
		goto aH
	}
	oA = oz + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = oA
	if oA != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aH:
	oD = 0
	bG = oD
	fO = oy
	bH = oD
e7:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fO
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bH
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bG
	Fn3371(m, cx, b+24, b+28, b+32)
	a = m.M
	oE = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < oE {
		goto ck
	}
	oF = oE + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = oF
	if oF != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ck:
	oG = *(*int32)(unsafe.Add(a, uint32(cx)+92))
	dX = *(*int32)(unsafe.Add(a, uint32(oG)))
	*(*int32)(unsafe.Add(a, uint32(oG))) = fO
	if dX == 0 {
		goto aI
	}
	oH = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < oH {
		goto aI
	}
	oI = oH + -1
	*(*int32)(unsafe.Add(a, uint32(dX))) = oI
	if oI != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, dX)
	a = m.M
aI:
	if bH == 0 {
		goto aJ
	}
	oJ = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < oJ {
		goto aJ
	}
	oK = oJ + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = oK
	if oK != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
aJ:
	if bG == 0 {
		goto aK
	}
	oL = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < oL {
		goto aK
	}
	oM = oL + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = oM
	if oM != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
aK:
	bI = *(*int32)(unsafe.Add(a, uint32(b)+32))
	dY = *(*int32)(unsafe.Add(a, uint32(b)+24))
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if dZ == 0 {
		goto cl
	}
	uN = *(*int32)(unsafe.Add(a, uint32(dZ)+20))
	if uN == bI {
		goto cl
	}
	uO = m.Env.PyException_SetTraceback(m, dZ, bI)
	a = m.M
cl:
	d0 = *(*int32)(unsafe.Add(a, uint32(cx)+88))
	*(*int32)(unsafe.Add(a, uint32(cx)+88)) = dZ
	if d0 == 0 {
		goto aL
	}
	oN = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < oN {
		goto aL
	}
	oO = oN + -1
	*(*int32)(unsafe.Add(a, uint32(d0))) = oO
	if oO != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, d0)
	a = m.M
aL:
	if dY == 0 {
		goto aM
	}
	oP = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < oP {
		goto aM
	}
	oQ = oP + -1
	*(*int32)(unsafe.Add(a, uint32(dY))) = oQ
	if oQ != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, dY)
	a = m.M
aM:
	if bI == 0 {
		goto aN
	}
	oR = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < oR {
		goto aN
	}
	oS = oR + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = oS
	if oS != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
aN:
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bJ
	cz = dV
	goto g
cm:
	a1 = ol
	dV = om
	a2 = 0
	a3 = on
	goto s
cn:
	ol = 0
	om = 1055
	on = x
	goto cm
e8:
	a1 = 0
	dV = dN
	a2 = ok
	a3 = x
	goto s
p:
	jm = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < jm {
		goto co
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = jn
	if jn != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
co:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	jo = m.G5
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	if 1073741823 < jp {
		jr = jo
		goto e9
	}
	jq = m.G5
	*(*int32)(unsafe.Add(a, uint32(jq))) = jp + 1
	jr = jq
e9:
	fS = s
	fT = jr
	fU = t
	fV = c
	fW = d
	fX = aI
	fY = ag
	goto de
eA:
	eU = m.T0[b2].(func(*base.Module, int32) int32)(m, ah)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = eU
	if eU != 0 {
		h = eU
		js = aJ
		goto eC
	}
	jl = m.Env.PyErr_Occurred(m)
	a = m.M
	if jl == 0 {
		goto p
	}
	rI = m.G18
	rJ = *(*int32)(unsafe.Add(a, uint32(rI)))
	rK = Fn3408(m, jl, rJ)
	a = m.M
	if rK != 0 {
		goto fa
	}
	j = s
	k = t
	i = 0
	l = bZ
	n = c
	o = d
	p = aI
	q = ag
	goto a
b3:
	*(*int32)(unsafe.Add(a, uint32(eT))) = jk + 1
	c6 = eT
	goto b4
eB:
	if jh <= aJ {
		goto p
	}
	eS = *(*int32)(unsafe.Add(a, uint32(ah+aJ<<2+16)))
	jj = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < jj {
		c6 = eS
		goto b4
	}
	jk = jj
	eT = eS
	goto b3
fa:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
cp:
	goto e8
h:
	*(*int32)(unsafe.Add(a, uint32(cw))) = 0
	uo = m.G5
	if d == uo {
		goto fb
	}
	up = m.G5
	if e == up {
		goto aO
	}
	n3 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(n3) {
		goto fc
	}
	uq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	n4 = uq * (1 - n3&3)
	if n4 != 0 {
		goto fd
	}
	n5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < n5 {
		C = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = n5 + 1
	C = e
b:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	if C != 0 {
		goto fe
	}
	j = aZ
	k = a0
	i = 0
	l = 1065
	n = c
	o = d
	p = h
	q = e
	goto a
cq:
	m.Env.X_Py_Dealloc(m, n2)
	a = m.M
	aZ = nZ
	cw = n0
	a0 = n1
	goto h
b5:
	c8 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	r0 = *(*int32)(unsafe.Add(a, uint32(c8)+92))
	eZ = r0
ff:
	aK = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if aK == 0 {
		goto fg
	}
	r1 = m.G5
	if aK != r1 {
		goto fh
	}
fg:
	jI = *(*int32)(unsafe.Add(a, uint32(eZ)+4))
	if jI != 0 {
		eZ = jI
		goto ff
	}
	e0 = 0
	bn = e0
	O = e0
	P = e0
fi:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	jL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < jL {
		goto fj
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = jL + 1
fj:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	e2 = 0
	b6 = Fn3380(m, h, e2, e2)
	a = m.M
	if b6 == e2 {
		goto fk
	}
	r3 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	r4 = m.G27
	if r3 == r4 {
		goto fl
	}
	r5 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	r6 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aL = r5
	ai = r6
	c9 = -2147483647
	da = b3
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b6
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ai
	b7 = Fn3379(m, aL, da, c9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b7
	if ai == 0 {
		goto aQ
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < jQ {
		goto aQ
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = jR
	if jR != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	jS = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < jS {
		goto cr
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = jT
	if jT != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	jU = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < jU {
		goto cs
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = jV
	if jV != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
cs:
	jW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = jW
	if b7 == jW {
		goto i
	}
	jX = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < jX {
		goto ct
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = jY
	if jY != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
ct:
	jZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = jZ
	if O == jZ {
		goto aR
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < j0 {
		goto aR
	}
	j1 = j0 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = j1
	if j1 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aR:
	if bn == 0 {
		goto aS
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < j2 {
		goto aS
	}
	j3 = j2 + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = j3
	if j3 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
aS:
	if P == 0 {
		goto aT
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < j4 {
		goto aT
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = j5
	if j5 != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	j6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < j6 {
		goto fm
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = j6 + 1
fm:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c
	j7 = m.G1
	r7 = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[16])))
	e5 = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[17])))
	r8 = *(*int32)(unsafe.Add(a, uint32(e5)+12))
	b8 = m.Env.X_PyDict_GetItem_KnownHash(m, r7, e5, r8)
	a = m.M
	if b8 == 0 {
		goto fn
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < j8 {
		goto fo
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = j8 + 1
fo:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b8
	ch = b8
fp:
	s2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s3 = m.G27
	if s2 == s3 {
		goto fq
	}
	aR = c
	am = 0
	dy = -2147483647
	dz = b3
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ch
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = am
	ci = Fn3379(m, aR, dz, dy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ci
	if am == 0 {
		goto aV
	}
	lI = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < lI {
		goto aV
	}
	lJ = lI + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = lJ
	if lJ != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	lK = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < lK {
		goto cu
	}
	lL = lK + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = lL
	if lL != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	lM = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < lM {
		goto cv
	}
	lN = lM + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = lN
	if lN != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
cv:
	lO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = lO
	if ci != 0 {
		goto fr
	}
	j = s
	k = t
	i = lO
	l = 1064
	n = c
	o = d
	p = h
	q = e
	goto a
eE:
	rT = m.G25
	if jA == rT {
		uU = *(*float64)(unsafe.Add(a, uint32(e)+8))
		eW = base.F64_ne(uU, float64(1))
		goto b6
	}
	jB = 0
	rU = m.Env.PyObject_RichCompare(m, e, jz, int32(3))
	a = m.M
	jC = Fn3472(m, rU)
	a = m.M
	if jB <= jC {
		eW = jC
		goto b6
	}
	j = s
	k = t
	i = jB
	l = 1049
	n = c
	o = d
	p = h
	q = e
	goto a
eH:
	jG = m.Env.PyErr_Occurred(m)
	a = m.M
	if jG == 0 {
		goto cw
	}
	rX = m.G13
	rY = *(*int32)(unsafe.Add(a, uint32(rX)))
	rZ = m.Env.PyErr_GivenExceptionMatches(m, jG, rY)
	a = m.M
	if rZ != 0 {
		goto fs
	}
	jH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = jH
	o2 = jH
	goto b9
cw:
	eY = Fn3383(m, eX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eY
	if eY != 0 {
		cj = eY
		goto eJ
	}
	j = s
	k = t
	i = 0
	l = 1050
	n = c
	o = d
	p = h
	q = e
	goto a
fs:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cw
fh:
	jJ = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < jJ {
		goto ft
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = jJ + 1
ft:
	e1 = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	jK = *(*int32)(unsafe.Add(a, uint32(e1)))
	if 1073741823 < jK {
		goto fu
	}
	*(*int32)(unsafe.Add(a, uint32(e1))) = jK + 1
fu:
	r2 = m.Env.PyException_GetTraceback(m, aK)
	a = m.M
	bn = aK
	O = e1
	P = r2
	goto fi
j:
	lx = *(*int32)(unsafe.Add(a, uint32(c8)+92))
	dx = *(*int32)(unsafe.Add(a, uint32(lx)))
	*(*int32)(unsafe.Add(a, uint32(lx))) = bn
	if dx == 0 {
		goto aW
	}
	ly = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < ly {
		goto aW
	}
	lz = ly + -1
	*(*int32)(unsafe.Add(a, uint32(dx))) = lz
	if lz != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, dx)
	a = m.M
aW:
	if O == 0 {
		goto aX
	}
	lA = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < lA {
		goto aX
	}
	lB = lA + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = lB
	if lB != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aX:
	cg = 0
	if P == cg {
		j = s
		k = t
		i = cg
		l = al
		n = c
		o = d
		p = h
		q = e
		goto a
	}
	lC = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < lC {
		j = s
		k = t
		i = cg
		l = al
		n = c
		o = d
		p = h
		q = e
		goto a
	}
	lD = lC + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = lD
	if lD != 0 {
		j = s
		k = t
		i = cg
		l = al
		n = c
		o = d
		p = h
		q = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	j = s
	k = t
	i = cg
	l = al
	n = c
	o = d
	p = h
	q = e
	goto a
t:
	ce = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aQ
	dr = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if dr == aQ {
		goto aY
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < k3 {
		goto aY
	}
	k4 = k3 + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = k4
	if k4 != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
aY:
	k5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k5
	if aP == k5 {
		goto aZ
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < k6 {
		goto aZ
	}
	k7 = k6 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = k7
	if k7 != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
aZ:
	if aO == 0 {
		goto a0
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < k8 {
		goto a0
	}
	k9 = k8 + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = k9
	if k9 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
a0:
	ds = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ds == 0 {
		goto a1
	}
	la = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < la {
		goto a1
	}
	lb = la + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = lb
	if lb != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
a1:
	lc = *(*int32)(unsafe.Add(a, uint32(ce)+92))
	R = *(*int32)(unsafe.Add(a, uint32(lc)))
	sY = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(lc))) = sY
	fg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fg
	if R == fg {
		goto fv
	}
	sZ = m.G5
	if R != sZ {
		goto fw
	}
fv:
	if R == 0 {
		goto a2
	}
	ld = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ld {
		goto a2
	}
	le = ld + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = le
	if le != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
a2:
	lh = 0
	br = lh
	bs = lh
	fj = fg
fx:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = fj
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = br
	Fn3371(m, ce, b+44, b+40, b+36)
	a = m.M
	li = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < li {
		goto cx
	}
	lj = li + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = lj
	if lj != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
cx:
	lk = *(*int32)(unsafe.Add(a, uint32(ce)+92))
	dt = *(*int32)(unsafe.Add(a, uint32(lk)))
	*(*int32)(unsafe.Add(a, uint32(lk))) = fj
	if dt == 0 {
		goto a3
	}
	ll = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < ll {
		goto a3
	}
	lm = ll + -1
	*(*int32)(unsafe.Add(a, uint32(dt))) = lm
	if lm != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, dt)
	a = m.M
a3:
	if bs == 0 {
		goto a4
	}
	ln = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < ln {
		goto a4
	}
	lo = ln + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = lo
	if lo != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
a4:
	if br == 0 {
		goto a5
	}
	lp = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < lp {
		goto a5
	}
	lq = lp + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = lq
	if lq != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
a5:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+36))
	du = *(*int32)(unsafe.Add(a, uint32(b)+44))
	dv = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if dv == 0 {
		goto cy
	}
	s0 = *(*int32)(unsafe.Add(a, uint32(dv)+20))
	if s0 == bt {
		goto cy
	}
	s1 = m.Env.PyException_SetTraceback(m, dv, bt)
	a = m.M
cy:
	dw = *(*int32)(unsafe.Add(a, uint32(ce)+88))
	*(*int32)(unsafe.Add(a, uint32(ce)+88)) = dv
	if dw == 0 {
		goto a6
	}
	lr = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < lr {
		goto a6
	}
	ls = lr + -1
	*(*int32)(unsafe.Add(a, uint32(dw))) = ls
	if ls != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, dw)
	a = m.M
a6:
	if du == 0 {
		goto a7
	}
	lt = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < lt {
		goto a7
	}
	lu = lt + -1
	*(*int32)(unsafe.Add(a, uint32(du))) = lu
	if lu != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, du)
	a = m.M
a7:
	if bt == 0 {
		goto a8
	}
	lv = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < lv {
		goto a8
	}
	lw = lv + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = lw
	if lw != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
a8:
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bu
	al = dq
	goto j
u:
	aO = do
	dq = dp
	aP = 0
	goto t
cz:
	do = 0
	dp = 1062
	goto u
a9:
	kD = m.G1
	sQ = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = sQ
	sR = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = sR
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = F
	kE = *(*int32)(unsafe.Add(a, uint32(F)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Q
	sS = *(*int32)(unsafe.Add(a, uint32(F)+8))
	sT = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	kF = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	kG = 25
	kH = 31
	kI = 2
	kJ = 7
	cb = Fn3509(m, b+48, 4, sS+sT+23, kF<<(uint(kG)%32)>>(uint(kH)%32)+int32(uint32(kF)>>(uint(kI)%32))&kJ|(kE<<(uint(kG)%32)>>(uint(kH)%32)+int32(uint32(kE)>>(uint(kI)%32))&kJ))
	a = m.M
	if cb == 0 {
		aO = Q
		dq = ca
		aP = F
		goto t
	}
	kK = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < kK {
		goto cA
	}
	kL = kK + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = kL
	if kL != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
cA:
	kM = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < kM {
		goto cB
	}
	kN = kM + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = kN
	if kN != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cc
	sU = m.G1
	sV = *(*int32)(unsafe.Add(a, uint32(sU)+uint32(_consts[24])))
	kO = 0
	cd = m.Env.PyObject_VectorcallMethod(m, sV, b+16, int32(-2147483646), kO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cd
	if cc == kO {
		goto ba
	}
	kP = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < kP {
		goto ba
	}
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = kQ
	if kQ != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	kR = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < kR {
		goto cC
	}
	kS = kR + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = kS
	if kS != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
cC:
	if cd != 0 {
		goto fy
	}
	do = 0
	dp = ca
	goto u
fn:
	kB = m.Env.PyErr_Occurred(m)
	a = m.M
	if kB == 0 {
		goto cD
	}
	sN = m.G13
	sO = *(*int32)(unsafe.Add(a, uint32(sN)))
	sP = m.Env.PyErr_GivenExceptionMatches(m, kB, sO)
	a = m.M
	if sP != 0 {
		goto fz
	}
	kC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = kC
	j = s
	k = t
	i = kC
	l = 1064
	n = c
	o = d
	p = h
	q = e
	goto a
i:
	kb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = kb
	dc = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if dc == kb {
		goto bb
	}
	kc = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < kc {
		goto bb
	}
	kd = kc + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = kd
	if kd != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
bb:
	e6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e6
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e6
	dd = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if dd == e6 {
		goto bc
	}
	ke = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < ke {
		goto bc
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(dd))) = kf
	if kf != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, dd)
	a = m.M
bc:
	kg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = kg
	de = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if de == kg {
		goto bd
	}
	kh = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < kh {
		goto bd
	}
	ki = kh + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = ki
	if ki != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
bd:
	kj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = kj
	kk = *(*int32)(unsafe.Add(a, uint32(c8)+88))
	r9 = m.G56
	df = 1060
	if kk == kj {
		al = df
		goto j
	}
	aM = *(*int32)(unsafe.Add(a, uint32(kk)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(r9)))
	if aM == aj {
		goto be
	}
	sa = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	kl = *(*int32)(unsafe.Add(a, uint32(sa)+84))
	if kl&67108864 == 0 {
		goto fA
	}
	sb = Fn3384(m, aM, aj)
	a = m.M
	fa = sb
cE:
	if fa == 0 {
		al = df
		goto j
	}
be:
	kq = m.G1
	Fn3370(m, kq+25507, 1060, kq+3301)
	a = m.M
	Fn3371(m, c8, b+92, b+88, b+72)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(b)+88))
	dg = *(*int32)(unsafe.Add(a, uint32(ak)))
	if dg < 1073741824 {
		goto fB
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ak
cF:
	kr = m.G1
	sj = *(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[16])))
	fb = *(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[20])))
	sk = *(*int32)(unsafe.Add(a, uint32(fb)+12))
	b9 = m.Env.X_PyDict_GetItem_KnownHash(m, sj, fb, sk)
	a = m.M
	if b9 == 0 {
		goto fC
	}
	ks = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < ks {
		aN = b9
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = ks + 1
	aN = b9
cG:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	ca = 1062
	A = Fn3379(m, aN, b+52, -2147483647)
	a = m.M
	if A != 0 {
		goto fD
	}
	aO = 0
	dq = ca
	aP = aN
	goto t
fk:
	db = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if db == 0 {
		goto i
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < j9 {
		goto i
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(db))) = ka
	if ka != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
	goto i
fl:
	bo = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(f)+8))
	jM = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < jM {
		goto fE
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = jM + 1
fE:
	jN = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < jN {
		goto fF
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = jN + 1
fF:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bp
	e3 = 2
	e4 = b + 48
	jO = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < jO {
		aL = bp
		ai = bo
		c9 = e3
		da = e4
		goto aP
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = jP
	if jP != 0 {
		aL = bp
		ai = bo
		c9 = e3
		da = e4
		goto aP
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	aL = bp
	ai = bo
	c9 = e3
	da = e4
	goto aP
fA:
	sc = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	sd = *(*int32)(unsafe.Add(a, uint32(sc)+84))
	if -1 < sd {
		goto v
	}
	if -1 < kl {
		goto v
	}
	se = *(*int32)(unsafe.Add(a, uint32(aM)+84))
	if se&1073741824 == 0 {
		goto v
	}
	sf = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+87)))
	if sf&64 == 0 {
		goto v
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(aM)+172))
	if e7 == 0 {
		goto fG
	}
	km = *(*int32)(unsafe.Add(a, uint32(e7)+8))
	if km < 1 {
		al = df
		goto j
	}
	e8 = e7 + 16
	kn = km
fH:
	sg = *(*int32)(unsafe.Add(a, uint32(e8)))
	if sg == aj {
		goto be
	}
	ko = kn + -1
	if ko == 0 {
		al = df
		goto j
	}
	e8 = e8 + 4
	kn = ko
	goto fH
v:
	si = m.Env.PyErr_GivenExceptionMatches(m, aM, aj)
	a = m.M
	fa = si
	goto cE
fG:
	e9 = aM
fI:
	if e9 == 0 {
		goto fJ
	}
	kp = *(*int32)(unsafe.Add(a, uint32(e9)+128))
	if kp != aj {
		e9 = kp
		goto fI
	}
	goto be
fJ:
	sh = m.G15
	fa = base.B2i32(aj == sh)
	goto cE
fB:
	*(*int32)(unsafe.Add(a, uint32(ak))) = dg + 1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ak
	if dg == 1073741823 {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = dg + 2
	goto cF
fC:
	kt = m.Env.PyErr_Occurred(m)
	a = m.M
	if kt == 0 {
		goto fK
	}
	sl = m.G13
	sm = *(*int32)(unsafe.Add(a, uint32(sl)))
	sn = m.Env.PyErr_GivenExceptionMatches(m, kt, sm)
	a = m.M
	if sn == 0 {
		goto cz
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fK:
	ku = Fn3383(m, fb)
	a = m.M
	if ku == 0 {
		goto cz
	}
	aN = ku
	goto cG
fD:
	kv = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < kv {
		goto cH
	}
	kw = kv + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = kw
	if kw != 0 {
		goto cH
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
cH:
	fc = *(*int32)(unsafe.Add(a, uint32(A)+4))
	so = m.G26
	if fc != so {
		goto fL
	}
	kx = *(*int32)(unsafe.Add(a, uint32(A)))
	if kx <= 1073741823 {
		goto fM
	}
	F = A
bf:
	fe = *(*int32)(unsafe.Add(a, uint32(d)+4))
	sB = m.G26
	if fe != sB {
		goto fN
	}
	kA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < kA {
		Q = d
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = kA + 1
	Q = d
	goto a9
cI:
	if 1073741823 < fd {
		F = di
		goto bf
	}
	kz = fd + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = kz
	if kz != 0 {
		F = di
		goto bf
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	F = di
	goto bf
fL:
	sp = m.G24
	if fc != sp {
		goto fO
	}
	sq = m.G24
	sr = *(*int32)(unsafe.Add(a, uint32(sq)+44))
	ss = m.T0[sr].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	dh = ss
cJ:
	if dh == 0 {
		do = A
		dp = ca
		goto u
	}
	sA = *(*int32)(unsafe.Add(a, uint32(A)))
	di = dh
	fd = sA
	goto cI
fM:
	ky = kx + 1
	*(*int32)(unsafe.Add(a, uint32(A))) = ky
	di = A
	fd = ky
	goto cI
fO:
	st = m.G25
	if fc == st {
		su = m.G25
		sv = *(*int32)(unsafe.Add(a, uint32(su)+44))
		sw = m.T0[sv].(func(*base.Module, int32) int32)(m, A)
		a = m.M
		dh = sw
		goto cJ
	}
	sx = m.G1
	sy = *(*int32)(unsafe.Add(a, uint32(sx)+uint32(_consts[23])))
	sz = m.Env.PyObject_Format(m, A, sy)
	a = m.M
	dh = sz
	goto cJ
fN:
	sC = m.G24
	if fe != sC {
		goto fP
	}
	sD = m.G24
	sE = *(*int32)(unsafe.Add(a, uint32(sD)+44))
	sF = m.T0[sE].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	dj = sF
cK:
	if dj != 0 {
		Q = dj
		goto a9
	}
	aO = 0
	dq = ca
	aP = F
	goto t
fP:
	sG = m.G25
	if fe == sG {
		sH = m.G25
		sI = *(*int32)(unsafe.Add(a, uint32(sH)+44))
		sJ = m.T0[sI].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		dj = sJ
		goto cK
	}
	sK = m.G1
	sL = *(*int32)(unsafe.Add(a, uint32(sK)+uint32(_consts[23])))
	sM = m.Env.PyObject_Format(m, d, sL)
	a = m.M
	dj = sM
	goto cK
cD:
	ff = Fn3383(m, e5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ff
	if ff != 0 {
		ch = ff
		goto fp
	}
	j = s
	k = t
	i = 0
	l = 1064
	n = c
	o = d
	p = h
	q = e
	goto a
fz:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cD
fy:
	kT = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < kT {
		goto cL
	}
	kU = kT + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = kU
	if kU != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
cL:
	kV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = kV
	kW = m.Env.PyThreadState_Get(m)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(b)+72))
	dk = *(*int32)(unsafe.Add(a, uint32(b)+92))
	dl = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if dl == kV {
		goto cM
	}
	sW = *(*int32)(unsafe.Add(a, uint32(dl)+20))
	if sW == bq {
		goto cM
	}
	sX = m.Env.PyException_SetTraceback(m, dl, bq)
	a = m.M
cM:
	dm = *(*int32)(unsafe.Add(a, uint32(kW)+88))
	*(*int32)(unsafe.Add(a, uint32(kW)+88)) = dl
	if dm == 0 {
		goto bg
	}
	kX = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < kX {
		goto bg
	}
	kY = kX + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = kY
	if kY != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
bg:
	if dk == 0 {
		goto bh
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < kZ {
		goto bh
	}
	k0 = kZ + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = k0
	if k0 != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
bh:
	if bq == 0 {
		goto bi
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < k1 {
		goto bi
	}
	k2 = k1 + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = k2
	if k2 != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
bi:
	dn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dn
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dn
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dn
	do = dn
	dp = 1063
	goto u
fw:
	fh = *(*int32)(unsafe.Add(a, uint32(R)+4))
	lf = *(*int32)(unsafe.Add(a, uint32(fh)))
	if 1073741823 < lf {
		goto fQ
	}
	*(*int32)(unsafe.Add(a, uint32(fh))) = lf + 1
fQ:
	cf = *(*int32)(unsafe.Add(a, uint32(R)+20))
	if cf != 0 {
		goto fR
	}
	fi = 0
cN:
	br = fi
	bs = fh
	fj = R
	goto fx
fR:
	lg = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < lg {
		fi = cf
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = lg + 1
	fi = cf
	goto cN
fq:
	bv = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	lE = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < lE {
		goto fS
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = lE + 1
fS:
	lF = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < lF {
		goto fT
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = lF + 1
fT:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bw
	fk = 2
	fl = b + 48
	lG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < lG {
		aR = bw
		am = bv
		dy = fk
		dz = fl
		goto aU
	}
	lH = lG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = lH
	if lH != 0 {
		aR = bw
		am = bv
		dy = fk
		dz = fl
		goto aU
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aR = bw
	am = bv
	dy = fk
	dz = fl
	goto aU
fr:
	lP = *(*int32)(unsafe.Add(a, uint32(ci)))
	if !(lP <= 1073741823) {
		aZ = s
		cw = b + 72
		a0 = t
		goto h
	}
	lQ = lP + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = lQ
	lR = b + 72
	if lQ != 0 {
		aZ = s
		cw = lR
		a0 = t
		goto h
	}
	nZ = s
	n0 = lR
	n1 = t
	n2 = ci
	goto cq
eK:
	bx = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(c)+8))
	lS = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < lS {
		goto fU
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = lS + 1
fU:
	lT = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < lT {
		goto fV
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = lT + 1
fV:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = by
	fm = 2
	fn = b + 48
	lU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < lU {
		aS = by
		an = bx
		dA = fm
		dB = fn
		goto as
	}
	lV = lU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = lV
	if lV != 0 {
		aS = by
		an = bx
		dA = fm
		dB = fn
		goto as
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aS = by
	an = bx
	dA = fm
	dB = fn
	goto as
eN:
	fo = m.Env.PyObject_GetIter(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fo
	if fo == 0 {
		goto ci
	}
	s8 = *(*int32)(unsafe.Add(a, uint32(fo)+4))
	mc = *(*int32)(unsafe.Add(a, uint32(s8)+112))
	if mc == 0 {
		goto ci
	}
	fp = -1
	dD = mc
	goto cb
e2:
	dK = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if dK == 0 {
		goto bj
	}
	ne = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < ne {
		goto bj
	}
	nf = ne + -1
	*(*int32)(unsafe.Add(a, uint32(dK))) = nf
	if nf != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, dK)
	a = m.M
bj:
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cs
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cs
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cs
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cs
	ng = *(*int32)(unsafe.Add(a, uint32(dH)+88))
	tC = m.G56
	dL = 1053
	if ng == cs {
		cz = dL
		goto g
	}
	aX = *(*int32)(unsafe.Add(a, uint32(ng)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(tC)))
	if aX == ar {
		goto bk
	}
	tD = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	nh = *(*int32)(unsafe.Add(a, uint32(tD)+84))
	if nh&67108864 == 0 {
		goto fW
	}
	tE = Fn3384(m, aX, ar)
	a = m.M
	fH = tE
cO:
	if fH == 0 {
		cz = dL
		goto g
	}
bk:
	nm = m.G1
	Fn3370(m, nm+25507, 1053, nm+3301)
	a = m.M
	Fn3371(m, dH, b+88, b+84, b+72)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(b)+84))
	dM = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dM {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = dM + 1
	if dM == 1073741823 {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = dM + 2
cP:
	nn = m.G1
	tM = *(*int32)(unsafe.Add(a, uint32(nn)+uint32(_consts[16])))
	fI = *(*int32)(unsafe.Add(a, uint32(nn)+uint32(_consts[20])))
	tN = *(*int32)(unsafe.Add(a, uint32(fI)+12))
	ct = m.Env.X_PyDict_GetItem_KnownHash(m, tM, fI, tN)
	a = m.M
	if ct == 0 {
		goto fX
	}
	no = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < no {
		aY = ct
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = no + 1
	aY = ct
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l2
	nr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = nr
	dN = 1055
	B = Fn3379(m, aY, b+52, -2147483647)
	a = m.M
	if B == nr {
		ok = aY
		goto cp
	}
	ns = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < ns {
		goto cR
	}
	nt = ns + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = nt
	if nt != 0 {
		goto cR
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
cR:
	fJ = *(*int32)(unsafe.Add(a, uint32(B)+4))
	tR = m.G26
	if fJ != tR {
		goto fY
	}
	nu = *(*int32)(unsafe.Add(a, uint32(B)))
	if nu <= 1073741823 {
		goto fZ
	}
	G = B
bl:
	fL = *(*int32)(unsafe.Add(a, uint32(g)+4))
	t4 = m.G26
	if fL != t4 {
		goto f0
	}
	nx = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < nx {
		Y = g
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = nx + 1
	Y = g
cS:
	ny = m.G1
	ug = *(*int32)(unsafe.Add(a, uint32(ny)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ug
	uh = *(*int32)(unsafe.Add(a, uint32(ny)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = uh
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = G
	nz = *(*int32)(unsafe.Add(a, uint32(G)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Y
	ui = *(*int32)(unsafe.Add(a, uint32(G)+8))
	uj = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	nA = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	nB = 25
	nC = 31
	nD = 2
	nE = 7
	cu = Fn3509(m, b+48, 4, ui+uj+23, nA<<(uint(nB)%32)>>(uint(nC)%32)+int32(uint32(nA)>>(uint(nD)%32))&nE|(nz<<(uint(nB)%32)>>(uint(nC)%32)+int32(uint32(nz)>>(uint(nD)%32))&nE))
	a = m.M
	if cu != 0 {
		goto f1
	}
	a1 = Y
	dV = dN
	a2 = G
	a3 = x
	goto s
r:
	mi = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < mi {
		goto cT
	}
	mj = mi + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = mj
	if mj != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
cT:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	mk = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < mk {
		goto cU
	}
	ml = mk + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ml
	if ml != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	mm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < mm {
		goto f2
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = mm + 1
f2:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	mn = m.G1
	tf = *(*int32)(unsafe.Add(a, uint32(mn)+uint32(_consts[16])))
	fu = *(*int32)(unsafe.Add(a, uint32(mn)+uint32(_consts[26])))
	tg = *(*int32)(unsafe.Add(a, uint32(fu)+12))
	cl = m.Env.X_PyDict_GetItem_KnownHash(m, tf, fu, tg)
	a = m.M
	if cl == 0 {
		goto f3
	}
	mo = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < mo {
		goto f4
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = mo + 1
f4:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cl
	cm = cl
f5:
	tk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	tl = m.G27
	if tk == tl {
		goto f6
	}
	aT = c
	ap = 0
	dF = -2147483647
	dG = b3
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cm
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ap
	cn = Fn3379(m, aT, dG, dF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cn
	if ap == 0 {
		goto bn
	}
	mv = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < mv {
		goto bn
	}
	mw = mv + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = mw
	if mw != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	mx = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < mx {
		goto cV
	}
	my = mx + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = my
	if my != 0 {
		goto cV
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	mz = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < mz {
		goto cW
	}
	mA = mz + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = mA
	if mA != 0 {
		goto cW
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
cW:
	mB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = mB
	if cn != 0 {
		goto f7
	}
	j = v
	k = w
	i = mB
	l = 1057
	n = c
	o = d
	p = h
	q = e
	goto a
eO:
	ft = m.T0[dD].(func(*base.Module, int32) int32)(m, ao)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ft
	if ft != 0 {
		aU = ft
		co = I
		goto eQ
	}
	mh = m.Env.PyErr_Occurred(m)
	a = m.M
	if mh == 0 {
		goto r
	}
	tc = m.G18
	td = *(*int32)(unsafe.Add(a, uint32(tc)))
	te = Fn3408(m, mh, td)
	a = m.M
	if te != 0 {
		goto f8
	}
	j = v
	k = w
	i = g
	l = 1051
	n = c
	o = d
	p = h
	q = e
	goto a
cc:
	*(*int32)(unsafe.Add(a, uint32(fs))) = mg + 1
	dE = fs
	goto cd
eP:
	if md <= I {
		goto r
	}
	fr = *(*int32)(unsafe.Add(a, uint32(ao+I<<2+16)))
	mf = *(*int32)(unsafe.Add(a, uint32(fr)))
	if 1073741823 < mf {
		dE = fr
		goto cd
	}
	mg = mf
	fs = fr
	goto cc
f8:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto r
f3:
	mp = m.Env.PyErr_Occurred(m)
	a = m.M
	if mp == 0 {
		goto cX
	}
	th = m.G13
	ti = *(*int32)(unsafe.Add(a, uint32(th)))
	tj = m.Env.PyErr_GivenExceptionMatches(m, mp, ti)
	a = m.M
	if tj != 0 {
		goto f9
	}
	mq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = mq
	j = v
	k = w
	i = mq
	l = 1057
	n = c
	o = d
	p = h
	q = e
	goto a
cX:
	fv = Fn3383(m, fu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fv
	if fv != 0 {
		cm = fv
		goto f5
	}
	j = v
	k = w
	i = dC
	l = 1057
	n = c
	o = d
	p = h
	q = e
	goto a
f9:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cX
f6:
	bz = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	mr = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < mr {
		goto ga
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = mr + 1
ga:
	ms = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < ms {
		goto gb
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = ms + 1
gb:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bA
	fw = 2
	fx = b + 48
	mt = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < mt {
		aT = bA
		ap = bz
		dF = fw
		dG = fx
		goto bm
	}
	mu = mt + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = mu
	if mu != 0 {
		aT = bA
		ap = bz
		dF = fw
		dG = fx
		goto bm
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aT = bA
	ap = bz
	dF = fw
	dG = fx
	goto bm
f7:
	mC = *(*int32)(unsafe.Add(a, uint32(cn)))
	if !(mC <= 1073741823) {
		aZ = v
		cw = b + 92
		a0 = w
		goto h
	}
	mD = mC + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = mD
	mE = b + 92
	if mD == 0 {
		nZ = v
		n0 = mE
		n1 = w
		n2 = cn
		goto cq
	}
	aZ = v
	cw = mE
	a0 = w
	goto h
k:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bB
	if bB != 0 {
		goto eV
	}
	o0 = g
	o1 = 1051
	goto cj
gc:
	mO = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if mM != 0 {
		goto gd
	}
	mP = mO
ge:
	tw = m.Env.PyLong_FromLong(m, mP+1)
	a = m.M
	bB = tw
	goto k
eS:
	tt = m.G25
	if mK != tt {
		goto gf
	}
	uV = *(*float64)(unsafe.Add(a, uint32(g)+8))
	tu = m.Env.PyFloat_FromDouble(m, base.F64_add(uV, float64(1)))
	a = m.M
	bB = tu
	goto k
eT:
	mM = fy & 2
	mN = int32(uint32(fy) >> 3)
	if mN == 1 {
		goto gc
	}
	if mN != 2 {
		goto gg
	}
	uR = int64(*(*uint32)(unsafe.Add(a, uint32(g)+16)))
	uS = int64(*(*uint32)(unsafe.Add(a, uint32(g)+12)))
	pG = uR<<30 | uS
	if mM != 0 {
		goto gh
	}
	pH = pG
gi:
	to = m.Env.PyLong_FromLongLong(m, pH+1)
	a = m.M
	bB = to
	goto k
gg:
	tp = m.G24
	tq = *(*int32)(unsafe.Add(a, uint32(tp)+48))
	tr = *(*int32)(unsafe.Add(a, uint32(tq)))
	ts = m.T0[tr].(func(*base.Module, int32, int32) int32)(m, g, cp)
	a = m.M
	bB = ts
	goto k
gh:
	pH = 0 - pG
	goto gi
gf:
	tv = m.Env.PyNumber_Add(m, g, cp)
	a = m.M
	bB = tv
	goto k
gd:
	mP = 0 - mO
	goto ge
eY:
	mT = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < mT {
		goto gj
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = mT + 1
gj:
	fB = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	mU = *(*int32)(unsafe.Add(a, uint32(fB)))
	if 1073741823 < mU {
		goto gk
	}
	*(*int32)(unsafe.Add(a, uint32(fB))) = mU + 1
gk:
	tz = m.Env.PyException_GetTraceback(m, aV)
	a = m.M
	bC = aV
	W = fB
	X = tz
	goto eZ
e1:
	bD = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(f)+8))
	mW = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < mW {
		goto gl
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = mW + 1
gl:
	mX = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < mX {
		goto gm
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = mX + 1
gm:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bE
	fC = 2
	fD = b + 48
	mY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < mY {
		aW = bE
		aq = bD
		dI = fC
		dJ = fD
		goto aw
	}
	mZ = mY + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = mZ
	if mZ != 0 {
		aW = bE
		aq = bD
		dI = fC
		dJ = fD
		goto aw
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	aW = bE
	aq = bD
	dI = fC
	dJ = fD
	goto aw
fW:
	tF = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	tG = *(*int32)(unsafe.Add(a, uint32(tF)+84))
	if -1 < tG {
		goto w
	}
	if -1 < nh {
		goto w
	}
	tH = *(*int32)(unsafe.Add(a, uint32(aX)+84))
	if tH&1073741824 == 0 {
		goto w
	}
	tI = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+87)))
	if tI&64 == 0 {
		goto w
	}
	fE = *(*int32)(unsafe.Add(a, uint32(aX)+172))
	if fE == 0 {
		goto gn
	}
	ni = *(*int32)(unsafe.Add(a, uint32(fE)+8))
	if ni < 1 {
		cz = dL
		goto g
	}
	fF = fE + 16
	nj = ni
gp:
	tJ = *(*int32)(unsafe.Add(a, uint32(fF)))
	if tJ == ar {
		goto bk
	}
	nk = nj + -1
	if nk == 0 {
		cz = dL
		goto g
	}
	fF = fF + 4
	nj = nk
	goto gp
w:
	tL = m.Env.PyErr_GivenExceptionMatches(m, aX, ar)
	a = m.M
	fH = tL
	goto cO
gn:
	fG = aX
gq:
	if fG == 0 {
		goto gr
	}
	nl = *(*int32)(unsafe.Add(a, uint32(fG)+128))
	if nl != ar {
		fG = nl
		goto gq
	}
	goto bk
gr:
	tK = m.G15
	fH = base.B2i32(ar == tK)
	goto cO
fX:
	np = m.Env.PyErr_Occurred(m)
	a = m.M
	if np == 0 {
		goto gs
	}
	tO = m.G13
	tP = *(*int32)(unsafe.Add(a, uint32(tO)))
	tQ = m.Env.PyErr_GivenExceptionMatches(m, np, tP)
	a = m.M
	if tQ == 0 {
		goto cn
	}
	m.Env.PyErr_Clear(m)
	a = m.M
gs:
	nq = Fn3383(m, fI)
	a = m.M
	if nq == 0 {
		goto cn
	}
	aY = nq
	goto cQ
cY:
	if 1073741823 < fK {
		G = dP
		goto bl
	}
	nw = fK + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = nw
	if nw != 0 {
		G = dP
		goto bl
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	G = dP
	goto bl
fY:
	tS = m.G24
	if fJ != tS {
		goto gt
	}
	tT = m.G24
	tU = *(*int32)(unsafe.Add(a, uint32(tT)+44))
	tV = m.T0[tU].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	dO = tV
cZ:
	if dO != 0 {
		goto gu
	}
	a1 = B
	dV = dN
	a2 = 0
	a3 = x
	goto s
fZ:
	nv = nu + 1
	*(*int32)(unsafe.Add(a, uint32(B))) = nv
	dP = B
	fK = nv
	goto cY
gt:
	tW = m.G25
	if fJ == tW {
		tX = m.G25
		tY = *(*int32)(unsafe.Add(a, uint32(tX)+44))
		tZ = m.T0[tY].(func(*base.Module, int32) int32)(m, B)
		a = m.M
		dO = tZ
		goto cZ
	}
	t0 = m.G1
	t1 = *(*int32)(unsafe.Add(a, uint32(t0)+uint32(_consts[23])))
	t2 = m.Env.PyObject_Format(m, B, t1)
	a = m.M
	dO = t2
	goto cZ
gu:
	t3 = *(*int32)(unsafe.Add(a, uint32(B)))
	dP = dO
	fK = t3
	goto cY
f0:
	t5 = m.G24
	if fL != t5 {
		goto gv
	}
	t6 = m.G24
	t7 = *(*int32)(unsafe.Add(a, uint32(t6)+44))
	t8 = m.T0[t7].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	dQ = t8
c0:
	if dQ == 0 {
		ok = G
		goto cp
	}
	Y = dQ
	goto cS
gv:
	t9 = m.G25
	if fL == t9 {
		ua = m.G25
		ub = *(*int32)(unsafe.Add(a, uint32(ua)+44))
		uc = m.T0[ub].(func(*base.Module, int32) int32)(m, g)
		a = m.M
		dQ = uc
		goto c0
	}
	ud = m.G1
	ue = *(*int32)(unsafe.Add(a, uint32(ud)+uint32(_consts[23])))
	uf = m.Env.PyObject_Format(m, g, ue)
	a = m.M
	dQ = uf
	goto c0
f1:
	nF = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < nF {
		goto c1
	}
	nG = nF + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = nG
	if nG != 0 {
		goto c1
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
c1:
	nH = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < nH {
		goto c2
	}
	nI = nH + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = nI
	if nI != 0 {
		goto c2
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
c2:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cu
	uk = m.G1
	ul = *(*int32)(unsafe.Add(a, uint32(uk)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	cv = m.Env.PyObject_VectorcallMethod(m, ul, b+16, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cv
	nJ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < nJ {
		goto c3
	}
	nK = nJ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = nK
	if nK != 0 {
		goto c3
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
c3:
	nL = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < nL {
		goto c4
	}
	nM = nL + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = nM
	if nM != 0 {
		goto c4
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
c4:
	if cv != 0 {
		goto gw
	}
	nX = dN
	nY = 0
gx:
	ol = 0
	om = nX
	on = nY
	goto cm
gw:
	nN = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < nN {
		goto c5
	}
	nO = nN + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = nO
	if nO != 0 {
		goto c5
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
c5:
	nP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = nP
	nQ = m.Env.PyThreadState_Get(m)
	a = m.M
	bF = *(*int32)(unsafe.Add(a, uint32(b)+72))
	dR = *(*int32)(unsafe.Add(a, uint32(b)+88))
	dS = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if dS == nP {
		goto c6
	}
	um = *(*int32)(unsafe.Add(a, uint32(dS)+20))
	if um == bF {
		goto c6
	}
	un = m.Env.PyException_SetTraceback(m, dS, bF)
	a = m.M
c6:
	dT = *(*int32)(unsafe.Add(a, uint32(nQ)+88))
	*(*int32)(unsafe.Add(a, uint32(nQ)+88)) = dS
	if dT == 0 {
		goto bo
	}
	nR = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < nR {
		goto bo
	}
	nS = nR + -1
	*(*int32)(unsafe.Add(a, uint32(dT))) = nS
	if nS != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, dT)
	a = m.M
bo:
	if dR == 0 {
		goto bp
	}
	nT = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < nT {
		goto bp
	}
	nU = nT + -1
	*(*int32)(unsafe.Add(a, uint32(dR))) = nU
	if nU != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, dR)
	a = m.M
bp:
	if bF == 0 {
		goto bq
	}
	nV = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < nV {
		goto bq
	}
	nW = nV + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = nW
	if nW != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
bq:
	dU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dU
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dU
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dU
	nX = 1056
	nY = dU
	goto gx
fb:
	uJ = m.G5
	uK = m.Env.PyNumber_InPlaceAdd(m, uJ, e)
	a = m.M
	C = uK
	goto b
aO:
	uw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	oc = *(*int32)(unsafe.Add(a, uint32(uw)+48))
	if oc == 0 {
		goto x
	}
	od = *(*int32)(unsafe.Add(a, uint32(oc)))
	if od == 0 {
		goto x
	}
	ux = m.G32
	oe = m.T0[od].(func(*base.Module, int32, int32) int32)(m, d, e)
	a = m.M
	if ux != oe {
		C = oe
		goto b
	}
	uy = m.G32
	of = *(*int32)(unsafe.Add(a, uint32(uy)))
	if 1073741823 < of {
		goto x
	}
	uz = m.G32
	og = of + -1
	*(*int32)(unsafe.Add(a, uint32(uz))) = og
	if og != 0 {
		goto x
	}
	uA = m.G32
	m.Env.X_Py_Dealloc(m, uA)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 15659
	uB = *(*int32)(unsafe.Add(a, uint32(e)+4))
	uC = *(*int32)(unsafe.Add(a, uint32(uB)+12))
	uD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	uE = *(*int32)(unsafe.Add(a, uint32(uD)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = uE
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = uC
	uF = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 48
	uG = m.G10
	uH = *(*int32)(unsafe.Add(a, uint32(uG)))
	uI = m.Env.PyErr_Format(m, uH, uF+122549, b)
	a = m.M
	oh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = oh
	j = aZ
	k = a0
	i = oh
	l = 1065
	n = c
	o = d
	p = h
	q = e
	goto a
c7:
	uu = m.G24
	oa = *(*int32)(unsafe.Add(a, uint32(uu)+48))
	if oa == 0 {
		goto aO
	}
	ob = *(*int32)(unsafe.Add(a, uint32(oa)))
	if ob == 0 {
		goto aO
	}
	uv = m.T0[ob].(func(*base.Module, int32, int32) int32)(m, d, e)
	a = m.M
	C = uv
	goto b
fc:
	ut = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if ut&1 == 0 {
		goto c7
	}
	n9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < n9 {
		C = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = n9 + 1
	C = d
	goto b
fd:
	n6 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(n6) {
		goto c7
	}
	ur = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n7 = ur * (1 - n6&3)
	if n7 != 0 {
		goto gy
	}
	n8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < n8 {
		C = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = n8 + 1
	C = d
	goto b
gy:
	us = m.Env.PyLong_FromSsize_t(m, n7+n4)
	a = m.M
	C = us
	goto b
fe:
	oi = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < oi {
		goto c8
	}
	oj = oi + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = oj
	if oj != 0 {
		goto c8
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
c8:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	s = aZ
	t = a0
	aI = h
	ag = e
	d = C
	aJ = js
	goto ez
e6:
	fM = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	oB = *(*int32)(unsafe.Add(a, uint32(fM)))
	if 1073741823 < oB {
		goto gz
	}
	*(*int32)(unsafe.Add(a, uint32(fM))) = oB + 1
gz:
	cy = *(*int32)(unsafe.Add(a, uint32(Z)+20))
	if cy != 0 {
		goto gA
	}
	fN = 0
c9:
	bG = fN
	fO = Z
	bH = fM
	goto e7
gA:
	oC = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < oC {
		fN = cy
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = oC + 1
	fN = cy
	goto c9
}
func Fn9687(m *base.Module, l0 int32) int32 {
	a := m.M
	var vy, b, kT, cv, vz, vA, d, kU, kV, cw, aE, aF, vB, hA, bl, vC int32
	var kW, hB, kX, hC, kY, vD, fg, y, z, kZ, vE, hD, vF, cx, k0, k1 int32
	var vG, vH, vI, k2, R, k3, k4, k5, k6, vJ, vK, vL, vM, h, hE, k7 int32
	var k8, k9, vN, vO, la, lb, fh, lc, vP, hF, fi, ld, vQ, le, hG, lf int32
	var lg, cy, vR, vS, vT, vU, lh, li, vV, vW, vX, fj, lj, fk, lk, hH int32
	var ll, lm, ln, hI, lo, cz, cA, cB, lp, lq, A, lr, ls, vY, vZ, fl int32
	var bm, lt, v0, b0, v1, cC, v2, v3, lu, lv, lw, lx, ly, lz, bn, bo int32
	var bp, lA, v4, hJ, v5, cD, lB, lC, v6, v7, v8, lD, aw, v9, wa, hK int32
	var hL, lE, lF, lG, lH, lI, b1, lJ, cE, wb, lK, lL, lM, lN, lO, lP int32
	var fm, lQ, lR, lS, lT, lU, lV, lW, bq, hM, hN, fn, lX, lY, wc, wd int32
	var we, wf, wg, cF, cG, hO, hP, hQ, lZ, l1, cH, cI, cJ, l2, l3, l4 int32
	var l5, l6, l7, l8, l9, ma, hR, wh, hS, mb, br, aG, wi, mc, wj, wk int32
	var wl, wm, wn, hT, md, hU, me, wo, mf, hV, mg, wp, wq, hW, hX, mh int32
	var mi, fo, mj, mk, ml, fp, mm, mn, mo, mp, mq, mr, ms, wr, hY, ws int32
	var cK, mt, mu, wt, wu, wv, mv, ax, ww, mw, wx, mx, wy, wz, S, T int32
	var my, mz, mA, wA, hZ, wB, cL, mB, mC, wC, wD, wE, mD, b2, wF, wG int32
	var h0, h1, mE, mF, mG, mH, b3, mI, mJ, cM, c, mK, mL, mM, mN, mO int32
	var mP, h2, wH, wI, wJ, wK, mQ, mR, mS, mT, h3, wL, wM, D, mU, mV int32
	var wN, wO, wP, mW, mX, mY, wQ, h4, fq, mZ, k, m0, fr, m1, wR, wS int32
	var wT, U, m2, fs, wU, r, m3, wV, m4, m5, b4, wW, wX, m6, m7, m8 int32
	var m9, na, wY, h5, wZ, cN, nb, nc, w0, w1, w2, nd, ay, w3, ne, w4 int32
	var nf, w5, w6, V, ng, nh, ni, w7, h6, w8, cO, nj, nk, w9, xa, xb int32
	var nl, b5, xc, xd, h7, h8, nm, nn, no, np, b6, nq, nr, cP, e, ns int32
	var nt, nu, nv, nw, nx, h9, ny, nz, xe, xf, xg, xh, nA, nB, nC, nD int32
	var ia, xi, xj, E, xk, xl, xm, nE, nF, nG, xn, ib, ft, nH, s, nI int32
	var fu, nJ, xo, xp, xq, az, xr, u, p, nK, nL, xs, xt, nM, nN, fv int32
	var nO, xu, ic, fw, nP, xv, nQ, id, nR, nS, cQ, xw, xx, xy, xz, ie int32
	var nT, nU, nV, xA, xB, xC, fx, nW, fy, nX, ig, nY, nZ, n0, n1, ih int32
	var cR, cS, cT, n2, n3, B, n4, n5, xD, n6, xE, fz, b7, xF, b8, xG int32
	var cU, n7, xH, xI, cV, n8, n9, oa, ob, oc, od, W, X, Y, ii, xJ int32
	var xK, xL, xM, oe, of, xN, xO, aH, xP, og, xQ, oh, xR, xS, Z, oi int32
	var oj, xT, xU, cW, F, xV, xW, ij, ik, ok, ol, om, on, il, oo, op int32
	var cX, i, oq, or, os, ot, fA, ou, ov, xX, xY, xZ, x0, ow, ox, oy int32
	var x1, x2, aI, oz, im, x3, x4, G, x5, x6, oA, oB, oC, x7, in, fB int32
	var oD, aJ, x8, x9, b9, io, oE, oF, oG, oH, oI, oJ, oK, bs, ya, yb int32
	var aK, yc, oL, yd, oM, ye, yf, aa, oN, oO, oP, yg, yh, cY, yi, yj int32
	var ip, iq, oQ, oR, oS, oT, ir, oU, oV, cZ, l, oW, oX, oY, oZ, is int32
	var o0, o1, yk, yl, ym, yn, o2, o3, o4, o5, yo, yp, aL, o6, ca, yq int32
	var yr, H, it, ys, yt, o7, o8, o9, fC, yu, iu, fD, pa, aM, pb, pc int32
	var pd, pe, pf, pg, ph, pi, pj, bt, pk, pl, pm, pn, aN, yv, yw, aO int32
	var yx, po, yy, pp, yz, yA, ab, pq, pr, yB, yC, c0, I, yD, yE, iv int32
	var iw, ps, pt, pu, pv, ix, pw, px, c1, j, py, pz, pA, pB, iy, pC int32
	var pD, yF, yG, yH, yI, pE, pF, pG, pH, pI, fE, yJ, yK, n, pJ, yL int32
	var yM, pK, pL, fF, pM, yN, iz, fG, pN, yO, iA, fH, pO, yP, pP, iB int32
	var pQ, pR, c2, yQ, yR, yS, yT, iC, pS, pT, pU, yU, yV, yW, fI, pV int32
	var fJ, pW, fK, pX, iD, pY, pZ, iE, p0, p1, p2, c3, c4, c5, c6, p3 int32
	var p4, x, p5, p6, yX, yY, c7, cb, iF, yZ, p7, bu, y0, cc, y1, c8 int32
	var p8, y2, y3, cd, p9, qa, qb, qc, qd, qe, qf, bv, bw, bx, by, y4 int32
	var y5, aP, y6, y7, iG, iH, qg, qh, qi, qj, c9, iI, qk, ql, qm, qn int32
	var qo, fL, y8, y9, aQ, za, qp, zb, qq, zc, zd, ac, J, qr, qs, ze int32
	var zf, da, iJ, zg, zh, iK, iL, qt, qu, qv, qw, iM, qx, qy, db, f int32
	var qz, qA, qB, qC, iN, qD, qE, zi, zj, zk, zl, qF, qG, qH, qI, qJ int32
	var fM, zm, zn, g, qK, zo, zp, qL, qM, fN, qN, zq, iO, fO, qO, zr int32
	var iP, fP, qP, zs, iQ, fQ, qQ, zt, qR, iR, qS, qT, dc, zu, zv, zw int32
	var zx, iS, qU, qV, qW, zy, zz, zA, fR, qX, fS, qY, fT, qZ, fU, q0 int32
	var iT, q1, q2, q3, q4, iU, q5, q6, dd, de, df, dg, dh, q7, q8, v int32
	var q9, ra, zB, zC, ce, cf, fV, zD, iV, aR, rb, zE, bz, zF, cg, zG int32
	var di, rc, zH, zI, dj, rd, re, rf, rg, rh, ri, rj, rk, aS, aT, aU int32
	var aV, aW, zJ, zK, aA, zL, zM, aX, zN, zO, iW, iX, rl, rm, rn, ro int32
	var dk, rp, rq, iY, dl, rr, rs, zP, zQ, iZ, i0, rt, ru, rv, rw, i1 int32
	var rx, ry, dm, rz, rA, rB, rC, rD, rE, rF, rG, rH, rI, rJ, rK, rL int32
	var rM, i2, i3, i4, i5, i6, i7, i8, i9, ja, jb, rN, zR, zS, aY, zT int32
	var zU, jc, jd, rO, rP, rQ, rR, rS, rT, fW, ch, rU, zV, bA, rV, dn int32
	var rW, rX, rY, rZ, r0, r1, r2, aB, fX, r3, r4, r5, o, ci, cj, ck int32
	var r6, do, r7, r8, fY, dp, dq, dr, ds, dt, r9, sa, zW, zX, zY, zZ int32
	var z0, sb, sc, sd, du, fZ, f0, f1, f2, se, sf, z1, z2, z3, z4, z5 int32
	var je, jf, jg, aZ, sg, sh, si, sj, sk, sl, sm, sn, so, sp, sq, sr int32
	var ss, st, su, sv, K, sw, sx, jh, z6, z7, z8, cl, z9, Aa, a0, sy int32
	var sz, sA, Ab, Ac, Ad, a1, sB, sC, sD, sE, sF, sG, dv, Ae, Af, a2 int32
	var Ag, Ah, ji, jj, sH, sI, sJ, sK, dw, sL, jk, sM, sN, sO, sP, dx int32
	var jl, jm, jn, jo, jp, sQ, sR, Ai, Aj, Ak, Al, Am, cm, jq, jr, sS int32
	var sT, sU, js, jt, ju, jv, dy, dz, dA, dB, a3, f3, f4, f5, f6, f7 int32
	var f8, f9, ga, gb, gc, gd, ge, jw, jx, bB, sV, An, dC, Ao, Ap, Aq int32
	var Ar, As, q, sW, sX, sY, At, Au, sZ, s0, gf, s1, Av, jy, gg, s2 int32
	var Aw, s3, jz, s4, dD, s5, s6, s7, jA, s8, s9, t, ta, dE, Ax, Ay int32
	var Az, AA, jB, tb, tc, td, AB, AC, AD, gh, te, gi, tf, jC, tg, th int32
	var ti, jD, tj, dF, dG, dH, tk, tl, C, tm, tn, AE, AF, gj, cn, to int32
	var AG, co, AH, dI, tp, AI, AJ, dJ, tq, tr, ts, tt, tu, tv, ad, ae int32
	var af, jE, AK, AL, AM, AN, tw, tx, ty, tz, AO, AP, dK, jF, AQ, AR int32
	var AS, cp, tA, tB, AT, AU, a4, aC, tC, tD, AV, AW, AX, cq, tE, tF int32
	var tG, tH, tI, tJ, dL, AY, AZ, a5, A0, A1, jG, jH, tK, tL, tM, tN int32
	var dM, tO, tP, jI, tQ, tR, tS, dN, gk, gl, jJ, jK, jL, tT, tU, A2 int32
	var A3, A4, A5, A6, tV, gm, gn, gp, gq, gr, gs, gt, gu, gv, ag, jM int32
	var jN, a6, tW, tX, tY, tZ, t0, t1, t2, t3, a7, t4, t5, t6, t7, t8 int32
	var t9, ua, ub, uc, ud, ue, uf, ug, dO, dP, dQ, dR, dS, dT, dU, dV int32
	var dW, dX, dY, dZ, d0, d1, jO, d2, d3, d4, uh, gw, gx, gy, gz, gA int32
	var gB, gC, ui, uj, uk, ul, um, un, uo, up, uq, ur, us, ut, uu, uv int32
	var uw, ux, uy, uz, uA, uB, uC, uD, uE, uF, uG, uH, uI, uJ, gD, a8 int32
	var a9, ba, bb, bc, bd, be, bf, bg, bh, ah, bi, bj, bk, uK, uL, d5 int32
	var d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, aD, jP, jQ, jR int32
	var jS, jT, jU, jV, jW, jX, jY, jZ, j0, j1, j2, j3, ei, j4, uM, uN int32
	var j5, j6, j7, j8, j9, ka, kb, kc, kd, ke, kf, kg, kh, ki, kj, kk int32
	var ej, ek, el, em, en, eo, ep, eq, er, es, et, eu, ev, ew, ex, ey int32
	var uO, uP, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM int32
	var eN, gE, gF, gG, gH, gI, gJ, gK, gL, gM, gN, gO, gP, gQ, gR, gS int32
	var uQ, uR, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1 int32
	var gT, gU, gV, gW, gX, gY, gZ, g0, g1, g2, g3, g4, g5, g6, uS, uT int32
	var bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, uU, uV, kl int32
	var uW, uX, uY, uZ, km, u0, cr, cs, ct, cu, u1, g7, u2, u3, u4, u5 int32
	var u6, u7, w, g8, g9, ha, hb, hc, hd, he, hf, hg, hh, hi, hj, L int32
	var N, O, P, Q, u8, kn, ko, kp, kq, kr, ks, kt, ku, kv, kw, kx int32
	var ky, kz, kA, kB, kC, kD, kE, kF, kG, kH, kI, kJ, kK, kL, kM, kN int32
	var kO, kP, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av int32
	var u9, e2, e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff, hk int32
	var hl, hm, hn, ho, hp, hq, hr, hs, ht, hu, hv, hw, hx, va, vb, bP int32
	var hy, bQ, bR, bS, bT, hz, bU, bV, bW, bX, bY, bZ, vc, vd, ve, vf int32
	var vg, vh, vi, vj, vk, vl, vm, vn, vo, vp, vq, vr, vs, vt, vu, vv int32
	var vw, vx int32
	var kQ int64
	var A7, A8, kR, A9, Ba, kS float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = vU, vX, wg, wT, wW, xq, xz, xC, yT, yW, zx, zA, z0, z5, Am, AA
	_, _ = AD, A6
	vy = m.G0
	b = vy - 304
	m.G0 = b
	kT = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < kT {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = kT + 1
c6:
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = cv
	vz = m.G1
	vA = *(*int32)(unsafe.Add(a, uint32(vz)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = l0
	d = m.Env.PyObject_VectorcallMethod(m, vA, b+272, int32(-2147483647), cv)
	a = m.M
	kU = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < kU {
		goto az
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = kV
	if kV != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
az:
	if d != 0 {
		goto c7
	}
	d2 = 0
	d3 = cv
	d4 = 231
j:
	uh = 0
	L = d2
	N = d3
	O = d4
	P = uh
	Q = uh
a:
	u8 = 0
	kn = L
	ko = N
	kp = O
	kq = u8
	kr = u8
	ks = P
	kt = Q
aA:
	ku = kn
	kv = b
	kw = 0
	kx = ko
	ky = d
	kz = kp
	kA = kq
	kB = kr
	kC = ks
	kD = kt
aB:
	kE = ku
	kF = kv
	kG = kw
	kH = kx
	kI = ky
	kJ = kz
	kK = kA
	kL = 0
	kM = kB
	kN = kC
	kO = kD
aC:
	kP = 0
	ai = kE
	aj = kF
	ak = kG
	al = kH
	am = kI
	an = kJ
	ao = kP
	ap = kK
	aq = kP
	ar = kP
	as = kL
	at = kM
	au = kN
	av = kO
b:
	u9 = m.G1
	Fn9512(m, u9+27472, an, u9+2533)
	a = m.M
	e2 = ai
	e3 = aj
	e4 = ak
	e5 = al
	e6 = am
	e7 = ao
	e8 = ap
	e9 = 0
	fa = aq
	fb = ar
	fc = as
	fd = at
	fe = au
	ff = av
x:
	if e6 == 0 {
		bP = e2
		hy = e3
		bQ = e4
		bR = e5
		bS = e7
		bT = e8
		hz = e9
		bU = fa
		bV = fb
		bW = fc
		bX = fd
		bY = fe
		bZ = ff
		goto y
	}
	hk = e2
	hl = e3
	hm = e4
	hn = e5
	ho = e6
	hp = e7
	hq = e8
	hr = e9
	hs = fa
	ht = fb
	hu = fc
	hv = fd
	hw = fe
	hx = ff
c8:
	va = *(*int32)(unsafe.Add(a, uint32(ho)))
	if 1073741823 < va {
		bP = hk
		hy = hl
		bQ = hm
		bR = hn
		bS = hp
		bT = hq
		hz = hr
		bU = hs
		bV = ht
		bW = hu
		bX = hv
		bY = hw
		bZ = hx
		goto y
	}
	vb = va + -1
	*(*int32)(unsafe.Add(a, uint32(ho))) = vb
	if vb != 0 {
		bP = hk
		hy = hl
		bQ = hm
		bR = hn
		bS = hp
		bT = hq
		hz = hr
		bU = hs
		bV = ht
		bW = hu
		bX = hv
		bY = hw
		bZ = hx
		goto y
	}
	m.Env.X_Py_Dealloc(m, ho)
	a = m.M
	bP = hk
	hy = hl
	bQ = hm
	bR = hn
	bS = hp
	bT = hq
	hz = hr
	bU = hs
	bV = ht
	bW = hu
	bX = hv
	bY = hw
	bZ = hx
y:
	if bP == 0 {
		goto z
	}
	vc = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < vc {
		goto z
	}
	vd = vc + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = vd
	if vd != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
z:
	if bZ == 0 {
		goto A
	}
	ve = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < ve {
		goto A
	}
	vf = ve + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = vf
	if vf != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
A:
	if bY == 0 {
		goto B
	}
	vg = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < vg {
		goto B
	}
	vh = vg + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = vh
	if vh != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
B:
	if bR == 0 {
		goto C
	}
	vi = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < vi {
		goto C
	}
	vj = vi + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = vj
	if vj != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
C:
	if bX == 0 {
		goto D
	}
	vk = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < vk {
		goto D
	}
	vl = vk + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = vl
	if vl != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
D:
	if bT == 0 {
		goto E
	}
	vm = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < vm {
		goto E
	}
	vn = vm + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = vn
	if vn != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
E:
	if bQ == 0 {
		goto F
	}
	vo = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < vo {
		goto F
	}
	vp = vo + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = vp
	if vp != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
F:
	if bW == 0 {
		goto G
	}
	vq = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < vq {
		goto G
	}
	vr = vq + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = vr
	if vr != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
G:
	if bV == 0 {
		goto H
	}
	vs = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < vs {
		goto H
	}
	vt = vs + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = vt
	if vt != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
H:
	if bS == 0 {
		goto I
	}
	vu = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < vu {
		goto I
	}
	vv = vu + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = vv
	if vv != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
I:
	if bU == 0 {
		goto J
	}
	vw = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < vw {
		goto J
	}
	vx = vw + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = vx
	if vx != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
J:
	m.G0 = hy + 304
	return hz
k:
	m.Env.X_Py_Dealloc(m, hf)
	a = m.M
	ai = g8
	aj = b
	ak = 0
	al = g9
	am = d
	an = ha
	ao = hb
	ap = hc
	aq = hd
	ar = he
	as = hg
	at = hh
	au = hi
	av = hj
	goto b
K:
	u1 = *(*int32)(unsafe.Add(a, uint32(aF)+92))
	g7 = *(*int32)(unsafe.Add(a, uint32(u1)))
	*(*int32)(unsafe.Add(a, uint32(u1))) = fg
	if g7 == 0 {
		goto L
	}
	u2 = *(*int32)(unsafe.Add(a, uint32(g7)))
	if 1073741823 < u2 {
		goto L
	}
	u3 = u2 + -1
	*(*int32)(unsafe.Add(a, uint32(g7))) = u3
	if u3 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, g7)
	a = m.M
L:
	if z == 0 {
		goto M
	}
	u4 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < u4 {
		goto M
	}
	u5 = u4 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = u5
	if u5 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
M:
	if y == 0 {
		L = cr
		N = cv
		O = cs
		P = ct
		Q = cu
		goto a
	}
	u6 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < u6 {
		L = cr
		N = cv
		O = cs
		P = ct
		Q = cu
		goto a
	}
	u7 = u6 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = u7
	w = 0
	if u7 != 0 {
		ai = cr
		aj = b
		ak = w
		al = w
		am = d
		an = cs
		ao = w
		ap = w
		aq = w
		ar = w
		as = w
		at = w
		au = ct
		av = cu
		goto b
	}
	g8 = cr
	g9 = w
	ha = cs
	hb = w
	hc = w
	hd = w
	he = w
	hf = y
	hg = w
	hh = w
	hi = ct
	hj = cu
	goto k
N:
	u0 = 0
	cr = u0
	cs = mb
	ct = hS
	cu = u0
	goto K
aD:
	km = 0
	L = uY
	N = km
	O = uZ
	P = km
	Q = km
	goto a
aE:
	uY = 0
	uZ = 239
	goto aD
l:
	if bH == 0 {
		goto O
	}
	uU = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < uU {
		goto O
	}
	uV = uU + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = uV
	if uV != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
O:
	kl = 0
	if bL != 0 {
		goto c9
	}
	ai = bC
	aj = b
	ak = kl
	al = bD
	am = d
	an = bE
	ao = bF
	ap = bG
	aq = bI
	ar = bK
	as = bM
	at = bJ
	au = bN
	av = bO
	goto b
aF:
	uS = *(*int32)(unsafe.Add(a, uint32(g1)))
	if 1073741823 < uS {
		bC = gT
		bD = gU
		bE = gV
		bF = gW
		bG = gX
		bH = gY
		bI = gZ
		bJ = g0
		bK = g2
		bL = g3
		bM = g4
		bN = g5
		bO = g6
		goto l
	}
	uT = uS + -1
	*(*int32)(unsafe.Add(a, uint32(g1))) = uT
	if uT != 0 {
		bC = gT
		bD = gU
		bE = gV
		bF = gW
		bG = gX
		bH = gY
		bI = gZ
		bJ = g0
		bK = g2
		bL = g3
		bM = g4
		bN = g5
		bO = g6
		goto l
	}
	m.Env.X_Py_Dealloc(m, g1)
	a = m.M
	bC = gT
	bD = gU
	bE = gV
	bF = gW
	bG = gX
	bH = gY
	bI = gZ
	bJ = g0
	bK = g2
	bL = g3
	bM = g4
	bN = g5
	bO = g6
	goto l
m:
	if eW == 0 {
		bC = eO
		bD = eP
		bE = eQ
		bF = eR
		bG = eS
		bH = eT
		bI = eU
		bJ = eV
		bK = eX
		bL = eY
		bM = eZ
		bN = e0
		bO = e1
		goto l
	}
	gT = eO
	gU = eP
	gV = eQ
	gW = eR
	gX = eS
	gY = eT
	gZ = eU
	g0 = eV
	g1 = eW
	g2 = eX
	g3 = eY
	g4 = eZ
	g5 = e0
	g6 = e1
	goto aF
aG:
	uQ = *(*int32)(unsafe.Add(a, uint32(gS)))
	if 1073741823 < uQ {
		eO = gE
		eP = gF
		eQ = gG
		eR = gH
		eS = gI
		eT = gJ
		eU = gK
		eV = gL
		eW = gM
		eX = gN
		eY = gO
		eZ = gP
		e0 = gQ
		e1 = gR
		goto m
	}
	uR = uQ + -1
	*(*int32)(unsafe.Add(a, uint32(gS))) = uR
	if uR != 0 {
		eO = gE
		eP = gF
		eQ = gG
		eR = gH
		eS = gI
		eT = gJ
		eU = gK
		eV = gL
		eW = gM
		eX = gN
		eY = gO
		eZ = gP
		e0 = gQ
		e1 = gR
		goto m
	}
	m.Env.X_Py_Dealloc(m, gS)
	a = m.M
	eO = gE
	eP = gF
	eQ = gG
	eR = gH
	eS = gI
	eT = gJ
	eU = gK
	eV = gL
	eW = gM
	eX = gN
	eY = gO
	eZ = gP
	e0 = gQ
	e1 = gR
	goto m
n:
	if eN == 0 {
		eO = ez
		eP = eA
		eQ = eB
		eR = eC
		eS = eD
		eT = eE
		eU = eF
		eV = eG
		eW = eH
		eX = eI
		eY = eJ
		eZ = eK
		e0 = eL
		e1 = eM
		goto m
	}
	gE = ez
	gF = eA
	gG = eB
	gH = eC
	gI = eD
	gJ = eE
	gK = eF
	gL = eG
	gM = eH
	gN = eI
	gO = eJ
	gP = eK
	gQ = eL
	gR = eM
	gS = eN
	goto aG
P:
	uO = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < uO {
		ez = ej
		eA = ek
		eB = el
		eC = em
		eD = en
		eE = eo
		eF = ep
		eG = eq
		eH = er
		eI = es
		eJ = et
		eK = eu
		eL = ev
		eM = ew
		eN = ex
		goto n
	}
	uP = uO + -1
	*(*int32)(unsafe.Add(a, uint32(ey))) = uP
	if uP != 0 {
		ez = ej
		eA = ek
		eB = el
		eC = em
		eD = en
		eE = eo
		eF = ep
		eG = eq
		eH = er
		eI = es
		eJ = et
		eK = eu
		eL = ev
		eM = ew
		eN = ex
		goto n
	}
	m.Env.X_Py_Dealloc(m, ey)
	a = m.M
	ez = ej
	eA = ek
	eB = el
	eC = em
	eD = en
	eE = eo
	eF = ep
	eG = eq
	eH = er
	eI = es
	eJ = et
	eK = eu
	eL = ev
	eM = ew
	eN = ex
	goto n
aH:
	if kk == 0 {
		ez = j5
		eA = j6
		eB = j7
		eC = j8
		eD = j9
		eE = ka
		eF = kb
		eG = kc
		eH = kd
		eI = ke
		eJ = kf
		eK = kg
		eL = kh
		eM = ki
		eN = kj
		goto n
	}
	ej = j5
	ek = j6
	el = j7
	em = j8
	en = j9
	eo = ka
	ep = kb
	eq = kc
	er = kd
	es = ke
	et = kf
	eu = kg
	ev = kh
	ew = ki
	ex = kj
	ey = kk
	goto P
Q:
	uM = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < uM {
		goto aI
	}
	uN = uM + -1
	*(*int32)(unsafe.Add(a, uint32(ei))) = uN
	if uN != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, ei)
	a = m.M
aI:
	j5 = jP
	j6 = jR
	j7 = jS
	j8 = jQ
	j9 = jT
	ka = jU
	kb = jV
	kc = jW
	kd = jX
	ke = jY
	kf = j0
	kg = jZ
	kh = j1
	ki = j2
	kj = j3
	kk = j4
	goto aH
o:
	aD = 0
	if eg == aD {
		j5 = d5
		j6 = d6
		j7 = d7
		j8 = aD
		j9 = d8
		ka = d9
		kb = aD
		kc = ea
		kd = eb
		ke = aD
		kf = ec
		kg = aD
		kh = ed
		ki = ee
		kj = ef
		kk = eh
		goto aH
	}
	jP = d5
	jQ = aD
	jR = d6
	jS = d7
	jT = d8
	jU = d9
	jV = aD
	jW = ea
	jX = eb
	jY = aD
	jZ = aD
	j0 = ec
	j1 = ed
	j2 = ee
	j3 = ef
	ei = eg
	j4 = eh
	goto Q
c:
	uK = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < uK {
		goto aJ
	}
	uL = uK + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = uL
	if uL != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aJ:
	d5 = a8
	d6 = a9
	d7 = ba
	d8 = bb
	d9 = bd
	ea = bc
	eb = be
	ec = bf
	ed = bg
	ee = bh
	ef = bi
	eg = bj
	eh = bk
	goto o
aK:
	gD = 0
	a8 = uA
	a9 = uB
	ba = uC
	bb = uD
	bc = uE
	bd = gD
	be = gD
	bf = uF
	bg = uG
	bh = uH
	ah = uI
	bi = uJ
	bj = gD
	bk = gD
	goto c
aL:
	uA = ur
	uB = us
	uC = ut
	uD = uu
	uE = uv
	uF = 0
	uG = uw
	uH = ux
	uI = uy
	uJ = uz
	goto aK
aM:
	ur = uj
	us = uk
	ut = ul
	uu = um
	uv = un
	uw = uo
	ux = up
	uy = uq
	uz = 0
	goto aL
p:
	ui = 0
	uj = gx
	uk = gy
	ul = gz
	um = ui
	un = ui
	uo = gA
	up = gB
	uq = gC
	goto aM
aN:
	gw = 0
	gx = gw
	gy = gw
	gz = 239
	gA = gw
	gB = gw
	gC = S
	goto p
c7:
	cw = b + 272 | 4
	aE = b + 276
	aF = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	vB = *(*int32)(unsafe.Add(a, uint32(aF)+92))
	hA = vB
da:
	bl = *(*int32)(unsafe.Add(a, uint32(hA)))
	if bl == 0 {
		goto db
	}
	vC = m.G5
	if bl != vC {
		goto dc
	}
db:
	kW = *(*int32)(unsafe.Add(a, uint32(hA)+4))
	if kW != 0 {
		hA = kW
		goto da
	}
	hB = 0
	fg = hB
	y = hB
	z = hB
dd:
	kZ = m.G1
	vE = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[28])))
	hD = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[29])))
	vF = *(*int32)(unsafe.Add(a, uint32(hD)+12))
	cx = m.Env.X_PyDict_GetItem_KnownHash(m, vE, hD, vF)
	a = m.M
	if cx == 0 {
		goto de
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < k0 {
		R = cx
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = k0 + 1
	R = cx
aO:
	k3 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)+52))
	k5 = *(*int32)(unsafe.Add(a, uint32(k3)+56))
	if k5 == 0 {
		goto aP
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)+4))
	if k6 == 0 {
		goto aP
	}
	vJ = m.T0[k6].(func(*base.Module, int32, int32) int32)(m, R, d)
	a = m.M
	h = vJ
aQ:
	if h != 0 {
		goto df
	}
	hE = 0
	cG = R
	hO = hE
	hP = hE
	hQ = hE
aR:
	lZ = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < lZ {
		goto aS
	}
	l1 = lZ + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = l1
	if l1 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
aS:
	cH = hO
	cI = hP
	cJ = hQ
dg:
	if cJ == 0 {
		goto R
	}
	l2 = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < l2 {
		goto R
	}
	l3 = l2 + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = l3
	if l3 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
R:
	if cI == 0 {
		goto S
	}
	l4 = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < l4 {
		goto S
	}
	l5 = l4 + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = l5
	if l5 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
S:
	if cH == 0 {
		goto d
	}
	l6 = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < l6 {
		goto d
	}
	l7 = l6 + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = l7
	if l7 == 0 {
		ma = cH
		goto aT
	}
d:
	hR = *(*int32)(unsafe.Add(a, uint32(aF)+88))
	wh = m.G39
	hS = 0
	mb = 233
	if hR == hS {
		goto N
	}
	br = *(*int32)(unsafe.Add(a, uint32(hR)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(wh)))
	if br != aG {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(aF)+88)) = 0
	fo = hR
di:
	mj = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < mj {
		goto T
	}
	mk = mj + -1
	*(*int32)(unsafe.Add(a, uint32(fo))) = mk
	if mk != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, fo)
	a = m.M
T:
	ml = *(*int32)(unsafe.Add(a, uint32(aF)+92))
	fp = *(*int32)(unsafe.Add(a, uint32(ml)))
	*(*int32)(unsafe.Add(a, uint32(ml))) = fg
	if fp == 0 {
		goto U
	}
	mm = *(*int32)(unsafe.Add(a, uint32(fp)))
	if 1073741823 < mm {
		goto U
	}
	mn = mm + -1
	*(*int32)(unsafe.Add(a, uint32(fp))) = mn
	if mn != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, fp)
	a = m.M
U:
	if z == 0 {
		goto V
	}
	mo = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < mo {
		goto V
	}
	mp = mo + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = mp
	if mp != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
V:
	if y == 0 {
		goto W
	}
	mq = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < mq {
		goto W
	}
	mr = mq + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = mr
	if mr != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
W:
	ms = m.G1
	wr = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[28])))
	hY = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[30])))
	ws = *(*int32)(unsafe.Add(a, uint32(hY)+12))
	cK = m.Env.X_PyDict_GetItem_KnownHash(m, wr, hY, ws)
	a = m.M
	if cK == 0 {
		goto dj
	}
	mt = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < mt {
		ax = cK
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(cK))) = mt + 1
	ax = cK
aU:
	ww = m.G1
	mw = *(*int32)(unsafe.Add(a, uint32(ww)+uint32(_consts[31])))
	wx = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	mx = *(*int32)(unsafe.Add(a, uint32(wx)+72))
	if mx == 0 {
		goto dk
	}
	wy = m.T0[mx].(func(*base.Module, int32, int32) int32)(m, ax, mw)
	a = m.M
	S = wy
dl:
	if S != 0 {
		goto dm
	}
	T = 0
	f3 = T
	f4 = 239
	f5 = T
	f6 = T
	f7 = T
	f8 = T
	f9 = T
	ga = T
	gb = T
	gc = T
	gd = T
	ge = ax
X:
	jw = 0
	gE = jw
	gF = f3
	gG = f4
	gH = f5
	gI = f6
	gJ = f7
	gK = f8
	gL = f9
	gM = ga
	gN = gb
	gO = gc
	gP = gd
	gQ = jw
	gR = jw
	gS = ge
	goto aG
dc:
	kX = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < kX {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = kX + 1
dn:
	hC = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	kY = *(*int32)(unsafe.Add(a, uint32(hC)))
	if 1073741823 < kY {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(hC))) = kY + 1
do:
	vD = m.Env.PyException_GetTraceback(m, bl)
	a = m.M
	fg = bl
	y = vD
	z = hC
	goto dd
de:
	k1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if k1 == 0 {
		goto dp
	}
	vG = m.G13
	vH = *(*int32)(unsafe.Add(a, uint32(vG)))
	vI = m.Env.PyErr_GivenExceptionMatches(m, k1, vH)
	a = m.M
	if vI == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dp:
	k2 = Fn9515(m, hD)
	a = m.M
	if k2 == 0 {
		goto d
	}
	R = k2
	goto aO
aP:
	if k4 == 0 {
		goto dq
	}
	vK = *(*int32)(unsafe.Add(a, uint32(k4)+12))
	if vK != 0 {
		vL = Fn9516(m, R, d)
		a = m.M
		h = vL
		goto aQ
	}
dq:
	vM = Fn9517(m, R, d)
	a = m.M
	h = vM
	goto aQ
aT:
	m.Env.X_Py_Dealloc(m, ma)
	a = m.M
	goto d
q:
	l8 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < l8 {
		goto d
	}
	l9 = l8 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = l9
	if l9 != 0 {
		goto d
	}
	ma = h
	goto aT
df:
	k7 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < k7 {
		goto aV
	}
	k8 = k7 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = k8
	if k8 != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aV:
	k9 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	vN = m.G29
	if k9 == vN {
		goto dr
	}
	vO = m.G28
	if k9 != vO {
		goto ds
	}
	la = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if la != 3 {
		cy = la
		goto aW
	}
	lb = *(*int32)(unsafe.Add(a, uint32(h)+12))
	fh = *(*int32)(unsafe.Add(a, uint32(lb)))
	lc = *(*int32)(unsafe.Add(a, uint32(fh)))
	if 1073741823 < lc {
		hF = lb
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(fh))) = lc + 1
	vP = *(*int32)(unsafe.Add(a, uint32(h)+12))
	hF = vP
dt:
	fi = *(*int32)(unsafe.Add(a, uint32(hF)+4))
	ld = *(*int32)(unsafe.Add(a, uint32(fi)))
	if 1073741823 < ld {
		le = hF
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(fi))) = ld + 1
	vQ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	le = vQ
du:
	hG = *(*int32)(unsafe.Add(a, uint32(le)+8))
	lf = *(*int32)(unsafe.Add(a, uint32(hG)))
	if lf <= 1073741823 {
		lm = fh
		ln = lf
		hI = hG
		lo = fi
		goto aX
	}
	cz = fh
	cA = hG
	cB = fi
aY:
	lp = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < lp {
		bn = cz
		bo = cA
		bp = cB
		goto r
	}
	lq = lp + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = lq
	if lq == 0 {
		lw = cz
		lx = h
		ly = cA
		lz = cB
		goto aZ
	}
	bn = cz
	bo = cA
	bp = cB
r:
	lA = m.G1
	v4 = *(*int32)(unsafe.Add(a, uint32(lA)+uint32(_consts[28])))
	hJ = *(*int32)(unsafe.Add(a, uint32(lA)+uint32(_consts[32])))
	v5 = *(*int32)(unsafe.Add(a, uint32(hJ)+12))
	cD = m.Env.X_PyDict_GetItem_KnownHash(m, v4, hJ, v5)
	a = m.M
	if cD == 0 {
		goto dv
	}
	lB = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < lB {
		aw = cD
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = lB + 1
	aw = cD
a0:
	v9 = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	wa = m.G27
	if v9 == wa {
		goto dw
	}
	lI = cw
	b1 = 0
	lJ = -2147483644
	cE = aw
dx:
	wb = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = wb
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = b1
	lK = Fn9505(m, cE, lI, lJ)
	a = m.M
	if b1 == 0 {
		goto Y
	}
	lL = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < lL {
		goto Y
	}
	lM = lL + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = lM
	if lM != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
Y:
	lN = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < lN {
		goto a1
	}
	lO = lN + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = lO
	if lO != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
a1:
	if lK == 0 {
		goto Z
	}
	lP = *(*int32)(unsafe.Add(a, uint32(aF)+92))
	fm = *(*int32)(unsafe.Add(a, uint32(lP)))
	*(*int32)(unsafe.Add(a, uint32(lP))) = fg
	if fm == 0 {
		goto aa
	}
	lQ = *(*int32)(unsafe.Add(a, uint32(fm)))
	if 1073741823 < lQ {
		goto aa
	}
	lR = lQ + -1
	*(*int32)(unsafe.Add(a, uint32(fm))) = lR
	if lR != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, fm)
	a = m.M
aa:
	if z == 0 {
		goto ab
	}
	lS = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < lS {
		goto ab
	}
	lT = lS + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = lT
	if lT != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ab:
	lU = 0
	if y == lU {
		goto ac
	}
	lV = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < lV {
		goto ac
	}
	lW = lV + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = lW
	if lW != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ac:
	bq = 0
	hk = bn
	hl = b
	hm = bq
	hn = lU
	ho = d
	hp = bq
	hq = bq
	hr = lK
	hs = bq
	ht = bq
	hu = bq
	hv = bq
	hw = bo
	hx = bp
	goto c8
ad:
	lX = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < lX {
		goto a2
	}
	lY = lX + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = lY
	if lY != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
a2:
	wc = Fn9522(m)
	a = m.M
	if wc != 0 {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = hM
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = hN
	wd = m.G1
	we = m.G17
	wf = *(*int32)(unsafe.Add(a, uint32(we)))
	wg = m.Env.PyErr_Format(m, wf, wd+52540, b+256)
	a = m.M
dy:
	cF = 0
	if bm == cF {
		cH = cF
		cI = cF
		cJ = fn
		goto dg
	}
	cG = bm
	hO = cF
	hP = cF
	hQ = fn
	goto aR
aZ:
	m.Env.X_Py_Dealloc(m, lx)
	a = m.M
	bn = lw
	bo = ly
	bp = lz
	goto r
ds:
	A = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if A == 0 {
		goto q
	}
	lr = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < lr {
		goto a3
	}
	ls = lr + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ls
	if ls != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
a3:
	vY = m.G1
	vZ = *(*int32)(unsafe.Add(a, uint32(A)+4))
	fl = *(*int32)(unsafe.Add(a, uint32(vZ)+112))
	bm = m.T0[fl].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	if bm != 0 {
		goto dz
	}
	lt = 0
	hM = lt
	hN = vY + 27185
	fn = lt
	goto ad
aX:
	*(*int32)(unsafe.Add(a, uint32(hI))) = ln + 1
	cz = lm
	cA = hI
	cB = lo
	goto aY
dA:
	fj = *(*int32)(unsafe.Add(a, uint32(h)+16))
	lj = *(*int32)(unsafe.Add(a, uint32(fj)))
	if 1073741823 < lj {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(fj))) = lj + 1
dB:
	fk = *(*int32)(unsafe.Add(a, uint32(h)+20))
	lk = *(*int32)(unsafe.Add(a, uint32(fk)))
	if 1073741823 < lk {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(fk))) = lk + 1
dC:
	hH = *(*int32)(unsafe.Add(a, uint32(h)+24))
	ll = *(*int32)(unsafe.Add(a, uint32(hH)))
	if 1073741824 <= ll {
		cz = fj
		cA = hH
		cB = fk
		goto aY
	}
	lm = fj
	ln = ll
	hI = hH
	lo = fk
	goto aX
aW:
	if cy < 4 {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 3
	vR = m.G1
	vS = m.G17
	vT = *(*int32)(unsafe.Add(a, uint32(vS)))
	vU = m.Env.PyErr_Format(m, vT, vR+122329, b+224)
	a = m.M
	goto q
dr:
	lg = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if lg == 3 {
		goto dA
	}
	cy = lg
	goto aW
dD:
	if cy < 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cy
	lh = m.G1
	if cy == 1 {
		goto dE
	}
	li = 27185
dF:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = lh + li
	vV = m.G17
	vW = *(*int32)(unsafe.Add(a, uint32(vV)))
	vX = m.Env.PyErr_Format(m, vW, lh+52540, b+240)
	a = m.M
	goto q
dE:
	li = 122704
	goto dF
dz:
	v0 = m.G1
	b0 = m.T0[fl].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	if b0 == 0 {
		hM = 1
		hN = v0 + 122704
		fn = 0
		goto ad
	}
	v1 = m.G1
	cC = m.T0[fl].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	if cC == 0 {
		hM = 2
		hN = v1 + 27185
		fn = b0
		goto ad
	}
	v2 = m.T0[fl].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	v3 = Fn9669(m, v2, 3)
	a = m.M
	if v3 < 0 {
		cG = bm
		hO = A
		hP = cC
		hQ = b0
		goto aR
	}
	lu = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < lu {
		bn = bm
		bo = cC
		bp = b0
		goto r
	}
	lv = lu + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = lv
	if lv != 0 {
		bn = bm
		bo = cC
		bp = b0
		goto r
	}
	lw = bm
	lx = A
	ly = cC
	lz = b0
	goto aZ
Z:
	cr = bn
	cs = 237
	ct = bo
	cu = bp
	goto K
dv:
	lC = m.Env.PyErr_Occurred(m)
	a = m.M
	if lC == 0 {
		goto dG
	}
	v6 = m.G13
	v7 = *(*int32)(unsafe.Add(a, uint32(v6)))
	v8 = m.Env.PyErr_GivenExceptionMatches(m, lC, v7)
	a = m.M
	if v8 == 0 {
		goto Z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dG:
	lD = Fn9515(m, hJ)
	a = m.M
	if lD == 0 {
		goto Z
	}
	aw = lD
	goto a0
dw:
	hK = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	hL = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	lE = *(*int32)(unsafe.Add(a, uint32(hL)))
	if 1073741823 < lE {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(hL))) = lE + 1
dH:
	lF = *(*int32)(unsafe.Add(a, uint32(hK)))
	if 1073741823 < lF {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(hK))) = lF + 1
dI:
	lG = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < lG {
		goto a4
	}
	lH = lG + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = lH
	if lH != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
a4:
	lI = b + 272
	b1 = hL
	lJ = 5
	cE = hK
	goto dx
dh:
	wi = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	mc = *(*int32)(unsafe.Add(a, uint32(wi)+84))
	if mc&67108864 == 0 {
		goto dJ
	}
	wj = Fn9659(m, br, aG)
	a = m.M
	hW = wj
a5:
	hX = 0
	if hW == hX {
		cr = hX
		cs = mb
		ct = hS
		cu = hX
		goto K
	}
a6:
	mh = *(*int32)(unsafe.Add(a, uint32(aF)+88))
	mi = 0
	*(*int32)(unsafe.Add(a, uint32(aF)+88)) = mi
	if mh == mi {
		goto T
	}
	fo = mh
	goto di
dJ:
	wk = *(*int32)(unsafe.Add(a, uint32(br)+4))
	wl = *(*int32)(unsafe.Add(a, uint32(wk)+84))
	if -1 < wl {
		goto s
	}
	if -1 < mc {
		goto s
	}
	wm = *(*int32)(unsafe.Add(a, uint32(br)+84))
	if wm&1073741824 == 0 {
		goto s
	}
	wn = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+87)))
	if wn&64 == 0 {
		goto s
	}
	hT = *(*int32)(unsafe.Add(a, uint32(br)+172))
	if hT == 0 {
		goto dK
	}
	md = *(*int32)(unsafe.Add(a, uint32(hT)+8))
	if md < 1 {
		goto N
	}
	hU = hT + 16
	me = md
dL:
	wo = *(*int32)(unsafe.Add(a, uint32(hU)))
	if wo == aG {
		goto a6
	}
	mf = me + -1
	if mf == 0 {
		goto N
	}
	hU = hU + 4
	me = mf
	goto dL
s:
	wq = m.Env.PyErr_GivenExceptionMatches(m, br, aG)
	a = m.M
	hW = wq
	goto a5
dK:
	hV = br
dM:
	if hV == 0 {
		goto dN
	}
	mg = *(*int32)(unsafe.Add(a, uint32(hV)+128))
	if mg != aG {
		hV = mg
		goto dM
	}
	goto a6
dN:
	wp = m.G15
	hW = base.B2i32(aG == wp)
	goto a5
dj:
	mu = m.Env.PyErr_Occurred(m)
	a = m.M
	if mu == 0 {
		goto dO
	}
	wt = m.G13
	wu = *(*int32)(unsafe.Add(a, uint32(wt)))
	wv = m.Env.PyErr_GivenExceptionMatches(m, mu, wu)
	a = m.M
	if wv == 0 {
		goto aE
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dO:
	mv = Fn9515(m, hY)
	a = m.M
	if mv == 0 {
		goto aE
	}
	ax = mv
	goto aU
dk:
	wz = m.Env.PyObject_GetAttr(m, ax, mw)
	a = m.M
	S = wz
	goto dl
f:
	jO = 0
	jP = jO
	jQ = dO
	jR = dP
	jS = dQ
	jT = dR
	jU = dS
	jV = dT
	jW = dU
	jX = dV
	jY = dW
	jZ = dX
	j0 = dY
	j1 = jO
	j2 = jO
	j3 = dZ
	ei = d0
	j4 = d1
	goto Q
a7:
	dO = t4
	dP = t5
	dQ = t6
	dR = t7
	dS = t8
	dT = t9
	dU = 0
	dV = ua
	dW = ub
	dX = uc
	dY = ud
	dZ = ue
	d0 = uf
	d1 = ug
	goto f
a8:
	a7 = 0
	t4 = a7
	t5 = tZ
	t6 = t0
	t7 = a7
	t8 = a7
	t9 = a7
	ua = t1
	ub = a7
	uc = a7
	ud = a7
	ue = a7
	uf = t2
	ug = t3
	goto a7
a9:
	tY = 0
	tZ = c
	t0 = tW
	t1 = tY
	t2 = tX
	t3 = tY
	goto a8
ae:
	a6 = 0
	dO = a6
	dP = c
	dQ = jM
	dR = r
	dS = a6
	dT = a6
	dU = k
	dV = jN
	dW = a6
	dX = a6
	dY = a6
	dZ = a6
	d0 = q
	d1 = a6
	goto f
af:
	ag = 0
	if gs != 0 {
		a8 = ag
		a9 = gm
		ba = gn
		bb = gp
		bc = gq
		bd = ag
		be = gr
		bf = ag
		bg = ag
		bh = ag
		ah = gs
		bi = gt
		bj = gu
		bk = gv
		goto c
	}
	d5 = ag
	d6 = gm
	d7 = gn
	d8 = gp
	d9 = ag
	ea = gq
	eb = gr
	ec = ag
	ed = ag
	ee = ag
	ef = gt
	eg = gu
	eh = gv
	goto o
ag:
	tT = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < tT {
		goto ba
	}
	tU = tT + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = tU
	if tU != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ba:
	A2 = Fn9522(m)
	a = m.M
	if A2 != 0 {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = jK
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = jJ
	A3 = m.G1
	A4 = m.G17
	A5 = *(*int32)(unsafe.Add(a, uint32(A4)))
	A6 = m.Env.PyErr_Format(m, A5, A3+52540, b+208)
	a = m.M
dP:
	tV = 0
	gm = c
	gn = 242
	gp = r
	gq = k
	gr = 0
	gs = jL
	gt = cn
	gu = tV
	gv = tV
	goto af
g:
	jE = 0
	Fn9478(m, jE)
	a = m.M
	Fn9478(m, jE)
	a = m.M
	Fn9478(m, jE)
	a = m.M
	AK = m.G22
	if r == AK {
		goto bb
	}
	AL = m.G21
	if r == AL {
		goto bb
	}
	AM = m.G5
	if r != AM {
		goto dQ
	}
bb:
	AN = m.G22
	ty = base.B2i32(r == AN)
dR:
	if ty == 0 {
		goto dS
	}
	tz = 244
	AO = m.G1
	AP = *(*int32)(unsafe.Add(a, uint32(AO)+uint32(_consts[33])))
	dK = Fn9504(m, r, AP, 2)
	a = m.M
	if dK != 0 {
		goto dT
	}
	gk = 0
	gl = tz
ah:
	ku = ad
	kv = b
	kw = gk
	kx = c
	ky = d
	kz = gl
	kA = r
	kB = k
	kC = ae
	kD = af
	goto aB
bc:
	m.Env.X_Py_Dealloc(m, tv)
	a = m.M
	ad = ts
	ae = tt
	af = tu
	goto g
dU:
	tm = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < tm {
		goto bd
	}
	tn = tm + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = tn
	if tn != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
bd:
	AE = m.G1
	AF = *(*int32)(unsafe.Add(a, uint32(C)+4))
	gj = *(*int32)(unsafe.Add(a, uint32(AF)+112))
	cn = m.T0[gj].(func(*base.Module, int32) int32)(m, C)
	a = m.M
	if cn != 0 {
		goto dV
	}
	to = 0
	jJ = AE + 27185
	jK = to
	jL = to
	goto ag
be:
	jM = 242
	jN = 0
	goto ae
dW:
	C = m.Env.PyObject_GetIter(m, q)
	a = m.M
	if C != 0 {
		goto dU
	}
	goto be
ai:
	tk = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < tk {
		ad = dF
		ae = dG
		af = dH
		goto g
	}
	tl = tk + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = tl
	if tl == 0 {
		ts = dF
		tt = dG
		tu = dH
		tv = q
		goto bc
	}
	ad = dF
	ae = dG
	af = dH
	goto g
bf:
	*(*int32)(unsafe.Add(a, uint32(jD))) = th + 1
	dF = ti
	dG = jD
	dH = tj
	goto ai
dX:
	gh = *(*int32)(unsafe.Add(a, uint32(q)+16))
	te = *(*int32)(unsafe.Add(a, uint32(gh)))
	if 1073741823 < te {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(gh))) = te + 1
dY:
	gi = *(*int32)(unsafe.Add(a, uint32(q)+20))
	tf = *(*int32)(unsafe.Add(a, uint32(gi)))
	if 1073741823 < tf {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(gi))) = tf + 1
dZ:
	jC = *(*int32)(unsafe.Add(a, uint32(q)+24))
	tg = *(*int32)(unsafe.Add(a, uint32(jC)))
	if 1073741824 <= tg {
		dF = gh
		dG = jC
		dH = gi
		goto ai
	}
	th = tg
	ti = gh
	jD = jC
	tj = gi
	goto bf
bg:
	if dE < 4 {
		goto d0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 3
	Ax = m.G1
	Ay = m.G17
	Az = *(*int32)(unsafe.Add(a, uint32(Ay)))
	AA = m.Env.PyErr_Format(m, Az, Ax+122329, b+176)
	a = m.M
	goto be
d1:
	ta = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if ta == 3 {
		goto dX
	}
	dE = ta
	goto bg
aj:
	s5 = 242
	s6 = m.G1
	Fn9512(m, s6+33202, s5, s6+2533)
	a = m.M
	s7 = *(*int32)(unsafe.Add(a, uint32(dD)))
	if s7 <= 1073741823 {
		goto d2
	}
	jA = 0
	kn = jA
	ko = c
	kp = s5
	kq = r
	kr = k
	ks = jA
	kt = jA
	goto aA
bh:
	*(*int32)(unsafe.Add(a, uint32(bB)+8)) = k
	sV = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < sV {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = sV + 1
d3:
	An = m.G2
	dC = m.G1
	Ao = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[34])))
	Ap = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[35])))
	Aq = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[36])))
	Ar = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[37])))
	As = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[38])))
	q = Fn9662(m, Ao, An+5280, Ap, bB, Aq, Ar, As)
	a = m.M
	if q == 0 {
		dD = bB
		goto aj
	}
	sW = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < sW {
		goto bi
	}
	sX = sW + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = sX
	if sX != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
bi:
	sY = *(*int32)(unsafe.Add(a, uint32(q)+4))
	At = m.G29
	if sY == At {
		goto d1
	}
	Au = m.G28
	if sY != Au {
		goto dW
	}
	sZ = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if sZ != 3 {
		dE = sZ
		goto bg
	}
	s0 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	gf = *(*int32)(unsafe.Add(a, uint32(s0)))
	s1 = *(*int32)(unsafe.Add(a, uint32(gf)))
	if 1073741823 < s1 {
		jy = s0
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(gf))) = s1 + 1
	Av = *(*int32)(unsafe.Add(a, uint32(q)+12))
	jy = Av
d4:
	gg = *(*int32)(unsafe.Add(a, uint32(jy)+4))
	s2 = *(*int32)(unsafe.Add(a, uint32(gg)))
	if 1073741823 < s2 {
		s3 = jy
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(gg))) = s2 + 1
	Aw = *(*int32)(unsafe.Add(a, uint32(q)+12))
	s3 = Aw
d5:
	jz = *(*int32)(unsafe.Add(a, uint32(s3)+8))
	s4 = *(*int32)(unsafe.Add(a, uint32(jz)))
	if s4 <= 1073741823 {
		th = s4
		ti = gf
		jD = jz
		tj = gg
		goto bf
	}
	dF = gf
	dG = jz
	dH = gg
	goto ai
ak:
	d2 = jx
	d3 = c
	d4 = 249
	goto j
dm:
	my = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < my {
		goto bj
	}
	mz = my + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = mz
	if mz != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
bj:
	mA = m.G1
	wA = *(*int32)(unsafe.Add(a, uint32(mA)+uint32(_consts[28])))
	hZ = *(*int32)(unsafe.Add(a, uint32(mA)+uint32(_consts[39])))
	wB = *(*int32)(unsafe.Add(a, uint32(hZ)+12))
	cL = m.Env.X_PyDict_GetItem_KnownHash(m, wA, hZ, wB)
	a = m.M
	if cL == 0 {
		goto d6
	}
	mB = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < mB {
		b2 = cL
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = mB + 1
	b2 = cL
bk:
	wF = *(*int32)(unsafe.Add(a, uint32(S)+4))
	wG = m.G27
	if wF == wG {
		goto d7
	}
	b3 = 0
	mI = aE
	mJ = -2147483646
	cM = S
d8:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = b3
	c = Fn9505(m, cM, mI, mJ)
	a = m.M
	if b3 == 0 {
		goto al
	}
	mK = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < mK {
		goto al
	}
	mL = mK + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = mL
	if mL != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
al:
	mM = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < mM {
		goto bl
	}
	mN = mM + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = mN
	if mN != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
bl:
	mO = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < mO {
		goto bm
	}
	mP = mO + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = mP
	if mP != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
bm:
	h2 = 0
	if c != 0 {
		goto d9
	}
	uY = h2
	uZ = 239
	goto aD
d6:
	mC = m.Env.PyErr_Occurred(m)
	a = m.M
	if mC == 0 {
		goto ea
	}
	wC = m.G13
	wD = *(*int32)(unsafe.Add(a, uint32(wC)))
	wE = m.Env.PyErr_GivenExceptionMatches(m, mC, wD)
	a = m.M
	if wE == 0 {
		goto aN
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ea:
	mD = Fn9515(m, hZ)
	a = m.M
	if mD == 0 {
		goto aN
	}
	b2 = mD
	goto bk
d7:
	h0 = *(*int32)(unsafe.Add(a, uint32(S)+8))
	h1 = *(*int32)(unsafe.Add(a, uint32(S)+12))
	mE = *(*int32)(unsafe.Add(a, uint32(h1)))
	if 1073741823 < mE {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(h1))) = mE + 1
eb:
	mF = *(*int32)(unsafe.Add(a, uint32(h0)))
	if 1073741823 < mF {
		goto ec
	}
	*(*int32)(unsafe.Add(a, uint32(h0))) = mF + 1
ec:
	mG = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < mG {
		goto bn
	}
	mH = mG + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = mH
	if mH != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
bn:
	b3 = h1
	mI = b + 272
	mJ = 3
	cM = h0
	goto d8
d9:
	wH = m.G22
	if c == wH {
		goto bo
	}
	wI = m.G21
	if c == wI {
		goto bo
	}
	wJ = m.G5
	if c != wJ {
		goto ed
	}
bo:
	wK = m.G22
	mS = base.B2i32(c == wK)
ee:
	if mS == 0 {
		goto ef
	}
	mT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < mT {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = mT + 1
eg:
	h3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = h3
	wL = m.G1
	wM = *(*int32)(unsafe.Add(a, uint32(wL)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = c
	D = m.Env.PyObject_VectorcallMethod(m, wM, b+272, int32(-2147483647), h3)
	a = m.M
	mU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < mU {
		goto bp
	}
	mV = mU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = mV
	if mV != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bp:
	if D != 0 {
		goto eh
	}
	d2 = h3
	d3 = c
	d4 = 241
	goto j
h:
	a3 = 0
	f3 = dy
	f4 = dz
	f5 = a3
	f6 = a3
	f7 = a3
	f8 = a3
	f9 = a3
	ga = dA
	gb = a3
	gc = a3
	gd = a3
	ge = dB
	goto X
bq:
	dy = c
	dz = 249
	dA = 0
	dB = V
	goto h
am:
	L = jt
	N = e
	O = ju
	P = 0
	Q = jv
	goto a
br:
	js = 0
	gx = js
	gy = e
	gz = sT
	gA = js
	gB = js
	gC = sU
	goto p
an:
	sS = 0
	uj = jq
	uk = e
	ul = jr
	um = u
	un = s
	uo = sS
	up = sS
	uq = p
	goto aM
ao:
	sQ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < sQ {
		goto bs
	}
	sR = sQ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = sR
	if sR != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
bs:
	Ai = Fn9522(m)
	a = m.M
	if Ai != 0 {
		goto ei
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = jp
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = jo
	Aj = m.G1
	Ak = m.G17
	Al = *(*int32)(unsafe.Add(a, uint32(Ak)))
	Am = m.Env.PyErr_Format(m, Al, Aj+52540, b+144)
	a = m.M
ei:
	cm = 0
	d5 = 0
	d6 = e
	d7 = 252
	d8 = u
	d9 = cm
	ea = s
	eb = cm
	ec = cm
	ed = cm
	ee = cm
	ef = jn
	eg = b7
	eh = cm
	goto o
ap:
	ku = X
	kv = b
	kw = jl
	kx = e
	ky = d
	kz = jm
	kA = u
	kB = s
	kC = Y
	kD = W
	goto aB
bt:
	if sx == 0 {
		goto ej
	}
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = u
	jh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = jh
	z6 = m.G1
	z7 = *(*int32)(unsafe.Add(a, uint32(z6)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = z7
	z8 = m.G24
	cl = Fn9505(m, z8, b+276, -2147483646)
	a = m.M
	Fn9478(m, jh)
	a = m.M
	if cl != 0 {
		goto ek
	}
	jl = jh
	jm = 254
	goto ap
bu:
	jt = sw
	ju = 259
	jv = 0
	goto am
bv:
	K = 0
	ej = ss
	ek = i
	el = st
	em = K
	en = K
	eo = K
	ep = K
	eq = K
	er = K
	es = K
	et = K
	eu = K
	ev = K
	ew = su
	ex = K
	ey = sv
	goto P
bw:
	tZ = i
	t0 = 261
	t1 = 0
	t2 = sr
	t3 = aI
	goto a8
bx:
	sq = 0
	L = sq
	N = l
	O = so
	P = sq
	Q = sp
	goto a
by:
	sn = 0
	gx = sn
	gy = l
	gz = sk
	gA = sn
	gB = sl
	gC = sm
	goto p
bz:
	so = 267
	sp = sj
	goto bx
bA:
	si = 0
	L = si
	N = j
	O = sg
	P = si
	Q = sh
	goto a
aq:
	aZ = 0
	f3 = j
	f4 = jf
	f5 = aZ
	f6 = aZ
	f7 = aZ
	f8 = aZ
	f9 = aZ
	ga = jg
	gb = aZ
	gc = aZ
	gd = aZ
	ge = n
	goto X
t:
	se = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < se {
		goto bB
	}
	sf = se + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = sf
	if sf != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
bB:
	z1 = Fn9522(m)
	a = m.M
	if z1 != 0 {
		goto el
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f1
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f0
	z2 = m.G1
	z3 = m.G17
	z4 = *(*int32)(unsafe.Add(a, uint32(z3)))
	z5 = m.Env.PyErr_Format(m, z4, z2+52540, b+80)
	a = m.M
el:
	je = 0
	gm = j
	gn = 269
	gp = je
	gq = je
	gr = 0
	gs = f2
	gt = je
	gu = cb
	gv = fZ
	goto af
bC:
	du = 0
	ai = du
	aj = b
	ak = du
	al = j
	am = d
	an = 270
	ao = by
	ap = du
	aq = bv
	ar = bw
	as = bx
	at = du
	au = du
	av = sd
	goto b
bD:
	sg = 272
	sh = sc
	goto bA
i:
	r9 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < r9 {
		goto bE
	}
	sa = r9 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = sa
	if sa != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
bE:
	zW = Fn9522(m)
	a = m.M
	if zW != 0 {
		goto em
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ds
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dp
	zX = m.G1
	zY = m.G17
	zZ = *(*int32)(unsafe.Add(a, uint32(zY)))
	z0 = m.Env.PyErr_Format(m, zZ, zX+52540, b+32)
	a = m.M
em:
	sb = 0
	gm = f
	gn = 274
	gp = sb
	gq = sb
	gr = dr
	gs = cf
	gt = 0
	gu = dt
	gv = dq
	goto af
bF:
	fY = 0
	ai = fY
	aj = b
	ak = fY
	al = f
	am = d
	an = r7
	ao = aS
	ap = aU
	aq = aT
	ar = aV
	as = aW
	at = fY
	au = fY
	av = r8
	goto b
bG:
	do = 0
	t4 = aS
	t5 = f
	t6 = 275
	t7 = aU
	t8 = do
	t9 = aT
	ua = do
	ub = aV
	uc = aW
	ud = do
	ue = do
	uf = aA
	ug = do
	goto a7
e:
	r6 = 0
	L = r6
	N = ci
	O = cj
	P = r6
	Q = ck
	goto a
ed:
	mQ = 0
	mR = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if mQ <= mR {
		mS = mR
		goto ee
	}
	ci = c
	cj = 240
	ck = mQ
	goto e
ef:
	na = m.G1
	wY = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[28])))
	h5 = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[30])))
	wZ = *(*int32)(unsafe.Add(a, uint32(h5)+12))
	cN = m.Env.X_PyDict_GetItem_KnownHash(m, wY, h5, wZ)
	a = m.M
	if cN == 0 {
		goto en
	}
	nb = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < nb {
		ay = cN
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = nb + 1
	ay = cN
bH:
	w3 = m.G1
	ne = *(*int32)(unsafe.Add(a, uint32(w3)+uint32(_consts[31])))
	w4 = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	nf = *(*int32)(unsafe.Add(a, uint32(w4)+72))
	if nf == 0 {
		goto eo
	}
	w5 = m.T0[nf].(func(*base.Module, int32, int32) int32)(m, ay, ne)
	a = m.M
	V = w5
ep:
	if V != 0 {
		goto eq
	}
	tW = 249
	tX = ay
	goto a9
eh:
	wN = *(*int32)(unsafe.Add(a, uint32(D)+4))
	wO = m.G28
	if wN != wO {
		goto bI
	}
	wP = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, D)
	a = m.M
	if wP == 0 {
		goto bI
	}
	mW = *(*int32)(unsafe.Add(a, uint32(D)))
	if mW <= 1073741823 {
		goto er
	}
	k = D
ar:
	m0 = 0
	fr = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if m0 < fr {
		goto es
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fr
	m1 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = m1 + 27185
	wR = m.G17
	wS = *(*int32)(unsafe.Add(a, uint32(wR)))
	wT = m.Env.PyErr_Format(m, wS, m1+52540, b+160)
	a = m.M
	U = 0
	a8 = m0
	a9 = c
	ba = 241
	bb = U
	bc = U
	bd = U
	be = U
	bf = U
	bg = U
	bh = U
	ah = k
	bi = U
	bj = U
	bk = U
	goto c
bJ:
	if 1073741823 < h4 {
		k = fq
		goto ar
	}
	mZ = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = mZ
	if mZ != 0 {
		k = fq
		goto ar
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	k = fq
	goto ar
bI:
	mY = m.Env.PySequence_List(m, D)
	a = m.M
	if mY != 0 {
		goto et
	}
	tW = 241
	tX = D
	goto a9
er:
	mX = mW + 1
	*(*int32)(unsafe.Add(a, uint32(D))) = mX
	h4 = mX
	fq = D
	goto bJ
et:
	wQ = *(*int32)(unsafe.Add(a, uint32(D)))
	h4 = wQ
	fq = mY
	goto bJ
es:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = fr + -1
	m2 = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[42])))
	wU = *(*int32)(unsafe.Add(a, uint32(k)+12))
	r = *(*int32)(unsafe.Add(a, uint32(wU+fr<<2+-4)))
	m3 = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[43])))
	if m3 < 1 {
		goto eu
	}
	wV = *(*int32)(unsafe.Add(a, uint32(fs)+16))
	if wV == 24 {
		m4 = m.G1
		m5 = m3 + -1
		*(*int32)(unsafe.Add(a, uint32(m4)+uint32(_consts[43]))) = m5
		b4 = *(*int32)(unsafe.Add(a, uint32(m4+991332+m5<<2)+3280))
		kQ = 0
		*(*int64)(unsafe.Add(a, uint32(b4)+16)) = kQ
		*(*int64)(unsafe.Add(a, uint32(b4)+8)) = kQ
		*(*int64)(unsafe.Add(a, uint32(b4))) = kQ
		wW = m.Env.PyObject_Init(m, b4, fs)
		a = m.M
		m.Env.PyObject_GC_Track(m, b4)
		a = m.M
		bB = b4
		goto bh
	}
eu:
	wX = *(*int32)(unsafe.Add(a, uint32(fs)+152))
	m6 = m.T0[wX].(func(*base.Module, int32, int32) int32)(m, fs, 0)
	a = m.M
	if m6 != 0 {
		bB = m6
		goto bh
	}
	m7 = m.G5
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)))
	if 1073741823 < m8 {
		dD = m7
		goto aj
	}
	m9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(m9))) = m8 + 1
	dD = m9
	goto aj
en:
	nc = m.Env.PyErr_Occurred(m)
	a = m.M
	if nc == 0 {
		goto ev
	}
	w0 = m.G13
	w1 = *(*int32)(unsafe.Add(a, uint32(w0)))
	w2 = m.Env.PyErr_GivenExceptionMatches(m, nc, w1)
	a = m.M
	if w2 == 0 {
		jx = h2
		goto ak
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ev:
	nd = Fn9515(m, h5)
	a = m.M
	if nd == 0 {
		jx = h2
		goto ak
	}
	ay = nd
	goto bH
eo:
	w6 = m.Env.PyObject_GetAttr(m, ay, ne)
	a = m.M
	V = w6
	goto ep
eq:
	ng = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ng {
		goto bK
	}
	nh = ng + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = nh
	if nh != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
bK:
	ni = m.G1
	w7 = *(*int32)(unsafe.Add(a, uint32(ni)+uint32(_consts[28])))
	h6 = *(*int32)(unsafe.Add(a, uint32(ni)+uint32(_consts[44])))
	w8 = *(*int32)(unsafe.Add(a, uint32(h6)+12))
	cO = m.Env.X_PyDict_GetItem_KnownHash(m, w7, h6, w8)
	a = m.M
	if cO == 0 {
		goto ew
	}
	nj = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < nj {
		b5 = cO
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(cO))) = nj + 1
	b5 = cO
bL:
	xc = *(*int32)(unsafe.Add(a, uint32(V)+4))
	xd = m.G27
	if xc == xd {
		goto ex
	}
	b6 = 0
	nq = aE
	nr = -2147483646
	cP = V
ey:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = b6
	e = Fn9505(m, cP, nq, nr)
	a = m.M
	if b6 == 0 {
		goto as
	}
	ns = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < ns {
		goto as
	}
	nt = ns + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = nt
	if nt != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
as:
	nu = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < nu {
		goto bM
	}
	nv = nu + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = nv
	if nv != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
bM:
	nw = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < nw {
		goto bN
	}
	nx = nw + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = nx
	if nx != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
bN:
	h9 = 0
	if e == h9 {
		jx = h9
		goto ak
	}
	ny = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ny {
		goto bO
	}
	nz = ny + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = nz
	if nz != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bO:
	xe = m.G22
	if e == xe {
		goto bP
	}
	xf = m.G21
	if e == xf {
		goto bP
	}
	xg = m.G5
	if e != xg {
		goto ez
	}
bP:
	xh = m.G22
	nC = base.B2i32(e == xh)
eA:
	if nC == 0 {
		goto eB
	}
	nD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < nD {
		goto eC
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = nD + 1
eC:
	ia = 0
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = ia
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = e
	xi = m.G1
	xj = *(*int32)(unsafe.Add(a, uint32(xi)+uint32(_consts[40])))
	E = m.Env.PyObject_VectorcallMethod(m, xj, b+272, int32(-2147483647), ia)
	a = m.M
	Fn9478(m, e)
	a = m.M
	if E != 0 {
		goto eD
	}
	jt = ia
	ju = 251
	jv = 0
	goto am
ew:
	nk = m.Env.PyErr_Occurred(m)
	a = m.M
	if nk == 0 {
		goto eE
	}
	w9 = m.G13
	xa = *(*int32)(unsafe.Add(a, uint32(w9)))
	xb = m.Env.PyErr_GivenExceptionMatches(m, nk, xa)
	a = m.M
	if xb == 0 {
		goto bq
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eE:
	nl = Fn9515(m, h6)
	a = m.M
	if nl == 0 {
		goto bq
	}
	b5 = nl
	goto bL
ex:
	h7 = *(*int32)(unsafe.Add(a, uint32(V)+8))
	h8 = *(*int32)(unsafe.Add(a, uint32(V)+12))
	nm = *(*int32)(unsafe.Add(a, uint32(h8)))
	if 1073741823 < nm {
		goto eF
	}
	*(*int32)(unsafe.Add(a, uint32(h8))) = nm + 1
eF:
	nn = *(*int32)(unsafe.Add(a, uint32(h7)))
	if 1073741823 < nn {
		goto eG
	}
	*(*int32)(unsafe.Add(a, uint32(h7))) = nn + 1
eG:
	no = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < no {
		goto bQ
	}
	np = no + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = np
	if np != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bQ:
	b6 = h8
	nq = b + 272
	nr = 3
	cP = h7
	goto ey
ez:
	nA = 0
	nB = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if nA <= nB {
		nC = nB
		goto eA
	}
	jt = 0
	ju = 250
	jv = nA
	goto am
eB:
	xN = m.G1
	xO = *(*int32)(unsafe.Add(a, uint32(xN)+uint32(_consts[30])))
	aH = Fn9498(m, xO)
	a = m.M
	if aH == 0 {
		sw = h9
		goto bu
	}
	xP = m.G1
	og = *(*int32)(unsafe.Add(a, uint32(xP)+uint32(_consts[31])))
	xQ = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	oh = *(*int32)(unsafe.Add(a, uint32(xQ)+72))
	if oh == 0 {
		goto eH
	}
	xR = m.T0[oh].(func(*base.Module, int32, int32) int32)(m, aH, og)
	a = m.M
	Z = xR
eI:
	if Z != 0 {
		goto eJ
	}
	sT = 259
	sU = aH
	goto br
eD:
	xk = *(*int32)(unsafe.Add(a, uint32(E)+4))
	xl = m.G28
	if xk != xl {
		goto bR
	}
	xm = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, E)
	a = m.M
	if xm == 0 {
		goto bR
	}
	nE = *(*int32)(unsafe.Add(a, uint32(E)))
	if nE <= 1073741823 {
		goto eK
	}
	s = E
at:
	nI = 0
	fu = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if nI < fu {
		goto eL
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fu
	nJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = nJ + 27185
	xo = m.G17
	xp = *(*int32)(unsafe.Add(a, uint32(xo)))
	xq = m.Env.PyErr_Format(m, xp, nJ+52540, b+96)
	a = m.M
	az = 0
	f3 = e
	f4 = 251
	f5 = az
	f6 = az
	f7 = az
	f8 = az
	f9 = az
	ga = az
	gb = az
	gc = az
	gd = az
	ge = s
	goto X
bS:
	if 1073741823 < ib {
		s = ft
		goto at
	}
	nH = ib + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = nH
	if nH != 0 {
		s = ft
		goto at
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	s = ft
	goto at
bR:
	nG = m.Env.PySequence_List(m, E)
	a = m.M
	if nG != 0 {
		goto eM
	}
	sT = 251
	sU = E
	goto br
eK:
	nF = nE + 1
	*(*int32)(unsafe.Add(a, uint32(E))) = nF
	ib = nF
	ft = E
	goto bS
eM:
	xn = *(*int32)(unsafe.Add(a, uint32(E)))
	ib = xn
	ft = nG
	goto bS
eL:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = fu + -1
	xr = *(*int32)(unsafe.Add(a, uint32(s)+12))
	u = *(*int32)(unsafe.Add(a, uint32(xr+fu<<2+-4)))
	p = Fn9688(m, s)
	a = m.M
	if p == 0 {
		nK = 0
		kn = nI
		ko = e
		kp = 252
		kq = u
		kr = s
		ks = nK
		kt = nK
		goto aA
	}
	nL = *(*int32)(unsafe.Add(a, uint32(p)+4))
	xs = m.G29
	if nL == xs {
		goto eN
	}
	xt = m.G28
	if nL != xt {
		goto eO
	}
	nM = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if nM != 3 {
		cQ = nM
		goto bT
	}
	nN = *(*int32)(unsafe.Add(a, uint32(p)+12))
	fv = *(*int32)(unsafe.Add(a, uint32(nN)))
	nO = *(*int32)(unsafe.Add(a, uint32(fv)))
	if 1073741823 < nO {
		ic = nN
		goto eP
	}
	*(*int32)(unsafe.Add(a, uint32(fv))) = nO + 1
	xu = *(*int32)(unsafe.Add(a, uint32(p)+12))
	ic = xu
eP:
	fw = *(*int32)(unsafe.Add(a, uint32(ic)+4))
	nP = *(*int32)(unsafe.Add(a, uint32(fw)))
	if 1073741823 < nP {
		nQ = ic
		goto eQ
	}
	*(*int32)(unsafe.Add(a, uint32(fw))) = nP + 1
	xv = *(*int32)(unsafe.Add(a, uint32(p)+12))
	nQ = xv
eQ:
	id = *(*int32)(unsafe.Add(a, uint32(nQ)+8))
	nR = *(*int32)(unsafe.Add(a, uint32(id)))
	if nR <= 1073741823 {
		nZ = nR
		n0 = fw
		n1 = fv
		ih = id
		goto bU
	}
	cR = fw
	cS = fv
	cT = id
bV:
	n2 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < n2 {
		W = cR
		X = cS
		Y = cT
		goto u
	}
	n3 = n2 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = n3
	if n3 == 0 {
		oa = p
		ob = cR
		oc = cS
		od = cT
		goto bW
	}
	W = cR
	X = cS
	Y = cT
u:
	ii = 0
	Fn9478(m, ii)
	a = m.M
	Fn9478(m, ii)
	a = m.M
	Fn9478(m, ii)
	a = m.M
	xJ = m.G22
	if u == xJ {
		goto bX
	}
	xK = m.G21
	if u == xK {
		goto bX
	}
	xL = m.G5
	if u != xL {
		goto eR
	}
bX:
	xM = m.G22
	sx = base.B2i32(u == xM)
	goto bt
bW:
	m.Env.X_Py_Dealloc(m, oa)
	a = m.M
	W = ob
	X = oc
	Y = od
	goto u
eS:
	n4 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < n4 {
		goto bY
	}
	n5 = n4 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = n5
	if n5 != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
bY:
	xD = m.G1
	n6 = 0
	xE = *(*int32)(unsafe.Add(a, uint32(B)+4))
	fz = *(*int32)(unsafe.Add(a, uint32(xE)+112))
	b7 = m.T0[fz].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	if b7 != 0 {
		goto eT
	}
	jn = n6
	jo = xD + 27185
	jp = 0
	goto ao
bZ:
	jq = 0
	jr = 252
	goto an
eO:
	B = m.Env.PyObject_GetIter(m, p)
	a = m.M
	if B != 0 {
		goto eS
	}
	goto bZ
bU:
	*(*int32)(unsafe.Add(a, uint32(ih))) = nZ + 1
	cR = n0
	cS = n1
	cT = ih
	goto bV
eU:
	fx = *(*int32)(unsafe.Add(a, uint32(p)+16))
	nW = *(*int32)(unsafe.Add(a, uint32(fx)))
	if 1073741823 < nW {
		goto eV
	}
	*(*int32)(unsafe.Add(a, uint32(fx))) = nW + 1
eV:
	fy = *(*int32)(unsafe.Add(a, uint32(p)+20))
	nX = *(*int32)(unsafe.Add(a, uint32(fy)))
	if 1073741823 < nX {
		goto eW
	}
	*(*int32)(unsafe.Add(a, uint32(fy))) = nX + 1
eW:
	ig = *(*int32)(unsafe.Add(a, uint32(p)+24))
	nY = *(*int32)(unsafe.Add(a, uint32(ig)))
	if 1073741824 <= nY {
		cR = fy
		cS = fx
		cT = ig
		goto bV
	}
	nZ = nY
	n0 = fy
	n1 = fx
	ih = ig
	goto bU
bT:
	if cQ < 4 {
		goto eX
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 3
	xw = m.G1
	xx = m.G17
	xy = *(*int32)(unsafe.Add(a, uint32(xx)))
	xz = m.Env.PyErr_Format(m, xy, xw+122329, b+112)
	a = m.M
	goto bZ
eN:
	nS = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if nS == 3 {
		goto eU
	}
	cQ = nS
	goto bT
eX:
	ie = 0
	nT = 252
	if cQ < ie {
		jq = ie
		jr = nT
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cQ
	nU = m.G1
	if cQ == 1 {
		goto eY
	}
	nV = 27185
eZ:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = nU + nV
	xA = m.G17
	xB = *(*int32)(unsafe.Add(a, uint32(xA)))
	xC = m.Env.PyErr_Format(m, xB, nU+52540, b+128)
	a = m.M
	jq = ie
	jr = nT
	goto an
eY:
	nV = 122704
	goto eZ
eT:
	xF = m.G1
	b8 = m.T0[fz].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	if b8 == 0 {
		jn = n6
		jo = xF + 122704
		jp = 1
		goto ao
	}
	xG = m.G1
	cU = m.T0[fz].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	if cU == 0 {
		jn = b8
		jo = xG + 27185
		jp = 2
		goto ao
	}
	n7 = 0
	xH = m.T0[fz].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	xI = Fn9669(m, xH, 3)
	a = m.M
	if !(n7 <= xI) {
		cV = 0
		dO = cV
		dP = e
		dQ = 252
		dR = u
		dS = n7
		dT = cV
		dU = s
		dV = B
		dW = cV
		dX = cV
		dY = cV
		dZ = b8
		d0 = b7
		d1 = cU
		goto f
	}
	n8 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < n8 {
		W = b8
		X = b7
		Y = cU
		goto u
	}
	n9 = n8 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = n9
	if n9 != 0 {
		W = b8
		X = b7
		Y = cU
		goto u
	}
	oa = B
	ob = b8
	oc = b7
	od = cU
	goto bW
eR:
	oe = 0
	of = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	if oe <= of {
		sx = of
		goto bt
	}
	jl = oe
	jm = 253
	goto ap
eH:
	xS = m.Env.PyObject_GetAttr(m, aH, og)
	a = m.M
	Z = xS
	goto eI
eJ:
	oi = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < oi {
		goto b0
	}
	oj = oi + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = oj
	if oj != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
b0:
	xT = m.G1
	xU = *(*int32)(unsafe.Add(a, uint32(xT)+uint32(_consts[45])))
	cW = Fn9498(m, xU)
	a = m.M
	if cW == 0 {
		F = 0
		dO = F
		dP = e
		dQ = 259
		dR = F
		dS = F
		dT = F
		dU = F
		dV = F
		dW = F
		dX = F
		dY = F
		dZ = F
		d0 = Z
		d1 = F
		goto f
	}
	xV = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	xW = m.G27
	if xV == xW {
		goto e0
	}
	il = 0
	oo = aE
	op = -2147483646
	cX = Z
e1:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = il
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = cW
	i = Fn9505(m, cX, oo, op)
	a = m.M
	Fn9478(m, il)
	a = m.M
	oq = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < oq {
		goto b1
	}
	or = oq + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = or
	if or != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
b1:
	os = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < os {
		goto b2
	}
	ot = os + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = ot
	if ot != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
b2:
	fA = 0
	if i == fA {
		sw = fA
		goto bu
	}
	ou = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ou {
		goto b3
	}
	ov = ou + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ov
	if ov != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
b3:
	xX = m.G22
	if i == xX {
		goto b4
	}
	xY = m.G21
	if i == xY {
		goto b4
	}
	xZ = m.G5
	if i != xZ {
		goto e2
	}
b4:
	x0 = m.G22
	oy = base.B2i32(i == x0)
e3:
	if oy == 0 {
		goto e4
	}
	x1 = m.G1
	x2 = *(*int32)(unsafe.Add(a, uint32(x1)+uint32(_consts[32])))
	aI = Fn9498(m, x2)
	a = m.M
	if aI != 0 {
		goto e5
	}
	d2 = fA
	d3 = i
	d4 = 261
	goto j
e0:
	ij = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	ik = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	ok = *(*int32)(unsafe.Add(a, uint32(ik)))
	if 1073741823 < ok {
		goto e6
	}
	*(*int32)(unsafe.Add(a, uint32(ik))) = ok + 1
e6:
	ol = *(*int32)(unsafe.Add(a, uint32(ij)))
	if 1073741823 < ol {
		goto e7
	}
	*(*int32)(unsafe.Add(a, uint32(ij))) = ol + 1
e7:
	om = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < om {
		goto b5
	}
	on = om + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = on
	if on != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
b5:
	il = ik
	oo = b + 272
	op = 3
	cX = ij
	goto e1
e2:
	ow = 0
	ox = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if ow <= ox {
		oy = ox
		goto e3
	}
	ci = i
	cj = 260
	ck = ow
	goto e
e8:
	rN = 277
	zR = m.G1
	zS = *(*int32)(unsafe.Add(a, uint32(zR)+uint32(_consts[46])))
	aY = Fn9498(m, zS)
	a = m.M
	if aY == 0 {
		ci = f
		cj = rN
		ck = iN
		goto e
	}
	zT = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	zU = m.G27
	if zT == zU {
		goto e9
	}
	rS = -2147483648
	rT = aE
	fW = 0
	ch = aY
fa:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = fW
	rU = m.G1
	zV = *(*int32)(unsafe.Add(a, uint32(rU)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = zV
	bA = *(*int32)(unsafe.Add(a, uint32(rU)+uint32(_consts[48])))
	if bA == 0 {
		r1 = fW
		r2 = ch
		goto fb
	}
	rV = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < rV {
		goto fc
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = rV + 1
fc:
	dn = m.Env.PyObject_Vectorcall(m, ch, rT, rS, bA)
	a = m.M
	Fn9478(m, fW)
	a = m.M
	rW = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < rW {
		goto b6
	}
	rX = rW + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = rX
	if rX != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
b6:
	rY = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < rY {
		goto b7
	}
	rZ = rY + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = rZ
	if rZ != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
b7:
	if dn != 0 {
		goto fd
	}
	r0 = 0
	r1 = r0
	r2 = r0
fb:
	aB = 0
	d5 = aB
	d6 = f
	d7 = 277
	d8 = aB
	d9 = aB
	ea = aB
	eb = aB
	ec = aB
	ed = aB
	ee = aB
	ef = aB
	eg = r1
	eh = r2
	goto o
au:
	jb = 0
	e2 = jb
	e3 = b
	e4 = i2
	e5 = i3
	e6 = d
	e7 = i4
	e8 = i5
	e9 = i6
	fa = i7
	fb = i8
	fc = i9
	fd = ja
	fe = jb
	ff = jb
	goto x
b8:
	i2 = rF
	i3 = rG
	i4 = rH
	i5 = rI
	i6 = rJ
	i7 = rK
	i8 = rL
	i9 = rM
	ja = 0
	goto au
fe:
	yv = m.G1
	yw = *(*int32)(unsafe.Add(a, uint32(yv)+uint32(_consts[30])))
	aO = Fn9498(m, yw)
	a = m.M
	if aO == 0 {
		sj = is
		goto bz
	}
	yx = m.G1
	po = *(*int32)(unsafe.Add(a, uint32(yx)+uint32(_consts[31])))
	yy = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	pp = *(*int32)(unsafe.Add(a, uint32(yy)+72))
	if pp == 0 {
		goto ff
	}
	yz = m.T0[pp].(func(*base.Module, int32, int32) int32)(m, aO, po)
	a = m.M
	ab = yz
fg:
	if ab != 0 {
		goto fh
	}
	sk = 267
	sl = 0
	sm = aO
	goto by
fi:
	pk = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < pk {
		goto b9
	}
	pl = pk + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = pl
	if pl != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
b9:
	pm = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < pm {
		goto ca
	}
	pn = pm + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = pn
	if pn != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
ca:
	aN = 0
	Fn9478(m, aN)
	a = m.M
	i2 = aN
	i3 = l
	i4 = aN
	i5 = aN
	i6 = pb
	i7 = aN
	i8 = aN
	i9 = aN
	ja = aN
	goto au
cb:
	bt = 0
	a8 = pd
	a9 = pe
	ba = pf
	bb = bt
	bc = bt
	bd = bt
	be = bt
	bf = bt
	bg = pg
	bh = ph
	ah = pi
	bi = bt
	bj = bt
	bk = pj
	goto c
e4:
	ya = m.G1
	yb = *(*int32)(unsafe.Add(a, uint32(ya)+uint32(_consts[30])))
	aK = Fn9498(m, yb)
	a = m.M
	if aK != 0 {
		goto fj
	}
	d2 = fA
	d3 = i
	d4 = 263
	goto j
e5:
	oz = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < oz {
		goto fk
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = oz + 1
fk:
	im = 0
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = im
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = i
	x3 = m.G1
	x4 = *(*int32)(unsafe.Add(a, uint32(x3)+uint32(_consts[40])))
	G = m.Env.PyObject_VectorcallMethod(m, x4, b+272, int32(-2147483647), im)
	a = m.M
	Fn9478(m, i)
	a = m.M
	if G == 0 {
		ss = im
		st = 261
		su = 0
		sv = aI
		goto bv
	}
	x5 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	x6 = m.G29
	if x5 != x6 {
		goto fl
	}
	oA = *(*int32)(unsafe.Add(a, uint32(G)))
	if oA <= 1073741823 {
		goto fm
	}
	aJ = G
av:
	x8 = m.G1
	x9 = *(*int32)(unsafe.Add(a, uint32(x8)+uint32(_consts[49])))
	b9 = m.Env.PyNumber_Add(m, aJ, x9)
	a = m.M
	if b9 != 0 {
		goto fn
	}
	io = 0
	pd = io
	pe = i
	pf = 261
	pg = io
	ph = io
	pi = aJ
	pj = aI
	goto cb
cc:
	if 1073741823 < in {
		aJ = fB
		goto av
	}
	oD = in + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = oD
	if oD != 0 {
		aJ = fB
		goto av
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	aJ = fB
	goto av
fl:
	oC = m.Env.PySequence_Tuple(m, G)
	a = m.M
	if oC == 0 {
		sr = G
		goto bw
	}
	x7 = *(*int32)(unsafe.Add(a, uint32(G)))
	in = x7
	fB = oC
	goto cc
fm:
	oB = oA + 1
	*(*int32)(unsafe.Add(a, uint32(G))) = oB
	in = oB
	fB = G
	goto cc
fn:
	oE = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < oE {
		goto cd
	}
	oF = oE + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = oF
	if oF != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
cd:
	oG = Fn9551(m, aI, b9)
	a = m.M
	if oG == 0 {
		sr = b9
		goto bw
	}
	oH = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < oH {
		goto ce
	}
	oI = oH + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = oI
	if oI != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
ce:
	oJ = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < oJ {
		goto cf
	}
	oK = oJ + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = oK
	if oK != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
cf:
	bs = 0
	Fn9478(m, bs)
	a = m.M
	rF = bs
	rG = i
	rH = bs
	rI = bs
	rJ = oG
	rK = bs
	rL = bs
	rM = bs
	goto b8
fj:
	yc = m.G1
	oL = *(*int32)(unsafe.Add(a, uint32(yc)+uint32(_consts[31])))
	yd = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	oM = *(*int32)(unsafe.Add(a, uint32(yd)+72))
	if oM == 0 {
		goto fo
	}
	ye = m.T0[oM].(func(*base.Module, int32, int32) int32)(m, aK, oL)
	a = m.M
	aa = ye
fp:
	if aa != 0 {
		goto fq
	}
	oN = 0
	ss = oN
	st = 263
	su = oN
	sv = aK
	goto bv
fo:
	yf = m.Env.PyObject_GetAttr(m, aK, oL)
	a = m.M
	aa = yf
	goto fp
fq:
	oO = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < oO {
		goto cg
	}
	oP = oO + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = oP
	if oP != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
cg:
	yg = m.G1
	yh = *(*int32)(unsafe.Add(a, uint32(yg)+uint32(_consts[50])))
	cY = Fn9498(m, yh)
	a = m.M
	if cY == 0 {
		dy = i
		dz = 263
		dA = 0
		dB = aa
		goto h
	}
	yi = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	yj = m.G27
	if yi == yj {
		goto fr
	}
	ir = 0
	oU = aE
	oV = -2147483646
	cZ = aa
fs:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = ir
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = cY
	l = Fn9505(m, cZ, oU, oV)
	a = m.M
	Fn9478(m, ir)
	a = m.M
	oW = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < oW {
		goto ch
	}
	oX = oW + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = oX
	if oX != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
ch:
	oY = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < oY {
		goto ci
	}
	oZ = oY + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = oZ
	if oZ != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
ci:
	is = 0
	if l != 0 {
		goto ft
	}
	ci = i
	cj = 263
	ck = is
	goto e
fr:
	ip = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	iq = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	oQ = *(*int32)(unsafe.Add(a, uint32(iq)))
	if 1073741823 < oQ {
		goto fu
	}
	*(*int32)(unsafe.Add(a, uint32(iq))) = oQ + 1
fu:
	oR = *(*int32)(unsafe.Add(a, uint32(ip)))
	if 1073741823 < oR {
		goto fv
	}
	*(*int32)(unsafe.Add(a, uint32(ip))) = oR + 1
fv:
	oS = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < oS {
		goto cj
	}
	oT = oS + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = oT
	if oT != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
cj:
	ir = iq
	oU = b + 272
	oV = 3
	cZ = ip
	goto fs
ft:
	o0 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < o0 {
		goto ck
	}
	o1 = o0 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = o1
	if o1 != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ck:
	yk = m.G22
	if l == yk {
		goto cl
	}
	yl = m.G21
	if l == yl {
		goto cl
	}
	ym = m.G5
	if l != ym {
		goto fw
	}
cl:
	yn = m.G22
	o5 = base.B2i32(l == yn)
fx:
	if o5 == 0 {
		goto fe
	}
	yo = m.G1
	yp = *(*int32)(unsafe.Add(a, uint32(yo)+uint32(_consts[32])))
	aL = Fn9498(m, yp)
	a = m.M
	if aL != 0 {
		goto fy
	}
	so = 265
	sp = is
	goto bx
fw:
	o2 = 0
	o3 = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if o2 <= o3 {
		o5 = o3
		goto fx
	}
	o4 = 0
	L = o4
	N = l
	O = 264
	P = o2
	Q = o4
	goto a
fy:
	o6 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < o6 {
		goto fz
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = o6 + 1
fz:
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = ca
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = l
	yq = m.G1
	yr = *(*int32)(unsafe.Add(a, uint32(yq)+uint32(_consts[40])))
	H = m.Env.PyObject_VectorcallMethod(m, yr, b+272, int32(-2147483647), ca)
	a = m.M
	Fn9478(m, l)
	a = m.M
	it = 265
	if H == ca {
		sk = it
		sl = ca
		sm = aL
		goto by
	}
	ys = *(*int32)(unsafe.Add(a, uint32(H)+4))
	yt = m.G29
	if ys != yt {
		goto fA
	}
	o7 = *(*int32)(unsafe.Add(a, uint32(H)))
	if o7 <= 1073741823 {
		goto fB
	}
	aM = H
aw:
	pb = Fn9551(m, aL, aM)
	a = m.M
	if pb != 0 {
		goto fi
	}
	pc = 0
	pd = pc
	pe = l
	pf = it
	pg = pc
	ph = ca
	pi = aL
	pj = aM
	goto cb
cm:
	if 1073741823 < iu {
		aM = fD
		goto aw
	}
	pa = iu + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = pa
	if pa != 0 {
		aM = fD
		goto aw
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	aM = fD
	goto aw
fA:
	o9 = m.Env.PySequence_Tuple(m, H)
	a = m.M
	if o9 != 0 {
		goto fC
	}
	fC = 0
	ur = fC
	us = l
	ut = it
	uu = fC
	uv = fC
	uw = fC
	ux = ca
	uy = aL
	uz = H
	goto aL
fB:
	o8 = o7 + 1
	*(*int32)(unsafe.Add(a, uint32(H))) = o8
	iu = o8
	fD = H
	goto cm
fC:
	yu = *(*int32)(unsafe.Add(a, uint32(H)))
	iu = yu
	fD = o9
	goto cm
ff:
	yA = m.Env.PyObject_GetAttr(m, aO, po)
	a = m.M
	ab = yA
	goto fg
fh:
	pq = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < pq {
		goto cn
	}
	pr = pq + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = pr
	if pr != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
cn:
	yB = m.G1
	yC = *(*int32)(unsafe.Add(a, uint32(yB)+uint32(_consts[51])))
	c0 = Fn9498(m, yC)
	a = m.M
	if c0 == 0 {
		I = 0
		dO = I
		dP = l
		dQ = 267
		dR = I
		dS = I
		dT = I
		dU = I
		dV = I
		dW = I
		dX = I
		dY = I
		dZ = I
		d0 = ab
		d1 = I
		goto f
	}
	yD = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	yE = m.G27
	if yD == yE {
		goto fD
	}
	ix = 0
	pw = aE
	px = -2147483646
	c1 = ab
fE:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = ix
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = c0
	j = Fn9505(m, c1, pw, px)
	a = m.M
	Fn9478(m, ix)
	a = m.M
	py = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < py {
		goto co
	}
	pz = py + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = pz
	if pz != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
co:
	pA = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < pA {
		goto cp
	}
	pB = pA + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = pB
	if pB != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
cp:
	iy = 0
	if j == iy {
		sj = iy
		goto bz
	}
	pC = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < pC {
		goto cq
	}
	pD = pC + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = pD
	if pD != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
cq:
	yF = m.G22
	if j == yF {
		goto cr
	}
	yG = m.G21
	if j == yG {
		goto cr
	}
	yH = m.G5
	if j != yH {
		goto fF
	}
cr:
	yI = m.G22
	pH = base.B2i32(j == yI)
fG:
	if pH == 0 {
		goto fH
	}
	pI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < pI {
		goto fI
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = pI + 1
fI:
	fE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = fE
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = j
	yJ = m.G1
	yK = *(*int32)(unsafe.Add(a, uint32(yJ)+uint32(_consts[40])))
	n = m.Env.PyObject_VectorcallMethod(m, yK, b+272, int32(-2147483647), fE)
	a = m.M
	Fn9478(m, j)
	a = m.M
	if n != 0 {
		goto fJ
	}
	sg = 269
	sh = fE
	goto bA
fD:
	iv = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	iw = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	ps = *(*int32)(unsafe.Add(a, uint32(iw)))
	if 1073741823 < ps {
		goto fK
	}
	*(*int32)(unsafe.Add(a, uint32(iw))) = ps + 1
fK:
	pt = *(*int32)(unsafe.Add(a, uint32(iv)))
	if 1073741823 < pt {
		goto fL
	}
	*(*int32)(unsafe.Add(a, uint32(iv))) = pt + 1
fL:
	pu = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < pu {
		goto cs
	}
	pv = pu + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = pv
	if pv != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
cs:
	ix = iw
	pw = b + 272
	px = 3
	c1 = iv
	goto fE
fF:
	pE = 0
	pF = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if pE <= pF {
		pH = pF
		goto fG
	}
	pG = 0
	L = pG
	N = j
	O = 268
	P = pE
	Q = pG
	goto a
fH:
	y8 = m.G1
	y9 = *(*int32)(unsafe.Add(a, uint32(y8)+uint32(_consts[30])))
	aQ = Fn9498(m, y9)
	a = m.M
	if aQ == 0 {
		sc = iy
		goto bD
	}
	za = m.G1
	qp = *(*int32)(unsafe.Add(a, uint32(za)+uint32(_consts[31])))
	zb = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	qq = *(*int32)(unsafe.Add(a, uint32(zb)+72))
	if qq == 0 {
		goto fM
	}
	zc = m.T0[qq].(func(*base.Module, int32, int32) int32)(m, aQ, qp)
	a = m.M
	ac = zc
fN:
	if ac != 0 {
		goto fO
	}
	J = 0
	gT = J
	gU = j
	gV = 272
	gW = J
	gX = J
	gY = J
	gZ = J
	g0 = J
	g1 = aQ
	g2 = J
	g3 = J
	g4 = J
	g5 = J
	g6 = J
	goto aF
fJ:
	pJ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	yL = m.G29
	if pJ == yL {
		goto fP
	}
	yM = m.G28
	if pJ != yM {
		goto fQ
	}
	pK = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if pK != 4 {
		c2 = pK
		goto ct
	}
	pL = *(*int32)(unsafe.Add(a, uint32(n)+12))
	fF = *(*int32)(unsafe.Add(a, uint32(pL)))
	pM = *(*int32)(unsafe.Add(a, uint32(fF)))
	if 1073741823 < pM {
		iz = pL
		goto fR
	}
	*(*int32)(unsafe.Add(a, uint32(fF))) = pM + 1
	yN = *(*int32)(unsafe.Add(a, uint32(n)+12))
	iz = yN
fR:
	fG = *(*int32)(unsafe.Add(a, uint32(iz)+4))
	pN = *(*int32)(unsafe.Add(a, uint32(fG)))
	if 1073741823 < pN {
		iA = iz
		goto fS
	}
	*(*int32)(unsafe.Add(a, uint32(fG))) = pN + 1
	yO = *(*int32)(unsafe.Add(a, uint32(n)+12))
	iA = yO
fS:
	fH = *(*int32)(unsafe.Add(a, uint32(iA)+8))
	pO = *(*int32)(unsafe.Add(a, uint32(fH)))
	if 1073741823 < pO {
		pP = iA
		goto fT
	}
	*(*int32)(unsafe.Add(a, uint32(fH))) = pO + 1
	yP = *(*int32)(unsafe.Add(a, uint32(n)+12))
	pP = yP
fT:
	iB = *(*int32)(unsafe.Add(a, uint32(pP)+12))
	pQ = *(*int32)(unsafe.Add(a, uint32(iB)))
	if pQ <= 1073741823 {
		pZ = pQ
		iE = iB
		p0 = fG
		p1 = fF
		p2 = fH
		goto cu
	}
	c3 = iB
	c4 = fG
	c5 = fF
	c6 = fH
cv:
	p3 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < p3 {
		bv = c3
		bw = c4
		bx = c5
		by = c6
		goto v
	}
	p4 = p3 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = p4
	if p4 == 0 {
		qb = c3
		qc = c4
		qd = n
		qe = c5
		qf = c6
		goto cw
	}
	bv = c3
	bw = c4
	bx = c5
	by = c6
v:
	y4 = m.G1
	y5 = *(*int32)(unsafe.Add(a, uint32(y4)+uint32(_consts[52])))
	aP = Fn9498(m, y5)
	a = m.M
	if aP == 0 {
		sd = fE
		goto bC
	}
	y6 = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	y7 = m.G27
	if y6 == y7 {
		goto fU
	}
	c9 = aP
	iI = 0
	qk = cw
	ql = -2147483644
fV:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = bw
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = iI
	qm = Fn9505(m, c9, qk, ql)
	a = m.M
	Fn9478(m, iI)
	a = m.M
	qn = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < qn {
		goto cx
	}
	qo = qn + -1
	*(*int32)(unsafe.Add(a, uint32(c9))) = qo
	if qo != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
cx:
	if qm != 0 {
		goto fW
	}
	sd = 0
	goto bC
cw:
	m.Env.X_Py_Dealloc(m, qd)
	a = m.M
	bv = qb
	bw = qc
	bx = qe
	by = qf
	goto v
fX:
	p5 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < p5 {
		goto cy
	}
	p6 = p5 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = p6
	if p6 != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
cy:
	yX = m.G1
	yY = *(*int32)(unsafe.Add(a, uint32(x)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(yY)+112))
	cb = m.T0[c7].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	if cb != 0 {
		goto fY
	}
	iF = 0
	fZ = iF
	f0 = yX + 27185
	f1 = iF
	f2 = iF
	goto t
cz:
	jf = 269
	jg = 0
	goto aq
fQ:
	x = m.Env.PyObject_GetIter(m, n)
	a = m.M
	if x != 0 {
		goto fX
	}
	goto cz
cu:
	*(*int32)(unsafe.Add(a, uint32(iE))) = pZ + 1
	c3 = iE
	c4 = p0
	c5 = p1
	c6 = p2
	goto cv
fZ:
	fI = *(*int32)(unsafe.Add(a, uint32(n)+16))
	pV = *(*int32)(unsafe.Add(a, uint32(fI)))
	if 1073741823 < pV {
		goto f0
	}
	*(*int32)(unsafe.Add(a, uint32(fI))) = pV + 1
f0:
	fJ = *(*int32)(unsafe.Add(a, uint32(n)+20))
	pW = *(*int32)(unsafe.Add(a, uint32(fJ)))
	if 1073741823 < pW {
		goto f1
	}
	*(*int32)(unsafe.Add(a, uint32(fJ))) = pW + 1
f1:
	fK = *(*int32)(unsafe.Add(a, uint32(n)+24))
	pX = *(*int32)(unsafe.Add(a, uint32(fK)))
	if 1073741823 < pX {
		goto f2
	}
	*(*int32)(unsafe.Add(a, uint32(fK))) = pX + 1
f2:
	iD = *(*int32)(unsafe.Add(a, uint32(n)+28))
	pY = *(*int32)(unsafe.Add(a, uint32(iD)))
	if 1073741824 <= pY {
		c3 = iD
		c4 = fJ
		c5 = fI
		c6 = fK
		goto cv
	}
	pZ = pY
	iE = iD
	p0 = fJ
	p1 = fI
	p2 = fK
	goto cu
ct:
	if c2 < 5 {
		goto f3
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 4
	yQ = m.G1
	yR = m.G17
	yS = *(*int32)(unsafe.Add(a, uint32(yR)))
	yT = m.Env.PyErr_Format(m, yS, yQ+122329, b+48)
	a = m.M
	goto cz
fP:
	pR = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if pR == 4 {
		goto fZ
	}
	c2 = pR
	goto ct
f3:
	iC = 0
	pS = 269
	if c2 < iC {
		jf = pS
		jg = iC
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c2
	pT = m.G1
	if c2 == 1 {
		goto f4
	}
	pU = 27185
f5:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = pT + pU
	yU = m.G17
	yV = *(*int32)(unsafe.Add(a, uint32(yU)))
	yW = m.Env.PyErr_Format(m, yV, pT+52540, b+64)
	a = m.M
	jf = pS
	jg = iC
	goto aq
f4:
	pU = 122704
	goto f5
fY:
	yZ = m.G1
	p7 = 0
	bu = m.T0[c7].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	if bu == 0 {
		fZ = p7
		f0 = yZ + 122704
		f1 = 1
		f2 = 0
		goto t
	}
	y0 = m.G1
	cc = m.T0[c7].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	if cc == 0 {
		fZ = p7
		f0 = y0 + 27185
		f1 = 2
		f2 = bu
		goto t
	}
	y1 = m.G1
	c8 = m.T0[c7].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	if c8 == 0 {
		fZ = cc
		f0 = y1 + 27185
		f1 = 3
		f2 = bu
		goto t
	}
	p8 = 0
	y2 = m.T0[c7].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	y3 = Fn9669(m, y2, 4)
	a = m.M
	if !(p8 <= y3) {
		cd = 0
		a8 = cd
		a9 = j
		ba = 269
		bb = cd
		bc = cd
		bd = x
		be = c8
		bf = cd
		bg = cd
		bh = p8
		ah = bu
		bi = cd
		bj = cb
		bk = cc
		goto c
	}
	p9 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < p9 {
		bv = c8
		bw = bu
		bx = cb
		by = cc
		goto v
	}
	qa = p9 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = qa
	if qa != 0 {
		bv = c8
		bw = bu
		bx = cb
		by = cc
		goto v
	}
	qb = c8
	qc = bu
	qd = x
	qe = cb
	qf = cc
	goto cw
fU:
	iG = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	iH = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	qg = *(*int32)(unsafe.Add(a, uint32(iH)))
	if 1073741823 < qg {
		goto f6
	}
	*(*int32)(unsafe.Add(a, uint32(iH))) = qg + 1
f6:
	qh = *(*int32)(unsafe.Add(a, uint32(iG)))
	if 1073741823 < qh {
		goto f7
	}
	*(*int32)(unsafe.Add(a, uint32(iG))) = qh + 1
f7:
	qi = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < qi {
		goto cA
	}
	qj = qi + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = qj
	if qj != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
cA:
	c9 = iG
	iI = iH
	qk = b + 272
	ql = 5
	goto fV
fW:
	fL = 0
	Fn9478(m, fL)
	a = m.M
	i2 = fL
	i3 = j
	i4 = by
	i5 = fL
	i6 = qm
	i7 = bv
	i8 = bw
	i9 = bx
	ja = fL
	goto au
fM:
	zd = m.Env.PyObject_GetAttr(m, aQ, qp)
	a = m.M
	ac = zd
	goto fN
fO:
	qr = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < qr {
		goto cB
	}
	qs = qr + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = qs
	if qs != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
cB:
	ze = m.G1
	zf = *(*int32)(unsafe.Add(a, uint32(ze)+uint32(_consts[53])))
	da = Fn9498(m, zf)
	a = m.M
	if da == 0 {
		iJ = 0
		gx = iJ
		gy = j
		gz = 272
		gA = iJ
		gB = iJ
		gC = ac
		goto p
	}
	zg = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	zh = m.G27
	if zg == zh {
		goto f8
	}
	iM = 0
	qx = aE
	qy = -2147483646
	db = ac
f9:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = iM
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = da
	f = Fn9505(m, db, qx, qy)
	a = m.M
	Fn9478(m, iM)
	a = m.M
	qz = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < qz {
		goto cC
	}
	qA = qz + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = qA
	if qA != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
cC:
	qB = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < qB {
		goto cD
	}
	qC = qB + -1
	*(*int32)(unsafe.Add(a, uint32(db))) = qC
	if qC != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
cD:
	iN = 0
	if f == iN {
		sc = iN
		goto bD
	}
	qD = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < qD {
		goto cE
	}
	qE = qD + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = qE
	if qE != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
cE:
	zi = m.G22
	if f == zi {
		goto cF
	}
	zj = m.G21
	if f == zj {
		goto cF
	}
	zk = m.G5
	if f != zk {
		goto ga
	}
cF:
	zl = m.G22
	qI = base.B2i32(f == zl)
gb:
	if qI == 0 {
		goto e8
	}
	qJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < qJ {
		goto gc
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = qJ + 1
gc:
	fM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = fM
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = f
	zm = m.G1
	zn = *(*int32)(unsafe.Add(a, uint32(zm)+uint32(_consts[40])))
	g = m.Env.PyObject_VectorcallMethod(m, zn, b+272, int32(-2147483647), fM)
	a = m.M
	Fn9478(m, f)
	a = m.M
	if g != 0 {
		goto gd
	}
	ci = f
	cj = 274
	ck = fM
	goto e
f8:
	iK = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	iL = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	qt = *(*int32)(unsafe.Add(a, uint32(iL)))
	if 1073741823 < qt {
		goto ge
	}
	*(*int32)(unsafe.Add(a, uint32(iL))) = qt + 1
ge:
	qu = *(*int32)(unsafe.Add(a, uint32(iK)))
	if 1073741823 < qu {
		goto gf
	}
	*(*int32)(unsafe.Add(a, uint32(iK))) = qu + 1
gf:
	qv = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < qv {
		goto cG
	}
	qw = qv + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = qw
	if qw != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
cG:
	iM = iL
	qx = b + 272
	qy = 3
	db = iK
	goto f9
ga:
	qF = 0
	qG = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if qF <= qG {
		qI = qG
		goto gb
	}
	qH = 0
	L = qH
	N = f
	O = 273
	P = qF
	Q = qH
	goto a
gd:
	qK = *(*int32)(unsafe.Add(a, uint32(g)+4))
	zo = m.G29
	if qK == zo {
		goto gg
	}
	zp = m.G28
	if qK != zp {
		goto gh
	}
	qL = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if qL != 5 {
		dc = qL
		goto cH
	}
	qM = *(*int32)(unsafe.Add(a, uint32(g)+12))
	fN = *(*int32)(unsafe.Add(a, uint32(qM)))
	qN = *(*int32)(unsafe.Add(a, uint32(fN)))
	if 1073741823 < qN {
		iO = qM
		goto gi
	}
	*(*int32)(unsafe.Add(a, uint32(fN))) = qN + 1
	zq = *(*int32)(unsafe.Add(a, uint32(g)+12))
	iO = zq
gi:
	fO = *(*int32)(unsafe.Add(a, uint32(iO)+4))
	qO = *(*int32)(unsafe.Add(a, uint32(fO)))
	if 1073741823 < qO {
		iP = iO
		goto gj
	}
	*(*int32)(unsafe.Add(a, uint32(fO))) = qO + 1
	zr = *(*int32)(unsafe.Add(a, uint32(g)+12))
	iP = zr
gj:
	fP = *(*int32)(unsafe.Add(a, uint32(iP)+8))
	qP = *(*int32)(unsafe.Add(a, uint32(fP)))
	if 1073741823 < qP {
		iQ = iP
		goto gk
	}
	*(*int32)(unsafe.Add(a, uint32(fP))) = qP + 1
	zs = *(*int32)(unsafe.Add(a, uint32(g)+12))
	iQ = zs
gk:
	fQ = *(*int32)(unsafe.Add(a, uint32(iQ)+12))
	qQ = *(*int32)(unsafe.Add(a, uint32(fQ)))
	if 1073741823 < qQ {
		qR = iQ
		goto gl
	}
	*(*int32)(unsafe.Add(a, uint32(fQ))) = qQ + 1
	zt = *(*int32)(unsafe.Add(a, uint32(g)+12))
	qR = zt
gl:
	iR = *(*int32)(unsafe.Add(a, uint32(qR)+16))
	qS = *(*int32)(unsafe.Add(a, uint32(iR)))
	if qS <= 1073741823 {
		q2 = qS
		q3 = fP
		q4 = fQ
		iU = iR
		q5 = fO
		q6 = fN
		goto cI
	}
	dd = fP
	de = fQ
	df = iR
	dg = fO
	dh = fN
cJ:
	q7 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < q7 {
		aS = dd
		aT = de
		aU = df
		aV = dg
		aW = dh
		goto w
	}
	q8 = q7 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = q8
	if q8 == 0 {
		rf = dd
		rg = de
		rh = df
		ri = dg
		rj = dh
		rk = g
		goto cK
	}
	aS = dd
	aT = de
	aU = df
	aV = dg
	aW = dh
w:
	zJ = m.G1
	zK = *(*int32)(unsafe.Add(a, uint32(zJ)+uint32(_consts[52])))
	aA = Fn9498(m, zK)
	a = m.M
	if aA != 0 {
		goto gm
	}
	r7 = 275
	r8 = fM
	goto bF
cK:
	m.Env.X_Py_Dealloc(m, rk)
	a = m.M
	aS = rf
	aT = rg
	aU = rh
	aV = ri
	aW = rj
	goto w
gn:
	q9 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < q9 {
		goto cL
	}
	ra = q9 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ra
	if ra != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
cL:
	zB = m.G1
	zC = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(zC)+112))
	cf = m.T0[ce].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	if cf != 0 {
		goto gp
	}
	fV = 0
	dp = zB + 27185
	dq = fV
	dr = fV
	ds = fV
	dt = fV
	goto i
cM:
	dy = f
	dz = 274
	dA = 0
	dB = g
	goto h
gh:
	v = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if v != 0 {
		goto gn
	}
	goto cM
cI:
	*(*int32)(unsafe.Add(a, uint32(iU))) = q2 + 1
	dd = q3
	de = q4
	df = iU
	dg = q5
	dh = q6
	goto cJ
gq:
	fR = *(*int32)(unsafe.Add(a, uint32(g)+16))
	qX = *(*int32)(unsafe.Add(a, uint32(fR)))
	if 1073741823 < qX {
		goto gr
	}
	*(*int32)(unsafe.Add(a, uint32(fR))) = qX + 1
gr:
	fS = *(*int32)(unsafe.Add(a, uint32(g)+20))
	qY = *(*int32)(unsafe.Add(a, uint32(fS)))
	if 1073741823 < qY {
		goto gs
	}
	*(*int32)(unsafe.Add(a, uint32(fS))) = qY + 1
gs:
	fT = *(*int32)(unsafe.Add(a, uint32(g)+24))
	qZ = *(*int32)(unsafe.Add(a, uint32(fT)))
	if 1073741823 < qZ {
		goto gt
	}
	*(*int32)(unsafe.Add(a, uint32(fT))) = qZ + 1
gt:
	fU = *(*int32)(unsafe.Add(a, uint32(g)+28))
	q0 = *(*int32)(unsafe.Add(a, uint32(fU)))
	if 1073741823 < q0 {
		goto gu
	}
	*(*int32)(unsafe.Add(a, uint32(fU))) = q0 + 1
gu:
	iT = *(*int32)(unsafe.Add(a, uint32(g)+32))
	q1 = *(*int32)(unsafe.Add(a, uint32(iT)))
	if 1073741824 <= q1 {
		dd = fT
		de = fU
		df = iT
		dg = fS
		dh = fR
		goto cJ
	}
	q2 = q1
	q3 = fT
	q4 = fU
	iU = iT
	q5 = fS
	q6 = fR
	goto cI
cH:
	if dc < 6 {
		goto gv
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 5
	zu = m.G1
	zv = m.G17
	zw = *(*int32)(unsafe.Add(a, uint32(zv)))
	zx = m.Env.PyErr_Format(m, zw, zu+122329, b)
	a = m.M
	goto cM
gg:
	qT = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if qT == 5 {
		goto gq
	}
	dc = qT
	goto cH
gv:
	iS = 0
	qU = 274
	if dc < iS {
		dy = f
		dz = qU
		dA = iS
		dB = g
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dc
	qV = m.G1
	if dc == 1 {
		goto gw
	}
	qW = 27185
gx:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = qV + qW
	zy = m.G17
	zz = *(*int32)(unsafe.Add(a, uint32(zy)))
	zA = m.Env.PyErr_Format(m, zz, qV+52540, b+16)
	a = m.M
	dy = f
	dz = qU
	dA = iS
	dB = g
	goto h
gw:
	qW = 122704
	goto gx
gp:
	zD = m.G1
	iV = 0
	aR = m.T0[ce].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	if aR == 0 {
		rb = 0
		dp = zD + 122704
		dq = rb
		dr = rb
		ds = 1
		dt = iV
		goto i
	}
	zE = m.G1
	bz = m.T0[ce].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	if bz == 0 {
		dp = zE + 27185
		dq = 0
		dr = aR
		ds = 2
		dt = iV
		goto i
	}
	zF = m.G1
	cg = m.T0[ce].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	if cg == 0 {
		dp = zF + 27185
		dq = bz
		dr = aR
		ds = 3
		dt = iV
		goto i
	}
	zG = m.G1
	di = m.T0[ce].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	if di == 0 {
		dp = zG + 27185
		dq = bz
		dr = aR
		ds = 4
		dt = cg
		goto i
	}
	rc = 0
	zH = m.T0[ce].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	zI = Fn9669(m, zH, 5)
	a = m.M
	if !(rc <= zI) {
		dj = 0
		a8 = dj
		a9 = f
		ba = 274
		bb = dj
		bc = dj
		bd = di
		be = aR
		bf = v
		bg = dj
		bh = rc
		ah = cf
		bi = dj
		bj = cg
		bk = bz
		goto c
	}
	rd = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < rd {
		aS = bz
		aT = cg
		aU = di
		aV = aR
		aW = cf
		goto w
	}
	re = rd + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = re
	if re != 0 {
		aS = bz
		aT = cg
		aU = di
		aV = aR
		aW = cf
		goto w
	}
	rf = bz
	rg = cg
	rh = di
	ri = aR
	rj = cf
	rk = v
	goto cK
gm:
	zL = m.G1
	zM = *(*int32)(unsafe.Add(a, uint32(zL)+uint32(_consts[54])))
	aX = Fn9498(m, zM)
	a = m.M
	if aX == 0 {
		goto bG
	}
	zN = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	zO = m.G27
	if zN == zO {
		goto gy
	}
	dk = aX
	rp = -2147483647
	rq = aE
	iY = 0
gz:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = iY
	dl = Fn9505(m, dk, rq, rp)
	a = m.M
	Fn9478(m, iY)
	a = m.M
	rr = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < rr {
		goto cN
	}
	rs = rr + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = rs
	if rs != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
cN:
	if dl == 0 {
		goto bG
	}
	zP = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	zQ = m.G27
	if zP == zQ {
		goto gA
	}
	i1 = 0
	rx = cw
	ry = -2147483643
	dm = aA
gB:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = i1
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = dl
	rz = Fn9505(m, dm, rx, ry)
	a = m.M
	Fn9478(m, i1)
	a = m.M
	rA = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < rA {
		goto cO
	}
	rB = rA + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = rB
	if rB != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
cO:
	rC = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < rC {
		goto cP
	}
	rD = rC + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = rD
	if rD != 0 {
		goto cP
	}
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
cP:
	if rz != 0 {
		goto gC
	}
	r7 = 275
	r8 = 0
	goto bF
gy:
	iW = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	iX = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	rl = *(*int32)(unsafe.Add(a, uint32(iX)))
	if 1073741823 < rl {
		goto gD
	}
	*(*int32)(unsafe.Add(a, uint32(iX))) = rl + 1
gD:
	rm = *(*int32)(unsafe.Add(a, uint32(iW)))
	if 1073741823 < rm {
		goto gE
	}
	*(*int32)(unsafe.Add(a, uint32(iW))) = rm + 1
gE:
	rn = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < rn {
		goto cQ
	}
	ro = rn + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = ro
	if ro != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
cQ:
	dk = iW
	rp = 2
	rq = b + 272
	iY = iX
	goto gz
gA:
	iZ = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	i0 = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	rt = *(*int32)(unsafe.Add(a, uint32(i0)))
	if 1073741823 < rt {
		goto gF
	}
	*(*int32)(unsafe.Add(a, uint32(i0))) = rt + 1
gF:
	ru = *(*int32)(unsafe.Add(a, uint32(iZ)))
	if 1073741823 < ru {
		goto gG
	}
	*(*int32)(unsafe.Add(a, uint32(iZ))) = ru + 1
gG:
	rv = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < rv {
		goto cR
	}
	rw = rv + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = rw
	if rw != 0 {
		goto cR
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
cR:
	i1 = i0
	rx = b + 272
	ry = 6
	dm = iZ
	goto gB
gC:
	rE = 0
	Fn9478(m, rE)
	a = m.M
	rF = rE
	rG = f
	rH = aS
	rI = aU
	rJ = rz
	rK = aT
	rL = aV
	rM = aW
	goto b8
e9:
	jc = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	jd = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	rO = *(*int32)(unsafe.Add(a, uint32(jd)))
	if 1073741823 < rO {
		goto gH
	}
	*(*int32)(unsafe.Add(a, uint32(jd))) = rO + 1
gH:
	rP = *(*int32)(unsafe.Add(a, uint32(jc)))
	if 1073741823 < rP {
		goto gI
	}
	*(*int32)(unsafe.Add(a, uint32(jc))) = rP + 1
gI:
	rQ = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < rQ {
		goto cS
	}
	rR = rQ + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = rR
	if rR != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
cS:
	rS = 1
	rT = b + 272
	fW = jd
	ch = jc
	goto fa
fd:
	fX = 0
	Fn9550(m, dn, fX, fX, fX)
	a = m.M
	r3 = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < r3 {
		ci = f
		cj = rN
		ck = fX
		goto e
	}
	r4 = r3 + -1
	*(*int32)(unsafe.Add(a, uint32(dn))) = r4
	r5 = 277
	o = 0
	if r4 == o {
		g8 = o
		g9 = f
		ha = r5
		hb = o
		hc = o
		hd = o
		he = o
		hf = dn
		hg = o
		hh = o
		hi = o
		hj = o
		goto k
	}
	ai = o
	aj = b
	ak = o
	al = f
	am = d
	an = r5
	ao = o
	ap = o
	aq = o
	ar = o
	as = o
	at = o
	au = o
	av = o
	goto b
ax:
	Ae = m.G1
	Af = *(*int32)(unsafe.Add(a, uint32(Ae)+uint32(_consts[32])))
	a2 = Fn9498(m, Af)
	a = m.M
	if a2 == 0 {
		goto cT
	}
	Ag = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	Ah = m.G27
	if Ag == Ah {
		goto gJ
	}
	dw = a2
	sL = cw
	jk = 0
	sM = -2147483644
gK:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = dv
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = jk
	sN = Fn9505(m, dw, sL, sM)
	a = m.M
	Fn9478(m, jk)
	a = m.M
	sO = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < sO {
		goto cU
	}
	sP = sO + -1
	*(*int32)(unsafe.Add(a, uint32(dw))) = sP
	if sP != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, dw)
	a = m.M
cU:
	if sN == 0 {
		goto cT
	}
	dx = 0
	Fn9478(m, dx)
	a = m.M
	e2 = X
	e3 = b
	e4 = dv
	e5 = e
	e6 = d
	e7 = dx
	e8 = u
	e9 = sN
	fa = dx
	fb = dx
	fc = dx
	fd = s
	fe = Y
	ff = W
	goto x
ej:
	sE = m.G5
	sF = *(*int32)(unsafe.Add(a, uint32(sE)))
	if 1073741823 < sF {
		dv = sE
		goto ax
	}
	sG = m.G5
	*(*int32)(unsafe.Add(a, uint32(sG))) = sF + 1
	dv = sG
	goto ax
ek:
	z9 = m.G1
	Aa = *(*int32)(unsafe.Add(a, uint32(z9)+uint32(_consts[55])))
	a0 = Fn9689(m, cl, Aa, 255)
	a = m.M
	if a0 == 0 {
		sy = 0
		uA = X
		uB = e
		uC = 254
		uD = u
		uE = s
		uF = sy
		uG = Y
		uH = W
		uI = cl
		uJ = sy
		goto aK
	}
	sz = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < sz {
		goto cV
	}
	sA = sz + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = sA
	if sA != 0 {
		goto cV
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
cV:
	Ab = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	Ac = m.G25
	if Ab != Ac {
		goto gL
	}
	A7 = *(*float64)(unsafe.Add(a, uint32(a0)+8))
	kR = A7
gM:
	if base.F64_ne(kR, float64(-1)) != 0 {
		goto cW
	}
	Ad = m.Env.PyErr_Occurred(m)
	a = m.M
	if Ad == 0 {
		goto cW
	}
	a1 = 0
	ej = X
	ek = e
	el = 254
	em = a1
	en = u
	eo = a1
	ep = a1
	eq = s
	er = a1
	es = a1
	et = a1
	eu = a1
	ev = Y
	ew = W
	ex = a1
	ey = a0
	goto P
gL:
	A8 = m.Env.PyFloat_AsDouble(m, a0)
	a = m.M
	kR = A8
	goto gM
cW:
	sB = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < sB {
		goto cX
	}
	sC = sB + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = sC
	if sC != 0 {
		goto cX
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
cX:
	sD = m.Env.PyFloat_FromDouble(m, kR)
	a = m.M
	if sD != 0 {
		dv = sD
		goto ax
	}
	jl = 0
	jm = 254
	goto ap
cT:
	kE = X
	kF = b
	kG = dv
	kH = e
	kI = d
	kJ = 257
	kK = u
	kL = 0
	kM = s
	kN = Y
	kO = W
	goto aC
gJ:
	ji = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	jj = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	sH = *(*int32)(unsafe.Add(a, uint32(jj)))
	if 1073741823 < sH {
		goto gN
	}
	*(*int32)(unsafe.Add(a, uint32(jj))) = sH + 1
gN:
	sI = *(*int32)(unsafe.Add(a, uint32(ji)))
	if 1073741823 < sI {
		goto gO
	}
	*(*int32)(unsafe.Add(a, uint32(ji))) = sI + 1
gO:
	sJ = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < sJ {
		goto cY
	}
	sK = sJ + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = sK
	if sK != 0 {
		goto cY
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
cY:
	dw = ji
	sL = b + 272
	jk = jj
	sM = 5
	goto gK
d2:
	s8 = s7 + -1
	*(*int32)(unsafe.Add(a, uint32(dD))) = s8
	s9 = 242
	t = 0
	if s8 == t {
		g8 = t
		g9 = c
		ha = s9
		hb = t
		hc = r
		hd = t
		he = t
		hf = dD
		hg = t
		hh = k
		hi = t
		hj = t
		goto k
	}
	ai = t
	aj = b
	ak = t
	al = c
	am = d
	an = s9
	ao = t
	ap = r
	aq = t
	ar = t
	as = t
	at = k
	au = t
	av = t
	goto b
d0:
	jB = 0
	tb = 242
	if dE < jB {
		jM = tb
		jN = jB
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dE
	tc = m.G1
	if dE == 1 {
		goto gP
	}
	td = 27185
gQ:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = tc + td
	AB = m.G17
	AC = *(*int32)(unsafe.Add(a, uint32(AB)))
	AD = m.Env.PyErr_Format(m, AC, tc+52540, b+192)
	a = m.M
	jM = tb
	jN = jB
	goto ae
gP:
	td = 122704
	goto gQ
dV:
	AG = m.G1
	co = m.T0[gj].(func(*base.Module, int32) int32)(m, C)
	a = m.M
	if co == 0 {
		jJ = AG + 122704
		jK = 1
		jL = 0
		goto ag
	}
	AH = m.G1
	dI = m.T0[gj].(func(*base.Module, int32) int32)(m, C)
	a = m.M
	if dI == 0 {
		jJ = AH + 27185
		jK = 2
		jL = co
		goto ag
	}
	tp = 0
	AI = m.T0[gj].(func(*base.Module, int32) int32)(m, C)
	a = m.M
	AJ = Fn9669(m, AI, 3)
	a = m.M
	if !(tp <= AJ) {
		dJ = 0
		a8 = tp
		a9 = c
		ba = 242
		bb = r
		bc = k
		bd = dJ
		be = C
		bf = dJ
		bg = dJ
		bh = dJ
		ah = co
		bi = cn
		bj = dJ
		bk = dI
		goto c
	}
	tq = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < tq {
		ad = cn
		ae = dI
		af = co
		goto g
	}
	tr = tq + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = tr
	if tr != 0 {
		ad = cn
		ae = dI
		af = co
		goto g
	}
	ts = cn
	tt = dI
	tu = co
	tv = C
	goto bc
dQ:
	tw = 0
	tx = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if tw <= tx {
		ty = tx
		goto dR
	}
	gk = tw
	gl = 243
	goto ah
ay:
	AY = m.G1
	AZ = *(*int32)(unsafe.Add(a, uint32(AY)+uint32(_consts[32])))
	a5 = Fn9498(m, AZ)
	a = m.M
	if a5 == 0 {
		goto cZ
	}
	A0 = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	A1 = m.G27
	if A0 == A1 {
		goto gR
	}
	dM = a5
	tO = cw
	tP = -2147483644
	jI = 0
gS:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = dL
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = jI
	tQ = Fn9505(m, dM, tO, tP)
	a = m.M
	Fn9478(m, jI)
	a = m.M
	tR = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < tR {
		goto c0
	}
	tS = tR + -1
	*(*int32)(unsafe.Add(a, uint32(dM))) = tS
	if tS != 0 {
		goto c0
	}
	m.Env.X_Py_Dealloc(m, dM)
	a = m.M
c0:
	if tQ == 0 {
		goto cZ
	}
	dN = 0
	Fn9478(m, dN)
	a = m.M
	e2 = ad
	e3 = b
	e4 = dL
	e5 = c
	e6 = d
	e7 = dN
	e8 = r
	e9 = tQ
	fa = dN
	fb = dN
	fc = dN
	fd = k
	fe = ae
	ff = af
	goto x
dS:
	tH = m.G5
	tI = *(*int32)(unsafe.Add(a, uint32(tH)))
	if 1073741823 < tI {
		dL = tH
		goto ay
	}
	tJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(tJ))) = tI + 1
	dL = tJ
	goto ay
dT:
	jF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = jF
	AQ = m.G1
	AR = *(*int32)(unsafe.Add(a, uint32(AQ)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = AR
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = dK
	AS = m.G24
	cp = Fn9505(m, AS, b+276, -2147483646)
	a = m.M
	Fn9478(m, jF)
	a = m.M
	tA = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < tA {
		goto c1
	}
	tB = tA + -1
	*(*int32)(unsafe.Add(a, uint32(dK))) = tB
	if tB != 0 {
		goto c1
	}
	m.Env.X_Py_Dealloc(m, dK)
	a = m.M
c1:
	if cp == 0 {
		gk = jF
		gl = tz
		goto ah
	}
	AT = m.G1
	AU = *(*int32)(unsafe.Add(a, uint32(AT)+uint32(_consts[55])))
	a4 = Fn9689(m, cp, AU, 255)
	a = m.M
	if a4 == 0 {
		aC = 0
		jP = ad
		jQ = aC
		jR = c
		jS = 244
		jT = r
		jU = aC
		jV = aC
		jW = k
		jX = aC
		jY = aC
		jZ = aC
		j0 = aC
		j1 = ae
		j2 = af
		j3 = aC
		ei = cp
		j4 = aC
		goto Q
	}
	tC = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < tC {
		goto c2
	}
	tD = tC + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = tD
	if tD != 0 {
		goto c2
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
c2:
	AV = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	AW = m.G25
	if AV != AW {
		goto gT
	}
	A9 = *(*float64)(unsafe.Add(a, uint32(a4)+8))
	kS = A9
gU:
	if base.F64_ne(kS, float64(-1)) != 0 {
		goto c3
	}
	AX = m.Env.PyErr_Occurred(m)
	a = m.M
	if AX == 0 {
		goto c3
	}
	cq = 0
	a8 = ad
	a9 = c
	ba = 244
	bb = r
	bc = k
	bd = cq
	be = cq
	bf = cq
	bg = ae
	bh = af
	ah = a4
	bi = cq
	bj = cq
	bk = cq
	goto c
gT:
	Ba = m.Env.PyFloat_AsDouble(m, a4)
	a = m.M
	kS = Ba
	goto gU
c3:
	tE = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < tE {
		goto c4
	}
	tF = tE + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = tF
	if tF != 0 {
		goto c4
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
c4:
	tG = m.Env.PyFloat_FromDouble(m, kS)
	a = m.M
	if tG != 0 {
		dL = tG
		goto ay
	}
	gk = 0
	gl = 244
	goto ah
cZ:
	kE = ad
	kF = b
	kG = dL
	kH = c
	kI = d
	kJ = 247
	kK = r
	kL = 0
	kM = k
	kN = ae
	kO = af
	goto aC
gR:
	jG = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	jH = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	tK = *(*int32)(unsafe.Add(a, uint32(jH)))
	if 1073741823 < tK {
		goto gV
	}
	*(*int32)(unsafe.Add(a, uint32(jH))) = tK + 1
gV:
	tL = *(*int32)(unsafe.Add(a, uint32(jG)))
	if 1073741823 < tL {
		goto gW
	}
	*(*int32)(unsafe.Add(a, uint32(jG))) = tL + 1
gW:
	tM = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < tM {
		goto c5
	}
	tN = tM + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = tN
	if tN != 0 {
		goto c5
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
c5:
	dM = jG
	tO = b + 272
	tP = 5
	jI = jH
	goto gS
c9:
	uW = *(*int32)(unsafe.Add(a, uint32(bL)))
	if !(uW <= 1073741823) {
		ai = bC
		aj = b
		ak = kl
		al = bD
		am = d
		an = bE
		ao = bF
		ap = bG
		aq = bI
		ar = bK
		as = bM
		at = bJ
		au = bN
		av = bO
		goto b
	}
	uX = uW + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = uX
	if uX != 0 {
		ai = bC
		aj = b
		ak = kl
		al = bD
		am = d
		an = bE
		ao = bF
		ap = bG
		aq = bI
		ar = bK
		as = bM
		at = bJ
		au = bN
		av = bO
		goto b
	}
	g8 = bC
	g9 = bD
	ha = bE
	hb = bF
	hc = bG
	hd = bI
	he = bK
	hf = bL
	hg = bM
	hh = bJ
	hi = bN
	hj = bO
	goto k
}
func Fn9713(m *base.Module, l0 int32) int32 {
	a := m.M
	var nV, c, nW, d6, nX, nY, nZ, d7, d8, cr, c0, d9, ea, eb, ec, ed int32
	var ee, c1, n0, n1, n2, n3, c2, ef, c3, eg, n4, eh, c4, n5, ei, n6 int32
	var ej, ek, el, em, en, eo, ep, c5, H, b3, eq, er, c6, n7, n8, be int32
	var cs, aA, n9, oa, es, et, ob, eu, ev, c7, b4, oc, od, c8, ct, c9 int32
	var da, cu, cv, db, cw, dc, dd, oe, of, ew, ex, cx, og, cy, ey, ez int32
	var oh, eA, eB, oi, aB, eC, oj, eD, ok, eE, ol, eF, om, eG, on, eH int32
	var oo, eI, eJ, eK, de, eL, op, oq, or, eM, b5, os, eN, df, ot, eO int32
	var ou, eP, ov, ow, eQ, b6, eR, eS, eT, eU, ox, oy, eV, oz, oA, oB int32
	var oC, dg, oD, oE, oF, oG, dh, oH, oI, eW, oJ, oK, K, cz, oL, oM int32
	var oN, oO, oP, di, bf, dj, eX, oQ, oR, oS, eY, eZ, e0, oT, b7, oU int32
	var aC, e1, oV, e2, bg, e3, oW, oX, oY, e4, e5, e6, e7, ad, oZ, o0 int32
	var o1, o2, o3, o4, o5, o6, bh, aj, o7, o8, o9, pa, pb, pc, pd, dk int32
	var e8, bi, pe, pf, pg, e9, fa, fb, fc, fd, dl, ph, pi, pj, U, fe int32
	var ff, cA, fg, bj, fh, pk, pl, pm, fi, fj, bk, fk, pn, po, pp, fl int32
	var fm, fn, fo, fp, pq, V, fq, fr, cB, fs, bl, ft, pr, ps, pt, fu int32
	var fv, bm, fw, pu, pv, pw, fx, fy, fz, fA, fB, px, fC, py, aD, fD int32
	var pz, fE, bn, fF, pA, pB, pC, fG, fH, fI, fJ, fK, pD, L, pE, aE int32
	var fL, pF, fM, bo, fN, pG, pH, pI, fO, fP, fQ, fR, pJ, pK, W, pL int32
	var pM, pN, pO, fS, fT, fU, fV, fW, fX, pP, pQ, aF, fY, pR, fZ, bp int32
	var f0, pS, pT, pU, f1, f2, f3, f4, f5, pV, pW, aG, f6, pX, f7, bq int32
	var f8, pY, pZ, p0, f9, ga, gb, gc, gd, p1, p2, aH, ge, p3, gf, br int32
	var gg, p4, p5, p6, gh, gi, gj, gk, p7, p8, ak, gl, p9, qa, gm, qb int32
	var qc, qd, aI, gn, gp, gq, dm, gr, qe, qf, qg, gs, gt, qh, qi, bs int32
	var E, gu, gv, gw, cC, z, dn, gx, gy, do, C, gz, gA, gB, qj, y int32
	var qk, ql, gC, gD, bt, dp, qm, qn, ae, N, gE, gF, qo, qp, qq, gG int32
	var gH, qr, qs, qt, gI, b8, qu, qv, qw, qx, aJ, qy, b9, gJ, aK, gK int32
	var gL, gM, gN, qz, qA, qB, gO, qC, qD, gP, gQ, gR, gS, dq, dr, qE int32
	var qF, bu, X, gT, gU, qG, qH, qI, gV, gW, qJ, qK, qL, gX, gY, qM int32
	var qN, qO, ds, ca, qP, qQ, qR, qS, aL, qT, cb, gZ, aM, g0, g1, g2 int32
	var g3, qU, qV, qW, g4, qX, qY, g5, g6, g7, g8, g9, qZ, q0, aN, q1 int32
	var ha, hb, q2, q3, q4, hc, hd, he, hf, hg, hh, hi, hj, q5, q6, bv int32
	var q7, q8, bw, cc, hk, hl, hm, hn, q9, ra, rb, ho, hp, hq, dt, rc int32
	var rd, re, rf, rg, rh, bx, ri, F, hr, hs, ht, G, hu, hv, hw, I int32
	var du, hx, hy, hz, rj, B, hA, rk, rl, hB, hC, rm, rn, ro, cD, rp int32
	var rq, hD, hE, rr, rs, rt, cE, ru, rv, hF, hG, rw, rx, ry, cF, rz int32
	var rA, hH, hI, hJ, hK, rB, rC, aO, rD, hL, rE, rF, rG, hM, hN, hO int32
	var hP, hQ, hR, hS, hT, rH, rI, Y, rJ, rK, rL, rM, hU, hV, dv, hW int32
	var hX, hY, hZ, rN, rO, aP, rP, h0, by, h1, rQ, rR, rS, h2, h3, h4 int32
	var h5, rT, rU, bz, D, h6, h7, h8, o, h9, ia, t, p, rV, rW, rX int32
	var rY, r, ib, ic, rZ, q, r0, r1, id, ie, d, ig, r2, r3, r4, ih int32
	var r5, r6, r7, ii, r8, r9, sa, ij, sb, sc, sd, ik, se, sf, sg, il int32
	var sh, si, sj, im, sk, sl, sm, in, sn, so, sp, io, sq, sr, ss, ip int32
	var st, su, sv, iq, sw, sx, sy, ir, sz, sA, sB, is, sC, sD, sE, it int32
	var sF, sG, sH, iu, sI, sJ, sK, iv, sL, sM, sN, iw, sO, sP, sQ, ix int32
	var sR, sS, sT, iy, sU, sV, sW, iz, sX, sY, sZ, iA, s0, s1, s2, iB int32
	var s3, s4, s5, iC, s6, s7, s8, iD, s9, ta, tb, iE, tc, td, te, iF int32
	var tf, tg, th, iG, ti, tj, tk, tl, tm, tn, iH, to, tp, iI, iJ, iK int32
	var tq, tr, aQ, ts, iL, tt, tu, tv, iM, iN, iO, iP, iQ, iR, iS, iT int32
	var iU, iV, iW, tw, tx, ty, tz, dw, dx, tA, iX, tB, b, s, iY, iZ int32
	var tC, tD, tE, i0, i1, tF, tG, tH, i2, i3, tI, tJ, tK, i4, i5, tL int32
	var tM, tN, i6, i7, tO, tP, tQ, i8, i9, tR, tS, tT, ja, jb, tU, tV int32
	var tW, jc, jd, tX, tY, tZ, je, jf, t0, t1, t2, jg, jh, t3, t4, t5 int32
	var ji, jj, t6, t7, t8, jk, jl, t9, ua, ub, jm, jn, uc, ud, ue, jo int32
	var jp, uf, ug, uh, jq, jr, ui, uj, uk, js, jt, ul, um, un, ju, jv int32
	var uo, up, uq, jw, jx, ur, us, ut, jy, jz, uu, uv, uw, jA, jB, ux int32
	var uy, uz, jC, jD, uA, uB, uC, jE, jF, uD, uE, uF, jG, jH, uG, uH int32
	var uI, jI, jJ, uJ, uK, uL, jK, jL, uM, uN, uO, jM, jN, uP, uQ, uR int32
	var jO, jP, uS, uT, uU, jQ, jR, uV, uW, uX, jS, jT, uY, uZ, u0, u1 int32
	var u2, u3, jU, u4, u5, jV, jW, jX, jY, u6, u7, u8, jZ, u9, va, vb int32
	var vc, j0, j1, vd, ve, vf, j2, vg, vh, vi, vj, j3, j4, vk, vl, vm int32
	var j5, vn, vo, vp, vq, j6, j7, vr, vs, vt, j8, vu, vv, vw, vx, j9 int32
	var ka, vy, vz, kb, kc, kd, vA, vB, ke, kf, vC, vD, vE, kg, vF, vG int32
	var vH, vI, kh, ki, vJ, vK, vL, kj, vM, vN, vO, vP, kk, cG, dy, vQ int32
	var vR, al, vS, kl, vT, km, vU, vV, am, kn, ko, vW, vX, vY, kp, vZ int32
	var v0, kq, kr, ks, kt, v1, v2, v3, ku, v4, v5, v6, v7, kv, kw, v8 int32
	var v9, wa, kx, wb, wc, wd, we, ky, kz, wf, wg, wh, kA, wi, wj, wk int32
	var wl, kB, kC, wm, wn, wo, kD, wp, wq, wr, ws, kE, dz, kF, aR, wt int32
	var wu, wv, kG, ww, wx, kH, kI, kJ, kK, wy, wz, wA, kL, wB, wC, wD int32
	var wE, kM, dA, kN, aS, wF, wG, wH, kO, wI, wJ, kP, kQ, kR, kS, wK int32
	var wL, wM, kT, wN, wO, wP, wQ, kU, kV, wR, wS, wT, kW, wU, wV, wW int32
	var wX, kX, dB, kY, wY, wZ, aT, w0, w1, w2, kZ, w3, w4, k0, k1, k2 int32
	var k3, w5, w6, w7, k4, w8, w9, xa, xb, k5, k6, xc, xd, k7, k8, k9 int32
	var xe, xf, la, dC, lb, aU, xg, xh, xi, lc, xj, xk, ld, le, lf, lg int32
	var dD, dE, xl, xm, an, xn, lh, xo, li, xp, xq, ao, lj, lk, xr, xs int32
	var xt, ll, xu, xv, lm, ln, lo, lp, lq, lr, dF, xw, xx, ap, xy, ls int32
	var xz, lt, xA, xB, aq, lu, lv, xC, xD, xE, lw, xF, xG, lx, ly, lz int32
	var lA, lB, lC, aV, xH, xI, xJ, lD, xK, xL, lE, lF, lG, lH, xM, xN int32
	var xO, lI, xP, xQ, xR, xS, lJ, lK, xT, xU, xV, lL, xW, xX, xY, xZ int32
	var lM, lN, x0, x1, lO, lP, lQ, x2, x3, lR, lS, x4, x5, x6, lT, x7 int32
	var x8, x9, ya, lU, lV, yb, yc, lW, lX, lY, yd, ye, lZ, dG, bA, O int32
	var l1, l2, yf, yg, yh, dH, l3, yi, yj, yk, cd, yl, ym, yn, yo, ar int32
	var yp, ce, aW, l4, l5, yq, yr, ys, l6, yt, yu, l7, l8, l9, ma, bB int32
	var P, mb, mc, yv, yw, yx, dI, md, yy, yz, yA, cf, yB, yC, yD, yE int32
	var as, yF, cg, aX, me, mf, yG, yH, yI, mg, yJ, yK, mh, mi, mj, mk int32
	var ml, yL, yM, mm, yN, aY, yO, mn, mo, yP, yQ, yR, mp, mq, mr, ms int32
	var Q, mt, dJ, mu, yS, yT, yU, mv, mw, yV, yW, yX, dK, ch, yY, yZ int32
	var y0, y1, at, y2, ci, mx, my, y3, y4, y5, mz, mA, R, mB, mC, y6 int32
	var y7, y8, mD, mE, y9, za, zb, mF, mG, zc, zd, ze, mH, mI, zf, zg int32
	var zh, dL, cj, zi, zj, zk, zl, au, zm, ck, mJ, mK, zn, zo, zp, mL int32
	var mM, J, mN, cH, mO, zq, zr, zs, mP, mQ, zt, zu, zv, mR, mS, zw int32
	var zx, zy, dM, cl, zz, zA, zB, zC, av, zD, cm, mT, mU, zE, zF, zG int32
	var mV, mW, bC, mX, mY, zH, zI, zJ, mZ, m0, cn, dN, dO, dP, m1, m2 int32
	var m3, m4, dQ, m5, m6, m7, dR, aw, ax, ay, cI, cJ, cK, m8, af, ag int32
	var ah, m9, A, co, cp, cq, na, aZ, Z, aa, ab, ac, nb, nc, nd, cL int32
	var ne, nf, ng, cM, nh, ni, a0, a1, a2, a3, nj, nk, nl, bD, bE, bF int32
	var bG, bH, bI, nm, nn, no, np, nq, nr, cN, cO, cP, cQ, ns, S, T int32
	var nt, a4, a5, a6, u, v, w, x, nu, f, g, h, i, e, j, nv int32
	var nw, a7, bJ, az, bK, bL, bM, bN, bO, bP, nx, ny, dS, dT, dU, dV int32
	var dW, dX, dY, bQ, bR, bS, bT, bU, bV, bW, nz, nA, bX, bY, bZ, b0 int32
	var b1, b2, cR, cS, cT, cU, cV, cW, cX, nB, nC, a8, a9, ba, bb, bc int32
	var bd, nD, nE, nF, nG, nH, nI, cY, nJ, nK, nL, dZ, d0, nM, nN, zK int32
	var zL, zM, d1, d2, nO, nP, l, k, n, zN, nQ, zO, zP, d3, nR, cZ int32
	var zQ, nS, nT, zR, zS, zT, zU, ai, zV, zW, nU, d4, d5 int32
	var zX, zY, zZ int64
	_, _, _, _, _, _, _, _, _, _, _, _ = n4, qy, qT, q1, rD, ts, yp, yF, yO, y2, zm, zD
	nV = m.G0
	c = nV - 256
	m.G0 = c
	nW = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(nW)+uint32(_consts[56])))
	if d6 == 0 {
		goto bu
	}
	if d6 != l0 {
		goto bv
	}
	d4 = 0
	d5 = c
K:
	m.G0 = d5 + 256
	return d4
bu:
	d7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < d7 {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = d7 + 1
bw:
	d8 = m.G1
	*(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[56]))) = l0
	cr = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[57]))) = cr
	c0 = 0
	if cr != 0 {
		goto bx
	}
	l = c0
	k = c
	n = 1
b:
	zN = m.G1
	nQ = *(*int32)(unsafe.Add(a, uint32(zN)+uint32(_consts[56])))
	if nQ == 0 {
		goto by
	}
	zO = m.G1
	zP = *(*int32)(unsafe.Add(a, uint32(zO)+uint32(_consts[57])))
	if l^1|base.B2i32(zP == 0) != 0 {
		cZ = nQ
		goto bz
	}
	d3 = m.G1
	Fn9731(m, d3+56233, n, d3+3107)
	a = m.M
	nR = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[56])))
	if nR == 0 {
		ai = k
		goto i
	}
	cZ = nR
bz:
	zQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(zQ)+uint32(_consts[56]))) = 0
	nS = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < nS {
		ai = k
		goto i
	}
	nT = nS + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = nT
	if nT != 0 {
		ai = k
		goto i
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
	ai = k
i:
	zV = m.G1
	zW = *(*int32)(unsafe.Add(a, uint32(zV)+uint32(_consts[56])))
	if zW != 0 {
		goto bA
	}
	nU = -1
bB:
	d4 = nU
	d5 = ai
	goto K
bv:
	nX = m.G1
	nY = m.G6
	nZ = *(*int32)(unsafe.Add(a, uint32(nY)))
	m.Env.PyErr_SetString(m, nZ, nX+120687)
	a = m.M
	d4 = -1
	d5 = c
	goto K
bx:
	d9 = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < d9 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = d9 + 1
bC:
	ea = m.G1
	eb = m.Env.PyImport_AddModuleRef(m, ea+19450)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[58]))) = eb
	if eb == 0 {
		l = c0
		k = c
		n = 1
		goto b
	}
	ec = m.G1
	ed = m.Env.PyImport_AddModuleRef(m, ec+62459)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[59]))) = ed
	if ed == 0 {
		l = c0
		k = c
		n = 1
		goto b
	}
	ee = 0
	c1 = m.G1
	n0 = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[56])))
	n1 = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[58])))
	n2 = m.Env.PyObject_SetAttrString(m, n0, c1+93996, n1)
	a = m.M
	if !(ee <= n2) {
		l = ee
		k = c
		n = 1
		goto b
	}
	n3 = m.G7
	c2 = *(*int32)(unsafe.Add(a, uint32(n3)))
	if c2&-65536 == 51314688 {
		goto bD
	}
	ef = 16
	*(*int32)(unsafe.Add(a, uint32(c+32))) = int32(uint32(c2) >> 24)
	*(*int32)(unsafe.Add(a, uint32(c+36))) = int32(uint32(c2)>>(uint(ef)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 64424509443
	c3 = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c3 + 56238
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = c3 + 53884
	eg = c + 48
	n4 = m.Env.PyOS_snprintf(m, eg, int32(200), c3+71310, c+ef)
	a = m.M
	eh = 1
	c4 = 0
	n5 = m.Env.PyErr_WarnEx(m, c4, eg, eh)
	a = m.M
	if n5 < c4 {
		l = c4
		k = c
		n = eh
		goto b
	}
bD:
	ei = 0
	n6 = m.G1
	ej = m.Env.PyTuple_New(m, ei)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n6)+uint32(_consts[60]))) = ej
	if ej == 0 {
		l = ei
		k = c
		n = 1
		goto b
	}
	ek = 0
	el = m.G1
	em = m.Env.PyBytes_FromStringAndSize(m, el+122704, ek)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[61]))) = em
	if em == 0 {
		l = ek
		k = c
		n = 1
		goto b
	}
	en = 0
	eo = m.G1
	ep = m.Env.PyUnicode_FromStringAndSize(m, eo+122704, en)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[62]))) = ep
	if ep == 0 {
		l = en
		k = c
		n = 1
		goto b
	}
	c5 = 0
	H = m.Env.PyBytes_FromStringAndSize(m, c5, int32(2620))
	a = m.M
	if H == c5 {
		l = c5
		k = c
		n = 1
		goto b
	}
	b3 = H + 16
	eq = 0
	er = eq
	c6 = eq
bE:
	n7 = m.G1
	n8 = int32(*(*uint8)(unsafe.Add(a, uint32(n7+665392+c6))))
	be = er
	cs = n8 | 65280
	aA = c6 + 1
bF:
	if cs&1 == 0 {
		goto bG
	}
	n9 = m.G1
	oa = int32(*(*uint8)(unsafe.Add(a, uint32(n9+665392+aA))))
	*(*uint8)(unsafe.Add(a, uint32(b3+be))) = uint8(oa)
	es = 1
	cu = be + es
	cv = aA + es
bH:
	if 2620 <= uint32(cu) {
		goto bI
	}
	if cs&512 == 0 {
		er = cu
		c6 = cv
		goto bE
	}
	be = cu
	cs = int32(uint32(cs) >> 1)
	aA = cv
	goto bF
bI:
	if cv != 1830 {
		goto bJ
	}
	db = 0
	cw = db
	dc = db
	dd = db
bK:
	oe = m.G1
	of = int32(*(*uint8)(unsafe.Add(a, uint32(oe+664720+cw))))
	ew = of & 63
	ex = 0
	cx = m.Env.PyUnicode_DecodeUTF8(m, b3+dc, ew, ex)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = cx
	if cx == ex {
		cy = cx
		goto L
	}
	if uint32(dd) < 30 {
		cy = cx
		goto L
	}
	m.Env.PyUnicode_InternInPlace(m, c+48)
	a = m.M
	og = *(*int32)(unsafe.Add(a, uint32(c)+48))
	cy = og
L:
	if cy != 0 {
		goto bL
	}
	ey = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ey {
		goto M
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ez
	if ez != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
M:
	l = 0
	k = c
	n = 1
	goto b
bG:
	et = aA + 2
	ob = m.G1
	eu = ob + 665392 + aA
	ev = int32(*(*int8)(unsafe.Add(a, uint32(eu))))
	c7 = ev & 255
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(eu+1))))
	if ev <= -1 {
		goto bM
	}
	c8 = et
	ct = b4
	c9 = c7
N:
	da = ct + 3
	if da == 0 {
		goto bN
	}
	base.MemoryCopy(m, b3+be, b3+(be-(c9+ct))+-3, da)
bN:
	cu = da + be
	cv = c8
	goto bH
bM:
	if !(base.I32_extend8_s(b4) < 0) {
		c8 = et
		ct = b4 & 31
		c9 = b4<<2&384 + c7
		goto N
	}
	oc = m.G1
	od = int32(*(*uint8)(unsafe.Add(a, uint32(oc+665392+aA+2))))
	c8 = aA + 3
	ct = od
	c9 = b4<<7&16256 + c7
	goto N
bJ:
	zK = m.G1
	zL = m.G6
	zM = *(*int32)(unsafe.Add(a, uint32(zL)))
	m.Env.PyErr_SetString(m, zM, zK+70322)
	a = m.M
	d1 = 0
	d2 = 1
	nO = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < nO {
		l = d1
		k = c
		n = d2
		goto b
	}
	nP = nO + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = nP
	if nP != 0 {
		l = d1
		k = c
		n = d2
		goto b
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	l = d1
	k = c
	n = d2
	goto b
bO:
	oi = m.G1
	aB = b3 + eA
	eC = m.Env.PyBytes_FromStringAndSize(m, aB, int32(166))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(oi)+uint32(_consts[63]))) = eC
	if eC == 0 {
		goto k
	}
	oj = m.G1
	eD = m.Env.PyBytes_FromStringAndSize(m, aB+166, int32(7))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(oj)+uint32(_consts[64]))) = eD
	if eD == 0 {
		goto k
	}
	ok = m.G1
	eE = m.Env.PyBytes_FromStringAndSize(m, aB+173, int32(7))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ok)+uint32(_consts[65]))) = eE
	if eE == 0 {
		goto k
	}
	ol = m.G1
	eF = m.Env.PyBytes_FromStringAndSize(m, aB+180, int32(11))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ol)+uint32(_consts[66]))) = eF
	if eF == 0 {
		goto k
	}
	om = m.G1
	eG = m.Env.PyBytes_FromStringAndSize(m, aB+191, int32(114))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(om)+uint32(_consts[67]))) = eG
	if eG == 0 {
		goto k
	}
	on = m.G1
	eH = m.Env.PyBytes_FromStringAndSize(m, aB+305, int32(63))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(on)+uint32(_consts[68]))) = eH
	if eH == 0 {
		goto k
	}
	oo = m.G1
	eI = m.Env.PyBytes_FromStringAndSize(m, aB+368, int32(104))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(oo)+uint32(_consts[69]))) = eI
	if eI == 0 {
		goto k
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eJ {
		goto O
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eK
	if eK != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
O:
	de = 152
bP:
	eL = 1
	op = m.G1
	oq = *(*int32)(unsafe.Add(a, uint32(op+994756+de)))
	or = m.Env.PyObject_Hash(m, oq)
	a = m.M
	if or == -1 {
		goto bQ
	}
	eM = de + 4
	if eM != 840 {
		de = eM
		goto bP
	}
	b5 = 0
	os = m.G1
	eN = m.Env.PyLong_FromLong(m, b5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(os)+uint32(_consts[70]))) = eN
	if eN == b5 {
		l = b5
		k = c
		n = eL
		goto b
	}
	df = 1
	ot = m.G1
	eO = m.Env.PyLong_FromLong(m, df)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ot)+uint32(_consts[71]))) = eO
	if eO == 0 {
		l = b5
		k = c
		n = df
		goto b
	}
	ou = m.G1
	eP = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ou)+uint32(_consts[72]))) = eP
	if eP == 0 {
		l = b5
		k = c
		n = df
		goto b
	}
	ov = m.Env.PyErr_Occurred(m)
	a = m.M
	if ov != 0 {
		goto f
	}
	ow = m.G8
	*(*int32)(unsafe.Add(a, uint32(c))) = ow
	eQ = 1
	b6 = m.Env.PyTuple_Pack(m, eQ, c)
	a = m.M
	if b6 == 0 {
		goto bR
	}
	eR = m.G1
	eS = Fn9714(m, 0, eR+875392, b6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[73]))) = eS
	eT = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < eT {
		eV = eS
		goto bS
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = eU
	if eU != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
bT:
	ox = m.G1
	oy = *(*int32)(unsafe.Add(a, uint32(ox)+uint32(_consts[73])))
	eV = oy
bS:
	if eV != 0 {
		goto P
	}
bR:
	oz = m.Env.PyErr_Occurred(m)
	a = m.M
	if oz == 0 {
		goto P
	}
	l = 1
	k = c
	n = eQ
	goto b
bL:
	oh = m.G1
	*(*int32)(unsafe.Add(a, uint32(oh+994756+cw+152))) = cy
	eA = dc + ew
	eB = dd + 1
	if eB != 165 {
		cw = cw + 4
		dc = eA
		dd = eB
		goto bK
	}
	goto bO
k:
	dZ = 0
	d0 = 1
	nM = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < nM {
		l = dZ
		k = c
		n = d0
		goto b
	}
	nN = nM + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = nN
	if nN != 0 {
		l = dZ
		k = c
		n = d0
		goto b
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	l = dZ
	k = c
	n = d0
	goto b
f:
	nL = 1
	l = nL
	k = c
	n = nL
	goto b
u:
	if bb == 0 {
		goto A
	}
	nD = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < nD {
		goto A
	}
	nE = nD + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = nE
	if nE != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
A:
	if a8 == 0 {
		goto B
	}
	nF = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < nF {
		goto B
	}
	nG = nF + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = nG
	if nG != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
B:
	if bd == 0 {
		goto C
	}
	nH = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < nH {
		goto C
	}
	nI = nH + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = nI
	if nI != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
C:
	cY = 1
	if bc == 0 {
		l = cY
		k = a9
		n = ba
		goto b
	}
	nJ = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < nJ {
		l = cY
		k = a9
		n = ba
		goto b
	}
	nK = nJ + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = nK
	if nK != 0 {
		l = cY
		k = a9
		n = ba
		goto b
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
	l = cY
	k = a9
	n = ba
	goto b
Q:
	nB = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < nB {
		a8 = cR
		a9 = cS
		ba = cT
		bb = cU
		bc = cV
		bd = cW
		goto u
	}
	nC = nB + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = nC
	if nC != 0 {
		a8 = cR
		a9 = cS
		ba = cT
		bb = cU
		bc = cV
		bd = cW
		goto u
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
	a8 = cR
	a9 = cS
	ba = cT
	bb = cU
	bc = cV
	bd = cW
	goto u
q:
	if b2 == 0 {
		a8 = bX
		a9 = c
		ba = bY
		bb = bZ
		bc = b0
		bd = b1
		goto u
	}
	cR = bX
	cS = c
	cT = bY
	cU = bZ
	cV = b0
	cW = b1
	cX = b2
	goto Q
v:
	nz = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < nz {
		bX = bQ
		bY = bR
		bZ = bS
		b0 = bT
		b1 = bV
		b2 = bW
		goto q
	}
	nA = nz + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = nA
	if nA != 0 {
		bX = bQ
		bY = bR
		bZ = bS
		b0 = bT
		b1 = bV
		b2 = bW
		goto q
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
	bX = bQ
	bY = bR
	bZ = bS
	b0 = bT
	b1 = bV
	b2 = bW
	goto q
R:
	if dW == 0 {
		bX = dS
		bY = dT
		bZ = dU
		b0 = dV
		b1 = dX
		b2 = dY
		goto q
	}
	bQ = dS
	bR = dT
	bS = dU
	bT = dV
	bU = dW
	bV = dX
	bW = dY
	goto v
o:
	nx = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < nx {
		goto S
	}
	ny = nx + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = ny
	if ny != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
S:
	dS = bP
	dT = bJ
	dU = bK
	dV = bL
	dW = bM
	dX = bN
	dY = bO
	goto R
a:
	nv = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < nv {
		goto T
	}
	nw = nv + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = nw
	if nw != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
T:
	a7 = 0
	if g == a7 {
		dS = a7
		dT = f
		dU = a7
		dV = h
		dW = i
		dX = a7
		dY = j
		goto R
	}
	bJ = f
	az = g
	bK = a7
	bL = h
	bM = i
	bN = a7
	bO = j
	bP = a7
	goto o
c:
	nu = 0
	f = u
	g = nu
	h = v
	i = nu
	e = w
	j = x
	goto a
l:
	u = a4
	v = a5
	w = a6
	x = 0
	goto c
e:
	nt = 0
	u = S
	v = nt
	w = T
	x = nt
	goto c
w:
	ns = 0
	f = cN
	g = cO
	h = cP
	i = ns
	e = cQ
	j = ns
	goto a
U:
	nr = 0
	f = nn
	g = nr
	h = no
	i = np
	e = nq
	j = nr
	goto a
p:
	nm = 0
	bJ = bD
	az = bE
	bK = bF
	bL = nm
	bM = bG
	bN = nm
	bO = bH
	bP = bI
	goto o
V:
	bD = nk
	bE = C
	bF = nl
	bG = z
	bH = y
	bI = 0
	goto p
m:
	nj = 0
	bD = a0
	bE = a1
	bF = nj
	bG = a2
	bH = a3
	bI = nj
	goto p
W:
	bJ = dq
	az = C
	bK = nh
	bL = bu
	bM = z
	bN = 0
	bO = y
	bP = ni
	goto o
x:
	nh = X
	ni = cM
	goto W
X:
	ng = 0
	bD = 34
	bE = ne
	bF = 0
	bG = nf
	bH = ng
	bI = ng
	goto p
Y:
	cL = 0
	cR = cL
	cS = c
	cT = nc
	cU = cL
	cV = cL
	cW = cL
	cX = nd
	goto Q
g:
	nb = 0
	f = Z
	g = aa
	h = nb
	i = nb
	e = ab
	j = ac
	goto a
Z:
	fV = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fV {
		goto aa
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fW
	if fW != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aa:
	if fU == 0 {
		goto bU
	}
	fX = m.G1
	pP = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = pP
	pQ = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[75])))
	aF = Fn9718(m, pQ, c+48, 1)
	a = m.M
	if aF != 0 {
		goto bV
	}
	l = 1
	k = c
	n = 12
	goto b
ab:
	cN = 3
	cO = bi
	cP = 0
	cQ = bh
	goto w
bQ:
	l = 0
	k = c
	n = eL
	goto b
P:
	oA = m.Env.PyErr_Occurred(m)
	a = m.M
	if oA != 0 {
		goto f
	}
	oB = m.G1
	oC = *(*int32)(unsafe.Add(a, uint32(oB)+uint32(_consts[76])))
	if oC == 0 {
		goto bW
	}
	dg = m.G1
	oD = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[56])))
	oE = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[77])))
	oF = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[78])))
	oG = m.Env.PyObject_SetAttr(m, oD, oE, oF)
	a = m.M
	if oG < 0 {
		goto f
	}
bW:
	dh = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if dh == 0 {
		goto f
	}
	oH = m.G1
	oI = m.Env.PyDict_GetItemString(m, dh, oH+56238)
	a = m.M
	if oI != 0 {
		goto bX
	}
	eW = m.G1
	oJ = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[56])))
	oK = m.Env.PyDict_SetItemString(m, dh, eW+56238, oJ)
	a = m.M
	if oK < 0 {
		goto f
	}
bX:
	K = m.G1
	cz = m.G9
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[79]))) = cz
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[80]))) = cz
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[81]))) = cz
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[82]))) = cz
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[83]))) = K + 995564
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[84]))) = K + 995444
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[85]))) = K + 995376
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[86]))) = K + 995344
	oL = Fn9715(m)
	a = m.M
	if oL < 0 {
		goto f
	}
	oM = Fn9716(m)
	a = m.M
	if oM < 0 {
		goto f
	}
	oN = Fn9717(m)
	a = m.M
	if oN < 0 {
		goto f
	}
	oO = m.G1
	oP = *(*int32)(unsafe.Add(a, uint32(oO)+uint32(_consts[87])))
	di = 0
	bf = Fn9718(m, oP, di, di)
	a = m.M
	if bf == di {
		goto f
	}
	dj = 0
	eX = m.G1
	oQ = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[57])))
	oR = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[87])))
	oS = m.Env.PyDict_SetItem(m, oQ, oR, bf)
	a = m.M
	if !(dj <= oS) {
		u = 1
		v = dj
		w = bf
		x = 0
		goto c
	}
	eY = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < eY {
		goto ac
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = eZ
	if eZ != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
ac:
	e0 = m.G1
	oT = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = oT
	b7 = 1
	oU = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[89])))
	aC = Fn9718(m, oU, c+48, b7)
	a = m.M
	if aC == 0 {
		l = b7
		k = c
		n = 2
		goto b
	}
	e1 = 2
	oV = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(oV)+uint32(_consts[88])))
	bg = Fn9719(m, aC, e2)
	a = m.M
	if bg == 0 {
		a4 = e1
		a5 = dj
		a6 = aC
		goto l
	}
	e3 = 0
	oW = m.G1
	oX = *(*int32)(unsafe.Add(a, uint32(oW)+uint32(_consts[57])))
	oY = m.Env.PyDict_SetItem(m, oX, e2, bg)
	a = m.M
	if oY < e3 {
		Z = e1
		aa = bg
		ab = aC
		ac = e3
		goto g
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < e4 {
		goto ad
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = e5
	if e5 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
ad:
	e6 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < e6 {
		goto ae
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = e7
	if e7 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
ae:
	ad = m.G1
	oZ = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = oZ
	o0 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = o0
	o1 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = o1
	o2 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = o2
	o3 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = o3
	o4 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = o4
	zX = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = zX
	o5 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = o5
	o6 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[75])))
	bh = Fn9718(m, o6, c+48, 9)
	a = m.M
	if bh == 0 {
		l = b7
		k = c
		n = 3
		goto b
	}
	aj = m.G1
	o7 = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = o7
	o8 = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = o8
	o9 = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = o9
	pa = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = pa
	pb = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = pb
	pc = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = pc
	zY = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = zY
	pd = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = pd
	dk = 0
bY:
	e8 = *(*int32)(unsafe.Add(a, uint32(c+48+dk)))
	bi = Fn9719(m, bh, e8)
	a = m.M
	if bi == 0 {
		goto ab
	}
	pe = m.G1
	pf = *(*int32)(unsafe.Add(a, uint32(pe)+uint32(_consts[57])))
	pg = m.Env.PyDict_SetItem(m, pf, e8, bi)
	a = m.M
	if pg < 0 {
		goto ab
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < e9 {
		goto af
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = fa
	if fa != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
af:
	fb = dk + 4
	if fb != 36 {
		dk = fb
		goto bY
	}
	fc = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < fc {
		goto ag
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = fd
	if fd != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
ag:
	dl = m.G1
	ph = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ph
	pi = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = pi
	pj = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[100])))
	U = Fn9718(m, pj, c+48, 2)
	a = m.M
	if U == 0 {
		l = b7
		k = c
		n = 5
		goto b
	}
	fe = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[99])))
	cA = 5
	fg = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[98])))
	bj = Fn9719(m, U, fg)
	a = m.M
	if bj == 0 {
		S = cA
		T = U
		goto e
	}
	fh = 0
	pk = m.G1
	pl = *(*int32)(unsafe.Add(a, uint32(pk)+uint32(_consts[57])))
	pm = m.Env.PyDict_SetItem(m, pl, fg, bj)
	a = m.M
	if pm < fh {
		cN = cA
		cO = bj
		cP = fh
		cQ = U
		goto w
	}
	fi = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fi {
		goto ah
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = fj
	if fj != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
ah:
	bk = Fn9719(m, U, ff)
	a = m.M
	if bk == 0 {
		S = cA
		T = U
		goto e
	}
	fk = 0
	pn = m.G1
	po = *(*int32)(unsafe.Add(a, uint32(pn)+uint32(_consts[57])))
	pp = m.Env.PyDict_SetItem(m, po, ff, bk)
	a = m.M
	if pp < fk {
		Z = cA
		aa = bk
		ab = U
		ac = fk
		goto g
	}
	fl = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < fl {
		goto ai
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = fm
	if fm != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
ai:
	fn = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fn {
		goto aj
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fo
	if fo != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aj:
	fp = m.G1
	zZ = *(*int64)(unsafe.Add(a, uint32(fp)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = zZ
	pq = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[102])))
	V = Fn9718(m, pq, c+48, 2)
	a = m.M
	if V == 0 {
		l = b7
		k = c
		n = 7
		goto b
	}
	fq = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[103])))
	cB = 7
	fs = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[101])))
	bl = Fn9719(m, V, fs)
	a = m.M
	if bl == 0 {
		S = cB
		T = V
		goto e
	}
	ft = 0
	pr = m.G1
	ps = *(*int32)(unsafe.Add(a, uint32(pr)+uint32(_consts[57])))
	pt = m.Env.PyDict_SetItem(m, ps, fs, bl)
	a = m.M
	if pt < ft {
		cN = cB
		cO = bl
		cP = ft
		cQ = V
		goto w
	}
	fu = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < fu {
		goto ak
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = fv
	if fv != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
ak:
	bm = Fn9719(m, V, fr)
	a = m.M
	if bm == 0 {
		S = cB
		T = V
		goto e
	}
	fw = 0
	pu = m.G1
	pv = *(*int32)(unsafe.Add(a, uint32(pu)+uint32(_consts[57])))
	pw = m.Env.PyDict_SetItem(m, pv, fr, bm)
	a = m.M
	if pw < fw {
		Z = cB
		aa = bm
		ab = V
		ac = fw
		goto g
	}
	fx = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < fx {
		goto al
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = fy
	if fy != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
al:
	fz = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fz {
		goto am
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fA
	if fA != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
am:
	fB = m.G1
	px = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = px
	fC = 1
	py = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[105])))
	aD = Fn9718(m, py, c+48, fC)
	a = m.M
	if aD == 0 {
		l = fC
		k = c
		n = 8
		goto b
	}
	fD = 8
	pz = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(pz)+uint32(_consts[104])))
	bn = Fn9719(m, aD, fE)
	a = m.M
	if bn == 0 {
		S = fD
		T = aD
		goto e
	}
	fF = 0
	pA = m.G1
	pB = *(*int32)(unsafe.Add(a, uint32(pA)+uint32(_consts[57])))
	pC = m.Env.PyDict_SetItem(m, pB, fE, bn)
	a = m.M
	if pC < fF {
		Z = fD
		aa = bn
		ab = aD
		ac = fF
		goto g
	}
	fG = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < fG {
		goto an
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = fH
	if fH != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
an:
	fI = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < fI {
		goto ao
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = fJ
	if fJ != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
ao:
	fK = m.G1
	pD = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = pD
	L = 1
	pE = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[107])))
	aE = Fn9718(m, pE, c+48, L)
	a = m.M
	if aE == 0 {
		l = L
		k = c
		n = 9
		goto b
	}
	fL = 9
	pF = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(pF)+uint32(_consts[106])))
	bo = Fn9719(m, aE, fM)
	a = m.M
	if bo == 0 {
		S = fL
		T = aE
		goto e
	}
	fN = 0
	pG = m.G1
	pH = *(*int32)(unsafe.Add(a, uint32(pG)+uint32(_consts[57])))
	pI = m.Env.PyDict_SetItem(m, pH, fM, bo)
	a = m.M
	if pI < fN {
		Z = fL
		aa = bo
		ab = aE
		ac = fN
		goto g
	}
	fO = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < fO {
		goto ap
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = fP
	if fP != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
ap:
	fQ = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < fQ {
		goto aq
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = fR
	if fR != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aq:
	pJ = m.G1
	pK = *(*int32)(unsafe.Add(a, uint32(pJ)+uint32(_consts[90])))
	W = Fn9720(m, pK)
	a = m.M
	if W == 0 {
		l = L
		k = c
		n = 11
		goto b
	}
	pL = m.G22
	if W == pL {
		goto ar
	}
	pM = m.G21
	if W == pM {
		goto ar
	}
	pN = m.G5
	if W != pN {
		goto bZ
	}
ar:
	pO = m.G22
	fU = base.B2i32(W == pO)
	goto Z
bZ:
	fS = 0
	fT = m.Env.PyObject_IsTrue(m, W)
	a = m.M
	if fS <= fT {
		fU = fT
		goto Z
	}
	u = 11
	v = fS
	w = W
	x = 0
	goto c
r:
	dt = m.G1
	rc = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[57])))
	rd = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[108])))
	re = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[109])))
	rf = m.Env.PyDict_SetItem(m, rc, rd, re)
	a = m.M
	if 0 <= rf {
		goto b0
	}
	l = L
	k = c
	n = 31
	goto b
as:
	m.Env.X_Py_Dealloc(m, hq)
	a = m.M
	goto r
bU:
	q5 = m.G1
	q6 = *(*int32)(unsafe.Add(a, uint32(q5)+uint32(_consts[92])))
	bv = Fn9720(m, q6)
	a = m.M
	if bv != 0 {
		goto b1
	}
	l = L
	k = c
	n = 29
	goto b
bV:
	fY = 12
	pR = m.G1
	fZ = *(*int32)(unsafe.Add(a, uint32(pR)+uint32(_consts[74])))
	bp = Fn9719(m, aF, fZ)
	a = m.M
	if bp == 0 {
		S = fY
		T = aF
		goto e
	}
	f0 = 0
	pS = m.G1
	pT = *(*int32)(unsafe.Add(a, uint32(pS)+uint32(_consts[57])))
	pU = m.Env.PyDict_SetItem(m, pT, fZ, bp)
	a = m.M
	if pU < f0 {
		Z = fY
		aa = bp
		ab = aF
		ac = f0
		goto g
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < f1 {
		goto at
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = f2
	if f2 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
at:
	f3 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < f3 {
		goto au
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = f4
	if f4 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
au:
	f5 = m.G1
	pV = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = pV
	pW = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[111])))
	aG = Fn9718(m, pW, c+48, 1)
	a = m.M
	if aG == 0 {
		l = 1
		k = c
		n = 14
		goto b
	}
	f6 = 14
	pX = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(pX)+uint32(_consts[110])))
	bq = Fn9719(m, aG, f7)
	a = m.M
	if bq == 0 {
		S = f6
		T = aG
		goto e
	}
	f8 = 0
	pY = m.G1
	pZ = *(*int32)(unsafe.Add(a, uint32(pY)+uint32(_consts[57])))
	p0 = m.Env.PyDict_SetItem(m, pZ, f7, bq)
	a = m.M
	if p0 < f8 {
		Z = f6
		aa = bq
		ab = aG
		ac = f8
		goto g
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < f9 {
		goto av
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = ga
	if ga != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
av:
	gb = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < gb {
		goto aw
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = gc
	if gc != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aw:
	gd = m.G1
	p1 = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = p1
	p2 = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[113])))
	aH = Fn9718(m, p2, c+48, 1)
	a = m.M
	if aH == 0 {
		l = 1
		k = c
		n = 15
		goto b
	}
	ge = 15
	p3 = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(p3)+uint32(_consts[112])))
	br = Fn9719(m, aH, gf)
	a = m.M
	if br == 0 {
		S = ge
		T = aH
		goto e
	}
	gg = 0
	p4 = m.G1
	p5 = *(*int32)(unsafe.Add(a, uint32(p4)+uint32(_consts[57])))
	p6 = m.Env.PyDict_SetItem(m, p5, gf, br)
	a = m.M
	if p6 < gg {
		Z = ge
		aa = br
		ab = aH
		ac = gg
		goto g
	}
	gh = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < gh {
		goto ax
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = gi
	if gi != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
ax:
	gj = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < gj {
		goto ay
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = gk
	if gk != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
ay:
	p7 = m.G1
	p8 = *(*int32)(unsafe.Add(a, uint32(p7)+uint32(_consts[114])))
	ak = Fn9720(m, p8)
	a = m.M
	if ak == 0 {
		l = 1
		k = c
		n = 17
		goto b
	}
	gl = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	p9 = m.G9
	qa = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(qa)+uint32(_consts[115])))
	if gl == p9 {
		goto b2
	}
	qb = m.G33
	if gl != qb {
		goto b3
	}
b2:
	qc = Fn9721(m, ak, gm)
	a = m.M
	aI = qc
b4:
	if aI != 0 {
		goto b5
	}
	gn = 0
	u = 17
	v = gn
	w = ak
	x = gn
	goto c
b3:
	qd = m.Env.PyObject_GetItem(m, ak, gm)
	a = m.M
	aI = qd
	goto b4
b5:
	gp = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < gp {
		goto az
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = gq
	if gq != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
az:
	dm = 0
	gr = m.G1
	qe = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[57])))
	qf = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[116])))
	qg = m.Env.PyDict_SetItem(m, qe, qf, aI)
	a = m.M
	if !(dm <= qg) {
		a0 = 17
		a1 = aI
		a2 = dm
		a3 = 0
		goto m
	}
	gs = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < gs {
		goto aA
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = gt
	if gt != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aA:
	qh = m.G1
	qi = *(*int32)(unsafe.Add(a, uint32(qh)+uint32(_consts[99])))
	bs = Fn9720(m, qi)
	a = m.M
	if bs == 0 {
		l = 1
		k = c
		n = 19
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bs
	E = m.Env.PyTuple_FromArray(m, c+48, int32(1))
	a = m.M
	if E == 0 {
		a0 = 19
		a1 = bs
		a2 = dm
		a3 = 0
		goto m
	}
	gu = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < gu {
		goto aB
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = gv
	if gv != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
aB:
	gw = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < gw {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = gw + 1
b6:
	cC = 19
	z = Fn9722(m, E)
	a = m.M
	if z == 0 {
		dn = 0
		f = cC
		g = E
		h = dn
		i = dn
		e = E
		j = dn
		goto a
	}
	gx = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < gx {
		goto aC
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = gy
	if gy != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aC:
	do = 0
	C = Fn9723(m, do, z)
	a = m.M
	if C == do {
		nn = cC
		no = do
		np = z
		nq = E
		goto U
	}
	gz = 0
	gA = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[117])))
	qj = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[118])))
	y = Fn9724(m, C, z, gB, gB, gz, qj)
	a = m.M
	if y == 0 {
		f = cC
		g = C
		h = gz
		i = z
		e = E
		j = 0
		goto a
	}
	if z == E {
		goto b7
	}
	qk = m.G1
	ql = m.Env.PyDict_SetItemString(m, y, qk+95045, E)
	a = m.M
	if !(0 <= ql) {
		f = cC
		g = C
		h = 0
		i = z
		e = E
		j = y
		goto a
	}
b7:
	gC = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < gC {
		goto aD
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = gD
	if gD != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aD:
	bt = 20
	dp = 0
	qm = m.G1
	qn = *(*int32)(unsafe.Add(a, uint32(qm)+uint32(_consts[74])))
	ae = Fn9720(m, qn)
	a = m.M
	if ae == dp {
		nk = bt
		nl = dp
		goto V
	}
	N = m.Env.PyDict_New(m)
	a = m.M
	if N == 0 {
		bD = bt
		bE = C
		bF = dp
		bG = z
		bH = y
		bI = ae
		goto p
	}
	gE = 0
	gF = m.G1
	qo = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[119])))
	qp = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[120])))
	qq = m.Env.PyDict_SetItem(m, N, qo, qp)
	a = m.M
	if !(gE <= qq) {
		bJ = bt
		az = C
		bK = gE
		bL = 0
		bM = z
		bN = N
		bO = y
		bP = ae
		goto o
	}
	gG = 0
	gH = m.G1
	qr = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[121])))
	qs = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[122])))
	qt = m.Env.PyDict_SetItem(m, N, qr, qs)
	a = m.M
	if !(gG <= qt) {
		bJ = bt
		az = C
		bK = gG
		bL = 0
		bM = z
		bN = N
		bO = y
		bP = ae
		goto o
	}
	gI = 0
	b8 = m.G1
	qu = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[123])))
	qv = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[118])))
	qw = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[57])))
	qx = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[124])))
	aJ = Fn9725(m, b8+875280, gI, qu, qv, qw, qx)
	a = m.M
	if aJ == 0 {
		bJ = bt
		az = C
		bK = gI
		bL = 0
		bM = z
		bN = N
		bO = y
		bP = ae
		goto o
	}
	qy = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aJ)+76)) = N
	b9 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b9 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = b9 + 1
	if b9 == 1073741823 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = b9
	if b9 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
D:
	gJ = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = gJ
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aJ
	aK = Fn9726(m, ae, c+52, -2147483647, gJ)
	a = m.M
	gK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < gK {
		goto aE
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = gL
	if gL != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aE:
	gM = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gM {
		goto aF
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = gN
	if gN != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aF:
	if aK == 0 {
		a0 = bt
		a1 = C
		a2 = z
		a3 = y
		goto m
	}
	qz = *(*int32)(unsafe.Add(a, uint32(y)+4))
	qA = m.G9
	qB = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(qB)+uint32(_consts[125])))
	if qz != qA {
		goto b8
	}
	qC = m.Env.PyDict_SetItem(m, y, gO, aK)
	a = m.M
	gP = qC
b9:
	gQ = 0
	if gQ <= gP {
		goto ca
	}
	f = 20
	g = C
	h = gQ
	i = z
	e = aK
	j = y
	goto a
b8:
	qD = m.Env.PyObject_SetItem(m, y, gO, aK)
	a = m.M
	gP = qD
	goto b9
ca:
	gR = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < gR {
		goto aG
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = gS
	if gS != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aG:
	dq = 24
	dr = 0
	qE = m.G1
	qF = *(*int32)(unsafe.Add(a, uint32(qE)+uint32(_consts[74])))
	bu = Fn9720(m, qF)
	a = m.M
	if bu == dr {
		nk = dq
		nl = dr
		goto V
	}
	X = m.Env.PyDict_New(m)
	a = m.M
	if X == 0 {
		nh = dr
		ni = 0
		goto W
	}
	gT = 0
	gU = m.G1
	qG = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[119])))
	qH = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[120])))
	qI = m.Env.PyDict_SetItem(m, X, qG, qH)
	a = m.M
	if qI < gT {
		cM = gT
		goto x
	}
	gV = 0
	gW = m.G1
	qJ = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[126])))
	qK = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[127])))
	qL = m.Env.PyDict_SetItem(m, X, qJ, qK)
	a = m.M
	if qL < gV {
		cM = gV
		goto x
	}
	gX = 0
	gY = m.G1
	qM = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[121])))
	qN = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[122])))
	qO = m.Env.PyDict_SetItem(m, X, qM, qN)
	a = m.M
	if qO < gX {
		cM = gX
		goto x
	}
	ds = 0
	ca = m.G1
	qP = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[123])))
	qQ = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[118])))
	qR = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[57])))
	qS = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[128])))
	aL = Fn9725(m, ca+875296, ds, qP, qQ, qR, qS)
	a = m.M
	if aL == ds {
		cM = ds
		goto x
	}
	qT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aL)+76)) = X
	cb = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cb {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = cb + 1
	if cb == 1073741823 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = cb
	if cb != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
E:
	gZ = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = gZ
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aL
	aM = Fn9726(m, bu, c+52, -2147483647, gZ)
	a = m.M
	g0 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < g0 {
		goto aH
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = g1
	if g1 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aH:
	g2 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < g2 {
		goto aI
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = g3
	if g3 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
aI:
	if aM == 0 {
		a0 = dq
		a1 = C
		a2 = z
		a3 = y
		goto m
	}
	qU = *(*int32)(unsafe.Add(a, uint32(y)+4))
	qV = m.G9
	qW = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(qW)+uint32(_consts[125])))
	if qU != qV {
		goto cb
	}
	qX = m.Env.PyDict_SetItem(m, y, g4, aM)
	a = m.M
	g5 = qX
cc:
	g6 = 0
	if g6 <= g5 {
		goto cd
	}
	f = 24
	g = C
	h = g6
	i = z
	e = aM
	j = y
	goto a
cb:
	qY = m.Env.PyObject_SetItem(m, y, g4, aM)
	a = m.M
	g5 = qY
	goto cc
cd:
	g7 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < g7 {
		goto aJ
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = g8
	if g8 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aJ:
	g9 = 0
	qZ = m.G1
	q0 = *(*int32)(unsafe.Add(a, uint32(qZ)+uint32(_consts[117])))
	aN = Fn9727(m, C, q0, z, y, g9)
	a = m.M
	if aN == 0 {
		bD = 19
		bE = C
		bF = g9
		bG = z
		bH = y
		bI = 0
		goto p
	}
	q1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aN)
	a = m.M
	ha = 0
	hb = m.G1
	q2 = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[57])))
	q3 = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[117])))
	q4 = m.Env.PyDict_SetItem(m, q2, q3, aN)
	a = m.M
	if !(ha <= q4) {
		f = 19
		g = C
		h = ha
		i = z
		e = aN
		j = y
		goto a
	}
	hc = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < hc {
		goto aK
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = hd
	if hd != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
aK:
	he = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < he {
		goto aL
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = hf
	if hf != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aL:
	hg = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < hg {
		goto aM
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = hh
	if hh != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aM:
	hi = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < hi {
		goto r
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = hj
	if hj == 0 {
		hq = z
		goto as
	}
	goto r
b1:
	q7 = m.G1
	q8 = *(*int32)(unsafe.Add(a, uint32(q7)+uint32(_consts[129])))
	bw = Fn9728(m, bv, q8)
	a = m.M
	if bw == 0 {
		cc = 0
		bQ = cc
		bR = 29
		bS = cc
		bT = cc
		bU = bv
		bV = cc
		bW = cc
		goto v
	}
	hk = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < hk {
		goto aN
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = hl
	if hl != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
aN:
	hm = 0
	hn = m.G1
	q9 = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[57])))
	ra = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[117])))
	rb = m.Env.PyDict_SetItem(m, q9, ra, bw)
	a = m.M
	if !(hm <= rb) {
		a0 = 29
		a1 = bw
		a2 = 0
		a3 = hm
		goto m
	}
	ho = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < ho {
		goto r
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = hp
	if hp != 0 {
		goto r
	}
	hq = bw
	goto as
b0:
	rg = m.G1
	rh = *(*int32)(unsafe.Add(a, uint32(rg)+uint32(_consts[88])))
	bx = Fn9720(m, rh)
	a = m.M
	if bx == 0 {
		l = L
		k = c
		n = 34
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = bx
	ri = m.G26
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ri
	F = m.Env.PyTuple_FromArray(m, c+48, int32(2))
	a = m.M
	if F == 0 {
		ne = bx
		nf = 0
		goto X
	}
	hr = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < hr {
		goto aO
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = hs
	if hs != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
aO:
	ht = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ht {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ht + 1
ce:
	G = Fn9722(m, F)
	a = m.M
	if G == 0 {
		ne = F
		nf = F
		goto X
	}
	hu = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < hu {
		goto aP
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = hv
	if hv != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aP:
	hw = 0
	I = Fn9723(m, hw, G)
	a = m.M
	if I == 0 {
		du = 0
		bQ = du
		bR = 34
		bS = du
		bT = hw
		bU = F
		bV = du
		bW = G
		goto v
	}
	hx = 0
	hy = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[130])))
	rj = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[118])))
	B = Fn9724(m, I, G, hz, hz, hx, rj)
	a = m.M
	if B == 0 {
		bD = 34
		bE = I
		bF = hx
		bG = F
		bH = G
		bI = 0
		goto p
	}
	if G == F {
		goto cf
	}
	hA = 0
	rk = m.G1
	rl = m.Env.PyDict_SetItemString(m, B, rk+95045, F)
	a = m.M
	if !(hA <= rl) {
		f = 34
		g = I
		h = hA
		i = F
		e = B
		j = G
		goto a
	}
cf:
	hB = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < hB {
		goto aQ
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = hC
	if hC != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aQ:
	rm = *(*int32)(unsafe.Add(a, uint32(B)+4))
	rn = m.G9
	ro = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(ro)+uint32(_consts[131])))
	if rm != rn {
		goto cg
	}
	rp = m.Env.PyDict_SetItem(m, B, cD, cD)
	a = m.M
	hD = rp
ch:
	hE = 0
	if hE <= hD {
		goto ci
	}
	f = 35
	g = I
	h = hE
	i = 0
	e = B
	j = G
	goto a
cg:
	rq = m.Env.PyObject_SetItem(m, B, cD, cD)
	a = m.M
	hD = rq
	goto ch
ci:
	rr = *(*int32)(unsafe.Add(a, uint32(B)+4))
	rs = m.G9
	rt = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(rt)+uint32(_consts[132])))
	if rr != rs {
		goto cj
	}
	ru = m.Env.PyDict_SetItem(m, B, cE, cE)
	a = m.M
	hF = ru
ck:
	hG = 0
	if hG <= hF {
		goto cl
	}
	f = 36
	g = I
	h = hG
	i = 0
	e = B
	j = G
	goto a
cj:
	rv = m.Env.PyObject_SetItem(m, B, cE, cE)
	a = m.M
	hF = rv
	goto ck
cl:
	rw = *(*int32)(unsafe.Add(a, uint32(B)+4))
	rx = m.G9
	ry = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(ry)+uint32(_consts[133])))
	if rw != rx {
		goto cm
	}
	rz = m.Env.PyDict_SetItem(m, B, cF, cF)
	a = m.M
	hH = rz
cn:
	hI = 0
	if hI <= hH {
		goto co
	}
	f = 37
	g = I
	h = hI
	i = 0
	e = B
	j = G
	goto a
cm:
	rA = m.Env.PyObject_SetItem(m, B, cF, cF)
	a = m.M
	hH = rA
	goto cn
co:
	hJ = 0
	hK = 34
	rB = m.G1
	rC = *(*int32)(unsafe.Add(a, uint32(rB)+uint32(_consts[130])))
	aO = Fn9727(m, I, rC, G, B, hJ)
	a = m.M
	if aO == 0 {
		f = hK
		g = I
		h = hJ
		i = 0
		e = B
		j = G
		goto a
	}
	rD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aO)
	a = m.M
	hL = m.G1
	rE = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[57])))
	rF = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[130])))
	rG = m.Env.PyDict_SetItem(m, rE, rF, aO)
	a = m.M
	if !(0 <= rG) {
		f = hK
		g = I
		h = 0
		i = aO
		e = B
		j = G
		goto a
	}
	hM = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < hM {
		goto aR
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = hN
	if hN != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
aR:
	hO = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < hO {
		goto aS
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = hP
	if hP != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aS:
	hQ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < hQ {
		goto aT
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = hR
	if hR != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aT:
	hS = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < hS {
		goto aU
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = hT
	if hT != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aU:
	rH = m.G1
	rI = *(*int32)(unsafe.Add(a, uint32(rH)+uint32(_consts[106])))
	Y = Fn9720(m, rI)
	a = m.M
	if Y == 0 {
		l = L
		k = c
		n = 43
		goto b
	}
	rJ = m.G22
	if Y == rJ {
		goto aV
	}
	rK = m.G21
	if Y == rK {
		goto aV
	}
	rL = m.G5
	if Y != rL {
		goto cp
	}
aV:
	rM = m.G22
	hW = base.B2i32(Y == rM)
cq:
	hX = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < hX {
		goto aW
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = hY
	if hY != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aW:
	if hW != 0 {
		goto cr
	}
	hZ = m.G1
	rN = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = rN
	rO = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[100])))
	aP = Fn9718(m, rO, c+48, 1)
	a = m.M
	if aP != 0 {
		goto cs
	}
	l = 1
	k = c
	n = 44
	goto b
cp:
	hU = 0
	hV = m.Env.PyObject_IsTrue(m, Y)
	a = m.M
	if hU <= hV {
		hW = hV
		goto cq
	}
	dv = 0
	bX = dv
	bY = 43
	bZ = dv
	b0 = hU
	b1 = dv
	b2 = Y
	goto q
y:
	dw = 0
	dx = m.G1
	tA = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[60])))
	iX = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[115])))
	tB = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[118])))
	b = Fn9724(m, dw, tA, iX, iX, dw, tB)
	a = m.M
	if b != 0 {
		goto ct
	}
	l = L
	k = c
	n = 80
	goto b
cr:
	iW = m.G1
	tw = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[57])))
	tx = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[135])))
	ty = m.G9
	tz = m.Env.PyDict_SetItem(m, tw, tx, ty)
	a = m.M
	if 0 <= tz {
		goto y
	}
	l = L
	k = c
	n = 77
	goto b
cs:
	rP = m.G1
	h0 = *(*int32)(unsafe.Add(a, uint32(rP)+uint32(_consts[134])))
	by = Fn9719(m, aP, h0)
	a = m.M
	if by == 0 {
		nc = 44
		nd = aP
		goto Y
	}
	h1 = 0
	rQ = m.G1
	rR = *(*int32)(unsafe.Add(a, uint32(rQ)+uint32(_consts[57])))
	rS = m.Env.PyDict_SetItem(m, rR, h0, by)
	a = m.M
	if !(h1 <= rS) {
		a0 = 44
		a1 = by
		a2 = h1
		a3 = aP
		goto m
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < h2 {
		goto aX
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = h3
	if h3 != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
aX:
	h4 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < h4 {
		goto aY
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = h5
	if h5 != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
aY:
	rT = m.G1
	rU = *(*int32)(unsafe.Add(a, uint32(rT)+uint32(_consts[134])))
	bz = Fn9720(m, rU)
	a = m.M
	if bz == 0 {
		l = 1
		k = c
		n = 46
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bz
	D = m.Env.PyTuple_FromArray(m, c+48, int32(1))
	a = m.M
	if D == 0 {
		nc = 46
		nd = bz
		goto Y
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < h6 {
		goto aZ
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = h7
	if h7 != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
aZ:
	h8 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < h8 {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = h8 + 1
cu:
	o = Fn9722(m, D)
	a = m.M
	if o == 0 {
		a0 = 46
		a1 = D
		a2 = 0
		a3 = D
		goto m
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < h9 {
		goto a0
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ia
	if ia != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
a0:
	t = 46
	p = m.Env.PyDict_New(m)
	a = m.M
	if p == 0 {
		cN = t
		cO = D
		cP = 0
		cQ = o
		goto w
	}
	rV = m.G1
	rW = *(*int32)(unsafe.Add(a, uint32(rV)+uint32(_consts[136])))
	rX = m.G21
	rY = m.Env.PyDict_SetItem(m, p, rW, rX)
	a = m.M
	if rY < 0 {
		Z = t
		aa = D
		ab = o
		ac = p
		goto g
	}
	r = Fn9729(m, o, p)
	a = m.M
	if r == 0 {
		Z = t
		aa = D
		ab = o
		ac = p
		goto g
	}
	ib = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[135])))
	rZ = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[118])))
	q = Fn9724(m, r, o, ic, ic, p, rZ)
	a = m.M
	if q == 0 {
		f = t
		g = D
		h = 0
		i = r
		e = o
		j = p
		goto a
	}
	if o == D {
		goto cv
	}
	r0 = m.G1
	r1 = m.Env.PyDict_SetItemString(m, q, r0+95045, D)
	a = m.M
	if r1 < 0 {
		f = t
		g = D
		h = q
		i = r
		e = o
		j = p
		goto a
	}
cv:
	id = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < id {
		goto a1
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ie
	if ie != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
a1:
	d = m.Env.X_PyDict_NewPresized(m, int32(27))
	a = m.M
	if d == 0 {
		f = t
		g = 0
		h = q
		i = r
		e = o
		j = p
		goto a
	}
	ig = m.G1
	r2 = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[137])))
	r3 = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[138])))
	r4 = m.Env.PyDict_SetItem(m, d, r2, r3)
	a = m.M
	if r4 < 0 {
		f = t
		g = d
		h = q
		i = r
		e = o
		j = p
		goto a
	}
	ih = m.G1
	r5 = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[139])))
	r6 = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[140])))
	r7 = m.Env.PyDict_SetItem(m, d, r5, r6)
	a = m.M
	if r7 < 0 {
		f = t
		g = d
		h = q
		i = r
		e = o
		j = p
		goto a
	}
	ii = m.G1
	r8 = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[141])))
	r9 = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[140])))
	sa = m.Env.PyDict_SetItem(m, d, r8, r9)
	a = m.M
	if sa < 0 {
		f = t
		g = d
		h = q
		i = r
		e = o
		j = p
		goto a
	}
	ij = m.G1
	sb = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[142])))
	sc = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[143])))
	sd = m.Env.PyDict_SetItem(m, d, sb, sc)
	a = m.M
	if sd < 0 {
		f = t
		g = d
		h = q
		i = r
		e = o
		j = p
		goto a
	}
	ik = m.G1
	se = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[144])))
	sf = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[145])))
	sg = m.Env.PyDict_SetItem(m, d, se, sf)
	a = m.M
	if sg < 0 {
		f = t
		g = d
		h = q
		i = r
		e = o
		j = p
		goto a
	}
	il = m.G1
	sh = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[146])))
	si = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[140])))
	sj = m.Env.PyDict_SetItem(m, d, sh, si)
	a = m.M
	if sj < 0 {
		f = t
		g = d
		h = q
		i = r
		e = o
		j = p
		goto a
	}
	im = m.G1
	sk = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[147])))
	sl = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[130])))
	sm = m.Env.PyDict_SetItem(m, d, sk, sl)
	a = m.M
	if sm < 0 {
		f = t
		g = d
		h = q
		i = r
		e = o
		j = p
		goto a
	}
	in = m.G1
	sn = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[148])))
	so = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[140])))
	sp = m.Env.PyDict_SetItem(m, d, sn, so)
	a = m.M
	if sp < 0 {
		f = t
		g = d
		h = q
		i = r
		e = o
		j = p
		goto a
	}
	io = m.G1
	sq = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[149])))
	sr = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[140])))
	ss = m.Env.PyDict_SetItem(m, d, sq, sr)
	a = m.M
	if ss < 0 {
		f = t
		g = d
		h = q
		i = r
		e = o
		j = p
		goto a
	}
	ip = m.G1
	st = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[150])))
	su = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[140])))
	sv = m.Env.PyDict_SetItem(m, d, st, su)
	a = m.M
	if sv < 0 {
		f = t
		g = d
		h = q
		i = r
		e = o
		j = p
		goto a
	}
	iq = m.G1
	sw = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[151])))
	sx = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[140])))
	sy = m.Env.PyDict_SetItem(m, d, sw, sx)
	a = m.M
	if sy < 0 {
		f = t
		g = d
		h = q
		i = r
		e = o
		j = p
		goto a
	}
	ir = m.G1
	sz = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[152])))
	sA = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[153])))
	sB = m.Env.PyDict_SetItem(m, d, sz, sA)
	a = m.M
	if sB < 0 {
		f = t
		g = d
		h = q
		i = r
		e = o
		j = p
		goto a
	}
	is = m.G1
	sC = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[154])))
	sD = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[140])))
	sE = m.Env.PyDict_SetItem(m, d, sC, sD)
	a = m.M
	if sE < 0 {
		f = t
		g = d
		h = q
		i = r
		e = o
		j = p
		goto a
	}
	it = m.G1
	sF = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[155])))
	sG = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[156])))
	sH = m.Env.PyDict_SetItem(m, d, sF, sG)
	a = m.M
	if sH < 0 {
		f = t
		g = d
		h = q
		i = r
		e = o
		j = p
		goto a
	}
	iu = m.G1
	sI = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[157])))
	sJ = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[140])))
	sK = m.Env.PyDict_SetItem(m, d, sI, sJ)
	a = m.M
	if sK < 0 {
		f = t
		g = d
		h = q
		i = r
		e = o
		j = p
		goto a
	}
	iv = m.G1
	sL = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[158])))
	sM = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[140])))
	sN = m.Env.PyDict_SetItem(m, d, sL, sM)
	a = m.M
	if sN < 0 {
		f = t
		g = d
		h = q
		i = r
		e = o
		j = p
		goto a
	}
	iw = m.G1
	sO = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[159])))
	sP = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[160])))
	sQ = m.Env.PyDict_SetItem(m, d, sO, sP)
	a = m.M
	if sQ < 0 {
		f = t
		g = d
		h = q
		i = r
		e = o
		j = p
		goto a
	}
	ix = m.G1
	sR = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[161])))
	sS = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[162])))
	sT = m.Env.PyDict_SetItem(m, d, sR, sS)
	a = m.M
	if sT < 0 {
		f = t
		g = d
		h = q
		i = r
		e = o
		j = p
		goto a
	}
	iy = m.G1
	sU = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[163])))
	sV = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[164])))
	sW = m.Env.PyDict_SetItem(m, d, sU, sV)
	a = m.M
	if sW < 0 {
		f = t
		g = d
		h = q
		i = r
		e = o
		j = p
		goto a
	}
	iz = m.G1
	sX = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[165])))
	sY = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[166])))
	sZ = m.Env.PyDict_SetItem(m, d, sX, sY)
	a = m.M
	if sZ < 0 {
		f = t
		g = d
		h = q
		i = r
		e = o
		j = p
		goto a
	}
	iA = m.G1
	s0 = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[167])))
	s1 = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[168])))
	s2 = m.Env.PyDict_SetItem(m, d, s0, s1)
	a = m.M
	if s2 < 0 {
		f = t
		g = d
		h = q
		i = r
		e = o
		j = p
		goto a
	}
	iB = m.G1
	s3 = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[169])))
	s4 = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[170])))
	s5 = m.Env.PyDict_SetItem(m, d, s3, s4)
	a = m.M
	if s5 < 0 {
		f = t
		g = d
		h = q
		i = r
		e = o
		j = p
		goto a
	}
	iC = m.G1
	s6 = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[171])))
	s7 = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[172])))
	s8 = m.Env.PyDict_SetItem(m, d, s6, s7)
	a = m.M
	if s8 < 0 {
		f = t
		g = d
		h = q
		i = r
		e = o
		j = p
		goto a
	}
	iD = m.G1
	s9 = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[173])))
	ta = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[140])))
	tb = m.Env.PyDict_SetItem(m, d, s9, ta)
	a = m.M
	if tb < 0 {
		f = t
		g = d
		h = q
		i = r
		e = o
		j = p
		goto a
	}
	iE = m.G1
	tc = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[174])))
	td = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[140])))
	te = m.Env.PyDict_SetItem(m, d, tc, td)
	a = m.M
	if te < 0 {
		f = t
		g = d
		h = q
		i = r
		e = o
		j = p
		goto a
	}
	iF = m.G1
	tf = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[175])))
	tg = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[176])))
	th = m.Env.PyDict_SetItem(m, d, tf, tg)
	a = m.M
	if th < 0 {
		f = t
		g = d
		h = q
		i = r
		e = o
		j = p
		goto a
	}
	iG = m.G1
	ti = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[177])))
	tj = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[178])))
	tk = m.Env.PyDict_SetItem(m, d, ti, tj)
	a = m.M
	if tk < 0 {
		f = t
		g = d
		h = q
		i = r
		e = o
		j = p
		goto a
	}
	tl = *(*int32)(unsafe.Add(a, uint32(q)+4))
	tm = m.G9
	tn = m.G1
	iH = *(*int32)(unsafe.Add(a, uint32(tn)+uint32(_consts[179])))
	if tl != tm {
		goto cw
	}
	to = m.Env.PyDict_SetItem(m, q, iH, d)
	a = m.M
	iI = to
cx:
	if iI < 0 {
		f = t
		g = d
		h = q
		i = r
		e = o
		j = p
		goto a
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < iJ {
		goto a2
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = iK
	if iK != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a2:
	tq = m.G1
	tr = *(*int32)(unsafe.Add(a, uint32(tq)+uint32(_consts[135])))
	aQ = Fn9727(m, r, tr, o, q, p)
	a = m.M
	if aQ != 0 {
		goto cy
	}
	f = t
	g = 0
	h = q
	i = r
	e = o
	j = p
	goto a
cw:
	tp = m.Env.PyObject_SetItem(m, q, iH, d)
	a = m.M
	iI = tp
	goto cx
cy:
	ts = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aQ)
	a = m.M
	iL = m.G1
	tt = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[57])))
	tu = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[135])))
	tv = m.Env.PyDict_SetItem(m, tt, tu, aQ)
	a = m.M
	if tv < 0 {
		f = t
		g = aQ
		h = q
		i = r
		e = o
		j = p
		goto a
	}
	iM = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < iM {
		goto a3
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = iN
	if iN != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
a3:
	iO = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < iO {
		goto a4
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = iP
	if iP != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
a4:
	iQ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < iQ {
		goto a5
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = iR
	if iR != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
a5:
	iS = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < iS {
		goto a6
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = iT
	if iT != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
a6:
	iU = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < iU {
		goto y
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = iV
	if iV != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto y
ct:
	s = m.Env.X_PyDict_NewPresized(m, int32(29))
	a = m.M
	if s == 0 {
		u = 80
		v = dw
		w = b
		x = 0
		goto c
	}
	iY = 0
	iZ = m.G1
	tC = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[137])))
	tD = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[138])))
	tE = m.Env.PyDict_SetItem(m, s, tC, tD)
	a = m.M
	if tE < iY {
		aZ = iY
		goto n
	}
	i0 = 0
	i1 = m.G1
	tF = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[139])))
	tG = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[140])))
	tH = m.Env.PyDict_SetItem(m, s, tF, tG)
	a = m.M
	if tH < i0 {
		aZ = i0
		goto n
	}
	i2 = 0
	i3 = m.G1
	tI = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[180])))
	tJ = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[140])))
	tK = m.Env.PyDict_SetItem(m, s, tI, tJ)
	a = m.M
	if tK < i2 {
		aZ = i2
		goto n
	}
	i4 = 0
	i5 = m.G1
	tL = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[141])))
	tM = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[140])))
	tN = m.Env.PyDict_SetItem(m, s, tL, tM)
	a = m.M
	if tN < i4 {
		aZ = i4
		goto n
	}
	i6 = 0
	i7 = m.G1
	tO = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[142])))
	tP = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[143])))
	tQ = m.Env.PyDict_SetItem(m, s, tO, tP)
	a = m.M
	if tQ < i6 {
		aZ = i6
		goto n
	}
	i8 = 0
	i9 = m.G1
	tR = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[144])))
	tS = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[145])))
	tT = m.Env.PyDict_SetItem(m, s, tR, tS)
	a = m.M
	if tT < i8 {
		aZ = i8
		goto n
	}
	ja = 0
	jb = m.G1
	tU = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[146])))
	tV = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[140])))
	tW = m.Env.PyDict_SetItem(m, s, tU, tV)
	a = m.M
	if tW < ja {
		aZ = ja
		goto n
	}
	jc = 0
	jd = m.G1
	tX = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[147])))
	tY = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[130])))
	tZ = m.Env.PyDict_SetItem(m, s, tX, tY)
	a = m.M
	if tZ < jc {
		A = jc
		goto d
	}
	je = 0
	jf = m.G1
	t0 = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[148])))
	t1 = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[140])))
	t2 = m.Env.PyDict_SetItem(m, s, t0, t1)
	a = m.M
	if t2 < je {
		A = je
		goto d
	}
	jg = 0
	jh = m.G1
	t3 = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[149])))
	t4 = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[140])))
	t5 = m.Env.PyDict_SetItem(m, s, t3, t4)
	a = m.M
	if t5 < jg {
		A = jg
		goto d
	}
	ji = 0
	jj = m.G1
	t6 = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[150])))
	t7 = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[140])))
	t8 = m.Env.PyDict_SetItem(m, s, t6, t7)
	a = m.M
	if t8 < ji {
		A = ji
		goto d
	}
	jk = 0
	jl = m.G1
	t9 = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[151])))
	ua = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[140])))
	ub = m.Env.PyDict_SetItem(m, s, t9, ua)
	a = m.M
	if ub < jk {
		A = jk
		goto d
	}
	jm = 0
	jn = m.G1
	uc = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[152])))
	ud = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[153])))
	ue = m.Env.PyDict_SetItem(m, s, uc, ud)
	a = m.M
	if ue < jm {
		A = jm
		goto d
	}
	jo = 0
	jp = m.G1
	uf = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[154])))
	ug = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[140])))
	uh = m.Env.PyDict_SetItem(m, s, uf, ug)
	a = m.M
	if uh < jo {
		A = jo
		goto d
	}
	jq = 0
	jr = m.G1
	ui = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[155])))
	uj = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[156])))
	uk = m.Env.PyDict_SetItem(m, s, ui, uj)
	a = m.M
	if uk < jq {
		A = jq
		goto d
	}
	js = 0
	jt = m.G1
	ul = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[157])))
	um = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[140])))
	un = m.Env.PyDict_SetItem(m, s, ul, um)
	a = m.M
	if un < js {
		A = js
		goto d
	}
	ju = 0
	jv = m.G1
	uo = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[158])))
	up = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[140])))
	uq = m.Env.PyDict_SetItem(m, s, uo, up)
	a = m.M
	if uq < ju {
		A = ju
		goto d
	}
	jw = 0
	jx = m.G1
	ur = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[159])))
	us = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[160])))
	ut = m.Env.PyDict_SetItem(m, s, ur, us)
	a = m.M
	if ut < jw {
		A = jw
		goto d
	}
	jy = 0
	jz = m.G1
	uu = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[161])))
	uv = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[162])))
	uw = m.Env.PyDict_SetItem(m, s, uu, uv)
	a = m.M
	if uw < jy {
		A = jy
		goto d
	}
	jA = 0
	jB = m.G1
	ux = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[163])))
	uy = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[164])))
	uz = m.Env.PyDict_SetItem(m, s, ux, uy)
	a = m.M
	if uz < jA {
		A = jA
		goto d
	}
	jC = 0
	jD = m.G1
	uA = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[165])))
	uB = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[181])))
	uC = m.Env.PyDict_SetItem(m, s, uA, uB)
	a = m.M
	if uC < jC {
		A = jC
		goto d
	}
	jE = 0
	jF = m.G1
	uD = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[167])))
	uE = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[182])))
	uF = m.Env.PyDict_SetItem(m, s, uD, uE)
	a = m.M
	if uF < jE {
		A = jE
		goto d
	}
	jG = 0
	jH = m.G1
	uG = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[169])))
	uH = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[183])))
	uI = m.Env.PyDict_SetItem(m, s, uG, uH)
	a = m.M
	if uI < jG {
		A = jG
		goto d
	}
	jI = 0
	jJ = m.G1
	uJ = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[171])))
	uK = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[184])))
	uL = m.Env.PyDict_SetItem(m, s, uJ, uK)
	a = m.M
	if uL < jI {
		A = jI
		goto d
	}
	jK = 0
	jL = m.G1
	uM = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[173])))
	uN = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[140])))
	uO = m.Env.PyDict_SetItem(m, s, uM, uN)
	a = m.M
	if uO < jK {
		A = jK
		goto d
	}
	jM = 0
	jN = m.G1
	uP = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[174])))
	uQ = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[140])))
	uR = m.Env.PyDict_SetItem(m, s, uP, uQ)
	a = m.M
	if uR < jM {
		A = jM
		goto d
	}
	jO = 0
	jP = m.G1
	uS = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[175])))
	uT = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[176])))
	uU = m.Env.PyDict_SetItem(m, s, uS, uT)
	a = m.M
	if uU < jO {
		A = jO
		goto d
	}
	jQ = 0
	jR = m.G1
	uV = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[185])))
	uW = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[140])))
	uX = m.Env.PyDict_SetItem(m, s, uV, uW)
	a = m.M
	if uX < jQ {
		A = jQ
		goto d
	}
	jS = 0
	jT = m.G1
	uY = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[177])))
	uZ = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[178])))
	u0 = m.Env.PyDict_SetItem(m, s, uY, uZ)
	a = m.M
	if u0 < jS {
		A = jS
		goto d
	}
	u1 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	u2 = m.G9
	u3 = m.G1
	jU = *(*int32)(unsafe.Add(a, uint32(u3)+uint32(_consts[179])))
	if u1 != u2 {
		goto cz
	}
	u4 = m.Env.PyDict_SetItem(m, b, jU, s)
	a = m.M
	jV = u4
cA:
	jW = 0
	if jV < jW {
		A = jW
		goto d
	}
	jX = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < jX {
		goto a7
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = jY
	if jY != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
a7:
	u6 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	u7 = m.G9
	u8 = m.G1
	jZ = *(*int32)(unsafe.Add(a, uint32(u8)+uint32(_consts[137])))
	if u6 != u7 {
		goto cB
	}
	u9 = m.G5
	va = m.Env.PyDict_SetItem(m, b, jZ, u9)
	a = m.M
	j0 = va
cC:
	j1 = 0
	if j1 <= j0 {
		goto cD
	}
	u = 81
	v = j1
	w = b
	x = 0
	goto c
n:
	u = 80
	v = aZ
	w = b
	x = s
	goto c
s:
	na = 0
	f = co
	g = na
	h = na
	i = cp
	e = b
	j = cq
	goto a
d:
	co = 80
	cp = A
	cq = s
	goto s
cz:
	u5 = m.Env.PyObject_SetItem(m, b, jU, s)
	a = m.M
	jV = u5
	goto cA
cB:
	vb = m.G5
	vc = m.Env.PyObject_SetItem(m, b, jZ, vb)
	a = m.M
	j0 = vc
	goto cC
cD:
	vd = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ve = m.G9
	vf = m.G1
	j2 = *(*int32)(unsafe.Add(a, uint32(vf)+uint32(_consts[139])))
	if vd != ve {
		goto cE
	}
	vg = m.G21
	vh = m.Env.PyDict_SetItem(m, b, j2, vg)
	a = m.M
	j3 = vh
cF:
	j4 = 0
	if j4 <= j3 {
		goto cG
	}
	u = 82
	v = j4
	w = b
	x = 0
	goto c
cE:
	vi = m.G21
	vj = m.Env.PyObject_SetItem(m, b, j2, vi)
	a = m.M
	j3 = vj
	goto cF
cG:
	vk = *(*int32)(unsafe.Add(a, uint32(b)+4))
	vl = m.G9
	vm = m.G1
	j5 = *(*int32)(unsafe.Add(a, uint32(vm)+uint32(_consts[180])))
	if vk != vl {
		goto cH
	}
	vn = m.G21
	vo = m.Env.PyDict_SetItem(m, b, j5, vn)
	a = m.M
	j6 = vo
cI:
	j7 = 0
	if j7 <= j6 {
		goto cJ
	}
	u = 83
	v = j7
	w = b
	x = 0
	goto c
cH:
	vp = m.G21
	vq = m.Env.PyObject_SetItem(m, b, j5, vp)
	a = m.M
	j6 = vq
	goto cI
cJ:
	vr = *(*int32)(unsafe.Add(a, uint32(b)+4))
	vs = m.G9
	vt = m.G1
	j8 = *(*int32)(unsafe.Add(a, uint32(vt)+uint32(_consts[141])))
	if vr != vs {
		goto cK
	}
	vu = m.G21
	vv = m.Env.PyDict_SetItem(m, b, j8, vu)
	a = m.M
	j9 = vv
cL:
	ka = 0
	if ka <= j9 {
		goto cM
	}
	u = 84
	v = ka
	w = b
	x = 0
	goto c
cK:
	vw = m.G21
	vx = m.Env.PyObject_SetItem(m, b, j8, vw)
	a = m.M
	j9 = vx
	goto cL
cM:
	vy = *(*int32)(unsafe.Add(a, uint32(b)+4))
	vz = m.G9
	kb = m.G1
	kc = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[70])))
	kd = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[142])))
	if vy != vz {
		goto cN
	}
	vA = m.Env.PyDict_SetItem(m, b, kd, kc)
	a = m.M
	ke = vA
cO:
	kf = 0
	if kf <= ke {
		goto cP
	}
	u = 85
	v = kf
	w = b
	x = 0
	goto c
cN:
	vB = m.Env.PyObject_SetItem(m, b, kd, kc)
	a = m.M
	ke = vB
	goto cO
cP:
	vC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	vD = m.G9
	vE = m.G1
	kg = *(*int32)(unsafe.Add(a, uint32(vE)+uint32(_consts[144])))
	if vC != vD {
		goto cQ
	}
	vF = m.G5
	vG = m.Env.PyDict_SetItem(m, b, kg, vF)
	a = m.M
	kh = vG
cR:
	ki = 0
	if ki <= kh {
		goto cS
	}
	u = 86
	v = ki
	w = b
	x = 0
	goto c
cQ:
	vH = m.G5
	vI = m.Env.PyObject_SetItem(m, b, kg, vH)
	a = m.M
	kh = vI
	goto cR
cS:
	vJ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	vK = m.G9
	vL = m.G1
	kj = *(*int32)(unsafe.Add(a, uint32(vL)+uint32(_consts[146])))
	if vJ != vK {
		goto cT
	}
	vM = m.G21
	vN = m.Env.PyDict_SetItem(m, b, kj, vM)
	a = m.M
	kk = vN
cU:
	cG = 0
	if cG <= kk {
		goto cV
	}
	u = 87
	v = cG
	w = b
	x = 0
	goto c
cT:
	vO = m.G21
	vP = m.Env.PyObject_SetItem(m, b, kj, vO)
	a = m.M
	kk = vP
	goto cU
cV:
	dy = 88
	vQ = m.G1
	vR = *(*int32)(unsafe.Add(a, uint32(vQ)+uint32(_consts[130])))
	al = Fn9720(m, vR)
	a = m.M
	if al == 0 {
		a4 = dy
		a5 = cG
		a6 = b
		goto l
	}
	vS = m.G1
	kl = *(*int32)(unsafe.Add(a, uint32(vS)+uint32(_consts[132])))
	vT = *(*int32)(unsafe.Add(a, uint32(al)+4))
	km = *(*int32)(unsafe.Add(a, uint32(vT)+72))
	if km == 0 {
		goto cW
	}
	vU = m.T0[km].(func(*base.Module, int32, int32) int32)(m, al, kl)
	a = m.M
	am = vU
cX:
	if am == 0 {
		u = dy
		v = cG
		w = b
		x = al
		goto c
	}
	kn = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < kn {
		goto a8
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = ko
	if ko != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
a8:
	vW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	vX = m.G9
	vY = m.G1
	kp = *(*int32)(unsafe.Add(a, uint32(vY)+uint32(_consts[147])))
	if vW != vX {
		goto cY
	}
	vZ = m.Env.PyDict_SetItem(m, b, kp, am)
	a = m.M
	kq = vZ
cZ:
	kr = 0
	if kq < kr {
		af = dy
		ag = am
		ah = kr
		goto h
	}
	ks = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < ks {
		goto a9
	}
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = kt
	if kt != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
a9:
	v1 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	v2 = m.G9
	v3 = m.G1
	ku = *(*int32)(unsafe.Add(a, uint32(v3)+uint32(_consts[148])))
	if v1 != v2 {
		goto c0
	}
	v4 = m.G22
	v5 = m.Env.PyDict_SetItem(m, b, ku, v4)
	a = m.M
	kv = v5
c1:
	kw = 0
	if kw <= kv {
		goto c2
	}
	u = 89
	v = kw
	w = b
	x = 0
	goto c
cW:
	vV = m.Env.PyObject_GetAttr(m, al, kl)
	a = m.M
	am = vV
	goto cX
cY:
	v0 = m.Env.PyObject_SetItem(m, b, kp, am)
	a = m.M
	kq = v0
	goto cZ
h:
	m9 = 0
	f = af
	g = m9
	h = m9
	i = ag
	e = b
	j = ah
	goto a
c0:
	v6 = m.G22
	v7 = m.Env.PyObject_SetItem(m, b, ku, v6)
	a = m.M
	kv = v7
	goto c1
c2:
	v8 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	v9 = m.G9
	wa = m.G1
	kx = *(*int32)(unsafe.Add(a, uint32(wa)+uint32(_consts[149])))
	if v8 != v9 {
		goto c3
	}
	wb = m.G21
	wc = m.Env.PyDict_SetItem(m, b, kx, wb)
	a = m.M
	ky = wc
c4:
	kz = 0
	if kz <= ky {
		goto c5
	}
	u = 90
	v = kz
	w = b
	x = 0
	goto c
c3:
	wd = m.G21
	we = m.Env.PyObject_SetItem(m, b, kx, wd)
	a = m.M
	ky = we
	goto c4
c5:
	wf = *(*int32)(unsafe.Add(a, uint32(b)+4))
	wg = m.G9
	wh = m.G1
	kA = *(*int32)(unsafe.Add(a, uint32(wh)+uint32(_consts[150])))
	if wf != wg {
		goto c6
	}
	wi = m.G21
	wj = m.Env.PyDict_SetItem(m, b, kA, wi)
	a = m.M
	kB = wj
c7:
	kC = 0
	if kC <= kB {
		goto c8
	}
	u = 91
	v = kC
	w = b
	x = 0
	goto c
c6:
	wk = m.G21
	wl = m.Env.PyObject_SetItem(m, b, kA, wk)
	a = m.M
	kB = wl
	goto c7
c8:
	wm = *(*int32)(unsafe.Add(a, uint32(b)+4))
	wn = m.G9
	wo = m.G1
	kD = *(*int32)(unsafe.Add(a, uint32(wo)+uint32(_consts[151])))
	if wm != wn {
		goto c9
	}
	wp = m.G21
	wq = m.Env.PyDict_SetItem(m, b, kD, wp)
	a = m.M
	kE = wq
da:
	dz = 0
	if dz <= kE {
		goto db
	}
	u = 92
	v = dz
	w = b
	x = 0
	goto c
c9:
	wr = m.G21
	ws = m.Env.PyObject_SetItem(m, b, kD, wr)
	a = m.M
	kE = ws
	goto da
db:
	kF = 93
	aR = m.Env.PyDict_New(m)
	a = m.M
	if aR == 0 {
		a4 = kF
		a5 = dz
		a6 = b
		goto l
	}
	wt = *(*int32)(unsafe.Add(a, uint32(b)+4))
	wu = m.G9
	wv = m.G1
	kG = *(*int32)(unsafe.Add(a, uint32(wv)+uint32(_consts[152])))
	if wt != wu {
		goto dc
	}
	ww = m.Env.PyDict_SetItem(m, b, kG, aR)
	a = m.M
	kH = ww
dd:
	kI = 0
	if kH < kI {
		af = kF
		ag = aR
		ah = kI
		goto h
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < kJ {
		goto ba
	}
	kK = kJ + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = kK
	if kK != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
ba:
	wy = *(*int32)(unsafe.Add(a, uint32(b)+4))
	wz = m.G9
	wA = m.G1
	kL = *(*int32)(unsafe.Add(a, uint32(wA)+uint32(_consts[154])))
	if wy != wz {
		goto de
	}
	wB = m.G21
	wC = m.Env.PyDict_SetItem(m, b, kL, wB)
	a = m.M
	kM = wC
df:
	dA = 0
	if dA <= kM {
		goto dg
	}
	u = 94
	v = dA
	w = b
	x = 0
	goto c
dc:
	wx = m.Env.PyObject_SetItem(m, b, kG, aR)
	a = m.M
	kH = wx
	goto dd
de:
	wD = m.G21
	wE = m.Env.PyObject_SetItem(m, b, kL, wD)
	a = m.M
	kM = wE
	goto df
dg:
	kN = 95
	aS = m.Env.PyDict_New(m)
	a = m.M
	if aS == 0 {
		a4 = kN
		a5 = dA
		a6 = b
		goto l
	}
	wF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	wG = m.G9
	wH = m.G1
	kO = *(*int32)(unsafe.Add(a, uint32(wH)+uint32(_consts[155])))
	if wF != wG {
		goto dh
	}
	wI = m.Env.PyDict_SetItem(m, b, kO, aS)
	a = m.M
	kP = wI
di:
	kQ = 0
	if kP < kQ {
		af = kN
		ag = aS
		ah = kQ
		goto h
	}
	kR = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < kR {
		goto bb
	}
	kS = kR + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = kS
	if kS != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
bb:
	wK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	wL = m.G9
	wM = m.G1
	kT = *(*int32)(unsafe.Add(a, uint32(wM)+uint32(_consts[157])))
	if wK != wL {
		goto dj
	}
	wN = m.G21
	wO = m.Env.PyDict_SetItem(m, b, kT, wN)
	a = m.M
	kU = wO
dk:
	kV = 0
	if kV <= kU {
		goto dl
	}
	u = 96
	v = kV
	w = b
	x = 0
	goto c
dh:
	wJ = m.Env.PyObject_SetItem(m, b, kO, aS)
	a = m.M
	kP = wJ
	goto di
dj:
	wP = m.G21
	wQ = m.Env.PyObject_SetItem(m, b, kT, wP)
	a = m.M
	kU = wQ
	goto dk
dl:
	wR = *(*int32)(unsafe.Add(a, uint32(b)+4))
	wS = m.G9
	wT = m.G1
	kW = *(*int32)(unsafe.Add(a, uint32(wT)+uint32(_consts[158])))
	if wR != wS {
		goto dm
	}
	wU = m.G21
	wV = m.Env.PyDict_SetItem(m, b, kW, wU)
	a = m.M
	kX = wV
dn:
	dB = 0
	if dB <= kX {
		goto do
	}
	u = 97
	v = dB
	w = b
	x = 0
	goto c
dm:
	wW = m.G21
	wX = m.Env.PyObject_SetItem(m, b, kW, wW)
	a = m.M
	kX = wX
	goto dn
do:
	kY = 98
	wY = m.G1
	wZ = *(*int32)(unsafe.Add(a, uint32(wY)+uint32(_consts[104])))
	aT = Fn9720(m, wZ)
	a = m.M
	if aT == 0 {
		a4 = kY
		a5 = dB
		a6 = b
		goto l
	}
	w0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	w1 = m.G9
	w2 = m.G1
	kZ = *(*int32)(unsafe.Add(a, uint32(w2)+uint32(_consts[159])))
	if w0 != w1 {
		goto dp
	}
	w3 = m.Env.PyDict_SetItem(m, b, kZ, aT)
	a = m.M
	k0 = w3
dq:
	k1 = 0
	if k0 < k1 {
		af = kY
		ag = aT
		ah = k1
		goto h
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < k2 {
		goto bc
	}
	k3 = k2 + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = k3
	if k3 != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
bc:
	w5 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	w6 = m.G9
	w7 = m.G1
	k4 = *(*int32)(unsafe.Add(a, uint32(w7)+uint32(_consts[161])))
	if w5 != w6 {
		goto dr
	}
	w8 = m.G5
	w9 = m.Env.PyDict_SetItem(m, b, k4, w8)
	a = m.M
	k5 = w9
ds:
	k6 = 0
	if k6 <= k5 {
		goto dt
	}
	u = 99
	v = k6
	w = b
	x = 0
	goto c
dp:
	w4 = m.Env.PyObject_SetItem(m, b, kZ, aT)
	a = m.M
	k0 = w4
	goto dq
dr:
	xa = m.G5
	xb = m.Env.PyObject_SetItem(m, b, k4, xa)
	a = m.M
	k5 = xb
	goto ds
dt:
	xc = *(*int32)(unsafe.Add(a, uint32(b)+4))
	xd = m.G9
	k7 = m.G1
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)+uint32(_consts[60])))
	k9 = *(*int32)(unsafe.Add(a, uint32(k7)+uint32(_consts[163])))
	if xc != xd {
		goto du
	}
	xe = m.Env.PyDict_SetItem(m, b, k9, k8)
	a = m.M
	la = xe
dv:
	dC = 0
	if dC <= la {
		goto dw
	}
	u = 100
	v = dC
	w = b
	x = 0
	goto c
du:
	xf = m.Env.PyObject_SetItem(m, b, k9, k8)
	a = m.M
	la = xf
	goto dv
dw:
	lb = 101
	aU = m.Env.PyDict_New(m)
	a = m.M
	if aU == 0 {
		a4 = lb
		a5 = dC
		a6 = b
		goto l
	}
	xg = *(*int32)(unsafe.Add(a, uint32(b)+4))
	xh = m.G9
	xi = m.G1
	lc = *(*int32)(unsafe.Add(a, uint32(xi)+uint32(_consts[165])))
	if xg != xh {
		goto dx
	}
	xj = m.Env.PyDict_SetItem(m, b, lc, aU)
	a = m.M
	ld = xj
dy:
	le = 0
	if ld < le {
		af = lb
		ag = aU
		ah = le
		goto h
	}
	lf = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < lf {
		goto bd
	}
	lg = lf + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = lg
	if lg != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
bd:
	dD = 0
	dE = 102
	xl = m.G1
	xm = *(*int32)(unsafe.Add(a, uint32(xl)+uint32(_consts[87])))
	an = Fn9720(m, xm)
	a = m.M
	if an == dD {
		aw = dE
		ax = b
		ay = dD
		goto j
	}
	xn = m.G1
	lh = *(*int32)(unsafe.Add(a, uint32(xn)+uint32(_consts[186])))
	xo = *(*int32)(unsafe.Add(a, uint32(an)+4))
	li = *(*int32)(unsafe.Add(a, uint32(xo)+72))
	if li == 0 {
		goto dz
	}
	xp = m.T0[li].(func(*base.Module, int32, int32) int32)(m, an, lh)
	a = m.M
	ao = xp
dA:
	if ao == 0 {
		co = dE
		cp = an
		cq = dD
		goto s
	}
	lj = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < lj {
		goto be
	}
	lk = lj + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = lk
	if lk != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
be:
	xr = *(*int32)(unsafe.Add(a, uint32(b)+4))
	xs = m.G9
	xt = m.G1
	ll = *(*int32)(unsafe.Add(a, uint32(xt)+uint32(_consts[167])))
	if xr != xs {
		goto dB
	}
	xu = m.Env.PyDict_SetItem(m, b, ll, ao)
	a = m.M
	lm = xu
dC:
	ln = 0
	if ln <= lm {
		goto dD
	}
	lo = 0
	f = dE
	g = lo
	h = lo
	i = ln
	e = b
	j = ao
	goto a
dx:
	xk = m.Env.PyObject_SetItem(m, b, lc, aU)
	a = m.M
	ld = xk
	goto dy
z:
	m8 = 0
	f = cI
	g = cJ
	h = m8
	i = cK
	e = b
	j = m8
	goto a
j:
	u = aw
	v = 0
	w = ax
	x = ay
	goto c
dz:
	xq = m.Env.PyObject_GetAttr(m, an, lh)
	a = m.M
	ao = xq
	goto dA
dB:
	xv = m.Env.PyObject_SetItem(m, b, ll, ao)
	a = m.M
	lm = xv
	goto dC
dD:
	lp = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < lp {
		goto bf
	}
	lq = lp + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = lq
	if lq != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
bf:
	lr = 0
	dF = 103
	xw = m.G1
	xx = *(*int32)(unsafe.Add(a, uint32(xw)+uint32(_consts[87])))
	ap = Fn9720(m, xx)
	a = m.M
	if ap == 0 {
		nn = dF
		no = 0
		np = lr
		nq = b
		goto U
	}
	xy = m.G1
	ls = *(*int32)(unsafe.Add(a, uint32(xy)+uint32(_consts[187])))
	xz = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	lt = *(*int32)(unsafe.Add(a, uint32(xz)+72))
	if lt == 0 {
		goto dE
	}
	xA = m.T0[lt].(func(*base.Module, int32, int32) int32)(m, ap, ls)
	a = m.M
	aq = xA
dF:
	if aq == 0 {
		co = dF
		cp = lr
		cq = ap
		goto s
	}
	lu = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < lu {
		goto bg
	}
	lv = lu + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = lv
	if lv != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
bg:
	xC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	xD = m.G9
	xE = m.G1
	lw = *(*int32)(unsafe.Add(a, uint32(xE)+uint32(_consts[169])))
	if xC != xD {
		goto dG
	}
	xF = m.Env.PyDict_SetItem(m, b, lw, aq)
	a = m.M
	lx = xF
dH:
	ly = 0
	if ly <= lx {
		goto dI
	}
	lz = 0
	f = dF
	g = lz
	h = lz
	i = aq
	e = b
	j = ly
	goto a
dE:
	xB = m.Env.PyObject_GetAttr(m, ap, ls)
	a = m.M
	aq = xB
	goto dF
dG:
	xG = m.Env.PyObject_SetItem(m, b, lw, aq)
	a = m.M
	lx = xG
	goto dH
dI:
	lA = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < lA {
		goto bh
	}
	lB = lA + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = lB
	if lB != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
bh:
	lC = 104
	aV = m.Env.PyDict_New(m)
	a = m.M
	if aV == 0 {
		S = lC
		T = b
		goto e
	}
	xH = *(*int32)(unsafe.Add(a, uint32(b)+4))
	xI = m.G9
	xJ = m.G1
	lD = *(*int32)(unsafe.Add(a, uint32(xJ)+uint32(_consts[171])))
	if xH != xI {
		goto dJ
	}
	xK = m.Env.PyDict_SetItem(m, b, lD, aV)
	a = m.M
	lE = xK
dK:
	lF = 0
	if lE < lF {
		af = lC
		ag = aV
		ah = lF
		goto h
	}
	lG = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < lG {
		goto bi
	}
	lH = lG + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = lH
	if lH != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
bi:
	xM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	xN = m.G9
	xO = m.G1
	lI = *(*int32)(unsafe.Add(a, uint32(xO)+uint32(_consts[173])))
	if xM != xN {
		goto dL
	}
	xP = m.G21
	xQ = m.Env.PyDict_SetItem(m, b, lI, xP)
	a = m.M
	lJ = xQ
dM:
	lK = 0
	if lK <= lJ {
		goto dN
	}
	u = 105
	v = lK
	w = b
	x = 0
	goto c
dJ:
	xL = m.Env.PyObject_SetItem(m, b, lD, aV)
	a = m.M
	lE = xL
	goto dK
dL:
	xR = m.G21
	xS = m.Env.PyObject_SetItem(m, b, lI, xR)
	a = m.M
	lJ = xS
	goto dM
dN:
	xT = *(*int32)(unsafe.Add(a, uint32(b)+4))
	xU = m.G9
	xV = m.G1
	lL = *(*int32)(unsafe.Add(a, uint32(xV)+uint32(_consts[174])))
	if xT != xU {
		goto dO
	}
	xW = m.G22
	xX = m.Env.PyDict_SetItem(m, b, lL, xW)
	a = m.M
	lM = xX
dP:
	lN = 0
	if lN <= lM {
		goto dQ
	}
	u = 106
	v = lN
	w = b
	x = 0
	goto c
dO:
	xY = m.G22
	xZ = m.Env.PyObject_SetItem(m, b, lL, xY)
	a = m.M
	lM = xZ
	goto dP
dQ:
	x0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	x1 = m.G9
	lO = m.G1
	lP = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[188])))
	lQ = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[175])))
	if x0 != x1 {
		goto dR
	}
	x2 = m.Env.PyDict_SetItem(m, b, lQ, lP)
	a = m.M
	lR = x2
dS:
	lS = 0
	if lS <= lR {
		goto dT
	}
	u = 110
	v = lS
	w = b
	x = 0
	goto c
dR:
	x3 = m.Env.PyObject_SetItem(m, b, lQ, lP)
	a = m.M
	lR = x3
	goto dS
dT:
	x4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	x5 = m.G9
	x6 = m.G1
	lT = *(*int32)(unsafe.Add(a, uint32(x6)+uint32(_consts[185])))
	if x4 != x5 {
		goto dU
	}
	x7 = m.G21
	x8 = m.Env.PyDict_SetItem(m, b, lT, x7)
	a = m.M
	lU = x8
dV:
	lV = 0
	if lV <= lU {
		goto dW
	}
	u = 113
	v = lV
	w = b
	x = 0
	goto c
dU:
	x9 = m.G21
	ya = m.Env.PyObject_SetItem(m, b, lT, x9)
	a = m.M
	lU = ya
	goto dV
dW:
	yb = *(*int32)(unsafe.Add(a, uint32(b)+4))
	yc = m.G9
	lW = m.G1
	lX = *(*int32)(unsafe.Add(a, uint32(lW)+uint32(_consts[189])))
	lY = *(*int32)(unsafe.Add(a, uint32(lW)+uint32(_consts[177])))
	if yb != yc {
		goto dX
	}
	yd = m.Env.PyDict_SetItem(m, b, lY, lX)
	a = m.M
	lZ = yd
dY:
	dG = 0
	if dG <= lZ {
		goto dZ
	}
	u = 115
	v = dG
	w = b
	x = 0
	goto c
dX:
	ye = m.Env.PyObject_SetItem(m, b, lY, lX)
	a = m.M
	lZ = ye
	goto dY
dZ:
	bA = 117
	O = m.Env.PyDict_New(m)
	a = m.M
	if O == 0 {
		a4 = bA
		a5 = dG
		a6 = b
		goto l
	}
	l1 = 0
	l2 = m.G1
	yf = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[190])))
	yg = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[191])))
	yh = m.Env.PyDict_SetItem(m, O, yf, yg)
	a = m.M
	if yh < l1 {
		co = bA
		cp = O
		cq = l1
		goto s
	}
	dH = 0
	l3 = m.G1
	yi = *(*int32)(unsafe.Add(a, uint32(l3)+uint32(_consts[121])))
	yj = *(*int32)(unsafe.Add(a, uint32(l3)+uint32(_consts[120])))
	yk = m.Env.PyDict_SetItem(m, O, yi, yj)
	a = m.M
	if yk < dH {
		cI = bA
		cJ = dH
		cK = O
		goto z
	}
	cd = m.G1
	yl = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[192])))
	ym = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[118])))
	yn = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[57])))
	yo = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[193])))
	ar = Fn9725(m, cd+875312, 2, yl, ym, yn, yo)
	a = m.M
	if ar == 0 {
		cI = bA
		cJ = dH
		cK = O
		goto z
	}
	yp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ar)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ar)+76)) = O
	ce = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ce {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ce + 1
	if ce == 1073741823 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ce
	if ce != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
F:
	aW = Fn9730(m, ar)
	a = m.M
	if aW == 0 {
		aw = bA
		ax = b
		ay = ar
		goto j
	}
	l4 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < l4 {
		goto bj
	}
	l5 = l4 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = l5
	if l5 != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
bj:
	yq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	yr = m.G9
	ys = m.G1
	l6 = *(*int32)(unsafe.Add(a, uint32(ys)+uint32(_consts[194])))
	if yq != yr {
		goto d0
	}
	yt = m.Env.PyDict_SetItem(m, b, l6, aW)
	a = m.M
	l7 = yt
d1:
	l8 = 0
	if l7 < l8 {
		af = bA
		ag = aW
		ah = l8
		goto h
	}
	l9 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < l9 {
		goto bk
	}
	ma = l9 + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = ma
	if ma != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
bk:
	bB = 142
	P = m.Env.PyDict_New(m)
	a = m.M
	if P == 0 {
		S = bB
		T = b
		goto e
	}
	mb = 0
	mc = m.G1
	yv = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[195])))
	yw = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[196])))
	yx = m.Env.PyDict_SetItem(m, P, yv, yw)
	a = m.M
	if yx < mb {
		co = bB
		cp = P
		cq = mb
		goto s
	}
	dI = 0
	md = m.G1
	yy = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[121])))
	yz = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[122])))
	yA = m.Env.PyDict_SetItem(m, P, yy, yz)
	a = m.M
	if yA < dI {
		cI = bB
		cJ = dI
		cK = P
		goto z
	}
	cf = m.G1
	yB = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[197])))
	yC = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[118])))
	yD = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[57])))
	yE = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[198])))
	as = Fn9725(m, cf+875328, 2, yB, yC, yD, yE)
	a = m.M
	if as == 0 {
		cI = bB
		cJ = dI
		cK = P
		goto z
	}
	yF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, as)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(as)+76)) = P
	cg = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cg {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = cg + 1
	if cg == 1073741823 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = cg
	if cg != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
G:
	aX = Fn9730(m, as)
	a = m.M
	if aX == 0 {
		aw = bB
		ax = b
		ay = as
		goto j
	}
	me = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < me {
		goto bl
	}
	mf = me + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = mf
	if mf != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
bl:
	yG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	yH = m.G9
	yI = m.G1
	mg = *(*int32)(unsafe.Add(a, uint32(yI)+uint32(_consts[199])))
	if yG != yH {
		goto d2
	}
	yJ = m.Env.PyDict_SetItem(m, b, mg, aX)
	a = m.M
	mh = yJ
d3:
	mi = 0
	if mh < mi {
		af = bB
		ag = aX
		ah = mi
		goto h
	}
	mj = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < mj {
		goto bm
	}
	mk = mj + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = mk
	if mk != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
bm:
	ml = m.G1
	yL = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[60])))
	yM = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[115])))
	mm = 0
	yN = m.G8
	aY = Fn9727(m, yN, yM, yL, b, mm)
	a = m.M
	if aY != 0 {
		goto d4
	}
	u = 80
	v = 0
	w = b
	x = mm
	goto c
d0:
	yu = m.Env.PyObject_SetItem(m, b, l6, aW)
	a = m.M
	l7 = yu
	goto d1
d2:
	yK = m.Env.PyObject_SetItem(m, b, mg, aX)
	a = m.M
	mh = yK
	goto d3
d4:
	yO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aY)
	a = m.M
	mn = 0
	mo = m.G1
	yP = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[57])))
	yQ = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[115])))
	yR = m.Env.PyDict_SetItem(m, yP, yQ, aY)
	a = m.M
	if !(mn <= yR) {
		af = 80
		ag = aY
		ah = mn
		goto h
	}
	mp = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < mp {
		goto bn
	}
	mq = mp + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = mq
	if mq != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
bn:
	mr = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < mr {
		goto bo
	}
	ms = mr + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ms
	if ms != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
bo:
	Q = m.Env.PyDict_New(m)
	a = m.M
	if Q == 0 {
		l = L
		k = c
		n = 150
		goto b
	}
	mt = 0
	dJ = 150
	mu = m.G1
	yS = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[200])))
	yT = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[201])))
	yU = m.Env.PyDict_SetItem(m, Q, yS, yT)
	a = m.M
	if yU < mt {
		aw = dJ
		ax = Q
		ay = mt
		goto j
	}
	mv = 0
	mw = m.G1
	yV = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[121])))
	yW = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[202])))
	yX = m.Env.PyDict_SetItem(m, Q, yV, yW)
	a = m.M
	if yX < mv {
		aw = dJ
		ax = Q
		ay = mv
		goto j
	}
	dK = 0
	ch = m.G1
	yY = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[203])))
	yZ = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[118])))
	y0 = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[57])))
	y1 = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[204])))
	at = Fn9725(m, ch+875344, dK, yY, yZ, y0, y1)
	a = m.M
	if at == dK {
		m5 = dJ
		m6 = Q
		m7 = dK
		goto bp
	}
	y2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, at)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(at)+76)) = Q
	ci = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ci {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ci + 1
	if ci == 1073741823 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ci
	if ci != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
H:
	mx = 0
	my = m.G1
	y3 = *(*int32)(unsafe.Add(a, uint32(my)+uint32(_consts[57])))
	y4 = *(*int32)(unsafe.Add(a, uint32(my)+uint32(_consts[203])))
	y5 = m.Env.PyDict_SetItem(m, y3, y4, at)
	a = m.M
	if mx <= y5 {
		goto d5
	}
	dN = 150
	dO = mx
	dP = at
bq:
	m1 = dN
	m2 = dO
	m3 = dP
	m4 = 0
d6:
	dQ = 0
	bQ = dQ
	bR = m1
	bS = dQ
	bT = m2
	bU = m3
	bV = m4
	bW = dQ
	goto v
bp:
	dR = 0
	f = m5
	g = dR
	h = dR
	i = dR
	e = m6
	j = m7
	goto a
d5:
	mz = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < mz {
		goto br
	}
	mA = mz + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = mA
	if mA != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
br:
	R = m.Env.PyDict_New(m)
	a = m.M
	if R == 0 {
		l = L
		k = c
		n = 169
		goto b
	}
	mB = 0
	mC = m.G1
	y6 = *(*int32)(unsafe.Add(a, uint32(mC)+uint32(_consts[205])))
	y7 = *(*int32)(unsafe.Add(a, uint32(mC)+uint32(_consts[206])))
	y8 = m.Env.PyDict_SetItem(m, R, y6, y7)
	a = m.M
	if y8 < mB {
		cn = mB
		goto t
	}
	mD = 0
	mE = m.G1
	y9 = *(*int32)(unsafe.Add(a, uint32(mE)+uint32(_consts[207])))
	za = *(*int32)(unsafe.Add(a, uint32(mE)+uint32(_consts[206])))
	zb = m.Env.PyDict_SetItem(m, R, y9, za)
	a = m.M
	if zb < mD {
		cn = mD
		goto t
	}
	mF = 0
	mG = m.G1
	zc = *(*int32)(unsafe.Add(a, uint32(mG)+uint32(_consts[208])))
	zd = *(*int32)(unsafe.Add(a, uint32(mG)+uint32(_consts[91])))
	ze = m.Env.PyDict_SetItem(m, R, zc, zd)
	a = m.M
	if ze < mF {
		cn = mF
		goto t
	}
	mH = 0
	mI = m.G1
	zf = *(*int32)(unsafe.Add(a, uint32(mI)+uint32(_consts[121])))
	zg = *(*int32)(unsafe.Add(a, uint32(mI)+uint32(_consts[206])))
	zh = m.Env.PyDict_SetItem(m, R, zf, zg)
	a = m.M
	if zh < mH {
		cn = mH
		goto t
	}
	dL = 0
	cj = m.G1
	zi = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[209])))
	zj = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[118])))
	zk = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[57])))
	zl = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[210])))
	au = Fn9725(m, cj+875360, dL, zi, zj, zk, zl)
	a = m.M
	if au == dL {
		cn = dL
		goto t
	}
	zm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, au)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(au)+76)) = R
	ck = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ck {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ck + 1
	if ck == 1073741823 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ck
	if ck != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
I:
	mJ = 0
	mK = m.G1
	zn = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[57])))
	zo = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[209])))
	zp = m.Env.PyDict_SetItem(m, zn, zo, au)
	a = m.M
	if mJ <= zp {
		goto d7
	}
	u = 169
	v = mJ
	w = au
	x = 0
	goto c
t:
	m1 = 169
	m2 = 0
	m3 = R
	m4 = cn
	goto d6
d7:
	mL = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < mL {
		goto bs
	}
	mM = mL + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = mM
	if mM != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
bs:
	J = m.Env.PyDict_New(m)
	a = m.M
	if J == 0 {
		l = L
		k = c
		n = 186
		goto b
	}
	mN = 0
	cH = 186
	mO = m.G1
	zq = *(*int32)(unsafe.Add(a, uint32(mO)+uint32(_consts[200])))
	zr = *(*int32)(unsafe.Add(a, uint32(mO)+uint32(_consts[202])))
	zs = m.Env.PyDict_SetItem(m, J, zq, zr)
	a = m.M
	if zs < mN {
		aw = cH
		ax = J
		ay = mN
		goto j
	}
	mP = 0
	mQ = m.G1
	zt = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[211])))
	zu = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[191])))
	zv = m.Env.PyDict_SetItem(m, J, zt, zu)
	a = m.M
	if zv < mP {
		aw = cH
		ax = J
		ay = mP
		goto j
	}
	mR = 0
	mS = m.G1
	zw = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[121])))
	zx = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[122])))
	zy = m.Env.PyDict_SetItem(m, J, zw, zx)
	a = m.M
	if zy < mR {
		aw = cH
		ax = J
		ay = mR
		goto j
	}
	dM = 0
	cl = m.G1
	zz = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[212])))
	zA = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[118])))
	zB = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[57])))
	zC = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[213])))
	av = Fn9725(m, cl+875376, dM, zz, zA, zB, zC)
	a = m.M
	if av == dM {
		m5 = cH
		m6 = J
		m7 = dM
		goto bp
	}
	zD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, av)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(av)+76)) = J
	cm = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cm {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = cm + 1
	if cm == 1073741823 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = cm
	if cm != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
J:
	mT = 0
	mU = m.G1
	zE = *(*int32)(unsafe.Add(a, uint32(mU)+uint32(_consts[57])))
	zF = *(*int32)(unsafe.Add(a, uint32(mU)+uint32(_consts[212])))
	zG = m.Env.PyDict_SetItem(m, zE, zF, av)
	a = m.M
	if !(mT <= zG) {
		dN = 186
		dO = mT
		dP = av
		goto bq
	}
	mV = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < mV {
		goto bt
	}
	mW = mV + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = mW
	if mW != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
bt:
	bC = m.Env.PyDict_New(m)
	a = m.M
	if bC == 0 {
		goto f
	}
	mX = 0
	mY = m.G1
	zH = *(*int32)(unsafe.Add(a, uint32(mY)+uint32(_consts[57])))
	zI = *(*int32)(unsafe.Add(a, uint32(mY)+uint32(_consts[214])))
	zJ = m.Env.PyDict_SetItem(m, zH, zI, bC)
	a = m.M
	if !(mX <= zJ) {
		dN = 1
		dO = mX
		dP = bC
		goto bq
	}
	mZ = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < mZ {
		ai = c
		goto i
	}
	m0 = mZ + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = m0
	if m0 != 0 {
		ai = c
		goto i
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
	ai = c
	goto i
by:
	zR = m.Env.PyErr_Occurred(m)
	a = m.M
	if zR != 0 {
		ai = k
		goto i
	}
	zS = m.G1
	zT = m.G3
	zU = *(*int32)(unsafe.Add(a, uint32(zT)))
	m.Env.PyErr_SetString(m, zU, zS+56233)
	a = m.M
	ai = k
	goto i
bA:
	nU = 0
	goto bB
}
