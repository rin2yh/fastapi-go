//go:build !arm64 && !amd64

package p71

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p70"
	"unsafe"
)

func Fn1092(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aZ + 6878
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aZ + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aZ + 107899
	f0 = m.G16
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	f2 = m.Env.PyErr_Format(m, f1, aZ+107279, b+96)
	a = m.M
d:
	fQ = m.G1
	Fn780(m, fQ+6851, 1369, fQ+2244)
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
	Fn780(m, fH+6851, x, fH+2244)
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
	Fn780(m, fv+6851, B, fv+2244)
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
	E = Fn948(m, h, cC, cC)
	a = m.M
	if E != 0 {
		goto aT
	}
	B = 1374
	goto c
x:
	cA = m.G1
	Fn780(m, cA+6851, 1373, cA+2244)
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
	c = Fn772(m, ah, cs, ct)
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
	cn = Fn783(m, bA)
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
	fU = Fn927(m, l3, l1+l2<<2, b+152, bz, b+148, l2, bx, fT+6878, bz)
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
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aX + 6878
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aX + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aX + 107899
	fV = m.G16
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	fX = m.Env.PyErr_Format(m, fW, aX+107279, b+128)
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
	az = Fn772(m, ay, fk, fl)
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
	Fn815(m, az, fs, fs)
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
	cG = Fn783(m, bD)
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
	G = Fn948(m, d, bE, bE)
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
	hP = Fn1035(m)
	a = m.M
	if hP != 0 {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eP
	eS = m.G1
	if I != 0 {
		goto bj
	}
	eT = 29282
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eS + eT
	hQ = m.G34
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	hS = m.Env.PyErr_Format(m, hR, eS+56102, b+80)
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
	j = Fn948(m, e, em, em)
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
	P = Fn948(m, c, -1, 1)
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
	cT = Fn783(m, bF)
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
	i = Fn772(m, al, c9, c8)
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
	c3 = Fn783(m, bG)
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
	gE = m.Env.PyErr_Format(m, gD, gB+107363, b+48)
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
	dn = 29282
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dm + dn
	gF = m.G34
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	gH = m.Env.PyErr_Format(m, gG, dm+56102, b+64)
	a = m.M
	ba = i
	bb = dl
	bc = bK
	goto m
bG:
	dn = 107899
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
	gK = Fn1038(m, gJ, 2)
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
	y = Fn769(m, g1)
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
	dO = Fn783(m, bO)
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
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = d5 + 29556
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = hd
		he = m.G16
		hf = *(*int32)(unsafe.Add(a, uint32(he)))
		hg = m.Env.PyErr_Format(m, hf, d5+29047, b+16)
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
	at = Fn772(m, as, eb, ea)
	a = m.M
	Fn746(m, bT)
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
	Fn815(m, at, eg, eg)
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
	hM = m.Env.PyErr_Format(m, hL, hJ+72199, b+32)
	a = m.M
ca:
	goto bl
bZ:
	eu = 0
	hw = m.Env.PyObject_RichCompare(m, j, eo, int32(2))
	a = m.M
	ev = Fn963(m, hw)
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
	eB = Fn783(m, bV)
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
	eT = 107899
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
	eY = Fn783(m, bX)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = e8 + 29556
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h7
	h8 = m.G16
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	ia = m.Env.PyErr_Format(m, h9, e8+29047, b)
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
func Fn2564(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bA, eZ, e0, e1, e2, bB, bC int64
	var e3, b, aV, e4, aW, aX, bD, aY, bE, aZ, bF, a0, bG, e5, e6, bH int32
	var e7, bI, e8, bJ, a1, bK, e9, af, bL, a2, bM, fa, bN, fb, bO, a3 int32
	var fc, ag, fd, fe, ff, ah, bP, bQ, E, ai, bR, bS, aj, bT, bU, bV int32
	var ak, bW, a4, a5, a6, a7, bX, fg, bY, fh, bZ, a8, fi, al, b0, a9 int32
	var fj, b1, fk, b2, y, g, s, f, b3, fl, b4, fm, ba, fn, Q, b5 int32
	var F, fo, b6, b7, b8, fp, fq, fr, am, b9, ca, an, cb, cc, ao, cd int32
	var ce, cf, cg, fs, ft, fu, fv, fw, ch, t, fx, ci, fy, cj, fz, fA int32
	var R, fB, ck, cl, cm, fC, cn, fD, co, fE, d, cp, fF, fG, cq, bb int32
	var cr, cs, ct, fH, fI, fJ, fK, fL, fM, fN, fO, S, cu, z, fP, fQ int32
	var c, bc, cv, cw, cx, bd, fR, fS, e, cy, cz, cA, cB, fT, ap, fU int32
	var fV, fW, cC, fX, cD, cE, fY, fZ, f0, f1, cF, cG, f2, cH, cI, f3 int32
	var cJ, f4, cK, f5, cL, f6, f7, f8, f9, ga, gb, gc, gd, ge, gf, be int32
	var gg, cM, gh, cN, cO, cP, gi, cQ, cR, gj, gk, cS, gl, cT, cU, gm int32
	var gn, cV, gp, cW, cX, gq, gr, cY, cZ, gs, c0, gt, c1, gu, c2, gv int32
	var gw, gx, gy, gz, gA, gB, gC, gD, gE, p, bf, T, gF, bg, bh, aq int32
	var c3, u, c4, c5, gG, A, c6, gH, gI, ar, c7, c8, c9, da, db, dc int32
	var gJ, gK, gL, gM, dd, de, df, dg, bi, gN, gO, w, dh, di, gP, bj int32
	var gQ, dj, gR, gS, gT, gU, B, dk, dl, bk, gV, C, dm, gW, gX, as int32
	var dn, do, dp, dq, dr, ds, dt, bl, gY, D, du, gZ, g0, at, dv, dw int32
	var dx, dy, dz, dA, bm, g1, g2, q, dB, dC, g3, g4, g5, g6, dD, dE int32
	var au, av, bn, dF, dG, dH, dI, dJ, dK, bo, g7, g8, n, dL, dM, dN int32
	var g9, ha, dO, dP, dQ, dR, aw, hb, dS, hc, ax, bp, ay, az, dT, l int32
	var aA, U, o, v, hd, he, dU, hf, bq, dV, br, dW, dX, bs, bt, dY int32
	var dZ, hg, hh, hi, d0, d1, aB, x, d2, d3, d4, hj, bu, hk, V, d5 int32
	var d6, hl, hm, hn, d7, r, d8, ho, hp, G, bv, d9, ea, eb, hq, hr int32
	var hs, ht, hu, hv, hw, hx, ec, ed, hy, H, I, hz, hA, bw, bx, ee int32
	var ef, eg, eh, W, J, ei, ej, aC, ek, el, em, en, eo, ep, eq, er int32
	var X, es, et, eu, K, aD, aE, aF, aG, ev, ew, aH, aI, aJ, aK, aL int32
	var ex, ey, ez, eA, eB, Y, L, Z, aa, ab, ac, eC, eD, aM, aN, aO int32
	var aP, aQ, eE, eF, eG, eH, h, i, j, k, eI, N, ad, O, P, eJ int32
	var eK, eL, eM, eN, eO, aR, eP, eQ, aS, eR, eS, aT, eT, eU, aU, eV int32
	var eW, ae int32
	var hB, hC, hD, eX, by, hE, eY, bz, hF, hG float64
	_, _, _, _, _ = ff, fo, fr, ge, gD
	bA = 0
	e3 = m.G0
	b = e3 - 144
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bA
	aV = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = e4
	eZ = *(*int64)(unsafe.Add(a, uint32(aV)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(aV)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e0
	if l3 == 0 {
		goto N
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aW < 0 {
		goto r
	}
	if aW == 0 {
		goto N
	}
	switch l2 {
	case 0:
		goto O
	case 1:
		goto P
	case 2:
		goto Q
	case 3:
		goto R
	case 4:
		goto aI
	default:
	}
aJ:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = F + 66542
	fo = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto aK
	}
	b6 = F + 7868
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b6
	if l2 < 1 {
		goto aM
	}
	b7 = 4
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b7
	if l2 < 1 {
		goto aO
	}
	b8 = F + 29282
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b8
	fp = m.G16
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	fr = m.Env.PyErr_Format(m, fq, F+107279, b)
	a = m.M
f:
	am = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if am == 0 {
		goto s
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < b9 {
		goto s
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = ca
	if ca != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
s:
	an = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if an == 0 {
		goto t
	}
	cb = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cb {
		goto t
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cc
	if cc != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
t:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ao == 0 {
		goto u
	}
	cd = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cd {
		goto u
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = ce
	if ce != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
u:
	cf = m.G1
	Fn2454(m, cf+66526, 56, cf+1298)
	a = m.M
	ae = 0
g:
	m.G0 = b + 144
	return ae
v:
	if P == 0 {
		goto w
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eJ {
		goto w
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = eK
	if eK != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
w:
	if O == 0 {
		goto x
	}
	eL = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eL {
		goto x
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eM
	if eM != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
x:
	eN = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < eN {
		goto S
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = eO
	if eO != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
S:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aR == 0 {
		goto y
	}
	eP = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eP {
		goto y
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = eQ
	if eQ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
y:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aS == 0 {
		goto z
	}
	eR = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eR {
		goto z
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = eS
	if eS != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
z:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aT == 0 {
		goto A
	}
	eT = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eT {
		goto A
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = eU
	if eU != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
A:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aU == 0 {
		ae = N
		goto g
	}
	eV = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < eV {
		ae = N
		goto g
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = eW
	if eW != 0 {
		ae = N
		goto g
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	ae = N
	goto g
a:
	eI = m.G1
	Fn2454(m, eI+66526, j, eI+1298)
	a = m.M
	N = 0
	ad = h
	O = i
	P = k
	goto v
T:
	eH = 0
	h = eG
	i = eH
	j = 59
	k = eH
	goto a
U:
	eE = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eE {
		h = aN
		i = aO
		j = aP
		k = aQ
		goto a
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = eF
	if eF != 0 {
		h = aN
		i = aO
		j = aP
		k = aQ
		goto a
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	h = aN
	i = aO
	j = aP
	k = aQ
	goto a
h:
	eC = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < eC {
		goto V
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = eD
	if eD != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
V:
	if Y == 0 {
		h = Z
		i = aa
		j = ab
		k = ac
		goto a
	}
	aM = Y
	aN = Z
	aO = aa
	aP = ab
	aQ = ac
	goto U
W:
	Y = 0
	L = ex
	Z = ey
	aa = eB
	ab = ez
	ac = eA
	goto h
B:
	if aH != 0 {
		ex = aH
		ey = aI
		ez = aJ
		eA = aK
		eB = aL
		goto W
	}
	h = aI
	i = aL
	j = aJ
	k = aK
	goto a
i:
	ev = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ev {
		goto X
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ew
	if ew != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
X:
	aH = aD
	aI = aE
	aJ = aF
	aK = aG
	aL = 0
	goto B
j:
	cp = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fF = m.G27
	fG = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[17])))
	if cp != fF {
		goto aQ
	}
	bb = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if bb&1 == 0 {
		goto aR
	}
	cr = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cr {
		z = g
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cr + 1
	z = g
Y:
	fP = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[18])))
	c = m.Env.PyNumber_Multiply(m, fQ, z)
	a = m.M
	if c != 0 {
		goto aS
	}
	bc = 0
	Y = bc
	L = z
	Z = d
	aa = bc
	ab = 60
	ac = bc
	goto h
C:
	fx = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[19])))
	fy = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(fy)+72))
	if cj == 0 {
		goto aT
	}
	fz = m.T0[cj].(func(*base.Module, int32, int32) int32)(m, t, ci)
	a = m.M
	R = fz
aU:
	fB = m.G5
	if R != 0 {
		goto aV
	}
	ck = 0
	K = t
	aD = ck
	aE = fB
	aF = 59
	aG = ck
	goto i
aW:
	cg = m.Env.PyErr_Occurred(m)
	a = m.M
	if cg == 0 {
		goto aX
	}
	fs = m.G20
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	fu = m.G5
	fv = m.Env.PyErr_GivenExceptionMatches(m, cg, ft)
	a = m.M
	if fv == 0 {
		eG = fu
		goto T
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aX:
	fw = m.G5
	ch = Fn2477(m, ba)
	a = m.M
	if ch == 0 {
		eG = fw
		goto T
	}
	t = ch
	goto C
k:
	f = *(*int32)(unsafe.Add(a, uint32(b)+96))
	b3 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b3 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = b3 + 1
aY:
	fl = m.G5
	if y != fl {
		d = y
		goto j
	}
	b4 = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[20])))
	ba = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[21])))
	fn = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, fm, ba, fn)
	a = m.M
	if Q == 0 {
		goto aW
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < b5 {
		t = Q
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = b5 + 1
	t = Q
	goto C
N:
	E = 0
	switch l2 + -1 {
	case 0:
		a4 = E
		a5 = E
		a6 = E
		goto Z
	case 1:
		bU = E
		bV = E
		goto aa
	case 2:
		bS = E
		goto ab
	case 3:
		goto aZ
	default:
		goto aJ
	}
r:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ah == 0 {
		goto f
	}
	bP = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bP {
		goto f
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = bQ
	if bQ != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	goto f
O:
	e5 = m.G1
	e6 = Fn2544(m, l3, l1+l2<<2, b+112, b+96, l2, aW, e5+66542)
	a = m.M
	if e6 < 0 {
		goto r
	}
	bH = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bH != 0 {
		a1 = bH
		goto a0
	}
	e7 = m.G5
	bI = *(*int32)(unsafe.Add(a, uint32(e7)))
	if 1073741823 < bI {
		goto a1
	}
	e8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(e8))) = bI + 1
a1:
	bJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bJ
	a1 = bJ
a0:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bK != 0 {
		a2 = bK
		goto a2
	}
	e9 = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[22])))
	bL = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bL {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bL + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = af
	a2 = af
a2:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bM != 0 {
		a3 = bM
		goto a4
	}
	fa = m.G14
	bN = *(*int32)(unsafe.Add(a, uint32(fa)))
	if 1073741823 < bN {
		goto a5
	}
	fb = m.G14
	*(*int32)(unsafe.Add(a, uint32(fb))) = bN + 1
a5:
	bO = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bO
	a3 = bO
a4:
	if l2 != 0 {
		y = a1
		g = a2
		s = a3
		goto k
	}
	fc = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if fc != 0 {
		y = a1
		g = a2
		s = a3
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	ag = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ag + 66542
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ag + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ag + 107899
	fd = m.G16
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	ff = m.Env.PyErr_Format(m, fe, ag+107279, b+64)
	a = m.M
	goto r
P:
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bG = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < bG {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = bG + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a0
	goto O
Q:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < bF {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = bF + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aZ
	goto P
R:
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < bE {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = bE + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aY
	goto Q
aI:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bD {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bD + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aX
	goto R
Z:
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bX = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < bX {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = bX + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a7
	if a4 != 0 {
		a8 = a4
		goto bb
	}
	fg = m.G5
	bY = *(*int32)(unsafe.Add(a, uint32(fg)))
	if 1073741823 < bY {
		goto bc
	}
	fh = m.G5
	*(*int32)(unsafe.Add(a, uint32(fh))) = bY + 1
bc:
	bZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bZ
	a8 = bZ
bb:
	if a5 != 0 {
		a9 = a5
		goto bd
	}
	fi = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[22])))
	b0 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < b0 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = b0 + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = al
	a9 = al
bd:
	if a6 != 0 {
		y = a8
		g = a9
		s = a6
		goto k
	}
	fj = m.G14
	b1 = *(*int32)(unsafe.Add(a, uint32(fj)))
	if 1073741823 < b1 {
		goto bf
	}
	fk = m.G14
	*(*int32)(unsafe.Add(a, uint32(fk))) = b1 + 1
bf:
	b2 = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b2
	y = a8
	g = a9
	s = b2
	goto k
aa:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bW {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bW + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ak
	a4 = ak
	a5 = bU
	a6 = bV
	goto Z
ab:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bT {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bT + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aj
	bU = aj
	bV = bS
	goto aa
aZ:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bR = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bR {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bR + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ai
	bS = ai
	goto ab
aK:
	b6 = F + 8549
	goto aL
aM:
	b7 = 1
	goto aN
aO:
	b8 = F + 107899
	goto aP
aT:
	fA = m.Env.PyObject_GetAttr(m, t, ci)
	a = m.M
	R = fA
	goto aU
aV:
	cl = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cl {
		goto ac
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cm
	if cm != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ac:
	fC = m.G5
	cn = *(*int32)(unsafe.Add(a, uint32(fC)))
	if 1073741823 < cn {
		d = R
		goto j
	}
	fD = m.G5
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(fD))) = co
	if co != 0 {
		d = R
		goto j
	}
	fE = m.G5
	m.Env.X_Py_Dealloc(m, fE)
	a = m.M
	d = R
	goto j
l:
	if S != 0 {
		z = S
		goto Y
	}
	cu = 0
	h = d
	i = cu
	j = 60
	k = cu
	goto a
aQ:
	fM = m.G25
	if cp != fM {
		goto bj
	}
	hB = *(*float64)(unsafe.Add(a, uint32(g)+8))
	fN = m.Env.PyFloat_FromDouble(m, base.F64_mul(hB, float64(4)))
	a = m.M
	S = fN
	goto l
aR:
	if bb&-8 != 8 {
		goto bk
	}
	cs = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if bb&2 != 0 {
		goto bl
	}
	ct = cs
bm:
	fH = m.Env.PyLong_FromLongLong(m, base.I64_extend_i32_s(ct)<<2)
	a = m.M
	S = fH
	goto l
bk:
	fI = m.G27
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)+48))
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)+8))
	fL = m.T0[fK].(func(*base.Module, int32, int32) int32)(m, g, cq)
	a = m.M
	S = fL
	goto l
bl:
	ct = 0 - cs
	goto bm
bj:
	fO = m.Env.PyNumber_Multiply(m, g, cq)
	a = m.M
	S = fO
	goto l
aS:
	cv = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cv {
		goto ad
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cw
	if cw != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ad:
	cx = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cx {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cx + 1
bn:
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bd
	fR = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = f
	e = m.Env.PyObject_VectorcallMethod(m, fS, b+112, int32(-2147483647), bd)
	a = m.M
	cy = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cy {
		goto ae
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cz
	if cz != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ae:
	cA = 61
	if e == 0 {
		h = d
		i = bd
		j = cA
		k = c
		goto a
	}
	cB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fT = m.G25
	if cB != fT {
		goto bo
	}
	ap = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fU = m.G25
	if ap != fU {
		goto bp
	}
	hC = *(*float64)(unsafe.Add(a, uint32(e)+8))
	hD = *(*float64)(unsafe.Add(a, uint32(c)+8))
	fV = m.Env.PyFloat_FromDouble(m, base.F64_add(hC, hD))
	a = m.M
	p = fV
b:
	if p == 0 {
		goto c
	}
	T = p
m:
	gF = *(*int32)(unsafe.Add(a, uint32(e)))
	bh = gF
	aq = T
bq:
	if 1073741823 < bh {
		u = aq
		goto n
	}
	c3 = bh + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = c3
	if c3 != 0 {
		u = aq
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	u = aq
n:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = u
	c4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c4
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = d
	c5 = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = gG
	A = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[25])))
	if A == c4 {
		goto br
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < c6 {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = c6 + 1
bs:
	gH = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[26])))
	ar = m.Env.PyObject_Vectorcall(m, gI, b+112|4, int32(-2147483647), A)
	a = m.M
	c7 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < c7 {
		goto af
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = c8
	if c8 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
af:
	c9 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < c9 {
		goto ag
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = da
	if da != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ag:
	if ar != 0 {
		goto bt
	}
	h = d
	i = 0
	j = cA
	k = c
	goto a
c:
	aM = e
	aN = d
	aO = 0
	aP = 61
	aQ = c
	goto U
ah:
	*(*int32)(unsafe.Add(a, uint32(e))) = bg
	bh = bg
	aq = e
	goto bq
D:
	*(*int32)(unsafe.Add(a, uint32(c))) = bf + 1
	T = c
	goto m
bo:
	gf = m.G27
	if cB != gf {
		goto bu
	}
	be = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gg = m.G27
	if be != gg {
		goto bv
	}
	cM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(cM) {
		goto bw
	}
	gh = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cN = gh * (1 - cM&3)
	if cN != 0 {
		goto bx
	}
	cO = *(*int32)(unsafe.Add(a, uint32(e)))
	if cO <= 1073741823 {
		goto by
	}
	u = e
	goto n
bp:
	fW = m.G27
	if ap != fW {
		goto bz
	}
	cC = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(cC) {
		goto bA
	}
	fX = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cD = fX * (1 - cC&3)
	if cD != 0 {
		goto bB
	}
	cE = *(*int32)(unsafe.Add(a, uint32(c)))
	if cE < 1073741824 {
		bf = cE
		goto D
	}
	T = c
	goto m
bz:
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+87)))
	if f0&1 == 0 {
		goto E
	}
	f1 = m.G25
	cF = *(*int32)(unsafe.Add(a, uint32(f1)+48))
	if cF == 0 {
		goto E
	}
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	if cG == 0 {
		goto E
	}
	f2 = m.T0[cG].(func(*base.Module, int32, int32) int32)(m, c, e)
	a = m.M
	p = f2
	goto b
F:
	hE = *(*float64)(unsafe.Add(a, uint32(c)+8))
	fZ = m.Env.PyFloat_FromDouble(m, base.F64_add(by, hE))
	a = m.M
	p = fZ
	goto b
bB:
	by = base.F64_convert_i32_s(cD)
	goto F
bA:
	eX = m.Env.PyLong_AsDouble(m, e)
	a = m.M
	if base.F64_ne(eX, float64(-1)) != 0 {
		by = eX
		goto F
	}
	fY = m.Env.PyErr_Occurred(m)
	a = m.M
	if fY == 0 {
		by = float64(-1)
		goto F
	}
	goto c
E:
	cH = *(*int32)(unsafe.Add(a, uint32(ap)+48))
	if cH == 0 {
		goto o
	}
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	if cI == 0 {
		goto o
	}
	f3 = m.G39
	cJ = m.T0[cI].(func(*base.Module, int32, int32) int32)(m, c, e)
	a = m.M
	if f3 != cJ {
		p = cJ
		goto b
	}
	f4 = m.G39
	cK = *(*int32)(unsafe.Add(a, uint32(f4)))
	if 1073741823 < cK {
		goto o
	}
	f5 = m.G39
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(f5))) = cL
	if cL != 0 {
		goto o
	}
	f6 = m.G39
	m.Env.X_Py_Dealloc(m, f6)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 43
	f7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)+12))
	f9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ga = *(*int32)(unsafe.Add(a, uint32(f9)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ga
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f8
	gb = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 112
	gc = m.G16
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	ge = m.Env.PyErr_Format(m, gd, gb+107679, b+32)
	a = m.M
	goto c
bu:
	gE = m.Env.PyNumber_Add(m, c, e)
	a = m.M
	p = gE
	goto b
G:
	cY = *(*int32)(unsafe.Add(a, uint32(be)+48))
	if cY == 0 {
		goto p
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	if cZ == 0 {
		goto p
	}
	gs = m.G39
	c0 = m.T0[cZ].(func(*base.Module, int32, int32) int32)(m, c, e)
	a = m.M
	if gs != c0 {
		p = c0
		goto b
	}
	gt = m.G39
	c1 = *(*int32)(unsafe.Add(a, uint32(gt)))
	if 1073741823 < c1 {
		goto p
	}
	gu = m.G39
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(gu))) = c2
	if c2 != 0 {
		goto p
	}
	gv = m.G39
	m.Env.X_Py_Dealloc(m, gv)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 43
	gw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gx = *(*int32)(unsafe.Add(a, uint32(gw)+12))
	gy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gz = *(*int32)(unsafe.Add(a, uint32(gy)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gz
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gx
	gA = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 112
	gB = m.G16
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	gD = m.Env.PyErr_Format(m, gC, gA+107679, b+48)
	a = m.M
	goto c
bv:
	gn = m.G25
	if be != gn {
		goto G
	}
	cV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(cV) {
		goto bC
	}
	gp = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cW = gp * (1 - cV&3)
	if cW != 0 {
		goto bD
	}
	cX = *(*int32)(unsafe.Add(a, uint32(e)))
	if cX <= 1073741823 {
		goto bE
	}
	u = e
	goto n
ai:
	gl = m.G27
	cT = *(*int32)(unsafe.Add(a, uint32(gl)+48))
	if cT == 0 {
		goto G
	}
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	if cU == 0 {
		goto G
	}
	gm = m.T0[cU].(func(*base.Module, int32, int32) int32)(m, c, e)
	a = m.M
	p = gm
	goto b
bw:
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if gk&1 == 0 {
		goto ai
	}
	cS = *(*int32)(unsafe.Add(a, uint32(c)))
	if cS < 1073741824 {
		bf = cS
		goto D
	}
	T = c
	goto m
bx:
	cP = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(cP) {
		goto ai
	}
	gi = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cQ = gi * (1 - cP&3)
	if cQ != 0 {
		goto bF
	}
	cR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= cR {
		T = c
		goto m
	}
	bf = cR
	goto D
by:
	bg = cO + 1
	goto ah
bF:
	gj = m.Env.PyLong_FromSsize_t(m, cQ+cN)
	a = m.M
	p = gj
	goto b
H:
	hF = *(*float64)(unsafe.Add(a, uint32(e)+8))
	gr = m.Env.PyFloat_FromDouble(m, base.F64_add(bz, hF))
	a = m.M
	p = gr
	goto b
bD:
	bz = base.F64_convert_i32_s(cW)
	goto H
bC:
	eY = m.Env.PyLong_AsDouble(m, c)
	a = m.M
	if base.F64_ne(eY, float64(-1)) != 0 {
		bz = eY
		goto H
	}
	gq = m.Env.PyErr_Occurred(m)
	a = m.M
	if gq != 0 {
		goto c
	}
	bz = float64(-1)
	goto H
bE:
	bg = cX + 1
	goto ah
aj:
	dI = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dI {
		goto ak
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dJ
	if dJ != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ak:
	if dH != 0 {
		goto bG
	}
	X = 0
I:
	es = m.G5
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < et {
		N = es
		ad = d
		O = X
		P = c
		goto v
	}
	eu = m.G5
	*(*int32)(unsafe.Add(a, uint32(eu))) = et + 1
	N = eu
	ad = d
	O = X
	P = c
	goto v
al:
	bn = 0
	dF = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dF {
		h = d
		i = bn
		j = au
		k = c
		goto a
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dG
	if dG != 0 {
		h = d
		i = bn
		j = au
		k = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	h = d
	i = bn
	j = au
	k = c
	goto a
am:
	if df == 0 {
		goto bH
	}
	dg = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dg {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = dg + 1
bI:
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bi
	gN = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = f
	w = m.Env.PyObject_VectorcallMethod(m, gO, b+112, int32(-2147483647), bi)
	a = m.M
	dh = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dh {
		goto an
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = di
	if di != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
an:
	if w != 0 {
		goto bJ
	}
	h = d
	i = bi
	j = 63
	k = c
	goto a
br:
	au = 61
	av = u
	goto al
bt:
	db = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < db {
		goto ao
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dc
	if dc != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
ao:
	gJ = m.G26
	if s == gJ {
		goto ap
	}
	gK = m.G14
	if s == gK {
		goto ap
	}
	gL = m.G5
	if s != gL {
		goto bK
	}
ap:
	gM = m.G26
	df = base.B2i32(s == gM)
	goto am
bK:
	dd = 0
	de = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if dd <= de {
		df = de
		goto am
	}
	h = d
	i = dd
	j = 62
	k = c
	goto a
d:
	dA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dA {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = dA + 1
bL:
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bm
	g1 = m.G1
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = f
	q = m.Env.PyObject_VectorcallMethod(m, g2, b+112, int32(-2147483647), bm)
	a = m.M
	dB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dB {
		goto aq
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dC
	if dC != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aq:
	if q != 0 {
		goto bM
	}
	h = d
	i = bm
	j = 66
	k = c
	goto a
ar:
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
	goto d
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bl
	gY = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[29])))
	if D == bl {
		goto bN
	}
	du = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < du {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = du + 1
bO:
	gZ = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[26])))
	at = m.Env.PyObject_Vectorcall(m, g0, b+116, int32(-2147483648), D)
	a = m.M
	dv = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dv {
		goto as
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dw
	if dw != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
as:
	if at != 0 {
		goto bP
	}
bN:
	h = d
	i = bl
	j = 65
	k = c
	goto a
bJ:
	gP = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[30])))
	gQ = m.G5
	if bj == gQ {
		goto bQ
	}
	dj = *(*int32)(unsafe.Add(a, uint32(w)+4))
	gR = *(*int32)(unsafe.Add(a, uint32(dj)+84))
	gS = m.G33
	if dj == gS {
		goto at
	}
	if gR&268435456 == 0 {
		goto at
	}
bQ:
	gT = m.Env.PyNumber_Remainder(m, bj, w)
	a = m.M
	B = gT
bR:
	if B != 0 {
		goto bS
	}
	au = 63
	av = w
	goto al
at:
	gU = m.Env.PyUnicode_Format(m, bj, w)
	a = m.M
	B = gU
	goto bR
bS:
	dk = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dk {
		goto au
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dl
	if dl != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = B
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bk
	gV = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[29])))
	if C == bk {
		dr = B
		goto bT
	}
	dm = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dm {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = dm + 1
bU:
	gW = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[26])))
	as = m.Env.PyObject_Vectorcall(m, gX, b+116, int32(-2147483647), C)
	a = m.M
	dn = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dn {
		goto av
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = do
	if do != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
av:
	dp = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dp {
		goto aw
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dq
	if dq != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aw:
	if as != 0 {
		goto bV
	}
	dr = 0
bT:
	aH = dr
	aI = d
	aJ = 63
	aK = c
	aL = bk
	goto B
bV:
	ds = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < ds {
		goto d
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dt
	if dt == 0 {
		dz = as
		goto ar
	}
	goto d
bP:
	dx = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dx {
		goto d
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dy
	if dy != 0 {
		goto d
	}
	dz = at
	goto ar
bM:
	g3 = m.G26
	if q == g3 {
		goto ax
	}
	g4 = m.G14
	if q == g4 {
		goto ax
	}
	g5 = m.G5
	if q != g5 {
		goto bW
	}
ax:
	g6 = m.G26
	dH = base.B2i32(q == g6)
	goto aj
bW:
	dD = 0
	dE = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if dD <= dE {
		dH = dE
		goto aj
	}
	K = q
	aD = dD
	aE = d
	aF = 66
	aG = c
	goto i
ay:
	ex = l
	ey = d
	ez = 68
	eA = c
	eB = x
	goto W
bG:
	dK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dK {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = dK + 1
bX:
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bo
	g7 = m.G1
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = f
	n = m.Env.PyObject_VectorcallMethod(m, g8, b+112, int32(-2147483647), bo)
	a = m.M
	dL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dL {
		goto az
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dM
	if dM != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
az:
	if n == 0 {
		h = d
		i = bo
		j = 67
		k = c
		goto a
	}
	dN = *(*int32)(unsafe.Add(a, uint32(n)+4))
	g9 = m.G11
	if dN == g9 {
		goto bY
	}
	ha = m.G13
	if dN != ha {
		goto bZ
	}
bY:
	dO = *(*int32)(unsafe.Add(a, uint32(n)))
	if dO <= 1073741823 {
		goto b0
	}
	l = n
	aA = 0
	U = 0
J:
	o = 0
	v = aA
K:
	if U != 0 {
		goto b1
	}
	hd = *(*int32)(unsafe.Add(a, uint32(l)+4))
	he = m.G11
	dU = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if hd != he {
		goto b2
	}
	if dU <= v {
		goto q
	}
	hf = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(hf+v<<2)))
	dV = *(*int32)(unsafe.Add(a, uint32(bq)))
	if dV < 1073741824 {
		dX = dV
		bs = bq
		goto aA
	}
	bt = bq
aB:
	aB = v + 1
	x = bt
b3:
	if o == 0 {
		goto L
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < d2 {
		goto L
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = d3
	if d3 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
L:
	d4 = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[20])))
	bu = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[32])))
	hk = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, hj, bu, hk)
	a = m.M
	if V == 0 {
		goto b4
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < d5 {
		r = V
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = d5 + 1
	r = V
aC:
	d8 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ho = m.G27
	hp = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[33])))
	if d8 != ho {
		goto b5
	}
	bv = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if bv&1 == 0 {
		goto b6
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < d9 {
		I = G
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = d9 + 1
	I = G
aD:
	hz = *(*int32)(unsafe.Add(a, uint32(r)+4))
	hA = m.G32
	if hz == hA {
		goto b7
	}
	W = r
	J = 0
	ei = -2147483644
	ej = b + 112 | 4
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = J
	aC = Fn2476(m, W, ej, ei)
	a = m.M
	if J == 0 {
		goto M
	}
	ek = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ek {
		goto M
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = el
	if el != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
M:
	em = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < em {
		goto aE
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = en
	if en != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aE:
	eo = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < eo {
		goto aF
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ep
	if ep != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aF:
	if aC != 0 {
		goto b9
	}
	aH = l
	aI = d
	aJ = 68
	aK = c
	aL = x
	goto B
aG:
	if 1073741823 < bp {
		l = ax
		aA = ay
		U = az
		goto J
	}
	dT = bp + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dT
	if dT != 0 {
		l = ax
		aA = ay
		U = az
		goto J
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	l = ax
	aA = ay
	U = az
	goto J
bZ:
	dR = 67
	aw = m.Env.PyObject_GetIter(m, n)
	a = m.M
	if aw != 0 {
		goto ca
	}
	K = n
	aD = 0
	aE = d
	aF = dR
	aG = c
	goto i
b0:
	dP = dO + 1
	*(*int32)(unsafe.Add(a, uint32(n))) = dP
	dQ = 0
	ax = n
	bp = dP
	ay = dQ
	az = dQ
	goto aG
ca:
	hb = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	dS = *(*int32)(unsafe.Add(a, uint32(hb)+112))
	if dS == 0 {
		K = n
		aD = aw
		aE = d
		aF = dR
		aG = c
		goto i
	}
	hc = *(*int32)(unsafe.Add(a, uint32(n)))
	ax = aw
	bp = hc
	ay = -1
	az = dS
	goto aG
q:
	d0 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < d0 {
		X = o
		goto I
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = d1
	if d1 != 0 {
		X = o
		goto I
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	X = o
	goto I
b1:
	dY = m.T0[U].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if dY != 0 {
		aB = v
		x = dY
		goto b3
	}
	dZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if dZ == 0 {
		goto q
	}
	hg = m.G15
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	hi = Fn2478(m, dZ, hh)
	a = m.M
	if hi != 0 {
		goto cb
	}
	Y = 0
	L = l
	Z = d
	aa = o
	ab = 67
	ac = c
	goto h
aA:
	*(*int32)(unsafe.Add(a, uint32(bs))) = dX + 1
	bt = bs
	goto aB
b2:
	if dU <= v {
		goto q
	}
	br = *(*int32)(unsafe.Add(a, uint32(l+16+v<<2)))
	dW = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < dW {
		bt = br
		goto aB
	}
	dX = dW
	bs = br
	goto aA
cb:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
b4:
	d6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d6 == 0 {
		goto cc
	}
	hl = m.G20
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	hn = m.Env.PyErr_GivenExceptionMatches(m, d6, hm)
	a = m.M
	if hn == 0 {
		goto ay
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cc:
	d7 = Fn2477(m, bu)
	a = m.M
	if d7 == 0 {
		goto ay
	}
	r = d7
	goto aC
e:
	if H != 0 {
		I = H
		goto aD
	}
	Y = r
	L = l
	Z = d
	aa = x
	ab = 68
	ac = c
	goto h
cd:
	ec = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if ea != 0 {
		goto ce
	}
	ed = ec
cf:
	hy = m.Env.PyLong_FromLong(m, ed+1)
	a = m.M
	H = hy
	goto e
b5:
	hv = m.G25
	if d8 != hv {
		goto cg
	}
	hG = *(*float64)(unsafe.Add(a, uint32(g)+8))
	hw = m.Env.PyFloat_FromDouble(m, base.F64_add(hG, float64(1)))
	a = m.M
	H = hw
	goto e
b6:
	ea = bv & 2
	eb = int32(uint32(bv) >> 3)
	if eb == 1 {
		goto cd
	}
	if eb != 2 {
		goto ch
	}
	e1 = int64(*(*uint32)(unsafe.Add(a, uint32(g)+16)))
	e2 = int64(*(*uint32)(unsafe.Add(a, uint32(g)+12)))
	bB = e1<<30 | e2
	if ea != 0 {
		goto ci
	}
	bC = bB
cj:
	hq = m.Env.PyLong_FromLongLong(m, bC+1)
	a = m.M
	H = hq
	goto e
ch:
	hr = m.G27
	hs = *(*int32)(unsafe.Add(a, uint32(hr)+48))
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	hu = m.T0[ht].(func(*base.Module, int32, int32) int32)(m, g, G)
	a = m.M
	H = hu
	goto e
ci:
	bC = 0 - bB
	goto cj
cg:
	hx = m.Env.PyNumber_Add(m, g, G)
	a = m.M
	H = hx
	goto e
ce:
	ed = 0 - ec
	goto cf
b7:
	bw = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(r)+12))
	ee = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < ee {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = ee + 1
ck:
	ef = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < ef {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = ef + 1
cl:
	eg = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eg {
		goto aH
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eh
	if eh != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aH:
	W = bw
	J = bx
	ei = 5
	ej = b + 112
	goto b8
b9:
	eq = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < eq {
		o = x
		v = aB
		goto K
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = er
	if er != 0 {
		o = x
		v = aB
		goto K
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	o = x
	v = aB
	goto K
}
func Fn2914(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ab, ac, b, u, ad, v, q, w, ae, x, y, r, z, A, B, g int32
	var C, D, o, af, E, p, F, G, h, i, H, I, s, J, K, e int32
	var t, j, d, L, ag, N, O, P, Q, R, S, T, U, V, W, c int32
	var ah, k, X, Y, f, Z, aa, l, n int32
	ab = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[34])))
	b = m.Env.PyImport_GetModule(m, l0)
	a = m.M
	if b != 0 {
		goto i
	}
	u = 0
	ad = m.Env.PyErr_Occurred(m)
	a = m.M
	if ad != 0 {
		goto j
	}
	v = u
k:
	h = u
	i = v
f:
	if i == 1 {
		l = h
		goto b
	}
	if i != -1 {
		e = h
		goto c
	}
	n = 0
d:
	return n
b:
	n = l
	goto d
c:
	t = 0
	j = m.Env.PyFrozenDict_New(m, t)
	a = m.M
	if j == t {
		l = e
		goto b
	}
	if l1 == 0 {
		c = t
		goto a
	}
	d = m.Env.PyList_New(m, l2)
	a = m.M
	if d == 0 {
		f = e
		goto e
	}
	if l2 == 0 {
		c = d
		goto a
	}
	L = l2 << 2
	if L == 0 {
		goto l
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)+12))
	base.MemoryCopy(m, ag, l1, L)
l:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < O {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = O + 1
m:
	if l2 == 1 {
		c = d
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < Q {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = Q + 1
n:
	if l2 == 2 {
		c = d
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < S {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = S + 1
o:
	if l2 == 3 {
		c = d
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < U {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = U + 1
p:
	if l2 == 4 {
		c = d
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = W + 1
	c = d
a:
	if e != 0 {
		k = e
		goto q
	}
	ah = m.Env.PyImport_ImportModuleLevelObject(m, l0, ac, j, c, int32(0))
	a = m.M
	k = ah
q:
	if c == 0 {
		f = k
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		f = k
		goto e
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		f = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = k
e:
	Z = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Z {
		l = f
		goto b
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aa
	if aa != 0 {
		l = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = f
	goto b
r:
	s = 0
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < J {
		e = s
		goto c
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	if K != 0 {
		e = s
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	e = s
	goto c
g:
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if H <= 1073741823 {
		goto s
	}
	return 0
i:
	if l1 == 0 {
		goto t
	}
	if l2 == 0 {
		n = b
		goto d
	}
	q = l1
	w = l2
u:
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	x = m.Env.PyObject_HasAttrWithError(m, b, ae)
	a = m.M
	if x != 0 {
		goto v
	}
	y = 6
w:
	if x == -1 {
		goto x
	}
	r = y
y:
	if r == 0 {
		goto z
	}
	switch r + -5 {
	default:
		goto g
	case 1:
		goto r
	}
j:
	v = -1
	goto k
t:
	A = m.Env.PyUnicode_FindChar(m, l0, int32(46), int32(0), int32(2147483647), int32(1))
	a = m.M
	switch A + 2 {
	case 0:
		goto g
	case 1:
		n = b
		goto d
	default:
	}
	B = 0
	g = m.Env.PyUnicode_Substring(m, l0, B, A)
	a = m.M
	if g == B {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < C {
		goto h
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if D != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
h:
	o = m.Env.PyImport_GetModule(m, g)
	a = m.M
	if o != 0 {
		p = 1
		goto A
	}
	af = m.Env.PyErr_Occurred(m)
	a = m.M
	if af != 0 {
		goto B
	}
	E = 0
C:
	p = E
A:
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < F {
		h = o
		i = p
		goto f
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = G
	if G != 0 {
		h = o
		i = p
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	h = o
	i = p
	goto f
z:
	z = w + -1
	if z != 0 {
		q = q + 4
		w = z
		goto u
	}
	n = b
	goto d
v:
	y = 0
	goto w
x:
	r = 5
	goto y
B:
	E = -1
	goto C
s:
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	if I != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
}
func Fn3516(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bM, fh, b, fi, aZ, a0, bN, fj, fk, G, aL, fl, fm, fn, aM, bO int32
	var H, bP, fo, a1, fp, ae, bQ, aN, fq, fr, fs, bR, bS, bT, ft, fu int32
	var fv, bU, v, fw, fx, a2, a3, bV, bW, bX, bY, bZ, R, af, b0, c int32
	var b1, b2, b3, b4, h, b5, fy, a4, fz, ag, b6, b7, b8, fA, fB, fC int32
	var a5, fD, a6, ah, b9, ca, fE, a7, fF, ai, cb, cc, fG, fH, fI, cd int32
	var o, ce, fJ, a8, fK, aj, cf, cg, fL, fM, fN, ch, w, fO, fP, a9 int32
	var ba, ci, cj, ck, cl, ak, S, cm, cn, T, co, cp, cq, cr, cs, al int32
	var ct, cu, fQ, fR, bb, bc, cv, cw, cx, cy, am, cz, U, cA, cB, cC int32
	var cD, cE, cF, cG, cH, cI, cJ, fS, bd, fT, an, cK, cL, cM, fU, fV int32
	var fW, be, fX, bf, ao, cN, cO, fY, bg, fZ, ap, cP, cQ, cR, f0, f1 int32
	var f2, bh, f3, bi, aq, cS, cT, f4, bj, f5, ar, cU, cV, f6, f7, f8 int32
	var cW, x, f9, ga, bk, bl, cX, cY, cZ, c0, as, V, c1, c2, p, c3 int32
	var c4, c5, c6, c7, gb, gc, c8, c9, da, db, bm, aO, gd, dc, ge, bn int32
	var aP, aQ, aR, dd, g, aS, at, de, gf, y, E, au, gg, gh, df, gi int32
	var bo, dg, bp, dh, bq, di, br, dj, dk, gj, gk, gl, dl, dm, dn, i int32
	var bs, do, dp, dq, gm, bt, gn, av, dr, ds, gp, gq, gr, dt, z, gs int32
	var gt, bu, bv, du, dv, dw, dx, aw, dy, W, dz, s, dA, dB, dC, dD int32
	var gu, gv, gw, gx, dE, dF, dG, dH, gy, dI, gz, bw, gA, ax, dJ, dK int32
	var gB, gC, gD, dL, A, gE, gF, bx, by, dM, dN, dO, dP, ay, dQ, X int32
	var dR, t, dS, dT, dU, dV, gG, gH, gI, gJ, dW, dX, dY, dZ, gK, d0 int32
	var gL, d1, d2, d3, d4, d5, d6, gM, bz, gN, az, d7, d8, gO, gP, gQ int32
	var d9, B, gR, gS, bA, bB, ea, eb, ec, ed, Y, aA, ee, ef, j, eg int32
	var eh, ei, ej, gT, gU, gV, gW, ek, el, em, I, en, eo, gX, bC, gY int32
	var aB, ep, eq, gZ, g0, g1, er, bD, C, g2, g3, bE, bF, es, et, eu int32
	var ev, aC, ew, Z, ex, u, ey, ez, eA, eB, eC, aT, eD, g4, eE, eF int32
	var aD, g5, g6, eG, eH, eI, eJ, J, eK, g7, aE, g8, g9, ha, hb, hc int32
	var D, eL, eM, eN, eO, hd, he, bG, hf, hg, hh, aF, aU, eP, bH, eQ int32
	var eR, aV, aW, aX, hi, hj, bI, F, eS, eT, bJ, aG, bK, eU, K, L int32
	var N, O, eV, eW, aa, ab, ac, aH, aI, aJ, eX, eY, ad, P, Q, eZ int32
	var e0, e1, e2, e3, e4, e5, e6, e7, d, e, f, e8, bL, k, l, n int32
	var e9, fa, q, r, fb, fc, aY, fd, fe, ff, aK int32
	var hk, fg int64
	_, _, _, _ = fn, fs, g5, hj
	bM = 0
	fh = m.G0
	b = fh - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bM
	fi = m.G1
	hk = *(*int64)(unsafe.Add(a, uint32(fi)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = hk
	if l3 == bM {
		goto E
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aZ < 0 {
		goto d
	}
	if aZ == 0 {
		goto E
	}
	switch l2 {
	case 0:
		goto F
	case 1:
		goto aQ
	default:
	}
aR:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	aN = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aN + 74770
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aN + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aN + 107899
	fq = m.G16
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	fs = m.Env.PyErr_Format(m, fr, aN+107279, b)
	a = m.M
d:
	ff = m.G1
	Fn3396(m, ff+74747, 113, ff+2957)
	a = m.M
	aK = 0
h:
	m.G0 = b + 64
	return aK
c:
	if q == 0 {
		goto l
	}
	fb = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fb {
		goto l
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fc
	if fc != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
l:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aY == 0 {
		aK = r
		goto h
	}
	fd = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fd {
		aK = r
		goto h
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = fe
	if fe != 0 {
		aK = r
		goto h
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	aK = r
	goto h
b:
	e9 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < e9 {
		q = k
		r = n
		goto c
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fa
	if fa != 0 {
		q = k
		r = n
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	q = k
	r = n
	goto c
a:
	e8 = m.G1
	Fn3396(m, e8+74747, f, e8+2957)
	a = m.M
	bL = 0
	if e == bL {
		q = d
		r = bL
		goto c
	}
	k = d
	l = e
	n = bL
	goto b
G:
	d = e7
	e = 0
	f = 114
	goto a
H:
	e7 = 0
	goto G
m:
	fw = *(*int32)(unsafe.Add(a, uint32(v)+4))
	fx = m.G32
	if fw == fx {
		goto aS
	}
	bZ = b + 60
	R = 0
	af = v
	b0 = -2147483647
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = R
	c = Fn3393(m, af, bZ, b0)
	a = m.M
	if R == 0 {
		goto n
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < b1 {
		goto n
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = b2
	if b2 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
n:
	b3 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < b3 {
		goto I
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = b4
	if b4 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
I:
	h = 0
	if c == h {
		e7 = h
		goto G
	}
	b5 = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[36])))
	a4 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[37])))
	fz = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, fy, a4, fz)
	a = m.M
	if ag == 0 {
		goto aU
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if b6 < 1073741824 {
		goto aV
	}
	if c == ag {
		goto o
	}
J:
	cJ = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[36])))
	bd = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[38])))
	fT = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	an = m.Env.X_PyDict_GetItem_KnownHash(m, fS, bd, fT)
	a = m.M
	if an == 0 {
		goto aW
	}
	cK = *(*int32)(unsafe.Add(a, uint32(an)))
	if cK < 1073741824 {
		goto aX
	}
	if c != an {
		goto p
	}
e:
	cT = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[36])))
	bj = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[39])))
	f5 = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	ar = m.Env.X_PyDict_GetItem_KnownHash(m, f4, bj, f5)
	a = m.M
	if ar == 0 {
		goto aY
	}
	cU = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cU {
		x = ar
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = cU + 1
	x = ar
K:
	f9 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ga = m.G32
	if f9 == ga {
		goto aZ
	}
	as = x
	V = 0
	c1 = b + 60
	c2 = -2147483647
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = V
	p = Fn3393(m, as, c1, c2)
	a = m.M
	if V == 0 {
		goto q
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < c3 {
		goto q
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = c4
	if c4 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
q:
	c5 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < c5 {
		goto L
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = c6
	if c6 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
L:
	if p != 0 {
		goto a1
	}
	d = 0
	e = c
	f = 121
	goto a
a2:
	bT = m.Env.PyErr_Occurred(m)
	a = m.M
	if bT == 0 {
		goto a3
	}
	ft = m.G20
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	fv = m.Env.PyErr_GivenExceptionMatches(m, bT, fu)
	a = m.M
	if fv == 0 {
		goto H
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a3:
	bU = Fn3399(m, a1)
	a = m.M
	if bU == 0 {
		goto H
	}
	v = bU
	goto m
a4:
	if G == 0 {
		goto d
	}
	bR = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bR {
		goto d
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bS
	if bS != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto d
r:
	bP = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[36])))
	a1 = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[40])))
	fp = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	ae = m.Env.X_PyDict_GetItem_KnownHash(m, fo, a1, fp)
	a = m.M
	if ae == 0 {
		goto a2
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bQ {
		v = ae
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bQ + 1
	v = ae
	goto m
E:
	if l2 != 1 {
		goto aR
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l1)))
	bO = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bO {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bO + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aM
	H = aM
	goto r
F:
	fj = m.G1
	fk = Fn3498(m, l3, l1+l2<<2, b+56, b+52, l2, aZ, fj+74770)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if fk < 0 {
		goto a4
	}
	if l2 != 0 {
		H = G
		goto r
	}
	if G != 0 {
		H = G
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	aL = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aL + 74770
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aL + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aL + 107899
	fl = m.G16
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	fn = m.Env.PyErr_Format(m, fm, aL+107279, b+32)
	a = m.M
	goto d
aQ:
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bN = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < bN {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = bN + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a0
	goto F
aS:
	a2 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bV = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < bV {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = bV + 1
a7:
	bW = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < bW {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = bW + 1
a8:
	bX = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bX {
		goto M
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bY
	if bY != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
M:
	bZ = b + 56
	R = a3
	af = a2
	b0 = 2
	goto aT
N:
	m.Env.X_Py_Dealloc(m, e5)
	a = m.M
	d = e4
	e = c
	f = e6
	goto a
i:
	eZ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < eZ {
		goto O
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = e0
	if e0 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
O:
	if P == 0 {
		d = h
		e = c
		f = Q
		goto a
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < e1 {
		d = h
		e = c
		f = Q
		goto a
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = e2
	e3 = 0
	if e2 != 0 {
		d = e3
		e = c
		f = Q
		goto a
	}
	e4 = e3
	e5 = P
	e6 = Q
	goto N
o:
	ca = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[36])))
	a7 = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[41])))
	fF = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	ai = m.Env.X_PyDict_GetItem_KnownHash(m, fE, a7, fF)
	a = m.M
	if ai == 0 {
		goto a9
	}
	cb = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cb {
		o = ai
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = cb + 1
	o = ai
P:
	ce = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[36])))
	a8 = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[39])))
	fK = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	aj = m.Env.X_PyDict_GetItem_KnownHash(m, fJ, a8, fK)
	a = m.M
	if aj == 0 {
		goto ba
	}
	cf = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cf {
		w = aj
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = cf + 1
	w = aj
Q:
	fO = *(*int32)(unsafe.Add(a, uint32(w)+4))
	fP = m.G32
	if fO == fP {
		goto bb
	}
	ak = w
	S = 0
	cm = b + 60
	cn = -2147483647
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = S
	T = Fn3393(m, ak, cm, cn)
	a = m.M
	if S == 0 {
		goto s
	}
	co = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < co {
		goto s
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cp
	if cp != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
s:
	cq = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cq {
		goto R
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cr
	if cr != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
R:
	cs = 117
	if T != 0 {
		goto bd
	}
	ad = o
	P = 0
	Q = cs
	goto i
S:
	if 1073741823 < a6 {
		goto T
	}
	b9 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = b9
	if b9 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	if c != ah {
		goto J
	}
	goto o
aU:
	b8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b8 == 0 {
		goto U
	}
	fA = m.G20
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	fC = m.Env.PyErr_GivenExceptionMatches(m, b8, fB)
	a = m.M
	if fC != 0 {
		goto be
	}
	d = h
	e = c
	f = 116
	goto a
aV:
	b7 = b6 + 1
	*(*int32)(unsafe.Add(a, uint32(ag))) = b7
	a6 = b7
	ah = ag
	goto S
U:
	a5 = Fn3399(m, a4)
	a = m.M
	if a5 != 0 {
		goto bf
	}
	d = h
	e = c
	f = 116
	goto a
be:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto U
bf:
	fD = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = fD
	ah = a5
	goto S
T:
	if c != ah {
		goto J
	}
	goto o
a9:
	cc = m.Env.PyErr_Occurred(m)
	a = m.M
	if cc == 0 {
		goto V
	}
	fG = m.G20
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	fI = m.Env.PyErr_GivenExceptionMatches(m, cc, fH)
	a = m.M
	if fI != 0 {
		goto bg
	}
	d = h
	e = c
	f = 117
	goto a
V:
	cd = Fn3399(m, a7)
	a = m.M
	if cd != 0 {
		o = cd
		goto P
	}
	d = h
	e = c
	f = 117
	goto a
bg:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto V
W:
	ad = o
	P = 0
	Q = 117
	goto i
ba:
	cg = m.Env.PyErr_Occurred(m)
	a = m.M
	if cg == 0 {
		goto bh
	}
	fL = m.G20
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	fN = m.Env.PyErr_GivenExceptionMatches(m, cg, fM)
	a = m.M
	if fN == 0 {
		goto W
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bh:
	ch = Fn3399(m, a8)
	a = m.M
	if ch == 0 {
		goto W
	}
	w = ch
	goto Q
bb:
	a9 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(w)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < ci {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = ci + 1
bi:
	cj = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < cj {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = cj + 1
bj:
	ck = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ck {
		goto X
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cl
	if cl != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
X:
	ak = a9
	S = ba
	cm = b + 56
	cn = 2
	goto bc
bd:
	al = Fn3508(m, T)
	a = m.M
	if al == 0 {
		ad = o
		P = T
		Q = cs
		goto i
	}
	ct = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ct {
		goto Y
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cu
	if cu != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
Y:
	fQ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	fR = m.G32
	if fQ == fR {
		goto bk
	}
	am = o
	cz = b + 60
	U = 0
	cA = -2147483647
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = U
	cB = Fn3393(m, am, cz, cA)
	a = m.M
	if U == 0 {
		goto t
	}
	cC = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cC {
		goto t
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cD
	if cD != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
t:
	cE = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cE {
		goto Z
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cF
	if cF != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
Z:
	cG = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cG {
		goto aa
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cH
	if cH != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aa:
	cI = 0
	if cB != 0 {
		k = cI
		l = c
		n = cB
		goto b
	}
	d = cI
	e = c
	f = 117
	goto a
bk:
	bb = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cv = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < cv {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = cv + 1
bm:
	cw = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < cw {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = cw + 1
bn:
	cx = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cx {
		goto ab
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cy
	if cy != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ab:
	am = bb
	cz = b + 56
	U = bc
	cA = 2
	goto bl
u:
	eX = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < eX {
		d = aH
		e = c
		f = aJ
		goto a
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = eY
	if eY != 0 {
		d = aH
		e = c
		f = aJ
		goto a
	}
	e4 = aH
	e5 = aI
	e6 = aJ
	goto N
f:
	if ab == 0 {
		d = aa
		e = c
		f = ac
		goto a
	}
	aH = aa
	aI = ab
	aJ = ac
	goto u
g:
	eV = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < eV {
		aa = K
		ab = N
		ac = O
		goto f
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = eW
	if eW != 0 {
		aa = K
		ab = N
		ac = O
		goto f
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	aa = K
	ab = N
	ac = O
	goto f
ac:
	ad = D
	P = eU
	Q = 129
	goto i
ad:
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
	k = 0
	l = c
	n = bK
	goto b
bo:
	hi = m.G5
	hj = Fn3414(m, D, hi, b+56)
	a = m.M
	bI = 0
	*(*uint8)(unsafe.Add(a, uint32(D)+60)) = uint8(bI)
	F = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if F == bI {
		eU = bI
		goto ac
	}
	eS = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eS {
		goto ae
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eT
	if eT != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ae:
	bJ = 0
	aG = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aG {
		k = bJ
		l = c
		n = F
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aG + 1
	if aG == 1073741823 {
		k = bJ
		l = c
		n = F
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aG
	if aG != 0 {
		k = bJ
		l = c
		n = F
		goto b
	}
	bK = F
	goto ad
j:
	K = aV
	L = aW
	N = 0
	O = aX
	goto g
v:
	d6 = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[36])))
	bz = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[42])))
	gN = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	az = m.Env.X_PyDict_GetItem_KnownHash(m, gM, bz, gN)
	a = m.M
	if az == 0 {
		goto bp
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < d7 {
		B = az
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = d7 + 1
	B = az
af:
	gR = *(*int32)(unsafe.Add(a, uint32(B)+4))
	gS = m.G32
	if gR == gS {
		goto bq
	}
	Y = 0
	aA = B
	ee = b + 60
	ef = -2147483647
br:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Y
	j = Fn3393(m, aA, ee, ef)
	a = m.M
	if Y == 0 {
		goto w
	}
	eg = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < eg {
		goto w
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = eh
	if eh != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
w:
	ei = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < ei {
		goto ag
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = ej
	if ej != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
ag:
	if j != 0 {
		goto bs
	}
	d = 0
	e = c
	f = 128
	goto a
p:
	cO = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[36])))
	bg = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[43])))
	fZ = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	ap = m.Env.X_PyDict_GetItem_KnownHash(m, fY, bg, fZ)
	a = m.M
	if ap == 0 {
		goto bt
	}
	cP = *(*int32)(unsafe.Add(a, uint32(ap)))
	if cP < 1073741824 {
		goto bu
	}
	if c == ap {
		goto e
	}
	goto v
ah:
	if 1073741823 < bf {
		goto ai
	}
	cN = bf + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cN
	if cN != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	if c != ao {
		goto p
	}
	goto e
aW:
	cM = m.Env.PyErr_Occurred(m)
	a = m.M
	if cM == 0 {
		goto aj
	}
	fU = m.G20
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	fW = m.Env.PyErr_GivenExceptionMatches(m, cM, fV)
	a = m.M
	if fW != 0 {
		goto bv
	}
	d = h
	e = c
	f = 119
	goto a
aX:
	cL = cK + 1
	*(*int32)(unsafe.Add(a, uint32(an))) = cL
	bf = cL
	ao = an
	goto ah
aj:
	be = Fn3399(m, bd)
	a = m.M
	if be != 0 {
		goto bw
	}
	d = h
	e = c
	f = 119
	goto a
bv:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aj
bw:
	fX = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = fX
	ao = be
	goto ah
ai:
	if c == ao {
		goto e
	}
	goto p
ak:
	if 1073741823 < bi {
		goto al
	}
	cS = bi + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cS
	if cS != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	if c != aq {
		goto v
	}
	goto e
bt:
	cR = m.Env.PyErr_Occurred(m)
	a = m.M
	if cR == 0 {
		goto am
	}
	f0 = m.G20
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	f2 = m.Env.PyErr_GivenExceptionMatches(m, cR, f1)
	a = m.M
	if f2 != 0 {
		goto bx
	}
	d = h
	e = c
	f = 119
	goto a
bu:
	cQ = cP + 1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cQ
	bi = cQ
	aq = ap
	goto ak
am:
	bh = Fn3399(m, bg)
	a = m.M
	if bh != 0 {
		goto by
	}
	d = h
	e = c
	f = 119
	goto a
bx:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto am
by:
	f3 = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = f3
	aq = bh
	goto ak
al:
	if c != aq {
		goto v
	}
	goto e
aY:
	cV = m.Env.PyErr_Occurred(m)
	a = m.M
	if cV == 0 {
		goto an
	}
	f6 = m.G20
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	f8 = m.Env.PyErr_GivenExceptionMatches(m, cV, f7)
	a = m.M
	if f8 != 0 {
		goto bz
	}
	d = h
	e = c
	f = 121
	goto a
an:
	cW = Fn3399(m, bj)
	a = m.M
	if cW != 0 {
		x = cW
		goto K
	}
	d = h
	e = c
	f = 121
	goto a
bz:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto an
aZ:
	bk = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(x)+12))
	cX = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < cX {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = cX + 1
bA:
	cY = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < cY {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = cY + 1
bB:
	cZ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cZ {
		goto ao
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = c0
	if c0 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ao:
	as = bk
	V = bl
	c1 = b + 56
	c2 = 2
	goto a0
a1:
	c7 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	gb = m.G11
	if c7 == gb {
		goto bC
	}
	gc = m.G13
	if c7 != gc {
		goto bD
	}
bC:
	c8 = *(*int32)(unsafe.Add(a, uint32(p)))
	if c8 <= 1073741823 {
		goto bE
	}
	g = p
	aS = 0
	at = 0
x:
	de = b + 60
	gf = m.G14
	y = 0
	E = aS
	au = gf
ap:
	if at != 0 {
		goto bF
	}
	gg = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gh = m.G11
	df = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if gg != gh {
		goto bG
	}
	if df <= E {
		goto k
	}
	gi = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(gi+E<<2)))
	dg = *(*int32)(unsafe.Add(a, uint32(bo)))
	if dg < 1073741824 {
		bq = bo
		di = dg
		goto aq
	}
	br = bo
ar:
	i = br
	bs = E + 1
bH:
	if y == 0 {
		goto y
	}
	do = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < do {
		goto y
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dp
	if dp != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
y:
	dq = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[36])))
	bt = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[41])))
	gn = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	av = m.Env.X_PyDict_GetItem_KnownHash(m, gm, bt, gn)
	a = m.M
	if av == 0 {
		goto bI
	}
	dr = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dr {
		z = av
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = dr + 1
	z = av
as:
	gs = *(*int32)(unsafe.Add(a, uint32(z)+4))
	gt = m.G32
	if gs == gt {
		goto bJ
	}
	aw = z
	dy = -2147483647
	W = 0
	dz = de
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = W
	s = Fn3393(m, aw, dz, dy)
	a = m.M
	if W == 0 {
		goto z
	}
	dA = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dA {
		goto z
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dB
	if dB != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
z:
	dC = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dC {
		goto at
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dD
	if dD != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
at:
	if s != 0 {
		goto bL
	}
	aa = i
	ab = g
	ac = 122
	goto f
au:
	if 1073741823 < bn {
		g = aP
		aS = aQ
		at = aR
		goto x
	}
	dd = bn + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dd
	if dd != 0 {
		g = aP
		aS = aQ
		at = aR
		goto x
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	g = aP
	aS = aQ
	at = aR
	goto x
bD:
	db = 121
	bm = 0
	aO = m.Env.PyObject_GetIter(m, p)
	a = m.M
	if aO == bm {
		aV = bm
		aW = p
		aX = db
		goto j
	}
	gd = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(gd)+112))
	if dc == 0 {
		K = bm
		L = p
		N = aO
		O = db
		goto g
	}
	ge = *(*int32)(unsafe.Add(a, uint32(p)))
	bn = ge
	aP = aO
	aQ = -1
	aR = dc
	goto au
bE:
	c9 = c8 + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = c9
	da = 0
	bn = c9
	aP = p
	aQ = da
	aR = da
	goto au
av:
	aH = i
	aI = g
	aJ = 122
	goto u
A:
	aa = i
	ab = g
	ac = 125
	goto f
bM:
	gK = m.G14
	d0 = *(*int32)(unsafe.Add(a, uint32(gK)))
	if 1073741823 < d0 {
		goto bN
	}
	gL = m.G14
	*(*int32)(unsafe.Add(a, uint32(gL))) = d0 + 1
bN:
	d1 = *(*int32)(unsafe.Add(a, uint32(g)))
	d2 = m.G14
	if d1 <= 1073741823 {
		goto bO
	}
	if c != 0 {
		k = i
		l = c
		n = d2
		goto b
	}
	q = i
	r = d2
	goto c
k:
	dl = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dl {
		goto aw
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dm
	if dm != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aw:
	dn = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dn {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = dn + 1
bP:
	if c != 0 {
		k = y
		l = c
		n = au
		goto b
	}
	q = y
	r = au
	goto c
bF:
	dj = m.T0[at].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if dj != 0 {
		i = dj
		bs = E
		goto bH
	}
	dk = m.Env.PyErr_Occurred(m)
	a = m.M
	if dk == 0 {
		goto k
	}
	gj = m.G15
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	gl = Fn3420(m, dk, gk)
	a = m.M
	if gl != 0 {
		goto bQ
	}
	aH = y
	aI = g
	aJ = 121
	goto u
aq:
	*(*int32)(unsafe.Add(a, uint32(bq))) = di + 1
	br = bq
	goto ar
bG:
	if df <= E {
		goto k
	}
	bp = *(*int32)(unsafe.Add(a, uint32(g+16+E<<2)))
	dh = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < dh {
		br = bp
		goto ar
	}
	bq = bp
	di = dh
	goto aq
bQ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
bI:
	ds = m.Env.PyErr_Occurred(m)
	a = m.M
	if ds == 0 {
		goto bR
	}
	gp = m.G20
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	gr = m.Env.PyErr_GivenExceptionMatches(m, ds, gq)
	a = m.M
	if gr == 0 {
		goto av
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bR:
	dt = Fn3399(m, bt)
	a = m.M
	if dt == 0 {
		goto av
	}
	z = dt
	goto as
bJ:
	bu = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(z)+12))
	du = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < du {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = du + 1
bS:
	dv = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < dv {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = dv + 1
bT:
	dw = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dw {
		goto ax
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dx
	if dx != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ax:
	aw = bu
	dy = 2
	W = bv
	dz = b + 56
	goto bK
bL:
	gu = m.G26
	if s == gu {
		goto ay
	}
	gv = m.G14
	if s == gv {
		goto ay
	}
	gw = m.G5
	if s != gw {
		goto bU
	}
ay:
	gx = m.G26
	dF = base.B2i32(s == gx)
bV:
	dG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dG {
		goto az
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dH
	if dH != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
az:
	gy = m.G26
	if dF == 0 {
		goto bW
	}
	y = i
	E = bs
	au = gy
	goto ap
bU:
	dE = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if 0 <= dE {
		dF = dE
		goto bV
	}
	K = i
	L = s
	N = g
	O = 122
	goto g
bW:
	dI = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[36])))
	bw = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[44])))
	gA = *(*int32)(unsafe.Add(a, uint32(bw)+12))
	ax = m.Env.X_PyDict_GetItem_KnownHash(m, gz, bw, gA)
	a = m.M
	if ax == 0 {
		goto bX
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dJ {
		A = ax
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = dJ + 1
	A = ax
aA:
	gE = *(*int32)(unsafe.Add(a, uint32(A)+4))
	gF = m.G32
	if gE == gF {
		goto bY
	}
	ay = A
	dQ = -2147483647
	X = 0
	dR = de
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = X
	t = Fn3393(m, ay, dR, dQ)
	a = m.M
	if X == 0 {
		goto B
	}
	dS = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dS {
		goto B
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dT
	if dT != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
B:
	dU = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dU {
		goto aB
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dV
	if dV != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aB:
	if t == 0 {
		goto A
	}
	gG = m.G26
	if t == gG {
		goto aC
	}
	gH = m.G14
	if t == gH {
		goto aC
	}
	gI = m.G5
	if t != gI {
		goto b0
	}
aC:
	gJ = m.G26
	dX = base.B2i32(t == gJ)
b1:
	dY = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dY {
		goto aD
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dZ
	if dZ != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aD:
	if dX != 0 {
		y = i
		E = bs
		goto ap
	}
	goto bM
bX:
	dK = m.Env.PyErr_Occurred(m)
	a = m.M
	if dK == 0 {
		goto b2
	}
	gB = m.G20
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	gD = m.Env.PyErr_GivenExceptionMatches(m, dK, gC)
	a = m.M
	if gD == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b2:
	dL = Fn3399(m, bw)
	a = m.M
	if dL == 0 {
		goto A
	}
	A = dL
	goto aA
bY:
	bx = *(*int32)(unsafe.Add(a, uint32(A)+8))
	by = *(*int32)(unsafe.Add(a, uint32(A)+12))
	dM = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < dM {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = dM + 1
b3:
	dN = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < dN {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = dN + 1
b4:
	dO = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dO {
		goto aE
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dP
	if dP != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aE:
	ay = bx
	dQ = 2
	X = by
	dR = b + 56
	goto bZ
b0:
	dW = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	if 0 <= dW {
		dX = dW
		goto b1
	}
	K = i
	L = t
	N = g
	O = 125
	goto g
bO:
	d3 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = d3
	d4 = m.G14
	if d3 == 0 {
		goto b5
	}
	if c != 0 {
		k = i
		l = c
		n = d4
		goto b
	}
	q = i
	r = d4
	goto c
b5:
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	d5 = m.G14
	if c != 0 {
		k = i
		l = c
		n = d5
		goto b
	}
	q = i
	r = d5
	goto c
bp:
	d8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d8 == 0 {
		goto aF
	}
	gO = m.G20
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	gQ = m.Env.PyErr_GivenExceptionMatches(m, d8, gP)
	a = m.M
	if gQ != 0 {
		goto b6
	}
	d = h
	e = c
	f = 128
	goto a
aF:
	d9 = Fn3399(m, bz)
	a = m.M
	if d9 != 0 {
		B = d9
		goto af
	}
	d = h
	e = c
	f = 128
	goto a
b6:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aF
bq:
	bA = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(B)+12))
	ea = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < ea {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = ea + 1
b7:
	eb = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < eb {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = eb + 1
b8:
	ec = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ec {
		goto aG
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ed
	if ed != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aG:
	Y = bB
	aA = bA
	ee = b + 56
	ef = 2
	goto br
bs:
	gT = m.G26
	if j == gT {
		goto aH
	}
	gU = m.G14
	if j == gU {
		goto aH
	}
	gV = m.G5
	if j != gV {
		goto b9
	}
aH:
	gW = m.G26
	em = base.B2i32(j == gW)
ca:
	I = *(*int32)(unsafe.Add(a, uint32(j)))
	if em == 0 {
		goto cb
	}
	if 1073741823 < I {
		goto aI
	}
	en = I + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = en
	if en != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aI:
	eo = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[36])))
	bC = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[39])))
	gY = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	aB = m.Env.X_PyDict_GetItem_KnownHash(m, gX, bC, gY)
	a = m.M
	if aB == 0 {
		goto cc
	}
	ep = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ep {
		C = aB
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = ep + 1
	C = aB
aJ:
	g2 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	g3 = m.G32
	if g2 == g3 {
		goto cd
	}
	aC = C
	ew = b + 60
	Z = 0
	ex = -2147483647
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Z
	u = Fn3393(m, aC, ew, ex)
	a = m.M
	if Z == 0 {
		goto C
	}
	ey = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ey {
		goto C
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ez
	if ez != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
C:
	eA = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < eA {
		goto aK
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = eB
	if eB != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aK:
	if u != 0 {
		goto cf
	}
	d = 0
	e = c
	f = 130
	goto a
b9:
	ek = 0
	el = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if ek <= el {
		em = el
		goto ca
	}
	K = ek
	L = j
	N = 0
	O = 128
	goto g
aL:
	d = 0
	e = c
	f = 130
	goto a
cb:
	bD = 0
	if 1073741823 < I {
		k = bD
		l = c
		n = j
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = I + 1
	if I == 1073741823 {
		k = bD
		l = c
		n = j
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = I
	if I == 0 {
		bK = j
		goto ad
	}
	k = bD
	l = c
	n = j
	goto b
cc:
	eq = m.Env.PyErr_Occurred(m)
	a = m.M
	if eq == 0 {
		goto cg
	}
	gZ = m.G20
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g1 = m.Env.PyErr_GivenExceptionMatches(m, eq, g0)
	a = m.M
	if g1 == 0 {
		goto aL
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cg:
	er = Fn3399(m, bC)
	a = m.M
	if er != 0 {
		C = er
		goto aJ
	}
	goto aL
cd:
	bE = *(*int32)(unsafe.Add(a, uint32(C)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(C)+12))
	es = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < es {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = es + 1
ch:
	et = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < et {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = et + 1
ci:
	eu = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eu {
		goto aM
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ev
	if ev != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aM:
	aC = bE
	ew = b + 56
	Z = bF
	ex = 2
	goto ce
cf:
	eC = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[45])))
	eD = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[46])))
	if eD < 1 {
		goto aN
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(aT)+16))
	if g4 != 16 {
		goto aN
	}
	eE = m.G1
	eF = eD + -1
	*(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[46]))) = eF
	aD = *(*int32)(unsafe.Add(a, uint32(eE+940532+eF<<2)+796))
	fg = 0
	*(*int64)(unsafe.Add(a, uint32(aD)+8)) = fg
	*(*int64)(unsafe.Add(a, uint32(aD))) = fg
	g5 = m.Env.PyObject_Init(m, aD, aT)
	a = m.M
	m.Env.PyObject_GC_Track(m, aD)
	a = m.M
	J = aD
cj:
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = u
	eK = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eK {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = eK + 1
ck:
	g7 = m.G2
	aE = m.G1
	g8 = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[47])))
	g9 = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[48])))
	ha = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[49])))
	hb = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[50])))
	hc = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[51])))
	D = Fn3401(m, g8, g7+1756, g9, J, ha, hb, hc)
	a = m.M
	if D == 0 {
		aF = J
		goto D
	}
	eL = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < eL {
		goto aO
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eM
	if eM != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aO:
	eN = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eN {
		goto aP
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eO
	if eO != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aP:
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(D)+60)))
	he = 1
	*(*uint8)(unsafe.Add(a, uint32(D)+60)) = uint8(he)
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bG
	if hd == bG {
		goto bo
	}
	hf = m.G1
	hg = m.G34
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	m.Env.PyErr_SetString(m, hh, hf+58699)
	a = m.M
	eU = bG
	goto ac
D:
	aU = 129
	eP = m.G1
	Fn3396(m, eP+36512, aU, eP+2957)
	a = m.M
	bH = 0
	eQ = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < eQ {
		aV = bH
		aW = u
		aX = aU
		goto j
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = eR
	if eR != 0 {
		aV = bH
		aW = u
		aX = aU
		goto j
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	aV = bH
	aW = u
	aX = aU
	goto j
aN:
	g6 = *(*int32)(unsafe.Add(a, uint32(aT)+152))
	eG = m.T0[g6].(func(*base.Module, int32, int32) int32)(m, aT, 0)
	a = m.M
	if eG != 0 {
		J = eG
		goto cj
	}
	eH = m.G5
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < eI {
		aF = eH
		goto D
	}
	eJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eI + 1
	aF = eJ
	goto D
}
func Fn5023(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fy, b, co, fz, aI, cp, bu, cq, fA, fB, bv, fC, fD, fE, fF, aJ int32
	var fG, fH, fI, fJ, fK, fL, aK, fM, fN, fO, cr, cs, fP, fQ, fR, fS int32
	var fT, aL, ct, cu, aM, cv, cw, cx, d, bw, fU, fV, cy, cz, fW, bx int32
	var fX, aN, cA, cB, fY, fZ, f0, cC, cD, cE, cF, e, cG, f1, cH, f2 int32
	var f3, f4, by, f5, f6, cI, cJ, f7, bz, B, cK, cL, f8, cM, cN, cO int32
	var f9, ga, bA, bB, cP, cQ, gb, T, t, cR, l, bC, bD, C, D, E int32
	var cS, gc, gd, U, cT, cU, h, cV, cW, cX, cY, ge, cZ, V, c0, gf int32
	var gg, bE, u, gh, gi, c1, c2, c3, c4, bF, c5, gj, c6, gk, aO, bG int32
	var aP, c7, aQ, af, F, G, v, gl, gm, c8, gn, bH, c9, bI, da, bJ int32
	var db, aR, bK, dc, gp, gq, gr, dd, de, gs, df, W, dg, dh, n, di int32
	var dj, gt, bL, gu, bM, dk, dl, aS, dm, dn, H, gv, gw, gx, aT, bN int32
	var do, dp, dq, dr, ds, ag, bO, dt, du, X, dv, dw, dx, dy, dz, g int32
	var gy, gz, o, bP, gA, gB, p, dA, gC, gD, Y, ah, dB, dC, bQ, bR int32
	var dD, dE, I, ai, aU, aV, dF, aj, dG, dH, J, gE, gF, Z, ak, dI int32
	var dJ, bS, bT, dK, dL, aW, K, al, aX, k, dM, dN, dO, dP, bU, dQ int32
	var gG, gH, dR, dS, bV, gI, dT, bW, dU, dV, aY, w, x, y, z, gJ int32
	var gK, dW, aa, gL, bX, dX, bY, dY, bZ, dZ, gM, aZ, b0, b1, d0, gN int32
	var gO, gP, d1, d2, a0, gQ, gR, A, a1, gS, q, r, gT, gU, am, d3 int32
	var d4, d5, i, d6, d7, gV, gW, gX, gY, gZ, g0, d8, d9, ea, eb, ec int32
	var ed, ee, g1, ef, eg, c, eh, g2, g3, ei, ej, b2, ek, g4, b3, b4 int32
	var el, g5, em, b5, en, eo, an, g6, g7, g8, g9, b6, ep, eq, ha, hb int32
	var hc, a2, er, a3, es, b7, et, ao, ap, eu, f, ev, ew, ex, hd, he int32
	var a4, aq, hf, ab, ey, hg, hh, hi, ez, eA, eB, eC, eD, eE, eF, eG int32
	var eH, L, N, ar, eI, eJ, eK, eL, eM, eN, eO, eP, b8, hj, a5, b9 int32
	var ca, eQ, eR, hk, hl, hm, hn, ho, cb, a6, a7, a8, a9, ac, as, at int32
	var ad, au, ae, eS, cc, av, cd, ce, cf, cg, ch, eT, eU, eV, ba, bb int32
	var ci, cj, ck, cl, bc, bd, be, bf, eW, eX, O, P, Q, eY, eZ, aw int32
	var e0, e1, ax, ay, az, aA, cm, e2, e3, bg, bh, bi, e4, e5, e6, e7 int32
	var e8, cn, bj, bk, bl, R, bm, S, bn, bo, e9, fa, bp, fb, fc, fd int32
	var fe, ff, fg, bq, fh, fi, br, fj, fk, fl, aB, aC, aD, aE, aF, fm int32
	var fn, fo, fp, fq, fr, fs, ft, j, s, bs, fu, fv, bt, fw, fx, aG int32
	var aH int32
	var hp int64
	_, _, _, _, _, _, _, _ = fF, fI, fO, fT, f4, g9, hc, ho
	fy = m.G0
	b = fy - 208
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = 0
	co = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = fz
	hp = *(*int64)(unsafe.Add(a, uint32(co)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = hp
	if l3 == 0 {
		goto T
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aI < 0 {
		goto a
	}
	if aI == 0 {
		goto T
	}
	cp = l1 + l2<<2
	switch l2 {
	case 0:
		goto aw
	case 1:
		goto ax
	default:
	}
ay:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	aJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aJ + 53970
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aJ + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aJ + 107899
	fG = m.G16
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	fI = m.Env.PyErr_Format(m, fH, aJ+107279, b+16)
	a = m.M
d:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if aM == 0 {
		goto m
	}
	cv = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < cv {
		goto m
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = cw
	if cw != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
m:
	cx = m.G1
	Fn4659(m, cx+53943, 1143, cx+1823)
	a = m.M
	aG = b
	aH = 0
e:
	m.G0 = aG + 208
	return aH
az:
	d = *(*int32)(unsafe.Add(a, uint32(b)+160))
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bw
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bw
	fU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(fU)+87)))
	if fV&32 == bw {
		goto aA
	}
	cy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cy
	cz = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[54])))
	bx = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[55])))
	fX = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	aN = m.Env.X_PyDict_GetItem_KnownHash(m, fW, bx, fX)
	a = m.M
	if aN == cy {
		goto aB
	}
	cA = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < cA {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = cA + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aN
aD:
	cF = 0
	e = m.Env.PyList_New(m, cF)
	a = m.M
	if e != 0 {
		goto aE
	}
	bh = cF
	bi = 1147
n:
	e4 = 0
	e5 = bh
	e6 = e4
	e7 = bi
	e8 = e4
aF:
	cn = 0
	bj = cn
	bk = e5
	bl = e6
	R = cn
	bm = e7
	S = cn
	bn = e8
o:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if bo == 0 {
		goto p
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < e9 {
		goto p
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = fa
	if fa != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
p:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if bp == 0 {
		goto q
	}
	fb = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < fb {
		goto q
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = fc
	if fc != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
q:
	if R == 0 {
		goto r
	}
	fd = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fd {
		goto r
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fe
	if fe != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
r:
	if S == 0 {
		goto s
	}
	ff = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ff {
		goto s
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fg
	if fg != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
s:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if bq == 0 {
		goto t
	}
	fh = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < fh {
		goto t
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = fi
	if fi != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
t:
	br = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if br == 0 {
		goto u
	}
	fj = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < fj {
		goto u
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = fk
	if fk != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
u:
	fl = m.G1
	Fn4659(m, fl+53943, bm, fl+1823)
	a = m.M
	aB = bj
	aC = bk
	aD = bl
	aE = 0
	aF = bn
aG:
	if aC == 0 {
		goto v
	}
	fm = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fm {
		goto v
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = fn
	if fn != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
v:
	if aF == 0 {
		goto w
	}
	fo = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < fo {
		goto w
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = fp
	if fp != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
w:
	if aD == 0 {
		goto x
	}
	fq = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < fq {
		goto x
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = fr
	if fr != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
x:
	if aB == 0 {
		j = b
		s = aE
		goto c
	}
	fs = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < fs {
		j = b
		s = aE
		goto c
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = ft
	if ft != 0 {
		j = b
		s = aE
		goto c
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	j = b
	s = aE
c:
	bs = *(*int32)(unsafe.Add(a, uint32(j)+160))
	if bs == 0 {
		goto y
	}
	fu = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < fu {
		goto y
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = fv
	if fv != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
y:
	bt = *(*int32)(unsafe.Add(a, uint32(j)+164))
	if bt == 0 {
		aG = j
		aH = s
		goto e
	}
	fw = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < fw {
		aG = j
		aH = s
		goto e
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = fx
	if fx != 0 {
		aG = j
		aH = s
		goto e
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
	aG = j
	aH = s
	goto e
a:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if aL == 0 {
		goto d
	}
	ct = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ct {
		goto d
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = cu
	if cu != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	goto d
U:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if cr != 0 {
		goto az
	}
	cs = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(b)+172))
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cs + 53970
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fQ
	fR = m.G16
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	fT = m.Env.PyErr_Format(m, fS, cs+97391, b+48)
	a = m.M
	goto a
aw:
	fJ = m.G1
	fK = Fn4926(m, l3, cp, b+168, b+160, l2, aI, fJ+53970)
	a = m.M
	if fK < 0 {
		goto a
	}
	fL = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if fL != 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(b+144))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 1
	aK = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aK + 53970
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aK + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aK + 107899
	fM = m.G16
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	fO = m.Env.PyErr_Format(m, fN, aK+107279, b+128)
	a = m.M
	goto a
T:
	if l2 != 1 {
		goto ay
	}
	bv = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bv + 53970
	fC = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fC
	fD = m.G16
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	fF = m.Env.PyErr_Format(m, fE, bv+97391, b)
	a = m.M
	goto a
ax:
	bu = *(*int32)(unsafe.Add(a, uint32(l1)))
	cq = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < cq {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = cq + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bu
	fA = m.G1
	fB = Fn4926(m, l3, cp, b+168, b+160, l2, aI, fA+53970)
	a = m.M
	if fB < 0 {
		goto a
	}
	goto U
aA:
	cE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cE {
		j = b
		s = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cE + 1
	j = b
	s = d
	goto c
aB:
	cB = m.Env.PyErr_Occurred(m)
	a = m.M
	if cB == 0 {
		goto V
	}
	fY = m.G20
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	f0 = m.Env.PyErr_GivenExceptionMatches(m, cB, fZ)
	a = m.M
	if f0 != 0 {
		goto aI
	}
	cC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cC
	bh = cC
	bi = 1146
	goto n
V:
	cD = Fn4666(m, bx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cD
	if cD != 0 {
		goto aD
	}
	bh = 0
	bi = 1146
	goto n
aI:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto V
aE:
	cG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cG
	f1 = m.G5
	if d != f1 {
		goto aJ
	}
	cH = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cH + 21364
	f2 = m.G4
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	f4 = m.Env.PyErr_Format(m, f3, cH+107539, b+64)
	a = m.M
	cL = cG
aK:
	e2 = cL
	e3 = 1149
aL:
	bg = 0
	bj = bg
	bk = e2
	bl = bg
	R = e
	bm = e3
	S = bg
	bn = bg
	goto o
W:
	bC = b + 172
	bD = 0
	C = bD
	D = bD
	E = bD
	cS = cR
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	gc = *(*int32)(unsafe.Add(a, uint32(b)+192))
	gd = Fn4957(m, l, gc, b+196, b+184, b+180, cS)
	a = m.M
	switch gd + 1 {
	case 0:
		ci = C
		cj = D
		ck = E
		cl = 1149
		goto X
	case 1:
		goto aN
	default:
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if E == 0 {
		goto z
	}
	cT = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cT {
		goto z
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cU
	if cU != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
z:
	h = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if C == 0 {
		goto A
	}
	cV = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cV {
		goto A
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cW
	if cW != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
A:
	cX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(cY)+87)))
	if ge&2 == cX {
		goto aO
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cZ {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = cZ + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = h
	bE = cY
	u = h
aQ:
	gh = m.G11
	if bE == gh {
		goto aR
	}
	gi = m.G13
	if bE != gi {
		goto aS
	}
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = u
	c1 = 0
	c2 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < c2 {
		aQ = c1
		af = c1
		goto B
	}
	c3 = c2 + 1
	*(*int32)(unsafe.Add(a, uint32(u))) = c3
	c4 = 0
	aO = c4
	bG = c3
	aP = c4
aT:
	if 1073741823 < bG {
		aQ = aO
		af = aP
		goto B
	}
	c7 = bG + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = c7
	if c7 != 0 {
		aQ = aO
		af = aP
		goto B
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	aQ = aO
	af = aP
B:
	F = aQ
	G = D
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	v = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if af != 0 {
		goto aV
	}
	gl = *(*int32)(unsafe.Add(a, uint32(v)+4))
	gm = m.G11
	c8 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if gl != gm {
		goto aW
	}
	if c8 <= F {
		goto f
	}
	gn = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(gn+F<<2)))
	c9 = *(*int32)(unsafe.Add(a, uint32(bH)))
	if c9 < 1073741824 {
		bJ = bH
		db = c9
		goto Y
	}
	aR = bH
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aR
	df = F + 1
	W = aR
aX:
	if G == 0 {
		goto C
	}
	dg = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dg {
		goto C
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dh
	if dh != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
C:
	n = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = n
	if n != 0 {
		goto aY
	}
	eV = 1148
aZ:
	bc = h
	bd = W
	be = U
	bf = eV
a0:
	eW = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < eW {
		O = bc
		P = be
		Q = bf
		goto D
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = eX
	if eX != 0 {
		O = bc
		P = be
		Q = bf
		goto D
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	O = bc
	P = be
	Q = bf
D:
	if O == 0 {
		goto E
	}
	eY = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eY {
		goto E
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eZ
	if eZ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
E:
	aw = 0
	if P == aw {
		ax = aw
		ay = e
		az = Q
		aA = l
		goto g
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < e0 {
		ax = aw
		ay = e
		az = Q
		aA = l
		goto g
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = e1
	if e1 != 0 {
		ax = aw
		ay = e
		az = Q
		aA = l
		goto g
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	ax = aw
	ay = e
	az = Q
	aA = l
g:
	cm = 0
	bj = cm
	bk = ax
	bl = cm
	R = ay
	bm = az
	S = aA
	bn = cm
	goto o
aa:
	cR = 0
	l = B
	goto W
b:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = t
	if t != 0 {
		cR = T
		l = t
		goto W
	}
	e2 = 0
	e3 = 1149
	goto aL
a1:
	gb = m.Env.PyObject_GetIter(m, d)
	a = m.M
	T = bz
	t = gb
	goto b
a2:
	cO = *(*int32)(unsafe.Add(a, uint32(B)+4))
	f9 = m.G13
	if cO == f9 {
		goto aa
	}
	ga = m.G11
	if cO == ga {
		goto aa
	}
	bA = m.Env.PyObject_GetIter(m, B)
	a = m.M
	bB = 0
	cP = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cP {
		T = bB
		t = bA
		goto b
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cQ
	if cQ != 0 {
		T = bB
		t = bA
		goto b
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	T = bB
	t = bA
	goto b
ab:
	f8 = m.Env.PyDict_Size(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = f8
	cM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cM {
		T = 1
		t = d
		goto b
	}
	cN = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = cM + cN
	T = cN
	t = d
	goto b
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 1
	goto ab
aJ:
	by = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f5 = m.G9
	f6 = m.G1
	if by == f5 {
		goto a3
	}
	cI = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[57])))
	cJ = m.G10
	f7 = base.B2i32(by == cJ)
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = f7
	if by == cJ {
		goto ab
	}
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bz
	if cI == bz {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = d
	B = m.Env.PyObject_VectorcallMethod(m, cI, b+168, int32(-2147483647), int32(0))
	a = m.M
	if B != 0 {
		goto a2
	}
	cK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cK
	cL = cK
	goto aK
X:
	if cj == 0 {
		O = ci
		P = ck
		Q = cl
		goto D
	}
	bc = ci
	bd = cj
	be = ck
	bf = cl
	goto a0
h:
	ci = h
	cj = ba
	ck = U
	cl = bb
	goto X
aN:
	dm = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dm {
		goto ac
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dn
	if dn != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ac:
	Fn4616(m, D)
	a = m.M
	Fn4616(m, C)
	a = m.M
	Fn4616(m, E)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(b)+200))
	gv = *(*int32)(unsafe.Add(a, uint32(H)+4))
	gw = m.G32
	if gv == gw {
		goto a4
	}
	gx = *(*int32)(unsafe.Add(a, uint32(b)+204))
	ds = -2147483647
	ag = H
	bO = gx
	dt = bC
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bO
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = e
	du = 0
	X = Fn4655(m, ag, dt, ds, du)
	a = m.M
	Fn4616(m, bO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dv {
		goto ad
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dw
	if dw != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ad:
	dx = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dx {
		goto ae
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dy
	if dy != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ae:
	dz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = dz
	if X != 0 {
		goto a6
	}
	bh = dz
	bi = 1146
	goto n
a7:
	eV = 1147
	goto aZ
aO:
	V = m.Env.PyList_New(m, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = V
	if V == 0 {
		ba = D
		bb = 1150
		goto h
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < c0 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = c0 + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = V
	gf = *(*int32)(unsafe.Add(a, uint32(V)+12))
	*(*int32)(unsafe.Add(a, uint32(gf))) = h
	gg = *(*int32)(unsafe.Add(a, uint32(V)+4))
	bE = gg
	u = V
	goto aQ
aS:
	bF = m.Env.PyObject_GetIter(m, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bF
	c5 = 1150
	if bF == 0 {
		ba = D
		bb = c5
		goto h
	}
	gj = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(gj)+112))
	if c6 == 0 {
		ba = D
		bb = c5
		goto h
	}
	gk = *(*int32)(unsafe.Add(a, uint32(u)))
	aO = -1
	bG = gk
	aP = c6
	goto aT
f:
	dd = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dd {
		goto af
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = de
	if de != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
af:
	gs = *(*int32)(unsafe.Add(a, uint32(b)+188))
	C = h
	D = G
	E = U
	cS = gs
	goto aM
aV:
	bK = m.T0[af].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bK
	if bK != 0 {
		df = F
		W = bK
		goto aX
	}
	dc = m.Env.PyErr_Occurred(m)
	a = m.M
	if dc == 0 {
		goto f
	}
	gp = m.G15
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	gr = Fn4694(m, dc, gq)
	a = m.M
	if gr != 0 {
		goto a9
	}
	ba = G
	bb = 1150
	goto h
Y:
	*(*int32)(unsafe.Add(a, uint32(bJ))) = db + 1
	aR = bJ
	goto Z
aW:
	if c8 <= F {
		goto f
	}
	bI = *(*int32)(unsafe.Add(a, uint32(v+F<<2+16)))
	da = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < da {
		aR = bI
		goto Z
	}
	bJ = bI
	db = da
	goto Y
a9:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
aY:
	di = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < di {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = di + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = U
	dj = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dj {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = dj + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = W
	gt = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bL = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if gt <= bL {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bL + 1
	gu = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(gu+bL<<2))) = n
	aS = 0
F:
	if aS == 0 {
		F = df
		G = W
		goto aU
	}
	goto a7
bc:
	bM = m.Env.PyList_Append(m, e, n)
	a = m.M
	dk = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dk {
		aS = bM
		goto F
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dl
	if dl != 0 {
		aS = bM
		goto F
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	aS = bM
	goto F
a4:
	aT = *(*int32)(unsafe.Add(a, uint32(H)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(H)+12))
	do = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < do {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = do + 1
bd:
	dp = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < dp {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = dp + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aT
	dq = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dq {
		goto ag
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dr
	if dr != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ag:
	ds = 2
	ag = aT
	bO = bN
	dt = b + 168
	goto a5
a6:
	g = m.Env.PyDict_New(m)
	a = m.M
	if g != 0 {
		goto bf
	}
	a7 = 1153
	a8 = 0
G:
	a9 = 0
	ac = a9
	as = a9
	at = a9
	ad = a7
	au = a9
	ae = a8
i:
	Fn4616(m, as)
	a = m.M
	Fn4616(m, au)
	a = m.M
	Fn4616(m, at)
	a = m.M
	eS = 0
	if g != 0 {
		cc = eS
		av = g
		cd = eS
		ce = ac
		cf = ad
		cg = ae
		ch = 0
		goto H
	}
	ax = X
	ay = ac
	az = ad
	aA = ae
	goto g
H:
	eT = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < eT {
		goto ah
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = eU
	if eU != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
ah:
	bj = cc
	bk = X
	bl = cd
	R = ce
	bm = cf
	S = cg
	bn = ch
	goto o
bf:
	gy = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[58])))
	o = Fn4654(m, gz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = o
	if o == 0 {
		a7 = 1155
		a8 = 0
		goto G
	}
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bP
	gA = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[59])))
	p = Fn4654(m, gB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = p
	dA = 1156
	if p == bP {
		a7 = dA
		a8 = bP
		goto G
	}
	gC = *(*int32)(unsafe.Add(a, uint32(p)+4))
	gD = m.G32
	if gC == gD {
		goto bg
	}
	I = p
	ai = 0
	aU = -2147483647
	aV = bC
I:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cr
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ai
	dF = 0
	aj = Fn4655(m, I, aV, aU, dF)
	a = m.M
	Fn4616(m, ai)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dG {
		goto ai
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dH
	if dH != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ai:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = J
	if aj == J {
		ac = J
		as = J
		at = J
		ad = dA
		au = J
		ae = J
		goto i
	}
	gE = *(*int32)(unsafe.Add(a, uint32(o)+4))
	gF = m.G32
	if gE == gF {
		goto bh
	}
	aW = -2147483646
	K = o
	al = 0
	aX = bC
J:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aj
	k = Fn4655(m, K, aX, aW, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = k
	Fn4616(m, al)
	a = m.M
	dM = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dM {
		goto aj
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dN
	if dN != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aj:
	dO = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dO {
		goto ak
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dP
	if dP != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ak:
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bU
	if k == bU {
		goto K
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	gG = m.G11
	if dQ == gG {
		goto bi
	}
	gH = m.G13
	if dQ != gH {
		goto bj
	}
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = k
	dR = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dR {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = dR + 1
bk:
	dS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dS
	bW = dS
bl:
	dU = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dU {
		goto al
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dV
	if dV != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
al:
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aY
	w = aY
	x = aY
	y = aY
bm:
	z = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if bW != 0 {
		goto bn
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(z)+4))
	gK = m.G11
	dW = *(*int32)(unsafe.Add(a, uint32(z)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if gJ != gK {
		goto bo
	}
	if dW <= aa {
		goto j
	}
	gL = *(*int32)(unsafe.Add(a, uint32(z)+12))
	bX = *(*int32)(unsafe.Add(a, uint32(gL+aa<<2)))
	dX = *(*int32)(unsafe.Add(a, uint32(bX)))
	if dX < 1073741824 {
		bZ = bX
		dZ = dX
		goto am
	}
	aZ = bX
	b0 = aa
an:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = b0 + 1
	c = aZ
bp:
	eh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g2 = m.G13
	if eh == g2 {
		goto bq
	}
	g3 = m.G11
	if eh != g3 {
		goto br
	}
	ei = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ei != 3 {
		an = ei
		goto ao
	}
	ej = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(ej)))
	ek = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < ek {
		b3 = ej
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = ek + 1
	g4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b3 = g4
bs:
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	el = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < el {
		em = b3
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = el + 1
	g5 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	em = g5
bt:
	b5 = *(*int32)(unsafe.Add(a, uint32(em)+8))
	en = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < en {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = en + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = b5
	ao = b2
	ap = b4
ap:
	eu = *(*int32)(unsafe.Add(a, uint32(c)))
	if eu <= 1073741823 {
		goto bv
	}
	L = ao
	N = ap
	ar = b + 200
k:
	eI = 0
	*(*int32)(unsafe.Add(a, uint32(ar))) = eI
	if w == eI {
		goto L
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eJ {
		goto L
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eK
	if eK != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
L:
	if y == 0 {
		goto M
	}
	eL = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eL {
		goto M
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eM
	if eM != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
M:
	eN = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if x == 0 {
		goto N
	}
	eO = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eO {
		goto N
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = eP
	if eP != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
N:
	b8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = b8
	hj = m.Env.PyDict_SetItem(m, g, L, N)
	a = m.M
	if hj == b8 {
		w = L
		x = eN
		y = N
		goto bm
	}
	ac = 0
	as = eN
	at = N
	ad = 1154
	au = L
	ae = b8
	goto i
bg:
	Y = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(p)+12))
	dB = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dB {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = dB + 1
bw:
	dC = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dC {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = dC + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = Y
	bQ = 2
	bR = b + 168
	dD = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dD {
		I = Y
		ai = ah
		aU = bQ
		aV = bR
		goto I
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dE
	if dE != 0 {
		I = Y
		ai = ah
		aU = bQ
		aV = bR
		goto I
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	I = Y
	ai = ah
	aU = bQ
	aV = bR
	goto I
bh:
	Z = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(o)+12))
	dI = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dI {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = dI + 1
by:
	dJ = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dJ {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = dJ + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = Z
	bS = 3
	bT = b + 168
	dK = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dK {
		aW = bS
		K = Z
		al = ak
		aX = bT
		goto J
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dL
	if dL != 0 {
		aW = bS
		K = Z
		al = ak
		aX = bT
		goto J
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	aW = bS
	K = Z
	al = ak
	aX = bT
	goto J
K:
	a7 = 1155
	a8 = bU
	goto G
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = -1
	bV = m.Env.PyObject_GetIter(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bV
	if bV == 0 {
		goto K
	}
	gI = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	dT = *(*int32)(unsafe.Add(a, uint32(gI)+112))
	if dT == 0 {
		goto K
	}
	bW = dT
	goto bl
l:
	ac = 0
	as = x
	at = y
	ad = 1155
	au = w
	ae = a6
	goto i
aq:
	a6 = 0
	goto l
O:
	ac = cb
	as = x
	at = y
	ad = 1155
	au = w
	ae = aq
	goto i
P:
	eQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eQ {
		goto ar
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eR
	if eR != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	hk = Fn4931(m)
	a = m.M
	if hk != 0 {
		cb = a5
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ca
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b9
	hl = m.G1
	hm = m.G34
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	ho = m.Env.PyErr_Format(m, hn, hl+56102, b+112)
	a = m.M
	cb = a5
	goto O
j:
	d1 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < d1 {
		goto as
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = d2
	if d2 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
as:
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = a0
	Fn4616(m, x)
	a = m.M
	Fn4616(m, w)
	a = m.M
	Fn4616(m, y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = a0
	gQ = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[57])))
	A = Fn4959(m, d, a0, gR, b+196, b+188)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = A
	if A != 0 {
		goto bA
	}
	e5 = X
	e6 = a0
	e7 = 1160
	e8 = g
	goto aF
bn:
	b1 = m.T0[bW].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = b1
	if b1 != 0 {
		c = b1
		goto bp
	}
	d0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d0 == 0 {
		goto j
	}
	gN = m.G15
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	gP = Fn4694(m, d0, gO)
	a = m.M
	if gP == 0 {
		goto aq
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto j
am:
	*(*int32)(unsafe.Add(a, uint32(bZ))) = dZ + 1
	gM = *(*int32)(unsafe.Add(a, uint32(b)+192))
	aZ = bZ
	b0 = gM
	goto an
bo:
	if dW <= aa {
		goto j
	}
	bY = *(*int32)(unsafe.Add(a, uint32(z+aa<<2+16)))
	dY = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < dY {
		aZ = bY
		b0 = aa
		goto an
	}
	bZ = bY
	dZ = dY
	goto am
bA:
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = a1
	gS = *(*int32)(unsafe.Add(a, uint32(b)+188))
	q = a1
	r = a1
Q:
	gT = *(*int32)(unsafe.Add(a, uint32(b)+196))
	gU = Fn4957(m, A, gT, b+192, b+204, b+200, gS)
	a = m.M
	switch gU + 1 {
	case 0:
		cc = q
		av = A
		cd = r
		ce = a1
		cf = 1160
		cg = 0
		ch = g
		goto H
	case 1:
		goto bB
	default:
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if r == 0 {
		goto R
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < d3 {
		goto R
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = d4
	if d4 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
R:
	d5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = d5
	i = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if q == d5 {
		goto S
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < d6 {
		goto S
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = d7
	if d7 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	gV = m.G5
	if i == gV {
		goto bC
	}
	gW = *(*int32)(unsafe.Add(a, uint32(i)+4))
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(gW)+87)))
	if gX&2 == 0 {
		q = i
		r = am
		goto Q
	}
	gY = m.G26
	if i == gY {
		goto bD
	}
	gZ = m.G14
	if i != gZ {
		goto bE
	}
bD:
	g0 = m.G26
	ed = base.B2i32(i == g0)
bF:
	if ed != 0 {
		q = i
		r = am
		goto Q
	}
bC:
	ee = 0
	g1 = m.Env.PyDict_SetItem(m, g, am, i)
	a = m.M
	if ee <= g1 {
		q = i
		r = am
		goto Q
	}
	ef = 1162
	eg = ee
bG:
	cc = i
	av = A
	cd = am
	ce = 0
	cf = ef
	cg = eg
	ch = g
	goto H
bB:
	ea = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ea {
		goto at
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eb
	if eb != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
at:
	ec = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ec {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ec + 1
bH:
	aB = q
	aC = X
	aD = r
	aE = g
	aF = g
	goto aG
bE:
	d8 = 0
	d9 = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if d8 <= d9 {
		ed = d9
		goto bF
	}
	ef = 1161
	eg = d8
	goto bG
au:
	m.Env.X_Py_Dealloc(m, eF)
	a = m.M
	L = eE
	N = eG
	ar = eH
	goto k
bv:
	eC = eu + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eC
	eD = b + 200
	if eC != 0 {
		L = ao
		N = ap
		ar = eD
		goto k
	}
	eE = ao
	eF = c
	eG = ap
	eH = eD
	goto au
br:
	f = m.Env.PyObject_GetIter(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = f
	if f == 0 {
		goto aq
	}
	ev = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ev {
		goto av
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ew
	if ew != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
av:
	ex = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ex
	hd = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(he)+112))
	aq = m.T0[a4].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if aq != 0 {
		goto bI
	}
	a5 = ex
	b9 = hd + 29282
	ca = 0
	goto P
bJ:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	er = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < er {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = er + 1
bK:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	es = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < es {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = es + 1
bL:
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = b7
	et = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < et {
		ao = a2
		ap = a3
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = et + 1
	ao = a2
	ap = a3
	goto ap
ao:
	if an < 4 {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 3
	g6 = m.G1
	g7 = m.G34
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	g9 = m.Env.PyErr_Format(m, g8, g6+107363, b+80)
	a = m.M
	a6 = 0
	goto l
bq:
	eo = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if eo == 3 {
		goto bJ
	}
	an = eo
	goto ao
bM:
	b6 = 0
	if an < b6 {
		a6 = b6
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = an
	ep = m.G1
	if an == 1 {
		goto bN
	}
	eq = 29282
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ep + eq
	ha = m.G34
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	hc = m.Env.PyErr_Format(m, hb, ep+56102, b+96)
	a = m.M
	a6 = b6
	goto l
bN:
	eq = 107899
	goto bO
bI:
	hf = m.G1
	ab = m.T0[a4].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if ab == 0 {
		a5 = 0
		b9 = hf + 107899
		ca = 1
		goto P
	}
	ey = m.T0[a4].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ey
	hg = m.G1
	if ey == 0 {
		a5 = ab
		b9 = hg + 29282
		ca = 2
		goto P
	}
	hh = m.T0[a4].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	hi = Fn4934(m, hh, 3)
	a = m.M
	if hi < 0 {
		cb = ab
		goto O
	}
	ez = *(*int32)(unsafe.Add(a, uint32(f)))
	if !(ez <= 1073741823) {
		L = aq
		N = ab
		ar = b + 184
		goto k
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eA
	eB = b + 184
	if eA == 0 {
		eE = aq
		eF = f
		eG = ab
		eH = eB
		goto au
	}
	L = aq
	N = ab
	ar = eB
	goto k
}
func Fn6809(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	hG = *(*int64)(unsafe.Add(a, uint32(fE)+uint32(_consts[60])))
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
	*(*int32)(unsafe.Add(a, uint32(c))) = bt + 43205
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bt + 3522
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bt + 107899
	fM = m.G16
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	fO = m.Env.PyErr_Format(m, fN, bt+107279, c)
	a = m.M
c:
	fC = m.G1
	Fn6255(m, fC+43180, 1362, fC+2714)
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
	Fn6255(m, fv+43180, bP, fv+2714)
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
	Fn6255(m, eU+43180, ag, eU+2714)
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
	dy = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[64])))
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
	gs = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[61])))
	b6 = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[65])))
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
	dr = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[66])))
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
	gk = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[61])))
	b3 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[63])))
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
	de = Fn6235(m, aX, db, dc, dd)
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
	Fn6255(m, c2+43180, 1363, c2+2714)
	a = m.M
	aj = 0
	goto d
F:
	ck = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[61])))
	bV = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[63])))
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
	N = Fn6235(m, aS, cs, ct, cu)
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
	fZ = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[61])))
	bY = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[67])))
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
	cF = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[68])))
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
	cj = Fn6258(m, bU)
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
	fK = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[61])))
	bU = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[62])))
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
	fG = Fn6687(m, l3, l1+l2<<2, c+64, bT, c+60, l2, bR, fF+43205, bT)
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
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = br + 43205
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = br + 3522
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = br + 107899
	fH = m.G16
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	fJ = m.Env.PyErr_Format(m, fI, br+107279, c+32)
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
	cn = Fn6258(m, bV)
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
	cE = Fn6258(m, bY)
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
	i = Fn6235(m, aU, cO, cP, b1)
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
	cU = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[69])))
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
	gf = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[61])))
	b2 = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[62])))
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
	c1 = Fn6258(m, b2)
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
	c6 = Fn6258(m, b3)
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
	dq = Fn6258(m, b6)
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
	dA = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[70])))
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
	dC = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[71])))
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
	dE = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[72])))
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
	dG = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[73])))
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
	dI = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[74])))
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
	dK = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[75])))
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
	dM = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[76])))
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
	dO = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[77])))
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
	dQ = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[78])))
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
	dS = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[79])))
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
	dU = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[80])))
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
	dW = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[81])))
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
	dY = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[82])))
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
	d0 = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[83])))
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
	d3 = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[84])))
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
	ap = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[85])))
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
func Fn8479(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var S, eV, b, e, eW, eX, bm, eY, eZ, e0, bn, e1, aJ, e2, T, bo int32
	var bp, e3, e4, e5, bq, br, l, bs, bt, J, bu, bv, e6, e7, bw, bx int32
	var by, bz, e8, aK, e9, U, bA, bB, fa, fb, fc, bC, fd, fe, ff, fg int32
	var fh, i, fi, bD, fj, bE, fk, fl, n, an, bF, fm, fn, aL, aM, bG int32
	var bH, bI, bJ, K, V, bK, bL, aN, bM, bN, bO, bP, bQ, fo, L, fp int32
	var bR, fq, bS, fr, fs, W, ft, fu, fv, fw, bT, X, fx, fy, fz, fA int32
	var bU, bV, fB, aO, fC, Y, bW, bX, fD, fE, fF, bY, aP, bZ, z, fG int32
	var fH, fI, b0, b1, b2, fJ, aQ, fK, Z, b3, b4, fL, fM, fN, b5, j int32
	var fO, fP, b6, fQ, fR, fS, b7, fT, fU, aR, aS, b8, b9, ca, cb, N int32
	var aa, cc, cd, fV, fW, fX, ce, ab, cf, cg, ch, ci, aT, cj, ck, cl int32
	var aU, fY, ao, cm, cn, f, co, fZ, f0, cp, cq, ap, cr, f1, cs, aV int32
	var ct, cu, ac, f2, f3, f4, f5, aW, cv, cw, f6, f7, f8, aq, cx, aX int32
	var cy, cz, aY, cA, ad, ae, cB, cC, g, cD, cE, f9, aZ, v, af, cF int32
	var ga, gb, cG, cH, cI, cJ, cK, ag, ah, cL, gc, a0, gd, ai, cM, cN int32
	var ge, gf, gg, cO, A, gh, gi, cP, cQ, B, gj, cR, cS, gk, gl, ar int32
	var cT, cU, cV, cW, O, cX, cY, gm, gn, k, cZ, c0, gp, gq, gr, gs int32
	var c1, c2, c3, c4, gt, c5, P, c6, c7, gu, gv, w, c8, c9, da, db int32
	var dc, gw, a1, dd, gx, gy, de, gz, gA, gB, x, gC, df, a2, gD, dg int32
	var gE, gF, dh, di, dj, gG, gH, o, a3, dk, gI, gJ, dl, gK, gL, gM int32
	var Q, gN, gO, a4, a5, dm, dn, do, dp, dq, aj, a6, dr, C, ds, dt int32
	var du, dv, gP, dw, a7, gQ, dx, gR, gS, dy, dz, dA, a8, dB, gT, dC int32
	var dD, gU, gV, y, gW, gX, a9, ba, dE, dF, dG, dH, ak, bb, dI, dJ int32
	var gY, gZ, g0, dK, dL, dM, dN, dO, dP, bc, g1, dQ, dR, g2, g3, g4 int32
	var as, dS, dT, dU, at, au, av, D, E, F, G, h, aw, dV, dW, dX int32
	var dY, dZ, d0, d1, d2, d3, p, bd, g5, d4, d5, be, d6, al, d7, bf int32
	var d8, q, r, bg, d9, g6, bh, g7, am, ea, eb, g8, g9, ha, ec, H int32
	var hb, hc, ed, ee, I, hd, ef, bi, he, hf, ax, eg, eh, ei, ej, ek int32
	var ay, el, em, en, eo, ep, eq, R, az, aA, hg, hh, aB, er, es, et int32
	var eu, aC, ev, ew, ex, ey, ez, eA, aD, eB, eC, eD, eE, eF, eG, aE int32
	var eH, eI, eJ, aF, eK, eL, eM, aG, eN, eO, bj, bk, bl, s, t, u int32
	var eP, eQ, aH, aI, eR, eS, c, d, hi, eT, hj, eU int32
	_, _, _, _, _, _ = fh, fS, f5, f8, g4, hh
	S = 0
	eV = m.G0
	b = eV - 112
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = S
	eW = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch eW {
	case 0:
		goto aD
	case 1:
		goto aE
	default:
		eU = S
	}
aF:
	m.G0 = b + 112
	return eU
H:
	hj = *(*int32)(unsafe.Add(a, uint32(b)+108))
	eU = hj
	goto aF
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn8178(m, l0)
	a = m.M
	goto H
a:
	hi = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if hi == 0 {
		goto c
	}
	Fn8430(m, 0)
	a = m.M
	eT = m.G1
	Fn8167(m, eT+58140, d, eT+1010)
	a = m.M
	goto c
I:
	eR = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eR {
		c = l1
		d = aI
		goto a
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = eS
	if eS != 0 {
		c = l1
		d = aI
		goto a
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	c = l1
	d = aI
	goto a
b:
	eP = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eP {
		c = s
		d = u
		goto a
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eQ
	if eQ != 0 {
		c = s
		d = u
		goto a
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	c = s
	d = u
	goto a
J:
	if bk == 0 {
		c = bj
		d = bl
		goto a
	}
	s = bj
	t = bk
	u = bl
	goto b
d:
	h = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aw
	if D == aw {
		goto j
	}
	dV = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dV {
		goto j
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dW
	if dW != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
j:
	if E == 0 {
		goto k
	}
	dX = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dX {
		goto k
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dY
	if dY != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
k:
	if G == 0 {
		goto l
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dZ {
		goto l
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = d0
	if d0 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
l:
	if F == 0 {
		goto m
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < d1 {
		goto m
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = d2
	if d2 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
m:
	d3 = *(*int32)(unsafe.Add(a, uint32(h)+92))
	p = *(*int32)(unsafe.Add(a, uint32(d3)))
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(d3))) = bd
	if p == bd {
		goto aG
	}
	g5 = m.G5
	if p != g5 {
		goto aH
	}
aG:
	if p == 0 {
		goto n
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < d4 {
		goto n
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = d5
	if d5 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
n:
	d8 = 0
	q = d8
	r = d8
	bg = bd
aI:
	Fn8415(m, h, b+104, b+100, b+96)
	a = m.M
	d9 = m.G1
	g6 = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[86])))
	bh = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[91])))
	g7 = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	am = m.Env.X_PyDict_GetItem_KnownHash(m, g6, bh, g7)
	a = m.M
	if am == 0 {
		goto aJ
	}
	ea = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < ea {
		H = am
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = ea + 1
	H = am
K:
	hb = *(*int32)(unsafe.Add(a, uint32(e)+16))
	hc = m.Env.PyObject_DelItem(m, H, hb)
	a = m.M
	if hc < 0 {
		ex = H
		goto L
	}
	ed = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ed {
		goto M
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ee
	if ee != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
M:
	I = *(*int32)(unsafe.Add(a, uint32(e)+56))
	hd = m.G5
	if I == hd {
		goto e
	}
	ef = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ef {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ef + 1
aK:
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bi
	he = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = I
	ax = m.Env.PyObject_VectorcallMethod(m, hf, b+80, int32(-2147483647), bi)
	a = m.M
	eg = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eg {
		goto N
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eh
	if eh != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
N:
	if ax != 0 {
		goto aL
	}
	ey = bi
	ez = 352
aM:
	eA = *(*int32)(unsafe.Add(a, uint32(h)+92))
	aD = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = bg
	if aD == 0 {
		goto o
	}
	eB = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eB {
		goto o
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = eC
	if eC != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
o:
	if r == 0 {
		goto p
	}
	eD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eD {
		goto p
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eE
	if eE != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
p:
	if q == 0 {
		goto q
	}
	eF = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eF {
		goto q
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eG
	if eG != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
q:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aE == 0 {
		goto r
	}
	eH = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < eH {
		goto r
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = eI
	if eI != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
r:
	eJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eJ
	aF = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aF == eJ {
		goto s
	}
	eK = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < eK {
		goto s
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = eL
	if eL != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
s:
	eM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = eM
	aG = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aG == eM {
		goto t
	}
	eN = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < eN {
		goto t
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = eO
	if eO != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	bj = h
	bk = ey
	bl = ez
	goto J
f:
	D = 0
	E = at
	F = au
	G = av
	goto d
O:
	dU = 0
	at = dU
	au = dT
	av = dU
	goto f
u:
	dT = 0
	goto O
v:
	co = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fZ = m.G13
	if co == fZ {
		goto aN
	}
	f0 = m.G11
	if co != f0 {
		goto aO
	}
	cp = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if cp != 2 {
		ac = cp
		goto P
	}
	cq = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(cq)))
	cr = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cr {
		cs = cq
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = cr + 1
	f1 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cs = f1
aP:
	aV = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(aV)))
	if ct <= 1073741823 {
		cz = ap
		aY = aV
		cA = ct
		goto Q
	}
	ad = ap
	ae = aV
R:
	cB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cB {
		ag = ad
		ah = ae
		goto g
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cC
	if cC == 0 {
		cI = f
		cJ = ad
		cK = ae
		goto S
	}
	ag = ad
	ah = ae
g:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ah
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = ag
	cL = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[86])))
	a0 = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[91])))
	gd = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	ai = m.Env.X_PyDict_GetItem_KnownHash(m, gc, a0, gd)
	a = m.M
	if ai == 0 {
		goto aQ
	}
	cM = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cM {
		A = ai
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = cM + 1
	A = ai
T:
	gh = *(*int32)(unsafe.Add(a, uint32(e)+16))
	gi = m.Env.PyObject_DelItem(m, A, gh)
	a = m.M
	if 0 <= gi {
		goto aR
	}
	s = l1
	t = A
	u = 350
	goto b
w:
	bs = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+112))
	if bt == 0 {
		goto aS
	}
	J = m.T0[bt].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if J != 0 {
		goto aT
	}
	Fn8471(m)
	a = m.M
	s = l1
	t = l
	u = 324
	goto b
aE:
	if l2 == 0 {
		goto u
	}
	br = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < br {
		f = l2
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = br + 1
	f = l2
	goto v
aD:
	eX = m.G5
	if l2 == eX {
		goto aU
	}
	bm = 323
	if l2 == 0 {
		c = l1
		d = bm
		goto a
	}
	eY = m.G1
	eZ = m.G16
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	m.Env.PyErr_SetString(m, e0, eY+68829)
	a = m.M
	c = l1
	d = bm
	goto a
aU:
	bn = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[86])))
	aJ = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[87])))
	e2 = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	T = m.Env.X_PyDict_GetItem_KnownHash(m, e1, aJ, e2)
	a = m.M
	if T == 0 {
		goto aV
	}
	bo = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bo {
		l = T
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bo + 1
	l = T
	goto w
aV:
	bp = m.Env.PyErr_Occurred(m)
	a = m.M
	if bp == 0 {
		goto U
	}
	e3 = m.G20
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	e5 = m.Env.PyErr_GivenExceptionMatches(m, bp, e4)
	a = m.M
	if e5 != 0 {
		goto aW
	}
	c = l1
	d = 324
	goto a
U:
	bq = Fn8170(m, aJ)
	a = m.M
	if bq != 0 {
		l = bq
		goto w
	}
	c = l1
	d = 324
	goto a
aW:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto U
x:
	fi = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[90])))
	fj = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(fj)+72))
	if bE == 0 {
		goto aX
	}
	fk = m.T0[bE].(func(*base.Module, int32, int32) int32)(m, i, bD)
	a = m.M
	n = fk
