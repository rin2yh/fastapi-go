//go:build !arm64 && !amd64

package p70

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p69"
	"unsafe"
)

func Fn1089(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ce, fR, b, fS, bx, by, cf, bz, fT, fU, D, aX, fV, fW, fX, aY int32
	var cg, h, ch, ci, fY, bA, fZ, ag, cj, aZ, f0, f1, f2, ck, cl, cm int32
	var f3, f4, f5, cn, p, f6, f7, bB, bC, co, cp, cq, cr, N, ah, cs int32
	var ct, cu, c, cv, cw, cx, cy, f8, f9, ga, gb, cz, cA, cB, cC, E int32
	var cD, gc, bD, gd, ai, cE, cF, ge, gf, gg, cG, F, cH, cI, cJ, cK int32
	var cL, cM, cN, d, g, gh, gi, gj, gk, cO, cP, bE, G, cQ, gl, bF int32
	var gm, aj, cR, cS, gn, gp, gq, cT, H, cU, cV, cW, cX, cY, cZ, c0 int32
	var gr, bG, gs, ak, c1, c2, gt, gu, gv, c3, q, gw, gx, bH, bI, c4 int32
	var c5, c6, c7, al, c8, O, c9, i, da, db, dc, dd, de, gy, gz, df int32
	var dg, a0, dh, gA, di, bJ, dj, dk, am, gB, gC, gD, gE, bK, dl, dm int32
	var dn, gF, gG, gH, a1, do, bL, dp, bM, dq, dr, an, ao, ds, dt, k int32
	var du, dv, gI, bN, I, ap, dw, gJ, gK, dx, dy, dz, dA, dB, e, f int32
	var dC, dD, dE, dF, gL, gM, dG, a2, dH, gN, gO, gP, gQ, a3, dI, dJ int32
	var gR, gS, gT, gU, dK, P, dL, gV, bO, gW, aq, dM, dN, gX, gY, gZ int32
	var dO, Q, dP, dQ, dR, dS, g0, g1, y, g2, dT, g3, dU, g4, g5, l int32
	var bP, dV, dW, g6, J, dX, bQ, g7, g8, ar, dY, g9, ha, z, dZ, d0 int32
	var d1, d2, d3, d4, hb, hc, d5, hd, he, hf, hg, hh, hi, bR, bS, d6 int32
	var d7, d8, d9, bT, ea, as, eb, at, ec, ed, ee, ef, a4, eg, eh, ei int32
	var a5, ej, ek, el, em, j, en, hj, eo, hk, hl, hm, hn, au, bU, ep int32
	var eq, ho, er, hp, hq, hr, hs, ht, es, hu, et, hv, av, eu, hw, ev int32
	var a6, ew, ex, ey, hx, bV, hy, aw, ez, eA, hz, hA, hB, eB, n, hC int32
	var hD, eC, a7, eD, hE, eE, hF, hG, hH, bW, a8, eF, eG, eH, eI, eJ int32
	var eK, eL, hI, hJ, hK, hL, hM, hN, hO, a9, eM, eN, eO, eP, eQ, eR int32
	var hP, eS, eT, hQ, hR, hS, ba, bb, bc, r, eU, eV, hT, bX, hU, ax int32
	var eW, eX, hV, hW, hX, eY, s, hY, eZ, hZ, e0, h0, h1, o, bd, e1 int32
	var e2, h2, R, e3, h3, h4, e4, A, e5, e6, e7, h5, h6, e8, h7, h8 int32
	var h9, ia, e9, fa, fb, fc, fd, fe, ff, ib, ic, bY, bZ, fg, fh, fi int32
	var fj, S, ay, fk, fl, az, fm, fn, fo, fp, fq, fr, be, fs, ft, fu int32
	var B, fv, fw, b0, bf, bg, bh, bi, bj, bk, b1, b2, b3, b4, aA, b5 int32
	var b6, fx, fy, b7, b8, b9, ca, cb, cc, cd, aB, aC, aD, aE, aF, aG int32
	var aH, fz, fA, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, fB int32
	var fC, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, fD, fE, bl int32
	var bm, bn, bo, bp, K, fF, fG, t, u, v, w, x, fH, bq, br, bs int32
	var aU, af, fI, fJ, fK, fL, bt, bu, bv, fM, fN, L, C, bw, fO, fP int32
	var fQ, aV, aW int32
	var id int64
	_, _, _, _, _, _, _, _ = fX, f2, gE, gH, hg, hM, hS, ia
	ce = 0
	fR = m.G0
	b = fR - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ce
	fS = m.G1
	id = *(*int64)(unsafe.Add(a, uint32(fS)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = id
	if l3 == ce {
		goto G
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bx < 0 {
		goto d
	}
	if bx == 0 {
		goto G
	}
	switch l2 {
	case 0:
		goto H
	case 1:
		goto aR
	default:
	}
aS:
	*(*int32)(unsafe.Add(a, uint32(b+112))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 1
	aZ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aZ + 6853
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aZ + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aZ + 106588
	f0 = m.G16
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	f2 = m.Env.PyErr_Format(m, f1, aZ+105968, b+96)
	a = m.M
d:
	fQ = m.G1
	Fn778(m, fQ+6826, 1369, fQ+2244)
	a = m.M
	aV = 0
	aW = b
g:
	m.G0 = aW + 160
	return aV
h:
	bw = *(*int32)(unsafe.Add(a, uint32(C)+148))
	if bw == 0 {
		aV = L
		aW = C
		goto g
	}
	fO = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < fO {
		aV = L
		aW = C
		goto g
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = fP
	if fP != 0 {
		aV = L
		aW = C
		goto g
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
	aV = L
	aW = C
	goto g
I:
	fM = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < fM {
		L = bu
		C = bv
		goto h
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = fN
	if fN != 0 {
		L = bu
		C = bv
		goto h
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
	L = bu
	C = bv
	goto h
r:
	fI = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < fI {
		goto J
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = fJ
	if fJ != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
J:
	if af == 0 {
		goto s
	}
	fK = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < fK {
		goto s
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = fL
	if fL != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
s:
	if bq == 0 {
		L = br
		C = bs
		goto h
	}
	bt = bq
	bu = br
	bv = bs
	goto I
a:
	fH = m.G1
	Fn778(m, fH+6826, x, fH+2244)
	a = m.M
	bq = t
	br = 0
	bs = u
	aU = v
	af = w
	goto r
i:
	if K == 0 {
		goto t
	}
	fF = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fF {
		goto t
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fG
	if fG != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
t:
	t = bl
	u = bm
	v = bn
	w = bo
	x = bp
	goto a
j:
	fD = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fD {
		bl = Y
		bm = aa
		bn = ab
		bo = ac
		bp = ad
		K = ae
		goto i
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fE
	if fE != 0 {
		bl = Y
		bm = aa
		bn = ab
		bo = ac
		bp = ad
		K = ae
		goto i
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	bl = Y
	bm = aa
	bn = ab
	bo = ac
	bp = ad
	K = ae
	goto i
e:
	if U == 0 {
		bl = T
		bm = b
		bn = c
		bo = V
		bp = W
		K = X
		goto i
	}
	Y = T
	Z = U
	aa = b
	ab = c
	ac = V
	ad = W
	ae = X
	goto j
u:
	fB = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < fB {
		T = aO
		U = aP
		V = aQ
		W = aS
		X = aT
		goto e
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = fC
	if fC != 0 {
		T = aO
		U = aP
		V = aQ
		W = aS
		X = aT
		goto e
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	T = aO
	U = aP
	V = aQ
	W = aS
	X = aT
	goto e
k:
	if aL == 0 {
		T = aI
		U = aJ
		V = aK
		W = aM
		X = aN
		goto e
	}
	aO = aI
	aP = aJ
	aQ = aK
	aR = aL
	aS = aM
	aT = aN
	goto u
v:
	fz = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < fz {
		aI = aB
		aJ = aC
		aK = aE
		aL = aF
		aM = aG
		aN = aH
		goto k
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = fA
	if fA != 0 {
		aI = aB
		aJ = aC
		aK = aE
		aL = aF
		aM = aG
		aN = aH
		goto k
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	aI = aB
	aJ = aC
	aK = aE
	aL = aF
	aM = aG
	aN = aH
	goto k
K:
	if b9 == 0 {
		aI = b7
		aJ = b8
		aK = ca
		aL = cb
		aM = cc
		aN = cd
		goto k
	}
	aB = b7
	aC = b8
	aD = b9
	aE = ca
	aF = cb
	aG = cc
	aH = cd
	goto v
w:
	fx = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < fx {
		goto L
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = fy
	if fy != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
L:
	b7 = b1
	b8 = 0
	b9 = b2
	ca = b3
	cb = b4
	cc = b5
	cd = b6
	goto K
l:
	b1 = bf
	b2 = bg
	b3 = bh
	b4 = bi
	aA = bj
	b5 = bk
	b6 = 0
	goto w
M:
	b0 = 0
	bf = h
	bg = b0
	bh = b0
	bi = b0
	bj = E
	bk = 1374
	goto l
c:
	fv = m.G1
	Fn778(m, fv+6826, B, fv+2244)
	a = m.M
	fw = 0
	bq = h
	br = fw
	bs = b
	aU = c
	af = fw
	goto r
N:
	if cB == 0 {
		goto O
	}
	cC = 0
	E = Fn945(m, h, cC, cC)
	a = m.M
	if E != 0 {
		goto aT
	}
	B = 1374
	goto c
x:
	cA = m.G1
	Fn778(m, cA+6826, 1373, cA+2244)
	a = m.M
	bt = h
	bu = 0
	bv = b
	goto I
y:
	f6 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	f7 = m.G32
	if f6 == f7 {
		goto aU
	}
	N = 0
	ah = p
	cs = b + 156
	ct = -2147483648
aV:
	cu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cu
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = N
	c = Fn770(m, ah, cs, ct)
	a = m.M
	if N == cu {
		goto z
	}
	cv = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cv {
		goto z
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cw
	if cw != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
z:
	cx = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cx {
		goto P
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cy
	if cy != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
P:
	if c == 0 {
		goto x
	}
	f8 = m.G26
	if h == f8 {
		goto Q
	}
	f9 = m.G14
	if h == f9 {
		goto Q
	}
	ga = m.G5
	if h != ga {
		goto aW
	}
Q:
	gb = m.G26
	cB = base.B2i32(h == gb)
	goto N
aX:
	cm = m.Env.PyErr_Occurred(m)
	a = m.M
	if cm == 0 {
		goto aY
	}
	f3 = m.G20
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	f5 = m.Env.PyErr_GivenExceptionMatches(m, cm, f4)
	a = m.M
	if f5 == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aY:
	cn = Fn781(m, bA)
	a = m.M
	if cn == 0 {
		goto x
	}
	p = cn
	goto y
aZ:
	if D == 0 {
		goto d
	}
	ck = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ck {
		goto d
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cl
	if cl != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto d
A:
	ch = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ch {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ch + 1
a0:
	ci = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[1])))
	bA = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[2])))
	fZ = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, fY, bA, fZ)
	a = m.M
	if ag == 0 {
		goto aX
	}
	cj = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cj {
		p = ag
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = cj + 1
	p = ag
	goto y
G:
	if l2 != 1 {
		goto aS
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l1)))
	cg = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < cg {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = cg + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aY
	h = aY
	goto A
H:
	bz = 0
	fT = m.G1
	fU = Fn924(m, l3, l1+l2<<2, b+152, bz, b+148, l2, bx, fT+6853, bz)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if fU < bz {
		goto aZ
	}
	if l2 != 0 {
		h = D
		goto A
	}
	if D != 0 {
		h = D
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b+144))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 1
	aX = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aX + 6853
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aX + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aX + 106588
	fV = m.G16
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	fX = m.Env.PyErr_Format(m, fW, aX+105968, b+128)
	a = m.M
	goto d
aR:
	by = *(*int32)(unsafe.Add(a, uint32(l1)))
	cf = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < cf {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = cf + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = by
	goto H
aU:
	bB = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(p)+12))
	co = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < co {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = co + 1
a3:
	cp = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < cp {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = cp + 1
a4:
	cq = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cq {
		goto R
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cr
	if cr != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
R:
	N = bC
	ah = bB
	cs = b + 152
	ct = 1
	goto aV
aW:
	cz = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= cz {
		cB = cz
		goto N
	}
	B = 1374
	goto c
S:
	ib = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ic = m.G32
	if ib == ic {
		goto a5
	}
	S = 0
	ay = o
	fk = b + 156
	fl = -2147483647
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = S
	az = Fn770(m, ay, fk, fl)
	a = m.M
	if S == 0 {
		goto B
	}
	fm = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fm {
		goto B
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fn
	if fn != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
B:
	fo = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fo {
		goto T
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fp
	if fp != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
T:
	fq = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < fq {
		goto U
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = fr
	if fr != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
U:
	be = 1375
	if az == 0 {
		B = be
		goto c
	}
	fs = 0
	Fn813(m, az, fs, fs)
	a = m.M
	ft = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < ft {
		B = be
		goto c
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = fu
	if fu != 0 {
		B = be
		goto c
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	B = be
	goto c
V:
	b7 = fa
	b8 = fb
	b9 = fc
	ca = fd
	cb = fe
	cc = ff
	cd = 0
	goto K
O:
	eV = m.G1
	hT = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[1])))
	bX = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[3])))
	hU = *(*int32)(unsafe.Add(a, uint32(bX)+12))
	ax = m.Env.X_PyDict_GetItem_KnownHash(m, hT, bX, hU)
	a = m.M
	if ax == 0 {
		goto a7
	}
	eW = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < eW {
		s = ax
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = eW + 1
	s = ax
W:
	hY = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[4])))
	hZ = *(*int32)(unsafe.Add(a, uint32(s)+4))
	e0 = *(*int32)(unsafe.Add(a, uint32(hZ)+72))
	if e0 == 0 {
		goto a8
	}
	h0 = m.T0[e0].(func(*base.Module, int32, int32) int32)(m, s, eZ)
	a = m.M
	o = h0
a9:
	if o != 0 {
		goto ba
	}
	bd = 0
	aB = h
	aC = bd
	aD = s
	aE = bd
	aF = bd
	aG = 1375
	aH = bd
	goto v
aT:
	cD = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[1])))
	bD = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[5])))
	gd = *(*int32)(unsafe.Add(a, uint32(bD)+12))
	ai = m.Env.X_PyDict_GetItem_KnownHash(m, gc, bD, gd)
	a = m.M
	if ai == 0 {
		goto bb
	}
	cE = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cE {
		F = ai
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = cE + 1
	F = ai
X:
	cH = 0
	cI = m.Env.PySequence_Contains(m, F, E)
	a = m.M
	if cH <= cI {
		goto bc
	}
	bf = h
	bg = 0
	bh = cH
	bi = F
	bj = E
	bk = 1374
	goto l
bb:
	cF = m.Env.PyErr_Occurred(m)
	a = m.M
	if cF == 0 {
		goto bd
	}
	ge = m.G20
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	gg = m.Env.PyErr_GivenExceptionMatches(m, cF, gf)
	a = m.M
	if gg == 0 {
		goto M
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bd:
	cG = Fn781(m, bD)
	a = m.M
	if cG == 0 {
		goto M
	}
	F = cG
	goto X
bc:
	cJ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cJ {
		goto Y
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cK
	if cK != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
Y:
	cL = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cL {
		goto Z
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cM
	if cM != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
Z:
	if cI == 1 {
		goto O
	}
	cN = b + 156
	d = h
	g = 0
f:
	gh = m.G26
	if d == gh {
		goto aa
	}
	gi = m.G14
	if d == gi {
		goto aa
	}
	gj = m.G5
	if d != gj {
		goto be
	}
aa:
	gk = m.G26
	cP = base.B2i32(d == gk)
bf:
	if cP == 0 {
		goto ab
	}
	bE = 0
	G = Fn945(m, d, bE, bE)
	a = m.M
	if G == bE {
		goto ac
	}
	cQ = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[1])))
	bF = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[5])))
	gm = *(*int32)(unsafe.Add(a, uint32(bF)+12))
	aj = m.Env.X_PyDict_GetItem_KnownHash(m, gl, bF, gm)
	a = m.M
	if aj == 0 {
		goto bg
	}
	cR = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cR {
		H = aj
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = cR + 1
	H = aj
ad:
	cU = 0
	cV = m.Env.PySequence_Contains(m, H, G)
	a = m.M
	if cU <= cV {
		goto bh
	}
	aO = d
	aP = H
	aQ = g
	aR = G
	aS = 1377
	aT = cU
	goto u
ae:
	eU = 0
	aO = d
	aP = eU
	aQ = g
	aR = G
	aS = 1377
	aT = eU
	goto u
b:
	t = d
	u = b
	v = c
	w = g
	x = r
	goto a
C:
	r = 1378
	goto b
m:
	Y = d
	Z = ba
	aa = b
	ab = c
	ac = g
	ad = bb
	ae = bc
	goto j
af:
	eQ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eQ {
		goto ag
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eR
	if eR != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ag:
	hP = Fn1032(m)
	a = m.M
	if hP != 0 {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eP
	eS = m.G1
	if I != 0 {
		goto bj
	}
	eT = 29034
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eS + eT
	hQ = m.G34
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	hS = m.Env.PyErr_Format(m, hR, eS+55203, b+80)
	a = m.M
bi:
	fa = d
	fb = 0
	fc = I
	fd = g
	fe = 0
	ff = 1378
	goto V
ah:
	Y = e
	Z = n
	aa = b
	ab = c
	ac = f
	ad = 1381
	ae = eO
	goto j
bl:
	t = e
	u = b
	v = c
	w = f
	x = 1382
	goto a
ai:
	if el == 0 {
		d = e
		g = f
		goto f
	}
	em = 0
	j = Fn945(m, e, em, em)
	a = m.M
	if j != 0 {
		goto bm
	}
	t = e
	u = b
	v = c
	w = f
	x = 1380
	goto a
ab:
	P = Fn945(m, c, -1, 1)
	a = m.M
	if P != 0 {
		goto bn
	}
	r = 1383
	goto b
bg:
	cS = m.Env.PyErr_Occurred(m)
	a = m.M
	if cS == 0 {
		goto bo
	}
	gn = m.G20
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	gq = m.Env.PyErr_GivenExceptionMatches(m, cS, gp)
	a = m.M
	if gq == 0 {
		goto ae
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bo:
	cT = Fn781(m, bF)
	a = m.M
	if cT == 0 {
		goto ae
	}
	H = cT
	goto ad
ac:
	r = 1377
	goto b
be:
	cO = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if cO < 0 {
		goto ac
	}
	cP = cO
	goto bf
bh:
	cW = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cW {
		goto aj
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cX
	if cX != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aj:
	cY = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cY {
		goto ak
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cZ
	if cZ != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ak:
	if cV != 0 {
		goto ab
	}
	c0 = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[1])))
	bG = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[6])))
	gs = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	ak = m.Env.X_PyDict_GetItem_KnownHash(m, gr, bG, gs)
	a = m.M
	if ak == 0 {
		goto bp
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < c1 {
		q = ak
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = c1 + 1
	q = ak
al:
	gw = *(*int32)(unsafe.Add(a, uint32(q)+4))
	gx = m.G32
	if gw == gx {
		goto bq
	}
	al = q
	c8 = -2147483647
	O = 0
	c9 = cN
br:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = O
	i = Fn770(m, al, c9, c8)
	a = m.M
	if O == 0 {
		goto D
	}
	da = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < da {
		goto D
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = db
	if db != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
D:
	dc = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dc {
		goto am
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dd
	if dd != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
am:
	if i == 0 {
		goto C
	}
	de = *(*int32)(unsafe.Add(a, uint32(i)+4))
	gy = m.G13
	if de == gy {
		goto bs
	}
	gz = m.G11
	if de != gz {
		goto bt
	}
	df = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if df != 2 {
		am = df
		goto an
	}
	dg = *(*int32)(unsafe.Add(a, uint32(i)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(dg)))
	dh = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < dh {
		di = dg
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = dh + 1
	gA = *(*int32)(unsafe.Add(a, uint32(i)+12))
	di = gA
bu:
	bJ = *(*int32)(unsafe.Add(a, uint32(di)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if dj <= 1073741823 {
		bM = bJ
		dq = a0
		dr = dj
		goto ao
	}
	an = bJ
	ao = a0
ap:
	ds = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ds {
		e = an
		f = ao
		goto n
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dt
	if dt == 0 {
		dz = an
		dA = i
		dB = ao
		goto aq
	}
	e = an
	f = ao
n:
	if g == 0 {
		goto E
	}
	dC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dC {
		goto E
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dD
	if dD != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
E:
	dE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dE {
		goto ar
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dF
	if dF != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ar:
	gL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gM = m.G11
	if gL != gM {
		goto bv
	}
	dG = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if dG <= a2 {
		goto as
	}
	if a2 <= dG>>1 {
		goto as
	}
	dH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dH {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = dH + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = a2 + 1
	gN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(gN+a2<<2))) = f
o:
	gR = m.G26
	if e == gR {
		goto at
	}
	gS = m.G14
	if e == gS {
		goto at
	}
	gT = m.G5
	if e != gT {
		goto bx
	}
at:
	gU = m.G26
	el = base.B2i32(e == gU)
	goto ai
bp:
	c2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c2 == 0 {
		goto by
	}
	gt = m.G20
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	gv = m.Env.PyErr_GivenExceptionMatches(m, c2, gu)
	a = m.M
	if gv == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
by:
	c3 = Fn781(m, bG)
	a = m.M
	if c3 == 0 {
		goto C
	}
	q = c3
	goto al
bq:
	bH = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(q)+12))
	c4 = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < c4 {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = c4 + 1
bz:
	c5 = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < c5 {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = c5 + 1
bA:
	c6 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < c6 {
		goto au
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = c7
	if c7 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
au:
	al = bH
	c8 = 2
	O = bI
	c9 = b + 152
	goto br
aq:
	m.Env.X_Py_Dealloc(m, dA)
	a = m.M
	e = dz
	f = dB
	goto n
bB:
	du = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < du {
		goto av
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dv
	if dv != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
av:
	gI = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(gI)+112))
	I = m.T0[bN].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if I != 0 {
		goto bC
	}
	eP = 0
	goto af
aw:
	ba = i
	bb = 1378
	bc = 0
	goto m
bt:
	k = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if k != 0 {
		goto bB
	}
	goto aw
ao:
	*(*int32)(unsafe.Add(a, uint32(bM))) = dr + 1
	an = bM
	ao = dq
	goto ap
bD:
	a1 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	do = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < do {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = do + 1
bE:
	bL = *(*int32)(unsafe.Add(a, uint32(i)+20))
	dp = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741824 <= dp {
		an = bL
		ao = a1
		goto ap
	}
	bM = bL
	dq = a1
	dr = dp
	goto ao
an:
	if am < 3 {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	gB = m.G1
	gC = m.G34
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	gE = m.Env.PyErr_Format(m, gD, gB+106052, b+48)
	a = m.M
	goto aw
bs:
	dk = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if dk == 2 {
		goto bD
	}
	am = dk
	goto an
bF:
	bK = 0
	dl = 1378
	if am < bK {
		ba = i
		bb = dl
		bc = bK
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = am
	dm = m.G1
	if am == 1 {
		goto bG
	}
	dn = 29034
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dm + dn
	gF = m.G34
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	gH = m.Env.PyErr_Format(m, gG, dm+55203, b+64)
	a = m.M
	ba = i
	bb = dl
	bc = bK
	goto m
bG:
	dn = 106588
	goto bH
bC:
	ap = m.T0[bN].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if ap == 0 {
		eP = 1
		goto af
	}
	dw = 0
	gJ = m.T0[bN].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	gK = Fn1035(m, gJ, 2)
	a = m.M
	if !(dw <= gK) {
		b1 = d
		b2 = I
		b3 = g
		b4 = ap
		aA = k
		b5 = 1378
		b6 = dw
		goto w
	}
	dx = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dx {
		e = ap
		f = I
		goto n
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dy
	if dy != 0 {
		e = ap
		f = I
		goto n
	}
	dz = ap
	dA = k
	dB = I
	goto aq
bv:
	gP = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = c
	a3 = m.Env.PyObject_VectorcallMethod(m, gQ, b+152, int32(-2147483646), int32(0))
	a = m.M
	if a3 != 0 {
		goto bI
	}
	t = e
	u = b
	v = c
	w = f
	x = 1379
	goto a
as:
	gO = m.Env.PyList_Append(m, c, f)
	a = m.M
	if 0 <= gO {
		goto o
	}
	t = e
	u = b
	v = c
	w = f
	x = 1379
	goto a
bI:
	dI = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < dI {
		goto o
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = dJ
	if dJ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
	goto o
bx:
	dK = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= dK {
		el = dK
		goto ai
	}
	t = e
	u = b
	v = c
	w = f
	x = 1380
	goto a
bn:
	dL = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[1])))
	bO = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[8])))
	gW = *(*int32)(unsafe.Add(a, uint32(bO)+12))
	aq = m.Env.X_PyDict_GetItem_KnownHash(m, gV, bO, gW)
	a = m.M
	if aq == 0 {
		goto bJ
	}
	dM = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dM {
		Q = aq
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = dM + 1
	Q = aq
ax:
	dP = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dP {
		goto ay
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dQ
	if dQ != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ay:
	dR = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dR {
		goto az
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dS
	if dS != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
az:
	if P != Q {
		goto bK
	}
	g0 = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[3])))
	y = Fn767(m, g1)
	a = m.M
	if y != 0 {
		goto bL
	}
	r = 1384
	goto b
aA:
	ba = P
	bb = 1383
	bc = 0
	goto m
bJ:
	dN = m.Env.PyErr_Occurred(m)
	a = m.M
	if dN == 0 {
		goto bM
	}
	gX = m.G20
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	gZ = m.Env.PyErr_GivenExceptionMatches(m, dN, gY)
	a = m.M
	if gZ == 0 {
		goto aA
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bM:
	dO = Fn781(m, bO)
	a = m.M
	if dO == 0 {
		goto aA
	}
	Q = dO
	goto ax
bK:
	a5 = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if a5 != 0 {
		goto bN
	}
	r = 1386
	goto b
bL:
	g2 = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[4])))
	g3 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	dU = *(*int32)(unsafe.Add(a, uint32(g3)+72))
	if dU == 0 {
		goto bO
	}
	g4 = m.T0[dU].(func(*base.Module, int32, int32) int32)(m, y, dT)
	a = m.M
	l = g4
bP:
	if l != 0 {
		goto bQ
	}
	bP = 0
	aB = d
	aC = bP
	aD = y
	aE = g
	aF = bP
	aG = 1384
	aH = bP
	goto v
bO:
	g5 = m.Env.PyObject_GetAttr(m, y, dT)
	a = m.M
	l = g5
	goto bP
bQ:
	dV = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dV {
		goto aB
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dW
	if dW != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aB:
	g6 = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[9])))
	dX = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dX {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = dX + 1
bR:
	bQ = 1385
	g7 = m.G1
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[10])))
	ar = m.Env.PyNumber_Add(m, g8, d)
	a = m.M
	if ar == 0 {
		dY = 0
		b1 = d
		b2 = dY
		b3 = g
		b4 = dY
		aA = l
		b5 = bQ
		b6 = J
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ar
	g9 = m.G1
	ha = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = J
	z = m.Env.PyObject_VectorcallMethod(m, ha, b+152, int32(-2147483646), int32(0))
	a = m.M
	dZ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dZ {
		goto aC
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = d0
	if d0 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aC:
	d1 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < d1 {
		goto aD
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = d2
	if d2 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aD:
	d3 = 0
	if z == 0 {
		bf = d
		bg = 0
		bh = g
		bi = d3
		bj = l
		bk = bQ
		goto l
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	hb = m.G33
	if d4 == hb {
		goto bS
	}
	hc = m.G5
	if z != hc {
		d5 = m.G1
		hd = *(*int32)(unsafe.Add(a, uint32(d4)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = d5 + 29308
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = hd
		he = m.G16
		hf = *(*int32)(unsafe.Add(a, uint32(he)))
		hg = m.Env.PyErr_Format(m, hf, d5+28805, b+16)
		a = m.M
		bf = d
		bg = z
		bh = g
		bi = d3
		bj = l
		bk = bQ
		goto l
	}
bS:
	hh = *(*int32)(unsafe.Add(a, uint32(l)+4))
	hi = m.G32
	if hh == hi {
		goto bT
	}
	bT = 0
	ea = -2147483647
	as = l
	eb = cN
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bT
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = z
	at = Fn770(m, as, eb, ea)
	a = m.M
	Fn744(m, bT)
	a = m.M
	ec = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ec {
		goto aE
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ed
	if ed != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aE:
	ee = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < ee {
		goto aF
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = ef
	if ef != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aF:
	a4 = 1384
	if at == 0 {
		r = a4
		goto b
	}
	eg = 0
	Fn813(m, at, eg, eg)
	a = m.M
	eh = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < eh {
		r = a4
		goto b
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = ei
	if ei != 0 {
		r = a4
		goto b
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	r = a4
	goto b
bT:
	bR = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(l)+12))
	d6 = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < d6 {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = d6 + 1
bV:
	d7 = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < d7 {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = d7 + 1
bW:
	d8 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < d8 {
		goto aG
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = d9
	if d9 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aG:
	bT = bS
	ea = 2
	as = bR
	eb = b + 152
	goto bU
bN:
	ej = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ej {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ej + 1
bX:
	*(*int32)(unsafe.Add(a, uint32(a5)+16)) = c
	ek = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ek {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ek + 1
bY:
	*(*int32)(unsafe.Add(a, uint32(a5)+20)) = d
	bq = d
	br = a5
	bs = b
	aU = c
	af = g
	goto r
bm:
	en = 1
	hj = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[10])))
	if j == eo {
		a6 = en
		goto F
	}
	hk = m.G5
	if j == hk {
		goto aH
	}
	hl = *(*int32)(unsafe.Add(a, uint32(j)+4))
	hm = m.G33
	if hl != hm {
		goto bZ
	}
	hn = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if hn != 1 {
		goto aH
	}
	au = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bU = au & 32
	ep = int32(uint32(au)>>2) & 7
	if ep == 1 {
		goto b0
	}
	if ep != 2 {
		goto b1
	}
	if bU == 0 {
		goto b2
	}
	if au&64 != 0 {
		goto b3
	}
	eq = 28
b4:
	ho = int32(*(*uint16)(unsafe.Add(a, uint32(j+eq))))
	av = ho
p:
	if av == 46 {
		a6 = en
		goto F
	}
aH:
	a6 = 0
F:
	ew = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ew {
		goto aI
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ex
	if ex != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aI:
	if a6 == 0 {
		d = e
		g = f
		goto f
	}
	ey = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[1])))
	bV = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[8])))
	hy = *(*int32)(unsafe.Add(a, uint32(bV)+12))
	aw = m.Env.X_PyDict_GetItem_KnownHash(m, hx, bV, hy)
	a = m.M
	if aw == 0 {
		goto b5
	}
	ez = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ez {
		n = aw
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = ez + 1
	n = aw
aJ:
	hC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hD = m.G11
	if hC != hD {
		goto b6
	}
	eC = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if eC <= a7 {
		goto aK
	}
	if a7 <= eC>>1 {
		goto aK
	}
	eD = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eD {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = eD + 1
b7:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = a7 + 1
	hE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(hE+a7<<2))) = n
q:
	eH = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eH {
		goto aL
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eI
	if eI != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aL:
	eJ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)+56))
	if eK == 0 {
		goto b8
	}
	eL = *(*int32)(unsafe.Add(a, uint32(eK)+4))
	if eL != 0 {
		goto b9
	}
b8:
	hI = *(*int32)(unsafe.Add(a, uint32(eJ)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = hI
	hJ = m.G1
	hK = m.G16
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	hM = m.Env.PyErr_Format(m, hL, hJ+71074, b+32)
	a = m.M
ca:
	goto bl
bZ:
	eu = 0
	hw = m.Env.PyObject_RichCompare(m, j, eo, int32(2))
	a = m.M
	ev = Fn960(m, hw)
	a = m.M
	if eu <= ev {
		a6 = ev
		goto F
	}
	T = e
	U = j
	V = f
	W = 1380
	X = eu
	goto e
b1:
	if bU == 0 {
		goto cb
	}
	if au&64 != 0 {
		goto cc
	}
	es = 28
cd:
	et = j + es
ce:
	hv = *(*int32)(unsafe.Add(a, uint32(et)))
	av = hv
	goto p
b2:
	hs = *(*int32)(unsafe.Add(a, uint32(j)+28))
	ht = int32(*(*uint16)(unsafe.Add(a, uint32(hs))))
	av = ht
	goto p
b0:
	if bU == 0 {
		goto cf
	}
	if au&64 != 0 {
		goto cg
	}
	er = 28
ch:
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(j+er))))
	av = hp
	goto p
b3:
	eq = 20
	goto b4
cf:
	hq = *(*int32)(unsafe.Add(a, uint32(j)+28))
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(hq))))
	av = hr
	goto p
cg:
	er = 20
	goto ch
cb:
	hu = *(*int32)(unsafe.Add(a, uint32(j)+28))
	et = hu
	goto ce
cc:
	es = 20
	goto cd
b5:
	eA = m.Env.PyErr_Occurred(m)
	a = m.M
	if eA == 0 {
		goto aM
	}
	hz = m.G20
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	hB = m.Env.PyErr_GivenExceptionMatches(m, eA, hA)
	a = m.M
	if hB != 0 {
		goto ci
	}
	t = e
	u = b
	v = c
	w = f
	x = 1381
	goto a
aM:
	eB = Fn781(m, bV)
	a = m.M
	if eB != 0 {
		n = eB
		goto aJ
	}
	t = e
	u = b
	v = c
	w = f
	x = 1381
	goto a
ci:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aM
b6:
	hG = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = c
	bW = 0
	a8 = m.Env.PyObject_VectorcallMethod(m, hH, b+152, int32(-2147483646), bW)
	a = m.M
	if a8 == bW {
		eO = bW
		goto ah
	}
	eF = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < eF {
		goto q
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = eG
	if eG != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
	goto q
aK:
	eE = 0
	hF = m.Env.PyList_Append(m, c, n)
	a = m.M
	if eE <= hF {
		goto q
	}
	eO = eE
	goto ah
b9:
	hN = m.G1
	hO = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[12])))
	a9 = m.T0[eL].(func(*base.Module, int32, int32) int32)(m, e, hO)
	a = m.M
	if a9 == 0 {
		goto ca
	}
	eM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eM {
		d = a9
		g = f
		goto f
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eN
	if eN != 0 {
		d = a9
		g = f
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	d = a9
	g = f
	goto f
bj:
	eT = 106588
	goto bk
a7:
	eX = m.Env.PyErr_Occurred(m)
	a = m.M
	if eX == 0 {
		goto aN
	}
	hV = m.G20
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	hX = m.Env.PyErr_GivenExceptionMatches(m, eX, hW)
	a = m.M
	if hX != 0 {
		goto cj
	}
	B = 1375
	goto c
aN:
	eY = Fn781(m, bX)
	a = m.M
	if eY != 0 {
		s = eY
		goto W
	}
	B = 1375
	goto c
cj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aN
a8:
	h1 = m.Env.PyObject_GetAttr(m, s, eZ)
	a = m.M
	o = h1
	goto a9
ba:
	e1 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < e1 {
		goto aO
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = e2
	if e2 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aO:
	h2 = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[13])))
	e3 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < e3 {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = e3 + 1
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = h
	h3 = m.G1
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = R
	e4 = 0
	A = m.Env.PyObject_VectorcallMethod(m, h4, b+152, int32(-2147483646), e4)
	a = m.M
	e5 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < e5 {
		goto aP
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = e6
	if e6 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aP:
	if A == 0 {
		Y = h
		Z = o
		aa = b
		ab = c
		ac = 0
		ad = 1376
		ae = e4
		goto j
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	h5 = m.G33
	if e7 == h5 {
		goto S
	}
	h6 = m.G5
	if A == h6 {
		goto S
	}
	e8 = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(e7)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = e8 + 29308
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h7
	h8 = m.G16
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	ia = m.Env.PyErr_Format(m, h9, e8+28805, b)
	a = m.M
	e9 = 0
	fa = h
	fb = o
	fc = A
	fd = e9
	fe = e9
	ff = 1376
	goto V
a5:
	bY = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(o)+12))
	fg = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < fg {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = fg + 1
cl:
	fh = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < fh {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = fh + 1
cm:
	fi = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fi {
		goto aQ
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fj
	if fj != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aQ:
	S = bZ
	ay = bY
	fk = b + 152
	fl = 2
	goto a6
}
func Fn4281(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var k, l, b, d, e, c, f, g, h, i int32
	var j int64
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[14])))
	b = m.Env.X_PyObject_GC_New(m, l)
	a = m.M
	if b == 0 {
	} else {
		d = 0
		*(*int32)(unsafe.Add(a, uint32(b)+67)) = d
		*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
		if l2 == d {
		} else {
			e = *(*int32)(unsafe.Add(a, uint32(l2)))
			if 1073741823 < e {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l2))) = e + 1
			}
		}
		c = 0
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
		*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(c)
		j = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
		if l4 == c {
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(l4)))
			if 1073741823 < f {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l4))) = f + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = l4
		if l3 == 0 {
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(l3)))
			if 1073741823 < g {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l3))) = g + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = l3
		if l5 == 0 {
		} else {
			h = *(*int32)(unsafe.Add(a, uint32(l5)))
			if 1073741823 < h {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l5))) = h + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+44)) = l5
		if l1 == 0 {
		} else {
			i = *(*int32)(unsafe.Add(a, uint32(l1)))
			if 1073741823 < i {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l1))) = i + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = l1
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
	}
	return b
}
func Fn4302(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aK, f7, b, c, f8, f9, ci, ga, gb, gc, ab, cj, ck, gd, ge, ac int32
	var cl, cm, cn, bq, gf, co, cp, ad, gg, cq, cr, cs, K, gh, ct, cu int32
	var ae, cv, cw, cx, aS, gi, af, cy, gj, aT, br, cz, cA, cB, cC, aL int32
	var ax, cD, cE, cF, ay, cG, cH, cI, cJ, cK, cL, cM, cN, cO, gk, aU int32
	var cP, cQ, bs, gl, cR, cS, bt, bu, aV, cT, k, bv, cU, cV, gm, bw int32
	var ag, gn, cW, bx, cX, by, cY, gp, s, t, u, gq, cZ, c0, c1, ah int32
	var gr, c2, c3, c4, L, c5, gs, c6, c7, c8, ai, c9, da, db, aW, gt int32
	var dc, aj, gu, aX, aY, dd, de, df, dg, az, aM, dh, di, dj, aA, dk int32
	var dl, dm, dn, do, dp, dq, dr, gv, aZ, ds, dt, bz, bA, bB, du, bC int32
	var bD, dv, aB, bE, bF, bG, bH, bI, gw, bJ, ak, gx, dw, bK, dx, bL int32
	var dy, gy, dz, dA, dB, dC, gz, aC, a0, dD, dE, gA, dF, dG, dH, dI int32
	var gB, gC, dJ, bM, dK, dL, v, w, x, y, z, N, A, B, a1, dM int32
	var bN, bO, bP, aN, aO, dN, dO, dP, dQ, dR, dS, dT, gD, dU, dV, dW int32
	var dX, dY, dZ, d0, d1, bQ, bR, bS, bT, bU, bV, d2, bW, bX, bY, bZ int32
	var b0, d3, q, aD, O, P, Q, R, S, T, aP, al, am, an, gE, gF int32
	var gG, gH, gI, b1, d4, d5, gJ, b2, C, D, E, F, G, H, aE, d6 int32
	var a2, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el int32
	var a3, em, en, eo, ep, eq, er, es, et, eu, ev, ew, ex, ey, i, l int32
	var n, o, p, gK, ez, gL, eA, gM, gN, gO, eB, gP, gQ, gR, gS, ao int32
	var eC, eD, eE, eF, eG, eH, gT, a4, eI, eJ, b3, b4, b5, b6, eK, eL int32
	var b7, b8, a5, a6, a7, a8, eM, gU, gV, ap, aq, ar, as, at, eN, eO int32
	var gW, gX, e, f, d, g, a9, eP, eQ, ba, eR, eS, bb, eT, eU, eV int32
	var gY, gZ, g0, aF, g1, eW, g2, g3, g4, eX, g5, g6, g7, g8, au, eY int32
	var eZ, e0, e1, e2, e3, e4, g9, e5, ha, e6, hb, hc, hd, he, e7, hf int32
	var b9, ca, cb, e8, r, aQ, U, aG, V, hg, hh, hi, hj, hk, cc, e9 int32
	var fa, hl, hm, hn, ho, cd, aH, I, J, fb, bc, fc, fd, fe, ff, bd int32
	var fg, fh, be, fi, fj, fk, bf, fl, fm, fn, bg, fo, fp, fq, bh, fr int32
	var fs, ft, fu, fv, fw, fx, fy, fz, hp, hq, av, ce, fA, fB, hr, hs int32
	var W, X, Y, Z, fC, fD, fE, fF, fG, fH, fI, fJ, j, ht, fK, hu int32
	var fL, hv, hw, hx, fM, hy, hz, hA, hB, aw, fN, fO, fP, fQ, fR, fS int32
	var fT, hC, bi, fU, fV, cf, cg, fW, fX, fY, hD, h, bj, fZ, f0, bk int32
	var f1, f2, bl, f3, f4, hE, f5, bm, aa, hF, bn, aI, aJ int32
	var f6, bo, aR, ch, bp int64
	aK = 0
	f7 = m.G0
	b = f7 - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aK
	f8 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch f8 {
	case 0:
		goto aG
	case 1:
		goto aH
	case 2:
		goto aI
	case 3:
		goto aJ
	case 4:
		goto aK
	case 5:
		goto aL
	case 6:
		goto aM
	case 7:
		goto aN
	default:
		aI = b
		aJ = aK
	}
h:
	m.G0 = aI + 32
	return aJ
W:
	*(*int32)(unsafe.Add(a, uint32(bn)+8)) = aC
	m.Env.PyObject_GC_Track(m, bn)
	a = m.M
	aI = b
	aJ = bn
	goto h
c:
	hF = *(*int32)(unsafe.Add(a, uint32(aa)+28))
	aI = aa
	aJ = hF
	goto h
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn4162(m, l0)
	a = m.M
	aa = bm
	goto c
a:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bj == 0 {
		goto o
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fZ {
		goto o
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = f0
	if f0 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
o:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if bk == 0 {
		goto p
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < f1 {
		goto p
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = f2
	if f2 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
p:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if bl == 0 {
		goto q
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < f3 {
		goto q
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = f4
	if f4 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
q:
	hE = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if hE == 0 {
		bm = b
		goto m
	}
	f5 = m.G1
	Fn4294(m)
	a = m.M
	Fn4151(m, f5+12000, h, f5+843)
	a = m.M
	bm = b
	goto m
i:
	fX = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = fX
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	if 1073741823 < fY {
		bm = b
		goto m
	}
	hD = m.G5
	*(*int32)(unsafe.Add(a, uint32(hD))) = fY + 1
	bm = b
	goto m
X:
	if 1073741823 < cg {
		goto i
	}
	fW = cg + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = fW
	if fW != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
	goto i
d:
	if j == 0 {
		goto i
	}
	ht = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[15])))
	hu = *(*int32)(unsafe.Add(a, uint32(j)+4))
	fL = *(*int32)(unsafe.Add(a, uint32(hu)+64))
	if fL != 0 {
		goto aO
	}
	hv = m.Env.PyObject_Call(m, j, fK, int32(0))
	a = m.M
	aw = hv
Y:
	fN = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fN {
		goto Z
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fO
	if fO != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
Z:
	fP = 107
	if aw == 0 {
		h = fP
		goto a
	}
	fQ = Fn4291(m, l0, aw, b+28)
	a = m.M
	fR = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < fR {
		goto aa
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = fS
	if fS != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aa:
	if fQ == 1 {
		goto aP
	}
	if fQ != 0 {
		h = fP
		goto a
	}
	fT = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	hC = *(*int32)(unsafe.Add(a, uint32(fT)))
	cf = fT
	cg = hC
	goto X
ab:
	m.Env.X_Py_Dealloc(m, fJ)
	a = m.M
	j = fI
	goto d
j:
	if X == 0 {
		goto r
	}
	fC = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fC {
		goto r
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fD
	if fD != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
r:
	if W == 0 {
		goto s
	}
	fE = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fE {
		goto s
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fF
	if fF != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
s:
	if Z == 0 {
		j = Y
		goto d
	}
	fG = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fG {
		j = Y
		goto d
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fH
	if fH != 0 {
		j = Y
		goto d
	}
	fI = Y
	fJ = Z
	goto ab
aQ:
	hr = m.G4
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	m.Env.PyErr_SetObject(m, hs, cp)
	a = m.M
	h = bq
	goto a
k:
	ce = 107
	fA = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < fA {
		h = ce
		goto a
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = fB
	if fB != 0 {
		h = ce
		goto a
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	h = ce
	goto a
aR:
	hp = m.G4
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	m.Env.PyErr_SetObject(m, hq, cu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	av = K
	goto k
aN:
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	if l2 != 0 {
		goto aS
	}
	h = 107
	goto a
aT:
	be = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if be == 0 {
		goto t
	}
	fi = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < fi {
		goto t
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = fj
	if fj != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
t:
	fk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fk
	bf = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bf == fk {
		goto u
	}
	fl = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < fl {
		goto u
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = fm
	if fm != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
u:
	fn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fn
	bg = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if bg == fn {
		goto v
	}
	fo = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < fo {
		goto v
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = fp
	if fp != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
v:
	fq = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	bh = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = aQ
	fr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = fr
	if bh == fr {
		goto w
	}
	fs = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < fs {
		goto w
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = ft
	if ft != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
w:
	if U == 0 {
		goto x
	}
	fu = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fu {
		goto x
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fv
	if fv != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
x:
	if V == 0 {
		j = aG
		goto d
	}
	fw = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fw {
		j = aG
		goto d
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fx
	if fx != 0 {
		j = aG
		goto d
	}
	fI = aG
	fJ = V
	goto ab
f:
	fb = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	bc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = aH
	if bc == 0 {
		goto y
	}
	fc = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fc {
		goto y
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = fd
	if fd != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
y:
	if I == 0 {
		goto z
	}
	fe = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fe {
		goto z
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ff
	if ff != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
z:
	bd = 107
	if J == 0 {
		h = bd
		goto a
	}
	fg = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fg {
		h = bd
		goto a
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fh
	if fh != 0 {
		h = bd
		goto a
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	h = bd
	goto a
A:
	hg = m.G26
	if r == hg {
		goto ac
	}
	hh = m.G14
	if r == hh {
		goto ac
	}
	hi = m.G5
	if r != hi {
		goto aU
	}
ac:
	hj = m.G26
	cc = base.B2i32(r == hj)
aV:
	e9 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < e9 {
		goto ad
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fa
	if fa != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ad:
	if cc < 0 {
		aH = aQ
		I = U
		J = V
		goto f
	}
	if cc != 0 {
		goto aT
	}
	hl = m.Env.PyThreadState_Get(m)
	a = m.M
	hm = *(*int32)(unsafe.Add(a, uint32(b)+20))
	hn = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ho = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn4180(m, hl, hm, hn, ho)
	a = m.M
	cd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cd
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cd
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cd
	aH = aQ
	I = U
	J = V
	goto f
aM:
	hd = *(*int32)(unsafe.Add(a, uint32(c)+24))
	he = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bp = 0
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = bp
	e7 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	hf = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = bp
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	ca = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = bp
	cb = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = he
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = hd
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = hf
	if l2 == 0 {
		aH = b9
		I = ca
		J = cb
		goto f
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < e8 {
		r = l2
		aQ = b9
		U = ca
		aG = e7
		V = cb
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = e8 + 1
	r = l2
	aQ = b9
	U = ca
	aG = e7
	V = cb
	goto A
b:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if a9 == 0 {
		goto B
	}
	eP = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < eP {
		goto B
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = eQ
	if eQ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
B:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if ba == 0 {
		goto C
	}
	eR = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < eR {
		goto C
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = eS
	if eS != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
C:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if bb == 0 {
		goto D
	}
	eT = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < eT {
		goto D
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = eU
	if eU != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
D:
	eV = m.G1
	Fn4151(m, eV+11980, 110, eV+843)
	a = m.M
	Fn4287(m, l1, b+20, b+24, b+16)
	a = m.M
	gY = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gY
	gZ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gZ
	g0 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g0
	aF = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	if aF == 0 {
		aH = e
		I = f
		J = g
		goto f
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eW = *(*int32)(unsafe.Add(a, uint32(g1)+64))
	if eW != 0 {
		goto aW
	}
	g2 = m.Env.PyObject_Call(m, d, aF, int32(0))
	a = m.M
	au = g2
ae:
	eY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eY {
		goto af
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eZ
	if eZ != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
af:
	e0 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < e0 {
		goto ag
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = e1
	if e1 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
ag:
	if au == 0 {
		aH = e
		I = f
		J = g
		goto f
	}
	e2 = Fn4291(m, l0, au, b+28)
	a = m.M
	e3 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < e3 {
		goto ah
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = e4
	if e4 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
ah:
	if e2 == 1 {
		goto aX
	}
	if e2 != 0 {
		aH = e
		I = f
		J = g
		goto f
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	e5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e5
	r = g9
	aQ = e
	U = f
	aG = e5
	V = g
	goto A
aY:
	gW = m.G4
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	m.Env.PyErr_SetObject(m, gX, c1)
	a = m.M
	e = s
	f = t
	d = k
	g = u
	goto b
l:
	eN = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < eN {
		e = ap
		f = aq
		d = ar
		g = as
		goto b
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = eO
	if eO != 0 {
		e = ap
		f = aq
		d = ar
		g = as
		goto b
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	e = ap
	f = aq
	d = ar
	g = as
	goto b
aZ:
	gU = m.G4
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	m.Env.PyErr_SetObject(m, gV, c8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	ap = s
	aq = t
	ar = k
	as = u
	at = L
	goto l
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	if 1073741823 < b8 {
		W = a5
		X = a6
		Y = a7
		Z = a8
		goto j
	}
	eM = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = eM
	if eM != 0 {
		W = a5
		X = a6
		Y = a7
		Z = a8
		goto j
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
	W = a5
	X = a6
	Y = a7
	Z = a8
	goto j
aL:
	ch = 0
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = ch
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = ch
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = ch
	if l2 == 0 {
		e = b6
		f = b3
		d = b4
		g = b5
		goto b
	}
	eK = *(*int32)(unsafe.Add(a, uint32(l2)))
	if eK < 1073741824 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	W = b6
	X = b3
	Y = b4
	Z = b5
	goto j
e:
	if i == 0 {
		W = l
		X = n
		Y = o
		Z = p
		goto j
	}
	gK = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[15])))
	gL = *(*int32)(unsafe.Add(a, uint32(i)+4))
	eA = *(*int32)(unsafe.Add(a, uint32(gL)+64))
	if eA != 0 {
		goto a1
	}
	gM = m.Env.PyObject_Call(m, i, ez, int32(0))
	a = m.M
	ao = gM
aj:
	eC = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eC {
		goto ak
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eD
	if eD != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ak:
	if ao == 0 {
		e = l
		f = n
		d = o
		g = p
		goto b
	}
	eE = Fn4291(m, l0, ao, b+28)
	a = m.M
	eF = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < eF {
		goto al
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = eG
	if eG != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
al:
	if eE == 1 {
		goto a2
	}
	if eE != 0 {
		e = l
		f = n
		d = o
		g = p
		goto b
	}
	eH = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	gT = *(*int32)(unsafe.Add(a, uint32(eH)))
	b7 = eH
	b8 = gT
	a5 = l
	a6 = n
	a7 = o
	a8 = p
	goto ai
am:
	m.Env.X_Py_Dealloc(m, ey)
	a = m.M
	i = et
	l = eu
	n = ev
	o = ew
	p = ex
	goto e
a3:
	if al == 0 {
		goto E
	}
	ed = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ed {
		goto E
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = ee
	if ee != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
E:
	ef = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ef
	if am == ef {
		goto F
	}
	eg = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < eg {
		goto F
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = eh
	if eh != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
F:
	ei = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ei
	if an == ei {
		goto G
	}
	ej = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ej {
		goto G
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = ek
	if ek != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
G:
	el = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	a3 = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(el))) = aP
	em = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = em
	if a3 == em {
		goto H
	}
	en = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < en {
		goto H
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = eo
	if eo != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
H:
	if T == 0 {
		goto I
	}
	ep = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ep {
		goto I
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = eq
	if eq != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
I:
	if S == 0 {
		i = aD
		l = O
		n = P
		o = Q
		p = R
		goto e
	}
	er = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < er {
		i = aD
		l = O
		n = P
		o = Q
		p = R
		goto e
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = es
	if es != 0 {
		i = aD
		l = O
		n = P
		o = Q
		p = R
		goto e
	}
	et = aD
	eu = O
	ev = P
	ew = Q
	ex = R
	ey = S
	goto am
g:
	d6 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	a2 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = aE
	if a2 == 0 {
		goto J
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < d7 {
		goto J
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = d8
	if d8 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
J:
	if H == 0 {
		goto K
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < d9 {
		goto K
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ea
	if ea != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
K:
	if G == 0 {
		e = C
		f = D
		d = E
		g = F
		goto b
	}
	eb = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eb {
		e = C
		f = D
		d = E
		g = F
		goto b
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ec
	if ec != 0 {
		e = C
		f = D
		d = E
		g = F
		goto b
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	e = C
	f = D
	d = E
	g = F
	goto b
L:
	gE = m.G26
	if q == gE {
		goto an
	}
	gF = m.G14
	if q == gF {
		goto an
	}
	gG = m.G5
	if q != gG {
		goto a4
	}
an:
	gH = m.G26
	b1 = base.B2i32(q == gH)
a5:
	d4 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < d4 {
		goto ao
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = d5
	if d5 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ao:
	if b1 < 0 {
		C = O
		D = P
		E = Q
		F = R
		G = S
		H = T
		aE = aP
		goto g
	}
	if b1 != 0 {
		goto a3
	}
	gJ = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn4180(m, gJ, al, am, an)
	a = m.M
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b2
	C = O
	D = P
	E = Q
	F = R
	G = S
	H = T
	aE = aP
	goto g
aK:
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bR = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aR = 0
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = aR
	bS = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bT = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = aR
	bU = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bV = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = aR
	d2 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bW = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bQ
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bT
	bX = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bY = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = bY
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = aR
	if l2 == bY {
		C = bU
		D = bV
		E = bS
		F = bW
		G = b0
		H = bX
		aE = bZ
		goto g
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < d3 {
		q = l2
		aD = d2
		O = bU
		P = bV
		Q = bS
		R = bW
		S = b0
		T = bX
		aP = bZ
		al = bT
		am = bR
		an = bQ
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = d3 + 1
	q = l2
	aD = d2
	O = bU
	P = bV
	Q = bS
	R = bW
	S = b0
	T = bX
	aP = bZ
	al = bT
	am = bR
	an = bQ
	goto L
aJ:
	v = *(*int32)(unsafe.Add(a, uint32(c)+24))
	w = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bo = 0
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = bo
	x = *(*int32)(unsafe.Add(a, uint32(c)+32))
	y = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = bo
	z = *(*int32)(unsafe.Add(a, uint32(c)+40))
	N = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = bo
	A = *(*int32)(unsafe.Add(a, uint32(c)+48))
	B = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = bo
	if l2 != 0 {
		goto a6
	}
	a1 = 0
	Fn4135(m, a1)
	a = m.M
	Fn4135(m, a1)
	a = m.M
	Fn4135(m, a1)
	a = m.M
	dM = m.G1
	Fn4151(m, dM+11980, 111, dM+843)
	a = m.M
	Fn4287(m, l1, b+16, b+24, b+20)
	a = m.M
	bN = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bP
	aN = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	if aN == a1 {
		C = y
		D = v
		E = w
		F = x
		G = A
		H = z
		aE = B
		goto g
	}
	aO = Fn4188(m, N, aN)
	a = m.M
	dN = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dN {
		goto ap
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dO
	if dO != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ap:
	dP = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < dP {
		goto aq
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = dQ
	if dQ != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
aq:
	if aO == 0 {
		C = y
		D = v
		E = w
		F = x
		G = A
		H = z
		aE = B
		goto g
	}
	dR = Fn4291(m, l0, aO, b+28)
	a = m.M
	dS = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < dS {
		goto ar
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = dT
	if dT != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
ar:
	if dR == 1 {
		goto a7
	}
	if dR != 0 {
		C = y
		D = v
		E = w
		F = x
		G = A
		H = z
		aE = B
		goto g
	}
	gD = *(*int32)(unsafe.Add(a, uint32(b)+28))
	dU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dU
	q = gD
	aD = dU
	O = y
	P = v
	Q = w
	R = x
	S = A
	T = z
	aP = B
	al = bN
	am = bO
	an = bP
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	gw = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	bJ = gw
a8:
	ak = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if ak == 0 {
		goto a9
	}
	gx = m.G5
	if ak != gx {
		goto ba
	}
a9:
	dw = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	if dw != 0 {
		bJ = dw
		goto a8
	}
	bK = 0
	dz = bK
	dA = bK
	dB = bK
bb:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	dC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dC {
		aC = aB
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = dC + 1
	gz = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aC = gz
bc:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = dB
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = dz
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = dA
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bI
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bH
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bE
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bF
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aC
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if a0 == 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	dD = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < dD {
		goto N
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = dE
	if dE != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	gA = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[16])))
	if dF == 0 {
		goto bd
	}
	dG = m.G1
	dH = dF + -1
	*(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[16]))) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(dG+937460+dH<<2+712)))
	m.Env.X_Py_NewReference(m, dI)
	a = m.M
	bn = dI
	goto W
aI:
	bz = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bA = *(*int32)(unsafe.Add(a, uint32(c)+20))
	f6 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = f6
	bB = *(*int32)(unsafe.Add(a, uint32(c)+28))
	du = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = du
	bC = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bD = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = f6
	if l2 == du {
		ap = bB
		aq = bz
		ar = bA
		as = bD
		at = bC
		goto l
	}
	dv = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < dv {
		aB = l2
		bE = bB
		bF = bz
		bG = bA
		bH = bD
		bI = bC
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = dv + 1
	aB = l2
	bE = bB
	bF = bz
	bG = bA
	bH = bD
	bI = bC
	goto M
n:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	bv = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cU = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < cU {
		goto as
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = cV
	if cV != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
as:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	gm = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	bw = gm
be:
	ag = *(*int32)(unsafe.Add(a, uint32(bw)))
	if ag == 0 {
		goto bf
	}
	gn = m.G5
	if ag != gn {
		goto bg
	}
bf:
	cW = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	if cW != 0 {
		bw = cW
		goto be
	}
	bx = 0
	s = bx
	t = bx
	u = bx
bh:
	gq = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[17])))
	ah = m.Env.X_PyType_Lookup(m, c0, c1)
	a = m.M
	if ah == 0 {
		goto aY
	}
	gr = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(gr)+136))
	if c2 != 0 {
		goto bi
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < c3 {
		L = ah
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = c3 + 1
	L = ah
at:
	c5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c5
	gs = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[18])))
	ai = m.Env.X_PyType_Lookup(m, c7, c8)
	a = m.M
	if ai == c5 {
		goto aZ
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	da = *(*int32)(unsafe.Add(a, uint32(c9)+136))
	if da != 0 {
		goto bj
	}
	db = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < db {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = db + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ai
	dc = c9
	aj = ai
bl:
	gu = m.G32
	if dc == gu {
		goto bm
	}
	az = 0
	aM = aj
	dh = b + 8
	di = -2147483648
bn:
	dj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dj
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = az
	aA = Fn4147(m, aM, dh, di)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aA
	if az == dj {
		goto O
	}
	dk = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dk {
		goto O
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dl
	if dl != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
O:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	dm = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < dm {
		goto au
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = dn
	if dn != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
au:
	do = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = do
	if aA == do {
		ap = s
		aq = t
		ar = k
		as = u
		at = L
		goto l
	}
	dp = Fn4291(m, l0, aA, b+28)
	a = m.M
	dq = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dq {
		goto av
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dr
	if dr != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
av:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	if dp == 1 {
		goto bo
	}
	if dp != 0 {
		ap = s
		aq = t
		ar = k
		as = u
		at = L
		goto l
	}
	gv = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aB = gv
	bE = s
	bF = t
	bG = k
	bH = u
	bI = L
	goto M
aw:
	if 1073741823 < bu {
		k = aV
		goto n
	}
	cT = bu + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = cT
	if cT != 0 {
		k = aV
		goto n
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
	k = aV
	goto n
aH:
	bs = *(*int32)(unsafe.Add(a, uint32(c)+24))
	gl = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = gl
	if l2 == 0 {
		av = bs
		goto k
	}
	cR = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < cR {
		k = bs
		goto n
	}
	cS = cR + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = cS
	bt = l2
	bu = cS
	aV = bs
	goto aw
aG:
	f9 = m.G5
	if l2 == f9 {
		goto bp
	}
	ci = 102
	if l2 == 0 {
		h = ci
		goto a
	}
	ga = m.G1
	gb = m.G16
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	m.Env.PyErr_SetString(m, gc, ga+38783)
	a = m.M
	h = ci
	goto a
bp:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ab
	cj = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cj {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = cj + 1
bq:
	ck = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ck
	gd = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ab
	ac = m.Env.PyObject_VectorcallMethod(m, ge, b+4, int32(-2147483647), ck)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ac
	cl = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cl {
		goto ax
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cm
	if cm != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ax:
	cn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cn
	bq = 107
	if ac == cn {
		h = bq
		goto a
	}
	gf = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[17])))
	ad = m.Env.X_PyType_Lookup(m, co, cp)
	a = m.M
	if ad == 0 {
		goto aQ
	}
	gg = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(gg)+136))
	if cq != 0 {
		goto br
	}
	cr = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cr {
		K = ad
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = cr + 1
	K = ad
ay:
	gh = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[18])))
	ae = m.Env.X_PyType_Lookup(m, ct, cu)
	a = m.M
	if ae == 0 {
		goto aR
	}
	cv = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+136))
	if cw != 0 {
		goto bs
	}
	cx = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cx {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = cx + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ae
	af = ae
	cy = cv
bu:
	gj = m.G32
	if cy == gj {
		goto bv
	}
	aL = af
	ax = 0
	cD = b + 8
	cE = -2147483648
bw:
	cF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cF
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ax
	ay = Fn4147(m, aL, cD, cE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ay
	if ax == cF {
		goto P
	}
	cG = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < cG {
		goto P
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = cH
	if cH != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
P:
	cI = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < cI {
		goto az
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = cJ
	if cJ != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
az:
	cK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cK
	if ay == cK {
		av = K
		goto k
	}
	cL = Fn4291(m, l0, ay, b+28)
	a = m.M
	cM = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < cM {
		goto aA
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = cN
	if cN != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	if cL == 1 {
		goto bx
	}
	if cL != 0 {
		av = K
		goto k
	}
	cO = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	gk = *(*int32)(unsafe.Add(a, uint32(cO)))
	bt = cO
	bu = gk
	aV = K
	goto aw
br:
	cs = m.T0[cq].(func(*base.Module, int32, int32, int32) int32)(m, ad, ac, co)
	a = m.M
	if cs == 0 {
		h = bq
		goto a
	}
	K = cs
	goto ay
bs:
	aS = m.T0[cw].(func(*base.Module, int32, int32, int32) int32)(m, ae, ac, ct)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aS
	if aS == 0 {
		av = K
		goto k
	}
	gi = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	af = aS
	cy = gi
	goto bu
bv:
	aT = *(*int32)(unsafe.Add(a, uint32(af)+8))
	br = *(*int32)(unsafe.Add(a, uint32(af)+12))
	cz = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < cz {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = cz + 1
by:
	cA = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < cA {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = cA + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aT
	cB = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cB {
		goto aB
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cC
	if cC != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aB:
	aL = aT
	ax = br
	cD = b + 4
	cE = 1
	goto bw
bx:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ac
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aU == 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	cP = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < cP {
		goto Q
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = cQ
	if cQ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	aa = b
	goto c
bg:
	cX = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cX {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = cX + 1
bA:
	by = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < cY {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = cY + 1
bB:
	gp = m.Env.PyException_GetTraceback(m, ag)
	a = m.M
	s = ag
	t = by
	u = gp
	goto bh
bi:
	c4 = m.T0[c2].(func(*base.Module, int32, int32, int32) int32)(m, ah, cZ, c0)
	a = m.M
	if c4 == 0 {
		e = s
		f = t
		d = k
		g = u
		goto b
	}
	L = c4
	goto at
bj:
	aW = m.T0[da].(func(*base.Module, int32, int32, int32) int32)(m, ai, c6, c7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aW
	if aW == 0 {
		ap = s
		aq = t
		ar = k
		as = u
		at = L
		goto l
	}
	gt = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	dc = gt
	aj = aW
	goto bl
bm:
	aX = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	dd = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < dd {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = dd + 1
bC:
	de = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < de {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = de + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aY
	df = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < df {
		goto aC
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dg
	if dg != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aC:
	az = aX
	aM = aY
	dh = b + 4
	di = 1
	goto bn
bo:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = k
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aZ == 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ds = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < ds {
		goto R
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = dt
	if dt != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	aa = b
	goto c
ba:
	dx = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dx {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = dx + 1
bE:
	bL = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	dy = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < dy {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = dy + 1
bF:
	gy = m.Env.PyException_GetTraceback(m, ak)
	a = m.M
	dz = ak
	dA = bL
	dB = gy
	goto bb
bd:
	gB = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[20])))
	dJ = m.Env.X_PyObject_GC_New(m, gC)
	a = m.M
	if dJ != 0 {
		bn = dJ
		goto W
	}
	bM = 0
	dK = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dK {
		aI = b
		aJ = bM
		goto h
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dL
	if dL != 0 {
		aI = b
		aJ = bM
		goto h
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	aI = b
	aJ = bM
	goto h
a7:
	d1 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = d1
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = d1
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bN
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bP
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bO
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	aa = b
	goto c
a6:
	if z == 0 {
		goto S
	}
	dV = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dV {
		goto S
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dW
	if dW != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
S:
	if B == 0 {
		goto T
	}
	dX = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dX {
		goto T
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dY
	if dY != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
T:
	if A == 0 {
		i = N
		l = y
		n = v
		o = w
		p = x
		goto e
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dZ {
		i = N
		l = y
		n = v
		o = w
		p = x
		goto e
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = d0
	if d0 == 0 {
		et = N
		eu = y
		ev = v
		ew = w
		ex = x
		ey = A
		goto am
	}
	i = N
	l = y
	n = v
	o = w
	p = x
	goto e
a4:
	gI = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	b1 = gI
	goto a5
a1:
	gN = m.G1
	gO = m.Env.Py_EnterRecursiveCall(m, gN+14034)
	a = m.M
	if gO != 0 {
		goto aD
	}
	eB = m.T0[eA].(func(*base.Module, int32, int32, int32) int32)(m, i, ez, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if eB != 0 {
		ao = eB
		goto aj
	}
	gP = m.Env.PyErr_Occurred(m)
	a = m.M
	if gP != 0 {
		goto aD
	}
	gQ = m.G1
	gR = m.G24
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	m.Env.PyErr_SetString(m, gS, gQ+52893)
	a = m.M
aD:
	ao = 0
	goto aj
a2:
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = o
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if a4 == 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	eI = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < eI {
		goto U
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = eJ
	if eJ != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 5
	aa = b
	goto c
a0:
	eL = eK + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = eL
	b7 = l2
	b8 = eL
	a5 = b6
	a6 = b3
	a7 = b4
	a8 = b5
	goto ai
aW:
	g3 = m.G1
	g4 = m.Env.Py_EnterRecursiveCall(m, g3+14034)
	a = m.M
	if g4 != 0 {
		goto aE
	}
	eX = m.T0[eW].(func(*base.Module, int32, int32, int32) int32)(m, d, aF, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if eX != 0 {
		au = eX
		goto ae
	}
	g5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g5 != 0 {
		goto aE
	}
	g6 = m.G1
	g7 = m.G24
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	m.Env.PyErr_SetString(m, g8, g6+52893)
	a = m.M
aE:
	au = 0
	goto ae
aX:
	ha = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ha
	e6 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = e6
	hb = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = hb
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = e6
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = f
	hc = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = hc
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 6
	aa = b
	goto c
aU:
	hk = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	cc = hk
	goto aV
aS:
	fy = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < fy {
		goto i
	}
	fz = fy + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = fz
	cf = l2
	cg = fz
	goto X
aO:
	hw = m.G1
	hx = m.Env.Py_EnterRecursiveCall(m, hw+14034)
	a = m.M
	if hx != 0 {
		goto aF
	}
	fM = m.T0[fL].(func(*base.Module, int32, int32, int32) int32)(m, j, fK, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if fM != 0 {
		aw = fM
		goto Y
	}
	hy = m.Env.PyErr_Occurred(m)
	a = m.M
	if hy != 0 {
		goto aF
	}
	hz = m.G1
	hA = m.G24
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	m.Env.PyErr_SetString(m, hB, hz+52893)
	a = m.M
aF:
	aw = 0
	goto Y
aP:
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bi == 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	fU = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < fU {
		goto V
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = fV
	if fV != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 7
	aa = b
	goto c
}
func Fn6784(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cb, fD, c, fE, bR, bS, cc, bT, fF, fG, ak, br, fH, fI, fJ, bs int32
	var cd, al, ce, fK, bU, fL, aQ, cf, bt, fM, fN, fO, cg, ch, ci, fP int32
	var fQ, fR, cj, U, ck, fS, bV, fT, aR, cl, cm, fU, fV, fW, cn, aI int32
	var fX, fY, bW, bX, co, cp, cq, cr, aS, cs, aJ, ct, cu, N, cv, cw int32
	var cx, cy, cz, cA, cB, fZ, bY, f0, aT, cC, cD, f1, f2, f3, cE, Y int32
	var f4, cF, f5, cG, f6, f7, Z, cH, cI, cJ, f8, f9, bZ, b0, cK, cL int32
	var cM, cN, aK, aU, cO, cP, b1, i, cQ, cR, cS, cT, ga, gb, cU, gc int32
	var cV, gd, ge, aL, cW, cX, cY, gf, b2, gg, aV, cZ, c0, gh, gi, gj int32
	var c1, c2, V, c3, gk, b3, gl, aW, c4, c5, gm, gn, gp, c6, aM, gq int32
	var gr, b4, b5, c7, c8, c9, da, aX, aN, db, dc, dd, de, df, dg, dh int32
	var di, dj, dk, dl, dm, b, dn, gs, b6, gt, aY, do, dp, gu, gv, gw int32
	var dq, d, gx, dr, gy, ds, gz, gA, aa, dt, du, dv, dw, dx, G, gB int32
	var dy, gC, dz, gD, gE, ad, H, gF, dA, gG, dB, gH, gI, e, gJ, dC int32
	var gK, dD, gL, gM, f, K, gN, dE, gO, dF, gP, gQ, g, O, gR, dG int32
	var gS, dH, gT, gU, j, Q, gV, dI, gW, dJ, gX, gY, k, S, gZ, dK int32
	var g0, dL, g1, g2, F, W, g3, dM, g4, dN, g5, g6, I, ab, g7, dO int32
	var g8, dP, g9, ha, L, ae, hb, dQ, hc, dR, hd, he, P, am, hf, dS int32
	var hg, dT, hh, hi, R, aO, hj, dU, hk, dV, hl, hm, T, aZ, hn, dW int32
	var ho, dX, hp, hq, X, bu, hr, dY, hs, dZ, ht, hu, ac, b7, hv, d0 int32
	var hw, d1, hx, hy, af, d2, hz, d3, hA, d4, hB, hC, an, hD, hE, b8 int32
	var b9, d5, d6, d7, d8, aP, ao, d9, ea, hF, ap, eb, ec, ed, ee, ef int32
	var eg, eh, ei, ej, ek, el, em, en, eo, ep, eq, er, es, et, eu, ev int32
	var ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL int32
	var eM, eN, eO, eP, eQ, eR, J, l, n, o, p, q, r, s, t, u int32
	var v, w, x, y, z, A, B, C, D, eS, eT, E, ag, ah, ai, eU int32
	var h, bv, a0, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI int32
	var bJ, bK, bL, bM, bN, bO, eV, eW, a1, a2, a3, a4, a5, a6, a7, a8 int32
	var a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, eX, eY, bl, bP int32
	var bm, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE int32
	var aF, eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd int32
	var fe, ff, fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft int32
	var fu, fv, ca, bn, bo, bp, fw, fx, aG, aH, fy, fz, aj, bQ, fA, fB int32
	var fC, bq int32
	var hG int64
	_, _ = fJ, fO
	cb = 0
	fD = m.G0
	c = fD - 144
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = cb
	fE = m.G1
	hG = *(*int64)(unsafe.Add(a, uint32(fE)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = hG
	if l3 == cb {
		goto K
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bR < 0 {
		goto c
	}
	if bR == 0 {
		goto K
	}
	switch l2 {
	case 0:
		goto L
	case 1:
		goto aC
	default:
	}
aD:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	bt = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = bt + 42852
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bt + 3522
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bt + 106588
	fM = m.G16
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	fO = m.Env.PyErr_Format(m, fN, bt+105968, c)
	a = m.M
c:
	fC = m.G1
	Fn6231(m, fC+42827, 1362, fC+2714)
	a = m.M
	bq = 0
e:
	m.G0 = c + 144
	return bq
d:
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if bQ == 0 {
		bq = aj
		goto e
	}
	fA = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < fA {
		bq = aj
		goto e
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = fB
	if fB != 0 {
		bq = aj
		goto e
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
	bq = aj
	goto e
f:
	if aH == 0 {
		aj = aG
		goto d
	}
	fy = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < fy {
		aj = aG
		goto d
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = fz
	if fz != 0 {
		aj = aG
		goto d
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	aj = aG
	goto d
h:
	fw = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < fw {
		aG = bo
		aH = bp
		goto f
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = fx
	if fx != 0 {
		aG = bo
		aH = bp
		goto f
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
	aG = bo
	aH = bp
	goto f
g:
	if aq == 0 {
		goto i
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < eZ {
		goto i
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = e0
	if e0 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
i:
	if ar == 0 {
		goto j
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < e1 {
		goto j
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = e2
	if e2 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
j:
	if at == 0 {
		goto k
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < e3 {
		goto k
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = e4
	if e4 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
k:
	if au == 0 {
		goto l
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < e5 {
		goto l
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = e6
	if e6 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
l:
	if aF == 0 {
		goto m
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < e7 {
		goto m
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = e8
	if e8 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
m:
	if aE == 0 {
		goto n
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < e9 {
		goto n
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = fa
	if fa != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
n:
	if aD == 0 {
		goto o
	}
	fb = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < fb {
		goto o
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = fc
	if fc != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
o:
	if aC == 0 {
		goto p
	}
	fd = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fd {
		goto p
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = fe
	if fe != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
p:
	if aB == 0 {
		goto q
	}
	ff = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ff {
		goto q
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = fg
	if fg != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
q:
	if aA == 0 {
		goto r
	}
	fh = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < fh {
		goto r
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = fi
	if fi != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
r:
	if az == 0 {
		goto s
	}
	fj = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < fj {
		goto s
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = fk
	if fk != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
s:
	if ay == 0 {
		goto t
	}
	fl = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < fl {
		goto t
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = fm
	if fm != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
t:
	if ax == 0 {
		goto u
	}
	fn = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < fn {
		goto u
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = fo
	if fo != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
u:
	if aw == 0 {
		goto v
	}
	fp = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < fp {
		goto v
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = fq
	if fq != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
v:
	if av == 0 {
		goto w
	}
	fr = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < fr {
		goto w
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = fs
	if fs != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
w:
	if as == 0 {
		goto x
	}
	ft = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < ft {
		goto x
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = fu
	if fu != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
x:
	fv = m.G1
	Fn6231(m, fv+42827, bP, fv+2714)
	a = m.M
	ca = 0
	if bl == ca {
		aG = ca
		aH = bm
		goto f
	}
	bn = bl
	bo = ca
	bp = bm
	goto h
y:
	eX = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < eX {
		bl = a2
		bP = a3
		bm = a4
		aq = a5
		ar = a6
		as = a7
		at = a8
		au = a9
		av = ba
		aw = bb
		ax = bc
		ay = bd
		az = be
		aA = bf
		aB = bg
		aC = bh
		aD = bi
		aE = bj
		aF = bk
		goto g
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = eY
	if eY != 0 {
		bl = a2
		bP = a3
		bm = a4
		aq = a5
		ar = a6
		as = a7
		at = a8
		au = a9
		av = ba
		aw = bb
		ax = bc
		ay = bd
		az = be
		aA = bf
		aB = bg
		aC = bh
		aD = bi
		aE = bj
		aF = bk
		goto g
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
	bl = a2
	bP = a3
	bm = a4
	aq = a5
	ar = a6
	as = a7
	at = a8
	au = a9
	av = ba
	aw = bb
	ax = bc
	ay = bd
	az = be
	aA = bf
	aB = bg
	aC = bh
	aD = bi
	aE = bj
	aF = bk
	goto g
z:
	eV = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < eV {
		goto M
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = eW
	if eW != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
M:
	if bv == 0 {
		bl = bw
		bP = bx
		bm = by
		aq = bz
		ar = bA
		as = bB
		at = bC
		au = bD
		av = bE
		aw = bF
		ax = bG
		ay = bH
		az = bI
		aA = bJ
		aB = bK
		aC = bL
		aD = bM
		aE = bN
		aF = bO
		goto g
	}
	a1 = bv
	a2 = bw
	a3 = bx
	a4 = by
	a5 = bz
	a6 = bA
	a7 = bB
	a8 = bC
	a9 = bD
	ba = bE
	bb = bF
	bc = bG
	bd = bH
	be = bI
	bf = bJ
	bg = bK
	bh = bL
	bi = bM
	bj = bN
	bk = bO
	goto y
N:
	h = 0
	bv = h
	a0 = U
	bw = h
	bx = 1363
	by = h
	bz = h
	bA = h
	bB = h
	bC = h
	bD = h
	bE = h
	bF = h
	bG = h
	bH = h
	bI = h
	bJ = h
	bK = h
	bL = h
	bM = h
	bN = h
	bO = h
	goto z
b:
	eU = m.G1
	Fn6231(m, eU+42827, ag, eU+2714)
	a = m.M
	bn = ah
	bo = 0
	bp = ai
	goto h
A:
	ag = 1366
	ah = N
	ai = 0
	goto b
O:
	E = 0
	bv = E
	a0 = V
	bw = N
	bx = 1368
	by = i
	bz = E
	bA = E
	bB = E
	bC = E
	bD = E
	bE = E
	bF = E
	bG = E
	bH = E
	bI = E
	bJ = E
	bK = E
	bL = E
	bM = E
	bN = E
	bO = E
	goto z
aE:
	gB = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[25])))
	gC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(gC)+72))
	if dz == 0 {
		goto aF
	}
	gD = m.T0[dz].(func(*base.Module, int32, int32) int32)(m, b, dy)
	a = m.M
	ad = gD
aG:
	H = 0
	if ad != 0 {
		goto aH
	}
	eR = 1371
aI:
	J = 0
	l = d
	n = H
	o = eR
	p = J
	q = J
	r = J
	s = J
	t = J
	u = J
	v = J
	w = J
	x = J
	y = J
	z = J
	A = J
	B = J
	C = J
	D = J
a:
	eS = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < eS {
		goto P
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = eT
	if eT != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
P:
	if n == 0 {
		a1 = l
		a2 = b
		a3 = o
		a4 = i
		a5 = ad
		a6 = p
		a7 = q
		a8 = r
		a9 = s
		ba = t
		bb = u
		bc = v
		bd = w
		be = x
		bf = y
		bg = z
		bh = A
		bi = B
		bj = C
		bk = D
		goto y
	}
	bv = l
	a0 = n
	bw = b
	bx = o
	by = i
	bz = ad
	bA = p
	bB = q
	bC = r
	bD = s
	bE = t
	bF = u
	bG = v
	bH = w
	bI = x
	bJ = y
	bK = z
	bL = A
	bM = B
	bN = C
	bO = D
	goto z
Q:
	G = 0
	a1 = dt
	a2 = du
	a3 = dv
	a4 = dw
	a5 = G
	a6 = G
	a7 = dx
	a8 = G
	a9 = G
	ba = G
	bb = G
	bc = G
	bd = G
	be = G
	bf = G
	bg = G
	bh = G
	bi = G
	bj = G
	bk = G
	goto y
B:
	dn = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[22])))
	b6 = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[26])))
	gt = *(*int32)(unsafe.Add(a, uint32(b6)+12))
	aY = m.Env.X_PyDict_GetItem_KnownHash(m, gs, b6, gt)
	a = m.M
	if aY == 0 {
		goto aJ
	}
	do = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < do {
		d = aY
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = do + 1
	d = aY
R:
	gx = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[27])))
	gy = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(gy)+72))
	if ds == 0 {
		goto aK
	}
	gz = m.T0[ds].(func(*base.Module, int32, int32) int32)(m, b, dr)
	a = m.M
	aa = gz
aL:
	if aa != 0 {
		goto aE
	}
	dt = d
	du = b
	dv = 1370
	dw = i
	dx = 0
	goto Q
C:
	c3 = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[22])))
	b3 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[24])))
	gl = *(*int32)(unsafe.Add(a, uint32(b3)+12))
	aW = m.Env.X_PyDict_GetItem_KnownHash(m, gk, b3, gl)
	a = m.M
	if aW == 0 {
		goto aM
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < c4 {
		aM = aW
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = c4 + 1
	aM = aW
S:
	gq = *(*int32)(unsafe.Add(a, uint32(V)+4))
	gr = m.G32
	if gq == gr {
		goto aN
	}
	aX = V
	aN = 0
	db = c + 68
	dc = -2147483646
aO:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = aM
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aN
	dd = 0
	de = Fn6211(m, aX, db, dc, dd)
	a = m.M
	if aN == dd {
		goto D
	}
	df = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < df {
		goto D
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = dg
	if dg != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
D:
	dh = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < dh {
		goto T
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = di
	if di != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
T:
	dj = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < dj {
		goto U
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = dk
	if dk != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
U:
	if de != 0 {
		goto aP
	}
	ag = 1368
	ah = N
	ai = i
	goto b
E:
	c2 = m.G1
	Fn6231(m, c2+42827, 1363, c2+2714)
	a = m.M
	aj = 0
	goto d
F:
	ck = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[22])))
	bV = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[24])))
	fT = *(*int32)(unsafe.Add(a, uint32(bV)+12))
	aR = m.Env.X_PyDict_GetItem_KnownHash(m, fS, bV, fT)
	a = m.M
	if aR == 0 {
		goto aQ
	}
	cl = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < cl {
		aI = aR
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = cl + 1
	aI = aR
V:
	fX = *(*int32)(unsafe.Add(a, uint32(U)+4))
	fY = m.G32
	if fX == fY {
		goto aR
	}
	aS = U
	cs = c + 68
	aJ = 0
	ct = -2147483646
aS:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = al
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = aI
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aJ
	cu = 0
	N = Fn6211(m, aS, cs, ct, cu)
	a = m.M
	if aJ == cu {
		goto G
	}
	cv = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < cv {
		goto G
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = cw
	if cw != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
G:
	cx = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < cx {
		goto W
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = cy
	if cy != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
W:
	cz = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < cz {
		goto X
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = cA
	if cA != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
X:
	if N == 0 {
		goto E
	}
	cB = m.G1
	fZ = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[22])))
	bY = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[28])))
	f0 = *(*int32)(unsafe.Add(a, uint32(bY)+12))
	aT = m.Env.X_PyDict_GetItem_KnownHash(m, fZ, bY, f0)
	a = m.M
	if aT == 0 {
		goto aT
	}
	cC = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < cC {
		Y = aT
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = cC + 1
	Y = aT
Y:
	f4 = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[29])))
	f5 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(f5)+72))
	if cG == 0 {
		goto aU
	}
	f6 = m.T0[cG].(func(*base.Module, int32, int32) int32)(m, Y, cF)
	a = m.M
	Z = f6
aV:
	if Z != 0 {
		goto aW
	}
	cH = 0
	dt = Y
	du = N
	dv = 1366
	dw = cH
	dx = cH
	goto Q
aX:
	ci = m.Env.PyErr_Occurred(m)
	a = m.M
	if ci == 0 {
		goto aY
	}
	fP = m.G20
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	fR = m.Env.PyErr_GivenExceptionMatches(m, ci, fQ)
	a = m.M
	if fR == 0 {
		goto E
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aY:
	cj = Fn6234(m, bU)
	a = m.M
	if cj == 0 {
		goto E
	}
	U = cj
	goto F
aZ:
	if ak == 0 {
		goto c
	}
	cg = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cg {
		goto c
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = ch
	if ch != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	goto c
H:
	ce = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[22])))
	bU = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[23])))
	fL = *(*int32)(unsafe.Add(a, uint32(bU)+12))
	aQ = m.Env.X_PyDict_GetItem_KnownHash(m, fK, bU, fL)
	a = m.M
	if aQ == 0 {
		goto aX
	}
	cf = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < cf {
		U = aQ
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = cf + 1
	U = aQ
	goto F
K:
	if l2 != 1 {
		goto aD
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l1)))
	cd = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < cd {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = cd + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bs
	al = bs
	goto H
L:
	bT = 0
	fF = m.G1
	fG = Fn6662(m, l3, l1+l2<<2, c+64, bT, c+60, l2, bR, fF+42852, bT)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if fG < bT {
		goto aZ
	}
	if l2 != 0 {
		al = ak
		goto H
	}
	if ak != 0 {
		al = ak
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	br = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = br + 42852
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = br + 3522
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = br + 106588
	fH = m.G16
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	fJ = m.Env.PyErr_Format(m, fI, br+105968, c+32)
	a = m.M
	goto c
aC:
	bS = *(*int32)(unsafe.Add(a, uint32(l1)))
	cc = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < cc {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = cc + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bS
	goto L
aQ:
	cm = m.Env.PyErr_Occurred(m)
	a = m.M
	if cm == 0 {
		goto a2
	}
	fU = m.G20
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	fW = m.Env.PyErr_GivenExceptionMatches(m, cm, fV)
	a = m.M
	if fW == 0 {
		goto N
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a2:
	cn = Fn6234(m, bV)
	a = m.M
	if cn == 0 {
		goto N
	}
	aI = cn
	goto V
aR:
	bW = *(*int32)(unsafe.Add(a, uint32(U)+8))
	bX = *(*int32)(unsafe.Add(a, uint32(U)+12))
	co = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < co {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = co + 1
a3:
	cp = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < cp {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = cp + 1
a4:
	cq = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cq {
		goto Z
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cr
	if cr != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
Z:
	aS = bW
	cs = c + 64
	aJ = bX
	ct = 3
	goto aS
aT:
	cD = m.Env.PyErr_Occurred(m)
	a = m.M
	if cD == 0 {
		goto a5
	}
	f1 = m.G20
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	f3 = m.Env.PyErr_GivenExceptionMatches(m, cD, f2)
	a = m.M
	if f3 == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a5:
	cE = Fn6234(m, bY)
	a = m.M
	if cE == 0 {
		goto A
	}
	Y = cE
	goto Y
aU:
	f7 = m.Env.PyObject_GetAttr(m, Y, cF)
	a = m.M
	Z = f7
	goto aV
aW:
	cI = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cI {
		goto aa
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cJ
	if cJ != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aa:
	f8 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	f9 = m.G32
	if f8 == f9 {
		goto a6
	}
	aK = 0
	aU = Z
	cO = c + 68
	cP = -2147483648
a7:
	b1 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = b1
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aK
	i = Fn6211(m, aU, cO, cP, b1)
	a = m.M
	if aK == b1 {
		goto I
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < cQ {
		goto I
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = cR
	if cR != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
I:
	cS = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < cS {
		goto ab
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = cT
	if cT != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
ab:
	if i == 0 {
		goto A
	}
	ga = m.G5
	if i == ga {
		b = N
		goto B
	}
	gb = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[30])))
	gc = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(gc)+72))
	if cV == 0 {
		goto a8
	}
	gd = m.T0[cV].(func(*base.Module, int32, int32) int32)(m, i, cU)
	a = m.M
	aL = gd
a9:
	if aL != 0 {
		goto ba
	}
	ag = 1367
	ah = N
	ai = i
	goto b
a6:
	bZ = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	cK = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < cK {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = cK + 1
bb:
	cL = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < cL {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = cL + 1
bc:
	cM = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cM {
		goto ac
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cN
	if cN != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ac:
	aK = b0
	aU = bZ
	cO = c + 64
	cP = 1
	goto a7
a8:
	ge = m.Env.PyObject_GetAttr(m, i, cU)
	a = m.M
	aL = ge
	goto a9
ba:
	cW = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < cW {
		goto ad
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = cX
	if cX != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
ad:
	if aL != al {
		b = N
		goto B
	}
	cY = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[22])))
	b2 = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[23])))
	gg = *(*int32)(unsafe.Add(a, uint32(b2)+12))
	aV = m.Env.X_PyDict_GetItem_KnownHash(m, gf, b2, gg)
	a = m.M
	if aV == 0 {
		goto bd
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < cZ {
		V = aV
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = cZ + 1
	V = aV
	goto C
bd:
	c0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c0 == 0 {
		goto ae
	}
	gh = m.G20
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	gj = m.Env.PyErr_GivenExceptionMatches(m, c0, gi)
	a = m.M
	if gj != 0 {
		goto be
	}
	ag = 1368
	ah = N
	ai = i
	goto b
ae:
	c1 = Fn6234(m, b2)
	a = m.M
	if c1 != 0 {
		V = c1
		goto C
	}
	ag = 1368
	ah = N
	ai = i
	goto b
be:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ae
aM:
	c5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c5 == 0 {
		goto bf
	}
	gm = m.G20
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	gp = m.Env.PyErr_GivenExceptionMatches(m, c5, gn)
	a = m.M
	if gp == 0 {
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bf:
	c6 = Fn6234(m, b3)
	a = m.M
	if c6 == 0 {
		goto O
	}
	aM = c6
	goto S
aN:
	b4 = *(*int32)(unsafe.Add(a, uint32(V)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(V)+12))
	c7 = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < c7 {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = c7 + 1
bg:
	c8 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < c8 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = c8 + 1
bh:
	c9 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < c9 {
		goto af
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = da
	if da != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
af:
	aX = b4
	aN = b5
	db = c + 64
	dc = 3
	goto aO
aP:
	dl = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dl {
		goto ag
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dm
	if dm != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ag:
	b = de
	goto B
aJ:
	dp = m.Env.PyErr_Occurred(m)
	a = m.M
	if dp == 0 {
		goto ah
	}
	gu = m.G20
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	gw = m.Env.PyErr_GivenExceptionMatches(m, dp, gv)
	a = m.M
	if gw != 0 {
		goto bi
	}
	ag = 1369
	ah = b
	ai = i
	goto b
ah:
	dq = Fn6234(m, b6)
	a = m.M
	if dq != 0 {
		d = dq
		goto R
	}
	ag = 1369
	ah = b
	ai = i
	goto b
bi:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ah
aK:
	gA = m.Env.PyObject_GetAttr(m, b, dr)
	a = m.M
	aa = gA
	goto aL
aF:
	gE = m.Env.PyObject_GetAttr(m, b, dy)
	a = m.M
	ad = gE
	goto aG
aH:
	gF = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[31])))
	gG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dB = *(*int32)(unsafe.Add(a, uint32(gG)+72))
	if dB == 0 {
		goto bj
	}
	gH = m.T0[dB].(func(*base.Module, int32, int32) int32)(m, b, dA)
	a = m.M
	e = gH
bk:
	if e != 0 {
		goto bl
	}
	eR = 1372
	goto aI
bj:
	gI = m.Env.PyObject_GetAttr(m, b, dA)
	a = m.M
	e = gI
	goto bk
bl:
	gJ = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[32])))
	gK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(gK)+72))
	if dD == 0 {
		goto bm
	}
	gL = m.T0[dD].(func(*base.Module, int32, int32) int32)(m, b, dC)
	a = m.M
	f = gL
bn:
	if f != 0 {
		goto bo
	}
	K = 0
	l = d
	n = H
	o = 1373
	p = e
	q = K
	r = K
	s = K
	t = K
	u = K
	v = K
	w = K
	x = K
	y = K
	z = K
	A = K
	B = K
	C = K
	D = K
	goto a
bm:
	gM = m.Env.PyObject_GetAttr(m, b, dC)
	a = m.M
	f = gM
	goto bn
bo:
	gN = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[33])))
	gO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(gO)+72))
	if dF == 0 {
		goto bp
	}
	gP = m.T0[dF].(func(*base.Module, int32, int32) int32)(m, b, dE)
	a = m.M
	g = gP
bq:
	if g != 0 {
		goto br
	}
	O = 0
	l = d
	n = H
	o = 1374
	p = e
	q = O
	r = f
	s = O
	t = O
	u = O
	v = O
	w = O
	x = O
	y = O
	z = O
	A = O
	B = O
	C = O
	D = O
	goto a
bp:
	gQ = m.Env.PyObject_GetAttr(m, b, dE)
	a = m.M
	g = gQ
	goto bq
br:
	gR = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[34])))
	gS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dH = *(*int32)(unsafe.Add(a, uint32(gS)+72))
	if dH == 0 {
		goto bs
	}
	gT = m.T0[dH].(func(*base.Module, int32, int32) int32)(m, b, dG)
	a = m.M
	j = gT
bt:
	if j != 0 {
		goto bu
	}
	Q = 0
	l = d
	n = H
	o = 1375
	p = e
	q = Q
	r = f
	s = g
	t = Q
	u = Q
	v = Q
	w = Q
	x = Q
	y = Q
	z = Q
	A = Q
	B = Q
	C = Q
	D = Q
	goto a
bs:
	gU = m.Env.PyObject_GetAttr(m, b, dG)
	a = m.M
	j = gU
	goto bt
bu:
	gV = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[35])))
	gW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(gW)+72))
	if dJ == 0 {
		goto bv
	}
	gX = m.T0[dJ].(func(*base.Module, int32, int32) int32)(m, b, dI)
	a = m.M
	k = gX
bw:
	if k != 0 {
		goto bx
	}
	S = 0
	l = d
	n = H
	o = 1376
	p = e
	q = S
	r = f
	s = g
	t = S
	u = S
	v = S
	w = S
	x = S
	y = S
	z = S
	A = S
	B = S
	C = S
	D = j
	goto a
bv:
	gY = m.Env.PyObject_GetAttr(m, b, dI)
	a = m.M
	k = gY
	goto bw
bx:
	gZ = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[36])))
	g0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(g0)+72))
	if dL == 0 {
		goto by
	}
	g1 = m.T0[dL].(func(*base.Module, int32, int32) int32)(m, b, dK)
	a = m.M
	F = g1
bz:
	if F != 0 {
		goto bA
	}
	W = 0
	l = d
	n = H
	o = 1377
	p = e
	q = W
	r = f
	s = g
	t = W
	u = W
	v = W
	w = W
	x = W
	y = W
	z = W
	A = W
	B = W
	C = k
	D = j
	goto a
by:
	g2 = m.Env.PyObject_GetAttr(m, b, dK)
	a = m.M
	F = g2
	goto bz
bA:
	g3 = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[37])))
	g4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dN = *(*int32)(unsafe.Add(a, uint32(g4)+72))
	if dN == 0 {
		goto bB
	}
	g5 = m.T0[dN].(func(*base.Module, int32, int32) int32)(m, b, dM)
	a = m.M
	I = g5
bC:
	if I != 0 {
		goto bD
	}
	ab = 0
	l = d
	n = H
	o = 1378
	p = e
	q = ab
	r = f
	s = g
	t = ab
	u = ab
	v = ab
	w = ab
	x = ab
	y = ab
	z = ab
	A = ab
	B = F
	C = k
	D = j
	goto a
bB:
	g6 = m.Env.PyObject_GetAttr(m, b, dM)
	a = m.M
	I = g6
	goto bC
bD:
	g7 = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[38])))
	g8 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dP = *(*int32)(unsafe.Add(a, uint32(g8)+72))
	if dP == 0 {
		goto bE
	}
	g9 = m.T0[dP].(func(*base.Module, int32, int32) int32)(m, b, dO)
	a = m.M
	L = g9
bF:
	if L != 0 {
		goto bG
	}
	ae = 0
	l = d
	n = H
	o = 1379
	p = e
	q = ae
	r = f
	s = g
	t = ae
	u = ae
	v = ae
	w = ae
	x = ae
	y = ae
	z = ae
	A = I
	B = F
	C = k
	D = j
	goto a
bE:
	ha = m.Env.PyObject_GetAttr(m, b, dO)
	a = m.M
	L = ha
	goto bF
bG:
	hb = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[39])))
	hc = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(hc)+72))
	if dR == 0 {
		goto bH
	}
	hd = m.T0[dR].(func(*base.Module, int32, int32) int32)(m, b, dQ)
	a = m.M
	P = hd
bI:
	if P != 0 {
		goto bJ
	}
	am = 0
	l = d
	n = H
	o = 1380
	p = e
	q = am
	r = f
	s = g
	t = am
	u = am
	v = am
	w = am
	x = am
	y = am
	z = L
	A = I
	B = F
	C = k
	D = j
	goto a
bH:
	he = m.Env.PyObject_GetAttr(m, b, dQ)
	a = m.M
	P = he
	goto bI
bJ:
	hf = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[40])))
	hg = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dT = *(*int32)(unsafe.Add(a, uint32(hg)+72))
	if dT == 0 {
		goto bK
	}
	hh = m.T0[dT].(func(*base.Module, int32, int32) int32)(m, b, dS)
	a = m.M
	R = hh
bL:
	if R != 0 {
		goto bM
	}
	aO = 0
	l = d
	n = H
	o = 1381
	p = e
	q = aO
	r = f
	s = g
	t = aO
	u = aO
	v = aO
	w = aO
	x = aO
	y = P
	z = L
	A = I
	B = F
	C = k
	D = j
	goto a
bK:
	hi = m.Env.PyObject_GetAttr(m, b, dS)
	a = m.M
	R = hi
	goto bL
bM:
	hj = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[41])))
	hk = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dV = *(*int32)(unsafe.Add(a, uint32(hk)+72))
	if dV == 0 {
		goto bN
	}
	hl = m.T0[dV].(func(*base.Module, int32, int32) int32)(m, b, dU)
	a = m.M
	T = hl
bO:
	if T != 0 {
		goto bP
	}
	aZ = 0
	l = d
	n = H
	o = 1382
	p = e
	q = aZ
	r = f
	s = g
	t = aZ
	u = aZ
	v = aZ
	w = aZ
	x = R
	y = P
	z = L
	A = I
	B = F
	C = k
	D = j
	goto a
bN:
	hm = m.Env.PyObject_GetAttr(m, b, dU)
	a = m.M
	T = hm
	goto bO
bP:
	hn = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[42])))
	ho = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dX = *(*int32)(unsafe.Add(a, uint32(ho)+72))
	if dX == 0 {
		goto bQ
	}
	hp = m.T0[dX].(func(*base.Module, int32, int32) int32)(m, b, dW)
	a = m.M
	X = hp
bR:
	if X != 0 {
		goto bS
	}
	bu = 0
	l = d
	n = H
	o = 1383
	p = e
	q = bu
	r = f
	s = g
	t = bu
	u = bu
	v = bu
	w = T
	x = R
	y = P
	z = L
	A = I
	B = F
	C = k
	D = j
	goto a
bQ:
	hq = m.Env.PyObject_GetAttr(m, b, dW)
	a = m.M
	X = hq
	goto bR
bS:
	hr = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[43])))
	hs = *(*int32)(unsafe.Add(a, uint32(al)+4))
	dZ = *(*int32)(unsafe.Add(a, uint32(hs)+72))
	if dZ == 0 {
		goto bT
	}
	ht = m.T0[dZ].(func(*base.Module, int32, int32) int32)(m, al, dY)
	a = m.M
	ac = ht
bU:
	if ac != 0 {
		goto bV
	}
	b7 = 0
	l = d
	n = H
	o = 1384
	p = e
	q = b7
	r = f
	s = g
	t = b7
	u = b7
	v = X
	w = T
	x = R
	y = P
	z = L
	A = I
	B = F
	C = k
	D = j
	goto a
bT:
	hu = m.Env.PyObject_GetAttr(m, al, dY)
	a = m.M
	ac = hu
	goto bU
bV:
	hv = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[44])))
	hw = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d1 = *(*int32)(unsafe.Add(a, uint32(hw)+72))
	if d1 == 0 {
		goto bW
	}
	hx = m.T0[d1].(func(*base.Module, int32, int32) int32)(m, b, d0)
	a = m.M
	af = hx
bX:
	if af != 0 {
		goto bY
	}
	d2 = 0
	l = d
	n = H
	o = 1385
	p = e
	q = d2
	r = f
	s = g
	t = d2
	u = ac
	v = X
	w = T
	x = R
	y = P
	z = L
	A = I
	B = F
	C = k
	D = j
	goto a
bW:
	hy = m.Env.PyObject_GetAttr(m, b, d0)
	a = m.M
	af = hy
	goto bX
bY:
	hz = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[45])))
	hA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d4 = *(*int32)(unsafe.Add(a, uint32(hA)+72))
	if d4 == 0 {
		goto bZ
	}
	hB = m.T0[d4].(func(*base.Module, int32, int32) int32)(m, b, d3)
	a = m.M
	an = hB
b0:
	if an != 0 {
		goto b1
	}
	l = d
	n = H
	o = 1386
	p = e
	q = 0
	r = f
	s = g
	t = af
	u = ac
	v = X
	w = T
	x = R
	y = P
	z = L
	A = I
	B = F
	C = k
	D = j
	goto a
bZ:
	hC = m.Env.PyObject_GetAttr(m, b, d3)
	a = m.M
	an = hC
	goto b0
b1:
	hD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hE = m.G32
	if hD == hE {
		goto b2
	}
	aP = d
	ao = 0
	d9 = c + 64 | 4
	ea = -2147483648
b3:
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = an
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = af
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = ac
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = X
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = T
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = R
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = P
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = ad
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = aa
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = ao
	hF = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[46])))
	if ap == 0 {
		goto b4
	}
	eb = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < eb {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = eb + 1
b5:
	ec = m.Env.PyObject_Vectorcall(m, aP, d9, ea, ap)
	a = m.M
	if ao == 0 {
		goto J
	}
	ed = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ed {
		goto J
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = ee
	if ee != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
J:
	ef = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ef {
		goto ai
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = eg
	if eg != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
ai:
	eh = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < eh {
		goto aj
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ei
	if ei != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aj:
	ej = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ej {
		goto ak
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ek
	if ek != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ak:
	el = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < el {
		goto al
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = em
	if em != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
al:
	en = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < en {
		goto am
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eo
	if eo != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
am:
	ep = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ep {
		goto an
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eq
	if eq != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
an:
	er = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < er {
		goto ao
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = es
	if es != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ao:
	et = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < et {
		goto ap
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = eu
	if eu != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ap:
	ev = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ev {
		goto aq
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ew
	if ew != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aq:
	ex = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ex {
		goto ar
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ey
	if ey != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ar:
	ez = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ez {
		goto as
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = eA
	if eA != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
as:
	eB = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < eB {
		goto at
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = eC
	if eC != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
at:
	eD = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eD {
		goto au
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = eE
	if eE != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
au:
	eF = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < eF {
		goto av
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = eG
	if eG != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
av:
	eH = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < eH {
		goto aw
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = eI
	if eI != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aw:
	eJ = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < eJ {
		goto ax
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = eK
	if eK != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ax:
	eL = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < eL {
		goto ay
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = eM
	if eM != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
ay:
	eN = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < eN {
		goto az
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = eO
	if eO != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
az:
	eP = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eP {
		goto aA
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = eQ
	if eQ != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
aA:
	if ec != 0 {
		bn = b
		bo = ec
		bp = i
		goto h
	}
	ag = 1369
	ah = b
	ai = i
	goto b
b2:
	b8 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	d5 = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < d5 {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = d5 + 1
b6:
	d6 = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < d6 {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = d6 + 1
b7:
	d7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < d7 {
		goto aB
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = d8
	if d8 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aB:
	aP = b8
	ao = b9
	d9 = c + 64
	ea = 1
	goto b3
b4:
	l = aP
	n = ao
	o = 1369
	p = e
	q = an
	r = f
	s = g
	t = af
	u = ac
	v = X
	w = T
	x = R
	y = P
	z = L
	A = I
	B = F
	C = k
	D = j
	goto a
}
func Fn7947(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bz, e7, b, e8, a1, a2, bA, e9, fa, V, aG, fb, fc, fd, aH, bB int32
	var i, a3, bC, fe, a4, ff, am, bD, aI, fg, fh, fi, bE, bF, bG, fj int32
	var fk, fl, bH, a5, bI, J, fm, fn, aJ, a6, bJ, bK, bL, bM, bN, an int32
	var W, bO, fo, X, bP, E, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ int32
	var fp, fq, j, b0, a7, b1, b2, b3, fr, ao, fs, a8, Y, ft, b4, a9 int32
	var b5, ba, b6, fu, Z, k, l, b7, fv, bb, fw, ap, b8, b9, fx, fy int32
	var fz, bc, K, fA, fB, ae, fC, fD, aK, bd, ca, cb, cc, cd, ce, aq int32
	var af, cf, c, cg, ch, ci, cj, ck, cl, cm, fE, cn, fF, co, fG, fH int32
	var d, fI, cp, fJ, cq, fK, fL, s, be, cr, cs, ct, cu, cv, cw, fM int32
	var cx, fN, cy, fO, cz, cA, cB, fP, aa, ag, ar, cC, cD, fQ, fR, cE int32
	var fS, cF, fT, fU, v, fV, fW, fX, fY, cG, cH, cI, cJ, fZ, f0, aL int32
	var e, cK, cL, f1, as, at, f2, f3, f4, f5, cM, cN, f6, au, cO, cP int32
	var ab, cQ, f7, bf, cR, f8, f9, bg, f, cS, ga, gb, cT, cU, bh, cV int32
	var gc, cW, bi, cX, cY, av, gd, ge, gf, gg, gh, bj, gi, cZ, c0, gj int32
	var gk, gl, gm, bk, c1, bl, c2, c3, c4, gn, gp, gq, t, aw, c5, c6 int32
	var bm, gr, bn, ah, ax, c7, c8, c9, gs, bo, gt, da, gu, gv, gw, aM int32
	var db, dc, aN, aO, bp, dd, de, gx, gy, gz, gA, ay, az, aA, df, dg int32
	var dh, gB, di, gC, dj, gD, gE, w, gF, gG, gH, gI, dk, dl, dm, dn int32
	var do, gJ, dp, gK, dq, gL, gM, x, gN, gO, gP, gQ, dr, ds, dt, du int32
	var dv, dw, bq, dx, gR, F, gS, ai, dy, dz, gT, gU, gV, gW, dA, dB int32
	var gX, gY, gZ, g0, dC, dD, g1, g2, g3, g4, aP, dE, g5, g6, g7, g8 int32
	var g9, dF, ha, dG, hb, hc, ac, hd, he, hf, aj, hg, dH, dI, aB, hh int32
	var dJ, dK, dL, dM, dN, hi, dO, hj, dP, hk, G, H, u, aC, hl, hm int32
	var dQ, hn, dR, dS, ho, hp, hq, ak, dT, hr, hs, ht, hu, dU, dV, dW int32
	var dX, dY, dZ, br, d0, n, o, p, q, r, d1, aQ, aR, d2, d3, L int32
	var N, d4, aS, d5, d6, al, I, d7, aT, d8, d9, ea, eb, hv, ad, O int32
	var hw, ec, hx, hy, hz, hA, hB, bs, ed, bt, ee, hC, ef, bu, eg, hD int32
	var hE, bv, eh, ei, aD, ej, aU, ek, el, em, en, bw, eo, ep, bx, eq int32
	var er, by, es, et, eu, aV, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE int32
	var eF, aW, eG, eH, eI, eJ, aE, y, z, g, A, B, C, h, D, aX int32
	var eK, eL, aY, eM, eN, eO, eP, eQ, eR, aZ, eS, eT, eU, P, Q, R int32
	var S, T, U, eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, a0, e5, e6 int32
	var aF int32
	var hF int64
	_, _, _, _, _ = fd, fi, gg, gl, gz
	bz = 0
	e7 = m.G0
	b = e7 - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bz
	e8 = m.G1
	hF = *(*int64)(unsafe.Add(a, uint32(e8)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = hF
	if l3 == bz {
		goto O
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a1 < 0 {
		goto c
	}
	if a1 == 0 {
		goto O
	}
	switch l2 {
	case 0:
		goto P
	case 1:
		goto aF
	default:
	}
aG:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	aI = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aI + 24623
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aI + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aI + 106588
	fg = m.G16
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	fi = m.Env.PyErr_Format(m, fh, aI+105968, b+48)
	a = m.M
c:
	bI = m.G1
	Fn7800(m, bI+24599, 129, bI+2662)
	a = m.M
	aF = 0
g:
	m.G0 = b + 128
	return aF
d:
	if R == 0 {
		goto n
	}
	eV = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < eV {
		goto n
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = eW
	if eW != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
n:
	if P == 0 {
		goto o
	}
	eX = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eX {
		goto o
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = eY
	if eY != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
o:
	if T == 0 {
		goto p
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eZ {
		goto p
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = e0
	if e0 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
p:
	if U == 0 {
		goto q
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < e1 {
		goto q
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = e2
	if e2 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
q:
	if Q == 0 {
		goto r
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < e3 {
		goto r
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = e4
	if e4 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
r:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if a0 == 0 {
		aF = S
		goto g
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < e5 {
		aF = S
		goto g
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = e6
	if e6 != 0 {
		aF = S
		goto g
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
	aF = S
	goto g
b:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aX == 0 {
		goto s
	}
	eK = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < eK {
		goto s
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = eL
	if eL != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
s:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aY == 0 {
		goto t
	}
	eM = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < eM {
		goto t
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = eN
	if eN != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
t:
	if h == 0 {
		goto u
	}
	eO = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eO {
		goto u
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eP
	if eP != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	if g == 0 {
		goto v
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eQ {
		goto v
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eR
	if eR != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
v:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aZ == 0 {
		goto w
	}
	eS = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < eS {
		goto w
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = eT
	if eT != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
w:
	eU = m.G1
	Fn7800(m, eU+24599, D, eU+2662)
	a = m.M
	P = y
	Q = z
	R = A
	S = 0
	T = B
	U = C
	goto d
Q:
	aE = 0
	y = aE
	z = aE
	g = eH
	A = aE
	B = aE
	C = aE
	h = eI
	D = eJ
	goto b
R:
	eH = eG
	eI = 0
	eJ = 132
	goto Q
S:
	eG = 0
	goto R
T:
	fm = *(*int32)(unsafe.Add(a, uint32(J)+4))
	fn = m.G32
	if fm == fn {
		goto aH
	}
	bN = b + 108
	an = J
	W = 0
	bO = -2147483648
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = W
	fo = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[48])))
	if X == 0 {
		bX = W
		goto aJ
	}
	bP = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bP {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bP + 1
aK:
	E = m.Env.PyObject_Vectorcall(m, an, bN, bO, X)
	a = m.M
	if W == 0 {
		goto x
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bQ {
		goto x
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bR
	if bR != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
x:
	bS = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bS {
		goto U
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bT
	if bT != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
U:
	bU = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bU {
		goto V
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = bV
	if bV != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
V:
	bW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bW
	if E != 0 {
		goto aL
	}
	bX = bW
aJ:
	eH = bX
	eI = 0
	eJ = 132
	goto Q
aM:
	bG = m.Env.PyErr_Occurred(m)
	a = m.M
	if bG == 0 {
		goto W
	}
	fj = m.G20
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	fl = m.Env.PyErr_GivenExceptionMatches(m, bG, fk)
	a = m.M
	if fl != 0 {
		goto aN
	}
	bH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bH
	eG = bH
	goto R
aO:
	if V == 0 {
		goto c
	}
	bE = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bE {
		goto c
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bF
	if bF != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	goto c
y:
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a3
	bC = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[49])))
	a4 = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[50])))
	ff = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	am = m.Env.X_PyDict_GetItem_KnownHash(m, fe, a4, ff)
	a = m.M
	if am == a3 {
		goto aM
	}
	bD = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bD {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bD + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = am
	J = am
	goto T
O:
	if l2 != 1 {
		goto aG
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l1)))
	bB = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bB {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bB + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aH
	i = aH
	goto y
P:
	e9 = m.G1
	fa = Fn7931(m, l3, l1+l2<<2, b+104, b+100, l2, a1, e9+24623)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if fa < 0 {
		goto aO
	}
	if l2 != 0 {
		i = V
		goto y
	}
	if V != 0 {
		i = V
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	aG = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aG + 24623
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aG + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aG + 106588
	fb = m.G16
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	fd = m.Env.PyErr_Format(m, fc, aG+105968, b+80)
	a = m.M
	goto c
aF:
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bA = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < bA {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = bA + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a2
	goto P
W:
	a5 = Fn7803(m, a4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a5
	if a5 != 0 {
		J = a5
		goto T
	}
	goto S
aN:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto W
aH:
	aJ = *(*int32)(unsafe.Add(a, uint32(J)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	bJ = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < bJ {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = bJ + 1
aS:
	bK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bK {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bK + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aJ
	bL = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bL {
		goto X
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bM
	if bM != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
X:
	bN = b + 104
	an = aJ
	W = a6
	bO = 1
	goto aI
aL:
	bY = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bY {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bY + 1
aU:
	bZ = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fp
	fq = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = E
	j = m.Env.PyObject_VectorcallMethod(m, fq, b+104, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = j
	b0 = *(*int32)(unsafe.Add(a, uint32(E)))
	if b0 < 1073741824 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
z:
	if j == 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	fr = m.G5
	if j == fr {
		goto aW
	}
	ao = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fs = *(*int32)(unsafe.Add(a, uint32(ao)+92))
	a8 = fs
aX:
	Y = *(*int32)(unsafe.Add(a, uint32(a8)))
	if Y == 0 {
		goto aY
	}
	ft = m.G5
	if Y != ft {
		goto aZ
	}
aY:
	b4 = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	if b4 != 0 {
		a8 = b4
		goto aX
	}
	a9 = 0
	Z = a9
	k = a9
	l = a9
a0:
	b7 = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[49])))
	bb = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[53])))
	fw = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	ap = m.Env.X_PyDict_GetItem_KnownHash(m, fv, bb, fw)
	a = m.M
	if ap == 0 {
		goto a1
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < b8 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = b8 + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ap
	K = ap
a3:
	fA = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[54])))
	ae = m.Env.PyNumber_Add(m, fB, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ae
	if ae != 0 {
		goto a4
	}
	cB = 135
a5:
	L = 0
	N = cB
h:
	d4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = d4
	aS = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aS == d4 {
		al = L
		I = N
		goto i
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < d5 {
		al = L
		I = N
		goto i
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = d6
	if d6 != 0 {
		al = L
		I = N
		goto i
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	al = L
	I = N
i:
	d7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d7
	aT = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aT == d7 {
		goto A
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < d8 {
		goto A
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = d9
	if d9 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
A:
	ea = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(ao)+88))
	hv = m.G34
	if eb == ea {
		aD = I
		goto j
	}
	ad = *(*int32)(unsafe.Add(a, uint32(eb)+4))
	O = *(*int32)(unsafe.Add(a, uint32(hv)))
	if ad == O {
		goto B
	}
	hw = *(*int32)(unsafe.Add(a, uint32(O)+4))
	ec = *(*int32)(unsafe.Add(a, uint32(hw)+84))
	if ec&67108864 == 0 {
		goto a6
	}
	hx = Fn7951(m, ad, O)
	a = m.M
	bv = hx
Y:
	if bv == 0 {
		aD = I
		goto j
	}
B:
	eh = m.G1
	Fn7800(m, eh+24599, I, eh+2662)
	a = m.M
	Fn7946(m, ao, b+120, b+124, b+116)
	a = m.M
	ei = m.Env.PyDict_New(m)
	a = m.M
	if ei != 0 {
		goto a7
	}
	aD = 139
j:
	ej = *(*int32)(unsafe.Add(a, uint32(ao)+92))
	aU = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = Z
	if aU == 0 {
		goto C
	}
	ek = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < ek {
		goto C
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = el
	if el != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
C:
	if k == 0 {
		goto D
	}
	em = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < em {
		goto D
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = en
	if en != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
D:
	if l != 0 {
		goto a8
	}
E:
	aW = 0
	y = al
	z = aW
	g = 0
	A = j
	B = aW
	C = aW
	h = aW
	D = aD
	goto b
aV:
	a7 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a7
	if a7 == 0 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	b2 = a7
ba:
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = b3
	if b3 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto z
a9:
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	b1 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < b1 {
		goto z
	}
	b2 = b1
	goto ba
Z:
	d2 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < d2 {
		L = c
		N = aR
		goto h
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = d3
	if d3 != 0 {
		L = c
		N = aR
		goto h
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	L = c
	N = aR
	goto h
a:
	d1 = 0
	y = n
	z = d1
	g = o
	A = j
	B = p
	C = q
	h = d1
	D = r
	goto b
F:
	d0 = 0
	y = c
	z = d0
	g = d0
	A = j
	B = d
	C = s
	h = br
	D = ar
	goto b
aa:
	n = dW
	o = 0
	p = dX
	q = dY
	r = dZ
	goto a
ab:
	n = c
	o = aP
	p = d
	q = dV
	r = 144
	goto a
e:
	aC = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aC
	hl = m.G5
	if H != hl {
		goto bb
	}
	hm = m.G5
	if aC != 0 {
		goto bc
	}
	n = G
	o = 0
	p = hm
	q = u
	r = 149
	goto a
bd:
	gR = m.G5
	if s != gR {
		G = c
		H = d
		u = s
		goto e
	}
	F = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = F
	gS = m.G5
	ai = 143
	if F == 0 {
		dW = c
		dX = d
		dY = gS
		dZ = ai
		goto aa
	}
	dy = 0
	dz = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[55])))
	gU = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[56])))
	gV = m.Env.PyDict_SetItem(m, F, gT, gU)
	a = m.M
	gW = m.G5
	if gV < dy {
		n = c
		o = dy
		p = d
		q = gW
		r = ai
		goto a
	}
	dA = 0
	dB = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[57])))
	gY = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[58])))
	gZ = m.Env.PyDict_SetItem(m, F, gX, gY)
	a = m.M
	g0 = m.G5
	if gZ < dA {
		n = c
		o = dA
		p = d
		q = g0
		r = ai
		goto a
	}
	dC = 0
	dD = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[59])))
	g2 = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[56])))
	g3 = m.Env.PyDict_SetItem(m, F, g1, g2)
	a = m.M
	g4 = m.G5
	if g3 < dC {
		n = c
		o = dC
		p = d
		q = g4
		r = ai
		goto a
	}
	aP = 0
	dE = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[60])))
	g6 = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[58])))
	g7 = m.Env.PyDict_SetItem(m, F, g5, g6)
	a = m.M
	g8 = m.G5
	if g7 < aP {
		n = c
		o = aP
		p = d
		q = g8
		r = ai
		goto a
	}
	g9 = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[52])))
	ha = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dG = *(*int32)(unsafe.Add(a, uint32(ha)+72))
	if dG == 0 {
		goto be
	}
	hb = m.T0[dG].(func(*base.Module, int32, int32) int32)(m, i, dF)
	a = m.M
	ac = hb
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ac
	hd = m.G5
	if ac == 0 {
		dV = hd
		goto ab
	}
	he = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[61])))
	aj = Fn7837(m, ac, hf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aj
	hg = m.G5
	if aj == 0 {
		dV = hg
		goto ab
	}
	dH = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dH {
		goto ac
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dI
	if dI != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ac:
	aB = Fn7950(m, F, aj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aB
	hh = m.G5
	if aB != 0 {
		goto bg
	}
	dJ = 0
	y = c
	z = dJ
	g = aP
	A = j
	B = d
	C = hh
	h = dJ
	D = ai
	goto b
k:
	bq = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bq
	if bq != 0 {
		goto bh
	}
	n = c
	o = ag
	p = d
	q = s
	r = 141
	goto a
ad:
	dg = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dg {
		goto ae
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dh
	if dh != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ae:
	if df != 0 {
		goto k
	}
	gB = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[62])))
	gC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(gC)+72))
	if dj == 0 {
		goto bi
	}
	gD = m.T0[dj].(func(*base.Module, int32, int32) int32)(m, c, di)
	a = m.M
	w = gD
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = w
	if w == 0 {
		n = c
		o = ag
		p = d
		q = s
		r = ar
		goto a
	}
	gF = m.G26
	if w == gF {
		goto af
	}
	gG = m.G14
	if w == gG {
		goto af
	}
	gH = m.G5
	if w != gH {
		goto bk
	}
af:
	gI = m.G26
	dm = base.B2i32(w == gI)
bl:
	dn = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dn {
		goto ag
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = do
	if do != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ag:
	if dm != 0 {
		goto k
	}
	gJ = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[63])))
	gK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(gK)+72))
	if dq == 0 {
		goto bm
	}
	gL = m.T0[dq].(func(*base.Module, int32, int32) int32)(m, c, dp)
	a = m.M
	x = gL
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = x
	if x == 0 {
		n = c
		o = ag
		p = d
		q = s
		r = ar
		goto a
	}
	gN = m.G26
	if x == gN {
		goto ah
	}
	gO = m.G14
	if x == gO {
		goto ah
	}
	gP = m.G5
	if x != gP {
		goto bo
	}
ah:
	gQ = m.G26
	dt = base.B2i32(x == gQ)
bp:
	du = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < du {
		goto ai
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dv
	if dv != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ai:
	dw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dw
	if dt == dw {
		goto bd
	}
	goto k
aj:
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	if cP != 0 {
		goto bq
	}
	if 1073741823 < ab {
		goto ak
	}
	cQ = ab + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cQ
	if cQ != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	f7 = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[64])))
	cR = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < cR {
		bg = bf
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = cR + 1
	f8 = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[64])))
	bg = f9
br:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bg
	f = bg
bs:
	cS = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ga = m.G13
	if cS == ga {
		goto bt
	}
	gb = m.G11
	if cS != gb {
		goto bu
	}
	cT = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if cT != 2 {
		av = cT
		goto al
	}
	cU = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(cU)))
	cV = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < cV {
		cW = cU
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = cV + 1
	gc = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cW = gc
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(cW)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < cX {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = cX + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bi
am:
	c3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < c3 {
		goto an
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = c4
	if c4 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
an:
	gn = *(*int32)(unsafe.Add(a, uint32(b)+116))
	gp = *(*int32)(unsafe.Add(a, uint32(b)+120))
	aN = gp
	aO = gn
G:
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bp
	G = bp
	H = aN
	u = aO
	goto e
ao:
	cO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cO
	al = cO
	I = 135
	goto i
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = i
	cI = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cI {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = cI + 1
bx:
	cJ = m.G1
	fZ = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = i
	aL = 0
	e = m.Env.PyObject_VectorcallMethod(m, f0, b+104, int32(-2147483646), aL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = e
	cK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cK {
		goto ap
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cL
	if cL != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	f1 = m.G5
	as = 147
	if e != 0 {
		goto by
	}
	at = 0
	y = at
	z = at
	g = aL
	A = f1
	B = at
	C = at
	h = at
	D = as
	goto b
aZ:
	b5 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < b5 {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = b5 + 1
bz:
	ba = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < b6 {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = b6 + 1
bA:
	fu = m.Env.PyException_GetTraceback(m, Y)
	a = m.M
	Z = Y
	k = ba
	l = fu
	goto a0
a1:
	b9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b9 == 0 {
		goto bB
	}
	fx = m.G20
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	fz = m.Env.PyErr_GivenExceptionMatches(m, b9, fy)
	a = m.M
	if fz == 0 {
		goto ao
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bB:
	bc = Fn7803(m, bb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bc
	if bc == 0 {
		goto ao
	}
	K = bc
	goto a3
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aa
	ag = 0
	ar = 140
	if aa == ag {
		n = c
		o = ag
		p = d
		q = s
		r = ar
		goto a
	}
	cC = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cC {
		goto ar
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cD
	if cD != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
ar:
	fQ = m.G5
	if aa != fQ {
		goto k
	}
	fR = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[66])))
	fS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(fS)+72))
	if cF == 0 {
		goto bC
	}
	fT = m.T0[cF].(func(*base.Module, int32, int32) int32)(m, c, cE)
	a = m.M
	v = fT
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = v
	if v == 0 {
		n = c
		o = ag
		p = d
		q = s
		r = ar
		goto a
	}
	fV = m.G26
	if v == fV {
		goto as
	}
	fW = m.G14
	if v == fW {
		goto as
	}
	fX = m.G5
	if v != fX {
		goto bE
	}
as:
	fY = m.G26
	df = base.B2i32(v == fY)
	goto ad
bF:
	fP = m.Env.PyObject_GetAttr(m, c, cx)
	a = m.M
	aa = fP
	goto aq
a4:
	fC = *(*int32)(unsafe.Add(a, uint32(K)+4))
	fD = m.G32
	if fC == fD {
		goto bG
	}
	ce = -2147483647
	aq = K
	af = 0
	cf = b + 108
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = af
	c = Fn7799(m, aq, cf, ce)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c
	if af == 0 {
		goto H
	}
	cg = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cg {
		goto H
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ch
	if ch != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
H:
	ci = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ci {
		goto at
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cj
	if cj != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	ck = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ck {
		goto au
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cl
	if cl != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
au:
	cm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cm
	if c == cm {
		goto bI
	}
	fE = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[67])))
	fF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	co = *(*int32)(unsafe.Add(a, uint32(fF)+72))
	if co == 0 {
		goto bJ
	}
	fG = m.T0[co].(func(*base.Module, int32, int32) int32)(m, c, cn)
	a = m.M
	d = fG
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = d
	if d != 0 {
		goto bL
	}
	L = c
	N = 136
	goto h
bG:
	aK = *(*int32)(unsafe.Add(a, uint32(K)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(K)+12))
	ca = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < ca {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = ca + 1
bM:
	cb = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < cb {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = cb + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aK
	cc = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cc {
		goto av
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cd
	if cd != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
av:
	ce = 2
	aq = aK
	af = bd
	cf = b + 104
	goto bH
bI:
	cz = 135
	cA = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if cA != 0 {
		aQ = cA
		aR = cz
		goto Z
	}
	cB = cz
	goto a5
bJ:
	fH = m.Env.PyObject_GetAttr(m, c, cn)
	a = m.M
	d = fH
	goto bK
bL:
	fI = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[68])))
	fJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(fJ)+72))
	if cq == 0 {
		goto bO
	}
	fK = m.T0[cq].(func(*base.Module, int32, int32) int32)(m, c, cp)
	a = m.M
	s = fK
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = s
	if s != 0 {
		goto bQ
	}
	aQ = d
	aR = 136
	goto Z
bO:
	fL = m.Env.PyObject_GetAttr(m, c, cp)
	a = m.M
	s = fL
	goto bP
bQ:
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = be
	if k == be {
		goto I
	}
	cr = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cr {
		goto I
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cs
	if cs != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
I:
	if Z == 0 {
		goto J
	}
	ct = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ct {
		goto J
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cu
	if cu != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
J:
	if l == 0 {
		goto K
	}
	cv = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cv {
		goto K
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cw
	if cw != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
K:
	fM = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[69])))
	fN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(fN)+72))
	if cy == 0 {
		goto bF
	}
	fO = m.T0[cy].(func(*base.Module, int32, int32) int32)(m, c, cx)
	a = m.M
	aa = fO
	goto aq
bC:
	fU = m.Env.PyObject_GetAttr(m, c, cE)
	a = m.M
	v = fU
	goto bD
bE:
	cG = 0
	cH = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	if cG <= cH {
		df = cH
		goto ad
	}
	br = cG
	goto F
by:
	f2 = m.G26
	if e == f2 {
		goto aw
	}
	f3 = m.G14
	if e == f3 {
		goto aw
	}
	f4 = m.G5
	if e != f4 {
		goto bR
	}
aw:
	f5 = m.G26
	cP = base.B2i32(e == f5)
	goto aj
bR:
	cM = 0
	cN = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	f6 = m.G5
	if cM <= cN {
		cP = cN
		goto aj
	}
	au = 0
	y = au
	z = au
	g = au
	A = f6
	B = au
	C = au
	h = cM
	D = as
	goto b
bq:
	if ab < 1073741824 {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = e
L:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	f = e
	goto bs
bS:
	*(*int32)(unsafe.Add(a, uint32(e))) = ab + 1
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = e
	if ab == 1073741823 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ab
	if ab != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto L
f:
	aA = 0
	y = aA
	z = aA
	g = ay
	A = az
	B = aA
	C = aA
	h = aA
	D = as
	goto b
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c7
	dd = m.G1
	if ah != 0 {
		goto bU
	}
	de = 29034
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dd + de
	gx = m.G34
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	gz = m.Env.PyErr_Format(m, gy, dd+55203, b+32)
	a = m.M
	gA = m.G5
	ay = bo
	az = gA
	goto f
bu:
	gq = m.G5
	t = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if t != 0 {
		goto bW
	}
	aw = 0
	y = aw
	z = aw
	g = aL
	A = gq
	B = aw
	C = aw
	h = aw
	D = as
	goto b
bX:
	bk = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bk
	c1 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < c1 {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = c1 + 1
bY:
	bl = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bl
	c2 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < c2 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = c2 + 1
	goto am
al:
	if av < 3 {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	gd = m.G1
	ge = m.G34
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	gg = m.Env.PyErr_Format(m, gf, gd+106052, b)
	a = m.M
	gh = m.G5
	ay = aL
	az = gh
	goto f
bt:
	cY = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if cY == 2 {
		goto bX
	}
	av = cY
	goto al
bZ:
	bj = 0
	gi = m.G5
	if av < bj {
		ay = bj
		az = gi
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = av
	cZ = m.G1
	if av == 1 {
		goto b0
	}
	c0 = 29034
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cZ + c0
	gj = m.G34
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	gl = m.Env.PyErr_Format(m, gk, cZ+55203, b+16)
	a = m.M
	gm = m.G5
	ay = bj
	az = gm
	goto f
b0:
	c0 = 106588
	goto b1
bW:
	c5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < c5 {
		goto ax
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = c6
	if c6 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ax:
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bm
	gr = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(gr)+112))
	ah = m.T0[bn].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ah
	if ah == bm {
		c7 = bm
		goto b2
	}
	ax = m.T0[bn].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ax
	if ax != 0 {
		goto b3
	}
	c7 = 1
b2:
	c8 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < c8 {
		goto ay
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = c9
	if c9 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ay:
	gs = m.G5
	bo = 0
	gt = Fn7948(m)
	a = m.M
	if gt == bo {
		goto bT
	}
	ay = bo
	az = gs
	goto f
b3:
	da = 0
	gu = m.T0[bn].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	gv = Fn7949(m, gu)
	a = m.M
	gw = m.G5
	if !(da <= gv) {
		aM = 0
		y = aM
		z = aM
		g = da
		A = gw
		B = aM
		C = aM
		h = t
		D = as
		goto b
	}
	db = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < db {
		aN = ah
		aO = ax
		goto G
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dc
	if dc != 0 {
		aN = ah
		aO = ax
		goto G
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	aN = ah
	aO = ax
	goto G
bU:
	de = 106588
	goto bV
bi:
	gE = m.Env.PyObject_GetAttr(m, c, di)
	a = m.M
	w = gE
	goto bj
bk:
	dk = 0
	dl = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	if dl < dk {
		br = dk
		goto F
	}
	dm = dl
	goto bl
bm:
	gM = m.Env.PyObject_GetAttr(m, c, dp)
	a = m.M
	x = gM
	goto bn
bo:
	dr = 0
	ds = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	if ds < dr {
		br = dr
		goto F
	}
	dt = ds
	goto bp
bh:
	dx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dx
	P = c
	Q = dx
	R = j
	S = bq
	T = d
	U = s
	goto d
be:
	hc = m.Env.PyObject_GetAttr(m, i, dF)
	a = m.M
	ac = hc
	goto bf
bg:
	dK = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dK {
		goto az
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dL
	if dL != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
az:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	dM = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dM {
		goto aA
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dN
	if dN != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	hi = m.G5
	dO = *(*int32)(unsafe.Add(a, uint32(hi)))
	if 1073741823 < dO {
		G = c
		H = d
		u = aB
		goto e
	}
	hj = m.G5
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(hj))) = dP
	if dP != 0 {
		G = c
		H = d
		u = aB
		goto e
	}
	hk = m.G5
	m.Env.X_Py_Dealloc(m, hk)
	a = m.M
	G = c
	H = d
	u = aB
	goto e
bb:
	dR = 150
	if aC == 0 {
		dW = G
		dX = H
		dY = u
		dZ = dR
		goto aa
	}
	dS = 0
	ho = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[70])))
	hq = m.Env.PyDict_SetItem(m, aC, hp, H)
	a = m.M
	if hq < dS {
		n = G
		o = dS
		p = H
		q = u
		r = dR
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+124))
	dT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dT
	hr = m.G5
	if u == hr {
		goto aB
	}
	hs = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[71])))
	hu = m.Env.PyDict_SetItem(m, ak, ht, u)
	a = m.M
	if 0 <= hu {
		goto aB
	}
	y = G
	z = ak
	g = dT
	A = j
	B = H
	C = u
	h = 0
	D = 152
	goto b
bc:
	dQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dQ
	hn = m.G5
	P = G
	Q = dQ
	R = j
	S = aC
	T = hn
	U = u
	goto d
aB:
	dU = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dU {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = dU + 1
b4:
	P = G
	Q = ak
	R = j
	S = ak
	T = H
	U = u
	goto d
l:
	eF = 0
	P = al
	Q = eA
	R = j
	S = ei
	T = eF
	U = eF
	goto d
a8:
	eD = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eD {
		goto E
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eE
	if eE != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto E
a7:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+124))
	eo = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < eo {
		goto aC
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = ep
	if ep != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	bx = *(*int32)(unsafe.Add(a, uint32(b)+120))
	eq = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < eq {
		goto aD
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = er
	if er != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	by = *(*int32)(unsafe.Add(a, uint32(b)+116))
	es = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < es {
		goto aE
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = et
	if et != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
aE:
	eu = *(*int32)(unsafe.Add(a, uint32(ao)+92))
	aV = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = Z
	ev = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ev
	if aV == ev {
		goto M
	}
	ew = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < ew {
		goto M
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = ex
	if ex != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
M:
	if k == 0 {
		goto N
	}
	ey = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ey {
		goto N
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ez
	if ez != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
N:
	eA = 0
	if l == eA {
		goto l
	}
	eB = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eB {
		goto l
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eC
	if eC != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto l
a6:
	hy = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	hz = *(*int32)(unsafe.Add(a, uint32(hy)+84))
	if -1 < hz {
		goto m
	}
	if -1 < ec {
		goto m
	}
	hA = *(*int32)(unsafe.Add(a, uint32(ad)+84))
	if hA&1073741824 == 0 {
		goto m
	}
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(O)+87)))
	if hB&64 == 0 {
		goto m
	}
	bs = *(*int32)(unsafe.Add(a, uint32(ad)+172))
	if bs == 0 {
		goto b5
	}
	ed = *(*int32)(unsafe.Add(a, uint32(bs)+8))
	if ed < 1 {
		aD = I
		goto j
	}
	bt = bs + 16
	ee = ed
b6:
	hC = *(*int32)(unsafe.Add(a, uint32(bt)))
	if hC == O {
		goto B
	}
	ef = ee + -1
	if ef == 0 {
		aD = I
		goto j
	}
	bt = bt + 4
	ee = ef
	goto b6
m:
	hE = m.Env.PyErr_GivenExceptionMatches(m, ad, O)
	a = m.M
	bv = hE
	goto Y
b5:
	bu = ad
b7:
	if bu == 0 {
		goto b8
	}
	eg = *(*int32)(unsafe.Add(a, uint32(bu)+128))
	if eg != O {
		bu = eg
		goto b7
	}
	goto B
b8:
	hD = m.G23
	bv = base.B2i32(O == hD)
	goto Y
}
func Fn7984(m *base.Module, l0 int32) int32 {
	a := m.M
	var fg, b, fh, bF, fi, fj, fk, bG, bH, aP, a3, bI, bJ, bK, bL, bM int32
	var bN, a4, fl, fm, fn, fo, a5, bO, a6, bP, fp, bQ, a7, fq, bR, fr int32
	var bS, bT, bU, bV, a8, bW, bX, a9, aQ, ba, bb, bY, fs, bZ, b0, aR int32
	var ft, aS, fu, b1, b2, bc, fv, fw, fx, b3, fy, fz, fA, bd, fB, fC int32
	var fD, fE, be, fF, fG, b4, fH, fI, b5, fJ, b6, b7, aI, fK, fL, U int32
	var b8, fM, fN, fO, b9, ca, cb, fP, cc, fQ, H, cd, fR, ce, V, cf int32
	var fS, fT, fU, cg, ch, ci, cj, ck, fV, bf, fW, I, cl, fX, cm, W int32
	var cn, fY, fZ, f0, co, cp, cq, cr, bg, f1, f2, g, bh, cs, ct, X int32
	var cu, Y, cv, f3, f4, f5, cw, cx, Z, cy, f6, f7, f8, cz, cA, aa int32
	var cB, f9, ga, gb, cC, cD, cE, cF, cG, gc, cH, gd, J, cI, ge, cJ int32
	var ab, cK, gf, gg, gh, cL, cM, cN, cO, cP, gi, ac, gj, K, cQ, gk int32
	var cR, ad, cS, gl, gm, gn, cT, cU, cV, cW, gp, gq, z, bi, gr, gs int32
	var L, cX, gt, gu, ae, gv, af, cY, cZ, ag, c0, c1, c2, c3, c4, bj int32
	var c5, gw, N, c6, ah, c7, c8, c9, da, db, dc, dd, de, df, aT, dg int32
	var gx, gy, gz, dh, di, gA, gB, O, dj, gC, gD, ai, gE, gF, aj, dk int32
	var dl, dm, dn, do, gG, gH, gI, dp, dq, gJ, gK, ak, gL, B, dr, ds int32
	var dt, du, gM, gN, al, dv, gO, am, dw, dx, an, dy, dz, dA, dB, gP int32
	var ao, dC, dD, gQ, ap, dE, dF, dG, dH, gR, gS, gT, dI, dJ, gU, gV int32
	var C, gW, gX, aq, gY, ar, dK, dL, as, dM, dN, dO, dP, gZ, D, dQ int32
	var dR, g0, at, bk, g1, au, dS, dT, g2, av, dU, dV, dW, dX, g3, aw int32
	var dY, dZ, d0, g4, g5, g6, d1, d2, ax, d3, g7, g8, g9, d4, d5, d6 int32
	var d7, d8, d9, ea, ay, az, eb, ec, ed, ee, r, s, t, u, h, v int32
	var i, j, k, ef, eg, aJ, eh, ei, aA, aB, aC, aD, l, n, o, w int32
	var p, ej, ek, el, em, aE, aF, E, en, eo, x, y, bl, ep, eq, bm int32
	var d, c, ha, hb, hc, hd, he, aK, aL, hf, aU, er, hg, aV, bn, aM int32
	var bo, bp, bq, hh, hi, hj, hk, hl, es, et, br, eu, hm, aW, ev, A int32
	var bs, P, ew, q, ex, ey, bt, ez, eA, eB, eC, eD, eE, hn, ho, eF int32
	var eG, eH, aG, e, aH, aX, eI, eJ, eK, eL, eM, eN, hp, Q, aY, eO int32
	var eP, hq, F, eQ, hr, aZ, bu, aN, bv, bw, bx, hs, eR, eS, aO, by int32
	var ht, bz, eT, eU, eV, R, hu, hv, eW, bA, bB, hw, G, a0, bC, a1 int32
	var eX, eY, bD, S, eZ, e0, e1, e2, e3, hx, hy, e4, hz, e5, e6, f int32
	var hA, hB, e7, T, hC, e8, e9, fa, fb, fc, hD, a2, hE, fd, fe, hF int32
	var hG, ff, bE int32
	var hH, hI, hJ, hK, hL, hM, hN int64
	_, _, _ = fp, ho, hC
	fg = m.G0
	b = fg - 240
	m.G0 = b
	fh = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[72])))
	if bF == 0 {
		goto av
	}
	if bF != l0 {
		goto aw
	}
	bE = 0
u:
	m.G0 = b + 240
	return bE
av:
	bG = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < bG {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bG + 1
ax:
	bH = m.G1
	*(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[72]))) = l0
	aP = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[73]))) = aP
	a3 = 0
	if aP != 0 {
		goto ay
	}
	d = a3
	c = 1
a:
	ha = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[72])))
	if hb == 0 {
		goto az
	}
	hc = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[73])))
	if d^1|base.B2i32(hd == 0) != 0 {
		goto d
	}
	he = m.G1
	aK = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[74])))
	if aL == 0 {
		goto k
	}
	hf = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[75])))
	if aU < 1 {
		goto v
	}
	er = aU + -1
	hg = *(*int32)(unsafe.Add(a, uint32(aL+er<<3)+4))
	if hg < c {
		goto k
	}
	if aU == 1 {
		goto v
	}
	aV = 0
	bn = er
aA:
	aM = int32(uint32(bn-aV)>>1) + aV
	bo = *(*int32)(unsafe.Add(a, uint32(aL+aM<<3)+4))
	if c < bo {
		bp = aV
		bq = aM
		goto aB
	}
	if c <= bo {
		br = aM
		goto aC
	}
	bp = aM + 1
	bq = bn
aB:
	if bp < bq {
		aV = bp
		bn = bq
		goto aA
	}
	es = aM
	et = bo
aD:
	br = es + base.B2i32(et < c)
aC:
	if aU <= br {
		goto k
	}
	eu = aL + br<<3
	hm = *(*int32)(unsafe.Add(a, uint32(eu)+4))
	if hm != c {
		goto k
	}
	aW = *(*int32)(unsafe.Add(a, uint32(eu)))
	ev = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < ev {
		f = aW
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = ev + 1
	f = aW
b:
	hA = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[73])))
	e7 = 0
	T = m.Env.PyFrame_New(m, aK, f, hB, e7)
	a = m.M
	if T == e7 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(T)+20)) = c
	hC = m.Env.PyTraceBack_Here(m, T)
	a = m.M
aE:
	e8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < e8 {
		goto w
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = e9
	if e9 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	if T == 0 {
		goto d
	}
	fa = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fa {
		goto d
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fb
	if fb != 0 {
		goto d
	}
	fc = T
aF:
	m.Env.X_Py_Dealloc(m, fc)
	a = m.M
d:
	hD = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[72])))
	if a2 == 0 {
		goto e
	}
	hE = m.G1
	*(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[72]))) = 0
	fd = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < fd {
		goto e
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = fe
	if fe != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
e:
	hF = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[72])))
	if hG != 0 {
		goto aG
	}
	ff = -1
aH:
	bE = ff
	goto u
aw:
	fi = m.G1
	fj = m.G6
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	m.Env.PyErr_SetString(m, fk, fi+102109)
	a = m.M
	bE = -1
	goto u
ay:
	bI = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bI {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bI + 1
aI:
	bJ = m.G1
	bK = m.Env.PyImport_AddModuleRef(m, bJ+20925)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[76]))) = bK
	if bK == 0 {
		d = a3
		c = 1
		goto a
	}
	bL = m.G1
	bM = m.Env.PyImport_AddModuleRef(m, bL+68172)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[77]))) = bM
	if bM == 0 {
		d = a3
		c = 1
		goto a
	}
	bN = 0
	a4 = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[72])))
	fm = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[76])))
	fn = m.Env.PyObject_SetAttrString(m, fl, a4+87779, fm)
	a = m.M
	if !(bN <= fn) {
		d = bN
		c = 1
		goto a
	}
	fo = m.G7
	a5 = *(*int32)(unsafe.Add(a, uint32(fo)))
	if a5&-65536 == 51314688 {
		goto aJ
	}
	bO = 16
	*(*int32)(unsafe.Add(a, uint32(b+bO))) = int32(uint32(a5) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+20))) = int32(uint32(a5)>>(uint(bO)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b))) = 64424509443
	a6 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a6 + 25665
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a6 + 57446
	bP = b + 32
	fp = m.Env.PyOS_snprintf(m, bP, int32(200), a6+78798, b)
	a = m.M
	bQ = 1
	a7 = 0
	fq = m.Env.PyErr_WarnEx(m, a7, bP, bQ)
	a = m.M
	if fq < a7 {
		d = a7
		c = bQ
		goto a
	}
