//go:build !arm64 && !amd64

package p60

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p59"
	"unsafe"
)

func Fn1320(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aZ + 6304
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aZ + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aZ + 99017
	f0 = m.G26
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	f2 = m.Env.PyErr_Format(m, f1, aZ+98397, b+96)
	a = m.M
d:
	fQ = m.G1
	Fn1009(m, fQ+6277, 1369, fQ+2354)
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
	Fn1009(m, fH+6277, x, fH+2354)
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
	Fn1009(m, fv+6277, B, fv+2354)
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
	E = Fn1176(m, h, cC, cC)
	a = m.M
	if E != 0 {
		goto aT
	}
	B = 1374
	goto c
x:
	cA = m.G1
	Fn1009(m, cA+6277, 1373, cA+2354)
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
	c = Fn1001(m, ah, cs, ct)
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
	f8 = m.G33
	if h == f8 {
		goto Q
	}
	f9 = m.G34
	if h == f9 {
		goto Q
	}
	ga = m.G5
	if h != ga {
		goto aW
	}
Q:
	gb = m.G33
	cB = base.B2i32(h == gb)
	goto N
aX:
	cm = m.Env.PyErr_Occurred(m)
	a = m.M
	if cm == 0 {
		goto aY
	}
	f3 = m.G8
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	f5 = m.Env.PyErr_GivenExceptionMatches(m, cm, f4)
	a = m.M
	if f5 == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aY:
	cn = Fn1012(m, bA)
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
	fU = Fn1155(m, l3, l1+l2<<2, b+152, bz, b+148, l2, bx, fT+6304, bz)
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
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aX + 6304
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aX + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aX + 99017
	fV = m.G26
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	fX = m.Env.PyErr_Format(m, fW, aX+98397, b+128)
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
	az = Fn1001(m, ay, fk, fl)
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
	Fn1044(m, az, fs, fs)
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
	ge = m.G8
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	gg = m.Env.PyErr_GivenExceptionMatches(m, cF, gf)
	a = m.M
	if gg == 0 {
		goto M
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bd:
	cG = Fn1012(m, bD)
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
	gh = m.G33
	if d == gh {
		goto aa
	}
	gi = m.G34
	if d == gi {
		goto aa
	}
	gj = m.G5
	if d != gj {
		goto be
	}
aa:
	gk = m.G33
	cP = base.B2i32(d == gk)
bf:
	if cP == 0 {
		goto ab
	}
	bE = 0
	G = Fn1176(m, d, bE, bE)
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
	hP = Fn1263(m)
	a = m.M
	if hP != 0 {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eP
	eS = m.G1
	if I != 0 {
		goto bj
	}
	eT = 26280
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eS + eT
	hQ = m.G39
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	hS = m.Env.PyErr_Format(m, hR, eS+49410, b+80)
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
	j = Fn1176(m, e, em, em)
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
	P = Fn1176(m, c, -1, 1)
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
	gn = m.G8
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	gq = m.Env.PyErr_GivenExceptionMatches(m, cS, gp)
	a = m.M
	if gq == 0 {
		goto ae
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bo:
	cT = Fn1012(m, bF)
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
	i = Fn1001(m, al, c9, c8)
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
	gy = m.G16
	if de == gy {
		goto bs
	}
	gz = m.G22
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
	gM = m.G22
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
	gR = m.G33
	if e == gR {
		goto at
	}
	gS = m.G34
	if e == gS {
		goto at
	}
	gT = m.G5
	if e != gT {
		goto bx
	}
at:
	gU = m.G33
	el = base.B2i32(e == gU)
	goto ai
bp:
	c2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c2 == 0 {
		goto by
	}
	gt = m.G8
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	gv = m.Env.PyErr_GivenExceptionMatches(m, c2, gu)
	a = m.M
	if gv == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
by:
	c3 = Fn1012(m, bG)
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
	gC = m.G39
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	gE = m.Env.PyErr_Format(m, gD, gB+98481, b+48)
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
	dn = 26280
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dm + dn
	gF = m.G39
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	gH = m.Env.PyErr_Format(m, gG, dm+49410, b+64)
	a = m.M
	ba = i
	bb = dl
	bc = bK
	goto m
bG:
	dn = 99017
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
	gK = Fn1266(m, gJ, 2)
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
	y = Fn998(m, g1)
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
	gX = m.G8
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	gZ = m.Env.PyErr_GivenExceptionMatches(m, dN, gY)
	a = m.M
	if gZ == 0 {
		goto aA
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bM:
	dO = Fn1012(m, bO)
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
	hb = m.G15
	if d4 == hb {
		goto bS
	}
	hc = m.G5
	if z != hc {
		d5 = m.G1
		hd = *(*int32)(unsafe.Add(a, uint32(d4)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = d5 + 26609
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = hd
		he = m.G26
		hf = *(*int32)(unsafe.Add(a, uint32(he)))
		hg = m.Env.PyErr_Format(m, hf, d5+26051, b+16)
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
	at = Fn1001(m, as, eb, ea)
	a = m.M
	Fn975(m, bT)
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
	Fn1044(m, at, eg, eg)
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
	hm = m.G15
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
	hD = m.G22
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
	hK = m.G26
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	hM = m.Env.PyErr_Format(m, hL, hJ+62991, b+32)
	a = m.M
ca:
	goto bl
bZ:
	eu = 0
	hw = m.Env.PyObject_RichCompare(m, j, eo, int32(2))
	a = m.M
	ev = Fn1191(m, hw)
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
	hz = m.G8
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
	eB = Fn1012(m, bV)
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
	eT = 99017
	goto bk
a7:
	eX = m.Env.PyErr_Occurred(m)
	a = m.M
	if eX == 0 {
		goto aN
	}
	hV = m.G8
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	hX = m.Env.PyErr_GivenExceptionMatches(m, eX, hW)
	a = m.M
	if hX != 0 {
		goto cj
	}
	B = 1375
	goto c
aN:
	eY = Fn1012(m, bX)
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
	h5 = m.G15
	if e7 == h5 {
		goto S
	}
	h6 = m.G5
	if A == h6 {
		goto S
	}
	e8 = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(e7)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = e8 + 26609
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h7
	h8 = m.G26
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	ia = m.Env.PyErr_Format(m, h9, e8+26051, b)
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
func Fn1361(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = a7 + 45548
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = a7 + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = a7 + 99017
	gX = m.G26
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	gZ = m.Env.PyErr_Format(m, gY, a7+98397, b+160)
	a = m.M
b:
	gN = m.G1
	Fn1009(m, gN+45521, 2337, gN+2354)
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
	Fn1009(m, gE+45521, ae, gE+2354)
	a = m.M
	bx = 0
	by = ad
	ag = af
	goto r
k:
	gD = m.G1
	Fn1009(m, gD+45521, bw, gD+2354)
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
	jc = Fn1263(m)
	a = m.M
	if jc != 0 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = gd
	gg = m.G1
	if K != 0 {
		goto bf
	}
	gh = 26280
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gg + gh
	jd = m.G39
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	jf = m.Env.PyErr_Format(m, je, gg+49410, b+80)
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
	hI = m.G33
	if c == hI {
		goto Y
	}
	hJ = m.G34
	if c == hJ {
		goto Y
	}
	hK = m.G5
	if c != hK {
		goto bi
	}
Y:
	hL = m.G33
	dJ = base.B2i32(c == hL)
bj:
	if dJ == 0 {
		goto Z
	}
	bT = 0
	I = Fn1176(m, c, bT, bT)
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
	F = Fn1176(m, e, a8, a8)
	a = m.M
	if F == a8 {
		dH = a8
		goto ad
	}
	cI = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[1])))
	bI = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[16])))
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
	Fn1009(m, cG+45521, 2346, cG+2354)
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
	d = Fn1001(m, ai, cx, cy)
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
	g5 = m.G33
	if e == g5 {
		goto ah
	}
	g6 = m.G34
	if e == g6 {
		goto ah
	}
	g7 = m.G5
	if e != g7 {
		goto bq
	}
ah:
	g8 = m.G33
	cH = base.B2i32(e == g8)
	goto ae
br:
	cr = m.Env.PyErr_Occurred(m)
	a = m.M
	if cr == 0 {
		goto bs
	}
	g0 = m.G8
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	g2 = m.Env.PyErr_GivenExceptionMatches(m, cr, g1)
	a = m.M
	if g2 == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bs:
	cs = Fn1012(m, bF)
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
	bF = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[14])))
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
	gR = Fn1155(m, l3, l1+l2<<2, b+216, bE, b+212, l2, bC, gQ+45548, bE)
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
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = a5 + 45548
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = a5 + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = a5 + 99017
	gS = m.G26
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	gU = m.Env.PyErr_Format(m, gT, a5+98397, b+192)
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
	hb = m.G8
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	hd = m.Env.PyErr_GivenExceptionMatches(m, cK, hc)
	a = m.M
	if hd == 0 {
		goto aj
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bz:
	cL = Fn1012(m, bI)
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
	bJ = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[17])))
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
	i = Fn1001(m, al, c0, c1)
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
	hl = m.G16
	if c6 == hl {
		goto bD
	}
	hm = m.G22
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
	hz = m.G22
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
	hg = m.G8
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	hi = m.Env.PyErr_GivenExceptionMatches(m, cU, hh)
	a = m.M
	if hi == 0 {
		goto D
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bI:
	cV = Fn1012(m, bJ)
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
	hE = Fn1263(m)
	a = m.M
	if hE != 0 {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dB
	dE = m.G1
	if H != 0 {
		goto bM
	}
	dF = 26280
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dE + dF
	hF = m.G39
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	hH = m.Env.PyErr_Format(m, hG, dE+49410, b+144)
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
	hp = m.G39
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	hr = m.Env.PyErr_Format(m, hq, ho+98481, b+112)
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
	df = 26280
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = de + df
	hs = m.G39
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	hu = m.Env.PyErr_Format(m, ht, de+49410, b+128)
	a = m.M
	bR = bN
	bS = dd
	goto E
bT:
	df = 99017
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
	hx = Fn1266(m, hw, 2)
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
	hD = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[7])))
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
	dF = 99017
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
	iu = m.G22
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
	iz = m.G33
	if g == iz {
		goto aC
	}
	iA = m.G34
	if g == iA {
		goto aC
	}
	iB = m.G5
	if g != iB {
		goto bX
	}
aC:
	iC = m.G33
	e6 = base.B2i32(g == iC)
