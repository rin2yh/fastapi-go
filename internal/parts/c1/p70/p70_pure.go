//go:build !arm64 && !amd64

package p70

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p69"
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
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aZ + 107829
	f0 = m.G16
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	f2 = m.Env.PyErr_Format(m, f1, aZ+107209, b+96)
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
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aX + 107829
	fV = m.G16
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	fX = m.Env.PyErr_Format(m, fW, aX+107209, b+128)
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
	hS = m.Env.PyErr_Format(m, hR, eS+56032, b+80)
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
	gE = m.Env.PyErr_Format(m, gD, gB+107293, b+48)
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
	gH = m.Env.PyErr_Format(m, gG, dm+56032, b+64)
	a = m.M
	ba = i
	bb = dl
	bc = bK
	goto m
bG:
	dn = 107829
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
	hM = m.Env.PyErr_Format(m, hL, hJ+72129, b+32)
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
	eT = 107829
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
func Fn1288(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a9, eS, c, eT, aR, aS, ba, eU, eV, L, aw, eW, eX, eY, ax, bb int32
	var b, eZ, bc, e0, bd, e1, ay, e2, e3, e4, be, bf, e5, t, e6, bg int32
	var e7, bh, e8, e9, A, bi, bj, bk, bl, bm, bn, fa, fb, fc, fd, e int32
	var bo, bp, bq, br, bs, fe, bt, ff, fg, fh, fi, ai, aT, bu, bv, fj int32
	var bw, fk, fl, fm, fn, fo, bx, fp, by, fq, aj, bz, fr, bA, az, bB int32
	var bC, bD, bE, bF, fs, bG, ft, bH, fu, fv, j, bI, fw, fx, ab, aU int32
	var bJ, bK, bL, fy, fz, fA, fB, fC, fD, fE, fF, bM, bN, fG, ac, F int32
	var bO, bP, fH, bQ, fI, bR, fJ, fK, bS, bT, bU, bV, bW, bX, fL, fM int32
	var aA, bY, bZ, b0, b1, fN, aV, b2, fO, fP, d, aB, fQ, b3, fR, b4 int32
	var fS, fT, y, fU, b5, fV, b6, fW, fX, N, aC, aW, b7, b8, b9, ad int32
	var ca, cb, cc, cd, ce, cf, cg, fY, fZ, aD, ch, ci, cj, f0, ck, f1 int32
	var cl, f2, f3, u, f4, cm, f5, cn, f6, f7, B, co, cp, cq, cr, f8 int32
	var f9, ga, gb, f, cs, ct, cu, cv, cw, gc, cx, gd, ge, gf, gg, ak int32
	var aX, cy, cz, gh, cA, gi, gj, gk, gl, gm, cB, gn, cC, gp, al, cD int32
	var gq, cE, cF, cG, aE, cH, cI, gr, aF, gs, cJ, gt, gu, O, gv, gw int32
	var cK, P, cL, cM, gx, cN, gy, cO, gz, gA, cP, cQ, cR, cS, gB, cT int32
	var gC, gD, v, gE, cU, gF, cV, gG, gH, C, cW, cX, cY, cZ, gI, gJ int32
	var gK, gL, g, c0, c1, c2, c3, c4, gM, c5, gN, gO, gP, gQ, am, aY int32
	var c6, c7, gR, c8, gS, gT, gU, gV, gW, c9, gX, da, gY, an, gZ, db int32
	var aG, dc, dd, g0, aH, g1, de, g2, g3, k, df, g4, g5, ae, aZ, dg int32
	var dh, di, g6, g7, g8, g9, ha, hb, hc, hd, he, dj, hf, hg, w, hh int32
	var dk, hi, dl, hj, hk, D, dm, dn, do, dp, dq, dr, hl, hm, hn, ho int32
	var h, ds, dt, du, dv, dw, hp, dx, hq, hr, hs, ht, ao, a0, dy, dz int32
	var hu, dA, hv, hw, hx, hy, hz, dB, hA, dC, hB, ap, dD, hC, dE, dF int32
	var dG, hD, aI, dH, dI, hE, dJ, hF, dK, hG, hH, l, dL, hI, hJ, af int32
	var a1, dM, dN, dO, hK, hL, hM, hN, hO, hP, hQ, hR, dP, dQ, hS, hT int32
	var Q, dR, dS, dT, dU, hU, dV, hV, dW, hW, hX, R, dX, hY, hZ, dY int32
	var S, dZ, d0, h0, d1, h1, d2, h2, h3, d3, d4, d5, d6, d7, d8, z int32
	var d9, ea, eb, ec, h4, ag, G, ed, ee, h5, ef, h6, eg, h7, h8, eh int32
	var ei, ej, a2, ah, H, ek, el, h9, em, ia, en, ib, ic, eo, ep, eq int32
	var er, es, a3, a4, E, et, eu, id, ie, aJ, ev, ew, ex, ey, aK, aL int32
	var aM, aN, T, U, V, W, X, ez, eA, aq, ar, as, at, o, p, q int32
	var r, eB, eC, Y, Z, aa, I, J, K, eD, eE, n, i, eF, eG, a5 int32
	var ig, a6, aO, aP, a7, eH, a8, eI, x, s, aQ, eJ, eK, eL, au, av int32
	var ih, ii, ij, eM, eN, ik, il, eO, eP, im, in, eQ, eR int64
	var io, ip, iq float64
	_, _ = eY, e4
	a9 = 0
	eS = m.G0
	c = eS - 64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = a9
	eT = m.G1
	ih = *(*int64)(unsafe.Add(a, uint32(eT)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = ih
	if l3 == a9 {
		goto C
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aR < 0 {
		goto e
	}
	if aR == 0 {
		goto C
	}
	switch l2 {
	case 0:
		goto D
	case 1:
		goto ax
	default:
	}
ay:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	ay = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = ay + 44801
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ay + 3522
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ay + 107829
	e2 = m.G16
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	e4 = m.Env.PyErr_Format(m, e3, ay+107209, c)
	a = m.M
e:
	eL = m.G1
	Fn1193(m, eL+44770, 333, eL+2429)
	a = m.M
	au = 0
	av = c
l:
	m.G0 = av + 64
	return au
E:
	if t != 0 {
		goto az
	}
	a8 = 338
F:
	eI = m.G1
	Fn1193(m, eI+44770, a8, eI+2429)
	a = m.M
	x = 0
	s = c
c:
	aQ = *(*int32)(unsafe.Add(a, uint32(s)+52))
	if aQ == 0 {
		au = x
		av = s
		goto l
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eJ {
		au = x
		av = s
		goto l
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eK
	if eK != 0 {
		au = x
		av = s
		goto l
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	au = x
	av = s
	goto l
aA:
	e5 = m.Env.PyObject_GetAttr(m, b, bc)
	a = m.M
	t = e5
	goto E
aB:
	if L == 0 {
		goto e
	}
	be = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < be {
		goto e
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bf
	if bf != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	goto e
t:
	eZ = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[15])))
	e0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(e0)+72))
	if bd == 0 {
		goto aA
	}
	e1 = m.T0[bd].(func(*base.Module, int32, int32) int32)(m, b, bc)
	a = m.M
	t = e1
	goto E
C:
	if l2 != 1 {
		goto ay
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l1)))
	bb = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bb {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bb + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ax
	b = ax
	goto t
D:
	eU = m.G1
	eV = Fn1234(m, l3, l1+l2<<2, c+56, c+52, l2, aR, eU+44801)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if eV < 0 {
		goto aB
	}
	if l2 != 0 {
		b = L
		goto t
	}
	if L != 0 {
		b = L
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	aw = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aw + 44801
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aw + 3522
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aw + 107829
	eW = m.G16
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	eY = m.Env.PyErr_Format(m, eX, aw+107209, c+32)
	a = m.M
	goto e
ax:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)))
	ba = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ba {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = ba + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aS
	goto D
az:
	e6 = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[16])))
	e7 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(e7)+72))
	if bh == 0 {
		goto aE
	}
	e8 = m.T0[bh].(func(*base.Module, int32, int32) int32)(m, b, bg)
	a = m.M
	A = e8
aF:
	bi = 338
	bj = 0
	if A != 0 {
		goto aG
	}
	aK = 0
	aL = t
	aM = bi
	aN = bj
u:
	T = 0
	U = aK
	V = aL
	W = aM
	X = aN
m:
	ez = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ez {
		aq = T
		ar = U
		as = W
		at = X
		goto v
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = eA
	if eA != 0 {
		aq = T
		ar = U
		as = W
		at = X
		goto v
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	aq = T
	ar = U
	as = W
	at = X
v:
	if aq == 0 {
		Y = ar
		Z = as
		aa = at
		goto g
	}
	o = aq
	p = ar
	q = as
	r = at
b:
	eB = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eB {
		Y = p
		Z = q
		aa = r
		goto g
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eC
	if eC != 0 {
		Y = p
		Z = q
		aa = r
		goto g
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	Y = p
	Z = q
	aa = r
g:
	if Y == 0 {
		n = Z
		i = aa
		goto a
	}
	I = Y
	J = Z
	K = aa
h:
	eD = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eD {
		n = J
		i = K
		goto a
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eE
	if eE != 0 {
		n = J
		i = K
		goto a
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	n = J
	i = K
a:
	eF = m.G1
	Fn1193(m, eF+44770, n, eF+2429)
	a = m.M
	if i != 0 {
		eG = c
		a5 = i
		goto G
	}
	x = 0
	s = c
	goto c
aE:
	e9 = m.Env.PyObject_GetAttr(m, b, bg)
	a = m.M
	A = e9
	goto aF
H:
	if 1073741823 < a6 {
		x = aO
		s = aP
		goto c
	}
	eH = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = eH
	if eH != 0 {
		x = aO
		s = aP
		goto c
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
	x = aO
	s = aP
	goto c
G:
	ig = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = ig
	aO = 0
	aP = eG
	a7 = a5
	goto H
aG:
	bk = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+52))
	bm = *(*int32)(unsafe.Add(a, uint32(bk)+56))
	if bm == 0 {
		goto I
	}
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	if bn == 0 {
		goto I
	}
	fa = m.T0[bn].(func(*base.Module, int32, int32) int32)(m, t, A)
	a = m.M
	e = fa
J:
	if e != 0 {
		goto aH
	}
	T = A
	U = 0
	V = t
	W = bi
	X = bj
	goto m
I:
	if bl == 0 {
		goto aI
	}
	fb = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	if fb != 0 {
		fc = Fn1275(m, t, A)
		a = m.M
		e = fc
		goto J
	}
aI:
	fd = Fn1276(m, t, A)
	a = m.M
	e = fd
	goto J
aH:
	bo = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bo {
		goto K
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bp
	if bp != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
K:
	bq = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bq {
		goto L
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = br
	if br != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
L:
	bs = 0
	fe = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[17])))
	if e == bt {
		az = bs
		goto w
	}
	ff = m.G5
	if e == ff {
		goto M
	}
	fg = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fh = m.G33
	if fg != fh {
		goto aJ
	}
	fi = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if fi != 1 {
		goto M
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aT = ai & 32
	bu = int32(uint32(ai)>>2) & 7
	if bu == 1 {
		goto aK
	}
	if bu != 2 {
		goto aL
	}
	if aT == 0 {
		goto aM
	}
	if ai&64 != 0 {
		goto aN
	}
	bv = 28
aO:
	fj = int32(*(*uint16)(unsafe.Add(a, uint32(e+bv))))
	aj = fj
n:
	if aj == 60 {
		az = bs
		goto w
	}
M:
	az = 1
w:
	bB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bB {
		goto N
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bC
	if bC != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
N:
	if az == 0 {
		goto aP
	}
	bD = m.G5
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < bE {
		x = bD
		s = c
		goto c
	}
	bF = m.G5
	*(*int32)(unsafe.Add(a, uint32(bF))) = bE + 1
	x = bF
	s = c
	goto c
aJ:
	bz = 0
	fr = m.Env.PyObject_RichCompare(m, e, bt, int32(3))
	a = m.M
	bA = Fn1252(m, fr)
	a = m.M
	if bz <= bA {
		az = bA
		goto w
	}
	Y = e
	Z = 338
	aa = bz
	goto g
aL:
	if aT == 0 {
		goto aQ
	}
	if ai&64 != 0 {
		goto aR
	}
	bx = 28
aS:
	by = e + bx
aT:
	fq = *(*int32)(unsafe.Add(a, uint32(by)))
	aj = fq
	goto n
aM:
	fn = *(*int32)(unsafe.Add(a, uint32(e)+28))
	fo = int32(*(*uint16)(unsafe.Add(a, uint32(fn))))
	aj = fo
	goto n
aK:
	if aT == 0 {
		goto aU
	}
	if ai&64 != 0 {
		goto aV
	}
	bw = 28
aW:
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(e+bw))))
	aj = fk
	goto n
aN:
	bv = 20
	goto aO
aU:
	fl = *(*int32)(unsafe.Add(a, uint32(e)+28))
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(fl))))
	aj = fm
	goto n
aV:
	bw = 20
	goto aW
aQ:
	fp = *(*int32)(unsafe.Add(a, uint32(e)+28))
	by = fp
	goto aT
aR:
	bx = 20
	goto aS
aP:
	fs = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[16])))
	ft = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(ft)+72))
	if bH == 0 {
		goto aX
	}
	fu = m.T0[bH].(func(*base.Module, int32, int32) int32)(m, b, bG)
	a = m.M
	j = fu
aY:
	if j != 0 {
		goto aZ
	}
	a8 = 342
	goto F
aX:
	fv = m.Env.PyObject_GetAttr(m, b, bG)
	a = m.M
	j = fv
	goto aY
aZ:
	bI = *(*int32)(unsafe.Add(a, uint32(j)+4))
	fw = m.G27
	fx = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[18])))
	if bI != fw {
		goto a0
	}
	aU = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if aU&1 == 0 {
		goto a1
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bJ {
		F = ab
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bJ + 1
	F = ab
O:
	bO = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bO {
		goto P
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bP
	if bP != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
P:
	fH = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[16])))
	fI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(fI)+76))
	if bR == 0 {
		goto a2
	}
	fJ = m.T0[bR].(func(*base.Module, int32, int32, int32) int32)(m, b, bQ, F)
	a = m.M
	bS = fJ
a3:
	bT = 0
	if bT <= bS {
		goto a4
	}
	o = F
	p = bT
	q = 342
	r = 0
	goto b
i:
	if ac != 0 {
		F = ac
		goto O
	}
	I = j
	J = 342
	K = 0
	goto h
a5:
	bM = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if bK != 0 {
		goto a6
	}
	bN = bM
a7:
	fG = m.Env.PyLong_FromLong(m, bN+1)
	a = m.M
	ac = fG
	goto i
a0:
	fD = m.G25
	if bI != fD {
		goto a8
	}
	io = *(*float64)(unsafe.Add(a, uint32(j)+8))
	fE = m.Env.PyFloat_FromDouble(m, base.F64_add(io, float64(1)))
	a = m.M
	ac = fE
	goto i
a1:
	bK = aU & 2
	bL = int32(uint32(aU) >> 3)
	if bL == 1 {
		goto a5
	}
	if bL != 2 {
		goto a9
	}
	ii = int64(*(*uint32)(unsafe.Add(a, uint32(j)+16)))
	ij = int64(*(*uint32)(unsafe.Add(a, uint32(j)+12)))
	eM = ii<<30 | ij
	if bK != 0 {
		goto ba
	}
	eN = eM
bb:
	fy = m.Env.PyLong_FromLongLong(m, eN+1)
	a = m.M
	ac = fy
	goto i
a9:
	fz = m.G27
	fA = *(*int32)(unsafe.Add(a, uint32(fz)+48))
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	fC = m.T0[fB].(func(*base.Module, int32, int32) int32)(m, j, ab)
	a = m.M
	ac = fC
	goto i
ba:
	eN = 0 - eM
	goto bb
a8:
	fF = m.Env.PyNumber_InPlaceAdd(m, j, ab)
	a = m.M
	ac = fF
	goto i
a6:
	bN = 0 - bM
	goto a7
a2:
	fK = m.Env.PyObject_SetAttr(m, b, bQ, F)
	a = m.M
	bS = fK
	goto a3
a4:
	bU = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bU {
		goto Q
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bV
	if bV != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
Q:
	bW = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bW {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = bW + 1
bc:
	bX = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bX
	fL = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = b
	aA = m.Env.PyObject_VectorcallMethod(m, fM, c+56, int32(-2147483647), bX)
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bY {
		goto R
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bZ
	if bZ != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
R:
	if aA == 0 {
		a8 = 343
		goto F
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < b0 {
		goto S
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = b1
	if b1 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
S:
	fN = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[20])))
	b2 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < b2 {
		d = aV
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = b2 + 1
	fO = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[20])))
	d = fP
bd:
	aB = 0
x:
	fQ = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[16])))
	fR = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(fR)+72))
	if b4 == 0 {
		goto be
	}
	fS = m.T0[b4].(func(*base.Module, int32, int32) int32)(m, b, b3)
	a = m.M
	y = fS
bf:
	if y != 0 {
		goto bg
	}
	n = 345
	i = d
	goto a
be:
	fT = m.Env.PyObject_GetAttr(m, b, b3)
	a = m.M
	y = fT
	goto bf
bg:
	fU = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[15])))
	fV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(fV)+72))
	if b6 == 0 {
		goto bh
	}
	fW = m.T0[b6].(func(*base.Module, int32, int32) int32)(m, b, b5)
	a = m.M
	N = fW
bi:
	aC = 345
	aW = 0
	if N == aW {
		o = y
		p = aW
		q = aC
		r = d
		goto b
	}
	b7 = m.Env.PyObject_Size(m, N)
	a = m.M
	if b7 != -1 {
		goto bj
	}
	o = y
	p = N
	q = aC
	r = d
	goto b
bh:
	fX = m.Env.PyObject_GetAttr(m, b, b5)
	a = m.M
	N = fX
	goto bi
bj:
	b8 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b8 {
		goto T
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = b9
	if b9 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
T:
	ad = m.Env.PyLong_FromSsize_t(m, b7)
	a = m.M
	if ad == 0 {
		o = y
		p = aW
		q = aC
		r = d
		goto b
	}
	ca = Fn1263(m, y, ad)
	a = m.M
	if !(0 <= ca) {
		o = y
		p = ad
		q = aC
		r = d
		goto b
	}
	cb = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cb {
		goto U
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cc
	if cc != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
U:
	cd = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cd {
		goto V
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ce
	if ce != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
V:
	if ca == 0 {
		z = d
		goto f
	}
	if aB == 0 {
		goto bk
	}
	cf = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < cf {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = cf + 1
bl:
	cg = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = cg
	fY = m.G1
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = b
	aD = m.Env.PyObject_VectorcallMethod(m, fZ, c+56, int32(-2147483647), cg)
	a = m.M
	ch = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ch {
		goto W
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ci
	if ci != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
W:
	if aD != 0 {
		goto bm
	}
	n = 347
	i = d
	goto a
d:
	et = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < et {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = et + 1
bn:
	eu = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = eu
	id = m.G1
	ie = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = b
	aJ = m.Env.PyObject_VectorcallMethod(m, ie, c+56, int32(-2147483647), eu)
	a = m.M
	ev = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ev {
		goto X
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ew
	if ew != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
X:
	if aJ != 0 {
		goto bo
	}
	n = 361
	i = d
	goto a
y:
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
	E = a4
	goto d
z:
	ek = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ek {
		goto Y
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = el
	if el != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
Y:
	h9 = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[16])))
	ia = *(*int32)(unsafe.Add(a, uint32(b)+4))
	en = *(*int32)(unsafe.Add(a, uint32(ia)+76))
	if en == 0 {
		goto bp
	}
	ib = m.T0[en].(func(*base.Module, int32, int32, int32) int32)(m, b, em, H)
	a = m.M
	eo = ib
bq:
	ep = 0
	if ep <= eo {
		goto br
	}
	aK = ep
	aL = H
	aM = 353
	aN = d
	goto u
j:
	if ah != 0 {
		H = ah
		goto z
	}
	I = k
	J = 353
	K = d
	goto h
A:
	ed = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ed {
		goto Z
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ee
	if ee != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Z:
	h5 = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[16])))
	h6 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	eg = *(*int32)(unsafe.Add(a, uint32(h6)+76))
	if eg == 0 {
		goto bs
	}
	h7 = m.T0[eg].(func(*base.Module, int32, int32, int32) int32)(m, b, ef, G)
	a = m.M
	eh = h7
bt:
	if 0 <= eh {
		goto bu
	}
	I = G
	J = 356
	K = d
	goto h
k:
	if ag != 0 {
		G = ag
		goto A
	}
	o = l
	p = 0
	q = 356
	r = d
	goto b
bv:
	eb = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if dN != 0 {
		goto bw
	}
	ec = eb
bx:
	h4 = m.Env.PyLong_FromLong(m, ec+1)
	a = m.M
	ag = h4
	goto k
f:
	d9 = *(*int32)(unsafe.Add(a, uint32(z)))
	if d9 <= 1073741823 {
		goto by
	}
	x = z
	s = c
	goto c
o:
	cH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cH {
		goto aa
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cI
	if cI != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aa:
	gr = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(gr)+72))
	if aE == 0 {
		goto bz
	}
	gs = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[16])))
	if aF == 0 {
		goto bA
	}
	gt = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, b, cJ)
	a = m.M
	O = gt