aY:
	an = *(*int32)(unsafe.Add(a, uint32(i)))
	if n == 0 {
		goto aZ
	}
	if 1073741823 < an {
		goto V
	}
	bF = an + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bF
	if bF != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
V:
	fm = *(*int32)(unsafe.Add(a, uint32(n)+4))
	fn = m.G32
	if fm == fn {
		goto a0
	}
	K = 0
	V = n
	bK = b + 84
	bL = -2147483648
a1:
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = K
	bM = Fn8160(m, V, bK, bL, aN)
	a = m.M
	if K == aN {
		goto y
	}
	bN = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bN {
		goto y
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bO
	if bO != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
y:
	bP = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bP {
		goto W
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bQ
	if bQ != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
W:
	if bM != 0 {
		goto a2
	}
	c = l1
	d = 325
	goto a
aS:
	fd = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = fd
	fe = m.G1
	ff = m.G16
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	fh = m.Env.PyErr_Format(m, fg, fe+38654, b)
	a = m.M
	s = l1
	t = l
	u = 324
	goto b
aT:
	bu = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bu {
		goto X
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bv
	if bv != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
X:
	e6 = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[88])))
	bw = Fn8472(m, J, e7)
	a = m.M
	if bw == 0 {
		aH = J
		aI = 324
		goto I
	}
	bx = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bx {
		goto Y
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = by
	if by != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = bw
	bz = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[86])))
	aK = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[89])))
	e9 = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, e8, aK, e9)
	a = m.M
	if U == 0 {
		goto a3
	}
	bA = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bA {
		i = U
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bA + 1
	i = U
	goto x
a3:
	bB = m.Env.PyErr_Occurred(m)
	a = m.M
	if bB == 0 {
		goto Z
	}
	fa = m.G20
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	fc = m.Env.PyErr_GivenExceptionMatches(m, bB, fb)
	a = m.M
	if fc != 0 {
		goto a4
	}
	c = l1
	d = 325
	goto a
Z:
	bC = Fn8170(m, aK)
	a = m.M
	if bC != 0 {
		i = bC
		goto x
	}
	c = l1
	d = 325
	goto a
a4:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Z
aX:
	fl = m.Env.PyObject_GetAttr(m, i, bD)
	a = m.M
	n = fl
	goto aY
z:
	fG = *(*int32)(unsafe.Add(a, uint32(e)+16))
	fH = *(*int32)(unsafe.Add(a, uint32(e)+52))
	fI = m.Env.PyObject_SetItem(m, z, fG, fH)
	a = m.M
	if 0 <= fI {
		goto a5
	}
	s = l1
	t = z
	u = 346
	goto b
aZ:
	aP = 325
	if 1073741823 < an {
		c = l1
		d = aP
		goto a
	}
	bZ = an + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bZ
	if bZ != 0 {
		c = l1
		d = aP
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	c = l1
	d = aP
	goto a
a0:
	aL = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bG = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bG {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bG + 1
a6:
	bH = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bH {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bH + 1
a7:
	bI = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bI {
		goto aa
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bJ
	if bJ != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aa:
	K = aM
	V = aL
	bK = b + 80
	bL = 1
	goto a1
a2:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = bM
	fo = m.G5
	L = *(*int32)(unsafe.Add(a, uint32(fo)))
	if L < 1073741824 {
		goto a8
	}
	fp = m.G5
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = fp
a9:
	fq = m.G5
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = fq
ab:
	fs = m.G5
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = fs
	W = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[93])))
	fu = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[94])))
	fv = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[86])))
	fw = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[95])))
	bT = Fn8161(m, W+849364, 8, ft, e, fu, fv, fw)
	a = m.M
	if bT != 0 {
		goto ba
	}
	c = l1
	d = 328
	goto a