aJ:
	bR = 0
	fr = m.G1
	bS = m.Env.PyTuple_New(m, bR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[78]))) = bS
	if bS == 0 {
		d = bR
		c = 1
		goto a
	}
	bT = 0
	bU = m.G1
	bV = m.Env.PyBytes_FromStringAndSize(m, bU+106588, bT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[79]))) = bV
	if bV == 0 {
		d = bT
		c = 1
		goto a
	}
	a8 = 0
	bW = m.G1
	bX = m.Env.PyUnicode_FromStringAndSize(m, bW+106588, a8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[80]))) = bX
	if bX == a8 {
		d = a8
		c = 1
		goto a
	}
	a9 = 0
	aQ = a9
	ba = a9
	bb = a9
aK:
	bY = m.G1
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(bY+446224+aQ))))
	bZ = fs & 31
	b0 = 0
	aR = m.Env.PyUnicode_DecodeUTF8(m, bY+446336+ba, bZ, b0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aR
	if aR == b0 {
		aS = aR
		goto x
	}
	if uint32(bb) < 2 {
		aS = aR
		goto x
	}
	m.Env.PyUnicode_InternInPlace(m, b+32)
	a = m.M
	ft = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aS = ft
x:
	if aS == 0 {
		goto y
	}
	fu = m.G1
	b1 = 28
	*(*int32)(unsafe.Add(a, uint32(fu+973620+aQ+b1))) = aS
	b2 = bb + 1
	if b2 != b1 {
		aQ = aQ + 4
		ba = ba + bZ
		bb = b2
		goto aK
	}
	bc = 28
aL:
	fv = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(fv+973620+bc)))
	fx = m.Env.PyObject_Hash(m, fw)
	a = m.M
	if fx == -1 {
		goto y
	}
	b3 = bc + 4
	if b3 != 140 {
		bc = b3
		goto aL
	}
	fy = m.Env.PyErr_Occurred(m)
	a = m.M
	if fy != 0 {
		goto i
	}
	fz = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[81])))
	if fA == 0 {
		goto aM
	}
	bd = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[72])))
	fC = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[82])))
	fD = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[83])))
	fE = m.Env.PyObject_SetAttr(m, fB, fC, fD)
	a = m.M
	if fE < 0 {
		goto i
	}