bY:
	if e6 == 0 {
		goto V
	}
	b6 = 0
	L = Fn1176(m, g, b6, b6)
	a = m.M
	if L == b6 {
		goto W
	}
	e7 = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[1])))
	b7 = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[16])))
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
	bY = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[18])))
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
	j = Fn1001(m, au, ep, eq)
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
	ig = m.G16
	if ev == ig {
		goto b5
	}
	ih = m.G22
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
	hO = m.G8
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	hQ = m.Env.PyErr_GivenExceptionMatches(m, dM, hP)
	a = m.M
	if hQ == 0 {
		goto R
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b8:
	dN = Fn1012(m, bU)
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
	hS = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[3])))
	z = Fn998(m, hS)
	a = m.M
	if z == 0 {
		B = c
		C = 2351
		D = f
		goto a
	}
	hT = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[4])))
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
	U = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[19])))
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
	h0 = m.G15
	if d2 == h0 {
		goto cd
	}
	h1 = m.G5
	if A != h1 {
		d3 = m.G1
		h2 = *(*int32)(unsafe.Add(a, uint32(d2)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+96)) = d3 + 26609
		*(*int32)(unsafe.Add(a, uint32(b)+100)) = h2
		h3 = m.G26
		h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
		h5 = m.Env.PyErr_Format(m, h4, d3+26051, b+96)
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
	as = Fn1001(m, ar, d8, d9)
	a = m.M
	Fn975(m, bX)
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
	Fn1044(m, as, ee, ee)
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
	ia = m.G8
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	ic = m.Env.PyErr_GivenExceptionMatches(m, ej, ib)
	a = m.M
	if ic == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ci:
	ek = Fn1012(m, bY)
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
	ik = m.G39
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	im = m.Env.PyErr_Format(m, il, ij+98481, b+48)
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
	eE = 26280
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eD + eE
	in = m.G39
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	ip = m.Env.PyErr_Format(m, io, eD+49410, b+64)
	a = m.M
	ch = b2
	ci = eC
	goto w
cq:
	eE = 99017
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
	is = Fn1266(m, ir, 2)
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
	iy = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[7])))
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
	iF = m.G8
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	iH = m.Env.PyErr_GivenExceptionMatches(m, e9, iG)
	a = m.M
	if iH == 0 {
		goto aV
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cs:
	fa = Fn1012(m, b7)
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
	b8 = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[17])))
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
	k = Fn1001(m, aB, fp, fq)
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
	iP = m.G16
	if fv == iP {
		goto cw
	}
	iQ = m.G22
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
	i3 = m.G22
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
	iK = m.G8
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	iM = m.Env.PyErr_GivenExceptionMatches(m, fj, iL)
	a = m.M
	if iM == 0 {
		goto I
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cB:
	fk = Fn1012(m, b8)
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
	i8 = Fn1263(m)
	a = m.M
	if i8 != 0 {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f2
	f5 = m.G1
	if O != 0 {
		goto cF
	}
	f6 = 26280
cG:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f5 + f6
	i9 = m.G39
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	jb = m.Env.PyErr_Format(m, ja, f5+49410, b+32)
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
	iT = m.G39
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	iV = m.Env.PyErr_Format(m, iU, iS+98481, b)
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
	fE = 26280
cM:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fD + fE
	iW = m.G39
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	iY = m.Env.PyErr_Format(m, iX, fD+49410, b+16)
	a = m.M
	bm = fC
	goto q
cL:
	fE = 99017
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
	i1 = Fn1266(m, i0, 2)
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
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[7])))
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
	f6 = 99017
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
	gh = 99017
	goto bg
}
func Fn1363(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = a7 + 55140
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = a7 + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = a7 + 99017
	gX = m.G26
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	gZ = m.Env.PyErr_Format(m, gY, a7+98397, b+160)
	a = m.M
b:
	gN = m.G1
	Fn1009(m, gN+55113, 2379, gN+2354)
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
	Fn1009(m, gE+55113, ae, gE+2354)
	a = m.M
	bx = 0
	by = ad
	ag = af
	goto r
k:
	gD = m.G1
	Fn1009(m, gD+55113, bw, gD+2354)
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
	jc = Fn1263(m)
	a = m.M
	if jc != 0 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = gd
	gg = m.G1
	if K != 0 {
		goto bf
	}
	gh = 26280
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gg + gh
	jd = m.G39
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	jf = m.Env.PyErr_Format(m, je, gg+49410, b+80)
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
	hI = m.G33
	if c == hI {
		goto Y
	}
	hJ = m.G34
	if c == hJ {
		goto Y
	}
	hK = m.G5
	if c != hK {
		goto bi
	}
Y:
	hL = m.G33
	dJ = base.B2i32(c == hL)
bj:
	if dJ == 0 {
		goto Z
	}
	bT = 0
	I = Fn1176(m, c, bT, bT)
	a = m.M
	if I == bT {
		goto aa
	}
	dK = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[1])))
	bU = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[21])))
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
	F = Fn1176(m, e, a8, a8)
	a = m.M
	if F == a8 {
		dH = a8
		goto ad
	}
	cI = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[1])))
	bI = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[16])))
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
	Fn1009(m, cG+55113, 2388, cG+2354)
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
	d = Fn1001(m, ai, cx, cy)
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
	g5 = m.G33
	if e == g5 {
		goto ah
	}
	g6 = m.G34
	if e == g6 {
		goto ah
	}
	g7 = m.G5
	if e != g7 {
		goto bq
	}
ah:
	g8 = m.G33
	cH = base.B2i32(e == g8)
	goto ae
br:
	cr = m.Env.PyErr_Occurred(m)
	a = m.M
	if cr == 0 {
		goto bs
	}
	g0 = m.G8
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	g2 = m.Env.PyErr_GivenExceptionMatches(m, cr, g1)
	a = m.M
	if g2 == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bs:
	cs = Fn1012(m, bF)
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
	bF = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[20])))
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
	gR = Fn1155(m, l3, l1+l2<<2, b+216, bE, b+212, l2, bC, gQ+55140, bE)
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
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = a5 + 55140
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = a5 + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = a5 + 99017
	gS = m.G26
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	gU = m.Env.PyErr_Format(m, gT, a5+98397, b+192)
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
	hb = m.G8
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	hd = m.Env.PyErr_GivenExceptionMatches(m, cK, hc)
	a = m.M
	if hd == 0 {
		goto aj
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bz:
	cL = Fn1012(m, bI)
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
	bJ = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[17])))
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
	i = Fn1001(m, al, c0, c1)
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
	hl = m.G16
	if c6 == hl {
		goto bD
	}
	hm = m.G22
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
	hz = m.G22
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
	hg = m.G8
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	hi = m.Env.PyErr_GivenExceptionMatches(m, cU, hh)
	a = m.M
	if hi == 0 {
		goto D
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bI:
	cV = Fn1012(m, bJ)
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
	hE = Fn1263(m)
	a = m.M
	if hE != 0 {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dB
	dE = m.G1
	if H != 0 {
		goto bM
	}
	dF = 26280
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dE + dF
	hF = m.G39
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	hH = m.Env.PyErr_Format(m, hG, dE+49410, b+144)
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
	hp = m.G39
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	hr = m.Env.PyErr_Format(m, hq, ho+98481, b+112)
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
	df = 26280
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = de + df
	hs = m.G39
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	hu = m.Env.PyErr_Format(m, ht, de+49410, b+128)
	a = m.M
	bR = bN
	bS = dd
	goto E
bT:
	df = 99017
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
	hx = Fn1266(m, hw, 2)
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
	hD = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[7])))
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
	dF = 99017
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
	iu = m.G22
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
	iz = m.G33
	if g == iz {
		goto aC
	}
	iA = m.G34
	if g == iA {
		goto aC
	}
	iB = m.G5
	if g != iB {
		goto bX
	}
aC:
	iC = m.G33
	e6 = base.B2i32(g == iC)
bY:
	if e6 == 0 {
		goto V
	}
	b6 = 0
	L = Fn1176(m, g, b6, b6)
	a = m.M
	if L == b6 {
		goto W
	}
	e7 = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[1])))
	b7 = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[16])))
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
	bY = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[22])))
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
	j = Fn1001(m, au, ep, eq)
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
	ig = m.G16
	if ev == ig {
		goto b5
	}
	ih = m.G22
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
	hO = m.G8
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	hQ = m.Env.PyErr_GivenExceptionMatches(m, dM, hP)
	a = m.M
	if hQ == 0 {
		goto R
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b8:
	dN = Fn1012(m, bU)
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
	hS = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[3])))
	z = Fn998(m, hS)
	a = m.M
	if z == 0 {
		B = c
		C = 2393
		D = f
		goto a
	}
	hT = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[4])))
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
	U = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[19])))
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
	h0 = m.G15
	if d2 == h0 {
		goto cd
	}
	h1 = m.G5
	if A != h1 {
		d3 = m.G1
		h2 = *(*int32)(unsafe.Add(a, uint32(d2)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+96)) = d3 + 26609
		*(*int32)(unsafe.Add(a, uint32(b)+100)) = h2
		h3 = m.G26
		h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
		h5 = m.Env.PyErr_Format(m, h4, d3+26051, b+96)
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
	as = Fn1001(m, ar, d8, d9)
	a = m.M
	Fn975(m, bX)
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
	Fn1044(m, as, ee, ee)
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
	ia = m.G8
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	ic = m.Env.PyErr_GivenExceptionMatches(m, ej, ib)
	a = m.M
	if ic == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ci:
	ek = Fn1012(m, bY)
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
	ik = m.G39
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	im = m.Env.PyErr_Format(m, il, ij+98481, b+48)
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
	eE = 26280
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eD + eE
	in = m.G39
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	ip = m.Env.PyErr_Format(m, io, eD+49410, b+64)
	a = m.M
	ch = b2
	ci = eC
	goto w
cq:
	eE = 99017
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
	is = Fn1266(m, ir, 2)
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
	iy = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[7])))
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
	iF = m.G8
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	iH = m.Env.PyErr_GivenExceptionMatches(m, e9, iG)
	a = m.M
	if iH == 0 {
		goto aV
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cs:
	fa = Fn1012(m, b7)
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
	b8 = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[17])))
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
	k = Fn1001(m, aB, fp, fq)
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
	iP = m.G16
	if fv == iP {
		goto cw
	}
	iQ = m.G22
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
	i3 = m.G22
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
	iK = m.G8
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	iM = m.Env.PyErr_GivenExceptionMatches(m, fj, iL)
	a = m.M
	if iM == 0 {
		goto I
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cB:
	fk = Fn1012(m, b8)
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
	i8 = Fn1263(m)
	a = m.M
	if i8 != 0 {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f2
	f5 = m.G1
	if O != 0 {
		goto cF
	}
	f6 = 26280
cG:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f5 + f6
	i9 = m.G39
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	jb = m.Env.PyErr_Format(m, ja, f5+49410, b+32)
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
	iT = m.G39
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	iV = m.Env.PyErr_Format(m, iU, iS+98481, b)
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
	fE = 26280
cM:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fD + fE
	iW = m.G39
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	iY = m.Env.PyErr_Format(m, iX, fD+49410, b+16)
	a = m.M
	bm = fC
	goto q
cL:
	fE = 99017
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
	i1 = Fn1266(m, i0, 2)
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
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[7])))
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
	f6 = 99017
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
	gh = 99017
	goto bg
}
func Fn1367(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = a6 + 53729
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = a6 + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = a6 + 99017
	gT = m.G26
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	gV = m.Env.PyErr_Format(m, gU, a6+98397, b+176)
	a = m.M
d:
	gJ = m.G1
	Fn1009(m, gJ+53702, 2472, gJ+2354)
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
	Fn1009(m, gy+53702, g, gy+2354)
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
	K = Fn998(m, g6)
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
	Fn1009(m, cG+53702, 2476, cG+2354)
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
	p = Fn1001(m, aB, cx, cy)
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
	g1 = m.G33
	if e == g1 {
		goto K
	}
	g2 = m.G34
	if e == g2 {
		goto K
	}
	g3 = m.G5
	if e != g3 {
		goto aX
	}
K:
	g4 = m.G33
	cH = base.B2i32(e == g4)
	goto I
aY:
	cr = m.Env.PyErr_Occurred(m)
	a = m.M
	if cr == 0 {
		goto aZ
	}
	gW = m.G8
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	gY = m.Env.PyErr_GivenExceptionMatches(m, cr, gX)
	a = m.M
	if gY == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aZ:
	cs = Fn1012(m, bz)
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
	bz = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[23])))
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
	gN = Fn1155(m, l3, l1+l2<<2, b+232, by, b+228, l2, bw, gM+53729, by)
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
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = a4 + 53729
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = a4 + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = a4 + 99017
	gO = m.G26
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	gQ = m.Env.PyErr_Format(m, gP, a4+98397, b+208)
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
	Fn1009(m, gx+53702, bq, gx+2354)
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
	jA = Fn1263(m)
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
	gm = 26280
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gl + gm
	jB = m.G39
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	jD = m.Env.PyErr_Format(m, jC, gl+49410, b+160)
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
	n = Fn1176(m, c, U, U)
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
	S = Fn1176(m, e, bH, bH)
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
	he = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = he
	aD = Fn1001(m, aC, cR, cS)
	a = m.M
	Fn975(m, bF)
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
	Fn1044(m, aD, bG, bG)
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
	bI = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[16])))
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
	hk = m.G8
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
	c4 = Fn1012(m, bI)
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
	bJ = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[17])))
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
	j = Fn1001(m, aG, dj, dk)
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
	hB = m.G16
	if dp == hB {
		goto br
	}
	hC = m.G22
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
	hW = m.G33
	if c == hW {
		goto ag
	}
	hX = m.G34
	if c == hX {
		goto ag
	}
	hY = m.G5
	if c != hY {
		goto bu
	}