bb:
	bS = m.G5
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = bS
	*(*int32)(unsafe.Add(a, uint32(bS))) = L + 2
	if 1073741821 < L {
		goto ab
	}
	fr = m.G5
	*(*int32)(unsafe.Add(a, uint32(fr))) = L + 3
	goto ab
a8:
	bR = m.G5
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = bR
	*(*int32)(unsafe.Add(a, uint32(bR))) = L + 1
	if L != 1073741823 {
		goto bb
	}
	goto a9
ba:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = bT
	X = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[96])))
	fy = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[94])))
	fz = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[86])))
	fA = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[97])))
	bU = Fn8161(m, X+849380, 0, fx, e, fy, fz, fA)
	a = m.M
	if bU == 0 {
		c = l1
		d = 342
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = bU
	bV = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[86])))
	aO = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[91])))
	fC = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, fB, aO, fC)
	a = m.M
	if Y == 0 {
		goto bc
	}
	bW = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bW {
		z = Y
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bW + 1
	z = Y
	goto z
bc:
	bX = m.Env.PyErr_Occurred(m)
	a = m.M
	if bX == 0 {
		goto ac
	}
	fD = m.G20
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	fF = m.Env.PyErr_GivenExceptionMatches(m, bX, fE)
	a = m.M
	if fF != 0 {
		goto bd
	}
	c = l1
	d = 346
	goto a
ac:
	bY = Fn8170(m, aO)
	a = m.M
	if bY != 0 {
		z = bY
		goto z
	}
	c = l1
	d = 346
	goto a
bd:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ac
a5:
	b0 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < b0 {
		goto ad
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = b1
	if b1 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ad:
	b2 = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[86])))
	aQ = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[98])))
	fK = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, fJ, aQ, fK)
	a = m.M
	if Z == 0 {
		goto be
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < b3 {
		j = Z
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = b3 + 1
	j = Z
ae:
	fO = *(*int32)(unsafe.Add(a, uint32(e)+8))
	fP = *(*int32)(unsafe.Add(a, uint32(fO)+8))
	if fP != 0 {
		goto bf
	}
	b6 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b6 + 50891
	fQ = m.G17
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	fS = m.Env.PyErr_Format(m, fR, b6+68239, b+16)
	a = m.M
	b7 = 0
	at = j
	au = b7
	av = b7
	goto f
be:
	b4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b4 == 0 {
		goto bg
	}
	fL = m.G20
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	fN = m.Env.PyErr_GivenExceptionMatches(m, b4, fM)
	a = m.M
	if fN == 0 {
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bg:
	b5 = Fn8170(m, aQ)
	a = m.M
	if b5 == 0 {
		goto u
	}
	j = b5
	goto ae
bf:
	fT = *(*int32)(unsafe.Add(a, uint32(j)+4))
	fU = m.G32
	if fT == fU {
		goto bh
	}
	N = 0
	aa = j
	cc = b + 84
	cd = -2147483646
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = N
	fV = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fV
	fW = *(*int32)(unsafe.Add(a, uint32(e)+8))
	fX = *(*int32)(unsafe.Add(a, uint32(fW)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fX
	ce = 0
	ab = Fn8160(m, aa, cc, cd, ce)
	a = m.M
	if N == ce {
		goto A
	}
	cf = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cf {
		goto A
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cg
	if cg != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
A:
	ch = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ch {
		goto af
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ci
	if ci != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
af:
	aT = 0
	if ab == aT {
		dT = aT
		goto O
	}
	cj = Fn8429(m, l0, ab, b+108)
	a = m.M
	ck = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ck {
		goto ag
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cl
	if cl != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ag:
	if cj == 1 {
		goto bj
	}
	aU = 0
	if cj != 0 {
		D = aU
		E = aU
		F = aT
		G = aU
		goto d
	}
	fY = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	f = fY
	goto v
bh:
	aR = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(j)+12))
	b8 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < b8 {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = b8 + 1
bk:
	b9 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < b9 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = b9 + 1
bl:
	ca = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ca {
		goto ah
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cb
	if cb != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ah:
	N = aS
	aa = aR
	cc = b + 80
	cd = 3
	goto bi
bj:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ao == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	cm = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cm {
		goto B
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cn
	if cn != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto H
h:
	dS = 0
	D = f
	E = dS
	F = as
	G = dS
	goto d
ai:
	dO = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dO {
		goto aj
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dP
	if dP != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aj:
	bc = 0
	g1 = Fn8439(m)
	a = m.M
	if g1 == bc {
		goto bm
	}
	at = v
	au = bc
	av = 0
	goto f
S:
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
	ag = cJ
	ah = cK
	goto g
aO:
	g = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if g != 0 {
		goto bn
	}
	as = 0
	goto h
Q:
	*(*int32)(unsafe.Add(a, uint32(aY))) = cA + 1
	ad = cz
	ae = aY
	goto R
bo:
	aq = *(*int32)(unsafe.Add(a, uint32(f)+16))
	cx = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cx {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = cx + 1
bp:
	aX = *(*int32)(unsafe.Add(a, uint32(f)+20))
	cy = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741824 <= cy {
		ad = aq
		ae = aX
		goto R
	}
	cz = aq
	aY = aX
	cA = cy
	goto Q
P:
	if ac < 3 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	f2 = m.G1
	f3 = m.G34
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	f5 = m.Env.PyErr_Format(m, f4, f2+107363, b+32)
	a = m.M
	as = 0
	goto h
aN:
	cu = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if cu == 2 {
		goto bo
	}
	ac = cu
	goto P
bq:
	aW = 0
	if ac < aW {
		as = aW
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ac
	cv = m.G1
	if ac == 1 {
		goto br
	}
	cw = 29282
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cv + cw
	f6 = m.G34
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	f8 = m.Env.PyErr_Format(m, f7, cv+56102, b+48)
	a = m.M
	as = aW
	goto h
br:
	cw = 107899
	goto bs
bn:
	cD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cD {
		goto ak
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cE
	if cE != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ak:
	f9 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(f9)+112))
	v = m.T0[aZ].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if v == 0 {
		dN = 0
		goto ai
	}
	af = m.T0[aZ].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if af == 0 {
		dN = 1
		goto ai
	}
	cF = 0
	ga = m.T0[aZ].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	gb = Fn8436(m, ga, 2)
	a = m.M
	if gb < cF {
		D = cF
		E = v
		F = af
		G = g
		goto d
	}
	cG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cG {
		ag = v
		ah = af
		goto g
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cH
	if cH != 0 {
		ag = v
		ah = af
		goto g
	}
	cI = g
	cJ = v
	cK = af
	goto S
aQ:
	cN = m.Env.PyErr_Occurred(m)
	a = m.M
	if cN == 0 {
		goto al
	}
	ge = m.G20
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	gg = m.Env.PyErr_GivenExceptionMatches(m, cN, gf)
	a = m.M
	if gg != 0 {
		goto bt
	}
	c = l1
	d = 350
	goto a
al:
	cO = Fn8170(m, a0)
	a = m.M
	if cO != 0 {
		A = cO
		goto T
	}
	c = l1
	d = 350
	goto a
bt:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto al
aR:
	cP = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cP {
		goto am
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cQ
	if cQ != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
am:
	B = *(*int32)(unsafe.Add(a, uint32(e)+56))
	gj = m.G5
	if B == gj {
		goto i
	}
	cR = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cR {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = cR + 1
bu:
	cS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cS
	gk = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = B
	ar = m.Env.PyObject_VectorcallMethod(m, gl, b+80, int32(-2147483647), cS)
	a = m.M
	cT = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cT {
		goto an
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cU
	if cU != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
an:
	if ar != 0 {
		goto bv
	}
	c = l1
	d = 352
	goto a
i:
	O = *(*int32)(unsafe.Add(a, uint32(e)+36))
	cX = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cX {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = cX + 1
bw:
	cY = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gm
	gn = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = O
	k = m.Env.PyObject_VectorcallMethod(m, gn, b+80, int32(-2147483646), int32(0))
	a = m.M
	cZ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cZ {
		goto ao
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = c0
	if c0 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ao:
	if k != 0 {
		goto bx
	}
	c = l1
	d = 353
	goto a
bv:
	cV = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cV {
		goto i
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = cW
	if cW != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	goto i
bx:
	gp = m.G26
	if k == gp {
		goto ap
	}
	gq = m.G14
	if k == gq {
		goto ap
	}
	gr = m.G5
	if k != gr {
		goto by
	}
ap:
	gs = m.G26
	c2 = base.B2i32(k == gs)
bz:
	c3 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < c3 {
		goto aq
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = c4
	if c4 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aq:
	if c2 == 0 {
		goto bA
	}
	gt = *(*int32)(unsafe.Add(a, uint32(e)+28))
	c5 = 0
	Fn8201(m, gt, c5, c5)
	a = m.M
	c = l1
	d = 354
	goto a
by:
	c1 = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if 0 <= c1 {
		c2 = c1
		goto bz
	}
	bj = l1
	bk = k
	bl = 353
	goto J
bA:
	P = *(*int32)(unsafe.Add(a, uint32(e)+36))
	c6 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < c6 {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = c6 + 1
bB:
	c7 = m.G1
	gu = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gu
	gv = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = P
	w = m.Env.PyObject_VectorcallMethod(m, gv, b+80, int32(-2147483646), int32(0))
	a = m.M
	c8 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < c8 {
		goto ar
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = c9
	if c9 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ar:
	if w == 0 {
		c = l1
		d = 355
		goto a
	}
	da = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < da {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = da + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = w
	db = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < db {
		goto as
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dc
	if dc != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
as:
	gw = m.G5
	if w == gw {
		goto bD
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	dd = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	gx = m.G9
	gy = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[102])))
	if dd == gx {
		goto bE
	}
	gz = m.G10
	if dd != gz {
		goto bF
	}
bE:
	gA = Fn8438(m, a1, de)
	a = m.M
	x = gA
bG:
	if x != 0 {
		goto bH
	}
	c = l1
	d = 356
	goto a
bD:
	dD = 359
	gU = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[103])))
	y = Fn8159(m, gV)
	a = m.M
	if y == 0 {
		c = l1
		d = dD
		goto a
	}
	gW = *(*int32)(unsafe.Add(a, uint32(y)+4))
	gX = m.G32
	if gW == gX {
		goto bI
	}
	ak = y
	bb = 0
	dI = b + 80 | 4
	dJ = -2147483645
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bb
	gY = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gY
	gZ = *(*int32)(unsafe.Add(a, uint32(e)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = gZ
	g0 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = g0
	dK = Fn8160(m, ak, dI, dJ, 0)
	a = m.M
	Fn8127(m, bb)
	a = m.M
	dL = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dL {
		goto at
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dM
	if dM != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
at:
	if dK == 0 {
		c = l1
		d = dD
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dK
	Fn8127(m, 0)
	a = m.M
	goto c
bF:
	gB = m.Env.PyObject_GetItem(m, a1, de)
	a = m.M
	x = gB
	goto bG
bH:
	gC = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[104])))
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+44))
	gD = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(gD)+76))
	if dg == 0 {
		goto bK
	}
	gE = m.T0[dg].(func(*base.Module, int32, int32, int32) int32)(m, a2, df, x)
	a = m.M
	dh = gE
bL:
	if 0 <= dh {
		goto bM
	}
	s = l1
	t = x
	u = 356
	goto b
bK:
	gF = m.Env.PyObject_SetAttr(m, a2, df, x)
	a = m.M
	dh = gF
	goto bL
bM:
	di = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < di {
		goto au
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dj
	if dj != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
au:
	gG = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[105])))
	o = Fn8159(m, gH)
	a = m.M
	if o == 0 {
		c = l1
		d = 357
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	dk = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	gI = m.G9
	gJ = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[106])))
	if dk == gI {
		goto bN
	}
	gK = m.G10
	if dk != gK {
		goto bO
	}
bN:
	gL = Fn8438(m, a3, dl)
	a = m.M
	Q = gL
bP:
	if Q != 0 {
		goto bQ
	}
	aH = o
	aI = 357
	goto I
bO:
	gM = m.Env.PyObject_GetItem(m, a3, dl)
	a = m.M
	Q = gM
	goto bP
bQ:
	gN = *(*int32)(unsafe.Add(a, uint32(o)+4))
	gO = m.G32
	if gN == gO {
		goto bR
	}
	dq = b + 84
	aj = o
	a6 = 0
	dr = -2147483647
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Q
	C = Fn8160(m, aj, dq, dr, 0)
	a = m.M
	Fn8127(m, a6)
	a = m.M
	ds = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ds {
		goto av
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dt
	if dt != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
av:
	du = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < du {
		goto aw
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dv
	if dv != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aw:
	if C != 0 {
		goto bT
	}
	c = l1
	d = 357
	goto a
bR:
	a4 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	dm = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < dm {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = dm + 1
bU:
	dn = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < dn {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = dn + 1
bV:
	do = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < do {
		goto ax
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dp
	if dp != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ax:
	dq = b + 80
	aj = a4
	a6 = a5
	dr = 2
	goto bS
bT:
	gP = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[107])))
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+44))
	gQ = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	dx = *(*int32)(unsafe.Add(a, uint32(gQ)+76))
	if dx == 0 {
		goto bW
	}
	gR = m.T0[dx].(func(*base.Module, int32, int32, int32) int32)(m, a7, dw, C)
	a = m.M
	dy = gR
bX:
	if 0 <= dy {
		goto bY
	}
	s = l1
	t = C
	u = 357
	goto b
bW:
	gS = m.Env.PyObject_SetAttr(m, a7, dw, C)
	a = m.M
	dy = gS
	goto bX
bY:
	dz = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dz {
		goto ay
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dA
	if dA != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ay:
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+44))
	dB = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < dB {
		dC = a8
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = dB + 1
	gT = *(*int32)(unsafe.Add(a, uint32(e)+44))
	dC = gT
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dC
	Fn8127(m, 0)
	a = m.M
	goto c
bI:
	a9 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(y)+12))
	dE = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < dE {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = dE + 1
b0:
	dF = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < dF {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = dF + 1
b1:
	dG = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dG {
		goto az
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dH
	if dH != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
az:
	ak = a9
	bb = ba
	dI = b + 80
	dJ = 4
	goto bJ
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dN
	dQ = m.G1
	if v != 0 {
		goto b2
	}
	dR = 29282
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dQ + dR
	g2 = m.G34
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	g4 = m.Env.PyErr_Format(m, g3, dQ+56102, b+64)
	a = m.M
	at = v
	au = bc
	av = 0
	goto f
b2:
	dR = 107899
	goto b3
aH:
	be = *(*int32)(unsafe.Add(a, uint32(p)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < d6 {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = d6 + 1
b4:
	al = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if al != 0 {
		goto b5
	}
	bf = 0
aA:
	q = bf
	r = be
	bg = p
	goto aI
b5:
	d7 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < d7 {
		bf = al
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = d7 + 1
	bf = al
	goto aA
L:
	ey = ex
	ez = 350
	goto aM
aB:
	ex = 0
	goto L
aJ:
	eb = m.Env.PyErr_Occurred(m)
	a = m.M
	if eb == 0 {
		goto b6
	}
	g8 = m.G20
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	ha = m.Env.PyErr_GivenExceptionMatches(m, eb, g9)
	a = m.M
	if ha == 0 {
		goto aB
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b6:
	ec = Fn8170(m, bh)
	a = m.M
	if ec == 0 {
		goto aB
	}
	H = ec
	goto K
e:
	ek = *(*int32)(unsafe.Add(a, uint32(h)+92))
	ay = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = bg
	if ay == 0 {
		goto C
	}
	el = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < el {
		goto C
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = em
	if em != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
C:
	if r == 0 {
		goto D
	}
	en = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < en {
		goto D
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eo
	if eo != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
D:
	if q == 0 {
		goto E
	}
	ep = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ep {
		goto E
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eq
	if eq != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
E:
	R = *(*int32)(unsafe.Add(a, uint32(b)+96))
	az = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aA == 0 {
		goto aC
	}
	hg = *(*int32)(unsafe.Add(a, uint32(aA)+20))
	if hg == R {
		goto aC
	}
	hh = m.Env.PyException_SetTraceback(m, aA, R)
	a = m.M
aC:
	aB = *(*int32)(unsafe.Add(a, uint32(h)+88))
	*(*int32)(unsafe.Add(a, uint32(h)+88)) = aA
	if aB == 0 {
		goto F
	}
	er = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < er {
		goto F
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = es
	if es != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
F:
	if az == 0 {
		goto G
	}
	et = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < et {
		goto G
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = eu
	if eu != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
G:
	aC = 348
	if R == 0 {
		c = h
		d = aC
		goto a
	}
	ev = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ev {
		c = h
		d = aC
		goto a
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ew
	if ew != 0 {
		c = h
		d = aC
		goto a
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	c = h
	d = aC
	goto a
aL:
	ei = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ei {
		goto e
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = ej
	if ej != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	goto e
}
func Fn8527(m *base.Module, l0 int32) int32 {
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
	a3 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[108])))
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
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[108]))) = l0
	al = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[109]))) = al
	aC = 0
	if al != 0 {
		goto aa
	}
	b = aC
	c = 1
a:
	ho = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[108])))
	if d0 == 0 {
		goto ab
	}
	hp = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[109])))
	if b^1|base.B2i32(hq == 0) != 0 {
		aB = d0
		goto ac
	}
	a1 = m.G1
	Fn8538(m, a1+58284, c, a1+2696)
	a = m.M
	d1 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[108])))
	if d1 == 0 {
		goto e
	}
	aB = d1
ac:
	hr = m.G1
	*(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[108]))) = 0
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
	hx = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[108])))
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
	m.Env.PyErr_SetString(m, d9, d7+105444)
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
	a8 = m.Env.PyImport_AddModuleRef(m, a7+21141)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[110]))) = a8
	if a8 == 0 {
		b = aC
		c = 1
		goto a
	}
	a9 = m.G1
	ba = m.Env.PyImport_AddModuleRef(m, a9+69297)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[111]))) = ba
	if ba == 0 {
		b = aC
		c = 1
		goto a
	}
	bb = 0
	aD = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[108])))
	eb = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[110])))
	ec = m.Env.PyObject_SetAttrString(m, ea, aD+89047, eb)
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
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aF + 58289
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = aF + 58501
	bd = e + 48
	ee = m.Env.PyOS_snprintf(m, bd, int32(200), aF+80033, e+bc)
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
	*(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[112]))) = bg
	if bg == 0 {
		b = bf
		c = 1
		goto a
	}
	bh = 0
	bi = m.G1
	bj = m.Env.PyBytes_FromStringAndSize(m, bi+107899, bh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[113]))) = bj
	if bj == 0 {
		b = bh
		c = 1
		goto a
	}
	bk = 0
	bl = m.G1
	bm = m.Env.PyUnicode_FromStringAndSize(m, bl+107899, bk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[114]))) = bm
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
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(eh+461728+aI))))
	J = bo
	am = ei | 65280
	r = aI + 1