bB:
	if O != 0 {
		goto bC
	}
	n = 350
	i = d
	goto a
bD:
	cF = cj + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = cF
	cG = 0
	if cF != 0 {
		E = cG
		goto d
	}
	a3 = aD
	a4 = cG
	goto y
bk:
	f0 = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[15])))
	f1 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(f1)+72))
	if cl == 0 {
		goto bE
	}
	f2 = m.T0[cl].(func(*base.Module, int32, int32) int32)(m, b, ck)
	a = m.M
	u = f2
bF:
	if u != 0 {
		goto bG
	}
	n = 349
	i = d
	goto a
bm:
	cj = *(*int32)(unsafe.Add(a, uint32(aD)))
	if cj <= 1073741823 {
		goto bD
	}
	E = 0
	goto d
bE:
	f3 = m.Env.PyObject_GetAttr(m, b, ck)
	a = m.M
	u = f3
	goto bF
bG:
	f4 = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[16])))
	f5 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(f5)+72))
	if cn == 0 {
		goto bH
	}
	f6 = m.T0[cn].(func(*base.Module, int32, int32) int32)(m, b, cm)
	a = m.M
	B = f6
bI:
	if B != 0 {
		goto bJ
	}
	I = u
	J = 349
	K = d
	goto h
bH:
	f7 = m.Env.PyObject_GetAttr(m, b, cm)
	a = m.M
	B = f7
	goto bI
bJ:
	co = *(*int32)(unsafe.Add(a, uint32(u)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(co)+52))
	cq = *(*int32)(unsafe.Add(a, uint32(co)+56))
	if cq == 0 {
		goto ab
	}
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+4))
	if cr == 0 {
		goto ab
	}
	f8 = m.T0[cr].(func(*base.Module, int32, int32) int32)(m, u, B)
	a = m.M
	f = f8
ac:
	if f != 0 {
		goto bK
	}
	o = B
	p = u
	q = 349
	r = d
	goto b
ab:
	if cp == 0 {
		goto bL
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(cp)+12))
	if f9 != 0 {
		ga = Fn1275(m, u, B)
		a = m.M
		f = ga
		goto ac
	}
bL:
	gb = Fn1276(m, u, B)
	a = m.M
	f = gb
	goto ac
bK:
	cs = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cs {
		goto ad
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ct
	if ct != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ad:
	cu = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cu {
		goto ae
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cv
	if cv != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ae:
	cw = 1
	gc = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[22])))
	if f == cx {
		aE = cw
		goto o
	}
	gd = m.G5
	if f == gd {
		goto af
	}
	ge = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gf = m.G33
	if ge != gf {
		goto bM
	}
	gg = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if gg != 1 {
		goto af
	}
	ak = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aX = ak & 32
	cy = int32(uint32(ak)>>2) & 7
	if cy == 1 {
		goto bN
	}
	if cy != 2 {
		goto bO
	}
	if aX == 0 {
		goto bP
	}
	if ak&64 != 0 {
		goto bQ
	}
	cz = 28
bR:
	gh = int32(*(*uint16)(unsafe.Add(a, uint32(f+cz))))
	al = gh
p:
	if al == 62 {
		aE = cw
		goto o
	}
af:
	aE = 0
	goto o
bM:
	cD = 0
	gq = m.Env.PyObject_RichCompare(m, f, cx, int32(2))
	a = m.M
	cE = Fn1252(m, gq)
	a = m.M
	if cD <= cE {
		aE = cE
		goto o
	}
	aK = cD
	aL = f
	aM = 349
	aN = d
	goto u
bO:
	if aX == 0 {
		goto bS
	}
	if ak&64 != 0 {
		goto bT
	}
	cB = 28
bU:
	cC = f + cB
bV:
	gp = *(*int32)(unsafe.Add(a, uint32(cC)))
	al = gp
	goto p
bP:
	gl = *(*int32)(unsafe.Add(a, uint32(f)+28))
	gm = int32(*(*uint16)(unsafe.Add(a, uint32(gl))))
	al = gm
	goto p
bN:
	if aX == 0 {
		goto bW
	}
	if ak&64 != 0 {
		goto bX
	}
	cA = 28
bY:
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(f+cA))))
	al = gi
	goto p
bQ:
	cz = 20
	goto bR
bW:
	gj = *(*int32)(unsafe.Add(a, uint32(f)+28))
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(gj))))
	al = gk
	goto p
bX:
	cA = 20
	goto bY
bS:
	gn = *(*int32)(unsafe.Add(a, uint32(f)+28))
	cC = gn
	goto bV
bT:
	cB = 20
	goto bU
ag:
	m.Env.X_Py_Dealloc(m, d7)
	a = m.M
	z = d8
	goto f
bz:
	gB = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[15])))
	if aF == 0 {
		goto bZ
	}
	gC = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, b, cT)
	a = m.M
	v = gC
b0:
	if v != 0 {
		goto b1
	}
	n = 352
	i = d
	goto a
bA:
	gu = m.Env.PyObject_GetAttr(m, b, cJ)
	a = m.M
	O = gu
	goto bB
bC:
	gv = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[18])))
	cK = 1
	P = Fn1259(m, O, gw, cK, cK)
	a = m.M
	if P == 0 {
		aK = 0
		aL = O
		aM = 350
		aN = d
		goto u
	}
	cL = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cL {
		goto ah
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cM
	if cM != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ah:
	gx = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[16])))
	gy = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(gy)+76))
	if cO == 0 {
		goto b2
	}
	gz = m.T0[cO].(func(*base.Module, int32, int32, int32) int32)(m, b, cN, P)
	a = m.M
	cP = gz
b3:
	cQ = 0
	if cQ <= cP {
		goto b4
	}
	o = P
	p = cQ
	q = 350
	r = d
	goto b
b2:
	gA = m.Env.PyObject_SetAttr(m, b, cN, P)
	a = m.M
	cP = gA
	goto b3
b4:
	cR = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cR {
		z = d
		goto f
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cS
	if cS == 0 {
		d7 = P
		d8 = d
		goto ag
	}
	z = d
	goto f
bZ:
	gD = m.Env.PyObject_GetAttr(m, b, cT)
	a = m.M
	v = gD
	goto b0
b1:
	gE = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[16])))
	gF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(gF)+72))
	if cV == 0 {
		goto b5
	}
	gG = m.T0[cV].(func(*base.Module, int32, int32) int32)(m, b, cU)
	a = m.M
	C = gG
b6:
	if C != 0 {
		goto b7
	}
	o = v
	p = 0
	q = 352
	r = d
	goto b
b5:
	gH = m.Env.PyObject_GetAttr(m, b, cU)
	a = m.M
	C = gH
	goto b6
b7:
	cW = *(*int32)(unsafe.Add(a, uint32(v)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)+52))
	cY = *(*int32)(unsafe.Add(a, uint32(cW)+56))
	if cY == 0 {
		goto ai
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+4))
	if cZ == 0 {
		goto ai
	}
	gI = m.T0[cZ].(func(*base.Module, int32, int32) int32)(m, v, C)
	a = m.M
	g = gI
aj:
	if g != 0 {
		goto b8
	}
	T = v
	U = 0
	V = C
	W = 352
	X = d
	goto m
ai:
	if cX == 0 {
		goto b9
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(cX)+12))
	if gJ != 0 {
		gK = Fn1275(m, v, C)
		a = m.M
		g = gK
		goto aj
	}
b9:
	gL = Fn1276(m, v, C)
	a = m.M
	g = gL
	goto aj
b8:
	c0 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < c0 {
		goto ak
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = c1
	if c1 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ak:
	c2 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < c2 {
		goto al
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = c3
	if c3 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
al:
	c4 = 1
	gM = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[23])))
	if g == c5 {
		aG = c4
		goto B
	}
	gN = m.G5
	if g == gN {
		goto am
	}
	gO = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gP = m.G33
	if gO != gP {
		goto ca
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if gQ != 1 {
		goto am
	}
	am = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aY = am & 32
	c6 = int32(uint32(am)>>2) & 7
	if c6 == 1 {
		goto cb
	}
	if c6 != 2 {
		goto cc
	}
	if aY == 0 {
		goto cd
	}
	if am&64 != 0 {
		goto ce
	}
	c7 = 28
cf:
	gR = int32(*(*uint16)(unsafe.Add(a, uint32(g+c7))))
	an = gR
q:
	if an == 64 {
		aG = c4
		goto B
	}
am:
	aG = 0
B:
	dc = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dc {
		goto an
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dd
	if dd != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
an:
	g0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(g0)+72))
	if aG == 0 {
		goto cg
	}
	g1 = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[16])))
	if aH == 0 {
		goto ch
	}
	g2 = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, b, de)
	a = m.M
	k = g2
ci:
	if k != 0 {
		goto cj
	}
	n = 353
	i = d
	goto a
ca:
	gZ = m.Env.PyObject_RichCompare(m, g, c5, int32(2))
	a = m.M
	db = Fn1252(m, gZ)
	a = m.M
	if 0 <= db {
		aG = db
		goto B
	}
	Y = g
	Z = 352
	aa = d
	goto g
cc:
	if aY == 0 {
		goto ck
	}
	if am&64 != 0 {
		goto cl
	}
	c9 = 28
cm:
	da = g + c9
cn:
	gY = *(*int32)(unsafe.Add(a, uint32(da)))
	an = gY
	goto q
cd:
	gV = *(*int32)(unsafe.Add(a, uint32(g)+28))
	gW = int32(*(*uint16)(unsafe.Add(a, uint32(gV))))
	an = gW
	goto q
cb:
	if aY == 0 {
		goto co
	}
	if am&64 != 0 {
		goto cp
	}
	c8 = 28
cq:
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(g+c8))))
	an = gS
	goto q
ce:
	c7 = 20
	goto cf
co:
	gT = *(*int32)(unsafe.Add(a, uint32(g)+28))
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(gT))))
	an = gU
	goto q
cp:
	c8 = 20
	goto cq
ck:
	gX = *(*int32)(unsafe.Add(a, uint32(g)+28))
	da = gX
	goto cn
cl:
	c9 = 20
	goto cm
r:
	dH = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dH {
		goto ao
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dI
	if dI != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ao:
	if aI == 0 {
		goto cr
	}
	hE = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[16])))
	hF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(hF)+72))
	if dK == 0 {
		goto cs
	}
	hG = m.T0[dK].(func(*base.Module, int32, int32) int32)(m, b, dJ)
	a = m.M
	l = hG
ct:
	if l != 0 {
		goto cu
	}
	n = 356
	i = d
	goto a
cv:
	dF = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if dh != 0 {
		goto cw
	}
	dG = dF
cx:
	hD = m.Env.PyLong_FromLong(m, dG+1)
	a = m.M
	ah = hD
	goto j
cg:
	he = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[15])))
	if aH == 0 {
		goto cy
	}
	hf = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, b, dj)
	a = m.M
	w = hf
cz:
	if w != 0 {
		goto cA
	}
	n = 355
	i = d
	goto a
ch:
	g3 = m.Env.PyObject_GetAttr(m, b, de)
	a = m.M
	k = g3
	goto ci
cj:
	df = *(*int32)(unsafe.Add(a, uint32(k)+4))
	g4 = m.G27
	g5 = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[18])))
	if df != g4 {
		goto cB
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if aZ&1 == 0 {
		goto cC
	}
	dg = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dg {
		H = ae
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = dg + 1
	H = ae
	goto z
cB:
	hb = m.G25
	if df != hb {
		goto cD
	}
	ip = *(*float64)(unsafe.Add(a, uint32(k)+8))
	hc = m.Env.PyFloat_FromDouble(m, base.F64_add(ip, float64(1)))
	a = m.M
	ah = hc
	goto j
cC:
	dh = aZ & 2
	di = int32(uint32(aZ) >> 3)
	if di == 1 {
		goto cv
	}
	if di != 2 {
		goto cE
	}
	ik = int64(*(*uint32)(unsafe.Add(a, uint32(k)+16)))
	il = int64(*(*uint32)(unsafe.Add(a, uint32(k)+12)))
	eO = ik<<30 | il
	if dh != 0 {
		goto cF
	}
	eP = eO
cG:
	g6 = m.Env.PyLong_FromLongLong(m, eP+1)
	a = m.M
	ah = g6
	goto j
cE:
	g7 = m.G27
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)+48))
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	ha = m.T0[g9].(func(*base.Module, int32, int32) int32)(m, k, ae)
	a = m.M
	ah = ha
	goto j
cF:
	eP = 0 - eO
	goto cG
cD:
	hd = m.Env.PyNumber_InPlaceAdd(m, k, ae)
	a = m.M
	ah = hd
	goto j
cy:
	hg = m.Env.PyObject_GetAttr(m, b, dj)
	a = m.M
	w = hg
	goto cz
cA:
	hh = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[16])))
	hi = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(hi)+72))
	if dl == 0 {
		goto cH
	}
	hj = m.T0[dl].(func(*base.Module, int32, int32) int32)(m, b, dk)
	a = m.M
	D = hj
cI:
	dm = 0
	dn = 355
	if D != 0 {
		goto cJ
	}
	T = dm
	U = 0
	V = w
	W = dn
	X = d
	goto m
cH:
	hk = m.Env.PyObject_GetAttr(m, b, dk)
	a = m.M
	D = hk
	goto cI
cJ:
	do = *(*int32)(unsafe.Add(a, uint32(w)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(do)+52))
	dq = *(*int32)(unsafe.Add(a, uint32(do)+56))
	if dq == 0 {
		goto ap
	}
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+4))
	if dr == 0 {
		goto ap
	}
	hl = m.T0[dr].(func(*base.Module, int32, int32) int32)(m, w, D)
	a = m.M
	h = hl
aq:
	if h == 0 {
		T = dm
		U = D
		V = w
		W = dn
		X = d
		goto m
	}
	ds = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ds {
		goto ar
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dt
	if dt != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ar:
	du = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < du {
		goto as
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dv
	if dv != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
as:
	dw = 1
	hp = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[24])))
	if h == dx {
		aI = dw
		goto r
	}
	hq = m.G5
	if h == hq {
		goto at
	}
	hr = *(*int32)(unsafe.Add(a, uint32(h)+4))
	hs = m.G33
	if hr != hs {
		goto cK
	}
	ht = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if ht != 1 {
		goto at
	}
	ao = *(*int32)(unsafe.Add(a, uint32(h)+16))
	a0 = ao & 32
	dy = int32(uint32(ao)>>2) & 7
	if dy == 1 {
		goto cL
	}
	if dy != 2 {
		goto cM
	}
	if a0 == 0 {
		goto cN
	}
	if ao&64 != 0 {
		goto cO
	}
	dz = 28
cP:
	hu = int32(*(*uint16)(unsafe.Add(a, uint32(h+dz))))
	ap = hu
s:
	if ap == 58 {
		aI = dw
		goto r
	}
at:
	aI = 0
	goto r
ap:
	if dp == 0 {
		goto cQ
	}
	hm = *(*int32)(unsafe.Add(a, uint32(dp)+12))
	if hm != 0 {
		hn = Fn1275(m, w, D)
		a = m.M
		h = hn
		goto aq
	}
cQ:
	ho = Fn1276(m, w, D)
	a = m.M
	h = ho
	goto aq
cK:
	dD = 0
	hC = m.Env.PyObject_RichCompare(m, h, dx, int32(2))
	a = m.M
	dE = Fn1252(m, hC)
	a = m.M
	if dD <= dE {
		aI = dE
		goto r
	}
	aq = h
	ar = dD
	as = 355
	at = d
	goto v
cM:
	if a0 == 0 {
		goto cR
	}
	if ao&64 != 0 {
		goto cS
	}
	dB = 28
cT:
	dC = h + dB
cU:
	hB = *(*int32)(unsafe.Add(a, uint32(dC)))
	ap = hB
	goto s
cN:
	hy = *(*int32)(unsafe.Add(a, uint32(h)+28))
	hz = int32(*(*uint16)(unsafe.Add(a, uint32(hy))))
	ap = hz
	goto s
cL:
	if a0 == 0 {
		goto cV
	}
	if ao&64 != 0 {
		goto cW
	}
	dA = 28
cX:
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(h+dA))))
	ap = hv
	goto s
cO:
	dz = 20
	goto cP
cV:
	hw = *(*int32)(unsafe.Add(a, uint32(h)+28))
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(hw))))
	ap = hx
	goto s
cW:
	dA = 20
	goto cX
cR:
	hA = *(*int32)(unsafe.Add(a, uint32(h)+28))
	dC = hA
	goto cU
cS:
	dB = 20
	goto cT
cw:
	dG = 0 - dF
	goto cx
cr:
	dP = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < dP {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = dP + 1
cY:
	dQ = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = dQ
	hS = m.G1
	hT = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = b
	Q = m.Env.PyObject_VectorcallMethod(m, hT, c+56, int32(-2147483647), dQ)
	a = m.M
	dR = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < dR {
		goto au
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = dS
	if dS != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
au:
	if Q != 0 {
		goto cZ
	}
	n = 358
	i = d
	goto a
cs:
	hH = m.Env.PyObject_GetAttr(m, b, dJ)
	a = m.M
	l = hH
	goto ct
cu:
	dL = *(*int32)(unsafe.Add(a, uint32(l)+4))
	hI = m.G27
	hJ = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[18])))
	if dL != hI {
		goto c0
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if a1&1 == 0 {
		goto c1
	}
	dM = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dM {
		G = af
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = dM + 1
	G = af
	goto A
c0:
	hP = m.G25
	if dL != hP {
		goto c2
	}
	iq = *(*float64)(unsafe.Add(a, uint32(l)+8))
	hQ = m.Env.PyFloat_FromDouble(m, base.F64_add(iq, float64(1)))
	a = m.M
	ag = hQ
	goto k
c1:
	dN = a1 & 2
	dO = int32(uint32(a1) >> 3)
	if dO == 1 {
		goto bv
	}
	if dO != 2 {
		goto c3
	}
	im = int64(*(*uint32)(unsafe.Add(a, uint32(l)+16)))
	in = int64(*(*uint32)(unsafe.Add(a, uint32(l)+12)))
	eQ = im<<30 | in
	if dN != 0 {
		goto c4
	}
	eR = eQ
c5:
	hK = m.Env.PyLong_FromLongLong(m, eR+1)
	a = m.M
	ag = hK
	goto k
c3:
	hL = m.G27
	hM = *(*int32)(unsafe.Add(a, uint32(hL)+48))
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	hO = m.T0[hN].(func(*base.Module, int32, int32) int32)(m, l, af)
	a = m.M
	ag = hO
	goto k
c4:
	eR = 0 - eQ
	goto c5
c2:
	hR = m.Env.PyNumber_InPlaceAdd(m, l, af)
	a = m.M
	ag = hR
	goto k
cZ:
	dT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dT {
		goto av
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dU
	if dU != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
av:
	hU = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[16])))
	hV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dW = *(*int32)(unsafe.Add(a, uint32(hV)+72))
	if dW == 0 {
		goto c6
	}
	hW = m.T0[dW].(func(*base.Module, int32, int32) int32)(m, b, dV)
	a = m.M
	R = hW