ag:
	hZ = m.G33
	dU = base.B2i32(c == hZ)
bv:
	if dU != 0 {
		goto a8
	}
	h0 = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[3])))
	N = Fn998(m, h1)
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
	ht = m.G8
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
	de = Fn1012(m, bJ)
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
	hF = m.G39
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	hH = m.Env.PyErr_Format(m, hG, hE+98481, b+128)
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
	dy = 26280
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dx + dy
	hK = m.G39
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	hM = m.Env.PyErr_Format(m, hL, dx+49410, b+144)
	a = m.M
	hN = m.G5
	q = hN
	r = j
	s = e
	t = bN
	u = dw
	goto b
bF:
	dy = 99017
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
	hR = Fn1266(m, hQ, 2)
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
	ae = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[25])))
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
	h9 = m.G15
	if d3 == h9 {
		goto bL
	}
	ia = m.G5
	if O != ia {
		d4 = m.G1
		ib = *(*int32)(unsafe.Add(a, uint32(d3)+12))
		*(*int32)(unsafe.Add(a, uint32(b))) = d4 + 26609
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = ib
		ic = m.G26
		id = *(*int32)(unsafe.Add(a, uint32(ic)))
		ie = m.Env.PyErr_Format(m, id, d4+26051, b)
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
	aO = Fn1001(m, aN, d9, ea)
	a = m.M
	Fn975(m, bU)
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
	Fn1044(m, aO, ba, ba)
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
	en = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[26])))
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
	b0 = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[27])))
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
	l = Fn1001(m, aY, fo, fp)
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
	il = m.G15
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
	et = Fn1191(m, iv)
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
	jv = Fn1263(m)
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
	gf = 26280
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ge + gf
	jw = m.G39
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	jy = m.Env.PyErr_Format(m, jx, ge+49410, b+112)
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
	b1 = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[28])))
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
	k = Fn1001(m, aT, eH, eI)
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
	iz = m.G8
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
	ez = Fn1012(m, b0)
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
	iE = m.G8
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
	eC = Fn1012(m, b1)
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
	iJ = m.G16
	if eN == iJ {
		goto ck
	}
	iK = m.G22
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
	iW = Fn1263(m)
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
	fj = 26280
co:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fi + fj
	iX = m.G39
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	iZ = m.Env.PyErr_Format(m, iY, fi+49410, b+64)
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
	iN = m.G39
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	iP = m.Env.PyErr_Format(m, iO, iM+98481, b+32)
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
	eW = 26280
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eV + eW
	iQ = m.G39
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	iS = m.Env.PyErr_Format(m, iR, eV+49410, b+48)
	a = m.M
	q = d
	r = k
	s = c
	t = b5
	u = eU
	goto b
cu:
	eW = 99017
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
	iV = Fn1266(m, iU, 2)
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
	fj = 99017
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
	i2 = m.G16
	if fu == i2 {
		goto cy
	}
	i3 = m.G22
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
	i6 = m.G39
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	i8 = m.Env.PyErr_Format(m, i7, i5+98481, b+80)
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
	fD = 26280
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = fC + fD
	i9 = m.G39
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	jb = m.Env.PyErr_Format(m, ja, fC+49410, b+96)
	a = m.M
	q = d
	r = l
	s = c
	t = cc
	u = fB
	goto b
cG:
	fD = 99017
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
	je = Fn1266(m, jd, 2)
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
	jq = m.G22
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
	jj = m.G26
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	jl = m.Env.PyErr_Format(m, jk, ji+9702, b+16)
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
	jn = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[29])))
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
	ju = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[7])))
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
	gf = 99017
	goto ca
a6:
	gm = 99017
	goto a7
}
func Fn2422(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	js = *(*int64)(unsafe.Add(a, uint32(gJ)+uint32(_consts[30])))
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
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bC + 80712
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = bC + 3762
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bC + 99017
	gR = m.G26
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	gT = m.Env.PyErr_Format(m, gS, bC+98397, c+48)
	a = m.M
d:
	gD = m.G1
	Fn2297(m, gD+80326, 232, gD+2516)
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
	Fn2297(m, gF+80326, gE, gF+2516)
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
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[31])))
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
	gL = Fn2386(m, l3, l1+l2<<2, c+104, c+100, l2, b6, gK+80712)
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
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = bz + 80712
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = bz + 3762
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = bz + 99017
	gM = m.G26
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	gO = m.Env.PyErr_Format(m, gN, bz+98397, c+80)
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
	cS = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[32])))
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
	Fn2297(m, gl+80326, aT, gl+2516)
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
	g1 = m.G22
	if cV == g1 {
		goto bj
	}
	g2 = m.G16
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
	g6 = m.G22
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
	hm = m.G16
	if dx == hm {
		goto bp
	}
	hn = m.G22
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
	hz = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[33])))
	cm = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[34])))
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
	d5 = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[35])))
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
	jo = Fn2390(m)
	a = m.M
	if jo != 0 {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = f6
	f9 = m.G1
	if au != 0 {
		goto bA
	}
	ga = 26280
bB:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = f9 + ga
	jp = m.G39
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	jr = m.Env.PyErr_Format(m, jq, f9+49410, c+32)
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
	hb = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[33])))
	ce = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[36])))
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
	di = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[37])))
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
	g8 = m.G37
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	ha = Fn2319(m, db, g9)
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
	hd = m.G8
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	hf = m.Env.PyErr_GivenExceptionMatches(m, dg, he)
	a = m.M
	if hf == 0 {
		goto P
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bI:
	dh = Fn2300(m, ce)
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
	ds = Fn2289(m, a3, dr, dq)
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
	hq = m.G39
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	hs = m.Env.PyErr_Format(m, hr, hp+98481, c)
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
	dG = 26280
bS:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = dF + dG
	ht = m.G39
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	hv = m.Env.PyErr_Format(m, hu, dF+49410, c+16)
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
	dG = 99017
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
	hy = Fn2391(m, hx, 2)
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
	hB = m.G8
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	hD = m.Env.PyErr_GivenExceptionMatches(m, d3, hC)
	a = m.M
	if hD == 0 {
		goto ao
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bT:
	d4 = Fn2300(m, cm)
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
	ea = Fn2423(m, b, av)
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
	jg = m.G33
	if e == jg {
		goto aA
	}
	jh = m.G34
	if e == jh {
		goto aA
	}
	ji = m.G5
	if e != ji {
		goto bX
	}
aA:
	jj = m.G33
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
	ed = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[38])))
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
	ef = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[39])))
	hN = *(*int32)(unsafe.Add(a, uint32(v)+4))
	eg = *(*int32)(unsafe.Add(a, uint32(hN)+64))
	if eg == 0 {
		goto b5
	}
	hO = m.G1
	hP = m.Env.Py_EnterRecursiveCall(m, hO+12836)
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
	hS = m.G28
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	m.Env.PyErr_SetString(m, hT, hR+47128)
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
	eo = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[40])))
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
	er = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[41])))
	hZ = *(*int32)(unsafe.Add(a, uint32(E)+4))
	es = *(*int32)(unsafe.Add(a, uint32(hZ)+64))
	if es == 0 {
		goto b9
	}
	cn = 248
	h0 = m.G1
	h1 = m.Env.Py_EnterRecursiveCall(m, h0+12836)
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
	h4 = m.G28
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	m.Env.PyErr_SetString(m, h5, h3+47128)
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
	h7 = m.G33
	if e == h7 {
		goto aJ
	}
	h8 = m.G34
	if e == h8 {
		goto aJ
	}
	h9 = m.G5
	if e != h9 {
		goto ca
	}
aJ:
	ia = m.G33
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
	eN = Fn2406(m, d, id)
	a = m.M
	if eN < cp {
		cB = cp
		goto O
	}
	if eN == 0 {
		goto ce
	}
	ie = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[42])))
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
	eU = Fn2423(m, b, ir)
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
	bf = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[42])))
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
	bb = Fn2393(m, e, co, co)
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
	ic = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[43])))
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
	i6 = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[33])))
	cy = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[44])))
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
	e7 = Fn2406(m, b, iI)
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
	bh = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[42])))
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
	iV = m.G33
	if f == iV {
		goto aU
	}
	iW = m.G34
	if f == iW {
		goto aU
	}
	iX = m.G5
	if f != iX {
		goto cq
	}
aU:
	iY = m.G33
	fh = base.B2i32(f == iY)
cr:
	if fh != 0 {
		goto c
	}
	fi = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[33])))
	cx = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[44])))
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
	il = m.G33
	if G == il {
		goto aX
	}
	im = m.G34
	if G == im {
		goto aX
	}
	in = m.G5
	if G != in {
		goto cw
	}
aX:
	io = m.G33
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
	ii = m.G12
	if cq == ii {
		goto t
	}
	ij = m.G11
	if cq != ij {
		goto cy
	}
	if d != bd {
		goto t
	}
	be = 0
	goto u
cy:
	ik = m.G15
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
	iE = m.G33
	if q == iE {
		goto aZ
	}
	iF = m.G34
	if q == iF {
		goto aZ
	}
	iG = m.G5
	if q != iG {
		goto cz
	}
aZ:
	iH = m.G33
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
	iy = m.G33
	if H == iy {
		goto a0
	}
	iz = m.G34
	if H == iz {
		goto a0
	}
	iA = m.G5
	if H != iA {
		goto cB
	}
a0:
	iB = m.G33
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
	iv = m.G12
	if cs == iv {
		goto w
	}
	iw = m.G11
	if cs != iw {
		goto cD
	}
	if b != bf {
		goto w
	}
	bg = 1
	goto x
cD:
	ix = m.G15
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
	iP = m.G33
	if I == iP {
		goto a2
	}
	iQ = m.G34
	if I == iQ {
		goto a2
	}
	iR = m.G5
	if I != iR {
		goto cF
	}