ai:
	if am&1 == 0 {
		goto aj
	}
	ej = m.G1
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(ej+461728+r))))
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
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(eo+461312+aq))))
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
	br = el + 461728 + r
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
	en = int32(*(*uint8)(unsafe.Add(a, uint32(em+461728+r+2))))
	aK = r + 3
	an = en
	aL = aa<<7&16256 + aJ
	goto l
am:
	hl = m.G1
	hm = m.G6
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	m.Env.PyErr_SetString(m, hn, hl+78537)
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
	*(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[115]))) = bz
	if bz == 0 {
		goto d
	}
	et = m.G1
	bA = m.Env.PyBytes_FromStringAndSize(m, i+156, int32(654))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[116]))) = bA
	if bA == 0 {
		goto d
	}
	eu = m.G1
	bB = m.Env.PyBytes_FromStringAndSize(m, i+810, int32(66))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[117]))) = bB
	if bB == 0 {
		goto d
	}
	ev = m.G1
	bC = m.Env.PyBytes_FromStringAndSize(m, i+876, int32(100))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[118]))) = bC
	if bC == 0 {
		goto d
	}
	ew = m.G1
	bD = m.Env.PyBytes_FromStringAndSize(m, i+976, int32(104))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[119]))) = bD
	if bD == 0 {
		goto d
	}
	ex = m.G1
	bE = m.Env.PyBytes_FromStringAndSize(m, i+1080, int32(31))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[120]))) = bE
	if bE == 0 {
		goto d
	}
	ey = m.G1
	bF = m.Env.PyBytes_FromStringAndSize(m, i+1111, int32(27))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[121]))) = bF
	if bF == 0 {
		goto d
	}
	ez = m.G1
	bG = m.Env.PyBytes_FromStringAndSize(m, i+1138, int32(41))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[122]))) = bG
	if bG == 0 {
		goto d
	}
	eA = m.G1
	bH = m.Env.PyBytes_FromStringAndSize(m, i+1179, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[123]))) = bH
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
	eC = *(*int32)(unsafe.Add(a, uint32(eB+988404+aQ)))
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
	*(*int32)(unsafe.Add(a, uint32(er+988404+aq+152))) = as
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
	*(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[124]))) = bL
	if bL == j {
		b = j
		c = aR
		goto a
	}
	eF = m.G1
	bM = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[125]))) = bM
	if bM == 0 {
		b = j
		c = aR
		goto a
	}
	K = 1
	eG = m.G1
	bN = m.Env.PyLong_FromLong(m, K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[126]))) = bN
	if bN == 0 {
		b = j
		c = K
		goto a
	}
	eH = m.G1
	bO = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[127]))) = bO
	if bO == 0 {
		b = j
		c = K
		goto a
	}
	eI = m.G1
	bP = m.Env.PyLong_FromLong(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[128]))) = bP
	if bP == 0 {
		b = j
		c = K
		goto a
	}
	eJ = m.G1
	bQ = m.Env.PyLong_FromLong(m, int32(512))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[129]))) = bQ
	if bQ == 0 {
		b = j
		c = K
		goto a
	}
	eK = m.G1
	bR = m.Env.PyLong_FromLong(m, int32(32768))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[130]))) = bR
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
	ab = m.Env.PyUnicode_FromStringAndSize(m, eM+95848, int32(9))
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
	*(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[131]))) = bV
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
	b1 = Fn8528(m, 0, b0+849824, ad)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[132]))) = b1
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
	eS = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[132])))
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
	*(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[131]))) = bY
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
	eV = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[132])))
	b5 = Fn8528(m, eV, aS+849912, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[133]))) = b5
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
	eY = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[134])))
	if eY == 0 {
		goto aA
	}
	aT = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[108])))
	e0 = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[135])))
	e1 = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[136])))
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
	e4 = m.Env.PyDict_GetItemString(m, aU, e3+58289)
	a = m.M
	if e4 != 0 {
		goto aB
	}
	b6 = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[108])))
	e6 = m.Env.PyDict_SetItemString(m, aU, b6+58289, e5)
	a = m.M
	if e6 < 0 {
		goto c
	}