aM:
	be = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if be == 0 {
		goto i
	}
	fF = m.G1
	fG = m.Env.PyDict_GetItemString(m, be, fF+25665)
	a = m.M
	if fG != 0 {
		goto aN
	}
	b4 = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[72])))
	fI = m.Env.PyDict_SetItemString(m, be, b4+25665, fH)
	a = m.M
	if fI < 0 {
		goto i
	}
aN:
	b5 = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fJ
	b6 = 1
	b7 = m.Env.PyTuple_FromArray(m, b+32, b6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[85]))) = b7
	if b7 == 0 {
		bm = b6
		goto n
	}
	aI = 0
	fK = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[86])))
	U = Fn7985(m, fL, aI, aI)
	a = m.M
	if U == aI {
		goto i
	}
	b8 = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[73])))
	fN = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[86])))
	fO = m.Env.PyDict_SetItem(m, fM, fN, U)
	a = m.M
	if 0 <= fO {
		goto aO
	}
	r = 1
	s = U
	t = aI
	u = 0
c:
	h = r
	v = s
	i = 0
	j = t
	k = u
g:
	ef = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ef {
		goto z
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eg
	if eg != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
z:
	aJ = 0
	if i == aJ {
		aA = h
		aB = j
		aC = k
		aD = aJ
		goto l
	}
	eh = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eh {
		aA = h
		aB = j
		aC = k
		aD = aJ
		goto l
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ei
	if ei != 0 {
		aA = h
		aB = j
		aC = k
		aD = aJ
		goto l
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	aA = h
	aB = j
	aC = k
	aD = aJ
l:
	if aC != 0 {
		goto aP
	}
	aE = aA
	aF = aB
	E = aD
m:
	if E == 0 {
		goto o
	}
	en = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < en {
		goto o
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eo
	if eo != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
o:
	if aF == 0 {
		bm = aE
		goto n
	}
	x = aE
	y = aF
h:
	bl = 1
	ep = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ep {
		d = bl
		c = x
		goto a
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eq
	if eq != 0 {
		d = bl
		c = x
		goto a
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	d = bl
	c = x
	goto a
y:
	d = 0
	c = 1
	goto a
n:
	d = 1
	c = bm
	goto a
i:
	bm = 1
	goto n
f:
	ej = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ej {
		goto A
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ek
	if ek != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
A:
	if n == 0 {
		aE = l
		aF = o
		E = p
		goto m
	}
	el = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < el {
		aE = l
		aF = o
		E = p
		goto m
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = em
	if em != 0 {
		aE = l
		aF = o
		E = p
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	aE = l
	aF = o
	E = p
	goto m
aO:
	b9 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < b9 {
		goto B
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ca
	if ca != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
B:
	cb = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fP
	cc = 1
	fQ = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[88])))
	H = Fn7985(m, fQ, b+32, cc)
	a = m.M
	if H == 0 {
		d = cc
		c = 2
		goto a
	}
	cd = 2
	fR = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[87])))
	V = Fn7986(m, H, ce)
	a = m.M
	if V == 0 {
		ec = cd
		ed = H
		ee = aI
		goto C
	}
	cf = 0
	fS = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[73])))
	fU = m.Env.PyDict_SetItem(m, fT, ce, V)
	a = m.M
	if cf <= fU {
		goto aQ
	}
	h = cd
	v = H
	i = V
	j = cf
	k = 0
	goto g
C:
	r = ec
	s = ed
	t = ee
	u = 0
	goto c
aQ:
	cg = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cg {
		goto D
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ch
	if ch != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
D:
	ci = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ci {
		goto E
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cj
	if cj != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
E:
	ck = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fV
	bf = 1
	fW = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[90])))
	I = Fn7985(m, fW, b+32, bf)
	a = m.M
	if I == 0 {
		d = bf
		c = 3
		goto a
	}
	cl = 3
	fX = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[89])))
	W = Fn7986(m, I, cm)
	a = m.M
	if W == 0 {
		ay = cl
		az = I
		goto j
	}
	cn = 0
	fY = m.G1
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[73])))
	f0 = m.Env.PyDict_SetItem(m, fZ, cm, W)
	a = m.M
	if cn <= f0 {
		goto aR
	}
	h = cl
	v = I
	i = W
	j = cn
	k = 0
	goto g