a2:
	iS = m.G33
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
	iM = m.G12
	if cv == iM {
		goto z
	}
	iN = m.G11
	if cv != iN {
		goto cH
	}
	if b != bh {
		goto z
	}
	bi = 0
	goto A
cH:
	iO = m.G15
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
	i1 = m.G8
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	i3 = m.Env.PyErr_GivenExceptionMatches(m, fk, i2)
	a = m.M
	if i3 == 0 {
		goto a4
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cI:
	fl = Fn2300(m, cx)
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
	i8 = m.G8
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	ja = m.Env.PyErr_GivenExceptionMatches(m, fu, i9)
	a = m.M
	if ja == 0 {
		goto ar
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cJ:
	fv = Fn2300(m, cy)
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
	bl = Fn2393(m, e, -1, 1)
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
	jl = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[43])))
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
	ga = 99017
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
func Fn4686(m *base.Module, l0 int32) int32 {
	var a, b int32
	a = m.G5
	b = Fn4687(m, l0, a, 1)
	return b
}
func Fn7430(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	gw = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = gw
	iV = *(*int64)(unsafe.Add(a, uint32(cB)+uint32(_consts[46])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = U + 12706
	gJ = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto aU
	}
	cM = U + 7019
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
	cO = U + 26280
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cO
	gK = m.G26
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	gM = m.Env.PyErr_Format(m, gL, U+98397, b)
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
	Fn7271(m, cR+12676, 44, cR+1091)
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
	Fn7271(m, gi+12676, f7, gi+1091)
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
	dp = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[47])))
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
	cv = 46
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
	gT = m.G11
	gU = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[48])))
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
	g3 = m.G12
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
	X = 45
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
	hc = m.G11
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
	bA = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[49])))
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
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[49])))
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
	gy = Fn7424(m, l3, l1+l2<<2, b+56, b+72, l2, bp, gx+12706)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aN + 12706
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aN + 7679
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aN + 99017
	gC = m.G26
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	gE = m.Env.PyErr_Format(m, gD, aN+98397, b+32)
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
	cM = U + 7679
	goto aV
aW:
	cN = 1
	goto aX
aY:
	cO = U + 99017
	goto aZ
n:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = W
	if W != 0 {
		o = W
		goto a7
	}
	O = 0
	P = 45
	goto b
bv:
	gZ = m.G11
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)+48))
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)+8))
	g2 = m.T0[g1].(func(*base.Module, int32, int32) int32)(m, f, cW)
	a = m.M
	W = g2
	goto n
a4:
	gW = m.G12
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
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[50])))
	g6 = m.G11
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
	P = 45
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
	df = Fn7431(m, hi)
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
	hm = m.G11
	if hl == hm {
		dl = aV
		goto bB
	}
	Y = 0
	hn = Fn7432(m, b+80)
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
	ht = m.G33
	if l == ht {
		goto ar
	}
	hu = m.G34
	if l == hu {
		goto ar
	}
	hv = m.G5
	if l != hv {
		goto bD
	}
ar:
	hw = m.G33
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
	hx = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[51])))
	bU = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[52])))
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
	fi = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[53])))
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
	bb = 47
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
	bh = 46
	goto o
bF:
	d = m.Env.PyList_New(m, int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	if d != 0 {
		goto bM
	}
	cu = bT
	cv = 49
	goto ai
bG:
	dz = m.Env.PyErr_Occurred(m)
	a = m.M
	if dz == 0 {
		goto at
	}
	hz = m.G8
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	hB = m.Env.PyErr_GivenExceptionMatches(m, dz, hA)
	a = m.M
	if hB != 0 {
		goto bN
	}
	dA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dA
	bg = dA
	bh = 47
	goto o
at:
	bV = Fn7274(m, bU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bV
	if bV != 0 {
		L = bV
		goto bI
	}
	bg = 0
	bh = 47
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
	hF = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[51])))
	bZ = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[54])))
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
	dI = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[55])))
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
	aY = Fn7264(m, J, aX, aW, dQ)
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
	ia = m.G72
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
	ic = Fn7433(m, K, D)
	a = m.M
	cc = ic
aw:
	if cc == 0 {
		ag = x
		goto g
	}
Q:
	cd = m.G1
	Fn7271(m, cd+12676, x, cd+1091)
	a = m.M
	Fn7434(m, aq, b+92, b+88, b+84)
	a = m.M
	eN = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[47])))
	il = *(*int32)(unsafe.Add(a, uint32(B)+4))
	eO = *(*int32)(unsafe.Add(a, uint32(il)+76))
	if eO == 0 {
		goto b6
	}
	im = m.G33
	in = m.T0[eO].(func(*base.Module, int32, int32, int32) int32)(m, B, eN, im)
	a = m.M
	eP = in
b7:
	if 0 <= eP {
		goto b8
	}
	ag = 56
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
	ae = 51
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
	x = 51
	goto f
bS:
	dH = m.Env.PyErr_Occurred(m)
	a = m.M
	if dH == 0 {
		goto b9
	}
	hH = m.G8
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	hJ = m.Env.PyErr_GivenExceptionMatches(m, dH, hI)
	a = m.M
	if hJ == 0 {
		goto ax
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b9:
	b0 = Fn7274(m, bZ)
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
	hT = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[51])))
	b3 = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[54])))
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
	d6 = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[55])))
	hZ = *(*int32)(unsafe.Add(a, uint32(u)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(hZ)+72))
	if d7 == 0 {
		goto cg
	}
	h0 = m.T0[d7].(func(*base.Module, int32, int32) int32)(m, u, d6)
	a = m.M
	v = h0
ch:
	d8 = 54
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
	a3 = 53
	av = as
	goto p
cf:
	d3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d3 == 0 {
		goto aA
	}
	hV = m.G8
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
	ae = 54
	af = as
	goto U
aA:
	d5 = Fn7274(m, b3)
	a = m.M
	if d5 != 0 {
		u = d5
		goto az
	}
	a2 = 0
	a3 = 54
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
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h5
	eh = 0
	b6 = Fn7264(m, au, eg, ef, eh)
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
	ij = m.G30
	cc = base.B2i32(D == ij)
	goto aw
b6:
	io = m.G33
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
	ag = 57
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
	ce = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[57])))
	fn = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < fn {
		cf = ce
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = fn + 1
	iB = m.G1
	iC = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[57])))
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
	aB = Fn7264(m, N, bf, be, fQ)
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
	iE = m.G12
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
	iK = Fn7431(m, iJ)
	a = m.M
	az = iK
	goto s
cD:
	iG = m.G11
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
	iN = m.G33
	if y == iN {
		goto aO
	}
	iO = m.G34
	if y == iO {
		goto aO
	}
	iP = m.G5
	if y != iP {
		goto cO
	}
aO:
	iQ = m.G33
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
	cv = 48
	goto ai
}
func Fn7819(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	gV = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(l)+88)) = gV
	kv = *(*int64)(unsafe.Add(a, uint32(c1)+uint32(_consts[59])))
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
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = bp + 47888
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = bp + 3762
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = bp + 26280
	gY = m.G26
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	g0 = m.Env.PyErr_Format(m, gZ, bp+98397, l+16)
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
	Fn7660(m, gT+47869, 461, gT+1735)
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
	*(*int32)(unsafe.Add(a, uint32(l)+48)) = bY + 47888
	*(*int32)(unsafe.Add(a, uint32(l)+52)) = bY + 3762
	*(*int32)(unsafe.Add(a, uint32(l)+60)) = bY + 26280
	ks = m.G26
	kt = *(*int32)(unsafe.Add(a, uint32(ks)))
	ku = m.Env.PyErr_Format(m, kt, bY+98397, l+48)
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
	g8 = m.G23
	g9 = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[60])))
	if dc == g8 {
		goto a5
	}
	ha = m.G18
	if dc != ha {
		goto a6
	}
a5:
	hb = Fn7820(m, n, dd)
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
	Fn7660(m, gq+47869, v, gq+1735)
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
	g2 = Fn7760(m, l3, c2, l+80, l+72, l2, bo, g1+47888)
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
	gX = Fn7760(m, l3, c2, l+80, l+72, l2, bo, gW+47888)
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
	hd = m.G33
	if N == hd {
		goto X
	}
	he = m.G34
	if N == he {
		goto X
	}
	hf = m.G5
	if N != hf {
		goto bj
	}
X:
	hg = m.G33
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
	b9 = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[61])))
	di = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < di {
		e = b9
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = di + 1
	hi = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[61])))
	e = hj
Z:
	dj = *(*int32)(unsafe.Add(a, uint32(n)+4))
	hk = m.G23
	hl = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[62])))
	if dj == hk {
		goto bm
	}
	hm = m.G18
	if dj != hm {
		goto bn
	}
bm:
	hn = Fn7820(m, n, dk)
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
	ca = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[63])))
	du = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < du {
		b = ca
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = du + 1
	hu = m.G1
	hv = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[63])))
	b = hv
ac:
	dv = *(*int32)(unsafe.Add(a, uint32(n)+4))
	hw = m.G23
	hx = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[64])))
	if dv == hw {
		goto br
	}
	hy = m.G18
	if dv != hy {
		goto bs
	}
br:
	hz = Fn7820(m, n, dw)
	a = m.M
	o = hz
bt:
	if o == 0 {
		goto ad
	}
	hB = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[65])))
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
	hE = m.G15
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
	cd = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[66])))
	dH = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < dH {
		g = cd
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = dH + 1
	hQ = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[66])))
	g = hR
ag:
	dK = *(*int32)(unsafe.Add(a, uint32(n)+4))
	hX = m.G23
	hY = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[67])))
	if dK == hX {
		goto bB
	}
	hZ = m.G18
	if dK != hZ {
		goto bC
	}
bB:
	h0 = Fn7820(m, n, dL)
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
	hp = m.G33
	if O == hp {
		goto ai
	}
	hq = m.G34
	if O == hq {
		goto ai
	}
	hr = m.G5
	if O != hr {
		goto bF
	}
ai:
	hs = m.G33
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
	dE = Fn7767(m, hO)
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
	hS = m.G23
	hT = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[64])))
	if dI == hS {
		goto bN
	}
	hU = m.G18
	if dI != hU {
		goto bO
	}
bN:
	hV = Fn7820(m, n, dJ)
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
	h2 = m.G33
	if R == h2 {
		goto aj
	}
	h3 = m.G34
	if R == h3 {
		goto aj
	}
	h4 = m.G5
	if R != h4 {
		goto bQ
	}
aj:
	h5 = m.G33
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
	h6 = m.G23
	h7 = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[68])))
	if dR == h6 {
		goto bS
	}
	h8 = m.G18
	if dR != h8 {
		goto bT
	}
bS:
	h9 = Fn7820(m, n, dS)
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
	ib = m.G33
	if p == ib {
		goto ap
	}
	ic = m.G34
	if p == ic {
		goto ap
	}
	id = m.G5
	if p != id {
		goto bW
	}
ap:
	ie = m.G33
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
	cf = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[69])))
	dX = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < dX {
		P = cf
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = dX + 1
	ih = m.G1
	ii = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[69])))
	P = ii
g:
	ij = *(*int32)(unsafe.Add(a, uint32(P)+4))
	ik = m.G11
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
	im = m.G23
	in = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[70])))
	if d2 == im {
		goto b1
	}
	io = m.G18
	if d2 != io {
		goto b2
	}