aB:
	k = m.G1
	aV = m.G9
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[137]))) = aV
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[138]))) = aV
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[139]))) = aV
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[140]))) = k + 988964
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[141]))) = k + 988888
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[142]))) = k + 988816
	e7 = Fn8529(m)
	a = m.M
	if e7 < 0 {
		goto c
	}
	e8 = Fn8530(m)
	a = m.M
	if e8 < 0 {
		goto c
	}
	e9 = Fn8531(m)
	a = m.M
	if e9 < 0 {
		goto c
	}
	d = 1
	fa = Fn8532(m)
	a = m.M
	if !(0 <= fa) {
		b = d
		c = 1
		goto a
	}
	fb = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[143])))
	L = Fn8533(m, fc)
	a = m.M
	if L == 0 {
		b = d
		c = 13
		goto a
	}
	b7 = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[109])))
	fe = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[143])))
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
	fh = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[144])))
	N = Fn8533(m, fh)
	a = m.M
	if N == 0 {
		b = d
		c = 14
		goto a
	}
	ca = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[109])))
	fj = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[144])))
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
	fm = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[145])))
	O = Fn8533(m, fm)
	a = m.M
	if O == 0 {
		b = d
		c = 15
		goto a
	}
	cd = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[109])))
	fo = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[145])))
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
	fr = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[146])))
	P = Fn8533(m, fr)
	a = m.M
	if P == 0 {
		b = d
		c = 16
		goto a
	}
	cg = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[109])))
	ft = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[146])))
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
	fw = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[147])))
	Q = Fn8533(m, fw)
	a = m.M
	if Q == 0 {
		b = d
		c = 17
		goto a
	}
	cj = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[109])))
	fy = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[147])))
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
	hy = *(*int64)(unsafe.Add(a, uint32(aW)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(aW)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = hz
	fA = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = fA
	R = Fn8534(m, e+48)
	a = m.M
	if R == 0 {
		b = d
		c = 19
		goto a
	}
	cm = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[109])))
	fC = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[151])))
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
	cp = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[149])))
	fE = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[109])))
	fF = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[152])))
	s = Fn8535(m, at+849696, cp, cp, fE, fF)
	a = m.M
	if s == 0 {
		b = d
		c = 22
		goto a
	}
	fG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, s)
	a = m.M
	cq = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[109])))
	fI = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[149])))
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
	fL = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[143])))
	l = Fn8536(m, fL)
	a = m.M
	if l == 0 {
		b = d
		c = 42
		goto a
	}
	fM = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[153])))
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
	fR = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = fR
	u = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[154])))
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
	fS = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[155])))
	fT = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[149])))
	fU = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[109])))
	fV = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[156])))
	T = Fn8535(m, ae+849712, fS, fT, fU, fV)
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
	U = Fn8537(m, S, e+52, -2147483647)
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
	fX = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[109])))
	fY = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[155])))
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
	f0 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[148])))
	f1 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[149])))
	f2 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[109])))
	f3 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[157])))
	v = Fn8535(m, af+849728, f0, f1, f2, f3)
	a = m.M
	if v == 0 {
		b = d
		c = 53
		goto a
	}
	f4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, v)
	a = m.M
	cL = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[109])))
	f6 = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[148])))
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
	f8 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[158])))
	f9 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[149])))
	ga = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[109])))
	gb = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[159])))
	w = Fn8535(m, ag+849744, f8, f9, ga, gb)
	a = m.M
	if w == 0 {
		b = d
		c = 70
		goto a
	}
	gc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, w)
	a = m.M
	cO = m.G1
	gd = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[109])))
	ge = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[158])))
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
	gg = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[160])))
	gh = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[149])))
	gi = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[109])))
	gj = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[161])))
	x = Fn8535(m, ah+849760, gg, gh, gi, gj)
	a = m.M
	if x == 0 {
		b = d
		c = 85
		goto a
	}
	gk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, x)
	a = m.M
	cR = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[109])))
	gm = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[160])))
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
	gp = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[150])))
	gq = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[149])))
	gr = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[109])))
	gs = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[162])))
	y = Fn8535(m, ai+849776, gp, gq, gr, gs)
	a = m.M
	if y == 0 {
		b = d
		c = 95
		goto a
	}
	gt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, y)
	a = m.M
	cU = m.G1
	gu = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[109])))
	gv = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[150])))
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
	gy = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[147])))
	n = Fn8536(m, gy)
	a = m.M
	if n == 0 {
		b = d
		c = 105
		goto a
	}
	gz = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[163])))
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
	gE = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = gE
	o = Fn8537(m, V, e+52, -2147483647)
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
	c3 = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[165])))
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
	gJ = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[109])))
	gK = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[166])))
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
	gN = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[143])))
	p = Fn8536(m, gN)
	a = m.M
	if p == 0 {
		b = d
		c = 106
		goto a
	}
	gO = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[153])))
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
	gS = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = gS
	B = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[167])))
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
	gU = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[147])))
	q = Fn8536(m, gU)
	a = m.M
	if q == 0 {
		dL = dm
		dM = C
		goto B
	}
	gV = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[168])))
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
	X = Fn8537(m, C, e+52, -2147483647)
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
	gZ = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[109])))
	g0 = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[169])))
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
	g2 = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[170])))
	g3 = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[149])))
	g4 = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[109])))
	g5 = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[171])))
	D = Fn8535(m, aj+849792, g2, g3, g4, g5)
	a = m.M
	if D == 0 {
		b = d
		c = 109
		goto a
	}
	g6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, D)
	a = m.M
	dy = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[109])))
	g8 = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[170])))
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
	ha = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[172])))
	hb = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[149])))
	hc = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[109])))
	hd = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[173])))
	E = Fn8535(m, ak+849808, ha, hb, hc, hd)
	a = m.M
	if E == 0 {
		b = d
		c = 186
		goto a
	}
	he = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, E)
	a = m.M
	dB = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[109])))
	hg = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[172])))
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
	hi = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[109])))
	hj = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[174])))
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
	m.Env.PyErr_SetString(m, hv, ht+58284)
	a = m.M
	goto e