j:
	eb = 0
	r = ay
	s = az
	t = eb
	u = eb
	goto c
aR:
	co = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < co {
		goto F
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cp
	if cp != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
F:
	cq = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cq {
		goto G
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cr
	if cr != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
G:
	bg = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f1
	hH = *(*int64)(unsafe.Add(a, uint32(bg)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = hH
	f2 = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[93])))
	g = Fn7985(m, f2, b+32, 3)
	a = m.M
	if g == 0 {
		d = bf
		c = 4
		goto a
	}
	bh = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[94])))
	ct = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[92])))
	X = 4
	cu = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[91])))
	Y = Fn7986(m, g, cu)
	a = m.M
	if Y == 0 {
		ay = X
		az = g
		goto j
	}
	cv = 0
	f3 = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[73])))
	f5 = m.Env.PyDict_SetItem(m, f4, cu, Y)
	a = m.M
	if !(cv <= f5) {
		h = X
		v = g
		i = Y
		j = cv
		k = 0
		goto g
	}
	cw = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cw {
		goto H
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cx
	if cx != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
H:
	Z = Fn7986(m, g, ct)
	a = m.M
	if Z == 0 {
		ay = X
		az = g
		goto j
	}
	cy = 0
	f6 = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[73])))
	f8 = m.Env.PyDict_SetItem(m, f7, ct, Z)
	a = m.M
	if !(cy <= f8) {
		h = X
		v = g
		i = Z
		j = cy
		k = 0
		goto g
	}
	cz = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cz {
		goto I
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cA
	if cA != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
I:
	aa = Fn7986(m, g, cs)
	a = m.M
	if aa == 0 {
		ay = X
		az = g
		goto j
	}
	cB = 0
	f9 = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[73])))
	gb = m.Env.PyDict_SetItem(m, ga, cs, aa)
	a = m.M
	if !(cB <= gb) {
		h = X
		v = g
		i = aa
		j = cB
		k = 0
		goto g
	}
	cC = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cC {
		goto J
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cD
	if cD != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
J:
	cE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cE {
		goto K
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cF
	if cF != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
K:
	cG = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = gc
	cH = 1
	gd = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[96])))
	J = Fn7985(m, gd, b+32, cH)
	a = m.M
	if J == 0 {
		d = cH
		c = 6
		goto a
	}
	cI = 6
	ge = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[95])))
	ab = Fn7986(m, J, cJ)
	a = m.M
	if ab == 0 {
		ay = cI
		az = J
		goto j
	}
	cK = 0
	gf = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[73])))
	gh = m.Env.PyDict_SetItem(m, gg, cJ, ab)
	a = m.M
	if !(cK <= gh) {
		h = cI
		v = J
		i = ab
		j = cK
		k = 0
		goto g
	}
	cL = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cL {
		goto L
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cM
	if cM != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
L:
	cN = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cN {
		goto M
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cO
	if cO != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
M:
	cP = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = gi
	ac = 1
	gj = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[98])))
	K = Fn7985(m, gj, b+32, ac)
	a = m.M
	if K == 0 {
		d = ac
		c = 7
		goto a
	}
	cQ = 7
	gk = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[97])))
	ad = Fn7986(m, K, cR)
	a = m.M
	if ad == 0 {
		ay = cQ
		az = K
		goto j
	}
	cS = 0
	gl = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[73])))
	gn = m.Env.PyDict_SetItem(m, gm, cR, ad)
	a = m.M
	if !(cS <= gn) {
		h = cQ
		v = K
		i = ad
		j = cS
		k = 0
		goto g
	}
	cT = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cT {
		goto N
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cU
	if cU != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
N:
	cV = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cV {
		goto O
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cW
	if cW != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
O:
	gp = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[92])))
	z = Fn7987(m, gq)
	a = m.M
	if z == 0 {
		d = ac
		c = 9
		goto a
	}
	bi = 9
	gr = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[87])))
	L = Fn7987(m, gs)
	a = m.M
	if L == 0 {
		cX = 0
		l = bi
		n = 0
		o = cX
		w = z
		p = cX
		goto f
	}
	gt = m.G1
	gu = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[91])))
	ae = Fn7987(m, gu)
	a = m.M
	if ae != 0 {
		goto aS
	}
	c0 = 0
aT:
	l = bi
	n = L
	o = c0
	w = z
	p = 0
	goto f