c7:
	if R != 0 {
		goto c8
	}
	dX = m.G1
	Fn1193(m, dX+44770, 359, dX+2429)
	a = m.M
	eG = c
	a5 = Q
	goto G
c6:
	hX = m.Env.PyObject_GetAttr(m, b, dV)
	a = m.M
	R = hX
	goto c7
c8:
	hY = m.G1
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[18])))
	dY = 1
	S = Fn1259(m, R, hZ, dY, dY)
	a = m.M
	if S == 0 {
		I = R
		J = 359
		K = Q
		goto h
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dZ {
		goto aw
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = d0
	if d0 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aw:
	h0 = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[16])))
	h1 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d2 = *(*int32)(unsafe.Add(a, uint32(h1)+76))
	if d2 == 0 {
		goto c9
	}
	h2 = m.T0[d2].(func(*base.Module, int32, int32, int32) int32)(m, b, d1, S)
	a = m.M
	d3 = h2
da:
	d4 = 0
	if d4 <= d3 {
		goto db
	}
	o = S
	p = d4
	q = 359
	r = Q
	goto b
c9:
	h3 = m.Env.PyObject_SetAttr(m, b, d1, S)
	a = m.M
	d3 = h3
	goto da
db:
	d5 = *(*int32)(unsafe.Add(a, uint32(S)))
	if !(d5 <= 1073741823) {
		z = Q
		goto f
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = d6
	if d6 != 0 {
		z = Q
		goto f
	}
	d7 = S
	d8 = Q
	goto ag
by:
	ea = d9 + 1
	*(*int32)(unsafe.Add(a, uint32(z))) = ea
	a6 = ea
	aO = z
	aP = c
	a7 = z
	goto H
bw:
	ec = 0 - eb
	goto bx
bs:
	h8 = m.Env.PyObject_SetAttr(m, b, ef, G)
	a = m.M
	eh = h8
	goto bt
bu:
	ei = *(*int32)(unsafe.Add(a, uint32(G)))
	if !(ei <= 1073741823) {
		E = 0
		goto d
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ej
	a2 = 0
	if ej == a2 {
		a3 = G
		a4 = a2
		goto y
	}
	E = a2
	goto d
bp:
	ic = m.Env.PyObject_SetAttr(m, b, em, H)
	a = m.M
	eo = ic
	goto bq
br:
	eq = *(*int32)(unsafe.Add(a, uint32(H)))
	if !(eq <= 1073741823) {
		E = 1
		goto d
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = er
	es = 1
	if er != 0 {
		E = es
		goto d
	}
	a3 = H
	a4 = es
	goto y
bo:
	ex = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < ex {
		aB = E
		goto x
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ey
	if ey != 0 {
		aB = E
		goto x
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	aB = E
	goto x
}
func Fn4238(m *base.Module, l0 int32) int32 {
	var a, b int32
	a = m.G5
	b = Fn4239(m, l0, a, 1)
	return b
}
func Fn4319(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn4178(m, l0)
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
	Fn4311(m)
	a = m.M
	Fn4167(m, f5+12196, h, f5+843)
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
	fK = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[26])))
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
	fQ = Fn4308(m, l0, aw, b+28)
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
	Fn4196(m, hl, hm, hn, ho)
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
	Fn4167(m, eV+12176, 110, eV+843)
	a = m.M
	Fn4304(m, l1, b+20, b+24, b+16)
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
	e2 = Fn4308(m, l0, au, b+28)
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
	ez = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[26])))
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
	eE = Fn4308(m, l0, ao, b+28)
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
	Fn4196(m, gJ, al, am, an)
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
	Fn4151(m, a1)
	a = m.M
	Fn4151(m, a1)
	a = m.M
	Fn4151(m, a1)
	a = m.M
	dM = m.G1
	Fn4167(m, dM+12176, 111, dM+843)
	a = m.M
	Fn4304(m, l1, b+16, b+24, b+20)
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
	aO = Fn4204(m, N, aN)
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
	dR = Fn4308(m, l0, aO, b+28)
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
	dF = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[27])))
	if dF == 0 {
		goto bd
	}
	dG = m.G1
	dH = dF + -1
	*(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[27]))) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(dG+944772+dH<<2+712)))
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
	c1 = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[28])))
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
	c8 = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[29])))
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
	aA = Fn4163(m, aM, dh, di)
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
	dp = Fn4308(m, l0, aA, b+28)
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
	m.Env.PyErr_SetString(m, gc, ga+39036)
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
	ge = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[30])))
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
	cp = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[28])))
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
	cu = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[29])))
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
	ay = Fn4163(m, aL, cD, cE)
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
	cL = Fn4308(m, l0, ay, b+28)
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
	gC = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[31])))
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
	gO = m.Env.Py_EnterRecursiveCall(m, gN+14230)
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
	m.Env.PyErr_SetString(m, gS, gQ+53462)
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
	g4 = m.Env.Py_EnterRecursiveCall(m, g3+14230)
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
	m.Env.PyErr_SetString(m, g8, g6+53462)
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
	hx = m.Env.Py_EnterRecursiveCall(m, hw+14230)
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
	m.Env.PyErr_SetString(m, hB, hz+53462)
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
func Fn5854(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bS, fx, e, fy, bq, br, bT, fz, fA, aq, aX, fB, fC, fD, aY, bU int32
	var bs, bV, F, bW, aZ, fE, fF, fG, bX, bY, g, bZ, O, a0, Z, bt int32
	var b0, fH, bu, fI, aJ, b1, b2, fJ, fK, fL, b3, P, fM, b4, fN, b5 int32
	var fO, fP, Q, a1, b6, b7, fQ, fR, bv, bw, b8, b9, ca, cb, ay, aK int32
	var cc, cd, w, ce, cf, cg, ch, ci, fS, fT, cj, ck, cl, cm, cn, a2 int32
	var a3, fU, co, bx, fV, a4, by, a5, a6, cp, a7, c, aL, bz, bA, cq int32
	var cr, d, cs, aa, o, v, fW, fX, ct, fY, bB, cu, bC, cv, cw, bD int32
	var bE, cx, cy, fZ, f0, f1, cz, cA, az, cB, x, cC, cD, f2, f3, f4 int32
	var cE, cF, cG, f5, bF, a8, cH, ab, aM, cI, cJ, cK, a9, f, cL, cM int32
	var cN, f6, bG, f7, aN, cO, cP, f8, f9, ga, cQ, R, gb, gc, bH, bI int32
	var cR, cS, cT, cU, cV, aO, aA, cW, b, cX, cY, cZ, c0, aB, c1, c2 int32
	var gd, ge, c3, gf, c4, gg, gh, C, gi, gj, gk, gl, c5, c6, c7, c8 int32
	var c9, gm, da, gn, db, gp, gq, D, gr, gs, gt, gu, dc, dd, de, df int32
	var dg, gv, gw, gx, dh, gy, di, gz, gA, ac, dj, gB, gC, aC, dk, dl int32
	var dm, dn, do, gD, gE, dp, gF, gG, gH, dq, gI, dr, gJ, gK, G, ds int32
	var ba, dt, gL, gM, du, dv, gN, dw, gO, dx, gP, gQ, y, H, gR, gS int32
	var gT, gU, dy, dz, dA, dB, dC, gV, dD, gW, dE, gX, gY, I, dF, bb int32
	var dG, gZ, g0, dH, dI, g1, dJ, g2, dK, g3, g4, z, g5, g6, g7, g8 int32
	var dL, dM, dN, dO, dP, g9, dQ, ha, dR, hb, hc, E, dS, dT, dU, hd int32
	var he, aD, dV, bJ, dW, dX, dY, hf, dZ, d0, hg, d1, hh, d2, hi, hj int32
	var A, hk, hl, hm, hn, d3, d4, d5, d6, d7, ho, d8, hp, d9, hq, hr int32
	var J, ea, bc, eb, hs, ht, ec, ed, hu, ee, hv, ef, hw, hx, B, hy int32
	var hz, hA, hB, eg, eh, ei, ej, ek, el, hC, bK, hD, aP, em, en, hE int32
	var hF, hG, eo, K, hH, ep, hI, eq, hJ, hK, aE, hL, hM, bL, bM, er int32
	var es, et, eu, aQ, ev, aF, ew, aG, ex, ey, ez, eA, eB, eC, hN, eD int32
	var eE, eF, hO, bN, hP, aR, eG, eH, hQ, hR, hS, eI, L, hT, eJ, hU int32
	var eK, hV, hW, aH, eL, hX, hY, bO, bP, eM, eN, eO, eP, eQ, aS, aI int32
	var eR, bd, eS, eT, eU, eV, eW, eX, bQ, eY, eZ, hZ, ad, S, ae, af int32
	var ag, ah, ai, e0, e1, aT, aU, e2, p, q, r, s, t, u, e3, e4 int32
	var T, U, V, W, X, h, i, j, k, l, n, aj, ak, al, am, an int32
	var ao, e5, e6, be, bf, bg, bh, ar, e7, e8, e9, bR, fa, fb, fc, bi int32
	var bj, bk, bl, bm, bn, bo, fd, N, as, at, au, av, aw, ax, fe, ff int32
	var fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, ap, Y int32
	var bp, fu, fv, fw, aV, aW int32
	var h0 int64
	_, _ = fD, fG
	bS = 0
	fx = m.G0
	e = fx - 64
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = bS
	fy = m.G1
	h0 = *(*int64)(unsafe.Add(a, uint32(fy)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = h0
	if l3 == bS {
		goto L
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bq < 0 {
		goto e
	}
	if bq == 0 {
		goto L
	}
	switch l2 {
	case 0:
		goto M
	case 1:
		goto aJ
	default:
	}
aK:
	*(*int32)(unsafe.Add(a, uint32(e+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 1
	aZ = m.G1
	*(*int32)(unsafe.Add(a, uint32(e))) = aZ + 24818
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aZ + 3522
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aZ + 107829
	fE = m.G16
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	fG = m.Env.PyErr_Format(m, fF, aZ+107209, e)
	a = m.M
e:
	fw = m.G1
	Fn5720(m, fw+24796, 543, fw+1906)
	a = m.M
	aV = 0
	aW = e
h:
	m.G0 = aW + 64
	return aV
f:
	bp = *(*int32)(unsafe.Add(a, uint32(Y)+52))
	if bp == 0 {
		aV = ap
		aW = Y
		goto h
	}
	fu = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < fu {
		aV = ap
		aW = Y
		goto h
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = fv
	if fv != 0 {
		aV = ap
		aW = Y
		goto h
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
	aV = ap
	aW = Y
	goto h
aL:
	g = m.Env.PyList_New(m, int32(0))
	a = m.M
	if g != 0 {
		goto aM
	}
	fb = 547
	fc = bV
aN:
	bi = 0
	bj = fb
	bk = bi
	bl = fc
	bm = bi
	bn = bi
	bo = bi
p:
	fd = m.G1
	Fn5720(m, fd+24796, bj, fd+1906)
	a = m.M
	N = 0
	as = bk
	at = e
	au = bl
	av = bm
	aw = bn
	ax = bo
q:
	fe = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fe {
		goto N
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ff
	if ff != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
N:
	if g == 0 {
		goto r
	}
	fg = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fg {
		goto r
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fh
	if fh != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	if av == 0 {
		goto s
	}
	fi = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < fi {
		goto s
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = fj
	if fj != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
s:
	if aw == 0 {
		goto t
	}
	fk = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < fk {
		goto t
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = fl
	if fl != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
t:
	if as == 0 {
		goto u
	}
	fm = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < fm {
		goto u
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = fn
	if fn != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
u:
	if ax == 0 {
		goto v
	}
	fo = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < fo {
		goto v
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = fp
	if fp != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
v:
	if au == 0 {
		goto w
	}
	fq = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < fq {
		goto w
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = fr
	if fr != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
w:
	if N != 0 {
		goto aO
	}
	ap = 0
	Y = at
	goto f
aP:
	if aq == 0 {
		goto e
	}
	bX = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bX {
		goto e
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = bY
	if bY != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	goto e
x:
	bV = 0
	F = m.Env.PyList_New(m, bV)
	a = m.M
	if F != 0 {
		goto aL
	}
	bW = m.G1
	Fn5720(m, bW+24796, 546, bW+1906)
	a = m.M
	ap = 0
	Y = e
	goto f
L:
	if l2 != 1 {
		goto aK
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l1)))
	bU = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < bU {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = bU + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = aY
	bs = aY
	goto x
M:
	fz = m.G1
	fA = Fn5817(m, l3, l1+l2<<2, e+56, e+52, l2, bq, fz+24818)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(e)+52))
	if fA < 0 {
		goto aP
	}
	if l2 != 0 {
		bs = aq
		goto x
	}
	if aq != 0 {
		bs = aq
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(e+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = 1
	aX = m.G1
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = aX + 24818
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = aX + 3522
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = aX + 107829
	fB = m.G16
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	fD = m.Env.PyErr_Format(m, fC, aX+107209, e+32)
	a = m.M
	goto e
aJ:
	br = *(*int32)(unsafe.Add(a, uint32(l1)))
	bT = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < bT {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = bT + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = br
	goto M
aM:
	bZ = 0
	O = m.Env.PyList_New(m, bZ)
	a = m.M
	if O == 0 {
		fb = 548
		fc = bZ
		goto aN
	}
	a0 = 0
	Z = m.Env.PyList_New(m, a0)
	a = m.M
	if Z == 0 {
		bt = 0
		bj = 549
		bk = bt
		bl = a0
		bm = O
		bn = bt
		bo = bt
		goto p
	}
	b0 = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[33])))
	bu = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[34])))
	fI = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	aJ = m.Env.X_PyDict_GetItem_KnownHash(m, fH, bu, fI)
	a = m.M
	if aJ == 0 {
		goto aS
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < b1 {
		P = aJ
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = b1 + 1
	P = aJ
O:
	fM = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[35])))
	fN = *(*int32)(unsafe.Add(a, uint32(P)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(fN)+72))
	if b5 == 0 {
		goto aT
	}
	fO = m.T0[b5].(func(*base.Module, int32, int32) int32)(m, P, b4)
	a = m.M
	Q = fO
aU:
	if Q != 0 {
		goto aV
	}
	a1 = 0
	p = a1
	q = P
	r = a1
	s = a1
	t = a1
	u = 550
b:
	e3 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < e3 {
		T = p
		U = r
		V = s
		W = t
		X = u
		goto c
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = e4
	if e4 != 0 {
		T = p
		U = r
		V = s
		W = t
		X = u
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	T = p
	U = r
	V = s
	W = t
	X = u
c:
	h = T
	i = U
	j = V
	k = W
	l = X
	n = 0
a:
	if j == 0 {
		be = i
		bf = k
		bg = h
		bh = l
		ar = n
		goto y
	}
	aj = i
	ak = j
	al = k
	am = h
	an = l
	ao = n
g:
	e5 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < e5 {
		be = aj
		bf = al
		bg = am
		bh = an
		ar = ao
		goto y
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = e6
	if e6 != 0 {
		be = aj
		bf = al
		bg = am
		bh = an
		ar = ao
		goto y
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	be = aj
	bf = al
	bg = am
	bh = an
	ar = ao
y:
	if ar == 0 {
		goto z
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < e7 {
		goto z
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = e8
	if e8 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
z:
	e9 = m.G1
	Fn5720(m, e9+24796, bh, e9+1906)
	a = m.M
	N = 0
	as = be
	at = e
	au = bf
	av = O
	aw = Z
	ax = bg
	goto q
A:
	fa = 0
	bj = 550
	bk = fa
	bl = bR
	bm = O
	bn = Z
	bo = fa
	goto p
aS:
	b2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b2 == 0 {
		goto aW
	}
	fJ = m.G20
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fL = m.Env.PyErr_GivenExceptionMatches(m, b2, fK)
	a = m.M
	if fL == 0 {
		bR = a0
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aW:
	b3 = Fn5723(m, bu)
	a = m.M
	if b3 == 0 {
		bR = a0
		goto A
	}
	P = b3
	goto O
aT:
	fP = m.Env.PyObject_GetAttr(m, P, b4)
	a = m.M
	Q = fP
	goto aU
aV:
	b6 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < b6 {
		goto P
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = b7
	if b7 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
P:
	fQ = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	fR = m.G32
	if fQ == fR {
		goto aX
	}
	ay = 0
	aK = Q
	cc = e + 60
	cd = -2147483647
aY:
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = bs
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = ay
	w = Fn5718(m, aK, cc, cd)
	a = m.M
	if ay == 0 {
		goto B
	}
	ce = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ce {
		goto B
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = cf
	if cf != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
B:
	cg = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < cg {
		goto Q
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = ch
	if ch != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
Q:
	if w != 0 {
		goto aZ
	}
	bR = 0
	goto A
aX:
	bv = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	b8 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < b8 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = b8 + 1
a0:
	b9 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < b9 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = b9 + 1
a1:
	ca = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ca {
		goto R
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cb
	if cb != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
R:
	ay = bw
	aK = bv
	cc = e + 56
	cd = 2
	goto aY
aZ:
	ci = *(*int32)(unsafe.Add(a, uint32(w)+4))
	fS = m.G11
	if ci == fS {
		goto a2
	}
	fT = m.G13
	if ci != fT {
		goto a3
	}
a2:
	cj = *(*int32)(unsafe.Add(a, uint32(w)))
	if cj <= 1073741823 {
		goto a4
	}
	a7 = 0
	c = w
	aL = 0
C:
	bz = e + 60
	bA = 0
	cq = a7
	cr = bA
	d = bA
	cs = bA
a5:
	aa = cq
	o = cr
	v = cs
S:
	if aL != 0 {
		goto a6
	}
	fW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fX = m.G11
	ct = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if fW != fX {
		goto a7
	}
	if ct <= aa {
		goto i
	}
	fY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(fY+aa<<2)))
	cu = *(*int32)(unsafe.Add(a, uint32(bB)))
	if cu < 1073741824 {
		cw = cu
		bD = bB
		goto T
	}
	bE = bB
U:
	a9 = aa + 1
	f = bE
a8:
	if v == 0 {
		goto D
	}
	cL = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cL {
		goto D
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cM
	if cM != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
D:
	cN = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[33])))
	bG = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[36])))
	f7 = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	aN = m.Env.X_PyDict_GetItem_KnownHash(m, f6, bG, f7)
	a = m.M
	if aN == 0 {
		goto a9
	}
	cO = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < cO {
		R = aN
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = cO + 1
	R = aN
V:
	gb = *(*int32)(unsafe.Add(a, uint32(R)+4))
	gc = m.G32
	if gb == gc {
		goto ba
	}
	cV = -2147483647
	aO = R
	aA = 0
	cW = bz
bb:
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = aA
	b = Fn5718(m, aO, cW, cV)
	a = m.M
	if aA == 0 {
		goto E
	}
	cX = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cX {
		goto E
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = cY
	if cY != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
E:
	cZ = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < cZ {
		goto W
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = c0
	if c0 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
W:
	aB = 0
	if b == aB {
		e2 = aB
		goto X
	}
	if o == 0 {
		goto F
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < c1 {
		goto F
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = c2
	if c2 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
F:
	gd = m.G5
	if b == gd {
		aa = a9
		o = b
		v = f
		goto S
	}
	ge = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[37])))
	gf = *(*int32)(unsafe.Add(a, uint32(b)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(gf)+72))
	if c4 == 0 {
		goto bc
	}
	gg = m.T0[c4].(func(*base.Module, int32, int32) int32)(m, b, c3)
	a = m.M
	C = gg
bd:
	if C != 0 {
		goto be
	}
	aT = 554
	aU = aB
j:
	aj = f
	ak = c
	al = d
	am = b
	an = aT
	ao = aU
	goto g
X:
	aj = f
	ak = c
	al = d
	am = o
	an = 551
	ao = e2
	goto g
Y:
	e2 = 0
	goto X
d:
	e0 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < e0 {
		goto Z
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = e1
	if e1 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
Z:
	if ae != 0 {
		p = ad
		q = ae
		r = af
		s = ag
		t = ah
		u = ai
		goto b
	}
	T = ad
	U = af
	V = ag
	W = ah
	X = ai
	goto c
aa:
	if 1073741823 < by {
		a7 = a4
		c = a5
		aL = a6
		goto C
	}
	cp = by + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cp
	if cp != 0 {
		a7 = a4
		c = a5
		aL = a6
		goto C
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	a7 = a4
	c = a5
	aL = a6
	goto C
a3:
	cm = 550
	cn = 0
	a2 = m.Env.PyObject_GetIter(m, w)
	a = m.M
	if a2 != 0 {
		goto bf
	}
	a3 = 0
	ad = a3
	S = w
	ae = a3
	af = cn
	ag = a3
	ah = a3
	ai = cm
	goto d
a4:
	ck = cj + 1
	*(*int32)(unsafe.Add(a, uint32(w))) = ck
	cl = 0
	a4 = cl
	by = ck
	a5 = w
	a6 = cl
	goto aa
bf:
	fU = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	co = *(*int32)(unsafe.Add(a, uint32(fU)+112))
	if co == 0 {
		bx = 0
		ad = bx
		S = w
		ae = bx
		af = cn
		ag = a2
		ah = bx
		ai = cm
		goto d
	}
	fV = *(*int32)(unsafe.Add(a, uint32(w)))
	a4 = -1
	by = fV
	a5 = a2
	a6 = co
	goto aa
ab:
	h = b
	i = f
	j = c
	k = d
	l = 567
	n = H
	goto a
ac:
	h = b
	i = f
	j = c
	k = d
	l = 568
	n = H
	goto a
bg:
	h = b
	i = f
	j = c
	k = bd
	l = 569
	n = bQ
	goto a
bh:
	gm = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[38])))
	gn = *(*int32)(unsafe.Add(a, uint32(b)+4))
	db = *(*int32)(unsafe.Add(a, uint32(gn)+72))
	if db == 0 {
		goto bi
	}
	gp = m.T0[db].(func(*base.Module, int32, int32) int32)(m, b, da)
	a = m.M
	D = gp
bj:
	if D != 0 {
		goto bk
	}
	aT = 555
	aU = aB
	goto j
i:
	cz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cz {
		goto ad
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cA
	if cA != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ad:
	az = m.Env.PyNumber_Add(m, F, g)
	a = m.M
	if az != 0 {
		goto bl
	}
	bj = 572
	bk = v
	bl = d
	bm = O
	bn = Z
	bo = o
	goto p
a6:
	cx = m.T0[aL].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if cx != 0 {
		a9 = aa
		f = cx
		goto a8
	}
	cy = m.Env.PyErr_Occurred(m)
	a = m.M
	if cy == 0 {
		goto i
	}
	fZ = m.G15
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	f1 = Fn5742(m, cy, f0)
	a = m.M
	if f1 != 0 {
		goto bm
	}
	aj = v
	ak = c
	al = d
	am = o
	an = 550
	ao = 0
	goto g
T:
	*(*int32)(unsafe.Add(a, uint32(bD))) = cw + 1
	bE = bD
	goto U
a7:
	if ct <= aa {
		goto i
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c+16+aa<<2)))
	cv = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < cv {
		bE = bC
		goto U
	}
	cw = cv
	bD = bC
	goto T
bm:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto i
bl:
	cB = 0
	x = m.Env.PyNumber_Add(m, az, O)
	a = m.M
	if x == 0 {
		aj = v
		ak = az
		al = d
		am = o
		an = 572
		ao = cB
		goto g
	}
	cC = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cC {
		goto ae
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = cD
	if cD != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
ae:
	f2 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	f3 = m.G11
	if f2 != f3 {
		goto af
	}
	f4 = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, x)
	a = m.M
	if f4 == 0 {
		goto af
	}
	cE = *(*int32)(unsafe.Add(a, uint32(x)))
	if cE <= 1073741823 {
		goto bn
	}
	ab = x
G:
	aM = m.Env.PyNumber_Add(m, Z, ab)
	a = m.M
	if aM != 0 {
		goto bo
	}
	aj = v
	ak = ab
	al = d
	am = o
	an = 571
	ao = cB
	goto g
ag:
	if 1073741823 < bF {
		ab = a8
		goto G
	}
	cH = bF + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cH
	if cH != 0 {
		ab = a8
		goto G
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	ab = a8
	goto G
af:
	cG = m.Env.PySequence_List(m, x)
	a = m.M
	if cG != 0 {
		goto bp
	}
	p = o
	q = x
	r = v
	s = 0
	t = d
	u = 571
	goto b
bn:
	cF = cE + 1
	*(*int32)(unsafe.Add(a, uint32(x))) = cF
	bF = cF
	a8 = x
	goto ag
bp:
	f5 = *(*int32)(unsafe.Add(a, uint32(x)))
	bF = f5
	a8 = cG
	goto ag
bo:
	cI = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cI {
		goto ah
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cJ
	if cJ != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ah:
	cK = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < cK {
		N = aM
		as = v
		at = e
		au = d
		av = O
		aw = Z
		ax = o
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = cK + 1
	N = aM
	as = v
	at = e
	au = d
	av = O
	aw = Z
	ax = o
	goto q
a9:
	cP = m.Env.PyErr_Occurred(m)
	a = m.M
	if cP == 0 {
		goto bq
	}
	f8 = m.G20
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	ga = m.Env.PyErr_GivenExceptionMatches(m, cP, f9)
	a = m.M
	if ga == 0 {
		goto Y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bq:
	cQ = Fn5723(m, bG)
	a = m.M
	if cQ == 0 {
		goto Y
	}
	R = cQ
	goto V
ba:
	bH = *(*int32)(unsafe.Add(a, uint32(R)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(R)+12))
	cR = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < cR {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = cR + 1
br:
	cS = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < cS {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = cS + 1
bs:
	cT = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cT {
		goto ai
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cU
	if cU != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ai:
	cV = 2
	aO = bH
	aA = bI
	cW = e + 56
	goto bb
bc:
	gh = m.Env.PyObject_GetAttr(m, b, c3)
	a = m.M
	C = gh
	goto bd
be:
	gi = m.G26
	if C == gi {
		goto aj
	}
	gj = m.G14
	if C == gj {
		goto aj
	}
	gk = m.G5
	if C != gk {
		goto bt
	}
aj:
	gl = m.G26
	c7 = base.B2i32(C == gl)
bu:
	c8 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < c8 {
		goto ak
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = c9
	if c9 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ak:
	if c7 == 0 {
		aa = a9
		o = b
		v = f
		goto S
	}
	goto bh
bt:
	c5 = 0
	c6 = m.Env.PyObject_IsTrue(m, C)
	a = m.M
	if c5 <= c6 {
		c7 = c6
		goto bu
	}
	ad = b
	S = C
	ae = c5
	af = f
	ag = c
	ah = d
	ai = 554
	goto d
bi:
	gq = m.Env.PyObject_GetAttr(m, b, da)
	a = m.M
	D = gq
	goto bj
bk:
	gr = m.G26
	if D == gr {
		goto al
	}
	gs = m.G14
	if D == gs {
		goto al
	}
	gt = m.G5
	if D != gt {
		goto bv
	}
al:
	gu = m.G26
	de = base.B2i32(D == gu)
bw:
	df = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < df {
		goto am
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dg
	if dg != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
am:
	if de == 0 {
		goto k
	}
	gv = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[39])))
	if gw == 0 {
		goto an
	}
	gx = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[38])))
	gy = *(*int32)(unsafe.Add(a, uint32(b)+4))
	di = *(*int32)(unsafe.Add(a, uint32(gy)+72))
	if di == 0 {
		goto bx
	}
	gz = m.T0[di].(func(*base.Module, int32, int32) int32)(m, b, dh)
	a = m.M
	ac = gz
by:
	if ac != 0 {
		goto bz
	}
	aT = 556
	aU = aB
	goto j
bv:
	dc = 0
	dd = m.Env.PyObject_IsTrue(m, D)
	a = m.M
	if dc <= dd {
		de = dd
		goto bw
	}
	ad = b
	S = D
	ae = dc
	af = f
	ag = c
	ah = d
	ai = 555
	goto d
k:
	gN = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[40])))
	gO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dx = *(*int32)(unsafe.Add(a, uint32(gO)+72))
	if dx == 0 {
		goto bA
	}
	gP = m.T0[dx].(func(*base.Module, int32, int32) int32)(m, b, dw)
	a = m.M
	y = gP
bB:
	H = 0
	if y != 0 {
		goto bC
	}
	h = b
	i = f
	j = c
	k = d
	l = 560
	n = H
	goto a
an:
	gH = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[38])))
	gI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(gI)+72))
	if dr == 0 {
		goto bD
	}
	gJ = m.T0[dr].(func(*base.Module, int32, int32) int32)(m, b, dq)
	a = m.M
	G = gJ
bE:
	if G != 0 {
		goto bF
	}
	aT = 559
	aU = aB
	goto j
bx:
	gA = m.Env.PyObject_GetAttr(m, b, dh)
	a = m.M
	ac = gA
	goto by
bz:
	dj = 556
	gB = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[41])))
	aC = Fn5715(m, gC)
	a = m.M
	if aC == 0 {
		ad = b
		S = ac
		ae = 0
		af = f
		ag = c
		ah = d
		ai = dj
		goto d
	}
	dk = m.Env.PyObject_IsInstance(m, ac, aC)
	a = m.M
	if dk == -1 {
		ad = b
		S = ac
		ae = aC
		af = f
		ag = c
		ah = d
		ai = dj
		goto d
	}
	dl = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dl {
		goto ao
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dm
	if dm != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ao:
	dn = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dn {
		goto ap
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = do
	if do != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
ap:
	if dk != 0 {
		goto an
	}
	gD = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[42])))
	dp = 0
	gF = m.G12
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	Fn5753(m, gG, gE, dp)
	a = m.M
	aT = 556
	aU = dp
	goto j
bD:
	gK = m.Env.PyObject_GetAttr(m, b, dq)
	a = m.M
	G = gK
	goto bE
bF:
	ds = *(*int32)(unsafe.Add(a, uint32(F)+16))
	ba = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if ds <= ba {
		goto aq
	}
	if ba <= ds>>1 {
		goto aq
	}
	dt = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dt {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = dt + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = ba + 1
	gL = *(*int32)(unsafe.Add(a, uint32(F)+12))
	*(*int32)(unsafe.Add(a, uint32(gL+ba<<2))) = G
bH:
	du = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < du {
		goto k
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dv
	if dv != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto k
aq:
	gM = m.Env.PyList_Append(m, F, G)
	a = m.M
	if gM != -1 {
		goto bH
	}
	p = b
	q = G
	r = f
	s = c
	t = d
	u = 559
	goto b
bA:
	gQ = m.Env.PyObject_GetAttr(m, b, dw)
	a = m.M
	y = gQ
	goto bB
bC:
	gR = m.G26
	if y == gR {
		goto ar
	}
	gS = m.G14
	if y == gS {
		goto ar
	}
	gT = m.G5
	if y != gT {
		goto bI
	}
ar:
	gU = m.G26
	dA = base.B2i32(y == gU)
bJ:
	dB = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dB {
		goto as
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dC
	if dC != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
as:
	if dA == 0 {
		goto l
	}
	gV = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[40])))
	gW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dE = *(*int32)(unsafe.Add(a, uint32(gW)+72))
	if dE == 0 {
		goto bK
	}
	gX = m.T0[dE].(func(*base.Module, int32, int32) int32)(m, b, dD)
	a = m.M
	I = gX
bL:
	if I != 0 {
		goto bM
	}
	h = b
	i = f
	j = c
	k = d
	l = 561
	n = H
	goto a
bI:
	dy = m.Env.PyObject_IsTrue(m, y)
	a = m.M
	if 0 <= dy {
		dA = dy
		goto bJ
	}
	dz = 560
	if y != 0 {
		p = b
		q = y
		r = f
		s = c
		t = d
		u = dz
		goto b
	}
	T = b
	U = f
	V = c
	W = d
	X = dz
	goto c
l:
	g1 = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[43])))
	g2 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(g2)+72))
	if dK == 0 {
		goto bN
	}
	g3 = m.T0[dK].(func(*base.Module, int32, int32) int32)(m, b, dJ)
	a = m.M
	z = g3