ad:
	d4 = 0
	goto ae
}
func Fn9453(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	hj = *(*int64)(unsafe.Add(a, uint32(aO)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(aO)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(aO)+uint32(_consts[177])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = al + 80928
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = al + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = al + 107899
	fu = m.G16
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	fw = m.Env.PyErr_Format(m, fv, al+107279, b+48)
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
	Fn9297(m, b3+80923, 46, b3+3054)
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
	Fn9297(m, eS+80923, G, eS+3054)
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
	b6 = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[178])))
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
	Fn9297(m, du+80923, bd, du+3054)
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
	b5 = Fn9304(m, aY)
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
	fs = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[179])))
	aY = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[180])))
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
	e8 = Fn9448(m, l3, l1+l2<<2, b+144, b+112, l2, aP, e7+80928)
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ag + 80928
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ag + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ag + 107899
	fi = m.G16
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	fk = m.Env.PyErr_Format(m, fj, ag+107279, b+80)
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
	Fn9297(m, eR+80923, eP, eR+3054)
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
	Fn9297(m, eJ+80923, x, eJ+3054)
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
	Fn9297(m, eH+80923, eE, eH+3054)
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
	fH = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = fH
	aq = Fn9290(m, S, ce, cf)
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
	fI = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[179])))
	a1 = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[180])))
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
	cq = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[178])))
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
	cp = Fn9304(m, a1)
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
	fU = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = fU
	ar = Fn9290(m, U, cy, cz)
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
	fW = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[179])))
	a4 = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[183])))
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
	cK = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[184])))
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
	gi = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[179])))
	a7 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[185])))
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
	A = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[186])))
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
	gb = m.Env.PyErr_Format(m, ga, f8+72199, b)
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
	cJ = Fn9304(m, a4)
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
	as = Fn9290(m, W, cS, cT)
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
	ge = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[187])))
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
	c9 = Fn9304(m, a7)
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
	Fn9456(m, O, D, C, E)
	a = m.M
	w = aB
	x = bs
	goto a