b1:
	ip = Fn7820(m, n, d3)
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
	ir = m.G33
	if Q == ir {
		goto as
	}
	is = m.G34
	if Q == is {
		goto as
	}
	it = m.G5
	if Q != it {
		goto b6
	}
as:
	iu = m.G33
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
	ch = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[66])))
	d8 = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < d8 {
		c = ch
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = d8 + 1
	iw = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[66])))
	c = ix
au:
	iy = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[71])))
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
	eb = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[72])))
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
	iH = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[73])))
	ed = Fn7821(m, h, iH)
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
	iI = m.G11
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
	i2 = m.G15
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
	jv = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[74])))
	eG = Fn7790(m, d, jv)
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
	iM = m.G11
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
	iQ = m.G15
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
	iK = Fn7762(m, d)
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
	iO = Fn7762(m, d)
	a = m.M
	cj = iO
	goto aB
cn:
	iR = m.G11
	if ck != iR {
		goto cp
	}
	iS = m.G11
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
	iV = m.G12
	if ck == iV {
		iW = m.G12
		iX = *(*int32)(unsafe.Add(a, uint32(iW)+44))
		iY = m.T0[iX].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		bs = iY
		goto aC
	}
	iZ = m.G1
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[75])))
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
	i3 = m.G11
	if cl != i3 {
		goto cq
	}
	i4 = m.G11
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
	i7 = m.G12
	if cl == i7 {
		i8 = m.G12
		i9 = *(*int32)(unsafe.Add(a, uint32(i8)+44))
		ja = m.T0[i9].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		bv = ja
		goto aE
	}
	jb = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[75])))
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
	je = m.G15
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
	jf = m.G11
	if cm != jf {
		goto ct
	}
	jg = m.G11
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
	jj = m.G12
	if cm == jj {
		jk = m.G12
		jl = *(*int32)(unsafe.Add(a, uint32(jk)+44))
		jm = m.T0[jl].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		bw = jm
		goto aI
	}
	jn = m.G1
	jo = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[75])))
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
	jr = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[76])))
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
	bx = Fn7797(m, l+80, 3, js+jt+1, ev<<(uint(ew)%32)>>(uint(ex)%32)+int32(uint32(ev)>>(uint(ey)%32))&ez|(eu<<(uint(ew)%32)>>(uint(ex)%32)+int32(uint32(eu)>>(uint(ey)%32))&ez))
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
	cp = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[65])))
	eH = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < eH {
		j = cp
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = eH + 1
	jx = m.G1
	jy = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[65])))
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
	aJ = Fn7822(m, f, aI)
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
	aL = Fn7822(m, aJ, aK)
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
	k = Fn7823(m, e, aL)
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
	eV = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[63])))
	if b == eV {
		goto P
	}
	jA = m.G5
	if b == jA {
		goto cx
	}
	jB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jC = m.G15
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
	e4 = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[77])))
	if b == e4 {
		goto r
	}
	jU = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jV = m.G15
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
	fd = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[78])))
	if b == fd {
		goto t
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	j8 = m.G15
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
	aR = Fn7777(m, j, k)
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
	jO = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[77])))
	jP = m.G5
	if jO == jP {
		goto r
	}
	jQ = m.G1
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[78])))
	jS = m.G5
	if jR != jS {
		goto Q
	}
	goto t