bO:
	if z != 0 {
		goto bP
	}
	h = b
	i = f
	j = c
	k = d
	l = 562
	n = H
	goto a
bK:
	gY = m.Env.PyObject_GetAttr(m, b, dD)
	a = m.M
	I = gY
	goto bL
bM:
	dF = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bb = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if dF <= bb {
		goto at
	}
	if bb <= dF>>1 {
		goto at
	}
	dG = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dG {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = dG + 1
bQ:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bb + 1
	gZ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(gZ+bb<<2))) = I
bR:
	dH = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dH {
		goto l
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dI
	if dI != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	goto l
at:
	g0 = m.Env.PyList_Append(m, g, I)
	a = m.M
	if g0 != -1 {
		goto bR
	}
	p = b
	q = I
	r = f
	s = c
	t = d
	u = 561
	goto b
bN:
	g4 = m.Env.PyObject_GetAttr(m, b, dJ)
	a = m.M
	z = g4
	goto bO
bP:
	g5 = m.G26
	if z == g5 {
		goto au
	}
	g6 = m.G14
	if z == g6 {
		goto au
	}
	g7 = m.G5
	if z != g7 {
		goto bS
	}
au:
	g8 = m.G26
	dN = base.B2i32(z == g8)
bT:
	dO = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dO {
		goto av
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dP
	if dP != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
av:
	if dN == 0 {
		goto m
	}
	g9 = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[43])))
	ha = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(ha)+72))
	if dR == 0 {
		goto bU
	}
	hb = m.T0[dR].(func(*base.Module, int32, int32) int32)(m, b, dQ)
	a = m.M
	E = hb
bV:
	dS = 563
	if E == 0 {
		h = b
		i = f
		j = c
		k = d
		l = dS
		n = H
		goto a
	}
	dT = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dT {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = dT + 1
bW:
	dU = 0
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = dU
	hd = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = E
	aD = m.Env.PyObject_VectorcallMethod(m, he, e+56, int32(-2147483647), dU)
	a = m.M
	dV = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dV {
		goto H
	}
	bJ = dV + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bJ
	if bJ != 0 {
		dX = bJ
		goto bX
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	dW = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dW {
		goto H
	}
	dX = dW
bX:
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dY
	if dY != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
H:
	if aD == 0 {
		h = b
		i = f
		j = c
		k = d
		l = dS
		n = H
		goto a
	}
	hf = m.Env.PyList_Extend(m, g, aD)
	a = m.M
	if hf != -1 {
		goto bY
	}
	p = b
	q = aD
	r = f
	s = c
	t = d
	u = 563
	goto b
bS:
	dL = m.Env.PyObject_IsTrue(m, z)
	a = m.M
	if 0 <= dL {
		dN = dL
		goto bT
	}
	dM = 562
	if z != 0 {
		p = b
		q = z
		r = f
		s = c
		t = d
		u = dM
		goto b
	}
	T = b
	U = f
	V = c
	W = d
	X = dM
	goto c
m:
	hg = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[45])))
	hh = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d2 = *(*int32)(unsafe.Add(a, uint32(hh)+72))
	if d2 == 0 {
		goto bZ
	}
	hi = m.T0[d2].(func(*base.Module, int32, int32) int32)(m, b, d1)
	a = m.M
	A = hi
b0:
	if A != 0 {
		goto b1
	}
	h = b
	i = f
	j = c
	k = d
	l = 564
	n = H
	goto a
bU:
	hc = m.Env.PyObject_GetAttr(m, b, dQ)
	a = m.M
	E = hc
	goto bV
bY:
	dZ = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dZ {
		goto m
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = d0
	if d0 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	goto m
bZ:
	hj = m.Env.PyObject_GetAttr(m, b, d1)
	a = m.M
	A = hj
	goto b0
b1:
	hk = m.G26
	if A == hk {
		goto aw
	}
	hl = m.G14
	if A == hl {
		goto aw
	}
	hm = m.G5
	if A != hm {
		goto b2
	}
aw:
	hn = m.G26
	d5 = base.B2i32(A == hn)
b3:
	d6 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < d6 {
		goto ax
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = d7
	if d7 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ax:
	if d5 == 0 {
		goto n
	}
	ho = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[45])))
	hp = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d9 = *(*int32)(unsafe.Add(a, uint32(hp)+72))
	if d9 == 0 {
		goto b4
	}
	hq = m.T0[d9].(func(*base.Module, int32, int32) int32)(m, b, d8)
	a = m.M
	J = hq
b5:
	if J != 0 {
		goto b6
	}
	h = b
	i = f
	j = c
	k = d
	l = 565
	n = H
	goto a
b2:
	d3 = m.Env.PyObject_IsTrue(m, A)
	a = m.M
	if 0 <= d3 {
		d5 = d3
		goto b3
	}
	d4 = 564
	if A != 0 {
		p = b
		q = A
		r = f
		s = c
		t = d
		u = d4
		goto b
	}
	T = b
	U = f
	V = c
	W = d
	X = d4
	goto c
n:
	hu = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[46])))
	hv = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(hv)+72))
	if ef == 0 {
		goto b7
	}
	hw = m.T0[ef].(func(*base.Module, int32, int32) int32)(m, b, ee)
	a = m.M
	B = hw
b8:
	if B != 0 {
		goto b9
	}
	h = b
	i = f
	j = c
	k = d
	l = 566
	n = H
	goto a
b4:
	hr = m.Env.PyObject_GetAttr(m, b, d8)
	a = m.M
	J = hr
	goto b5
b6:
	ea = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bc = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if ea <= bc {
		goto ay
	}
	if bc <= ea>>1 {
		goto ay
	}
	eb = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < eb {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = eb + 1
ca:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bc + 1
	hs = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(hs+bc<<2))) = J
cb:
	ec = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ec {
		goto n
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ed
	if ed != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto n
ay:
	ht = m.Env.PyList_Append(m, g, J)
	a = m.M
	if ht != -1 {
		goto cb
	}
	p = b
	q = J
	r = f
	s = c
	t = d
	u = 565
	goto b
b7:
	hx = m.Env.PyObject_GetAttr(m, b, ee)
	a = m.M
	B = hx
	goto b8
b9:
	hy = m.G26
	if B == hy {
		goto az
	}
	hz = m.G14
	if B == hz {
		goto az
	}
	hA = m.G5
	if B != hA {
		goto cc
	}
az:
	hB = m.G26
	ei = base.B2i32(B == hB)
cd:
	ej = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ej {
		goto aA
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ek
	if ek != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aA:
	if ei == 0 {
		goto o
	}
	el = m.G1
	hC = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[33])))
	bK = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[47])))
	hD = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	aP = m.Env.X_PyDict_GetItem_KnownHash(m, hC, bK, hD)
	a = m.M
	if aP == 0 {
		goto ce
	}
	em = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < em {
		K = aP
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = em + 1
	K = aP
aB:
	hH = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[46])))
	hI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	eq = *(*int32)(unsafe.Add(a, uint32(hI)+72))
	if eq == 0 {
		goto cf
	}
	hJ = m.T0[eq].(func(*base.Module, int32, int32) int32)(m, b, ep)
	a = m.M
	aE = hJ
cg:
	if aE != 0 {
		goto ch
	}
	ad = b
	S = K
	ae = 0
	af = f
	ag = c
	ah = d
	ai = 567
	goto d
cc:
	eg = m.Env.PyObject_IsTrue(m, B)
	a = m.M
	if 0 <= eg {
		ei = eg
		goto cd
	}
	eh = 566
	if B != 0 {
		p = b
		q = B
		r = f
		s = c
		t = d
		u = eh
		goto b
	}
	T = b
	U = f
	V = c
	W = d
	X = eh
	goto c