C:
	Fn9265(m, br)
	a = m.M
	Fn9265(m, bq)
	a = m.M
	hf = m.G15
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	hh = Fn9455(m, O, hg)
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
	Fn9456(m, O, D, C, E)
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
	g3 = m.Env.PyErr_Format(m, g2, g0+38654, b+16)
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
	Fn9454(m)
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
	gA = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[179])))
	bf = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[188])))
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
	gJ = m.Env.PyErr_Format(m, gI, gG+72199, b+32)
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
	dC = Fn9304(m, bf)
	a = m.M
	if dC == 0 {
		goto U
	}
	j = dC
	goto ay
bU:
	gK = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[189])))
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
	g = Fn9290(m, ab, dK, dL)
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
	g4 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[179])))
	bl = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[190])))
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
	ea = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[191])))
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
	d9 = Fn9304(m, bl)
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
	ax = Fn9290(m, ad, ej, ek)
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
func Fn12296(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	fR = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fR
	iE = *(*int64)(unsafe.Add(a, uint32(cq)+uint32(_consts[193])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a7 + 18023
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a7 + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a7 + 29282
	fU = m.G16
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	fW = m.Env.PyErr_Format(m, fV, a7+107279, b+32)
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
	Fn11890(m, fK+18005, 1787, fK+1278)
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
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bB + 18023
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bB + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bB + 29282
	iB = m.G16
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	iD = m.Env.PyErr_Format(m, iC, bB+107279, b+64)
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
	bL = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[194])))
	cC = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < cC {
		a8 = bL
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = cC + 1
	f5 = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[194])))
	a8 = f6