aU:
	c1 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < c1 {
		goto P
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = c2
	if c2 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
P:
	c3 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < c3 {
		goto Q
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = c4
	if c4 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
Q:
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ag
	c5 = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = gw
	N = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[85])))
	if N == bj {
		de = z
		df = ag
		goto aV
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < c6 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = c6 + 1
aW:
	ah = m.Env.PyObject_Vectorcall(m, z, b+36, int32(-2147483647), N)
	a = m.M
	c7 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < c7 {
		goto R
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = c8
	if c8 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
R:
	c9 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < c9 {
		goto S
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = da
	if da != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
S:
	db = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < db {
		goto T
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dc
	if dc != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
T:
	if ah != 0 {
		goto aX
	}
	dd = 0
	de = dd
	df = dd
aV:
	aA = 9
	aB = bj
	aC = de
	aD = df
	goto l
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ae
	gv = m.G62
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = gv
	af = m.Env.PyTuple_FromArray(m, b+32, int32(2))
	a = m.M
	if af == 0 {
		l = bi
		n = L
		o = 0
		w = z
		p = ae
		goto f
	}
	cY = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cY {
		goto U
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cZ
	if cZ != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
U:
	ag = Fn7988(m, L, af)
	a = m.M
	if ag != 0 {
		goto aU
	}
	c0 = af
	goto aT
aX:
	aT = 0
	dg = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[73])))
	gy = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[99])))
	gz = m.Env.PyDict_SetItem(m, gx, gy, ah)
	a = m.M
	if !(aT <= gz) {
		r = 9
		s = ah
		t = aT
		u = 0
		goto c
	}
	dh = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dh {
		goto V
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = di
	if di != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
V:
	gA = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[86])))
	O = Fn7987(m, gB)
	a = m.M
	if O == 0 {
		d = ac
		c = 10
		goto a
	}
	dj = 10
	gC = m.G1
	gD = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[94])))
	ai = Fn7987(m, gD)
	a = m.M
	if ai == 0 {
		ec = dj
		ed = O
		ee = aT
		goto C
	}
	gE = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[100])))
	aj = Fn7989(m, O, gF, ai)
	a = m.M
	if aj == 0 {
		r = dj
		s = O
		t = aT
		u = ai
		goto c
	}
	dk = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dk {
		goto W
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dl
	if dl != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
W:
	dm = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dm {
		goto X
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dn
	if dn != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
X:
	do = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[73])))
	gH = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[100])))
	gI = m.Env.PyDict_SetItem(m, gG, gH, aj)
	a = m.M
	if !(0 <= gI) {
		x = 10
		y = aj
		goto h
	}
	dp = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dp {
		goto Y
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dq
	if dq != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
Y:
	gJ = m.G1
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[95])))
	ak = Fn7987(m, gK)
	a = m.M
	if ak == 0 {
		d = ac
		c = 11
		goto a
	}
	gL = m.G8
	B = Fn7988(m, gL, ak)
	a = m.M
	if B == 0 {
		x = 11
		y = ak
		goto h
	}
	dr = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dr {
		goto Z
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = ds
	if ds != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
Z:
	dt = 0
	du = 11
	gM = m.G1
	gN = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[89])))
	al = Fn7987(m, gN)
	a = m.M
	if al == 0 {
		dv = 0
		l = du
		n = dv
		o = dv
		w = B
		p = dt
		goto f
	}
	gO = m.G8
	am = Fn7988(m, gO, al)
	a = m.M
	if am == 0 {
		l = du
		n = 0
		o = al
		w = B
		p = dt
		goto f
	}
	dw = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dw {
		goto aa
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dx
	if dx != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aa:
	an = Fn7990(m, B, am)
	a = m.M
	if an == 0 {
		r = 11
		s = am
		t = 0
		u = B
		goto c
	}
	dy = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dy {
		goto ab
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dz
	if dz != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ab:
	dA = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dA {
		goto ac
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dB
	if dB != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
ac:
	gP = m.G33
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = gP
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = an
	ao = m.Env.PyTuple_FromArray(m, b+32, int32(2))
	a = m.M
	if ao == 0 {
		x = 11
		y = an
		goto h
	}
	dC = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dC {
		goto ad
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dD
	if dD != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
ad:
	gQ = m.G9
	ap = Fn7988(m, gQ, ao)
	a = m.M
	if ap == 0 {
		dE = 0
		r = 11
		s = ao
		t = dE
		u = dE
		goto c
	}
	dF = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dF {
		goto ae
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dG
	if dG != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
ae:
	dH = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[73])))
	gS = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[101])))
	gT = m.Env.PyDict_SetItem(m, gR, gS, ap)
	a = m.M
	if !(0 <= gT) {
		x = 11
		y = ap
		goto h
	}
	dI = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dI {
		goto af
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dJ
	if dJ != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
af:
	gU = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[87])))
	C = Fn7987(m, gV)
	a = m.M
	if C == 0 {
		d = ac
		c = 12
		goto a
	}
	gW = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[91])))
	aq = Fn7987(m, gX)
	a = m.M
	if aq == 0 {
		x = 12
		y = C
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aq
	gY = m.G62
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = gY
	ar = m.Env.PyTuple_FromArray(m, b+32, int32(2))
	a = m.M
	if ar == 0 {
		r = 12
		s = aq
		t = C
		u = 0
		goto c
	}
	dK = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dK {
		goto ag
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dL
	if dL != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
ag:
	as = Fn7988(m, C, ar)
	a = m.M
	if as == 0 {
		d8 = C
		d9 = ar
		goto ah
	}
	dM = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dM {
		goto ai
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dN
	if dN != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ai:
	dO = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dO {
		goto aj
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dP
	if dP != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aj:
	gZ = m.G5
	D = Fn7990(m, as, gZ)
	a = m.M
	if D == 0 {
		d6 = as
		goto ak
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dQ {
		goto al
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dR
	if dR != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
al:
	g0 = m.G1
	hI = *(*int64)(unsafe.Add(a, uint32(g0)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = hI
	at = m.Env.PyTuple_FromArray(m, b+32, int32(2))
	a = m.M
	if at != 0 {
		goto aY
	}
	bk = 0
	l = 12
	n = bk
	o = bk
	w = D
	p = bk
	goto f
ah:
	ea = 0
	l = 12
	n = ea
	o = d8
	w = d9
	p = ea
	goto f
ak:
	d7 = 0
	r = 12
	s = d6
	t = d7
	u = d7
	goto c
aY:
	g1 = m.G13
	au = Fn7988(m, g1, at)
	a = m.M
	if au == 0 {
		r = 12
		s = at
		t = 0
		u = D
		goto c
	}
	dS = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dS {
		goto am
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dT
	if dT != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
am:
	g2 = m.G33
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g2
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D
	av = m.Env.PyTuple_FromArray(m, b+32, int32(3))
	a = m.M
	if av == 0 {
		d8 = au
		d9 = D
		goto ah
	}
	dU = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dU {
		goto an
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dV
	if dV != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
an:
	dW = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dW {
		goto ao
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dX
	if dX != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
ao:
	g3 = m.G13
	aw = Fn7988(m, g3, av)
	a = m.M
	if aw == 0 {
		d6 = av
		goto ak
	}
	dY = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dY {
		goto ap
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dZ
	if dZ != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
ap:
	d0 = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[73])))
	g5 = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[103])))
	g6 = m.Env.PyDict_SetItem(m, g4, g5, aw)
	a = m.M
	if !(0 <= g6) {
		x = 12
		y = aw
		goto h
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < d1 {
		goto aq
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = d2
	if d2 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aq:
	ax = m.Env.PyDict_New(m)
	a = m.M
	if ax == 0 {
		goto i
	}
	d3 = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[73])))
	g8 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[104])))
	g9 = m.Env.PyDict_SetItem(m, g7, g8, ax)
	a = m.M
	if !(0 <= g9) {
		x = 1
		y = ax
		goto h
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < d4 {
		goto e
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = d5
	if d5 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	goto e
aP:
	l = aA
	n = 0
	o = aB
	w = aC
	p = aD
	goto f
k:
	A = *(*int32)(unsafe.Add(a, uint32(aK)+88))
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(aK)+88)) = bs
	if A == bs {
		goto aZ
	}
	P = *(*int32)(unsafe.Add(a, uint32(A)+4))
	ew = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ew {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ew + 1
a0:
	q = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if q == 0 {
		goto ar
	}
	ex = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ex {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ex + 1
ar:
	ey = m.G1
	bt = m.Env.PyCode_NewEmpty(m, ey+2084, ey+25660, c)
	a = m.M
	if bt != 0 {
		goto a1
	}
	ez = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ez {
		goto as
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = eA
	if eA != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
as:
	eB = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eB {
		goto at
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eC
	if eC != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
at:
	if q == 0 {
		goto d
	}
	eD = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eD {
		goto d
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eE
	if eE == 0 {
		fc = q
		goto aF
	}
	goto d
v:
	hl = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	es = 0
	et = hl
	goto aD
az:
	hh = m.Env.PyErr_Occurred(m)
	a = m.M
	if hh != 0 {
		goto e
	}
	hi = m.G1
	hj = m.G3
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	m.Env.PyErr_SetString(m, hk, hi+25660)
	a = m.M
	goto e
p:
	aX = *(*int32)(unsafe.Add(a, uint32(aK)+88))
	*(*int32)(unsafe.Add(a, uint32(aK)+88)) = A
	if aX == 0 {
		goto q
	}
	eI = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < eI {
		goto q
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = eJ
	if eJ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
q:
	if aH == 0 {
		goto r
	}
	eK = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eK {
		goto r
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = eL
	if eL != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
r:
	if aG == 0 {
		goto s
	}
	eM = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < eM {
		goto s
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = eN
	if eN != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
s:
	hp = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[74])))
	if Q != 0 {
		goto a2
	}
	aY = m.Env.PyMem_Malloc(m, int32(512))
	a = m.M
	if aY == 0 {
		f = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(aY))) = e
	eO = m.G1
	*(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[74]))) = aY
	*(*int64)(unsafe.Add(a, uint32(eO)+uint32(_consts[75]))) = 274877906945
	eP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eP {
		f = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = eP + 1
	f = e
	goto b
aZ:
	eF = 0
	eG = m.G1
	eH = m.Env.PyCode_NewEmpty(m, eG+2084, eG+25660, c)
	a = m.M
	if eH == eF {
		goto d
	}
	aG = eF
	e = eH
	aH = bs
	goto p
a1:
	hn = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if hn == q {
		aG = q
		e = bt
		aH = P
		goto p
	}
	ho = m.Env.PyException_SetTraceback(m, A, q)
	a = m.M
	aG = q
	e = bt
	aH = P
	goto p
a2:
	hq = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[75])))
	if F < 1 {
		goto au
	}
	eQ = F + -1
	hr = *(*int32)(unsafe.Add(a, uint32(Q+eQ<<3)+4))
	if hr < c {
		R = F
		goto t
	}
	if F == 1 {
		goto au
	}
	aZ = 0
	bu = eQ
a3:
	aN = int32(uint32(bu-aZ)>>1) + aZ
	bv = *(*int32)(unsafe.Add(a, uint32(Q+aN<<3)+4))
	if c < bv {
		bw = aZ
		bx = aN
		goto a4
	}
	if c <= bv {
		aO = aN
		goto a5
	}
	bw = aN + 1
	bx = bu
a4:
	if bw < bx {
		aZ = bw
		bu = bx
		goto a3
	}
	eR = aN
	eS = bv
a6:
	aO = eR + base.B2i32(eS < c)
a5:
	if F <= aO {
		R = aO
		goto t
	}
	by = Q + aO<<3
	ht = *(*int32)(unsafe.Add(a, uint32(by)+4))
	if ht != c {
		R = aO
		goto t
	}
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(by))) = e
	eT = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eT {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = eT + 1
a7:
	eU = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < eU {
		f = e
		goto b
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = eV
	if eV != 0 {
		f = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
	f = e
	goto b
t:
	hu = m.G1
	hv = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[105])))
	if F != hv {
		G = F
		a0 = Q
		goto a8
	}
	eW = F + 64
	bA = m.Env.PyMem_Realloc(m, Q, eW<<3)
	a = m.M
	if bA == 0 {
		f = e
		goto b
	}
	bB = m.G1
	*(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[105]))) = eW
	*(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[74]))) = bA
	hw = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[75])))
	G = hw
	a0 = bA
a8:
	if G <= R {
		e4 = G
		goto a9
	}
	bC = (G - R) & 3
	if bC == 0 {
		bD = G
		goto ba
	}
	a1 = G<<3 + a0 + -8
	eX = bC
bb:
	hJ = *(*int64)(unsafe.Add(a, uint32(a1)))
	*(*int64)(unsafe.Add(a, uint32(a1+8))) = hJ
	eY = eX + -1
	if eY != 0 {
		a1 = a1 + -8
		eX = eY
		goto bb
	}
	bD = G - bC
ba:
	if 4294967292 < uint32(R-G) {
		goto bc
	}
	S = bD<<3 + a0 + -32
	eZ = bD
bd:
	e0 = S + 24
	hK = *(*int64)(unsafe.Add(a, uint32(e0)))
	*(*int64)(unsafe.Add(a, uint32(S+32))) = hK
	e1 = S + 16
	hL = *(*int64)(unsafe.Add(a, uint32(e1)))
	e2 = S + 8
	hM = *(*int64)(unsafe.Add(a, uint32(e2)))
	*(*int64)(unsafe.Add(a, uint32(e1))) = hM
	*(*int64)(unsafe.Add(a, uint32(e0))) = hL
	hN = *(*int64)(unsafe.Add(a, uint32(S)))
	*(*int64)(unsafe.Add(a, uint32(e2))) = hN
	e3 = eZ + -4
	if R < e3 {
		S = S + -32
		eZ = e3
		goto bd
	}
bc:
	hx = m.G1
	hy = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[75])))
	e4 = hy
a9:
	hz = m.G1
	*(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[75]))) = e4 + 1
	e5 = a0 + R<<3
	*(*int32)(unsafe.Add(a, uint32(e5))) = e
	*(*int32)(unsafe.Add(a, uint32(e5)+4)) = c
	e6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < e6 {
		f = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = e6 + 1
	f = e
	goto b
au:
	hs = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	eR = 0
	eS = hs
	goto a6
aG:
	ff = 0
	goto aH
}
func Fn8366(m *base.Module, l0 int32) int32 {
	a := m.M
	var d5, e, d6, a3, d7, d8, d9, a4, a5, al, aC, a6, a7, a8, a9, ba int32
	var bb, aD, ea, eb, ec, ed, aE, bc, aF, bd, ee, be, aG, ef, bf, eg int32
	var bg, bh, bi, bj, bk, bl, bm, aH, h, Z, bn, bo, aI, eh, ei, J int32
	var am, r, ej, ek, bp, bq, el, br, bs, aJ, aa, em, en, aK, an, aL int32
	var aM, ao, ap, aN, aq, aO, aP, eo, ep, bt, bu, ar, eq, as, bv, bw int32
	var er, bx, by, es, i, bz, et, bA, eu, bB, ev, bC, ew, bD, ex, bE int32
	var ey, bF, ez, bG, eA, bH, bI, bJ, aQ, aR, eB, eC, eD, bK, j, eE int32
	var bL, eF, bM, K, eG, bN, eH, bO, eI, bP, eJ, bQ, eK, bR, eL, bS int32
	var eM, ab, ac, bT, bU, bV, bW, bX, eN, bY, eO, eP, eQ, bZ, ad, b0 int32
	var b1, b2, b3, eR, eS, b4, eT, eU, aS, eV, b5, eW, eX, eY, aT, eZ int32
	var e0, e1, e2, aU, e3, e4, b6, e5, e6, k, aV, e7, e8, e9, d, fa int32
	var fb, fc, L, b7, fd, fe, ff, b8, b9, fg, fh, N, ca, fi, fj, fk int32
	var cb, cc, fl, fm, O, cd, fn, fo, fp, ce, cf, fq, fr, P, cg, fs int32
	var ft, fu, ch, ci, fv, fw, Q, cj, fx, fy, fz, ck, cl, aW, fA, R int32
	var cm, fB, fC, fD, cn, co, at, cp, fE, fF, s, fG, cq, fH, fI, fJ int32
	var cr, cs, fK, fL, l, fM, ct, fN, cu, fO, fP, t, cv, cw, cx, fQ int32
	var cy, fR, u, cz, S, cA, cB, cC, cD, ae, fS, fT, fU, fV, T, fW int32
	var U, cE, cF, cG, cH, cI, fX, fY, fZ, cJ, cK, af, f0, f1, f2, f3 int32
	var v, f4, cL, f5, f6, f7, cM, cN, ag, f8, f9, ga, gb, w, gc, cO int32
	var gd, ge, gf, cP, cQ, ah, gg, gh, gi, gj, x, gk, cR, gl, gm, gn int32
	var cS, cT, ai, gp, gq, gr, gs, y, gt, cU, gu, gv, gw, cV, cW, gx int32
	var gy, n, gz, cX, gA, cY, gB, gC, V, cZ, c0, gD, gE, o, c1, c2 int32
	var gF, c3, gG, c4, gH, gI, z, c5, c6, c7, gJ, gK, gL, c8, c9, gM int32
	var gN, p, gO, da, gP, db, gQ, gR, A, dc, dd, de, df, gS, B, dg int32
	var C, dh, di, dj, dk, dl, dm, gT, gU, q, gV, dn, gW, do, gX, gY int32
	var W, dp, dq, X, dr, ds, dt, du, dv, gZ, g0, g1, dw, dx, aj, g2 int32
	var g3, g4, g5, D, g6, dy, g7, g8, g9, dz, dA, ak, ha, hb, hc, hd int32
	var E, he, dB, hf, hg, hh, dC, dD, Y, dE, hi, hj, hk, dF, dG, au int32
	var av, dH, dI, F, G, dJ, dK, dL, dM, aw, ax, ay, dN, dO, H, I int32
	var dP, dQ, az, aA, dR, dS, f, g, dT, dU, dV, aX, aY, dW, dX, hl int32
	var hm, hn, aZ, a0, dY, dZ, b, c, ho, d0, hp, hq, a1, d1, aB, hr int32
	var d2, d3, hs, ht, hu, hv, hw, hx, d4, a2 int32
	var hy, hz int64
	_, _, _, _, _, _, _, _, _ = ee, fG, fW, f4, gc, gk, gt, g6, he
	d5 = m.G0
	e = d5 - 256
	m.G0 = e
	d6 = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[106])))
	if a3 == 0 {
		goto X
	}
	if a3 != l0 {
		goto Y
	}
	a2 = 0
i:
	m.G0 = e + 256
	return a2
X:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < a4 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = a4 + 1
Z:
	a5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[106]))) = l0
	al = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[107]))) = al
	aC = 0
	if al != 0 {
		goto aa
	}
	b = aC
	c = 1
a:
	ho = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[106])))
	if d0 == 0 {
		goto ab
	}
	hp = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[107])))
	if b^1|base.B2i32(hq == 0) != 0 {
		aB = d0
		goto ac
	}
	a1 = m.G1
	Fn8377(m, a1+57229, c, a1+2696)
	a = m.M
	d1 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[106])))
	if d1 == 0 {
		goto e
	}
	aB = d1
ac:
	hr = m.G1
	*(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[106]))) = 0
	d2 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < d2 {
		goto e
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = d3
	if d3 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
e:
	hw = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[106])))
	if hx != 0 {
		goto ad
	}
	d4 = -1
ae:
	a2 = d4
	goto i
Y:
	d7 = m.G1
	d8 = m.G6
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	m.Env.PyErr_SetString(m, d9, d7+104133)
	a = m.M
	a2 = -1
	goto i
aa:
	a6 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < a6 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = a6 + 1
af:
	a7 = m.G1
	a8 = m.Env.PyImport_AddModuleRef(m, a7+20925)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[108]))) = a8
	if a8 == 0 {
		b = aC
		c = 1
		goto a
	}
	a9 = m.G1
	ba = m.Env.PyImport_AddModuleRef(m, a9+68172)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[109]))) = ba
	if ba == 0 {
		b = aC
		c = 1
		goto a
	}
	bb = 0
	aD = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[106])))
	eb = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[108])))
	ec = m.Env.PyObject_SetAttrString(m, ea, aD+87779, eb)
	a = m.M
	if !(bb <= ec) {
		b = bb
		c = 1
		goto a
	}
	ed = m.G7
	aE = *(*int32)(unsafe.Add(a, uint32(ed)))
	if aE&-65536 == 51314688 {
		goto ag
	}
	bc = 16
	*(*int32)(unsafe.Add(a, uint32(e+32))) = int32(uint32(aE) >> 24)
	*(*int32)(unsafe.Add(a, uint32(e+36))) = int32(uint32(aE)>>(uint(bc)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 64424509443
	aF = m.G1
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aF + 57234
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = aF + 57446
	bd = e + 48
	ee = m.Env.PyOS_snprintf(m, bd, int32(200), aF+78798, e+bc)
	a = m.M
	be = 1
	aG = 0
	ef = m.Env.PyErr_WarnEx(m, aG, bd, be)
	a = m.M
	if ef < aG {
		b = aG
		c = be
		goto a
	}
ag:
	bf = 0
	eg = m.G1
	bg = m.Env.PyTuple_New(m, bf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[110]))) = bg
	if bg == 0 {
		b = bf
		c = 1
		goto a
	}
	bh = 0
	bi = m.G1
	bj = m.Env.PyBytes_FromStringAndSize(m, bi+106588, bh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[111]))) = bj
	if bj == 0 {
		b = bh
		c = 1
		goto a
	}
	bk = 0
	bl = m.G1
	bm = m.Env.PyUnicode_FromStringAndSize(m, bl+106588, bk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[112]))) = bm
	if bm == 0 {
		b = bk
		c = 1
		goto a
	}
	aH = 0
	h = m.Env.PyBytes_FromStringAndSize(m, aH, int32(1863))
	a = m.M
	if h == aH {
		b = aH
		c = 1
		goto a
	}
	Z = h + 16
	bn = 0
	bo = bn
	aI = bn
ah:
	eh = m.G1
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(eh+456464+aI))))
	J = bo
	am = ei | 65280
	r = aI + 1
ai:
	if am&1 == 0 {
		goto aj
	}
	ej = m.G1
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(ej+456464+r))))
	*(*uint8)(unsafe.Add(a, uint32(Z+J))) = uint8(ek)
	bp = 1
	ao = J + bp
	ap = r + bp
ak:
	if 1863 <= uint32(ao) {
		goto al
	}
	if am&512 == 0 {
		bo = ao
		aI = ap
		goto ah
	}
	J = ao
	am = int32(uint32(am) >> 1)
	r = ap
	goto ai
al:
	if ap != 1487 {
		goto am
	}
	aN = 0
	aq = aN
	aO = aN
	aP = aN
an:
	eo = m.G1
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(eo+456048+aq))))
	bt = ep & 31
	bu = 0
	ar = m.Env.PyUnicode_DecodeUTF8(m, Z+aO, bt, bu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = ar
	if ar == bu {
		as = ar
		goto j
	}
	if uint32(aP) < 28 {
		as = ar
		goto j
	}
	m.Env.PyUnicode_InternInPlace(m, e+48)
	a = m.M
	eq = *(*int32)(unsafe.Add(a, uint32(e)+48))
	as = eq
j:
	if as != 0 {
		goto ao
	}
	bv = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bv {
		goto k
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bw
	if bw != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	b = 0
	c = 1
	goto a
aj:
	bq = r + 2
	el = m.G1
	br = el + 456464 + r
	bs = int32(*(*int8)(unsafe.Add(a, uint32(br))))
	aJ = bs & 255
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(br+1))))
	if bs <= -1 {
		goto ap
	}
	aK = bq
	an = aa
	aL = aJ
l:
	aM = an + 3
	if aM == 0 {
		goto aq
	}
	base.MemoryCopy(m, Z+J, Z+(J-(aL+an))+-3, aM)
aq:
	ao = aM + J
	ap = aK
	goto ak
ap:
	if !(base.I32_extend8_s(aa) < 0) {
		aK = bq
		an = aa & 31
		aL = aa<<2&384 + aJ
		goto l
	}
	em = m.G1
	en = int32(*(*uint8)(unsafe.Add(a, uint32(em+456464+r+2))))
	aK = r + 3
	an = en
	aL = aa<<7&16256 + aJ
	goto l
am:
	hl = m.G1
	hm = m.G6
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	m.Env.PyErr_SetString(m, hn, hl+77302)
	a = m.M
	aZ = 0
	a0 = 1
	dY = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dY {
		b = aZ
		c = a0
		goto a
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dZ
	if dZ != 0 {
		b = aZ
		c = a0
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	b = aZ
	c = a0
	goto a
ar:
	es = m.G1
	i = Z + bx
	bz = m.Env.PyBytes_FromStringAndSize(m, i, int32(156))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[113]))) = bz
	if bz == 0 {
		goto d
	}
	et = m.G1
	bA = m.Env.PyBytes_FromStringAndSize(m, i+156, int32(654))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[114]))) = bA
	if bA == 0 {
		goto d
	}
	eu = m.G1
	bB = m.Env.PyBytes_FromStringAndSize(m, i+810, int32(66))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[115]))) = bB
	if bB == 0 {
		goto d
	}
	ev = m.G1
	bC = m.Env.PyBytes_FromStringAndSize(m, i+876, int32(100))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[116]))) = bC
	if bC == 0 {
		goto d
	}
	ew = m.G1
	bD = m.Env.PyBytes_FromStringAndSize(m, i+976, int32(104))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[117]))) = bD
	if bD == 0 {
		goto d
	}
	ex = m.G1
	bE = m.Env.PyBytes_FromStringAndSize(m, i+1080, int32(31))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[118]))) = bE
	if bE == 0 {
		goto d
	}
	ey = m.G1
	bF = m.Env.PyBytes_FromStringAndSize(m, i+1111, int32(27))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[119]))) = bF
	if bF == 0 {
		goto d
	}
	ez = m.G1
	bG = m.Env.PyBytes_FromStringAndSize(m, i+1138, int32(41))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[120]))) = bG
	if bG == 0 {
		goto d
	}
	eA = m.G1
	bH = m.Env.PyBytes_FromStringAndSize(m, i+1179, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[121]))) = bH
	if bH == 0 {
		goto d
	}
	bI = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bI {
		goto m
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bJ
	if bJ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	aQ = 152
as:
	aR = 1
	eB = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(eB+977044+aQ)))
	eD = m.Env.PyObject_Hash(m, eC)
	a = m.M
	if eD == -1 {
		goto at
	}
	bK = aQ + 4
	if bK == 600 {
		goto au
	}
	aQ = bK
	goto as
ao:
	er = m.G1
	*(*int32)(unsafe.Add(a, uint32(er+977044+aq+152))) = as
	bx = aO + bt
	by = aP + 1
	if by != 103 {
		aq = aq + 4
		aO = bx
		aP = by
		goto an
	}
	goto ar
d:
	aX = 0
	aY = 1
	dW = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dW {
		b = aX
		c = aY
		goto a
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dX
	if dX != 0 {
		b = aX
		c = aY
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	b = aX
	c = aY
	goto a
au:
	j = 0
	eE = m.G1
	bL = m.Env.PyLong_FromLong(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[122]))) = bL
	if bL == j {
		b = j
		c = aR
		goto a
	}
	eF = m.G1
	bM = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[123]))) = bM
	if bM == 0 {
		b = j
		c = aR
		goto a
	}
	K = 1
	eG = m.G1
	bN = m.Env.PyLong_FromLong(m, K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[124]))) = bN
	if bN == 0 {
		b = j
		c = K
		goto a
	}
	eH = m.G1
	bO = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[125]))) = bO
	if bO == 0 {
		b = j
		c = K
		goto a
	}
	eI = m.G1
	bP = m.Env.PyLong_FromLong(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[126]))) = bP
	if bP == 0 {
		b = j
		c = K
		goto a
	}
	eJ = m.G1
	bQ = m.Env.PyLong_FromLong(m, int32(512))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[127]))) = bQ
	if bQ == 0 {
		b = j
		c = K
		goto a
	}
	eK = m.G1
	bR = m.Env.PyLong_FromLong(m, int32(32768))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[128]))) = bR
	if bR == 0 {
		b = j
		c = K
		goto a
	}
	eL = m.Env.PyErr_Occurred(m)
	a = m.M
	if eL != 0 {
		goto c
	}
	bS = m.Env.PyEval_GetBuiltins(m)
	a = m.M
	if bS == 0 {
		goto g
	}
	eM = m.G1
	ab = m.Env.PyUnicode_FromStringAndSize(m, eM+94580, int32(9))
	a = m.M
	if ab == 0 {
		goto g
	}
	ac = m.Env.PyObject_GetItem(m, bS, ab)
	a = m.M
	bT = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bT {
		goto n
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bU
	if bU != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
n:
	if ac == 0 {
		goto g
	}
	bV = m.Env.PyObject_IsTrue(m, ac)
	a = m.M
	bW = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bW {
		goto o
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bX
	if bX != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
o:
	if bV == -1 {
		goto g
	}
	eN = m.G1
	*(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[129]))) = bV
av:
	eQ = m.G8
	*(*int32)(unsafe.Add(a, uint32(e))) = eQ
	bZ = 1
	ad = m.Env.PyTuple_Pack(m, bZ, e)
	a = m.M
	if ad == 0 {
		goto aw
	}
	b0 = m.G1
	b1 = Fn8367(m, 0, b0+840352, ad)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[130]))) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < b2 {
		b4 = b1
		goto ax
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = b3
	if b3 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ay:
	eR = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[130])))
	b4 = eS
ax:
	if b4 != 0 {
		goto p
	}
aw:
	eT = m.Env.PyErr_Occurred(m)
	a = m.M
	if eT == 0 {
		goto p
	}
	b = 1
	c = bZ
	goto a
at:
	b = 0
	c = aR
	goto a
c:
	dV = 1
	b = dV
	c = dV
	goto a
g:
	bY = 1
	eO = m.G1
	*(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[129]))) = bY
	eP = m.Env.PyErr_Occurred(m)
	a = m.M
	if eP == 0 {
		goto av
	}
	b = 1
	c = bY
	goto a
p:
	eU = m.Env.PyErr_Occurred(m)
	a = m.M
	if eU != 0 {
		goto c
	}
	aS = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[130])))
	b5 = Fn8367(m, eV, aS+840440, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[131]))) = b5
	if b5 != 0 {
		goto az
	}
	eW = m.Env.PyErr_Occurred(m)
	a = m.M
	if eW != 0 {
		goto c
	}
az:
	eX = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[132])))
	if eY == 0 {
		goto aA
	}
	aT = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[106])))
	e0 = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[133])))
	e1 = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[134])))
	e2 = m.Env.PyObject_SetAttr(m, eZ, e0, e1)
	a = m.M
	if e2 < 0 {
		goto c
	}
aA:
	aU = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if aU == 0 {
		goto c
	}
	e3 = m.G1
	e4 = m.Env.PyDict_GetItemString(m, aU, e3+57234)
	a = m.M
	if e4 != 0 {
		goto aB
	}
	b6 = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[106])))
	e6 = m.Env.PyDict_SetItemString(m, aU, b6+57234, e5)
	a = m.M
	if e6 < 0 {
		goto c
	}
aB:
	k = m.G1
	aV = m.G9
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[135]))) = aV
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[136]))) = aV
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[137]))) = aV
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[138]))) = k + 977604
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[139]))) = k + 977528
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[140]))) = k + 977456
	e7 = Fn8368(m)
	a = m.M
	if e7 < 0 {
		goto c
	}
	e8 = Fn8369(m)
	a = m.M
	if e8 < 0 {
		goto c
	}
	e9 = Fn8370(m)
	a = m.M
	if e9 < 0 {
		goto c
	}
	d = 1
	fa = Fn8371(m)
	a = m.M
	if !(0 <= fa) {
		b = d
		c = 1
		goto a
	}
	fb = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[141])))
	L = Fn8372(m, fc)
	a = m.M
	if L == 0 {
		b = d
		c = 13
		goto a
	}
	b7 = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[107])))
	fe = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[141])))
	ff = m.Env.PyDict_SetItem(m, fd, fe, L)
	a = m.M
	if 0 <= ff {
		goto aC
	}
	f = 13
	g = L
b:
	dT = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dT {
		b = d
		c = f
		goto a
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dU
	if dU != 0 {
		b = d
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	b = d
	c = f
	goto a
aC:
	b8 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < b8 {
		goto q
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = b9
	if b9 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
q:
	fg = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[142])))
	N = Fn8372(m, fh)
	a = m.M
	if N == 0 {
		b = d
		c = 14
		goto a
	}
	ca = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[107])))
	fj = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[142])))
	fk = m.Env.PyDict_SetItem(m, fi, fj, N)
	a = m.M
	if !(0 <= fk) {
		f = 14
		g = N
		goto b
	}
	cb = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cb {
		goto r
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cc
	if cc != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
r:
	fl = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[143])))
	O = Fn8372(m, fm)
	a = m.M
	if O == 0 {
		b = d
		c = 15
		goto a
	}
	cd = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[107])))
	fo = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[143])))
	fp = m.Env.PyDict_SetItem(m, fn, fo, O)
	a = m.M
	if !(0 <= fp) {
		f = 15
		g = O
		goto b
	}
	ce = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ce {
		goto s
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cf
	if cf != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
s:
	fq = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[144])))
	P = Fn8372(m, fr)
	a = m.M
	if P == 0 {
		b = d
		c = 16
		goto a
	}
	cg = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[107])))
	ft = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[144])))
	fu = m.Env.PyDict_SetItem(m, fs, ft, P)
	a = m.M
	if !(0 <= fu) {
		f = 16
		g = P
		goto b
	}
	ch = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ch {
		goto t
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ci
	if ci != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
t:
	fv = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[145])))
	Q = Fn8372(m, fw)
	a = m.M
	if Q == 0 {
		b = d
		c = 17
		goto a
	}
	cj = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[107])))
	fy = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[145])))
	fz = m.Env.PyDict_SetItem(m, fx, fy, Q)
	a = m.M
	if !(0 <= fz) {
		f = 17
		g = Q
		goto b
	}
	ck = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ck {
		goto u
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cl
	if cl != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
u:
	aW = m.G1
	hy = *(*int64)(unsafe.Add(a, uint32(aW)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(aW)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = hz
	fA = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = fA
	R = Fn8373(m, e+48)
	a = m.M
	if R == 0 {
		b = d
		c = 19
		goto a
	}
	cm = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[107])))
	fC = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[149])))
	fD = m.Env.PyDict_SetItem(m, fB, fC, R)
	a = m.M
	if !(0 <= fD) {
		f = 19
		g = R
		goto b
	}
	cn = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cn {
		goto v
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = co
	if co != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
v:
	at = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[147])))
	fE = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[107])))
	fF = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[150])))
	s = Fn8374(m, at+840224, cp, cp, fE, fF)
	a = m.M
	if s == 0 {
		b = d
		c = 22
		goto a
	}
	fG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, s)
	a = m.M
	cq = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[107])))
	fI = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[147])))
	fJ = m.Env.PyDict_SetItem(m, fH, fI, s)
	a = m.M
	if !(0 <= fJ) {
		f = 22
		g = s
		goto b
	}
	cr = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cr {
		goto w
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cs
	if cs != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
w:
	fK = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[141])))
	l = Fn8375(m, fL)
	a = m.M
	if l == 0 {
		b = d
		c = 42
		goto a
	}
	fM = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[151])))
	fN = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(fN)+72))
	if cu == 0 {
		goto aD
	}
	fO = m.T0[cu].(func(*base.Module, int32, int32) int32)(m, l, ct)
	a = m.M
	t = fO
aE:
	if t != 0 {
		goto aF
	}
	az = 42
	aA = l
aG:
	dR = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dR {
		b = d
		c = az
		goto a
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dS
	if dS != 0 {
		b = d
		c = az
		goto a
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	b = d
	c = az
	goto a
aD:
	fP = m.Env.PyObject_GetAttr(m, l, ct)
	a = m.M
	t = fP
	goto aE
aF:
	cv = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cv {
		goto x
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cw
	if cw != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
x:
	cx = 0
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = cx
	fQ = m.G26
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = fQ
	cy = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = fR
	u = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[152])))
	if u == cx {
		goto aH
	}
	cz = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cz {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = cz + 1
aI:
	S = m.Env.PyObject_Vectorcall(m, t, e+52, int32(-2147483648), u)
	a = m.M
	cA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cA {
		goto y
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cB
	if cB != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
y:
	cC = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cC {
		goto z
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cD
	if cD != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
z:
	if S != 0 {
		goto aJ
	}
	b = d
	c = 42
	goto a
h:
	if I == 0 {
		b = d
		c = H
		goto a
	}
	dP = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dP {
		b = d
		c = H
		goto a
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dQ
	if dQ != 0 {
		b = d
		c = H
		goto a
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	b = d
	c = H
	goto a
A:
	dN = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dN {
		H = aw
		I = ax
		goto h
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dO
	if dO != 0 {
		H = aw
		I = ax
		goto h
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	H = aw
	I = ax
	goto h
B:
	aw = dL
	ax = 0
	ay = dM
	goto A
f:
	dJ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dJ {
		b = d
		c = F
		goto a
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dK
	if dK != 0 {
		b = d
		c = F
		goto a
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	b = d
	c = F
	goto a
C:
	dH = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dH {
		b = d
		c = au
		goto a
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dI
	if dI != 0 {
		b = d
		c = au
		goto a
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	b = d
	c = au
	goto a
aH:
	au = 42
	av = t
	goto C
aJ:
	ae = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[153])))
	fT = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[147])))
	fU = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[107])))
	fV = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[154])))
	T = Fn8374(m, ae+840240, fS, fT, fU, fV)
	a = m.M
	if T == 0 {
		dL = 42
		dM = S
		goto B
	}
	fW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, T)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = T
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = 0
	U = Fn8376(m, S, e+52, -2147483647)
	a = m.M
	cE = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cE {
		goto D
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cF
	if cF != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
D:
	cG = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cG {
		goto E
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cH
	if cH != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
E:
	if U == 0 {
		b = d
		c = 42
		goto a
	}
	cI = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[107])))
	fY = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[153])))
	fZ = m.Env.PyDict_SetItem(m, fX, fY, U)
	a = m.M
	if !(0 <= fZ) {
		f = 42
		g = U
		goto b
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cJ {
		goto F
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cK
	if cK != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
F:
	af = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[146])))
	f1 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[147])))
	f2 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[107])))
	f3 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[155])))
	v = Fn8374(m, af+840256, f0, f1, f2, f3)
	a = m.M
	if v == 0 {
		b = d
		c = 53
		goto a
	}
	f4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, v)
	a = m.M
	cL = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[107])))
	f6 = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[146])))
	f7 = m.Env.PyDict_SetItem(m, f5, f6, v)
	a = m.M
	if !(0 <= f7) {
		f = 53
		g = v
		goto b
	}
	cM = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cM {
		goto G
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cN
	if cN != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
G:
	ag = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[156])))
	f9 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[147])))
	ga = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[107])))
	gb = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[157])))
	w = Fn8374(m, ag+840272, f8, f9, ga, gb)
	a = m.M
	if w == 0 {
		b = d
		c = 70
		goto a
	}
	gc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, w)
	a = m.M
	cO = m.G1
	gd = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[107])))
	ge = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[156])))
	gf = m.Env.PyDict_SetItem(m, gd, ge, w)
	a = m.M
	if !(0 <= gf) {
		f = 70
		g = w
		goto b
	}
	cP = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cP {
		goto H
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cQ
	if cQ != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
H:
	ah = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[158])))
	gh = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[147])))
	gi = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[107])))
	gj = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[159])))
	x = Fn8374(m, ah+840288, gg, gh, gi, gj)
	a = m.M
	if x == 0 {
		b = d
		c = 85
		goto a
	}
	gk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, x)
	a = m.M
	cR = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[107])))
	gm = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[158])))
	gn = m.Env.PyDict_SetItem(m, gl, gm, x)
	a = m.M
	if !(0 <= gn) {
		f = 85
		g = x
		goto b
	}
	cS = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cS {
		goto I
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cT
	if cT != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
I:
	ai = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[148])))
	gq = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[147])))
	gr = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[107])))
	gs = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[160])))
	y = Fn8374(m, ai+840304, gp, gq, gr, gs)
	a = m.M
	if y == 0 {
		b = d
		c = 95
		goto a
	}
	gt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, y)
	a = m.M
	cU = m.G1
	gu = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[107])))
	gv = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[148])))
	gw = m.Env.PyDict_SetItem(m, gu, gv, y)
	a = m.M
	if !(0 <= gw) {
		f = 95
		g = y
		goto b
	}
	cV = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cV {
		goto J
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cW
	if cW != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
J:
	gx = m.G1
	gy = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[145])))
	n = Fn8375(m, gy)
	a = m.M
	if n == 0 {
		b = d
		c = 105
		goto a
	}
	gz = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[161])))
	gA = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(gA)+72))
	if cY == 0 {
		goto aK
	}
	gB = m.T0[cY].(func(*base.Module, int32, int32) int32)(m, n, cX)
	a = m.M
	V = gB
aL:
	if V != 0 {
		goto aM
	}
	au = 105
	av = n
	goto C
aK:
	gC = m.Env.PyObject_GetAttr(m, n, cX)
	a = m.M
	V = gC
	goto aL
aM:
	cZ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cZ {
		goto K
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = c0
	if c0 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = 0
	gD = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = gE
	o = Fn8376(m, V, e+52, -2147483647)
	a = m.M
	c1 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < c1 {
		goto L
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = c2
	if c2 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
L:
	if o == 0 {
		b = d
		c = 105
		goto a
	}
	gF = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[163])))
	gG = *(*int32)(unsafe.Add(a, uint32(o)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(gG)+72))
	if c4 == 0 {
		goto aN
	}
	gH = m.T0[c4].(func(*base.Module, int32, int32) int32)(m, o, c3)
	a = m.M
	z = gH