o:
	eF = m.G1
	hO = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[33])))
	bN = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[48])))
	hP = *(*int32)(unsafe.Add(a, uint32(bN)+12))
	aR = m.Env.X_PyDict_GetItem_KnownHash(m, hO, bN, hP)
	a = m.M
	if aR == 0 {
		goto ci
	}
	eG = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eG {
		L = aR
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = eG + 1
	L = aR
aC:
	hT = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[49])))
	hU = *(*int32)(unsafe.Add(a, uint32(b)+4))
	eK = *(*int32)(unsafe.Add(a, uint32(hU)+72))
	if eK == 0 {
		goto cj
	}
	hV = m.T0[eK].(func(*base.Module, int32, int32) int32)(m, b, eJ)
	a = m.M
	aH = hV
ck:
	eL = 568
	if aH != 0 {
		goto cl
	}
	h = b
	i = f
	j = c
	k = d
	l = eL
	n = L
	goto a
ce:
	en = m.Env.PyErr_Occurred(m)
	a = m.M
	if en == 0 {
		goto cm
	}
	hE = m.G20
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	hG = m.Env.PyErr_GivenExceptionMatches(m, en, hF)
	a = m.M
	if hG == 0 {
		goto ab
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cm:
	eo = Fn5723(m, bK)
	a = m.M
	if eo == 0 {
		goto ab
	}
	K = eo
	goto aB
cf:
	hK = m.Env.PyObject_GetAttr(m, b, ep)
	a = m.M
	aE = hK
	goto cg
ch:
	hL = *(*int32)(unsafe.Add(a, uint32(K)+4))
	hM = m.G32
	if hL == hM {
		goto cn
	}
	aQ = K
	ev = -2147483647
	aF = 0
	ew = bz
co:
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = aE
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = aF
	aG = Fn5718(m, aQ, ew, ev)
	a = m.M
	if aF == 0 {
		goto I
	}
	ex = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ex {
		goto I
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = ey
	if ey != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
I:
	ez = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < ez {
		goto aD
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = eA
	if eA != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aD:
	eB = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eB {
		goto aE
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eC
	if eC != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
aE:
	if aG != 0 {
		goto cp
	}
	T = b
	U = f
	V = c
	W = d
	X = 567
	goto c
cn:
	bL = *(*int32)(unsafe.Add(a, uint32(K)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(K)+12))
	er = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < er {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = er + 1
cq:
	es = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < es {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = es + 1
cr:
	et = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < et {
		goto aF
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = eu
	if eu != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aF:
	aQ = bL
	ev = 2
	aF = bM
	ew = e + 56
	goto co
cp:
	hN = m.Env.PyList_Extend(m, Z, aG)
	a = m.M
	if hN == -1 {
		p = b
		q = aG
		r = f
		s = c
		t = d
		u = 567
		goto b
	}
	eD = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < eD {
		goto o
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = eE
	if eE != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	goto o
ci:
	eH = m.Env.PyErr_Occurred(m)
	a = m.M
	if eH == 0 {
		goto cs
	}
	hQ = m.G20
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	hS = m.Env.PyErr_GivenExceptionMatches(m, eH, hR)
	a = m.M
	if hS == 0 {
		goto ac
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cs:
	eI = Fn5723(m, bN)
	a = m.M
	if eI == 0 {
		goto ac
	}
	L = eI
	goto aC
cj:
	hW = m.Env.PyObject_GetAttr(m, b, eJ)
	a = m.M
	aH = hW
	goto ck
cl:
	hX = *(*int32)(unsafe.Add(a, uint32(L)+4))
	hY = m.G32
	if hX == hY {
		goto ct
	}
	eQ = -2147483647
	aS = L
	aI = 0
	eR = bz
cu:
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = aH
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = aI
	bd = Fn5718(m, aS, eR, eQ)
	a = m.M
	if aI == 0 {
		goto J
	}
	eS = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < eS {
		goto J
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = eT
	if eT != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
J:
	eU = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eU {
		goto aG
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = eV
	if eV != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aG:
	eW = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eW {
		goto aH
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = eX
	if eX != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aH:
	bQ = 0
	if bd == bQ {
		h = b
		i = f
		j = c
		k = d
		l = eL
		n = bQ
		goto a
	}
	if d == 0 {
		goto K
	}
	eY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eY {
		goto K
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eZ
	if eZ != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
K:
	hZ = m.Env.PyList_Extend(m, O, bd)
	a = m.M
	if hZ != -1 {
		cq = a9
		cr = b
		d = bd
		cs = f
		goto a5
	}
	goto bg
ct:
	bO = *(*int32)(unsafe.Add(a, uint32(L)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(L)+12))
	eM = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < eM {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = eM + 1
cv:
	eN = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < eN {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = eN + 1
cw:
	eO = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < eO {
		goto aI
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = eP
	if eP != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aI:
	eQ = 2
	aS = bO
	aI = bP
	eR = e + 56
	goto cu
aO:
	fs = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fs {
		ap = N
		Y = at
		goto f
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ft
	if ft != 0 {
		ap = N
		Y = at
		goto f
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	ap = N
	Y = at
	goto f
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
	hG = *(*int64)(unsafe.Add(a, uint32(fE)+uint32(_consts[50])))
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
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bt + 107829
	fM = m.G16
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	fO = m.Env.PyErr_Format(m, fN, bt+107209, c)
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
	dy = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[54])))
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
	gs = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[51])))
	b6 = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[55])))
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
	dr = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[56])))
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
	gk = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[51])))
	b3 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[53])))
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
	fS = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[51])))
	bV = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[53])))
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
	fZ = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[51])))
	bY = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[57])))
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
	cF = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[58])))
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
	fK = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[51])))
	bU = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[52])))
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
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = br + 107829
	fH = m.G16
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	fJ = m.Env.PyErr_Format(m, fI, br+107209, c+32)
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
	cU = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[59])))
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
	gf = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[51])))
	b2 = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[52])))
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
	dA = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[60])))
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
	dC = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[61])))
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
	dE = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[62])))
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
	dG = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[63])))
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
	dI = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[64])))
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
	dK = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[65])))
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
	dM = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[66])))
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
	dO = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[67])))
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
	dQ = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[68])))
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
	dS = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[69])))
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
	dU = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[70])))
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
	dW = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[71])))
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
	dY = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[72])))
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
	d0 = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[73])))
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
	d3 = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[74])))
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
	ap = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[75])))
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
func Fn6856(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g9, b, dt, ha, aY, du, ce, dv, cf, dw, cg, hb, hc, ch, dx, ci int32
	var dy, aZ, hd, he, hf, cj, hg, hh, dz, ck, cl, dA, hi, dB, dC, cm int32
	var N, O, hj, hk, hl, hm, dD, hn, dE, G, k, ho, dF, hp, hq, f int32
	var dG, hr, dH, hs, dI, ht, hu, d, dJ, hv, dK, hw, dL, hx, hy, H int32
	var dM, dN, P, a0, Q, dO, dP, hz, dQ, hA, dR, hB, hC, j, dS, hD int32
	var a1, R, dT, dU, dV, dW, cn, l, dX, p, hE, hF, dY, hG, hH, hI int32
	var a2, co, dZ, d0, d1, d2, d3, aH, d4, d5, cp, cq, cr, hJ, hK, cs int32
	var d6, hL, hM, ct, d7, hN, hO, cu, I, d8, d9, ea, eb, hP, ec, hQ int32
	var ed, hR, hS, z, hT, ee, hU, ef, hV, hW, t, A, eg, eh, ei, hX int32
	var cv, hY, aI, ej, ek, hZ, h0, h1, el, u, h2, em, h3, en, h4, h5 int32
	var S, cw, B, h6, h7, cx, cy, eo, ep, eq, er, es, aJ, T, et, eu int32
	var U, ev, ew, ex, ey, ez, eA, cz, C, eB, eC, eD, eE, cA, D, aK int32
	var eF, eG, eH, eI, h8, eJ, h9, eK, ia, ib, eL, eM, n, q, eN, c int32
	var ic, id, eO, eP, eQ, ie, ig, eR, i, eS, eT, eU, ih, ii, eV, eW int32
	var a3, eX, ij, cB, a4, eY, ik, eZ, cC, e0, e1, aL, il, im, in, io int32
	var cD, e2, e3, e4, ip, iq, ir, a5, e5, a6, e6, cE, e7, e8, e9, fa int32
	var cF, aM, aN, aO, fb, fc, o, fd, fe, is, it, a7, J, ff, iu, V int32
	var iv, aP, fg, iw, ix, cG, fh, fi, fj, fk, fl, fm, e, g, h, fn int32
	var iy, iz, v, fo, fp, iA, iB, iC, iD, fq, fr, fs, ft, fu, fv, fw int32
	var fx, fy, iE, iF, iG, iH, fz, fA, fB, fC, fD, fE, iI, iJ, E, iK int32
	var iL, cH, cI, fF, fG, fH, fI, aQ, fJ, cJ, fK, w, fL, fM, fN, fO int32
	var cK, x, cL, fP, fQ, iM, fR, iN, fS, iO, iP, fT, fU, fV, fW, W int32
	var X, Y, r, fX, iQ, iR, aR, fY, fZ, f0, f1, iS, iT, iU, aS, f2 int32
	var Z, aa, ab, ac, ad, ae, af, ag, ah, ai, a8, cM, cN, f3, f4, iV int32
	var iW, iX, iY, iZ, f5, s, cO, cP, aT, a9, ba, bb, f6, f7, f8, f9 int32
	var bc, cQ, cR, ga, gb, gc, gd, ge, cS, gf, gg, gh, gi, gj, gk, gl int32
	var gm, gn, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, cT, bn, aj, bo int32
	var bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, gp, gq, cU, cV int32
	var cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, ak, al, am, an int32
	var ao, ap, aq, ar, as, at, au, av, aw, ax, gr, gs, bB, bC, bD, bE int32
	var bF, bG, bH, bI, bJ, bK, bL, K, bM, gt, gu, c8, c9, da, db, dc int32
	var dd, de, df, dg, dh, di, dj, bN, bO, bP, bQ, bR, bS, bT, bU, bV int32
	var bW, bX, bY, gv, gw, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, L int32
	var gx, gy, gz, gA, dk, dl, dm, dn, do, dp, dq, dr, ds, gB, gC, gD int32
	var gE, gF, gG, gH, gI, gJ, aU, ay, az, aA, aB, aC, aD, aE, aF, aG int32
	var gK, gL, gM, gN, gO, gP, gQ, gR, gS, gT, gU, gV, gW, gX, gY, gZ int32
	var y, F, b9, g0, g1, ca, g2, g3, aV, cb, i0, i1, i2, cc, g4, g5 int32
	var cd, g6, g7, g8, aW, aX int32
	var i3 int64
	_, _, _, _, _ = hf, io, ir, iZ, i2
	g9 = m.G0
	b = g9 - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 0
	dt = m.G1
	ha = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ha
	i3 = *(*int64)(unsafe.Add(a, uint32(dt)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = i3
	if l3 == 0 {
		goto H
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aY < 0 {
		goto e
	}
	if aY == 0 {
		goto H
	}
	du = l1 + l2<<2
	switch l2 {
	case 0:
		goto aE
	case 1:
		goto I
	case 2:
		goto aF
	default:
	}
aG:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	aZ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aZ + 4791
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aZ + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aZ + 29282
	hd = m.G16
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	hf = m.Env.PyErr_Format(m, he, aZ+107209, b+48)
	a = m.M
f:
	cd = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if cd == 0 {
		goto q
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < g6 {
		goto q
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = g7
	if g7 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
q:
	g8 = m.G1
	Fn6255(m, g8+4759, 1985, g8+2714)
	a = m.M
	aW = b
	aX = 0
g:
	m.G0 = aW + 128
	return aX
e:
	cc = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if cc == 0 {
		goto f
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < g4 {
		goto f
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = g5
	if g5 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
	goto f
d:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	cb = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cb + 4791
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cb + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cb + 29282
	i0 = m.G16
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	i2 = m.Env.PyErr_Format(m, i1, cb+107209, b+80)
	a = m.M
	goto e
aH:
	aV = N + 2
	goto d
aI:
	aV = N + 3
	goto d
h:
	hn = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[78])))
	G = *(*int32)(unsafe.Add(a, uint32(b)+124))
	k = *(*int32)(unsafe.Add(a, uint32(b)+120))
	ho = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(ho)+72))
	if dF == 0 {
		goto aJ
	}
	hp = m.T0[dF].(func(*base.Module, int32, int32) int32)(m, k, dE)
	a = m.M
	f = hp
aK:
	if f != 0 {
		goto aL
	}
	dG = m.G1
	Fn6255(m, dG+4759, 1986, dG+2714)
	a = m.M
	y = b
	F = 0
i:
	b9 = *(*int32)(unsafe.Add(a, uint32(y)+120))
	if b9 == 0 {
		goto r
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < g0 {
		goto r
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = g1
	if g1 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
r:
	ca = *(*int32)(unsafe.Add(a, uint32(y)+124))
	if ca == 0 {
		aW = y
		aX = F
		goto g
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < g2 {
		aW = y
		aX = F
		goto g
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = g3
	if g3 != 0 {
		aW = y
		aX = F
		goto g
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
	aW = y
	aX = F
	goto g
J:
	dz = (2 - l2) & 3
	if dz == 0 {
		cm = l2
		goto aM
	}
	ck = l2
	cl = b + 120 + l2<<2
	dA = dz
aN:
	hi = *(*int32)(unsafe.Add(a, uint32(cl)))
	if hi == 0 {
		aV = ck
		goto d
	}
	dB = ck + 1
	dC = dA + -1
	if dC != 0 {
		ck = dB
		cl = cl + 4
		dA = dC
		goto aN
	}
	cm = dB
aM:
	if uint32(l2+1) < 3 {
		goto h
	}
	N = cm
	O = b + 120 + cm<<2
aO:
	hj = *(*int32)(unsafe.Add(a, uint32(O)))
	if hj == 0 {
		aV = N
		goto d
	}
	hk = *(*int32)(unsafe.Add(a, uint32(O+4)))
	if hk != 0 {
		goto aP
	}
	aV = N + 1
	goto d
aE:
	cj = 0
	hg = m.G1
	hh = Fn6687(m, l3, du, b+104, cj, b+120, l2, aY, hg+4791, cj)
	a = m.M
	if hh < cj {
		goto e
	}
	goto J
H:
	if l2 != 2 {
		goto aG
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l1)))
	dx = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < dx {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = dx + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dy = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < dy {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = dy + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ci
	goto h
I:
	cf = *(*int32)(unsafe.Add(a, uint32(l1)))
	dw = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < dw {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = dw + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cf
	cg = 0
	hb = m.G1
	hc = Fn6687(m, l3, du, b+104, cg, b+120, l2, aY, hb+4791, cg)
	a = m.M
	if hc < cg {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto J
aF:
	ce = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < dv {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = dv + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ce
	goto I
aP:
	hl = *(*int32)(unsafe.Add(a, uint32(O+8)))
	if hl == 0 {
		goto aH
	}
	hm = *(*int32)(unsafe.Add(a, uint32(O+12)))
	if hm == 0 {
		goto aI
	}
	dD = N + 4
	if dD != 2 {
		N = dD
		O = O + 16
		goto aO
	}
	goto h
aJ:
	hq = m.Env.PyObject_GetAttr(m, k, dE)
	a = m.M
	f = hq
	goto aK
aL:
	hr = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[79])))
	hs = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dI = *(*int32)(unsafe.Add(a, uint32(hs)+72))
	if dI == 0 {
		goto aU
	}
	ht = m.T0[dI].(func(*base.Module, int32, int32) int32)(m, f, dH)
	a = m.M
	d = ht
aV:
	if d != 0 {
		goto aW
	}
	dJ = 0
	a9 = dJ
	ba = 1988
	bb = dJ
s:
	dk = a9
	dl = 0
	dm = ba
	dn = bb
K:
	do = dk
	dp = dl
	dq = dm
	dr = dn
	ds = 0
L:
	gB = 0
	gC = do
	gD = dp
	gE = gB
	gF = dq
	gG = dr
	gH = ds
	gI = gB
aX:
	gJ = m.G1
	Fn6255(m, gJ+4759, gF, gJ+2714)
	a = m.M
	aU = f
	ay = b
	az = gC
	aA = gD
	aB = gE
	aC = 0
	aD = d
	aE = gG
	aF = gH
	aG = gI
M:
	gK = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < gK {
		goto N
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = gL
	if gL != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
N:
	if aD == 0 {
		goto t
	}
	gM = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < gM {
		goto t
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = gN
	if gN != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
t:
	if az == 0 {
		goto u
	}
	gO = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < gO {
		goto u
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = gP
	if gP != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
u:
	if aE == 0 {
		goto v
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < gQ {
		goto v
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = gR
	if gR != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
v:
	if aA == 0 {
		goto w
	}
	gS = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < gS {
		goto w
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = gT
	if gT != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
w:
	if aF == 0 {
		goto x
	}
	gU = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < gU {
		goto x
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = gV
	if gV != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
x:
	if aB == 0 {
		goto y
	}
	gW = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < gW {
		goto y
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = gX
	if gX != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
y:
	if aG == 0 {
		y = ay
		F = aC
		goto i
	}
	gY = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < gY {
		y = ay
		F = aC
		goto i
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = gZ
	if gZ != 0 {
		y = ay
		F = aC
		goto i
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	y = ay
	F = aC
	goto i
aU:
	hu = m.Env.PyObject_GetAttr(m, f, dH)
	a = m.M
	d = hu
	goto aV
O:
	dk = j
	dl = gA
	dm = 1990
	dn = 0
	goto K
j:
	if L == 0 {
		goto z
	}
	gx = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < gx {
		goto z
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = gy
	if gy != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
z:
	gz = m.G1
	Fn6255(m, gz+4759, b5, gz+2714)
	a = m.M
	aU = bZ
	ay = b0
	az = b1
	aA = b2
	aB = b3
	aC = 0
	aD = b4
	aE = b6
	aF = b7
	aG = b8
	goto M
P:
	gv = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < gv {
		bZ = bN
		b0 = bO
		b1 = bQ
		b2 = bR
		b3 = bS
		b4 = bT
		b5 = bU
		b6 = bV
		b7 = bW
		b8 = bX
		L = bY
		goto j
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = gw
	if gw != 0 {
		bZ = bN
		b0 = bO
		b1 = bQ
		b2 = bR
		b3 = bS
		b4 = bT
		b5 = bU
		b6 = bV
		b7 = bW
		b8 = bX
		L = bY
		goto j
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
	bZ = bN
	b0 = bO
	b1 = bQ
	b2 = bR
	b3 = bS
	b4 = bT
	b5 = bU
	b6 = bV
	b7 = bW
	b8 = bX
	L = bY
	goto j
Q:
	if da == 0 {
		bZ = c8
		b0 = c9
		b1 = db
		b2 = dc
		b3 = dd
		b4 = de
		b5 = df
		b6 = dg
		b7 = dh
		b8 = di
		L = dj
		goto j
	}
	bN = c8
	bO = c9
	bP = da
	bQ = db
	bR = dc
	bS = dd
	bT = de
	bU = df
	bV = dg
	bW = dh
	bX = di
	bY = dj
	goto P
k:
	if K == 0 {
		goto A
	}
	gt = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < gt {
		goto A
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = gu
	if gu != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
A:
	c8 = bB
	c9 = bD
	da = bG
	db = bE
	dc = bF
	dd = bC
	de = bI
	df = bJ
	dg = bK
	dh = bL
	di = bH
	dj = bM
	goto Q
l:
	gr = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < gr {
		bB = ak
		bC = al
		bD = an
		bE = ao
		bF = ap
		bG = aq
		bH = ar
		bI = as
		bJ = at
		bK = au
		bL = av
		K = aw
		bM = ax
		goto k
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = gs
	if gs != 0 {
		bB = ak
		bC = al
		bD = an
		bE = ao
		bF = ap
		bG = aq
		bH = ar
		bI = as
		bJ = at
		bK = au
		bL = av
		K = aw
		bM = ax
		goto k
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	bB = ak
	bC = al
	bD = an
	bE = ao
	bF = ap
	bG = aq
	bH = ar
	bI = as
	bJ = at
	bK = au
	bL = av
	K = aw
	bM = ax
	goto k
R:
	if cW == 0 {
		bB = cU
		bC = cV
		bD = cX
		bE = cY
		bF = cZ
		bG = c0
		bH = c1
		bI = c2
		bJ = c3
		bK = c4
		bL = c5
		K = c6
		bM = c7
		goto k
	}
	ak = cU
	al = cV
	am = cW
	an = cX
	ao = cY
	ap = cZ
	aq = c0
	ar = c1
	as = c2
	at = c3
	au = c4
	av = c5
	aw = c6
	ax = c7
	goto l
m:
	gp = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < gp {
		goto S
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = gq
	if gq != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
S:
	cU = bn
	cV = bt
	cW = bo
	cX = bp
	cY = br
	cZ = bs
	c0 = bq
	c1 = bu
	c2 = bx
	c3 = bv
	c4 = bw
	c5 = by
	c6 = bz
	c7 = bA
	goto R
n:
	cT = 0
	bn = f
	aj = bd
	bo = be
	bp = b
	bq = cT
	br = bf
	bs = bg
	bt = bh
	bu = bi
	bv = bj
	bw = bk
	bx = bl
	by = bm
	bz = cT
	bA = cT
	goto m
T:
	bd = gf
	be = 0
	bf = gg
	bg = gh
	bh = gi
	bi = gj
	bj = gk
	bk = gl
	bl = gm
	bm = gn
	goto n
U:
	cS = 0
	gf = gb
	gg = j
	gh = gc
	gi = cS
	gj = cS
	gk = gd
	gl = ge
	gm = d
	gn = cS
	goto T
B:
	ga = 0
	gb = cQ
	gc = ga
	gd = cR
	ge = ga
	goto U
V:
	bc = 0
	bd = f6
	be = f7
	bf = j
	bg = f8
	bh = bc
	bi = bc
	bj = f9
	bk = bc
	bl = d
	bm = bc
	goto n
aW:
	hv = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[80])))
	hw = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(hw)+72))
	if dL == 0 {
		goto aY
	}
	hx = m.T0[dL].(func(*base.Module, int32, int32) int32)(m, f, dK)
	a = m.M
	H = hx
aZ:
	dM = 1988
	dN = 0
	if H != 0 {
		goto a0
	}
	P = 0
	gf = d
	gg = P
	gh = P
	gi = P
	gj = P
	gk = dM
	gl = P
	gm = dN
	gn = P
	goto T
aY:
	hy = m.Env.PyObject_GetAttr(m, f, dK)
	a = m.M
	H = hy
	goto aZ
a0:
	a0 = m.Env.PyObject_Size(m, H)
	a = m.M
	if a0 == -1 {
		Q = 0
		bd = d
		be = H
		bf = Q
		bg = Q
		bh = Q
		bi = Q
		bj = dM
		bk = Q
		bl = dN
		bm = Q
		goto n
	}
	dO = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dO {
		goto W
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dP
	if dP != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
W:
	hz = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[81])))
	hA = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(hA)+72))
	if dR == 0 {
		goto a1
	}
	hB = m.T0[dR].(func(*base.Module, int32, int32) int32)(m, k, dQ)
	a = m.M
	j = hB
a2:
	dS = 0
	if j != 0 {
		goto a3
	}
	a9 = 0
	ba = 1989
	bb = dS
	goto s
a1:
	hC = m.Env.PyObject_GetAttr(m, k, dQ)
	a = m.M
	j = hC
	goto a2
a3:
	hD = m.G5
	if j == hD {
		goto C
	}
	a1 = 0
	R = Fn6682(m, j, a1, a1)
	a = m.M
	if R == a1 {
		gA = a1
		goto O
	}
	dT = 0
	dU = Fn6788(m, R, d)
	a = m.M
	if dT <= dU {
		goto a4
	}
	gb = R
	gc = dT
	gd = 1990
	ge = 0
	goto U
X:
	cQ = t
	cR = 1991
	goto B
D:
	aT = 0
	ak = f
	al = aT
	am = i
	an = b
	ao = n
	ap = c
	aq = aT
	ar = aT
	as = d
	at = cO
	au = q
	av = aT
	aw = cP
	ax = aT
	goto l
E:
	f3 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < f3 {
		goto Y
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = f4
	if f4 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
Y:
	iV = Fn6738(m)
	a = m.M
	if iV != 0 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cN
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cM
	iW = m.G1
	iX = m.G34
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	iZ = m.Env.PyErr_Format(m, iY, iW+56032, b+32)
	a = m.M
a5:
	f5 = 1997
	s = 0
	if a8 == s {
		c8 = f
		c9 = b
		da = J
		db = n
		dc = c
		dd = s
		de = d
		df = f5
		dg = q
		dh = s
		di = s
		dj = s
		goto Q
	}
	bn = f
	aj = a8
	bo = s
	bp = b
	bq = J
	br = n
	bs = c
	bt = s
	bu = s
	bv = f5
	bw = q
	bx = d
	by = s
	bz = s
	bA = s
	goto m
a:
	aU = f
	ay = b
	az = n
	aA = ag
	aB = ae
	aC = ah
	aD = d
	aE = q
	aF = af
	aG = ai
	goto M
b:
	gC = n
	gD = ab
	gE = Z
	gF = ac
	gG = q
	gH = aa
	gI = ad
	goto aX
o:
	fX = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fX {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = fX + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = G
	iQ = m.G1
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = r
	aR = m.Env.PyObject_VectorcallMethod(m, iR, b+104, int32(-2147483646), int32(0))
	a = m.M
	fY = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fY {
		goto Z
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fZ
	if fZ != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
Z:
	if aR != 0 {
		goto a7
	}
	Z = W
	aa = X
	ab = r
	ac = 2004
	ad = Y
	goto b
aa:
	fu = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fu {
		goto ab
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fv
	if fv != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ab:
	if ft != 0 {
		goto a8
	}
	fw = m.G14
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	if 1073741823 < fx {
		ae = e
		af = g
		ag = c
		ah = fw
		ai = h
		goto a
	}
	fy = m.G14
	*(*int32)(unsafe.Add(a, uint32(fy))) = fx + 1
	ae = e
	af = g
	ag = c
	ah = fy
	ai = h
	goto a
a9:
	dk = D
	dl = eM
	dm = 1993
	dn = C
	goto K
ac:
	eN = 0
	c = Fn6682(m, n, 2, eN)
	a = m.M
	if c != 0 {
		goto ba
	}
	do = n
	dp = 0
	dq = 1994
	dr = q
	ds = eN
	goto L
C:
	hP = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[83])))
	hQ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(hQ)+72))
	if ed == 0 {
		goto bb
	}
	hR = m.T0[ed].(func(*base.Module, int32, int32) int32)(m, k, ec)
	a = m.M
	z = hR
bc:
	if z != 0 {
		goto bd
	}
	a9 = j
	ba = 1991
	bb = dS
	goto s
a4:
	dV = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dV {
		goto ad
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dW
	if dW != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ad:
	if dU != 0 {
		goto C
	}
	cn = 0
	l = Fn6682(m, j, 1, cn)
	a = m.M
	if l == cn {
		gA = cn
		goto O
	}
	dX = 1990
	p = m.Env.PyLong_FromSsize_t(m, a0)
	a = m.M
	if p == 0 {
		cQ = l
		cR = dX
		goto B
	}
	hE = m.G5
	if p != hE {
		goto be
	}
	hF = m.G5
	if l != hF {
		goto ae
	}
	I = 0
c:
	d8 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < d8 {
		goto af
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = d9
	if d9 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
af:
	ea = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ea {
		goto ag
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eb
	if eb != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ag:
	if I != 0 {
		goto C
	}
	n = j
	q = 0
	goto ac
F:
	I = base.B2i32(cu != 0)
	goto c
bf:
	hN = *(*int32)(unsafe.Add(a, uint32(l)+12))
	hO = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cu = hN - hO
	goto F
ah:
	d7 = 0
	if d7 <= ct {
		I = ct
		goto c
	}
	f6 = l
	f7 = p
	f8 = d7
	f9 = dX
	goto V
ae:
	hL = m.Env.PyObject_RichCompare(m, l, p, int32(3))
	a = m.M
	hM = Fn6765(m, hL)
	a = m.M
	ct = hM
	goto ah
be:
	if l == p {
		I = 0
		goto c
	}
	dY = *(*int32)(unsafe.Add(a, uint32(l)+4))
	hG = m.G25
	if dY == hG {
		hH = Fn6789(m, l, p)
		a = m.M
		ct = hH
		goto ah
	}
	hI = m.G27
	if dY != hI {
		goto ae
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	co = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if a2 != co {
		goto bg
	}
	aH = int32(uint32(a2) >> 3)
bh:
	d4 = 0
	if aH == d4 {
		I = d4
		goto c
	}
	if aH == 1 {
		goto bf
	}
	d5 = aH<<2 + 8
	cp = aH
	cq = l + d5
	cr = p + d5
bi:
	hJ = *(*int32)(unsafe.Add(a, uint32(cq)))
	hK = *(*int32)(unsafe.Add(a, uint32(cr)))
	cs = hJ - hK
	if uint32(cp) < 2 {
		cu = cs
		goto F
	}
	d6 = -4
	if cs == 0 {
		cp = cp + -1
		cq = cq + d6
		cr = cr + d6
		goto bi
	}
	cu = cs
	goto F
bg:
	dZ = 3
	d0 = a2 & dZ
	if d0 != co&dZ {
		I = 1
		goto c
	}
	d1 = 1
	d2 = 3
	d3 = int32(uint32(a2) >> (uint(d2) % 32))
	if base.B2i32(d3-int32(uint32(co)>>(uint(d2)%32)) != 0)&base.B2i32(d0 != d1) != 0 {
		I = d1
		goto c
	}
	aH = d3
	goto bh
bb:
	hS = m.Env.PyObject_GetAttr(m, k, ec)
	a = m.M
	z = hS
	goto bc
bd:
	hT = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[84])))
	hU = *(*int32)(unsafe.Add(a, uint32(z)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(hU)+72))
	if ef == 0 {
		goto bj
	}
	hV = m.T0[ef].(func(*base.Module, int32, int32) int32)(m, z, ee)
	a = m.M
	t = hV
bk:
	if t != 0 {
		goto bl
	}
	A = 0
	ak = f
	al = A
	am = z
	an = b
	ao = j
	ap = A
	aq = A
	ar = A
	as = d
	at = 1991
	au = A
	av = A
	aw = A
	ax = A
	goto l
bj:
	hW = m.Env.PyObject_GetAttr(m, z, ee)
	a = m.M
	t = hW
	goto bk
bl:
	eg = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eg {
		goto ai
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eh
	if eh != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ai:
	ei = m.G1
	hX = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[51])))
	cv = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[85])))
	hY = *(*int32)(unsafe.Add(a, uint32(cv)+12))
	aI = m.Env.X_PyDict_GetItem_KnownHash(m, hX, cv, hY)
	a = m.M
	if aI == 0 {
		goto bm
	}
	ej = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < ej {
		u = aI
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = ej + 1
	u = aI
aj:
	h2 = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[80])))
	h3 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	en = *(*int32)(unsafe.Add(a, uint32(h3)+72))
	if en == 0 {
		goto bn
	}
	h4 = m.T0[en].(func(*base.Module, int32, int32) int32)(m, f, em)
	a = m.M
	S = h4
bo:
	cw = 1991
	if S != 0 {
		goto bp
	}
	B = 0
	bn = f
	aj = t
	bo = B
	bp = b
	bq = u
	br = j
	bs = B
	bt = B
	bu = B
	bv = cw
	bw = B
	bx = d
	by = B
	bz = B
	bA = B
	goto m
bm:
	ek = m.Env.PyErr_Occurred(m)
	a = m.M
	if ek == 0 {
		goto bq
	}
	hZ = m.G20
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	h1 = m.Env.PyErr_GivenExceptionMatches(m, ek, h0)
	a = m.M
	if h1 == 0 {
		goto X
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bq:
	el = Fn6258(m, cv)
	a = m.M
	if el == 0 {
		goto X
	}
	u = el
	goto aj
bn:
	h5 = m.Env.PyObject_GetAttr(m, f, em)
	a = m.M
	S = h5
	goto bo
bp:
	h6 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	h7 = m.G32
	if h6 == h7 {
		goto br
	}
	es = b + 108
	aJ = u
	T = 0
	et = -2147483647
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = T
	eu = 0
	U = Fn6235(m, aJ, es, et, eu)
	a = m.M
	if T == eu {
		goto G
	}
	ev = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ev {
		goto G
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ew
	if ew != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
G:
	ex = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ex {
		goto ak
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ey
	if ey != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ak:
	ez = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < ez {
		goto al
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eA
	if eA != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
al:
	if U == 0 {
		cQ = t
		cR = cw
		goto B
	}
	cz = 0
	C = Fn6818(m, t, U, cz)
	a = m.M
	if C == cz {
		f6 = t
		f7 = U
		f8 = cz
		f9 = cw
		goto V
	}
	eB = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eB {
		goto am
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eC
	if eC != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
am:
	eD = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < eD {
		goto an
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = eE
	if eE != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
an:
	cA = m.Env.PyLong_FromSsize_t(m, a0)
	a = m.M
	if cA != 0 {
		goto bt
	}
	a9 = j
	ba = 1992
	bb = C
	goto s
br:
	cx = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cy = *(*int32)(unsafe.Add(a, uint32(u)+12))
	eo = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < eo {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = eo + 1
bu:
	ep = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < ep {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = ep + 1
bv:
	eq = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eq {
		goto ao
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = er
	if er != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ao:
	es = b + 104
	aJ = cx
	T = cy
	et = 2
	goto bs
bt:
	D = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if D == 0 {
		aK = 0
		bN = f
		bO = b
		bP = cA
		bQ = j
		bR = aK
		bS = aK
		bT = d
		bU = 1992
		bV = C
		bW = aK
		bX = aK
		bY = aK
		goto P
	}
	eF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eF {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eF + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = cA
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = d
	eG = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eG {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = eG + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = C
	eH = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eH {
		goto ap
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eI
	if eI != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ap:
	h8 = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[81])))
	h9 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	eK = *(*int32)(unsafe.Add(a, uint32(h9)+76))
	if eK == 0 {
		goto by
	}
	ia = m.T0[eK].(func(*base.Module, int32, int32, int32) int32)(m, k, eJ, D)
	a = m.M
	eL = ia
bz:
	eM = 0
	if eL < eM {
		goto a9
	}
	n = D
	q = C
	goto ac
by:
	ib = m.Env.PyObject_SetAttr(m, k, eJ, D)
	a = m.M
	eL = ib
	goto bz
ba:
	ic = *(*int32)(unsafe.Add(a, uint32(c)+4))
	id = int32(*(*uint8)(unsafe.Add(a, uint32(ic)+87)))
	if id&16 == 0 {
		eO = 0
		W = eO
		X = eO
		Y = 0
		r = c
		goto o
	}
	eP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eP {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eP + 1
bA:
	eQ = m.G1
	ie = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ie
	ig = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	eR = 0
	i = m.Env.PyObject_VectorcallMethod(m, ig, b+104, int32(-2147483646), eR)
	a = m.M
	eS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eS {
		goto aq
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eT
	if eT != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aq:
	if i == 0 {
		do = n
		dp = c
		dq = 1997
		dr = q
		ds = eR
		goto L
	}
	eU = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ih = m.G13
	if eU == ih {
		goto bB
	}
	ii = m.G11
	if eU != ii {
		goto bC
	}
	eV = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if eV != 3 {
		aL = eV
		goto ar
	}
	eW = *(*int32)(unsafe.Add(a, uint32(i)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(eW)))
	eX = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < eX {
		cB = eW
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = eX + 1
	ij = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cB = ij
bD:
	a4 = *(*int32)(unsafe.Add(a, uint32(cB)+4))
	eY = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < eY {
		eZ = cB
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = eY + 1
	ik = *(*int32)(unsafe.Add(a, uint32(i)+12))
	eZ = ik
bE:
	cC = *(*int32)(unsafe.Add(a, uint32(eZ)+8))
	e0 = *(*int32)(unsafe.Add(a, uint32(cC)))
	if e0 <= 1073741823 {
		e8 = a4
		e9 = a3
		fa = e0
		cF = cC
		goto as
	}
	aM = a4
	aN = a3
	aO = cC
at:
	fb = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fb {
		e = aM
		g = aN
		h = aO
		goto p
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fc
	if fc == 0 {
		fj = aM
		fk = i
		fl = aN
		fm = aO
		goto au
	}
	e = aM
	g = aN
	h = aO
p:
	fn = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fn {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = fn + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = g
	iy = m.G1
	iz = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = G
	v = m.Env.PyObject_VectorcallMethod(m, iz, b+104, int32(-2147483646), int32(0))
	a = m.M
	fo = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fo {
		goto av
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fp
	if fp != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
av:
	if v != 0 {
		goto bG
	}
	Z = e
	aa = g
	ab = c
	ac = 1998
	ad = h
	goto b
au:
	m.Env.X_Py_Dealloc(m, fk)
	a = m.M
	e = fj
	g = fl
	h = fm
	goto p
bH:
	fd = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fd {
		goto aw
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fe
	if fe != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aw:
	is = m.G1
	it = *(*int32)(unsafe.Add(a, uint32(o)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(it)+112))
	J = m.T0[a7].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if J != 0 {
		goto bI
	}
	ff = 0
	a8 = ff
	cM = is + 29282
	cN = ff
	goto E
ax:
	cO = 1997
	cP = 0
	goto D
bC:
	o = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if o != 0 {
		goto bH
	}
	goto ax
as:
	*(*int32)(unsafe.Add(a, uint32(cF))) = fa + 1
	aM = e8
	aN = e9
	aO = cF
	goto at
bJ:
	a5 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	e5 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < e5 {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = e5 + 1
bK:
	a6 = *(*int32)(unsafe.Add(a, uint32(i)+20))
	e6 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < e6 {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = e6 + 1
bL:
	cE = *(*int32)(unsafe.Add(a, uint32(i)+24))
	e7 = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741824 <= e7 {
		aM = a6
		aN = a5
		aO = cE
		goto at
	}
	e8 = a6
	e9 = a5
	fa = e7
	cF = cE
	goto as
ar:
	if aL < 4 {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	il = m.G1
	im = m.G34
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	io = m.Env.PyErr_Format(m, in, il+107293, b)
	a = m.M
	goto ax
bB:
	e1 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if e1 == 3 {
		goto bJ
	}
	aL = e1
	goto ar
bM:
	cD = 0
	e2 = 1997
	if aL < cD {
		cO = e2
		cP = cD
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aL
	e3 = m.G1
	if aL == 1 {
		goto bN
	}
	e4 = 29282
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e3 + e4
	ip = m.G34
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	ir = m.Env.PyErr_Format(m, iq, e3+56032, b+16)
	a = m.M
	cO = e2
	cP = cD
	goto D
bN:
	e4 = 107829
	goto bO
bI:
	iu = m.G1
	V = m.T0[a7].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if V == 0 {
		a8 = 0
		cM = iu + 107829
		cN = 1
		goto E
	}
	iv = m.G1
	aP = m.T0[a7].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if aP == 0 {
		a8 = V
		cM = iv + 29282
		cN = 2
		goto E
	}
	fg = 0
	iw = m.T0[a7].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	ix = Fn6741(m, iw, 3)
	a = m.M
	if !(fg <= ix) {
		cG = 0
		bn = f
		aj = V
		bo = cG
		bp = b
		bq = J
		br = n
		bs = c
		bt = cG
		bu = cG
		bv = 1997
		bw = q
		bx = d
		by = fg
		bz = o
		bA = aP
		goto m
	}
	fh = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fh {
		e = V
		g = J
		h = aP
		goto p
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fi
	if fi != 0 {
		e = V
		g = J
		h = aP
		goto p
	}
	fj = V
	fk = o
	fl = J
	fm = aP
	goto au
bG:
	iA = m.G26
	if v == iA {
		goto ay
	}
	iB = m.G14
	if v == iB {
		goto ay
	}
	iC = m.G5
	if v != iC {
		goto bP
	}
ay:
	iD = m.G26
	ft = base.B2i32(v == iD)
	goto aa
bP:
	fq = 0
	fr = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	if fq <= fr {
		ft = fr
		goto aa
	}
	fs = 0
	cU = f
	cV = e
	cW = v
	cX = b
	cY = n
	cZ = c
	c0 = fs
	c1 = h
	c2 = d
	c3 = 1998
	c4 = q
	c5 = g
	c6 = fs
	c7 = fq
	goto R
a8:
	iE = m.G26
	if e == iE {
		goto az
	}
	iF = m.G14
	if e == iF {
		goto az
	}
	iG = m.G5
	if e != iG {
		goto bQ
	}
az:
	iH = m.G26
	fA = base.B2i32(e == iH)
bR:
	if fA != 0 {
		goto bS
	}
	fB = m.G26
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	if 1073741823 < fC {
		ae = e
		af = g
		ag = c
		ah = fB
		ai = h
		goto a
	}
	fD = m.G26
	*(*int32)(unsafe.Add(a, uint32(fD))) = fC + 1
	ae = e
	af = g
	ag = c
	ah = fD
	ai = h
	goto a
bQ:
	fz = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= fz {
		fA = fz
		goto bR
	}
	Z = e
	aa = g
	ab = c
	ac = 2000
	ad = h
	goto b
bS:
	fE = 2002
	iI = m.G1
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[89])))
	E = Fn6228(m, iJ)
	a = m.M
	if E == 0 {
		Z = e
		aa = g
		ab = c
		ac = fE
		ad = h
		goto b
	}
	iK = *(*int32)(unsafe.Add(a, uint32(E)+4))
	iL = m.G32
	if iK == iL {
		goto bT
	}
	aQ = E
	fJ = b + 108
	cJ = 0
	fK = -2147483647
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cJ
	w = Fn6235(m, aQ, fJ, fK, 0)
	a = m.M
	Fn6160(m, cJ)
	a = m.M
	fL = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fL {
		goto aA
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fM
	if fM != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
aA:
	if w == 0 {
		Z = e
		aa = g
		ab = c
		ac = fE
		ad = h
		goto b
	}
	fN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fN {
		goto aB
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fO
	if fO != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aB:
	cK = m.Env.PyLong_FromSsize_t(m, a0)
	a = m.M
	if cK != 0 {
		goto bV
	}
	Z = e
	aa = g
	ab = w
	ac = 2003
	ad = h
	goto b
bT:
	cH = *(*int32)(unsafe.Add(a, uint32(E)+8))
	cI = *(*int32)(unsafe.Add(a, uint32(E)+12))
	fF = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < fF {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = fF + 1
bW:
	fG = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < fG {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(cH))) = fG + 1
bX:
	fH = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fH {
		goto aC
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fI
	if fI != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aC:
	aQ = cH
	fJ = b + 104
	cJ = cI
	fK = 2
	goto bU
bV:
	x = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if x == 0 {
		cL = 0
		ak = f
		al = e
		am = cK
		an = b
		ao = n
		ap = w
		aq = cL
		ar = h
		as = d
		at = 2003
		au = q
		av = g
		aw = cL
		ax = cL
		goto l
	}
	fP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fP {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fP + 1
bY:
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = cK
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = d
	fQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fQ {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = fQ + 1
bZ:
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = w
	iM = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[81])))
	iN = *(*int32)(unsafe.Add(a, uint32(k)+4))
	fS = *(*int32)(unsafe.Add(a, uint32(iN)+76))
	if fS == 0 {
		goto b0
	}
	iO = m.T0[fS].(func(*base.Module, int32, int32, int32) int32)(m, k, fR, x)
	a = m.M
	fT = iO
b1:
	fU = 0
	if fU <= fT {
		goto b2
	}
	bd = x
	be = fU
	bf = n
	bg = w
	bh = e
	bi = h
	bj = 2003
	bk = q
	bl = d
	bm = g
	goto n
b0:
	iP = m.Env.PyObject_SetAttr(m, k, fR, x)
	a = m.M
	fT = iP
	goto b1
b2:
	fV = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fV {
		W = e
		X = g
		Y = h
		r = w
		goto o
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fW
	if fW != 0 {
		W = e
		X = g
		Y = h
		r = w
		goto o
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	W = e
	X = g
	Y = h
	r = w
	goto o
a7:
	f0 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < f0 {
		goto aD
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = f1
	if f1 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
aD:
	iS = m.G5
	iT = m.G26
	iU = m.G14
	if aR == iS {
		goto b3
	}
	aS = iT
b4:
	f2 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if !(f2 <= 1073741823) {
		ae = W
		af = X
		ag = r
		ah = aS
		ai = Y
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = f2 + 1
	ae = W
	af = X
	ag = r
	ah = aS
	ai = Y
	goto a
b3:
	aS = iU
	goto b4
}
func Fn7978(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	hF = *(*int64)(unsafe.Add(a, uint32(e8)+uint32(_consts[90])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aI + 24865
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aI + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aI + 107829
	fg = m.G16
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	fi = m.Env.PyErr_Format(m, fh, aI+107209, b+48)
	a = m.M
c:
	bI = m.G1
	Fn7830(m, bI+24841, 129, bI+2662)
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
	Fn7830(m, eU+24841, D, eU+2662)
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
	X = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[91])))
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
	fe = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[92])))
	a4 = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[93])))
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
	fa = Fn7962(m, l3, l1+l2<<2, b+104, b+100, l2, a1, e9+24865)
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aG + 24865
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aG + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aG + 107829
	fb = m.G16
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	fd = m.Env.PyErr_Format(m, fc, aG+107209, b+80)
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
	a5 = Fn7833(m, a4)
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
	fp = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fp
	fq = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[95])))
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
	fv = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[92])))
	bb = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[96])))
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
	fB = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[97])))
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
	hx = Fn7982(m, ad, O)
	a = m.M
	bv = hx
Y:
	if bv == 0 {
		aD = I
		goto j
	}
B:
	eh = m.G1
	Fn7830(m, eh+24841, I, eh+2662)
	a = m.M
	Fn7977(m, ao, b+120, b+124, b+116)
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
	gT = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[98])))
	gU = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[99])))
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
	gX = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[100])))
	gY = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[101])))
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
	g1 = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[102])))
	g2 = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[99])))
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
	g5 = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[103])))
	g6 = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[101])))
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
	dF = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[95])))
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
	hf = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[104])))
	aj = Fn7867(m, ac, hf)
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
	aB = Fn7981(m, F, aj)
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
	di = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[105])))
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
	dp = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[106])))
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
	bf = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[107])))
	cR = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < cR {
		bg = bf
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = cR + 1
	f8 = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[107])))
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
	fZ = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[95])))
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
	bc = Fn7833(m, bb)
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
	cE = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[109])))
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
	c = Fn7829(m, aq, cf, ce)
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
	cn = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[110])))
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
	cp = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[111])))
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
	cx = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[112])))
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
	de = 29282
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dd + de
	gx = m.G34
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	gz = m.Env.PyErr_Format(m, gy, dd+56032, b+32)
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
	gg = m.Env.PyErr_Format(m, gf, gd+107293, b)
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
	c0 = 29282
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cZ + c0
	gj = m.G34
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	gl = m.Env.PyErr_Format(m, gk, cZ+56032, b+16)
	a = m.M
	gm = m.G5
	ay = bj
	az = gm
	goto f