aH:
	f7 = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[195])))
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
	ak = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[196])))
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
	er = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[197])))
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
	am = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[196])))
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
	eH = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[194])))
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
	fY = Fn12076(m, l3, cr, b+88, b+104, l2, a6, fX+18023)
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
	fT = Fn12076(m, l3, cr, b+88, b+104, l2, a6, fS+18023)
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
	f8 = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[194])))
	f9 = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[195])))
	a9 = f9
	ba = f8
	goto aJ
aK:
	*(*int32)(unsafe.Add(a, uint32(ba))) = cF + 1
	cG = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[195])))
	gb = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[194])))
	ay = ga
	bN = gb
	goto aL
aM:
	*(*int32)(unsafe.Add(a, uint32(ay))) = cH + 1
	gc = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[195])))
	cI = *(*int32)(unsafe.Add(a, uint32(az)))
	if !(cI <= 1073741823) {
		bb = az
		bc = az
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = cI + 1
	gd = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[195])))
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
	Fn11890(m, fl+18005, F, fl+1278)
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
	ai = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[196])))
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
	gn = Fn11913(m, cW, gm)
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
	c9 = Fn12105(m, gu)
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
	Fn12115(m, d, dm, gJ+107193, dl)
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
	g4 = m.Env.PyErr_Format(m, g3, g1+107679, b+16)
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
	he = Fn12105(m, hd)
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
		g9 = Fn12137(m, k, I)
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
	b8 = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[198])))
	dO = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < dO {
		dP = b8
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = dO + 1
	hi = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[198])))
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
	b9 = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[198])))
	dV = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < dV {
		dW = b9
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = dV + 1
	hm = m.G1
	hn = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[198])))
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
	d3 = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[195])))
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
	hC = m.Env.PyErr_Format(m, hB, hz+10760, b)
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
	d5 = Fn12105(m, hx)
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
	cc = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[198])))
	d6 = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < d6 {
		d7 = cc
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = d6 + 1
	hE = m.G1
	hF = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[198])))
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
	cn = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[195])))
	e6 = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < e6 {
		bm = cn
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = e6 + 1
	iw = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[195])))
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
	co = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[194])))
	e9 = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < e9 {
		bn = co
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = e9 + 1
	iz = m.G1
	iA = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[194])))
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
	ey = Fn12105(m, h5)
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
	eK = Fn12105(m, in)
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
	eX = Fn12105(m, is)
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