aO:
	if z != 0 {
		goto aP
	}
	f = 105
	g = o
	goto b
aN:
	gI = m.Env.PyObject_GetAttr(m, o, c3)
	a = m.M
	z = gI
	goto aO
aP:
	c5 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < c5 {
		goto M
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = c6
	if c6 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
M:
	c7 = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[107])))
	gK = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[164])))
	gL = m.Env.PyDict_SetItem(m, gJ, gK, z)
	a = m.M
	if !(0 <= gL) {
		F = 105
		G = z
		goto f
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < c8 {
		goto N
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = c9
	if c9 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
N:
	gM = m.G1
	gN = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[141])))
	p = Fn8375(m, gN)
	a = m.M
	if p == 0 {
		b = d
		c = 106
		goto a
	}
	gO = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[151])))
	gP = *(*int32)(unsafe.Add(a, uint32(p)+4))
	db = *(*int32)(unsafe.Add(a, uint32(gP)+72))
	if db == 0 {
		goto aQ
	}
	gQ = m.T0[db].(func(*base.Module, int32, int32) int32)(m, p, da)
	a = m.M
	A = gQ
aR:
	if A != 0 {
		goto aS
	}
	az = 106
	aA = p
	goto aG
aQ:
	gR = m.Env.PyObject_GetAttr(m, p, da)
	a = m.M
	A = gR
	goto aR
aS:
	dc = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dc {
		goto O
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dd
	if dd != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
O:
	de = 0
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = de
	df = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = gS
	B = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[165])))
	if B == de {
		dl = A
		goto aT
	}
	dg = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dg {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = dg + 1
aU:
	C = m.Env.PyObject_Vectorcall(m, A, e+52, int32(-2147483648), B)
	a = m.M
	dh = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dh {
		goto P
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = di
	if di != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
P:
	dj = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dj {
		goto Q
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dk
	if dk != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
Q:
	if C != 0 {
		goto aV
	}
	dl = 0
aT:
	H = 106
	I = dl
	goto h
aV:
	dm = 106
	gT = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[145])))
	q = Fn8375(m, gU)
	a = m.M
	if q == 0 {
		dL = dm
		dM = C
		goto B
	}
	gV = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[166])))
	gW = *(*int32)(unsafe.Add(a, uint32(q)+4))
	do = *(*int32)(unsafe.Add(a, uint32(gW)+72))
	if do == 0 {
		goto aW
	}
	gX = m.T0[do].(func(*base.Module, int32, int32) int32)(m, q, dn)
	a = m.M
	W = gX