b0:
	c0 = 107829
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
	gt = Fn7979(m)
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
	gv = Fn7980(m, gu)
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
	de = 107829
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
	hp = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[113])))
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
	ht = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[114])))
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
func Fn8132(m *base.Module) int32 {
	a := m.M
	var bx, b, aj, c, q, by, bz, bA, bB, bC, bD, bE, bF, bG, ak, d int32
	var bH, bI, bJ, bK, bL, bM, bN, al, am, bO, bP, bQ, bR, bS, bT, bU int32
	var bV, an, S, bW, bX, bY, bZ, b0, ao, H, b1, b2, b3, b4, b5, b6 int32
	var ap, j, b7, b8, b9, ca, cb, aq, ar, cc, as, cd, ce, cf, cg, at int32
	var I, ch, ci, cj, ck, cl, cm, au, T, cn, co, cp, cq, cr, av, aw int32
	var af, cs, ct, cu, cv, ax, t, cw, cx, cy, cz, cA, cB, cC, cD, ay int32
	var l, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, az, u, cP, cQ int32
	var cR, cS, cT, cU, cV, cW, aA, f, cX, cY, cZ, c0, c1, c2, c3, aB int32
	var aC, c4, c5, c6, c7, c8, c9, da, aD, x, db, dc, dd, de, df, dg int32
	var aE, aF, ag, dh, di, dj, dk, aG, y, dl, dm, dn, do, dp, dq, dr int32
	var aH, U, ds, dt, du, dv, dw, aI, z, dx, dy, dz, dA, dB, dC, dD int32
	var aJ, V, dE, dF, dG, dH, dI, aK, W, dJ, dK, dL, dM, dN, aL, r int32
	var dO, dP, dQ, dR, dS, dT, dU, dV, dW, aM, X, dX, dY, dZ, d0, d1 int32
	var aN, v, d2, d3, d4, d5, d6, d7, d8, aO, Y, d9, ea, eb, ec, ed int32
	var aP, J, ee, ef, eg, eh, ei, ej, aQ, K, ek, el, em, en, eo, aR int32
	var Z, ep, eq, er, es, et, aS, o, eu, ev, ew, ex, ey, ez, eA, eB int32
	var eC, eD, aT, L, eE, aU, eF, eG, eH, eI, aV, aa, eJ, eK, eL, eM int32
	var eN, aW, N, eO, eP, eQ, eR, eS, eT, aX, h, eU, eV, eW, eX, eY int32
	var eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8, aY, A, e9, fa, fb, fc int32
	var fd, fe, ff, aZ, B, fg, fh, fi, fj, fk, fl, fm, a0, C, fn, fo int32
	var fp, fq, fr, fs, ft, a1, p, fu, fv, fw, fx, fy, fz, fA, fB, fC int32
	var fD, a2, O, fE, a3, fF, fG, fH, fI, a4, ab, fJ, fK, fL, fM, fN int32
	var a5, D, fO, fP, a6, fQ, fR, fS, fT, a7, ac, fU, fV, fW, fX, fY int32
	var a8, ad, fZ, f0, f1, f2, f3, a9, E, f4, f5, ba, f6, f7, f8, f9 int32
	var bb, i, ga, gb, gc, gd, ge, gf, gg, gh, gi, gj, gk, gl, gm, gn int32
	var gp, bc, n, gq, gr, gs, gt, gu, gv, gw, gx, gy, gz, gA, bd, P int32
	var gB, gC, gD, gE, gF, gG, be, w, gH, gI, gJ, bf, gK, gL, gM, gN int32
	var bg, s, gO, gP, gQ, gR, bh, gS, gT, gU, gV, bi, F, gW, gX, bj int32
	var gY, gZ, g0, g1, bk, G, g2, g3, g4, g5, g6, g7, g8, bl, k, g9 int32
	var ha, hb, hc, hd, he, hf, hg, hh, hi, hj, hk, hl, bm, g, hm, hn int32
	var ho, bn, hp, hq, hr, hs, ht, hu, hv, hw, hx, hy, hz, hA, bo, e int32
	var hB, hC, hD, hE, hF, hG, hH, hI, hJ, hK, hL, hM, hN, hO, hP, hQ int32
	var hR, bp, Q, hS, hT, hU, hV, hW, hX, bq, R, hY, hZ, h0, h1, h2 int32
	var h3, br, bs, bt, ah, bu, ai, bv, bw, ae int32
	var h4, h5, h6 int64
	bx = m.G0
	b = bx - 288
	m.G0 = b
	aj = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		ae = aj
		goto b
	}
	q = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[121])))
	bF = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[122])))
	bG = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[123])))
	ak = Fn8167(m, b+220, b+224, bE, bF, bG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[124]))) = ak
	if ak == 0 {
		goto a
	}
	d = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bN
	al = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = al
	am = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = am
	bO = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[121])))
	bU = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[139])))
	bV = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[140])))
	an = Fn8167(m, b+216, b+224, bT, bU, bV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[141]))) = an
	if an == 0 {
		goto a
	}
	S = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[121])))
	bZ = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[132])))
	b0 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[144])))
	ao = Fn8167(m, b+212, b+224, bY, bZ, b0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[145]))) = ao
	if ao == 0 {
		goto a
	}
	H = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[121])))
	b5 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[133])))
	b6 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[144])))
	ap = Fn8167(m, b+208, b+224, b4, b5, b6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[148]))) = ap
	if ap == 0 {
		goto a
	}
	j = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cb
	aq = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = ar
	cc = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cc
	as = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = as
	cd = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[121])))
	cf = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[157])))
	cg = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[140])))
	at = Fn8167(m, b+204, b+224, ce, cf, cg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[158]))) = at
	if at == 0 {
		goto a
	}
	I = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[121])))
	cl = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[133])))
	cm = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[144])))
	au = Fn8167(m, b+200, b+224, ck, cl, cm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[161]))) = au
	if au == 0 {
		goto a
	}
	T = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[121])))
	cq = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[153])))
	cr = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[144])))
	av = Fn8167(m, b+196, b+224, cp, cq, cr, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[164]))) = av
	if av == 0 {
		goto a
	}
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = aw
	af = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[121])))
	cu = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[155])))
	cv = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[144])))
	ax = Fn8167(m, b+192, b+224, ct, cu, cv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[166]))) = ax
	if ax == aw {
		goto a
	}
	t = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[121])))
	cC = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[153])))
	cD = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[140])))
	ay = Fn8167(m, b+188, b+224, cB, cC, cD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[168]))) = ay
	if ay == 0 {
		goto a
	}
	l = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[121])))
	cM = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[174])))
	cN = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[175])))
	cO = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cO
	az = Fn8167(m, b+184, b+224, cL, cM, cN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[177]))) = az
	if az == 0 {
		goto a
	}
	u = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[121])))
	cV = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[180])))
	cW = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[181])))
	aA = Fn8167(m, b+180, b+224, cU, cV, cW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[182]))) = aA
	if aA == 0 {
		goto a
	}
	f = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = c3
	aB = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = aC
	c4 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[121])))
	c9 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[191])))
	da = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[140])))
	aD = Fn8167(m, b+176, b+224, c8, c9, da, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[192]))) = aD
	if aD == 0 {
		goto a
	}
	x = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = db
	dc = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = dc
	h4 = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = h4
	dd = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[121])))
	df = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[187])))
	dg = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[144])))
	aE = Fn8167(m, b+172, b+224, de, df, dg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[195]))) = aE
	if aE == 0 {
		goto a
	}
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = aF
	ag = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[121])))
	dj = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[188])))
	dk = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[197])))
	aG = Fn8167(m, b+168, b+224, di, dj, dk, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[198]))) = aG
	if aG == aF {
		goto a
	}
	y = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[121])))
	dq = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[201])))
	dr = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[140])))
	aH = Fn8167(m, b+164, b+224, dp, dq, dr, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[202]))) = aH
	if aH == 0 {
		goto a
	}
	U = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[121])))
	dv = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[204])))
	dw = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[205])))
	aI = Fn8167(m, b+160, b+224, du, dv, dw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[206]))) = aI
	if aI == 0 {
		goto a
	}
	z = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = dx
	dy = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[121])))
	dC = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[210])))
	dD = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[211])))
	aJ = Fn8167(m, b+156, b+224, dB, dC, dD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[212]))) = aJ
	if aJ == 0 {
		goto a
	}
	V = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[121])))
	dH = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[210])))
	dI = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[214])))
	aK = Fn8167(m, b+152, b+224, dG, dH, dI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[215]))) = aK
	if aK == 0 {
		goto a
	}
	W = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dK
	dL = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[121])))
	dM = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[201])))
	dN = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[144])))
	aL = Fn8167(m, b+148, b+224, dL, dM, dN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[217]))) = aL
	if aL == 0 {
		goto a
	}
	r = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = dP
	dQ = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = dR
	dS = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[121])))
	dV = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[220])))
	dW = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[221])))
	aM = Fn8167(m, b+144, b+224, dU, dV, dW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[222]))) = aM
	if aM == 0 {
		goto a
	}
	X = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[121])))
	d0 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[224])))
	d1 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[225])))
	aN = Fn8167(m, b+140, b+224, dZ, d0, d1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[226]))) = aN
	if aN == 0 {
		goto a
	}
	v = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = d2
	d3 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = d4
	d5 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = d5
	h5 = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[230])))
	*(*int64)(unsafe.Add(a, uint32(b)+236)) = base.I64_rotl(h5, int64(32))
	d6 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[121])))
	d7 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[231])))
	d8 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[232])))
	aO = Fn8167(m, b+136, b+224, d6, d7, d8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[233]))) = aO
	if aO == 0 {
		goto a
	}
	Y = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = d9
	ea = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[121])))
	ec = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[235])))
	ed = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[236])))
	aP = Fn8167(m, b+132, b+224, eb, ec, ed, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[237]))) = aP
	if aP == 0 {
		goto a
	}
	J = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = ee
	ef = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = ef
	eg = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = eg
	eh = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[121])))
	ei = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[224])))
	ej = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[240])))
	aQ = Fn8167(m, b+128, b+224, eh, ei, ej, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[241]))) = aQ
	if aQ == 0 {
		goto a
	}
	K = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = ek
	el = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = el
	h6 = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[230])))
	*(*int64)(unsafe.Add(a, uint32(b)+228)) = base.I64_rotl(h6, int64(32))
	em = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[121])))
	en = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[243])))
	eo = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[244])))
	aR = Fn8167(m, b+124, b+224, em, en, eo, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[245]))) = aR
	if aR == 0 {
		goto a
	}
	Z = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[121])))
	es = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[247])))
	et = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[236])))
	aS = Fn8167(m, b+120, b+224, er, es, et, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[248]))) = aS
	if aS == 0 {
		goto a
	}
	o = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = eu
	ev = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = ev
	ew = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ey
	ez = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = ez
	eA = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eA
	eB = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[121])))
	eC = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[251])))
	eD = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[252])))
	aT = Fn8167(m, b+116, b+224, eB, eC, eD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[253]))) = aT
	if aT == 0 {
		goto a
	}
	L = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = eE
	aU = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = aU
	eF = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = eF
	eG = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[121])))
	eH = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[256])))
	eI = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[257])))
	aV = Fn8167(m, b+112, b+224, eG, eH, eI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[258]))) = aV
	if aV == 0 {
		goto a
	}
	aa = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = eJ
	eK = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eK
	eL = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[121])))
	eM = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[224])))
	eN = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[260])))
	aW = Fn8167(m, b+108, b+224, eL, eM, eN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[261]))) = aW
	if aW == 0 {
		goto a
	}
	N = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = eO
	eP = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eQ
	eR = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[121])))
	eS = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[224])))
	eT = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[264])))
	aX = Fn8167(m, b+104, b+224, eR, eS, eT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[265]))) = aX
	if aX == 0 {
		goto a
	}
	h = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = eU
	eV = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = eV
	eW = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = eX
	eY = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = eY
	eZ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = eZ
	e0 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = e0
	e1 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = e1
	e2 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = e2
	e3 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = e3
	e4 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = e4
	e5 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e5
	e6 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[121])))
	e7 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[238])))
	e8 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[268])))
	aY = Fn8167(m, b+100, b+224, e6, e7, e8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[269]))) = aY
	if aY == 0 {
		goto a
	}
	A = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = e9
	fa = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = fa
	fb = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = fb
	fc = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fc
	fd = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[121])))
	fe = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[272])))
	ff = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[273])))
	aZ = Fn8167(m, b+96, b+224, fd, fe, ff, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[274]))) = aZ
	if aZ == 0 {
		goto a
	}
	B = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = fg
	fh = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = fh
	fi = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = fi
	fj = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fj
	fk = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[121])))
	fl = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[276])))
	fm = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[277])))
	a0 = Fn8167(m, b+92, b+224, fk, fl, fm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[278]))) = a0
	if a0 == 0 {
		goto a
	}
	C = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = fn
	fo = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = fo
	fp = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = fp
	fq = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fq
	fr = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[121])))
	fs = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[224])))
	ft = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[280])))
	a1 = Fn8167(m, b+88, b+224, fr, fs, ft, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[281]))) = a1
	if a1 == 0 {
		goto a
	}
	p = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = fu
	fv = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = fv
	fw = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = fw
	fx = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = fx
	fy = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = fy
	fz = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = fz
	fA = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fA
	fB = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[121])))
	fC = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[283])))
	fD = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[284])))
	a2 = Fn8167(m, b+84, b+224, fB, fC, fD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[285]))) = a2
	if a2 == 0 {
		goto a
	}
	O = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = fE
	a3 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = a3
	fF = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fF
	fG = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[121])))
	fH = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[287])))
	fI = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[288])))
	a4 = Fn8167(m, b+80, b+224, fG, fH, fI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[289]))) = a4
	if a4 == 0 {
		goto a
	}
	ab = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = fJ
	fK = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fK
	fL = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[121])))
	fM = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[291])))
	fN = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[292])))
	a5 = Fn8167(m, b+76, b+224, fL, fM, fN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[293]))) = a5
	if a5 == 0 {
		goto a
	}
	D = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = fO
	fP = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = fP
	a6 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = a6
	fQ = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fQ
	fR = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[121])))
	fS = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[295])))
	fT = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[296])))
	a7 = Fn8167(m, b+72, b+224, fR, fS, fT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[297]))) = a7
	if a7 == 0 {
		goto a
	}
	ac = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = fU
	fV = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fV
	fW = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[121])))
	fX = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[299])))
	fY = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[300])))
	a8 = Fn8167(m, b+68, b+224, fW, fX, fY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[301]))) = a8
	if a8 == 0 {
		goto a
	}
	ad = m.G1
	fZ = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f0
	f1 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[121])))
	f2 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[303])))
	f3 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[304])))
	a9 = Fn8167(m, b+64, b+224, f1, f2, f3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[305]))) = a9
	if a9 == 0 {
		goto a
	}
	E = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = f4
	f5 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = f5
	ba = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = ba
	f6 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f6
	f7 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[121])))
	f8 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[308])))
	f9 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[309])))
	bb = Fn8167(m, b+60, b+224, f7, f8, f9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[310]))) = bb
	if bb == 0 {
		goto a
	}
	i = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = ga
	gb = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = gb
	gc = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = gc
	gd = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = gd
	ge = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ge
	gf = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = gf
	gg = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = gg
	gh = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = gh
	gi = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = gi
	gj = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = gj
	gk = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = gk
	gl = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[315])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gl
	gm = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[121])))
	gn = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[316])))
	gp = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[317])))
	bc = Fn8167(m, b+56, b+224, gm, gn, gp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[318]))) = bc
	if bc == 0 {
		goto a
	}
	n = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = gq
	gr = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[319])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = gr
	gs = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[320])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = gs
	gt = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[321])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = gt
	gu = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[322])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = gu
	gv = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[323])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = gv
	gw = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = gw
	gx = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[121])))
	gy = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[325])))
	gz = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[326])))
	gA = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[327])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gA
	bd = Fn8167(m, b+52, b+224, gx, gy, gz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[328]))) = bd
	if bd == 0 {
		goto a
	}
	P = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = gB
	gC = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[329])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = gC
	gD = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[330])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gD
	gE = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[121])))
	gF = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[224])))
	gG = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[331])))
	be = Fn8167(m, b+48, b+224, gE, gF, gG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[332]))) = be
	if be == 0 {
		goto a
	}
	w = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = gH
	gI = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[333])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = gI
	gJ = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[334])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = gJ
	bf = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = bf
	gK = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[335])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gK
	gL = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[121])))
	gM = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[336])))
	gN = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[337])))
	bg = Fn8167(m, b+44, b+224, gL, gM, gN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[338]))) = bg
	if bg == 0 {
		goto a
	}
	s = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = gO
	gP = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = gP
	gQ = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[333])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = gQ
	gR = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[339])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = gR
	bh = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bh
	gS = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[340])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = gS
	gT = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[121])))
	gU = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[341])))
	gV = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[342])))
	bi = Fn8167(m, b+40, b+224, gT, gU, gV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[343]))) = bi
	if bi == 0 {
		goto a
	}
	F = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = gW
	gX = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = gX
	bj = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = bj
	gY = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[344])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = gY
	gZ = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[121])))
	g0 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[345])))
	g1 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[346])))
	bk = Fn8167(m, b+36, b+224, gZ, g0, g1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[347]))) = bk
	if bk == 0 {
		goto a
	}
	G = m.G1
	g2 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = g2
	g3 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[333])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = g3
	g4 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = g4
	g5 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[348])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g5
	g6 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[121])))
	g7 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[334])))
	g8 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[349])))
	bl = Fn8167(m, b+32, b+224, g6, g7, g8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[350]))) = bl
	if bl == 0 {
		goto a
	}
	k = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = g9
	ha = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[323])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = ha
	hb = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[351])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = hb
	hc = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[352])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = hc
	hd = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = hd
	he = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[321])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = he
	hf = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[353])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = hf
	hg = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[334])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = hg
	hh = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[354])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = hh
	hi = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = hi
	hj = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[121])))
	hk = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[356])))
	hl = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[357])))
	bm = Fn8167(m, b+28, b+224, hj, hk, hl, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[358]))) = bm
	if bm == 0 {
		goto a
	}
	g = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = hm
	hn = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = hn
	ho = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[329])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = ho
	bn = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = bn
	hp = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[359])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = hp
	hq = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = hq
	hr = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[361])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = hr
	hs = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[353])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = hs
	ht = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[362])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = ht
	hu = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[363])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = hu
	hv = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[364])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = hv
	hw = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[365])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = hw
	hx = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[366])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = hx
	hy = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[121])))
	hz = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[367])))
	hA = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[368])))
	bo = Fn8167(m, b+24, b+224, hy, hz, hA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[369]))) = bo
	if bo == 0 {
		goto a
	}
	e = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = hB
	hC = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = hC
	hD = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = hD
	hE = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[353])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = hE
	hF = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[371])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = hF
	hG = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[372])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = hG
	hH = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[373])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = hH
	hI = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = hI
	hJ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = hJ
	hK = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = hK
	hL = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[323])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = hL
	hM = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[374])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = hM
	hN = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[375])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = hN
	hO = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[376])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = hO
	hP = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[121])))
	hQ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[377])))
	hR = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[378])))
	bp = Fn8167(m, b+20, b+224, hP, hQ, hR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[379]))) = bp
	if bp == 0 {
		goto a
	}
	Q = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = hS
	hT = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = hT
	hU = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[380])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = hU
	hV = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[121])))
	hW = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[377])))
	hX = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[381])))
	bq = Fn8167(m, b+16, b+224, hV, hW, hX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[382]))) = bq
	if bq == 0 {
		goto a
	}
	R = m.G1
	hY = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[383])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = hY
	hZ = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[384])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = hZ
	h0 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[385])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h0
	h1 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[121])))
	h2 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[386])))
	h3 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[387])))
	br = Fn8167(m, b+12, b+224, h1, h2, h3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[388]))) = br
	if br == 0 {
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bs {
		ae = 0
		goto b
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bt
	ah = 0
	if bt == ah {
		bw = ah
		goto c
	}
	ae = ah
b:
	m.G0 = b + 288
	return ae
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ae = bw
	goto b
a:
	bu = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bu {
		ae = aj
		goto b
	}
	ai = -1
	bv = bu + ai
	*(*int32)(unsafe.Add(a, uint32(c))) = bv
	if bv != 0 {
		ae = ai
		goto b
	}
	bw = ai
	goto c
}
func Fn8488(m *base.Module, l0 int32) int32 {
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
	a3 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[389])))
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
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[389]))) = l0
	al = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[390]))) = al
	aC = 0
	if al != 0 {
		goto aa
	}
	b = aC
	c = 1
