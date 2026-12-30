//go:build !arm64 && !amd64

package p47

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p46"
	"unsafe"
)

func Fn436(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cA, fX, c, fY, bL, bM, cB, fZ, f0, Q, a0, f1, f2, f3, a1, cC int32
	var q, f4, cD, f5, cE, f6, a2, f7, f8, f9, cF, cG, ga, s, cH, a3 int32
	var cI, cJ, cK, gb, gc, cL, V, cM, bN, cN, cO, cP, ao, gd, cQ, cR int32
	var ge, d, gf, cS, gg, cT, gh, B, gi, gj, gk, gl, cU, gm, cV, gn int32
	var gp, o, bO, bP, bQ, bR, cW, gq, gr, cX, cY, cZ, c0, c1, a4, ap int32
	var gs, c2, a5, gt, bS, a6, a7, a8, c3, a9, f, aq, ba, w, t, x int32
	var u, p, gu, gv, c4, gw, bT, c5, bU, c6, bV, c7, bW, c8, c9, gx int32
	var gy, gz, da, db, dc, e, ar, dd, de, gA, df, gB, dg, gC, gD, R int32
	var dh, gE, gF, di, dj, dk, gG, dl, gH, dm, gI, gJ, C, dn, gK, gL int32
	var as, gM, gN, gO, gP, at, gQ, gR, do, dp, gS, gT, gU, gV, gW, r int32
	var dq, dr, ds, dt, du, gX, gY, au, dv, dw, dx, dy, i, dz, gZ, g0 int32
	var dA, dB, dC, bb, g1, dD, bX, k, bc, h, g, j, g2, g3, dE, g4 int32
	var bY, dF, bZ, dG, dH, b0, b1, dI, dJ, g5, g6, g7, dK, dL, b, l int32
	var dM, dN, b2, dO, bd, g8, av, g9, ha, b3, hb, hc, hd, he, dP, D int32
	var hf, hg, hh, hi, hj, b4, dQ, dR, dS, hk, hl, aw, hm, hn, b5, ho int32
	var hp, hq, dT, E, hr, hs, ht, hu, hv, b6, dU, dV, hw, ax, dW, dX int32
	var dY, dZ, hx, hy, y, d0, d1, d2, hz, hA, hB, hC, d3, d4, d5, d6 int32
	var d7, d8, hD, hE, z, d9, ea, hF, hG, hH, hI, eb, ec, ed, ee, hJ int32
	var ef, hK, eg, hL, hM, v, eh, ei, ej, hN, hO, n, ek, b7, el, em int32
	var en, eo, ep, hP, hQ, hR, hS, eq, er, hT, hU, es, be, et, hV, eu int32
	var hW, hX, hY, b8, bf, ev, ew, ex, ey, hZ, bg, h0, h1, h2, ez, F int32
	var h3, eA, bh, h4, h5, h6, eB, I, h7, h8, eC, h9, ia, eD, eE, eF int32
	var eG, eH, A, eI, eJ, eK, eL, ib, ic, eM, bi, eN, id, ie, ig, ih int32
	var eO, bj, eP, eQ, eR, eS, ii, ij, eT, bk, eU, ik, eV, il, im, in int32
	var b9, bl, eW, eX, eY, ca, cb, eZ, e0, e1, e2, e3, bm, e4, cc, cd int32
	var ce, cf, e5, e6, ay, e7, cg, ch, ci, cj, bn, io, ck, S, ip, e8 int32
	var cl, e9, cm, fa, iq, W, G, J, ir, fb, is, fc, it, iu, fd, bo int32
	var fe, ff, fg, fh, bp, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, fs int32
	var ft, fu, fv, fw, fx, fy, fz, X, Y, Z, aa, ab, ac, ad, ae, af int32
	var az, aA, aB, aC, aD, aE, aF, aG, fA, fB, cn, aH, aI, aJ, aK, aL int32
	var aM, aN, aO, aP, fC, fD, aQ, aR, aS, aT, aU, aV, aW, aX, co, cp int32
	var cq, ag, ah, ai, aj, ak, al, am, an, fE, fF, bq, br, bs, bt, bu int32
	var T, U, fG, fH, fI, fJ, bv, bw, bx, by, bz, bA, bB, bC, fK, cr int32
	var cs, ct, cu, cv, cw, bD, cx, iv, bE, cy, bF, bG, bH, bI, cz, bJ int32
	var fL, K, H, L, N, O, P, fM, fN, fO, fP, fQ, fR, fS, fT, bK int32
	var fU, fV, fW, aY, aZ int32
	var iw int64
	_, _ = f3, f9
	cA = 0
	fX = m.G0
	c = fX - 96
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = cA
	fY = m.G1
	iw = *(*int64)(unsafe.Add(a, uint32(fY)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = iw
	if l3 == cA {
		goto U
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bL < 0 {
		goto b
	}
	if bL == 0 {
		goto U
	}
	switch l2 {
	case 0:
		goto V
	case 1:
		goto aR
	default:
	}
aS:
	*(*int32)(unsafe.Add(a, uint32(c+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 1
	a2 = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = a2 + 23799
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = a2 + 3762
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = a2 + 99017
	f7 = m.G26
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	f9 = m.Env.PyErr_Format(m, f8, a2+98397, c+16)
	a = m.M
b:
	fW = m.G1
	Fn363(m, fW+23791, 112, fW+2861)
	a = m.M
	aY = c
	aZ = 0
f:
	m.G0 = aY + 96
	return aZ
W:
	cH = 124
	a3 = 0
	if s != 0 {
		goto aT
	}
	cI = 0
	bO = cI
	bP = cH
	bQ = cI
X:
	bR = 0
	bv = bO
	bw = bR
	bx = c
	by = bR
	bz = bP
	bA = a3
	bB = bQ
	bC = bR
t:
	fK = m.G1
	Fn363(m, fK+23791, bz, fK+2861)
	a = m.M
	cs = bv
	ct = bw
	cu = bx
	cv = by
	cw = bA
	bD = bB
	cx = bC
aU:
	if bD != 0 {
		goto aV
	}
	K = cx
	H = cu
	L = cs
	N = cv
	O = cw
	P = ct
g:
	if L == 0 {
		goto u
	}
	fM = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fM {
		goto u
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fN
	if fN != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
u:
	if P == 0 {
		goto v
	}
	fO = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fO {
		goto v
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fP
	if fP != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
v:
	if N == 0 {
		goto w
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fQ {
		goto w
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fR
	if fR != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
w:
	if K == 0 {
		goto x
	}
	fS = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fS {
		goto x
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fT
	if fT != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
x:
	bK = *(*int32)(unsafe.Add(a, uint32(H)+68))
	if bK == 0 {
		aY = H
		aZ = O
		goto f
	}
	fU = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < fU {
		aY = H
		aZ = O
		goto f
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = fV
	if fV != 0 {
		aY = H
		aZ = O
		goto f
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
	aY = H
	aZ = O
	goto f
aW:
	ga = m.Env.PyObject_GetAttr(m, q, cD)
	a = m.M
	s = ga
	goto W
aX:
	if Q == 0 {
		goto b
	}
	cF = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cF {
		goto b
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cG
	if cG != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	goto b
y:
	f4 = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[1])))
	f5 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(f5)+72))
	if cE == 0 {
		goto aW
	}
	f6 = m.T0[cE].(func(*base.Module, int32, int32) int32)(m, q, cD)
	a = m.M
	s = f6
	goto W
U:
	if l2 != 1 {
		goto aS
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	cC = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < cC {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = cC + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = a1
	q = a1
	goto y
V:
	fZ = m.G1
	f0 = Fn403(m, l3, l1+l2<<2, c+72, c+68, l2, bL, fZ+23799)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if f0 < 0 {
		goto aX
	}
	if l2 != 0 {
		q = Q
		goto y
	}
	if Q != 0 {
		q = Q
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 1
	a0 = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = a0 + 23799
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = a0 + 3762
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = a0 + 99017
	f1 = m.G26
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	f3 = m.Env.PyErr_Format(m, f2, a0+98397, c+48)
	a = m.M
	goto b
aR:
	bM = *(*int32)(unsafe.Add(a, uint32(l1)))
	cB = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < cB {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = cB + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = bM
	goto V
Y:
	if 1073741823 < cy {
		K = bE
		H = bF
		L = bG
		N = bH
		O = bI
		P = bJ
		goto g
	}
	fL = cy + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = fL
	if fL != 0 {
		K = bE
		H = bF
		L = bG
		N = bH
		O = bI
		P = bJ
		goto g
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
	K = bE
	H = bF
	L = bG
	N = bH
	O = bI
	P = bJ
	goto g
Z:
	cr = 0
	cs = cr
	ct = cr
	cu = c
	cv = cr
	cw = V
	bD = V
	cx = 0
	goto aU
h:
	if T == 0 {
		goto z
	}
	fG = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fG {
		goto z
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fH
	if fH != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
z:
	if U == 0 {
		goto A
	}
	fI = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fI {
		goto A
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fJ
	if fJ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
A:
	bv = bq
	bw = bu
	bx = c
	by = br
	bz = bs
	bA = a3
	bB = d
	bC = bt
	goto t
i:
	fE = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fE {
		bq = ag
		br = ah
		bs = ai
		bt = aj
		bu = ak
		T = am
		U = an
		goto h
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = fF
	if fF != 0 {
		bq = ag
		br = ah
		bs = ai
		bt = aj
		bu = ak
		T = am
		U = an
		goto h
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	bq = ag
	br = ah
	bs = ai
	bt = aj
	bu = ak
	T = am
	U = an
	goto h
B:
	ag = e
	ah = t
	ai = co
	aj = u
	ak = cp
	al = f
	am = cq
	an = 0
	goto i
j:
	if aV == 0 {
		bq = aQ
		br = aR
		bs = aS
		bt = aT
		bu = aU
		T = aW
		U = aX
		goto h
	}
	ag = aQ
	ah = aR
	ai = aS
	aj = aT
	ak = aU
	al = aV
	am = aW
	an = aX
	goto i
C:
	fC = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fC {
		aQ = aH
		aR = aI
		aS = aJ
		aT = aK
		aU = aL
		aV = aM
		aW = aO
		aX = aP
		goto j
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = fD
	if fD != 0 {
		aQ = aH
		aR = aI
		aS = aJ
		aT = aK
		aU = aL
		aV = aM
		aW = aO
		aX = aP
		goto j
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	aQ = aH
	aR = aI
	aS = aJ
	aT = aK
	aU = aL
	aV = aM
	aW = aO
	aX = aP
	goto j
k:
	fA = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < fA {
		goto aa
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = fB
	if fB != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aa:
	cn = 0
	if aF == cn {
		aQ = az
		aR = aA
		aS = aB
		aT = aC
		aU = aD
		aV = aE
		aW = cn
		aX = aG
		goto j
	}
	aH = az
	aI = aA
	aJ = aB
	aK = aC
	aL = aD
	aM = aE
	aN = aF
	aO = cn
	aP = aG
	goto C
c:
	af = X
	az = Y
	aA = Z
	aB = aa
	aC = ab
	aD = ac
	aE = ad
	aF = ae
	aG = 0
	goto k
ab:
	fz = 0
	aH = e
	aI = fw
	aJ = 141
	aK = fx
	aL = i
	aM = f
	aN = fy
	aO = fz
	aP = fz
	goto C
ac:
	bn = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	io = *(*int32)(unsafe.Add(a, uint32(bn)+92))
	ck = io
a0:
	S = *(*int32)(unsafe.Add(a, uint32(ck)))
	if S == 0 {
		goto a1
	}
	ip = m.G5
	if S != ip {
		goto a2
	}
a1:
	e8 = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	if e8 != 0 {
		ck = e8
		goto a0
	}
	cl = 0
	W = cl
	G = cl
	J = cl
a3:
	ir = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[2])))
	is = *(*int32)(unsafe.Add(a, uint32(q)+4))
	fc = *(*int32)(unsafe.Add(a, uint32(is)+76))
	if fc == 0 {
		goto a4
	}
	it = m.T0[fc].(func(*base.Module, int32, int32, int32) int32)(m, q, fb, d)
	a = m.M
	fd = it
a5:
	if -1 < fd {
		goto a6
	}
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+88))
	fe = 0
	*(*int32)(unsafe.Add(a, uint32(bn)+88)) = fe
	if bo == fe {
		goto D
	}
	ff = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < ff {
		goto D
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = fg
	if fg != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
D:
	fh = *(*int32)(unsafe.Add(a, uint32(bn)+92))
	bp = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = W
	if bp == 0 {
		goto E
	}
	fi = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < fi {
		goto E
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = fj
	if fj != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
E:
	if G == 0 {
		goto F
	}
	fk = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fk {
		goto F
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fl
	if fl != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
F:
	if J == 0 {
		goto d
	}
	fm = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fm {
		goto d
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fn
	if fn == 0 {
		goto ad
	}
d:
	fu = *(*int32)(unsafe.Add(a, uint32(d)))
	if fu <= 1073741823 {
		goto a7
	}
	K = cg
	H = c
	L = ch
	N = ci
	O = d
	P = cj
	goto g
a8:
	cW = *(*int32)(unsafe.Add(a, uint32(o)+4))
	gq = m.G22
	if cW == gq {
		goto a9
	}
	gr = m.G16
	if cW != gr {
		goto ba
	}
a9:
	cX = *(*int32)(unsafe.Add(a, uint32(o)))
	if cX <= 1073741823 {
		goto bb
	}
	a9 = 0
	f = o
	aq = 0
G:
	ba = 0
	w = ba
	t = ba
	x = a9
	u = ba
	p = ba
l:
	if aq != 0 {
		goto bc
	}
	gu = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gv = m.G22
	c4 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if gu != gv {
		goto bd
	}
	if c4 <= x {
		goto m
	}
	gw = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(gw+x<<2)))
	c5 = *(*int32)(unsafe.Add(a, uint32(bT)))
	if c5 < 1073741824 {
		bV = bT
		c7 = c5
		goto ae
	}
	bW = bT
af:
	e = bW
	ar = x + 1
be:
	if w == 0 {
		goto H
	}
	dd = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dd {
		goto H
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = de
	if de != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
H:
	gA = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[1])))
	gB = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(gB)+72))
	if dg == 0 {
		goto bf
	}
	gC = m.T0[dg].(func(*base.Module, int32, int32) int32)(m, e, df)
	a = m.M
	R = gC
bg:
	if R != 0 {
		goto bh
	}
	co = 136
	cp = p
	cq = 0
	goto B
aT:
	cJ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cJ {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = cJ + 1
bi:
	cK = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = gb
	gc = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = s
	cL = 0
	V = m.Env.PyObject_VectorcallMethod(m, gc, c+72, int32(-2147483646), cL)
	a = m.M
	cM = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cM {
		goto I
	}
	bN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bN
	if bN != 0 {
		cO = bN
		goto bj
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	cN = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cN {
		goto I
	}
	cO = cN
bj:
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cP
	if cP != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
I:
	ao = 0
	if V == ao {
		bv = ao
		bw = ao
		bx = c
		by = ao
		bz = cH
		bA = a3
		bB = cL
		bC = ao
		goto t
	}
	gd = m.G5
	if V == gd {
		goto bk
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cQ {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = cQ + 1
	goto Z
bk:
	cR = 0
	ge = m.G5
	d = m.Env.PyList_New(m, cR)
	a = m.M
	if d == 0 {
		bO = cR
		bP = 129
		bQ = ge
		goto X
	}
	gf = m.G5
	cS = *(*int32)(unsafe.Add(a, uint32(gf)))
	if 1073741823 < cS {
		goto ag
	}
	gg = m.G5
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(gg))) = cT
	if cT != 0 {
		goto ag
	}
	gh = m.G5
	m.Env.X_Py_Dealloc(m, gh)
	a = m.M
ag:
	B = 0
	gi = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[4])))
	gk = m.Env.PyObject_HasAttrWithError(m, q, gj)
	a = m.M
	switch gk + 1 {
	case 0:
		bv = B
		bw = B
		bx = c
		by = B
		bz = 130
		bA = a3
		bB = d
		bC = B
		goto t
	case 1:
		cg = B
		ch = B
		ci = B
		cj = B
		goto ac
	default:
	}
	gl = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[5])))
	gm = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(gm)+72))
	if cV == 0 {
		goto bl
	}
	gn = m.T0[cV].(func(*base.Module, int32, int32) int32)(m, q, cU)
	a = m.M
	o = gn
bm:
	if o != 0 {
		goto a8
	}
	bO = B
	bP = 135
	bQ = d
	goto X
bl:
	gp = m.Env.PyObject_GetAttr(m, q, cU)
	a = m.M
	o = gp
	goto bm
ah:
	if 1073741823 < bS {
		a9 = a6
		f = a7
		aq = a8
		goto G
	}
	c3 = bS + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = c3
	if c3 != 0 {
		a9 = a6
		f = a7
		aq = a8
		goto G
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	a9 = a6
	f = a7
	aq = a8
	goto G
ba:
	c0 = 135
	c1 = 0
	a4 = m.Env.PyObject_GetIter(m, o)
	a = m.M
	if a4 != 0 {
		goto bn
	}
	ap = 0
	X = o
	Y = c1
	Z = ap
	aa = c0
	ab = ap
	ac = ap
	ad = ap
	ae = ap
	goto c
bb:
	cY = cX + 1
	*(*int32)(unsafe.Add(a, uint32(o))) = cY
	cZ = 0
	bS = cY
	a6 = cZ
	a7 = o
	a8 = cZ
	goto ah
bn:
	gs = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(gs)+112))
	if c2 == 0 {
		a5 = 0
		X = o
		Y = c1
		Z = a5
		aa = c0
		ab = a5
		ac = a5
		ad = a4
		ae = a5
		goto c
	}
	gt = *(*int32)(unsafe.Add(a, uint32(o)))
	bS = gt
	a6 = -1
	a7 = a4
	a8 = c2
	goto ah
m:
	db = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < db {
		goto ai
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dc
	if dc != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ai:
	cg = u
	ch = w
	ci = t
	cj = p
	goto ac
bc:
	c8 = m.T0[aq].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if c8 != 0 {
		e = c8
		ar = x
		goto be
	}
	c9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c9 == 0 {
		goto m
	}
	gx = m.G37
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	gz = Fn423(m, c9, gy)
	a = m.M
	if gz != 0 {
		goto bo
	}
	da = 0
	ag = w
	ah = t
	ai = 135
	aj = u
	ak = p
	al = f
	am = da
	an = da
	goto i
ae:
	*(*int32)(unsafe.Add(a, uint32(bV))) = c7 + 1
	bW = bV
	goto af
bd:
	if c4 <= x {
		goto m
	}
	bU = *(*int32)(unsafe.Add(a, uint32(f+16+x<<2)))
	c6 = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < c6 {
		bW = bU
		goto af
	}
	bV = bU
	c7 = c6
	goto ae
bo:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto m
bf:
	gD = m.Env.PyObject_GetAttr(m, e, df)
	a = m.M
	R = gD
	goto bg
bh:
	dh = 0
	gE = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[4])))
	di = m.Env.PySequence_Contains(m, R, gF)
	a = m.M
	if !(dh <= di) {
		X = R
		Y = e
		Z = t
		aa = 136
		ab = u
		ac = p
		ad = f
		ae = dh
		goto c
	}
	dj = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dj {
		goto aj
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dk
	if dk != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aj:
	if di != 1 {
		w = e
		x = ar
		goto l
	}
	gG = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[1])))
	gH = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dm = *(*int32)(unsafe.Add(a, uint32(gH)+72))
	if dm == 0 {
		goto bp
	}
	gI = m.T0[dm].(func(*base.Module, int32, int32) int32)(m, e, dl)
	a = m.M
	C = gI
bq:
	if C != 0 {
		goto br
	}
	co = 137
	cp = p
	cq = 0
	goto B
bp:
	gJ = m.Env.PyObject_GetAttr(m, e, dl)
	a = m.M
	C = gJ
	goto bq
br:
	dn = *(*int32)(unsafe.Add(a, uint32(C)+4))
	gK = m.G23
	gL = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[4])))
	if dn == gK {
		goto bs
	}
	gM = m.G18
	if dn != gM {
		goto bt
	}
bs:
	gN = m.Env.PyDict_GetItemRef(m, C, as, c+88)
	a = m.M
	if gN != 0 {
		goto e
	}
	gO = *(*int32)(unsafe.Add(a, uint32(as)+4))
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(gO)+87)))
	if gP&4 == 0 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	at = m.Env.PyTuple_Pack(m, int32(1), c)
	a = m.M
	if at == 0 {
		goto e
	}
	gQ = m.G38
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	m.Env.PyErr_SetObject(m, gR, at)
	a = m.M
	do = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < do {
		goto e
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dp
	if dp != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	gS = *(*int32)(unsafe.Add(a, uint32(c)+88))
	r = gS
ak:
	dq = 0
	if r != 0 {
		goto bv
	}
	af = C
	az = e
	aA = t
	aB = 137
	aC = u
	aD = p
	aE = f
	aF = 0
	aG = dq
	goto k
bt:
	gW = m.Env.PyObject_GetItem(m, C, as)
	a = m.M
	r = gW
	goto ak
e:
	gV = *(*int32)(unsafe.Add(a, uint32(c)+88))
	r = gV
	goto ak
bu:
	gT = m.G38
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	m.Env.PyErr_SetObject(m, gU, as)
	a = m.M
	goto e
bv:
	dr = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dr {
		goto al
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ds
	if ds != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
al:
	if p == 0 {
		goto J
	}
	dt = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dt {
		goto J
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = du
	if du != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
J:
	gX = *(*int32)(unsafe.Add(a, uint32(r)+4))
	gY = int32(*(*uint8)(unsafe.Add(a, uint32(gX)+87)))
	if gY&16 != 0 {
		goto bw
	}
	i = r
K:
	dz = *(*int32)(unsafe.Add(a, uint32(i)+4))
	gZ = m.G22
	if dz == gZ {
		goto bx
	}
	g0 = m.G16
	if dz != g0 {
		goto by
	}
bx:
	dA = 0
	dB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dB {
		bX = dA
		k = i
		bc = dA
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = dB + 1
	dC = 0
	bX = dC
	k = i
	bc = dC
am:
	h = bX
	g = t
	j = u
a:
	if bc != 0 {
		goto bz
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	g3 = m.G22
	dE = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if g2 != g3 {
		goto bA
	}
	if dE <= h {
		goto n
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bY = *(*int32)(unsafe.Add(a, uint32(g4+h<<2)))
	dF = *(*int32)(unsafe.Add(a, uint32(bY)))
	if dF < 1073741824 {
		dH = dF
		b0 = bY
		goto an
	}
	b1 = bY
ao:
	b = b1
	l = h + 1
bB:
	if g == 0 {
		goto L
	}
	dM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dM {
		goto L
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dN
	if dN != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
L:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < b2 {
		bd = b2
		goto bC
	}
	dO = b2 + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = dO
	bd = dO
bC:
	g8 = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[1])))
	g9 = m.G5
	if av != g9 {
		goto bD
	}
	ha = m.G5
	if b != ha {
		goto o
	}
	ay = bd
M:
	if 1073741823 < ay {
		h = l
		g = b
		goto a
	}
	e7 = ay + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e7
	if e7 != 0 {
		h = l
		g = b
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	h = l
	g = b
	goto a
bw:
	au = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if au == 0 {
		dv = 0
		ag = e
		ah = t
		ai = 140
		aj = u
		ak = r
		al = f
		am = dv
		an = dv
		goto i
	}
	dw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dw {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = dw + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(au)+16)) = r
	dx = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dx {
		i = au
		goto K
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dy
	if dy != 0 {
		i = au
		goto K
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	i = au
	goto K
by:
	bb = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if bb == 0 {
		co = 141
		cp = i
		cq = 0
		goto B
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(g1)+112))
	if dD == 0 {
		fw = t
		fx = u
		fy = bb
		goto ab
	}
	bX = -1
	k = bb
	bc = dD
	goto am
n:
	dK = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dK {
		w = e
		t = g
		x = ar
		u = j
		p = i
		goto l
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dL
	if dL != 0 {
		w = e
		t = g
		x = ar
		u = j
		p = i
		goto l
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	w = e
	t = g
	x = ar
	u = j
	p = i
	goto l
bz:
	dI = m.T0[bc].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if dI != 0 {
		b = dI
		l = h
		goto bB
	}
	dJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if dJ == 0 {
		goto n
	}
	g5 = m.G37
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	g7 = Fn423(m, dJ, g6)
	a = m.M
	if g7 == 0 {
		fw = g
		fx = j
		fy = k
		goto ab
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
an:
	*(*int32)(unsafe.Add(a, uint32(b0))) = dH + 1
	b1 = b0
	goto ao
bA:
	if dE <= h {
		goto n
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(k+16+h<<2)))
	dG = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < dG {
		b1 = bZ
		goto ao
	}
	dH = dG
	b0 = bZ
	goto an
ap:
	af = b
	az = e
	aA = b
	aB = e6
	aC = j
	aD = i
	aE = f
	aF = k
	aG = dq
	goto k
aq:
	X = b
	Y = e
	Z = b
	aa = e5
	ab = j
	ac = i
	ad = f
	ae = k
	goto c
ar:
	if dS == 0 {
		goto bF
	}
	hk = *(*int32)(unsafe.Add(a, uint32(b)))
	ay = hk
	goto M
o:
	dP = 143
	D = m.Env.PyObject_RichCompare(m, b, av, int32(2))
	a = m.M
	if D == 0 {
		e6 = dP
		goto ap
	}
	hf = m.G33
	if D == hf {
		goto as
	}
	hg = m.G34
	if D == hg {
		goto as
	}
	hh = m.G5
	if D != hh {
		goto bG
	}
as:
	hi = m.G33
	b4 = base.B2i32(D == hi)
bH:
	dQ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dQ {
		goto at
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dR
	if dR != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
at:
	if b4 < 0 {
		e5 = dP
		goto aq
	}
	dS = b4
	goto ar
bD:
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hb = m.G12
	if b3 == hb {
		goto o
	}
	hc = m.G11
	if b3 != hc {
		goto bI
	}
	if b == av {
		ay = bd
		goto M
	}
	goto o
bI:
	hd = m.G15
	if b3 != hd {
		goto o
	}
	if b == av {
		ay = bd
		goto M
	}
	he = m.Env.PyUnicode_Equal(m, b, av)
	a = m.M
	dS = base.B2i32(he != 0)
	goto ar
bG:
	hj = m.Env.PyObject_IsTrue(m, D)
	a = m.M
	b4 = hj
	goto bH
bF:
	hl = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[6])))
	hm = m.G5
	if aw != hm {
		goto bJ
	}
	hn = m.G5
	if b != hn {
		goto p
	}
	ax = 1
q:
	dW = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < dW {
		goto au
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = dX
	if dX != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
au:
	if ax != 0 {
		h = l
		g = b
		goto a
	}
	dY = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < dY {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = dY + 1
bK:
	dZ = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = hx
	hy = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = b
	y = m.Env.PyObject_VectorcallMethod(m, hy, c+88, int32(-2147483646), int32(0))
	a = m.M
	d0 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d0 {
		goto av
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = d1
	if d1 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
av:
	d2 = 146
	if y == 0 {
		bm = d2
		goto r
	}
	hz = m.G33
	if y == hz {
		goto aw
	}
	hA = m.G34
	if y == hA {
		goto aw
	}
	hB = m.G5
	if y != hB {
		goto bL
	}
aw:
	hC = m.G33
	d4 = base.B2i32(y == hC)
bM:
	d5 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < d5 {
		goto ax
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = d6
	if d6 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ax:
	if d4 == 0 {
		goto ay
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d7 {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = d7 + 1
bN:
	d8 = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = hD
	hE = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = b
	z = m.Env.PyObject_VectorcallMethod(m, hE, c+88, int32(-2147483646), int32(0))
	a = m.M
	d9 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d9 {
		goto az
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ea
	if ea != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
az:
	if z == 0 {
		bm = d2
		goto r
	}
	hF = m.G33
	if z == hF {
		goto aA
	}
	hG = m.G34
	if z == hG {
		goto aA
	}
	hH = m.G5
	if z != hH {
		goto bO
	}
aA:
	hI = m.G33
	ec = base.B2i32(z == hI)
bP:
	ed = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ed {
		goto aB
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ee
	if ee != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aB:
	if ec != 0 {
		goto ay
	}
	hJ = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[10])))
	hK = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eg = *(*int32)(unsafe.Add(a, uint32(hK)+72))
	if eg == 0 {
		goto bQ
	}
	hL = m.T0[eg].(func(*base.Module, int32, int32) int32)(m, e, ef)
	a = m.M
	v = hL
bR:
	eh = 147
	if v == 0 {
		bm = eh
		goto r
	}
	ei = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ei {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ei + 1
bS:
	ej = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = hN
	hO = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = v
	n = m.Env.PyObject_VectorcallMethod(m, hO, c+88, int32(-2147483646), int32(0))
	a = m.M
	ek = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ek {
		goto N
	}
	b7 = ek + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = b7
	if b7 != 0 {
		em = b7
		goto bT
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	el = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < el {
		goto N
	}
	em = el
bT:
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = en
	if en != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
N:
	if n == 0 {
		bm = eh
		goto r
	}
	if j == 0 {
		goto O
	}
	eo = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eo {
		goto O
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ep
	if ep != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
O:
	hP = m.G33
	if n == hP {
		goto aC
	}
	hQ = m.G34
	if n == hQ {
		goto aC
	}
	hR = m.G5
	if n != hR {
		goto bU
	}
aC:
	hS = m.G33
	ey = base.B2i32(n == hS)
bV:
	if ey == 0 {
		goto bW
	}
	hZ = m.G1
	bg = m.Env.PyObject_Str(m, n)
	a = m.M
	if bg == 0 {
		goto aD
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[13])))
	h1 = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	h2 = m.G15
	if h1 == h2 {
		F = bg
		goto bX
	}
	ez = Fn424(m, bg, h0)
	a = m.M
	if ez == 0 {
		goto aD
	}
	F = ez
bX:
	h3 = m.G1
	eA = 149
	bh = m.Env.PyObject_Str(m, b)
	a = m.M
	if bh == 0 {
		goto aE
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[13])))
	h5 = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	h6 = m.G15
	if h5 == h6 {
		I = bh
		goto bY
	}
	eB = Fn424(m, bh, h4)
	a = m.M
	if eB == 0 {
		goto aE
	}
	I = eB
bY:
	h7 = m.G1
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = h8
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = F
	eC = *(*int32)(unsafe.Add(a, uint32(F)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = I
	h9 = *(*int32)(unsafe.Add(a, uint32(F)+8))
	ia = *(*int32)(unsafe.Add(a, uint32(I)+8))
	eD = *(*int32)(unsafe.Add(a, uint32(I)+16))
	eE = 25
	eF = 31
	eG = 2
	eH = 7
	A = Fn425(m, c+72, 3, h9+ia+1, eD<<(uint(eE)%32)>>(uint(eF)%32)+int32(uint32(eD)>>(uint(eG)%32))&eH|(eC<<(uint(eE)%32)>>(uint(eF)%32)+int32(uint32(eC)>>(uint(eG)%32))&eH))
	a = m.M
	if A != 0 {
		goto bZ
	}
	af = F
	az = e
	aA = b
	aB = eA
	aC = n
	aD = i
	aE = f
	aF = k
	aG = I
	goto k
b0:
	hw = m.Env.PyUnicode_Equal(m, b, aw)
	a = m.M
	ax = base.B2i32(hw != 0)
	goto q
p:
	dT = 143
	E = m.Env.PyObject_RichCompare(m, b, aw, int32(2))
	a = m.M
	if E == 0 {
		e6 = dT
		goto ap
	}
	hr = m.G33
	if E == hr {
		goto aF
	}
	hs = m.G34
	if E == hs {
		goto aF
	}
	ht = m.G5
	if E != ht {
		goto b1
	}
aF:
	hu = m.G33
	b6 = base.B2i32(E == hu)
b2:
	dU = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dU {
		goto aG
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dV
	if dV != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aG:
	if b6 < 0 {
		e5 = dT
		goto aq
	}
	ax = b6
	goto q
bJ:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ho = m.G12
	if b5 == ho {
		goto p
	}
	hp = m.G11
	if b5 != hp {
		goto b3
	}
	if b != aw {
		goto p
	}
	ax = 1
	goto q
b3:
	hq = m.G15
	if b5 != hq {
		goto p
	}
	if b != aw {
		goto b0
	}
	ax = 1
	goto q
b1:
	hv = m.Env.PyObject_IsTrue(m, E)
	a = m.M
	b6 = hv
	goto b2
P:
	aH = e
	aI = b
	aJ = cc
	aK = cd
	aL = i
	aM = f
	aN = k
	aO = ce
	aP = cf
	goto C
r:
	e4 = 0
	cc = bm
	cd = j
	ce = e4
	cf = e4
	goto P
aH:
	X = e3
	Y = e
	Z = b
	aa = 146
	ab = j
	ac = i
	ad = f
	ae = k
	goto c
bL:
	d3 = m.Env.PyObject_IsTrue(m, y)
	a = m.M
	if d3 < 0 {
		e3 = y
		goto aH
	}
	d4 = d3
	goto bM
aI:
	cc = e0
	cd = n
	ce = e1
	cf = e2
	goto P
aD:
	eZ = 0
	e0 = 149
	e1 = eZ
	e2 = eZ
	goto aI
Q:
	e0 = ca
	e1 = cb
	e2 = 0
	goto aI
ay:
	hT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hU = m.G22
	if hT != hU {
		goto b4
	}
	es = *(*int32)(unsafe.Add(a, uint32(d)+16))
	be = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if es <= be {
		goto aJ
	}
	if be <= es>>1 {
		goto aJ
	}
	et = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < et {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = et + 1
b5:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = be + 1
	hV = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(hV+be<<2))) = b
	h = l
	g = b
	goto a
bO:
	eb = m.Env.PyObject_IsTrue(m, z)
	a = m.M
	if eb < 0 {
		e3 = z
		goto aH
	}
	ec = eb
	goto bP
bQ:
	hM = m.Env.PyObject_GetAttr(m, e, ef)
	a = m.M
	v = hM
	goto bR
bU:
	eq = 0
	er = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if eq <= er {
		ey = er
		goto bV
	}
	ca = 148
	cb = eq
	goto Q
aK:
	cc = 153
	cd = j
	ce = ex
	cf = 0
	goto P
b4:
	hX = m.G1
	hY = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = d
	b8 = 0
	bf = m.Env.PyObject_VectorcallMethod(m, hY, c+88, int32(-2147483646), b8)
	a = m.M
	if bf == b8 {
		ex = b8
		goto aK
	}
	ev = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < ev {
		h = l
		g = b
		goto a
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = ew
	if ew != 0 {
		h = l
		g = b
		goto a
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
	h = l
	g = b
	goto a
aJ:
	eu = 0
	hW = m.Env.PyList_Append(m, d, b)
	a = m.M
	if eu <= hW {
		h = l
		g = b
		goto a
	}
	ex = eu
	goto aK
aE:
	X = F
	Y = e
	Z = b
	aa = eA
	ab = n
	ac = i
	ad = f
	ae = k
	goto c
aL:
	ca = 149
	cb = A
	goto Q
R:
	h = l
	g = b
	j = n
	goto a
bW:
	ii = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ij = m.G22
	if ii != ij {
		goto b6
	}
	eT = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bk = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if eT <= bk {
		goto aM
	}
	if bk <= eT>>1 {
		goto aM
	}
	eU = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < eU {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = eU + 1
b7:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bk + 1
	ik = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(ik+bk<<2))) = b
	goto R
bZ:
	eI = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eI {
		goto aN
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = eJ
	if eJ != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aN:
	eK = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eK {
		goto aO
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eL
	if eL != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aO:
	ib = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ic = m.G22
	if ib != ic {
		goto b8
	}
	eM = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if eM <= bi {
		goto aP
	}
	if bi <= eM>>1 {
		goto aP
	}
	eN = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eN {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = eN + 1
b9:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bi + 1
	id = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(id+bi<<2))) = A
s:
	eR = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eR {
		h = l
		g = b
		j = n
		goto a
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eS
	if eS != 0 {
		h = l
		g = b
		j = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto R
b8:
	ig = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = d
	eO = 0
	bj = m.Env.PyObject_VectorcallMethod(m, ih, c+88, int32(-2147483646), eO)
	a = m.M
	if bj == eO {
		goto aL
	}
	eP = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < eP {
		goto s
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = eQ
	if eQ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
	goto s
aP:
	ie = m.Env.PyList_Append(m, d, A)
	a = m.M
	if 0 <= ie {
		goto s
	}
	goto aL
aQ:
	ca = 151
	cb = eY
	goto Q
b6:
	im = m.G1
	in = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = d
	b9 = 0
	bl = m.Env.PyObject_VectorcallMethod(m, in, c+88, int32(-2147483646), b9)
	a = m.M
	if bl == b9 {
		eY = b9
		goto aQ
	}
	eW = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < eW {
		h = l
		g = b
		j = n
		goto a
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = eX
	if eX != 0 {
		h = l
		g = b
		j = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
	goto R
aM:
	eV = 0
	il = m.Env.PyList_Append(m, d, b)
	a = m.M
	if eV <= il {
		h = l
		g = b
		j = n
		goto a
	}
	eY = eV
	goto aQ
a2:
	e9 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < e9 {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = e9 + 1
ca:
	cm = *(*int32)(unsafe.Add(a, uint32(S)+4))
	fa = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < fa {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = fa + 1
cb:
	iq = m.Env.PyException_GetTraceback(m, S)
	a = m.M
	W = S
	G = cm
	J = iq
	goto a3
a4:
	iu = m.Env.PyObject_SetAttr(m, q, fb, d)
	a = m.M
	fd = iu
	goto a5
ad:
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto d
a6:
	if G == 0 {
		goto S
	}
	fo = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fo {
		goto S
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fp
	if fp != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
S:
	if W == 0 {
		goto T
	}
	fq = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fq {
		goto T
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fr
	if fr != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
T:
	if J == 0 {
		goto d
	}
	fs = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fs {
		goto d
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ft
	if ft != 0 {
		goto d
	}
	goto ad
a7:
	fv = fu + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = fv
	bE = cg
	cy = fv
	bF = c
	bG = ch
	bH = ci
	bI = d
	cz = d
	bJ = cj
	goto Y
aV:
	iv = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = cx
	cy = iv
	bF = cu
	bG = cs
	bH = cv
	bI = cw
	cz = bD
	bJ = ct
	goto Y
}
func Fn1377(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dp, jc, b, jd, b7, b8, dq, b9, je, jf, aa, bn, jg, jh, ji, bo int32
	var dr, d, ds, dt, du, jj, ca, jk, aO, dv, bp, jl, jm, jn, dw, dx int32
	var dy, jo, jp, jq, dz, cb, dA, G, jr, js, bq, cc, dB, dC, dD, dE int32
	var av, aP, dF, dG, dH, c, dI, dJ, dK, dL, dM, cd, aQ, jt, ju, jv int32
	var jw, dN, dO, dP, jx, dQ, jy, dR, jz, jA, l, aR, ab, dS, jB, ce int32
	var jC, aS, dT, dU, jD, jE, jF, dV, B, jG, dW, jH, dX, jI, jJ, y int32
	var dY, dZ, jK, jL, br, cf, d0, d1, d2, d3, aT, aw, d4, d5, jM, jN int32
	var z, d6, d7, d8, d9, cg, jO, jP, ea, bs, eb, jQ, ec, jR, jS, jT int32
	var ch, bt, ed, ee, ef, eg, eh, ei, ej, ek, ax, H, jU, ci, ac, jV int32
	var el, cj, em, ck, en, jW, ad, n, o, eo, ep, jX, cl, jY, aU, eq int32
	var er, jZ, j0, j1, cm, cn, co, I, j2, j3, bu, bv, es, et, eu, ev int32
	var ay, aV, ew, ex, k, ey, ez, bw, eA, eB, eC, j4, j5, eD, eE, bx int32
	var eF, j6, eG, by, eH, eI, aW, j7, j8, j9, ka, cp, eJ, eK, kb, kc int32
	var kd, cq, aX, eL, aY, eM, cr, cs, eN, eO, eP, r, eQ, eR, ct, ke int32
	var cu, J, aZ, eS, eT, eU, eV, kf, eW, eX, kg, kh, ki, kj, kk, eY int32
	var eZ, f, e, e0, e1, e2, e3, e4, e5, e6, e7, e8, kl, km, e9, bz int32
	var fa, kn, fb, ko, kp, kq, cv, bA, fc, fd, kr, fe, ks, ff, kt, ku int32
	var s, bB, fg, cw, kv, kw, t, fh, cx, fi, fj, fk, fl, fm, kx, ky int32
	var ae, fn, cy, fo, fp, fq, cz, kz, fr, kA, fs, kB, kC, ft, fu, fv int32
	var fw, kD, kE, kF, kG, fx, fy, fz, fA, bC, h, fB, kH, fC, kI, kJ int32
	var kK, kL, a0, cA, fD, fE, kM, fF, kN, kO, kP, kQ, kR, fG, kS, fH int32
	var kT, a1, fI, fJ, kU, fK, bD, fL, fM, cB, kV, fN, kW, fO, kX, kY int32
	var cC, a2, cD, kZ, k0, K, k1, fP, k2, fQ, k3, k4, u, fR, fS, k5 int32
	var az, fT, k6, k7, cE, L, fU, fV, fW, k8, k9, fX, la, lb, lc, ld int32
	var le, lf, aA, a3, fY, fZ, cF, cG, f0, f1, bE, af, bF, bG, lg, lh int32
	var f2, f3, f4, f5, cH, a4, bH, li, f6, f7, f8, f9, bI, ga, lj, lk int32
	var N, ll, lm, a5, a6, gb, gc, cI, cJ, gd, ge, ag, a7, bJ, bK, a8 int32
	var gf, gg, gh, gi, gj, ln, lo, aB, cK, cL, lp, lq, aC, gk, gl, gm int32
	var lr, gn, gp, a9, ls, lt, O, ba, gq, gr, gs, lu, lv, lw, lx, ly int32
	var lz, lA, bb, lB, lC, lD, lE, aD, bc, gt, gu, cM, cN, gv, gw, ah int32
	var bd, bL, bM, aE, gx, gy, gz, gA, bN, lF, gB, gC, gD, gE, gF, gG int32
	var cO, cP, cQ, cR, p, q, cS, gH, gI, ai, aj, ak, gJ, v, w, bO int32
	var gK, gL, gM, gN, bP, gO, gP, gQ, gR, P, cT, gS, aF, gT, aG, gU int32
	var C, g, gV, lG, cU, lH, be, gW, gX, lI, lJ, lK, gY, D, lL, gZ int32
	var lM, g0, lN, lO, i, cV, g1, g2, lP, lQ, lR, lS, g3, lT, g4, cW int32
	var g5, cX, cY, g6, g7, cZ, g8, lU, bf, g9, c0, c1, ha, lV, hb, c2 int32
	var aH, lW, lX, lY, bQ, c3, hc, c4, hd, lZ, he, c5, hf, l4, hg, bg int32
	var c6, l5, bR, hh, hi, l6, l7, bS, hj, hk, hl, hm, hn, ho, Q, c7 int32
	var hp, l8, hq, l9, ma, j, hr, mb, c8, mc, bh, hs, ht, md, me, mf int32
	var hu, E, mg, hv, mh, hw, mi, mj, x, hx, hy, mk, aI, hz, ml, mm int32
	var c9, R, hA, hB, hC, hD, mn, mo, hE, mp, mq, mr, ms, mt, mu, da int32
	var db, hF, hG, hH, hI, bi, aJ, hJ, hK, A, hL, hM, hN, hO, hP, hQ int32
	var mv, mw, hR, bT, hS, mx, hT, my, mz, mA, hU, bU, hV, hW, hX, hY int32
	var hZ, h0, h1, h2, mB, dc, mC, bj, h3, h4, mD, mE, mF, h5, F, mG int32
	var mH, dd, de, h6, h7, h8, h9, bk, aK, ia, ib, bV, ic, id, ie, ig int32
	var ih, ii, ij, df, ik, il, dg, im, in, dh, io, ip, iq, bW, ir, is int32
	var it, iu, iv, di, iw, ix, S, T, dj, iy, bX, bY, dk, al, am, an int32
	var ao, ap, iz, bZ, iA, iB, iC, iD, iE, iF, iG, aq, ar, iH, iI, iJ int32
	var iK, iL, iM, aL, aM, U, V, W, bl, X, aN, b0, iN, iO, iP, iQ int32
	var b1, iR, iS, iT, iU, b2, iV, iW, iX, iY, iZ, i0, i1, dl, i2, i3 int32
	var dm, i4, mI, b3, b4, dn, do, b5, i5, as, at, au, i6, i7, Y, Z int32
	var i8, i9, b6, ja, jb, bm int32
	var mJ int64
	_, _, _, _, _, _, _, _, _ = ji, jn, ka, kd, ki, ld, ly, l7, ms
	dp = 0
	jc = m.G0
	b = jc - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dp
	jd = m.G1
	mJ = *(*int64)(unsafe.Add(a, uint32(jd)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = mJ
	if l3 == dp {
		goto an
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if b7 < 0 {
		goto g
	}
	if b7 == 0 {
		goto an
	}
	switch l2 {
	case 0:
		goto ao
	case 1:
		goto bt
	default:
	}
bu:
	*(*int32)(unsafe.Add(a, uint32(b+112))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 1
	bp = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bp + 39871
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bp + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bp + 99017
	jl = m.G26
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	jn = m.Env.PyErr_Format(m, jm, bp+98397, b+96)
	a = m.M
g:
	dA = m.G1
	Fn1009(m, dA+39844, 2759, dA+2354)
	a = m.M
	bm = 0
m:
	m.G0 = b + 176
	return bm
h:
	if Z == 0 {
		goto t
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < i8 {
		goto t
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = i9
	if i9 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
t:
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if b6 == 0 {
		bm = Y
		goto m
	}
	ja = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < ja {
		bm = Y
		goto m
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = jb
	if jb != 0 {
		bm = Y
		goto m
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
	bm = Y
	goto m
n:
	if at == 0 {
		Y = as
		Z = au
		goto h
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < i6 {
		Y = as
		Z = au
		goto h
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = i7
	if i7 != 0 {
		Y = as
		Z = au
		goto h
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	Y = as
	Z = au
	goto h
ap:
	if 1073741823 < do {
		as = b3
		at = b4
		au = b5
		goto n
	}
	i5 = do + -1
	*(*int32)(unsafe.Add(a, uint32(dn))) = i5
	if i5 != 0 {
		as = b3
		at = b4
		au = b5
		goto n
	}
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
	as = b3
	at = b4
	au = b5
	goto n
aq:
	mI = *(*int32)(unsafe.Add(a, uint32(dm)))
	b3 = i2
	b4 = i3
	dn = dm
	do = mI
	b5 = i4
	goto ap
i:
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if b0 == 0 {
		goto u
	}
	iN = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < iN {
		goto u
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = iO
	if iO != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
u:
	if W == 0 {
		goto v
	}
	iP = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < iP {
		goto v
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = iQ
	if iQ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
v:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if b1 == 0 {
		goto w
	}
	iR = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < iR {
		goto w
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = iS
	if iS != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
w:
	if V == 0 {
		goto x
	}
	iT = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < iT {
		goto x
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = iU
	if iU != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
x:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if b2 == 0 {
		goto y
	}
	iV = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < iV {
		goto y
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = iW
	if iW != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
y:
	if X == 0 {
		goto z
	}
	iX = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < iX {
		goto z
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = iY
	if iY != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
z:
	if U == 0 {
		goto A
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < iZ {
		goto A
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = i0
	if i0 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
A:
	i1 = m.G1
	Fn1009(m, i1+39844, bl, i1+2354)
	a = m.M
	dl = 0
	if aM == dl {
		as = dl
		at = aL
		au = aN
		goto n
	}
	i2 = dl
	i3 = aL
	dm = aM
	i4 = aN
	goto aq
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	jt = m.G33
	if d == jt {
		goto ar
	}
	ju = m.G34
	if d == ju {
		goto ar
	}
	jv = m.G5
	if d != jv {
		goto bw
	}
ar:
	jw = m.G33
	dP = base.B2i32(d == jw)
bx:
	if dP != 0 {
		goto by
	}
	jx = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[16])))
	jy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(jy)+72))
	if dR == 0 {
		goto bz
	}
	jz = m.T0[dR].(func(*base.Module, int32, int32) int32)(m, c, dQ)
	a = m.M
	l = jz
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = l
	aR = 0
	ab = 2765
	if l == aR {
		aq = aR
		ar = ab
		goto c
	}
	dS = m.G1
	jB = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[17])))
	ce = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[18])))
	jC = *(*int32)(unsafe.Add(a, uint32(ce)+12))
	aS = m.Env.X_PyDict_GetItem_KnownHash(m, jB, ce, jC)
	a = m.M
	if aS == 0 {
		goto bB
	}
	dT = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < dT {
		B = aS
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = dT + 1
	B = aS
as:
	jG = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(jG)+uint32(_consts[19])))
	jH = *(*int32)(unsafe.Add(a, uint32(B)+4))
	dX = *(*int32)(unsafe.Add(a, uint32(jH)+72))
	if dX == 0 {
		goto bC
	}
	jI = m.T0[dX].(func(*base.Module, int32, int32) int32)(m, B, dW)
	a = m.M
	y = jI
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = y
	if y != 0 {
		goto bE
	}
	iI = aR
	iJ = B
	iK = ab
	iL = 0
bF:
	iM = 0
	aL = iM
	aM = c
	U = iI
	V = iJ
	W = iM
	bl = iK
	X = iL
	aN = d
	goto i
B:
	aQ = 0
	aL = aQ
	aM = aQ
	U = cd
	V = aQ
	W = aQ
	bl = 2763
	X = aQ
	aN = d
	goto i
at:
	jr = *(*int32)(unsafe.Add(a, uint32(G)+4))
	js = m.G32
	if jr == js {
		goto bG
	}
	av = 0
	aP = G
	dF = b + 156
	dG = -2147483648
bH:
	dH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dH
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = av
	c = Fn1001(m, aP, dF, dG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c
	if av == dH {
		goto C
	}
	dI = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dI {
		goto C
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dJ
	if dJ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
C:
	dK = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < dK {
		goto au
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = dL
	if dL != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
au:
	dM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dM
	if c != 0 {
		goto bv
	}
	cd = dM
	goto B
bI:
	dy = m.Env.PyErr_Occurred(m)
	a = m.M
	if dy == 0 {
		goto av
	}
	jo = m.G8
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	jq = m.Env.PyErr_GivenExceptionMatches(m, dy, jp)
	a = m.M
	if jq != 0 {
		goto bJ
	}
	dz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dz
	cd = dz
	goto B
bK:
	if aa == 0 {
		goto g
	}
	dw = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dw {
		goto g
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dx
	if dx != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	goto g
D:
	ds = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ds
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dt {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dt + 1
bL:
	du = m.G1
	jj = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[17])))
	ca = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[20])))
	jk = *(*int32)(unsafe.Add(a, uint32(ca)+12))
	aO = m.Env.X_PyDict_GetItem_KnownHash(m, jj, ca, jk)
	a = m.M
	if aO == 0 {
		goto bI
	}
	dv = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < dv {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = dv + 1
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aO
	G = aO
	goto at
an:
	if l2 != 1 {
		goto bu
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l1)))
	dr = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < dr {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = dr + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bo
	d = bo
	goto D
ao:
	b9 = 0
	je = m.G1
	jf = Fn1155(m, l3, l1+l2<<2, b+152, b9, b+148, l2, b7, je+39871, b9)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if jf < b9 {
		goto bK
	}
	if l2 != 0 {
		d = aa
		goto D
	}
	if aa != 0 {
		d = aa
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b+144))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 1
	bn = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bn + 39871
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bn + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bn + 99017
	jg = m.G26
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	ji = m.Env.PyErr_Format(m, jh, bn+98397, b+128)
	a = m.M
	goto g
bt:
	b8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	dq = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < dq {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = dq + 1
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = b8
	goto ao
av:
	cb = Fn1012(m, ca)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cb
	if cb != 0 {
		G = cb
		goto at
	}
	cd = 0
	goto B
bJ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto av
bG:
	bq = *(*int32)(unsafe.Add(a, uint32(G)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(G)+12))
	dB = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < dB {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = dB + 1
bP:
	dC = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < dC {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = dC + 1
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bq
	dD = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dD {
		goto aw
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dE
	if dE != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aw:
	av = cc
	aP = bq
	dF = b + 152
	dG = 1
	goto bH
c:
	iH = 0
	iI = aq
	iJ = iH
	iK = ar
	iL = iH
	goto bF
bw:
	dN = 0
	dO = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if dN <= dO {
		dP = dO
		goto bx
	}
	aq = dN
	ar = 2764
	goto c
by:
	ax = b + 156
	H = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	jU = *(*int32)(unsafe.Add(a, uint32(H)+92))
	ci = jU
bR:
	ac = *(*int32)(unsafe.Add(a, uint32(ci)))
	if ac == 0 {
		goto bS
	}
	jV = m.G5
	if ac != jV {
		goto bT
	}
bS:
	el = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	if el != 0 {
		ci = el
		goto bR
	}
	cj = 0
	ad = cj
	n = cj
	o = cj
bU:
	eo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eo
	ep = m.G1
	jX = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[17])))
	cl = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[21])))
	jY = *(*int32)(unsafe.Add(a, uint32(cl)+12))
	aU = m.Env.X_PyDict_GetItem_KnownHash(m, jX, cl, jY)
	a = m.M
	if aU == eo {
		goto bV
	}
	eq = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < eq {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = eq + 1
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aU
	I = aU
bX:
	j2 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	j3 = m.G32
	if j2 == j3 {
		goto bY
	}
	ay = 0
	aV = I
	ew = ax
	ex = -2147483647
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ay
	k = Fn1001(m, aV, ew, ex)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = k
	if ay == 0 {
		goto E
	}
	ey = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ey {
		goto E
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = ez
	if ez != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
E:
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bw
	eA = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < eA {
		goto ax
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = eB
	if eB != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
ax:
	if k == 0 {
		cq = bw
		goto F
	}
	eC = *(*int32)(unsafe.Add(a, uint32(k)+4))
	j4 = m.G16
	if eC == j4 {
		goto b0
	}
	j5 = m.G22
	if eC != j5 {
		goto b1
	}
	eD = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if eD != 2 {
		aW = eD
		goto ay
	}
	eE = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(eE)))
	eF = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < eF {
		eG = eE
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = eF + 1
	j6 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	eG = j6
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(eG)+4))
	eH = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < eH {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = eH + 1
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = by
	cr = bx
	cs = by
az:
	eN = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eN {
		goto aA
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eO
	if eO != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	f = cr
	e = cs
G:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	e0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < e0 {
		goto aB
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = e1
	if e1 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aB:
	e2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = e2
	if n == e2 {
		goto H
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < e3 {
		goto H
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = e4
	if e4 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
H:
	if ad == 0 {
		goto I
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < e5 {
		goto I
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = e6
	if e6 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
I:
	if o == 0 {
		goto J
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < e7 {
		goto J
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = e8
	if e8 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
J:
	kl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	km = m.G22
	if kl != km {
		goto b4
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bz = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if e9 <= bz {
		goto aC
	}
	if bz <= e9>>1 {
		goto aC
	}
	fa = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fa {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = fa + 1
b5:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bz + 1
	kn = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(kn+bz<<2))) = f
o:
	kr = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[22])))
	ks = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ff = *(*int32)(unsafe.Add(a, uint32(ks)+72))
	if ff == 0 {
		goto b6
	}
	kt = m.T0[ff].(func(*base.Module, int32, int32) int32)(m, f, fe)
	a = m.M
	s = kt
b7:
	bB = 2776
	if s == 0 {
		cS = bB
		goto K
	}
	fg = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fg {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = fg + 1
b8:
	cw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cw
	kv = m.G1
	kw = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = s
	t = m.Env.PyObject_VectorcallMethod(m, kw, b+152, int32(-2147483647), cw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = t
	fh = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fh {
		goto L
	}
	cx = fh + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cx
	if cx != 0 {
		fj = cx
		goto b9
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	fi = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fi {
		goto L
	}
	fj = fi
b9:
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fk
	if fk != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
L:
	if t == 0 {
		p = cw
		q = bB
		goto a
	}
	fl = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fl {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = fl + 1
ca:
	fm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = fm
	kx = m.G1
	ky = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = t
	ae = m.Env.PyObject_VectorcallMethod(m, ky, b+152, int32(-2147483647), fm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ae
	fn = *(*int32)(unsafe.Add(a, uint32(t)))
	if fn < 1073741824 {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
M:
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cz
	if ae == cz {
		p = cz
		q = bB
		goto a
	}
	kz = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[25])))
	kA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fs = *(*int32)(unsafe.Add(a, uint32(kA)+76))
	if fs == 0 {
		goto cc
	}
	kB = m.T0[fs].(func(*base.Module, int32, int32, int32) int32)(m, c, fr, ae)
	a = m.M
	ft = kB
cd:
	fu = 0
	if ft < fu {
		p = fu
		q = bB
		goto a
	}
	fv = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fv {
		goto aD
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = fw
	if fw != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	kD = m.G33
	if e == kD {
		goto aE
	}
	kE = m.G34
	if e == kE {
		goto aE
	}
	kF = m.G5
	if e != kF {
		goto ce
	}
aE:
	kG = m.G33
	fz = base.B2i32(e == kG)
cf:
	if fz != 0 {
		goto cg
	}
	fA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fA {
		S = f
		T = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fA + 1
	S = f
	T = e
d:
	i2 = c
	i3 = S
	dm = c
	i4 = T
	goto aq
bz:
	jA = m.Env.PyObject_GetAttr(m, c, dQ)
	a = m.M
	l = jA
	goto bA
bB:
	dU = m.Env.PyErr_Occurred(m)
	a = m.M
	if dU == 0 {
		goto ch
	}
	jD = m.G8
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	jF = m.Env.PyErr_GivenExceptionMatches(m, dU, jE)
	a = m.M
	if jF == 0 {
		aq = aR
		ar = ab
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ch:
	dV = Fn1012(m, ce)
	a = m.M
	if dV == 0 {
		aq = aR
		ar = ab
		goto c
	}
	B = dV
	goto as
bC:
	jJ = m.Env.PyObject_GetAttr(m, B, dW)
	a = m.M
	y = jJ
	goto bD
bE:
	dY = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dY {
		goto aF
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dZ
	if dZ != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aF:
	jK = *(*int32)(unsafe.Add(a, uint32(y)+4))
	jL = m.G32
	if jK == jL {
		goto ci
	}
	aT = y
	aw = 0
	d4 = b + 156
	d5 = -2147483647
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aw
	jM = m.G1
	jN = *(*int32)(unsafe.Add(a, uint32(jM)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = jN
	z = Fn1001(m, aT, d4, d5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = z
	if aw == 0 {
		goto N
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < d6 {
		goto N
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = d7
	if d7 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
N:
	d8 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < d8 {
		goto aG
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = d9
	if d9 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aG:
	cg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cg
	if z == cg {
		aq = cg
		ar = ab
		goto c
	}
	jO = *(*int32)(unsafe.Add(a, uint32(l)+4))
	jP = m.G22
	if jO != jP {
		goto ck
	}
	ea = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bs = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if ea <= bs {
		goto aH
	}
	if bs <= ea>>1 {
		goto aH
	}
	eb = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eb {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = eb + 1
cl:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = bs + 1
	jQ = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(jQ+bs<<2))) = z
p:
	ef = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ef {
		goto aI
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eg
	if eg != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	eh = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eh {
		goto aJ
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ei
	if ei != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	ej = *(*int32)(unsafe.Add(a, uint32(c)))
	if ej <= 1073741823 {
		goto cm
	}
	Y = c
	Z = d
	goto h
ci:
	br = *(*int32)(unsafe.Add(a, uint32(y)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(y)+12))
	d0 = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < d0 {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = d0 + 1
cn:
	d1 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < d1 {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = d1 + 1
co:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = br
	d2 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < d2 {
		goto aK
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = d3
	if d3 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aK:
	aT = br
	aw = cf
	d4 = b + 152
	d5 = 2
	goto cj
ck:
	jS = m.G1
	jT = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = l
	ch = 0
	bt = m.Env.PyObject_VectorcallMethod(m, jT, b+152, int32(-2147483646), ch)
	a = m.M
	if bt == ch {
		aq = ch
		ar = ab
		goto c
	}
	ed = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < ed {
		goto p
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = ee
	if ee != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
	goto p
aH:
	ec = 0
	jR = m.Env.PyList_Append(m, l, z)
	a = m.M
	if jR < ec {
		aq = ec
		ar = ab
		goto c
	}
	goto p
cm:
	ek = ej + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ek
	b3 = c
	b4 = 0
	dn = c
	do = ek
	b5 = d
	goto ap
bT:
	em = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < em {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = em + 1
cp:
	ck = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	en = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < en {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = en + 1
cq:
	jW = m.Env.PyException_GetTraceback(m, ac)
	a = m.M
	ad = ac
	n = ck
	o = jW
	goto bU
e:
	iz = *(*int32)(unsafe.Add(a, uint32(H)+92))
	bZ = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(iz))) = ad
	if bZ == 0 {
		goto O
	}
	iA = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < iA {
		goto O
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = iB
	if iB != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
O:
	if n == 0 {
		goto P
	}
	iC = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < iC {
		goto P
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = iD
	if iD != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
P:
	iE = 0
	if o == iE {
		goto Q
	}
	iF = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < iF {
		goto Q
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = iG
	if iG != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
Q:
	aL = iE
	aM = c
	U = al
	V = am
	W = an
	bl = ao
	X = ap
	aN = d
	goto i
q:
	dk = 0
	al = bX
	am = dk
	an = dk
	ao = bY
	ap = dk
	goto e
aL:
	bX = 0
	bY = 2770
	goto q
R:
	iy = 0
	al = dj
	am = j
	an = iy
	ao = 2771
	ap = iy
	goto e
S:
	bX = 0
	bY = 2773
	goto q
b:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if bO == 0 {
		goto T
	}
	gK = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < gK {
		goto T
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = gL
	if gL != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
T:
	if w == 0 {
		goto U
	}
	gM = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gM {
		goto U
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = gN
	if gN != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
U:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if bP == 0 {
		goto V
	}
	gO = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < gO {
		goto V
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = gP
	if gP != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
V:
	if v == 0 {
		goto W
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gQ {
		goto W
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gR
	if gR != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
W:
	P = *(*int32)(unsafe.Add(a, uint32(H)+88))
	cT = 0
	*(*int32)(unsafe.Add(a, uint32(H)+88)) = cT
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cT
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cT
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = P
	if P != 0 {
		goto cr
	}
	gS = 0
	C = gS
	g = gS
X:
	gV = m.G1
	lG = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[17])))
	cU = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[18])))
	lH = *(*int32)(unsafe.Add(a, uint32(cU)+12))
	be = m.Env.X_PyDict_GetItem_KnownHash(m, lG, cU, lH)
	a = m.M
	if be == 0 {
		goto cs
	}
	gW = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < gW {
		D = be
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = gW + 1
	D = be
aM:
	lL = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[28])))
	lM = *(*int32)(unsafe.Add(a, uint32(D)+4))
	g0 = *(*int32)(unsafe.Add(a, uint32(lM)+72))
	if g0 == 0 {
		goto ct
	}
	lN = m.T0[g0].(func(*base.Module, int32, int32) int32)(m, D, gZ)
	a = m.M
	i = lN
cu:
	if i != 0 {
		goto cv
	}
	cV = 0
	al = cV
	am = cV
	an = D
	ao = 2770
	ap = cV
	goto e
bV:
	er = m.Env.PyErr_Occurred(m)
	a = m.M
	if er == 0 {
		goto aN
	}
	jZ = m.G8
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	j1 = m.Env.PyErr_GivenExceptionMatches(m, er, j0)
	a = m.M
	if j1 != 0 {
		goto cw
	}
	cm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cm
	v = cm
	w = cm
	goto b
aN:
	cn = Fn1012(m, cl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cn
	co = 0
	if cn == co {
		v = co
		w = co
		goto b
	}
	I = cn
	goto bX
cw:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aN
bY:
	bu = *(*int32)(unsafe.Add(a, uint32(I)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(I)+8))
	es = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < es {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = es + 1
cx:
	et = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < et {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = et + 1
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bv
	eu = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eu {
		goto aO
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ev
	if ev != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aO:
	ay = bu
	aV = bv
	ew = b + 152
	ex = 2
	goto bZ
b1:
	eP = 0
	r = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if r == eP {
		v = bw
		w = eP
		goto b
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eQ {
		goto aP
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eR
	if eR != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aP:
	ct = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ct
	ke = *(*int32)(unsafe.Add(a, uint32(r)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(ke)+112))
	J = m.T0[cu].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if J == ct {
		eS = ct
		goto cz
	}
	aZ = m.T0[cu].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aZ
	if aZ != 0 {
		goto cA
	}
	eS = 1
cz:
	eT = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eT {
		goto aQ
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eU
	if eU != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aQ:
	eV = 0
	kf = Fn1263(m)
	a = m.M
	if kf != 0 {
		v = J
		w = eV
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eS
	eW = m.G1
	if J != 0 {
		goto cB
	}
	eX = 26280
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eW + eX
	kg = m.G39
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	ki = m.Env.PyErr_Format(m, kh, eW+49410, b+80)
	a = m.M
	v = J
	w = eV
	goto b
cD:
	aX = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aX
	eL = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < eL {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = eL + 1
cE:
	aY = *(*int32)(unsafe.Add(a, uint32(k)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aY
	eM = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < eM {
		cr = aX
		cs = aY
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = eM + 1
	cr = aX
	cs = aY
	goto az
F:
	v = cq
	w = 0
	goto b
ay:
	if aW < 3 {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	j7 = m.G1
	j8 = m.G39
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	ka = m.Env.PyErr_Format(m, j9, j7+98481, b+48)
	a = m.M
	v = bw
	w = 0
	goto b
b0:
	eI = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if eI == 2 {
		goto cD
	}
	aW = eI
	goto ay
cF:
	cp = 0
	if aW < cp {
		cq = cp
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aW
	eJ = m.G1
	if aW == 1 {
		goto cG
	}
	eK = 26280
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eJ + eK
	kb = m.G39
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	kd = m.Env.PyErr_Format(m, kc, eJ+49410, b+64)
	a = m.M
	cq = cp
	goto F
cG:
	eK = 99017
	goto cH
cA:
	kj = m.T0[cu].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	kk = Fn1266(m, kj, 2)
	a = m.M
	if 0 <= kk {
		goto cI
	}
	v = J
	w = r
	goto b
cB:
	eX = 99017
	goto cC
cI:
	eY = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eY {
		f = J
		e = aZ
		goto G
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eZ
	if eZ != 0 {
		f = J
		e = aZ
		goto G
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	f = J
	e = aZ
	goto G
f:
	gJ = 0
	aL = f
	aM = c
	U = ai
	V = gJ
	W = gJ
	bl = aj
	X = ak
	aN = e
	goto i
aR:
	ai = gI
	aj = 2775
	ak = 0
	goto f
b4:
	kp = m.G1
	kq = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = c
	cv = 0
	bA = m.Env.PyObject_VectorcallMethod(m, kq, b+152, int32(-2147483646), cv)
	a = m.M
	if bA == cv {
		gI = cv
		goto aR
	}
	fc = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < fc {
		goto o
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = fd
	if fd != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
	goto o
aC:
	fb = 0
	ko = m.Env.PyList_Append(m, c, f)
	a = m.M
	if fb <= ko {
		goto o
	}
	gI = fb
	goto aR
b6:
	ku = m.Env.PyObject_GetAttr(m, f, fe)
	a = m.M
	s = ku
	goto b7
K:
	gH = 0
	ai = gH
	aj = cS
	ak = gH
	goto f
a:
	ai = p
	aj = q
	ak = 0
	goto f
cb:
	cy = fn + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cy
	if cy == 0 {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	fp = cy
cK:
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fq
	if fq != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto M
cJ:
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	fo = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fo {
		goto M
	}
	fp = fo
	goto cK
cc:
	kC = m.Env.PyObject_SetAttr(m, c, fr, ae)
	a = m.M
	ft = kC
	goto cd
ce:
	fx = 0
	fy = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if fx <= fy {
		fz = fy
		goto cf
	}
	ai = fx
	aj = 2777
	ak = 0
	goto f
cg:
	bC = 0
	h = Fn1176(m, e, bC, bC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = h
	fB = 2779
	if h == bC {
		p = bC
		q = fB
		goto a
	}
	kH = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[29])))
	if h != fC {
		goto cL
	}
	bD = 0
Y:
	fL = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fL {
		goto aS
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fM
	if fM != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aS:
	cB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cB
	if bD == cB {
		goto cM
	}
	kV = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[16])))
	kW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fO = *(*int32)(unsafe.Add(a, uint32(kW)+72))
	if fO == 0 {
		goto cN
	}
	kX = m.T0[fO].(func(*base.Module, int32, int32) int32)(m, c, fN)
	a = m.M
	cC = kX
cO:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cC
	a2 = 2780
	if cC == 0 {
		cS = a2
		goto K
	}
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cD
	kZ = m.G1
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[18])))
	K = Fn998(m, k0)
	a = m.M
	if K != 0 {
		goto cP
	}
	ai = 0
	aj = a2
	ak = cD
	goto f
cL:
	kI = m.G5
	if h == kI {
		bD = 1
		goto Y
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	kK = m.G15
	if kJ != kK {
		goto cQ
	}
	kL = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if kL != 1 {
		goto cR
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	cA = a0 & 32
	fD = int32(uint32(a0)>>2) & 7
	if fD == 1 {
		goto cS
	}
	if fD != 2 {
		goto cT
	}
	if cA == 0 {
		goto cU
	}
	if a0&64 != 0 {
		goto cV
	}
	fE = 28
cW:
	kM = int32(*(*uint16)(unsafe.Add(a, uint32(h+fE))))
	a1 = kM
r:
	if a1 == 59 {
		fI = 2
		goto cX
	}
cR:
	fI = 3
cX:
	bD = base.B2i32(3 == fI)
	goto Y
cQ:
	fJ = 0
	kU = m.Env.PyObject_RichCompare(m, h, fC, int32(3))
	a = m.M
	fK = Fn1191(m, kU)
	a = m.M
	if fK < fJ {
		p = fJ
		q = fB
		goto a
	}
	bD = fK
	goto Y
cT:
	if cA == 0 {
		goto cY
	}
	if a0&64 != 0 {
		goto cZ
	}
	fG = 28
c0:
	fH = h + fG
c1:
	kT = *(*int32)(unsafe.Add(a, uint32(fH)))
	a1 = kT
	goto r
cU:
	kQ = *(*int32)(unsafe.Add(a, uint32(h)+28))
	kR = int32(*(*uint16)(unsafe.Add(a, uint32(kQ))))
	a1 = kR
	goto r
cS:
	if cA == 0 {
		goto c2
	}
	if a0&64 != 0 {
		goto c3
	}
	fF = 28
c4:
	kN = int32(*(*uint8)(unsafe.Add(a, uint32(h+fF))))
	a1 = kN
	goto r
cV:
	fE = 20
	goto cW
c2:
	kO = *(*int32)(unsafe.Add(a, uint32(h)+28))
	kP = int32(*(*uint8)(unsafe.Add(a, uint32(kO))))
	a1 = kP
	goto r
c3:
	fF = 20
	goto c4
cY:
	kS = *(*int32)(unsafe.Add(a, uint32(h)+28))
	fH = kS
	goto c1
cZ:
	fG = 20
	goto c0
Z:
	aL = f
	aM = c
	U = cO
	V = 0
	W = cP
	bl = cQ
	X = cR
	aN = e
	goto i
cM:
	ln = m.G1
	lo = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[30])))
	aB = Fn998(m, lo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aB
	cK = 2785
	if aB == 0 {
		p = cB
		q = cK
		goto a
	}
	cL = 0
	lp = m.G1
	lq = *(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[31])))
	aC = Fn1008(m, aB, lq, cL)
	a = m.M
	if aC == cL {
		p = cL
		q = cK
		goto a
	}
	gk = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < gk {
		goto aT
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = gl
	if gl != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aT:
	gm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gm
	lr = Fn1254(m, c, aC)
	a = m.M
	if lr == -1 {
		gE = gm
		gF = aC
		gG = cK
		goto aU
	}
	gn = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < gn {
		goto aV
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = gp
	if gp != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aV:
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = a9
	ls = m.G1
	lt = *(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[32])))
	O = Fn998(m, lt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = O
	ba = 2786
	if O == a9 {
		p = a9
		q = ba
		goto a
	}
	gq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gr = *(*int32)(unsafe.Add(a, uint32(gq)+56))
	if gr == 0 {
		goto c5
	}
	gs = *(*int32)(unsafe.Add(a, uint32(gr)+4))
	if gs != 0 {
		goto c6
	}
c5:
	lu = *(*int32)(unsafe.Add(a, uint32(gq)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = lu
	lv = m.G1
	lw = m.G26
	lx = *(*int32)(unsafe.Add(a, uint32(lw)))
	ly = m.Env.PyErr_Format(m, lx, lv+62991, b+16)
	a = m.M
	ai = a9
	aj = ba
	ak = 0
	goto f
cN:
	kY = m.Env.PyObject_GetAttr(m, c, fN)
	a = m.M
	cC = kY
	goto cO
cP:
	k1 = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[33])))
	k2 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	fQ = *(*int32)(unsafe.Add(a, uint32(k2)+72))
	if fQ == 0 {
		goto c7
	}
	k3 = m.T0[fQ].(func(*base.Module, int32, int32) int32)(m, K, fP)
	a = m.M
	u = k3
c8:
	if u == 0 {
		ai = K
		aj = a2
		ak = cD
		goto f
	}
	fR = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fR {
		goto aW
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fS
	if fS != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aW:
	k5 = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[34])))
	fT = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < fT {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = fT + 1
c9:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = e
	k6 = m.G1
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = az
	cE = 0
	L = m.Env.PyObject_VectorcallMethod(m, k7, b+152, int32(-2147483646), cE)
	a = m.M
	fU = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < fU {
		goto aX
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = fV
	if fV != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aX:
	if L != 0 {
		goto da
	}
	cO = 0
	cP = u
	cQ = 2782
	cR = cE
	goto Z
c7:
	k4 = m.Env.PyObject_GetAttr(m, K, fP)
	a = m.M
	u = k4
	goto c8
da:
	fW = *(*int32)(unsafe.Add(a, uint32(L)+4))
	k8 = m.G15
	if fW == k8 {
		goto db
	}
	k9 = m.G5
	if L != k9 {
		fX = m.G1
		la = *(*int32)(unsafe.Add(a, uint32(fW)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = fX + 26609
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = la
		lb = m.G26
		lc = *(*int32)(unsafe.Add(a, uint32(lb)))
		ld = m.Env.PyErr_Format(m, lc, fX+26051, b+32)
		a = m.M
		cO = L
		cP = u
		cQ = 2782
		cR = cE
		goto Z
	}
db:
	le = *(*int32)(unsafe.Add(a, uint32(u)+4))
	lf = m.G32
	if le == lf {
		goto dc
	}
	bE = 0
	af = u
	bF = -2147483647
	bG = ax
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = L
	lg = Fn1001(m, af, bG, bF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = lg
	lh = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Fn975(m, lh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	f2 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < f2 {
		goto aY
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = f3
	if f3 != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aY:
	f4 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < f4 {
		goto aZ
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = f5
	if f5 != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aZ:
	cH = 0
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if a4 == cH {
		p = cH
		q = a2
		goto a
	}
	bH = *(*int32)(unsafe.Add(a, uint32(b)+168))
	li = Fn1254(m, bH, a4)
	a = m.M
	if li == -1 {
		p = cH
		q = a2
		goto a
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < f6 {
		goto a0
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = f7
	if f7 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
a0:
	f8 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < f8 {
		goto a1
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = f9
	if f9 != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
a1:
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bI
	ga = 2783
	lj = m.G1
	lk = *(*int32)(unsafe.Add(a, uint32(lj)+uint32(_consts[36])))
	N = Fn998(m, lk)
	a = m.M
	if N == bI {
		p = bI
		q = ga
		goto a
	}
	ll = *(*int32)(unsafe.Add(a, uint32(N)+4))
	lm = m.G32
	if ll == lm {
		goto dd
	}
	ag = N
	a7 = 0
	bJ = -2147483646
	bK = ax
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = a7
	a8 = Fn1001(m, ag, bK, bJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = a8
	Fn975(m, a7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	gf = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < gf {
		goto a2
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = gg
	if gg != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
a2:
	if a8 == 0 {
		cS = ga
		goto K
	}
	gh = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < gh {
		goto a3
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = gi
	if gi != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	gj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gj {
		S = f
		T = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gj + 1
	S = f
	T = e
	goto d
dc:
	aA = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aA
	a3 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	fY = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < fY {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = fY + 1
de:
	fZ = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < fZ {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = fZ + 1
df:
	cF = 2
	cG = b + 152
	f0 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < f0 {
		bE = aA
		af = a3
		bF = cF
		bG = cG
		goto aa
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = f1
	if f1 != 0 {
		bE = aA
		af = a3
		bF = cF
		bG = cG
		goto aa
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	bE = aA
	af = a3
	bF = cF
	bG = cG
	goto aa
dd:
	a5 = *(*int32)(unsafe.Add(a, uint32(N)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(N)+12))
	gb = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < gb {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = gb + 1
dg:
	gc = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < gc {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = gc + 1
dh:
	cI = 3
	cJ = b + 152
	gd = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < gd {
		ag = a5
		a7 = a6
		bJ = cI
		bK = cJ
		goto ab
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ge
	if ge != 0 {
		ag = a5
		a7 = a6
		bJ = cI
		bK = cJ
		goto ab
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	ag = a5
	a7 = a6
	bJ = cI
	bK = cJ
	goto ab
aU:
	cO = gE
	cP = gF
	cQ = gG
	cR = 0
	goto Z
c6:
	lz = m.G1
	lA = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[37])))
	bb = m.T0[gs].(func(*base.Module, int32, int32) int32)(m, e, lA)
	a = m.M
	if bb == 0 {
		p = a9
		q = ba
		goto a
	}
	lB = *(*int32)(unsafe.Add(a, uint32(O)+4))
	lC = m.G32
	if lB == lC {
		goto di
	}
	lD = *(*int32)(unsafe.Add(a, uint32(b)+168))
	lE = *(*int32)(unsafe.Add(a, uint32(b)+164))
	ah = lD
	bd = lE
	bL = -2147483647
	bM = ax
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bb
	aE = Fn1001(m, ah, bM, bL)
	a = m.M
	Fn975(m, bd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	gx = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < gx {
		goto a4
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = gy
	if gy != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
a4:
	gz = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gz {
		goto a5
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = gA
	if gA != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
a5:
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bN
	if aE == bN {
		p = bN
		q = ba
		goto a
	}
	lF = Fn1254(m, c, aE)
	a = m.M
	if lF == -1 {
		gE = bN
		gF = aE
		gG = ba
		goto aU
	}
	gB = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < gB {
		goto a6
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = gC
	if gC != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
a6:
	gD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gD {
		S = f
		T = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gD + 1
	S = f
	T = e
	goto d
di:
	aD = *(*int32)(unsafe.Add(a, uint32(O)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(O)+12))
	gt = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < gt {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = gt + 1
dj:
	gu = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < gu {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = gu + 1
dk:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aD
	cM = 2
	cN = b + 152
	gv = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gv {
		ah = aD
		bd = bc
		bL = cM
		bM = cN
		goto ac
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = gw
	if gw != 0 {
		ah = aD
		bd = bc
		bL = cM
		bM = cN
		goto ac
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	ah = aD
	bd = bc
	bL = cM
	bM = cN
	goto ac
cr:
	aF = *(*int32)(unsafe.Add(a, uint32(P)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aF
	gT = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < gT {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = gT + 1
dl:
	aG = *(*int32)(unsafe.Add(a, uint32(P)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aG
	if aG == 0 {
		C = 0
		g = aF
		goto X
	}
	gU = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < gU {
		C = aG
		g = aF
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = gU + 1
	C = aG
	g = aF
	goto X
cs:
	gX = m.Env.PyErr_Occurred(m)
	a = m.M
	if gX == 0 {
		goto dm
	}
	lI = m.G8
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	lK = m.Env.PyErr_GivenExceptionMatches(m, gX, lJ)
	a = m.M
	if lK == 0 {
		goto aL
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dm:
	gY = Fn1012(m, cU)
	a = m.M
	if gY == 0 {
		goto aL
	}
	D = gY
	goto aM
ct:
	lO = m.Env.PyObject_GetAttr(m, D, gZ)
	a = m.M
	i = lO
	goto cu
cv:
	g1 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < g1 {
		goto a7
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = g2
	if g2 != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
a7:
	if g == i {
		bR = 1
		goto ad
	}
	lP = *(*int32)(unsafe.Add(a, uint32(g)+4))
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)+84))
	if -1 < lQ {
		goto ae
	}
	lR = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if lR&64 == 0 {
		goto ae
	}
	lS = *(*int32)(unsafe.Add(a, uint32(i)+4))
	g3 = *(*int32)(unsafe.Add(a, uint32(lS)+84))
	if -1 < g3 {
		goto a8
	}
	lT = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if lT&64 == 0 {
		goto a8
	}
	g4 = 1
	if g == i {
		bf = g4
		goto j
	}
	cW = *(*int32)(unsafe.Add(a, uint32(g)+172))
	if cW == 0 {
		goto dn
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(cW)+8))
	if 1 <= g5 {
		goto do
	}
	g9 = 0
dp:
	bR = g9
ad:
	hh = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < hh {
		goto a9
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = hi
	if hi != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
a9:
	if P == 0 {
		goto ba
	}
	l6 = *(*int32)(unsafe.Add(a, uint32(P)+20))
	if l6 == C {
		goto ba
	}
	l7 = m.Env.PyException_SetTraceback(m, P, C)
	a = m.M
ba:
	bS = *(*int32)(unsafe.Add(a, uint32(H)+88))
	*(*int32)(unsafe.Add(a, uint32(H)+88)) = P
	if bS == 0 {
		goto af
	}
	hj = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < hj {
		goto af
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = hk
	if hk != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
af:
	if g == 0 {
		goto ag
	}
	hl = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < hl {
		goto ag
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = hm
	if hm != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ag:
	if C == 0 {
		goto ah
	}
	hn = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < hn {
		goto ah
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ho
	if ho != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ah:
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = Q
	if bR != 0 {
		goto dq
	}
	bX = Q
	bY = 2769
	goto q
ae:
	l5 = m.Env.PyErr_GivenExceptionMatches(m, g, i)
	a = m.M
	bR = l5
	goto ad
a8:
	if g3&67108864 == 0 {
		goto ae
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if 1 <= c0 {
		goto dr
	}
	c6 = 0
bb:
	bR = c6
	goto ad
j:
	g9 = bf
	goto dp
dn:
	cZ = g
ds:
	if cZ == 0 {
		goto dt
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(cZ)+128))
	if g8 != i {
		cZ = g8
		goto ds
	}
	bf = g4
	goto j
do:
	cX = cW + 16
	cY = g5 + -1
du:
	g6 = *(*int32)(unsafe.Add(a, uint32(cX)))
	g7 = base.B2i32(g6 == i)
	if g6 == i {
		bf = g7
		goto j
	}
	if cY != 0 {
		cX = cX + 4
		cY = cY + -1
		goto du
	}
	bf = g7
	goto j
dt:
	lU = m.G30
	bf = base.B2i32(i == lU)
	goto j
dr:
	c1 = i + 16
	ha = c0
dv:
	lV = *(*int32)(unsafe.Add(a, uint32(c1)))
	if g == lV {
		goto dw
	}
	hb = ha + -1
	if hb != 0 {
		c1 = c1 + 4
		ha = hb
		goto dv
	}
	c2 = 0
dx:
	aH = *(*int32)(unsafe.Add(a, uint32(i+16+c2<<2)))
	lW = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	lX = *(*int32)(unsafe.Add(a, uint32(lW)+84))
	if -1 < lX {
		goto k
	}
	lY = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+87)))
	if lY&64 == 0 {
		goto k
	}
	bQ = 1
	if g == aH {
		bg = bQ
		goto l
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(g)+172))
	if c3 == 0 {
		goto dy
	}
	hc = *(*int32)(unsafe.Add(a, uint32(c3)+8))
	if hc < 1 {
		goto k
	}
	c4 = c3 + 16
	hd = hc
dz:
	lZ = *(*int32)(unsafe.Add(a, uint32(c4)))
	if lZ == aH {
		bg = bQ
		goto l
	}
	he = hd + -1
	if he == 0 {
		goto k
	}
	c4 = c4 + 4
	hd = he
	goto dz
dw:
	c6 = 1
	goto bb
l:
	c6 = bg
	goto bb
dA:
	bg = 0
	goto l
k:
	hg = c2 + 1
	if hg != c0 {
		c2 = hg
		goto dx
	}
	goto dA
dy:
	c5 = g
dB:
	if c5 == 0 {
		goto dC
	}
	hf = *(*int32)(unsafe.Add(a, uint32(c5)+128))
	if hf != aH {
		c5 = hf
		goto dB
	}
	bg = bQ
	goto l
dC:
	l4 = m.G30
	if aH == l4 {
		bg = bQ
		goto l
	}
	goto k
dq:
	c7 = m.G1
	Fn1009(m, c7+39844, 2769, c7+2354)
	a = m.M
	Fn1169(m, H, b+164, b+172, b+168)
	a = m.M
	hp = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[16])))
	l8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hq = *(*int32)(unsafe.Add(a, uint32(l8)+72))
	if hq == 0 {
		goto dD
	}
	l9 = m.T0[hq].(func(*base.Module, int32, int32) int32)(m, c, hp)
	a = m.M
	j = l9
dE:
	if j != 0 {
		goto dF
	}
	bX = Q
	bY = 2771
	goto q
dD:
	ma = m.Env.PyObject_GetAttr(m, c, hp)
	a = m.M
	j = ma
	goto dE
dF:
	hr = m.G1
	mb = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[17])))
	c8 = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[18])))
	mc = *(*int32)(unsafe.Add(a, uint32(c8)+12))
	bh = m.Env.X_PyDict_GetItem_KnownHash(m, mb, c8, mc)
	a = m.M
	if bh == 0 {
		goto dG
	}
	hs = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < hs {
		E = bh
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = hs + 1
	E = bh
bc:
	mg = m.G1
	hv = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[33])))
	mh = *(*int32)(unsafe.Add(a, uint32(E)+4))
	hw = *(*int32)(unsafe.Add(a, uint32(mh)+72))
	if hw == 0 {
		goto dH
	}
	mi = m.T0[hw].(func(*base.Module, int32, int32) int32)(m, E, hv)
	a = m.M
	x = mi
dI:
	if x != 0 {
		goto dJ
	}
	al = Q
	am = j
	an = 0
	ao = 2771
	ap = E
	goto e
dG:
	ht = m.Env.PyErr_Occurred(m)
	a = m.M
	if ht == 0 {
		goto dK
	}
	md = m.G8
	me = *(*int32)(unsafe.Add(a, uint32(md)))
	mf = m.Env.PyErr_GivenExceptionMatches(m, ht, me)
	a = m.M
	if mf == 0 {
		dj = Q
		goto R
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dK:
	hu = Fn1012(m, c8)
	a = m.M
	if hu == 0 {
		dj = Q
		goto R
	}
	E = hu
	goto bc
dH:
	mj = m.Env.PyObject_GetAttr(m, E, hv)
	a = m.M
	x = mj
	goto dI
dJ:
	hx = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < hx {
		goto bd
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = hy
	if hy != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
bd:
	mk = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[38])))
	hz = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < hz {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = hz + 1
dL:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = d
	ml = m.G1
	mm = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aI
	c9 = 0
	R = m.Env.PyObject_VectorcallMethod(m, mm, b+152, int32(-2147483646), c9)
	a = m.M
	hA = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < hA {
		goto be
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = hB
	if hB != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
be:
	hC = 2772
	if R == 0 {
		al = x
		am = j
		an = c9
		ao = hC
		ap = 0
		goto e
	}
	hD = *(*int32)(unsafe.Add(a, uint32(R)+4))
	mn = m.G15
	if hD == mn {
		goto dM
	}
	mo = m.G5
	if R != mo {
		hE = m.G1
		mp = *(*int32)(unsafe.Add(a, uint32(hD)+12))
		*(*int32)(unsafe.Add(a, uint32(b))) = hE + 26609
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = mp
		mq = m.G26
		mr = *(*int32)(unsafe.Add(a, uint32(mq)))
		ms = m.Env.PyErr_Format(m, mr, hE+26051, b)
		a = m.M
		al = x
		am = j
		an = c9
		ao = hC
		ap = R
		goto e
	}
dM:
	mt = *(*int32)(unsafe.Add(a, uint32(x)+4))
	mu = m.G32
	if mt == mu {
		goto dN
	}
	bi = x
	aJ = 0
	hJ = -2147483647
	hK = ax
dO:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aJ
	A = Fn1001(m, bi, hK, hJ)
	a = m.M
	if aJ == 0 {
		goto ai
	}
	hL = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < hL {
		goto ai
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = hM
	if hM != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
ai:
	hN = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < hN {
		goto bf
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = hO
	if hO != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
bf:
	hP = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < hP {
		goto bg
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = hQ
	if hQ != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
bg:
	if A != 0 {
		goto dP
	}
	dj = 0
	goto R
dN:
	da = *(*int32)(unsafe.Add(a, uint32(x)+8))
	db = *(*int32)(unsafe.Add(a, uint32(x)+12))
	hF = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < hF {
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(db))) = hF + 1
dQ:
	hG = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < hG {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(da))) = hG + 1
dR:
	hH = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < hH {
		goto bh
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = hI
	if hI != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
bh:
	bi = da
	aJ = db
	hJ = 2
	hK = b + 152
	goto dO
dP:
	mv = *(*int32)(unsafe.Add(a, uint32(j)+4))
	mw = m.G22
	if mv != mw {
		goto dS
	}
	hR = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bT = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if hR <= bT {
		goto bi
	}
	if bT <= hR>>1 {
		goto bi
	}
	hS = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < hS {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = hS + 1
dT:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = bT + 1
	mx = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(mx+bT<<2))) = A
s:
	hY = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < hY {
		goto bj
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = hZ
	if hZ != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
bj:
	h0 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < h0 {
		goto bk
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = h1
	if h1 != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
bk:
	h2 = m.G1
	mB = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[17])))
	dc = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[36])))
	mC = *(*int32)(unsafe.Add(a, uint32(dc)+12))
	bj = m.Env.X_PyDict_GetItem_KnownHash(m, mB, dc, mC)
	a = m.M
	if bj == 0 {
		goto dU
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < h3 {
		F = bj
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = h3 + 1
	F = bj
bl:
	mG = *(*int32)(unsafe.Add(a, uint32(F)+4))
	mH = m.G32
	if mG == mH {
		goto dV
	}
	bk = F
	aK = 0
	ia = -2147483646
	ib = ax
dW:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aK
	bV = Fn1001(m, bk, ib, ia)
	a = m.M
	if aK == 0 {
		goto aj
	}
	ic = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < ic {
		goto aj
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = id
	if id != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aj:
	ie = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < ie {
		goto bm
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = ig
	if ig != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
bm:
	if bV == 0 {
		goto S
	}
	ih = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < ih {
		goto bn
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = ii
	if ii != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
bn:
	ij = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ij {
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ij + 1
dX:
	df = *(*int32)(unsafe.Add(a, uint32(b)+172))
	ik = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < ik {
		goto bo
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(df))) = il
	if il != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	dg = *(*int32)(unsafe.Add(a, uint32(b)+168))
	im = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < im {
		goto bp
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = in
	if in != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	dh = *(*int32)(unsafe.Add(a, uint32(b)+164))
	io = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < io {
		goto bq
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(dh))) = ip
	if ip != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
bq:
	iq = *(*int32)(unsafe.Add(a, uint32(H)+92))
	bW = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(iq))) = ad
	ir = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ir
	if bW == ir {
		goto ak
	}
	is = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < is {
		goto ak
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = it
	if it != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
ak:
	if n == 0 {
		goto al
	}
	iu = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < iu {
		goto al
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = iv
	if iv != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
al:
	di = 0
	if o == di {
		goto am
	}
	iw = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < iw {
		goto am
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ix
	if ix != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	S = di
	T = d
	goto d
dY:
	hW = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < hW {
		goto s
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = hX
	if hX != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
	goto s
br:
	al = hV
	am = j
	an = A
	ao = 2771
	ap = 0
	goto e
dS:
	mz = m.G1
	mA = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = j
	hU = 0
	bU = m.Env.PyObject_VectorcallMethod(m, mA, b+152, int32(-2147483646), hU)
	a = m.M
	if bU != 0 {
		goto dY
	}
	hV = hU
	goto br
bi:
	hT = 0
	my = m.Env.PyList_Append(m, j, A)
	a = m.M
	if my < hT {
		hV = hT
		goto br
	}
	goto s
dU:
	h4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h4 == 0 {
		goto dZ
	}
	mD = m.G8
	mE = *(*int32)(unsafe.Add(a, uint32(mD)))
	mF = m.Env.PyErr_GivenExceptionMatches(m, h4, mE)
	a = m.M
	if mF == 0 {
		goto S
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dZ:
	h5 = Fn1012(m, dc)
	a = m.M
	if h5 == 0 {
		goto S
	}
	F = h5
	goto bl
dV:
	dd = *(*int32)(unsafe.Add(a, uint32(F)+8))
	de = *(*int32)(unsafe.Add(a, uint32(F)+12))
	h6 = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < h6 {
		goto d0
	}
	*(*int32)(unsafe.Add(a, uint32(de))) = h6 + 1
d0:
	h7 = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < h7 {
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(dd))) = h7 + 1
d1:
	h8 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < h8 {
		goto bs
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = h9
	if h9 != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
bs:
	bk = dd
	aK = de
	ia = 3
	ib = b + 152
	goto dW
am:
	S = di
	T = d
	goto d
}
func Fn3004(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var jF, b, a1, jG, cy, cz, dR, cA, dS, cB, dT, cC, dU, cD, dV, cE int32
	var dW, cF, dX, cG, dY, cH, jH, jI, jJ, jK, cI, dZ, jL, jM, d0, jN int32
	var jO, jP, jQ, d1, jR, jS, d2, jT, bG, d3, a2, d4, jU, d5, jV, d6 int32
	var a3, jW, cJ, jX, cK, jY, cL, d7, cM, d8, cN, d9, cO, ea, cP, eb int32
	var cQ, ec, cR, ed, cS, ee, jZ, j0, cT, ef, j1, j2, eg, j3, j4, j5 int32
	var j6, eh, j7, j8, ei, j9, bH, ej, cU, ek, ka, el, kb, em, a4, kc int32
	var en, eo, kd, ke, kf, P, B, Q, a5, q, C, c, s, ep, kg, kh int32
	var ki, kj, kk, kl, eq, er, es, R, et, eu, ev, ew, ex, e, ey, ez int32
	var eA, cV, km, kn, w, eB, eC, ko, a6, kp, kq, cW, kr, ks, kt, eD int32
	var G, eE, ku, kv, kw, kx, ky, cX, eF, eG, eH, kz, a7, eI, eJ, kA int32
	var cY, eK, kB, kC, eL, kD, kE, eM, eN, eO, eP, f, eQ, kF, S, eR int32
	var kG, kH, D, eS, eT, eU, eV, eW, bI, kI, kJ, kK, kL, eX, eY, eZ int32
	var e0, e1, kM, kN, kO, kP, e2, e3, kQ, cZ, e4, kR, kS, a8, e5, e6 int32
	var e7, kT, T, e8, kU, kV, x, e9, fa, fb, fc, fd, bJ, fe, kW, kX int32
	var ff, fg, fh, fi, fj, bK, bL, bM, bN, bO, bP, kY, fk, fl, kZ, c0 int32
	var bQ, bR, bS, fm, g, bT, a9, fn, c1, j, k, l, d, z, k0, k1 int32
	var fo, k2, c2, fp, c3, fq, c4, fr, c5, fs, ft, k3, k4, k5, fu, fv int32
	var n, av, fw, k6, k7, fx, fy, bU, fz, k8, fA, c6, fB, fC, ba, k9 int32
	var la, lb, lc, fD, fE, fF, ld, le, lf, bV, fG, c7, fH, fI, fJ, c8 int32
	var bb, bc, fK, fL, y, fM, fN, lg, c9, U, bd, lh, li, fO, fP, fQ int32
	var fR, fS, h, o, fT, fU, fV, fW, lj, da, fX, lk, ll, H, fY, fZ int32
	var f0, f1, lm, ln, V, f2, f3, f4, f5, lo, lp, aw, f6, f7, f8, f9 int32
	var ga, gb, gc, gd, ge, lq, bW, lr, E, gf, gg, ls, lt, lu, gh, I int32
	var lv, lw, db, dc, gi, gj, gk, gl, be, gm, ax, gn, bX, gp, gq, gr int32
	var gs, gt, gu, gv, gw, lx, ly, lz, gx, J, lA, lB, dd, de, gy, gz int32
	var gA, gB, bf, gC, ay, gD, bY, gE, gF, gG, gH, gI, gJ, gK, i, lC int32
	var lD, lE, lF, gL, gM, gN, gO, gP, gQ, lG, df, lH, bg, gR, gS, lI int32
	var lJ, lK, gT, K, lL, gU, lM, gV, lN, lO, F, gW, gX, W, gY, gZ int32
	var g0, lP, g1, lQ, lR, dg, dh, g2, g3, g4, g5, az, g6, g7, bh, bZ int32
	var g8, g9, ha, hb, hc, hd, he, hf, hg, hh, di, hi, hj, hk, hl, hm int32
	var lS, hn, ho, lT, lU, lV, hp, hq, hr, hs, ht, hu, hv, X, bi, bj int32
	var bk, bl, bm, bn, bo, hw, hx, hy, lW, hz, lX, dj, lY, bp, hA, hB int32
	var lZ, l4, l5, hC, L, l6, l7, dk, dl, hD, hE, hF, hG, bq, aA, hH int32
	var hI, b0, hJ, hK, hL, hM, hN, hO, Y, l8, dm, l9, br, hP, hQ, ma int32
	var mb, mc, hR, N, md, hS, me, hT, mf, mg, A, bs, hU, hV, hW, mh int32
	var dn, mi, bt, hX, hY, mj, mk, ml, hZ, O, mm, mn, do, dp, h0, h1 int32
	var h2, h3, aB, h4, bu, h5, dq, h6, h7, h8, h9, aC, b1, ia, ib, mo int32
	var mp, dr, ds, ic, id, ie, ig, bv, aD, ih, ii, b2, ij, ik, il, im int32
	var in, io, ip, iq, aE, dt, du, dv, dw, dx, b3, ir, dy, t, p, u int32
	var v, is, mq, mr, aF, it, iu, iv, iw, ix, ms, mt, mu, mv, iy, iz int32
	var iA, mw, mx, b4, iB, iC, iD, iE, my, mz, iF, iG, iH, dz, dA, dB int32
	var dC, dD, dE, dF, dG, dH, iI, dI, dJ, dK, dL, dM, dN, dO, dP, b5 int32
	var iJ, iK, aG, aH, aI, aJ, aK, aL, aM, aN, iL, iM, Z, aa, ab, ac int32
	var ad, ae, af, bw, bx, by, bz, bA, bB, bC, iN, iO, ag, ah, ai, aj int32
	var ak, al, am, an, aO, aP, aQ, aR, aS, aT, aU, aV, iP, iQ, b6, b7 int32
	var b8, b9, ca, cb, cc, iR, cd, ce, cf, iS, iT, iU, iV, iW, ao, ap int32
	var aq, ar, as, at, au, iX, bD, aW, aX, r, aY, aZ, a0, iY, iZ, i0 int32
	var i1, i2, i3, i4, i5, i6, i7, cg, i8, i9, ch, ja, jb, ci, jc, jd int32
	var cj, je, jf, ck, jg, jh, cl, ji, jj, cm, jk, jl, cn, jm, jn, dQ int32
	var co, mA, mB, mC, cp, jo, jp, cq, jq, jr, cr, js, jt, cs, ju, jv int32
	var ct, jw, jx, cu, jy, jz, cv, jA, jB, cw, jC, jD, jE, bE, bF int32
	var cx, mD, mE, mF, mG int64
	_, _, _, _, _, _ = kc, kf, lc, lf, lV, mC
	jF = m.G0
	b = jF - 192
	m.G0 = b
	cx = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cx
	a1 = m.G1
	jG = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = jG
	mD = *(*int64)(unsafe.Add(a, uint32(a1)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = mD
	mE = *(*int64)(unsafe.Add(a, uint32(a1)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = mE
	mF = *(*int64)(unsafe.Add(a, uint32(a1)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = mF
	mG = *(*int64)(unsafe.Add(a, uint32(a1)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = mG
	if l3 == 0 {
		goto ah
	}
	cy = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cy < 0 {
		goto u
	}
	if cy == 0 {
		goto ah
	}
	switch l2 {
	case 0:
		goto ai
	case 1:
		goto aj
	case 2:
		goto ak
	case 3:
		goto al
	case 4:
		goto am
	case 5:
		goto an
	case 6:
		goto ao
	case 7:
		goto ap
	case 8:
		goto bF
	default:
	}
bG:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	a4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = a4 + 46369
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a4 + 26280
	kc = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto bH
	}
	en = a4 + 7019
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = en
	if l2 < 3 {
		goto bJ
	}
	eo = 8
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eo
	kd = m.G26
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	kf = m.Env.PyErr_Format(m, ke, a4+98397, b)
	a = m.M
i:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if cq == 0 {
		goto v
	}
	jq = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < jq {
		goto v
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = jr
	if jr != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
v:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if cr == 0 {
		goto w
	}
	js = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < js {
		goto w
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = jt
	if jt != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
w:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if cs == 0 {
		goto x
	}
	ju = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < ju {
		goto x
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = jv
	if jv != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
x:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if ct == 0 {
		goto y
	}
	jw = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < jw {
		goto y
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = jx
	if jx != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
y:
	cu = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if cu == 0 {
		goto z
	}
	jy = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < jy {
		goto z
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = jz
	if jz != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
z:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if cv == 0 {
		goto A
	}
	jA = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < jA {
		goto A
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = jB
	if jB != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
A:
	cw = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if cw == 0 {
		goto B
	}
	jC = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < jC {
		goto B
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = jD
	if jD != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
B:
	jE = m.G1
	Fn2814(m, jE+46347, 745, jE+3024)
	a = m.M
	bE = 0
	bF = b
j:
	m.G0 = bF + 192
	return bE
u:
	cp = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if cp == 0 {
		goto i
	}
	jo = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < jo {
		goto i
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = jp
	if jp != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
	goto i
C:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = dQ
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 3
	co = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = co + 46369
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = co + 7679
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = co + 26280
	mA = m.G26
	mB = *(*int32)(unsafe.Add(a, uint32(mA)))
	mC = m.Env.PyErr_Format(m, mB, co+98397, b+80)
	a = m.M
	goto u
a:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+180))
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+176))
	q = *(*int32)(unsafe.Add(a, uint32(b)+172))
	C = *(*int32)(unsafe.Add(a, uint32(b)+164))
	c = *(*int32)(unsafe.Add(a, uint32(b)+160))
	s = *(*int32)(unsafe.Add(a, uint32(b)+168))
	ep = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ep {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ep + 1
bL:
	kg = *(*int32)(unsafe.Add(a, uint32(s)+4))
	kh = int32(*(*uint8)(unsafe.Add(a, uint32(kg)+87)))
	if kh&4 == 0 {
		goto bM
	}
	e = s
k:
	ey = 0
	ez = m.Env.PySequence_Contains(m, c, q)
	a = m.M
	if ez < ey {
		iR = ey
		goto aq
	}
	if ez != 0 {
		goto ar
	}
	eA = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eA {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = eA + 1
bN:
	cV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cV
	km = m.G1
	kn = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = q
	w = m.Env.PyObject_VectorcallMethod(m, kn, b+112, int32(-2147483647), cV)
	a = m.M
	eB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eB {
		goto as
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eC
	if eC != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
as:
	if w == 0 {
		iR = cV
		goto aq
	}
	ko = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[45])))
	kp = m.G5
	if a6 != kp {
		goto bO
	}
	kq = m.G5
	if w != kq {
		goto l
	}
	a7 = 1
m:
	eI = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eI {
		goto at
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eJ
	if eJ != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
at:
	if a7 == 0 {
		goto ar
	}
	kA = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[46])))
	eK = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < eK {
		f = cY
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = eK + 1
	kB = m.G1
	kC = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[46])))
	f = kC
au:
	eQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eQ {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eQ + 1
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	kF = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[47])))
	if S == 0 {
		eW = c
		goto bQ
	}
	eR = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eR {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = eR + 1
bR:
	kG = m.G1
	kH = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[48])))
	D = m.Env.PyObject_VectorcallMethod(m, kH, b+112, int32(-2147483646), S)
	a = m.M
	eS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eS {
		goto av
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eT
	if eT != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
av:
	eU = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eU {
		goto aw
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eV
	if eV != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aw:
	if D != 0 {
		goto bS
	}
	eW = 0
bQ:
	bI = 0
	dB = bI
	dC = bI
	dD = bI
	dE = eW
	dF = 770
	dG = f
	dH = bI
bT:
	if dE != 0 {
		goto bU
	}
	ag = dB
	ah = b
	ai = dC
	aj = dD
	ak = e
	al = dF
	am = dH
	an = dG
e:
	if ai == 0 {
		b6 = ag
		b7 = ah
		b8 = aj
		b9 = ak
		ca = al
		cb = am
		cc = an
		goto D
	}
	aO = ag
	aP = ah
	aQ = ai
	aR = aj
	aS = ak
	aT = al
	aU = am
	aV = an
E:
	iP = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < iP {
		b6 = aO
		b7 = aP
		b8 = aR
		b9 = aS
		ca = aT
		cb = aU
		cc = aV
		goto D
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = iQ
	if iQ != 0 {
		b6 = aO
		b7 = aP
		b8 = aR
		b9 = aS
		ca = aT
		cb = aU
		cc = aV
		goto D
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	b6 = aO
	b7 = aP
	b8 = aR
	b9 = aS
	ca = aT
	cb = aU
	cc = aV
D:
	ao = b9
	ap = b6
	aq = b7
	ar = cc
	as = b8
	at = ca
	au = cb
b:
	iX = m.G1
	Fn2814(m, iX+46347, at, iX+3024)
	a = m.M
	bD = ao
	aW = 0
	aX = ap
	r = aq
	aY = ar
	aZ = as
	a0 = au
ax:
	if aY == 0 {
		goto F
	}
	iY = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < iY {
		goto F
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = iZ
	if iZ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
F:
	if aZ == 0 {
		goto G
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < i0 {
		goto G
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = i1
	if i1 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
G:
	if a0 == 0 {
		goto H
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < i2 {
		goto H
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = i3
	if i3 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
H:
	if aX == 0 {
		goto I
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < i4 {
		goto I
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = i5
	if i5 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
I:
	i6 = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < i6 {
		goto ay
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = i7
	if i7 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
ay:
	cg = *(*int32)(unsafe.Add(a, uint32(r)+160))
	if cg == 0 {
		goto J
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < i8 {
		goto J
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = i9
	if i9 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
J:
	ch = *(*int32)(unsafe.Add(a, uint32(r)+164))
	if ch == 0 {
		goto K
	}
	ja = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < ja {
		goto K
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = jb
	if jb != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
K:
	ci = *(*int32)(unsafe.Add(a, uint32(r)+168))
	if ci == 0 {
		goto L
	}
	jc = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < jc {
		goto L
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = jd
	if jd != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
L:
	cj = *(*int32)(unsafe.Add(a, uint32(r)+172))
	if cj == 0 {
		goto M
	}
	je = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < je {
		goto M
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = jf
	if jf != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
M:
	ck = *(*int32)(unsafe.Add(a, uint32(r)+176))
	if ck == 0 {
		goto N
	}
	jg = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < jg {
		goto N
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = jh
	if jh != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
N:
	cl = *(*int32)(unsafe.Add(a, uint32(r)+180))
	if cl == 0 {
		goto O
	}
	ji = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < ji {
		goto O
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = jj
	if jj != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
O:
	cm = *(*int32)(unsafe.Add(a, uint32(r)+184))
	if cm == 0 {
		goto P
	}
	jk = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < jk {
		goto P
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = jl
	if jl != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
P:
	cn = *(*int32)(unsafe.Add(a, uint32(r)+188))
	if cn == 0 {
		bE = aW
		bF = r
		goto j
	}
	jm = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < jm {
		bE = aW
		bF = r
		goto j
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = jn
	if jn != 0 {
		bE = aW
		bF = r
		goto j
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
	bE = aW
	bF = r
	goto j
ah:
	switch l2 + -3 {
	case 0:
		goto az
	case 1:
		goto aA
	case 2:
		goto aB
	case 3:
		goto aC
	case 4:
		goto aD
	case 5:
		goto bV
	default:
		goto bG
	}
ai:
	cH = 0
	jH = m.G1
	jI = Fn2916(m, l3, l1+l2<<2, b+112, cH, b+160, l2, cy, jH+46369, cH)
	a = m.M
	if jI < cH {
		goto u
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if jJ != 0 {
		goto bW
	}
	jK = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[49])))
	dZ = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < dZ {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = dZ + 1
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cI
bW:
	jL = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if jL != 0 {
		goto bY
	}
	jM = m.G33
	d0 = *(*int32)(unsafe.Add(a, uint32(jM)))
	if 1073741823 < d0 {
		goto bZ
	}
	jN = m.G33
	*(*int32)(unsafe.Add(a, uint32(jN))) = d0 + 1
bZ:
	jO = m.G33
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = jO
bY:
	jP = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if jP != 0 {
		goto b0
	}
	jQ = m.G5
	d1 = *(*int32)(unsafe.Add(a, uint32(jQ)))
	if 1073741823 < d1 {
		goto b1
	}
	jR = m.G5
	*(*int32)(unsafe.Add(a, uint32(jR))) = d1 + 1
b1:
	jS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = jS
b0:
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if d2 != 0 {
		a2 = d2
		goto b2
	}
	jT = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[50])))
	d3 = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < d3 {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = d3 + 1
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bG
	a2 = bG
b2:
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if d4 != 0 {
		a3 = d4
		goto b4
	}
	jU = m.G34
	d5 = *(*int32)(unsafe.Add(a, uint32(jU)))
	if 1073741823 < d5 {
		goto b5
	}
	jV = m.G34
	*(*int32)(unsafe.Add(a, uint32(jV))) = d5 + 1
b5:
	d6 = m.G34
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = d6
	a3 = d6
b4:
	if 2 < uint32(l2) {
		P = a2
		B = a3
		goto a
	}
	jW = *(*int32)(unsafe.Add(a, uint32(b+160+l2<<2)))
	if jW != 0 {
		goto b6
	}
	dQ = l2
	goto C
aj:
	cG = *(*int32)(unsafe.Add(a, uint32(l1)))
	dY = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < dY {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = dY + 1
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cG
	goto ai
ak:
	cF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dX = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < dX {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = dX + 1
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cF
	goto aj
al:
	cE = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dW = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < dW {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = dW + 1
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cE
	goto ak
am:
	cD = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	dV = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < dV {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = dV + 1
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cD
	goto al
an:
	cC = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	dU = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < dU {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = dU + 1
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cC
	goto am
ao:
	cB = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	dT = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < dT {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = dT + 1
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cB
	goto an
ap:
	cA = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	dS = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < dS {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = dS + 1
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cA
	goto ao
bF:
	cz = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	dR = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < dR {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = dR + 1
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cz
	goto ap
b6:
	cJ = l2 + 1
	if cJ == 3 {
		P = a2
		B = a3
		goto a
	}
	jX = *(*int32)(unsafe.Add(a, uint32(b+160+cJ<<2)))
	if jX == 0 {
		dQ = cJ
		goto C
	}
	cK = l2 + 2
	if cK == 3 {
		P = a2
		B = a3
		goto a
	}
	jY = *(*int32)(unsafe.Add(a, uint32(b+160+cK<<2)))
	if jY == 0 {
		dQ = cK
		goto C
	}
	P = a2
	B = a3
	goto a
az:
	cQ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ec = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < ec {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(cQ))) = ec + 1
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < ed {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = ed + 1
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(l1)))
	ee = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < ee {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = ee + 1
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cS
	jZ = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if jZ != 0 {
		goto ci
	}
	j0 = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[49])))
	ef = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < ef {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = ef + 1
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cT
ci:
	j1 = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if j1 != 0 {
		goto ck
	}
	j2 = m.G33
	eg = *(*int32)(unsafe.Add(a, uint32(j2)))
	if 1073741823 < eg {
		goto cl
	}
	j3 = m.G33
	*(*int32)(unsafe.Add(a, uint32(j3))) = eg + 1
cl:
	j4 = m.G33
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = j4
ck:
	j5 = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if j5 != 0 {
		goto cm
	}
	j6 = m.G5
	eh = *(*int32)(unsafe.Add(a, uint32(j6)))
	if 1073741823 < eh {
		goto cn
	}
	j7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(j7))) = eh + 1
cn:
	j8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = j8
cm:
	ei = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if ei != 0 {
		cU = ei
		goto co
	}
	j9 = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[50])))
	ej = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < ej {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = ej + 1
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bH
	cU = bH
co:
	ek = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if ek != 0 {
		P = cU
		B = ek
		goto a
	}
	ka = m.G34
	el = *(*int32)(unsafe.Add(a, uint32(ka)))
	if 1073741823 < el {
		goto cq
	}
	kb = m.G34
	*(*int32)(unsafe.Add(a, uint32(kb))) = el + 1
cq:
	em = m.G34
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = em
	P = cU
	B = em
	goto a
aA:
	cP = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	eb = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < eb {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = eb + 1
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cP
	goto az
aB:
	cO = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ea = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < ea {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(cO))) = ea + 1
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cO
	goto aA
aC:
	cN = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	d9 = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < d9 {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = d9 + 1
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cN
	goto aB
aD:
	cM = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	d8 = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < d8 {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = d8 + 1
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cM
	goto aC
bV:
	cL = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	d7 = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < d7 {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = d7 + 1
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cL
	goto aD
bH:
	en = a4 + 7679
	goto bI
bJ:
	eo = 3
	goto bK
aE:
	iW = 0
	ao = iS
	ap = iW
	aq = b
	ar = iT
	as = iU
	at = iV
	au = iW
	goto b
n:
	iS = cd
	iT = ce
	iU = 0
	iV = cf
	goto aE
bM:
	ki = m.G33
	if Q == ki {
		goto aF
	}
	kj = m.G34
	if Q == kj {
		goto aF
	}
	kk = m.G5
	if Q != kk {
		goto cw
	}
aF:
	kl = m.G33
	es = base.B2i32(Q == kl)
cx:
	if es != 0 {
		goto cy
	}
	e = s
	goto k
cw:
	eq = 0
	er = m.Env.PyObject_IsTrue(m, Q)
	a = m.M
	if eq <= er {
		es = er
		goto cx
	}
	cd = s
	ce = eq
	cf = 763
	goto n
cy:
	R = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if R == 0 {
		cd = s
		ce = 0
		cf = 764
		goto n
	}
	et = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < et {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = et + 1
cz:
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = Q
	eu = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eu {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = eu + 1
cA:
	*(*int32)(unsafe.Add(a, uint32(R)+20)) = P
	ev = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ev {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ev + 1
cB:
	*(*int32)(unsafe.Add(a, uint32(R)+24)) = s
	ew = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ew {
		e = R
		goto k
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ex
	if ex != 0 {
		e = R
		goto k
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	e = R
	goto k
aq:
	cd = e
	ce = iR
	cf = 766
	goto n
Q:
	iN = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < iN {
		ag = bx
		ah = b
		ai = by
		aj = bz
		ak = e
		al = bA
		am = bB
		an = bC
		goto e
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = iO
	if iO != 0 {
		ag = bx
		ah = b
		ai = by
		aj = bz
		ak = e
		al = bA
		am = bB
		an = bC
		goto e
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
	ag = bx
	ah = b
	ai = by
	aj = bz
	ak = e
	al = bA
	am = bB
	an = bC
	goto e
c:
	if Z == 0 {
		ag = aa
		ah = b
		ai = ab
		aj = ac
		ak = e
		al = ad
		am = ae
		an = af
		goto e
	}
	bw = Z
	bx = aa
	by = ab
	bz = ac
	bA = ad
	bB = ae
	bC = af
	goto Q
o:
	iL = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < iL {
		Z = aG
		aa = aH
		ab = aI
		ac = aJ
		ad = aK
		ae = aL
		af = aM
		goto c
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = iM
	if iM != 0 {
		Z = aG
		aa = aH
		ab = aI
		ac = aJ
		ad = aK
		ae = aL
		af = aM
		goto c
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	Z = aG
	aa = aH
	ab = aI
	ac = aJ
	ad = aK
	ae = aL
	af = aM
	goto c
aG:
	iJ = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < iJ {
		goto aH
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = iK
	if iK != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
aH:
	if dP == 0 {
		Z = dI
		aa = dJ
		ab = dK
		ac = dL
		ad = dM
		ae = dN
		af = dO
		goto c
	}
	aG = dI
	aH = dJ
	aI = dK
	aJ = dL
	aK = dM
	aL = dN
	aM = dO
	aN = dP
	goto o
R:
	iS = e
	iT = f
	iU = dz
	iV = dA
	goto aE
S:
	dz = 0
	dA = 772
	goto R
d:
	is = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < is {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = is + 1
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = q
	mq = m.G1
	mr = *(*int32)(unsafe.Add(a, uint32(mq)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	aF = m.Env.PyObject_VectorcallMethod(m, mr, b+112, int32(-2147483646), int32(0))
	a = m.M
	it = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < it {
		goto aI
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = iu
	if iu != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aI:
	if aF != 0 {
		goto cD
	}
	ao = e
	ap = t
	aq = b
	ar = p
	as = u
	at = 789
	au = v
	goto b
aJ:
	dy = 0
	t = dy
	p = ir
	u = dy
	v = dy
	goto d
T:
	dz = 0
	dA = 774
	goto R
U:
	b3 = 0
	bw = A
	bx = b3
	by = b3
	bz = b3
	bA = 775
	bB = b3
	bC = f
	goto Q
V:
	m.Env.X_Py_Dealloc(m, dw)
	a = m.M
	t = dt
	p = du
	u = dv
	v = dx
	goto d
aK:
	lW = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(lW)+uint32(_consts[52])))
	if hy != 0 {
		goto cE
	}
	lX = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(lX)+uint32(_consts[53])))
	lY = *(*int32)(unsafe.Add(a, uint32(dj)+12))
	bp = m.Env.X_PyDict_GetItem_KnownHash(m, hz, dj, lY)
	a = m.M
	if bp == 0 {
		goto cF
	}
	hA = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < hA {
		L = bp
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = hA + 1
	L = bp
aL:
	l6 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	l7 = m.G32
	if l6 == l7 {
		goto cG
	}
	bq = L
	aA = 0
	hH = -2147483645
	hI = b + 112 | 4
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aA
	b0 = Fn2806(m, bq, hI, hH)
	a = m.M
	if aA == 0 {
		goto W
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < hJ {
		goto W
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = hK
	if hK != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
W:
	hL = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < hL {
		goto aM
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = hM
	if hM != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
aM:
	if b0 == 0 {
		goto S
	}
	hN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < hN {
		ir = b0
		goto aJ
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = hO
	Y = 0
	if hO == Y {
		dt = Y
		du = b0
		dv = Y
		dw = f
		dx = Y
		goto V
	}
	t = Y
	p = b0
	u = Y
	v = Y
	goto d
f:
	hw = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < hw {
		goto aN
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = hx
	if hx != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aN:
	dB = bi
	dC = bk
	dD = bl
	dE = bm
	dF = bn
	dG = bj
	dH = bo
	goto bT
aO:
	X = hp
	bi = hq
	bj = hr
	bk = hu
	bl = hs
	bm = 0
	bn = ht
	bo = hv
	goto f
p:
	fn = b + 112 | 4
	c1 = 0
	j = c1
	k = c1
	l = c1
	d = a8
	z = bT
g:
	if a9 != 0 {
		goto cI
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	k1 = m.G22
	fo = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if k0 != k1 {
		goto cJ
	}
	if fo <= z {
		goto q
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	c2 = *(*int32)(unsafe.Add(a, uint32(k2+z<<2)))
	fp = *(*int32)(unsafe.Add(a, uint32(c2)))
	if fp < 1073741824 {
		c4 = c2
		fr = fp
		goto aP
	}
	c5 = c2
aQ:
	n = c5
	av = z + 1
cK:
	fw = *(*int32)(unsafe.Add(a, uint32(n)+4))
	k6 = m.G16
	if fw == k6 {
		goto cL
	}
	k7 = m.G22
	if fw != k7 {
		goto cM
	}
	fx = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if fx != 2 {
		ba = fx
		goto aR
	}
	fy = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(fy)))
	fz = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < fz {
		fA = fy
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = fz + 1
	k8 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	fA = k8
cN:
	c6 = *(*int32)(unsafe.Add(a, uint32(fA)+4))
	fB = *(*int32)(unsafe.Add(a, uint32(c6)))
	if fB <= 1073741823 {
		fI = bU
		fJ = fB
		c8 = c6
		goto aS
	}
	bb = bU
	bc = c6
aT:
	fK = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fK {
		h = bb
		o = bc
		goto r
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fL
	if fL == 0 {
		fQ = n
		fR = bb
		fS = bc
		goto aU
	}
	h = bb
	o = bc
r:
	if k == 0 {
		goto X
	}
	fT = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fT {
		goto X
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fU
	if fU != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
X:
	if l == 0 {
		goto Y
	}
	fV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fV {
		goto Y
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fW
	if fW != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Y:
	lj = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(lj)+uint32(_consts[50])))
	fX = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < fX {
		H = da
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(da))) = fX + 1
	lk = m.G1
	ll = *(*int32)(unsafe.Add(a, uint32(lk)+uint32(_consts[50])))
	H = ll
cO:
	if j == 0 {
		goto Z
	}
	fY = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fY {
		goto Z
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fZ
	if fZ != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
Z:
	f0 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < f0 {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = f0 + 1
cP:
	f1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = f1
	lm = m.G1
	ln = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = h
	V = m.Env.PyObject_VectorcallMethod(m, ln, b+112, int32(-2147483647), f1)
	a = m.M
	f2 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < f2 {
		goto aV
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = f3
	if f3 != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aV:
	if V != 0 {
		goto cQ
	}
	di = 781
aW:
	hi = H
	hj = di
cR:
	ag = hi
	ah = b
	ai = g
	aj = h
	ak = e
	al = hj
	am = o
	an = d
	goto e
aX:
	if 1073741823 < c0 {
		g = bQ
		bT = bR
		a9 = bS
		goto p
	}
	fm = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fm
	if fm != 0 {
		g = bQ
		bT = bR
		a9 = bS
		goto p
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	g = bQ
	bT = bR
	a9 = bS
	goto p
cS:
	kY = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	fk = *(*int32)(unsafe.Add(a, uint32(kY)+112))
	if fk != 0 {
		goto cT
	}
	fl = 0
	hp = x
	hq = fl
	hr = a8
	hs = fj
	ht = fi
	hu = bK
	hv = fl
	goto aO
s:
	bP = 0
	X = bL
	bi = bP
	bj = bM
	bk = bP
	bl = bN
	bm = bP
	bn = bO
	bo = bP
	goto f
ar:
	eL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eL {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eL + 1
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = q
	kD = m.G1
	kE = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	eM = 0
	eN = m.Env.PyObject_VectorcallMethod(m, kE, b+112, int32(-2147483646), eM)
	a = m.M
	eO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eO {
		goto aY
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eP
	if eP != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aY:
	if eN != 0 {
		f = eN
		goto au
	}
	cd = e
	ce = eM
	cf = 769
	goto n
cV:
	kz = m.Env.PyUnicode_Equal(m, w, a6)
	a = m.M
	a7 = base.B2i32(kz != 0)
	goto m
l:
	eD = 766
	G = m.Env.PyObject_RichCompare(m, w, a6, int32(2))
	a = m.M
	if G != 0 {
		goto cW
	}
	eE = 0
	bL = w
	bM = eE
	bN = eE
	bO = eD
	goto s
bO:
	cW = *(*int32)(unsafe.Add(a, uint32(w)+4))
	kr = m.G12
	if cW == kr {
		goto l
	}
	ks = m.G11
	if cW != ks {
		goto cX
	}
	if w != a6 {
		goto l
	}
	a7 = 1
	goto m
cX:
	kt = m.G15
	if cW != kt {
		goto l
	}
	if w != a6 {
		goto cV
	}
	a7 = 1
	goto m
cW:
	ku = m.G33
	if G == ku {
		goto aZ
	}
	kv = m.G34
	if G == kv {
		goto aZ
	}
	kw = m.G5
	if G != kw {
		goto cY
	}
aZ:
	kx = m.G33
	cX = base.B2i32(G == kx)
cZ:
	eF = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eF {
		goto a0
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eG
	if eG != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
a0:
	eH = 0
	if eH <= cX {
		a7 = cX
		goto m
	}
	bL = w
	bM = eH
	bN = 0
	bO = eD
	goto s
cY:
	ky = m.Env.PyObject_IsTrue(m, G)
	a = m.M
	cX = ky
	goto cZ
bS:
	kI = m.G33
	if D == kI {
		goto a1
	}
	kJ = m.G34
	if D == kJ {
		goto a1
	}
	kK = m.G5
	if D != kK {
		goto c0
	}
a1:
	kL = m.G33
	eZ = base.B2i32(D == kL)
c1:
	e0 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < e0 {
		goto a2
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = e1
	if e1 != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
a2:
	if eZ != 0 {
		goto c2
	}
	kM = m.G33
	if f == kM {
		goto a3
	}
	kN = m.G34
	if f == kN {
		goto a3
	}
	kO = m.G5
	if f != kO {
		goto c3
	}
a3:
	kP = m.G33
	hy = base.B2i32(f == kP)
	goto aK
c0:
	eX = 0
	eY = m.Env.PyObject_IsTrue(m, D)
	a = m.M
	if eX <= eY {
		eZ = eY
		goto c1
	}
	bL = D
	bM = f
	bN = eX
	bO = 770
	goto s
c2:
	kQ = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[50])))
	e4 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < e4 {
		a8 = cZ
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(cZ))) = e4 + 1
	kR = m.G1
	kS = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[50])))
	a8 = kS
c4:
	e5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < e5 {
		goto a4
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = e6
	if e6 != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
a4:
	e7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e7 {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = e7 + 1
c5:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	kT = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[54])))
	if T != 0 {
		goto c6
	}
	fd = c
c7:
	bJ = 0
	Z = fd
	aa = bJ
	ab = bJ
	ac = bJ
	ad = 778
	ae = bJ
	af = a8
	goto c
c3:
	e2 = 0
	e3 = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if e2 <= e3 {
		hy = e3
		goto aK
	}
	dz = e2
	dA = 771
	goto R
c8:
	fe = *(*int32)(unsafe.Add(a, uint32(x)+4))
	kW = m.G22
	if fe == kW {
		goto c9
	}
	kX = m.G16
	if fe != kX {
		goto da
	}
c9:
	ff = *(*int32)(unsafe.Add(a, uint32(x)))
	if ff <= 1073741823 {
		goto db
	}
	g = x
	bT = 0
	a9 = 0
	goto p
c6:
	e8 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < e8 {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = e8 + 1
dc:
	kU = m.G1
	kV = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[55])))
	x = m.Env.PyObject_VectorcallMethod(m, kV, b+112, int32(-2147483647), T)
	a = m.M
	e9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e9 {
		goto a5
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fa
	if fa != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
a5:
	fb = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fb {
		goto a6
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fc
	if fc != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
a6:
	if x != 0 {
		goto c8
	}
	fd = 0
	goto c7
da:
	fi = 778
	fj = 0
	bK = m.Env.PyObject_GetIter(m, x)
	a = m.M
	if bK != 0 {
		goto cS
	}
	bL = x
	bM = a8
	bN = fj
	bO = fi
	goto s
db:
	fg = ff + 1
	*(*int32)(unsafe.Add(a, uint32(x))) = fg
	fh = 0
	c0 = fg
	bQ = x
	bR = fh
	bS = fh
	goto aX
cT:
	kZ = *(*int32)(unsafe.Add(a, uint32(x)))
	c0 = kZ
	bQ = bK
	bR = -1
	bS = fk
	goto aX
a7:
	hl = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hl {
		goto a8
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = hm
	if hm != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
a8:
	lS = Fn2951(m)
	a = m.M
	if lS != 0 {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = hk
	hn = m.G1
	if U != 0 {
		goto de
	}
	ho = 26280
df:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hn + ho
	lT = m.G39
	lU = *(*int32)(unsafe.Add(a, uint32(lT)))
	lV = m.Env.PyErr_Format(m, lU, hn+49410, b+64)
	a = m.M
dd:
	Z = U
	aa = j
	ab = g
	ac = k
	ad = 778
	ae = l
	af = d
	goto c
aa:
	di = 782
	goto aW
ab:
	di = 784
	goto aW
a9:
	hi = i
	hj = hh
	goto cR
dg:
	hh = 788
	goto a9
q:
	fu = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fu {
		t = j
		p = d
		u = k
		v = l
		goto d
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fv
	if fv != 0 {
		t = j
		p = d
		u = k
		v = l
		goto d
	}
	dt = j
	du = d
	dv = k
	dw = g
	dx = l
	goto V
cI:
	fs = m.T0[a9].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if fs != 0 {
		n = fs
		av = z
		goto cK
	}
	ft = m.Env.PyErr_Occurred(m)
	a = m.M
	if ft == 0 {
		goto q
	}
	k3 = m.G37
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)))
	k5 = Fn2838(m, ft, k4)
	a = m.M
	if k5 != 0 {
		goto dh
	}
	aO = j
	aP = b
	aQ = g
	aR = k
	aS = e
	aT = 778
	aU = l
	aV = d
	goto E
aP:
	*(*int32)(unsafe.Add(a, uint32(c4))) = fr + 1
	c5 = c4
	goto aQ
cJ:
	if fo <= z {
		goto q
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(g+16+z<<2)))
	fq = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < fq {
		c5 = c3
		goto aQ
	}
	c4 = c3
	fr = fq
	goto aP
dh:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
aU:
	m.Env.X_Py_Dealloc(m, fQ)
	a = m.M
	h = fR
	o = fS
	goto r
di:
	fM = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fM {
		goto ba
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fN
	if fN != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ba:
	lg = *(*int32)(unsafe.Add(a, uint32(y)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(lg)+112))
	U = m.T0[c9].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	if U != 0 {
		goto dj
	}
	hk = 0
	goto a7
bb:
	hp = n
	hq = j
	hr = d
	hs = k
	ht = 778
	hu = g
	hv = l
	goto aO
cM:
	y = m.Env.PyObject_GetIter(m, n)
	a = m.M
	if y != 0 {
		goto di
	}
	goto bb
aS:
	*(*int32)(unsafe.Add(a, uint32(c8))) = fJ + 1
	bb = fI
	bc = c8
	goto aT
dk:
	bV = *(*int32)(unsafe.Add(a, uint32(n)+16))
	fG = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < fG {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = fG + 1
dl:
	c7 = *(*int32)(unsafe.Add(a, uint32(n)+20))
	fH = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741824 <= fH {
		bb = bV
		bc = c7
		goto aT
	}
	fI = bV
	fJ = fH
	c8 = c7
	goto aS
aR:
	if ba < 3 {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	k9 = m.G1
	la = m.G39
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	lc = m.Env.PyErr_Format(m, lb, k9+98481, b+32)
	a = m.M
	goto bb
cL:
	fC = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if fC == 2 {
		goto dk
	}
	ba = fC
	goto aR
dm:
	fD = 0
	if ba < fD {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ba
	fE = m.G1
	if ba == 1 {
		goto do
	}
	fF = 26280
dp:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fE + fF
	ld = m.G39
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	lf = m.Env.PyErr_Format(m, le, fE+49410, b+48)
	a = m.M
dn:
	X = n
	bi = j
	bj = d
	bk = g
	bl = k
	bm = fD
	bn = 778
	bo = l
	goto f
do:
	fF = 99017
	goto dp
dj:
	bd = m.T0[c9].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	if bd == 0 {
		hk = 1
		goto a7
	}
	lh = m.T0[c9].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	li = Fn2950(m, lh, 2)
	a = m.M
	if !(0 <= li) {
		dI = U
		dJ = j
		dK = g
		dL = k
		dM = 778
		dN = l
		dO = d
		dP = y
		b5 = bd
		goto aG
	}
	fO = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fO {
		h = U
		o = bd
		goto r
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fP
	if fP != 0 {
		h = U
		o = bd
		goto r
	}
	fQ = y
	fR = U
	fS = bd
	goto aU
cQ:
	f4 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < f4 {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = f4 + 1
dq:
	f5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = f5
	lo = m.G1
	lp = *(*int32)(unsafe.Add(a, uint32(lo)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = C
	aw = m.Env.PyObject_VectorcallMethod(m, lp, b+112, int32(-2147483647), f5)
	a = m.M
	f6 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < f6 {
		goto bc
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = f7
	if f7 != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
bc:
	f8 = 781
	if aw == 0 {
		X = V
		bi = H
		bj = d
		bk = g
		bl = h
		bm = 0
		bn = f8
		bo = o
		goto f
	}
	f9 = Fn2938(m, V, aw)
	a = m.M
	if !(0 <= f9) {
		X = V
		bi = H
		bj = d
		bk = g
		bl = h
		bm = aw
		bn = f8
		bo = o
		goto f
	}
	ga = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ga {
		goto bd
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = gb
	if gb != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bd:
	gc = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < gc {
		goto be
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = gd
	if gd != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
be:
	ge = m.G1
	lq = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[52])))
	bW = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[53])))
	lr = *(*int32)(unsafe.Add(a, uint32(bW)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, lq, bW, lr)
	a = m.M
	if f9 == 0 {
		goto dr
	}
	if E == 0 {
		goto ds
	}
	gf = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < gf {
		I = E
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = gf + 1
	I = E
bf:
	lv = *(*int32)(unsafe.Add(a, uint32(I)+4))
	lw = m.G32
	if lv == lw {
		goto dt
	}
	be = I
	gm = -2147483645
	ax = 0
	gn = fn
du:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ax
	bX = Fn2806(m, be, gn, gm)
	a = m.M
	if ax == 0 {
		goto ac
	}
	gp = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < gp {
		goto ac
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = gq
	if gq != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
ac:
	gr = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < gr {
		goto bg
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = gs
	if gs != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
bg:
	if bX == 0 {
		goto aa
	}
	gt = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < gt {
		i = bX
		goto t
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = gu
	if gu == 0 {
		gK = bX
		goto bh
	}
	i = bX
t:
	lC = m.G33
	if d == lC {
		goto bi
	}
	lD = m.G34
	if d == lD {
		goto bi
	}
	lE = m.G5
	if d != lE {
		goto dv
	}
bi:
	lF = m.G33
	gM = base.B2i32(d == lF)
dw:
	if gM != 0 {
		goto dx
	}
	gN = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gN {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = gN + 1
dy:
	gO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gO {
		j = i
		k = h
		l = o
		d = i
		z = av
		goto g
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gP
	if gP != 0 {
		j = i
		k = h
		l = o
		d = i
		z = av
		goto g
	}
	hg = i
dz:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	j = i
	k = h
	l = o
	d = hg
	z = av
	goto g
bh:
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	i = gK
	goto t
dr:
	if E == 0 {
		goto dA
	}
	gv = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < gv {
		J = E
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = gv + 1
	J = E
bj:
	lA = *(*int32)(unsafe.Add(a, uint32(J)+4))
	lB = m.G32
	if lA == lB {
		goto dB
	}
	bf = J
	gC = -2147483645
	ay = 0
	gD = fn
dC:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ay
	bY = Fn2806(m, bf, gD, gC)
	a = m.M
	if ay == 0 {
		goto ad
	}
	gE = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < gE {
		goto ad
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = gF
	if gF != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
ad:
	gG = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < gG {
		goto bk
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = gH
	if gH != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
bk:
	if bY == 0 {
		goto ab
	}
	gI = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < gI {
		i = bY
		goto t
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = gJ
	if gJ != 0 {
		i = bY
		goto t
	}
	gK = bY
	goto bh
ds:
	gg = m.Env.PyErr_Occurred(m)
	a = m.M
	if gg == 0 {
		goto dD
	}
	ls = m.G8
	lt = *(*int32)(unsafe.Add(a, uint32(ls)))
	lu = m.Env.PyErr_GivenExceptionMatches(m, gg, lt)
	a = m.M
	if lu == 0 {
		goto aa
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dD:
	gh = Fn2817(m, bW)
	a = m.M
	if gh == 0 {
		goto aa
	}
	I = gh
	goto bf
dt:
	db = *(*int32)(unsafe.Add(a, uint32(I)+8))
	dc = *(*int32)(unsafe.Add(a, uint32(I)+12))
	gi = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < gi {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(dc))) = gi + 1
dE:
	gj = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < gj {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(db))) = gj + 1
dF:
	gk = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < gk {
		goto bl
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = gl
	if gl != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
bl:
	be = db
	gm = 4
	ax = dc
	gn = b + 112
	goto du
dA:
	gw = m.Env.PyErr_Occurred(m)
	a = m.M
	if gw == 0 {
		goto dG
	}
	lx = m.G8
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	lz = m.Env.PyErr_GivenExceptionMatches(m, gw, ly)
	a = m.M
	if lz == 0 {
		goto ab
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dG:
	gx = Fn2817(m, bW)
	a = m.M
	if gx == 0 {
		goto ab
	}
	J = gx
	goto bj
dB:
	dd = *(*int32)(unsafe.Add(a, uint32(J)+8))
	de = *(*int32)(unsafe.Add(a, uint32(J)+12))
	gy = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < gy {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(de))) = gy + 1
dH:
	gz = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < gz {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(dd))) = gz + 1
dI:
	gA = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < gA {
		goto bm
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = gB
	if gB != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bm:
	bf = dd
	gC = 4
	ay = de
	gD = b + 112
	goto dC
dv:
	gL = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= gL {
		gM = gL
		goto dw
	}
	hh = 785
	goto a9
bn:
	goto dg
dx:
	gQ = m.G1
	lG = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[52])))
	df = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[56])))
	lH = *(*int32)(unsafe.Add(a, uint32(df)+12))
	bg = m.Env.X_PyDict_GetItem_KnownHash(m, lG, df, lH)
	a = m.M
	if bg == 0 {
		goto dJ
	}
	gR = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < gR {
		K = bg
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = gR + 1
	K = bg
bo:
	lL = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[57])))
	lM = *(*int32)(unsafe.Add(a, uint32(K)+4))
	gV = *(*int32)(unsafe.Add(a, uint32(lM)+72))
	if gV == 0 {
		goto dK
	}
	lN = m.T0[gV].(func(*base.Module, int32, int32) int32)(m, K, gU)
	a = m.M
	F = lN
dL:
	if F != 0 {
		goto dM
	}
	bw = K
	bx = i
	by = g
	bz = h
	bA = 788
	bB = o
	bC = d
	goto Q
dJ:
	gS = m.Env.PyErr_Occurred(m)
	a = m.M
	if gS == 0 {
		goto dN
	}
	lI = m.G8
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	lK = m.Env.PyErr_GivenExceptionMatches(m, gS, lJ)
	a = m.M
	if lK == 0 {
		goto bn
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dN:
	gT = Fn2817(m, df)
	a = m.M
	if gT == 0 {
		goto bn
	}
	K = gT
	goto bo
dK:
	lO = m.Env.PyObject_GetAttr(m, K, gU)
	a = m.M
	F = lO
	goto dL
dM:
	gW = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < gW {
		goto bp
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = gX
	if gX != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
bp:
	W = m.Env.PyList_New(m, int32(2))
	a = m.M
	if W == 0 {
		aG = 0
		aH = i
		aI = g
		aJ = h
		aK = 788
		aL = o
		aM = d
		aN = F
		goto o
	}
	gY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gY {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = gY + 1
dO:
	gZ = *(*int32)(unsafe.Add(a, uint32(W)+12))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = d
	g0 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < g0 {
		g1 = gZ
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = g0 + 1
	lP = *(*int32)(unsafe.Add(a, uint32(W)+12))
	g1 = lP
dP:
	*(*int32)(unsafe.Add(a, uint32(g1)+4)) = i
	lQ = *(*int32)(unsafe.Add(a, uint32(F)+4))
	lR = m.G32
	if lQ == lR {
		goto dQ
	}
	az = 0
	g6 = -2147483647
	g7 = b + 116
	bh = F
dR:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = az
	bZ = Fn2806(m, bh, g7, g6)
	a = m.M
	if az == 0 {
		goto ae
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < g8 {
		goto ae
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = g9
	if g9 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
ae:
	ha = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ha {
		goto bq
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = hb
	if hb != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
bq:
	hc = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < hc {
		goto br
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = hd
	if hd != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
br:
	if bZ != 0 {
		goto dS
	}
	aO = i
	aP = b
	aQ = g
	aR = h
	aS = e
	aT = 788
	aU = o
	aV = d
	goto E
dQ:
	dg = *(*int32)(unsafe.Add(a, uint32(F)+8))
	dh = *(*int32)(unsafe.Add(a, uint32(F)+12))
	g2 = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < g2 {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(dh))) = g2 + 1
dT:
	g3 = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < g3 {
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(dg))) = g3 + 1
dU:
	g4 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < g4 {
		goto bs
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = g5
	if g5 != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
bs:
	az = dh
	g6 = 2
	g7 = b + 112
	bh = dg
	goto dR
dS:
	he = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < he {
		j = i
		k = h
		l = o
		d = bZ
		z = av
		goto g
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = hf
	if hf != 0 {
		j = i
		k = h
		l = o
		d = bZ
		z = av
		goto g
	}
	hg = bZ
	goto dz
de:
	ho = 99017
	goto df
cE:
	l8 = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(l8)+uint32(_consts[56])))
	l9 = *(*int32)(unsafe.Add(a, uint32(dm)+12))
	br = m.Env.X_PyDict_GetItem_KnownHash(m, hz, dm, l9)
	a = m.M
	if br == 0 {
		goto dV
	}
	hP = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < hP {
		N = br
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = hP + 1
	N = br
bt:
	md = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[57])))
	me = *(*int32)(unsafe.Add(a, uint32(N)+4))
	hT = *(*int32)(unsafe.Add(a, uint32(me)+72))
	if hT == 0 {
		goto dW
	}
	mf = m.T0[hT].(func(*base.Module, int32, int32) int32)(m, N, hS)
	a = m.M
	A = mf
dX:
	if A != 0 {
		goto dY
	}
	bs = 0
	aG = bs
	aH = bs
	aI = bs
	aJ = bs
	aK = 774
	aL = bs
	aM = f
	aN = N
	goto o
cF:
	hB = m.Env.PyErr_Occurred(m)
	a = m.M
	if hB == 0 {
		goto dZ
	}
	lZ = m.G8
	l4 = *(*int32)(unsafe.Add(a, uint32(lZ)))
	l5 = m.Env.PyErr_GivenExceptionMatches(m, hB, l4)
	a = m.M
	if l5 == 0 {
		goto S
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dZ:
	hC = Fn2817(m, dj)
	a = m.M
	if hC == 0 {
		goto S
	}
	L = hC
	goto aL
cG:
	dk = *(*int32)(unsafe.Add(a, uint32(L)+8))
	dl = *(*int32)(unsafe.Add(a, uint32(L)+12))
	hD = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < hD {
		goto d0
	}
	*(*int32)(unsafe.Add(a, uint32(dl))) = hD + 1
d0:
	hE = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < hE {
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(dk))) = hE + 1
d1:
	hF = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < hF {
		goto bu
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = hG
	if hG != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
bu:
	bq = dk
	aA = dl
	hH = 4
	hI = b + 112
	goto cH
dV:
	hQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if hQ == 0 {
		goto d2
	}
	ma = m.G8
	mb = *(*int32)(unsafe.Add(a, uint32(ma)))
	mc = m.Env.PyErr_GivenExceptionMatches(m, hQ, mb)
	a = m.M
	if mc == 0 {
		goto T
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d2:
	hR = Fn2817(m, dm)
	a = m.M
	if hR == 0 {
		goto T
	}
	N = hR
	goto bt
dW:
	mg = m.Env.PyObject_GetAttr(m, N, hS)
	a = m.M
	A = mg
	goto dX
dY:
	hU = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < hU {
		goto bv
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = hV
	if hV != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
bv:
	hW = m.G1
	mh = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[52])))
	dn = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[53])))
	mi = *(*int32)(unsafe.Add(a, uint32(dn)+12))
	bt = m.Env.X_PyDict_GetItem_KnownHash(m, mh, dn, mi)
	a = m.M
	if bt == 0 {
		goto d3
	}
	hX = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < hX {
		O = bt
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = hX + 1
	O = bt
bw:
	mm = *(*int32)(unsafe.Add(a, uint32(O)+4))
	mn = m.G32
	if mm == mn {
		goto d4
	}
	aB = 0
	h4 = b + 112 | 4
	bu = O
	h5 = -2147483645
d5:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aB
	dq = Fn2806(m, bu, h4, h5)
	a = m.M
	if aB == 0 {
		goto af
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < h6 {
		goto af
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = h7
	if h7 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
af:
	h8 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < h8 {
		goto bx
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = h9
	if h9 != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
bx:
	if dq == 0 {
		goto U
	}
	aC = m.Env.PyList_New(m, int32(2))
	a = m.M
	if aC != 0 {
		goto d6
	}
	b1 = 0
	aG = A
	aH = b1
	aI = b1
	aJ = b1
	aK = 775
	aL = b1
	aM = f
	aN = dq
	goto o
d3:
	hY = m.Env.PyErr_Occurred(m)
	a = m.M
	if hY == 0 {
		goto d7
	}
	mj = m.G8
	mk = *(*int32)(unsafe.Add(a, uint32(mj)))
	ml = m.Env.PyErr_GivenExceptionMatches(m, hY, mk)
	a = m.M
	if ml == 0 {
		goto U
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d7:
	hZ = Fn2817(m, dn)
	a = m.M
	if hZ == 0 {
		goto U
	}
	O = hZ
	goto bw
d4:
	do = *(*int32)(unsafe.Add(a, uint32(O)+8))
	dp = *(*int32)(unsafe.Add(a, uint32(O)+12))
	h0 = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < h0 {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(dp))) = h0 + 1
d8:
	h1 = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < h1 {
		goto d9
	}
	*(*int32)(unsafe.Add(a, uint32(do))) = h1 + 1
d9:
	h2 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < h2 {
		goto by
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = h3
	if h3 != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
by:
	aB = dp
	h4 = b + 112
	bu = do
	h5 = 4
	goto d5
d6:
	ia = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ia {
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ia + 1
ea:
	ib = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	*(*int32)(unsafe.Add(a, uint32(ib)+4)) = dq
	*(*int32)(unsafe.Add(a, uint32(ib))) = f
	mo = *(*int32)(unsafe.Add(a, uint32(A)+4))
	mp = m.G32
	if mo == mp {
		goto eb
	}
	bv = A
	aD = 0
	ih = b + 116
	ii = -2147483647
ec:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aD
	b2 = Fn2806(m, bv, ih, ii)
	a = m.M
	if aD == 0 {
		goto ag
	}
	ij = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < ij {
		goto ag
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = ik
	if ik != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
ag:
	il = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < il {
		goto bz
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = im
	if im != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
bz:
	in = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < in {
		goto bA
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = io
	if io != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
bA:
	if b2 == 0 {
		goto T
	}
	ip = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ip {
		ir = b2
		goto aJ
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = iq
	aE = 0
	if iq != 0 {
		t = aE
		p = b2
		u = aE
		v = aE
		goto d
	}
	dt = aE
	du = b2
	dv = aE
	dw = f
	dx = aE
	goto V
eb:
	dr = *(*int32)(unsafe.Add(a, uint32(A)+8))
	ds = *(*int32)(unsafe.Add(a, uint32(A)+12))
	ic = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < ic {
		goto ed
	}
	*(*int32)(unsafe.Add(a, uint32(ds))) = ic + 1
ed:
	id = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < id {
		goto ee
	}
	*(*int32)(unsafe.Add(a, uint32(dr))) = id + 1
ee:
	ie = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ie {
		goto bB
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ig
	if ig != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
bB:
	bv = dr
	aD = ds
	ih = b + 112
	ii = 2
	goto ec
cD:
	iv = Fn2968(m, p, aF)
	a = m.M
	if !(0 <= iv) {
		aO = t
		aP = b
		aQ = aF
		aR = u
		aS = e
		aT = 789
		aU = v
		aV = p
		goto E
	}
	iw = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < iw {
		goto bC
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = ix
	if ix != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
bC:
	if iv == 0 {
		goto h
	}
	ms = m.G33
	if B == ms {
		goto bD
	}
	mt = m.G34
	if B == mt {
		goto bD
	}
	mu = m.G5
	if B != mu {
		goto ef
	}
bD:
	mv = m.G33
	iz = base.B2i32(B == mv)
eg:
	if iz == 0 {
		goto eh
	}
	iA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < iA {
		goto ei
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = iA + 1
ei:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = q
	mw = m.G1
	mx = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	b4 = m.Env.PyObject_VectorcallMethod(m, mx, b+112, int32(-2147483645), int32(0))
	a = m.M
	iB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < iB {
		goto bE
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = iC
	if iC != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bE:
	if b4 != 0 {
		goto ej
	}
	ao = e
	ap = t
	aq = b
	ar = p
	as = u
	at = 791
	au = v
	goto b
h:
	iF = m.G5
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	if iG <= 1073741823 {
		goto ek
	}
	bD = e
	aW = iF
	aX = t
	r = b
	aY = p
	aZ = u
	a0 = v
	goto ax
ef:
	iy = m.Env.PyObject_IsTrue(m, B)
	a = m.M
	if 0 <= iy {
		iz = iy
		goto eg
	}
	ao = e
	ap = t
	aq = b
	ar = p
	as = u
	at = 790
	au = v
	goto b
eh:
	my = m.Env.PyObject_DelItem(m, c, q)
	a = m.M
	if 0 <= my {
		goto el
	}
	ao = e
	ap = t
	aq = b
	ar = p
	as = u
	at = 793
	au = v
	goto b
ej:
	iD = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < iD {
		goto h
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = iE
	if iE != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
	goto h
el:
	mz = m.Env.PyObject_SetItem(m, c, q, p)
	a = m.M
	if 0 <= mz {
		goto h
	}
	ao = e
	ap = t
	aq = b
	ar = p
	as = u
	at = 794
	au = v
	goto b
ek:
	iH = m.G5
	*(*int32)(unsafe.Add(a, uint32(iH))) = iG + 1
	bD = e
	aW = iH
	aX = t
	r = b
	aY = p
	aZ = u
	a0 = v
	goto ax
bU:
	iI = 0
	dI = iI
	dJ = dB
	dK = dC
	dL = dD
	dM = dF
	dN = dH
	dO = dG
	dP = iI
	b5 = dE
	goto aG
}
func Fn3009(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var lu, b, eU, lv, cw, eV, dC, eW, dD, eX, dE, lw, lx, dF, eY, dG int32
	var eZ, cx, ly, lz, lA, dH, lB, lC, e0, dI, dJ, e1, lD, e2, e3, dK int32
	var bm, bn, lE, lF, lG, lH, e4, bo, y, P, lI, lJ, e5, A, e6, e7 int32
	var lK, lL, dL, o, e8, e9, fa, fb, af, lM, lN, aB, lO, fc, lP, fd int32
	var lQ, lR, ag, dM, fe, ff, lS, lT, dN, dO, fg, fh, fi, fj, dP, fk int32
	var bJ, fl, lU, lV, bK, fm, fn, fo, dQ, fp, fq, fr, Q, fs, dR, e int32
	var ft, lW, lX, fu, fv, fw, cy, aX, lY, fx, fy, v, dS, cz, dT, H int32
	var c, d, bL, lZ, l4, fz, l5, dU, fA, dV, fB, fC, dW, dX, fD, fE int32
	var l6, l7, l8, fF, fG, l9, dY, ma, fH, mb, mc, md, me, cA, I, mf int32
	var dZ, fI, mg, mh, fJ, fK, cB, fL, mi, mj, fM, fN, d0, f, fO, fP int32
	var bM, mk, fQ, ml, fR, mm, mn, B, cC, fS, mo, mp, fT, fU, fV, cD int32
	var mq, fW, bp, mr, d1, cE, cF, cG, fX, h, cH, bN, bO, r, i, l int32
	var s, J, t, ms, mt, fY, mu, d2, fZ, d3, f0, d4, f1, d5, f2, f3 int32
	var mv, mw, mx, f4, f5, my, f6, mz, f7, mA, mB, f8, f9, ga, gb, gc int32
	var p, bq, gd, mC, mD, ge, gf, cI, gg, mE, gh, d6, gi, gj, bP, mF int32
	var mG, mH, mI, d7, gk, gl, gm, mJ, mK, mL, cJ, gn, d8, gp, d9, gq int32
	var gr, bQ, bR, gs, gt, ea, C, gu, gv, gw, mM, eb, aY, bS, gx, mN int32
	var mO, gy, gz, gA, gB, gC, z, g, gD, gE, gF, gG, gH, gI, mP, mQ int32
	var D, gJ, gK, ec, cK, mR, bT, mS, mT, ed, mU, mV, mW, ah, mX, mY int32
	var mZ, m0, m1, ee, gL, gM, gN, gO, m2, bU, gP, gQ, cL, j, gR, gS int32
	var ef, gT, gU, m3, gV, aZ, gW, eg, aC, m4, u, gX, gY, m5, m6, gZ int32
	var g0, cM, g1, m7, g2, eh, g3, g4, bV, m8, m9, na, nb, ei, g5, g6 int32
	var g7, nc, nd, ne, cN, g8, ej, g9, ek, ha, hb, bW, bX, hc, hd, el int32
	var E, he, hf, nf, em, a0, bY, ng, nh, hg, hh, hi, hj, hk, q, w int32
	var hl, hm, hn, ho, ni, bZ, nj, nk, en, nl, nm, nn, no, hp, ai, np int32
	var nq, nr, ns, nt, eo, hq, hr, hs, ht, nu, ep, cO, cP, nv, nw, nx int32
	var hu, aj, ny, cQ, nz, nA, nB, hv, aD, nC, nD, hw, nE, nF, hx, hy int32
	var hz, hA, hB, ak, hC, hD, hE, hF, hG, cR, hH, nG, nH, hI, hJ, hK int32
	var hL, hM, hN, cS, hO, nI, nJ, hP, nK, nL, eq, aE, aF, hQ, hR, nM int32
	var er, nN, b0, hS, hT, nO, nP, nQ, hU, al, nR, hV, nS, hW, nT, nU int32
	var am, hX, hY, hZ, h0, nV, nW, es, et, h1, h2, h3, h4, b1, h5, br int32
	var h6, a1, h7, h8, h9, ia, cT, ib, ic, nX, id, nY, ie, nZ, n0, K int32
	var ig, ih, n1, n2, an, ii, eu, ij, ik, il, im, cU, in, n3, n4, io int32
	var L, ip, iq, ir, cV, is, n5, n6, it, iu, iv, iw, ix, iy, iz, iA int32
	var iB, iC, iD, iE, iF, iG, iH, n7, iI, iJ, n8, n9, oa, cW, cX, iK int32
	var iL, iM, iN, iO, iP, iQ, ev, ew, iR, iS, iT, ob, iU, iV, oc, od int32
	var oe, ex, ey, ez, eA, eB, eC, n, bs, iW, of, og, iX, iY, cY, iZ int32
	var oh, i0, eD, i1, i2, b2, oi, oj, ok, ol, eE, i3, i4, i5, om, on int32
	var oo, cZ, i6, eF, i7, eG, i8, i9, b3, b4, ja, jb, eH, F, jc, jd int32
	var op, eI, a2, b5, je, oq, or, bt, jf, jg, jh, ji, jj, x, k, jk int32
	var jl, jm, jn, jo, jp, os, ot, G, jq, jr, eJ, c0, ou, b6, ov, ow int32
	var eK, ox, oy, oz, ao, oA, oB, oC, oD, oE, eL, js, jt, ju, oF, b7 int32
	var jv, jw, oG, eM, oH, jx, oI, oJ, oK, oL, c1, eN, N, oM, eO, jy int32
	var oN, oO, jz, jA, c2, jB, oP, oQ, jC, O, jD, jE, jF, c3, jG, oR int32
	var oS, jH, jI, jJ, jK, bu, jL, jM, jN, jO, jP, jQ, jR, jS, jT, jU int32
	var jV, jW, jX, jY, jZ, j0, aG, j1, j2, eP, j3, j4, j5, oT, j6, j7 int32
	var oU, oV, oW, b8, b9, ca, cb, cc, cd, j8, j9, ka, kb, kc, kd, ce int32
	var ke, kf, kg, kh, ki, kj, kk, kl, km, kn, ko, kp, kq, eQ, eR, eS int32
	var eT, kr, ks, kt, ku, kv, bv, c4, c5, c6, c7, c8, c9, da, db, dc int32
	var dd, de, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, kw, aH int32
	var aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, bw, bx, aV int32
	var a3, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, kx, ky, kz, kA int32
	var df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du int32
	var dv, dw, kB, kC, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf int32
	var bg, bh, bi, bj, bk, kD, kE, kF, kG, kH, kI, kJ, kK, kL, kM, kN int32
	var kO, kP, kQ, kR, kS, kT, kU, kV, kW, kX, cf, cg, aW, R, S, T int32
	var U, V, W, X, Y, Z, aa, ab, ac, ad, ae, kY, bl, ch, ci, cj int32
	var ck, cl, cm, cn, co, cp, cq, cr, cs, kZ, k0, k1, k2, k3, k4, k5 int32
	var k6, k7, k8, k9, la, lb, lc, ld, le, lf, lg, lh, li, lj, lk, dx int32
	var ll, lm, dy, ln, lo, ct, dz, oX, oY, oZ, dA, lp, lq, dB, lr, ls int32
	var lt, cu, cv int32
	var o0 int64
	_, _, _, _, _, _, _, _, _, _, _ = lA, mI, mL, nb, ne, oa, oe, ol, oo, oW, oZ
	lu = m.G0
	b = lu - 240
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 0
	eU = m.G1
	lv = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = lv
	o0 = *(*int64)(unsafe.Add(a, uint32(eU)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = o0
	if l3 == 0 {
		goto af
	}
	cw = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cw < 0 {
		goto i
	}
	if cw == 0 {
		goto af
	}
	eV = l1 + l2<<2
	switch l2 {
	case 0:
		goto bF
	case 1:
		goto ag
	case 2:
		goto bG
	default:
	}
bH:
	*(*int32)(unsafe.Add(a, uint32(b+160))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 2
	cx = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cx + 673
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cx + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cx + 26280
	ly = m.G26
	lz = *(*int32)(unsafe.Add(a, uint32(ly)))
	lA = m.Env.PyErr_Format(m, lz, cx+98397, b+144)
	a = m.M
j:
	dB = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if dB == 0 {
		goto C
	}
	lr = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < lr {
		goto C
	}
	ls = lr + -1
	*(*int32)(unsafe.Add(a, uint32(dB))) = ls
	if ls != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, dB)
	a = m.M
C:
	lt = m.G1
	Fn2814(m, lt+651, 879, lt+3024)
	a = m.M
	cu = b
	cv = 0
k:
	m.G0 = cu + 240
	return cv
i:
	dA = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if dA == 0 {
		goto j
	}
	lp = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < lp {
		goto j
	}
	lq = lp + -1
	*(*int32)(unsafe.Add(a, uint32(dA))) = lq
	if lq != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, dA)
	a = m.M
	goto j
d:
	*(*int32)(unsafe.Add(a, uint32(b+192))) = ct
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 2
	dz = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dz + 673
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dz + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = dz + 26280
	oX = m.G26
	oY = *(*int32)(unsafe.Add(a, uint32(oX)))
	oZ = m.Env.PyErr_Format(m, oY, dz+98397, b+176)
	a = m.M
	goto i
bI:
	ct = bm + 2
	goto d
bJ:
	ct = bm + 3
	goto d
l:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+204))
	y = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = 0
	P = 0
	lI = m.G1
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)+uint32(_consts[61])))
	e5 = b + 228
	A = Fn2806(m, lJ, e5, -2147483648)
	a = m.M
	if A != 0 {
		goto bK
	}
	fa = 889
	fb = 0
bL:
	af = 0
	R = b
	S = af
	T = af
	U = af
	V = P
	W = A
	X = fa
	Y = fb
	Z = af
	aa = af
	ab = af
	ac = af
	ad = af
	ae = af
a:
	kY = m.G1
	Fn2814(m, kY+651, X, kY+3024)
	a = m.M
	bl = R
	ch = S
	ci = T
	cj = U
	ck = V
	cl = W
	cm = Y
	cn = Z
	co = aa
	cp = ab
	cq = ac
	cr = ad
	cs = ae
bM:
	if cl == 0 {
		goto D
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < kZ {
		goto D
	}
	k0 = kZ + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = k0
	if k0 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
D:
	if cn == 0 {
		goto E
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < k1 {
		goto E
	}
	k2 = k1 + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = k2
	if k2 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
E:
	if ch == 0 {
		goto F
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < k3 {
		goto F
	}
	k4 = k3 + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = k4
	if k4 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
F:
	if cs == 0 {
		goto G
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < k5 {
		goto G
	}
	k6 = k5 + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = k6
	if k6 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
G:
	if cr == 0 {
		goto H
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < k7 {
		goto H
	}
	k8 = k7 + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = k8
	if k8 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
H:
	if cq == 0 {
		goto I
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < k9 {
		goto I
	}
	la = k9 + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = la
	if la != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
I:
	if cp == 0 {
		goto J
	}
	lb = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < lb {
		goto J
	}
	lc = lb + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = lc
	if lc != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
J:
	if ci == 0 {
		goto K
	}
	ld = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < ld {
		goto K
	}
	le = ld + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = le
	if le != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
K:
	if co == 0 {
		goto L
	}
	lf = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < lf {
		goto L
	}
	lg = lf + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = lg
	if lg != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
L:
	if cj == 0 {
		goto M
	}
	lh = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < lh {
		goto M
	}
	li = lh + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = li
	if li != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
M:
	if cm == 0 {
		goto N
	}
	lj = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < lj {
		goto N
	}
	lk = lj + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = lk
	if lk != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
N:
	dx = *(*int32)(unsafe.Add(a, uint32(bl)+200))
	if dx == 0 {
		goto O
	}
	ll = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < ll {
		goto O
	}
	lm = ll + -1
	*(*int32)(unsafe.Add(a, uint32(dx))) = lm
	if lm != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, dx)
	a = m.M
O:
	dy = *(*int32)(unsafe.Add(a, uint32(bl)+204))
	if dy == 0 {
		cu = bl
		cv = ck
		goto k
	}
	ln = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < ln {
		cu = bl
		cv = ck
		goto k
	}
	lo = ln + -1
	*(*int32)(unsafe.Add(a, uint32(dy))) = lo
	if lo != 0 {
		cu = bl
		cv = ck
		goto k
	}
	m.Env.X_Py_Dealloc(m, dy)
	a = m.M
	cu = bl
	cv = ck
	goto k
ah:
	e0 = (2 - l2) & 3
	if e0 == 0 {
		dK = l2
		goto bN
	}
	dI = l2
	dJ = b + 200 + l2<<2
	e1 = e0
bO:
	lD = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if lD == 0 {
		ct = dI
		goto d
	}
	e2 = dI + 1
	e3 = e1 + -1
	if e3 != 0 {
		dI = e2
		dJ = dJ + 4
		e1 = e3
		goto bO
	}
	dK = e2
bN:
	if uint32(l2+1) < 3 {
		goto l
	}
	bm = dK
	bn = b + 200 + dK<<2
bP:
	lE = *(*int32)(unsafe.Add(a, uint32(bn)))
	if lE == 0 {
		ct = bm
		goto d
	}
	lF = *(*int32)(unsafe.Add(a, uint32(bn+4)))
	if lF != 0 {
		goto bQ
	}
	ct = bm + 1
	goto d
bF:
	dH = 0
	lB = m.G1
	lC = Fn2916(m, l3, eV, b+224, dH, b+200, l2, cw, lB+673, dH)
	a = m.M
	if lC < dH {
		goto i
	}
	goto ah
af:
	if l2 != 2 {
		goto bH
	}
	dF = *(*int32)(unsafe.Add(a, uint32(l1)))
	eY = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < eY {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(dF))) = eY + 1
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eZ = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < eZ {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(dG))) = eZ + 1
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = dG
	goto l
ag:
	dD = *(*int32)(unsafe.Add(a, uint32(l1)))
	eX = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < eX {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(dD))) = eX + 1
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = dD
	dE = 0
	lw = m.G1
	lx = Fn2916(m, l3, eV, b+224, dE, b+200, l2, cw, lw+673, dE)
	a = m.M
	if lx < dE {
		goto i
	}
	if 1 < uint32(l2) {
		goto l
	}
	goto ah
bG:
	dC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eW = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < eW {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(dC))) = eW + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = dC
	goto ag
bQ:
	lG = *(*int32)(unsafe.Add(a, uint32(bn+8)))
	if lG == 0 {
		goto bI
	}
	lH = *(*int32)(unsafe.Add(a, uint32(bn+12)))
	if lH == 0 {
		goto bJ
	}
	e4 = bm + 4
	if e4 != 2 {
		bm = e4
		bn = bn + 16
		goto bP
	}
	goto l
bV:
	if o != A {
		goto bW
	}
	lM = m.G1
	lN = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[62])))
	aB = Fn2805(m, lN)
	a = m.M
	if aB != 0 {
		goto bX
	}
	cf = 894
	cg = dL
m:
	aW = 0
	R = b
	S = aW
	T = aW
	U = aW
	V = P
	W = A
	X = cf
	Y = cg
	Z = o
	aa = aW
	ab = aW
	ac = aW
	ad = aW
	ae = aW
	goto a
bK:
	e6 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < e6 {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = e6 + 1
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = A
	e7 = m.G1
	lK = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = lK
	lL = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = y
	dL = 0
	o = m.Env.PyObject_VectorcallMethod(m, lL, b+224, int32(-2147483645), dL)
	a = m.M
	e8 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < e8 {
		goto ai
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = e9
	if e9 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ai:
	if o != 0 {
		goto bV
	}
	fa = 890
	fb = dL
	goto bL
aj:
	m.Env.X_Py_Dealloc(m, kX)
	a = m.M
	R = kJ
	S = kK
	T = kL
	U = kM
	V = kN
	W = kO
	X = kP
	Y = kQ
	Z = kR
	aa = kS
	ab = kT
	ac = kU
	ad = kV
	ae = kW
	goto a
n:
	if a4 == 0 {
		goto P
	}
	kD = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < kD {
		goto P
	}
	kE = kD + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = kE
	if kE != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
P:
	if bk == 0 {
		goto Q
	}
	kF = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < kF {
		goto Q
	}
	kG = kF + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = kG
	if kG != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
Q:
	if bj == 0 {
		R = a5
		S = a6
		T = a7
		U = a8
		V = a9
		W = ba
		X = bb
		Y = bc
		Z = bd
		aa = be
		ab = bf
		ac = bg
		ad = bh
		ae = bi
		goto a
	}
	kH = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < kH {
		R = a5
		S = a6
		T = a7
		U = a8
		V = a9
		W = ba
		X = bb
		Y = bc
		Z = bd
		aa = be
		ab = bf
		ac = bg
		ad = bh
		ae = bi
		goto a
	}
	kI = kH + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = kI
	if kI != 0 {
		R = a5
		S = a6
		T = a7
		U = a8
		V = a9
		W = ba
		X = bb
		Y = bc
		Z = bd
		aa = be
		ab = bf
		ac = bg
		ad = bh
		ae = bi
		goto a
	}
	kJ = a5
	kK = a6
	kL = a7
	kM = a8
	kN = a9
	kO = ba
	kP = bb
	kQ = bc
	kR = bd
	kS = be
	kT = bf
	kU = bg
	kV = bh
	kW = bi
	kX = bj
	goto aj
ak:
	kB = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < kB {
		a4 = dg
		a5 = dh
		a6 = di
		a7 = dj
		a8 = dk
		a9 = dl
		ba = dm
		bb = dn
		bc = do
		bd = dp
		be = dq
		bf = dr
		bg = ds
		bh = dt
		bi = du
		bj = dv
		bk = dw
		goto n
	}
	kC = kB + -1
	*(*int32)(unsafe.Add(a, uint32(df))) = kC
	if kC != 0 {
		a4 = dg
		a5 = dh
		a6 = di
		a7 = dj
		a8 = dk
		a9 = dl
		ba = dm
		bb = dn
		bc = do
		bd = dp
		be = dq
		bf = dr
		bg = ds
		bh = dt
		bi = du
		bj = dv
		bk = dw
		goto n
	}
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
	a4 = dg
	a5 = dh
	a6 = di
	a7 = dj
	a8 = dk
	a9 = dl
	ba = dm
	bb = dn
	bc = do
	bd = dp
	be = dq
	bf = dr
	bg = ds
	bh = dt
	bi = du
	bj = dv
	bk = dw
	goto n
e:
	kx = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < kx {
		goto al
	}
	ky = kx + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = ky
	if ky != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
al:
	if aV == 0 {
		goto R
	}
	kz = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < kz {
		goto R
	}
	kA = kz + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = kA
	if kA != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
R:
	if bw == 0 {
		a4 = bx
		a5 = b
		a6 = e
		a7 = by
		a8 = bz
		a9 = P
		ba = A
		bb = bA
		bc = bB
		bd = o
		be = bC
		bf = bD
		bg = bE
		bh = bF
		bi = bG
		bj = bH
		bk = bI
		goto n
	}
	df = bw
	dg = bx
	dh = b
	di = e
	dj = by
	dk = bz
	dl = P
	dm = A
	dn = bA
	do = bB
	dp = o
	dq = bC
	dr = bD
	ds = bE
	dt = bF
	du = bG
	dv = bH
	dw = bI
	goto ak
c:
	bw = aH
	bx = aI
	aV = aJ
	a3 = aK
	by = aL
	bz = aM
	bA = aN
	bB = aO
	bC = aP
	bD = aQ
	bE = aR
	bF = aS
	bG = aT
	bH = 0
	bI = aU
	goto e
b:
	kw = 0
	aH = ap
	aI = kw
	aJ = aq
	aK = ar
	aL = as
	aM = at
	aN = au
	aO = av
	aP = aw
	aQ = ax
	aR = ay
	aS = az
	aT = aA
	aU = kw
	goto c
o:
	ap = 0
	aq = c4
	ar = c5
	as = c6
	at = c7
	au = c8
	av = c9
	aw = da
	ax = db
	ay = dc
	az = dd
	aA = de
	goto b
am:
	bv = 0
	c4 = bv
	c5 = kr
	c6 = bv
	c7 = bv
	c8 = ks
	c9 = bv
	da = bv
	db = bv
	dc = kt
	dd = ku
	de = kv
	goto o
S:
	kr = eQ
	ks = eR
	kt = 0
	ku = eS
	kv = eT
	goto am
an:
	kq = 0
	aH = kq
	aI = ke
	aJ = kf
	aK = kg
	aL = kh
	aM = ki
	aN = kj
	aO = kk
	aP = kl
	aQ = km
	aR = kn
	aS = ko
	aT = kp
	aU = kq
	goto c
ao:
	ce = 0
	ke = j8
	kf = ce
	kg = v
	kh = ce
	ki = ce
	kj = j9
	kk = ce
	kl = ce
	km = ka
	kn = kb
	ko = kc
	kp = kd
	goto an
f:
	j8 = b9
	j9 = ca
	ka = 0
	kb = cb
	kc = cc
	kd = cd
	goto ao
ap:
	j4 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < j4 {
		goto aq
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = j5
	if j5 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aq:
	oT = Fn2951(m)
	a = m.M
	if oT != 0 {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j3
	j6 = m.G1
	if a2 != 0 {
		goto b0
	}
	j7 = 26280
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j6 + j7
	oU = m.G39
	oV = *(*int32)(unsafe.Add(a, uint32(oU)))
	oW = m.Env.PyErr_Format(m, oV, j6+49410, b+32)
	a = m.M
bZ:
	b8 = 0
	c4 = a2
	c5 = v
	c6 = b8
	c7 = b8
	c8 = eH
	c9 = b8
	da = b8
	db = b8
	dc = 0
	dd = c
	de = d
	goto o
T:
	kr = v
	ks = eP
	kt = c0
	ku = x
	kv = k
	goto am
ar:
	b9 = j1
	ca = j2
	cb = c0
	cc = x
	cd = k
	goto f
as:
	aG = 0
	df = jV
	dg = aG
	dh = b
	di = jW
	dj = aG
	dk = aG
	dl = P
	dm = A
	dn = jX
	do = aG
	dp = o
	dq = aG
	dr = aG
	ds = jY
	dt = jZ
	du = j0
	dv = aG
	dw = aG
	goto ak
at:
	jV = jQ
	jW = jR
	jX = jS
	jY = 0
	jZ = jT
	j0 = jU
	goto as
bW:
	dR = 0
	e = m.Env.PyList_New(m, dR)
	a = m.M
	if e != 0 {
		goto b2
	}
	cf = 895
	cg = dR
	goto m
bX:
	lO = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[64])))
	lP = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	fd = *(*int32)(unsafe.Add(a, uint32(lP)+72))
	if fd == 0 {
		goto b3
	}
	lQ = m.T0[fd].(func(*base.Module, int32, int32) int32)(m, aB, fc)
	a = m.M
	ag = lQ
b4:
	if ag != 0 {
		goto b5
	}
	dM = 0
	jQ = aB
	jR = dM
	jS = 894
	jT = dM
	jU = dM
	goto at
b3:
	lR = m.Env.PyObject_GetAttr(m, aB, fc)
	a = m.M
	ag = lR
	goto b4
b5:
	fe = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < fe {
		goto au
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = ff
	if ff != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
au:
	lS = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	lT = m.G32
	if lS == lT {
		goto b6
	}
	dP = 0
	fk = -2147483647
	bJ = ag
	fl = e5
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = dP
	lU = m.G1
	lV = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = lV
	bK = Fn2806(m, bJ, fl, fk)
	a = m.M
	Fn2790(m, dP)
	a = m.M
	fm = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < fm {
		goto av
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = fn
	if fn != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
av:
	fo = 894
	dQ = 0
	if bK == dQ {
		cf = fo
		cg = dQ
		goto m
	}
	fp = 0
	Fn2849(m, bK, fp, fp)
	a = m.M
	fq = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < fq {
		cf = fo
		cg = dQ
		goto m
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = fr
	Q = 0
	fs = 894
	if fr != 0 {
		cf = fs
		cg = Q
		goto m
	}
	kJ = b
	kK = Q
	kL = Q
	kM = Q
	kN = P
	kO = A
	kP = fs
	kQ = Q
	kR = o
	kS = Q
	kT = Q
	kU = Q
	kV = Q
	kW = Q
	kX = bK
	goto aj
b6:
	dN = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	dO = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	fg = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < fg {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(dO))) = fg + 1
b8:
	fh = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < fh {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(dN))) = fh + 1
b9:
	fi = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < fi {
		goto aw
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = fj
	if fj != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aw:
	dP = dO
	fk = 2
	bJ = dN
	fl = b + 224
	goto b7
b2:
	ft = *(*int32)(unsafe.Add(a, uint32(o)+4))
	lW = m.G22
	if ft == lW {
		goto ca
	}
	lX = m.G16
	if ft != lX {
		goto cb
	}
ca:
	fu = 0
	fv = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fv {
		v = o
		dS = fu
		cz = fu
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = fv + 1
	fw = 0
	v = o
	dS = fw
	cz = fw
ax:
	dT = 0
	H = dS
	c = dT
	d = dT
	bL = dT
g:
	if cz != 0 {
		goto cc
	}
	lZ = *(*int32)(unsafe.Add(a, uint32(v)+4))
	l4 = m.G22
	fz = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if lZ != l4 {
		goto cd
	}
	if fz <= H {
		goto p
	}
	l5 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	dU = *(*int32)(unsafe.Add(a, uint32(l5+H<<2)))
	fA = *(*int32)(unsafe.Add(a, uint32(dU)))
	if fA < 1073741824 {
		fC = fA
		dW = dU
		goto ay
	}
	dX = dU
az:
	n = dX
	bs = H + 1
ce:
	iW = *(*int32)(unsafe.Add(a, uint32(n)+4))
	of = m.G16
	if iW == of {
		goto cf
	}
	og = m.G22
	if iW != og {
		goto cg
	}
	iX = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if iX != 2 {
		b2 = iX
		goto aA
	}
	iY = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cY = *(*int32)(unsafe.Add(a, uint32(iY)))
	iZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < iZ {
		i0 = iY
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = iZ + 1
	oh = *(*int32)(unsafe.Add(a, uint32(n)+12))
	i0 = oh
ch:
	eD = *(*int32)(unsafe.Add(a, uint32(i0)+4))
	i1 = *(*int32)(unsafe.Add(a, uint32(eD)))
	if i1 <= 1073741823 {
		eG = eD
		i8 = i1
		i9 = cY
		goto aB
	}
	b3 = eD
	b4 = cY
aC:
	ja = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ja {
		x = b3
		k = b4
		goto q
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = jb
	if jb == 0 {
		jh = b3
		ji = n
		jj = b4
		goto aD
	}
	x = b3
	k = b4
q:
	if d == 0 {
		goto U
	}
	jk = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < jk {
		goto U
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = jl
	if jl != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
U:
	if c == 0 {
		goto V
	}
	jm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < jm {
		goto V
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = jn
	if jn != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
V:
	jo = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < jo {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = jo + 1
ci:
	jp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = jp
	os = m.G1
	ot = *(*int32)(unsafe.Add(a, uint32(os)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = k
	G = m.Env.PyObject_VectorcallMethod(m, ot, b+224, int32(-2147483647), jp)
	a = m.M
	jq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < jq {
		goto aE
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = jr
	if jr != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aE:
	eJ = 898
	c0 = 0
	if G == c0 {
		eP = eJ
		goto T
	}
	ou = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(ou)+uint32(_consts[66])))
	ov = m.G5
	if b6 != ov {
		goto cj
	}
	ow = m.G5
	if G != ow {
		goto r
	}
	b7 = 1
s:
	jv = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < jv {
		goto aF
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = jw
	if jw != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aF:
	if b7 == 0 {
		goto ck
	}
	oG = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(oG)+uint32(_consts[67])))
	oH = m.G5
	if eM == oH {
		goto cl
	}
	jx = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	oI = *(*int32)(unsafe.Add(a, uint32(jx)+84))
	oJ = m.G15
	if jx == oJ {
		goto aG
	}
	if oI&268435456 == 0 {
		goto aG
	}
cl:
	oK = m.Env.PyNumber_Remainder(m, eM, bo)
	a = m.M
	c1 = oK
cm:
	eN = 899
	if c1 == 0 {
		eP = eN
		goto T
	}
	N = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if N == 0 {
		j1 = c1
		j2 = eN
		goto ar
	}
	oM = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(oM)+uint32(_consts[66])))
	jy = *(*int32)(unsafe.Add(a, uint32(eO)))
	if 1073741823 < jy {
		jz = eO
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(eO))) = jy + 1
	oN = m.G1
	oO = *(*int32)(unsafe.Add(a, uint32(oN)+uint32(_consts[66])))
	jz = oO
cn:
	*(*int32)(unsafe.Add(a, uint32(N)+20)) = c1
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = jz
	jA = *(*int32)(unsafe.Add(a, uint32(e)+16))
	c2 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if jA <= c2 {
		goto aH
	}
	if c2 <= jA>>1 {
		goto aH
	}
	jB = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < jB {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = jB + 1
co:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = c2 + 1
	oP = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(oP+c2<<2))) = N
cp:
	jL = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < jL {
		H = bs
		c = x
		d = k
		bL = 1
		goto g
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = jM
	jN = 1
	if jM != 0 {
		H = bs
		c = x
		d = k
		bL = jN
		goto g
	}
	jO = N
	jP = jN
cq:
	m.Env.X_Py_Dealloc(m, jO)
	a = m.M
	H = bs
	c = x
	d = k
	bL = jP
	goto g
cb:
	cy = m.Env.PyObject_GetIter(m, o)
	a = m.M
	if cy == 0 {
		aX = 0
		R = b
		S = e
		T = aX
		U = aX
		V = P
		W = A
		X = 897
		Y = dR
		Z = o
		aa = aX
		ab = aX
		ac = aX
		ad = aX
		ae = aX
		goto a
	}
	lY = *(*int32)(unsafe.Add(a, uint32(cy)+4))
	fx = *(*int32)(unsafe.Add(a, uint32(lY)+112))
	if fx != 0 {
		v = cy
		dS = -1
		cz = fx
		goto ax
	}
	fy = 0
	eQ = cy
	eR = 897
	eS = fy
	eT = fy
	goto S
p:
	fF = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fF {
		goto aI
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fG
	if fG != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aI:
	if bL != 0 {
		goto t
	}
	l9 = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[67])))
	ma = m.G5
	if dY == ma {
		goto cr
	}
	fH = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	mb = *(*int32)(unsafe.Add(a, uint32(fH)+84))
	mc = m.G15
	if fH == mc {
		goto aJ
	}
	if mb&268435456 == 0 {
		goto aJ
	}
cr:
	md = m.Env.PyNumber_Remainder(m, dY, bo)
	a = m.M
	cA = md
cs:
	if cA != 0 {
		goto ct
	}
	fO = 907
	fP = 0
cu:
	bM = 0
	R = b
	S = e
	T = bM
	U = bM
	V = P
	W = A
	X = fO
	Y = fP
	Z = o
	aa = bM
	ab = bM
	ac = bM
	ad = c
	ae = d
	goto a
cc:
	fD = m.T0[cz].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	if fD != 0 {
		n = fD
		bs = H
		goto ce
	}
	fE = m.Env.PyErr_Occurred(m)
	a = m.M
	if fE == 0 {
		goto p
	}
	l6 = m.G37
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)))
	l8 = Fn2838(m, fE, l7)
	a = m.M
	if l8 != 0 {
		goto cv
	}
	eQ = v
	eR = 897
	eS = c
	eT = d
	goto S
ay:
	*(*int32)(unsafe.Add(a, uint32(dW))) = fC + 1
	dX = dW
	goto az
cd:
	if fz <= H {
		goto p
	}
	dV = *(*int32)(unsafe.Add(a, uint32(v+16+H<<2)))
	fB = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < fB {
		dX = dV
		goto az
	}
	fC = fB
	dW = dV
	goto ay
cv:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
cw:
	mk = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[68])))
	ml = *(*int32)(unsafe.Add(a, uint32(y)+4))
	fR = *(*int32)(unsafe.Add(a, uint32(ml)+72))
	if fR == 0 {
		goto cx
	}
	mm = m.T0[fR].(func(*base.Module, int32, int32) int32)(m, y, fQ)
	a = m.M
	B = mm
cy:
	if B != 0 {
		goto cz
	}
	cC = 0
	R = b
	S = e
	T = cC
	U = cC
	V = P
	W = A
	X = 910
	Y = d0
	Z = o
	aa = cC
	ab = cC
	ac = f
	ad = c
	ae = d
	goto a
t:
	d0 = 0
	f = m.Env.PyList_New(m, d0)
	a = m.M
	if f != 0 {
		goto cw
	}
	fO = 909
	fP = d0
	goto cu
aJ:
	me = m.Env.PyUnicode_Format(m, dY, bo)
	a = m.M
	cA = me
	goto cs
ct:
	I = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if I == 0 {
		eQ = cA
		eR = 907
		eS = c
		eT = d
		goto S
	}
	mf = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(mf)+uint32(_consts[66])))
	fI = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < fI {
		fJ = dZ
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(dZ))) = fI + 1
	mg = m.G1
	mh = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[66])))
	fJ = mh
cA:
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = cA
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = fJ
	fK = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cB = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if fK <= cB {
		goto aK
	}
	if cB <= fK>>1 {
		goto aK
	}
	fL = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fL {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = fL + 1
cB:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = cB + 1
	mi = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(mi+cB<<2))) = I
cC:
	fM = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fM {
		goto t
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fN
	if fN != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	goto t
aK:
	mj = m.Env.PyList_Append(m, e, I)
	a = m.M
	if mj != -1 {
		goto cC
	}
	jQ = I
	jR = e
	jS = 907
	jT = c
	jU = d
	goto at
cx:
	mn = m.Env.PyObject_GetAttr(m, y, fQ)
	a = m.M
	B = mn
	goto cy
cz:
	fS = *(*int32)(unsafe.Add(a, uint32(B)+4))
	mo = m.G22
	if fS == mo {
		goto cD
	}
	mp = m.G16
	if fS != mp {
		goto cE
	}
cD:
	fT = *(*int32)(unsafe.Add(a, uint32(B)))
	if fT <= 1073741823 {
		goto cF
	}
	h = B
	cH = 0
	bN = 0
W:
	bO = 0
	r = bO
	i = bO
	l = bO
	s = bO
	J = cH
	t = bO
h:
	if bN != 0 {
		goto cG
	}
	ms = *(*int32)(unsafe.Add(a, uint32(h)+4))
	mt = m.G22
	fY = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if ms != mt {
		goto cH
	}
	if fY <= J {
		goto u
	}
	mu = *(*int32)(unsafe.Add(a, uint32(h)+12))
	d2 = *(*int32)(unsafe.Add(a, uint32(mu+J<<2)))
	fZ = *(*int32)(unsafe.Add(a, uint32(d2)))
	if fZ < 1073741824 {
		d4 = d2
		f1 = fZ
		goto aL
	}
	d5 = d2
aM:
	p = d5
	bq = J + 1
cI:
	gd = *(*int32)(unsafe.Add(a, uint32(p)+4))
	mC = m.G16
	if gd == mC {
		goto cJ
	}
	mD = m.G22
	if gd != mD {
		goto cK
	}
	ge = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if ge != 2 {
		bP = ge
		goto aN
	}
	gf = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cI = *(*int32)(unsafe.Add(a, uint32(gf)))
	gg = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < gg {
		gh = gf
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = gg + 1
	mE = *(*int32)(unsafe.Add(a, uint32(p)+12))
	gh = mE
cL:
	d6 = *(*int32)(unsafe.Add(a, uint32(gh)+4))
	gi = *(*int32)(unsafe.Add(a, uint32(d6)))
	if gi <= 1073741823 {
		d9 = d6
		gq = cI
		gr = gi
		goto aO
	}
	bQ = d6
	bR = cI
aP:
	gs = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < gs {
		z = bQ
		g = bR
		goto v
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = gt
	if gt == 0 {
		gA = p
		gB = bQ
		gC = bR
		goto aQ
	}
	z = bQ
	g = bR
v:
	if s == 0 {
		goto X
	}
	gD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < gD {
		goto X
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = gE
	if gE != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
X:
	if r == 0 {
		goto Y
	}
	gF = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gF {
		goto Y
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gG
	if gG != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
Y:
	gH = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gH {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = gH + 1
cM:
	gI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = gI
	mP = m.G1
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = g
	D = m.Env.PyObject_VectorcallMethod(m, mQ, b+212, int32(-2147483647), gI)
	a = m.M
	gJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gJ {
		goto aR
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gK
	if gK != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aR:
	ec = 911
	cK = 0
	if D == cK {
		ev = cK
		ew = ec
		goto aS
	}
	mR = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(mR)+uint32(_consts[45])))
	mS = m.G5
	if bT != mS {
		goto cN
	}
	mT = m.G5
	if D != mT {
		goto w
	}
	bU = 1
x:
	gP = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < gP {
		goto aT
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = gQ
	if gQ != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aT:
	if bU == 0 {
		goto cO
	}
	cL = 0
	j = m.Env.PyList_New(m, cL)
	a = m.M
	if j != 0 {
		goto cP
	}
	ev = cL
	ew = 912
aS:
	ex = ev
	ey = z
	ez = ew
	eA = l
	eB = g
	eC = t
aU:
	c4 = ex
	c5 = h
	c6 = ey
	c7 = eC
	c8 = ez
	c9 = i
	da = eA
	db = eB
	dc = f
	dd = c
	de = d
	goto o
aV:
	if 1073741823 < d1 {
		h = cE
		cH = cF
		bN = cG
		goto W
	}
	fX = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fX
	if fX != 0 {
		h = cE
		cH = cF
		bN = cG
		goto W
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	h = cE
	cH = cF
	bN = cG
	goto W
cE:
	cD = m.Env.PyObject_GetIter(m, B)
	a = m.M
	if cD != 0 {
		goto cQ
	}
	jV = B
	jW = e
	jX = 910
	jY = f
	jZ = c
	j0 = d
	goto as
cF:
	fU = fT + 1
	*(*int32)(unsafe.Add(a, uint32(B))) = fU
	fV = 0
	d1 = fU
	cE = B
	cF = fV
	cG = fV
	goto aV
cQ:
	mq = *(*int32)(unsafe.Add(a, uint32(cD)+4))
	fW = *(*int32)(unsafe.Add(a, uint32(mq)+112))
	if fW == 0 {
		bp = 0
		ap = B
		aq = bp
		ar = cD
		as = bp
		at = bp
		au = 910
		av = bp
		aw = bp
		ax = bp
		ay = f
		az = c
		aA = d
		goto b
	}
	mr = *(*int32)(unsafe.Add(a, uint32(B)))
	d1 = mr
	cE = cD
	cF = -1
	cG = fW
	goto aV
aW:
	iS = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < iS {
		goto aX
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = iT
	if iT != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aX:
	ob = Fn2951(m)
	a = m.M
	if ob != 0 {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = iR
	iU = m.G1
	if aY != 0 {
		goto cS
	}
	iV = 26280
cT:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = iU + iV
	oc = m.G39
	od = *(*int32)(unsafe.Add(a, uint32(oc)))
	oe = m.Env.PyErr_Format(m, od, iU+49410, b+128)
	a = m.M
cR:
	ke = aY
	kf = 0
	kg = h
	kh = r
	ki = t
	kj = ea
	kk = i
	kl = l
	km = s
	kn = f
	ko = c
	kp = d
	goto an
aY:
	ap = iP
	aq = cK
	ar = h
	as = z
	at = t
	au = iQ
	av = i
	aw = l
	ax = g
	ay = f
	az = c
	aA = d
	goto b
aZ:
	aH = e
	aI = 0
	aJ = iK
	aK = h
	aL = iL
	aM = iM
	aN = iN
	aO = i
	aP = j
	aQ = g
	aR = f
	aS = c
	aT = d
	aU = iO
	goto c
y:
	iK = u
	iL = aZ
	iM = aC
	iN = cW
	iO = cX
	goto aZ
a0:
	iG = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < iG {
		goto a1
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = iH
	if iH != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
a1:
	n7 = Fn2951(m)
	a = m.M
	if n7 != 0 {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = iF
	iI = m.G1
	if a0 != 0 {
		goto cV
	}
	iJ = 26280
cW:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = iI + iJ
	n8 = m.G39
	n9 = *(*int32)(unsafe.Add(a, uint32(n8)))
	oa = m.Env.PyErr_Format(m, n9, iI+49410, b+80)
	a = m.M
cU:
	aH = e
	aI = a0
	aJ = 0
	aK = h
	aL = aZ
	aM = aC
	aN = el
	aO = i
	aP = j
	aQ = g
	aR = f
	aS = c
	aT = d
	aU = 0
	goto c
a2:
	ap = e
	aq = 0
	ar = h
	as = q
	at = w
	au = iE
	av = i
	aw = j
	ax = g
	ay = f
	az = c
	aA = d
	goto b
a3:
	ex = iC
	ey = aE
	ez = iD
	eA = j
	eB = g
	eC = aF
	goto aU
a4:
	iC = cL
	iD = 918
	goto a3
cX:
	c4 = cT
	c5 = h
	c6 = aE
	c7 = aF
	c8 = ig
	c9 = a1
	da = j
	db = g
	dc = f
	dd = c
	de = d
	goto o
u:
	f4 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < f4 {
		goto a5
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = f5
	if f5 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
a5:
	my = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(my)+uint32(_consts[68])))
	mz = *(*int32)(unsafe.Add(a, uint32(y)+4))
	f7 = *(*int32)(unsafe.Add(a, uint32(mz)+76))
	if f7 == 0 {
		goto cY
	}
	mA = m.T0[f7].(func(*base.Module, int32, int32, int32) int32)(m, y, f6, f)
	a = m.M
	f8 = mA
cZ:
	if 0 <= f8 {
		goto c0
	}
	R = b
	S = e
	T = r
	U = t
	V = P
	W = A
	X = 923
	Y = i
	Z = o
	aa = l
	ab = s
	ac = f
	ad = c
	ae = d
	goto a
cG:
	f2 = m.T0[bN].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if f2 != 0 {
		p = f2
		bq = J
		goto cI
	}
	f3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f3 == 0 {
		goto u
	}
	mv = m.G37
	mw = *(*int32)(unsafe.Add(a, uint32(mv)))
	mx = Fn2838(m, f3, mw)
	a = m.M
	if mx != 0 {
		goto c1
	}
	ex = 0
	ey = r
	ez = 910
	eA = l
	eB = s
	eC = t
	goto aU
aL:
	*(*int32)(unsafe.Add(a, uint32(d4))) = f1 + 1
	d5 = d4
	goto aM
cH:
	if fY <= J {
		goto u
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(h+16+J<<2)))
	f0 = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < f0 {
		d5 = d3
		goto aM
	}
	d4 = d3
	f1 = f0
	goto aL
c1:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
cY:
	mB = m.Env.PyObject_SetAttr(m, y, f6, f)
	a = m.M
	f8 = mB
	goto cZ
c0:
	f9 = m.G5
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	if 1073741823 < ga {
		gc = f9
		goto c2
	}
	gb = m.G5
	*(*int32)(unsafe.Add(a, uint32(gb))) = ga + 1
	gc = gb
c2:
	bl = b
	ch = e
	ci = r
	cj = t
	ck = gc
	cl = A
	cm = i
	cn = o
	co = l
	cp = s
	cq = f
	cr = c
	cs = d
	goto bM
aQ:
	m.Env.X_Py_Dealloc(m, gA)
	a = m.M
	z = gB
	g = gC
	goto v
c3:
	gv = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < gv {
		goto a6
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = gw
	if gw != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
a6:
	mM = *(*int32)(unsafe.Add(a, uint32(C)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(mM)+112))
	aY = m.T0[eb].(func(*base.Module, int32) int32)(m, C)
	a = m.M
	if aY != 0 {
		goto c4
	}
	iR = 0
	goto aW
a7:
	ap = p
	aq = 0
	ar = h
	as = r
	at = t
	au = gu
	av = i
	aw = l
	ax = s
	ay = f
	az = c
	aA = d
	goto b
cK:
	ea = 910
	C = m.Env.PyObject_GetIter(m, p)
	a = m.M
	if C != 0 {
		goto c3
	}
	gu = ea
	goto a7
aO:
	*(*int32)(unsafe.Add(a, uint32(d9))) = gr + 1
	bQ = d9
	bR = gq
	goto aP
c5:
	cJ = *(*int32)(unsafe.Add(a, uint32(p)+16))
	gn = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < gn {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(cJ))) = gn + 1
c6:
	d8 = *(*int32)(unsafe.Add(a, uint32(p)+20))
	gp = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741824 <= gp {
		bQ = d8
		bR = cJ
		goto aP
	}
	d9 = d8
	gq = cJ
	gr = gp
	goto aO
aN:
	if bP < 3 {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 2
	mF = m.G1
	mG = m.G39
	mH = *(*int32)(unsafe.Add(a, uint32(mG)))
	mI = m.Env.PyErr_Format(m, mH, mF+98481, b+96)
	a = m.M
	gu = 910
	goto a7
cJ:
	gj = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if gj == 2 {
		goto c5
	}
	bP = gj
	goto aN
c7:
	d7 = 0
	gk = 910
	if !(d7 <= bP) {
		ap = p
		aq = d7
		ar = h
		as = r
		at = t
		au = gk
		av = i
		aw = l
		ax = s
		ay = f
		az = c
		aA = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bP
	gl = m.G1
	if bP == 1 {
		goto c8
	}
	gm = 26280
c9:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = gl + gm
	mJ = m.G39
	mK = *(*int32)(unsafe.Add(a, uint32(mJ)))
	mL = m.Env.PyErr_Format(m, mK, gl+49410, b+112)
	a = m.M
	ap = p
	aq = d7
	ar = h
	as = r
	at = t
	au = gk
	av = i
	aw = l
	ax = s
	ay = f
	az = c
	aA = d
	goto b
c8:
	gm = 99017
	goto c9
c4:
	bS = m.T0[eb].(func(*base.Module, int32) int32)(m, C)
	a = m.M
	if bS == 0 {
		iR = 1
		goto aW
	}
	gx = 0
	mN = m.T0[eb].(func(*base.Module, int32) int32)(m, C)
	a = m.M
	mO = Fn2950(m, mN, 2)
	a = m.M
	if !(gx <= mO) {
		aH = gx
		aI = aY
		aJ = bS
		aK = h
		aL = r
		aM = t
		aN = ea
		aO = i
		aP = l
		aQ = s
		aR = f
		aS = c
		aT = d
		aU = C
		goto c
	}
	gy = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < gy {
		z = bS
		g = aY
		goto v
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = gz
	if gz != 0 {
		z = bS
		g = aY
		goto v
	}
	gA = C
	gB = bS
	gC = aY
	goto aQ
da:
	m2 = m.Env.PyUnicode_Equal(m, D, bT)
	a = m.M
	bU = base.B2i32(m2 != 0)
	goto x
w:
	ah = m.Env.PyObject_RichCompare(m, D, bT, int32(2))
	a = m.M
	if ah == 0 {
		iP = D
		iQ = ec
		goto aY
	}
	mX = m.G33
	if ah == mX {
		goto a8
	}
	mY = m.G34
	if ah == mY {
		goto a8
	}
	mZ = m.G5
	if ah != mZ {
		goto db
	}
a8:
	m0 = m.G33
	ee = base.B2i32(ah == m0)
dc:
	gL = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gL {
		goto a9
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = gM
	if gM != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
a9:
	gN = 0
	if gN <= ee {
		bU = ee
		goto x
	}
	gO = 0
	aH = D
	aI = gO
	aJ = gO
	aK = h
	aL = z
	aM = t
	aN = ec
	aO = i
	aP = l
	aQ = g
	aR = f
	aS = c
	aT = d
	aU = gN
	goto c
cN:
	ed = *(*int32)(unsafe.Add(a, uint32(D)+4))
	mU = m.G12
	if ed == mU {
		goto w
	}
	mV = m.G11
	if ed != mV {
		goto dd
	}
	if D != bT {
		goto w
	}
	bU = 1
	goto x
dd:
	mW = m.G15
	if ed != mW {
		goto w
	}
	if D != bT {
		goto da
	}
	bU = 1
	goto x
db:
	m1 = m.Env.PyObject_IsTrue(m, ah)
	a = m.M
	ee = m1
	goto dc
ba:
	goto cX
bb:
	m.Env.X_Py_Dealloc(m, ix)
	a = m.M
	r = iy
	i = iB
	l = iz
	s = g
	J = bq
	t = iA
	goto h
bc:
	iv = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < iv {
		r = aE
		i = a1
		l = j
		s = g
		J = bq
		t = aF
		goto h
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = iw
	if iw != 0 {
		r = aE
		i = a1
		l = j
		s = g
		J = bq
		t = aF
		goto h
	}
	ix = an
	iy = aE
	iz = j
	iA = aF
	iB = a1
	goto bb
cO:
	io = 922
	L = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if L == 0 {
		ev = cK
		ew = io
		goto aS
	}
	ip = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ip {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ip + 1
de:
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = g
	iq = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < iq {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = iq + 1
df:
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = z
	ir = *(*int32)(unsafe.Add(a, uint32(f)+16))
	cV = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if ir <= cV {
		goto bd
	}
	if cV <= ir>>1 {
		goto bd
	}
	is = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < is {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = is + 1
dg:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = cV + 1
	n5 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(n5+cV<<2))) = L
dh:
	it = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < it {
		r = z
		s = g
		J = bq
		goto h
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = iu
	if iu != 0 {
		r = z
		s = g
		J = bq
		goto h
	}
	ix = L
	iy = z
	iz = l
	iA = t
	iB = i
	goto bb
cP:
	if l == 0 {
		goto Z
	}
	gR = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < gR {
		goto Z
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = gS
	if gS != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Z:
	ef = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ef {
		gU = ef
		goto di
	}
	gT = ef + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = gT
	gU = gT
di:
	m3 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if m3 < 1 {
		eq = gU
		aE = z
		aF = t
		goto dj
	}
	gV = 0
	aZ = z
	gW = gV
	eg = gV
	aC = t
dk:
	m4 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	u = *(*int32)(unsafe.Add(a, uint32(m4+eg)))
	gX = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < gX {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = gX + 1
dl:
	gY = *(*int32)(unsafe.Add(a, uint32(u)+4))
	m5 = m.G16
	if gY == m5 {
		goto dm
	}
	m6 = m.G22
	if gY != m6 {
		goto dn
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if gZ != 2 {
		bV = gZ
		goto be
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cM = *(*int32)(unsafe.Add(a, uint32(g0)))
	g1 = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < g1 {
		g2 = g0
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = g1 + 1
	m7 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	g2 = m7
do:
	eh = *(*int32)(unsafe.Add(a, uint32(g2)+4))
	g3 = *(*int32)(unsafe.Add(a, uint32(eh)))
	if g3 <= 1073741823 {
		ek = eh
		ha = g3
		hb = cM
		goto bf
	}
	bW = eh
	bX = cM
bg:
	hc = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < hc {
		q = bW
		w = bX
		goto z
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = hd
	if hd == 0 {
		hi = u
		hj = bW
		hk = bX
		goto bh
	}
	q = bW
	w = bX
z:
	if aC == 0 {
		goto aa
	}
	hl = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < hl {
		goto aa
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = hm
	if hm != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aa:
	hn = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < hn {
		goto bi
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ho
	if ho != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
bi:
	ni = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(ni)+uint32(_consts[50])))
	nj = m.G5
	if bZ != nj {
		goto dp
	}
	nk = m.G5
	if q != nk {
		goto A
	}
ab:
	hN = *(*int32)(unsafe.Add(a, uint32(j)+16))
	cS = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if hN <= cS {
		goto bj
	}
	if cS <= hN>>1 {
		goto bj
	}
	hO = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < hO {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = hO + 1
dq:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = cS + 1
	nI = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(nI+cS<<2))) = w
B:
	hP = gW + 1
	nK = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if hP < nK {
		aZ = q
		gW = hP
		eg = eg + 4
		aC = w
		goto dk
	}
	nL = *(*int32)(unsafe.Add(a, uint32(e)))
	eq = nL
	aE = q
	aF = w
dj:
	if 1073741823 < eq {
		goto bk
	}
	hQ = eq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = hQ
	if hQ != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
bk:
	hR = m.G1
	nM = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[52])))
	er = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[56])))
	nN = *(*int32)(unsafe.Add(a, uint32(er)+12))
	b0 = m.Env.X_PyDict_GetItem_KnownHash(m, nM, er, nN)
	a = m.M
	if b0 == 0 {
		goto dr
	}
	hS = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < hS {
		al = b0
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = hS + 1
	al = b0
bl:
	nR = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(nR)+uint32(_consts[57])))
	nS = *(*int32)(unsafe.Add(a, uint32(al)+4))
	hW = *(*int32)(unsafe.Add(a, uint32(nS)+72))
	if hW == 0 {
		goto ds
	}
	nT = m.T0[hW].(func(*base.Module, int32, int32) int32)(m, al, hV)
	a = m.M
	am = nT
dt:
	hX = 918
	if am != 0 {
		goto du
	}
	hY = 0
	aH = hY
	aI = hY
	aJ = cL
	aK = h
	aL = aE
	aM = aF
	aN = hX
	aO = i
	aP = j
	aQ = g
	aR = f
	aS = c
	aT = d
	aU = al
	goto c
bh:
	m.Env.X_Py_Dealloc(m, hi)
	a = m.M
	q = hj
	w = hk
	goto z
dn:
	el = 913
	E = m.Env.PyObject_GetIter(m, u)
	a = m.M
	if E != 0 {
		goto dv
	}
	cW = el
	cX = 0
	goto y
bf:
	*(*int32)(unsafe.Add(a, uint32(ek))) = ha + 1
	bW = ek
	bX = hb
	goto bg
dw:
	cN = *(*int32)(unsafe.Add(a, uint32(u)+16))
	g8 = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < g8 {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = g8 + 1
dx:
	ej = *(*int32)(unsafe.Add(a, uint32(u)+20))
	g9 = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741824 <= g9 {
		bW = ej
		bX = cN
		goto bg
	}
	ek = ej
	ha = g9
	hb = cN
	goto bf
be:
	if bV < 3 {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	m8 = m.G1
	m9 = m.G39
	na = *(*int32)(unsafe.Add(a, uint32(m9)))
	nb = m.Env.PyErr_Format(m, na, m8+98481, b+48)
	a = m.M
	cW = 913
	cX = 0
	goto y
dm:
	g4 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if g4 == 2 {
		goto dw
	}
	bV = g4
	goto be
dy:
	ei = 0
	g5 = 913
	if bV < ei {
		cW = g5
		cX = ei
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bV
	g6 = m.G1
	if bV == 1 {
		goto dz
	}
	g7 = 26280
dA:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g6 + g7
	nc = m.G39
	nd = *(*int32)(unsafe.Add(a, uint32(nc)))
	ne = m.Env.PyErr_Format(m, nd, g6+49410, b+64)
	a = m.M
	cW = g5
	cX = ei
	goto y
dz:
	g7 = 99017
	goto dA
dv:
	he = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < he {
		goto bm
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = hf
	if hf != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
bm:
	nf = *(*int32)(unsafe.Add(a, uint32(E)+4))
	em = *(*int32)(unsafe.Add(a, uint32(nf)+112))
	a0 = m.T0[em].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	if a0 == 0 {
		iF = 0
		goto a0
	}
	bY = m.T0[em].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	if bY == 0 {
		iF = 1
		goto a0
	}
	ng = m.T0[em].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	nh = Fn2950(m, ng, 2)
	a = m.M
	if !(0 <= nh) {
		bw = e
		bx = a0
		aV = 0
		a3 = h
		by = aZ
		bz = aC
		bA = el
		bB = i
		bC = j
		bD = g
		bE = f
		bF = c
		bG = d
		bH = E
		bI = bY
		goto e
	}
	hg = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < hg {
		q = bY
		w = a0
		goto z
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = hh
	if hh != 0 {
		q = bY
		w = a0
		goto z
	}
	hi = E
	hj = bY
	hk = a0
	goto bh
bn:
	if ht != 0 {
		goto ab
	}
	nu = m.G1
	ep = 917
	cO = 0
	cP = m.Env.PyObject_Str(m, w)
	a = m.M
	if cP == cO {
		goto bo
	}
	nv = *(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[69])))
	nw = *(*int32)(unsafe.Add(a, uint32(cP)+4))
	nx = m.G15
	if nw == nx {
		aj = cP
		goto dB
	}
	hu = Fn2928(m, cP, nv)
	a = m.M
	if hu == 0 {
		goto bo
	}
	aj = hu
dB:
	ny = m.G1
	cQ = m.Env.PyObject_Str(m, q)
	a = m.M
	if cQ == 0 {
		goto bp
	}
	nz = *(*int32)(unsafe.Add(a, uint32(ny)+uint32(_consts[69])))
	nA = *(*int32)(unsafe.Add(a, uint32(cQ)+4))
	nB = m.G15
	if nA == nB {
		aD = cQ
		goto dC
	}
	hv = Fn2928(m, cQ, nz)
	a = m.M
	if hv == 0 {
		goto bp
	}
	aD = hv
dC:
	nC = m.G1
	nD = *(*int32)(unsafe.Add(a, uint32(nC)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = nD
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = aj
	hw = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = aD
	nE = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	nF = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	hx = *(*int32)(unsafe.Add(a, uint32(aD)+16))
	hy = 25
	hz = 31
	hA = 2
	hB = 7
	ak = Fn2929(m, b+224, 3, nE+nF+1, hx<<(uint(hy)%32)>>(uint(hz)%32)+int32(uint32(hx)>>(uint(hA)%32))&hB|(hw<<(uint(hy)%32)>>(uint(hz)%32)+int32(uint32(hw)>>(uint(hA)%32))&hB))
	a = m.M
	if ak != 0 {
		goto dD
	}
	bw = e
	bx = 0
	aV = aj
	a3 = h
	by = q
	bz = w
	bA = ep
	bB = i
	bC = j
	bD = g
	bE = f
	bF = c
	bG = d
	bH = cO
	bI = aD
	goto e
A:
	hp = 914
	ai = m.Env.PyObject_RichCompare(m, q, bZ, int32(2))
	a = m.M
	if ai == 0 {
		iE = hp
		goto a2
	}
	np = m.G33
	if ai == np {
		goto bq
	}
	nq = m.G34
	if ai == nq {
		goto bq
	}
	nr = m.G5
	if ai != nr {
		goto dE
	}
bq:
	ns = m.G33
	eo = base.B2i32(ai == ns)
dF:
	hq = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < hq {
		goto br
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = hr
	if hr != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
br:
	hs = 0
	if hs <= eo {
		ht = eo
		goto bn
	}
	iK = 0
	iL = q
	iM = w
	iN = hp
	iO = hs
	goto aZ
dp:
	en = *(*int32)(unsafe.Add(a, uint32(q)+4))
	nl = m.G12
	if en == nl {
		goto A
	}
	nm = m.G11
	if en != nm {
		goto dG
	}
	if q == bZ {
		goto ab
	}
	goto A
dG:
	nn = m.G15
	if en != nn {
		goto A
	}
	if q == bZ {
		goto ab
	}
	no = m.Env.PyUnicode_Equal(m, q, bZ)
	a = m.M
	ht = base.B2i32(no != 0)
	goto bn
dE:
	nt = m.Env.PyObject_IsTrue(m, ai)
	a = m.M
	eo = nt
	goto dF
bs:
	hM = 0
	bw = e
	bx = hM
	aV = hL
	a3 = h
	by = q
	bz = w
	bA = ep
	bB = i
	bC = j
	bD = g
	bE = f
	bF = c
	bG = d
	bH = cO
	bI = hM
	goto e
bo:
	hL = 0
	goto bs
bp:
	hL = aj
	goto bs
dD:
	hC = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < hC {
		goto bt
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = hD
	if hD != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
bt:
	hE = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < hE {
		goto bu
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = hF
	if hF != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
bu:
	hG = *(*int32)(unsafe.Add(a, uint32(j)+16))
	cR = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if hG <= cR {
		goto bv
	}
	if cR <= hG>>1 {
		goto bv
	}
	hH = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < hH {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = hH + 1
dH:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = cR + 1
	nG = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(nG+cR<<2))) = ak
dI:
	hJ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < hJ {
		goto B
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = hK
	if hK != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	goto B
bv:
	nH = m.Env.PyList_Append(m, j, ak)
	a = m.M
	if nH != -1 {
		goto dI
	}
	hI = 0
	bw = e
	bx = ak
	aV = hI
	a3 = h
	by = q
	bz = w
	bA = ep
	bB = i
	bC = j
	bD = g
	bE = f
	bF = c
	bG = d
	bH = cO
	bI = hI
	goto e
bj:
	nJ = m.Env.PyList_Append(m, j, w)
	a = m.M
	if nJ != -1 {
		goto B
	}
	iE = 915
	goto a2
dr:
	hT = m.Env.PyErr_Occurred(m)
	a = m.M
	if hT == 0 {
		goto dJ
	}
	nO = m.G8
	nP = *(*int32)(unsafe.Add(a, uint32(nO)))
	nQ = m.Env.PyErr_GivenExceptionMatches(m, hT, nP)
	a = m.M
	if nQ == 0 {
		goto a4
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dJ:
	hU = Fn2817(m, er)
	a = m.M
	if hU == 0 {
		goto a4
	}
	al = hU
	goto bl
ds:
	nU = m.Env.PyObject_GetAttr(m, al, hV)
	a = m.M
	am = nU
	goto dt
du:
	hZ = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < hZ {
		goto bw
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = h0
	if h0 != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
bw:
	nV = *(*int32)(unsafe.Add(a, uint32(am)+4))
	nW = m.G32
	if nV == nW {
		goto dK
	}
	b1 = am
	h5 = -2147483647
	br = 0
	h6 = b + 216
dL:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = br
	a1 = Fn2806(m, b1, h6, h5)
	a = m.M
	if br == 0 {
		goto ac
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < h7 {
		goto ac
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = h8
	if h8 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
ac:
	h9 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < h9 {
		goto bx
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = ia
	if ia != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
bx:
	cT = 0
	if a1 == cT {
		iC = cT
		iD = hX
		goto a3
	}
	if i == 0 {
		goto ad
	}
	ib = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ib {
		goto ad
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ic
	if ic != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ad:
	nX = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(nX)+uint32(_consts[71])))
	nY = *(*int32)(unsafe.Add(a, uint32(y)+4))
	ie = *(*int32)(unsafe.Add(a, uint32(nY)+72))
	if ie == 0 {
		goto dM
	}
	nZ = m.T0[ie].(func(*base.Module, int32, int32) int32)(m, y, id)
	a = m.M
	K = nZ
dN:
	ig = 919
	if K == 0 {
		goto ba
	}
	ih = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ih {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ih + 1
dO:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = g
	n1 = m.G1
	n2 = *(*int32)(unsafe.Add(a, uint32(n1)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = K
	an = m.Env.PyObject_VectorcallMethod(m, n2, b+212, int32(-2147483645), int32(0))
	a = m.M
	ii = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ii {
		goto ae
	}
	eu = ii + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = eu
	if eu != 0 {
		ik = eu
		goto dP
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	ij = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ij {
		goto ae
	}
	ik = ij
dP:
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = il
	if il != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ae:
	if an == 0 {
		goto ba
	}
	im = *(*int32)(unsafe.Add(a, uint32(f)+16))
	cU = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if im <= cU {
		goto by
	}
	if cU <= im>>1 {
		goto by
	}
	in = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < in {
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = in + 1
dQ:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = cU + 1
	n3 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(n3+cU<<2))) = an
	goto bc
dK:
	es = *(*int32)(unsafe.Add(a, uint32(am)+8))
	et = *(*int32)(unsafe.Add(a, uint32(am)+12))
	h1 = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < h1 {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(et))) = h1 + 1
dR:
	h2 = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < h2 {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(es))) = h2 + 1
dS:
	h3 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < h3 {
		goto bz
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = h4
	if h4 != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
bz:
	b1 = es
	h5 = 2
	br = et
	h6 = b + 212
	goto dL
dM:
	n0 = m.Env.PyObject_GetAttr(m, y, id)
	a = m.M
	K = n0
	goto dN
by:
	n4 = m.Env.PyList_Append(m, f, an)
	a = m.M
	if n4 != -1 {
		goto bc
	}
	ap = an
	aq = cT
	ar = h
	as = aE
	at = aF
	au = ig
	av = a1
	aw = j
	ax = g
	ay = f
	az = c
	aA = d
	goto b
bd:
	n6 = m.Env.PyList_Append(m, f, L)
	a = m.M
	if n6 == -1 {
		iP = L
		iQ = io
		goto aY
	}
	goto dh
cV:
	iJ = 99017
	goto cW
cS:
	iV = 99017
	goto cT
aD:
	m.Env.X_Py_Dealloc(m, ji)
	a = m.M
	x = jh
	k = jj
	goto q
cg:
	eH = 897
	F = m.Env.PyObject_GetIter(m, n)
	a = m.M
	if F != 0 {
		goto dT
	}
	b9 = n
	ca = eH
	cb = 0
	cc = c
	cd = d
	goto f
aB:
	*(*int32)(unsafe.Add(a, uint32(eG))) = i8 + 1
	b3 = eG
	b4 = i9
	goto aC
dU:
	cZ = *(*int32)(unsafe.Add(a, uint32(n)+16))
	i6 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < i6 {
		goto dV
	}
	*(*int32)(unsafe.Add(a, uint32(cZ))) = i6 + 1
dV:
	eF = *(*int32)(unsafe.Add(a, uint32(n)+20))
	i7 = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741824 <= i7 {
		b3 = eF
		b4 = cZ
		goto aC
	}
	eG = eF
	i8 = i7
	i9 = cZ
	goto aB
aA:
	if b2 < 3 {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	oi = m.G1
	oj = m.G39
	ok = *(*int32)(unsafe.Add(a, uint32(oj)))
	ol = m.Env.PyErr_Format(m, ok, oi+98481, b)
	a = m.M
	b9 = n
	ca = 897
	cb = 0
	cc = c
	cd = d
	goto f
cf:
	i2 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if i2 == 2 {
		goto dU
	}
	b2 = i2
	goto aA
dW:
	eE = 0
	i3 = 897
	if b2 < eE {
		b9 = n
		ca = i3
		cb = eE
		cc = c
		cd = d
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b2
	i4 = m.G1
	if b2 == 1 {
		goto dX
	}
	i5 = 26280
dY:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i4 + i5
	om = m.G39
	on = *(*int32)(unsafe.Add(a, uint32(om)))
	oo = m.Env.PyErr_Format(m, on, i4+49410, b+16)
	a = m.M
	b9 = n
	ca = i3
	cb = eE
	cc = c
	cd = d
	goto f
dX:
	i5 = 99017
	goto dY
dT:
	jc = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < jc {
		goto bA
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = jd
	if jd != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
bA:
	op = *(*int32)(unsafe.Add(a, uint32(F)+4))
	eI = *(*int32)(unsafe.Add(a, uint32(op)+112))
	a2 = m.T0[eI].(func(*base.Module, int32) int32)(m, F)
	a = m.M
	if a2 == 0 {
		j3 = 0
		goto ap
	}
	b5 = m.T0[eI].(func(*base.Module, int32) int32)(m, F)
	a = m.M
	if b5 == 0 {
		j3 = 1
		goto ap
	}
	je = 0
	oq = m.T0[eI].(func(*base.Module, int32) int32)(m, F)
	a = m.M
	or = Fn2950(m, oq, 2)
	a = m.M
	if !(je <= or) {
		bt = 0
		aH = b5
		aI = bt
		aJ = a2
		aK = v
		aL = bt
		aM = bt
		aN = eH
		aO = bt
		aP = bt
		aQ = bt
		aR = je
		aS = c
		aT = d
		aU = F
		goto c
	}
	jf = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < jf {
		x = b5
		k = a2
		goto q
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = jg
	if jg != 0 {
		x = b5
		k = a2
		goto q
	}
	jh = b5
	ji = F
	jj = a2
	goto aD
dZ:
	oF = m.Env.PyUnicode_Equal(m, G, b6)
	a = m.M
	b7 = base.B2i32(oF != 0)
	goto s
r:
	ao = m.Env.PyObject_RichCompare(m, G, b6, int32(2))
	a = m.M
	if ao == 0 {
		j1 = G
		j2 = eJ
		goto ar
	}
	oA = m.G33
	if ao == oA {
		goto bB
	}
	oB = m.G34
	if ao == oB {
		goto bB
	}
	oC = m.G5
	if ao != oC {
		goto d0
	}
bB:
	oD = m.G33
	eL = base.B2i32(ao == oD)
d1:
	js = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < js {
		goto bC
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = jt
	if jt != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
bC:
	ju = 0
	if ju <= eL {
		b7 = eL
		goto s
	}
	j8 = G
	j9 = eJ
	ka = ju
	kb = 0
	kc = x
	kd = k
	goto ao
cj:
	eK = *(*int32)(unsafe.Add(a, uint32(G)+4))
	ox = m.G12
	if eK == ox {
		goto r
	}
	oy = m.G11
	if eK != oy {
		goto d2
	}
	if G != b6 {
		goto r
	}
	b7 = 1
	goto s
d2:
	oz = m.G15
	if eK != oz {
		goto r
	}
	if G != b6 {
		goto dZ
	}
	b7 = 1
	goto s
d0:
	oE = m.Env.PyObject_IsTrue(m, ao)
	a = m.M
	eL = oE
	goto d1
bD:
	bu = 0
	ap = jJ
	aq = bu
	ar = v
	as = bu
	at = bu
	au = jK
	av = bu
	aw = bu
	ax = bu
	ay = c0
	az = x
	aA = k
	goto b
ck:
	jC = 902
	O = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if O == 0 {
		eP = jC
		goto T
	}
	jD = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < jD {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = jD + 1
d3:
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = k
	jE = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < jE {
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = jE + 1
d4:
	*(*int32)(unsafe.Add(a, uint32(O)+20)) = x
	jF = *(*int32)(unsafe.Add(a, uint32(e)+16))
	c3 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if jF <= c3 {
		goto bE
	}
	if c3 <= jF>>1 {
		goto bE
	}
	jG = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < jG {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = jG + 1
d5:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = c3 + 1
	oR = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(oR+c3<<2))) = O
d6:
	jH = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < jH {
		H = bs
		c = x
		d = k
		goto g
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = jI
	if jI != 0 {
		H = bs
		c = x
		d = k
		goto g
	}
	jO = O
	jP = bL
	goto cq
aG:
	oL = m.Env.PyUnicode_Format(m, eM, bo)
	a = m.M
	c1 = oL
	goto cm
aH:
	oQ = m.Env.PyList_Append(m, e, N)
	a = m.M
	if oQ != -1 {
		goto cp
	}
	jJ = N
	jK = eN
	goto bD
bE:
	oS = m.Env.PyList_Append(m, e, O)
	a = m.M
	if oS == -1 {
		jJ = O
		jK = jC
		goto bD
	}
	goto d6
b0:
	j7 = 99017
	goto b1
}
func Fn4195(m *base.Module, l0 int32) int32 {
	var a, b int32
	a = m.G5
	b = Fn4196(m, l0, a, 1)
	return b
}
func Fn7478(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var az, jw, b, e, jx, jy, dj, jz, jA, jB, dk, jC, cf, jD, aA, dl int32
	var dm, jE, jF, jG, dn, do, H, dp, dq, h, dr, ds, jH, jI, jJ, f int32
	var jK, dt, jL, du, dv, dw, dx, jM, dy, dz, jN, jO, dA, jP, dB, dC int32
	var jQ, jR, dD, dE, jS, dF, jT, dG, jU, dH, jV, jW, jX, jY, jZ, j0 int32
	var j1, j2, j3, j4, r, j5, cg, bq, dI, br, dJ, j6, ch, j7, aB, dK int32
	var dL, j8, j9, ka, dM, kb, kc, kd, ke, kf, s, kg, dN, kh, dO, ki int32
	var kj, t, ci, dP, dQ, kk, kl, cj, ck, dR, dS, dT, dU, aC, aa, dV int32
	var dW, cl, p, dX, dY, dZ, d0, d1, d2, d3, km, kn, u, d4, cm, d5 int32
	var d6, d7, d8, ko, cn, kp, aD, d9, ea, kq, kr, ks, eb, S, kt, ku int32
	var ec, ed, ee, ef, eg, eh, kv, co, kw, aE, ei, ej, kx, ky, kz, ek int32
	var i, ab, k, aF, kA, kB, kC, kD, el, kE, cp, kF, aG, em, en, kG int32
	var kH, kI, eo, v, kJ, ep, kK, eq, kL, kM, w, er, es, kN, kO, cq int32
	var cr, et, eu, ev, ew, aH, ac, ex, ey, cs, ad, ez, eA, eB, eC, eD int32
	var kP, kQ, kR, eE, eF, eG, eH, kS, ct, kT, aI, eI, eJ, kU, kV, kW int32
	var eK, x, kX, eL, kY, eM, kZ, k0, y, eN, eO, eP, k1, k2, cu, cv int32
	var eQ, eR, eS, eT, ae, T, eU, eV, k3, k4, k5, U, eW, aJ, eX, eY int32
	var eZ, e0, e1, e2, bs, k6, k7, cw, cx, e3, e4, e5, e6, aK, e7, e8 int32
	var cy, k8, k9, la, bt, e9, fa, fb, fc, fd, fe, ff, fg, lb, fh, cz int32
	var lc, g, fi, ld, le, fj, fk, bu, fl, lf, fm, cA, fn, fo, aL, lg int32
	var lh, li, lj, cB, fp, fq, lk, ll, lm, bv, fr, cC, fs, cD, ft, fu int32
	var aM, aN, fv, fw, l, fx, fy, ln, cE, I, aO, fz, lo, lp, fA, fB int32
	var fC, fD, fE, aP, aQ, fF, lq, cF, lr, aR, fG, fH, ls, lt, lu, fI int32
	var z, lv, fJ, lw, fK, lx, ly, A, fL, fM, lz, lA, cG, cH, fN, fO int32
	var fP, fQ, af, aS, fR, fS, lB, lC, fT, bw, fU, fV, fW, fX, fY, fZ int32
	var ag, f0, f1, lD, lE, J, f2, f3, f4, f5, f6, lF, lG, lH, K, lI int32
	var f7, lJ, f8, lK, lL, n, f9, ga, gb, cI, gc, lM, lN, gd, lO, lP int32
	var lQ, L, ge, bx, gf, gg, lR, gh, lS, ah, gi, by, gj, gk, lT, gl int32
	var lU, aT, lV, lW, cJ, cK, gm, gn, gp, gq, gr, gs, cL, aU, aV, gt int32
	var gu, gv, gw, gx, gy, gz, gA, bz, gB, gC, gD, ai, gE, gF, lX, lY int32
	var N, gG, gH, gI, gJ, gK, lZ, aW, l3, l4, O, l5, l6, cM, cN, gL int32
	var gM, gN, gO, aX, cO, gP, gQ, l7, aY, gR, gS, gT, gU, gV, aj, gW int32
	var gX, l8, l9, P, gY, gZ, g0, g1, g2, ma, mb, mc, Q, md, g3, me int32
	var g4, mf, mg, q, g5, g6, cP, g7, mh, mi, g8, mj, mk, ml, ak, mm int32
	var mn, cQ, cR, g9, ha, hb, hc, aZ, cS, hd, he, mo, a0, hf, hg, hh int32
	var hi, mp, hj, mq, hk, mr, ms, j, hl, cT, hm, mt, mu, hn, mv, mw int32
	var mx, V, ho, hp, a1, hq, hr, my, mz, bA, hs, ht, hu, hv, hw, hx int32
	var hy, hz, mA, cU, hA, mB, hB, a2, mC, mD, mE, mF, hC, hD, mG, mH int32
	var R, mI, hE, mJ, hF, mK, mL, B, hG, hH, mM, mN, cV, cW, hI, hJ int32
	var hK, hL, hM, a3, hN, cX, mO, hO, hP, hQ, hR, hS, hT, cY, mP, hU int32
	var hV, hW, cZ, hX, hY, hZ, c0, mQ, h0, h1, mR, mS, mT, bB, h2, c1 int32
	var c2, c3, al, am, an, ao, o, bC, h3, h4, h5, h6, h7, h8, h9, ia int32
	var ib, C, c4, mU, ic, id, c5, ie, a4, ig, c6, ih, D, E, c7, ii int32
	var mV, c8, mW, a5, ij, ik, mX, mY, mZ, il, F, m0, im, m1, in, m2 int32
	var m3, G, io, ip, m4, m5, c9, da, iq, ir, is, it, a6, ap, iu, iv int32
	var m6, m7, iw, bD, ix, iy, iz, iA, iB, iC, iD, bE, iE, iF, iG, iH int32
	var iI, iJ, aq, bF, bG, m8, m9, bH, iK, iL, iM, iN, bI, iO, iP, iQ int32
	var iR, bJ, iS, iT, iU, iV, iW, iX, bK, iY, iZ, i0, bL, i1, i2, i3 int32
	var bM, i4, i5, a7, db, dc, dd, i6, bN, bO, bP, bQ, bR, i7, i8, i9 int32
	var ja, jb, jc, bS, bT, bU, bV, bW, bX, bY, jd, je, jf, de, bZ, df int32
	var jg, jh, dg, dh, di, ar, b0, b1, b2, b3, ji, jj, as, at, au, av int32
	var aw, ax, ay, a8, a9, ba, bb, bc, bd, be, jk, jl, bf, bg, bh, bi int32
	var bj, bk, b4, b5, b6, b7, b8, b9, jm, jn, bl, bm, bn, bo, bp, ca int32
	var cb, cc, cd, ce, jo, jp, W, X, Y, Z, jq, jr, js, jt, c, d int32
	var na, ju, nb, jv int32
	_, _, _, _, _, _ = j3, kf, lj, lm, mT, m9
	az = 0
	jw = m.G0
	b = jw - 128
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = az
	jx = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch jx {
	case 0:
		goto bz
	case 1:
		goto bA
	default:
		jv = az
	}
bB:
	m.G0 = b + 128
	return jv
X:
	nb = *(*int32)(unsafe.Add(a, uint32(b)+124))
	jv = nb
	goto bB
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn7282(m, l0)
	a = m.M
	goto X
a:
	na = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if na == 0 {
		goto d
	}
	ju = m.G1
	Fn7449(m)
	a = m.M
	Fn7271(m, ju+41973, d, ju+1091)
	a = m.M
	goto d
e:
	if Y == 0 {
		goto o
	}
	jq = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < jq {
		goto o
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = jr
	if jr != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
o:
	if Z == 0 {
		c = W
		d = X
		goto a
	}
	js = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < js {
		c = W
		d = X
		goto a
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = jt
	if jt != 0 {
		c = W
		d = X
		goto a
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	c = W
	d = X
	goto a
Y:
	jo = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < jo {
		W = ca
		X = cb
		Y = cc
		Z = cd
		goto e
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = jp
	if jp != 0 {
		W = ca
		X = cb
		Y = cc
		Z = cd
		goto e
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
	W = ca
	X = cb
	Y = cc
	Z = cd
	goto e
f:
	if bp == 0 {
		W = bl
		X = bm
		Y = bn
		Z = bo
		goto e
	}
	ca = bl
	cb = bm
	cc = bn
	cd = bo
	ce = bp
	goto Y
Z:
	jm = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < jm {
		bl = b4
		bm = b6
		bn = b7
		bo = b8
		bp = b9
		goto f
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = jn
	if jn != 0 {
		bl = b4
		bm = b6
		bn = b7
		bo = b8
		bp = b9
		goto f
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
	bl = b4
	bm = b6
	bn = b7
	bo = b8
	bp = b9
	goto f
g:
	if bg == 0 {
		bl = bf
		bm = bh
		bn = bi
		bo = bj
		bp = bk
		goto f
	}
	b4 = bf
	b5 = bg
	b6 = bh
	b7 = bi
	b8 = bj
	b9 = bk
	goto Z
p:
	jk = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < jk {
		bf = a8
		bg = a9
		bh = ba
		bi = bb
		bj = bc
		bk = bd
		goto g
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = jl
	if jl != 0 {
		bf = a8
		bg = a9
		bh = ba
		bi = bb
		bj = bc
		bk = bd
		goto g
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
	bf = a8
	bg = a9
	bh = ba
	bi = bb
	bj = bc
	bk = bd
	goto g
c:
	if ay == 0 {
		bf = as
		bg = at
		bh = au
		bi = av
		bj = aw
		bk = ax
		goto g
	}
	a8 = as
	a9 = at
	ba = au
	bb = av
	bc = aw
	bd = ax
	be = ay
	goto p
h:
	ji = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ji {
		goto aa
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = jj
	if jj != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aa:
	as = l1
	at = 0
	au = b0
	av = b1
	aw = 0
	ax = b2
	ay = b3
	goto c
q:
	di = 0
	ar = dg
	b0 = dh
	b1 = di
	b2 = di
	b3 = di
	goto h
ab:
	jg = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < jg {
		goto ac
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = jh
	if jh != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
ac:
	if de == 0 {
		c = l1
		d = df
		goto a
	}
	dg = de
	dh = df
	goto q
ad:
	de = 0
	bZ = H
	df = 250
	goto ab
ae:
	de = jf
	bZ = u
	df = 251
	goto ab
af:
	jf = 0
	goto ae
ag:
	jd = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < jd {
		as = l1
		at = bT
		au = bU
		av = bV
		aw = bW
		ax = bX
		ay = bY
		goto c
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = je
	if je != 0 {
		as = l1
		at = bT
		au = bU
		av = bV
		aw = bW
		ax = bX
		ay = bY
		goto c
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
	as = l1
	at = bT
	au = bU
	av = bV
	aw = bW
	ax = bX
	ay = bY
	goto c
ah:
	bS = i7
	bT = i8
	bU = i9
	bV = ja
	bW = jb
	bX = jc
	bY = 0
	goto ag
i:
	i7 = bN
	i8 = 0
	i9 = bO
	ja = bP
	jb = bQ
	jc = bR
	goto ah
r:
	i6 = 0
	bN = db
	bO = dc
	bP = i6
	bQ = dd
	bR = i6
	goto i
s:
	o = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bC
	if al == bC {
		goto t
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < h3 {
		goto t
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = h4
	if h4 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
t:
	if ao == 0 {
		goto u
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < h5 {
		goto u
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = h6
	if h6 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
u:
	if am == 0 {
		goto v
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < h7 {
		goto v
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = h8
	if h8 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
v:
	if an == 0 {
		goto w
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < h9 {
		goto w
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = ia
	if ia != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
w:
	ib = *(*int32)(unsafe.Add(a, uint32(o)+92))
	C = *(*int32)(unsafe.Add(a, uint32(ib)))
	c4 = 0
	*(*int32)(unsafe.Add(a, uint32(ib))) = c4
	if C == c4 {
		goto bC
	}
	mU = m.G5
	if C != mU {
		goto bD
	}
bC:
	if C == 0 {
		goto x
	}
	ic = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ic {
		goto x
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = id
	if id != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
x:
	ih = 0
	D = ih
	E = ih
	c7 = c4
bE:
	Fn7434(m, o, b+120, b+116, b+112)
	a = m.M
	ii = m.G1
	mV = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[73])))
	c8 = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[78])))
	mW = *(*int32)(unsafe.Add(a, uint32(c8)+12))
	a5 = m.Env.X_PyDict_GetItem_KnownHash(m, mV, c8, mW)
	a = m.M
	if a5 == 0 {
		goto bF
	}
	ij = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < ij {
		F = a5
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = ij + 1
	F = a5
ai:
	m0 = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[79])))
	m1 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	in = *(*int32)(unsafe.Add(a, uint32(m1)+72))
	if in == 0 {
		goto bG
	}
	m2 = m.T0[in].(func(*base.Module, int32, int32) int32)(m, F, im)
	a = m.M
	G = m2
bH:
	if G == 0 {
		iQ = F
		goto aj
	}
	io = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < io {
		goto ak
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ip
	if ip != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ak:
	m4 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	m5 = m.G32
	if m4 == m5 {
		goto bI
	}
	a6 = G
	ap = 0
	iu = -2147483646
	iv = b + 84
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ap
	m6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = m6
	m7 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = m7
	iw = 0
	bD = Fn7264(m, a6, iv, iu, iw)
	a = m.M
	if ap == iw {
		goto y
	}
	ix = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ix {
		goto y
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = iy
	if iy != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
y:
	iz = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < iz {
		goto al
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = iA
	if iA != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
al:
	if bD == 0 {
		goto z
	}
	iB = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < iB {
		goto am
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = iC
	if iC != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
am:
	iD = *(*int32)(unsafe.Add(a, uint32(o)+92))
	bE = *(*int32)(unsafe.Add(a, uint32(iD)))
	*(*int32)(unsafe.Add(a, uint32(iD))) = c7
	if bE == 0 {
		goto A
	}
	iE = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < iE {
		goto A
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = iF
	if iF != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
A:
	if D == 0 {
		goto B
	}
	iG = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < iG {
		goto B
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = iH
	if iH != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
B:
	if E == 0 {
		goto C
	}
	iI = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < iI {
		goto C
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = iJ
	if iJ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
C:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bF = *(*int32)(unsafe.Add(a, uint32(b)+120))
	bG = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bG == 0 {
		goto an
	}
	m8 = *(*int32)(unsafe.Add(a, uint32(bG)+20))
	if m8 == aq {
		goto an
	}
	m9 = m.Env.PyException_SetTraceback(m, bG, aq)
	a = m.M
an:
	bH = *(*int32)(unsafe.Add(a, uint32(o)+88))
	*(*int32)(unsafe.Add(a, uint32(o)+88)) = bG
	if bH == 0 {
		goto D
	}
	iK = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < iK {
		goto D
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = iL
	if iL != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
D:
	if bF == 0 {
		goto E
	}
	iM = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < iM {
		goto E
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = iN
	if iN != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
E:
	bI = 254
	if aq == 0 {
		c = o
		d = bI
		goto a
	}
	iO = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < iO {
		c = o
		d = bI
		goto a
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = iP
	if iP != 0 {
		c = o
		d = bI
		goto a
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	c = o
	d = bI
	goto a
F:
	al = 0
	am = c1
	an = c2
	ao = c3
	goto s
G:
	fi = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ld = m.G16
	if fi == ld {
		goto bK
	}
	le = m.G22
	if fi != le {
		goto bL
	}
	fj = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if fj != 2 {
		aL = fj
		goto ao
	}
	fk = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(fk)))
	fl = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < fl {
		fm = fk
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = fl + 1
	lf = *(*int32)(unsafe.Add(a, uint32(g)+12))
	fm = lf
bM:
	cA = *(*int32)(unsafe.Add(a, uint32(fm)+4))
	fn = *(*int32)(unsafe.Add(a, uint32(cA)))
	if fn <= 1073741823 {
		cD = cA
		ft = fn
		fu = bu
		goto ap
	}
	aM = cA
	aN = bu
aq:
	fv = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fv {
		aP = aM
		aQ = aN
		goto j
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fw
	if fw == 0 {
		fC = g
		fD = aM
		fE = aN
		goto ar
	}
	aP = aM
	aQ = aN
j:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aP
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = aQ
	fF = m.G1
	lq = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[73])))
	cF = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[78])))
	lr = *(*int32)(unsafe.Add(a, uint32(cF)+12))
	aR = m.Env.X_PyDict_GetItem_KnownHash(m, lq, cF, lr)
	a = m.M
	if aR == 0 {
		goto bN
	}
	fG = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < fG {
		z = aR
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = fG + 1
	z = aR
as:
	lv = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(lv)+uint32(_consts[79])))
	lw = *(*int32)(unsafe.Add(a, uint32(z)+4))
	fK = *(*int32)(unsafe.Add(a, uint32(lw)+72))
	if fK == 0 {
		goto bO
	}
	lx = m.T0[fK].(func(*base.Module, int32, int32) int32)(m, z, fJ)
	a = m.M
	A = lx
bP:
	if A != 0 {
		goto bQ
	}
	db = z
	dc = 256
	dd = 0
	goto r
bR:
	lc = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	g = lc
	goto G
bS:
	Fn7292(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto X
at:
	cz = 0
	c1 = cz
	c2 = cz
	c3 = cz
	goto F
H:
	dp = *(*int32)(unsafe.Add(a, uint32(H)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)+112))
	if dq == 0 {
		goto bT
	}
	h = m.T0[dq].(func(*base.Module, int32) int32)(m, H)
	a = m.M
	if h != 0 {
		goto bU
	}
	Fn7479(m)
	a = m.M
	goto ad
bA:
	if l2 == 0 {
		goto at
	}
	do = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < do {
		g = l2
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = do + 1
	g = l2
	goto G
bz:
	jy = m.G5
	if l2 == jy {
		goto bV
	}
	dj = 249
	if l2 == 0 {
		c = l1
		d = dj
		goto a
	}
	jz = m.G1
	jA = m.G26
	jB = *(*int32)(unsafe.Add(a, uint32(jA)))
	m.Env.PyErr_SetString(m, jB, jz+60006)
	a = m.M
	c = l1
	d = dj
	goto a
bV:
	dk = m.G1
	jC = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[73])))
	cf = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[74])))
	jD = *(*int32)(unsafe.Add(a, uint32(cf)+12))
	aA = m.Env.X_PyDict_GetItem_KnownHash(m, jC, cf, jD)
	a = m.M
	if aA == 0 {
		goto bW
	}
	dl = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dl {
		H = aA
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = dl + 1
	H = aA
	goto H
bW:
	dm = m.Env.PyErr_Occurred(m)
	a = m.M
	if dm == 0 {
		goto au
	}
	jE = m.G8
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	jG = m.Env.PyErr_GivenExceptionMatches(m, dm, jF)
	a = m.M
	if jG != 0 {
		goto bX
	}
	c = l1
	d = 250
	goto a
au:
	dn = Fn7274(m, cf)
	a = m.M
	if dn != 0 {
		H = dn
		goto H
	}
	c = l1
	d = 250
	goto a
bX:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto au
I:
	kg = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[77])))
	kh = *(*int32)(unsafe.Add(a, uint32(s)+4))
	dO = *(*int32)(unsafe.Add(a, uint32(kh)+72))
	if dO == 0 {
		goto bY
	}
	ki = m.T0[dO].(func(*base.Module, int32, int32) int32)(m, s, dN)
	a = m.M
	t = ki
bZ:
	if t != 0 {
		goto b0
	}
	ci = 0
	b4 = l1
	b5 = s
	b6 = 251
	b7 = ci
	b8 = ci
	b9 = ci
	goto Z
bT:
	kb = *(*int32)(unsafe.Add(a, uint32(dp)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = kb
	kc = m.G1
	kd = m.G26
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	kf = m.Env.PyErr_Format(m, ke, kc+35421, b)
	a = m.M
	goto ad
bU:
	dr = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dr {
		goto av
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ds
	if ds != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
av:
	jH = *(*int32)(unsafe.Add(a, uint32(h)+4))
	jI = m.G11
	jJ = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[75])))
	if jH != jI {
		goto b1
	}
	jK = m.G5
	if f == jK {
		goto J
	}
	dt = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if 15 < uint32(dt) {
		goto b2
	}
	jL = *(*int32)(unsafe.Add(a, uint32(h)+12))
	du = jL * (1 - dt&3)
	if du != 0 {
		goto b3
	}
	dv = *(*int32)(unsafe.Add(a, uint32(h)))
	if dv <= 1073741823 {
		goto b4
	}
	br = h
K:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = br
	dJ = m.G1
	j6 = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[73])))
	ch = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[76])))
	j7 = *(*int32)(unsafe.Add(a, uint32(ch)+12))
	aB = m.Env.X_PyDict_GetItem_KnownHash(m, j6, ch, j7)
	a = m.M
	if aB == 0 {
		goto b5
	}
	dK = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dK {
		s = aB
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = dK + 1
	s = aB
	goto I
aw:
	if 1073741823 < cg {
		br = bq
		goto K
	}
	dI = cg + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dI
	if dI != 0 {
		br = bq
		goto K
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	br = bq
	goto K
b6:
	j5 = *(*int32)(unsafe.Add(a, uint32(h)))
	cg = j5
	bq = r
	goto aw
ax:
	db = h
	dc = 250
	dd = 0
	goto r
b:
	if r != 0 {
		goto b6
	}
	goto ax
b1:
	j4 = m.Env.PyNumber_And(m, h, f)
	a = m.M
	r = j4
	goto b
J:
	jR = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(jR)+48))
	if dD == 0 {
		goto k
	}
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+52))
	if dE == 0 {
		goto k
	}
	jS = m.G43
	dF = m.T0[dE].(func(*base.Module, int32, int32) int32)(m, h, f)
	a = m.M
	if jS != dF {
		r = dF
		goto b
	}
	jT = m.G43
	dG = *(*int32)(unsafe.Add(a, uint32(jT)))
	if 1073741823 < dG {
		goto k
	}
	jU = m.G43
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(jU))) = dH
	if dH != 0 {
		goto k
	}
	jV = m.G43
	m.Env.X_Py_Dealloc(m, jV)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 38
	jW = *(*int32)(unsafe.Add(a, uint32(f)+4))
	jX = *(*int32)(unsafe.Add(a, uint32(jW)+12))
	jY = *(*int32)(unsafe.Add(a, uint32(h)+4))
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = jZ
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = jX
	j0 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 80
	j1 = m.G26
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	j3 = m.Env.PyErr_Format(m, j2, j0+98797, b+16)
	a = m.M
	goto ax
ay:
	jP = m.G11
	dB = *(*int32)(unsafe.Add(a, uint32(jP)+48))
	if dB == 0 {
		goto J
	}
	dC = *(*int32)(unsafe.Add(a, uint32(dB)+52))
	if dC == 0 {
		goto J
	}
	jQ = m.T0[dC].(func(*base.Module, int32, int32) int32)(m, h, f)
	a = m.M
	r = jQ
	goto b
b2:
	jO = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if jO&1 == 0 {
		goto ay
	}
	dA = *(*int32)(unsafe.Add(a, uint32(f)))
	if dA <= 1073741823 {
		goto b7
	}
	r = f
	goto b
b3:
	dx = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 15 < uint32(dx) {
		goto ay
	}
	jM = *(*int32)(unsafe.Add(a, uint32(f)+12))
	dy = jM * (1 - dx&3)
	if dy != 0 {
		goto b8
	}
	dz = *(*int32)(unsafe.Add(a, uint32(f)))
	if dz <= 1073741823 {
		goto b9
	}
	r = f
	goto b
b4:
	dw = dv + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = dw
	cg = dw
	bq = h
	goto aw
b8:
	jN = m.Env.PyLong_FromSsize_t(m, dy&du)
	a = m.M
	r = jN
	goto b
b9:
	*(*int32)(unsafe.Add(a, uint32(f))) = dz + 1
	r = f
	goto b
b7:
	*(*int32)(unsafe.Add(a, uint32(f))) = dA + 1
	r = f
	goto b
b5:
	dL = m.Env.PyErr_Occurred(m)
	a = m.M
	if dL == 0 {
		goto az
	}
	j8 = m.G8
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	ka = m.Env.PyErr_GivenExceptionMatches(m, dL, j9)
	a = m.M
	if ka != 0 {
		goto ca
	}
	c = l1
	d = 251
	goto a
az:
	dM = Fn7274(m, ch)
	a = m.M
	if dM != 0 {
		s = dM
		goto I
	}
	c = l1
	d = 251
	goto a
ca:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto az
bY:
	kj = m.Env.PyObject_GetAttr(m, s, dN)
	a = m.M
	t = kj
	goto bZ
b0:
	dP = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dP {
		goto aA
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dQ
	if dQ != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aA:
	kk = *(*int32)(unsafe.Add(a, uint32(t)+4))
	kl = m.G32
	if kk == kl {
		goto cb
	}
	aC = t
	aa = 0
	dV = -2147483648
	dW = b + 84
cc:
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cl
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aa
	p = Fn7264(m, aC, dW, dV, cl)
	a = m.M
	if aa == cl {
		goto L
	}
	dX = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dX {
		goto L
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dY
	if dY != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
L:
	dZ = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dZ {
		goto aB
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = d0
	if d0 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aB:
	d1 = 251
	if p == 0 {
		c = l1
		d = d1
		goto a
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < d2 {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = d2 + 1
cd:
	d3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d3
	km = m.G1
	kn = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = p
	u = m.Env.PyObject_VectorcallMethod(m, kn, b+80, int32(-2147483647), d3)
	a = m.M
	d4 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < d4 {
		goto M
	}
	cm = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cm
	if cm != 0 {
		d6 = cm
		goto ce
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	d5 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < d5 {
		goto M
	}
	d6 = d5
ce:
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = d7
	if d7 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
M:
	if u == 0 {
		c = l1
		d = d1
		goto a
	}
	d8 = m.G1
	ko = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[73])))
	cn = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[78])))
	kp = *(*int32)(unsafe.Add(a, uint32(cn)+12))
	aD = m.Env.X_PyDict_GetItem_KnownHash(m, ko, cn, kp)
	a = m.M
	if aD == 0 {
		goto cf
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < d9 {
		S = aD
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = d9 + 1
	S = aD
aC:
	kt = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ku = m.Env.PyObject_SetItem(m, S, kt, u)
	a = m.M
	if ku < 0 {
		jf = S
		goto ae
	}
	ec = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ec {
		goto aD
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ed
	if ed != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aD:
	ee = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ee {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ee + 1
cg:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = u
	ef = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ef {
		goto aE
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eg
	if eg != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aE:
	eh = m.G1
	kv = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[73])))
	co = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[81])))
	kw = *(*int32)(unsafe.Add(a, uint32(co)+12))
	aE = m.Env.X_PyDict_GetItem_KnownHash(m, kv, co, kw)
	a = m.M
	if aE == 0 {
		goto ch
	}
	ei = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < ei {
		i = aE
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = ei + 1
	i = aE
aF:
	ab = 252
	k = m.Env.PyDict_New(m)
	a = m.M
	if k != 0 {
		goto ci
	}
	db = i
	dc = ab
	dd = 0
	goto r
cb:
	cj = *(*int32)(unsafe.Add(a, uint32(t)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(t)+12))
	dR = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < dR {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = dR + 1
cj:
	dS = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < dS {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = dS + 1
ck:
	dT = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dT {
		goto aG
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dU
	if dU != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aG:
	aC = cj
	aa = ck
	dV = 1
	dW = b + 80
	goto cc
cf:
	ea = m.Env.PyErr_Occurred(m)
	a = m.M
	if ea == 0 {
		goto cl
	}
	kq = m.G8
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	ks = m.Env.PyErr_GivenExceptionMatches(m, ea, kr)
	a = m.M
	if ks == 0 {
		goto af
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cl:
	eb = Fn7274(m, cn)
	a = m.M
	if eb == 0 {
		goto af
	}
	S = eb
	goto aC
ch:
	ej = m.Env.PyErr_Occurred(m)
	a = m.M
	if ej == 0 {
		goto aH
	}
	kx = m.G8
	ky = *(*int32)(unsafe.Add(a, uint32(kx)))
	kz = m.Env.PyErr_GivenExceptionMatches(m, ej, ky)
	a = m.M
	if kz != 0 {
		goto cm
	}
	c = l1
	d = 252
	goto a
aH:
	ek = Fn7274(m, co)
	a = m.M
	if ek != 0 {
		i = ek
		goto aF
	}
	c = l1
	d = 252
	goto a
cm:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aH
ci:
	aF = 0
	kA = m.G1
	kB = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[82])))
	kC = *(*int32)(unsafe.Add(a, uint32(e)+20))
	kD = m.Env.PyDict_SetItem(m, k, kB, kC)
	a = m.M
	if kD < aF {
		bs = aF
		goto l
	}
	el = m.G1
	kE = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[73])))
	cp = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[83])))
	kF = *(*int32)(unsafe.Add(a, uint32(cp)+12))
	aG = m.Env.X_PyDict_GetItem_KnownHash(m, kE, cp, kF)
	a = m.M
	if aG == 0 {
		goto cn
	}
	em = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < em {
		v = aG
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = em + 1
	v = aG
aI:
	kJ = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(kJ)+uint32(_consts[84])))
	kK = *(*int32)(unsafe.Add(a, uint32(v)+4))
	eq = *(*int32)(unsafe.Add(a, uint32(kK)+72))
	if eq == 0 {
		goto co
	}
	kL = m.T0[eq].(func(*base.Module, int32, int32) int32)(m, v, ep)
	a = m.M
	w = kL
cp:
	if w == 0 {
		bN = i
		bO = ab
		bP = v
		bQ = aF
		bR = k
		goto i
	}
	er = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < er {
		goto aJ
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = es
	if es != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aJ:
	kN = *(*int32)(unsafe.Add(a, uint32(w)+4))
	kO = m.G32
	if kN == kO {
		goto cq
	}
	aH = w
	ac = 0
	ex = -2147483648
	ey = b + 84
cr:
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cs
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ac
	ad = Fn7264(m, aH, ey, ex, cs)
	a = m.M
	if ac == cs {
		goto N
	}
	ez = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ez {
		goto N
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = eA
	if eA != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
N:
	eB = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eB {
		goto aK
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = eC
	if eC != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aK:
	if ad == 0 {
		goto m
	}
	eD = 0
	kP = m.G1
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[85])))
	kR = m.Env.PyDict_SetItem(m, k, kQ, ad)
	a = m.M
	if eD <= kR {
		goto cs
	}
	eE = 0
	bS = i
	bT = eE
	bU = ab
	bV = eE
	bW = eD
	bX = k
	bY = ad
	goto ag
ct:
	k6 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	k7 = m.G32
	if k6 == k7 {
		goto cu
	}
	aK = i
	e7 = b + 80 | 4
	e8 = -2147483644
	cy = 0
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cy
	k8 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = k8
	k9 = m.G1
	la = *(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = la
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = k
	bt = Fn7264(m, aK, e7, e8, 0)
	a = m.M
	Fn7241(m, cy)
	a = m.M
	e9 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < e9 {
		goto aL
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fa
	if fa != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aL:
	fb = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < fb {
		goto aM
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = fc
	if fc != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aM:
	fd = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fd {
		goto aN
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = fe
	if fe != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aN:
	if bt != 0 {
		goto cw
	}
	c = l1
	d = 252
	goto a
l:
	bN = i
	bO = ab
	bP = 0
	bQ = bs
	bR = k
	goto i
cn:
	en = m.Env.PyErr_Occurred(m)
	a = m.M
	if en == 0 {
		goto cx
	}
	kG = m.G8
	kH = *(*int32)(unsafe.Add(a, uint32(kG)))
	kI = m.Env.PyErr_GivenExceptionMatches(m, en, kH)
	a = m.M
	if kI == 0 {
		bs = aF
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cx:
	eo = Fn7274(m, cp)
	a = m.M
	if eo == 0 {
		bs = aF
		goto l
	}
	v = eo
	goto aI
co:
	kM = m.Env.PyObject_GetAttr(m, v, ep)
	a = m.M
	w = kM
	goto cp
cq:
	cq = *(*int32)(unsafe.Add(a, uint32(w)+8))
	cr = *(*int32)(unsafe.Add(a, uint32(w)+12))
	et = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < et {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = et + 1
cy:
	eu = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < eu {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = eu + 1
cz:
	ev = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ev {
		goto aO
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ew
	if ew != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aO:
	aH = cq
	ac = cr
	ex = 1
	ey = b + 80
	goto cr
m:
	bs = 0
	goto l
cs:
	eF = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < eF {
		goto aP
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = eG
	if eG != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aP:
	eH = m.G1
	kS = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[73])))
	ct = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[87])))
	kT = *(*int32)(unsafe.Add(a, uint32(ct)+12))
	aI = m.Env.X_PyDict_GetItem_KnownHash(m, kS, ct, kT)
	a = m.M
	if aI == 0 {
		goto cA
	}
	eI = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < eI {
		x = aI
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = eI + 1
	x = aI
aQ:
	kX = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[88])))
	kY = *(*int32)(unsafe.Add(a, uint32(x)+4))
	eM = *(*int32)(unsafe.Add(a, uint32(kY)+72))
	if eM == 0 {
		goto cB
	}
	kZ = m.T0[eM].(func(*base.Module, int32, int32) int32)(m, x, eL)
	a = m.M
	y = kZ
cC:
	if y != 0 {
		goto cD
	}
	eN = 0
	i7 = i
	i8 = x
	i9 = ab
	ja = eN
	jb = eN
	jc = k
	goto ah
cA:
	eJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if eJ == 0 {
		goto cE
	}
	kU = m.G8
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	kW = m.Env.PyErr_GivenExceptionMatches(m, eJ, kV)
	a = m.M
	if kW == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cE:
	eK = Fn7274(m, ct)
	a = m.M
	if eK == 0 {
		goto m
	}
	x = eK
	goto aQ
cB:
	k0 = m.Env.PyObject_GetAttr(m, x, eL)
	a = m.M
	y = k0
	goto cC
cD:
	eO = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eO {
		goto aR
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = eP
	if eP != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aR:
	k1 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	k2 = m.G32
	if k1 == k2 {
		goto cF
	}
	ae = y
	T = 0
	eU = b + 84
	eV = -2147483647
cG:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = T
	k3 = m.G33
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = k3
	k4 = *(*int32)(unsafe.Add(a, uint32(e)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = k4
	k5 = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[89])))
	if U == 0 {
		bN = i
		bO = ab
		bP = ae
		bQ = T
		bR = k
		goto i
	}
	eW = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < eW {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = eW + 1
cH:
	aJ = m.Env.PyObject_Vectorcall(m, ae, eU, eV, U)
	a = m.M
	if T == 0 {
		goto O
	}
	eX = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eX {
		goto O
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = eY
	if eY != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
O:
	eZ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < eZ {
		goto aS
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = e0
	if e0 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aS:
	e1 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < e1 {
		goto aT
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = e2
	if e2 != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aT:
	if aJ != 0 {
		goto ct
	}
	goto m
cF:
	cu = *(*int32)(unsafe.Add(a, uint32(y)+8))
	cv = *(*int32)(unsafe.Add(a, uint32(y)+12))
	eQ = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < eQ {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = eQ + 1
cI:
	eR = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < eR {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = eR + 1
cJ:
	eS = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eS {
		goto aU
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eT
	if eT != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aU:
	ae = cu
	T = cv
	eU = b + 80
	eV = 2
	goto cG
cu:
	cw = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(i)+12))
	e3 = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < e3 {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = e3 + 1
cK:
	e4 = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < e4 {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = e4 + 1
cL:
	e5 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < e5 {
		goto aV
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = e6
	if e6 != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aV:
	aK = cw
	e7 = b + 80
	e8 = 5
	cy = cx
	goto cv
cw:
	ff = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < ff {
		goto aW
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = fg
	if fg != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
aW:
	lb = *(*int32)(unsafe.Add(a, uint32(e)+24))
	fh = Fn7448(m, l0, lb, b+124)
	a = m.M
	if fh == 1 {
		goto bS
	}
	if fh == 0 {
		goto bR
	}
	goto at
n:
	h2 = 0
	al = g
	am = h2
	an = bB
	ao = h2
	goto s
aX:
	hY = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < hY {
		goto aY
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = hZ
	if hZ != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aY:
	c0 = 0
	mQ = Fn7457(m)
	a = m.M
	if mQ == c0 {
		goto cM
	}
	c1 = 0
	c2 = c0
	c3 = I
	goto F
ar:
	m.Env.X_Py_Dealloc(m, fC)
	a = m.M
	aP = fD
	aQ = fE
	goto j
bL:
	l = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if l != 0 {
		goto cN
	}
	bB = 0
	goto n
ap:
	*(*int32)(unsafe.Add(a, uint32(cD))) = ft + 1
	aM = cD
	aN = fu
	goto aq
cO:
	bv = *(*int32)(unsafe.Add(a, uint32(g)+16))
	fr = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < fr {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = fr + 1
cP:
	cC = *(*int32)(unsafe.Add(a, uint32(g)+20))
	fs = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741824 <= fs {
		aM = cC
		aN = bv
		goto aq
	}
	cD = cC
	ft = fs
	fu = bv
	goto ap
ao:
	if aL < 3 {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	lg = m.G1
	lh = m.G39
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	lj = m.Env.PyErr_Format(m, li, lg+98481, b+32)
	a = m.M
	bB = 0
	goto n
bK:
	fo = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if fo == 2 {
		goto cO
	}
	aL = fo
	goto ao
cQ:
	cB = 0
	if aL < cB {
		bB = cB
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aL
	fp = m.G1
	if aL == 1 {
		goto cR
	}
	fq = 26280
cS:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fp + fq
	lk = m.G39
	ll = *(*int32)(unsafe.Add(a, uint32(lk)))
	lm = m.Env.PyErr_Format(m, ll, fp+49410, b+48)
	a = m.M
	bB = cB
	goto n
cR:
	fq = 99017
	goto cS
cN:
	fx = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fx {
		goto aZ
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fy
	if fy != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aZ:
	ln = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(ln)+112))
	I = m.T0[cE].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if I == 0 {
		hX = 0
		goto aX
	}
	aO = m.T0[cE].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if aO == 0 {
		hX = 1
		goto aX
	}
	fz = 0
	lo = m.T0[cE].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	lp = Fn7454(m, lo, 2)
	a = m.M
	if lp < fz {
		al = fz
		am = aO
		an = l
		ao = I
		goto s
	}
	fA = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fA {
		aP = aO
		aQ = I
		goto j
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fB
	if fB != 0 {
		aP = aO
		aQ = I
		goto j
	}
	fC = l
	fD = aO
	fE = I
	goto ar
bN:
	fH = m.Env.PyErr_Occurred(m)
	a = m.M
	if fH == 0 {
		goto a0
	}
	ls = m.G8
	lt = *(*int32)(unsafe.Add(a, uint32(ls)))
	lu = m.Env.PyErr_GivenExceptionMatches(m, fH, lt)
	a = m.M
	if lu != 0 {
		goto cT
	}
	c = l1
	d = 256
	goto a
a0:
	fI = Fn7274(m, cF)
	a = m.M
	if fI != 0 {
		z = fI
		goto as
	}
	c = l1
	d = 256
	goto a
cT:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a0
bO:
	ly = m.Env.PyObject_GetAttr(m, z, fJ)
	a = m.M
	A = ly
	goto bP
bQ:
	fL = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fL {
		goto a1
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fM
	if fM != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
a1:
	lz = *(*int32)(unsafe.Add(a, uint32(A)+4))
	lA = m.G32
	if lz == lA {
		goto cU
	}
	af = 0
	aS = A
	fR = -2147483646
	fS = b + 84
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = af
	lB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = lB
	lC = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = lC
	fT = 0
	bw = Fn7264(m, aS, fS, fR, fT)
	a = m.M
	if af == fT {
		goto P
	}
	fU = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < fU {
		goto P
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = fV
	if fV != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
P:
	fW = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < fW {
		goto a2
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = fX
	if fX != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
a2:
	if bw != 0 {
		goto cW
	}
	c = l1
	d = 256
	goto a
cU:
	cG = *(*int32)(unsafe.Add(a, uint32(A)+8))
	cH = *(*int32)(unsafe.Add(a, uint32(A)+12))
	fN = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < fN {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(cH))) = fN + 1
cX:
	fO = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < fO {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = fO + 1
cY:
	fP = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fP {
		goto a3
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fQ
	if fQ != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
a3:
	af = cH
	aS = cG
	fR = 3
	fS = b + 80
	goto cV
cW:
	fY = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < fY {
		goto a4
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = fZ
	if fZ != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
a4:
	ag = *(*int32)(unsafe.Add(a, uint32(e)+40))
	f0 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < f0 {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = f0 + 1
cZ:
	f1 = m.G1
	lD = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = lD
	lE = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ag
	J = m.Env.PyObject_VectorcallMethod(m, lE, b+80, int32(-2147483646), int32(0))
	a = m.M
	f2 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < f2 {
		goto a5
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = f3
	if f3 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
a5:
	if J == 0 {
		c = l1
		d = 257
		goto a
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < f4 {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = f4 + 1
c0:
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = J
	f5 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < f5 {
		goto a6
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = f6
	if f6 != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
a6:
	lF = m.G5
	if J == lF {
		goto c1
	}
	lG = m.G1
	lH = *(*int32)(unsafe.Add(a, uint32(lG)+uint32(_consts[91])))
	K = Fn7263(m, lH)
	a = m.M
	if K != 0 {
		goto c2
	}
	c = l1
	d = 258
	goto a
a7:
	cZ = 0
	a8 = l1
	a9 = cZ
	ba = hU
	bb = cZ
	bc = hV
	bd = cZ
	be = hW
	goto p
c1:
	ai = *(*int32)(unsafe.Add(a, uint32(e)+40))
	gE = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gE {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = gE + 1
c3:
	gF = m.G1
	lX = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = lX
	lY = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ai
	N = m.Env.PyObject_VectorcallMethod(m, lY, b+80, int32(-2147483646), int32(0))
	a = m.M
	gG = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gG {
		goto a8
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gH
	if gH != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
a8:
	if N != 0 {
		goto c4
	}
	c = l1
	d = 259
	goto a
c2:
	lI = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(lI)+uint32(_consts[93])))
	lJ = *(*int32)(unsafe.Add(a, uint32(K)+4))
	f8 = *(*int32)(unsafe.Add(a, uint32(lJ)+72))
	if f8 == 0 {
		goto c5
	}
	lK = m.T0[f8].(func(*base.Module, int32, int32) int32)(m, K, f7)
	a = m.M
	n = lK
c6:
	if n != 0 {
		goto c7
	}
	f9 = 0
	ca = l1
	cb = 258
	cc = f9
	cd = f9
	ce = K
	goto Y
c5:
	lL = m.Env.PyObject_GetAttr(m, K, f7)
	a = m.M
	n = lL
	goto c6
c7:
	ga = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ga {
		goto a9
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = gb
	if gb != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
a9:
	cI = *(*int32)(unsafe.Add(a, uint32(e)+32))
	gc = *(*int32)(unsafe.Add(a, uint32(cI)+4))
	lM = m.G23
	lN = m.G1
	gd = *(*int32)(unsafe.Add(a, uint32(lN)+uint32(_consts[94])))
	if gc == lM {
		goto c8
	}
	lO = m.G18
	if gc != lO {
		goto c9
	}
c8:
	lP = Fn7456(m, cI, gd)
	a = m.M
	L = lP
da:
	ge = 258
	if L != 0 {
		goto db
	}
	hU = ge
	hV = 0
	hW = n
	goto a7
c9:
	lQ = m.Env.PyObject_GetItem(m, cI, gd)
	a = m.M
	L = lQ
	goto da
db:
	bx = *(*int32)(unsafe.Add(a, uint32(e)+32))
	gf = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < gf {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = gf + 1
dc:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bx
	gg = m.G1
	lR = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = lR
	gh = 0
	lS = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[84])))
	ah = m.Env.PyObject_VectorcallMethod(m, lS, b+80, int32(-2147483646), gh)
	a = m.M
	Fn7241(m, bx)
	a = m.M
	if ah == 0 {
		gi = 0
		a8 = l1
		a9 = gi
		ba = ge
		bb = gh
		bc = gi
		bd = L
		be = n
		goto p
	}
	by = *(*int32)(unsafe.Add(a, uint32(e)+32))
	gj = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < gj {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = gj + 1
dd:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = by
	gk = m.G1
	lT = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = lT
	gl = 0
	lU = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[84])))
	aT = m.Env.PyObject_VectorcallMethod(m, lU, b+80, int32(-2147483646), gl)
	a = m.M
	Fn7241(m, by)
	a = m.M
	if aT == 0 {
		ar = ah
		b0 = 258
		b1 = gl
		b2 = L
		b3 = n
		goto h
	}
	lV = *(*int32)(unsafe.Add(a, uint32(n)+4))
	lW = m.G32
	if lV == lW {
		goto de
	}
	gr = b + 80 | 4
	gs = -2147483645
	cL = 0
	aU = n
df:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cL
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = L
	aV = Fn7264(m, aU, gr, gs, 0)
	a = m.M
	Fn7241(m, cL)
	a = m.M
	gt = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < gt {
		goto ba
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = gu
	if gu != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ba:
	gv = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gv {
		goto bb
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = gw
	if gw != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
bb:
	gx = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < gx {
		goto bc
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = gy
	if gy != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
bc:
	gz = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < gz {
		goto bd
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = gA
	if gA != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
bd:
	bz = 258
	if aV == 0 {
		c = l1
		d = bz
		goto a
	}
	gB = 0
	Fn7304(m, aV, gB, gB)
	a = m.M
	gC = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < gC {
		c = l1
		d = bz
		goto a
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = gD
	if gD != 0 {
		c = l1
		d = bz
		goto a
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
	c = l1
	d = bz
	goto a
de:
	cJ = *(*int32)(unsafe.Add(a, uint32(n)+8))
	cK = *(*int32)(unsafe.Add(a, uint32(n)+12))
	gm = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < gm {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(cK))) = gm + 1
dg:
	gn = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < gn {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(cJ))) = gn + 1
dh:
	gp = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < gp {
		goto be
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = gq
	if gq != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
be:
	gr = b + 80
	gs = 4
	cL = cK
	aU = cJ
	goto df
c4:
	gI = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < gI {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = gI + 1
di:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = N
	gJ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < gJ {
		goto bf
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = gK
	if gK != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
bf:
	lZ = m.G5
	if N == lZ {
		goto dj
	}
	aW = 260
	l3 = m.G1
	l4 = *(*int32)(unsafe.Add(a, uint32(l3)+uint32(_consts[97])))
	O = Fn7263(m, l4)
	a = m.M
	if O == 0 {
		c = l1
		d = aW
		goto a
	}
	l5 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	l6 = m.G32
	if l5 == l6 {
		goto dk
	}
	aX = O
	cO = 0
	gP = b + 84
	gQ = -2147483647
dl:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cO
	l7 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l7
	aY = Fn7264(m, aX, gP, gQ, 0)
	a = m.M
	Fn7241(m, cO)
	a = m.M
	gR = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < gR {
		goto bg
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = gS
	if gS != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
bg:
	if aY == 0 {
		c = l1
		d = aW
		goto a
	}
	gT = 0
	Fn7304(m, aY, gT, gT)
	a = m.M
	gU = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < gU {
		c = l1
		d = aW
		goto a
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = gV
	if gV != 0 {
		c = l1
		d = aW
		goto a
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	c = l1
	d = aW
	goto a
dj:
	aj = *(*int32)(unsafe.Add(a, uint32(e)+40))
	gW = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < gW {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = gW + 1
dm:
	gX = m.G1
	l8 = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l8
	l9 = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aj
	P = m.Env.PyObject_VectorcallMethod(m, l9, b+80, int32(-2147483646), int32(0))
	a = m.M
	gY = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < gY {
		goto bh
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = gZ
	if gZ != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
bh:
	if P != 0 {
		goto dn
	}
	c = l1
	d = 261
	goto a
dk:
	cM = *(*int32)(unsafe.Add(a, uint32(O)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(O)+12))
	gL = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < gL {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = gL + 1
do:
	gM = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < gM {
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = gM + 1
dp:
	gN = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gN {
		goto bi
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = gO
	if gO != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
bi:
	aX = cM
	cO = cN
	gP = b + 80
	gQ = 2
	goto dl
dn:
	g0 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < g0 {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = g0 + 1
dq:
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = P
	g1 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < g1 {
		goto bj
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = g2
	if g2 != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
bj:
	ma = m.G5
	if P == ma {
		goto dr
	}
	mb = m.G1
	mc = *(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[91])))
	Q = Fn7263(m, mc)
	a = m.M
	if Q != 0 {
		goto ds
	}
	c = l1
	d = 262
	goto a
dr:
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	mC = m.G33
	if a2 == mC {
		goto bk
	}
	mD = m.G34
	if a2 == mD {
		goto bk
	}
	mE = m.G5
	if a2 != mE {
		goto dt
	}
bk:
	mF = m.G33
	hD = base.B2i32(a2 == mF)
du:
	if hD == 0 {
		goto dv
	}
	mG = m.G1
	mH = *(*int32)(unsafe.Add(a, uint32(mG)+uint32(_consts[87])))
	R = Fn7263(m, mH)
	a = m.M
	if R != 0 {
		goto dw
	}
	c = l1
	d = 265
	goto a
ds:
	md = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[99])))
	me = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	g4 = *(*int32)(unsafe.Add(a, uint32(me)+72))
	if g4 == 0 {
		goto dx
	}
	mf = m.T0[g4].(func(*base.Module, int32, int32) int32)(m, Q, g3)
	a = m.M
	q = mf
dy:
	if q != 0 {
		goto dz
	}
	hU = 262
	hV = 0
	hW = Q
	goto a7
dx:
	mg = m.Env.PyObject_GetAttr(m, Q, g3)
	a = m.M
	q = mg
	goto dy
dz:
	g5 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < g5 {
		goto bl
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = g6
	if g6 != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
bl:
	cP = *(*int32)(unsafe.Add(a, uint32(e)+44))
	g7 = *(*int32)(unsafe.Add(a, uint32(cP)+4))
	mh = m.G23
	mi = m.G1
	g8 = *(*int32)(unsafe.Add(a, uint32(mi)+uint32(_consts[94])))
	if g7 == mh {
		goto dA
	}
	mj = m.G18
	if g7 != mj {
		goto dB
	}
dA:
	mk = Fn7456(m, cP, g8)
	a = m.M
	ak = mk
dC:
	if ak != 0 {
		goto dD
	}
	dg = q
	dh = 262
	goto q
dB:
	ml = m.Env.PyObject_GetItem(m, cP, g8)
	a = m.M
	ak = ml
	goto dC
dD:
	mm = *(*int32)(unsafe.Add(a, uint32(q)+4))
	mn = m.G32
	if mm == mn {
		goto dE
	}
	aZ = q
	cS = 0
	hd = b + 84
	he = -2147483646
dF:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cS
	mo = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = mo
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ak
	a0 = Fn7264(m, aZ, hd, he, 0)
	a = m.M
	Fn7241(m, cS)
	a = m.M
	hf = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < hf {
		goto bm
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = hg
	if hg != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
bm:
	hh = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < hh {
		goto bn
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = hi
	if hi != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
bn:
	if a0 != 0 {
		goto dG
	}
	c = l1
	d = 262
	goto a
dE:
	cQ = *(*int32)(unsafe.Add(a, uint32(q)+8))
	cR = *(*int32)(unsafe.Add(a, uint32(q)+12))
	g9 = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < g9 {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = g9 + 1
dH:
	ha = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < ha {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(cQ))) = ha + 1
dI:
	hb = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < hb {
		goto bo
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = hc
	if hc != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
bo:
	aZ = cQ
	cS = cR
	hd = b + 80
	he = 3
	goto dF
dG:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = a0
	mp = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[100])))
	mq = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	hk = *(*int32)(unsafe.Add(a, uint32(mq)+72))
	if hk == 0 {
		goto dJ
	}
	mr = m.T0[hk].(func(*base.Module, int32, int32) int32)(m, a0, hj)
	a = m.M
	j = mr
dK:
	if j != 0 {
		goto dL
	}
	c = l1
	d = 263
	goto a
dJ:
	ms = m.Env.PyObject_GetAttr(m, a0, hj)
	a = m.M
	j = ms
	goto dK
dL:
	hl = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < hl {
		goto dM
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = hl + 1
dM:
	cT = *(*int32)(unsafe.Add(a, uint32(e)+44))
	hm = *(*int32)(unsafe.Add(a, uint32(cT)+4))
	mt = m.G23
	mu = m.G1
	hn = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[96])))
	if hm == mt {
		goto dN
	}
	mv = m.G18
	if hm != mv {
		goto dO
	}
dN:
	mw = Fn7456(m, cT, hn)
	a = m.M
	V = mw
dP:
	ho = 263
	hp = 0
	if V != 0 {
		goto dQ
	}
	ar = j
	b0 = ho
	b1 = 0
	b2 = hp
	b3 = j
	goto h
dO:
	mx = m.Env.PyObject_GetItem(m, cT, hn)
	a = m.M
	V = mx
	goto dP
dQ:
	a1 = Fn7480(m, V)
	a = m.M
	if a1 == 0 {
		ar = j
		b0 = ho
		b1 = V
		b2 = hp
		b3 = j
		goto h
	}
	hq = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < hq {
		goto bp
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = hr
	if hr != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a1
	my = m.G1
	mz = *(*int32)(unsafe.Add(a, uint32(my)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = j
	bA = m.Env.PyObject_VectorcallMethod(m, mz, b+80, int32(-2147483646), int32(0))
	a = m.M
	hs = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < hs {
		goto bq
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ht
	if ht != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
bq:
	hu = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < hu {
		goto br
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = hv
	if hv != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
br:
	hw = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < hw {
		goto bs
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = hx
	if hx != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
bs:
	if bA == 0 {
		c = l1
		d = 263
		goto a
	}
	hy = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < hy {
		goto bt
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = hz
	if hz != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
bt:
	mA = *(*int32)(unsafe.Add(a, uint32(b)+124))
	cU = *(*int32)(unsafe.Add(a, uint32(e)+48))
	hA = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < hA {
		hB = cU
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(cU))) = hA + 1
	mB = *(*int32)(unsafe.Add(a, uint32(e)+48))
	hB = mB
dR:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = hB
	Fn7241(m, mA)
	a = m.M
	goto d
dt:
	hC = m.Env.PyObject_IsTrue(m, a2)
	a = m.M
	if 0 <= hC {
		hD = hC
		goto du
	}
	c = l1
	d = 265
	goto a
Q:
	mP = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cY
	Fn7241(m, mP)
	a = m.M
	goto d
dv:
	hR = m.G5
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	if 1073741823 < hS {
		cY = hR
		goto Q
	}
	hT = m.G5
	*(*int32)(unsafe.Add(a, uint32(hT))) = hS + 1
	cY = hT
	goto Q
dw:
	mI = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(mI)+uint32(_consts[102])))
	mJ = *(*int32)(unsafe.Add(a, uint32(R)+4))
	hF = *(*int32)(unsafe.Add(a, uint32(mJ)+72))
	if hF == 0 {
		goto dS
	}
	mK = m.T0[hF].(func(*base.Module, int32, int32) int32)(m, R, hE)
	a = m.M
	B = mK
dT:
	if B != 0 {
		goto dU
	}
	dg = R
	dh = 265
	goto q
dS:
	mL = m.Env.PyObject_GetAttr(m, R, hE)
	a = m.M
	B = mL
	goto dT
dU:
	hG = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < hG {
		goto bu
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = hH
	if hH != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
bu:
	mM = *(*int32)(unsafe.Add(a, uint32(B)+4))
	mN = m.G32
	if mM == mN {
		goto dV
	}
	hM = b + 84
	a3 = B
	hN = -2147483647
	cX = 0
dW:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cX
	mO = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = mO
	hO = Fn7264(m, a3, hM, hN, 0)
	a = m.M
	Fn7241(m, cX)
	a = m.M
	hP = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < hP {
		goto bv
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = hQ
	if hQ != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
bv:
	if hO != 0 {
		cY = hO
		goto Q
	}
	c = l1
	d = 265
	goto a
dV:
	cV = *(*int32)(unsafe.Add(a, uint32(B)+8))
	cW = *(*int32)(unsafe.Add(a, uint32(B)+12))
	hI = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < hI {
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = hI + 1
dX:
	hJ = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < hJ {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(cV))) = hJ + 1
dY:
	hK = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < hK {
		goto bw
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = hL
	if hL != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
bw:
	hM = b + 80
	a3 = cV
	hN = 2
	cX = cW
	goto dW
cM:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = hX
	h0 = m.G1
	if I != 0 {
		goto dZ
	}
	h1 = 26280
d0:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h0 + h1
	mR = m.G39
	mS = *(*int32)(unsafe.Add(a, uint32(mR)))
	mT = m.Env.PyErr_Format(m, mS, h0+49410, b+64)
	a = m.M
	c1 = 0
	c2 = c0
	c3 = I
	goto F
dZ:
	h1 = 99017
	goto d0
bD:
	c5 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ie = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < ie {
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(c5))) = ie + 1
d1:
	a4 = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if a4 != 0 {
		goto d2
	}
	c6 = 0
bx:
	D = c5
	E = c6
	c7 = C
	goto bE
d2:
	ig = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < ig {
		c6 = a4
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = ig + 1
	c6 = a4
	goto bx
aj:
	iR = *(*int32)(unsafe.Add(a, uint32(o)+92))
	bJ = *(*int32)(unsafe.Add(a, uint32(iR)))
	*(*int32)(unsafe.Add(a, uint32(iR))) = c7
	if bJ == 0 {
		goto R
	}
	iS = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < iS {
		goto R
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = iT
	if iT != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
R:
	if D == 0 {
		goto S
	}
	iU = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < iU {
		goto S
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = iV
	if iV != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
S:
	if E == 0 {
		goto T
	}
	iW = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < iW {
		goto T
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = iX
	if iX != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
T:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bK == 0 {
		goto U
	}
	iY = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < iY {
		goto U
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = iZ
	if iZ != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
U:
	i0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = i0
	bL = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bL == i0 {
		goto V
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < i1 {
		goto V
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = i2
	if i2 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
V:
	i3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = i3
	bM = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bM == i3 {
		goto W
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < i4 {
		goto W
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = i5
	if i5 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
W:
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a7
	as = o
	at = a7
	au = 256
	av = a7
	aw = a7
	ax = a7
	ay = iQ
	goto c
z:
	iQ = 0
	goto aj
bF:
	ik = m.Env.PyErr_Occurred(m)
	a = m.M
	if ik == 0 {
		goto d3
	}
	mX = m.G8
	mY = *(*int32)(unsafe.Add(a, uint32(mX)))
	mZ = m.Env.PyErr_GivenExceptionMatches(m, ik, mY)
	a = m.M
	if mZ == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d3:
	il = Fn7274(m, c8)
	a = m.M
	if il == 0 {
		goto z
	}
	F = il
	goto ai
bG:
	m3 = m.Env.PyObject_GetAttr(m, F, im)
	a = m.M
	G = m3
	goto bH
bI:
	c9 = *(*int32)(unsafe.Add(a, uint32(G)+8))
	da = *(*int32)(unsafe.Add(a, uint32(G)+12))
	iq = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < iq {
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(da))) = iq + 1
d4:
	ir = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < ir {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = ir + 1
d5:
	is = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < is {
		goto by
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = it
	if it != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
by:
	a6 = c9
	ap = da
	iu = 3
	iv = b + 80
	goto bJ
}
func Fn9529(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var eI, mF, b, gf, gg, eJ, eK, gh, eL, gi, eM, gj, mG, mH, gk, cb int32
	var gl, cc, mI, eN, mJ, cd, gm, eO, eP, gn, eQ, gp, ce, gq, a2, mK int32
	var gr, gs, mL, mM, mN, F, mO, gt, q, eR, gu, mP, mQ, eS, o, gv int32
	var gw, c, gx, gy, X, eT, gz, gA, gB, gC, gD, f, k, l, r, E int32
	var mR, Y, mS, gE, mT, a3, eU, gF, eV, gG, gH, gI, gJ, a4, gK, gL int32
	var eW, eX, eY, mU, mV, eZ, gM, mW, mX, mY, mZ, e0, gN, m0, m1, a5 int32
	var gO, cf, gP, cg, t, m2, e1, gQ, m3, e2, gR, m4, gS, e3, H, m5 int32
	var m6, m7, m8, m9, ch, gT, gU, na, a6, e4, gV, e5, gW, gX, gY, gZ int32
	var a7, g0, g1, e6, e7, e8, nb, nc, e9, g2, nd, ne, a8, g3, nf, ng int32
	var a9, g4, g5, g6, ci, w, g7, g8, g9, nh, ni, e, ha, hb, hc, hd int32
	var nj, nk, nl, nm, he, hf, hg, hh, hi, nn, no, d, hj, hk, hl, hm int32
	var hn, ho, hp, hq, np, nq, g, hr, hs, cj, ht, hu, hv, hw, hx, hy int32
	var nr, ns, h, hz, hA, ck, hB, hC, ba, p, hD, nt, hE, nu, nv, nw int32
	var nx, bb, fa, hF, hG, ny, hH, nz, nA, nB, nC, nD, hI, nE, hJ, nF int32
	var bc, hK, nG, hL, cl, cm, hM, hN, hO, cn, hP, hQ, hR, nH, nI, nJ int32
	var nK, nL, nM, nN, fb, x, co, hS, hT, cp, hU, nO, nP, cq, hV, hW int32
	var nQ, nR, Q, hX, hY, hZ, nS, fc, nT, bd, h0, h1, nU, nV, nW, h2 int32
	var I, nX, h3, nY, h4, nZ, n0, Z, be, h5, h6, h7, h8, h9, ia, ib int32
	var ic, id, ie, ig, n1, ih, ii, n2, n3, J, ij, ik, n4, cr, il, n5 int32
	var fd, n6, bf, im, in, n7, n8, n9, oa, R, ob, io, S, cs, ip, oc int32
	var fe, od, bg, iq, ir, oe, of, og, is, K, oh, oi, ff, fg, it, iu int32
	var iv, iw, bh, aF, ix, iy, fh, iz, iA, iB, iC, y, ct, iD, iE, cu int32
	var iF, oj, ok, iG, ol, cv, iH, om, on, fi, iI, iJ, iK, iL, iM, iN int32
	var iO, cw, z, aa, iP, iQ, cx, iR, oo, op, cy, iS, iT, iU, iV, iW int32
	var iX, iY, iZ, L, oq, i0, or, i1, os, ot, ab, ou, ac, i2, i3, i4 int32
	var i5, ov, fj, i6, i7, i8, i9, ow, fk, cz, ox, A, cA, ja, oy, jb int32
	var oz, oA, jc, cB, jd, oB, oC, oD, T, je, jf, fl, fm, jg, jh, ji int32
	var jj, jk, fn, jl, jm, jn, cC, jo, jp, jq, jr, js, jt, fo, ju, jv int32
	var jw, cD, jx, jy, cE, fp, fq, fr, fs, ft, fu, cF, bi, bj, bk, bl int32
	var bm, bn, bo, bp, bq, br, bs, bt, bu, fv, jz, jA, jB, jC, jD, jE int32
	var jF, jG, jH, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, jI, jJ, jK int32
	var fw, N, oE, jL, oF, fx, jM, jN, oG, oH, fy, oI, bv, ad, ae, af int32
	var fz, B, C, i, jO, oJ, n, jP, jQ, oK, oL, jR, jS, cQ, jT, oM int32
	var fA, cR, jU, oN, jV, fB, jW, jX, bw, oO, oP, oQ, oR, fC, jY, jZ int32
	var j0, oS, oT, oU, cS, j1, cT, j2, fD, j3, j4, fE, j5, j6, bx, by int32
	var bz, j7, j8, u, j9, ka, oV, oW, cU, bA, kb, oX, aG, oY, bB, oZ int32
	var o0, kc, kd, ke, kf, kg, kh, v, j, s, ki, kj, kk, kl, km, kn int32
	var aH, ko, kp, kq, kr, o1, ks, o2, fF, o3, o4, o5, kt, o6, aI, ku int32
	var kv, kw, kx, fG, o7, o8, ky, o9, pa, kz, kA, cV, kB, pb, kC, cW int32
	var kD, kE, bC, pc, pd, pe, pf, fH, kF, kG, kH, pg, ph, pi, cX, kI int32
	var cY, kJ, D, pj, fI, ag, bD, kK, pk, pl, kL, kM, O, P, kN, kO int32
	var kP, kQ, kR, pm, pn, cZ, kS, kT, kU, kV, kW, kX, kY, kZ, po, pp int32
	var pq, pr, c0, k0, k1, fJ, fK, fL, k2, ps, pt, fM, k3, k4, k5, k6 int32
	var k7, k8, k9, la, lb, lc, ld, le, lf, lg, lh, li, lj, lk, ll, lm int32
	var ln, lo, lp, lq, lr, ls, lt, pu, lu, lv, pv, pw, px, U, V, W int32
	var fN, lw, lx, ly, fO, fP, fQ, lz, lA, py, pz, pA, pB, pC, lB, lC int32
	var lD, lE, fR, fS, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc int32
	var lF, fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2, ah, dd, de, aJ, df int32
	var dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, lG, lH, dt int32
	var du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, f3 int32
	var aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ int32
	var a0, lI, lJ, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ int32
	var bR, bS, bT, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV int32
	var dW, dX, dY, lK, lL, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4 int32
	var b5, b6, b7, b8, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea int32
	var eb, ec, ed, lM, lN, ee, ef, eg, eh, ei, ai, ej, ek, el, em, en int32
	var eo, ep, aj, lO, lP, lQ, lR, lS, lT, lU, lV, lW, lX, lY, lZ, l4 int32
	var l5, l6, l7, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, l8 int32
	var f4, f5, f6, f7, f8, f9, ga, gb, gc, gd, ge, eq, er, es, et, eu int32
	var ev, ew, ex, ey, ez, eA, l9, ma, aw, ax, ay, G, az, aA, aB, aC int32
	var aD, aE, mb, mc, md, me, mf, mg, mh, mi, mj, mk, ml, mm, mn, mo int32
	var mp, mq, eB, mr, ms, eC, mt, mu, eD, mv, mw, mx, eE, pD, pE, pF int32
	var eF, my, mz, eG, mA, mB, eH, mC, mD, mE, b9, ca int32
	var pG, pH int64
	var a1 float64
	_, _, _, _, _, _, _, _, _, _ = mK, mN, nL, oR, oU, pf, pi, px, pC, pF
	eI = 0
	mF = m.G0
	b = mF - 208
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = eI
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = 0
	gf = m.G1
	pG = *(*int64)(unsafe.Add(a, uint32(gf)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = pG
	pH = *(*int64)(unsafe.Add(a, uint32(gf)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = pH
	gg = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == eI {
		goto ag
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if eJ < 0 {
		goto v
	}
	if eJ == 0 {
		goto ag
	}
	switch l2 {
	case 0:
		goto ah
	case 1:
		goto ai
	case 2:
		goto aj
	case 3:
		goto bC
	default:
	}
bD:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	a2 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = a2 + 51723
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a2 + 26280
	mK = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto bE
	}
	gr = a2 + 7019
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gr
	if l2 < 2 {
		goto bG
	}
	gs = 3
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gs
	mL = m.G26
	mM = *(*int32)(unsafe.Add(a, uint32(mL)))
	mN = m.Env.PyErr_Format(m, mM, a2+98397, b)
	a = m.M
i:
	eG = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if eG == 0 {
		goto w
	}
	mA = *(*int32)(unsafe.Add(a, uint32(eG)))
	if 1073741823 < mA {
		goto w
	}
	mB = mA + -1
	*(*int32)(unsafe.Add(a, uint32(eG))) = mB
	if mB != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, eG)
	a = m.M
w:
	eH = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if eH == 0 {
		goto x
	}
	mC = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < mC {
		goto x
	}
	mD = mC + -1
	*(*int32)(unsafe.Add(a, uint32(eH))) = mD
	if mD != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, eH)
	a = m.M
x:
	mE = m.G1
	Fn9379(m, mE+51699, 579, mE+2242)
	a = m.M
	b9 = b
	ca = 0
j:
	m.G0 = b9 + 208
	return ca
v:
	eF = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if eF == 0 {
		goto i
	}
	my = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741823 < my {
		goto i
	}
	mz = my + -1
	*(*int32)(unsafe.Add(a, uint32(eF))) = mz
	if mz != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, eF)
	a = m.M
	goto i
ak:
	*(*int32)(unsafe.Add(a, uint32(b+160))) = mx
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 2
	eE = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = eE + 51723
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eE + 7679
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = eE + 26280
	pD = m.G26
	pE = *(*int32)(unsafe.Add(a, uint32(pD)))
	pF = m.Env.PyErr_Format(m, pE, eE+98397, b+144)
	a = m.M
	goto v
f:
	mO = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(b)+180))
	q = *(*int32)(unsafe.Add(a, uint32(b)+176))
	eR = *(*int32)(unsafe.Add(a, uint32(mO)+uint32(_consts[105])))
	gu = *(*int32)(unsafe.Add(a, uint32(eR)))
	if 1073741823 < gu {
		eS = eR
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(eR))) = gu + 1
	mP = m.G1
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)+uint32(_consts[105])))
	eS = mQ
bI:
	o = 0
	gv = m.Env.PyObject_Size(m, gt)
	a = m.M
	if gv != -1 {
		goto bJ
	}
	gx = 581
	gy = 0
bK:
	X = 0
	ak = X
	al = X
	am = X
	an = b
	ao = X
	ap = gx
	aq = eS
	ar = o
	as = gy
	at = X
	au = X
	av = X
d:
	l8 = m.G1
	Fn9379(m, l8+51699, ap, l8+2242)
	a = m.M
	f4 = ak
	f5 = al
	f6 = am
	f7 = an
	f8 = ao
	f9 = aq
	ga = ar
	gb = as
	gc = at
	gd = au
	ge = av
bL:
	if f9 == 0 {
		aw = f4
		ax = f5
		ay = f6
		G = f7
		az = f8
		aA = ga
		aB = gb
		aC = gc
		aD = gd
		aE = ge
		goto y
	}
	eq = f4
	er = f5
	es = f6
	et = f7
	eu = f8
	ev = f9
	ew = ga
	ex = gb
	ey = gc
	ez = gd
	eA = ge
bM:
	l9 = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < l9 {
		aw = eq
		ax = er
		ay = es
		G = et
		az = eu
		aA = ew
		aB = ex
		aC = ey
		aD = ez
		aE = eA
		goto y
	}
	ma = l9 + -1
	*(*int32)(unsafe.Add(a, uint32(ev))) = ma
	if ma != 0 {
		aw = eq
		ax = er
		ay = es
		G = et
		az = eu
		aA = ew
		aB = ex
		aC = ey
		aD = ez
		aE = eA
		goto y
	}
	m.Env.X_Py_Dealloc(m, ev)
	a = m.M
	aw = eq
	ax = er
	ay = es
	G = et
	az = eu
	aA = ew
	aB = ex
	aC = ey
	aD = ez
	aE = eA
y:
	if aC == 0 {
		goto z
	}
	mb = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < mb {
		goto z
	}
	mc = mb + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = mc
	if mc != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
z:
	if aw == 0 {
		goto A
	}
	md = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < md {
		goto A
	}
	me = md + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = me
	if me != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
A:
	if ax == 0 {
		goto B
	}
	mf = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < mf {
		goto B
	}
	mg = mf + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = mg
	if mg != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
B:
	if ay == 0 {
		goto C
	}
	mh = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < mh {
		goto C
	}
	mi = mh + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = mi
	if mi != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
C:
	if aE == 0 {
		goto D
	}
	mj = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < mj {
		goto D
	}
	mk = mj + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = mk
	if mk != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
D:
	if az == 0 {
		goto E
	}
	ml = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < ml {
		goto E
	}
	mm = ml + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = mm
	if mm != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
E:
	if aD == 0 {
		goto F
	}
	mn = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < mn {
		goto F
	}
	mo = mn + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = mo
	if mo != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
F:
	if aB == 0 {
		goto G
	}
	mp = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < mp {
		goto G
	}
	mq = mp + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = mq
	if mq != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
G:
	eB = *(*int32)(unsafe.Add(a, uint32(G)+176))
	if eB == 0 {
		goto H
	}
	mr = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < mr {
		goto H
	}
	ms = mr + -1
	*(*int32)(unsafe.Add(a, uint32(eB))) = ms
	if ms != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, eB)
	a = m.M
H:
	eC = *(*int32)(unsafe.Add(a, uint32(G)+180))
	if eC == 0 {
		goto I
	}
	mt = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < mt {
		goto I
	}
	mu = mt + -1
	*(*int32)(unsafe.Add(a, uint32(eC))) = mu
	if mu != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, eC)
	a = m.M
I:
	eD = *(*int32)(unsafe.Add(a, uint32(G)+184))
	if eD == 0 {
		b9 = G
		ca = aA
		goto j
	}
	mv = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < mv {
		b9 = G
		ca = aA
		goto j
	}
	mw = mv + -1
	*(*int32)(unsafe.Add(a, uint32(eD))) = mw
	if mw != 0 {
		b9 = G
		ca = aA
		goto j
	}
	m.Env.X_Py_Dealloc(m, eD)
	a = m.M
	b9 = G
	ca = aA
	goto j
ag:
	switch l2 + -2 {
	case 0:
		eO = eI
		goto al
	case 1:
		goto bN
	default:
		goto bD
	}
ah:
	mG = m.G1
	mH = Fn9470(m, l3, l1+l2<<2, b+192, b+176, l2, eJ, mG+51723)
	a = m.M
	if mH < 0 {
		goto v
	}
	gk = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if gk != 0 {
		cc = gk
		goto bO
	}
	cb = *(*int32)(unsafe.Add(a, uint32(gg)+8))
	gl = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < gl {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = gl + 1
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cb
	cc = cb
bO:
	if 1 < uint32(l2) {
		F = cc
		goto f
	}
	mI = *(*int32)(unsafe.Add(a, uint32(b+176+l2<<2)))
	if mI == 0 {
		mx = l2
		goto ak
	}
	eN = l2 + 1
	if eN == 2 {
		F = cc
		goto f
	}
	mJ = *(*int32)(unsafe.Add(a, uint32(b+176+eN<<2)))
	if mJ == 0 {
		mx = eN
		goto ak
	}
	F = cc
	goto f
ai:
	eM = *(*int32)(unsafe.Add(a, uint32(l1)))
	gj = *(*int32)(unsafe.Add(a, uint32(eM)))
	if 1073741823 < gj {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(eM))) = gj + 1
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = eM
	goto ah
aj:
	eL = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	gi = *(*int32)(unsafe.Add(a, uint32(eL)))
	if 1073741823 < gi {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(eL))) = gi + 1
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = eL
	goto ai
bC:
	eK = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	gh = *(*int32)(unsafe.Add(a, uint32(eK)))
	if 1073741823 < gh {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(eK))) = gh + 1
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = eK
	goto aj
al:
	eP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	gn = *(*int32)(unsafe.Add(a, uint32(eP)))
	if 1073741823 < gn {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(eP))) = gn + 1
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	gp = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if 1073741823 < gp {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(eQ))) = gp + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = eQ
	if eO != 0 {
		F = eO
		goto f
	}
	ce = *(*int32)(unsafe.Add(a, uint32(gg)+8))
	gq = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < gq {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = gq + 1
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ce
	F = ce
	goto f
bN:
	cd = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	gm = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < gm {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = gm + 1
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cd
	eO = cd
	goto al
bE:
	gr = a2 + 7679
	goto bF
bG:
	gs = 2
	goto bH
bX:
	eT = 0
	gz = eT
	gA = eT
	gB = eS
	gC = eT
	gD = 1
bY:
	f = gB
	k = gz
	l = gA
	r = gC
	E = gD
b:
	mR = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(mR)+uint32(_consts[105])))
	mS = m.G5
	if Y == mS {
		goto am
	}
	if Y == f {
		goto J
	}
	gE = *(*int32)(unsafe.Add(a, uint32(f)+4))
	mT = m.G11
	if gE != mT {
		goto bZ
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	eU = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if a3 != eU {
		goto b0
	}
	a4 = int32(uint32(a3) >> 3)
b1:
	if a4 == 0 {
		goto J
	}
	if a4 == 1 {
		goto b2
	}
	gK = a4 << 2
	gL = 8
	eW = Y + gK + gL
	eX = a4
	eY = f + gK + gL
b3:
	mU = *(*int32)(unsafe.Add(a, uint32(eW)))
	mV = *(*int32)(unsafe.Add(a, uint32(eY)))
	eZ = mU - mV
	if uint32(eX) < 2 {
		a5 = eZ
		goto an
	}
	gM = -4
	if eZ == 0 {
		eW = eW + gM
		eX = eX + -1
		eY = eY + gM
		goto b3
	}
	a5 = eZ
an:
	if a5 == 0 {
		goto J
	}
	if a3&2 != 0 {
		goto b4
	}
	gO = a5
b5:
	cf = gO
K:
	gP = base.B2i32(cf < 1)
b6:
	if gP == 0 {
		goto ao
	}
J:
	cg = 0
	t = m.Env.PyLong_FromSsize_t(m, gv)
	a = m.M
	if t == cg {
		jI = cg
		goto ap
	}
	m2 = m.G5
	if t == m2 {
		goto aq
	}
	e1 = 0
	if f == t {
		w = e1
		goto a
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	m3 = m.G12
	if gQ != m3 {
		goto b7
	}
	a1 = *(*float64)(unsafe.Add(a, uint32(f)+8))
	e2 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if 15 < uint32(e2) {
		goto b8
	}
	gR = 1
	m4 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if base.F64_lt(a1, base.F64_convert_i32_s(m4*(gR-e2&3))) != 0 {
		w = gR
		goto a
	}
L:
	w = 0
a:
	g7 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < g7 {
		goto ar
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = g8
	if g8 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ar:
	if w == 0 {
		goto ao
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < g9 {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = g9 + 1
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = gt
	nh = m.G1
	ni = *(*int32)(unsafe.Add(a, uint32(nh)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = F
	e = m.Env.PyObject_VectorcallMethod(m, ni, b+192, int32(-2147483645), int32(0))
	a = m.M
	ha = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ha {
		goto as
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = hb
	if hb != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
as:
	if e != 0 {
		goto ca
	}
	jJ = 593
	jK = cg
cb:
	fw = 0
	ak = r
	al = l
	am = k
	an = b
	ao = fw
	ap = jJ
	aq = f
	ar = o
	as = jK
	at = c
	au = fw
	av = fw
	goto d
bJ:
	gw = 0
	c = m.Env.PyList_New(m, gw)
	a = m.M
	if c != 0 {
		goto bX
	}
	gx = 582
	gy = gw
	goto bK
at:
	ak = lT
	al = lX
	am = lU
	an = lV
	ao = lW
	ap = lY
	aq = lS
	ar = lZ
	as = l4
	at = l5
	au = l6
	av = l7
	goto d
k:
	if aj == 0 {
		goto M
	}
	lO = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < lO {
		goto M
	}
	lP = lO + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = lP
	if lP != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
M:
	if ai == 0 {
		goto N
	}
	lQ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < lQ {
		goto N
	}
	lR = lQ + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = lR
	if lR != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
N:
	lS = ee
	lT = ef
	lU = eg
	lV = eh
	lW = ep
	lX = ei
	lY = ej
	lZ = ek
	l4 = el
	l5 = em
	l6 = en
	l7 = eo
	goto at
au:
	lM = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < lM {
		ee = dZ
		ef = d0
		eg = d1
		eh = d2
		ei = d3
		ai = d4
		ej = d5
		ek = d6
		el = d7
		em = d8
		en = d9
		eo = ea
		ep = eb
		aj = ec
		goto k
	}
	lN = lM + -1
	*(*int32)(unsafe.Add(a, uint32(ed))) = lN
	if lN != 0 {
		ee = dZ
		ef = d0
		eg = d1
		eh = d2
		ei = d3
		ai = d4
		ej = d5
		ek = d6
		el = d7
		em = d8
		en = d9
		eo = ea
		ep = eb
		aj = ec
		goto k
	}
	m.Env.X_Py_Dealloc(m, ed)
	a = m.M
	ee = dZ
	ef = d0
	eg = d1
	eh = d2
	ei = d3
	ai = d4
	ej = d5
	ek = d6
	el = d7
	em = d8
	en = d9
	eo = ea
	ep = eb
	aj = ec
	goto k
l:
	if b8 == 0 {
		ee = bU
		ef = bV
		eg = bW
		eh = bX
		ei = bY
		ai = bZ
		ej = b0
		ek = b1
		el = b2
		em = b3
		en = b4
		eo = b5
		ep = b6
		aj = b7
		goto k
	}
	dZ = bU
	d0 = bV
	d1 = bW
	d2 = bX
	d3 = bY
	d4 = bZ
	d5 = b0
	d6 = b1
	d7 = b2
	d8 = b3
	d9 = b4
	ea = b5
	eb = b6
	ec = b7
	ed = b8
	goto au
av:
	lK = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < lK {
		bU = dJ
		bV = dK
		bW = dL
		bX = dM
		bY = dN
		bZ = dO
		b0 = dP
		b1 = dQ
		b2 = dR
		b3 = dS
		b4 = dT
		b5 = dU
		b6 = dW
		b7 = dX
		b8 = dY
		goto l
	}
	lL = lK + -1
	*(*int32)(unsafe.Add(a, uint32(dV))) = lL
	if lL != 0 {
		bU = dJ
		bV = dK
		bW = dL
		bX = dM
		bY = dN
		bZ = dO
		b0 = dP
		b1 = dQ
		b2 = dR
		b3 = dS
		b4 = dT
		b5 = dU
		b6 = dW
		b7 = dX
		b8 = dY
		goto l
	}
	m.Env.X_Py_Dealloc(m, dV)
	a = m.M
	bU = dJ
	bV = dK
	bW = dL
	bX = dM
	bY = dN
	bZ = dO
	b0 = dP
	b1 = dQ
	b2 = dR
	b3 = dS
	b4 = dT
	b5 = dU
	b6 = dW
	b7 = dX
	b8 = dY
	goto l
m:
	if bQ == 0 {
		bU = bE
		bV = bF
		bW = bG
		bX = bH
		bY = bI
		bZ = bJ
		b0 = bK
		b1 = bL
		b2 = bM
		b3 = bN
		b4 = bO
		b5 = bP
		b6 = bR
		b7 = bS
		b8 = bT
		goto l
	}
	dJ = bE
	dK = bF
	dL = bG
	dM = bH
	dN = bI
	dO = bJ
	dP = bK
	dQ = bL
	dR = bM
	dS = bN
	dT = bO
	dU = bP
	dV = bQ
	dW = bR
	dX = bS
	dY = bT
	goto av
n:
	lI = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < lI {
		bE = aK
		bF = aL
		bG = aM
		bH = aN
		bI = aO
		bJ = aQ
		bK = aR
		bL = aS
		bM = aT
		bN = aU
		bO = aV
		bP = aW
		bQ = aX
		bR = aY
		bS = aZ
		bT = a0
		goto m
	}
	lJ = lI + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = lJ
	if lJ != 0 {
		bE = aK
		bF = aL
		bG = aM
		bH = aN
		bI = aO
		bJ = aQ
		bK = aR
		bL = aS
		bM = aT
		bN = aU
		bO = aV
		bP = aW
		bQ = aX
		bR = aY
		bS = aZ
		bT = a0
		goto m
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	bE = aK
	bF = aL
	bG = aM
	bH = aN
	bI = aO
	bJ = aQ
	bK = aR
	bL = aS
	bM = aT
	bN = aU
	bO = aV
	bP = aW
	bQ = aX
	bR = aY
	bS = aZ
	bT = a0
	goto m
O:
	f3 = 0
	if dy == f3 {
		bE = dt
		bF = du
		bG = dv
		bH = dw
		bI = dx
		bJ = f3
		bK = dz
		bL = dA
		bM = dB
		bN = dC
		bO = dD
		bP = dE
		bQ = dF
		bR = dG
		bS = dH
		bT = dI
		goto m
	}
	aK = dt
	aL = du
	aM = dv
	aN = dw
	aO = dx
	aP = dy
	aQ = f3
	aR = dz
	aS = dA
	aT = dB
	aU = dC
	aV = dD
	aW = dE
	aX = dF
	aY = dG
	aZ = dH
	a0 = dI
	goto n
o:
	lG = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < lG {
		goto aw
	}
	lH = lG + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = lH
	if lH != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aw:
	dt = dd
	du = de
	dv = df
	dw = dg
	dx = dh
	dy = di
	dz = dk
	dA = dm
	dB = dn
	dC = do
	dD = dp
	dE = dq
	dF = dr
	dG = ds
	dH = dl
	dI = dj
	goto O
ax:
	ah = 0
	if fU == ah {
		dt = f
		du = fT
		dv = fV
		dw = b
		dx = fW
		dy = fX
		dz = fY
		dA = o
		dB = fZ
		dC = c
		dD = f0
		dE = f1
		dF = ah
		dG = f2
		dH = ah
		dI = ah
		goto O
	}
	dd = f
	de = fT
	aJ = fU
	df = fV
	dg = b
	dh = fW
	di = fX
	dj = ah
	dk = fY
	dl = ah
	dm = o
	dn = fZ
	do = c
	dp = f0
	dq = f1
	dr = ah
	ds = f2
	goto o
p:
	lF = 0
	dd = c1
	de = c2
	aJ = c3
	df = c4
	dg = b
	dh = c5
	di = c6
	dj = lF
	dk = c7
	dl = lF
	dm = o
	dn = c8
	do = c
	dp = c9
	dq = da
	dr = db
	ds = dc
	goto o
P:
	c1 = f
	c2 = N
	c3 = n
	c4 = ae
	c5 = af
	c6 = c
	c7 = fR
	c8 = B
	c9 = C
	da = i
	db = fS
	dc = ad
	goto p
ay:
	aK = f
	aL = N
	aM = ae
	aN = b
	aO = af
	aP = c
	aQ = lC
	aR = lD
	aS = o
	aT = B
	aU = c
	aV = C
	aW = i
	aX = lB
	aY = ad
	aZ = lE
	a0 = bA
	goto n
Q:
	lz = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < lz {
		goto az
	}
	lA = lz + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = lA
	if lA != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
az:
	py = Fn9490(m)
	a = m.M
	if py != 0 {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = fQ
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fO
	pz = m.G1
	pA = m.G39
	pB = *(*int32)(unsafe.Add(a, uint32(pA)))
	pC = m.Env.PyErr_Format(m, pB, pz+49410, b+112)
	a = m.M
cc:
	lB = fP
	lC = 0
	lD = 629
	lE = 0
	goto ay
aA:
	c1 = f
	c2 = N
	c3 = lw
	c4 = j
	c5 = s
	c6 = c
	c7 = lx
	c8 = B
	c9 = C
	da = i
	db = ly
	dc = v
	goto p
c:
	fN = 0
	aK = f
	aL = N
	aM = j
	aN = b
	aO = s
	aP = c
	aQ = fN
	aR = U
	aS = o
	aT = B
	aU = c
	aV = C
	aW = V
	aX = fN
	aY = v
	aZ = W
	a0 = fN
	goto n
aB:
	ls = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ls {
		goto aC
	}
	lt = ls + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = lt
	if lt != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aC:
	pu = Fn9490(m)
	a = m.M
	if pu != 0 {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = lr
	lu = m.G1
	if ag != 0 {
		goto ce
	}
	lv = 26280
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = lu + lv
	pv = m.G39
	pw = *(*int32)(unsafe.Add(a, uint32(pv)))
	px = m.Env.PyErr_Format(m, pw, lu+49410, b+64)
	a = m.M
cd:
	fT = N
	fU = ag
	fV = j
	fW = s
	fX = c
	fY = 635
	fZ = B
	f0 = C
	f1 = i
	f2 = v
	goto ax
aD:
	lq = 0
	dt = lf
	du = lg
	dv = lh
	dw = b
	dx = li
	dy = lj
	dz = lk
	dA = o
	dB = ll
	dC = c
	dD = lm
	dE = ln
	dF = lo
	dG = lp
	dH = lq
	dI = lq
	goto O
aE:
	oE = m.G5
	jL = *(*int32)(unsafe.Add(a, uint32(oE)))
	if 1073741823 < jL {
		goto cg
	}
	oF = m.G5
	*(*int32)(unsafe.Add(a, uint32(oF))) = jL + 1
cg:
	fx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fx {
		jN = fx
		goto ch
	}
	jM = fx + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = jM
	jN = jM
ch:
	oG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	oH = m.G5
	if 1 <= oG {
		goto ci
	}
	fy = 0
	fM = jN
	k3 = fy
	k4 = k
	k5 = l
	k6 = fy
	k7 = fy
	k8 = oH
cj:
	if 1073741823 < fM {
		goto aF
	}
	k9 = fM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = k9
	if k9 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aF:
	la = m.G5
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	if 1073741823 < lb {
		ld = la
		goto ck
	}
	lc = m.G5
	*(*int32)(unsafe.Add(a, uint32(lc))) = lb + 1
	ld = lc
ck:
	f4 = N
	f5 = k5
	f6 = k4
	f7 = b
	f8 = k3
	f9 = f
	ga = ld
	gb = k6
	gc = c
	gd = k7
	ge = k8
	goto bL
ao:
	N = r
	goto aE
ap:
	jJ = 591
	jK = jI
	goto cb
q:
	c1 = cG
	c2 = e
	c3 = cH
	c4 = cI
	c5 = cJ
	c6 = cK
	c7 = cL
	c8 = cM
	c9 = cN
	da = cO
	db = 0
	dc = cP
	goto p
aG:
	cG = jz
	cH = jA
	cI = jB
	cJ = jC
	cK = 0
	cL = jD
	cM = jE
	cN = jF
	cO = jG
	cP = jH
	goto q
g:
	fv = 0
	ak = e
	al = d
	am = g
	an = b
	ao = fv
	ap = bt
	aq = h
	ar = o
	as = bu
	at = c
	au = fv
	av = fv
	goto d
h:
	aK = h
	aL = e
	aM = bi
	aN = b
	aO = d
	aP = bj
	aQ = bk
	aR = bl
	aS = o
	aT = bm
	aU = c
	aV = bn
	aW = bo
	aX = bp
	aY = bq
	aZ = br
	a0 = bs
	goto n
R:
	cF = 0
	bi = g
	bj = fp
	bk = fq
	bl = fr
	bm = cF
	bn = cF
	bo = cF
	bp = fs
	bq = cF
	br = ft
	bs = fu
	goto h
cl:
	cE = 0
	fp = jx
	fq = cE
	fr = jy
	fs = cE
	ft = cE
	fu = cE
	goto R
aH:
	goto cl
cm:
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
	gz = g
	gA = d
	gB = h
	gC = e
	gD = 0
	goto bY
b2:
	m0 = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	m1 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a5 = m0 - m1
	goto an
aI:
	gN = 0
	if gN <= e0 {
		gP = e0
		goto b6
	}
	jI = gN
	goto ap
am:
	mY = m.Env.PyObject_RichCompare(m, Y, f, int32(1))
	a = m.M
	mZ = Fn9483(m, mY)
	a = m.M
	e0 = mZ
	goto aI
bZ:
	mW = m.G12
	if gE != mW {
		goto am
	}
	mX = Fn9530(m, Y, f)
	a = m.M
	e0 = mX
	goto aI
b0:
	gF = 3
	eV = a3 & gF
	gG = eU & gF
	if !(uint32(eV) <= uint32(gG)) {
		cf = -1
		goto K
	}
	if !(uint32(gG) <= uint32(eV)) {
		cf = 1
		goto K
	}
	gH = 3
	gI = int32(uint32(a3) >> (uint(gH) % 32))
	gJ = (gI - int32(uint32(eU)>>(uint(gH)%32))) * (1 - eV)
	if gJ != 0 {
		cf = gJ
		goto K
	}
	a4 = gI
	goto b1
b4:
	gO = 0 - a5
	goto b5
aJ:
	ci = 0
	fT = r
	fU = t
	fV = k
	fW = l
	fX = g6
	fY = 591
	fZ = ci
	f0 = ci
	f1 = ci
	f2 = ci
	goto ax
aK:
	w = int32(uint32(g5) >> 31)
	goto a
S:
	if a9 == 0 {
		w = e1
		goto a
	}
	if a6&2 != 0 {
		goto cn
	}
	g4 = a9
co:
	g5 = g4
	goto aK
cp:
	nf = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ng = *(*int32)(unsafe.Add(a, uint32(t)+12))
	a9 = nf - ng
	goto S
r:
	g3 = 0
	if a8 < g3 {
		g6 = g3
		goto aJ
	}
	w = a8
	goto a
aq:
	nd = m.Env.PyObject_RichCompare(m, f, t, int32(0))
	a = m.M
	ne = Fn9483(m, nd)
	a = m.M
	a8 = ne
	goto r
b7:
	na = m.G11
	if gQ != na {
		goto aq
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	e4 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if a6 != e4 {
		goto cq
	}
	a7 = int32(uint32(a6) >> 3)
cr:
	if a7 == 0 {
		w = e1
		goto a
	}
	if a7 == 1 {
		goto cp
	}
	g0 = a7 << 2
	g1 = 8
	e6 = a7
	e7 = f + g0 + g1
	e8 = t + g0 + g1
cs:
	nb = *(*int32)(unsafe.Add(a, uint32(e7)))
	nc = *(*int32)(unsafe.Add(a, uint32(e8)))
	e9 = nb - nc
	if uint32(e6) < 2 {
		a9 = e9
		goto S
	}
	g2 = -4
	if e9 == 0 {
		e6 = e6 + -1
		e7 = e7 + g2
		e8 = e8 + g2
		goto cs
	}
	a9 = e9
	goto S
b8:
	if uint64(base.I64_reinterpret_f64(a1)<<1) < 18437736874454810624 {
		goto ct
	}
	if base.F64_lt(a1, float64(0)) == 0 {
		goto L
	}
	w = 1
	goto a
ct:
	gS = e2 & 3
	if base.F64_ge(a1, float64(0)) == 0 {
		goto cu
	}
	if 1 < uint32(gS) {
		goto L
	}
	if base.F64_lt(a1, float64(1.073741824e+09)) != 0 {
		w = 1
		goto a
	}
cv:
	e3 = 0
	H = m.Env.PyObject_RichCompare(m, f, t, e3)
	a = m.M
	if H == e3 {
		g6 = e3
		goto aJ
	}
	m5 = m.G33
	if H == m5 {
		goto aL
	}
	m6 = m.G34
	if H == m6 {
		goto aL
	}
	m7 = m.G5
	if H != m7 {
		goto cw
	}
aL:
	m8 = m.G33
	ch = base.B2i32(H == m8)
cx:
	gT = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < gT {
		a8 = ch
		goto r
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = gU
	if gU != 0 {
		a8 = ch
		goto r
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	a8 = ch
	goto r
cu:
	if gS == 0 {
		w = 1
		goto a
	}
	if base.F64_gt(a1, float64(-1.073741824e+09)) != 0 {
		goto L
	}
	goto cv
cw:
	m9 = m.Env.PyObject_IsTrue(m, H)
	a = m.M
	ch = m9
	goto cx
cq:
	gV = 3
	e5 = a6 & gV
	gW = e4 & gV
	if !(uint32(e5) <= uint32(gW)) {
		w = 1
		goto a
	}
	if !(uint32(gW) <= uint32(e5)) {
		w = 0
		goto a
	}
	gX = 3
	gY = int32(uint32(a6) >> (uint(gX) % 32))
	gZ = (gY - int32(uint32(e4)>>(uint(gX)%32))) * (1 - e5)
	if gZ != 0 {
		g5 = gZ
		goto aK
	}
	a7 = gY
	goto cr
cn:
	g4 = 0 - a9
	goto co
ca:
	if r == 0 {
		goto T
	}
	hc = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < hc {
		goto T
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = hd
	if hd != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
T:
	nj = m.G33
	if e == nj {
		goto aM
	}
	nk = m.G34
	if e == nk {
		goto aM
	}
	nl = m.G5
	if e != nl {
		goto cy
	}
aM:
	nm = m.G33
	hg = base.B2i32(e == nm)
cz:
	if hg == 0 {
		N = e
		goto aE
	}
	hh = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < hh {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = hh + 1
cA:
	hi = m.G1
	nn = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = nn
	no = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = e
	d = m.Env.PyObject_VectorcallMethod(m, no, b+192, int32(-2147483646), int32(0))
	a = m.M
	hj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < hj {
		goto aN
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = hk
	if hk != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aN:
	if d != 0 {
		goto cB
	}
	hl = 598
	hm = cg
	hn = 0
cC:
	ho = 0
	lS = f
	lT = e
	lU = k
	lV = b
	lW = ho
	lX = l
	lY = hl
	lZ = o
	l4 = hm
	l5 = c
	l6 = hn
	l7 = ho
	goto at
cB:
	hp = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < hp {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = hp + 1
cD:
	hq = m.G1
	np = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = np
	nq = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = e
	g = m.Env.PyObject_VectorcallMethod(m, nq, b+192, int32(-2147483646), int32(0))
	a = m.M
	hr = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < hr {
		goto aO
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = hs
	if hs != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aO:
	if g != 0 {
		goto cE
	}
	cj = 0
	jz = f
	jA = d
	jB = k
	jC = l
	jD = 598
	jE = cj
	jF = cj
	jG = cj
	jH = cj
	goto aG
cy:
	he = 0
	hf = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if he <= hf {
		hg = hf
		goto cz
	}
	hl = 594
	hm = 0
	hn = he
	goto cC
cE:
	if l == 0 {
		goto U
	}
	ht = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ht {
		goto U
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = hu
	if hu != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
U:
	if k == 0 {
		goto V
	}
	hv = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < hv {
		goto V
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = hw
	if hw != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
V:
	hx = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < hx {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = hx + 1
cF:
	hy = m.G1
	nr = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = nr
	ns = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = e
	h = m.Env.PyObject_VectorcallMethod(m, ns, b+192, int32(-2147483646), int32(0))
	a = m.M
	hz = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < hz {
		goto aP
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = hA
	if hA != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aP:
	if h == 0 {
		ck = 0
		ak = e
		al = d
		am = g
		an = b
		ao = ck
		ap = 599
		aq = f
		ar = o
		as = ck
		at = c
		au = ck
		av = ck
		goto d
	}
	hB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < hB {
		goto aQ
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = hC
	if hC != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aQ:
	ba = 0
	p = Fn9476(m, d, ba, ba)
	a = m.M
	if p == 0 {
		bt = 601
		bu = ba
		goto g
	}
	hD = 1
	nt = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[111])))
	if p == hE {
		cm = hD
		goto W
	}
	nu = m.G5
	if p == nu {
		goto aR
	}
	nv = *(*int32)(unsafe.Add(a, uint32(p)+4))
	nw = m.G15
	if nv != nw {
		goto cG
	}
	nx = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if nx != 1 {
		goto aR
	}
	bb = *(*int32)(unsafe.Add(a, uint32(p)+16))
	fa = bb & 32
	hF = int32(uint32(bb)>>2) & 7
	if hF == 1 {
		goto cH
	}
	if hF != 2 {
		goto cI
	}
	if fa == 0 {
		goto cJ
	}
	if bb&64 != 0 {
		goto cK
	}
	hG = 28
cL:
	ny = int32(*(*uint16)(unsafe.Add(a, uint32(p+hG))))
	bc = ny
s:
	if bc == 36 {
		cm = hD
		goto W
	}
aR:
	cm = 0
W:
	hM = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < hM {
		goto aS
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = hN
	if hN != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aS:
	if cm == 0 {
		goto cM
	}
	hO = 1
	if E&hO != 0 {
		f = h
		k = g
		l = d
		r = e
		E = hO
		goto b
	}
	cn = m.Env.PyLong_FromLong(m, int32(1))
	a = m.M
	if cn != 0 {
		goto cN
	}
	bt = 607
	bu = ba
	goto g
cG:
	hK = 0
	nG = m.Env.PyObject_RichCompare(m, p, hE, int32(2))
	a = m.M
	hL = Fn9483(m, nG)
	a = m.M
	if hK <= hL {
		cm = hL
		goto W
	}
	cl = 0
	lf = h
	lg = e
	lh = g
	li = d
	lj = p
	lk = 601
	ll = cl
	lm = cl
	ln = hK
	lo = cl
	lp = cl
	goto aD
cI:
	if fa == 0 {
		goto cO
	}
	if bb&64 != 0 {
		goto cP
	}
	hI = 28
cQ:
	hJ = p + hI
cR:
	nF = *(*int32)(unsafe.Add(a, uint32(hJ)))
	bc = nF
	goto s
cJ:
	nC = *(*int32)(unsafe.Add(a, uint32(p)+28))
	nD = int32(*(*uint16)(unsafe.Add(a, uint32(nC))))
	bc = nD
	goto s
cH:
	if fa == 0 {
		goto cS
	}
	if bb&64 != 0 {
		goto cT
	}
	hH = 28
cU:
	nz = int32(*(*uint8)(unsafe.Add(a, uint32(p+hH))))
	bc = nz
	goto s
cK:
	hG = 20
	goto cL
cS:
	nA = *(*int32)(unsafe.Add(a, uint32(p)+28))
	nB = int32(*(*uint8)(unsafe.Add(a, uint32(nA))))
	bc = nB
	goto s
cT:
	hH = 20
	goto cU
cO:
	nE = *(*int32)(unsafe.Add(a, uint32(p)+28))
	hJ = nE
	goto cR
cP:
	hI = 20
	goto cQ
t:
	goto cm
aT:
	ju = 0
	jv = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < jv {
		f = h
		k = g
		l = d
		r = e
		E = ju
		goto b
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = jw
	if jw != 0 {
		f = h
		k = g
		l = d
		r = e
		E = ju
		goto b
	}
	cD = x
	goto t
aU:
	fo = 0
	dJ = h
	dK = e
	dL = g
	dM = b
	dN = d
	dO = fo
	dP = jo
	dQ = o
	dR = jp
	dS = c
	dT = jq
	dU = jr
	dV = js
	dW = jt
	dX = fo
	dY = fo
	goto av
cM:
	hV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hV {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = hV + 1
cV:
	hW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = hW
	nQ = m.G1
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = d
	Q = m.Env.PyObject_VectorcallMethod(m, nR, b+192, int32(-2147483647), hW)
	a = m.M
	hX = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hX {
		goto aV
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = hY
	if hY != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aV:
	if Q != 0 {
		goto cW
	}
	bt = 608
	bu = ba
	goto g
cN:
	hP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)+56))
	if hQ == 0 {
		goto cX
	}
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)+4))
	if hR != 0 {
		goto cY
	}
cX:
	nH = *(*int32)(unsafe.Add(a, uint32(hP)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = nH
	nI = m.G1
	nJ = m.G26
	nK = *(*int32)(unsafe.Add(a, uint32(nJ)))
	nL = m.Env.PyErr_Format(m, nK, nI+62991, b+128)
	a = m.M
cZ:
	jx = cn
	jy = 607
	goto aH
c0:
	x = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if x != 0 {
		goto c1
	}
	co = 0
	cG = h
	cH = fb
	cI = g
	cJ = d
	cK = cn
	cL = 607
	cM = co
	cN = co
	cO = co
	cP = co
	goto q
cY:
	nM = m.G1
	nN = *(*int32)(unsafe.Add(a, uint32(nM)+uint32(_consts[113])))
	fb = m.T0[hR].(func(*base.Module, int32, int32) int32)(m, d, nN)
	a = m.M
	if fb != 0 {
		goto c0
	}
	goto cZ
c1:
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = fb
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = cn
	hS = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < hS {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = hS + 1
c2:
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = g
	hT = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cp = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if hT <= cp {
		goto aW
	}
	if cp <= hT>>1 {
		goto aW
	}
	hU = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < hU {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = hU + 1
c3:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cp + 1
	nO = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(nO+cp<<2))) = x
	goto aT
aW:
	nP = m.Env.PyList_Append(m, c, x)
	a = m.M
	if nP != -1 {
		goto aT
	}
	cq = 0
	jo = 607
	jp = cq
	jq = cq
	jr = cq
	js = x
	jt = cq
	goto aU
cW:
	hZ = m.G1
	nS = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[114])))
	fc = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[115])))
	nT = *(*int32)(unsafe.Add(a, uint32(fc)+12))
	bd = m.Env.X_PyDict_GetItem_KnownHash(m, nS, fc, nT)
	a = m.M
	if bd == 0 {
		goto c4
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < h0 {
		I = bd
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = h0 + 1
	I = bd
aX:
	nX = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(nX)+uint32(_consts[116])))
	nY = *(*int32)(unsafe.Add(a, uint32(I)+4))
	h4 = *(*int32)(unsafe.Add(a, uint32(nY)+72))
	if h4 == 0 {
		goto c5
	}
	nZ = m.T0[h4].(func(*base.Module, int32, int32) int32)(m, I, h3)
	a = m.M
	Z = nZ
c6:
	if Z != 0 {
		goto c7
	}
	be = 0
	c1 = h
	c2 = e
	c3 = I
	c4 = g
	c5 = d
	c6 = be
	c7 = 608
	c8 = be
	c9 = be
	da = be
	db = Q
	dc = be
	goto p
aY:
	cC = 0
	jo = 608
	jp = cC
	jq = cC
	jr = cC
	js = Q
	jt = cC
	goto aU
c4:
	h1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h1 == 0 {
		goto c8
	}
	nU = m.G8
	nV = *(*int32)(unsafe.Add(a, uint32(nU)))
	nW = m.Env.PyErr_GivenExceptionMatches(m, h1, nV)
	a = m.M
	if nW == 0 {
		goto aY
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c8:
	h2 = Fn9372(m, fc)
	a = m.M
	if h2 == 0 {
		goto aY
	}
	I = h2
	goto aX
c5:
	n0 = m.Env.PyObject_GetAttr(m, I, h3)
	a = m.M
	Z = n0
	goto c6
c7:
	h5 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < h5 {
		goto aZ
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = h6
	if h6 != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aZ:
	h7 = 0
	h8 = m.Env.PySequence_Contains(m, Z, Q)
	a = m.M
	if !(h7 <= h8) {
		h9 = 0
		fp = Z
		fq = h9
		fr = 608
		fs = Q
		ft = h7
		fu = h9
		goto R
	}
	ia = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ia {
		goto a0
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ib
	if ib != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
a0:
	ic = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ic {
		goto a1
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = id
	if id != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
a1:
	if h8 != 1 {
		goto c9
	}
	if E&1 == 0 {
		goto da
	}
	ie = m.G5
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	if ig < 1073741824 {
		fm = ig
		goto X
	}
	jh = ie
db:
	ji = g
	jj = jh
	jk = 0
dc:
	fn = 0
	eq = e
	er = d
	es = ji
	et = b
	eu = fn
	ev = h
	ew = jj
	ex = fn
	ey = c
	ez = fn
	eA = jk
	goto bM
a2:
	jl = 0
	jm = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < jm {
		f = h
		k = g
		l = d
		r = e
		E = jl
		goto b
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = jn
	if jn != 0 {
		f = h
		k = g
		l = d
		r = e
		E = jl
		goto b
	}
	cD = A
	goto t
X:
	jg = m.G5
	*(*int32)(unsafe.Add(a, uint32(jg))) = fm + 1
	jh = jg
	goto db
a3:
	ji = fl
	jj = fl
	jk = 0
	goto dc
Y:
	oq = m.G1
	i0 = *(*int32)(unsafe.Add(a, uint32(oq)+uint32(_consts[117])))
	or = *(*int32)(unsafe.Add(a, uint32(L)+4))
	i1 = *(*int32)(unsafe.Add(a, uint32(or)+72))
	if i1 == 0 {
		goto dd
	}
	os = m.T0[i1].(func(*base.Module, int32, int32) int32)(m, L, i0)
	a = m.M
	ab = os
de:
	ou = m.G5
	if ab != 0 {
		goto df
	}
	ac = 0
	bi = ou
	bj = J
	bk = ac
	bl = 613
	bm = ac
	bn = ac
	bo = ac
	bp = L
	bq = ac
	br = ac
	bs = ac
	goto h
Z:
	jx = cs
	jy = 619
	goto aH
a4:
	iX = 0
	iY = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < iY {
		f = h
		k = g
		l = d
		r = e
		E = iX
		goto b
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = iZ
	if iZ != 0 {
		f = h
		k = g
		l = d
		r = e
		E = iX
		goto b
	}
	cD = y
	goto t
a5:
	iU = 0
	iV = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < iV {
		f = h
		k = g
		l = d
		r = e
		E = iU
		goto b
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = iW
	if iW != 0 {
		f = h
		k = g
		l = d
		r = e
		E = iU
		goto b
	}
	cD = z
	goto t
dg:
	iS = m.G5
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	if 1073741824 <= iT {
		fl = iS
		goto a3
	}
	fm = iT
	goto X
dh:
	z = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if z != 0 {
		goto di
	}
	aa = 0
	dd = h
	de = e
	aJ = fi
	df = g
	dg = b
	dh = d
	di = aa
	dj = cv
	dk = 621
	dl = aa
	dm = o
	dn = aa
	do = c
	dp = aa
	dq = aa
	dr = aa
	ds = aa
	goto o
a6:
	cw = 0
	dZ = h
	d0 = e
	d1 = g
	d2 = b
	d3 = d
	d4 = iL
	d5 = iM
	d6 = o
	d7 = cw
	d8 = c
	d9 = cw
	ea = cw
	eb = cw
	ec = iN
	ed = iO
	goto au
c9:
	ol = m.G5
	if g == ol {
		goto dg
	}
	cv = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	if cv != 0 {
		goto dj
	}
	bt = 621
	bu = 0
	goto g
da:
	n1 = m.G5
	if g != n1 {
		goto dk
	}
	ih = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ih {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ih + 1
dl:
	ii = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ii
	n2 = m.G1
	n3 = *(*int32)(unsafe.Add(a, uint32(n2)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = d
	J = m.Env.PyObject_VectorcallMethod(m, n3, b+192, int32(-2147483647), ii)
	a = m.M
	ij = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ij {
		goto a7
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ik
	if ik != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a7:
	n4 = m.G5
	if J != 0 {
		goto dm
	}
	cr = 0
	ak = e
	al = d
	am = n4
	an = b
	ao = cr
	ap = 613
	aq = h
	ar = o
	as = cr
	at = c
	au = cr
	av = cr
	goto d
dk:
	cs = m.Env.PyLong_FromLong(m, int32(1))
	a = m.M
	if cs != 0 {
		goto dn
	}
	bt = 619
	bu = 0
	goto g
dm:
	il = m.G1
	n5 = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[114])))
	fd = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[115])))
	n6 = *(*int32)(unsafe.Add(a, uint32(fd)+12))
	bf = m.Env.X_PyDict_GetItem_KnownHash(m, n5, fd, n6)
	a = m.M
	if bf == 0 {
		goto do
	}
	im = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < im {
		L = bf
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = im + 1
	L = bf
	goto Y
do:
	in = m.Env.PyErr_Occurred(m)
	a = m.M
	if in == 0 {
		goto a8
	}
	n7 = m.G8
	n8 = *(*int32)(unsafe.Add(a, uint32(n7)))
	n9 = m.G5
	oa = m.Env.PyErr_GivenExceptionMatches(m, in, n8)
	a = m.M
	if oa != 0 {
		goto dp
	}
	R = 0
	bi = n9
	bj = J
	bk = R
	bl = 613
	bm = R
	bn = R
	bo = R
	bp = R
	bq = R
	br = R
	bs = R
	goto h
a8:
	ob = m.G5
	io = Fn9372(m, fd)
	a = m.M
	if io != 0 {
		L = io
		goto Y
	}
	S = 0
	bi = ob
	bj = J
	bk = S
	bl = 613
	bm = S
	bn = S
	bo = S
	bp = S
	bq = S
	br = S
	bs = S
	goto h
dp:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a8
dn:
	ip = m.G1
	oc = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[114])))
	fe = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[118])))
	od = *(*int32)(unsafe.Add(a, uint32(fe)+12))
	bg = m.Env.X_PyDict_GetItem_KnownHash(m, oc, fe, od)
	a = m.M
	if bg == 0 {
		goto dq
	}
	iq = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < iq {
		K = bg
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = iq + 1
	K = bg
a9:
	oh = *(*int32)(unsafe.Add(a, uint32(K)+4))
	oi = m.G32
	if oh == oi {
		goto dr
	}
	bh = K
	aF = 0
	ix = -2147483647
	iy = b + 196
ds:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aF
	fh = Fn9371(m, bh, iy, ix)
	a = m.M
	if aF == 0 {
		goto aa
	}
	iz = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < iz {
		goto aa
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = iA
	if iA != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aa:
	iB = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < iB {
		goto ba
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = iC
	if iC != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
ba:
	if fh == 0 {
		goto Z
	}
	y = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if y != 0 {
		goto dt
	}
	ct = 0
	cG = h
	cH = fh
	cI = g
	cJ = d
	cK = cs
	cL = 619
	cM = ct
	cN = ct
	cO = ct
	cP = ct
	goto q
dq:
	ir = m.Env.PyErr_Occurred(m)
	a = m.M
	if ir == 0 {
		goto du
	}
	oe = m.G8
	of = *(*int32)(unsafe.Add(a, uint32(oe)))
	og = m.Env.PyErr_GivenExceptionMatches(m, ir, of)
	a = m.M
	if og == 0 {
		goto Z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
du:
	is = Fn9372(m, fe)
	a = m.M
	if is == 0 {
		goto Z
	}
	K = is
	goto a9
dr:
	ff = *(*int32)(unsafe.Add(a, uint32(K)+8))
	fg = *(*int32)(unsafe.Add(a, uint32(K)+12))
	it = *(*int32)(unsafe.Add(a, uint32(fg)))
	if 1073741823 < it {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(fg))) = it + 1
dv:
	iu = *(*int32)(unsafe.Add(a, uint32(ff)))
	if 1073741823 < iu {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(ff))) = iu + 1
dw:
	iv = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < iv {
		goto bb
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = iw
	if iw != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
bb:
	bh = ff
	aF = fg
	ix = 2
	iy = b + 192
	goto ds
dt:
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = cs
	iD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < iD {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = iD + 1
dx:
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = fh
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = d
	iE = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cu = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if iE <= cu {
		goto bc
	}
	if cu <= iE>>1 {
		goto bc
	}
	iF = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < iF {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = iF + 1
dy:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cu + 1
	oj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(oj+cu<<2))) = y
	goto a4
bc:
	ok = m.Env.PyList_Append(m, c, y)
	a = m.M
	if ok != -1 {
		goto a4
	}
	iG = 0
	iL = iG
	iM = 619
	iN = iG
	iO = y
	goto a6
dj:
	iH = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < iH {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = iH + 1
dz:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = g
	om = m.G1
	on = *(*int32)(unsafe.Add(a, uint32(om)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = q
	fi = m.Env.PyObject_VectorcallMethod(m, on, b+192, int32(-2147483646), int32(0))
	a = m.M
	iI = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < iI {
		goto bd
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = iJ
	if iJ != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
bd:
	if fi != 0 {
		goto dh
	}
	iK = 0
	iL = iK
	iM = 621
	iN = iK
	iO = cv
	goto a6
di:
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = cv
	iP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < iP {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = iP + 1
dA:
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = fi
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = d
	iQ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cx = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if iQ <= cx {
		goto be
	}
	if cx <= iQ>>1 {
		goto be
	}
	iR = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < iR {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = iR + 1
dB:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cx + 1
	oo = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(oo+cx<<2))) = z
	goto a5
be:
	op = m.Env.PyList_Append(m, c, z)
	a = m.M
	if op != -1 {
		goto a5
	}
	cy = 0
	fp = z
	fq = cy
	fr = 621
	fs = cy
	ft = cy
	fu = cy
	goto R
dd:
	ot = m.Env.PyObject_GetAttr(m, L, i0)
	a = m.M
	ab = ot
	goto de
df:
	i2 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < i2 {
		goto bf
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = i3
	if i3 != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
bf:
	i4 = 0
	i5 = m.Env.PySequence_Contains(m, ab, J)
	a = m.M
	ov = m.G5
	if !(i4 <= i5) {
		fj = 0
		cG = h
		cH = ab
		cI = ov
		cJ = d
		cK = J
		cL = 613
		cM = fj
		cN = fj
		cO = i4
		cP = fj
		goto q
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < i6 {
		goto bg
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = i7
	if i7 != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bg:
	i8 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < i8 {
		goto bh
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = i9
	if i9 != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
bh:
	if i5 != 1 {
		goto dC
	}
	ow = m.G5
	fk = m.Env.PyLong_FromLong(m, int32(1))
	a = m.M
	if fk != 0 {
		goto dD
	}
	cz = 0
	ak = e
	al = d
	am = ow
	an = b
	ao = cz
	ap = 614
	aq = h
	ar = o
	as = cz
	at = c
	au = cz
	av = cz
	goto d
dC:
	je = m.G5
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	if jf < 1073741824 {
		fm = jf
		goto X
	}
	fl = je
	goto a3
dD:
	ox = m.G5
	A = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if A == 0 {
		cA = 0
		jz = h
		jA = fk
		jB = ox
		jC = d
		jD = 614
		jE = cA
		jF = cA
		jG = cA
		jH = cA
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = fk
	ja = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ja {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ja + 1
dE:
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = d
	oy = m.G33
	jb = *(*int32)(unsafe.Add(a, uint32(oy)))
	if 1073741823 < jb {
		goto dF
	}
	oz = m.G33
	*(*int32)(unsafe.Add(a, uint32(oz))) = jb + 1
dF:
	oA = m.G33
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = oA
	jc = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if jc <= cB {
		goto bi
	}
	if cB <= jc>>1 {
		goto bi
	}
	jd = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < jd {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = jd + 1
dG:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cB + 1
	oB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(oB+cB<<2))) = A
	goto a2
bi:
	oC = m.Env.PyList_Append(m, c, A)
	a = m.M
	oD = m.G5
	if oC != -1 {
		goto a2
	}
	T = 0
	bi = oD
	bj = A
	bk = T
	bl = 614
	bm = T
	bn = T
	bo = T
	bp = T
	bq = T
	br = T
	bs = T
	goto h
bj:
	lf = f
	lg = N
	lh = j
	li = s
	lj = c
	lk = le
	ll = P
	lm = O
	ln = i
	lo = 0
	lp = v
	goto aD
ci:
	oI = m.G5
	bv = 0
	ad = bv
	ae = k
	af = l
	fz = bv
	B = bv
	C = bv
	i = oI
	jO = bv
dH:
	oJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	n = *(*int32)(unsafe.Add(a, uint32(oJ+fz)))
	jP = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < jP {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = jP + 1
dI:
	jQ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	oK = m.G16
	if jQ == oK {
		goto dJ
	}
	oL = m.G22
	if jQ != oL {
		goto dK
	}
	jR = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if jR != 3 {
		bw = jR
		goto bk
	}
	jS = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cQ = *(*int32)(unsafe.Add(a, uint32(jS)))
	jT = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < jT {
		fA = jS
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(cQ))) = jT + 1
	oM = *(*int32)(unsafe.Add(a, uint32(n)+12))
	fA = oM
dL:
	cR = *(*int32)(unsafe.Add(a, uint32(fA)+4))
	jU = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < jU {
		jV = fA
		goto dM
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = jU + 1
	oN = *(*int32)(unsafe.Add(a, uint32(n)+12))
	jV = oN
dM:
	fB = *(*int32)(unsafe.Add(a, uint32(jV)+8))
	jW = *(*int32)(unsafe.Add(a, uint32(fB)))
	if jW <= 1073741823 {
		j4 = cQ
		fE = fB
		j5 = cR
		j6 = jW
		goto bl
	}
	bx = cQ
	by = fB
	bz = cR
bm:
	j7 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < j7 {
		v = bx
		j = by
		s = bz
		goto u
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = j8
	if j8 == 0 {
		ke = n
		kf = bx
		kg = by
		kh = bz
		goto bn
	}
	v = bx
	j = by
	s = bz
u:
	if ad == 0 {
		goto ab
	}
	ki = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ki {
		goto ab
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = kj
	if kj != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ab:
	if af == 0 {
		goto ac
	}
	kk = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < kk {
		goto ac
	}
	kl = kk + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = kl
	if kl != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ac:
	if ae == 0 {
		goto ad
	}
	km = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < km {
		goto ad
	}
	kn = km + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = kn
	if kn != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
ad:
	aH = m.Env.PyLong_FromLong(m, int32(1))
	a = m.M
	if aH != 0 {
		goto dN
	}
	U = 630
	V = i
	W = 0
	goto c
dO:
	pt = *(*int32)(unsafe.Add(a, uint32(c)))
	fM = pt
	k3 = v
	k4 = j
	k5 = s
	k6 = fJ
	k7 = fK
	k8 = fL
	goto cj
bn:
	m.Env.X_Py_Dealloc(m, ke)
	a = m.M
	v = kf
	j = kg
	s = kh
	goto u
dP:
	j9 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < j9 {
		goto bo
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ka
	if ka != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
bo:
	oV = m.G1
	oW = *(*int32)(unsafe.Add(a, uint32(u)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(oW)+112))
	bA = m.T0[cU].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	if bA != 0 {
		goto dQ
	}
	kb = 0
	fO = oV + 26280
	fP = kb
	fQ = kb
	goto Q
bp:
	fR = 629
	fS = 0
	goto P
dK:
	u = m.Env.PyObject_GetIter(m, n)
	a = m.M
	if u != 0 {
		goto dP
	}
	goto bp
bl:
	*(*int32)(unsafe.Add(a, uint32(fE))) = j6 + 1
	bx = j4
	by = fE
	bz = j5
	goto bm
dR:
	cS = *(*int32)(unsafe.Add(a, uint32(n)+16))
	j1 = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < j1 {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = j1 + 1
dS:
	cT = *(*int32)(unsafe.Add(a, uint32(n)+20))
	j2 = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < j2 {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = j2 + 1
dT:
	fD = *(*int32)(unsafe.Add(a, uint32(n)+24))
	j3 = *(*int32)(unsafe.Add(a, uint32(fD)))
	if 1073741824 <= j3 {
		bx = cS
		by = fD
		bz = cT
		goto bm
	}
	j4 = cS
	fE = fD
	j5 = cT
	j6 = j3
	goto bl
bk:
	if bw < 4 {
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 3
	oO = m.G1
	oP = m.G39
	oQ = *(*int32)(unsafe.Add(a, uint32(oP)))
	oR = m.Env.PyErr_Format(m, oQ, oO+98481, b+80)
	a = m.M
	goto bp
dJ:
	jX = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if jX == 3 {
		goto dR
	}
	bw = jX
	goto bk
dU:
	fC = 0
	jY = 629
	if bw < fC {
		fR = jY
		fS = fC
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bw
	jZ = m.G1
	if bw == 1 {
		goto dV
	}
	j0 = 26280
dW:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = jZ + j0
	oS = m.G39
	oT = *(*int32)(unsafe.Add(a, uint32(oS)))
	oU = m.Env.PyErr_Format(m, oT, jZ+49410, b+96)
	a = m.M
	fR = jY
	fS = fC
	goto P
dV:
	j0 = 99017
	goto dW
dQ:
	oX = m.G1
	aG = m.T0[cU].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	if aG == 0 {
		fO = oX + 99017
		fP = 0
		fQ = 1
		goto Q
	}
	oY = m.G1
	bB = m.T0[cU].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	if bB == 0 {
		fO = oY + 26280
		fP = aG
		fQ = 2
		goto Q
	}
	oZ = m.T0[cU].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	o0 = Fn9485(m, oZ, 3)
	a = m.M
	if !(0 <= o0) {
		lB = aG
		lC = u
		lD = 629
		lE = bB
		goto ay
	}
	kc = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < kc {
		v = bA
		j = bB
		s = aG
		goto u
	}
	kd = kc + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = kd
	if kd != 0 {
		v = bA
		j = bB
		s = aG
		goto u
	}
	ke = u
	kf = bA
	kg = bB
	kh = aG
	goto bn
dN:
	ko = 0
	kp = Fn9531(m, v, aH)
	a = m.M
	if !(ko <= kp) {
		lw = aH
		lx = 630
		ly = ko
		goto aA
	}
	kq = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < kq {
		goto bq
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = kr
	if kr != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
bq:
	o1 = m.G1
	ks = *(*int32)(unsafe.Add(a, uint32(o1)+uint32(_consts[120])))
	if kp == 0 {
		goto dX
	}
	if ks == 0 {
		goto br
	}
	o2 = m.G5
	if i != o2 {
		goto br
	}
	fF = 0
	o3 = m.G42
	o4 = *(*int32)(unsafe.Add(a, uint32(o3)))
	Fn9410(m, o4, fF, fF)
	a = m.M
	o5 = m.G5
	U = 631
	V = o5
	W = fF
	goto c
bs:
	k2 = jO + 1
	ps = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if k2 < ps {
		ad = v
		ae = j
		af = s
		fz = fz + 4
		B = fJ
		C = fK
		i = fL
		jO = k2
		goto dH
	}
	goto dO
dX:
	if ks == 0 {
		goto bt
	}
	aI = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	if aI != 0 {
		goto dY
	}
	U = 634
	V = i
	W = 0
	goto c
br:
	kt = 0
	o6 = m.Env.PyObject_SetItem(m, i, s, j)
	a = m.M
	if kt <= o6 {
		fJ = B
		fK = C
		fL = i
		goto bs
	}
	U = 632
	V = i
	W = kt
	goto c
bt:
	ky = *(*int32)(unsafe.Add(a, uint32(j)+4))
	o9 = m.G16
	if ky == o9 {
		goto dZ
	}
	pa = m.G22
	if ky != pa {
		goto d0
	}
	kz = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if kz != 2 {
		bC = kz
		goto bu
	}
	kA = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cV = *(*int32)(unsafe.Add(a, uint32(kA)))
	kB = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < kB {
		kC = kA
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(cV))) = kB + 1
	pb = *(*int32)(unsafe.Add(a, uint32(j)+12))
	kC = pb
d1:
	cW = *(*int32)(unsafe.Add(a, uint32(kC)+4))
	kD = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < kD {
		O = cV
		P = cW
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = kD + 1
	O = cV
	P = cW
e:
	if C == 0 {
		goto ae
	}
	kN = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < kN {
		goto ae
	}
	kO = kN + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = kO
	if kO != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ae:
	if B == 0 {
		goto af
	}
	kP = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < kP {
		goto af
	}
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = kQ
	if kQ != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
af:
	kR = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < kR {
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = kR + 1
d2:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = s
	pm = m.G1
	pn = *(*int32)(unsafe.Add(a, uint32(pm)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = q
	cZ = m.Env.PyObject_VectorcallMethod(m, pn, b+192, int32(-2147483644), int32(0))
	a = m.M
	kS = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < kS {
		goto bv
	}
	kT = kS + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = kT
	if kT != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
bv:
	if cZ != 0 {
		goto d3
	}
	le = 636
	goto bj
dY:
	ku = 0
	kv = Fn9531(m, v, aI)
	a = m.M
	if !(ku <= kv) {
		lw = aI
		lx = 634
		ly = ku
		goto aA
	}
	kw = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < kw {
		goto bw
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = kx
	if kx != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
bw:
	if kv != 0 {
		goto bt
	}
	fG = 0
	o7 = m.G42
	o8 = *(*int32)(unsafe.Add(a, uint32(o7)))
	Fn9410(m, o8, fG, fG)
	a = m.M
	U = 634
	V = i
	W = fG
	goto c
d4:
	pj = *(*int32)(unsafe.Add(a, uint32(D)+4))
	fI = *(*int32)(unsafe.Add(a, uint32(pj)+112))
	ag = m.T0[fI].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	if ag != 0 {
		goto d5
	}
	lr = 0
	goto aB
bx:
	U = 635
	V = i
	W = 0
	goto c
d0:
	D = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if D != 0 {
		goto d4
	}
	goto bx
d6:
	cX = *(*int32)(unsafe.Add(a, uint32(j)+16))
	kI = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < kI {
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = kI + 1
d7:
	cY = *(*int32)(unsafe.Add(a, uint32(j)+20))
	kJ = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < kJ {
		O = cX
		P = cY
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = kJ + 1
	O = cX
	P = cY
	goto e
bu:
	if bC < 3 {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	pc = m.G1
	pd = m.G39
	pe = *(*int32)(unsafe.Add(a, uint32(pd)))
	pf = m.Env.PyErr_Format(m, pe, pc+98481, b+32)
	a = m.M
	goto bx
dZ:
	kE = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if kE == 2 {
		goto d6
	}
	bC = kE
	goto bu
d8:
	fH = 0
	kF = 635
	if bC < fH {
		U = kF
		V = i
		W = fH
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bC
	kG = m.G1
	if bC == 1 {
		goto d9
	}
	kH = 26280
ea:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kG + kH
	pg = m.G39
	ph = *(*int32)(unsafe.Add(a, uint32(pg)))
	pi = m.Env.PyErr_Format(m, ph, kG+49410, b+48)
	a = m.M
	U = kF
	V = i
	W = fH
	goto c
d9:
	kH = 99017
	goto ea
d5:
	bD = m.T0[fI].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	if bD == 0 {
		lr = 1
		goto aB
	}
	kK = 0
	pk = m.T0[fI].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	pl = Fn9485(m, pk, 2)
	a = m.M
	if !(kK <= pl) {
		dd = f
		de = N
		aJ = ag
		df = j
		dg = b
		dh = s
		di = c
		dj = kK
		dk = 635
		dl = bD
		dm = o
		dn = B
		do = c
		dp = C
		dq = i
		dr = D
		ds = v
		goto o
	}
	kL = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < kL {
		O = ag
		P = bD
		goto e
	}
	kM = kL + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = kM
	if kM != 0 {
		O = ag
		P = bD
		goto e
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	O = ag
	P = bD
	goto e
d3:
	kU = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < kU {
		goto by
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = kV
	if kV != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
by:
	kW = *(*int32)(unsafe.Add(a, uint32(q)+4))
	kX = *(*int32)(unsafe.Add(a, uint32(kW)+52))
	kY = *(*int32)(unsafe.Add(a, uint32(kW)+56))
	if kY == 0 {
		goto bz
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)+4))
	if kZ == 0 {
		goto bz
	}
	po = m.T0[kZ].(func(*base.Module, int32, int32) int32)(m, q, s)
	a = m.M
	c0 = po
bA:
	if c0 != 0 {
		goto eb
	}
	le = 637
	goto bj
bz:
	if kX == 0 {
		goto ec
	}
	pp = *(*int32)(unsafe.Add(a, uint32(kX)+12))
	if pp != 0 {
		pq = Fn9486(m, q, s)
		a = m.M
		c0 = pq
		goto bA
	}
ec:
	pr = Fn9487(m, q, s)
	a = m.M
	c0 = pr
	goto bA
eb:
	k0 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < k0 {
		goto bB
	}
	k1 = k0 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = k1
	if k1 != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
bB:
	fJ = P
	fK = O
	fL = c0
	goto bs
ce:
	lv = 99017
	goto cf
}