P:
	aM = Fn7777(m, k, j)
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
	e1 = Fn7767(m, jM)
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
	fa = Fn7767(m, j5)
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
	bA = Fn7777(m, aN, k)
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
	fj = Fn7767(m, ki)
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
	aP = Fn7777(m, aO, j)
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
	kp = m.G26
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	kr = m.Env.PyErr_Format(m, kq, ko+62991, l)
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
	bB = Fn7777(m, S, aQ)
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
func Fn11776(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var be, gR, b, cg, bA, bB, ch, bC, ci, bD, cj, gS, gT, ck, gU, cl int32
	var gV, cm, bE, cn, gW, co, gX, cp, bF, gY, bf, gZ, g0, g1, bg, cq int32
	var cr, bh, cs, ct, bi, cu, bG, bH, bI, cv, g2, cw, g3, cx, bJ, g4 int32
	var cy, g5, cz, l, n, d, cA, cB, g6, g7, cC, cD, ai, g8, cE, cF int32
	var cG, g9, ha, hb, bj, cH, cI, bk, cJ, cK, cL, hc, ar, bl, hd, he int32
	var e, cM, cN, hf, hg, as, c, cO, cP, hh, hi, hj, hk, cQ, hl, hm int32
	var k, hn, ho, hp, hq, cR, cS, cT, cU, hr, bK, hs, at, cV, cW, ht int32
	var hu, hv, cX, A, hw, hx, bm, au, cY, cZ, c0, c1, hy, c2, bL, hz int32
	var c3, c4, c5, T, av, aw, c6, h, c7, c8, c9, da, db, dc, dd, hA int32
	var hB, de, df, bn, dg, hC, dh, bM, di, dj, ax, hD, hE, hF, hG, bN int32
	var dk, dl, dm, hH, hI, hJ, bo, dn, bO, do, dp, dq, bP, ay, az, dr int32
	var ds, o, dt, du, hK, bQ, U, aA, dv, hL, hM, dw, dx, dy, dz, dA int32
	var aB, aC, dB, dC, dD, dE, V, p, hN, hO, hP, hQ, dF, dG, bR, dH int32
	var dI, dJ, hR, bS, hS, aD, dK, dL, hT, hU, hV, dM, H, hW, hX, bT int32
	var bU, dN, dO, dP, dQ, dR, dS, aE, aj, bp, dT, dU, dV, dW, dX, dY int32
	var dZ, bq, d0, d1, d2, d3, d4, hY, d5, d6, hZ, h0, h1, d7, d8, h2 int32
	var bV, h3, aF, d9, ea, h4, h5, h6, eb, x, bW, br, L, h7, h8, bs int32
	var W, ec, ed, ee, ef, h9, eg, bX, ia, eh, ei, ej, aG, aH, X, ek int32
	var i, el, em, en, eo, ep, eq, er, es, et, ib, ic, eu, ev, bt, ew int32
	var id, ex, bY, ey, ez, aI, ie, ig, ih, ii, bZ, eA, eB, eC, ij, ik int32
	var il, bu, eD, b0, eE, eF, b1, eG, aJ, aK, eH, eI, q, eJ, eK, im int32
	var b2, N, aL, in, io, eL, eM, eN, eO, eP, f, y, ak, ip, iq, eQ int32
	var eR, b3, eS, eT, ir, is, it, iu, eU, aM, b4, eV, eW, iv, eX, eY int32
	var eZ, e0, aN, b5, e1, e2, e3, e4, iw, e5, e6, ix, e7, aO, b6, e8 int32
	var e9, z, fa, fb, fc, fd, fe, ff, fg, g, fh, iy, b7, iz, aP, fi int32
	var fj, iA, iB, iC, fk, I, iD, iE, b8, b9, fl, fm, fn, fo, aQ, al int32
	var fp, fq, fr, B, fs, ft, fu, fv, iF, iG, iH, iI, fw, fx, fy, iJ int32
	var aR, iK, iL, iM, iN, fz, fA, fB, fC, ca, fD, fE, cb, fF, fG, fH int32
	var fI, iO, J, fJ, fK, fL, fM, iP, iQ, iR, iS, j, fN, fO, fP, fQ int32
	var fR, iT, iU, Y, fS, fT, fU, fV, iV, iW, iX, iY, fW, fX, fY, iZ int32
	var cc, i0, aS, fZ, f0, i1, i2, i3, f1, K, i4, i5, cd, ce, f2, f3 int32
	var f4, f5, f6, am, aT, f7, bv, f8, f9, ga, gb, gc, gd, ge, gf, gg int32
	var gh, gi, C, Z, aa, ab, gj, gk, gl, aU, aV, aW, aX, aY, aZ, a0 int32
	var a1, a2, a3, a4, gm, gn, gp, gq, gr, gs, gt, i6, gu, gv, i7, i8 int32
	var i9, ac, ad, ae, af, ag, cf, r, s, t, u, v, w, gw, gx, a5 int32
	var a6, a7, a8, ah, gy, gz, an, ao, ap, aq, gA, gB, D, E, F, G int32
	var O, P, Q, R, S, gC, bw, a9, ba, bb, bc, gD, gE, gF, gG, gH int32
	var gI, gJ, gK, bx, gL, gM, by, gN, gO, bz, gP, gQ, bd int32
	var ja, jb int64
	_, _, _, _, _, _, _, _, _ = g1, g8, hb, hG, hJ, h1, ii, il, i9
	be = 0
	gR = m.G0
	b = gR - 192
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = 0
	cg = m.G1
	ja = *(*int64)(unsafe.Add(a, uint32(cg)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ja
	jb = *(*int64)(unsafe.Add(a, uint32(cg)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = jb
	if l3 == be {
		goto K
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bA < 0 {
		goto q
	}
	if bA == 0 {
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
		goto a1
	default:
	}
a2:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	ai = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ai + 52938
	g8 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto a3
	}
	cE = ai + 7019
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cE
	if l2 < 1 {
		goto a5
	}
	cF = 3
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cF
	if l2 < 1 {
		goto a7
	}
	cG = ai + 26280
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cG
	g9 = m.G26
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	hb = m.Env.PyErr_Format(m, ha, ai+98397, b)
	a = m.M
h:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if bj == 0 {
		goto r
	}
	cH = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < cH {
		goto r
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = cI
	if cI != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
r:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if bk == 0 {
		goto s
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < cJ {
		goto s
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = cK
	if cK != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
s:
	cL = m.G1
	Fn11639(m, cL+52931, 191, cL+3007)
	a = m.M
	bd = 0
i:
	m.G0 = b + 192
	return bd
O:
	if a9 == 0 {
		goto t
	}
	gD = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < gD {
		goto t
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = gE
	if gE != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
t:
	if ba == 0 {
		goto u
	}
	gF = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < gF {
		goto u
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = gG
	if gG != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
u:
	if bc == 0 {
		goto v
	}
	gH = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < gH {
		goto v
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = gI
	if gI != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
v:
	gJ = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < gJ {
		goto P
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = gK
	if gK != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
P:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if bx == 0 {
		goto w
	}
	gL = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < gL {
		goto w
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = gM
	if gM != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
w:
	by = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if by == 0 {
		goto x
	}
	gN = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < gN {
		goto x
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = gO
	if gO != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
x:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if bz == 0 {
		bd = bb
		goto i
	}
	gP = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < gP {
		bd = bb
		goto i
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = gQ
	if gQ != 0 {
		bd = bb
		goto i
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
	bd = bb
	goto i
d:
	gC = m.G1
	Fn11639(m, gC+52931, R, gC+3007)
	a = m.M
	bw = O
	a9 = P
	ba = Q
	bb = cB
	bc = S
	goto O
b:
	O = D
	P = E
	Q = F
	R = G
	S = 0
	goto d
a9:
	hc = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[82])))
	bl = *(*int32)(unsafe.Add(a, uint32(ar)))
	if cC != 1 {
		goto ba
	}
	if 1073741823 < bl {
		e = ar
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bl + 1
	hd = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[82])))
	e = he
bb:
	cM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cM {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cM + 1
bc:
	cN = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = hf
	hg = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = d
	as = 0
	c = m.Env.PyObject_VectorcallMethod(m, hg, b+160, int32(-2147483646), as)
	a = m.M
	cO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cO {
		goto Q
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cP
	if cP != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
Q:
	if c != 0 {
		goto bd
	}
	O = d
	P = e
	Q = 0
	R = 195
	S = as
	goto d
j:
	d = *(*int32)(unsafe.Add(a, uint32(b)+176))
	cA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cA {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cA + 1
be:
	cB = 0
	g6 = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[81])))
	cC = m.Env.PySequence_Contains(m, d, g7)
	a = m.M
	if cB <= cC {
		goto a9
	}
	cD = 0
	D = d
	E = cD
	F = cD
	G = 193
	goto b
K:
	switch l2 + -1 {
	case 0:
		bG = 0
		bH = be
		goto R
	case 1:
		ct = be
		goto S
	case 2:
		goto bf
	default:
		goto a2
	}
q:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if bg == 0 {
		goto h
	}
	cq = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < cq {
		goto h
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = cr
	if cr != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
	goto h
L:
	gS = m.G1
	gT = Fn11735(m, l3, l1+l2<<2, b+160, b+176, l2, bA, gS+52938)
	a = m.M
	if gT < 0 {
		goto q
	}
	ck = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if ck != 0 {
		bE = ck
		goto bg
	}
	gU = m.G34
	cl = *(*int32)(unsafe.Add(a, uint32(gU)))
	if 1073741823 < cl {
		goto bh
	}
	gV = m.G34
	*(*int32)(unsafe.Add(a, uint32(gV))) = cl + 1
bh:
	cm = m.G34
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cm
	bE = cm
bg:
	cn = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if cn != 0 {
		bF = cn
		goto bi
	}
	gW = m.G34
	co = *(*int32)(unsafe.Add(a, uint32(gW)))
	if 1073741823 < co {
		goto bj
	}
	gX = m.G34
	*(*int32)(unsafe.Add(a, uint32(gX))) = co + 1
bj:
	cp = m.G34
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cp
	bF = cp
bi:
	if l2 != 0 {
		l = bE
		n = bF
		goto j
	}
	gY = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if gY != 0 {
		l = bE
		n = bF
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+144))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 1
	bf = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bf + 52938
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bf + 7679
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bf + 99017
	gZ = m.G26
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g1 = m.Env.PyErr_Format(m, g0, bf+98397, b+128)
	a = m.M
	goto q
M:
	bD = *(*int32)(unsafe.Add(a, uint32(l1)))
	cj = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < cj {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = cj + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bD
	goto L
N:
	bC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < ci {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = ci + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bC
	goto M
a1:
	bB = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < ch {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = ch + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bB
	goto N
R:
	bI = *(*int32)(unsafe.Add(a, uint32(l1)))
	cv = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < cv {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = cv + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bI
	if bG != 0 {
		bJ = bG
		goto bo
	}
	g2 = m.G34
	cw = *(*int32)(unsafe.Add(a, uint32(g2)))
	if 1073741823 < cw {
		goto bp
	}
	g3 = m.G34
	*(*int32)(unsafe.Add(a, uint32(g3))) = cw + 1
bp:
	cx = m.G34
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cx
	bJ = cx
bo:
	if bH != 0 {
		l = bJ
		n = bH
		goto j
	}
	g4 = m.G34
	cy = *(*int32)(unsafe.Add(a, uint32(g4)))
	if 1073741823 < cy {
		goto bq
	}
	g5 = m.G34
	*(*int32)(unsafe.Add(a, uint32(g5))) = cy + 1
bq:
	cz = m.G34
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cz
	l = bJ
	n = cz
	goto j
S:
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < cu {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = cu + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bi
	bG = bi
	bH = ct
	goto R
bf:
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cs = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < cs {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = cs + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bh
	ct = bh
	goto S
a3:
	cE = ai + 7679
	goto a4
a5:
	cF = 1
	goto a6
a7:
	cG = ai + 99017
	goto a8
k:
	gA = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < gA {
		D = d
		E = ao
		F = ap
		G = aq
		goto b
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = gB
	if gB != 0 {
		D = d
		E = ao
		F = ap
		G = aq
		goto b
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	D = d
	E = ao
	F = ap
	G = aq
	goto b
l:
	if ah == 0 {
		goto y
	}
	gy = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gy {
		goto y
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = gz
	if gz != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
y:
	if a5 == 0 {
		D = d
		E = a6
		F = a7
		G = a8
		goto b
	}
	an = a5
	ao = a6
	ap = a7
	aq = a8
	goto k
c:
	gw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gw {
		a5 = s
		a6 = t
		a7 = u
		a8 = v
		ah = w
		goto l
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gx
	if gx != 0 {
		a5 = s
		a6 = t
		a7 = u
		a8 = v
		ah = w
		goto l
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	a5 = s
	a6 = t
	a7 = u
	a8 = v
	ah = w
	goto l
f:
	cf = 0
	if ac == cf {
		a5 = cf
		a6 = ad
		a7 = ae
		a8 = af
		ah = ag
		goto l
	}
	r = ac
	s = cf
	t = ad
	u = ae
	v = af
	w = ag
	goto c
T:
	gq = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gq {
		goto U
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = gr
	if gr != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
U:
	gs = 0
	gt = 197
	i6 = Fn11646(m)
	a = m.M
	if i6 != 0 {
		ac = N
		ad = e
		ae = c
		af = gt
		ag = gs
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = gp
	gu = m.G1
	if N != 0 {
		goto bt
	}
	gv = 26280
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gu + gv
	i7 = m.G39
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	i9 = m.Env.PyErr_Format(m, i8, gu+49410, b+64)
	a = m.M
	ac = N
	ad = e
	ae = c
	af = gt
	ag = gs
	goto f
V:
	O = d
	P = g
	Q = c
	R = 198
	S = as
	goto d
z:
	gm = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < gm {
		ac = aZ
		ad = a0
		ae = a1
		af = a2
		ag = a4
		goto f
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = gn
	if gn != 0 {
		ac = aZ
		ad = a0
		ae = a1
		af = a2
		ag = a4
		goto f
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
	ac = aZ
	ad = a0
	ae = a1
	af = a2
	ag = a4
	goto f
g:
	aZ = aU
	a0 = aV
	a1 = aW
	a2 = aX
	a3 = aY
	a4 = 0
	goto z
W:
	aU = gl
	aV = g
	aW = c
	aX = 198
	aY = B
	goto g
X:
	O = Y
	P = g
	Q = c
	R = gk
	S = j
	goto d
A:
	gk = 202
	goto X
e:
	gj = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < gj {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = gj + 1
bv:
	bw = C
	a9 = Z
	ba = aa
	bb = C
	bc = ab
	goto O
Y:
	m.Env.X_Py_Dealloc(m, ge)
	a = m.M
	C = gf
	Z = gg
	aa = gh
	ab = gi
	goto e
Z:
	if d7 != 0 {
		goto bw
	}
	g = e
B:
	fh = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[83])))
	b7 = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[87])))
	iz = *(*int32)(unsafe.Add(a, uint32(b7)+12))
	aP = m.Env.X_PyDict_GetItem_KnownHash(m, iy, b7, iz)
	a = m.M
	if aP == 0 {
		goto bx
	}
	fi = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < fi {
		I = aP
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = fi + 1
	I = aP
aa:
	iD = *(*int32)(unsafe.Add(a, uint32(I)+4))
	iE = m.G32
	if iD == iE {
		goto by
	}
	aQ = I
	al = 0
	fp = b + 164
	fq = -2147483648
bz:
	fr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fr
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = al
	B = Fn11643(m, aQ, fp, fq)
	a = m.M
	if al == fr {
		goto C
	}
	fs = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fs {
		goto C
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = ft
	if ft != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
C:
	fu = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fu {
		goto ab
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fv
	if fv != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
ab:
	if B != 0 {
		goto bA
	}
	O = d
	P = g
	Q = c
	R = 198
	S = 0
	goto d
ba:
	if 1073741823 < bl {
		k = ar
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bl + 1
	hl = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[82])))
	k = hm
bB:
	hn = m.G33
	if l == hn {
		goto ac
	}
	ho = m.G34
	if l == ho {
		goto ac
	}
	hp = m.G5
	if l != hp {
		goto bC
	}
ac:
	hq = m.G33
	cT = base.B2i32(l == hq)
bD:
	if cT != 0 {
		goto bE
	}
	V = d
	p = k
bF:
	hN = m.G33
	if p == hN {
		goto ad
	}
	hO = m.G34
	if p == hO {
		goto ad
	}
	hP = m.G5
	if p != hP {
		goto bG
	}
ad:
	hQ = m.G33
	dH = base.B2i32(p == hQ)
bH:
	if dH != 0 {
		goto bI
	}
	dI = 0
	C = V
	Z = p
	aa = dI
	ab = dI
	goto e
bd:
	hh = m.G33
	if l == hh {
		goto ae
	}
	hi = m.G34
	if l == hi {
		goto ae
	}
	hj = m.G5
	if l != hj {
		goto bJ
	}
ae:
	hk = m.G33
	d7 = base.B2i32(l == hk)
	goto Z
bJ:
	cQ = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if 0 <= cQ {
		d7 = cQ
		goto Z
	}
	D = d
	E = e
	F = c
	G = 196
	goto b
bC:
	cR = 0
	cS = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if cR <= cS {
		cT = cS
		goto bD
	}
	D = d
	E = k
	F = cR
	G = 205
	goto b
D:
	D = d
	E = k
	F = 0
	G = 206
	goto b
af:
	d3 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < d3 {
		goto ag
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = d4
	if d4 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ag:
	hY = Fn11646(m)
	a = m.M
	if hY != 0 {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d2
	d5 = m.G1
	if U != 0 {
		goto bL
	}
	d6 = 26280
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d5 + d6
	hZ = m.G39
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	h1 = m.Env.PyErr_Format(m, h0, d5+49410, b+112)
	a = m.M
bK:
	ac = U
	ad = k
	ae = 0
	af = 206
	ag = 0
	goto f
ah:
	D = V
	E = p
	F = d0
	G = d1
	goto b
bN:
	bR = 0
	r = A
	s = bR
	t = k
	u = bR
	v = 206
	w = bR
	goto c
bO:
	aU = bm
	aV = k
	aW = 0
	aX = 206
	aY = au
	goto g
bE:
	cU = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[83])))
	bK = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[84])))
	hs = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	at = m.Env.X_PyDict_GetItem_KnownHash(m, hr, bK, hs)
	a = m.M
	if at == 0 {
		goto bP
	}
	cV = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cV {
		A = at
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = cV + 1
	A = at
ai:
	hw = *(*int32)(unsafe.Add(a, uint32(A)+4))
	hx = m.G32
	if hw != hx {
		goto bQ
	}
	bm = *(*int32)(unsafe.Add(a, uint32(A)+8))
	au = *(*int32)(unsafe.Add(a, uint32(A)+12))
	cY = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cY {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = cY + 1
bR:
	cZ = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < cZ {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = cZ + 1
bS:
	c0 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < c0 {
		goto aj
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = c1
	if c1 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = au
	hy = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[85])))
	if c2 == 0 {
		goto bO
	}
	c4 = b + 160
	c5 = 2
	T = c2
	av = bm
	aw = au
bT:
	c6 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < c6 {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = c6 + 1
bU:
	h = m.Env.PyObject_Vectorcall(m, av, c4, c5, T)
	a = m.M
	if aw == 0 {
		goto E
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < c7 {
		goto E
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = c8
	if c8 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
E:
	c9 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < c9 {
		goto ak
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = da
	if da != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ak:
	db = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < db {
		goto al
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dc
	if dc != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
al:
	if h == 0 {
		goto D
	}
	dd = *(*int32)(unsafe.Add(a, uint32(h)+4))
	hA = m.G16
	if dd == hA {
		goto bV
	}
	hB = m.G22
	if dd != hB {
		goto bW
	}
	de = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if de != 2 {
		ax = de
		goto am
	}
	df = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(df)))
	dg = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < dg {
		dh = df
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = dg + 1
	hC = *(*int32)(unsafe.Add(a, uint32(h)+12))
	dh = hC
bX:
	bM = *(*int32)(unsafe.Add(a, uint32(dh)+4))
	di = *(*int32)(unsafe.Add(a, uint32(bM)))
	if di <= 1073741823 {
		dp = bn
		dq = di
		bP = bM
		goto an
	}
	ay = bn
	az = bM
ao:
	dr = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dr {
		aB = ay
		aC = az
		goto m
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ds
	if ds == 0 {
		dy = ay
		dz = h
		dA = az
		goto ap
	}
	aB = ay
	aC = az
m:
	dB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dB {
		goto aq
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dC
	if dC != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aq:
	dD = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dD {
		goto ar
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dE
	if dE != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ar:
	V = aB
	p = aC
	goto bF
bP:
	cW = m.Env.PyErr_Occurred(m)
	a = m.M
	if cW == 0 {
		goto bY
	}
	ht = m.G8
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	hv = m.Env.PyErr_GivenExceptionMatches(m, cW, hu)
	a = m.M
	if hv == 0 {
		goto D
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bY:
	cX = Fn11659(m, bK)
	a = m.M
	if cX == 0 {
		goto D
	}
	A = cX
	goto ai
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = d
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bL
	hz = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[85])))
	if c3 == bL {
		goto bN
	}
	c4 = b + 164
	c5 = -2147483647
	T = c3
	av = A
	aw = bL
	goto bT
ap:
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
	aB = dy
	aC = dA
	goto m
bZ:
	dt = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dt {
		goto as
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = du
	if du != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
as:
	hK = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(hK)+112))
	U = m.T0[bQ].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if U != 0 {
		goto b0
	}
	d2 = 0
	goto af
at:
	an = h
	ao = k
	ap = 0
	aq = 206
	goto k
bW:
	o = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if o != 0 {
		goto bZ
	}
	goto at
an:
	*(*int32)(unsafe.Add(a, uint32(bP))) = dq + 1
	ay = dp
	az = bP
	goto ao
b1:
	bo = *(*int32)(unsafe.Add(a, uint32(h)+16))
	dn = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < dn {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = dn + 1
b2:
	bO = *(*int32)(unsafe.Add(a, uint32(h)+20))
	do = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741824 <= do {
		ay = bo
		az = bO
		goto ao
	}
	dp = bo
	dq = do
	bP = bO
	goto an
am:
	if ax < 3 {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 2
	hD = m.G1
	hE = m.G39
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	hG = m.Env.PyErr_Format(m, hF, hD+98481, b+80)
	a = m.M
	goto at
bV:
	dj = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if dj == 2 {
		goto b1
	}
	ax = dj
	goto am
b3:
	bN = 0
	dk = 206
	if ax < bN {
		an = h
		ao = k
		ap = bN
		aq = dk
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ax
	dl = m.G1
	if ax == 1 {
		goto b4
	}
	dm = 26280
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dl + dm
	hH = m.G39
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	hJ = m.Env.PyErr_Format(m, hI, dl+49410, b+96)
	a = m.M
	an = h
	ao = k
	ap = bN
	aq = dk
	goto k
b4:
	dm = 99017
	goto b5
b0:
	aA = m.T0[bQ].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if aA == 0 {
		d2 = 1
		goto af
	}
	dv = 0
	hL = m.T0[bQ].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	hM = Fn11647(m, hL, 2)
	a = m.M
	if !(dv <= hM) {
		aZ = U
		a0 = k
		a1 = dv
		a2 = 206
		a3 = o
		a4 = aA
		goto z
	}
	dw = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dw {
		aB = U
		aC = aA
		goto m
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dx
	if dx != 0 {
		aB = U
		aC = aA
		goto m
	}
	dy = U
	dz = o
	dA = aA
	goto ap
bG:
	dF = 0
	dG = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if dF <= dG {
		dH = dG
		goto bH
	}
	d0 = dF
	d1 = 207
	goto ah
bI:
	dJ = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[83])))
	bS = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[88])))
	hS = *(*int32)(unsafe.Add(a, uint32(bS)+12))
	aD = m.Env.X_PyDict_GetItem_KnownHash(m, hR, bS, hS)
	a = m.M
	if aD == 0 {
		goto b6
	}
	dK = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dK {
		H = aD
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = dK + 1
	H = aD
au:
	hW = *(*int32)(unsafe.Add(a, uint32(H)+4))
	hX = m.G32
	if hW == hX {
		goto b7
	}
	dR = b + 164
	dS = -2147483646
	aE = H
	aj = 0
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aj
	bp = Fn11643(m, aE, dR, dS)
	a = m.M
	if aj == 0 {
		goto F
	}
	dT = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dT {
		goto F
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dU
	if dU != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
F:
	dV = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dV {
		goto av
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dW
	if dW != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
av:
	if bp == 0 {
		goto G
	}
	dX = *(*int32)(unsafe.Add(a, uint32(V)))
	if dX <= 1073741823 {
		goto b9
	}
	dY = 0
	C = bp
	Z = p
	aa = dY
	ab = dY
	goto e
G:
	d0 = 0
	d1 = 208
	goto ah
b6:
	dL = m.Env.PyErr_Occurred(m)
	a = m.M
	if dL == 0 {
		goto ca
	}
	hT = m.G8
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	hV = m.Env.PyErr_GivenExceptionMatches(m, dL, hU)
	a = m.M
	if hV == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ca:
	dM = Fn11659(m, bS)
	a = m.M
	if dM == 0 {
		goto G
	}
	H = dM
	goto au
b7:
	bT = *(*int32)(unsafe.Add(a, uint32(H)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(H)+12))
	dN = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < dN {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = dN + 1
cb:
	dO = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < dO {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = dO + 1
cc:
	dP = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dP {
		goto aw
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dQ
	if dQ != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aw:
	dR = b + 160
	dS = 3
	aE = bT
	aj = bU
	goto b8
b9:
	dZ = dX + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dZ
	bq = 0
	if dZ != 0 {
		C = bp
		Z = p
		aa = bq
		ab = bq
		goto e
	}
	ge = V
	gf = bp
	gg = p
	gh = bq
	gi = bq
	goto Y
bL:
	d6 = 99017
	goto bM
bw:
	d8 = m.G1
	h2 = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[83])))
	bV = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[84])))
	h3 = *(*int32)(unsafe.Add(a, uint32(bV)+12))
	aF = m.Env.X_PyDict_GetItem_KnownHash(m, h2, bV, h3)
	a = m.M
	if aF == 0 {
		goto cd
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < d9 {
		x = aF
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = d9 + 1
	x = aF
ax:
	bW = 197
	br = 0
	L = Fn11767(m, c, br, br)
	a = m.M
	if L != 0 {
		goto ce
	}
	r = x
	s = br
	t = e
	u = c
	v = bW
	w = 0
	goto c
cd:
	ea = m.Env.PyErr_Occurred(m)
	a = m.M
	if ea == 0 {
		goto ay
	}
	h4 = m.G8
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	h6 = m.Env.PyErr_GivenExceptionMatches(m, ea, h5)
	a = m.M
	if h6 != 0 {
		goto cf
	}
	O = d
	P = e
	Q = c
	R = 197
	S = as
	goto d
ay:
	eb = Fn11659(m, bV)
	a = m.M
	if eb != 0 {
		x = eb
		goto ax
	}
	O = d
	P = e
	Q = c
	R = 197
	S = as
	goto d
cf:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ay
ce:
	h7 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	h8 = m.G32
	if h7 != h8 {
		goto cg
	}
	bs = *(*int32)(unsafe.Add(a, uint32(x)+8))
	W = *(*int32)(unsafe.Add(a, uint32(x)+12))
	ec = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ec {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ec + 1
ch:
	ed = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < ed {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = ed + 1
ci:
	ee = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ee {
		goto az
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ef
	if ef != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
az:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = W
	h9 = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[85])))
	if eg == 0 {
		goto cj
	}
	ei = b + 160
	ej = 2
	aG = bs
	aH = W
	X = eg
ck:
	ek = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ek {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ek + 1
cl:
	i = m.Env.PyObject_Vectorcall(m, aG, ei, ej, X)
	a = m.M
	if aH == 0 {
		goto H
	}
	el = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < el {
		goto H
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = em
	if em != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
H:
	en = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < en {
		goto aA
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = eo
	if eo != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aA:
	ep = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ep {
		goto aB
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = eq
	if eq != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aB:
	er = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < er {
		goto aC
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = es
	if es != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aC:
	if i != 0 {
		goto cm
	}
	D = d
	E = e
	F = c
	G = 197
	goto b
n:
	fd = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fd {
		goto aD
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fe
	if fe != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aD:
	ff = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ff {
		g = y
		goto B
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fg
	if fg != 0 {
		g = y
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = y
	goto B
cn:
	r = x
	s = 0
	t = e
	u = c
	v = bW
	w = L
	goto c
cj:
	fb = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fb {
		goto aE
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fc
	if fc != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aE:
	r = bs
	s = br
	t = e
	u = c
	v = bW
	w = L
	goto c
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = L
	bX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bX
	ia = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[85])))
	if eh == bX {
		goto cn
	}
	ei = b + 164
	ej = -2147483647
	aG = x
	aH = bX
	X = eh
	goto ck
cm:
	et = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ib = m.G16
	if et == ib {
		goto co
	}
	ic = m.G22
	if et != ic {
		goto cp
	}
	eu = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if eu != 2 {
		aI = eu
		goto aF
	}
	ev = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(ev)))
	ew = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < ew {
		ex = ev
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = ew + 1
	id = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ex = id
cq:
	bY = *(*int32)(unsafe.Add(a, uint32(ex)+4))
	ey = *(*int32)(unsafe.Add(a, uint32(bY)))
	if ey <= 1073741823 {
		eF = bt
		b1 = bY
		eG = ey
		goto aG
	}
	aJ = bt
	aK = bY
aH:
	eH = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eH {
		f = aJ
		y = aK
		goto o
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eI
	if eI == 0 {
		eN = aJ
		eO = aK
		eP = i
		goto aI
	}
	f = aJ
	y = aK
o:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ip = m.G22
	if ak != ip {
		goto cr
	}
	iq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if iq == 0 {
		goto p
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eQ {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = eQ + 1
cs:
	eR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b3 = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = f
	eS = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < eS {
		goto n
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = eT
	if eT != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
	goto n
aI:
	m.Env.X_Py_Dealloc(m, eP)
	a = m.M
	f = eN
	y = eO
	goto o
ct:
	eJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eJ {
		goto aJ
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eK
	if eK != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aJ:
	im = *(*int32)(unsafe.Add(a, uint32(q)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(im)+112))
	N = m.T0[b2].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	if N != 0 {
		goto cu
	}
	gp = 0
	goto T
aK:
	aU = 0
	aV = e
	aW = c
	aX = 197
	aY = i
	goto g
cp:
	q = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if q != 0 {
		goto ct
	}
	goto aK
aG:
	*(*int32)(unsafe.Add(a, uint32(b1))) = eG + 1
	aJ = eF
	aK = b1
	goto aH
cv:
	bu = *(*int32)(unsafe.Add(a, uint32(i)+16))
	eD = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < eD {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = eD + 1
cw:
	b0 = *(*int32)(unsafe.Add(a, uint32(i)+20))
	eE = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741824 <= eE {
		aJ = bu
		aK = b0
		goto aH
	}
	eF = bu
	b1 = b0
	eG = eE
	goto aG
aF:
	if aI < 3 {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	ie = m.G1
	ig = m.G39
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	ii = m.Env.PyErr_Format(m, ih, ie+98481, b+32)
	a = m.M
	goto aK
co:
	ez = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if ez == 2 {
		goto cv
	}
	aI = ez
	goto aF
cx:
	bZ = 0
	eA = 197
	if aI < bZ {
		aU = bZ
		aV = e
		aW = c
		aX = eA
		aY = i
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aI
	eB = m.G1
	if aI == 1 {
		goto cy
	}
	eC = 26280
cz:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eB + eC
	ij = m.G39
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	il = m.Env.PyErr_Format(m, ik, eB+49410, b+48)
	a = m.M
	aU = bZ
	aV = e
	aW = c
	aX = eA
	aY = i
	goto g
cy:
	eC = 99017
	goto cz
cu:
	aL = m.T0[b2].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	if aL == 0 {
		gp = 1
		goto T
	}
	in = m.T0[b2].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	io = Fn11647(m, in, 2)
	a = m.M
	if !(0 <= io) {
		r = N
		s = aL
		t = e
		u = c
		v = 197
		w = q
		goto c
	}
	eL = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eL {
		f = N
		y = aL
		goto o
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eM
	if eM != 0 {
		f = N
		y = aL
		goto o
	}
	eN = N
	eO = aL
	eP = q
	goto aI
a:
	fa = 0
	if fa <= z {
		goto n
	}
	r = f
	s = y
	t = e
	u = c
	v = 197
	w = fa
	goto c
p:
	e7 = 0
	aO = m.Env.PyLong_FromSsize_t(m, e7)
	a = m.M
	if aO != 0 {
		goto cA
	}
	r = f
	s = y
	t = e
	u = c
	v = 197
	w = e7
	goto c
cr:
	ir = m.G23
	if ak != ir {
		goto cB
	}
	is = m.G23
	it = *(*int32)(unsafe.Add(a, uint32(is)+56))
	iu = *(*int32)(unsafe.Add(a, uint32(it)+8))
	eU = 0
	aM = m.Env.PyLong_FromSsize_t(m, eU)
	a = m.M
	if aM != 0 {
		goto cC
	}
	r = f
	s = y
	t = e
	u = c
	v = 197
	w = eU
	goto c
cB:
	iv = *(*int32)(unsafe.Add(a, uint32(ak)+84))
	eX = iv & 96
	if eX == 32 {
		goto I
	}
	eY = *(*int32)(unsafe.Add(a, uint32(ak)+56))
	if eY == 0 {
		goto I
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)+8))
	if eZ == 0 {
		goto I
	}
	e0 = 0
	aN = m.Env.PyLong_FromSsize_t(m, e0)
	a = m.M
	if aN != 0 {
		goto cD
	}
	r = f
	s = y
	t = e
	u = c
	v = 197
	w = e0
	goto c
cC:
	b4 = m.T0[iu].(func(*base.Module, int32, int32, int32) int32)(m, c, aM, f)
	a = m.M
	eV = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eV {
		z = b4
		goto a
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = eW
	if eW != 0 {
		z = b4
		goto a
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	z = b4
	goto a
I:
	e3 = *(*int32)(unsafe.Add(a, uint32(ak)+52))
	if e3 == 0 {
		goto aL
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)+20))
	if e4 == 0 {
		goto aL
	}
	iw = m.T0[e4].(func(*base.Module, int32, int32, int32) int32)(m, c, 0, f)
	a = m.M
	z = iw
	goto a
cD:
	b5 = m.T0[eZ].(func(*base.Module, int32, int32, int32) int32)(m, c, aN, f)
	a = m.M
	e1 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < e1 {
		z = b5
		goto a
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = e2
	if e2 != 0 {
		z = b5
		goto a
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	z = b5
	goto a
aL:
	if eX != 32 {
		goto p
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(ak)+56))
	if e5 == 0 {
		goto p
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)+8))
	if e6 == 0 {
		goto p
	}
	ix = Fn11777(m, c, e6, 0, f)
	a = m.M
	z = ix
	goto a
cA:
	b6 = m.Env.PyObject_SetItem(m, c, aO, f)
	a = m.M
	e8 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < e8 {
		z = b6
		goto a
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = e9
	if e9 != 0 {
		z = b6
		goto a
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	z = b6
	goto a
bx:
	fj = m.Env.PyErr_Occurred(m)
	a = m.M
	if fj == 0 {
		goto cE
	}
	iA = m.G8
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	iC = m.Env.PyErr_GivenExceptionMatches(m, fj, iB)
	a = m.M
	if iC == 0 {
		goto V
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cE:
	fk = Fn11659(m, b7)
	a = m.M
	if fk == 0 {
		goto V
	}
	I = fk
	goto aa
by:
	b8 = *(*int32)(unsafe.Add(a, uint32(I)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(I)+12))
	fl = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < fl {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = fl + 1
cF:
	fm = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < fm {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = fm + 1
cG:
	fn = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fn {
		goto aM
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fo
	if fo != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aM:
	aQ = b8
	al = b9
	fp = b + 160
	fq = 1
	goto bz
bA:
	iF = m.G33
	if n == iF {
		goto aN
	}
	iG = m.G34
	if n == iG {
		goto aN
	}
	iH = m.G5
	if n != iH {
		goto cH
	}
aN:
	iI = m.G33
	fy = base.B2i32(n == iI)
cI:
	if fy == 0 {
		goto aO
	}
	iJ = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[89])))
	iK = m.G33
	if aR == iK {
		goto aP
	}
	iL = m.G34
	if aR == iL {
		goto aP
	}
	iM = m.G5
	if aR != iM {
		goto cJ
	}
aP:
	iN = m.G33
	fB = base.B2i32(aR == iN)
cK:
	if fB == 0 {
		goto aO
	}
	fC = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[89])))
	fD = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741824 <= fD {
		J = ca
		goto aQ
	}
	fG = ca
	fH = fC + 997976
	fI = fD
cL:
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI + 1
	iO = *(*int32)(unsafe.Add(a, uint32(fH)))
	J = iO
aQ:
	fJ = *(*int32)(unsafe.Add(a, uint32(B)+4))
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)+52))
	fL = *(*int32)(unsafe.Add(a, uint32(fJ)+56))
	if fL == 0 {
		goto aR
	}
	fM = *(*int32)(unsafe.Add(a, uint32(fL)+4))
	if fM == 0 {
		goto aR
	}
	iP = m.T0[fM].(func(*base.Module, int32, int32) int32)(m, B, J)
	a = m.M
	j = iP
aS:
	if j != 0 {
		goto cM
	}
	aZ = J
	a0 = g
	a1 = c
	a2 = 198
	a3 = B
	a4 = 0
	goto z
cH:
	fw = 0
	fx = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if fx < fw {
		gl = fw
		goto W
	}
	fy = fx
	goto cI
aO:
	fE = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[90])))
	fF = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < fF {
		J = cb
		goto aQ
	}
	fG = cb
	fH = fE + 996264
	fI = fF
	goto cL
cJ:
	fz = 0
	fA = m.Env.PyObject_IsTrue(m, aR)
	a = m.M
	if fA < fz {
		gl = fz
		goto W
	}
	fB = fA
	goto cK
aR:
	if fK == 0 {
		goto cN
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(fK)+12))
	if iQ != 0 {
		iR = Fn11765(m, B, J)
		a = m.M
		j = iR
		goto aS
	}
cN:
	iS = Fn11766(m, B, J)
	a = m.M
	j = iS
	goto aS
cM:
	fN = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fN {
		goto aT
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fO
	if fO != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aT:
	fP = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fP {
		goto aU
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fQ
	if fQ != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aU:
	fR = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fR {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = fR + 1
cO:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = c
	iT = m.G1
	iU = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = j
	Y = m.Env.PyObject_VectorcallMethod(m, iU, b+160, int32(-2147483646), int32(0))
	a = m.M
	fS = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fS {
		goto aV
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fT
	if fT != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aV:
	if Y == 0 {
		O = d
		P = g
		Q = c
		R = 200
		S = j
		goto d
	}
	fU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fU {
		goto aW
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fV
	if fV != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aW:
	iV = m.G33
	if g == iV {
		goto aX
	}
	iW = m.G34
	if g == iW {
		goto aX
	}
	iX = m.G5
	if g != iX {
		goto cP
	}
aX:
	iY = m.G33
	fX = base.B2i32(g == iY)
cQ:
	if fX != 0 {
		goto cR
	}
	C = Y
	Z = g
	aa = c
	ab = j
	goto e
cP:
	fW = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= fW {
		fX = fW
		goto cQ
	}
	gk = 201
	goto X
cR:
	fY = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[83])))
	cc = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[88])))
	i0 = *(*int32)(unsafe.Add(a, uint32(cc)+12))
	aS = m.Env.X_PyDict_GetItem_KnownHash(m, iZ, cc, i0)
	a = m.M
	if aS == 0 {
		goto cS
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < fZ {
		K = aS
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = fZ + 1
	K = aS
aY:
	i4 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	i5 = m.G32
	if i4 == i5 {
		goto cT
	}
	f6 = b + 164
	am = 0
	aT = K
	f7 = -2147483646
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = am
	bv = Fn11643(m, aT, f6, f7)
	a = m.M
	if am == 0 {
		goto J
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < f8 {
		goto J
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = f9
	if f9 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
J:
	ga = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < ga {
		goto aZ
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = gb
	if gb != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aZ:
	if bv == 0 {
		goto A
	}
	gc = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < gc {
		C = bv
		Z = g
		aa = c
		ab = j
		goto e
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = gd
	if gd != 0 {
		C = bv
		Z = g
		aa = c
		ab = j
		goto e
	}
	ge = Y
	gf = bv
	gg = g
	gh = c
	gi = j
	goto Y
cS:
	f0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f0 == 0 {
		goto cV
	}
	i1 = m.G8
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	i3 = m.Env.PyErr_GivenExceptionMatches(m, f0, i2)
	a = m.M
	if i3 == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cV:
	f1 = Fn11659(m, cc)
	a = m.M
	if f1 == 0 {
		goto A
	}
	K = f1
	goto aY
cT:
	cd = *(*int32)(unsafe.Add(a, uint32(K)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(K)+12))
	f2 = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < f2 {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = f2 + 1
cW:
	f3 = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < f3 {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = f3 + 1
cX:
	f4 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < f4 {
		goto a0
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = f5
	if f5 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
a0:
	f6 = b + 160
	am = ce
	aT = cd
	f7 = 3
	goto cU
bt:
	gv = 99017
	goto bu
}