a:
	ho = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[389])))
	if d0 == 0 {
		goto ab
	}
	hp = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[390])))
	if b^1|base.B2i32(hq == 0) != 0 {
		aB = d0
		goto ac
	}
	a1 = m.G1
	Fn8499(m, a1+58214, c, a1+2696)
	a = m.M
	d1 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[389])))
	if d1 == 0 {
		goto e
	}
	aB = d1
ac:
	hr = m.G1
	*(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[389]))) = 0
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
	hx = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[389])))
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
	m.Env.PyErr_SetString(m, d9, d7+105374)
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
	*(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[391]))) = a8
	if a8 == 0 {
		b = aC
		c = 1
		goto a
	}
	a9 = m.G1
	ba = m.Env.PyImport_AddModuleRef(m, a9+69227)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[392]))) = ba
	if ba == 0 {
		b = aC
		c = 1
		goto a
	}
	bb = 0
	aD = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[389])))
	eb = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[391])))
	ec = m.Env.PyObject_SetAttrString(m, ea, aD+88977, eb)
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
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aF + 58219
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = aF + 58431
	bd = e + 48
	ee = m.Env.PyOS_snprintf(m, bd, int32(200), aF+79963, e+bc)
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
	*(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[393]))) = bg
	if bg == 0 {
		b = bf
		c = 1
		goto a
	}
	bh = 0
	bi = m.G1
	bj = m.Env.PyBytes_FromStringAndSize(m, bi+107829, bh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[394]))) = bj
	if bj == 0 {
		b = bh
		c = 1
		goto a
	}
	bk = 0
	bl = m.G1
	bm = m.Env.PyUnicode_FromStringAndSize(m, bl+107829, bk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[395]))) = bm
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
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(eh+460384+aI))))
	J = bo
	am = ei | 65280
	r = aI + 1