aX:
	if W == 0 {
		aw = dm
		ax = q
		ay = C
		goto A
	}
	dp = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dp {
		goto R
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dq
	if dq != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = W
	X = Fn8376(m, C, e+52, -2147483647)
	a = m.M
	dr = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dr {
		goto S
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ds
	if ds != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
S:
	dt = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dt {
		goto T
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = du
	if du != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
T:
	if X != 0 {
		goto aY
	}
	b = d
	c = 106
	goto a
aW:
	gY = m.Env.PyObject_GetAttr(m, q, dn)
	a = m.M
	W = gY
	goto aX
aY:
	dv = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[107])))
	g0 = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[167])))
	g1 = m.Env.PyDict_SetItem(m, gZ, g0, X)
	a = m.M
	if !(0 <= g1) {
		F = 106
		G = X
		goto f
	}
	dw = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dw {
		goto U
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dx
	if dx != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
U:
	aj = m.G1
	g2 = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[168])))
	g3 = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[147])))
	g4 = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[107])))
	g5 = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[169])))
	D = Fn8374(m, aj+840320, g2, g3, g4, g5)
	a = m.M
	if D == 0 {
		b = d
		c = 109
		goto a
	}
	g6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, D)
	a = m.M
	dy = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[107])))
	g8 = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[168])))
	g9 = m.Env.PyDict_SetItem(m, g7, g8, D)
	a = m.M
	if !(0 <= g9) {
		F = 109
		G = D
		goto f
	}
	dz = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dz {
		goto V
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dA
	if dA != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
V:
	ak = m.G1
	ha = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[170])))
	hb = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[147])))
	hc = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[107])))
	hd = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[171])))
	E = Fn8374(m, ak+840336, ha, hb, hc, hd)
	a = m.M
	if E == 0 {
		b = d
		c = 186
		goto a
	}
	he = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, E)
	a = m.M
	dB = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[107])))
	hg = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[170])))
	hh = m.Env.PyDict_SetItem(m, hf, hg, E)
	a = m.M
	if !(0 <= hh) {
		F = 186
		G = E
		goto f
	}
	dC = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dC {
		goto W
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dD
	if dD != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
W:
	Y = m.Env.PyDict_New(m)
	a = m.M
	if Y == 0 {
		goto c
	}
	dE = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[107])))
	hj = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[172])))
	hk = m.Env.PyDict_SetItem(m, hi, hj, Y)
	a = m.M
	if !(0 <= hk) {
		F = 1
		G = Y
		goto f
	}
	dF = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dF {
		goto e
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dG
	if dG != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	goto e
ab:
	hs = m.Env.PyErr_Occurred(m)
	a = m.M
	if hs != 0 {
		goto e
	}
	ht = m.G1
	hu = m.G3
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	m.Env.PyErr_SetString(m, hv, ht+57229)
	a = m.M
	goto e
ad:
	d4 = 0
	goto ae
}
func Fn8658(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var gW, b, cS, gX, cc, cd, cT, ce, cU, gY, gZ, cV, g0, by, cW, cf int32
	var g1, bz, g2, g3, g4, bA, cX, cY, bB, cZ, cg, ch, c0, g5, bC, c1 int32
	var k, g6, n, g7, c2, av, g8, c3, c4, c5, g9, ha, hb, bD, c6, c7 int32
	var c8, c9, hc, hd, bE, he, hf, aV, da, db, dc, hg, dd, hh, de, hi int32
	var hj, J, df, dg, A, dh, di, dj, hk, ci, hl, aW, dk, dl, hm, hn int32
	var ho, dm, hp, aX, dn, hq, aw, do, hr, bF, dp, aY, hs, aZ, dq, ht int32
	var dr, hu, ds, hv, hw, ax, cj, hx, dt, hy, du, hz, hA, a0, ay, dv int32
	var dw, dx, dy, dz, dA, dB, dC, dD, e, ck, a1, cl, h, cm, c, cn int32
	var i, co, g, cp, d, cq, j, cr, K, cs, dE, dF, dG, az, f, bG int32
	var dH, dI, dJ, dK, a2, dL, dM, dN, dO, aA, a3, dP, dQ, dR, dS, dT int32
	var dU, dV, dW, dX, dY, dZ, d0, d1, d2, aB, bH, d3, d4, d5, d6, d7 int32
	var d8, d9, ea, eb, hB, hC, ec, hD, ed, ee, hE, hF, hG, hH, ef, eg int32
	var hI, hJ, eh, hK, ei, hL, ej, hM, hN, ek, el, hO, hP, em, en, hQ int32
	var eo, ep, hR, hS, hT, eq, hU, er, es, hV, hW, et, eu, hX, ev, hY int32
	var ew, hZ, ex, h0, h1, h2, h3, h4, h5, h6, h7, h8, h9, L, ct, aC int32
	var l, bI, ey, ez, eA, ia, ib, eB, cu, eC, eD, eE, ic, id, ie, ig int32
	var ih, ii, ij, ik, a4, B, eF, aD, aE, eG, eH, eI, N, eJ, eK, eL int32
	var eM, il, eN, im, eO, in, io, O, cv, eP, eQ, eR, eS, eT, eU, eV int32
	var ip, bJ, iq, C, eW, eX, ir, is, it, eY, D, iu, eZ, iv, e0, iw int32
	var ix, E, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa, iy, iz, cw, cx int32
	var fb, fc, fd, fe, a5, ff, aF, fg, fh, fi, fj, fk, fl, fm, fn, iA int32
	var iB, iC, fo, I, iD, fp, iE, fq, iF, iG, o, cy, fr, fs, ft, aG int32
	var P, fu, fv, fw, aH, a6, fx, fy, iH, iI, cz, cA, fz, fA, fB, fC int32
	var a7, aI, fD, fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN, p, q, r int32
	var s, t, u, v, w, x, y, fO, fP, fQ, fR, fS, fT, fU, fV, fW int32
	var Q, R, S, T, U, V, W, F, iJ, iK, cB, cC, fX, fY, fZ, f0 int32
	var f1, a8, aJ, f2, f3, f4, f5, f6, f7, bK, bL, bM, a9, bN, bO, bP int32
	var bQ, bR, bS, bT, bU, bV, f8, f9, ba, ga, gb, gc, gd, ge, gf, gg int32
	var gh, bW, gi, gj, gk, gl, gm, gn, gp, cD, cE, cF, cG, cH, cI, cJ int32
	var cK, cL, cM, cN, cO, cP, X, Y, Z, aa, ab, ac, ad, ae, af, ag int32
	var ah, ai, aj, gq, gr, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl int32
	var bm, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, gs, gt, bn int32
	var bo, bp, bq, br, ak, b9, bs, bt, bu, bv, gu, gv, gw, cQ, aK, aL int32
	var aM, aN, aO, aP, aQ, aR, aS, aT, aU, gx, gy, al, am, an, ao, ap int32
	var aq, ar, as, at, au, gz, gA, gB, gC, gD, gE, gF, gG, gH, gI, gJ int32
	var gK, gL, gM, gN, gO, G, gP, z, H, ca, gQ, gR, cb, gS, gT, bw int32
	var bx int32
	var iL int64
	var gU, cR, iM, gV float64
	_, _, _, _ = g4, g8, hb, h8
	gW = m.G0
	b = gW - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	cS = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = gX
	iL = *(*int64)(unsafe.Add(a, uint32(cS)+uint32(_consts[174])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = iL
	if l3 == 0 {
		goto L
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cc < 0 {
		goto m
	}
	if cc == 0 {
		goto L
	}
	switch l2 {
	case 0:
		goto M
	case 1:
		goto N
	case 2:
		goto aF
	default:
	}
aG:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	av = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = av + 38901
	g8 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto aH
	}
	c3 = av + 7696
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c3
	if l2 < 1 {
		goto aJ
	}
	c4 = 2
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c4
	if l2 < 1 {
		goto aL
	}
	c5 = av + 29034
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c5
	g9 = m.G16
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	hb = m.Env.PyErr_Format(m, ha, av+105968, b)
	a = m.M
f:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bD == 0 {
		goto n
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < c6 {
		goto n
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = c7
	if c7 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
n:
	c8 = m.G1
	Fn8515(m, c8+38882, 384, c8+1614)
	a = m.M
	bw = b
	bx = 0
g:
	m.G0 = bw + 96
	return bx
d:
	ca = *(*int32)(unsafe.Add(a, uint32(z)+72))
	if ca == 0 {
		goto o
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < gQ {
		goto o
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = gR
	if gR != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
o:
	cb = *(*int32)(unsafe.Add(a, uint32(z)+76))
	if cb == 0 {
		bw = z
		bx = H
		goto g
	}
	gS = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < gS {
		bw = z
		bx = H
		goto g
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = gT
	if gT != 0 {
		bw = z
		bx = H
		goto g
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
	bw = z
	bx = H
	goto g
b:
	gP = m.G1
	Fn8515(m, gP+38882, G, gP+1614)
	a = m.M
	z = b
	H = 0
	goto d
aN:
	if c2 == 0 {
		goto aO
	}
	c9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c9
	hc = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = hd
	bE = 417
	he = m.G34
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	aV = Fn8501(m, hf, b+84, -2147483647)
	a = m.M
	if aV == c9 {
		G = bE
		goto b
	}
	da = 0
	Fn8547(m, aV, da, da)
	a = m.M
	db = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < db {
		G = bE
		goto b
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = dc
	if dc != 0 {
		G = bE
		goto b
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
	G = bE
	goto b
h:
	g6 = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(b)+72))
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[176])))
	c2 = Fn8645(m, k, g7)
	a = m.M
	if 0 <= c2 {
		goto aN
	}
	G = 416
	goto b
L:
	switch l2 + -1 {
	case 0:
		cg = 0
		goto O
	case 1:
		goto aP
	default:
		goto aG
	}
m:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bA == 0 {
		goto f
	}
	cX = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < cX {
		goto f
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = cY
	if cY != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
	goto f
M:
	gY = m.G1
	gZ = Fn8615(m, l3, l1+l2<<2, b+80, b+72, l2, cc, gY+38901)
	a = m.M
	if gZ < 0 {
		goto m
	}
	cV = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if cV != 0 {
		cf = cV
		goto aQ
	}
	g0 = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[177])))
	cW = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < cW {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = cW + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = by
	cf = by
aQ:
	if l2 != 0 {
		k = cf
		goto h
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if g1 != 0 {
		k = cf
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	bz = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bz + 38901
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bz + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bz + 106588
	g2 = m.G16
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	g4 = m.Env.PyErr_Format(m, g3, bz+105968, b+48)
	a = m.M
	goto m
N:
	ce = *(*int32)(unsafe.Add(a, uint32(l1)))
	cU = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < cU {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = cU + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ce
	goto M
aF:
	cd = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < cT {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = cT + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cd
	goto N
O:
	ch = *(*int32)(unsafe.Add(a, uint32(l1)))
	c0 = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < c0 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = c0 + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ch
	if cg != 0 {
		k = cg
		goto h
	}
	g5 = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[177])))
	c1 = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < c1 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = c1 + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bC
	k = bC
	goto h
aP:
	bB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < cZ {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = cZ + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bB
	cg = bB
	goto O
aH:
	c3 = av + 8377
	goto aI
aJ:
	c4 = 1
	goto aK
aL:
	c5 = av + 106588
	goto aM
aO:
	hg = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[178])))
	hh = *(*int32)(unsafe.Add(a, uint32(n)+4))
	de = *(*int32)(unsafe.Add(a, uint32(hh)+72))
	if de == 0 {
		goto aX
	}
	hi = m.T0[de].(func(*base.Module, int32, int32) int32)(m, n, dd)
	a = m.M
	J = hi
aY:
	if J != 0 {
		goto aZ
	}
	G = 418
	goto b
aX:
	hj = m.Env.PyObject_GetAttr(m, n, dd)
	a = m.M
	J = hj
	goto aY
aZ:
	df = 0
	dg = Fn8659(m, J, k)
	a = m.M
	if df <= dg {
		goto a0
	}
	A = 0
	bK = A
	bL = A
	bM = A
	a9 = J
	bN = A
	bO = df
	bP = 418
	bQ = A
	bR = A
	bS = A
	bT = A
	bU = A
	bV = A
P:
	f8 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < f8 {
		goto Q
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = f9
	if f9 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
Q:
	ba = 0
	if bQ == ba {
		cD = bT
		cE = bK
		cF = bN
		cG = bL
		cH = bM
		cI = ba
		cJ = bO
		cK = bP
		cL = bR
		cM = bS
		cN = bU
		cO = bV
		cP = ba
		goto a1
	}
	ga = bK
	gb = bL
	gc = bM
	gd = ba
	ge = bN
	gf = ba
	gg = bO
	gh = bP
	bW = bQ
	gi = bR
	gj = bS
	gk = bT
	gl = bU
	gm = bV
a2:
	gn = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < gn {
		goto R
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = gp
	if gp != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
R:
	cD = gk
	cE = ga
	cF = ge
	cG = gb
	cH = gc
	cI = gd
	cJ = gg
	cK = gh
	cL = gi
	cM = gj
	cN = gl
	cO = gm
	cP = gf
a1:
	if cJ == 0 {
		bb = cD
		bc = cE
		bd = cF
		be = cG
		bf = cH
		bg = cI
		bh = cK
		bi = cL
		bj = cM
		bk = cN
		bl = cO
		bm = cP
		goto p
	}
	X = cD
	Y = cE
	Z = cF
	aa = cG
	ab = cH
	ac = cI
	ad = cJ
	ae = cK
	af = cL
	ag = cM
	ah = cN
	ai = cO
	aj = cP
i:
	gq = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gq {
		bb = X
		bc = Y
		bd = Z
		be = aa
		bf = ab
		bg = ac
		bh = ae
		bi = af
		bj = ag
		bk = ah
		bl = ai
		bm = aj
		goto p
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = gr
	if gr != 0 {
		bb = X
		bc = Y
		bd = Z
		be = aa
		bf = ab
		bg = ac
		bh = ae
		bi = af
		bj = ag
		bk = ah
		bl = ai
		bm = aj
		goto p
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	bb = X
	bc = Y
	bd = Z
	be = aa
	bf = ab
	bg = ac
	bh = ae
	bi = af
	bj = ag
	bk = ah
	bl = ai
	bm = aj
p:
	if bm == 0 {
		bn = bb
		bo = bc
		bp = bd
		bq = be
		br = bf
		ak = bg
		b9 = bh
		bs = bi
		bt = bj
		bu = bk
		bv = bl
		goto q
	}
	bX = bb
	bY = bc
	bZ = bd
	b0 = be
	b1 = bf
	b2 = bg
	b3 = bh
	b4 = bi
	b5 = bj
	b6 = bk
	b7 = bl
	b8 = bm
a3:
	gs = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < gs {
		bn = bX
		bo = bY
		bp = bZ
		bq = b0
		br = b1
		ak = b2
		b9 = b3
		bs = b4
		bt = b5
		bu = b6
		bv = b7
		goto q
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = gt
	if gt != 0 {
		bn = bX
		bo = bY
		bp = bZ
		bq = b0
		br = b1
		ak = b2
		b9 = b3
		bs = b4
		bt = b5
		bu = b6
		bv = b7
		goto q
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
	bn = bX
	bo = bY
	bp = bZ
	bq = b0
	br = b1
	ak = b2
	b9 = b3
	bs = b4
	bt = b5
	bu = b6
	bv = b7
q:
	if ak == 0 {
		goto r
	}
	gu = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < gu {
		goto r
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = gv
	if gv != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
r:
	gw = m.G1
	Fn8515(m, gw+38882, b9, gw+1614)
	a = m.M
	cQ = 0
	if bv == cQ {
		al = bn
		am = bo
		an = bp
		ao = b
		ap = bq
		aq = br
		ar = cQ
		as = bs
		at = bt
		au = bu
		goto s
	}
	aK = bn
	aL = bo
	aM = bp
	aN = b
	aO = bq
	aP = br
	aQ = cQ
	aR = bs
	aS = bt
	aT = bu
	aU = bv
t:
	gx = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < gx {
		al = aK
		am = aL
		an = aM
		ao = aN
		ap = aO
		aq = aP
		ar = aQ
		as = aR
		at = aS
		au = aT
		goto s
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = gy
	if gy != 0 {
		al = aK
		am = aL
		an = aM
		ao = aN
		ap = aO
		aq = aP
		ar = aQ
		as = aR
		at = aS
		au = aT
		goto s
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	al = aK
	am = aL
	an = aM
	ao = aN
	ap = aO
	aq = aP
	ar = aQ
	as = aR
	at = aS
	au = aT
s:
	if au == 0 {
		goto u
	}
	gz = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < gz {
		goto u
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = gA
	if gA != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
u:
	if al == 0 {
		goto v
	}
	gB = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < gB {
		goto v
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = gC
	if gC != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
v:
	if an == 0 {
		goto w
	}
	gD = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < gD {
		goto w
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = gE
	if gE != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
w:
	if at == 0 {
		goto x
	}
	gF = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < gF {
		goto x
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = gG
	if gG != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
x:
	if am == 0 {
		goto y
	}
	gH = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < gH {
		goto y
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = gI
	if gI != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
y:
	if aq == 0 {
		goto z
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < gJ {
		goto z
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = gK
	if gK != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
z:
	if ap == 0 {
		goto A
	}
	gL = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < gL {
		goto A
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = gM
	if gM != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
A:
	if as == 0 {
		z = ao
		H = ar
		goto d
	}
	gN = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < gN {
		z = ao
		H = ar
		goto d
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = gO
	if gO != 0 {
		z = ao
		H = ar
		goto d
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	z = ao
	H = ar
	goto d
a0:
	dh = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dh {
		goto S
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = di
	if di != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
S:
	if dg == 0 {
		goto a4
	}
	dj = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[179])))
	ci = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[180])))
	hl = *(*int32)(unsafe.Add(a, uint32(ci)+12))
	aW = m.Env.X_PyDict_GetItem_KnownHash(m, hk, ci, hl)
	a = m.M
	if aW == 0 {
		goto a5
	}
	dk = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < dk {
		F = aW
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = dk + 1
	F = aW
T:
	iJ = *(*int32)(unsafe.Add(a, uint32(F)+4))
	iK = m.G32
	if iJ == iK {
		goto a6
	}
	f1 = b + 84
	a8 = F
	aJ = 0
	f2 = -2147483647
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aJ
	f3 = Fn8501(m, a8, f1, f2)
	a = m.M
	if aJ == 0 {
		goto B
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < f4 {
		goto B
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = f5
	if f5 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
B:
	f6 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < f6 {
		goto U
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = f7
	if f7 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
U:
	if f3 != 0 {
		z = b
		H = f3
		goto d
	}
	G = 419
	goto b
a4:
	hp = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[181])))
	dn = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < dn {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = dn + 1
a8:
	hq = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[176])))
	do = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < do {
		aY = aw
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = do + 1
	hr = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[176])))
	dp = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < dp {
		aY = bF
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = dp + 1
	aY = bF
V:
	hs = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[181])))
	dq = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < dq {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = dq + 1
a9:
	ht = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[182])))
	hu = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(hu)+72))
	if ds == 0 {
		goto ba
	}
	hv = m.T0[ds].(func(*base.Module, int32, int32) int32)(m, n, dr)
	a = m.M
	ax = hv
bb:
	if ax != 0 {
		goto bc
	}
	cj = 0
	dx = cj
	dy = cj
	dz = cj
	dA = 422
bd:
	dB = 0
	p = aY
	q = dx
	r = aZ
	s = dB
	t = dy
	u = dB
	v = dz
	w = aw
	x = aX
	y = dA
a:
	fO = m.G1
	Fn8515(m, fO+38882, y, fO+1614)
	a = m.M
	aK = p
	aL = q
	aM = r
	aN = b
	aO = s
	aP = t
	aQ = 0
	aR = u
	aS = v
	aT = w
	aU = x
	goto t
a5:
	dl = m.Env.PyErr_Occurred(m)
	a = m.M
	if dl == 0 {
		goto W
	}
	hm = m.G20
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	ho = m.Env.PyErr_GivenExceptionMatches(m, dl, hn)
	a = m.M
	if ho != 0 {
		goto be
	}
	G = 419
	goto b
W:
	dm = Fn8511(m, ci)
	a = m.M
	if dm != 0 {
		F = dm
		goto T
	}
	G = 419
	goto b
be:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto W
ba:
	hw = m.Env.PyObject_GetAttr(m, n, dr)
	a = m.M
	ax = hw
	goto bb
c:
	ga = c
	gb = Q
	gc = h
	gd = R
	ge = e
	gf = S
	gg = T
	gh = U
	bW = V
	gi = W
	gj = i
	gk = g
	gl = d
	gm = j
	goto a2
X:
	Q = f
	R = fT
	S = 0
	T = fU
	U = fV
	V = fW
	W = l
	goto c
Y:
	bK = c
	bL = f
	bM = h
	a9 = fP
	bN = e
	bO = fQ
	bP = fR
	bQ = fS
	bR = l
	bS = i
	bT = g
	bU = d
	bV = j
	goto P
bf:
	dC = b + 84
	dD = 0
	ck = aZ
	cl = dD
	cm = dw
	cn = a0
	co = ax
	cp = aY
	cq = aw
	cr = aX
	cs = dD
	e = ck
	a1 = cl
	h = cm
	c = cn
	i = co
	g = cp
	d = cq
	j = cr
	K = cs
bg:
	if a1 == 0 {
		goto C
	}
	dE = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < dE {
		goto C
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = dF
	if dF != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
C:
	dG = 0
	az = Fn8631(m, h, e, dG)
	a = m.M
	if az != 0 {
		goto bh
	}
	p = g
	q = c
	r = e
	s = K
	t = h
	u = dG
	v = i
	w = d
	x = j
	y = 425
	goto a
bc:
	hx = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[178])))
	hy = *(*int32)(unsafe.Add(a, uint32(n)+4))
	du = *(*int32)(unsafe.Add(a, uint32(hy)+72))
	if du == 0 {
		goto bi
	}
	hz = m.T0[du].(func(*base.Module, int32, int32) int32)(m, n, dt)
	a = m.M
	a0 = hz
bj:
	if a0 != 0 {
		goto bk
	}
	ay = 0
	bX = aY
	bY = ay
	bZ = aZ
	b0 = ay
	b1 = ay
	b2 = ay
	b3 = 422
	b4 = ay
	b5 = ay
	b6 = aw
	b7 = aX
	b8 = ax
	goto a3
bi:
	hA = m.Env.PyObject_GetAttr(m, n, dt)
	a = m.M
	a0 = hA
	goto bj
bk:
	dv = 424
	dw = m.Env.PyNumber_FloorDivide(m, ax, a0)
	a = m.M
	if dw != 0 {
		goto bf
	}
	dx = a0
	dy = 0
	dz = ax
	dA = dv
	goto bd
Z:
	iD = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[183])))
	iE = *(*int32)(unsafe.Add(a, uint32(I)+4))
	fq = *(*int32)(unsafe.Add(a, uint32(iE)+72))
	if fq == 0 {
		goto bl
	}
	iF = m.T0[fq].(func(*base.Module, int32, int32) int32)(m, I, fp)
	a = m.M
	o = iF
bm:
	if o != 0 {
		goto bn
	}
	cy = 0
	Q = f
	R = cy
	S = cy
	T = cy
	U = 439
	V = I
	W = l
	goto c
D:
	p = g
	q = c
	r = e
	s = f
	t = h
	u = l
	v = i
	w = d
	x = j
	y = 437
	goto a
bo:
	if C == 0 {
		goto bp
	}
	fm = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fm {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = fm + 1
bq:
	I = C
	goto Z
br:
	e9 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < e9 {
		goto aa
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fa
	if fa != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aa:
	iy = *(*int32)(unsafe.Add(a, uint32(E)+4))
	iz = m.G32
	if iy == iz {
		goto bs
	}
	a5 = E
	ff = -2147483646
	aF = 0
	fg = dC
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aF
	fh = Fn8501(m, a5, fg, ff)
	a = m.M
	if aF == 0 {
		goto E
	}
	fi = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < fi {
		goto E
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = fj
	if fj != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
E:
	fk = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fk {
		goto ab
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = fl
	if fl != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
ab:
	if fh == 0 {
		goto D
	}
	aK = g
	aL = c
	aM = e
	aN = b
	aO = f
	aP = h
	aQ = fh
	aR = l
	aS = i
	aT = d
	aU = j
	goto t
ac:
	e8 = 0
	X = e1
	Y = c
	Z = e2
	aa = f
	ab = h
	ac = e8
	ad = e3
	ae = e4
	af = e5
	ag = i
	ah = e6
	ai = e7
	aj = e8
	goto i
bu:
	eb = *(*int32)(unsafe.Add(a, uint32(k)+4))
	hB = m.G25
	if eb != hB {
		goto bv
	}
	hC = m.G5
	if d == hC {
		goto bw
	}
	ec = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(ec) {
		goto bx
	}
	hD = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ed = hD * (1 - ec&3)
	if ed != 0 {
		goto by
	}
	ee = *(*int32)(unsafe.Add(a, uint32(k)))
	if ee < 1073741824 {
		ct = ee
		goto F
	}
G:
	aC = k
bz:
	l = m.Env.PyNumber_FloorDivide(m, aC, e)
	a = m.M
	if l != 0 {
		goto bA
	}
	bI = 0
	Q = f
	R = bI
	S = bI
	T = bI
	U = 430
	V = aC
	W = bI
	goto c
bB:
	p = a3
	q = bH
	r = f
	s = f
	t = h
	u = 0
	v = c
	w = e
	x = g
	y = dv
	goto a
bh:
	f = Fn8636(m, d, az)
	a = m.M
	if f == 0 {
		bG = 0
		Q = K
		R = bG
		S = bG
		T = bG
		U = 425
		V = az
		W = bG
		goto c
	}
	dH = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dH {
		goto ad
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dI
	if dI != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
ad:
	if K == 0 {
		goto H
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dJ {
		goto H
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dK
	if dK != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
H:
	a2 = 0
	dL = Fn8660(m, f, k)
	a = m.M
	if !(a2 <= dL) {
		p = g
		q = c
		r = e
		s = f
		t = h
		u = a2
		v = i
		w = d
		x = j
		y = 426
		goto a
	}
	if dL != 0 {
		goto bu
	}
	dM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dM {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = dM + 1
bC:
	dN = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dN {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = dN + 1
bD:
	dO = 0
	aA = Fn8631(m, h, g, dO)
	a = m.M
	if aA != 0 {
		goto bE
	}
	dP = 0
bF:
	Q = f
	R = dO
	S = g
	T = dP
	U = 428
	V = e
	W = 0
	goto c
bG:
	dQ = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dQ {
		goto ae
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dR
	if dR != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
ae:
	dS = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dS {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = dS + 1
bH:
	dT = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dT {
		goto af
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dU
	if dU != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
af:
	dV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dV {
		goto ag
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dW
	if dW != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ag:
	dX = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dX {
		goto ah
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dY
	if dY != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ah:
	dZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dZ {
		goto ai
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = d0
	if d0 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ai:
	d1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d1 {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = d1 + 1
bI:
	d2 = 0
	aB = Fn8631(m, h, c, d2)
	a = m.M
	if aB != 0 {
		goto bJ
	}
	e1 = a3
	e2 = f
	e3 = c
	e4 = 429
	e5 = d2
	e6 = e
	e7 = g
	goto ac
bE:
	a3 = Fn8632(m, j, aA)
	a = m.M
	if a3 != 0 {
		goto bG
	}
	dP = aA
	goto bF
bJ:
	bH = Fn8637(m, i, aB)
	a = m.M
	if bH == 0 {
		d3 = 0
		bK = c
		bL = f
		bM = h
		a9 = aB
		bN = f
		bO = c
		bP = 429
		bQ = d3
		bR = d3
		bS = i
		bT = a3
		bU = e
		bV = g
		goto P
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < d4 {
		goto aj
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = d5
	if d5 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aj:
	d6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < d6 {
		goto ak
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = d7
	if d7 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ak:
	d8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d8 {
		goto al
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = d9
	if d9 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
al:
	ea = m.Env.PyNumber_FloorDivide(m, c, bH)
	a = m.M
	if ea != 0 {
		ck = f
		cl = h
		cm = ea
		cn = bH
		co = c
		cp = a3
		cq = e
		cr = g
		cs = f
		e = ck
		a1 = cl
		h = cm
		c = cn
		i = co
		g = cp
		d = cq
		j = cr
		K = cs
		goto bg
	}
	goto bB
F:
	*(*int32)(unsafe.Add(a, uint32(k))) = ct + 1
	goto G
e:
	if L != 0 {
		aC = L
		goto bz
	}
	p = g
	q = c
	r = e
	s = f
	t = h
	u = a2
	v = i
	w = d
	x = j
	y = 430
	goto a
bv:
	hO = m.G27
	if eb != hO {
		goto bK
	}
	hP = m.G5
	if d == hP {
		goto I
	}
	em = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if 15 < uint32(em) {
		goto bL
	}
	en = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(en) {
		goto am
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	eo = hQ * (1 - en&3)
	if eo != 0 {
		goto bM
	}
	ep = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741824 <= ep {
		goto G
	}
	ct = ep
	goto F
bw:
	hG = m.G5
	hH = *(*int32)(unsafe.Add(a, uint32(hG)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(hH)+48))
	if ef == 0 {
		goto j
	}
	eg = *(*int32)(unsafe.Add(a, uint32(ef)+4))
	if eg == 0 {
		goto j
	}
	hI = m.G39
	hJ = m.G5
	eh = m.T0[eg].(func(*base.Module, int32, int32) int32)(m, k, hJ)
	a = m.M
	if hI != eh {
		L = eh
		goto e
	}
	hK = m.G39
	ei = *(*int32)(unsafe.Add(a, uint32(hK)))
	if 1073741823 < ei {
		goto j
	}
	hL = m.G39
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(hL))) = ej
	if ej != 0 {
		goto j
	}
	hM = m.G39
	m.Env.X_Py_Dealloc(m, hM)
	a = m.M
j:
	hN = m.G1
	ek = 0
	el = m.G5
	Fn8629(m, k, el, hN+105880, ek)
	a = m.M
	p = g
	q = c
	r = e
	s = f
	t = h
	u = ek
	v = i
	w = el
	x = j
	y = 430
	goto a
J:
	iM = *(*float64)(unsafe.Add(a, uint32(k)+8))
	hF = m.Env.PyFloat_FromDouble(m, base.F64_sub(iM, cR))
	a = m.M
	L = hF
	goto e
by:
	cR = base.F64_convert_i32_s(ed)
	goto J
bx:
	gU = m.Env.PyLong_AsDouble(m, d)
	a = m.M
	if base.F64_ne(gU, float64(-1)) != 0 {
		cR = gU
		goto J
	}
	hE = m.Env.PyErr_Occurred(m)
	a = m.M
	if hE == 0 {
		cR = float64(-1)
		goto J
	}
	p = g
	q = c
	r = e
	s = f
	t = h
	u = a2
	v = i
	w = d
	x = j
	y = 430
	goto a
bK:
	h9 = m.Env.PyNumber_Subtract(m, k, d)
	a = m.M
	L = h9
	goto e
I:
	hW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	et = *(*int32)(unsafe.Add(a, uint32(hW)+48))
	if et == 0 {
		goto k
	}
	eu = *(*int32)(unsafe.Add(a, uint32(et)+4))
	if eu == 0 {
		goto k
	}
	hX = m.G39
	ev = m.T0[eu].(func(*base.Module, int32, int32) int32)(m, k, d)
	a = m.M
	if hX != ev {
		L = ev
		goto e
	}
	hY = m.G39
	ew = *(*int32)(unsafe.Add(a, uint32(hY)))
	if 1073741823 < ew {
		goto k
	}
	hZ = m.G39
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(hZ))) = ex
	if ex != 0 {
		goto k
	}
	h0 = m.G39
	m.Env.X_Py_Dealloc(m, h0)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 45
	h1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)+12))
	h3 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h4
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h2
	h5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 80
	h6 = m.G16
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	h8 = m.Env.PyErr_Format(m, h7, h5+106368, b+32)
	a = m.M
	p = g
	q = c
	r = e
	s = f
	t = h
	u = a2
	v = i
	w = d
	x = j
	y = 430
	goto a
am:
	hU = m.G27
	er = *(*int32)(unsafe.Add(a, uint32(hU)+48))
	if er == 0 {
		goto I
	}
	es = *(*int32)(unsafe.Add(a, uint32(er)+4))
	if es == 0 {
		goto I
	}
	hV = m.T0[es].(func(*base.Module, int32, int32) int32)(m, k, d)
	a = m.M
	L = hV
	goto e
bL:
	hT = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if hT&1 == 0 {
		goto am
	}
	eq = *(*int32)(unsafe.Add(a, uint32(k)))
	if eq < 1073741824 {
		ct = eq
		goto F
	}
	goto G
bM:
	hR = *(*int32)(unsafe.Add(a, uint32(k)+12))
	hS = m.Env.PyLong_FromSsize_t(m, hR*(1-em&3)-eo)
	a = m.M
	L = hS
	goto e
bA:
	ey = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ey {
		goto an
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = ez
	if ez != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
an:
	eA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ia = m.G27
	ib = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[184])))
	if eA != ia {
		goto bN
	}
	cu = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cu&1 == 0 {
		goto bO
	}
	eC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eC {
		B = c
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eC + 1
	B = c
ao:
	eF = 0
	aD = Fn8631(m, l, e, eF)
	a = m.M
	if aD != 0 {
		goto bP
	}
	X = g
	Y = c
	Z = e
	aa = f
	ab = h
	ac = 0
	ad = B
	ae = 436
	af = l
	ag = i
	ah = d
	ai = j
	aj = eF
	goto i
l:
	if a4 != 0 {
		B = a4
		goto ao
	}
	p = g
	q = c
	r = e
	s = f
	t = h
	u = l
	v = i
	w = d
	x = j
	y = 436
	goto a
bN:
	ii = m.G25
	if eA != ii {
		goto bQ
	}
	gV = *(*float64)(unsafe.Add(a, uint32(c)+8))
	ij = m.Env.PyFloat_FromDouble(m, base.F64_add(gV, gV))
	a = m.M
	a4 = ij
	goto l
bO:
	if cu&-8 != 8 {
		goto bR
	}
	eD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if cu&2 != 0 {
		goto bS
	}
	eE = eD
bT:
	ic = m.Env.PyLong_FromLongLong(m, base.I64_extend_i32_s(eE)<<1)
	a = m.M
	a4 = ic
	goto l
bR:
	id = m.G27
	ie = *(*int32)(unsafe.Add(a, uint32(id)+48))
	ig = *(*int32)(unsafe.Add(a, uint32(ie)+8))
	ih = m.T0[ig].(func(*base.Module, int32, int32) int32)(m, eB, c)
	a = m.M
	a4 = ih
	goto l
bS:
	eE = 0 - eD
	goto bT
bQ:
	ik = m.Env.PyNumber_Multiply(m, eB, c)
	a = m.M
	a4 = ik
	goto l
bP:
	aE = Fn8632(m, d, aD)
	a = m.M
	if aE == 0 {
		fT = 0
		fU = B
		fV = 436
		fW = aD
		goto X
	}
	eG = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eG {
		goto ap
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = eH
	if eH != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
ap:
	eI = 0
	N = Fn8631(m, B, aE, eI)
	a = m.M
	if N == 0 {
		fP = aE
		fQ = B
		fR = 436
		fS = eI
		goto Y
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eJ {
		goto aq
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eK
	if eK != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aq:
	eL = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < eL {
		goto ar
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = eM
	if eM != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
ar:
	il = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[178])))
	im = *(*int32)(unsafe.Add(a, uint32(n)+4))
	eO = *(*int32)(unsafe.Add(a, uint32(im)+72))
	if eO == 0 {
		goto bU
	}
	in = m.T0[eO].(func(*base.Module, int32, int32) int32)(m, n, eN)
	a = m.M
	O = in
bV:
	if O != 0 {
		goto bW
	}
	cv = 0
	Q = f
	R = cv
	S = cv
	T = cv
	U = 436
	V = N
	W = l
	goto c
bU:
	io = m.Env.PyObject_GetAttr(m, n, eN)
	a = m.M
	O = io
	goto bV
bW:
	eP = 0
	eQ = Fn8659(m, N, O)
	a = m.M
	if !(eP <= eQ) {
		fP = O
		fQ = eP
		fR = 436
		fS = N
		goto Y
	}
	eR = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eR {
		goto as
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eS
	if eS != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
as:
	eT = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eT {
		goto at
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eU
	if eU != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
at:
	eV = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[179])))
	bJ = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[180])))
	iq = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, ip, bJ, iq)
	a = m.M
	if eQ == 0 {
		goto bo
	}
	if C == 0 {
		goto bX
	}
	eW = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eW {
		D = C
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = eW + 1
	D = C
au:
	iu = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[183])))
	iv = *(*int32)(unsafe.Add(a, uint32(D)+4))
	e0 = *(*int32)(unsafe.Add(a, uint32(iv)+72))
	if e0 == 0 {
		goto bY
	}
	iw = m.T0[e0].(func(*base.Module, int32, int32) int32)(m, D, eZ)
	a = m.M
	E = iw
bZ:
	if E != 0 {
		goto br
	}
	e1 = g
	e2 = e
	e3 = D
	e4 = 437
	e5 = l
	e6 = d
	e7 = j
	goto ac
bX:
	eX = m.Env.PyErr_Occurred(m)
	a = m.M
	if eX == 0 {
		goto b0
	}
	ir = m.G20
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	it = m.Env.PyErr_GivenExceptionMatches(m, eX, is)
	a = m.M
	if it == 0 {
		goto D
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b0:
	eY = Fn8511(m, bJ)
	a = m.M
	if eY == 0 {
		goto D
	}
	D = eY
	goto au
bY:
	ix = m.Env.PyObject_GetAttr(m, D, eZ)
	a = m.M
	E = ix
	goto bZ
bs:
	cw = *(*int32)(unsafe.Add(a, uint32(E)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(E)+12))
	fb = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < fb {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = fb + 1
b1:
	fc = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < fc {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = fc + 1
b2:
	fd = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fd {
		goto av
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fe
	if fe != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
av:
	a5 = cw
	ff = 3
	aF = cx
	fg = b + 80
	goto bt
bp:
	fn = m.Env.PyErr_Occurred(m)
	a = m.M
	if fn == 0 {
		goto aw
	}
	iA = m.G20
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	iC = m.Env.PyErr_GivenExceptionMatches(m, fn, iB)
	a = m.M
	if iC != 0 {
		goto b3
	}
	p = g
	q = c
	r = e
	s = f
	t = h
	u = l
	v = i
	w = d
	x = j
	y = 439
	goto a
aw:
	fo = Fn8511(m, bJ)
	a = m.M
	if fo != 0 {
		I = fo
		goto Z
	}
	p = g
	q = c
	r = e
	s = f
	t = h
	u = l
	v = i
	w = d
	x = j
	y = 439
	goto a
b3:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aw
bl:
	iG = m.Env.PyObject_GetAttr(m, I, fp)
	a = m.M
	o = iG
	goto bm
bn:
	fr = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fr {
		goto ax
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fs
	if fs != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ax:
	ft = 0
	aG = Fn8631(m, l, g, ft)
	a = m.M
	if aG == 0 {
		X = g
		Y = c
		Z = e
		aa = f
		ab = h
		ac = 0
		ad = o
		ae = 439
		af = l
		ag = i
		ah = d
		ai = j
		aj = ft
		goto i
	}
	P = Fn8632(m, j, aG)
	a = m.M
	if P == 0 {
		fT = 0
		fU = o
		fV = 439
		fW = aG
		goto X
	}
	fu = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < fu {
		goto ay
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = fv
	if fv != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
ay:
	fw = 0
	aH = Fn8631(m, l, e, fw)
	a = m.M
	if aH == 0 {
		X = g
		Y = c
		Z = e
		aa = f
		ab = h
		ac = P
		ad = o
		ae = 439
		af = l
		ag = i
		ah = d
		ai = j
		aj = fw
		goto i
	}
	a6 = Fn8632(m, d, aH)
	a = m.M
	if a6 == 0 {
		Q = f
		R = P
		S = 0
		T = o
		U = 439
		V = aH
		W = l
		goto c
	}
	fx = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < fx {
		goto az
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = fy
	if fy != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
az:
	iH = *(*int32)(unsafe.Add(a, uint32(o)+4))
	iI = m.G32
	if iH == iI {
		goto b4
	}
	a7 = o
	aI = 0
	fD = -2147483646
	fE = dC
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aI
	fF = Fn8501(m, a7, fE, fD)
	a = m.M
	if aI == 0 {
		goto K
	}
	fG = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < fG {
		goto K
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = fH
	if fH != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
K:
	fI = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fI {
		goto aA
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fJ
	if fJ != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aA:
	fK = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < fK {
		goto aB
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = fL
	if fL != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
aB:
	fM = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < fM {
		goto aC
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = fN
	if fN != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
aC:
	if fF == 0 {
		goto b6
	}
	aK = g
	aL = c
	aM = e
	aN = b
	aO = f
	aP = h
	aQ = fF
	aR = l
	aS = i
	aT = d
	aU = j
	goto t
b4:
	cz = *(*int32)(unsafe.Add(a, uint32(o)+8))
	cA = *(*int32)(unsafe.Add(a, uint32(o)+12))
	fz = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < fz {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = fz + 1
b7:
	fA = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < fA {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = fA + 1
b8:
	fB = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fB {
		goto aD
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fC
	if fC != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aD:
	a7 = cz
	aI = cA
	fD = 3
	fE = b + 80
	goto b5
b6:
	p = g
	q = c
	r = e
	s = f
	t = h
	u = l
	v = i
	w = d
	x = j
	y = 439
	goto a
a6:
	cB = *(*int32)(unsafe.Add(a, uint32(F)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(F)+12))
	fX = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < fX {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = fX + 1
b9:
	fY = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < fY {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = fY + 1
ca:
	fZ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fZ {
		goto aE
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = f0
	if f0 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aE:
	f1 = b + 80
	a8 = cB
	aJ = cC
	f2 = 2
	goto a7
}
func Fn9288(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var by, e6, b, aO, aP, aQ, bz, e7, e8, bA, e9, bB, fa, bC, aR, bD int32
	var fb, bE, fc, bF, aS, bG, fd, bH, fe, bI, aT, bJ, ff, bK, fg, bL int32
	var aU, fh, ag, fi, fj, fk, ah, bM, bN, aV, bO, fl, ai, fm, bP, fn int32
	var fo, fp, aj, fq, bQ, fr, aW, bR, c, i, ak, aX, f, bS, bT, fs int32
	var aY, ft, R, bU, al, fu, fv, fw, am, bV, bW, an, bX, bY, ao, bZ int32
	var b0, ap, b1, b2, b3, b4, fx, fy, fz, b5, l, fA, b6, fB, b7, fC int32
	var fD, n, b8, b9, fE, fF, aZ, a0, ca, cb, cc, cd, S, J, ce, cf int32
	var fG, fH, aq, cg, ch, ci, cj, ck, cl, cm, fI, a1, fJ, T, cn, co int32
	var fK, fL, fM, cp, o, fN, cq, fO, cr, fP, fQ, p, cs, ct, fR, fS int32
	var a2, a3, cu, cv, cw, cx, K, U, cy, cz, fT, fU, ar, cA, cB, cC int32
	var cD, cE, cF, fV, cG, fW, a4, fX, V, cH, cI, fY, fZ, f0, cJ, q int32
	var f1, cK, f2, cL, f3, f4, r, cM, cN, f5, f6, a5, a6, cO, cP, cQ int32
	var cR, W, L, cS, cT, as, cU, cV, cW, cX, cY, cZ, c0, c1, c2, f7 int32
	var f8, f9, ga, gb, gc, gd, ge, gf, at, gg, c3, gh, c4, c5, d, c6 int32
	var gi, a7, gj, X, c7, c8, gk, gl, gm, c9, s, gn, gp, a8, a9, da int32
	var db, dc, dd, u, z, de, df, gq, gr, A, dg, e, dh, di, dj, dk int32
	var dl, dm, gs, gt, gu, gv, dn, do, dp, ba, au, bb, bc, dq, dr, bd int32
	var Y, be, ds, dt, du, dv, gw, gx, gy, gz, dw, dx, dy, dz, gA, bf int32
	var gB, Z, dA, dB, gC, gD, gE, dC, j, dD, dE, dF, gF, gG, gH, gI int32
	var gJ, gK, gL, aa, gM, gN, bg, bh, dG, dH, dI, dJ, N, dK, ab, dL int32
	var g, dM, dN, dO, dP, dQ, dR, av, gO, gP, gQ, gR, aw, dS, dT, dU int32
	var dV, O, gS, bi, B, gT, dW, bj, dX, bk, dY, gU, C, D, E, dZ int32
	var d0, h, gV, gW, gX, gY, d1, d2, d3, d4, gZ, g0, g1, g2, g3, d5 int32
	var d6, g4, bl, g5, ac, d7, d8, g6, g7, g8, d9, t, g9, ea, ha, eb int32
	var hb, hc, k, bm, ec, ed, P, ee, hd, he, bn, bo, ef, eg, eh, ei int32
	var ad, Q, ej, ek, ax, el, em, en, eo, ep, eq, er, es, ay, et, eu int32
	var ev, ew, ex, ey, az, aA, bp, bq, br, aB, bs, hf, hg, hh, aC, ez int32
	var eA, eB, ae, v, eC, eD, eE, aD, bt, bu, eF, eG, eH, eI, w, x int32
	var eJ, eK, eL, bv, hi, bw, aE, aF, aG, bx, eM, aH, F, aI, eN, eO int32
	var eP, eQ, eR, G, H, eS, y, I, eT, eU, aJ, eV, eW, aK, eX, eY int32
	var aL, eZ, e0, aM, e1, e2, aN, e3, e4, af int32
	var e5, hj, hk, hl int64
	_, _, _, _, _ = fk, fw, gb, gJ, g3
	by = 0
	e6 = m.G0
	b = e6 - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = by
	e5 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e5
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e5
	aO = m.G1
	hj = *(*int64)(unsafe.Add(a, uint32(aO)+uint32(_consts[185])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(aO)+uint32(_consts[186])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(aO)+uint32(_consts[187])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = hl
	if l3 == by {
		goto K
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aP < 0 {
		goto i
	}
	if aP == 0 {
		goto K
	}
	switch l2 {
	case 0:
		goto L
	case 1:
		goto aL
	default:
	}
aM:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	al = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = al + 79693
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = al + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = al + 106588
	fu = m.G16
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	fw = m.Env.PyErr_Format(m, fv, al+105968, b+48)
	a = m.M
e:
	am = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if am == 0 {
		goto j
	}
	bV = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bV {
		goto j
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = bW
	if bW != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
j:
	an = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if an == 0 {
		goto k
	}
	bX = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bX {
		goto k
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = bY
	if bY != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
k:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ao == 0 {
		goto l
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bZ {
		goto l
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = b0
	if b0 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
l:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if ap == 0 {
		goto m
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < b1 {
		goto m
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = b2
	if b2 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
m:
	b3 = m.G1
	Fn9133(m, b3+79688, 46, b3+3054)
	a = m.M
	af = 0
f:
	m.G0 = b + 176
	return af
c:
	eT = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eT {
		goto M
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eU
	if eU != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
M:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aJ == 0 {
		goto n
	}
	eV = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < eV {
		goto n
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eW
	if eW != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
n:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aK == 0 {
		goto o
	}
	eX = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eX {
		goto o
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = eY
	if eY != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
o:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aL == 0 {
		goto p
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < eZ {
		goto p
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = e0
	if e0 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
p:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aM == 0 {
		goto q
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < e1 {
		goto q
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = e2
	if e2 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
q:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aN == 0 {
		af = y
		goto f
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < e3 {
		af = y
		goto f
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = e4
	if e4 != 0 {
		af = y
		goto f
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	af = y
	goto f
b:
	eS = m.G1
	Fn9133(m, eS+79688, G, eS+3054)
	a = m.M
	y = 0
	I = H
	goto c
r:
	G = 73
	H = c
	goto b
s:
	fA = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[188])))
	fB = *(*int32)(unsafe.Add(a, uint32(l)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(fB)+72))
	if b7 == 0 {
		goto aN
	}
	fC = m.T0[b7].(func(*base.Module, int32, int32) int32)(m, l, b6)
	a = m.M
	n = fC
aO:
	if n != 0 {
		goto aP
	}
	bd = 73
	Y = l
	be = c
N:
	ds = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ds {
		goto O
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dt
	if dt != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
O:
	du = m.G1
	Fn9133(m, du+79688, bd, du+3054)
	a = m.M
	y = 0
	I = be
	goto c
aQ:
	b4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b4 == 0 {
		goto aR
	}
	fx = m.G20
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	fz = m.Env.PyErr_GivenExceptionMatches(m, b4, fy)
	a = m.M
	if fz == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aR:
	b5 = Fn9140(m, aY)
	a = m.M
	if b5 == 0 {
		goto r
	}
	l = b5
	goto s
t:
	f = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bS {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bS + 1
aS:
	bT = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[189])))
	aY = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[190])))
	ft = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, fs, aY, ft)
	a = m.M
	if R == 0 {
		goto aQ
	}
	bU = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bU {
		l = R
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bU + 1
	l = R
	goto s
K:
	if l2 != 1 {
		goto aM
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l1)))
	bO = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bO {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bO + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aV
	fl = m.G5
	ai = *(*int32)(unsafe.Add(a, uint32(fl)))
	if ai < 1073741824 {
		goto aU
	}
	fm = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fm
P:
	fo = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fo
	fp = m.G14
	aj = *(*int32)(unsafe.Add(a, uint32(fp)))
	if aj < 1073741824 {
		goto aV
	}
	fq = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fq
Q:
	aW = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aW
	bR = m.G5
	c = bR
	i = aW
	ak = bR
	aX = aW
	goto t
i:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ah == 0 {
		goto e
	}
	bM = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bM {
		goto e
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = bN
	if bN != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	goto e
L:
	e7 = m.G1
	e8 = Fn9283(m, l3, l1+l2<<2, b+144, b+112, l2, aP, e7+79693)
	a = m.M
	if e8 < 0 {
		goto i
	}
	bA = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bA != 0 {
		aR = bA
		goto aW
	}
	e9 = m.G5
	bB = *(*int32)(unsafe.Add(a, uint32(e9)))
	if 1073741823 < bB {
		goto aX
	}
	fa = m.G5
	*(*int32)(unsafe.Add(a, uint32(fa))) = bB + 1
aX:
	bC = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bC
	aR = bC
aW:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bD != 0 {
		aS = bD
		goto aY
	}
	fb = m.G5
	bE = *(*int32)(unsafe.Add(a, uint32(fb)))
	if 1073741823 < bE {
		goto aZ
	}
	fc = m.G5
	*(*int32)(unsafe.Add(a, uint32(fc))) = bE + 1
aZ:
	bF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bF
	aS = bF
aY:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bG != 0 {
		aT = bG
		goto a0
	}
	fd = m.G14
	bH = *(*int32)(unsafe.Add(a, uint32(fd)))
	if 1073741823 < bH {
		goto a1
	}
	fe = m.G14
	*(*int32)(unsafe.Add(a, uint32(fe))) = bH + 1
a1:
	bI = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bI
	aT = bI
a0:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bJ != 0 {
		aU = bJ
		goto a2
	}
	ff = m.G14
	bK = *(*int32)(unsafe.Add(a, uint32(ff)))
	if 1073741823 < bK {
		goto a3
	}
	fg = m.G14
	*(*int32)(unsafe.Add(a, uint32(fg))) = bK + 1
a3:
	bL = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bL
	aU = bL
a2:
	if l2 != 0 {
		c = aR
		i = aT
		ak = aS
		aX = aU
		goto t
	}
	fh = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if fh != 0 {
		c = aR
		i = aT
		ak = aS
		aX = aU
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	ag = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ag + 79693
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ag + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ag + 106588
	fi = m.G16
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	fk = m.Env.PyErr_Format(m, fj, ag+105968, b+80)
	a = m.M
	goto i
aL:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	bz = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bz {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bz + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aQ
	goto L
aU:
	bP = m.G5
	*(*int32)(unsafe.Add(a, uint32(bP))) = ai + 1
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bP
	if ai == 1073741823 {
		goto P
	}
	fn = m.G5
	*(*int32)(unsafe.Add(a, uint32(fn))) = ai + 2
	goto P
aV:
	bQ = m.G14
	*(*int32)(unsafe.Add(a, uint32(bQ))) = aj + 1
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bQ
	if aj == 1073741823 {
		goto Q
	}
	fr = m.G14
	*(*int32)(unsafe.Add(a, uint32(fr))) = aj + 2
	goto Q
aN:
	fD = m.Env.PyObject_GetAttr(m, l, b6)
	a = m.M
	n = fD
	goto aO
u:
	G = 74
	H = c
	goto b
v:
	G = 76
	H = c
	goto b
R:
	eR = m.G1
	Fn9133(m, eR+79688, eP, eR+3054)
	a = m.M
	y = 0
	I = eQ
	goto c
g:
	if F == 0 {
		goto w
	}
	eN = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eN {
		goto w
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = eO
	if eO != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
w:
	y = aH
	I = aI
	goto c
S:
	if 1073741823 < bw {
		aH = aE
		F = aF
		aI = aG
		goto g
	}
	eM = bw + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = eM
	if eM != 0 {
		aH = aE
		F = aF
		aI = aG
		goto g
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
	aH = aE
	F = aF
	aI = aG
	goto g
T:
	hi = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = hi
	aE = 0
	aF = eK
	aG = eL
	bx = bv
	goto S
a:
	eJ = m.G1
	Fn9133(m, eJ+79688, x, eJ+3054)
	a = m.M
	eK = w
	eL = d
	bv = e
	goto T
U:
	w = 0
	x = 81
	goto a
V:
	eF = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eF {
		goto W
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = eG
	if eG != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
W:
	eH = m.G1
	Fn9133(m, eH+79688, eE, eH+3054)
	a = m.M
	eI = 0
	if bu != 0 {
		eK = eI
		eL = bt
		bv = bu
		goto T
	}
	y = eI
	I = bt
	goto c
X:
	if dv == 0 {
		goto Y
	}
	gw = m.G26
	if i == gw {
		goto Z
	}
	gx = m.G14
	if i == gx {
		goto Z
	}
	gy = m.G5
	if i != gy {
		goto a5
	}
Z:
	gz = m.G26
	dy = base.B2i32(i == gz)
a6:
	if dy != 0 {
		goto a7
	}
	ae = 0
	v = e
x:
	eC = *(*int32)(unsafe.Add(a, uint32(v)))
	if eC <= 1073741823 {
		goto a8
	}
	aH = v
	F = ae
	aI = d
	goto g
aP:
	b8 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b8 {
		goto aa
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b9
	if b9 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aa:
	fE = *(*int32)(unsafe.Add(a, uint32(n)+4))
	fF = m.G32
	if fE == fF {
		goto a9
	}
	S = n
	J = 0
	ce = b + 144 | 4
	cf = -2147483645
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = f
	fG = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = fH
	aq = Fn9126(m, S, ce, cf)
	a = m.M
	if J == 0 {
		goto y
	}
	cg = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cg {
		goto y
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ch
	if ch != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
y:
	ci = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ci {
		goto ab
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cj
	if cj != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ab:
	if aq == 0 {
		goto r
	}
	ck = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ck {
		goto ac
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cl
	if cl != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
ac:
	cm = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[189])))
	a1 = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[190])))
	fJ = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	T = m.Env.X_PyDict_GetItem_KnownHash(m, fI, a1, fJ)
	a = m.M
	if T == 0 {
		goto bb
	}
	cn = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cn {
		o = T
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = cn + 1
	o = T
ad:
	fN = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[188])))
	fO = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(fO)+72))
	if cr == 0 {
		goto bc
	}
	fP = m.T0[cr].(func(*base.Module, int32, int32) int32)(m, o, cq)
	a = m.M
	p = fP
bd:
	if p != 0 {
		goto be
	}
	ba = 74
	au = o
	bb = 0
	bc = c
bf:
	dq = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dq {
		goto ae
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dr
	if dr != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
ae:
	if bb == 0 {
		eP = ba
		eQ = bc
		goto R
	}
	bd = ba
	Y = bb
	be = bc
	goto N
a9:
	aZ = *(*int32)(unsafe.Add(a, uint32(n)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ca = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < ca {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = ca + 1
bg:
	cb = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < cb {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = cb + 1
bh:
	cc = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cc {
		goto af
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cd
	if cd != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
af:
	S = aZ
	J = a0
	ce = b + 144
	cf = 4
	goto ba
bb:
	co = m.Env.PyErr_Occurred(m)
	a = m.M
	if co == 0 {
		goto bi
	}
	fK = m.G20
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	fM = m.Env.PyErr_GivenExceptionMatches(m, co, fL)
	a = m.M
	if fM == 0 {
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bi:
	cp = Fn9140(m, a1)
	a = m.M
	if cp == 0 {
		goto u
	}
	o = cp
	goto ad
bc:
	fQ = m.Env.PyObject_GetAttr(m, o, cq)
	a = m.M
	p = fQ
	goto bd
be:
	cs = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cs {
		goto ag
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ct
	if ct != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ag:
	fR = *(*int32)(unsafe.Add(a, uint32(p)+4))
	fS = m.G32
	if fR == fS {
		goto bj
	}
	K = 0
	U = p
	cy = b + 144 | 4
	cz = -2147483643
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = f
	fT = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = fU
	ar = Fn9126(m, U, cy, cz)
	a = m.M
	if K == 0 {
		goto z
	}
	cA = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cA {
		goto z
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cB
	if cB != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
z:
	cC = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cC {
		goto ah
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cD
	if cD != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ah:
	if ar == 0 {
		goto u
	}
	cE = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cE {
		goto ai
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = cF
	if cF != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
ai:
	fV = m.G5
	if c == fV {
		goto bl
	}
	cG = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[189])))
	a4 = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[193])))
	fX = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, fW, a4, fX)
	a = m.M
	if V == 0 {
		goto bm
	}
	cH = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cH {
		q = V
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = cH + 1
	q = V
aj:
	f1 = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[194])))
	f2 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(f2)+72))
	if cL == 0 {
		goto bn
	}
	f3 = m.T0[cL].(func(*base.Module, int32, int32) int32)(m, q, cK)
	a = m.M
	r = f3
bo:
	if r != 0 {
		goto bp
	}
	eE = 76
	aD = q
	bt = c
	bu = 0
	goto V
bj:
	a2 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cu = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < cu {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = cu + 1
bq:
	cv = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < cv {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = cv + 1
br:
	cw = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cw {
		goto ak
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cx
	if cx != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ak:
	K = a3
	U = a2
	cy = b + 144
	cz = 6
	goto bk
d:
	c6 = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[189])))
	a7 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[195])))
	gj = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	X = m.Env.X_PyDict_GetItem_KnownHash(m, gi, a7, gj)
	a = m.M
	if X == 0 {
		goto bs
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < c7 {
		s = X
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = c7 + 1
	s = X
al:
	gn = *(*int32)(unsafe.Add(a, uint32(s)+4))
	gp = m.G32
	if gn == gp {
		goto bt
	}
	u = 0
	z = s
	de = b + 144 | 4
	df = -2147483643
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aX
	gq = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gq
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = u
	gr = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[196])))
	if A == 0 {
		goto bv
	}
	dg = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dg {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = dg + 1
bw:
	e = m.Env.PyObject_Vectorcall(m, z, de, df, A)
	a = m.M
	if u == 0 {
		goto A
	}
	dh = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dh {
		goto A
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = di
	if di != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
A:
	dj = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dj {
		goto am
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dk
	if dk != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
am:
	dl = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dl {
		goto an
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dm
	if dm != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
an:
	if e != 0 {
		goto bx
	}
	eP = 79
	eQ = d
	goto R
ao:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = c5
	goto d
bl:
	c0 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+56))
	if c1 == 0 {
		goto by
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+4))
	if c2 != 0 {
		goto bz
	}
by:
	f7 = *(*int32)(unsafe.Add(a, uint32(c0)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = f7
	f8 = m.G1
	f9 = m.G16
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	gb = m.Env.PyErr_Format(m, ga, f8+71074, b)
	a = m.M
	gc = m.G5
	G = 78
	H = gc
	goto b
bm:
	cI = m.Env.PyErr_Occurred(m)
	a = m.M
	if cI == 0 {
		goto bA
	}
	fY = m.G20
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	f0 = m.Env.PyErr_GivenExceptionMatches(m, cI, fZ)
	a = m.M
	if f0 == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bA:
	cJ = Fn9140(m, a4)
	a = m.M
	if cJ == 0 {
		goto v
	}
	q = cJ
	goto aj
bn:
	f4 = m.Env.PyObject_GetAttr(m, q, cK)
	a = m.M
	r = f4
	goto bo
bp:
	cM = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cM {
		goto ap
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cN
	if cN != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ap:
	f5 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	f6 = m.G32
	if f5 == f6 {
		goto bB
	}
	W = r
	L = 0
	cS = b + 148
	cT = -2147483647
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = L
	as = Fn9126(m, W, cS, cT)
	a = m.M
	if L == 0 {
		goto B
	}
	cU = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cU {
		goto B
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cV
	if cV != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
B:
	cW = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cW {
		goto aq
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cX
	if cX != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aq:
	if as == 0 {
		goto v
	}
	cY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cY {
		d = as
		goto d
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cZ
	if cZ == 0 {
		c5 = as
		goto ao
	}
	d = as
	goto d
bB:
	a5 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	cO = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < cO {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = cO + 1
bD:
	cP = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < cP {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = cP + 1
bE:
	cQ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cQ {
		goto ar
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cR
	if cR != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ar:
	W = a5
	L = a6
	cS = b + 144
	cT = 2
	goto bC
bz:
	gd = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[197])))
	gf = m.G5
	at = m.T0[c2].(func(*base.Module, int32, int32) int32)(m, f, ge)
	a = m.M
	if at == 0 {
		G = 78
		H = gf
		goto b
	}
	gg = m.G5
	c3 = *(*int32)(unsafe.Add(a, uint32(gg)))
	if 1073741823 < c3 {
		d = at
		goto d
	}
	gh = m.G5
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(gh))) = c4
	if c4 != 0 {
		d = at
		goto d
	}
	c5 = at
	goto ao
bs:
	c8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c8 == 0 {
		goto as
	}
	gk = m.G20
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	gm = m.Env.PyErr_GivenExceptionMatches(m, c8, gl)
	a = m.M
	if gm != 0 {
		goto bF
	}
	G = 79
	H = d
	goto b
as:
	c9 = Fn9140(m, a7)
	a = m.M
	if c9 != 0 {
		s = c9
		goto al
	}
	G = 79
	H = d
	goto b
bF:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto as
bt:
	a8 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	da = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < da {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = da + 1
bG:
	db = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < db {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = db + 1
bH:
	dc = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dc {
		goto at
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dd
	if dd != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
at:
	u = a9
	z = a8
	de = b + 144
	df = 6
	goto bu
bv:
	dp = 79
	if u == 0 {
		bd = dp
		Y = z
		be = d
		goto N
	}
	ba = dp
	au = u
	bb = z
	bc = d
	goto bf
bx:
	gs = m.G26
	if f == gs {
		goto au
	}
	gt = m.G14
	if f == gt {
		goto au
	}
	gu = m.G5
	if f != gu {
		goto bI
	}
au:
	gv = m.G26
	dv = base.B2i32(f == gv)
	goto X
bI:
	dn = 0
	do = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if dn <= do {
		dv = do
		goto X
	}
	w = dn
	x = 81
	goto a
av:
	eE = 81
	aD = j
	bt = d
	bu = e
	goto V
bJ:
	Fn9291(m, O, D, C, E)
	a = m.M
	w = aB
	x = bs
	goto a
C:
	Fn9101(m, br)
	a = m.M
	Fn9101(m, bq)
	a = m.M
	hf = m.G15
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	hh = Fn9290(m, O, hg)
	a = m.M
	if hh == 0 {
		goto bJ
	}
	aC = *(*int32)(unsafe.Add(a, uint32(O)+88))
	ez = 0
	*(*int32)(unsafe.Add(a, uint32(O)+88)) = ez
	if aC == ez {
		goto D
	}
	eA = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < eA {
		goto D
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = eB
	if eB != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
D:
	Fn9291(m, O, D, C, E)
	a = m.M
	ae = aB
	v = e
	goto x
aw:
	bp = 0
	bq = bp
	br = bp
	aB = bp
	bs = 83
	goto C
h:
	bq = az
	br = 0
	aB = h
	bs = aA
	goto C
ax:
	if d5 != 0 {
		goto bK
	}
	ay = e
E:
	if D == 0 {
		goto F
	}
	et = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < et {
		goto F
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eu
	if eu != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
F:
	if C == 0 {
		goto G
	}
	ev = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ev {
		goto G
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ew
	if ew != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
G:
	if E == 0 {
		goto H
	}
	ex = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ex {
		goto H
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ey
	if ey != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
H:
	ae = h
	v = ay
	goto x
bL:
	gZ = *(*int32)(unsafe.Add(a, uint32(dZ)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = gZ
	g0 = m.G1
	g1 = m.G16
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	g3 = m.Env.PyErr_Format(m, g2, g0+38401, b+16)
	a = m.M
	goto aw
bM:
	d3 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < d3 {
		w = aw
		x = av
		goto a
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = d4
	if d4 != 0 {
		w = aw
		x = av
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	w = aw
	x = av
	goto a
Y:
	O = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	gS = *(*int32)(unsafe.Add(a, uint32(O)+92))
	bi = gS
bN:
	B = *(*int32)(unsafe.Add(a, uint32(bi)))
	if B == 0 {
		goto bO
	}
	gT = m.G5
	if B != gT {
		goto bP
	}
bO:
	dW = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	if dW != 0 {
		bi = dW
		goto bN
	}
	bj = 0
	C = bj
	D = bj
	E = bj
bQ:
	dZ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)+112))
	if d0 == 0 {
		goto bL
	}
	h = m.T0[d0].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if h != 0 {
		goto bR
	}
	Fn9289(m)
	a = m.M
	goto aw
a5:
	dw = 0
	dx = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if dw <= dx {
		dy = dx
		goto a6
	}
	w = dw
	x = 81
	goto a
a7:
	dz = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[189])))
	bf = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[198])))
	gB = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, gA, bf, gB)
	a = m.M
	if Z == 0 {
		goto bS
	}
	dA = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dA {
		j = Z
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = dA + 1
	j = Z
ay:
	dD = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+56))
	if dE == 0 {
		goto bT
	}
	dF = *(*int32)(unsafe.Add(a, uint32(dE)+4))
	if dF != 0 {
		goto bU
	}
bT:
	gF = *(*int32)(unsafe.Add(a, uint32(dD)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = gF
	gG = m.G1
	gH = m.G16
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	gJ = m.Env.PyErr_Format(m, gI, gG+71074, b+32)
	a = m.M
	goto av
bS:
	dB = m.Env.PyErr_Occurred(m)
	a = m.M
	if dB == 0 {
		goto bV
	}
	gC = m.G20
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	gE = m.Env.PyErr_GivenExceptionMatches(m, dB, gD)
	a = m.M
	if gE == 0 {
		goto U
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bV:
	dC = Fn9140(m, bf)
	a = m.M
	if dC == 0 {
		goto U
	}
	j = dC
	goto ay
bU:
	gK = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[199])))
	aa = m.T0[dF].(func(*base.Module, int32, int32) int32)(m, f, gL)
	a = m.M
	if aa == 0 {
		goto av
	}
	gM = *(*int32)(unsafe.Add(a, uint32(j)+4))
	gN = m.G32
	if gM == gN {
		goto bW
	}
	N = 0
	dK = b + 148
	ab = j
	dL = -2147483647
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = N
	g = Fn9126(m, ab, dK, dL)
	a = m.M
	if N == 0 {
		goto I
	}
	dM = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dM {
		goto I
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dN
	if dN != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
I:
	dO = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dO {
		goto az
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dP
	if dP != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
az:
	dQ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dQ {
		goto aA
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dR
	if dR != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aA:
	av = 81
	if g != 0 {
		goto bY
	}
	w = 0
	x = av
	goto a
bW:
	bg = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(j)+12))
	dG = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < dG {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = dG + 1
bZ:
	dH = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < dH {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = dH + 1
b0:
	dI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dI {
		goto aB
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dJ
	if dJ != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aB:
	N = bh
	dK = b + 144
	ab = bg
	dL = 2
	goto bX
bY:
	gO = m.G26
	if g == gO {
		goto aC
	}
	gP = m.G14
	if g == gP {
		goto aC
	}
	gQ = m.G5
	if g != gQ {
		goto b1
	}
aC:
	gR = m.G26
	dT = base.B2i32(g == gR)
b2:
	dU = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dU {
		goto aD
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dV
	if dV != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aD:
	if dT != 0 {
		goto Y
	}
	ae = 0
	v = e
	goto x
b1:
	aw = 0
	dS = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if dS < aw {
		goto bM
	}
	dT = dS
	goto b2
bP:
	dX = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dX {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = dX + 1
b3:
	bk = *(*int32)(unsafe.Add(a, uint32(B)+4))
	dY = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < dY {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = dY + 1
b4:
	gU = m.Env.PyException_GetTraceback(m, B)
	a = m.M
	C = B
	D = bk
	E = gU
	goto bQ
bR:
	gV = m.G26
	if h == gV {
		goto aE
	}
	gW = m.G14
	if h == gW {
		goto aE
	}
	gX = m.G5
	if h != gX {
		goto b5
	}
aE:
	gY = m.G26
	d5 = base.B2i32(h == gY)
	goto ax
b5:
	d1 = 0
	d2 = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if d1 <= d2 {
		d5 = d2
		goto ax
	}
	az = d1
	aA = 84
	goto h
aF:
	az = 0
	aA = 85
	goto h
bK:
	d6 = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[189])))
	bl = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[200])))
	g5 = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	ac = m.Env.X_PyDict_GetItem_KnownHash(m, g4, bl, g5)
	a = m.M
	if ac == 0 {
		goto b6
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < d7 {
		t = ac
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = d7 + 1
	t = ac
aG:
	g9 = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[201])))
	ha = *(*int32)(unsafe.Add(a, uint32(t)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(ha)+72))
	if eb == 0 {
		goto b7
	}
	hb = m.T0[eb].(func(*base.Module, int32, int32) int32)(m, t, ea)
	a = m.M
	k = hb
b8:
	bm = 85
	if k != 0 {
		goto b9
	}
	bq = 0
	br = t
	aB = h
	bs = bm
	goto C
b6:
	d8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d8 == 0 {
		goto ca
	}
	g6 = m.G20
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	g8 = m.Env.PyErr_GivenExceptionMatches(m, d8, g7)
	a = m.M
	if g8 == 0 {
		goto aF
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ca:
	d9 = Fn9140(m, bl)
	a = m.M
	if d9 == 0 {
		goto aF
	}
	t = d9
	goto aG
b7:
	hc = m.Env.PyObject_GetAttr(m, t, ea)
	a = m.M
	k = hc
	goto b8
b9:
	ec = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ec {
		goto aH
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ed
	if ed != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aH:
	P = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if P == 0 {
		az = k
		aA = bm
		goto h
	}
	ee = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ee {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ee + 1
cb:
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = h
	hd = *(*int32)(unsafe.Add(a, uint32(k)+4))
	he = m.G32
	if hd == he {
		goto cc
	}
	ad = k
	Q = 0
	ej = b + 148
	ek = -2147483646
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = Q
	ax = Fn9126(m, ad, ej, ek)
	a = m.M
	if Q == 0 {
		goto J
	}
	el = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < el {
		goto J
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = em
	if em != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
J:
	en = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < en {
		goto aI
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = eo
	if eo != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aI:
	ep = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ep {
		goto aJ
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = eq
	if eq != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aJ:
	if ax != 0 {
		goto ce
	}
	az = 0
	aA = bm
	goto h
cc:
	bn = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ef = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < ef {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = ef + 1
cf:
	eg = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < eg {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = eg + 1
cg:
	eh = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eh {
		goto aK
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ei
	if ei != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aK:
	ad = bn
	Q = bo
	ej = b + 144
	ek = 3
	goto cd
ce:
	er = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < er {
		ay = ax
		goto E
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = es
	if es != 0 {
		ay = ax
		goto E
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	ay = ax
	goto E
a8:
	eD = eC + 1
	*(*int32)(unsafe.Add(a, uint32(v))) = eD
	bw = eD
	aE = v
	aF = ae
	aG = d
	bx = v
	goto S
}
func Fn12124(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fQ, b, cq, fR, a6, cr, bE, cs, bF, ct, fS, fT, bG, cu, bH, cv int32
	var a7, fU, fV, fW, fX, fY, cw, bI, bJ, cx, fZ, cy, cz, bK, ag, ah int32
	var f0, f1, f2, f3, cA, j, cB, f4, bL, cC, f5, f6, a8, f7, bM, cD int32
	var cE, f8, f9, a9, ba, cF, cG, ga, gb, ay, bN, cH, gc, az, cI, gd int32
	var ge, bb, bc, cJ, gf, gg, cK, cL, cM, bd, gh, cN, cO, cP, be, bO int32
	var x, cQ, e, o, h, p, i, q, d, P, c, Q, f, r, g, s int32
	var v, t, gi, gj, cR, gk, bP, cS, bQ, cT, bR, cU, bS, cV, cW, gl int32
	var gm, gn, cX, cY, cZ, c0, gp, gq, ai, gr, bT, aA, bU, c1, bV, c2 int32
	var c3, c4, c5, aB, c6, bW, bX, bY, gs, gt, bZ, c7, c8, gu, c9, gv int32
	var gw, aC, da, bf, db, dc, gx, gy, dd, gz, de, df, gA, gB, gC, gD int32
	var dg, dh, gE, gF, di, gG, dj, gH, dk, gI, gJ, dl, dm, gK, gL, dn int32
	var gM, do, dp, dq, gN, dr, ds, gO, gP, dt, gQ, du, dv, gR, gS, dw int32
	var dx, gT, dy, gU, dz, gV, dA, gW, gX, gY, gZ, g0, g1, g2, g3, g4 int32
	var g5, L, b0, k, dB, dC, I, g6, g7, dD, g8, g9, ha, bg, b1, dE int32
	var dF, dG, dH, dI, aD, dJ, b2, b3, b4, hb, hc, b5, dK, hd, he, b6 int32
	var dL, hf, hg, b7, R, dM, dN, S, hh, b8, dO, hi, hj, dP, hk, dQ int32
	var dR, dS, dT, dU, w, N, hl, b9, dV, hm, hn, dW, ho, dX, ca, hp int32
	var dY, hq, aE, hr, hs, dZ, d0, d1, d2, ht, d3, d4, hu, hv, hw, hx int32
	var d5, hy, hz, hA, hB, hC, cb, T, hD, cc, d6, hE, hF, d7, hG, d8 int32
	var d9, ea, eb, ec, O, aj, ed, l, K, ee, ef, eg, eh, ei, ej, hH int32
	var hI, ak, cd, ek, el, em, hJ, hK, hL, hM, hN, hO, hP, hQ, en, eo int32
	var hR, al, J, ep, eq, hS, er, hT, hU, hV, hW, aF, ce, es, et, hX int32
	var eu, hY, hZ, h0, h1, h2, ev, h3, ew, h4, aG, ex, h5, ey, ez, h6 int32
	var h7, am, cf, eA, eB, eC, h8, h9, ia, ib, ic, id, ie, ig, eD, eE int32
	var ih, an, n, eF, eG, ii, eH, eI, ij, ik, il, im, eJ, in, eK, cg int32
	var eL, eM, eN, u, io, ip, aH, ch, eO, ci, eP, eQ, eR, eS, aI, eT int32
	var eU, cj, ck, cl, iq, ir, cm, eV, eW, is, eX, it, iu, aJ, eY, bh int32
	var eZ, e0, e1, e2, e3, e4, e5, bi, bj, bk, bl, iv, cn, e6, iw, ix int32
	var bm, e7, e8, iy, co, e9, iz, iA, bn, fa, fb, fc, fd, fe, ff, fg int32
	var bo, bp, bq, br, bs, bt, bu, bv, bw, bx, ao, ap, aq, ar, as, at int32
	var au, av, aw, ax, fh, fi, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT int32
	var aU, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, fj, fk, y, z int32
	var A, B, C, D, E, F, G, H, fl, aV, aW, af, aX, aY, aZ, by int32
	var a0, a1, a2, fm, fn, fo, fp, fq, fr, fs, ft, fu, fv, fw, fx, fy int32
	var fz, fA, fB, bz, fC, fD, bA, fE, fF, a3, bB, iB, iC, iD, bC, fG int32
	var fH, bD, fI, fJ, fK, a4, a5 int32
	var iE, iF, iG, fL, fM, iH, iI, fN, fO int64
	var fP, cp, iJ, iK, iL, iM, iN float64
	_, _, _, _ = fW, g4, hC, iD
	fQ = m.G0
	b = fQ - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	cq = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fR
	iE = *(*int64)(unsafe.Add(a, uint32(cq)+uint32(_consts[203])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = iE
	if l3 == 0 {
		goto Q
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a6 < 0 {
		goto j
	}
	if a6 == 0 {
		goto Q
	}
	cr = l1 + l2<<2
	switch l2 {
	case 0:
		goto aB
	case 1:
		goto R
	case 2:
		goto aC
	default:
	}
aD:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	a7 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a7 + 17807
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a7 + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a7 + 29034
	fU = m.G16
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	fW = m.Env.PyErr_Format(m, fV, a7+105968, b+32)
	a = m.M
k:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bD == 0 {
		goto w
	}
	fI = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < fI {
		goto w
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = fJ
	if fJ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
w:
	fK = m.G1
	Fn11719(m, fK+17789, 1787, fK+1278)
	a = m.M
	a4 = 0
	a5 = b
l:
	m.G0 = a5 + 112
	return a4
j:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bC == 0 {
		goto k
	}
	fG = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < fG {
		goto k
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = fH
	if fH != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
	goto k
e:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	bB = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bB + 17807
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bB + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bB + 29034
	iB = m.G16
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	iD = m.Env.PyErr_Format(m, iC, bB+105968, b+64)
	a = m.M
	goto j
aE:
	a3 = ag + 2
	goto e
aF:
	a3 = ag + 3
	goto e
m:
	j = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cB {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = cB + 1
aG:
	f4 = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[204])))
	cC = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < cC {
		a8 = bL
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = cC + 1
	f5 = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[204])))
	a8 = f6
aH:
	f7 = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[205])))
	cD = *(*int32)(unsafe.Add(a, uint32(bM)))
	if cD <= 1073741823 {
		goto aI
	}
	a9 = bM
	ba = a8
aJ:
	cF = *(*int32)(unsafe.Add(a, uint32(ba)))
	if cF <= 1073741823 {
		goto aK
	}
	ay = a9
	bN = ba
aL:
	cH = *(*int32)(unsafe.Add(a, uint32(ay)))
	if cH <= 1073741823 {
		goto aM
	}
	bb = ay
	bc = ay
S:
	cJ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	gf = m.G11
	if cJ == gf {
		goto aN
	}
	gg = m.G13
	if cJ != gg {
		goto aO
	}
aN:
	cK = 0
	cL = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cL {
		be = cK
		bO = cK
		x = j
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = cL + 1
	cM = 0
	be = cM
	bO = cM
	x = j
T:
	cQ = 0
	o = bb
	p = cQ
	q = cQ
	P = a8
	Q = a9
	r = bN
	s = bc
	t = bO
	e = o
	h = p
	i = q
	d = P
	c = Q
	f = r
	g = s
	v = t
b:
	if be != 0 {
		goto aP
	}
	gi = *(*int32)(unsafe.Add(a, uint32(x)+4))
	gj = m.G11
	cR = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if gi != gj {
		goto aQ
	}
	if cR <= v {
		goto n
	}
	gk = *(*int32)(unsafe.Add(a, uint32(x)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(gk+v<<2)))
	cS = *(*int32)(unsafe.Add(a, uint32(bP)))
	if cS < 1073741824 {
		bR = bP
		cU = cS
		goto U
	}
	bS = bP
V:
	l = bS
	K = v + 1
aR:
	if h == 0 {
		goto x
	}
	ee = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ee {
		goto x
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ef
	if ef != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
x:
	eg = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eg {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = eg + 1
aS:
	if i == 0 {
		goto y
	}
	eh = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eh {
		goto y
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ei
	if ei != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
y:
	ej = *(*int32)(unsafe.Add(a, uint32(g)+4))
	hH = m.G27
	hI = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[206])))
	if ej != hH {
		goto aT
	}
	cd = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if cd&1 == 0 {
		goto aU
	}
	ek = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ek {
		J = ak
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = ek + 1
	J = ak
W:
	ep = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ep {
		goto X
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eq
	if eq != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
X:
	hS = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[207])))
	if l == er {
		goto Y
	}
	hT = m.G5
	if l == hT {
		goto o
	}
	hU = *(*int32)(unsafe.Add(a, uint32(l)+4))
	hV = m.G33
	if hU != hV {
		goto aV
	}
	hW = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if hW != 1 {
		goto o
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l)+16))
	ce = aF & 32
	es = int32(uint32(aF)>>2) & 7
	if es == 1 {
		goto aW
	}
	if es != 2 {
		goto aX
	}
	if ce == 0 {
		goto aY
	}
	if aF&64 != 0 {
		goto aZ
	}
	et = 28
a0:
	hX = int32(*(*uint16)(unsafe.Add(a, uint32(l+et))))
	aG = hX
p:
	if aG != 48 {
		goto o
	}
Y:
	ez = *(*int32)(unsafe.Add(a, uint32(e)+4))
	h6 = m.G27
	h7 = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[206])))
	if ez != h6 {
		goto a1
	}
	cf = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cf&1 == 0 {
		goto a2
	}
	eA = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < eA {
		n = am
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = eA + 1
	n = am
Z:
	eF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eF {
		goto aa
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eG
	if eG != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aa:
	ii = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[204])))
	if f == eH {
		goto ab
	}
	eI = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ij = m.G27
	if eI != ij {
		goto a3
	}
	ik = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if ik&-6 != 10 {
		goto a4
	}
	il = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cg = base.B2i32(il == 1)
ac:
	if cg != 0 {
		goto ab
	}
a4:
	u = f
z:
	io = m.G5
	if c == io {
		goto ad
	}
	ip = m.G5
	if n == ip {
		goto ad
	}
	if n == c {
		o = n
		p = l
		q = g
		r = u
		s = J
		t = K
		e = o
		h = p
		i = q
		f = r
		g = s
		v = t
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aH != ch {
		goto a5
	}
	aI = int32(uint32(aH) >> 3)
a6:
	if aI == 0 {
		o = n
		p = l
		q = g
		r = u
		s = J
		t = K
		e = o
		h = p
		i = q
		f = r
		g = s
		v = t
		goto b
	}
	if aI == 1 {
		goto a7
	}
	eT = aI << 2
	eU = 8
	cj = n + eT + eU
	ck = aI
	cl = c + eT + eU
a8:
	iq = *(*int32)(unsafe.Add(a, uint32(cj)))
	ir = *(*int32)(unsafe.Add(a, uint32(cl)))
	cm = iq - ir
	if uint32(ck) < 2 {
		aJ = cm
		goto ae
	}
	eV = -4
	if cm == 0 {
		cj = cj + eV
		ck = ck + -1
		cl = cl + eV
		goto a8
	}
	aJ = cm
ae:
	if aJ == 0 {
		o = n
		p = l
		q = g
		r = u
		s = J
		t = K
		e = o
		h = p
		i = q
		f = r
		g = s
		v = t
		goto b
	}
	if aH&2 != 0 {
		goto a9
	}
	eY = aJ
ba:
	bh = eY
A:
	eZ = base.B2i32(0 < bh)
bb:
	if eZ == 0 {
		o = n
		p = l
		q = g
		r = u
		s = J
		t = K
		e = o
		h = p
		i = q
		f = r
		g = s
		v = t
		goto b
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < e0 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = e0 + 1
bc:
	e1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e1 {
		goto af
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = e2
	if e2 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
af:
	e3 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < e3 {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = e3 + 1
bd:
	e4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < e4 {
		o = n
		p = l
		q = g
		P = u
		Q = n
		r = u
		s = J
		t = K
		e = o
		h = p
		i = q
		d = P
		c = Q
		f = r
		g = s
		v = t
		goto b
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = e5
	if e5 != 0 {
		o = n
		p = l
		q = g
		P = u
		Q = n
		r = u
		s = J
		t = K
		e = o
		h = p
		i = q
		d = P
		c = Q
		f = r
		g = s
		v = t
		goto b
	}
	fc = n
	fd = d
	fe = n
	ff = u
	fg = u
be:
	m.Env.X_Py_Dealloc(m, fd)
	a = m.M
	o = fc
	p = l
	q = g
	P = fg
	Q = fe
	r = ff
	s = J
	t = K
	e = o
	h = p
	i = q
	d = P
	c = Q
	f = r
	g = s
	v = t
	goto b
ag:
	cw = (2 - l2) & 3
	if cw == 0 {
		bK = l2
		goto bf
	}
	bI = l2
	bJ = b + 104 + l2<<2
	cx = cw
bg:
	fZ = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if fZ == 0 {
		a3 = bI
		goto e
	}
	cy = bI + 1
	cz = cx + -1
	if cz != 0 {
		bI = cy
		bJ = bJ + 4
		cx = cz
		goto bg
	}
	bK = cy
bf:
	if uint32(l2+1) < 3 {
		goto m
	}
	ag = bK
	ah = b + 104 + bK<<2
bh:
	f0 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if f0 == 0 {
		a3 = ag
		goto e
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(ah+4)))
	if f1 != 0 {
		goto bi
	}
	a3 = ag + 1
	goto e
aB:
	fX = m.G1
	fY = Fn11904(m, l3, cr, b+88, b+104, l2, a6, fX+17807)
	a = m.M
	if fY < 0 {
		goto j
	}
	goto ag
Q:
	if l2 != 2 {
		goto aD
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l1)))
	cu = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < cu {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = cu + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < cv {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = cv + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bH
	goto m
R:
	bF = *(*int32)(unsafe.Add(a, uint32(l1)))
	ct = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < ct {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = ct + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bF
	fS = m.G1
	fT = Fn11904(m, l3, cr, b+88, b+104, l2, a6, fS+17807)
	a = m.M
	if fT < 0 {
		goto j
	}
	if 1 < uint32(l2) {
		goto m
	}
	goto ag
aC:
	bE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < cs {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = cs + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bE
	goto R
bi:
	f2 = *(*int32)(unsafe.Add(a, uint32(ah+8)))
	if f2 == 0 {
		goto aE
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(ah+12)))
	if f3 == 0 {
		goto aF
	}
	cA = ag + 4
	if cA != 2 {
		ag = cA
		ah = ah + 16
		goto bh
	}
	goto m
aI:
	*(*int32)(unsafe.Add(a, uint32(bM))) = cD + 1
	cE = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[204])))
	f9 = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[205])))
	a9 = f9
	ba = f8
	goto aJ
aK:
	*(*int32)(unsafe.Add(a, uint32(ba))) = cF + 1
	cG = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[205])))
	gb = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[204])))
	ay = ga
	bN = gb
	goto aL
aM:
	*(*int32)(unsafe.Add(a, uint32(ay))) = cH + 1
	gc = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[205])))
	cI = *(*int32)(unsafe.Add(a, uint32(az)))
	if !(cI <= 1073741823) {
		bb = az
		bc = az
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = cI + 1
	gd = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[205])))
	bb = az
	bc = ge
	goto S
ah:
	if a2 == 0 {
		goto B
	}
	fm = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < fm {
		goto B
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = fn
	if fn != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
B:
	if a0 == 0 {
		goto C
	}
	fo = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fo {
		goto C
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fp
	if fp != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
C:
	if aX == 0 {
		goto D
	}
	fq = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fq {
		goto D
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = fr
	if fr != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
D:
	if aV == 0 {
		goto E
	}
	fs = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < fs {
		goto E
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = ft
	if ft != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
E:
	if aZ == 0 {
		goto F
	}
	fu = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fu {
		goto F
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fv
	if fv != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
F:
	if aY == 0 {
		goto G
	}
	fw = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fw {
		goto G
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = fx
	if fx != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
G:
	if a1 == 0 {
		goto H
	}
	fy = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fy {
		goto H
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = fz
	if fz != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
H:
	fA = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < fA {
		goto ai
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = fB
	if fB != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
ai:
	bz = *(*int32)(unsafe.Add(a, uint32(af)+104))
	if bz == 0 {
		goto I
	}
	fC = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < fC {
		goto I
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = fD
	if fD != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
I:
	bA = *(*int32)(unsafe.Add(a, uint32(af)+108))
	if bA == 0 {
		a4 = aW
		a5 = af
		goto l
	}
	fE = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < fE {
		a4 = aW
		a5 = af
		goto l
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = fF
	if fF != 0 {
		a4 = aW
		a5 = af
		goto l
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
	a4 = aW
	a5 = af
	goto l
a:
	fl = m.G1
	Fn11719(m, fl+17789, F, fl+1278)
	a = m.M
	aV = y
	aW = 0
	af = z
	aX = A
	aY = B
	aZ = C
	by = D
	a0 = E
	a1 = G
	a2 = H
	goto ah
f:
	fj = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fj {
		y = U
		z = V
		A = W
		B = X
		C = Y
		D = Z
		E = aa
		F = ac
		G = ad
		H = ae
		goto a
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fk
	if fk != 0 {
		y = U
		z = V
		A = W
		B = X
		C = Y
		D = Z
		E = aa
		F = ac
		G = ad
		H = ae
		goto a
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	y = U
	z = V
	A = W
	B = X
	C = Y
	D = Z
	E = aa
	F = ac
	G = ad
	H = ae
	goto a
q:
	if aR == 0 {
		y = aK
		z = aL
		A = aM
		B = aN
		C = aO
		D = aP
		E = aQ
		F = aS
		G = aT
		H = aU
		goto a
	}
	U = aK
	V = aL
	W = aM
	X = aN
	Y = aO
	Z = aP
	aa = aQ
	ab = aR
	ac = aS
	ad = aT
	ae = aU
	goto f
r:
	fh = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fh {
		aK = ao
		aL = b
		aM = aq
		aN = ar
		aO = as
		aP = j
		aQ = at
		aR = au
		aS = av
		aT = aw
		aU = ax
		goto q
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fi
	if fi != 0 {
		aK = ao
		aL = b
		aM = aq
		aN = ar
		aO = as
		aP = j
		aQ = at
		aR = au
		aS = av
		aT = aw
		aU = ax
		goto q
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	aK = ao
	aL = b
	aM = aq
	aN = ar
	aO = as
	aP = j
	aQ = at
	aR = au
	aS = av
	aT = aw
	aU = ax
	goto q
J:
	if bp == 0 {
		aK = bo
		aL = b
		aM = bq
		aN = br
		aO = bs
		aP = j
		aQ = bt
		aR = bu
		aS = bv
		aT = bw
		aU = bx
		goto q
	}
	ao = bo
	ap = bp
	aq = bq
	ar = br
	as = bs
	at = bt
	au = bu
	av = bv
	aw = bw
	ax = bx
	goto r
aO:
	bd = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if bd != 0 {
		goto bn
	}
	cO = 0
bo:
	cP = 0
	bo = bb
	bp = bc
	bq = bN
	br = cP
	bs = cP
	bt = a9
	bu = cO
	bv = 1808
	bw = 0
	bx = a8
	goto J
bn:
	gh = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(gh)+112))
	if cN != 0 {
		be = cN
		bO = -1
		x = bd
		goto T
	}
	cO = bd
	goto bo
n:
	cX = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cX {
		goto aj
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cY
	if cY != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aj:
	cZ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cZ {
		goto ak
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = c0
	if c0 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ak:
	gp = m.G5
	gq = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[206])))
	if c == gp {
		goto al
	}
	gr = m.G5
	if ai == gr {
		goto al
	}
	bT = 0
	if c == ai {
		O = j
		aj = bT
		goto g
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	if aA != bU {
		goto bp
	}
	aB = int32(uint32(aA) >> 3)
bq:
	if aB == 0 {
		O = j
		aj = bT
		goto g
	}
	if aB == 1 {
		goto br
	}
	c6 = aB<<2 + 8
	bW = c + c6
	bX = aB
	bY = ai + c6
bs:
	gs = *(*int32)(unsafe.Add(a, uint32(bW)))
	gt = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = gs - gt
	if uint32(bX) < 2 {
		aC = bZ
		goto am
	}
	c7 = -4
	if bZ == 0 {
		bW = bW + c7
		bX = bX + -1
		bY = bY + c7
		goto bs
	}
	aC = bZ
am:
	if aC == 0 {
		O = j
		aj = bT
		goto g
	}
	if aA&2 != 0 {
		goto bt
	}
	da = aC
bu:
	bf = da
K:
	db = base.B2i32(0 < bf)
bv:
	if db != 0 {
		goto bw
	}
	O = j
	aj = 0
g:
	ed = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ed {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ed + 1
bx:
	aV = e
	aW = O
	af = b
	aX = f
	aY = h
	aZ = i
	by = O
	a0 = c
	a1 = aj
	a2 = d
	goto ah
aP:
	cV = m.T0[be].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	if cV != 0 {
		l = cV
		K = v
		goto aR
	}
	cW = m.Env.PyErr_Occurred(m)
	a = m.M
	if cW == 0 {
		goto n
	}
	gl = m.G15
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	gn = Fn11742(m, cW, gm)
	a = m.M
	if gn != 0 {
		goto by
	}
	bo = e
	bp = g
	bq = f
	br = h
	bs = i
	bt = c
	bu = x
	bv = 1808
	bw = 0
	bx = d
	goto J
U:
	*(*int32)(unsafe.Add(a, uint32(bR))) = cU + 1
	bS = bR
	goto V
aQ:
	if cR <= v {
		goto n
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(x+16+v<<2)))
	cT = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < cT {
		bS = bQ
		goto V
	}
	bR = bQ
	cU = cT
	goto U
by:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
L:
	y = e
	z = b
	A = f
	B = h
	C = i
	D = j
	E = c
	F = 1823
	G = 0
	H = d
	goto a
br:
	gv = *(*int32)(unsafe.Add(a, uint32(c)+12))
	gw = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	aC = gv - gw
	goto am
al:
	c8 = 0
	gu = m.Env.PyObject_RichCompare(m, c, ai, int32(4))
	a = m.M
	c9 = Fn11933(m, gu)
	a = m.M
	if c8 <= c9 {
		db = c9
		goto bv
	}
	y = e
	z = b
	A = f
	B = h
	C = i
	D = j
	E = c
	F = 1822
	G = c8
	H = d
	goto a
bp:
	c1 = 3
	bV = aA & c1
	c2 = bU & c1
	if !(uint32(bV) <= uint32(c2)) {
		bf = -1
		goto K
	}
	if !(uint32(c2) <= uint32(bV)) {
		bf = 1
		goto K
	}
	c3 = 3
	c4 = int32(uint32(aA) >> (uint(c3) % 32))
	c5 = (c4 - int32(uint32(bU)>>(uint(c3)%32))) * (1 - bV)
	if c5 != 0 {
		bf = c5
		goto K
	}
	aB = c4
	goto bq
bt:
	da = 0 - aC
	goto bu
bw:
	dc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gx = m.G25
	if dc != gx {
		goto bz
	}
	gy = m.G5
	if c == gy {
		goto bA
	}
	dd = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(dd) {
		goto bB
	}
	gz = *(*int32)(unsafe.Add(a, uint32(c)+12))
	de = gz * (1 - dd&3)
	if de != 0 {
		goto bC
	}
	df = *(*int32)(unsafe.Add(a, uint32(d)))
	if df < 1073741824 {
		b0 = df
		goto M
	}
	k = d
s:
	dB = 1826
	dC = m.Env.PyObject_Size(m, j)
	a = m.M
	if dC == -1 {
		y = e
		z = b
		A = f
		B = h
		C = i
		D = j
		E = c
		F = dB
		G = k
		H = d
		goto a
	}
	I = m.Env.PyLong_FromSsize_t(m, dC)
	a = m.M
	if I == 0 {
		y = e
		z = b
		A = f
		B = h
		C = i
		D = j
		E = c
		F = dB
		G = k
		H = d
		goto a
	}
	g6 = m.G5
	if I != g6 {
		goto bD
	}
	g7 = m.G5
	if k != g7 {
		goto an
	}
	R = 1
d:
	dM = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dM {
		goto ao
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dN
	if dN != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ao:
	if R == 0 {
		w = j
		goto ap
	}
	S = m.Env.PyList_New(m, int32(1))
	a = m.M
	if S != 0 {
		goto bE
	}
	y = e
	z = b
	A = f
	B = h
	C = i
	D = j
	E = c
	F = 1827
	G = k
	H = d
	goto a
M:
	*(*int32)(unsafe.Add(a, uint32(d))) = b0 + 1
	k = d
	goto s
c:
	if L == 0 {
		goto L
	}
	k = L
	goto s
bz:
	gK = m.G27
	if dc != gK {
		goto bF
	}
	gL = m.G5
	if c == gL {
		goto N
	}
	dn = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(dn) {
		goto bG
	}
	gM = *(*int32)(unsafe.Add(a, uint32(d)+12))
	do = gM * (1 - dn&3)
	if do != 0 {
		goto bH
	}
	dp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dp {
		L = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dp + 1
	L = c
	goto c
bA:
	gC = m.G5
	gD = *(*int32)(unsafe.Add(a, uint32(gC)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(gD)+48))
	if dg == 0 {
		goto t
	}
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	if dh == 0 {
		goto t
	}
	gE = m.G39
	gF = m.G5
	di = m.T0[dh].(func(*base.Module, int32, int32) int32)(m, d, gF)
	a = m.M
	if gE != di {
		L = di
		goto c
	}
	gG = m.G39
	dj = *(*int32)(unsafe.Add(a, uint32(gG)))
	if 1073741823 < dj {
		goto t
	}
	gH = m.G39
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(gH))) = dk
	if dk != 0 {
		goto t
	}
	gI = m.G39
	m.Env.X_Py_Dealloc(m, gI)
	a = m.M
t:
	gJ = m.G1
	dl = 0
	dm = m.G5
	Fn11943(m, d, dm, gJ+105882, dl)
	a = m.M
	y = e
	z = b
	A = f
	B = h
	C = i
	D = j
	E = dm
	F = 1823
	G = dl
	H = d
	goto a
O:
	iJ = *(*float64)(unsafe.Add(a, uint32(d)+8))
	gB = m.Env.PyFloat_FromDouble(m, base.F64_add(cp, iJ))
	a = m.M
	L = gB
	goto c
bC:
	cp = base.F64_convert_i32_s(de)
	goto O
bB:
	fP = m.Env.PyLong_AsDouble(m, c)
	a = m.M
	if base.F64_ne(fP, float64(-1)) != 0 {
		cp = fP
		goto O
	}
	gA = m.Env.PyErr_Occurred(m)
	a = m.M
	if gA == 0 {
		cp = float64(-1)
		goto O
	}
	goto L
bF:
	g5 = m.Env.PyNumber_Add(m, d, c)
	a = m.M
	L = g5
	goto c
N:
	gS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dw = *(*int32)(unsafe.Add(a, uint32(gS)+48))
	if dw == 0 {
		goto u
	}
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	if dx == 0 {
		goto u
	}
	gT = m.G39
	dy = m.T0[dx].(func(*base.Module, int32, int32) int32)(m, d, c)
	a = m.M
	if gT != dy {
		L = dy
		goto c
	}
	gU = m.G39
	dz = *(*int32)(unsafe.Add(a, uint32(gU)))
	if 1073741823 < dz {
		goto u
	}
	gV = m.G39
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(gV))) = dA
	if dA != 0 {
		goto u
	}
	gW = m.G39
	m.Env.X_Py_Dealloc(m, gW)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 43
	gX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gY = *(*int32)(unsafe.Add(a, uint32(gX)+12))
	gZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = gY
	g1 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 88
	g2 = m.G16
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	g4 = m.Env.PyErr_Format(m, g3, g1+106368, b+16)
	a = m.M
	goto L
aq:
	gQ = m.G27
	du = *(*int32)(unsafe.Add(a, uint32(gQ)+48))
	if du == 0 {
		goto N
	}
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	if dv == 0 {
		goto N
	}
	gR = m.T0[dv].(func(*base.Module, int32, int32) int32)(m, d, c)
	a = m.M
	L = gR
	goto c
bG:
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if gP&1 == 0 {
		goto aq
	}
	dt = *(*int32)(unsafe.Add(a, uint32(d)))
	if dt < 1073741824 {
		b0 = dt
		goto M
	}
	k = d
	goto s
bH:
	dq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(dq) {
		goto aq
	}
	gN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dr = gN * (1 - dq&3)
	if dr != 0 {
		goto bI
	}
	ds = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741824 <= ds {
		k = d
		goto s
	}
	b0 = ds
	goto M
bI:
	gO = m.Env.PyLong_FromSsize_t(m, dr+do)
	a = m.M
	L = gO
	goto c
P:
	R = base.B2i32(b7 == 0)
	goto d
bJ:
	hf = *(*int32)(unsafe.Add(a, uint32(k)+12))
	hg = *(*int32)(unsafe.Add(a, uint32(I)+12))
	b7 = hf - hg
	goto P
ar:
	dL = 0
	if dL <= b6 {
		R = b6
		goto d
	}
	bo = e
	bp = I
	bq = f
	br = h
	bs = i
	bt = c
	bu = dL
	bv = 1826
	bw = k
	bx = d
	goto J
an:
	hd = m.Env.PyObject_RichCompare(m, k, I, int32(2))
	a = m.M
	he = Fn11933(m, hd)
	a = m.M
	b6 = he
	goto ar
bD:
	if k == I {
		R = 1
		goto d
	}
	dD = *(*int32)(unsafe.Add(a, uint32(k)+4))
	g8 = m.G25
	if dD == g8 {
		g9 = Fn11965(m, k, I)
		a = m.M
		b6 = g9
		goto ar
	}
	ha = m.G27
	if dD != ha {
		goto an
	}
	bg = *(*int32)(unsafe.Add(a, uint32(k)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if bg != b1 {
		goto bK
	}
	aD = int32(uint32(bg) >> 3)
bL:
	if aD == 0 {
		R = 1
		goto d
	}
	if aD == 1 {
		goto bJ
	}
	dJ = aD<<2 + 8
	b2 = aD
	b3 = k + dJ
	b4 = I + dJ
bM:
	hb = *(*int32)(unsafe.Add(a, uint32(b3)))
	hc = *(*int32)(unsafe.Add(a, uint32(b4)))
	b5 = hb - hc
	if uint32(b2) < 2 {
		b7 = b5
		goto P
	}
	dK = -4
	if b5 == 0 {
		b2 = b2 + -1
		b3 = b3 + dK
		b4 = b4 + dK
		goto bM
	}
	b7 = b5
	goto P
bK:
	dE = 3
	dF = bg & dE
	if dF != b1&dE {
		R = 0
		goto d
	}
	dG = 0
	dH = 3
	dI = int32(uint32(bg) >> (uint(dH) % 32))
	if base.B2i32(dI-int32(uint32(b1)>>(uint(dH)%32)) != dG)&base.B2i32(dF != 1) != 0 {
		R = dG
		goto d
	}
	aD = dI
	goto bL
ap:
	N = m.Env.PyList_New(m, int32(1))
	a = m.M
	if N != 0 {
		goto bN
	}
	y = e
	z = b
	A = f
	B = h
	C = i
	D = w
	E = c
	F = 1828
	G = k
	H = d
	goto a
bE:
	hh = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[208])))
	dO = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < dO {
		dP = b8
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = dO + 1
	hi = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[208])))
	dP = hj
bO:
	hk = *(*int32)(unsafe.Add(a, uint32(S)+12))
	*(*int32)(unsafe.Add(a, uint32(hk))) = dP
	dQ = m.Env.PyNumber_InPlaceAdd(m, j, S)
	a = m.M
	if dQ == 0 {
		ao = e
		ap = S
		aq = f
		ar = h
		as = i
		at = c
		au = 0
		av = 1827
		aw = k
		ax = d
		goto r
	}
	dR = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dR {
		goto as
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dS
	if dS != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
as:
	dT = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dT {
		goto at
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dU
	if dU != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
at:
	w = dQ
	goto ap
bN:
	hl = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[208])))
	dV = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < dV {
		dW = b9
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = dV + 1
	hm = m.G1
	hn = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[208])))
	dW = hn
bP:
	ho = *(*int32)(unsafe.Add(a, uint32(N)+12))
	*(*int32)(unsafe.Add(a, uint32(ho))) = dW
	dX = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(dX)+56))
	if ca == 0 {
		goto au
	}
	hp = *(*int32)(unsafe.Add(a, uint32(ca)+8))
	if hp == 0 {
		goto au
	}
	dY = 1828
	hq = m.G5
	aE = m.Env.PySlice_New(m, d, k, hq)
	a = m.M
	if aE == 0 {
		U = e
		V = b
		W = f
		X = h
		Y = i
		Z = w
		aa = c
		ab = N
		ac = dY
		ad = k
		ae = d
		goto f
	}
	hr = *(*int32)(unsafe.Add(a, uint32(ca)+8))
	hs = m.T0[hr].(func(*base.Module, int32, int32, int32) int32)(m, w, aE, N)
	a = m.M
	dZ = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dZ {
		goto av
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = d0
	if d0 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
av:
	if hs < 0 {
		U = e
		V = b
		W = f
		X = h
		Y = i
		Z = w
		aa = c
		ab = N
		ac = dY
		ad = k
		ae = d
		goto f
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < d1 {
		goto aw
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = d2
	if d2 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aw:
	ht = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[205])))
	if d == d3 {
		goto bQ
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hu = m.G27
	if d4 != hu {
		goto bR
	}
	hv = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cb = hv & 1
ax:
	if cb == 0 {
		O = w
		aj = k
		goto g
	}
bQ:
	T = m.Env.PyList_New(m, int32(1))
	a = m.M
	if T != 0 {
		goto bS
	}
	y = e
	z = b
	A = f
	B = h
	C = i
	D = w
	E = c
	F = 1831
	G = k
	H = d
	goto a
au:
	hy = *(*int32)(unsafe.Add(a, uint32(dX)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = hy
	hz = m.G1
	hA = m.G16
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	hC = m.Env.PyErr_Format(m, hB, hz+10588, b)
	a = m.M
	U = e
	V = b
	W = f
	X = h
	Y = i
	Z = w
	aa = c
	ab = N
	ac = 1828
	ad = k
	ae = d
	goto f
bR:
	hw = m.G25
	if d4 == hw {
		iK = *(*float64)(unsafe.Add(a, uint32(d)+8))
		cb = base.F64_eq(iK, float64(0))
		goto ax
	}
	hx = m.Env.PyObject_RichCompare(m, d, d3, int32(2))
	a = m.M
	d5 = Fn11933(m, hx)
	a = m.M
	if 0 <= d5 {
		cb = d5
		goto ax
	}
	y = e
	z = b
	A = f
	B = h
	C = i
	D = w
	E = c
	F = 1830
	G = k
	H = d
	goto a
bS:
	hD = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[208])))
	d6 = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < d6 {
		d7 = cc
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = d6 + 1
	hE = m.G1
	hF = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[208])))
	d7 = hF
bT:
	hG = *(*int32)(unsafe.Add(a, uint32(T)+12))
	*(*int32)(unsafe.Add(a, uint32(hG))) = d7
	d8 = m.Env.PyNumber_Add(m, T, w)
	a = m.M
	if d8 == 0 {
		U = e
		V = b
		W = f
		X = h
		Y = i
		Z = w
		aa = c
		ab = T
		ac = 1831
		ad = k
		ae = d
		goto f
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < d9 {
		goto ay
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ea
	if ea != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ay:
	eb = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eb {
		goto az
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ec
	if ec != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
az:
	O = d8
	aj = k
	goto g
h:
	if al != 0 {
		J = al
		goto W
	}
	ao = e
	ap = g
	aq = f
	ar = l
	as = g
	at = c
	au = x
	av = 1808
	aw = 0
	ax = d
	goto r
bU:
	en = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if el != 0 {
		goto bV
	}
	eo = en
bW:
	hR = m.Env.PyLong_FromLong(m, eo+1)
	a = m.M
	al = hR
	goto h
aT:
	hO = m.G25
	if ej != hO {
		goto bX
	}
	iL = *(*float64)(unsafe.Add(a, uint32(g)+8))
	hP = m.Env.PyFloat_FromDouble(m, base.F64_add(iL, float64(1)))
	a = m.M
	al = hP
	goto h
aU:
	el = cd & 2
	em = int32(uint32(cd) >> 3)
	if em == 1 {
		goto bU
	}
	if em != 2 {
		goto bY
	}
	iF = int64(*(*uint32)(unsafe.Add(a, uint32(g)+16)))
	iG = int64(*(*uint32)(unsafe.Add(a, uint32(g)+12)))
	fL = iF<<30 | iG
	if el != 0 {
		goto bZ
	}
	fM = fL
b0:
	hJ = m.Env.PyLong_FromLongLong(m, fM+1)
	a = m.M
	al = hJ
	goto h
bY:
	hK = m.G27
	hL = *(*int32)(unsafe.Add(a, uint32(hK)+48))
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	hN = m.T0[hM].(func(*base.Module, int32, int32) int32)(m, g, ak)
	a = m.M
	al = hN
	goto h
bZ:
	fM = 0 - fL
	goto b0
bX:
	hQ = m.Env.PyNumber_Add(m, g, ak)
	a = m.M
	al = hQ
	goto h
bV:
	eo = 0 - en
	goto bW
o:
	iv = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[205])))
	e6 = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < e6 {
		bm = cn
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = e6 + 1
	iw = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[205])))
	bm = ix
b1:
	e7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < e7 {
		goto aA
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = e8
	if e8 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aA:
	iy = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[204])))
	e9 = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < e9 {
		bn = co
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = e9 + 1
	iz = m.G1
	iA = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[204])))
	bn = iA
b2:
	fa = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fa {
		o = bm
		p = l
		q = g
		r = bn
		s = J
		t = K
		e = o
		h = p
		i = q
		f = r
		g = s
		v = t
		goto b
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fb
	if fb != 0 {
		o = bm
		p = l
		q = g
		r = bn
		s = J
		t = K
		e = o
		h = p
		i = q
		f = r
		g = s
		v = t
		goto b
	}
	fc = bm
	fd = f
	fe = c
	ff = bn
	fg = d
	goto be
v:
	ao = bi
	ap = J
	aq = bj
	ar = l
	as = g
	at = c
	au = x
	av = bk
	aw = bl
	ax = d
	goto r
aV:
	ex = 0
	h5 = m.Env.PyObject_RichCompare(m, l, er, int32(2))
	a = m.M
	ey = Fn11933(m, h5)
	a = m.M
	if ex <= ey {
		goto b3
	}
	bi = e
	bj = f
	bk = 1809
	bl = ex
	goto v
aX:
	if ce == 0 {
		goto b4
	}
	if aF&64 != 0 {
		goto b5
	}
	ev = 28
b6:
	ew = l + ev
b7:
	h4 = *(*int32)(unsafe.Add(a, uint32(ew)))
	aG = h4
	goto p
aY:
	h1 = *(*int32)(unsafe.Add(a, uint32(l)+28))
	h2 = int32(*(*uint16)(unsafe.Add(a, uint32(h1))))
	aG = h2
	goto p
aW:
	if ce == 0 {
		goto b8
	}
	if aF&64 != 0 {
		goto b9
	}
	eu = 28
ca:
	hY = int32(*(*uint8)(unsafe.Add(a, uint32(l+eu))))
	aG = hY
	goto p
aZ:
	et = 20
	goto a0
b8:
	hZ = *(*int32)(unsafe.Add(a, uint32(l)+28))
	h0 = int32(*(*uint8)(unsafe.Add(a, uint32(hZ))))
	aG = h0
	goto p
b9:
	eu = 20
	goto ca
b4:
	h3 = *(*int32)(unsafe.Add(a, uint32(l)+28))
	ew = h3
	goto b7
b5:
	ev = 20
	goto b6
b3:
	if ey == 0 {
		goto o
	}
	goto Y
i:
	if an != 0 {
		n = an
		goto Z
	}
	bi = e
	bj = f
	bk = 1810
	bl = 0
	goto v
cb:
	eD = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if eB != 0 {
		goto cc
	}
	eE = eD
cd:
	ih = m.Env.PyLong_FromLong(m, eE+1)
	a = m.M
	an = ih
	goto i
a1:
	id = m.G25
	if ez != id {
		goto ce
	}
	iM = *(*float64)(unsafe.Add(a, uint32(e)+8))
	ie = m.Env.PyFloat_FromDouble(m, base.F64_add(iM, float64(1)))
	a = m.M
	an = ie
	goto i
a2:
	eB = cf & 2
	eC = int32(uint32(cf) >> 3)
	if eC == 1 {
		goto cb
	}
	if eC != 2 {
		goto cf
	}
	iH = int64(*(*uint32)(unsafe.Add(a, uint32(e)+16)))
	iI = int64(*(*uint32)(unsafe.Add(a, uint32(e)+12)))
	fN = iH<<30 | iI
	if eB != 0 {
		goto cg
	}
	fO = fN
ch:
	h8 = m.Env.PyLong_FromLongLong(m, fO+1)
	a = m.M
	an = h8
	goto i
cf:
	h9 = m.G27
	ia = *(*int32)(unsafe.Add(a, uint32(h9)+48))
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	ic = m.T0[ib].(func(*base.Module, int32, int32) int32)(m, e, am)
	a = m.M
	an = ic
	goto i
cg:
	fO = 0 - fN
	goto ch
ce:
	ig = m.Env.PyNumber_InPlaceAdd(m, e, am)
	a = m.M
	an = ig
	goto i
cc:
	eE = 0 - eD
	goto cd
ab:
	eL = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eL {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = eL + 1
ci:
	eM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eM {
		u = g
		goto z
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eN
	if eN != 0 {
		u = g
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	u = g
	goto z
a3:
	im = m.G25
	if eI == im {
		iN = *(*float64)(unsafe.Add(a, uint32(f)+8))
		cg = base.F64_eq(iN, float64(-1))
		goto ac
	}
	eJ = 0
	in = m.Env.PyObject_RichCompare(m, f, eH, int32(2))
	a = m.M
	eK = Fn11933(m, in)
	a = m.M
	if eJ <= eK {
		cg = eK
		goto ac
	}
	bi = n
	bj = f
	bk = 1811
	bl = eJ
	goto v
a7:
	it = *(*int32)(unsafe.Add(a, uint32(n)+12))
	iu = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aJ = it - iu
	goto ae
ad:
	eW = 0
	is = m.Env.PyObject_RichCompare(m, n, c, int32(4))
	a = m.M
	eX = Fn11933(m, is)
	a = m.M
	if eW <= eX {
		eZ = eX
		goto bb
	}
	bi = n
	bj = u
	bk = 1814
	bl = eW
	goto v
a5:
	eO = 3
	ci = aH & eO
	eP = ch & eO
	if !(uint32(ci) <= uint32(eP)) {
		bh = -1
		goto A
	}
	if !(uint32(eP) <= uint32(ci)) {
		bh = 1
		goto A
	}
	eQ = 3
	eR = int32(uint32(aH) >> (uint(eQ) % 32))
	eS = (eR - int32(uint32(ch)>>(uint(eQ)%32))) * (1 - ci)
	if eS != 0 {
		bh = eS
		goto A
	}
	aI = eR
	goto a6
a9:
	eY = 0 - aJ
	goto ba
}