ai:
	if am&1 == 0 {
		goto aj
	}
	ej = m.G1
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(ej+460384+r))))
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
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(eo+459968+aq))))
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
	br = el + 460384 + r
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
	en = int32(*(*uint8)(unsafe.Add(a, uint32(em+460384+r+2))))
	aK = r + 3
	an = en
	aL = aa<<7&16256 + aJ
	goto l
am:
	hl = m.G1
	hm = m.G6
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	m.Env.PyErr_SetString(m, hn, hl+78467)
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
	*(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[396]))) = bz
	if bz == 0 {
		goto d
	}
	et = m.G1
	bA = m.Env.PyBytes_FromStringAndSize(m, i+156, int32(654))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[397]))) = bA
	if bA == 0 {
		goto d
	}
	eu = m.G1
	bB = m.Env.PyBytes_FromStringAndSize(m, i+810, int32(66))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[398]))) = bB
	if bB == 0 {
		goto d
	}
	ev = m.G1
	bC = m.Env.PyBytes_FromStringAndSize(m, i+876, int32(100))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[399]))) = bC
	if bC == 0 {
		goto d
	}
	ew = m.G1
	bD = m.Env.PyBytes_FromStringAndSize(m, i+976, int32(104))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[400]))) = bD
	if bD == 0 {
		goto d
	}
	ex = m.G1
	bE = m.Env.PyBytes_FromStringAndSize(m, i+1080, int32(31))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[401]))) = bE
	if bE == 0 {
		goto d
	}
	ey = m.G1
	bF = m.Env.PyBytes_FromStringAndSize(m, i+1111, int32(27))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[402]))) = bF
	if bF == 0 {
		goto d
	}
	ez = m.G1
	bG = m.Env.PyBytes_FromStringAndSize(m, i+1138, int32(41))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[403]))) = bG
	if bG == 0 {
		goto d
	}
	eA = m.G1
	bH = m.Env.PyBytes_FromStringAndSize(m, i+1179, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[404]))) = bH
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
	eC = *(*int32)(unsafe.Add(a, uint32(eB+985300+aQ)))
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
	*(*int32)(unsafe.Add(a, uint32(er+985300+aq+152))) = as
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
	*(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[405]))) = bL
	if bL == j {
		b = j
		c = aR
		goto a
	}
	eF = m.G1
	bM = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[406]))) = bM
	if bM == 0 {
		b = j
		c = aR
		goto a
	}
	K = 1
	eG = m.G1
	bN = m.Env.PyLong_FromLong(m, K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[407]))) = bN
	if bN == 0 {
		b = j
		c = K
		goto a
	}
	eH = m.G1
	bO = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[408]))) = bO
	if bO == 0 {
		b = j
		c = K
		goto a
	}
	eI = m.G1
	bP = m.Env.PyLong_FromLong(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[409]))) = bP
	if bP == 0 {
		b = j
		c = K
		goto a
	}
	eJ = m.G1
	bQ = m.Env.PyLong_FromLong(m, int32(512))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[410]))) = bQ
	if bQ == 0 {
		b = j
		c = K
		goto a
	}
	eK = m.G1
	bR = m.Env.PyLong_FromLong(m, int32(32768))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[411]))) = bR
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
	ab = m.Env.PyUnicode_FromStringAndSize(m, eM+95778, int32(9))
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
	*(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[412]))) = bV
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
	b1 = Fn8489(m, 0, b0+847472, ad)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[413]))) = b1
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
	eS = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[413])))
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
	*(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[412]))) = bY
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
	eV = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[413])))
	b5 = Fn8489(m, eV, aS+847560, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[414]))) = b5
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
	eY = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[415])))
	if eY == 0 {
		goto aA
	}
	aT = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[389])))
	e0 = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[416])))
	e1 = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[417])))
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
	e4 = m.Env.PyDict_GetItemString(m, aU, e3+58219)
	a = m.M
	if e4 != 0 {
		goto aB
	}
	b6 = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[389])))
	e6 = m.Env.PyDict_SetItemString(m, aU, b6+58219, e5)
	a = m.M
	if e6 < 0 {
		goto c
	}
aB:
	k = m.G1
	aV = m.G9
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[418]))) = aV
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[419]))) = aV
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[420]))) = aV
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[421]))) = k + 985860
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[422]))) = k + 985784
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[423]))) = k + 985712
	e7 = Fn8490(m)
	a = m.M
	if e7 < 0 {
		goto c
	}
	e8 = Fn8491(m)
	a = m.M
	if e8 < 0 {
		goto c
	}
	e9 = Fn8492(m)
	a = m.M
	if e9 < 0 {
		goto c
	}
	d = 1
	fa = Fn8493(m)
	a = m.M
	if !(0 <= fa) {
		b = d
		c = 1
		goto a
	}
	fb = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[424])))
	L = Fn8494(m, fc)
	a = m.M
	if L == 0 {
		b = d
		c = 13
		goto a
	}
	b7 = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[390])))
	fe = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[424])))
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
	fh = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[425])))
	N = Fn8494(m, fh)
	a = m.M
	if N == 0 {
		b = d
		c = 14
		goto a
	}
	ca = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[390])))
	fj = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[425])))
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
	fm = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[426])))
	O = Fn8494(m, fm)
	a = m.M
	if O == 0 {
		b = d
		c = 15
		goto a
	}
	cd = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[390])))
	fo = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[426])))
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
	fr = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[427])))
	P = Fn8494(m, fr)
	a = m.M
	if P == 0 {
		b = d
		c = 16
		goto a
	}
	cg = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[390])))
	ft = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[427])))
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
	fw = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[428])))
	Q = Fn8494(m, fw)
	a = m.M
	if Q == 0 {
		b = d
		c = 17
		goto a
	}
	cj = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[390])))
	fy = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[428])))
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
	hy = *(*int64)(unsafe.Add(a, uint32(aW)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(aW)+uint32(_consts[430])))
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = hz
	fA = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[431])))
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = fA
	R = Fn8495(m, e+48)
	a = m.M
	if R == 0 {
		b = d
		c = 19
		goto a
	}
	cm = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[390])))
	fC = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[432])))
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
	cp = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[430])))
	fE = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[390])))
	fF = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[433])))
	s = Fn8496(m, at+847344, cp, cp, fE, fF)
	a = m.M
	if s == 0 {
		b = d
		c = 22
		goto a
	}
	fG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, s)
	a = m.M
	cq = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[390])))
	fI = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[430])))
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
	fL = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[424])))
	l = Fn8497(m, fL)
	a = m.M
	if l == 0 {
		b = d
		c = 42
		goto a
	}
	fM = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[434])))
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
	fR = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[411])))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = fR
	u = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[435])))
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
	fS = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[436])))
	fT = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[430])))
	fU = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[390])))
	fV = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[437])))
	T = Fn8496(m, ae+847360, fS, fT, fU, fV)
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
	U = Fn8498(m, S, e+52, -2147483647)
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
	fX = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[390])))
	fY = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[436])))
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
	f0 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[429])))
	f1 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[430])))
	f2 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[390])))
	f3 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[438])))
	v = Fn8496(m, af+847376, f0, f1, f2, f3)
	a = m.M
	if v == 0 {
		b = d
		c = 53
		goto a
	}
	f4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, v)
	a = m.M
	cL = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[390])))
	f6 = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[429])))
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
	f8 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[439])))
	f9 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[430])))
	ga = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[390])))
	gb = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[440])))
	w = Fn8496(m, ag+847392, f8, f9, ga, gb)
	a = m.M
	if w == 0 {
		b = d
		c = 70
		goto a
	}
	gc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, w)
	a = m.M
	cO = m.G1
	gd = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[390])))
	ge = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[439])))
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
	gg = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[441])))
	gh = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[430])))
	gi = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[390])))
	gj = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[442])))
	x = Fn8496(m, ah+847408, gg, gh, gi, gj)
	a = m.M
	if x == 0 {
		b = d
		c = 85
		goto a
	}
	gk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, x)
	a = m.M
	cR = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[390])))
	gm = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[441])))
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
	gp = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[431])))
	gq = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[430])))
	gr = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[390])))
	gs = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[443])))
	y = Fn8496(m, ai+847424, gp, gq, gr, gs)
	a = m.M
	if y == 0 {
		b = d
		c = 95
		goto a
	}
	gt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, y)
	a = m.M
	cU = m.G1
	gu = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[390])))
	gv = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[431])))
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
	gy = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[428])))
	n = Fn8497(m, gy)
	a = m.M
	if n == 0 {
		b = d
		c = 105
		goto a
	}
	gz = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[444])))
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
	gE = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[445])))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = gE
	o = Fn8498(m, V, e+52, -2147483647)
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
	c3 = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[446])))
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
	gJ = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[390])))
	gK = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[447])))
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
	gN = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[424])))
	p = Fn8497(m, gN)
	a = m.M
	if p == 0 {
		b = d
		c = 106
		goto a
	}
	gO = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[434])))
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
	gS = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[410])))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = gS
	B = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[448])))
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
	gU = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[428])))
	q = Fn8497(m, gU)
	a = m.M
	if q == 0 {
		dL = dm
		dM = C
		goto B
	}
	gV = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[449])))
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
	X = Fn8498(m, C, e+52, -2147483647)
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
	gZ = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[390])))
	g0 = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[450])))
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
	g2 = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[451])))
	g3 = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[430])))
	g4 = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[390])))
	g5 = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[452])))
	D = Fn8496(m, aj+847440, g2, g3, g4, g5)
	a = m.M
	if D == 0 {
		b = d
		c = 109
		goto a
	}
	g6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, D)
	a = m.M
	dy = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[390])))
	g8 = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[451])))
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
	ha = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[453])))
	hb = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[430])))
	hc = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[390])))
	hd = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[454])))
	E = Fn8496(m, ak+847456, ha, hb, hc, hd)
	a = m.M
	if E == 0 {
		b = d
		c = 186
		goto a
	}
	he = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, E)
	a = m.M
	dB = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[390])))
	hg = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[453])))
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
	hi = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[390])))
	hj = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[455])))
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
	m.Env.PyErr_SetString(m, hv, ht+58214)
	a = m.M
	goto e
ad:
	d4 = 0
	goto ae
}
