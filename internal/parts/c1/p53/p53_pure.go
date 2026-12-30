//go:build !arm64 && !amd64

package p53

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p52"
	"unsafe"
)

func Fn941(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bh, eA, b, eB, aO, aP, bi, eC, eD, x, ai, eE, eF, eG, aj, bj int32
	var aQ, bk, aR, y, eH, aS, z, eI, bl, aT, ak, eJ, eK, eL, bm, bn int32
	var bo, aU, bp, eM, A, d, e, bq, br, eN, aV, eO, W, bs, bt, eP int32
	var eQ, eR, bu, q, eS, bv, eT, bw, eU, eV, k, bx, by, eW, eX, J int32
	var K, bz, bA, aW, aX, bB, bC, r, B, al, am, bD, L, bE, bF, an int32
	var bG, bH, bI, eY, bJ, bK, C, eZ, bL, bM, bN, bO, c, bP, e0, bQ int32
	var bR, D, aY, bS, bT, aZ, e1, s, a0, e2, ao, a1, bU, bV, bW, bX int32
	var bY, X, bZ, b0, b1, e3, ap, b2, b3, b4, b5, aq, b6, b7, a2, b8 int32
	var b9, ar, e4, a3, E, e5, ca, a4, cb, a5, cc, e6, F, f, g, cd int32
	var ce, e7, a6, e8, Y, cf, cg, e9, fa, fb, ch, fc, fd, a7, ci, cj int32
	var fe, ff, l, fg, ck, fh, cl, fi, fj, n, as, cm, fk, fl, at, au int32
	var cn, co, cp, cq, N, Z, cr, cs, fm, fn, fo, fp, aa, ct, cu, cv int32
	var cw, cx, cy, cz, cA, fq, fr, O, fs, ft, o, ab, cB, cC, cD, cE int32
	var cF, cG, cH, cI, cJ, fu, cK, fv, cL, fw, cM, cN, av, aw, cO, cP int32
	var p, cQ, ax, cR, cS, cT, cU, cV, cW, P, ay, cX, cY, cZ, Q, R int32
	var S, T, fx, c0, fy, fz, fA, c1, fB, fC, fD, fE, i, c2, c3, c4 int32
	var c5, fF, fG, fH, fI, fJ, a8, c6, c7, fK, a9, c8, az, c9, da, db int32
	var dc, ac, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, aA, do, dp int32
	var dq, dr, ds, ba, dt, du, bb, fL, fM, dv, fN, fO, fP, fQ, U, dw int32
	var dx, dy, dz, dA, dB, h, dC, dD, dE, dF, dG, dH, dI, fR, fS, fT int32
	var fU, dJ, fV, dK, fW, fX, G, dL, dM, dN, dO, fY, fZ, aB, dP, j int32
	var V, t, aC, dQ, dR, dS, aD, dT, dU, dV, dW, dX, aE, dY, dZ, d0 int32
	var ad, f0, H, u, f1, d1, f2, f3, f4, f5, f6, bc, d2, d3, bd, f7 int32
	var d4, be, d5, f8, f9, bf, ga, aF, d6, aG, d7, d8, gb, d9, gc, ea int32
	var aH, eb, ec, ed, ee, gd, ef, ge, eg, gf, gg, ae, eh, aI, ei, ej int32
	var ek, el, aJ, em, en, I, v, aK, eo, ep, aL, eq, er, aM, es, et int32
	var eu, bg, af, ag, ev, ew, w, aN, ex, ey, ez, ah int32
	var gh int64
	_, _, _ = eG, eL, fT
	bh = 0
	eA = m.G0
	b = eA - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bh
	eB = m.G1
	gh = *(*int64)(unsafe.Add(a, uint32(eB)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gh
	if l3 == bh {
		goto V
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aO < 0 {
		goto c
	}
	if aO == 0 {
		goto V
	}
	switch l2 {
	case 0:
		goto W
	case 1:
		goto aE
	default:
	}
aF:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ak + 60974
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ak + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ak + 95378
	eJ = m.G10
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eL = m.Env.PyErr_Format(m, eK, ak+94797, b+16)
	a = m.M
c:
	ez = m.G1
	Fn814(m, ez+60951, 186, ez+3294)
	a = m.M
	ah = 0
g:
	m.G0 = b + 96
	return ah
X:
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bq
	br = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[1])))
	aV = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[2])))
	eO = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, eN, aV, eO)
	a = m.M
	if W == bq {
		goto aG
	}
	bs = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bs {
		q = W
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bs + 1
	q = W
Y:
	eS = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[3])))
	eT = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(eT)+72))
	if bw == 0 {
		goto aH
	}
	eU = m.T0[bw].(func(*base.Module, int32, int32) int32)(m, q, bv)
	a = m.M
	k = eU
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = k
	if k == 0 {
		j = q
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bx {
		goto Z
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = by
	if by != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
Z:
	eW = *(*int32)(unsafe.Add(a, uint32(k)+4))
	eX = m.G21
	if eW == eX {
		goto aJ
	}
	r = 0
	B = k
	al = aR
	am = -2147483648
k:
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	L = Fn811(m, B, al, am)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = L
	if r == bD {
		goto l
	}
	bE = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bE {
		goto l
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bF
	if bF != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
l:
	an = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = an
	bG = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bG {
		goto aa
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bH
	if bH != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aa:
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bI
	if L == bI {
		j = an
		goto a
	}
	eY = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(L)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[4])))
	C = m.Env.X_PyType_Lookup(m, bJ, bK)
	a = m.M
	if C == 0 {
		goto aK
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(eZ)+136))
	if bL != 0 {
		goto aL
	}
	bM = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bM {
		c = C
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bM + 1
	c = C
ab:
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bP
	e0 = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(L)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[5])))
	D = m.Env.X_PyType_Lookup(m, bQ, bR)
	a = m.M
	if D == bP {
		goto aM
	}
	aY = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(aY)+136))
	if bS != 0 {
		goto aN
	}
	bT = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bT {
		s = D
		a0 = aY
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bT + 1
	s = D
	a0 = aY
ac:
	e2 = m.G21
	if a0 == e2 {
		goto aO
	}
	bY = 0
	X = s
	bZ = aR
	b0 = -2147483648
aP:
	b1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bY
	e3 = Fn811(m, X, bZ, b0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e3
	ap = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ap == b1 {
		goto m
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < b2 {
		goto m
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = b3
	if b3 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	b4 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < b4 {
		goto ad
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = b5
	if b5 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ad:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aq == 0 {
		goto n
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < b6 {
		goto ae
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = b7
	if b7 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
ae:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	b8 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < b8 {
		goto af
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = b9
	if b9 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	ar = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	e4 = *(*int32)(unsafe.Add(a, uint32(ar)+92))
	a3 = e4
aQ:
	E = *(*int32)(unsafe.Add(a, uint32(a3)))
	if E == 0 {
		goto aR
	}
	e5 = m.G5
	if E != e5 {
		goto aS
	}
aR:
	ca = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	if ca != 0 {
		a3 = ca
		goto aQ
	}
	a4 = 0
	F = a4
	f = a4
	g = a4
aT:
	cd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cd
	ce = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[1])))
	a6 = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[2])))
	e8 = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, e7, a6, e8)
	a = m.M
	if Y == cd {
		goto aU
	}
	cf = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cf {
		l = Y
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = cf + 1
	l = Y
ag:
	fg = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[6])))
	fh = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(fh)+72))
	if cl == 0 {
		goto aV
	}
	fi = m.T0[cl].(func(*base.Module, int32, int32) int32)(m, l, ck)
	a = m.M
	n = fi
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = n
	as = *(*int32)(unsafe.Add(a, uint32(l)))
	if n == 0 {
		goto aX
	}
	if 1073741823 < as {
		goto ah
	}
	cm = as + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cm
	if cm != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ah:
	fk = *(*int32)(unsafe.Add(a, uint32(n)+4))
	fl = m.G21
	if fk == fl {
		goto aY
	}
	N = 0
	Z = n
	cr = aR
	cs = -2147483646
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = N
	fm = m.G49
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fn
	fo = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fp
	aa = Fn811(m, Z, cr, cs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aa
	if N == 0 {
		goto o
	}
	ct = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ct {
		goto o
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cu
	if cu != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	cv = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cv {
		goto ai
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cw
	if cw != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ai:
	cx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cx
	if aa == cx {
		goto a0
	}
	cy = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cy {
		goto aj
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cz
	if cz != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aj:
	cA = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fq
	fr = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[9])))
	O = Fn808(m, fr, b+72, 1)
	a = m.M
	if O != 0 {
		goto a1
	}
	p = 192
d:
	cQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cQ
	ax = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ax == cQ {
		P = p
		goto f
	}
	cR = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < cR {
		P = p
		goto f
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = cS
	if cS == 0 {
		cV = ax
		cW = p
		goto ak
	}
	P = p
f:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ay == 0 {
		goto p
	}
	cX = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < cX {
		goto p
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = cY
	if cY != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
p:
	cZ = m.G1
	Fn814(m, cZ+60951, P, cZ+3294)
	a = m.M
	Fn913(m, ar, b+92, b+88, b+84)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = R
	S = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = S
	T = m.Env.PyTuple_FromArray(m, b+72, int32(3))
	a = m.M
	if T == 0 {
		goto q
	}
	fx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(fx)+64))
	if c0 != 0 {
		goto a2
	}
	fy = m.Env.PyObject_Call(m, c, T, int32(0))
	a = m.M
	i = fy
al:
	c2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c2 {
		goto am
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c3
	if c3 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
am:
	c4 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < c4 {
		goto an
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = c5
	if c5 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
an:
	if i == 0 {
		goto q
	}
	fF = m.G12
	if i == fF {
		goto ao
	}
	fG = m.G11
	if i == fG {
		goto ao
	}
	fH = m.G5
	if i != fH {
		goto a3
	}
ao:
	fI = m.G12
	a8 = base.B2i32(i == fI)
a4:
	c6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < c6 {
		goto ap
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = c7
	if c7 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ap:
	if a8 < 0 {
		goto q
	}
	if a8 != 0 {
		goto a5
	}
	fK = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn839(m, fK, Q, R, S)
	a = m.M
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a9
q:
	c8 = *(*int32)(unsafe.Add(a, uint32(ar)+92))
	az = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = F
	if az == 0 {
		goto r
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < c9 {
		goto r
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = da
	if da != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
r:
	if g == 0 {
		goto s
	}
	db = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < db {
		goto s
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dc
	if dc != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	ac = 0
	if f == ac {
		j = ac
		goto a
	}
	dd = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dd {
		j = ac
		goto a
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = de
	if de != 0 {
		j = ac
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	j = ac
a:
	V = j
	t = 0
aq:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aC == 0 {
		goto t
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dQ {
		goto t
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dR
	if dR != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
t:
	dS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dS
	aD = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aD == dS {
		goto u
	}
	dT = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dT {
		goto u
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dU
	if dU != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
u:
	dV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dV
	if V == dV {
		goto v
	}
	dW = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dW {
		goto v
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dX
	if dX != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
v:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aE == 0 {
		goto w
	}
	dY = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dY {
		goto w
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dZ
	if dZ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
w:
	d0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d0
	ad = *(*int32)(unsafe.Add(a, uint32(y)+88))
	f0 = m.G3
	if ad == d0 {
		goto h
	}
	H = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	u = *(*int32)(unsafe.Add(a, uint32(f0)))
	if H != u {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(y)+88)) = 0
	aG = ad
a7:
	d7 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < d7 {
		goto x
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = d8
	if d8 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
x:
	gb = m.G11
	d9 = *(*int32)(unsafe.Add(a, uint32(gb)))
	if 1073741823 < d9 {
		goto a8
	}
	gc = m.G11
	*(*int32)(unsafe.Add(a, uint32(gc))) = d9 + 1
a8:
	ea = *(*int32)(unsafe.Add(a, uint32(y)+92))
	aH = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = A
	if aH == 0 {
		goto y
	}
	eb = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eb {
		goto y
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = ec
	if ec != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
y:
	if d == 0 {
		goto z
	}
	ed = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ed {
		goto z
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ee
	if ee != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	gd = m.G11
	if e == 0 {
		ae = gd
		goto A
	}
	ef = *(*int32)(unsafe.Add(a, uint32(e)))
	ge = m.G11
	if 1073741823 < ef {
		ae = ge
		goto A
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eg
	gf = m.G11
	if eg != 0 {
		ae = gf
		goto A
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	gg = m.G11
	ae = gg
A:
	if t != 0 {
		af = ae
		ag = t
		goto B
	}
	w = ae
i:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aN == 0 {
		ah = w
		goto g
	}
	ex = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ex {
		ah = w
		goto g
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = ey
	if ey != 0 {
		ah = w
		goto g
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	ah = w
	goto g
a9:
	bo = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bo {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bo + 1
ba:
	aU = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bp {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bp + 1
bb:
	eM = m.Env.PyException_GetTraceback(m, z)
	a = m.M
	A = z
	d = aU
	e = eM
	goto X
bc:
	if x == 0 {
		goto c
	}
	bm = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bm {
		goto c
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bn
	if bn != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto c
C:
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bk
	aR = b + 76
	y = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	eH = *(*int32)(unsafe.Add(a, uint32(y)+92))
	aS = eH
bd:
	z = *(*int32)(unsafe.Add(a, uint32(aS)))
	if z == 0 {
		goto be
	}
	eI = m.G5
	if z != eI {
		goto a9
	}
be:
	bl = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	if bl != 0 {
		aS = bl
		goto bd
	}
	aT = 0
	A = aT
	d = aT
	e = aT
	goto X
V:
	if l2 != 1 {
		goto aF
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	bj = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bj {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bj + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aj
	aQ = aj
	goto C
W:
	eC = m.G1
	eD = Fn915(m, l3, l1+l2<<2, b+72, b+68, l2, aO, eC+60974)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if eD < 0 {
		goto bc
	}
	if l2 != 0 {
		aQ = x
		goto C
	}
	if x != 0 {
		aQ = x
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	ai = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ai + 60974
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ai + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ai + 95378
	eE = m.G10
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	eG = m.Env.PyErr_Format(m, eF, ai+94797, b+48)
	a = m.M
	goto c
aE:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)))
	bi = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bi {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bi + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aP
	goto W
B:
	ev = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ev {
		w = af
		goto i
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ew
	if ew != 0 {
		w = af
		goto i
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	w = af
	goto i
b:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aK == 0 {
		goto D
	}
	eo = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eo {
		goto D
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = ep
	if ep != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
D:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aL == 0 {
		goto E
	}
	eq = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < eq {
		goto E
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = er
	if er != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
E:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aM == 0 {
		goto F
	}
	es = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < es {
		goto F
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = et
	if et != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
F:
	eu = m.G1
	Fn814(m, eu+60951, I, eu+3294)
	a = m.M
	bg = 0
	if v == bg {
		w = bg
		goto i
	}
	af = bg
	ag = v
	goto B
ar:
	j = 0
	goto a
aG:
	bt = m.Env.PyErr_Occurred(m)
	a = m.M
	if bt == 0 {
		goto bh
	}
	eP = m.G15
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	eR = m.Env.PyErr_GivenExceptionMatches(m, bt, eQ)
	a = m.M
	if eR == 0 {
		goto ar
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bh:
	bu = Fn817(m, aV)
	a = m.M
	if bu == 0 {
		goto ar
	}
	q = bu
	goto Y
aH:
	eV = m.Env.PyObject_GetAttr(m, q, bv)
	a = m.M
	k = eV
	goto aI
aJ:
	J = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = J
	K = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bz {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bz + 1
bi:
	bA = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bA {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bA + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = K
	aW = 1
	aX = b + 72
	bB = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bB {
		r = J
		B = K
		al = aX
		am = aW
		goto k
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bC
	if bC != 0 {
		r = J
		B = K
		al = aX
		am = aW
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	r = J
	B = K
	al = aX
	am = aW
	goto k
e:
	if d == 0 {
		goto G
	}
	dC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dC {
		goto G
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dD
	if dD != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
G:
	if A == 0 {
		goto H
	}
	dE = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dE {
		goto H
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dF
	if dF != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
H:
	if e == 0 {
		goto I
	}
	dG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dG {
		goto I
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dH
	if dH != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
I:
	if h != 0 {
		goto bk
	}
	dI = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = dI + 85429
	fR = m.G37
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	fT = m.Env.PyErr_Format(m, fS, dI+9457, b)
	a = m.M
	I = 195
	v = 0
	goto b
as:
	m.Env.X_Py_Dealloc(m, dB)
	a = m.M
	h = dA
	goto e
J:
	dw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dw {
		goto at
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dx
	if dx != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
at:
	if U != 0 {
		goto bl
	}
	V = 0
	t = o
	goto aq
bm:
	fL = m.G1
	fM = m.Env.Py_EnterRecursiveCall(m, fL+12646)
	a = m.M
	if fM != 0 {
		goto au
	}
	dv = m.T0[cL].(func(*base.Module, int32, int32, int32) int32)(m, c, cK, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if dv != 0 {
		U = dv
		goto J
	}
	fN = m.Env.PyErr_Occurred(m)
	a = m.M
	if fN != 0 {
		goto au
	}
	fO = m.G1
	fP = m.G14
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	m.Env.PyErr_SetString(m, fQ, fO+45831)
	a = m.M
au:
	U = 0
	goto J
ak:
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
	P = cW
	goto f
aX:
	if 1073741823 < as {
		P = 191
		goto f
	}
	cT = as + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cT
	cU = 191
	if cT != 0 {
		P = cU
		goto f
	}
	cV = l
	cW = cU
	goto ak
aK:
	fe = m.G4
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	m.Env.PyErr_SetObject(m, ff, bK)
	a = m.M
	j = an
	goto a
aL:
	bN = 0
	bO = m.T0[bL].(func(*base.Module, int32, int32, int32) int32)(m, C, L, bJ)
	a = m.M
	if bO == bN {
		V = an
		t = bN
		goto aq
	}
	c = bO
	goto ab
n:
	a7 = 0
	ci = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ci {
		j = a7
		goto a
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cj
	if cj != 0 {
		j = a7
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	j = a7
	goto a
aM:
	fc = m.G4
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	m.Env.PyErr_SetObject(m, fd, bR)
	a = m.M
	goto n
aN:
	aZ = m.T0[bS].(func(*base.Module, int32, int32, int32) int32)(m, D, L, bQ)
	a = m.M
	if aZ == 0 {
		goto n
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	s = aZ
	a0 = e1
	goto ac
aO:
	ao = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ao
	a1 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bU {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bU + 1
bn:
	bV = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < bV {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = bV + 1
bo:
	bW = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bW {
		goto av
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bX
	if bX != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
av:
	bY = ao
	X = a1
	bZ = b + 72
	b0 = 1
	goto aP
aS:
	cb = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cb {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = cb + 1
bp:
	a5 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < cc {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = cc + 1
bq:
	e6 = m.Env.PyException_GetTraceback(m, E)
	a = m.M
	F = E
	f = e6
	g = a5
	goto aT
aU:
	cg = m.Env.PyErr_Occurred(m)
	a = m.M
	if cg == 0 {
		goto aw
	}
	e9 = m.G15
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	fb = m.Env.PyErr_GivenExceptionMatches(m, cg, fa)
	a = m.M
	if fb != 0 {
		goto br
	}
	p = 191
	goto d
aw:
	ch = Fn817(m, a6)
	a = m.M
	if ch != 0 {
		l = ch
		goto ag
	}
	p = 191
	goto d
br:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aw
aV:
	fj = m.Env.PyObject_GetAttr(m, l, ck)
	a = m.M
	n = fj
	goto aW
aY:
	at = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = at
	au = *(*int32)(unsafe.Add(a, uint32(n)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cn {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = cn + 1
bs:
	co = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < co {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = co + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = au
	cp = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cp {
		goto ax
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cq
	if cq != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ax:
	N = at
	Z = au
	cr = b + 72
	cs = 3
	goto aZ
ay:
	cO = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < cO {
		p = aw
		goto d
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = cP
	if cP != 0 {
		p = aw
		goto d
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	p = aw
	goto d
a0:
	cM = 191
	cN = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if cN == 0 {
		p = cM
		goto d
	}
	av = cN
	aw = cM
	goto ay
a1:
	fs = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[8])))
	o = Fn809(m, O, ft)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = o
	if o == 0 {
		av = O
		aw = 192
		goto ay
	}
	ab = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ab {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ab + 1
	if ab == 1073741823 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ab
	if ab != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	cB = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cB {
		goto az
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cC
	if cC != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
az:
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cD
	if g == cD {
		goto L
	}
	cE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cE {
		goto L
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cF
	if cF != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
L:
	if F == 0 {
		goto M
	}
	cG = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cG {
		goto M
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cH
	if cH != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
M:
	if f == 0 {
		goto N
	}
	cI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cI {
		goto N
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cJ
	if cJ != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
N:
	fu = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[10])))
	fv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(fv)+64))
	if cL != 0 {
		goto bm
	}
	fw = m.Env.PyObject_Call(m, c, cK, int32(0))
	a = m.M
	U = fw
	goto J
a5:
	if Q == 0 {
		goto O
	}
	df = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < df {
		goto O
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dg
	if dg != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
O:
	dh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dh
	if R == dh {
		goto P
	}
	di = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < di {
		goto P
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dj
	if dj != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
P:
	dk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dk
	if S == dk {
		goto Q
	}
	dl = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dl {
		goto Q
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dm
	if dm != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
Q:
	dn = *(*int32)(unsafe.Add(a, uint32(ar)+92))
	aA = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = F
	do = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = do
	if aA == do {
		goto R
	}
	dp = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dp {
		goto R
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dq
	if dq != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
R:
	if g == 0 {
		goto S
	}
	dr = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dr {
		goto S
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ds
	if ds != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
S:
	ba = 0
	if f == ba {
		h = ba
		goto e
	}
	dt = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dt {
		h = ba
		goto e
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = du
	bb = 0
	if du == bb {
		dA = bb
		dB = f
		goto as
	}
	h = bb
	goto e
a2:
	fz = m.G1
	fA = m.Env.Py_EnterRecursiveCall(m, fz+12646)
	a = m.M
	if fA != 0 {
		goto aA
	}
	c1 = m.T0[c0].(func(*base.Module, int32, int32, int32) int32)(m, c, T, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if c1 != 0 {
		i = c1
		goto al
	}
	fB = m.Env.PyErr_Occurred(m)
	a = m.M
	if fB != 0 {
		goto aA
	}
	fC = m.G1
	fD = m.G14
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	m.Env.PyErr_SetString(m, fE, fC+45831)
	a = m.M
aA:
	i = 0
	goto al
a3:
	fJ = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	a8 = fJ
	goto a4
bl:
	dy = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dy {
		h = o
		goto e
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dz
	if dz != 0 {
		h = o
		goto e
	}
	dA = o
	dB = U
	goto as
bk:
	fU = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[11])))
	fV = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(fV)+72))
	if dK == 0 {
		goto bu
	}
	fW = m.T0[dK].(func(*base.Module, int32, int32) int32)(m, h, dJ)
	a = m.M
	G = fW
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = G
	dL = 195
	if G == 0 {
		I = dL
		v = h
		goto b
	}
	dM = m.Env.PyObject_IsInstance(m, aQ, G)
	a = m.M
	if dM == -1 {
		I = dL
		v = h
		goto b
	}
	dN = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dN {
		goto aB
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dO
	if dO != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aB:
	fY = m.G11
	fZ = m.G12
	if dM != 0 {
		goto bw
	}
	aB = fY
bx:
	dP = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dP {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = dP + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	af = aB
	ag = h
	goto B
bu:
	fX = m.Env.PyObject_GetAttr(m, h, dJ)
	a = m.M
	G = fX
	goto bv
bw:
	aB = fZ
	goto bx
h:
	eh = *(*int32)(unsafe.Add(a, uint32(y)+92))
	aI = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = A
	if aI == 0 {
		goto T
	}
	ei = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < ei {
		goto T
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = ej
	if ej != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
T:
	if d == 0 {
		goto U
	}
	ek = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ek {
		goto U
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = el
	if el != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
U:
	aJ = 190
	if e == 0 {
		I = aJ
		v = t
		goto b
	}
	em = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < em {
		I = aJ
		v = t
		goto b
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = en
	if en != 0 {
		I = aJ
		v = t
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	I = aJ
	v = t
	goto b
a6:
	f1 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	d1 = *(*int32)(unsafe.Add(a, uint32(f1)+84))
	if d1&67108864 == 0 {
		goto bz
	}
	f2 = Fn922(m, H, u)
	a = m.M
	bf = f2
aC:
	if bf == 0 {
		goto h
	}
	ga = *(*int32)(unsafe.Add(a, uint32(y)+88))
	aF = ga
aD:
	d6 = 0
	*(*int32)(unsafe.Add(a, uint32(y)+88)) = d6
	if aF == d6 {
		goto x
	}
	aG = aF
	goto a7
bz:
	f3 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)+84))
	if -1 < f4 {
		goto j
	}
	if -1 < d1 {
		goto j
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(H)+84))
	if f5&1073741824 == 0 {
		goto j
	}
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+87)))
	if f6&64 == 0 {
		goto j
	}
	bc = *(*int32)(unsafe.Add(a, uint32(H)+172))
	if bc == 0 {
		goto bA
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	if d2 < 1 {
		goto h
	}
	d3 = d2
	bd = bc + 16
bB:
	f7 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if f7 == u {
		aF = ad
		goto aD
	}
	d4 = d3 + -1
	if d4 == 0 {
		goto h
	}
	d3 = d4
	bd = bd + 4
	goto bB
j:
	f9 = m.Env.PyErr_GivenExceptionMatches(m, H, u)
	a = m.M
	bf = f9
	goto aC
bA:
	be = H
bC:
	if be == 0 {
		goto bD
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(be)+128))
	if d5 != u {
		be = d5
		goto bC
	}
	aF = ad
	goto aD
bD:
	f8 = m.G18
	bf = base.B2i32(u == f8)
	goto aC
}
func Fn2099(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bz, eW, b, eX, a8, a9, bA, eY, eZ, K, aM, e0, e1, e2, aN, bB int32
	var ap, bC, d, bD, aO, e3, e4, e5, bE, bF, e, L, bG, f, V, bH int32
	var g, aq, aP, i, aQ, k, ba, j, bI, bJ, e6, bK, bL, bM, bN, n int32
	var W, bb, e7, bO, e8, e9, fa, c, bP, bQ, bR, fb, bc, fc, ar, bS int32
	var bT, fd, fe, ff, bU, l, fg, fh, aR, N, bV, bW, bX, bY, fi, bZ int32
	var bd, fj, b0, b1, O, as, b2, at, b3, h, b4, b5, b6, b7, b8, b9 int32
	var ca, cb, cc, cd, aS, ce, fk, fl, cf, cg, ch, fm, ci, fn, cj, fo int32
	var fp, X, fq, fr, aT, ck, cl, cm, cn, co, cp, cq, fs, cr, ft, cs int32
	var fu, fv, Y, fw, fx, aU, ct, cu, cv, cw, cx, cy, cz, fy, cA, fz int32
	var cB, fA, fB, Z, fC, fD, aV, cC, cD, cE, cF, cG, cH, cI, fE, cJ int32
	var fF, cK, fG, fH, aa, fI, fJ, aW, cL, cM, cN, cO, cP, cQ, fK, cR int32
	var fL, cS, fM, fN, ab, cT, cU, fO, fP, ac, cV, cW, fQ, cX, cY, cZ int32
	var P, Q, c0, fR, be, fS, au, c1, c2, fT, fU, fV, c3, o, fW, fX int32
	var bf, bg, c4, c5, c6, c7, av, ad, c8, c9, da, R, db, dc, dd, de int32
	var df, dg, dh, fY, bh, fZ, aw, di, dj, f0, f1, f2, dk, p, f3, f4 int32
	var bi, bj, dl, dm, dn, do, ax, ae, dp, dq, dr, af, ds, dt, du, dv int32
	var dw, dx, dy, f5, bk, f6, ay, dz, dA, f7, f8, f9, dB, q, ga, gb int32
	var bl, bm, dC, dD, dE, dF, az, ag, dG, dH, dI, ah, dJ, dK, dL, dM int32
	var dN, dO, dP, gc, bn, gd, aA, dQ, dR, ge, gf, gg, dS, r, gh, gi int32
	var bo, bp, dT, dU, dV, dW, aB, ai, dX, dY, dZ, aj, d0, d1, d2, d3 int32
	var d4, d5, ak, al, d6, d7, d8, d9, ea, am, an, ao, eb, ec, ed, ee int32
	var ef, eg, eh, aX, aY, aZ, a0, a1, a2, a3, a4, ei, ej, s, t, u int32
	var v, w, x, y, ek, el, em, en, eo, ep, eq, er, es, a5, et, eu int32
	var ev, S, T, U, ew, ex, ey, ez, z, A, B, C, D, E, F, G int32
	var H, I, eA, bq, br, bs, bt, bu, bv, bw, bx, by, aC, aD, aE, aF int32
	var a6, aG, aH, aI, aJ, aK, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK int32
	var eL, eM, eN, eO, eP, eQ, eR, eS, J, a7, eT, eU, eV, aL int32
	var gj int64
	_, _ = e2, e5
	bz = 0
	eW = m.G0
	b = eW - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bz
	eX = m.G1
	gj = *(*int64)(unsafe.Add(a, uint32(eX)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gj
	if l3 == bz {
		goto D
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a8 < 0 {
		goto d
	}
	if a8 == 0 {
		goto D
	}
	switch l2 {
	case 0:
		goto E
	case 1:
		goto ax
	default:
	}
ay:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	aO = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aO + 18473
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aO + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aO + 95378
	e3 = m.G10
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	e5 = m.Env.PyErr_Format(m, e4, aO+94797, b)
	a = m.M
d:
	eV = m.G1
	Fn1806(m, eV+18446, 237, eV+2056)
	a = m.M
	aL = 0
f:
	m.G0 = b + 80
	return aL
e:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if a7 == 0 {
		aL = J
		goto f
	}
	eT = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < eT {
		aL = J
		goto f
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = eU
	if eU != 0 {
		aL = J
		goto f
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
	aL = J
	goto f
az:
	e = m.Env.PyList_New(m, int32(0))
	a = m.M
	if e != 0 {
		goto aA
	}
	L = 0
	z = L
	A = L
	B = bC
	C = 239
	D = d
	E = L
	F = L
	G = L
	H = L
	I = L
b:
	eA = m.G1
	Fn1806(m, eA+18446, C, eA+2056)
	a = m.M
	bq = z
	br = A
	bs = B
	bt = D
	bu = E
	bv = F
	bw = G
	bx = H
	by = I
F:
	aC = bq
	aD = br
	aE = bs
	aF = 0
	a6 = bt
	aG = bu
	aH = bv
	aI = bw
	aJ = bx
	aK = by
aB:
	eB = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < eB {
		goto G
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = eC
	if eC != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
G:
	if aG == 0 {
		goto i
	}
	eD = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < eD {
		goto i
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = eE
	if eE != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
i:
	if aK == 0 {
		goto j
	}
	eF = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eF {
		goto j
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = eG
	if eG != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
j:
	if aJ == 0 {
		goto k
	}
	eH = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < eH {
		goto k
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eI
	if eI != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
k:
	if aI == 0 {
		goto l
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < eJ {
		goto l
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = eK
	if eK != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
l:
	if aH == 0 {
		goto m
	}
	eL = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eL {
		goto m
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = eM
	if eM != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
m:
	if aC == 0 {
		goto n
	}
	eN = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < eN {
		goto n
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = eO
	if eO != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
n:
	if aD == 0 {
		goto o
	}
	eP = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eP {
		goto o
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = eQ
	if eQ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
o:
	if aE == 0 {
		J = aF
		goto e
	}
	eR = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < eR {
		J = aF
		goto e
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = eS
	if eS != 0 {
		J = aF
		goto e
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	J = aF
	goto e
aC:
	if K == 0 {
		goto d
	}
	bE = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bE {
		goto d
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bF
	if bF != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto d
p:
	bC = 0
	d = m.Env.PyList_New(m, bC)
	a = m.M
	if d != 0 {
		goto az
	}
	bD = m.G1
	Fn1806(m, bD+18446, 238, bD+2056)
	a = m.M
	J = 0
	goto e
D:
	if l2 != 1 {
		goto ay
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l1)))
	bB = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bB {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bB + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aN
	ap = aN
	goto p
E:
	eY = m.G1
	eZ = Fn2072(m, l3, l1+l2<<2, b+64, b+60, l2, a8, eY+18473)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if eZ < 0 {
		goto aC
	}
	if l2 != 0 {
		ap = K
		goto p
	}
	if K != 0 {
		ap = K
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	aM = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aM + 18473
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aM + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aM + 95378
	e0 = m.G10
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = m.Env.PyErr_Format(m, e1, aM+94797, b+32)
	a = m.M
	goto d
ax:
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bA = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < bA {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = bA + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a9
	goto E
aA:
	bG = 0
	f = m.Env.PyList_New(m, bG)
	a = m.M
	if f == 0 {
		V = 0
		z = V
		A = V
		B = bG
		C = 240
		D = d
		E = e
		F = V
		G = V
		H = V
		I = V
		goto b
	}
	bH = 0
	g = m.Env.PyList_New(m, bH)
	a = m.M
	if g == 0 {
		aq = 0
		z = aq
		A = aq
		B = bH
		C = 241
		D = d
		E = e
		F = aq
		G = aq
		H = aq
		I = f
		goto b
	}
	aP = 0
	i = m.Env.PyList_New(m, aP)
	a = m.M
	if i == 0 {
		aQ = 0
		z = aQ
		A = aQ
		B = aP
		C = 242
		D = d
		E = e
		F = aQ
		G = aQ
		H = g
		I = f
		goto b
	}
	k = m.Env.PyDict_New(m)
	a = m.M
	if k == 0 {
		ba = 0
		z = ba
		A = ba
		B = aP
		C = 243
		D = d
		E = e
		F = ba
		G = i
		H = g
		I = f
		goto b
	}
	j = m.Env.PyList_New(m, int32(1))
	a = m.M
	if j == 0 {
		bI = 0
		z = bI
		A = bI
		B = aP
		C = 244
		D = d
		E = e
		F = k
		G = i
		H = g
		I = f
		goto b
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bJ {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bJ + 1
aF:
	e6 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(e6))) = ap
	bK = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if bK != 0 {
		goto aG
	}
	bL = 0
	P = bL
	Q = bL
aH:
	c0 = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[13])))
	be = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[14])))
	fS = *(*int32)(unsafe.Add(a, uint32(be)+12))
	au = m.Env.X_PyDict_GetItem_KnownHash(m, fR, be, fS)
	a = m.M
	if au == 0 {
		goto aI
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < c1 {
		o = au
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = c1 + 1
	o = au
H:
	fW = *(*int32)(unsafe.Add(a, uint32(o)+4))
	fX = m.G21
	if fW == fX {
		goto aJ
	}
	av = o
	ad = 0
	c8 = b + 68
	c9 = -2147483647
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	da = 0
	R = Fn1802(m, av, c8, c9, da)
	a = m.M
	if ad == da {
		goto q
	}
	db = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < db {
		goto q
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dc
	if dc != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
q:
	dd = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dd {
		goto I
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = de
	if de != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
I:
	if R == 0 {
		goto r
	}
	df = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < df {
		goto J
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dg
	if dg != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
J:
	dh = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[13])))
	bh = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[14])))
	fZ = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	aw = m.Env.X_PyDict_GetItem_KnownHash(m, fY, bh, fZ)
	a = m.M
	if aw == 0 {
		goto aL
	}
	di = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < di {
		p = aw
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = di + 1
	p = aw
K:
	f3 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	f4 = m.G21
	if f3 == f4 {
		goto aM
	}
	ax = p
	ae = 0
	dp = b + 68
	dq = -2147483647
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	dr = 0
	af = Fn1802(m, ax, dp, dq, dr)
	a = m.M
	if ae == dr {
		goto s
	}
	ds = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ds {
		goto s
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dt
	if dt != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
s:
	du = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < du {
		goto L
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dv
	if dv != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
L:
	if af == 0 {
		goto t
	}
	dw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dw {
		goto M
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dx
	if dx != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
M:
	dy = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[13])))
	bk = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[14])))
	f6 = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	ay = m.Env.X_PyDict_GetItem_KnownHash(m, f5, bk, f6)
	a = m.M
	if ay == 0 {
		goto aO
	}
	dz = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dz {
		q = ay
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = dz + 1
	q = ay
N:
	ga = *(*int32)(unsafe.Add(a, uint32(q)+4))
	gb = m.G21
	if ga == gb {
		goto aP
	}
	az = q
	ag = 0
	dG = b + 68
	dH = -2147483647
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ag
	dI = 0
	ah = Fn1802(m, az, dG, dH, dI)
	a = m.M
	if ag == dI {
		goto u
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dJ {
		goto u
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dK
	if dK != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
u:
	dL = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dL {
		goto O
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dM
	if dM != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
O:
	if ah == 0 {
		goto v
	}
	dN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dN {
		goto P
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dO
	if dO != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
P:
	dP = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[13])))
	bn = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[14])))
	gd = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	aA = m.Env.X_PyDict_GetItem_KnownHash(m, gc, bn, gd)
	a = m.M
	if aA == 0 {
		goto aR
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dQ {
		r = aA
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = dQ + 1
	r = aA
Q:
	gh = *(*int32)(unsafe.Add(a, uint32(r)+4))
	gi = m.G21
	if gh == gi {
		goto aS
	}
	aB = r
	ai = 0
	dX = b + 68
	dY = -2147483647
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ai
	dZ = 0
	aj = Fn1802(m, aB, dX, dY, dZ)
	a = m.M
	if ai == dZ {
		goto w
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < d0 {
		goto w
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = d1
	if d1 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
w:
	d2 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < d2 {
		goto R
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = d3
	if d3 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
R:
	if aj == 0 {
		goto x
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < d4 {
		goto S
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = d5
	if d5 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
S:
	ak = Fn2100(m, R, af)
	a = m.M
	if ak != 0 {
		goto aU
	}
	ed = 263
	ee = aj
aV:
	ef = ed
	eg = ee
	eh = ah
aW:
	z = j
	A = Q
	B = P
	C = ef
	D = R
	E = af
	F = k
	G = i
	H = eg
	I = eh
	goto b
T:
	ez = m.G1
	Fn1806(m, ez+18446, ey, ez+2056)
	a = m.M
	bq = j
	br = ew
	bs = ex
	bt = d
	bu = e
	bv = k
	bw = i
	bx = g
	by = f
	goto F
c:
	ew = S
	ex = T
	ey = U
	goto T
y:
	S = c
	T = n
	U = 247
	goto c
U:
	et = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < et {
		goto V
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = eu
	if eu != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
V:
	ev = m.G1
	Fn1806(m, ev+18446, eo, ev+2056)
	a = m.M
	bq = j
	br = em
	bs = en
	bt = ep
	bu = eq
	bv = k
	bw = i
	bx = er
	by = es
	goto F
W:
	em = c
	en = h
	eo = ek
	ep = d
	eq = e
	er = g
	es = f
	a5 = el
	goto U
a:
	z = j
	A = t
	B = s
	C = u
	D = v
	E = w
	F = k
	G = i
	H = x
	I = y
	goto b
X:
	ei = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < ei {
		s = aX
		t = aY
		u = a0
		v = a1
		w = a2
		x = a3
		y = a4
		goto a
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ej
	if ej != 0 {
		s = aX
		t = aY
		u = a0
		v = a1
		w = a2
		x = a3
		y = a4
		goto a
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
	s = aX
	t = aY
	u = a0
	v = a1
	w = a2
	x = a3
	y = a4
	goto a
r:
	S = Q
	T = P
	U = 259
	goto c
t:
	z = j
	A = Q
	B = P
	C = 260
	D = R
	E = e
	F = k
	G = i
	H = g
	I = f
	goto b
v:
	ef = 261
	eg = g
	eh = f
	goto aW
x:
	ed = 262
	ee = g
	goto aV
z:
	aC = j
	aD = Q
	aE = P
	aF = d8
	a6 = R
	aG = af
	aH = k
	aI = i
	aJ = aj
	aK = ah
	goto aB
g:
	eb = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < eb {
		S = c
		T = an
		U = ao
		goto c
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = ec
	if ec != 0 {
		S = c
		T = an
		U = ao
		goto c
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	S = c
	T = an
	U = ao
	goto c
aG:
	bM = b + 68
	bN = 0
	n = bN
	W = bN
	bb = bK
aX:
	e7 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if bb <= e7>>1 {
		goto aY
	}
	bO = bb + -1
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = bO
	e8 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	e9 = *(*int32)(unsafe.Add(a, uint32(e8+bO<<2)))
	c = e9
aZ:
	if c != 0 {
		goto a0
	}
	ew = W
	ex = n
	ey = 246
	goto T
a1:
	P = h
	Q = c
	goto aH
aY:
	fa = Fn2082(m, j)
	a = m.M
	c = fa
	goto aZ
a0:
	if W == 0 {
		goto A
	}
	bP = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bP {
		goto A
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bQ
	if bQ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
A:
	bR = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[13])))
	bc = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[15])))
	fc = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	ar = m.Env.X_PyDict_GetItem_KnownHash(m, fb, bc, fc)
	a = m.M
	if ar == 0 {
		goto a2
	}
	bS = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bS {
		l = ar
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bS + 1
	l = ar
Y:
	fg = *(*int32)(unsafe.Add(a, uint32(l)+4))
	fh = m.G21
	if fg != fh {
		goto a3
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l)+8))
	N = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bV = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bV {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bV + 1
a4:
	bW = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bW {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bW + 1
a5:
	bX = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bX {
		goto Z
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bY
	if bY != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = N
	fi = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[16])))
	if bZ == 0 {
		goto a6
	}
	b1 = b + 64
	O = bZ
	as = aR
	b2 = 1
	at = N
a7:
	b3 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b3 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = b3 + 1
a8:
	h = m.Env.PyObject_Vectorcall(m, as, b1, b2, O)
	a = m.M
	if at == 0 {
		goto B
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < b4 {
		goto B
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = b5
	if b5 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
B:
	b6 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b6 {
		goto aa
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = b7
	if b7 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aa:
	b8 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < b8 {
		goto ab
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = b9
	if b9 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
ab:
	if h == 0 {
		goto y
	}
	if n == 0 {
		goto C
	}
	ca = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ca {
		goto C
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cb
	if cb != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
C:
	cc = m.Env.PySequence_Contains(m, i, h)
	a = m.M
	if 0 <= cc {
		goto a9
	}
	S = c
	T = h
	U = 251
	goto c
a2:
	bT = m.Env.PyErr_Occurred(m)
	a = m.M
	if bT == 0 {
		goto ba
	}
	fd = m.G15
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	ff = m.Env.PyErr_GivenExceptionMatches(m, bT, fe)
	a = m.M
	if ff == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ba:
	bU = Fn1813(m, bc)
	a = m.M
	if bU == 0 {
		goto y
	}
	l = bU
	goto Y
h:
	cZ = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if cZ != 0 {
		n = h
		W = c
		bb = cZ
		goto aX
	}
	goto a1
ac:
	ch = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ch {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ch + 1
bb:
	fm = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[17])))
	fn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(fn)+72))
	if cj == 0 {
		goto bc
	}
	fo = m.T0[cj].(func(*base.Module, int32, int32) int32)(m, c, ci)
	a = m.M
	X = fo
bd:
	if X != 0 {
		goto be
	}
	am = d
	an = h
	ao = 254
	goto g
bf:
	am = l
	an = n
	ao = 247
	goto g
a6:
	cf = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cf {
		goto ad
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cg
	if cg != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ad:
	am = aR
	an = n
	ao = 247
	goto g
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bd
	fj = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[16])))
	if b0 == bd {
		goto bf
	}
	b1 = bM
	O = b0
	as = l
	b2 = -2147483648
	at = bd
	goto a7
a9:
	if cc == 1 {
		goto h
	}
	cd = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if cd <= aS {
		goto ae
	}
	if aS <= cd>>1 {
		goto ae
	}
	ce = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ce {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ce + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aS + 1
	fk = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(fk+aS<<2))) = h
	goto ac
ae:
	fl = m.Env.PyList_Append(m, i, h)
	a = m.M
	if fl != -1 {
		goto ac
	}
	S = c
	T = h
	U = 253
	goto c
bc:
	fp = m.Env.PyObject_GetAttr(m, c, ci)
	a = m.M
	X = fp
	goto bd
be:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = X
	fq = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	aT = m.Env.PyObject_VectorcallMethod(m, fr, b+64, int32(-2147483646), int32(0))
	a = m.M
	ck = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ck {
		goto af
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cl
	if cl != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
af:
	cm = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cm {
		goto ag
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cn
	if cn != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ag:
	if aT == 0 {
		s = h
		t = c
		u = 254
		v = d
		w = e
		x = g
		y = f
		goto a
	}
	co = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < co {
		goto ah
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = cp
	if cp != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
ah:
	cq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cq {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cq + 1
bh:
	fs = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[19])))
	ft = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(ft)+72))
	if cs == 0 {
		goto bi
	}
	fu = m.T0[cs].(func(*base.Module, int32, int32) int32)(m, c, cr)
	a = m.M
	Y = fu
bj:
	if Y != 0 {
		goto bk
	}
	ek = 255
	el = e
	goto W
bi:
	fv = m.Env.PyObject_GetAttr(m, c, cr)
	a = m.M
	Y = fv
	goto bj
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Y
	fw = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	aU = m.Env.PyObject_VectorcallMethod(m, fx, b+64, int32(-2147483646), int32(0))
	a = m.M
	ct = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ct {
		goto ai
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cu
	if cu != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ai:
	cv = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cv {
		goto aj
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cw
	if cw != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aj:
	if aU == 0 {
		s = h
		t = c
		u = 255
		v = d
		w = e
		x = g
		y = f
		goto a
	}
	cx = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < cx {
		goto ak
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = cy
	if cy != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
ak:
	cz = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cz {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cz + 1
bl:
	fy = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[20])))
	fz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(fz)+72))
	if cB == 0 {
		goto bm
	}
	fA = m.T0[cB].(func(*base.Module, int32, int32) int32)(m, c, cA)
	a = m.M
	Z = fA
bn:
	if Z != 0 {
		goto bo
	}
	am = f
	an = h
	ao = 256
	goto g
bm:
	fB = m.Env.PyObject_GetAttr(m, c, cA)
	a = m.M
	Z = fB
	goto bn
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Z
	fC = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	aV = m.Env.PyObject_VectorcallMethod(m, fD, b+64, int32(-2147483646), int32(0))
	a = m.M
	cC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cC {
		goto al
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cD
	if cD != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
al:
	cE = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cE {
		goto am
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cF
	if cF != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
am:
	if aV == 0 {
		s = h
		t = c
		u = 256
		v = d
		w = e
		x = g
		y = f
		goto a
	}
	cG = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < cG {
		goto an
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = cH
	if cH != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
an:
	cI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cI {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cI + 1
bp:
	fE = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[21])))
	fF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(fF)+72))
	if cK == 0 {
		goto bq
	}
	fG = m.T0[cK].(func(*base.Module, int32, int32) int32)(m, c, cJ)
	a = m.M
	aa = fG
br:
	if aa != 0 {
		goto bs
	}
	ek = 257
	el = g
	goto W
bq:
	fH = m.Env.PyObject_GetAttr(m, c, cJ)
	a = m.M
	aa = fH
	goto br
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aa
	fI = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	aW = m.Env.PyObject_VectorcallMethod(m, fJ, b+64, int32(-2147483646), int32(0))
	a = m.M
	cL = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cL {
		goto ao
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cM
	if cM != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ao:
	cN = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cN {
		goto ap
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cO
	if cO != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
ap:
	if aW == 0 {
		s = h
		t = c
		u = 257
		v = d
		w = e
		x = g
		y = f
		goto a
	}
	cP = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < cP {
		goto aq
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = cQ
	if cQ != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
aq:
	fK = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[22])))
	fL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(fL)+72))
	if cS == 0 {
		goto bt
	}
	fM = m.T0[cS].(func(*base.Module, int32, int32) int32)(m, c, cR)
	a = m.M
	ab = fM
bu:
	cT = 258
	if ab == 0 {
		s = h
		t = c
		u = cT
		v = d
		w = e
		x = g
		y = f
		goto a
	}
	cU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cU
	fO = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ab
	ac = Fn1802(m, fP, bM, -2147483647, cU)
	a = m.M
	cV = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cV {
		goto ar
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cW
	if cW != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ar:
	if ac == 0 {
		s = h
		t = c
		u = cT
		v = d
		w = e
		x = g
		y = f
		goto a
	}
	fQ = m.Env.PyList_Extend(m, j, ac)
	a = m.M
	if fQ != -1 {
		goto bv
	}
	aX = h
	aY = c
	aZ = ac
	a0 = 258
	a1 = d
	a2 = e
	a3 = g
	a4 = f
	goto X
bt:
	fN = m.Env.PyObject_GetAttr(m, c, cR)
	a = m.M
	ab = fN
	goto bu
bv:
	cX = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cX {
		goto h
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cY
	if cY != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	goto h
aI:
	c2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c2 == 0 {
		goto bw
	}
	fT = m.G15
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	fV = m.Env.PyErr_GivenExceptionMatches(m, c2, fU)
	a = m.M
	if fV == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bw:
	c3 = Fn1813(m, be)
	a = m.M
	if c3 == 0 {
		goto r
	}
	o = c3
	goto H
aJ:
	bf = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(o)+12))
	c4 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < c4 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = c4 + 1
bx:
	c5 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < c5 {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = c5 + 1
by:
	c6 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < c6 {
		goto as
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = c7
	if c7 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
as:
	av = bf
	ad = bg
	c8 = b + 64
	c9 = 2
	goto aK
aL:
	dj = m.Env.PyErr_Occurred(m)
	a = m.M
	if dj == 0 {
		goto bz
	}
	f0 = m.G15
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	f2 = m.Env.PyErr_GivenExceptionMatches(m, dj, f1)
	a = m.M
	if f2 == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bz:
	dk = Fn1813(m, bh)
	a = m.M
	if dk == 0 {
		goto t
	}
	p = dk
	goto K
aM:
	bi = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(p)+12))
	dl = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < dl {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = dl + 1
bA:
	dm = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < dm {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = dm + 1
bB:
	dn = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dn {
		goto at
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = do
	if do != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
at:
	ax = bi
	ae = bj
	dp = b + 64
	dq = 2
	goto aN
aO:
	dA = m.Env.PyErr_Occurred(m)
	a = m.M
	if dA == 0 {
		goto bC
	}
	f7 = m.G15
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	f9 = m.Env.PyErr_GivenExceptionMatches(m, dA, f8)
	a = m.M
	if f9 == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bC:
	dB = Fn1813(m, bk)
	a = m.M
	if dB == 0 {
		goto v
	}
	q = dB
	goto N
aP:
	bl = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(q)+12))
	dC = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < dC {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = dC + 1
bD:
	dD = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < dD {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = dD + 1
bE:
	dE = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dE {
		goto au
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dF
	if dF != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
au:
	az = bl
	ag = bm
	dG = b + 64
	dH = 2
	goto aQ
aR:
	dR = m.Env.PyErr_Occurred(m)
	a = m.M
	if dR == 0 {
		goto bF
	}
	ge = m.G15
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	gg = m.Env.PyErr_GivenExceptionMatches(m, dR, gf)
	a = m.M
	if gg == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bF:
	dS = Fn1813(m, bn)
	a = m.M
	if dS == 0 {
		goto x
	}
	r = dS
	goto Q
aS:
	bo = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(r)+12))
	dT = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < dT {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = dT + 1
bG:
	dU = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < dU {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = dU + 1
bH:
	dV = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dV {
		goto av
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dW
	if dW != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
av:
	aB = bo
	ai = bp
	dX = b + 64
	dY = 2
	goto aT
aU:
	al = Fn2100(m, ak, ah)
	a = m.M
	if al == 0 {
		aX = P
		aY = Q
		aZ = ak
		a0 = 263
		a1 = R
		a2 = af
		a3 = aj
		a4 = ah
		goto X
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < d6 {
		goto aw
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = d7
	if d7 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aw:
	d8 = Fn2100(m, al, aj)
	a = m.M
	if d8 == 0 {
		em = Q
		en = P
		eo = 263
		ep = R
		eq = af
		er = aj
		es = ah
		a5 = al
		goto U
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < d9 {
		goto z
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = ea
	if ea != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	goto z
}
func Fn2974(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bZ, fE, b, fF, bo, bp, b0, fG, fH, ae, ba, fI, fJ, fK, bb, b1 int32
	var af, C, b2, bc, fL, fM, fN, b3, b4, h, b5, fO, fP, b6, b7, bd int32
	var fQ, b8, D, c, bq, ap, d, j, k, i, f, e, fR, fS, b9, aq int32
	var fT, br, ca, bs, cb, cc, bt, fU, bu, bv, cd, ce, fV, fW, fX, cf int32
	var cg, ch, q, ci, cj, ck, fY, cl, ar, as, fZ, bw, cm, f0, ag, bx int32
	var cn, f1, ah, co, cp, cq, cr, cs, z, f2, f3, by, f4, f5, ct, cu int32
	var cv, cw, be, cx, cy, f6, cz, cA, f7, f8, f9, cB, cC, cD, at, au int32
	var bf, bg, cE, cF, bz, cG, cH, l, cI, ga, gb, cJ, cK, bh, cL, gc int32
	var cM, bA, cN, cO, aZ, gd, ge, gf, gg, bB, cP, cQ, cR, gh, gi, gj int32
	var bi, cS, bC, cT, cU, cV, bD, a0, a1, cW, cX, bE, r, cY, cZ, c0 int32
	var c1, gk, bF, ai, a2, c2, gl, gm, c3, c4, c5, c6, c7, o, g, c8 int32
	var c9, da, db, dc, gn, bG, gp, a3, dd, de, gq, gr, gs, df, A, gt int32
	var gu, bH, bI, dg, dh, di, dj, aj, av, dk, dl, gv, ak, dm, n, dn int32
	var do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, gw, bJ, gx, a4 int32
	var dA, dB, gy, gz, gA, dC, w, gB, dD, gC, dE, gD, gE, al, gF, gG int32
	var bK, bL, dF, dG, dH, dI, am, dJ, dK, aw, dL, gH, an, dM, x, dN int32
	var dO, dP, dQ, dR, dS, dT, dU, bM, dV, dW, dX, dY, dZ, d0, d1, d2 int32
	var d3, d4, d5, gI, d6, gJ, d7, gK, gL, p, d8, d9, ea, eb, gM, a5 int32
	var ec, ed, ee, ax, ef, gN, bN, eg, eh, ei, gO, gP, ej, ek, el, em int32
	var bj, bO, bP, en, eo, ep, gQ, eq, bQ, s, bk, t, y, gR, gS, er int32
	var gT, bR, es, bS, et, bT, eu, bU, ev, ew, gU, gV, gW, ex, ey, a6 int32
	var u, ez, eA, eB, ay, eC, eD, eE, eF, eG, v, gX, gY, eH, bl, eI int32
	var gZ, eJ, g0, g1, g2, eK, bm, eL, eM, eN, eO, eP, eQ, eR, bV, bW int32
	var bX, eS, eT, eU, eV, eW, eX, eY, eZ, e0, g3, e1, e2, g4, g5, g6 int32
	var bY, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, E, F, G, H, I int32
	var J, K, L, N, O, P, e3, Q, R, S, T, U, V, ao, W, X int32
	var Y, Z, aa, ab, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, a7, fe int32
	var ff, aJ, aK, aL, aM, aN, aO, aP, aQ, fg, fh, fi, ac, aR, aS, aT int32
	var aU, aV, aW, aX, aY, fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft int32
	var fu, fv, fw, fx, fy, fz, fA, ad, B, bn, fB, fC, fD, a8, a9 int32
	var g7 int64
	_, _, _, _, _ = fK, fN, gg, gj, g6
	bZ = 0
	fE = m.G0
	b = fE - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bZ
	fF = m.G1
	g7 = *(*int64)(unsafe.Add(a, uint32(fF)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = g7
	if l3 == bZ {
		goto O
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bo < 0 {
		goto b
	}
	if bo == 0 {
		goto O
	}
	switch l2 {
	case 0:
		goto P
	case 1:
		goto aB
	default:
	}
aC:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	bc = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bc + 17909
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bc + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bc + 95378
	fL = m.G10
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	fN = m.Env.PyErr_Format(m, fM, bc+94797, b+48)
	a = m.M
b:
	fD = m.G1
	Fn2863(m, fD+17887, 132, fD+2139)
	a = m.M
	a8 = 0
	a9 = b
f:
	m.G0 = a9 + 144
	return a8
d:
	bn = *(*int32)(unsafe.Add(a, uint32(B)+108))
	if bn == 0 {
		a8 = ad
		a9 = B
		goto f
	}
	fB = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < fB {
		a8 = ad
		a9 = B
		goto f
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = fC
	if fC != 0 {
		a8 = ad
		a9 = B
		goto f
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
	a8 = ad
	a9 = B
	goto f
aD:
	h = m.Env.PyDict_New(m)
	a = m.M
	if h != 0 {
		goto aE
	}
	fh = 137
aF:
	fi = m.G1
	Fn2863(m, fi+17887, fh, fi+2139)
	a = m.M
	ac = 0
	aR = ac
	aS = ac
	aT = ac
	aU = ac
	aV = ac
	aW = ac
	aX = ac
	aY = ac
Q:
	fj = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fj {
		goto R
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fk
	if fk != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
R:
	if h == 0 {
		goto n
	}
	fl = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fl {
		goto n
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fm
	if fm != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
n:
	if aT == 0 {
		goto o
	}
	fn = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fn {
		goto o
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = fo
	if fo != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
o:
	if aV == 0 {
		goto p
	}
	fp = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < fp {
		goto p
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = fq
	if fq != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
p:
	if aW == 0 {
		goto q
	}
	fr = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < fr {
		goto q
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = fs
	if fs != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
q:
	if aX == 0 {
		goto r
	}
	ft = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < ft {
		goto r
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = fu
	if fu != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
r:
	if aY == 0 {
		goto s
	}
	fv = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fv {
		goto s
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = fw
	if fw != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
s:
	if aR == 0 {
		goto t
	}
	fx = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < fx {
		goto t
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = fy
	if fy != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
t:
	if aU == 0 {
		ad = aS
		B = b
		goto d
	}
	fz = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < fz {
		ad = aS
		B = b
		goto d
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = fA
	if fA != 0 {
		ad = aS
		B = b
		goto d
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	ad = aS
	B = b
	goto d
aG:
	if ae == 0 {
		goto b
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < b3 {
		goto b
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = b4
	if b4 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	goto b
u:
	C = m.Env.PyDict_New(m)
	a = m.M
	if C != 0 {
		goto aD
	}
	b2 = m.G1
	Fn2863(m, b2+17887, 135, b2+2139)
	a = m.M
	ad = 0
	B = b
	goto d
O:
	if l2 != 1 {
		goto aC
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l1)))
	b1 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < b1 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = b1 + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bb
	af = bb
	goto u
P:
	fG = m.G1
	fH = Fn2959(m, l3, l1+l2<<2, b+112, b+108, l2, bo, fG+17909)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if fH < 0 {
		goto aG
	}
	if l2 != 0 {
		af = ae
		goto u
	}
	if ae != 0 {
		af = ae
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	ba = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ba + 17909
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ba + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ba + 95378
	fI = m.G10
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	fK = m.Env.PyErr_Format(m, fJ, ba+94797, b+80)
	a = m.M
	goto b
aB:
	bp = *(*int32)(unsafe.Add(a, uint32(l1)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < b0 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = b0 + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bp
	goto P
aE:
	b5 = *(*int32)(unsafe.Add(a, uint32(af)+4))
	fO = m.G30
	if b5 == fO {
		goto aJ
	}
	fP = m.G31
	if b5 != fP {
		goto aK
	}
aJ:
	b6 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < b6 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = b6 + 1
aL:
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = b7
	c = af
	bq = b7
aM:
	ap = 0
	d = ap
	j = ap
	k = ap
	i = ap
	f = ap
	e = ap
v:
	if bq != 0 {
		goto aN
	}
	fR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fS = m.G30
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if fR != fS {
		goto aO
	}
	if b9 <= aq {
		goto g
	}
	fT = *(*int32)(unsafe.Add(a, uint32(c)+12))
	br = *(*int32)(unsafe.Add(a, uint32(fT+aq<<2)))
	ca = *(*int32)(unsafe.Add(a, uint32(br)))
	if ca < 1073741824 {
		cc = ca
		bt = br
		goto S
	}
	bu = aq
	bv = br
T:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bu + 1
	l = bv
aP:
	cI = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ga = m.G31
	if cI == ga {
		goto aQ
	}
	gb = m.G30
	if cI != gb {
		goto aR
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if cJ != 2 {
		aZ = cJ
		goto U
	}
	cK = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(cK)))
	cL = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < cL {
		cM = cK
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = cL + 1
	gc = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cM = gc
aS:
	bA = *(*int32)(unsafe.Add(a, uint32(cM)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(bA)))
	if cN <= 1073741823 {
		cU = cN
		cV = bh
		bD = bA
		goto V
	}
	a0 = bh
	a1 = bA
W:
	cW = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cW {
		o = a0
		g = a1
		goto h
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cX
	if cX == 0 {
		c5 = l
		c6 = a0
		c7 = a1
		goto X
	}
	o = a0
	g = a1
h:
	if j == 0 {
		goto w
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < c8 {
		goto w
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = c9
	if c9 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
w:
	if k == 0 {
		goto x
	}
	da = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < da {
		goto x
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = db
	if db != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
x:
	dc = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[25])))
	bG = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[26])))
	gp = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	a3 = m.Env.X_PyDict_GetItem_KnownHash(m, gn, bG, gp)
	a = m.M
	if a3 == 0 {
		goto aT
	}
	dd = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < dd {
		A = a3
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = dd + 1
	A = a3
Y:
	gt = *(*int32)(unsafe.Add(a, uint32(A)+4))
	gu = m.G21
	if gt == gu {
		goto aU
	}
	aj = 0
	av = A
	dk = -2147483648
	dl = b + 116
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aj
	gv = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[27])))
	if ak == 0 {
		du = aj
		dv = av
		goto aW
	}
	dm = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dm {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = dm + 1
aX:
	n = m.Env.PyObject_Vectorcall(m, av, dl, dk, ak)
	a = m.M
	if aj == 0 {
		goto y
	}
	dn = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dn {
		goto y
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = do
	if do != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
y:
	dp = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dp {
		goto Z
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dq
	if dq != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
Z:
	dr = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dr {
		goto aa
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = ds
	if ds != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aa:
	if n != 0 {
		goto aY
	}
	dt = 0
	du = dt
	dv = dt
aW:
	dw = 0
	dY = du
	dZ = dv
	d0 = 139
	d1 = dw
	d2 = dw
	d3 = i
aZ:
	Q = d
	R = dY
	S = dZ
	T = 0
	U = o
	V = d0
	ao = c
	W = d1
	X = d2
	Y = g
	Z = d3
	aa = f
	ab = e
i:
	e4 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < e4 {
		goto ab
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = e5
	if e5 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
ab:
	if T == 0 {
		goto z
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < e6 {
		goto z
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = e7
	if e7 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
z:
	if S == 0 {
		goto A
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < e8 {
		goto A
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = e9
	if e9 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
A:
	if R == 0 {
		goto B
	}
	fa = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fa {
		goto B
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fb
	if fb != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
B:
	if W == 0 {
		goto C
	}
	fc = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fc {
		goto C
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fd
	if fd != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
C:
	a7 = 0
	if X == a7 {
		aJ = Q
		aK = U
		aL = V
		aM = a7
		aN = Y
		aO = Z
		aP = aa
		aQ = ab
		goto e
	}
	fe = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fe {
		aJ = Q
		aK = U
		aL = V
		aM = a7
		aN = Y
		aO = Z
		aP = aa
		aQ = ab
		goto e
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ff
	if ff != 0 {
		aJ = Q
		aK = U
		aL = V
		aM = a7
		aN = Y
		aO = Z
		aP = aa
		aQ = ab
		goto e
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	aJ = Q
	aK = U
	aL = V
	aM = a7
	aN = Y
	aO = Z
	aP = aa
	aQ = ab
e:
	fg = m.G1
	Fn2863(m, fg+17887, aL, fg+2139)
	a = m.M
	aR = aJ
	aS = 0
	aT = aK
	aU = aM
	aV = aN
	aW = aO
	aX = aP
	aY = aQ
	goto Q
a:
	e3 = 0
	Q = E
	R = e3
	S = e3
	T = F
	U = G
	V = H
	ao = I
	W = J
	X = K
	Y = L
	Z = N
	aa = O
	ab = P
	goto i
c:
	E = az
	F = 0
	G = aA
	H = aB
	I = aC
	J = aD
	K = aE
	L = aF
	N = aG
	O = aH
	P = aI
	goto a
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = -1
	bd = m.Env.PyObject_GetIter(m, af)
	a = m.M
	if bd == 0 {
		fh = 138
		goto aF
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(fQ)+112))
	if b8 != 0 {
		c = bd
		bq = b8
		goto aM
	}
	D = 0
	az = D
	aA = D
	aB = 138
	aC = bd
	aD = D
	aE = D
	aF = D
	aG = D
	aH = D
	aI = D
	goto c
ac:
	eZ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eZ {
		goto ad
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = e0
	if e0 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ad:
	g3 = Fn2964(m)
	a = m.M
	if g3 != 0 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = eY
	e1 = m.G1
	if ai != 0 {
		goto a1
	}
	e2 = 24961
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e1 + e2
	g4 = m.G24
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	g6 = m.Env.PyErr_Format(m, g5, e1+48057, b+32)
	a = m.M
a0:
	bY = 0
	Q = d
	R = bY
	S = ai
	T = bY
	U = j
	V = bE
	ao = c
	W = 0
	X = bY
	Y = k
	Z = i
	aa = f
	ab = e
	goto i
ae:
	eX = 0
	az = d
	aA = o
	aB = 139
	aC = c
	aD = eX
	aE = eX
	aF = g
	aG = i
	aH = f
	aI = e
	goto c
af:
	az = d
	aA = o
	aB = eV
	aC = c
	aD = eW
	aE = 0
	aF = g
	aG = n
	aH = f
	aI = e
	goto c
ag:
	eV = 140
	eW = 0
	goto af
ah:
	E = eS
	F = eT
	G = o
	H = eU
	I = c
	J = a5
	K = 0
	L = g
	N = n
	O = x
	P = p
	goto a
D:
	E = u
	F = s
	G = o
	H = bV
	I = c
	J = bW
	K = bX
	L = g
	N = n
	O = x
	P = p
	goto a
a3:
	bV = eQ
	bW = eR
	bX = 0
	goto D
g:
	cg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cg {
		goto ai
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ch
	if ch != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ai:
	q = m.Env.PyList_New(m, int32(0))
	a = m.M
	if q != 0 {
		goto a4
	}
	aJ = d
	aK = j
	aL = 153
	aM = 0
	aN = k
	aO = i
	aP = f
	aQ = e
	goto e
aN:
	cd = m.T0[bq].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if cd != 0 {
		l = cd
		goto aP
	}
	ce = m.Env.PyErr_Occurred(m)
	a = m.M
	if ce == 0 {
		goto g
	}
	fV = m.G25
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	fX = Fn2885(m, ce, fW)
	a = m.M
	if fX != 0 {
		goto a5
	}
	cf = 0
	az = d
	aA = j
	aB = 138
	aC = c
	aD = cf
	aE = cf
	aF = k
	aG = i
	aH = f
	aI = e
	goto c
S:
	*(*int32)(unsafe.Add(a, uint32(bt))) = cc + 1
	fU = *(*int32)(unsafe.Add(a, uint32(b)+136))
	bu = fU
	bv = bt
	goto T
aO:
	if b9 <= aq {
		goto g
	}
	bs = *(*int32)(unsafe.Add(a, uint32(c+16+aq<<2)))
	cb = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < cb {
		bu = aq
		bv = bs
		goto T
	}
	cc = cb
	bt = bs
	goto S
a5:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto g
a4:
	ci = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ci
	cj = m.Env.PyDict_Size(m, h)
	a = m.M
	ck = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ck {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ck + 1
a6:
	fY = m.Env.PyDict_Size(m, h)
	a = m.M
	if cj != fY {
		cz = ci
		cA = 0
		goto a7
	}
	cl = 0
	ar = cl
	as = cl
a8:
	fZ = m.Env.PyDict_Next(m, h, b+136, b+112, b+140)
	a = m.M
	if fZ == 0 {
		goto a9
	}
	bw = *(*int32)(unsafe.Add(a, uint32(b)+112))
	cm = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < cm {
		ag = bw
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = cm + 1
	f0 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	ag = f0
ba:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+140))
	cn = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < cn {
		ah = bx
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = cn + 1
	f1 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	ah = f1
bb:
	if ar == 0 {
		goto E
	}
	co = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < co {
		goto E
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = cp
	if cp != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
E:
	if as == 0 {
		goto F
	}
	cq = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cq {
		goto F
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cr
	if cr != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
F:
	cs = 154
	z = m.Env.PyDict_New(m)
	a = m.M
	if z == 0 {
		cB = ah
		cC = ag
		cD = cs
		goto bc
	}
	f2 = m.Env.PyDict_SetItem(m, z, ag, ah)
	a = m.M
	if f2 < 0 {
		at = ah
		au = ag
		bf = cs
		bg = z
		goto aj
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(q)+16))
	by = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if f3 <= by {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = by + 1
	f4 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(f4+by<<2))) = z
be:
	f6 = m.Env.PyDict_Size(m, h)
	a = m.M
	if cj == f6 {
		ar = ag
		as = ah
		goto a8
	}
	cz = ah
	cA = ag
a7:
	f7 = m.G1
	f8 = m.G6
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	m.Env.PyErr_SetString(m, f9, f7+42663)
	a = m.M
	cB = cz
	cC = cA
	cD = 154
bc:
	at = cB
	au = cC
	bf = cD
	bg = 0
aj:
	if au == 0 {
		goto G
	}
	cE = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cE {
		goto G
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = cF
	if cF != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
G:
	bz = 0
	if at == bz {
		goto H
	}
	cG = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cG {
		goto H
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = cH
	if cH != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	E = d
	F = h
	G = j
	H = bf
	I = q
	J = bz
	K = bg
	L = k
	N = i
	O = f
	P = e
	goto a
a9:
	cv = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cv {
		goto ak
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cw
	if cw != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ak:
	Fn2844(m, ar)
	a = m.M
	Fn2844(m, as)
	a = m.M
	be = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if be != 0 {
		goto bf
	}
	aJ = d
	aK = j
	aL = 156
	aM = q
	aN = k
	aO = i
	aP = f
	aQ = e
	goto e
bd:
	f5 = m.Env.PyList_Append(m, q, z)
	a = m.M
	ct = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ct {
		goto al
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cu
	if cu != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
al:
	if f5 == 0 {
		goto be
	}
	at = ah
	au = ag
	bf = 153
	bg = z
	goto aj
bf:
	cx = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cx {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = cx + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(be)+16)) = C
	cy = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cy {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = cy + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(be)+20)) = q
	aR = d
	aS = be
	aT = j
	aU = q
	aV = k
	aW = i
	aX = f
	aY = e
	goto Q
H:
	E = d
	F = h
	G = j
	H = bf
	I = q
	J = bz
	K = bg
	L = k
	N = i
	O = f
	P = e
	goto a
X:
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
	o = c6
	g = c7
	goto h
bi:
	c0 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < c0 {
		goto am
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = c1
	if c1 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
am:
	gk = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(gk)+112))
	ai = m.T0[bF].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if ai != 0 {
		goto bj
	}
	eY = 0
	goto ac
an:
	cZ = 0
	E = d
	F = l
	G = j
	H = cY
	I = c
	J = cZ
	K = cZ
	L = k
	N = i
	O = f
	P = e
	goto a
aR:
	bE = 138
	r = m.Env.PyObject_GetIter(m, l)
	a = m.M
	if r != 0 {
		goto bi
	}
	cY = bE
	goto an
V:
	*(*int32)(unsafe.Add(a, uint32(bD))) = cU + 1
	a0 = cV
	a1 = bD
	goto W
bk:
	bi = *(*int32)(unsafe.Add(a, uint32(l)+16))
	cS = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < cS {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = cS + 1
bl:
	bC = *(*int32)(unsafe.Add(a, uint32(l)+20))
	cT = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741824 <= cT {
		a0 = bi
		a1 = bC
		goto W
	}
	cU = cT
	cV = bi
	bD = bC
	goto V
U:
	if aZ < 3 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	gd = m.G1
	ge = m.G24
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	gg = m.Env.PyErr_Format(m, gf, gd+94881, b)
	a = m.M
	cY = 138
	goto an
aQ:
	cO = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if cO == 2 {
		goto bk
	}
	aZ = cO
	goto U
bm:
	bB = 0
	cP = 138
	if !(bB <= aZ) {
		E = d
		F = l
		G = j
		H = cP
		I = c
		J = bB
		K = 0
		L = k
		N = i
		O = f
		P = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aZ
	cQ = m.G1
	if aZ == 1 {
		goto bn
	}
	cR = 24961
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cQ + cR
	gh = m.G24
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	gj = m.Env.PyErr_Format(m, gi, cQ+48057, b+16)
	a = m.M
	E = d
	F = l
	G = j
	H = cP
	I = c
	J = bB
	K = 0
	L = k
	N = i
	O = f
	P = e
	goto a
bn:
	cR = 95378
	goto bo
bj:
	a2 = m.T0[bF].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if a2 == 0 {
		eY = 1
		goto ac
	}
	c2 = 0
	gl = m.T0[bF].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	gm = Fn2961(m, gl, 2)
	a = m.M
	if !(c2 <= gm) {
		Q = d
		R = a2
		S = ai
		T = 0
		U = j
		V = bE
		ao = c
		W = r
		X = c2
		Y = k
		Z = i
		aa = f
		ab = e
		goto i
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < c3 {
		o = ai
		g = a2
		goto h
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = c4
	if c4 != 0 {
		o = ai
		g = a2
		goto h
	}
	c5 = r
	c6 = ai
	c7 = a2
	goto X
aT:
	de = m.Env.PyErr_Occurred(m)
	a = m.M
	if de == 0 {
		goto bp
	}
	gq = m.G15
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	gs = m.Env.PyErr_GivenExceptionMatches(m, de, gr)
	a = m.M
	if gs == 0 {
		goto ae
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bp:
	df = Fn2866(m, bG)
	a = m.M
	if df == 0 {
		goto ae
	}
	A = df
	goto Y
aU:
	bH = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(A)+12))
	dg = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < dg {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = dg + 1
bq:
	dh = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < dh {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = dh + 1
br:
	di = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < di {
		goto ao
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dj
	if dj != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ao:
	aj = bI
	av = bH
	dk = 1
	dl = b + 112
	goto aV
bs:
	if f == 0 {
		goto I
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < d4 {
		goto I
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = d5
	if d5 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
I:
	gI = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[28])))
	gJ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(gJ)+72))
	if d7 == 0 {
		goto bt
	}
	gK = m.T0[d7].(func(*base.Module, int32, int32) int32)(m, n, d6)
	a = m.M
	p = gK
bu:
	if p != 0 {
		goto bv
	}
	d8 = 0
	az = d
	aA = o
	aB = 145
	aC = c
	aD = d8
	aE = d8
	aF = g
	aG = n
	aH = x
	aI = e
	goto c
aY:
	if i == 0 {
		goto J
	}
	dx = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dx {
		goto J
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dy
	if dy != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
J:
	dz = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[25])))
	bJ = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[29])))
	gx = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	a4 = m.Env.X_PyDict_GetItem_KnownHash(m, gw, bJ, gx)
	a = m.M
	if a4 == 0 {
		goto bw
	}
	dA = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < dA {
		w = a4
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = dA + 1
	w = a4
ap:
	gB = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[30])))
	gC = *(*int32)(unsafe.Add(a, uint32(n)+4))
	dE = *(*int32)(unsafe.Add(a, uint32(gC)+72))
	if dE == 0 {
		goto bx
	}
	gD = m.T0[dE].(func(*base.Module, int32, int32) int32)(m, n, dD)
	a = m.M
	al = gD
by:
	if al != 0 {
		goto bz
	}
	eV = 141
	eW = w
	goto af
bw:
	dB = m.Env.PyErr_Occurred(m)
	a = m.M
	if dB == 0 {
		goto bA
	}
	gy = m.G15
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	gA = m.Env.PyErr_GivenExceptionMatches(m, dB, gz)
	a = m.M
	if gA == 0 {
		goto ag
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bA:
	dC = Fn2866(m, bJ)
	a = m.M
	if dC == 0 {
		goto ag
	}
	w = dC
	goto ap
bx:
	gE = m.Env.PyObject_GetAttr(m, n, dD)
	a = m.M
	al = gE
	goto by
bz:
	gF = *(*int32)(unsafe.Add(a, uint32(w)+4))
	gG = m.G21
	if gF == gG {
		goto bB
	}
	am = 0
	dJ = -2147483647
	dK = b + 112 | 4
	aw = w
bC:
	dL = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dL
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dL
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = am
	gH = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[31])))
	if an == 0 {
		dV = al
		dW = am
		dX = aw
		goto bD
	}
	dM = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dM {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = dM + 1
bE:
	x = m.Env.PyObject_Vectorcall(m, aw, dK, dJ, an)
	a = m.M
	if am == 0 {
		goto K
	}
	dN = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dN {
		goto K
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dO
	if dO != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
K:
	dP = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dP {
		goto aq
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dQ
	if dQ != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aq:
	dR = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dR {
		goto ar
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dS
	if dS != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
ar:
	dT = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dT {
		goto as
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dU
	if dU != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
as:
	if x != 0 {
		goto bs
	}
	bM = 0
	dV = bM
	dW = bM
	dX = bM
bD:
	dY = dV
	dZ = dW
	d0 = 140
	d1 = dX
	d2 = 0
	d3 = n
	goto aZ
bB:
	bK = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(w)+12))
	dF = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < dF {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = dF + 1
bF:
	dG = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < dG {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = dG + 1
bG:
	dH = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dH {
		goto at
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dI
	if dI != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
at:
	am = bL
	dJ = 2
	dK = b + 112
	aw = bK
	goto bC
bt:
	gL = m.Env.PyObject_GetAttr(m, n, d6)
	a = m.M
	p = gL
	goto bu
bv:
	if e == 0 {
		goto L
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < d9 {
		goto L
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ea
	if ea != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
L:
	eb = 0
	gM = m.Env.PyDict_SetItem(m, C, p, x)
	a = m.M
	if eb <= gM {
		goto bH
	}
	bO = 146
	bP = eb
au:
	en = bO
	eo = bP
	ep = 0
bI:
	az = d
	aA = o
	aB = en
	aC = c
	aD = eo
	aE = ep
	aF = g
	aG = n
	aH = x
	aI = p
	goto c
M:
	t = d
	y = bQ
j:
	if bk != 0 {
		goto bJ
	}
	gR = *(*int32)(unsafe.Add(a, uint32(s)+4))
	gS = m.G30
	er = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if gR != gS {
		goto bK
	}
	if er <= y {
		goto k
	}
	gT = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bR = *(*int32)(unsafe.Add(a, uint32(gT+y<<2)))
	es = *(*int32)(unsafe.Add(a, uint32(bR)))
	if es < 1073741824 {
		bT = bR
		eu = es
		goto av
	}
	bU = bR
aw:
	a6 = y + 1
	u = bU
bL:
	if t == 0 {
		goto N
	}
	ez = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ez {
		goto N
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eA
	if eA != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
N:
	eB = 151
	ay = Fn2975(m, h, p)
	a = m.M
	if ay == 0 {
		eQ = eB
		eR = a5
		goto ax
	}
	eC = 0
	eD = m.Env.PySequence_Contains(m, ay, u)
	a = m.M
	if eC <= eD {
		goto bM
	}
	bV = eB
	bW = ay
	bX = eC
	goto D
bN:
	gQ = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	eq = *(*int32)(unsafe.Add(a, uint32(gQ)+112))
	if eq == 0 {
		eS = d
		eT = bj
		eU = em
		goto ah
	}
	bQ = -1
	s = bj
	bk = eq
	goto M
bH:
	a5 = 0
	ec = m.Env.PyDict_Contains(m, h, p)
	a = m.M
	if !(a5 <= ec) {
		bO = 148
		bP = a5
		goto au
	}
	if ec != 0 {
		goto l
	}
	ed = 149
	ee = 0
	ax = m.Env.PyList_New(m, ee)
	a = m.M
	if ax != 0 {
		goto bO
	}
	en = ed
	eo = 0
	ep = ee
	goto bI
l:
	ei = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gO = m.G30
	if ei == gO {
		goto bP
	}
	gP = m.G31
	if ei != gP {
		goto bQ
	}
bP:
	ej = 0
	ek = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ek {
		bQ = ej
		s = g
		bk = ej
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ek + 1
	el = 0
	bQ = el
	s = g
	bk = el
	goto M
bO:
	ef = 0
	gN = m.Env.PyDict_SetItem(m, h, p, ax)
	a = m.M
	if !(ef <= gN) {
		bN = 0
		Q = d
		R = bN
		S = ef
		T = ax
		U = o
		V = ed
		ao = c
		W = bN
		X = bN
		Y = g
		Z = n
		aa = x
		ab = p
		goto i
	}
	eg = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < eg {
		goto l
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = eh
	if eh != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	goto l
bQ:
	em = 150
	bj = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if bj != 0 {
		goto bN
	}
	bO = em
	bP = a5
	goto au
k:
	ex = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ex {
		d = t
		j = o
		k = g
		i = n
		f = x
		e = p
		goto v
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ey
	if ey != 0 {
		d = t
		j = o
		k = g
		i = n
		f = x
		e = p
		goto v
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	d = t
	j = o
	k = g
	i = n
	f = x
	e = p
	goto v
bJ:
	ev = m.T0[bk].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	if ev != 0 {
		a6 = y
		u = ev
		goto bL
	}
	ew = m.Env.PyErr_Occurred(m)
	a = m.M
	if ew == 0 {
		goto k
	}
	gU = m.G25
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	gW = Fn2885(m, ew, gV)
	a = m.M
	if gW != 0 {
		goto bR
	}
	eS = t
	eT = s
	eU = 150
	goto ah
av:
	*(*int32)(unsafe.Add(a, uint32(bT))) = eu + 1
	bU = bT
	goto aw
bK:
	if er <= y {
		goto k
	}
	bS = *(*int32)(unsafe.Add(a, uint32(s+16+y<<2)))
	et = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < et {
		bU = bS
		goto aw
	}
	bT = bS
	eu = et
	goto av
bR:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
ax:
	goto a3
bM:
	eE = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < eE {
		goto ay
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = eF
	if eF != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
ay:
	if eD != 0 {
		t = u
		y = a6
		goto j
	}
	eG = 152
	v = Fn2975(m, h, p)
	a = m.M
	if v == 0 {
		eQ = eG
		eR = 0
		goto ax
	}
	gX = *(*int32)(unsafe.Add(a, uint32(v)+4))
	gY = m.G30
	if gX != gY {
		goto bS
	}
	eH = *(*int32)(unsafe.Add(a, uint32(v)+16))
	bl = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if eH <= bl {
		goto az
	}
	if bl <= eH>>1 {
		goto az
	}
	eI = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eI {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = eI + 1
bT:
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = bl + 1
	gZ = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*int32)(unsafe.Add(a, uint32(gZ+bl<<2))) = u
m:
	eO = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eO {
		t = u
		y = a6
		goto j
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eP
	if eP != 0 {
		t = u
		y = a6
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	t = u
	y = a6
	goto j
bU:
	eM = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < eM {
		goto m
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = eN
	if eN != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
	goto m
aA:
	bV = eG
	bW = v
	bX = eL
	goto D
bS:
	g1 = m.G1
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = v
	eK = 0
	bm = m.Env.PyObject_VectorcallMethod(m, g2, b+112, int32(-2147483646), eK)
	a = m.M
	if bm != 0 {
		goto bU
	}
	eL = eK
	goto aA
az:
	eJ = 0
	g0 = m.Env.PyList_Append(m, v, u)
	a = m.M
	if g0 < eJ {
		eL = eJ
		goto aA
	}
	goto m
a1:
	e2 = 95378
	goto a2
}
func Fn5039(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ge, b, cs, gf, bA, ct, bU, cu, bV, cv, gg, gh, bW, cw, bX, cx int32
	var bB, gi, gj, gk, gl, gm, cy, bY, bZ, cz, gn, cA, cB, b0, al, am int32
	var gp, gq, gr, gs, cC, gt, cD, an, ao, gu, cE, gv, gw, g, cF, gx int32
	var cG, gy, cH, gz, gA, s, t, gB, cI, gC, cJ, gD, gE, h, aS, gF int32
	var cK, gG, cL, gH, gI, d, bC, cM, gJ, b1, gK, aT, cN, cO, gL, gM int32
	var gN, cP, w, gO, cQ, gP, cR, gQ, gR, x, cS, cT, cU, gS, gT, b2 int32
	var b3, cV, cW, cX, cY, cZ, ap, aU, c0, c, c1, c2, c3, c4, aq, gU int32
	var c5, c6, gV, gW, gX, gY, c7, gZ, c8, c9, b4, e, da, g0, b5, g1 int32
	var aV, db, dc, g2, g3, g4, dd, y, g5, de, g6, df, g7, g8, j, dg int32
	var dh, di, dj, R, dk, dl, dm, dn, do, ar, as, dp, dq, dr, ds, dt int32
	var aW, bD, g9, ha, b6, b7, du, dv, dw, dx, aX, at, dy, dz, dA, dB int32
	var dC, dD, dE, dF, dG, dH, dI, b8, dJ, au, dK, S, dL, dM, dN, dO int32
	var av, i, dP, dQ, dR, dS, dT, dU, hb, b9, hc, aY, dV, dW, hd, he int32
	var hf, dX, z, hg, dY, hh, dZ, hi, hj, A, d0, d1, hk, hl, ca, cb int32
	var d2, d3, d4, d5, aw, aZ, d6, d7, f, d8, d9, ea, eb, hm, ec, ed int32
	var hn, ho, hp, hq, hr, ee, cc, ef, hs, cd, ht, a0, eg, eh, hu, hv int32
	var hw, ei, B, hx, ej, hy, ek, hz, hA, u, ce, el, em, en, a1, hB int32
	var hC, cf, cg, eo, ep, eq, er, a2, ax, es, et, eu, ev, ew, ex, ey int32
	var ez, eA, eB, hD, ch, hE, a3, eC, eD, hF, hG, hH, eE, C, hI, eF int32
	var hJ, eG, hK, hL, k, eH, eI, eJ, eK, T, eL, ay, eM, a4, eN, eO int32
	var hM, hN, ci, cj, eP, eQ, eR, eS, az, eT, eU, a5, eV, eW, eX, eY int32
	var eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8, e9, ck, cl, cm, cn, co int32
	var fa, fb, fc, fd, fe, ff, fg, fh, fi, cp, fj, fk, fl, fm, cq, l int32
	var n, o, p, q, r, fn, aA, aB, aC, aD, aE, aF, fo, bE, fp, v int32
	var D, E, F, G, H, I, J, K, L, N, O, P, fq, fr, fs, ft int32
	var fu, fv, fw, fx, fy, fz, fA, fB, fC, fD, fE, fF, aG, aH, aI, aJ int32
	var aK, aL, aM, aN, aO, aP, aQ, aR, a6, a7, a8, a9, ba, bb, bc, bd int32
	var be, bf, bg, bh, fG, fH, bi, bj, bk, bl, bm, U, bn, bo, V, bp int32
	var bq, fI, fJ, fK, fL, bF, bG, bH, bI, bJ, bK, bL, bM, bN, fM, fN int32
	var br, bs, bt, bu, bv, bO, bw, bx, fO, cr, W, X, Y, Z, aa, ab int32
	var ac, ad, fP, fQ, ae, af, ag, ah, ai, aj, ak, fR, fS, fT, fU, fV int32
	var fW, fX, fY, fZ, f0, f1, f2, f3, f4, Q, bP, f5, f6, bQ, f7, f8 int32
	var by, bR, hO, hP, hQ, bS, f9, ga, bT, gb, gc, gd, bz int32
	var hR int64
	var hS, hT float64
	_, _ = gk, hQ
	ge = m.G0
	b = ge - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	cs = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gf
	hR = *(*int64)(unsafe.Add(a, uint32(cs)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hR
	if l3 == 0 {
		goto H
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bA < 0 {
		goto d
	}
	if bA == 0 {
		goto H
	}
	ct = l1 + l2<<2
	switch l2 {
	case 0:
		goto ay
	case 1:
		goto I
	case 2:
		goto az
	default:
	}
aA:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	bB = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bB + 65550
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bB + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bB + 24961
	gi = m.G10
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	gk = m.Env.PyErr_Format(m, gj, bB+94797, b)
	a = m.M
e:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bT == 0 {
		goto l
	}
	gb = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < gb {
		goto l
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = gc
	if gc != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
l:
	gd = m.G1
	Fn4859(m, gd+65531, 794, gd+1878)
	a = m.M
	bz = 0
f:
	m.G0 = b + 80
	return bz
d:
	bS = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bS == 0 {
		goto e
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < f9 {
		goto e
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = ga
	if ga != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = by
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	bR = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bR + 65550
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bR + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bR + 24961
	hO = m.G10
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	hQ = m.Env.PyErr_Format(m, hP, bR+94797, b+32)
	a = m.M
	goto d
aB:
	by = al + 2
	goto b
aC:
	by = al + 3
	goto b
g:
	gt = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[35])))
	an = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+56))
	gu = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(gu)+72))
	if cE == 0 {
		goto aD
	}
	gv = m.T0[cE].(func(*base.Module, int32, int32) int32)(m, ao, cD)
	a = m.M
	g = gv
aE:
	if g != 0 {
		goto aF
	}
	cF = m.G1
	Fn4859(m, cF+65531, 796, cF+1878)
	a = m.M
	Q = 0
h:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bP == 0 {
		goto m
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < f5 {
		goto m
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = f6
	if f6 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
m:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bQ == 0 {
		bz = Q
		goto f
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < f7 {
		bz = Q
		goto f
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = f8
	if f8 != 0 {
		bz = Q
		goto f
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
	bz = Q
	goto f
J:
	cy = (2 - l2) & 3
	if cy == 0 {
		b0 = l2
		goto aG
	}
	bY = l2
	bZ = b + 56 + l2<<2
	cz = cy
aH:
	gn = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if gn == 0 {
		by = bY
		goto b
	}
	cA = bY + 1
	cB = cz + -1
	if cB != 0 {
		bY = cA
		bZ = bZ + 4
		cz = cB
		goto aH
	}
	b0 = cA
aG:
	if uint32(l2+1) < 3 {
		goto g
	}
	al = b0
	am = b + 56 + b0<<2
aI:
	gp = *(*int32)(unsafe.Add(a, uint32(am)))
	if gp == 0 {
		by = al
		goto b
	}
	gq = *(*int32)(unsafe.Add(a, uint32(am+4)))
	if gq != 0 {
		goto aJ
	}
	by = al + 1
	goto b
ay:
	gl = m.G1
	gm = Fn4959(m, l3, ct, b+64, b+56, l2, bA, gl+65550)
	a = m.M
	if gm < 0 {
		goto d
	}
	goto J
H:
	if l2 != 2 {
		goto aA
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l1)))
	cw = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < cw {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = cw + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < cx {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = cx + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bX
	goto g
I:
	bV = *(*int32)(unsafe.Add(a, uint32(l1)))
	cv = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < cv {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = cv + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bV
	gg = m.G1
	gh = Fn4959(m, l3, ct, b+64, b+56, l2, bA, gg+65550)
	a = m.M
	if gh < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto J
az:
	bU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < cu {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = cu + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bU
	goto I
aJ:
	gr = *(*int32)(unsafe.Add(a, uint32(am+8)))
	if gr == 0 {
		goto aB
	}
	gs = *(*int32)(unsafe.Add(a, uint32(am+12)))
	if gs == 0 {
		goto aC
	}
	cC = al + 4
	if cC != 2 {
		al = cC
		am = am + 16
		goto aI
	}
	goto g
aD:
	gw = m.Env.PyObject_GetAttr(m, ao, cD)
	a = m.M
	g = gw
	goto aE
aF:
	gx = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[36])))
	gy = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(gy)+72))
	if cH == 0 {
		goto aO
	}
	gz = m.T0[cH].(func(*base.Module, int32, int32) int32)(m, ao, cG)
	a = m.M
	s = gz
aP:
	if s != 0 {
		goto aQ
	}
	t = 0
	D = t
	E = t
	F = t
	G = g
	H = t
	I = t
	J = t
	K = 796
	L = t
	N = t
	O = t
	P = t
c:
	fq = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fq {
		aG = D
		aH = E
		aI = F
		aJ = H
		aK = I
		aL = J
		aM = 0
		aN = K
		aO = L
		aP = N
		aQ = O
		aR = P
		goto i
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fr
	fs = 0
	if fr != 0 {
		aG = D
		aH = E
		aI = F
		aJ = H
		aK = I
		aL = J
		aM = fs
		aN = K
		aO = L
		aP = N
		aQ = O
		aR = P
		goto i
	}
	ft = D
	fu = E
	fv = F
	fw = G
	fx = H
	fy = I
	fz = J
	fA = fs
	fB = K
	fC = L
	fD = N
	fE = O
	fF = P
aR:
	m.Env.X_Py_Dealloc(m, fw)
	a = m.M
	aG = ft
	aH = fu
	aI = fv
	aJ = fx
	aK = fy
	aL = fz
	aM = fA
	aN = fB
	aO = fC
	aP = fD
	aQ = fE
	aR = fF
i:
	if aI == 0 {
		bi = aG
		bj = aH
		bk = aJ
		bl = aK
		bm = aL
		U = aM
		bn = aN
		bo = aO
		V = aP
		bp = aQ
		bq = aR
		goto n
	}
	a6 = aG
	a7 = aH
	a8 = aI
	a9 = aJ
	ba = aK
	bb = aL
	bc = aM
	bd = aN
	be = aO
	bf = aP
	bg = aQ
	bh = aR
K:
	fG = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < fG {
		bi = a6
		bj = a7
		bk = a9
		bl = ba
		bm = bb
		U = bc
		bn = bd
		bo = be
		V = bf
		bp = bg
		bq = bh
		goto n
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = fH
	if fH != 0 {
		bi = a6
		bj = a7
		bk = a9
		bl = ba
		bm = bb
		U = bc
		bn = bd
		bo = be
		V = bf
		bp = bg
		bq = bh
		goto n
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
	bi = a6
	bj = a7
	bk = a9
	bl = ba
	bm = bb
	U = bc
	bn = bd
	bo = be
	V = bf
	bp = bg
	bq = bh
n:
	if V == 0 {
		goto o
	}
	fI = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fI {
		goto o
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fJ
	if fJ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
o:
	if U == 0 {
		goto p
	}
	fK = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fK {
		goto p
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fL
	if fL != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
p:
	if bo == 0 {
		br = bi
		bs = bj
		bt = bk
		bu = bl
		bv = bm
		bO = bn
		bw = bp
		bx = bq
		goto q
	}
	bF = bi
	bG = bj
	bH = bk
	bI = bl
	bJ = bm
	bK = bn
	bL = bo
	bM = bp
	bN = bq
aS:
	fM = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < fM {
		br = bF
		bs = bG
		bt = bH
		bu = bI
		bv = bJ
		bO = bK
		bw = bM
		bx = bN
		goto q
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = fN
	if fN != 0 {
		br = bF
		bs = bG
		bt = bH
		bu = bI
		bv = bJ
		bO = bK
		bw = bM
		bx = bN
		goto q
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
	br = bF
	bs = bG
	bt = bH
	bu = bI
	bv = bJ
	bO = bK
	bw = bM
	bx = bN
q:
	fO = m.G1
	Fn4859(m, fO+65531, bO, fO+1878)
	a = m.M
	cr = 0
	if bv == cr {
		ae = br
		af = bs
		ag = bt
		ah = bu
		ai = cr
		aj = bw
		ak = bx
		goto r
	}
	W = br
	X = bs
	Y = bt
	Z = bu
	aa = bv
	ab = cr
	ac = bw
	ad = bx
j:
	fP = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fP {
		ae = W
		af = X
		ag = Y
		ah = Z
		ai = ab
		aj = ac
		ak = ad
		goto r
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fQ
	if fQ != 0 {
		ae = W
		af = X
		ag = Y
		ah = Z
		ai = ab
		aj = ac
		ak = ad
		goto r
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	ae = W
	af = X
	ag = Y
	ah = Z
	ai = ab
	aj = ac
	ak = ad
r:
	if s == 0 {
		goto s
	}
	fR = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fR {
		goto s
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fS
	if fS != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	if ag == 0 {
		goto t
	}
	fT = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < fT {
		goto t
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = fU
	if fU != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
t:
	if af == 0 {
		goto u
	}
	fV = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < fV {
		goto u
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = fW
	if fW != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
u:
	if ae == 0 {
		goto v
	}
	fX = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fX {
		goto v
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = fY
	if fY != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
v:
	if ak == 0 {
		goto w
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < fZ {
		goto w
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = f0
	if f0 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
w:
	if aj == 0 {
		goto x
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < f1 {
		goto x
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = f2
	if f2 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
x:
	if ah == 0 {
		Q = ai
		goto h
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < f3 {
		Q = ai
		goto h
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = f4
	if f4 != 0 {
		Q = ai
		goto h
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	Q = ai
	goto h
aO:
	gA = m.Env.PyObject_GetAttr(m, ao, cG)
	a = m.M
	s = gA
	goto aP
aQ:
	gB = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[35])))
	gC = *(*int32)(unsafe.Add(a, uint32(an)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(gC)+72))
	if cJ == 0 {
		goto aT
	}
	gD = m.T0[cJ].(func(*base.Module, int32, int32) int32)(m, an, cI)
	a = m.M
	h = gD
aU:
	if h != 0 {
		goto aV
	}
	aS = 0
	l = aS
	n = aS
	o = 797
	p = aS
	q = aS
	r = aS
a:
	fn = m.G1
	Fn4859(m, fn+65531, o, fn+1878)
	a = m.M
	W = l
	X = n
	Y = h
	Z = p
	aa = g
	ab = 0
	ac = q
	ad = r
	goto j
aT:
	gE = m.Env.PyObject_GetAttr(m, an, cI)
	a = m.M
	h = gE
	goto aU
k:
	fo = *(*int32)(unsafe.Add(a, uint32(aC)))
	if fo <= 1073741823 {
		goto aW
	}
	bE = 0
	aG = aA
	aH = d
	aI = aB
	aJ = aD
	aK = bE
	aL = g
	aM = aE
	aN = aF
	aO = bE
	aP = 0
	aQ = bE
	aR = bE
	goto i
aV:
	gF = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[36])))
	gG = *(*int32)(unsafe.Add(a, uint32(an)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(gG)+72))
	if cL == 0 {
		goto aX
	}
	gH = m.T0[cL].(func(*base.Module, int32, int32) int32)(m, an, cK)
	a = m.M
	d = gH
aY:
	if d != 0 {
		goto aZ
	}
	bC = 0
	aA = bC
	aB = bC
	aC = h
	aD = bC
	aE = bC
	aF = 797
	goto k
aX:
	gI = m.Env.PyObject_GetAttr(m, an, cK)
	a = m.M
	d = gI
	goto aY
aZ:
	cM = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[37])))
	b1 = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[38])))
	gK = *(*int32)(unsafe.Add(a, uint32(b1)+12))
	aT = m.Env.X_PyDict_GetItem_KnownHash(m, gJ, b1, gK)
	a = m.M
	if aT == 0 {
		goto a0
	}
	cN = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < cN {
		w = aT
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = cN + 1
	w = aT
L:
	gO = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[39])))
	gP = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(gP)+72))
	if cR == 0 {
		goto a1
	}
	gQ = m.T0[cR].(func(*base.Module, int32, int32) int32)(m, w, cQ)
	a = m.M
	x = gQ
a2:
	if x != 0 {
		goto a3
	}
	cS = 0
	dk = cS
	dl = w
	dm = 798
	dn = cS
a4:
	ck = dk
	cl = dl
	cm = dm
	cn = 0
	co = dn
M:
	fa = 0
	fb = ck
	fc = cl
	fd = fa
	fe = cm
	ff = fa
	fg = cn
	fh = co
a5:
	fi = 0
	a6 = fb
	a7 = d
	a8 = fc
	a9 = h
	ba = fd
	bb = g
	bc = fi
	bd = fe
	be = fi
	bf = ff
	bg = fg
	bh = fh
	goto K
N:
	cq = 0
	l = cq
	n = d
	o = 798
	p = fm
	q = cq
	r = cq
	goto a
O:
	fm = 0
	goto N
a0:
	cO = m.Env.PyErr_Occurred(m)
	a = m.M
	if cO == 0 {
		goto a6
	}
	gL = m.G15
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	gN = m.Env.PyErr_GivenExceptionMatches(m, cO, gM)
	a = m.M
	if gN == 0 {
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a6:
	cP = Fn4855(m, b1)
	a = m.M
	if cP == 0 {
		goto O
	}
	w = cP
	goto L
a1:
	gR = m.Env.PyObject_GetAttr(m, w, cQ)
	a = m.M
	x = gR
	goto a2
P:
	fl = 0
	l = c
	n = d
	o = fj
	p = fk
	q = fl
	r = fl
	goto a
y:
	fj = 800
	fk = cp
	goto P
a7:
	au = m.Env.PyNumber_FloorDivide(m, d, c)
	a = m.M
	if au != 0 {
		goto a8
	}
	l = c
	n = d
	o = 802
	p = aq
	q = 0
	r = e
	goto a
a9:
	do = 800
	ar = Fn4975(m, s, h, 0)
	a = m.M
	if ar != 0 {
		goto ba
	}
	aA = c
	aB = j
	aC = R
	aD = h
	aE = 0
	aF = do
	goto k
a3:
	cT = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cT {
		goto Q
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cU
	if cU != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
Q:
	gS = *(*int32)(unsafe.Add(a, uint32(x)+4))
	gT = m.G21
	if gS == gT {
		goto bb
	}
	cZ = b + 68
	ap = 0
	aU = x
	c0 = -2147483646
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ap
	c = Fn4845(m, aU, cZ, c0)
	a = m.M
	if ap == 0 {
		goto z
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < c1 {
		goto z
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = c2
	if c2 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
z:
	c3 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < c3 {
		goto R
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = c4
	if c4 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
R:
	aq = 0
	if c == aq {
		fm = aq
		goto N
	}
	gU = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[40])))
	if c == c5 {
		goto S
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gV = m.G34
	if c6 != gV {
		goto bd
	}
	gW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if gW&-6 != 8 {
		goto be
	}
	gX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b4 = base.B2i32(gX == 1)
T:
	if b4 != 0 {
		goto S
	}
be:
	e = m.Env.PyNumber_FloorDivide(m, s, c)
	a = m.M
	if e != 0 {
		goto a7
	}
	fj = 801
	fk = aq
	goto P
bb:
	b2 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	cV = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < cV {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = cV + 1
bf:
	cW = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < cW {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = cW + 1
bg:
	cX = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cX {
		goto U
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cY
	if cY != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
U:
	cZ = b + 64
	ap = b3
	aU = b2
	c0 = 3
	goto bc
S:
	da = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[37])))
	b5 = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[41])))
	g1 = *(*int32)(unsafe.Add(a, uint32(b5)+12))
	aV = m.Env.X_PyDict_GetItem_KnownHash(m, g0, b5, g1)
	a = m.M
	if aV == 0 {
		goto bh
	}
	db = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < db {
		y = aV
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = db + 1
	y = aV
V:
	g5 = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[42])))
	g6 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	df = *(*int32)(unsafe.Add(a, uint32(g6)+72))
	if df == 0 {
		goto bi
	}
	g7 = m.T0[df].(func(*base.Module, int32, int32) int32)(m, y, de)
	a = m.M
	j = g7
bj:
	if j != 0 {
		goto bk
	}
	dg = 0
	aA = c
	aB = dg
	aC = y
	aD = h
	aE = dg
	aF = 800
	goto k
bd:
	gY = m.G33
	if c6 == gY {
		hS = *(*float64)(unsafe.Add(a, uint32(c)+8))
		b4 = base.F64_eq(hS, float64(1))
		goto T
	}
	c7 = 0
	gZ = m.Env.PyObject_RichCompare(m, c, c5, int32(2))
	a = m.M
	c8 = Fn4966(m, gZ)
	a = m.M
	if c7 <= c8 {
		b4 = c8
		goto T
	}
	c9 = 0
	l = c
	n = d
	o = 799
	p = c9
	q = c7
	r = c9
	goto a
bh:
	dc = m.Env.PyErr_Occurred(m)
	a = m.M
	if dc == 0 {
		goto bl
	}
	g2 = m.G15
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	g4 = m.Env.PyErr_GivenExceptionMatches(m, dc, g3)
	a = m.M
	if g4 == 0 {
		cp = aq
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bl:
	dd = Fn4855(m, b5)
	a = m.M
	if dd == 0 {
		cp = aq
		goto y
	}
	y = dd
	goto V
bi:
	g8 = m.Env.PyObject_GetAttr(m, y, de)
	a = m.M
	j = g8
	goto bj
bk:
	dh = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dh {
		goto W
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = di
	if di != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
W:
	dj = 0
	R = Fn4975(m, g, d, dj)
	a = m.M
	if R != 0 {
		goto a9
	}
	dk = c
	dl = j
	dm = 800
	dn = dj
	goto a4
ba:
	as = Fn4976(m, R, ar)
	a = m.M
	if as == 0 {
		aA = c
		aB = j
		aC = R
		aD = h
		aE = ar
		aF = do
		goto k
	}
	dp = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dp {
		goto X
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dq
	if dq != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
X:
	dr = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dr {
		goto Y
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = ds
	if ds != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
Y:
	dt = 0
	aW = Fn4975(m, s, d, dt)
	a = m.M
	if aW == 0 {
		bD = 0
		a6 = c
		a7 = d
		a8 = j
		a9 = h
		ba = bD
		bb = g
		bc = bD
		bd = 800
		be = as
		bf = bD
		bg = bD
		bh = dt
		goto K
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ha = m.G21
	if g9 == ha {
		goto bm
	}
	aX = j
	at = 0
	dy = -2147483646
	dz = b + 68
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	dA = Fn4845(m, aX, dz, dy)
	a = m.M
	if at == 0 {
		goto A
	}
	dB = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dB {
		goto A
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dC
	if dC != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
A:
	dD = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dD {
		goto Z
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dE
	if dE != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
Z:
	dF = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < dF {
		goto aa
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = dG
	if dG != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
aa:
	dH = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < dH {
		goto ab
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = dI
	if dI != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
ab:
	b8 = 0
	if dA == b8 {
		cp = b8
		goto y
	}
	dJ = 0
	W = c
	X = d
	Y = h
	Z = b8
	aa = g
	ab = dA
	ac = dJ
	ad = dJ
	goto j
bm:
	b6 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	du = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < du {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = du + 1
bo:
	dv = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < dv {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = dv + 1
bp:
	dw = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dw {
		goto ac
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dx
	if dx != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ac:
	aX = b6
	at = b7
	dy = 3
	dz = b + 64
	goto bn
a8:
	dK = 0
	S = Fn4975(m, g, au, dK)
	a = m.M
	if S != 0 {
		goto bq
	}
	dL = 0
	e4 = dL
	e5 = au
	e6 = 802
	e7 = dK
	e8 = dL
br:
	e9 = 0
	D = c
	E = d
	F = e4
	G = e5
	H = h
	I = e9
	J = g
	K = e6
	L = e7
	N = e8
	O = e9
	P = e
	goto c
bq:
	dM = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dM {
		goto ad
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dN
	if dN != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
ad:
	dO = 0
	av = Fn4975(m, h, e, dO)
	a = m.M
	if av == 0 {
		ck = c
		cl = S
		cm = 802
		cn = dO
		co = e
		goto M
	}
	i = Fn4976(m, S, av)
	a = m.M
	if i == 0 {
		dP = 0
		e4 = S
		e5 = av
		e6 = 802
		e7 = dP
		e8 = dP
		goto br
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dQ {
		goto ae
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dR
	if dR != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ae:
	dS = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dS {
		goto af
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dT
	if dT != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
af:
	dU = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[37])))
	b9 = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[38])))
	hc = *(*int32)(unsafe.Add(a, uint32(b9)+12))
	aY = m.Env.X_PyDict_GetItem_KnownHash(m, hb, b9, hc)
	a = m.M
	if aY == 0 {
		goto bs
	}
	dV = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < dV {
		z = aY
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = dV + 1
	z = aY
ag:
	hg = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[39])))
	hh = *(*int32)(unsafe.Add(a, uint32(z)+4))
	dZ = *(*int32)(unsafe.Add(a, uint32(hh)+72))
	if dZ == 0 {
		goto bt
	}
	hi = m.T0[dZ].(func(*base.Module, int32, int32) int32)(m, z, dY)
	a = m.M
	A = hi
bu:
	if A != 0 {
		goto bv
	}
	ck = c
	cl = z
	cm = 803
	cn = i
	co = e
	goto M
B:
	l = c
	n = d
	o = 803
	p = 0
	q = i
	r = e
	goto a
bs:
	dW = m.Env.PyErr_Occurred(m)
	a = m.M
	if dW == 0 {
		goto bw
	}
	hd = m.G15
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	hf = m.Env.PyErr_GivenExceptionMatches(m, dW, he)
	a = m.M
	if hf == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bw:
	dX = Fn4855(m, b9)
	a = m.M
	if dX == 0 {
		goto B
	}
	z = dX
	goto ag
bt:
	hj = m.Env.PyObject_GetAttr(m, z, dY)
	a = m.M
	A = hj
	goto bu
bv:
	d0 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < d0 {
		goto ah
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = d1
	if d1 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ah:
	hk = *(*int32)(unsafe.Add(a, uint32(A)+4))
	hl = m.G21
	if hk == hl {
		goto bx
	}
	aw = 0
	aZ = A
	d6 = b + 68
	d7 = -2147483646
by:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aw
	f = Fn4845(m, aZ, d6, d7)
	a = m.M
	if aw == 0 {
		goto C
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < d8 {
		goto C
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = d9
	if d9 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
C:
	ea = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < ea {
		goto ai
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = eb
	if eb != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
ai:
	if f == 0 {
		goto B
	}
	hm = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[40])))
	if f == ec {
		goto bz
	}
	ed = *(*int32)(unsafe.Add(a, uint32(f)+4))
	hn = m.G34
	if ed != hn {
		goto bA
	}
	ho = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if ho&-6 != 8 {
		goto aj
	}
	hp = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cc = base.B2i32(hp == 1)
ak:
	if cc == 0 {
		goto aj
	}
bz:
	ef = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[37])))
	cd = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[41])))
	ht = *(*int32)(unsafe.Add(a, uint32(cd)+12))
	a0 = m.Env.X_PyDict_GetItem_KnownHash(m, hs, cd, ht)
	a = m.M
	if a0 == 0 {
		goto bB
	}
	eg = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < eg {
		B = a0
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = eg + 1
	B = a0
al:
	hx = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[42])))
	hy = *(*int32)(unsafe.Add(a, uint32(B)+4))
	ek = *(*int32)(unsafe.Add(a, uint32(hy)+72))
	if ek == 0 {
		goto bC
	}
	hz = m.T0[ek].(func(*base.Module, int32, int32) int32)(m, B, ej)
	a = m.M
	u = hz
bD:
	if u != 0 {
		goto bE
	}
	ce = 0
	D = c
	E = d
	F = ce
	G = B
	H = h
	I = f
	J = g
	K = 805
	L = ce
	N = ce
	O = i
	P = e
	goto c
bx:
	ca = *(*int32)(unsafe.Add(a, uint32(A)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(A)+12))
	d2 = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < d2 {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = d2 + 1
bF:
	d3 = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < d3 {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = d3 + 1
bG:
	d4 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < d4 {
		goto am
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = d5
	if d5 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
am:
	aw = cb
	aZ = ca
	d6 = b + 64
	d7 = 3
	goto by
D:
	hI = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[42])))
	hJ = *(*int32)(unsafe.Add(a, uint32(C)+4))
	eG = *(*int32)(unsafe.Add(a, uint32(hJ)+72))
	if eG == 0 {
		goto bH
	}
	hK = m.T0[eG].(func(*base.Module, int32, int32) int32)(m, C, eF)
	a = m.M
	k = hK
bI:
	eH = 0
	if k != 0 {
		goto bJ
	}
	eI = 0
	D = c
	E = d
	F = eI
	G = C
	H = h
	I = f
	J = g
	K = 806
	L = eI
	N = eH
	O = i
	P = e
	goto c
E:
	l = c
	n = d
	o = 805
	p = f
	q = i
	r = e
	goto a
aj:
	eB = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[37])))
	ch = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[41])))
	hE = *(*int32)(unsafe.Add(a, uint32(ch)+12))
	a3 = m.Env.X_PyDict_GetItem_KnownHash(m, hD, ch, hE)
	a = m.M
	if a3 == 0 {
		goto bK
	}
	eC = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < eC {
		C = a3
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = eC + 1
	C = a3
	goto D
bA:
	hq = m.G33
	if ed == hq {
		hT = *(*float64)(unsafe.Add(a, uint32(f)+8))
		cc = base.F64_eq(hT, float64(1))
		goto ak
	}
	hr = m.Env.PyObject_RichCompare(m, f, ec, int32(2))
	a = m.M
	ee = Fn4966(m, hr)
	a = m.M
	if 0 <= ee {
		cc = ee
		goto ak
	}
	l = c
	n = d
	o = 804
	p = f
	q = i
	r = e
	goto a
bB:
	eh = m.Env.PyErr_Occurred(m)
	a = m.M
	if eh == 0 {
		goto bL
	}
	hu = m.G15
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	hw = m.Env.PyErr_GivenExceptionMatches(m, eh, hv)
	a = m.M
	if hw == 0 {
		goto E
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bL:
	ei = Fn4855(m, cd)
	a = m.M
	if ei == 0 {
		goto E
	}
	B = ei
	goto al
bC:
	hA = m.Env.PyObject_GetAttr(m, B, ej)
	a = m.M
	u = hA
	goto bD
bE:
	el = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < el {
		goto an
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = em
	if em != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
an:
	en = 0
	a1 = Fn4975(m, e, d, en)
	a = m.M
	if a1 == 0 {
		fb = c
		fc = u
		fd = f
		fe = 805
		ff = en
		fg = i
		fh = e
		goto a5
	}
	hB = *(*int32)(unsafe.Add(a, uint32(u)+4))
	hC = m.G21
	if hB == hC {
		goto bM
	}
	a2 = u
	ax = 0
	es = b + 68
	et = -2147483646
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ax
	eu = Fn4845(m, a2, es, et)
	a = m.M
	if ax == 0 {
		goto F
	}
	ev = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ev {
		goto F
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = ew
	if ew != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
F:
	ex = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < ex {
		goto ao
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = ey
	if ey != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
ao:
	ez = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < ez {
		goto ap
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = eA
	if eA != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
ap:
	if eu == 0 {
		goto E
	}
	W = c
	X = d
	Y = h
	Z = f
	aa = g
	ab = eu
	ac = i
	ad = e
	goto j
bM:
	cf = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(u)+12))
	eo = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < eo {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = eo + 1
bO:
	ep = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < ep {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = ep + 1
bP:
	eq = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eq {
		goto aq
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = er
	if er != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aq:
	a2 = cf
	ax = cg
	es = b + 64
	et = 3
	goto bN
bK:
	eD = m.Env.PyErr_Occurred(m)
	a = m.M
	if eD == 0 {
		goto ar
	}
	hF = m.G15
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	hH = m.Env.PyErr_GivenExceptionMatches(m, eD, hG)
	a = m.M
	if hH != 0 {
		goto bQ
	}
	l = c
	n = d
	o = 806
	p = f
	q = i
	r = e
	goto a
ar:
	eE = Fn4855(m, ch)
	a = m.M
	if eE != 0 {
		C = eE
		goto D
	}
	l = c
	n = d
	o = 806
	p = f
	q = i
	r = e
	goto a
bQ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ar
bH:
	hL = m.Env.PyObject_GetAttr(m, C, eF)
	a = m.M
	k = hL
	goto bI
bJ:
	eJ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eJ {
		goto as
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eK
	if eK != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
as:
	T = m.Env.PyNumber_FloorDivide(m, i, f)
	a = m.M
	if T == 0 {
		bF = c
		bG = d
		bH = h
		bI = f
		bJ = g
		bK = 806
		bL = k
		bM = i
		bN = e
		goto aS
	}
	eL = 806
	ay = m.Env.PyNumber_FloorDivide(m, d, f)
	a = m.M
	if ay == 0 {
		D = c
		E = d
		F = 0
		G = T
		H = h
		I = f
		J = g
		K = eL
		L = k
		N = eH
		O = i
		P = e
		goto c
	}
	eM = 0
	a4 = Fn4975(m, e, ay, eM)
	a = m.M
	if a4 == 0 {
		D = c
		E = d
		F = eM
		G = T
		H = h
		I = f
		J = g
		K = eL
		L = k
		N = ay
		O = i
		P = e
		goto c
	}
	eN = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < eN {
		goto at
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = eO
	if eO != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
at:
	hM = *(*int32)(unsafe.Add(a, uint32(k)+4))
	hN = m.G21
	if hM == hN {
		goto bR
	}
	az = 0
	eT = b + 68
	eU = -2147483646
	a5 = k
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = az
	eV = Fn4845(m, a5, eT, eU)
	a = m.M
	if az == 0 {
		goto G
	}
	eW = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < eW {
		goto G
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = eX
	if eX != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
G:
	eY = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eY {
		goto au
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = eZ
	if eZ != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
au:
	e0 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < e0 {
		goto av
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = e1
	if e1 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
av:
	e2 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < e2 {
		goto aw
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = e3
	if e3 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
aw:
	if eV == 0 {
		goto bT
	}
	W = c
	X = d
	Y = h
	Z = f
	aa = g
	ab = eV
	ac = i
	ad = e
	goto j
bR:
	ci = *(*int32)(unsafe.Add(a, uint32(k)+8))
	cj = *(*int32)(unsafe.Add(a, uint32(k)+12))
	eP = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < eP {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = eP + 1
bU:
	eQ = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < eQ {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = eQ + 1
bV:
	eR = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eR {
		goto ax
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eS
	if eS != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ax:
	az = cj
	eT = b + 64
	eU = 3
	a5 = ci
	goto bS
bT:
	l = c
	n = d
	o = 806
	p = f
	q = i
	r = e
	goto a
aW:
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = fp
	v = 0
	if fp != 0 {
		aG = aA
		aH = d
		aI = aB
		aJ = aD
		aK = v
		aL = g
		aM = aE
		aN = aF
		aO = v
		aP = v
		aQ = v
		aR = v
		goto i
	}
	ft = aA
	fu = d
	fv = aB
	fw = aC
	fx = aD
	fy = v
	fz = g
	fA = aE
	fB = aF
	fC = v
	fD = v
	fE = v
	fF = v
	goto aR
}
func Fn5040(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ge, b, cs, gf, bA, ct, bU, cu, bV, cv, gg, gh, bW, cw, bX, cx int32
	var bB, gi, gj, gk, gl, gm, cy, bY, bZ, cz, gn, cA, cB, b0, al, am int32
	var gp, gq, gr, gs, cC, gt, cD, an, ao, gu, cE, gv, gw, g, cF, gx int32
	var cG, gy, cH, gz, gA, s, t, gB, cI, gC, cJ, gD, gE, h, aS, gF int32
	var cK, gG, cL, gH, gI, d, bC, cM, gJ, b1, gK, aT, cN, cO, gL, gM int32
	var gN, cP, w, gO, cQ, gP, cR, gQ, gR, x, cS, cT, cU, gS, gT, b2 int32
	var b3, cV, cW, cX, cY, cZ, ap, aU, c0, c, c1, c2, c3, c4, aq, gU int32
	var c5, c6, gV, gW, gX, gY, c7, gZ, c8, c9, b4, e, da, g0, b5, g1 int32
	var aV, db, dc, g2, g3, g4, dd, y, g5, de, g6, df, g7, g8, j, dg int32
	var dh, di, dj, R, dk, dl, dm, dn, do, ar, as, dp, dq, dr, ds, dt int32
	var aW, bD, g9, ha, b6, b7, du, dv, dw, dx, aX, at, dy, dz, dA, dB int32
	var dC, dD, dE, dF, dG, dH, dI, b8, dJ, au, dK, S, dL, dM, dN, dO int32
	var av, i, dP, dQ, dR, dS, dT, dU, hb, b9, hc, aY, dV, dW, hd, he int32
	var hf, dX, z, hg, dY, hh, dZ, hi, hj, A, d0, d1, hk, hl, ca, cb int32
	var d2, d3, d4, d5, aw, aZ, d6, d7, f, d8, d9, ea, eb, hm, ec, ed int32
	var hn, ho, hp, hq, hr, ee, cc, ef, hs, cd, ht, a0, eg, eh, hu, hv int32
	var hw, ei, B, hx, ej, hy, ek, hz, hA, u, ce, el, em, en, a1, hB int32
	var hC, cf, cg, eo, ep, eq, er, a2, ax, es, et, eu, ev, ew, ex, ey int32
	var ez, eA, eB, hD, ch, hE, a3, eC, eD, hF, hG, hH, eE, C, hI, eF int32
	var hJ, eG, hK, hL, k, eH, eI, eJ, eK, T, eL, ay, eM, a4, eN, eO int32
	var hM, hN, ci, cj, eP, eQ, eR, eS, az, eT, eU, a5, eV, eW, eX, eY int32
	var eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8, e9, ck, cl, cm, cn, co int32
	var fa, fb, fc, fd, fe, ff, fg, fh, fi, cp, fj, fk, fl, fm, cq, l int32
	var n, o, p, q, r, fn, aA, aB, aC, aD, aE, aF, fo, bE, fp, v int32
	var D, E, F, G, H, I, J, K, L, N, O, P, fq, fr, fs, ft int32
	var fu, fv, fw, fx, fy, fz, fA, fB, fC, fD, fE, fF, aG, aH, aI, aJ int32
	var aK, aL, aM, aN, aO, aP, aQ, aR, a6, a7, a8, a9, ba, bb, bc, bd int32
	var be, bf, bg, bh, fG, fH, bi, bj, bk, bl, bm, U, bn, bo, V, bp int32
	var bq, fI, fJ, fK, fL, bF, bG, bH, bI, bJ, bK, bL, bM, bN, fM, fN int32
	var br, bs, bt, bu, bv, bO, bw, bx, fO, cr, W, X, Y, Z, aa, ab int32
	var ac, ad, fP, fQ, ae, af, ag, ah, ai, aj, ak, fR, fS, fT, fU, fV int32
	var fW, fX, fY, fZ, f0, f1, f2, f3, f4, Q, bP, f5, f6, bQ, f7, f8 int32
	var by, bR, hO, hP, hQ, bS, f9, ga, bT, gb, gc, gd, bz int32
	var hR int64
	var hS, hT float64
	_, _ = gk, hQ
	ge = m.G0
	b = ge - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	cs = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gf
	hR = *(*int64)(unsafe.Add(a, uint32(cs)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hR
	if l3 == 0 {
		goto H
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bA < 0 {
		goto d
	}
	if bA == 0 {
		goto H
	}
	ct = l1 + l2<<2
	switch l2 {
	case 0:
		goto ay
	case 1:
		goto I
	case 2:
		goto az
	default:
	}
aA:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	bB = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bB + 66893
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bB + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bB + 24961
	gi = m.G10
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	gk = m.Env.PyErr_Format(m, gj, bB+94797, b)
	a = m.M
e:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bT == 0 {
		goto l
	}
	gb = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < gb {
		goto l
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = gc
	if gc != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
l:
	gd = m.G1
	Fn4859(m, gd+66874, 810, gd+1878)
	a = m.M
	bz = 0
f:
	m.G0 = b + 80
	return bz
d:
	bS = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bS == 0 {
		goto e
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < f9 {
		goto e
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = ga
	if ga != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = by
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	bR = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bR + 66893
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bR + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bR + 24961
	hO = m.G10
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	hQ = m.Env.PyErr_Format(m, hP, bR+94797, b+32)
	a = m.M
	goto d
aB:
	by = al + 2
	goto b
aC:
	by = al + 3
	goto b
g:
	gt = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[35])))
	an = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+56))
	gu = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(gu)+72))
	if cE == 0 {
		goto aD
	}
	gv = m.T0[cE].(func(*base.Module, int32, int32) int32)(m, ao, cD)
	a = m.M
	g = gv
aE:
	if g != 0 {
		goto aF
	}
	cF = m.G1
	Fn4859(m, cF+66874, 812, cF+1878)
	a = m.M
	Q = 0
h:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bP == 0 {
		goto m
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < f5 {
		goto m
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = f6
	if f6 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
m:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bQ == 0 {
		bz = Q
		goto f
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < f7 {
		bz = Q
		goto f
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = f8
	if f8 != 0 {
		bz = Q
		goto f
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
	bz = Q
	goto f
J:
	cy = (2 - l2) & 3
	if cy == 0 {
		b0 = l2
		goto aG
	}
	bY = l2
	bZ = b + 56 + l2<<2
	cz = cy
aH:
	gn = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if gn == 0 {
		by = bY
		goto b
	}
	cA = bY + 1
	cB = cz + -1
	if cB != 0 {
		bY = cA
		bZ = bZ + 4
		cz = cB
		goto aH
	}
	b0 = cA
aG:
	if uint32(l2+1) < 3 {
		goto g
	}
	al = b0
	am = b + 56 + b0<<2
aI:
	gp = *(*int32)(unsafe.Add(a, uint32(am)))
	if gp == 0 {
		by = al
		goto b
	}
	gq = *(*int32)(unsafe.Add(a, uint32(am+4)))
	if gq != 0 {
		goto aJ
	}
	by = al + 1
	goto b
ay:
	gl = m.G1
	gm = Fn4959(m, l3, ct, b+64, b+56, l2, bA, gl+66893)
	a = m.M
	if gm < 0 {
		goto d
	}
	goto J
H:
	if l2 != 2 {
		goto aA
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l1)))
	cw = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < cw {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = cw + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < cx {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = cx + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bX
	goto g
I:
	bV = *(*int32)(unsafe.Add(a, uint32(l1)))
	cv = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < cv {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = cv + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bV
	gg = m.G1
	gh = Fn4959(m, l3, ct, b+64, b+56, l2, bA, gg+66893)
	a = m.M
	if gh < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto J
az:
	bU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < cu {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = cu + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bU
	goto I
aJ:
	gr = *(*int32)(unsafe.Add(a, uint32(am+8)))
	if gr == 0 {
		goto aB
	}
	gs = *(*int32)(unsafe.Add(a, uint32(am+12)))
	if gs == 0 {
		goto aC
	}
	cC = al + 4
	if cC != 2 {
		al = cC
		am = am + 16
		goto aI
	}
	goto g
aD:
	gw = m.Env.PyObject_GetAttr(m, ao, cD)
	a = m.M
	g = gw
	goto aE
aF:
	gx = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[36])))
	gy = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(gy)+72))
	if cH == 0 {
		goto aO
	}
	gz = m.T0[cH].(func(*base.Module, int32, int32) int32)(m, ao, cG)
	a = m.M
	s = gz
aP:
	if s != 0 {
		goto aQ
	}
	t = 0
	D = t
	E = t
	F = t
	G = g
	H = t
	I = t
	J = t
	K = 812
	L = t
	N = t
	O = t
	P = t
c:
	fq = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fq {
		aG = D
		aH = E
		aI = F
		aJ = H
		aK = I
		aL = J
		aM = 0
		aN = K
		aO = L
		aP = N
		aQ = O
		aR = P
		goto i
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fr
	fs = 0
	if fr != 0 {
		aG = D
		aH = E
		aI = F
		aJ = H
		aK = I
		aL = J
		aM = fs
		aN = K
		aO = L
		aP = N
		aQ = O
		aR = P
		goto i
	}
	ft = D
	fu = E
	fv = F
	fw = G
	fx = H
	fy = I
	fz = J
	fA = fs
	fB = K
	fC = L
	fD = N
	fE = O
	fF = P
aR:
	m.Env.X_Py_Dealloc(m, fw)
	a = m.M
	aG = ft
	aH = fu
	aI = fv
	aJ = fx
	aK = fy
	aL = fz
	aM = fA
	aN = fB
	aO = fC
	aP = fD
	aQ = fE
	aR = fF
i:
	if aI == 0 {
		bi = aG
		bj = aH
		bk = aJ
		bl = aK
		bm = aL
		U = aM
		bn = aN
		bo = aO
		V = aP
		bp = aQ
		bq = aR
		goto n
	}
	a6 = aG
	a7 = aH
	a8 = aI
	a9 = aJ
	ba = aK
	bb = aL
	bc = aM
	bd = aN
	be = aO
	bf = aP
	bg = aQ
	bh = aR
K:
	fG = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < fG {
		bi = a6
		bj = a7
		bk = a9
		bl = ba
		bm = bb
		U = bc
		bn = bd
		bo = be
		V = bf
		bp = bg
		bq = bh
		goto n
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = fH
	if fH != 0 {
		bi = a6
		bj = a7
		bk = a9
		bl = ba
		bm = bb
		U = bc
		bn = bd
		bo = be
		V = bf
		bp = bg
		bq = bh
		goto n
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
	bi = a6
	bj = a7
	bk = a9
	bl = ba
	bm = bb
	U = bc
	bn = bd
	bo = be
	V = bf
	bp = bg
	bq = bh
n:
	if V == 0 {
		goto o
	}
	fI = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fI {
		goto o
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fJ
	if fJ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
o:
	if U == 0 {
		goto p
	}
	fK = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fK {
		goto p
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fL
	if fL != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
p:
	if bo == 0 {
		br = bi
		bs = bj
		bt = bk
		bu = bl
		bv = bm
		bO = bn
		bw = bp
		bx = bq
		goto q
	}
	bF = bi
	bG = bj
	bH = bk
	bI = bl
	bJ = bm
	bK = bn
	bL = bo
	bM = bp
	bN = bq
aS:
	fM = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < fM {
		br = bF
		bs = bG
		bt = bH
		bu = bI
		bv = bJ
		bO = bK
		bw = bM
		bx = bN
		goto q
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = fN
	if fN != 0 {
		br = bF
		bs = bG
		bt = bH
		bu = bI
		bv = bJ
		bO = bK
		bw = bM
		bx = bN
		goto q
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
	br = bF
	bs = bG
	bt = bH
	bu = bI
	bv = bJ
	bO = bK
	bw = bM
	bx = bN
q:
	fO = m.G1
	Fn4859(m, fO+66874, bO, fO+1878)
	a = m.M
	cr = 0
	if bv == cr {
		ae = br
		af = bs
		ag = bt
		ah = bu
		ai = cr
		aj = bw
		ak = bx
		goto r
	}
	W = br
	X = bs
	Y = bt
	Z = bu
	aa = bv
	ab = cr
	ac = bw
	ad = bx
j:
	fP = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fP {
		ae = W
		af = X
		ag = Y
		ah = Z
		ai = ab
		aj = ac
		ak = ad
		goto r
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fQ
	if fQ != 0 {
		ae = W
		af = X
		ag = Y
		ah = Z
		ai = ab
		aj = ac
		ak = ad
		goto r
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	ae = W
	af = X
	ag = Y
	ah = Z
	ai = ab
	aj = ac
	ak = ad
r:
	if s == 0 {
		goto s
	}
	fR = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fR {
		goto s
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fS
	if fS != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	if ag == 0 {
		goto t
	}
	fT = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < fT {
		goto t
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = fU
	if fU != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
t:
	if af == 0 {
		goto u
	}
	fV = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < fV {
		goto u
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = fW
	if fW != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
u:
	if ae == 0 {
		goto v
	}
	fX = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fX {
		goto v
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = fY
	if fY != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
v:
	if ak == 0 {
		goto w
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < fZ {
		goto w
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = f0
	if f0 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
w:
	if aj == 0 {
		goto x
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < f1 {
		goto x
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = f2
	if f2 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
x:
	if ah == 0 {
		Q = ai
		goto h
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < f3 {
		Q = ai
		goto h
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = f4
	if f4 != 0 {
		Q = ai
		goto h
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	Q = ai
	goto h
aO:
	gA = m.Env.PyObject_GetAttr(m, ao, cG)
	a = m.M
	s = gA
	goto aP
aQ:
	gB = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[35])))
	gC = *(*int32)(unsafe.Add(a, uint32(an)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(gC)+72))
	if cJ == 0 {
		goto aT
	}
	gD = m.T0[cJ].(func(*base.Module, int32, int32) int32)(m, an, cI)
	a = m.M
	h = gD
aU:
	if h != 0 {
		goto aV
	}
	aS = 0
	l = aS
	n = aS
	o = 813
	p = aS
	q = aS
	r = aS
a:
	fn = m.G1
	Fn4859(m, fn+66874, o, fn+1878)
	a = m.M
	W = l
	X = n
	Y = h
	Z = p
	aa = g
	ab = 0
	ac = q
	ad = r
	goto j
aT:
	gE = m.Env.PyObject_GetAttr(m, an, cI)
	a = m.M
	h = gE
	goto aU
k:
	fo = *(*int32)(unsafe.Add(a, uint32(aC)))
	if fo <= 1073741823 {
		goto aW
	}
	bE = 0
	aG = aA
	aH = d
	aI = aB
	aJ = aD
	aK = bE
	aL = g
	aM = aE
	aN = aF
	aO = bE
	aP = 0
	aQ = bE
	aR = bE
	goto i
aV:
	gF = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[36])))
	gG = *(*int32)(unsafe.Add(a, uint32(an)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(gG)+72))
	if cL == 0 {
		goto aX
	}
	gH = m.T0[cL].(func(*base.Module, int32, int32) int32)(m, an, cK)
	a = m.M
	d = gH
aY:
	if d != 0 {
		goto aZ
	}
	bC = 0
	aA = bC
	aB = bC
	aC = h
	aD = bC
	aE = bC
	aF = 813
	goto k
aX:
	gI = m.Env.PyObject_GetAttr(m, an, cK)
	a = m.M
	d = gI
	goto aY
aZ:
	cM = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[37])))
	b1 = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[38])))
	gK = *(*int32)(unsafe.Add(a, uint32(b1)+12))
	aT = m.Env.X_PyDict_GetItem_KnownHash(m, gJ, b1, gK)
	a = m.M
	if aT == 0 {
		goto a0
	}
	cN = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < cN {
		w = aT
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = cN + 1
	w = aT
L:
	gO = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[39])))
	gP = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(gP)+72))
	if cR == 0 {
		goto a1
	}
	gQ = m.T0[cR].(func(*base.Module, int32, int32) int32)(m, w, cQ)
	a = m.M
	x = gQ
a2:
	if x != 0 {
		goto a3
	}
	cS = 0
	dk = cS
	dl = w
	dm = 814
	dn = cS
a4:
	ck = dk
	cl = dl
	cm = dm
	cn = 0
	co = dn
M:
	fa = 0
	fb = ck
	fc = cl
	fd = fa
	fe = cm
	ff = fa
	fg = cn
	fh = co
a5:
	fi = 0
	a6 = fb
	a7 = d
	a8 = fc
	a9 = h
	ba = fd
	bb = g
	bc = fi
	bd = fe
	be = fi
	bf = ff
	bg = fg
	bh = fh
	goto K
N:
	cq = 0
	l = cq
	n = d
	o = 814
	p = fm
	q = cq
	r = cq
	goto a
O:
	fm = 0
	goto N
a0:
	cO = m.Env.PyErr_Occurred(m)
	a = m.M
	if cO == 0 {
		goto a6
	}
	gL = m.G15
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	gN = m.Env.PyErr_GivenExceptionMatches(m, cO, gM)
	a = m.M
	if gN == 0 {
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a6:
	cP = Fn4855(m, b1)
	a = m.M
	if cP == 0 {
		goto O
	}
	w = cP
	goto L
a1:
	gR = m.Env.PyObject_GetAttr(m, w, cQ)
	a = m.M
	x = gR
	goto a2
P:
	fl = 0
	l = c
	n = d
	o = fj
	p = fk
	q = fl
	r = fl
	goto a
y:
	fj = 816
	fk = cp
	goto P
a7:
	au = m.Env.PyNumber_FloorDivide(m, d, c)
	a = m.M
	if au != 0 {
		goto a8
	}
	l = c
	n = d
	o = 818
	p = aq
	q = 0
	r = e
	goto a
a9:
	do = 816
	ar = Fn4975(m, s, h, 0)
	a = m.M
	if ar != 0 {
		goto ba
	}
	aA = c
	aB = j
	aC = R
	aD = h
	aE = 0
	aF = do
	goto k
a3:
	cT = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cT {
		goto Q
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cU
	if cU != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
Q:
	gS = *(*int32)(unsafe.Add(a, uint32(x)+4))
	gT = m.G21
	if gS == gT {
		goto bb
	}
	cZ = b + 68
	ap = 0
	aU = x
	c0 = -2147483646
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ap
	c = Fn4845(m, aU, cZ, c0)
	a = m.M
	if ap == 0 {
		goto z
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < c1 {
		goto z
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = c2
	if c2 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
z:
	c3 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < c3 {
		goto R
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = c4
	if c4 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
R:
	aq = 0
	if c == aq {
		fm = aq
		goto N
	}
	gU = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[40])))
	if c == c5 {
		goto S
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gV = m.G34
	if c6 != gV {
		goto bd
	}
	gW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if gW&-6 != 8 {
		goto be
	}
	gX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b4 = base.B2i32(gX == 1)
T:
	if b4 != 0 {
		goto S
	}
be:
	e = m.Env.PyNumber_FloorDivide(m, s, c)
	a = m.M
	if e != 0 {
		goto a7
	}
	fj = 817
	fk = aq
	goto P
bb:
	b2 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	cV = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < cV {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = cV + 1
bf:
	cW = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < cW {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = cW + 1
bg:
	cX = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cX {
		goto U
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cY
	if cY != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
U:
	cZ = b + 64
	ap = b3
	aU = b2
	c0 = 3
	goto bc
S:
	da = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[37])))
	b5 = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[41])))
	g1 = *(*int32)(unsafe.Add(a, uint32(b5)+12))
	aV = m.Env.X_PyDict_GetItem_KnownHash(m, g0, b5, g1)
	a = m.M
	if aV == 0 {
		goto bh
	}
	db = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < db {
		y = aV
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = db + 1
	y = aV
V:
	g5 = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[42])))
	g6 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	df = *(*int32)(unsafe.Add(a, uint32(g6)+72))
	if df == 0 {
		goto bi
	}
	g7 = m.T0[df].(func(*base.Module, int32, int32) int32)(m, y, de)
	a = m.M
	j = g7
bj:
	if j != 0 {
		goto bk
	}
	dg = 0
	aA = c
	aB = dg
	aC = y
	aD = h
	aE = dg
	aF = 816
	goto k
bd:
	gY = m.G33
	if c6 == gY {
		hS = *(*float64)(unsafe.Add(a, uint32(c)+8))
		b4 = base.F64_eq(hS, float64(1))
		goto T
	}
	c7 = 0
	gZ = m.Env.PyObject_RichCompare(m, c, c5, int32(2))
	a = m.M
	c8 = Fn4966(m, gZ)
	a = m.M
	if c7 <= c8 {
		b4 = c8
		goto T
	}
	c9 = 0
	l = c
	n = d
	o = 815
	p = c9
	q = c7
	r = c9
	goto a
bh:
	dc = m.Env.PyErr_Occurred(m)
	a = m.M
	if dc == 0 {
		goto bl
	}
	g2 = m.G15
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	g4 = m.Env.PyErr_GivenExceptionMatches(m, dc, g3)
	a = m.M
	if g4 == 0 {
		cp = aq
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bl:
	dd = Fn4855(m, b5)
	a = m.M
	if dd == 0 {
		cp = aq
		goto y
	}
	y = dd
	goto V
bi:
	g8 = m.Env.PyObject_GetAttr(m, y, de)
	a = m.M
	j = g8
	goto bj
bk:
	dh = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dh {
		goto W
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = di
	if di != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
W:
	dj = 0
	R = Fn4975(m, g, d, dj)
	a = m.M
	if R != 0 {
		goto a9
	}
	dk = c
	dl = j
	dm = 816
	dn = dj
	goto a4
ba:
	as = Fn4981(m, R, ar)
	a = m.M
	if as == 0 {
		aA = c
		aB = j
		aC = R
		aD = h
		aE = ar
		aF = do
		goto k
	}
	dp = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dp {
		goto X
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dq
	if dq != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
X:
	dr = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dr {
		goto Y
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = ds
	if ds != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
Y:
	dt = 0
	aW = Fn4975(m, s, d, dt)
	a = m.M
	if aW == 0 {
		bD = 0
		a6 = c
		a7 = d
		a8 = j
		a9 = h
		ba = bD
		bb = g
		bc = bD
		bd = 816
		be = as
		bf = bD
		bg = bD
		bh = dt
		goto K
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ha = m.G21
	if g9 == ha {
		goto bm
	}
	aX = j
	at = 0
	dy = -2147483646
	dz = b + 68
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	dA = Fn4845(m, aX, dz, dy)
	a = m.M
	if at == 0 {
		goto A
	}
	dB = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dB {
		goto A
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dC
	if dC != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
A:
	dD = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dD {
		goto Z
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dE
	if dE != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
Z:
	dF = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < dF {
		goto aa
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = dG
	if dG != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
aa:
	dH = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < dH {
		goto ab
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = dI
	if dI != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
ab:
	b8 = 0
	if dA == b8 {
		cp = b8
		goto y
	}
	dJ = 0
	W = c
	X = d
	Y = h
	Z = b8
	aa = g
	ab = dA
	ac = dJ
	ad = dJ
	goto j
bm:
	b6 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	du = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < du {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = du + 1
bo:
	dv = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < dv {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = dv + 1
bp:
	dw = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dw {
		goto ac
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dx
	if dx != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ac:
	aX = b6
	at = b7
	dy = 3
	dz = b + 64
	goto bn
a8:
	dK = 0
	S = Fn4975(m, g, au, dK)
	a = m.M
	if S != 0 {
		goto bq
	}
	dL = 0
	e4 = dL
	e5 = au
	e6 = 818
	e7 = dK
	e8 = dL
br:
	e9 = 0
	D = c
	E = d
	F = e4
	G = e5
	H = h
	I = e9
	J = g
	K = e6
	L = e7
	N = e8
	O = e9
	P = e
	goto c
bq:
	dM = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dM {
		goto ad
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dN
	if dN != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
ad:
	dO = 0
	av = Fn4975(m, h, e, dO)
	a = m.M
	if av == 0 {
		ck = c
		cl = S
		cm = 818
		cn = dO
		co = e
		goto M
	}
	i = Fn4981(m, S, av)
	a = m.M
	if i == 0 {
		dP = 0
		e4 = S
		e5 = av
		e6 = 818
		e7 = dP
		e8 = dP
		goto br
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dQ {
		goto ae
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dR
	if dR != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ae:
	dS = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dS {
		goto af
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dT
	if dT != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
af:
	dU = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[37])))
	b9 = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[38])))
	hc = *(*int32)(unsafe.Add(a, uint32(b9)+12))
	aY = m.Env.X_PyDict_GetItem_KnownHash(m, hb, b9, hc)
	a = m.M
	if aY == 0 {
		goto bs
	}
	dV = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < dV {
		z = aY
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = dV + 1
	z = aY
ag:
	hg = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[39])))
	hh = *(*int32)(unsafe.Add(a, uint32(z)+4))
	dZ = *(*int32)(unsafe.Add(a, uint32(hh)+72))
	if dZ == 0 {
		goto bt
	}
	hi = m.T0[dZ].(func(*base.Module, int32, int32) int32)(m, z, dY)
	a = m.M
	A = hi
bu:
	if A != 0 {
		goto bv
	}
	ck = c
	cl = z
	cm = 819
	cn = i
	co = e
	goto M
B:
	l = c
	n = d
	o = 819
	p = 0
	q = i
	r = e
	goto a
bs:
	dW = m.Env.PyErr_Occurred(m)
	a = m.M
	if dW == 0 {
		goto bw
	}
	hd = m.G15
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	hf = m.Env.PyErr_GivenExceptionMatches(m, dW, he)
	a = m.M
	if hf == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bw:
	dX = Fn4855(m, b9)
	a = m.M
	if dX == 0 {
		goto B
	}
	z = dX
	goto ag
bt:
	hj = m.Env.PyObject_GetAttr(m, z, dY)
	a = m.M
	A = hj
	goto bu
bv:
	d0 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < d0 {
		goto ah
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = d1
	if d1 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ah:
	hk = *(*int32)(unsafe.Add(a, uint32(A)+4))
	hl = m.G21
	if hk == hl {
		goto bx
	}
	aw = 0
	aZ = A
	d6 = b + 68
	d7 = -2147483646
by:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aw
	f = Fn4845(m, aZ, d6, d7)
	a = m.M
	if aw == 0 {
		goto C
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < d8 {
		goto C
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = d9
	if d9 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
C:
	ea = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < ea {
		goto ai
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = eb
	if eb != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
ai:
	if f == 0 {
		goto B
	}
	hm = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[40])))
	if f == ec {
		goto bz
	}
	ed = *(*int32)(unsafe.Add(a, uint32(f)+4))
	hn = m.G34
	if ed != hn {
		goto bA
	}
	ho = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if ho&-6 != 8 {
		goto aj
	}
	hp = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cc = base.B2i32(hp == 1)
ak:
	if cc == 0 {
		goto aj
	}
bz:
	ef = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[37])))
	cd = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[41])))
	ht = *(*int32)(unsafe.Add(a, uint32(cd)+12))
	a0 = m.Env.X_PyDict_GetItem_KnownHash(m, hs, cd, ht)
	a = m.M
	if a0 == 0 {
		goto bB
	}
	eg = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < eg {
		B = a0
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = eg + 1
	B = a0
al:
	hx = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[42])))
	hy = *(*int32)(unsafe.Add(a, uint32(B)+4))
	ek = *(*int32)(unsafe.Add(a, uint32(hy)+72))
	if ek == 0 {
		goto bC
	}
	hz = m.T0[ek].(func(*base.Module, int32, int32) int32)(m, B, ej)
	a = m.M
	u = hz
bD:
	if u != 0 {
		goto bE
	}
	ce = 0
	D = c
	E = d
	F = ce
	G = B
	H = h
	I = f
	J = g
	K = 821
	L = ce
	N = ce
	O = i
	P = e
	goto c
bx:
	ca = *(*int32)(unsafe.Add(a, uint32(A)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(A)+12))
	d2 = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < d2 {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = d2 + 1
bF:
	d3 = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < d3 {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = d3 + 1
bG:
	d4 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < d4 {
		goto am
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = d5
	if d5 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
am:
	aw = cb
	aZ = ca
	d6 = b + 64
	d7 = 3
	goto by
D:
	hI = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[42])))
	hJ = *(*int32)(unsafe.Add(a, uint32(C)+4))
	eG = *(*int32)(unsafe.Add(a, uint32(hJ)+72))
	if eG == 0 {
		goto bH
	}
	hK = m.T0[eG].(func(*base.Module, int32, int32) int32)(m, C, eF)
	a = m.M
	k = hK
bI:
	eH = 0
	if k != 0 {
		goto bJ
	}
	eI = 0
	D = c
	E = d
	F = eI
	G = C
	H = h
	I = f
	J = g
	K = 822
	L = eI
	N = eH
	O = i
	P = e
	goto c
E:
	l = c
	n = d
	o = 821
	p = f
	q = i
	r = e
	goto a
aj:
	eB = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[37])))
	ch = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[41])))
	hE = *(*int32)(unsafe.Add(a, uint32(ch)+12))
	a3 = m.Env.X_PyDict_GetItem_KnownHash(m, hD, ch, hE)
	a = m.M
	if a3 == 0 {
		goto bK
	}
	eC = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < eC {
		C = a3
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = eC + 1
	C = a3
	goto D
bA:
	hq = m.G33
	if ed == hq {
		hT = *(*float64)(unsafe.Add(a, uint32(f)+8))
		cc = base.F64_eq(hT, float64(1))
		goto ak
	}
	hr = m.Env.PyObject_RichCompare(m, f, ec, int32(2))
	a = m.M
	ee = Fn4966(m, hr)
	a = m.M
	if 0 <= ee {
		cc = ee
		goto ak
	}
	l = c
	n = d
	o = 820
	p = f
	q = i
	r = e
	goto a
bB:
	eh = m.Env.PyErr_Occurred(m)
	a = m.M
	if eh == 0 {
		goto bL
	}
	hu = m.G15
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	hw = m.Env.PyErr_GivenExceptionMatches(m, eh, hv)
	a = m.M
	if hw == 0 {
		goto E
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bL:
	ei = Fn4855(m, cd)
	a = m.M
	if ei == 0 {
		goto E
	}
	B = ei
	goto al
bC:
	hA = m.Env.PyObject_GetAttr(m, B, ej)
	a = m.M
	u = hA
	goto bD
bE:
	el = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < el {
		goto an
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = em
	if em != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
an:
	en = 0
	a1 = Fn4975(m, e, d, en)
	a = m.M
	if a1 == 0 {
		fb = c
		fc = u
		fd = f
		fe = 821
		ff = en
		fg = i
		fh = e
		goto a5
	}
	hB = *(*int32)(unsafe.Add(a, uint32(u)+4))
	hC = m.G21
	if hB == hC {
		goto bM
	}
	a2 = u
	ax = 0
	es = b + 68
	et = -2147483646
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ax
	eu = Fn4845(m, a2, es, et)
	a = m.M
	if ax == 0 {
		goto F
	}
	ev = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ev {
		goto F
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = ew
	if ew != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
F:
	ex = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < ex {
		goto ao
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = ey
	if ey != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
ao:
	ez = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < ez {
		goto ap
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = eA
	if eA != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
ap:
	if eu == 0 {
		goto E
	}
	W = c
	X = d
	Y = h
	Z = f
	aa = g
	ab = eu
	ac = i
	ad = e
	goto j
bM:
	cf = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(u)+12))
	eo = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < eo {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = eo + 1
bO:
	ep = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < ep {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = ep + 1
bP:
	eq = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eq {
		goto aq
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = er
	if er != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aq:
	a2 = cf
	ax = cg
	es = b + 64
	et = 3
	goto bN
bK:
	eD = m.Env.PyErr_Occurred(m)
	a = m.M
	if eD == 0 {
		goto ar
	}
	hF = m.G15
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	hH = m.Env.PyErr_GivenExceptionMatches(m, eD, hG)
	a = m.M
	if hH != 0 {
		goto bQ
	}
	l = c
	n = d
	o = 822
	p = f
	q = i
	r = e
	goto a
ar:
	eE = Fn4855(m, ch)
	a = m.M
	if eE != 0 {
		C = eE
		goto D
	}
	l = c
	n = d
	o = 822
	p = f
	q = i
	r = e
	goto a
bQ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ar
bH:
	hL = m.Env.PyObject_GetAttr(m, C, eF)
	a = m.M
	k = hL
	goto bI
bJ:
	eJ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eJ {
		goto as
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eK
	if eK != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
as:
	T = m.Env.PyNumber_FloorDivide(m, i, f)
	a = m.M
	if T == 0 {
		bF = c
		bG = d
		bH = h
		bI = f
		bJ = g
		bK = 822
		bL = k
		bM = i
		bN = e
		goto aS
	}
	eL = 822
	ay = m.Env.PyNumber_FloorDivide(m, d, f)
	a = m.M
	if ay == 0 {
		D = c
		E = d
		F = 0
		G = T
		H = h
		I = f
		J = g
		K = eL
		L = k
		N = eH
		O = i
		P = e
		goto c
	}
	eM = 0
	a4 = Fn4975(m, e, ay, eM)
	a = m.M
	if a4 == 0 {
		D = c
		E = d
		F = eM
		G = T
		H = h
		I = f
		J = g
		K = eL
		L = k
		N = ay
		O = i
		P = e
		goto c
	}
	eN = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < eN {
		goto at
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = eO
	if eO != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
at:
	hM = *(*int32)(unsafe.Add(a, uint32(k)+4))
	hN = m.G21
	if hM == hN {
		goto bR
	}
	az = 0
	eT = b + 68
	eU = -2147483646
	a5 = k
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = az
	eV = Fn4845(m, a5, eT, eU)
	a = m.M
	if az == 0 {
		goto G
	}
	eW = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < eW {
		goto G
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = eX
	if eX != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
G:
	eY = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eY {
		goto au
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = eZ
	if eZ != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
au:
	e0 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < e0 {
		goto av
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = e1
	if e1 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
av:
	e2 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < e2 {
		goto aw
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = e3
	if e3 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
aw:
	if eV == 0 {
		goto bT
	}
	W = c
	X = d
	Y = h
	Z = f
	aa = g
	ab = eV
	ac = i
	ad = e
	goto j
bR:
	ci = *(*int32)(unsafe.Add(a, uint32(k)+8))
	cj = *(*int32)(unsafe.Add(a, uint32(k)+12))
	eP = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < eP {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = eP + 1
bU:
	eQ = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < eQ {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = eQ + 1
bV:
	eR = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eR {
		goto ax
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eS
	if eS != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ax:
	az = cj
	eT = b + 64
	eU = 3
	a5 = ci
	goto bS
bT:
	l = c
	n = d
	o = 822
	p = f
	q = i
	r = e
	goto a
aW:
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = fp
	v = 0
	if fp != 0 {
		aG = aA
		aH = d
		aI = aB
		aJ = aD
		aK = v
		aL = g
		aM = aE
		aN = aF
		aO = v
		aP = v
		aQ = v
		aR = v
		goto i
	}
	ft = aA
	fu = d
	fv = aB
	fw = aC
	fx = aD
	fy = v
	fz = g
	fA = aE
	fB = aF
	fC = v
	fD = v
	fE = v
	fF = v
	goto aR
}
func Fn5064(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fj, b, b0, fk, bl, bm, b1, bn, b2, fl, fm, b3, fn, b4, fo, b5 int32
	var bo, fp, aX, fq, fr, fs, aY, b6, b7, aZ, b8, bp, bq, b9, ft, ca int32
	var fu, fv, fw, Y, fx, cb, cc, cd, fy, fz, fA, a0, ce, cf, cg, l int32
	var fB, br, H, fC, ch, fD, ci, fE, fF, c, fG, cj, fH, ck, fI, fJ int32
	var I, cl, j, cm, cn, co, fK, fL, cp, cq, a1, cr, fM, cs, bs, ct int32
	var cu, am, fN, fO, fP, fQ, bt, cv, cw, cx, fR, fS, fT, a2, cy, bu int32
	var cz, bv, cA, cB, an, ao, cC, cD, n, cE, cF, fU, bw, E, ap, fV int32
	var fW, cG, cH, cI, cJ, cK, d, e, cL, fX, fY, cM, bx, cN, cO, cP int32
	var fZ, f0, f1, f2, f3, f4, f5, f6, f, aq, f7, cQ, f8, f9, ga, gb int32
	var g, cR, gc, ar, by, cS, bz, cT, cU, cV, cW, as, bA, cX, bB, bC int32
	var bD, gd, ge, bE, cY, gf, bF, cZ, gg, c0, c1, gh, gi, gj, c2, gk int32
	var gl, c3, gm, gn, gp, gq, gr, c4, gs, gt, gu, gv, v, bG, y, gw int32
	var gx, gy, gz, gA, a3, c5, c6, gB, gC, gD, c7, gE, gF, bH, gG, gH int32
	var J, gI, gJ, gK, h, bI, c8, c9, gL, gM, da, db, gN, a4, gO, w int32
	var dc, dd, gP, gQ, gR, de, df, dg, gS, gT, gU, dh, u, at, di, gV int32
	var gW, Z, dj, dk, dl, dm, dn, au, do, dp, dq, dr, ds, dt, du, dv int32
	var gX, gY, bJ, bK, dw, dx, dy, dz, dA, dB, aa, av, dC, dD, dE, dF int32
	var dG, dH, dI, x, bL, aw, dJ, gZ, g0, ax, dK, dL, g1, g2, bM, bN int32
	var dM, dN, dO, dP, ab, dQ, dR, ay, dS, dT, dU, dV, dW, dX, dY, dZ int32
	var bO, z, g3, g4, g5, g6, g7, a5, d0, d1, F, G, d2, a6, a7, A int32
	var az, d3, a8, i, k, d4, d5, d6, d7, d8, g8, g9, d9, bP, ea, eb int32
	var ec, ha, hb, hc, hd, he, hf, hg, hh, aA, K, ed, ee, ef, eg, eh int32
	var hi, hj, ac, bQ, ei, ej, ek, el, hk, hl, hm, hn, ho, hp, hq, hr int32
	var hs, ht, ad, bR, hu, hv, em, en, eo, ep, eq, hw, hx, er, es, et int32
	var eu, hy, ae, af, ag, ah, ev, bS, bT, bU, ew, ex, ey, hz, ez, eA int32
	var hA, hB, hC, eB, bV, eC, eD, eE, bW, bX, bY, aB, aC, aD, aE, aF int32
	var aG, aH, eF, eG, eH, eI, eJ, eK, eL, eM, aI, a9, aJ, aK, aL, aM int32
	var eN, eO, eP, eQ, eR, ba, eS, eT, eU, eV, eW, eX, eY, L, N, O int32
	var P, Q, R, bb, bc, bd, be, bf, bg, bh, eZ, e0, aN, aO, aP, aQ int32
	var aR, bi, e1, bZ, o, p, q, r, s, t, e2, e3, S, T, U, V int32
	var W, e4, e5, e6, e7, B, C, e8, ai, aj, ak, aS, aT, aU, e9, fa int32
	var X, D, bj, fb, fc, bk, fd, fe, aV, aW int32
	var hD, hE, hF, ff, fg int64
	var fh, hG, hH, al, fi, hI float64
	_, _, _, _, _, _ = fs, fx, fA, fQ, fT, hC
	fj = m.G0
	b = fj - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	b0 = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fk
	hD = *(*int64)(unsafe.Add(a, uint32(b0)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = hD
	if l3 == 0 {
		goto I
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bl < 0 {
		goto u
	}
	if bl == 0 {
		goto I
	}
	switch l2 {
	case 0:
		goto J
	case 1:
		goto K
	case 2:
		goto aB
	default:
	}
aC:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	Y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Y + 83910
	fx = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto aD
	}
	cb = Y + 7248
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cb
	if l2 < 1 {
		goto aF
	}
	cc = 2
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cc
	if l2 < 1 {
		goto aH
	}
	cd = Y + 24961
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cd
	fy = m.G10
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	fA = m.Env.PyErr_Format(m, fz, Y+94797, b)
	a = m.M
k:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if a0 == 0 {
		goto v
	}
	ce = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < ce {
		goto v
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = cf
	if cf != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
v:
	cg = m.G1
	Fn4859(m, cg+83868, 970, cg+1878)
	a = m.M
	aV = 0
	aW = b
l:
	m.G0 = aW + 128
	return aV
m:
	bj = *(*int32)(unsafe.Add(a, uint32(D)+104))
	if bj == 0 {
		goto w
	}
	fb = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fb {
		goto w
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = fc
	if fc != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
w:
	bk = *(*int32)(unsafe.Add(a, uint32(D)+108))
	if bk == 0 {
		aV = X
		aW = D
		goto l
	}
	fd = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < fd {
		aV = X
		aW = D
		goto l
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = fe
	if fe != 0 {
		aV = X
		aW = D
		goto l
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
	aV = X
	aW = D
	goto l
x:
	e9 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < e9 {
		X = aS
		D = aT
		goto m
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = fa
	if fa != 0 {
		X = aS
		D = aT
		goto m
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	X = aS
	D = aT
	goto m
i:
	if ak == 0 {
		X = ai
		D = aj
		goto m
	}
	aS = ai
	aT = aj
	aU = ak
	goto x
c:
	e8 = m.G1
	Fn4859(m, e8+83868, B, e8+1878)
	a = m.M
	ai = 0
	aj = b
	ak = C
	goto i
n:
	if U == 0 {
		goto y
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < e4 {
		goto y
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = e5
	if e5 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
y:
	if S == 0 {
		ai = T
		aj = V
		ak = W
		goto i
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < e6 {
		ai = T
		aj = V
		ak = W
		goto i
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = e7
	if e7 != 0 {
		ai = T
		aj = V
		ak = W
		goto i
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	ai = T
	aj = V
	ak = W
	goto i
b:
	e2 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < e2 {
		S = o
		T = p
		U = q
		V = r
		W = t
		goto n
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = e3
	if e3 != 0 {
		S = o
		T = p
		U = q
		V = r
		W = t
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	S = o
	T = p
	U = q
	V = r
	W = t
	goto n
o:
	e1 = m.G1
	Fn4859(m, e1+83868, bi, e1+1878)
	a = m.M
	bZ = 0
	if aQ == bZ {
		S = aN
		T = bZ
		U = aO
		V = aP
		W = aR
		goto n
	}
	o = aN
	p = bZ
	q = aO
	r = aP
	s = aQ
	t = aR
	goto b
L:
	eZ = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < eZ {
		aN = bb
		aO = bc
		aP = bd
		aQ = be
		aR = bf
		bi = bh
		goto o
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = e0
	if e0 != 0 {
		aN = bb
		aO = bc
		aP = bd
		aQ = be
		aR = bf
		bi = bh
		goto o
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
	aN = bb
	aO = bc
	aP = bd
	aQ = be
	aR = bf
	bi = bh
	goto o
f:
	if Q == 0 {
		aN = L
		aO = N
		aP = b
		aQ = O
		aR = P
		bi = R
		goto o
	}
	bb = L
	bc = N
	bd = b
	be = O
	bf = P
	bg = Q
	bh = R
	goto L
M:
	m.Env.X_Py_Dealloc(m, eT)
	a = m.M
	L = eS
	N = eU
	O = eV
	P = eW
	Q = eX
	R = eY
	goto f
N:
	eN = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < eN {
		goto O
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = eO
	if eO != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
O:
	eP = 0
	if aI != 0 {
		goto aJ
	}
	L = 0
	N = eP
	O = aJ
	P = aK
	Q = aL
	R = aM
	goto f
P:
	eM = 0
	aI = eM
	a9 = eI
	aJ = eJ
	aK = eK
	aL = eM
	aM = eL
	goto N
Q:
	eI = eH
	eJ = c
	eK = 0
	eL = 977
	goto P
z:
	eF = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < eF {
		L = aB
		N = aD
		O = aE
		P = aF
		Q = aG
		R = aH
		goto f
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = eG
	if eG == 0 {
		eS = aB
		eT = aC
		eU = aD
		eV = aE
		eW = aF
		eX = aG
		eY = aH
		goto M
	}
	L = aB
	N = aD
	O = aE
	P = aF
	Q = aG
	R = aH
	goto f
A:
	bY = 0
	aB = bY
	aC = j
	aD = bY
	aE = c
	aF = bY
	aG = bW
	aH = bX
	goto z
R:
	o = eC
	p = 0
	q = eD
	r = b
	s = c
	t = eE
	goto b
S:
	ex = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ex {
		goto T
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ey
	if ey != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
T:
	hz = Fn4858(m)
	a = m.M
	if hz != 0 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ew
	ez = m.G1
	if E != 0 {
		goto aL
	}
	eA = 24961
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ez + eA
	hA = m.G24
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	hC = m.Env.PyErr_Format(m, hB, ez+48057, b+64)
	a = m.M
aK:
	if E != 0 {
		eH = E
		goto Q
	}
	eB = m.G1
	Fn4859(m, eB+83868, 977, eB+1878)
	a = m.M
	bV = 0
	eC = bV
	eD = bV
	eE = bV
	goto R
B:
	aB = d
	aC = bS
	aD = e
	aE = c
	aF = 0
	aG = bT
	aH = bU
	goto z
g:
	ev = m.G1
	Fn4859(m, ev+83868, ag, ev+1878)
	a = m.M
	eC = af
	eD = ah
	eE = 0
	goto R
a:
	d4 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < d4 {
		goto U
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = d5
	if d5 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
U:
	if k == 0 {
		goto aN
	}
	d6 = 0
	d7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if d7 <= 1073741823 {
		goto aO
	}
	o = d
	p = e
	q = e
	r = b
	s = c
	t = d6
	goto b
p:
	i = g
	k = int32(uint32(a8) >> 31)
	goto a
C:
	if az == 0 {
		i = g
		k = bA
		goto a
	}
	if ar&2 != 0 {
		goto aP
	}
	d3 = az
aQ:
	a8 = d3
	goto p
d:
	i = A
	k = 0
	goto a
q:
	bS = a6
	bT = a7
	bU = 978
	goto B
e:
	d2 = 0
	if d2 <= G {
		i = F
		k = G
		goto a
	}
	a6 = F
	a7 = d2
	goto q
V:
	bO = 0
	z = m.Env.PyObject_RichCompare(m, g, c, bO)
	a = m.M
	if z == bO {
		a6 = g
		a7 = bO
		goto q
	}
	g3 = m.G12
	if z == g3 {
		goto W
	}
	g4 = m.G11
	if z == g4 {
		goto W
	}
	g5 = m.G5
	if z != g5 {
		goto aR
	}
W:
	g6 = m.G12
	a5 = base.B2i32(z == g6)
aS:
	d0 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < d0 {
		F = g
		G = a5
		goto e
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = d1
	if d1 != 0 {
		F = g
		G = a5
		goto e
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	F = g
	G = a5
	goto e
D:
	gI = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[45])))
	gK = m.G5
	h = m.Env.PyNumber_Power(m, gJ, J, gK)
	a = m.M
	if h != 0 {
		goto aT
	}
	bI = 0
	do = bI
	dp = J
	dq = bI
	dr = bI
	ds = 987
aU:
	dt = 0
	aB = do
	aC = dp
	aD = dt
	aE = dt
	aF = dq
	aG = dr
	aH = ds
	goto z
aV:
	gG = *(*int32)(unsafe.Add(a, uint32(g)+12))
	gH = *(*int32)(unsafe.Add(a, uint32(c)+12))
	az = gG - gH
	goto C
aW:
	gB = *(*int32)(unsafe.Add(a, uint32(l)+4))
	gC = m.G34
	if gB != gC {
		goto aX
	}
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if gD&2 != 0 {
		goto aY
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < c7 {
		J = l
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = c7 + 1
	J = l
	goto D
X:
	fC = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[36])))
	fD = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(fD)+72))
	if ci == 0 {
		goto aZ
	}
	fE = m.T0[ci].(func(*base.Module, int32, int32) int32)(m, H, ch)
	a = m.M
	c = fE
a0:
	if c != 0 {
		goto a1
	}
	B = 976
	C = 0
	goto c
E:
	fB = m.G5
	br = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if l != fB {
		goto aW
	}
	H = br
	goto X
I:
	switch l2 + -1 {
	case 0:
		bp = 0
		goto Y
	case 1:
		goto a2
	default:
		goto aC
	}
u:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aY == 0 {
		goto k
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < b6 {
		goto k
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = b7
	if b7 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	goto k
J:
	fl = m.G1
	fm = Fn4959(m, l3, l1+l2<<2, b+112, b+104, l2, bl, fl+83910)
	a = m.M
	if fm < 0 {
		goto u
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if b3 != 0 {
		bo = b3
		goto a3
	}
	fn = m.G5
	b4 = *(*int32)(unsafe.Add(a, uint32(fn)))
	if 1073741823 < b4 {
		goto a4
	}
	fo = m.G5
	*(*int32)(unsafe.Add(a, uint32(fo))) = b4 + 1
a4:
	b5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b5
	bo = b5
a3:
	if l2 != 0 {
		l = bo
		goto E
	}
	fp = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if fp != 0 {
		l = bo
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	aX = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aX + 83910
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aX + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aX + 95378
	fq = m.G10
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	fs = m.Env.PyErr_Format(m, fr, aX+94797, b+80)
	a = m.M
	goto u
K:
	bn = *(*int32)(unsafe.Add(a, uint32(l1)))
	b2 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < b2 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = b2 + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bn
	goto J
aB:
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < b1 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = b1 + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bm
	goto K
Y:
	bq = *(*int32)(unsafe.Add(a, uint32(l1)))
	b9 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < b9 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = b9 + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bq
	if bp != 0 {
		l = bp
		goto E
	}
	ft = m.G5
	ca = *(*int32)(unsafe.Add(a, uint32(ft)))
	if 1073741823 < ca {
		goto a8
	}
	fu = m.G5
	*(*int32)(unsafe.Add(a, uint32(fu))) = ca + 1
a8:
	fv = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fv
	fw = *(*int32)(unsafe.Add(a, uint32(b)+104))
	H = fw
	goto X
a2:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < b8 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = b8 + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aZ
	bp = aZ
	goto Y
aD:
	cb = Y + 7675
	goto aE
aF:
	cc = 1
	goto aG
aH:
	cd = Y + 95378
	goto aI
aZ:
	fF = m.Env.PyObject_GetAttr(m, H, ch)
	a = m.M
	c = fF
	goto a0
a1:
	fG = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[35])))
	fH = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(fH)+72))
	if ck == 0 {
		goto ba
	}
	fI = m.T0[ck].(func(*base.Module, int32, int32) int32)(m, H, cj)
	a = m.M
	I = fI
bb:
	if I != 0 {
		goto bc
	}
	cl = 0
	af = cl
	ag = 977
	ah = cl
	goto g
ba:
	fJ = m.Env.PyObject_GetAttr(m, H, cj)
	a = m.M
	I = fJ
	goto bb
bc:
	j = m.Env.PyNumber_Divmod(m, I, c)
	a = m.M
	if j == 0 {
		eH = I
		goto Q
	}
	cm = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cm {
		goto Z
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cn
	if cn != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
Z:
	co = *(*int32)(unsafe.Add(a, uint32(j)+4))
	fK = m.G31
	if co == fK {
		goto bd
	}
	fL = m.G30
	if co != fL {
		goto be
	}
	cp = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if cp != 2 {
		am = cp
		goto aa
	}
	cq = *(*int32)(unsafe.Add(a, uint32(j)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(cq)))
	cr = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < cr {
		cs = cq
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = cr + 1
	fM = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cs = fM
bf:
	bs = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(bs)))
	if ct <= 1073741823 {
		bv = bs
		cA = a1
		cB = ct
		goto ab
	}
	an = bs
	ao = a1
ac:
	cC = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cC {
		d = an
		e = ao
		goto r
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cD
	if cD == 0 {
		cI = an
		cJ = j
		cK = ao
		goto ad
	}
	d = an
	e = ao
r:
	cL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fX = m.G34
	fY = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[46])))
	if cL != fX {
		goto bg
	}
	bx = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bx&1 == 0 {
		goto bh
	}
	cN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cN {
		g = d
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cN + 1
	g = d
ae:
	if g == c {
		A = g
		goto d
	}
	cR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gc = m.G34
	if cR != gc {
		goto bi
	}
	ar = *(*int32)(unsafe.Add(a, uint32(g)+8))
	by = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ar != by {
		goto bj
	}
	as = int32(uint32(ar) >> 3)
bk:
	bA = 0
	if as == bA {
		i = g
		k = bA
		goto a
	}
	if as == 1 {
		goto aV
	}
	cX = as<<2 + 8
	bB = as
	bC = g + cX
	bD = c + cX
bl:
	gd = *(*int32)(unsafe.Add(a, uint32(bC)))
	ge = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = gd - ge
	if uint32(bB) < 2 {
		az = bE
		goto C
	}
	cY = -4
	if bE == 0 {
		bB = bB + -1
		bC = bC + cY
		bD = bD + cY
		goto bl
	}
	az = bE
	goto C
ad:
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
	d = cI
	e = cK
	goto r
bm:
	cE = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cE {
		goto af
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cF
	if cF != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
af:
	fU = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(fU)+112))
	E = m.T0[bw].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if E != 0 {
		goto bn
	}
	ew = 0
	goto S
ag:
	bW = 0
	bX = 977
	goto A
be:
	n = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if n != 0 {
		goto bm
	}
	goto ag
ab:
	*(*int32)(unsafe.Add(a, uint32(bv))) = cB + 1
	an = bv
	ao = cA
	goto ac
bo:
	a2 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	cy = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < cy {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = cy + 1
bp:
	bu = *(*int32)(unsafe.Add(a, uint32(j)+20))
	cz = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741824 <= cz {
		an = bu
		ao = a2
		goto ac
	}
	bv = bu
	cA = a2
	cB = cz
	goto ab
aa:
	if am < 3 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	fN = m.G1
	fO = m.G24
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	fQ = m.Env.PyErr_Format(m, fP, fN+94881, b+32)
	a = m.M
	goto ag
bd:
	cu = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if cu == 2 {
		goto bo
	}
	am = cu
	goto aa
bq:
	bt = 0
	cv = 977
	if am < bt {
		bW = bt
		bX = cv
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = am
	cw = m.G1
	if am == 1 {
		goto br
	}
	cx = 24961
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cw + cx
	fR = m.G24
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	fT = m.Env.PyErr_Format(m, fS, cw+48057, b+48)
	a = m.M
	bW = bt
	bX = cv
	goto A
br:
	cx = 95378
	goto bs
bn:
	ap = m.T0[bw].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if ap == 0 {
		ew = 1
		goto S
	}
	fV = m.T0[bw].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	fW = Fn4853(m, fV, 2)
	a = m.M
	if !(0 <= fW) {
		aI = ap
		a9 = E
		aJ = c
		aK = 0
		aL = n
		aM = 977
		goto N
	}
	cG = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cG {
		d = ap
		e = E
		goto r
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cH
	if cH != 0 {
		d = ap
		e = E
		goto r
	}
	cI = ap
	cJ = n
	cK = E
	goto ad
ah:
	i = f
	k = int32(uint32(c2) >> 31)
	goto a
h:
	bG = 0
	y = m.Env.PyObject_RichCompare(m, v, c, bG)
	a = m.M
	if y == bG {
		a6 = v
		a7 = bG
		goto q
	}
	gw = m.G12
	if y == gw {
		goto ai
	}
	gx = m.G11
	if y == gx {
		goto ai
	}
	gy = m.G5
	if y != gy {
		goto bt
	}
ai:
	gz = m.G12
	a3 = base.B2i32(y == gz)
bu:
	c5 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < c5 {
		F = v
		G = a3
		goto e
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = c6
	if c6 != 0 {
		F = v
		G = a3
		goto e
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	F = v
	G = a3
	goto e
bv:
	gh = m.G20
	if aq != gh {
		goto bw
	}
	if f == c {
		A = f
		goto d
	}
	gi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gj = m.G20
	if gi != gj {
		v = f
		goto h
	}
	c2 = m.Env.PyUnicode_Compare(m, f, c)
	a = m.M
	if c2 != -1 {
		goto ah
	}
	gk = m.Env.PyErr_Occurred(m)
	a = m.M
	if gk == 0 {
		goto ah
	}
	a6 = f
	a7 = 0
	goto q
s:
	if f != 0 {
		goto bx
	}
	af = d
	ag = 978
	ah = e
	goto g
bg:
	f4 = m.G33
	if cL != f4 {
		goto by
	}
	fh = *(*float64)(unsafe.Add(a, uint32(d)+8))
	f5 = m.Env.PyFloat_FromDouble(m, base.F64_add(fh, fh))
	a = m.M
	f = f5
	goto s
bh:
	if bx&-8 != 8 {
		goto bz
	}
	cO = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if bx&2 != 0 {
		goto bA
	}
	cP = cO
bB:
	fZ = m.Env.PyLong_FromLongLong(m, base.I64_extend_i32_s(cP)<<1)
	a = m.M
	f = fZ
	goto s
bz:
	f0 = m.G34
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)+48))
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)+8))
	f3 = m.T0[f2].(func(*base.Module, int32, int32) int32)(m, d, cM)
	a = m.M
	f = f3
	goto s
bA:
	cP = 0 - cO
	goto bB
by:
	f6 = m.Env.PyNumber_Multiply(m, d, cM)
	a = m.M
	f = f6
	goto s
bx:
	aq = *(*int32)(unsafe.Add(a, uint32(f)+4))
	f7 = m.G33
	if aq != f7 {
		goto bC
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f8 = m.G33
	if cQ != f8 {
		goto bD
	}
	hG = *(*float64)(unsafe.Add(a, uint32(f)+8))
	hH = *(*float64)(unsafe.Add(a, uint32(c)+8))
	if base.F64_lt(hG, hH) == 0 {
		A = f
		goto d
	}
	i = f
	k = 1
	goto a
bC:
	gb = m.G34
	if aq != gb {
		goto bv
	}
	g = f
	goto ae
bD:
	f9 = m.G34
	if cQ != f9 {
		v = f
		goto h
	}
	ga = Fn4992(m, f, c)
	a = m.M
	F = f
	G = ga
	goto e
bi:
	gf = m.G33
	if cR != gf {
		v = g
		goto h
	}
	al = *(*float64)(unsafe.Add(a, uint32(c)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 15 < uint32(bF) {
		goto bE
	}
	cZ = 1
	gg = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if base.F64_gt(al, base.F64_convert_i32_s(gg*(cZ-bF&3))) != 0 {
		i = g
		k = cZ
		goto a
	}
	A = g
	goto d
bj:
	cS = 3
	bz = ar & cS
	cT = by & cS
	if !(uint32(bz) <= uint32(cT)) {
		a8 = -1
		goto p
	}
	if !(uint32(cT) <= uint32(bz)) {
		a8 = 1
		goto p
	}
	cU = 3
	cV = int32(uint32(ar) >> (uint(cU) % 32))
	cW = (cV - int32(uint32(by)>>(uint(cU)%32))) * (1 - bz)
	if cW != 0 {
		a8 = cW
		goto p
	}
	as = cV
	goto bk
bE:
	if uint64(base.I64_reinterpret_f64(al)<<1) < 18437736874454810624 {
		goto bF
	}
	if base.F64_gt(al, float64(0)) == 0 {
		A = g
		goto d
	}
	i = g
	k = 1
	goto a
bF:
	c0 = bF & 3
	if base.F64_ge(al, float64(0)) == 0 {
		goto bG
	}
	c1 = 1
	if uint32(c1) < uint32(c0) {
		i = g
		k = c1
		goto a
	}
	if base.F64_lt(al, float64(1.073741824e+09)) != 0 {
		A = g
		goto d
	}
	goto V
bG:
	if c0 == 0 {
		A = g
		goto d
	}
	if base.F64_gt(al, float64(-1.073741824e+09)) == 0 {
		goto V
	}
	i = g
	k = 1
	goto a
bw:
	gl = m.G35
	if aq != gl {
		goto bH
	}
	if f == c {
		A = f
		goto d
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gm = m.G35
	if c3 != gm {
		goto bI
	}
	gn = Fn5065(m, f, c)
	a = m.M
	i = f
	k = gn
	goto a
bH:
	gr = m.G36
	if aq != gr {
		v = f
		goto h
	}
	if f == c {
		A = f
		goto d
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gs = m.G36
	if c4 != gs {
		goto bJ
	}
	gt = Fn5067(m, f, c)
	a = m.M
	i = f
	k = gt
	goto a
bI:
	gp = m.G36
	if c3 != gp {
		v = f
		goto h
	}
	gq = Fn5066(m, f, c)
	a = m.M
	i = f
	k = gq
	goto a
bJ:
	gu = m.G35
	if c4 != gu {
		v = f
		goto h
	}
	gv = Fn5068(m, f, c)
	a = m.M
	i = f
	k = gv
	goto a
bt:
	gA = m.Env.PyObject_IsTrue(m, y)
	a = m.M
	a3 = gA
	goto bu
aj:
	if bH != 0 {
		J = bH
		goto D
	}
	B = 987
	C = 0
	goto c
aX:
	gF = m.Env.PyNumber_Absolute(m, l)
	a = m.M
	bH = gF
	goto aj
aY:
	gE = Fn4961(m, l)
	a = m.M
	bH = gE
	goto aj
F:
	bL = 0
	aw = Fn4975(m, br, h, bL)
	a = m.M
	if aw == bL {
		dZ = bL
		goto ak
	}
	dJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dJ
	gZ = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aw
	ax = Fn4845(m, g0, b+116, -2147483647)
	a = m.M
	dK = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dK {
		goto al
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dL
	if dL != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
al:
	if ax == 0 {
		dZ = dJ
		goto ak
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	g2 = m.G21
	if g1 == g2 {
		goto bK
	}
	ab = 0
	dQ = b + 116
	dR = -2147483646
	ay = x
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ab
	dS = Fn4845(m, ay, dQ, dR)
	a = m.M
	if ab == 0 {
		goto G
	}
	dT = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dT {
		goto G
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dU
	if dU != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
G:
	dV = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dV {
		goto am
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dW
	if dW != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
am:
	dX = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dX {
		goto an
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dY
	if dY != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
an:
	if dS != 0 {
		aS = dS
		aT = b
		aU = h
		goto x
	}
	B = 992
	C = h
	goto c
bM:
	du = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < du {
		goto ao
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dv
	if dv != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ao:
	gX = *(*int32)(unsafe.Add(a, uint32(u)+4))
	gY = m.G21
	if gX == gY {
		goto bN
	}
	dA = -2147483647
	dB = b + 116
	aa = 0
	av = u
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aa
	dC = Fn4845(m, av, dB, dA)
	a = m.M
	if aa == 0 {
		goto H
	}
	dD = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dD {
		goto H
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dE
	if dE != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
H:
	dF = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dF {
		goto ap
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dG
	if dG != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
ap:
	dH = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dH {
		goto aq
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dI
	if dI != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aq:
	if dC != 0 {
		aS = dC
		aT = b
		aU = h
		goto x
	}
	B = 994
	C = h
	goto c
aT:
	c8 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < c8 {
		goto ar
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = c9
	if c9 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ar:
	gL = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[48])))
	da = Fn5020(m, l, gM)
	a = m.M
	if !(0 <= da) {
		B = 991
		C = h
		goto c
	}
	db = m.G1
	gN = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[37])))
	a4 = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[41])))
	gO = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, gN, a4, gO)
	a = m.M
	if da == 0 {
		goto bP
	}
	if w == 0 {
		goto bQ
	}
	dc = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dc {
		x = w
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = dc + 1
	x = w
	goto F
bP:
	if w == 0 {
		goto bR
	}
	df = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < df {
		u = w
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = df + 1
	u = w
as:
	at = m.Env.PyNumber_TrueDivide(m, br, h)
	a = m.M
	if at != 0 {
		goto bS
	}
	dl = 0
bT:
	dm = 0
	bb = dl
	bc = dm
	bd = b
	be = dm
	bf = h
	bg = u
	bh = 994
	goto L
bQ:
	dd = m.Env.PyErr_Occurred(m)
	a = m.M
	if dd == 0 {
		goto at
	}
	gP = m.G15
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	gR = m.Env.PyErr_GivenExceptionMatches(m, dd, gQ)
	a = m.M
	if gR != 0 {
		goto bU
	}
	B = 992
	C = h
	goto c
at:
	de = Fn4855(m, a4)
	a = m.M
	if de != 0 {
		x = de
		goto F
	}
	B = 992
	C = h
	goto c
bU:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto at
bR:
	dg = m.Env.PyErr_Occurred(m)
	a = m.M
	if dg == 0 {
		goto au
	}
	gS = m.G15
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	gU = m.Env.PyErr_GivenExceptionMatches(m, dg, gT)
	a = m.M
	if gU != 0 {
		goto bV
	}
	B = 994
	C = h
	goto c
au:
	dh = Fn4855(m, a4)
	a = m.M
	if dh != 0 {
		u = dh
		goto as
	}
	B = 994
	C = h
	goto c
bV:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto au
bW:
	dn = 0
	au = Fn4975(m, Z, h, dn)
	a = m.M
	if au != 0 {
		goto bM
	}
	do = dn
	dp = Z
	dq = h
	dr = u
	ds = 994
	goto aU
bS:
	di = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = di
	gV = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = at
	Z = Fn4845(m, gW, b+116, -2147483647)
	a = m.M
	dj = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dj {
		goto av
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dk
	if dk != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
av:
	if Z != 0 {
		goto bW
	}
	dl = di
	goto bT
bN:
	bJ = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(u)+12))
	dw = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < dw {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = dw + 1
bX:
	dx = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < dx {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = dx + 1
bY:
	dy = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dy {
		goto aw
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dz
	if dz != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aw:
	dA = 2
	dB = b + 112
	aa = bK
	av = bJ
	goto bO
ak:
	eI = x
	eJ = dZ
	eK = h
	eL = 992
	goto P
bK:
	bM = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(x)+12))
	dM = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < dM {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = dM + 1
bZ:
	dN = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < dN {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = dN + 1
b0:
	dO = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dO {
		goto ax
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dP
	if dP != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ax:
	ab = bN
	dQ = b + 112
	dR = 3
	ay = bM
	goto bL
aR:
	g7 = m.Env.PyObject_IsTrue(m, z)
	a = m.M
	a5 = g7
	goto aS
aP:
	d3 = 0 - az
	goto aQ
aN:
	d8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g8 = m.G34
	g9 = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[46])))
	if d8 != g8 {
		goto b1
	}
	bP = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bP&1 == 0 {
		goto b2
	}
	ea = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ea {
		K = d
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ea + 1
	K = d
ay:
	ed = 0
	ee = Fn5004(m, K, c)
	a = m.M
	if ed <= ee {
		goto b3
	}
	bS = K
	bT = ed
	bU = 980
	goto B
aO:
	*(*int32)(unsafe.Add(a, uint32(e))) = d7 + 1
	o = d
	p = e
	q = e
	r = b
	s = c
	t = d6
	goto b
t:
	if aA != 0 {
		K = aA
		goto ay
	}
	af = d
	ag = 980
	ah = e
	goto g
b1:
	hf = m.G33
	if d8 != hf {
		goto b4
	}
	fi = *(*float64)(unsafe.Add(a, uint32(d)+8))
	hg = m.Env.PyFloat_FromDouble(m, base.F64_add(fi, fi))
	a = m.M
	aA = hg
	goto t
b2:
	if bP&-8 != 8 {
		goto b5
	}
	eb = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if bP&2 != 0 {
		goto b6
	}
	ec = eb
b7:
	ha = m.Env.PyLong_FromLongLong(m, base.I64_extend_i32_s(ec)<<1)
	a = m.M
	aA = ha
	goto t
b5:
	hb = m.G34
	hc = *(*int32)(unsafe.Add(a, uint32(hb)+48))
	hd = *(*int32)(unsafe.Add(a, uint32(hc)+8))
	he = m.T0[hd].(func(*base.Module, int32, int32) int32)(m, d, d9)
	a = m.M
	aA = he
	goto t
b6:
	ec = 0 - eb
	goto b7
b4:
	hh = m.Env.PyNumber_Multiply(m, d, d9)
	a = m.M
	aA = hh
	goto t
b3:
	ef = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ef {
		goto az
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = eg
	if eg != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
az:
	if ee == 0 {
		goto b8
	}
	eh = *(*int32)(unsafe.Add(a, uint32(e)+4))
	hi = m.G34
	hj = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[40])))
	if eh != hi {
		goto b9
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bQ&1 == 0 {
		goto ca
	}
	ei = 0
	ej = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ej {
		o = d
		p = ac
		q = e
		r = b
		s = c
		t = ei
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = ej + 1
	o = d
	p = ac
	q = e
	r = b
	s = c
	t = ei
	goto b
j:
	if ae == 0 {
		goto cb
	}
	o = d
	p = ae
	q = e
	r = b
	s = c
	t = 0
	goto b
cc:
	et = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if ek != 0 {
		goto cd
	}
	eu = et
ce:
	hy = m.Env.PyLong_FromLong(m, eu+1)
	a = m.M
	ae = hy
	goto j
b8:
	hs = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[46])))
	ad = Fn5069(m, e, ht)
	a = m.M
	if ad != 0 {
		goto cf
	}
	af = d
	ag = 983
	ah = e
	goto g
b9:
	hp = m.G33
	if eh != hp {
		goto cg
	}
	hI = *(*float64)(unsafe.Add(a, uint32(e)+8))
	hq = m.Env.PyFloat_FromDouble(m, base.F64_add(hI, float64(1)))
	a = m.M
	ae = hq
	goto j
ca:
	ek = bQ & 2
	el = int32(uint32(bQ) >> 3)
	if el == 1 {
		goto cc
	}
	if el != 2 {
		goto ch
	}
	hE = int64(*(*uint32)(unsafe.Add(a, uint32(e)+16)))
	hF = int64(*(*uint32)(unsafe.Add(a, uint32(e)+12)))
	ff = hE<<30 | hF
	if ek != 0 {
		goto ci
	}
	fg = ff
cj:
	hk = m.Env.PyLong_FromLongLong(m, fg+1)
	a = m.M
	ae = hk
	goto j
ch:
	hl = m.G34
	hm = *(*int32)(unsafe.Add(a, uint32(hl)+48))
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	ho = m.T0[hn].(func(*base.Module, int32, int32) int32)(m, e, ac)
	a = m.M
	ae = ho
	goto j
ci:
	fg = 0 - ff
	goto cj
cg:
	hr = m.Env.PyNumber_Add(m, e, ac)
	a = m.M
	ae = hr
	goto j
cf:
	bR = 0
	hu = m.G1
	hv = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[48])))
	em = Fn4972(m, ad, hv, bR)
	a = m.M
	if !(bR <= em) {
		bS = ad
		bT = bR
		bU = 983
		goto B
	}
	en = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < en {
		goto aA
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = eo
	if eo != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aA:
	if em == 0 {
		goto ck
	}
	ep = 0
	eq = *(*int32)(unsafe.Add(a, uint32(e)))
	if eq <= 1073741823 {
		goto cl
	}
	o = d
	p = e
	q = e
	r = b
	s = c
	t = ep
	goto b
ck:
	hw = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[40])))
	er = 0
	es = Fn4984(m, e, hx, 1, er)
	a = m.M
	if es == er {
		goto cm
	}
	o = d
	p = es
	q = e
	r = b
	s = c
	t = 0
	goto b
cl:
	*(*int32)(unsafe.Add(a, uint32(e))) = eq + 1
	o = d
	p = e
	q = e
	r = b
	s = c
	t = ep
	goto b
cm:
	af = d
	ag = 986
	ah = e
	goto g
cd:
	eu = 0 - et
	goto ce
cb:
	af = d
	ag = 981
	ah = e
	goto g
aL:
	eA = 95378
	goto aM
aJ:
	eQ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if !(eQ <= 1073741823) {
		L = 0
		N = eP
		O = aJ
		P = aK
		Q = aL
		R = aM
		goto f
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = eR
	ba = 0
	if eR != 0 {
		L = ba
		N = ba
		O = aJ
		P = aK
		Q = aL
		R = aM
		goto f
	}
	eS = ba
	eT = aI
	eU = ba
	eV = aJ
	eW = aK
	eX = aL
	eY = aM
	goto M
}
func Fn8398(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, L, b, N, s, t, w, O, P, d, i, Q, R, S, j, x int32
	var c, T, y, U, z, V, k, W, X, Y, A, B, Z, l, e, aa int32
	var C, ab, D, ac, ad, f, u, ae, E, af, F, ag, ah, n, g, o int32
	var p, G, H, q, r, I, J, K, h int32
	var ai int64
	_, _ = S, Y
	v = 0
	L = m.G0
	b = L - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	N = m.G1
	ai = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ai
	if l3 == v {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto a
	}
	if s == 0 {
		goto e
	}
	switch l2 {
	case 0:
		goto f
	case 1:
		goto h
	default:
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 4464
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 95378
	W = m.G10
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = m.Env.PyErr_Format(m, X, k+94797, b)
	a = m.M
a:
	K = m.G1
	Fn8063(m, K+4441, 911, K+1558)
	a = m.M
	h = 0
b:
	m.G0 = b + 80
	return h
g:
	e = 0
	if l == e {
		o = e
		p = e
		goto c
	}
	aa = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[51])))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	D = *(*int32)(unsafe.Add(a, uint32(ab)+72))
	if D == 0 {
		goto j
	}
	ac = m.T0[D].(func(*base.Module, int32, int32) int32)(m, c, C)
	a = m.M
	f = ac
k:
	u = 0
	if f == u {
		o = u
		p = u
		goto c
	}
	ae = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[52])))
	af = *(*int32)(unsafe.Add(a, uint32(c)+4))
	F = *(*int32)(unsafe.Add(a, uint32(af)+72))
	if F == 0 {
		goto l
	}
	ag = m.T0[F].(func(*base.Module, int32, int32) int32)(m, c, E)
	a = m.M
	n = ag
m:
	if n != 0 {
		goto n
	}
	o = f
	p = 0
c:
	Fn8022(m, l)
	a = m.M
	Fn8022(m, o)
	a = m.M
	Fn8022(m, p)
	a = m.M
	G = m.G1
	Fn8063(m, G+4441, 919, G+1558)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if H == 0 {
		h = e
		goto b
	}
	q = H
	r = e
o:
	I = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < I {
		h = r
		goto b
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = J
	if J != 0 {
		h = r
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	h = r
	goto b
p:
	Z = m.Env.PyObject_GetAttr(m, c, y)
	a = m.M
	l = Z
	goto g
q:
	if d == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
d:
	T = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[50])))
	U = *(*int32)(unsafe.Add(a, uint32(c)+4))
	z = *(*int32)(unsafe.Add(a, uint32(U)+72))
	if z == 0 {
		goto p
	}
	V = m.T0[z].(func(*base.Module, int32, int32) int32)(m, c, y)
	a = m.M
	l = V
	goto g
e:
	if l2 != 1 {
		goto i
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < x {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = x + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	c = j
	goto d
f:
	O = m.G1
	P = Fn8248(m, l3, l1+l2<<2, b+64, b+76, l2, s, O+4464)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if P < 0 {
		goto q
	}
	if l2 != 0 {
		c = d
		goto d
	}
	if d != 0 {
		c = d
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i + 4464
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i + 95378
	Q = m.G10
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, i+94797, b+32)
	a = m.M
	goto a
h:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < w {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = w + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto f
t:
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = l
	q = c
	r = g
	goto o
j:
	ad = m.Env.PyObject_GetAttr(m, c, C)
	a = m.M
	f = ad
	goto k
l:
	ah = m.Env.PyObject_GetAttr(m, c, E)
	a = m.M
	n = ah
	goto m
n:
	g = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if g != 0 {
		goto t
	}
	o = f
	p = n
	goto c
}
func Fn8591(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var az, d6, b, i, D, d7, aA, aB, a5, d8, d9, a6, ea, a7, eb, a8 int32
	var aC, a9, ec, ba, ed, bb, aD, bc, ee, bd, ef, be, aE, bf, eg, bg int32
	var eh, bh, aF, bi, ei, bj, ej, bk, aG, bl, ek, bm, el, bn, aH, bo int32
	var em, bp, en, bq, aI, eo, ac, ep, eq, er, ad, br, bs, aJ, bt, es int32
	var w, et, bu, bv, eu, bw, ev, ew, bx, aK, ex, ey, by, ae, ez, eA int32
	var eB, eC, eD, aL, eE, eF, bz, eG, eH, aM, eI, eJ, bA, eK, eL, aN int32
	var eM, eN, t, E, g, F, G, H, I, J, c, bB, bC, aO, bD, bE int32
	var bF, eO, eP, l, bG, bH, bI, eQ, eR, eS, eT, bJ, bK, bL, bM, aP int32
	var eU, eV, u, eW, eX, aQ, aR, bN, bO, bP, bQ, aS, K, bR, bS, bT int32
	var eY, eZ, L, bU, bV, bW, bX, bY, e0, e1, e2, e3, bZ, e4, b0, e5 int32
	var e6, o, e7, b1, e8, b2, e9, fa, k, b3, b4, aT, fb, b5, b6, fc int32
	var fd, fe, ff, fg, fh, fi, fj, fk, fl, fm, af, fn, aU, ag, b7, v int32
	var fo, fp, N, b8, b9, ca, fq, fr, O, cb, cc, cd, ce, cf, cg, ch int32
	var ci, fs, aV, ft, P, cj, ck, fu, fv, fw, cl, p, fx, fy, aW, aX int32
	var cm, cn, co, cp, x, Q, cq, cr, cs, R, ct, cu, cv, cw, cx, fz int32
	var fA, cy, cz, cA, cB, cC, cD, cE, h, fB, fC, fD, fE, fF, fG, fH int32
	var fI, cF, fJ, aY, fK, S, cG, cH, fL, fM, fN, fO, fP, cI, cJ, fQ int32
	var aZ, fR, T, cK, cL, fS, fT, fU, fV, fW, cM, cN, cO, cP, a0, fX int32
	var cQ, fY, cR, fZ, j, f0, f1, f2, f3, f4, f5, f6, f7, f8, f9, ga int32
	var gb, gc, gd, ge, gf, gg, gh, gi, gj, gk, gl, gm, gn, a1, q, gp int32
	var cS, gq, cT, gr, gs, cU, gt, gu, gv, gw, cV, n, cW, cX, cY, gx int32
	var gy, cZ, c0, a2, c1, c2, c3, c4, c5, c6, r, gz, c7, gA, c8, gB int32
	var gC, s, c9, da, gD, gE, a3, a4, db, dc, dd, de, df, U, dg, y int32
	var dh, di, dj, dk, dl, dm, dn, V, W, X, do, dp, ah, ai, dq, dr int32
	var z, A, B, C, d, e, f, ds, Y, Z, aa, dt, du, dv, dw, aj int32
	var dx, dy, ak, dz, dA, al, dB, dC, am, dD, dE, an, dF, dG, ao, dH int32
	var dI, ap, dJ, dK, aq, dL, dM, dN, dO, ar, dP, dQ, as, dR, dS, at int32
	var dT, dU, au, dV, dW, av, dX, dY, aw, dZ, d0, ax, d1, d2, d3, d4 int32
	var d5, ab int32
	var ay, gF, gG, gH, gI int64
	_, _ = er, eB
	az = 0
	d6 = m.G0
	b = d6 - 144
	m.G0 = b
	ay = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ay
	i = m.Env.PyDict_New(m)
	a = m.M
	if i == az {
		ab = az
		goto d
	}
	D = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d7
	gF = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gI
	if l3 == 0 {
		goto G
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aA < 0 {
		goto f
	}
	if aA == 0 {
		goto G
	}
	switch l2 {
	case 0:
		goto H
	case 1:
		goto aq
	default:
	}
ar:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	ae = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ae + 24196
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ae + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ae + 95378
	ez = m.G10
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	eB = m.Env.PyErr_Format(m, eA, ae+94797, b)
	a = m.M
e:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ar == 0 {
		goto g
	}
	dP = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dP {
		goto g
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dQ
	if dQ != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
g:
	as = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if as == 0 {
		goto h
	}
	dR = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dR {
		goto h
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dS
	if dS != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
h:
	at = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if at == 0 {
		goto i
	}
	dT = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dT {
		goto i
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dU
	if dU != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
i:
	au = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if au == 0 {
		goto j
	}
	dV = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dV {
		goto j
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dW
	if dW != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
j:
	av = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if av == 0 {
		goto k
	}
	dX = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dX {
		goto k
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dY
	if dY != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
k:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aw == 0 {
		goto l
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dZ {
		goto l
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = d0
	if d0 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
l:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if ax == 0 {
		goto m
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < d1 {
		goto m
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = d2
	if d2 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
m:
	d3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741824 <= d3 {
		goto I
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = d4
	if d4 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
I:
	d5 = m.G1
	Fn8530(m, d5+24191, 313, d5+3810)
	a = m.M
	ab = az
d:
	m.G0 = b + 144
	return ab
n:
	c = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bB {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bB + 1
as:
	bC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bC {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bC + 1
at:
	aO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(aO)+84))
	if bD&268435456 == 0 {
		goto au
	}
	bE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bE {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bE + 1
av:
	bF = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eO
	eP = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	l = m.Env.PyObject_VectorcallMethod(m, eP, b+64, int32(-2147483646), int32(0))
	a = m.M
	bG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bG {
		goto J
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bH
	if bH != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
J:
	bI = 358
	if l == 0 {
		d = c
		e = g
		f = bI
		goto a
	}
	eQ = m.G12
	if l == eQ {
		goto K
	}
	eR = m.G11
	if l == eR {
		goto K
	}
	eS = m.G5
	if l != eS {
		goto aw
	}
K:
	eT = m.G12
	bK = base.B2i32(l == eT)
ax:
	bL = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bL {
		goto L
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bM
	if bM != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
L:
	if bK == 0 {
		h = c
		goto M
	}
	aP = 359
	eU = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[60])))
	u = Fn8527(m, eV)
	a = m.M
	if u == 0 {
		d = c
		e = g
		f = aP
		goto a
	}
	eW = *(*int32)(unsafe.Add(a, uint32(u)+4))
	eX = m.G21
	if eW == eX {
		goto ay
	}
	aS = 0
	K = u
	bR = b + 64 | 4
	bS = -2147483645
az:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	bT = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eY
	eZ = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eZ
	L = Fn8529(m, K, bR, bS, 0)
	a = m.M
	Fn8518(m, aS)
	a = m.M
	bU = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bU {
		goto N
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bV
	if bV != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
N:
	if L == 0 {
		d = c
		e = g
		f = aP
		goto a
	}
	Fn8592(m, L)
	a = m.M
	bW = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bW {
		d = c
		e = g
		f = aP
		goto a
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bX
	bY = 359
	if bX == 0 {
		z = c
		A = L
		B = g
		C = bY
		goto c
	}
	d = c
	e = g
	f = bY
a:
	ds = m.G1
	Fn8530(m, ds+24191, f, ds+3810)
	a = m.M
	Y = d
	Z = 0
	aa = e
O:
	dt = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dt {
		goto P
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = du
	if du != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
P:
	dv = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dv {
		goto Q
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dw
	if dw != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
Q:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aj == 0 {
		goto o
	}
	dx = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dx {
		goto o
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dy
	if dy != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
o:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ak == 0 {
		goto p
	}
	dz = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dz {
		goto p
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dA
	if dA != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
p:
	al = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if al == 0 {
		goto q
	}
	dB = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dB {
		goto q
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dC
	if dC != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
q:
	am = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if am == 0 {
		goto r
	}
	dD = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dD {
		goto r
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dE
	if dE != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
r:
	an = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if an == 0 {
		goto s
	}
	dF = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dF {
		goto s
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dG
	if dG != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
s:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if ao == 0 {
		goto t
	}
	dH = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dH {
		goto t
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dI
	if dI != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
t:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if ap == 0 {
		goto u
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dJ {
		goto u
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dK
	if dK != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
u:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aq == 0 {
		goto v
	}
	dL = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dL {
		goto v
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dM
	if dM != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
v:
	dN = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741824 <= dN {
		ab = Z
		goto d
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dO
	if dO != 0 {
		ab = Z
		goto d
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	ab = Z
	goto d
R:
	eE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = eE
	if 1073741823 < aL {
		goto aA
	}
	eF = m.G5
	bz = aL + 1
	*(*int32)(unsafe.Add(a, uint32(eF))) = bz
	aM = bz
aB:
	eI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = eI
	if 1073741823 < aM {
		goto aC
	}
	eJ = m.G5
	bA = aM + 1
	*(*int32)(unsafe.Add(a, uint32(eJ))) = bA
	aN = bA
aD:
	eM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = eM
	if 1073741823 < aN {
		goto aE
	}
	eN = m.G5
	*(*int32)(unsafe.Add(a, uint32(eN))) = aN + 1
aE:
	t = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = t
	E = t
	g = t
	F = t
	G = t
	H = t
	I = t
	J = t
	goto n
S:
	eC = m.G5
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	aL = eD
	goto R
G:
	if l2 != 1 {
		goto ar
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	bt = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bt {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bt + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aJ
	es = m.G5
	w = *(*int32)(unsafe.Add(a, uint32(es)))
	if w < 1073741824 {
		goto aG
	}
	et = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = et
aH:
	bv = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bv
	eu = *(*int32)(unsafe.Add(a, uint32(bv)))
	aK = eu
aI:
	ex = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ex
	if 1073741823 < aK {
		goto S
	}
	ey = m.G5
	by = aK + 1
	*(*int32)(unsafe.Add(a, uint32(ey))) = by
	aL = by
	goto R
f:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ad == 0 {
		goto e
	}
	br = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < br {
		goto e
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = bs
	if bs != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	goto e
H:
	d8 = m.G1
	d9 = Fn8570(m, l3, l1+l2<<2, b+64, i, b+112, l2, aA, d8+24196, 1)
	a = m.M
	if d9 < 0 {
		goto f
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if a6 != 0 {
		aC = a6
		goto aJ
	}
	ea = m.G5
	a7 = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < a7 {
		goto aK
	}
	eb = m.G5
	*(*int32)(unsafe.Add(a, uint32(eb))) = a7 + 1
aK:
	a8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a8
	aC = a8
aJ:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if a9 != 0 {
		aD = a9
		goto aL
	}
	ec = m.G5
	ba = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < ba {
		goto aM
	}
	ed = m.G5
	*(*int32)(unsafe.Add(a, uint32(ed))) = ba + 1
aM:
	bb = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bb
	aD = bb
aL:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bc != 0 {
		aE = bc
		goto aN
	}
	ee = m.G5
	bd = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < bd {
		goto aO
	}
	ef = m.G5
	*(*int32)(unsafe.Add(a, uint32(ef))) = bd + 1
aO:
	be = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = be
	aE = be
aN:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bf != 0 {
		aF = bf
		goto aP
	}
	eg = m.G5
	bg = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < bg {
		goto aQ
	}
	eh = m.G5
	*(*int32)(unsafe.Add(a, uint32(eh))) = bg + 1
aQ:
	bh = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bh
	aF = bh
aP:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bi != 0 {
		aG = bi
		goto aR
	}
	ei = m.G5
	bj = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < bj {
		goto aS
	}
	ej = m.G5
	*(*int32)(unsafe.Add(a, uint32(ej))) = bj + 1
aS:
	bk = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bk
	aG = bk
aR:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bl != 0 {
		aH = bl
		goto aT
	}
	ek = m.G5
	bm = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < bm {
		goto aU
	}
	el = m.G5
	*(*int32)(unsafe.Add(a, uint32(el))) = bm + 1
aU:
	bn = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bn
	aH = bn
aT:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bo != 0 {
		aI = bo
		goto aV
	}
	em = m.G5
	bp = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < bp {
		goto aW
	}
	en = m.G5
	*(*int32)(unsafe.Add(a, uint32(en))) = bp + 1
aW:
	bq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bq
	aI = bq
aV:
	if l2 != 0 {
		E = aI
		g = aC
		F = aH
		G = aD
		H = aE
		I = aF
		J = aG
		goto n
	}
	eo = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if eo != 0 {
		E = aI
		g = aC
		F = aH
		G = aD
		H = aE
		I = aF
		J = aG
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ac + 24196
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ac + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ac + 95378
	ep = m.G10
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	er = m.Env.PyErr_Format(m, eq, ac+94797, b+32)
	a = m.M
	goto f
aq:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	a5 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < a5 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = a5 + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aB
	goto H
aY:
	bw = m.G5
	*(*int32)(unsafe.Add(a, uint32(bw))) = w + 2
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bw
	if w < 1073741822 {
		goto aZ
	}
	ev = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ev
	goto S
aG:
	bu = m.G5
	*(*int32)(unsafe.Add(a, uint32(bu))) = w + 1
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bu
	if w != 1073741823 {
		goto aY
	}
	goto aH
aZ:
	ew = m.G5
	bx = w + 3
	*(*int32)(unsafe.Add(a, uint32(ew))) = bx
	aK = bx
	goto aI
aA:
	eG = m.G5
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	aM = eH
	goto aB
aC:
	eK = m.G5
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	aN = eL
	goto aD
c:
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	d = z
	e = B
	f = C
	goto a
T:
	dq = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dq {
		d = c
		e = g
		f = ai
		goto a
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dr
	if dr != 0 {
		d = c
		e = g
		f = ai
		goto a
	}
	z = c
	A = ah
	B = g
	C = ai
	goto c
w:
	do = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < do {
		d = V
		e = g
		f = X
		goto a
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dp
	if dp == 0 {
		z = V
		A = W
		B = g
		C = X
		goto c
	}
	d = V
	e = g
	f = X
	goto a
x:
	V = c
	W = c
	X = 365
	goto w
y:
	gz = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[63])))
	gA = *(*int32)(unsafe.Add(a, uint32(r)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(gA)+72))
	if c8 == 0 {
		goto a0
	}
	gB = m.T0[c8].(func(*base.Module, int32, int32) int32)(m, r, c7)
	a = m.M
	s = gB
a1:
	if s != 0 {
		goto a2
	}
	V = h
	W = r
	X = 371
	goto w
U:
	f0 = m.G5
	if G == f0 {
		goto V
	}
	f1 = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[64])))
	f3 = m.Env.PyDict_SetItem(m, i, f2, G)
	a = m.M
	if 0 <= f3 {
		goto V
	}
	d = h
	e = j
	f = 375
	goto a
z:
	fX = m.G5
	cQ = *(*int32)(unsafe.Add(a, uint32(fX)))
	if 1073741823 < cQ {
		goto W
	}
	fY = m.G5
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(fY))) = cR
	if cR != 0 {
		goto W
	}
	fZ = m.G5
	m.Env.X_Py_Dealloc(m, fZ)
	a = m.M
W:
	j = a0
	goto U
a3:
	cN = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cN {
		d = c
		e = g
		f = bI
		goto a
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cO
	cP = 358
	if cO != 0 {
		d = c
		e = g
		f = cP
		goto a
	}
	z = c
	A = l
	B = g
	C = cP
	goto c
M:
	fB = m.G5
	if g != fB {
		j = g
		goto U
	}
	fC = m.G5
	if E != fC {
		goto b
	}
	fD = m.G5
	if F != fD {
		goto b
	}
	fE = m.G5
	if J != fE {
		goto b
	}
	fF = m.G5
	if H != fF {
		goto b
	}
	fG = m.G5
	if G != fG {
		goto b
	}
	fH = m.G5
	if I != fH {
		goto b
	}
	fI = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if fI != 0 {
		goto b
	}
	cF = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[65])))
	aY = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[66])))
	fK = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, fJ, aY, fK)
	a = m.M
	if S == 0 {
		goto a4
	}
	cG = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cG {
		r = S
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = cG + 1
	r = S
	goto y
au:
	e0 = m.G36
	if aO == e0 {
		goto A
	}
	if bD&134217728 != 0 {
		goto A
	}
	e1 = m.G36
	e2 = m.Env.PyType_IsSubtype(m, aO, e1)
	a = m.M
	if e2 != 0 {
		goto A
	}
	e3 = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[67])))
	e4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(e4)+72))
	if b0 == 0 {
		goto a5
	}
	e5 = m.T0[b0].(func(*base.Module, int32, int32) int32)(m, c, bZ)
	a = m.M
	o = e5
a6:
	if o != 0 {
		goto a7
	}
	d = c
	e = g
	f = 364
	goto a
aw:
	bJ = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if bJ < 0 {
		goto a3
	}
	bK = bJ
	goto ax
ay:
	aQ = *(*int32)(unsafe.Add(a, uint32(u)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bN {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bN + 1
a8:
	bO = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bO {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bO + 1
a9:
	bP = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bP {
		goto X
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bQ
	if bQ != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
X:
	aS = aR
	K = aQ
	bR = b + 64
	bS = 4
	goto az
A:
	ch = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ch {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ch + 1
ba:
	ci = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[65])))
	aV = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[68])))
	ft = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, fs, aV, ft)
	a = m.M
	if P == 0 {
		goto bb
	}
	cj = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cj {
		p = P
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = cj + 1
	p = P
Y:
	fx = *(*int32)(unsafe.Add(a, uint32(p)+4))
	fy = m.G21
	if fx == fy {
		goto bc
	}
	x = 0
	Q = p
	cq = b + 68
	cr = -2147483647
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = x
	cs = 0
	R = Fn8529(m, Q, cq, cr, cs)
	a = m.M
	if x == cs {
		goto B
	}
	ct = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ct {
		goto B
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cu
	if cu != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
B:
	cv = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cv {
		goto Z
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cw
	if cw != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
Z:
	if R == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = R
	cx = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fz
	fA = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	cy = m.Env.PyObject_VectorcallMethod(m, fA, b+64, int32(-2147483645), int32(0))
	a = m.M
	cz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cz {
		goto aa
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cA
	if cA != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aa:
	cB = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cB {
		goto ab
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cC
	if cC != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ab:
	if cy != 0 {
		goto be
	}
	d = c
	e = g
	f = 365
	goto a
a5:
	e6 = m.Env.PyObject_GetAttr(m, c, bZ)
	a = m.M
	o = e6
	goto a6
a7:
	e7 = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[70])))
	e8 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(e8)+72))
	if b2 == 0 {
		goto bf
	}
	e9 = m.T0[b2].(func(*base.Module, int32, int32) int32)(m, o, b1)
	a = m.M
	k = e9
bg:
	if k != 0 {
		goto bh
	}
	ah = o
	ai = 364
	goto T
bf:
	fa = m.Env.PyObject_GetAttr(m, o, b1)
	a = m.M
	k = fa
	goto bg
bh:
	b3 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b3 {
		goto ac
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b4
	if b4 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ac:
	aT = *(*int32)(unsafe.Add(a, uint32(k)+4))
	fb = m.G20
	if aT != fb {
		goto bi
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(k)))
	if b5 <= 1073741823 {
		goto bj
	}
	v = k
C:
	fo = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[71])))
	N = m.Env.PyUnicode_Concat(m, fp, v)
	a = m.M
	if N != 0 {
		goto bk
	}
	ah = v
	ai = 363
	goto T
ad:
	if 1073741823 < aU {
		v = ag
		goto C
	}
	b7 = aU + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b7
	if b7 != 0 {
		v = ag
		goto C
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	v = ag
	goto C
bi:
	fc = m.G34
	if aT != fc {
		goto bl
	}
	fd = m.G34
	fe = *(*int32)(unsafe.Add(a, uint32(fd)+44))
	ff = m.T0[fe].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	af = ff
ae:
	if af != 0 {
		goto bm
	}
	V = c
	W = k
	X = 364
	goto w
bj:
	b6 = b5 + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = b6
	aU = b6
	ag = k
	goto ad
bl:
	fg = m.G33
	if aT == fg {
		fh = m.G33
		fi = *(*int32)(unsafe.Add(a, uint32(fh)+44))
		fj = m.T0[fi].(func(*base.Module, int32) int32)(m, k)
		a = m.M
		af = fj
		goto ae
	}
	fk = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[72])))
	fm = m.Env.PyObject_Format(m, k, fl)
	a = m.M
	af = fm
	goto ae
bm:
	fn = *(*int32)(unsafe.Add(a, uint32(k)))
	aU = fn
	ag = af
	goto ad
bk:
	b8 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < b8 {
		goto af
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = b9
	if b9 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
af:
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ca
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = N
	fq = m.G10
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	O = Fn8529(m, fr, b+68, -2147483647, ca)
	a = m.M
	cb = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cb {
		goto ag
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cc
	if cc != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ag:
	cd = 363
	if O == 0 {
		d = c
		e = g
		f = cd
		goto a
	}
	Fn8592(m, O)
	a = m.M
	ce = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ce {
		d = c
		e = g
		f = cd
		goto a
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cf
	cg = 363
	if cf == 0 {
		z = c
		A = O
		B = g
		C = cg
		goto c
	}
	d = c
	e = g
	f = cg
	goto a
bb:
	ck = m.Env.PyErr_Occurred(m)
	a = m.M
	if ck == 0 {
		goto bn
	}
	fu = m.G15
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	fw = m.Env.PyErr_GivenExceptionMatches(m, ck, fv)
	a = m.M
	if fw == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bn:
	cl = Fn8532(m, aV)
	a = m.M
	if cl == 0 {
		goto x
	}
	p = cl
	goto Y
bc:
	aW = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cm = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < cm {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = cm + 1
bo:
	cn = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < cn {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = cn + 1
bp:
	co = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < co {
		goto ah
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cp
	if cp != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ah:
	x = aX
	Q = aW
	cq = b + 64
	cr = 2
	goto bd
be:
	cD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cD {
		goto ai
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cE
	if cE != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ai:
	h = cy
	goto M
b:
	cJ = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[65])))
	aZ = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[73])))
	fR = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	T = m.Env.X_PyDict_GetItem_KnownHash(m, fQ, aZ, fR)
	a = m.M
	if T == 0 {
		goto bq
	}
	cK = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cK {
		a0 = T
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = cK + 1
	a0 = T
	goto z
a4:
	cH = m.Env.PyErr_Occurred(m)
	a = m.M
	if cH == 0 {
		goto aj
	}
	fL = m.G15
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	fN = m.G5
	fO = m.Env.PyErr_GivenExceptionMatches(m, cH, fM)
	a = m.M
	if fO != 0 {
		goto br
	}
	d = h
	e = fN
	f = 371
	goto a
aj:
	fP = m.G5
	cI = Fn8532(m, aY)
	a = m.M
	if cI != 0 {
		r = cI
		goto y
	}
	d = h
	e = fP
	f = 371
	goto a
br:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aj
bq:
	cL = m.Env.PyErr_Occurred(m)
	a = m.M
	if cL == 0 {
		goto ak
	}
	fS = m.G15
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	fU = m.G5
	fV = m.Env.PyErr_GivenExceptionMatches(m, cL, fT)
	a = m.M
	if fV != 0 {
		goto bs
	}
	d = h
	e = fU
	f = 373
	goto a
ak:
	fW = m.G5
	cM = Fn8532(m, aZ)
	a = m.M
	if cM != 0 {
		a0 = cM
		goto z
	}
	d = h
	e = fW
	f = 373
	goto a
bs:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ak
V:
	f4 = m.G5
	if F == f4 {
		goto bt
	}
	f5 = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[74])))
	f7 = m.Env.PyDict_SetItem(m, i, f6, F)
	a = m.M
	if !(0 <= f7) {
		d = h
		e = j
		f = 377
		goto a
	}
bt:
	f8 = m.G5
	if E == f8 {
		goto bu
	}
	f9 = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[75])))
	gb = m.Env.PyDict_SetItem(m, i, ga, E)
	a = m.M
	if !(0 <= gb) {
		d = h
		e = j
		f = 379
		goto a
	}
bu:
	gc = m.G5
	if H == gc {
		goto bv
	}
	gd = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[76])))
	gf = m.Env.PyDict_SetItem(m, i, ge, H)
	a = m.M
	if !(0 <= gf) {
		d = h
		e = j
		f = 381
		goto a
	}
bv:
	gg = m.G5
	if I == gg {
		goto bw
	}
	gh = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[77])))
	gj = m.Env.PyDict_SetItem(m, i, gi, I)
	a = m.M
	if !(0 <= gj) {
		d = h
		e = j
		f = 383
		goto a
	}
bw:
	gk = m.G5
	if J == gk {
		goto bx
	}
	gl = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[78])))
	gn = m.Env.PyDict_SetItem(m, i, gm, J)
	a = m.M
	if !(0 <= gn) {
		d = h
		e = j
		f = 385
		goto a
	}
bx:
	a1 = 386
	q = m.Env.PyDict_Copy(m, i)
	a = m.M
	if q == 0 {
		d = h
		e = j
		f = a1
		goto a
	}
	gp = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[79])))
	gq = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(gq)+64))
	if cT == 0 {
		goto by
	}
	gr = m.G1
	gs = m.Env.Py_EnterRecursiveCall(m, gr+12646)
	a = m.M
	if gs != 0 {
		goto D
	}
	cU = m.T0[cT].(func(*base.Module, int32, int32, int32) int32)(m, j, cS, q)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cU != 0 {
		n = cU
		goto al
	}
	gt = m.Env.PyErr_Occurred(m)
	a = m.M
	if gt != 0 {
		goto D
	}
	gu = m.G1
	gv = m.G14
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	m.Env.PyErr_SetString(m, gw, gu+45831)
	a = m.M
D:
	c4 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < c4 {
		d = h
		e = j
		f = a1
		goto a
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = c5
	c6 = 386
	if c5 == 0 {
		z = h
		A = q
		B = j
		C = c6
		goto c
	}
	d = h
	e = j
	f = c6
	goto a
al:
	cW = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cW {
		goto am
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cX
	if cX != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
am:
	cY = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cY {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = cY + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	gx = m.G1
	gy = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	cZ = m.Env.PyObject_VectorcallMethod(m, gy, b+64, int32(-2147483646), int32(0))
	a = m.M
	c0 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c0 {
		goto E
	}
	a2 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a2
	if a2 != 0 {
		c2 = a2
		goto bA
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	c1 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c1 {
		goto E
	}
	c2 = c1
bA:
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = c3
	if c3 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
E:
	if cZ == 0 {
		d = h
		e = j
		f = a1
		goto a
	}
	Y = h
	Z = cZ
	aa = j
	goto O
by:
	cV = m.Env.PyObject_Call(m, j, cS, q)
	a = m.M
	if cV == 0 {
		goto D
	}
	n = cV
	goto al
a0:
	gC = m.Env.PyObject_GetAttr(m, r, c7)
	a = m.M
	s = gC
	goto a1
a2:
	c9 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < c9 {
		goto an
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = da
	if da != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
an:
	gD = *(*int32)(unsafe.Add(a, uint32(s)+4))
	gE = m.G21
	if gD == gE {
		goto bB
	}
	df = -2147483647
	U = s
	dg = b + 68
	y = 0
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = y
	dh = 0
	di = Fn8529(m, U, dg, df, dh)
	a = m.M
	if y == dh {
		goto F
	}
	dj = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dj {
		goto F
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dk
	if dk != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
F:
	dl = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dl {
		goto ao
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dm
	if dm != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ao:
	dn = m.G5
	if di != 0 {
		Y = h
		Z = di
		aa = dn
		goto O
	}
	d = h
	e = dn
	f = 371
	goto a
bB:
	a3 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	db = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < db {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = db + 1
bD:
	dc = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < dc {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = dc + 1
bE:
	dd = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dd {
		goto ap
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = de
	if de != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ap:
	df = 2
	U = a3
	dg = b + 64
	y = a4
	goto bC
}
func Fn9478(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ek, b, a9, el, ag, ba, aI, bb, aJ, bc, em, en, aK, bd, aL, be int32
	var ah, eo, ep, eq, er, es, bf, aM, aN, bg, et, bh, bi, aO, J, K int32
	var eu, ev, ew, ex, bj, bk, c, ai, bl, ey, aP, ez, W, bm, bn, eA int32
	var eB, eC, bo, h, eD, bp, eE, bq, eF, eG, o, aQ, aR, eH, br, eI int32
	var bs, eJ, eK, w, bt, eL, bu, eM, bv, eN, eO, aj, eP, eQ, aS, aT int32
	var bw, bx, by, bz, A, L, bA, bB, eR, X, bC, eS, bD, bE, bF, bG int32
	var bH, bI, aU, bJ, bK, aV, bL, bM, bN, bO, e, ak, bP, bQ, bR, bS int32
	var al, eT, eU, N, eV, bT, bU, eW, bV, eX, bW, eY, eZ, l, e0, bX int32
	var bY, B, e1, bZ, b0, e2, e3, b1, d, b2, e4, b3, b4, C, b5, b6 int32
	var b7, am, e5, b8, D, e6, an, ao, b9, ca, cb, cc, O, Y, cd, ce int32
	var cf, ap, cg, ch, ci, cj, ck, cl, cm, cn, co, aq, e7, aW, E, e8 int32
	var cp, aX, cq, aY, cr, e9, F, f, g, cs, fa, aZ, fb, Z, ct, cu int32
	var fc, fd, fe, a0, G, ff, cv, fg, cw, fh, fi, n, ar, cx, cy, fj int32
	var cz, fk, cA, fl, fm, H, fn, fo, as, a1, cB, cC, cD, cE, aa, P int32
	var cF, cG, I, cH, cI, cJ, cK, cL, cM, cN, fp, cO, fq, cP, fr, fs int32
	var cQ, cR, cS, ft, cT, fu, cU, fv, fw, x, fx, cV, fy, cW, fz, fA int32
	var cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, fB, c7, fC, c8, fD, fE int32
	var fF, c9, fG, fH, fI, fJ, Q, da, db, dc, dd, fK, fL, a2, a3, de int32
	var df, p, at, dg, dh, ab, au, di, dj, av, dk, dl, dm, R, S, T int32
	var U, fM, dn, fN, fO, fP, do, fQ, fR, fS, fT, i, dp, dq, dr, ds int32
	var fU, fV, fW, fX, fY, a4, dt, du, fZ, a5, dv, dw, dx, dy, dz, dA int32
	var dB, dC, dD, aw, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, ax int32
	var dP, dQ, dR, dS, ac, ay, dT, dU, j, k, a6, ad, q, r, s, t int32
	var u, v, az, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, V, y, aA int32
	var d5, d6, aB, d7, d8, d9, f0, a7, aC, a8, ea, z, aD, eb, ec, aE int32
	var ed, ee, ae, aF, f1, f2, f3, aG, ef, eg, aH, eh, ei, ej, af int32
	var f4 int64
	_, _ = eq, f3
	ek = m.G0
	b = ek - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	a9 = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = el
	f4 = *(*int64)(unsafe.Add(a, uint32(a9)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = f4
	if l3 == 0 {
		goto L
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ag < 0 {
		goto g
	}
	if ag == 0 {
		goto L
	}
	ba = l1 + l2<<2
	switch l2 {
	case 0:
		goto av
	case 1:
		goto M
	case 2:
		goto aw
	default:
	}
ax:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	ah = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ah + 68038
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ah + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ah + 24961
	eo = m.G10
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = m.Env.PyErr_Format(m, ep, ah+94797, b)
	a = m.M
h:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aH == 0 {
		goto m
	}
	eh = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eh {
		goto m
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = ei
	if ei != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
m:
	ej = m.G1
	Fn9351(m, ej+67963, 233, ej+3646)
	a = m.M
	af = 0
i:
	m.G0 = b + 96
	return af
g:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aG == 0 {
		goto h
	}
	ef = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < ef {
		goto h
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = eg
	if eg != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	goto h
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aF = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aF + 68038
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aF + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aF + 24961
	f1 = m.G10
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	f3 = m.Env.PyErr_Format(m, f2, aF+94797, b+32)
	a = m.M
	goto g
ay:
	ae = J + 2
	goto d
az:
	ae = J + 3
	goto d
j:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+60))
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ai
	bl = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[82])))
	aP = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[83])))
	ez = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, ey, aP, ez)
	a = m.M
	if W == ai {
		goto aA
	}
	bm = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bm {
		h = W
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bm + 1
	h = W
N:
	eD = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[84])))
	eE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(eE)+72))
	if bq == 0 {
		goto aB
	}
	eF = m.T0[bq].(func(*base.Module, int32, int32) int32)(m, c, bp)
	a = m.M
	o = eF
aC:
	aQ = 0
	if o != 0 {
		goto aD
	}
	aR = 0
	q = aR
	r = aQ
	s = h
	t = 235
	u = aR
	v = aR
e:
	az = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if az == 0 {
		goto n
	}
	dV = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dV {
		goto n
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dW
	if dW != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
n:
	if r == 0 {
		goto o
	}
	dX = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dX {
		goto o
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dY
	if dY != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
o:
	if s == 0 {
		goto p
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dZ {
		goto p
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = d0
	if d0 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
p:
	if u == 0 {
		goto q
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < d1 {
		goto q
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = d2
	if d2 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
q:
	if q == 0 {
		V = t
		y = v
		goto f
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < d3 {
		V = t
		y = v
		goto f
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = d4
	if d4 != 0 {
		V = t
		y = v
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	V = t
	y = v
f:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aA == 0 {
		goto r
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < d5 {
		goto r
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = d6
	if d6 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
r:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aB == 0 {
		goto s
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < d7 {
		goto s
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = d8
	if d8 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
s:
	d9 = m.G1
	Fn9351(m, d9+67963, V, d9+3646)
	a = m.M
	if y != 0 {
		goto aE
	}
	z = 0
k:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aD == 0 {
		goto t
	}
	eb = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eb {
		goto t
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = ec
	if ec != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
t:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aE == 0 {
		af = z
		goto i
	}
	ed = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < ed {
		af = z
		goto i
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = ee
	if ee != 0 {
		af = z
		goto i
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	af = z
	goto i
O:
	bf = (2 - l2) & 3
	if bf == 0 {
		aO = l2
		goto aF
	}
	aM = l2
	aN = b + 56 + l2<<2
	bg = bf
aG:
	et = *(*int32)(unsafe.Add(a, uint32(aN)))
	if et == 0 {
		ae = aM
		goto d
	}
	bh = aM + 1
	bi = bg + -1
	if bi != 0 {
		aM = bh
		aN = aN + 4
		bg = bi
		goto aG
	}
	aO = bh
aF:
	if uint32(l2+1) < 3 {
		goto j
	}
	J = aO
	K = b + 56 + aO<<2
aH:
	eu = *(*int32)(unsafe.Add(a, uint32(K)))
	if eu == 0 {
		ae = J
		goto d
	}
	ev = *(*int32)(unsafe.Add(a, uint32(K+4)))
	if ev != 0 {
		goto aI
	}
	ae = J + 1
	goto d
av:
	er = m.G1
	es = Fn9438(m, l3, ba, b+64, b+56, l2, ag, er+68038)
	a = m.M
	if es < 0 {
		goto g
	}
	goto O
L:
	if l2 != 2 {
		goto ax
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l1)))
	bd = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bd {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bd + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	be = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < be {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = be + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aL
	goto j
M:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	bc = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bc {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bc + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aJ
	em = m.G1
	en = Fn9438(m, l3, ba, b+64, b+56, l2, ag, em+68038)
	a = m.M
	if en < 0 {
		goto g
	}
	if 1 < uint32(l2) {
		goto j
	}
	goto O
aw:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bb {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bb + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aI
	goto M
aI:
	ew = *(*int32)(unsafe.Add(a, uint32(K+8)))
	if ew == 0 {
		goto ay
	}
	ex = *(*int32)(unsafe.Add(a, uint32(K+12)))
	if ex == 0 {
		goto az
	}
	bj = J + 4
	if bj != 2 {
		J = bj
		K = K + 16
		goto aH
	}
	goto j
P:
	if 1073741823 < a7 {
		z = aC
		goto k
	}
	ea = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = ea
	if ea != 0 {
		z = aC
		goto k
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
	z = aC
	goto k
Q:
	ad = 0
	q = ad
	r = ad
	s = ad
	t = 234
	u = ad
	v = ad
	goto e
aA:
	bn = m.Env.PyErr_Occurred(m)
	a = m.M
	if bn == 0 {
		goto aN
	}
	eA = m.G15
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = m.Env.PyErr_GivenExceptionMatches(m, bn, eB)
	a = m.M
	if eC == 0 {
		goto Q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aN:
	bo = Fn9354(m, aP)
	a = m.M
	if bo == 0 {
		goto Q
	}
	h = bo
	goto N
aB:
	eG = m.Env.PyObject_GetAttr(m, c, bp)
	a = m.M
	o = eG
	goto aC
aD:
	eH = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[85])))
	eI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(eI)+72))
	if bs == 0 {
		goto aO
	}
	eJ = m.T0[bs].(func(*base.Module, int32, int32) int32)(m, c, br)
	a = m.M
	w = eJ
aP:
	if w != 0 {
		goto aQ
	}
	bt = 0
	q = bt
	r = aQ
	s = h
	t = 236
	u = o
	v = bt
	goto e
aO:
	eK = m.Env.PyObject_GetAttr(m, c, br)
	a = m.M
	w = eK
	goto aP
aQ:
	eL = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[86])))
	eM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(eM)+72))
	if bv == 0 {
		goto aR
	}
	eN = m.T0[bv].(func(*base.Module, int32, int32) int32)(m, c, bu)
	a = m.M
	aj = eN
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aj
	if aj != 0 {
		goto aT
	}
	q = w
	r = aQ
	s = h
	t = 237
	u = o
	v = 0
	goto e
aR:
	eO = m.Env.PyObject_GetAttr(m, c, bu)
	a = m.M
	aj = eO
	goto aS
aT:
	eP = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eQ = m.G21
	if eP == eQ {
		goto aU
	}
	A = 0
	L = h
	bA = b + 64 | 4
	bB = -2147483648
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = A
	eR = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = X
	if X == 0 {
		bP = w
		bQ = A
		bR = L
		bS = o
		goto aW
	}
	bC = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bC {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bC + 1
aX:
	eS = m.Env.PyObject_Vectorcall(m, L, bA, bB, X)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = eS
	if A == 0 {
		goto u
	}
	bD = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bD {
		goto u
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bE
	if bE != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
u:
	bF = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bF {
		goto R
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bG
	if bG != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
R:
	bH = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bH {
		goto S
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bI
	if bI != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
S:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bJ = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bJ {
		goto T
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = bK
	if bK != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	aV = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bL = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bL {
		goto U
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = bM
	if bM != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	bN = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bN {
		goto V
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bO
	if bO != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
V:
	e = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if e != 0 {
		goto aY
	}
	ak = 0
	bP = ak
	bQ = ak
	bR = ak
	bS = ak
aW:
	q = bP
	r = bQ
	s = bR
	t = 234
	u = bS
	v = 0
	goto e
aU:
	aS = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < bw {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = bw + 1
aZ:
	bx = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < bx {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = bx + 1
a0:
	by = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < by {
		goto W
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bz
	if bz != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
W:
	A = aT
	L = aS
	bA = b + 64
	bB = 1
	goto aV
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = al
	eT = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[88])))
	N = Fn9344(m, eU, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = N
	if N == 0 {
		V = 239
		y = e
		goto f
	}
	eV = m.Env.PyObject_SetItem(m, bk, N, e)
	a = m.M
	if 0 <= eV {
		goto a1
	}
	j = al
	k = 239
a:
	a6 = 0
	q = j
	r = a6
	s = a6
	t = k
	u = a6
	v = e
	goto e
a1:
	bT = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bT {
		goto X
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bU
	if bU != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
X:
	eW = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[89])))
	eX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(eX)+72))
	if bW == 0 {
		goto a2
	}
	eY = m.T0[bW].(func(*base.Module, int32, int32) int32)(m, c, bV)
	a = m.M
	l = eY
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l
	if l != 0 {
		goto a4
	}
	V = 240
	y = e
	goto f
a2:
	eZ = m.Env.PyObject_GetAttr(m, c, bV)
	a = m.M
	l = eZ
	goto a3
a4:
	e0 = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[90])))
	B = m.Env.X_PyType_Lookup(m, bX, bY)
	a = m.M
	if B == 0 {
		goto a5
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(e1)+136))
	if bZ != 0 {
		goto a6
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < b0 {
		d = B
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = b0 + 1
	d = B
Y:
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b2
	e4 = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[91])))
	C = m.Env.X_PyType_Lookup(m, b3, b4)
	a = m.M
	if C == b2 {
		goto a7
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+136))
	if b6 != 0 {
		goto a8
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < b7 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = b7 + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	b8 = b5
	D = C
ba:
	e6 = m.G21
	if b8 == e6 {
		goto bb
	}
	O = 0
	Y = D
	cd = b + 68
	ce = -2147483648
bc:
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cf
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = O
	ap = Fn9344(m, Y, cd, ce)
	a = m.M
	if O == cf {
		goto v
	}
	cg = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cg {
		goto v
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ch
	if ch != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	ci = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ci {
		goto Z
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cj
	if cj != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
Z:
	ck = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ck
	if ap == ck {
		goto w
	}
	cl = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cl {
		goto aa
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cm
	if cm != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aa:
	cn = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cn {
		goto ab
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = co
	if co != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	aq = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	e7 = *(*int32)(unsafe.Add(a, uint32(aq)+92))
	aW = e7
bd:
	E = *(*int32)(unsafe.Add(a, uint32(aW)))
	if E == 0 {
		goto be
	}
	e8 = m.G5
	if E != e8 {
		goto bf
	}
be:
	cp = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	if cp != 0 {
		aW = cp
		goto bd
	}
	aX = 0
	F = aX
	f = aX
	g = aX
bg:
	cs = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[82])))
	aZ = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[92])))
	fb = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, fa, aZ, fb)
	a = m.M
	if Z == 0 {
		goto bh
	}
	ct = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ct {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = ct + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Z
	G = Z
bj:
	ff = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[93])))
	fg = *(*int32)(unsafe.Add(a, uint32(G)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(fg)+72))
	if cw == 0 {
		goto bk
	}
	fh = m.T0[cw].(func(*base.Module, int32, int32) int32)(m, G, cv)
	a = m.M
	n = fh
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = n
	ar = 243
	if n == 0 {
		p = ar
		goto b
	}
	cx = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cx {
		goto ac
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cy
	if cy != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ac:
	fj = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[94])))
	fk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(fk)+72))
	if cA == 0 {
		goto bm
	}
	fl = m.T0[cA].(func(*base.Module, int32, int32) int32)(m, c, cz)
	a = m.M
	H = fl
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = H
	if H == 0 {
		p = ar
		goto b
	}
	fn = *(*int32)(unsafe.Add(a, uint32(n)+4))
	fo = m.G21
	if fn == fo {
		goto bo
	}
	aa = n
	P = 0
	cF = b + 68
	cG = -2147483646
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = P
	I = Fn9344(m, aa, cF, cG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = I
	if P == 0 {
		goto x
	}
	cH = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cH {
		goto x
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cI
	if cI != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
x:
	cJ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cJ {
		goto ad
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cK
	if cK != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	cL = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cL {
		goto ae
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cM
	if cM != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
ae:
	cN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cN
	if I == cN {
		p = ar
		goto b
	}
	fp = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[94])))
	fq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(fq)+76))
	if cP == 0 {
		goto bq
	}
	fr = m.T0[cP].(func(*base.Module, int32, int32, int32) int32)(m, e, cO, I)
	a = m.M
	cQ = fr
br:
	if cQ < 0 {
		p = ar
		goto b
	}
	cR = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cR {
		goto af
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cS
	if cS != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
af:
	ft = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[95])))
	fu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(fu)+72))
	if cU == 0 {
		goto bs
	}
	fv = m.T0[cU].(func(*base.Module, int32, int32) int32)(m, c, cT)
	a = m.M
	x = fv
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = x
	if x != 0 {
		goto bu
	}
	ab = 244
l:
	au = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if au == 0 {
		goto y
	}
	di = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < di {
		goto y
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dj
	if dj != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
y:
	av = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if av == 0 {
		goto z
	}
	dk = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dk {
		goto z
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dl
	if dl != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
z:
	dm = m.G1
	Fn9351(m, dm+67963, ab, dm+3646)
	a = m.M
	Fn9457(m, aq, b+92, b+84, b+88)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	S = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = S
	T = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = T
	U = m.Env.PyTuple_FromArray(m, b+64, int32(3))
	a = m.M
	if U == 0 {
		goto A
	}
	fM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dn = *(*int32)(unsafe.Add(a, uint32(fM)+64))
	if dn != 0 {
		goto bv
	}
	fN = m.Env.PyObject_Call(m, d, U, int32(0))
	a = m.M
	i = fN
ag:
	dp = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dp {
		goto ah
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dq
	if dq != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ah:
	dr = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dr {
		goto ai
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ds
	if ds != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ai:
	if i == 0 {
		goto A
	}
	fU = m.G12
	if i == fU {
		goto aj
	}
	fV = m.G11
	if i == fV {
		goto aj
	}
	fW = m.G5
	if i != fW {
		goto bw
	}
aj:
	fX = m.G12
	a4 = base.B2i32(i == fX)
bx:
	dt = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dt {
		goto ak
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = du
	if du != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ak:
	if a4 < 0 {
		goto A
	}
	if a4 != 0 {
		goto by
	}
	fZ = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn9376(m, fZ, R, S, T)
	a = m.M
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a5
A:
	dO = *(*int32)(unsafe.Add(a, uint32(aq)+92))
	ax = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = F
	if ax == 0 {
		goto B
	}
	dP = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dP {
		goto B
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dQ
	if dQ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
B:
	if g == 0 {
		goto C
	}
	dR = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dR {
		goto C
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dS
	if dS != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
C:
	ac = 0
	ay = 240
	if f == ac {
		j = ac
		k = ay
		goto a
	}
	dT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dT {
		j = ac
		k = ay
		goto a
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dU
	if dU != 0 {
		j = ac
		k = ay
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	j = ac
	k = ay
	goto a
a6:
	b1 = m.T0[bZ].(func(*base.Module, int32, int32, int32) int32)(m, B, l, bX)
	a = m.M
	if b1 != 0 {
		d = b1
		goto Y
	}
	j = al
	k = 240
	goto a
a5:
	e2 = m.G4
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	m.Env.PyErr_SetObject(m, e3, bY)
	a = m.M
	j = al
	k = 240
	goto a
c:
	dM = *(*int32)(unsafe.Add(a, uint32(e)))
	if dM <= 1073741823 {
		goto bz
	}
	z = e
	goto k
al:
	m.Env.X_Py_Dealloc(m, dL)
	a = m.M
	goto c
b:
	at = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if at == 0 {
		ab = p
		goto l
	}
	dg = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dg {
		ab = p
		goto l
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dh
	if dh != 0 {
		ab = p
		goto l
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	ab = p
	goto l
am:
	p = 243
	goto b
w:
	a2 = 0
	a3 = 240
	de = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < de {
		j = a2
		k = a3
		goto a
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = df
	if df != 0 {
		j = a2
		k = a3
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	j = a2
	k = a3
	goto a
a7:
	fK = m.G4
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	m.Env.PyErr_SetObject(m, fL, b4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	goto w
a8:
	am = m.T0[b6].(func(*base.Module, int32, int32, int32) int32)(m, C, l, b3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = am
	if am == 0 {
		goto w
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(am)+4))
	b8 = e5
	D = am
	goto ba
bb:
	an = *(*int32)(unsafe.Add(a, uint32(D)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(D)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < b9 {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = b9 + 1
bA:
	ca = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ca {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = ca + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ao
	cb = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cb {
		goto an
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cc
	if cc != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
an:
	O = an
	Y = ao
	cd = b + 64
	ce = 1
	goto bc
bf:
	cq = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cq {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = cq + 1
bC:
	aY = *(*int32)(unsafe.Add(a, uint32(E)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < cr {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = cr + 1
bD:
	e9 = m.Env.PyException_GetTraceback(m, E)
	a = m.M
	F = E
	f = e9
	g = aY
	goto bg
bh:
	cu = m.Env.PyErr_Occurred(m)
	a = m.M
	if cu == 0 {
		goto ao
	}
	fc = m.G15
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	fe = m.Env.PyErr_GivenExceptionMatches(m, cu, fd)
	a = m.M
	if fe != 0 {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	goto am
ao:
	a0 = Fn9354(m, aZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a0
	if a0 == 0 {
		goto am
	}
	G = a0
	goto bj
bE:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ao
bk:
	fi = m.Env.PyObject_GetAttr(m, G, cv)
	a = m.M
	n = fi
	goto bl
bm:
	fm = m.Env.PyObject_GetAttr(m, c, cz)
	a = m.M
	H = fm
	goto bn
bo:
	as = *(*int32)(unsafe.Add(a, uint32(n)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cB = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < cB {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = cB + 1
bF:
	cC = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cC {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = cC + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = as
	cD = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cD {
		goto ap
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cE
	if cE != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ap:
	aa = as
	P = a1
	cF = b + 64
	cG = 3
	goto bp
bq:
	fs = m.Env.PyObject_SetAttr(m, e, cO, I)
	a = m.M
	cQ = fs
	goto br
bs:
	fw = m.Env.PyObject_GetAttr(m, c, cT)
	a = m.M
	x = fw
	goto bt
bu:
	fx = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[95])))
	fy = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(fy)+76))
	if cW == 0 {
		goto bH
	}
	fz = m.T0[cW].(func(*base.Module, int32, int32, int32) int32)(m, e, cV, x)
	a = m.M
	cX = fz
bI:
	if 0 <= cX {
		goto bJ
	}
	p = 244
	goto b
bH:
	fA = m.Env.PyObject_SetAttr(m, e, cV, x)
	a = m.M
	cX = fA
	goto bI
bJ:
	cY = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cY {
		goto aq
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cZ
	if cZ != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aq:
	c0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c0
	if g == c0 {
		goto D
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < c1 {
		goto D
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = c2
	if c2 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
D:
	if F == 0 {
		goto E
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < c3 {
		goto E
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = c4
	if c4 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
E:
	if f == 0 {
		goto F
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < c5 {
		goto F
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = c6
	if c6 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
F:
	fB = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[96])))
	fC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(fC)+64))
	if c8 != 0 {
		goto bK
	}
	fD = m.Env.PyObject_Call(m, d, c7, int32(0))
	a = m.M
	Q = fD
ar:
	da = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < da {
		goto as
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = db
	if db != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
as:
	if Q != 0 {
		goto bL
	}
	j = 0
	k = 240
	goto a
bK:
	fE = m.G1
	fF = m.Env.Py_EnterRecursiveCall(m, fE+12646)
	a = m.M
	if fF != 0 {
		goto at
	}
	c9 = m.T0[c8].(func(*base.Module, int32, int32, int32) int32)(m, d, c7, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if c9 != 0 {
		Q = c9
		goto ar
	}
	fG = m.Env.PyErr_Occurred(m)
	a = m.M
	if fG != 0 {
		goto at
	}
	fH = m.G1
	fI = m.G14
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	m.Env.PyErr_SetString(m, fJ, fH+45831)
	a = m.M
at:
	Q = 0
	goto ar
bL:
	dc = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dc {
		goto c
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dd
	if dd != 0 {
		goto c
	}
	dL = Q
	goto al
bv:
	fO = m.G1
	fP = m.Env.Py_EnterRecursiveCall(m, fO+12646)
	a = m.M
	if fP != 0 {
		goto au
	}
	do = m.T0[dn].(func(*base.Module, int32, int32, int32) int32)(m, d, U, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if do != 0 {
		i = do
		goto ag
	}
	fQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if fQ != 0 {
		goto au
	}
	fR = m.G1
	fS = m.G14
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	m.Env.PyErr_SetString(m, fT, fR+45831)
	a = m.M
au:
	i = 0
	goto ag
bw:
	fY = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	a4 = fY
	goto bx
by:
	if R == 0 {
		goto G
	}
	dv = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dv {
		goto G
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dw
	if dw != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
G:
	dx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dx
	if S == dx {
		goto H
	}
	dy = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dy {
		goto H
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dz
	if dz != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
H:
	dA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dA
	if T == dA {
		goto I
	}
	dB = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dB {
		goto I
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dC
	if dC != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
I:
	dD = *(*int32)(unsafe.Add(a, uint32(aq)+92))
	aw = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = F
	dE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dE
	if aw == dE {
		goto J
	}
	dF = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dF {
		goto J
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dG
	if dG != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
J:
	if g == 0 {
		goto K
	}
	dH = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dH {
		goto K
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dI
	if dI != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
K:
	if f == 0 {
		goto c
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dJ {
		goto c
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dK
	if dK != 0 {
		goto c
	}
	dL = f
	goto al
bz:
	dN = dM + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = dN
	a7 = dN
	aC = e
	a8 = e
	goto P
aE:
	f0 = *(*int32)(unsafe.Add(a, uint32(y)))
	a7 = f0
	aC = 0
	a8 = y
	goto P
}
func Fn9697(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var eQ, b, d, eR, eS, bM, eT, eU, eV, eW, a2, bN, eX, eY, bO, eZ int32
	var a3, bP, e0, e1, p, bQ, e2, a4, e3, as, bR, bS, e4, e5, e6, bT int32
	var q, e7, e8, a5, a6, bU, bV, bW, bX, R, bY, af, bZ, e9, fa, fb int32
	var fc, S, b0, k, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, fd, fe int32
	var cb, cc, cd, ce, cf, aK, ff, cg, fg, a7, aL, aM, aN, ch, ci, cj int32
	var fh, fi, r, B, ag, at, aO, C, ah, fj, fk, ck, fl, a8, cl, a9 int32
	var cm, ba, cn, bb, co, cp, fm, fn, fo, ai, aj, cq, cr, cs, ct, cu int32
	var cv, cw, cx, h, l, cy, cz, aP, cA, cB, cC, aQ, cD, cE, cF, fp int32
	var fq, ak, bc, cG, cH, cI, fr, fs, ft, fu, fv, fw, fx, fy, cJ, cK int32
	var fz, al, f, cL, cM, c, au, fA, e, cN, fB, fC, bd, fD, cO, s int32
	var fE, fF, fG, fH, fI, aR, cP, cQ, fJ, cR, fK, av, be, cS, bf, cT int32
	var cU, cV, cW, aw, cX, bg, bh, bi, fL, fM, bj, cY, fN, bk, fO, cZ int32
	var t, fP, fQ, fR, fS, fT, aS, c0, c1, fU, fV, fW, c2, fX, fY, c3 int32
	var fZ, f0, f1, f2, f3, c4, f4, f5, f6, f7, u, f8, f9, ga, gb, gc int32
	var aT, c5, c6, bl, bm, D, c7, gd, ge, ax, c8, aU, T, gf, c9, gg int32
	var bn, gh, ay, da, db, gi, gj, gk, dc, v, gl, dd, gm, de, gn, gp int32
	var w, df, dg, dh, gq, gr, bo, bp, di, dj, dk, dl, dm, az, am, dn int32
	var gs, gt, aV, do, dp, dq, dr, ds, dt, gu, du, gv, dv, dw, dx, gw int32
	var dy, gx, i, gy, U, gz, dz, gA, gB, gC, aA, bq, dA, br, dB, dC int32
	var dD, dE, aB, dF, bs, bt, bu, gD, gE, bv, dG, gF, gG, bw, dH, gH int32
	var gI, aC, dI, aW, dJ, dK, aX, aY, gJ, dL, g, j, gK, gL, dM, gM int32
	var dN, dO, dP, gN, dQ, dR, gO, gP, dS, gQ, dT, dU, gR, gS, dV, dW int32
	var gT, dX, gU, dY, gV, dZ, gW, gX, gY, gZ, g0, g1, g2, g3, g4, g5 int32
	var g6, n, d0, d1, bx, d2, d3, aZ, g7, g8, d4, d5, g9, by, ha, aD int32
	var d6, d7, hb, hc, hd, d8, x, he, d9, hf, ea, hg, hh, y, eb, ec int32
	var ed, hi, hj, bz, bA, ee, ef, eg, eh, ei, an, aE, ej, hk, hl, a0 int32
	var ek, el, em, en, eo, ep, hm, eq, hn, er, es, et, ho, eu, hp, bB int32
	var ev, hq, ew, a1, ex, ey, hr, ez, bC, bD, eA, E, F, G, eB, eC int32
	var bE, bF, bG, bH, aF, aG, aH, aI, aJ, bI, H, I, J, K, L, N int32
	var O, P, Q, eD, eE, V, W, X, Y, Z, aa, ab, ac, eF, eG, eH int32
	var eI, eJ, eK, eL, eM, ad, ao, ae, ap, bJ, hs, eN, o, z, A, bK int32
	var bL int32
	var ht, hu, eO, eP int64
	var hv, hw, hx, aq, ar float64
	_ = g4
	eQ = m.G0
	b = eQ - 32
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	eR = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch eR {
	case 0:
		goto aw
	case 1:
		goto ax
	default:
		bK = b
		bL = 0
	}
K:
	m.G0 = bK + 32
	return bL
c:
	*(*int32)(unsafe.Add(a, uint32(o)+56)) = -1
	Fn9593(m, o)
	a = m.M
	bK = z
	bL = A
	goto K
h:
	bJ = 0
	hs = *(*int32)(unsafe.Add(a, uint32(ao)+88))
	if hs == bJ {
		o = ad
		z = ae
		A = bJ
		goto c
	}
	eN = m.G1
	Fn9693(m)
	a = m.M
	Fn9582(m, eN+15592, ap, eN+3834)
	a = m.M
	o = ad
	z = ae
	A = bJ
	goto c
l:
	if X == 0 {
		goto u
	}
	eF = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < eF {
		goto u
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = eG
	if eG != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
u:
	if aa == 0 {
		goto v
	}
	eH = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < eH {
		goto v
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = eI
	if eI != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
v:
	if ac == 0 {
		goto w
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < eJ {
		goto w
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = eK
	if eK != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
w:
	if Z == 0 {
		ad = V
		ao = W
		ae = Y
		ap = ab
		goto h
	}
	eL = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < eL {
		ad = V
		ao = W
		ae = Y
		ap = ab
		goto h
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = eM
	if eM != 0 {
		ad = V
		ao = W
		ae = Y
		ap = ab
		goto h
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	ad = V
	ao = W
	ae = Y
	ap = ab
	goto h
i:
	eD = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < eD {
		V = H
		W = I
		X = J
		Y = K
		Z = L
		aa = N
		ab = O
		ac = P
		goto l
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = eE
	if eE != 0 {
		V = H
		W = I
		X = J
		Y = K
		Z = L
		aa = N
		ab = O
		ac = P
		goto l
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	V = H
	W = I
	X = J
	Y = K
	Z = L
	aa = N
	ab = O
	ac = P
	goto l
m:
	bI = 0
	if aJ == bI {
		V = l0
		W = l1
		X = aF
		Y = b
		Z = bI
		aa = aG
		ab = aH
		ac = aI
		goto l
	}
	H = l0
	I = l1
	J = aF
	K = b
	L = bI
	N = aG
	O = aH
	P = aI
	Q = aJ
	goto i
x:
	aF = 0
	aG = bE
	aH = bF
	aI = bG
	aJ = bH
	goto m
L:
	eC = 0
	bE = eC
	bF = 92
	bG = eC
	bH = p
	goto x
M:
	aP = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cx
	if aP == 0 {
		goto y
	}
	cA = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < cA {
		goto y
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = cB
	if cB != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
y:
	cC = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cC {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = cC + 1
ay:
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = h
	if aQ == 0 {
		goto z
	}
	cD = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < cD {
		goto z
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = cE
	if cE != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
z:
	cF = *(*int32)(unsafe.Add(a, uint32(h)+4))
	fp = m.G34
	fq = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[97])))
	if cF != fp {
		goto az
	}
	bc = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if bc&1 == 0 {
		goto aA
	}
	cG = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cG {
		f = ak
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = cG + 1
	f = ak
N:
	cL = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cL {
		goto O
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cM
	if cM != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
O:
	c = *(*int32)(unsafe.Add(a, uint32(d)+16))
	au = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fA = m.G33
	e = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if au != fA {
		goto aB
	}
	cN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fB = m.G33
	if cN != fB {
		goto aC
	}
	hw = *(*float64)(unsafe.Add(a, uint32(c)+8))
	hx = *(*float64)(unsafe.Add(a, uint32(e)+8))
	if base.F64_ge(hw, hx) == 0 {
		i = c
		goto b
	}
a:
	c9 = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[98])))
	bn = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[99])))
	gh = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	ay = m.Env.X_PyDict_GetItem_KnownHash(m, gg, bn, gh)
	a = m.M
	if ay == 0 {
		goto aD
	}
	da = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < da {
		v = ay
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = da + 1
	v = ay
P:
	gl = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[100])))
	gm = *(*int32)(unsafe.Add(a, uint32(v)+4))
	de = *(*int32)(unsafe.Add(a, uint32(gm)+72))
	if de == 0 {
		goto aE
	}
	gn = m.T0[de].(func(*base.Module, int32, int32) int32)(m, v, dd)
	a = m.M
	w = gn
aF:
	df = 94
	if w == 0 {
		bC = v
		bD = df
		goto A
	}
	dg = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dg {
		goto Q
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dh
	if dh != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
Q:
	gq = *(*int32)(unsafe.Add(a, uint32(w)+4))
	gr = m.G21
	if gq == gr {
		goto aG
	}
	dm = b + 20
	az = w
	am = 0
	dn = -2147483647
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = am
	gs = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gt
	aV = Fn9572(m, az, dm, dn)
	a = m.M
	if am == 0 {
		goto B
	}
	do = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < do {
		goto B
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dp
	if dp != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
B:
	dq = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dq {
		goto R
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dr
	if dr != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
R:
	if aV == 0 {
		ez = df
		goto S
	}
	ds = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < ds {
		goto T
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = dt
	if dt != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
T:
	gu = m.G5
	du = *(*int32)(unsafe.Add(a, uint32(gu)))
	if 1073741823 < du {
		goto aI
	}
	gv = m.G5
	*(*int32)(unsafe.Add(a, uint32(gv))) = du + 1
aI:
	dv = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dv {
		goto U
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dw
	if dw != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
U:
	dx = *(*int32)(unsafe.Add(a, uint32(l)))
	gw = m.G5
	if 1073741823 < dx {
		o = l0
		z = b
		A = gw
		goto c
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dy
	gx = m.G5
	if dy != 0 {
		o = l0
		z = b
		A = gx
		goto c
	}
aJ:
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	hr = m.G5
	o = l0
	z = b
	A = hr
	goto c
n:
	cq = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cq {
		goto V
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cr
	if cr != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
V:
	cs = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cs {
		goto W
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ct
	if ct != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
W:
	cu = m.G5
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < cv {
		o = l0
		z = b
		A = cu
		goto c
	}
	cw = m.G5
	*(*int32)(unsafe.Add(a, uint32(cw))) = cv + 1
	o = l0
	z = b
	A = cw
	goto c
aK:
	co = m.T0[ag].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if co == 0 {
		goto aL
	}
	cx = co
	h = B
	l = r
	cy = ag
	cz = at
	goto M
X:
	fj = *(*int32)(unsafe.Add(a, uint32(C)+4))
	fk = m.G30
	ck = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if fj != fk {
		goto aM
	}
	if ah < ck {
		goto aN
	}
	ai = C
	aj = aO
	goto n
o:
	if ag != 0 {
		goto aK
	}
	aO = B
	C = r
	ah = at
	goto X
ax:
	ci = *(*int32)(unsafe.Add(a, uint32(d)+44))
	cj = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = 0
	if l2 == 0 {
		goto aO
	}
	fh = *(*int32)(unsafe.Add(a, uint32(d)+52))
	fi = *(*int32)(unsafe.Add(a, uint32(d)+48))
	r = ci
	B = cj
	ag = fh
	at = fi
	goto o
aw:
	eS = m.G5
	if l2 == eS {
		goto aP
	}
	bM = 79
	if l2 == 0 {
		ad = l0
		ao = l1
		ae = b
		ap = bM
		goto h
	}
	eT = m.G1
	eU = m.G10
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	m.Env.PyErr_SetString(m, eV, eT+32934)
	a = m.M
	ad = l0
	ao = l1
	ae = b
	ap = bM
	goto h
aP:
	eW = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[102])))
	bN = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < bN {
		bO = a2
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = bN + 1
	eX = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[102])))
	bO = eY
aQ:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bO
	eZ = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[102])))
	bP = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < bP {
		p = a3
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = bP + 1
	e0 = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[102])))
	p = e1
aR:
	bQ = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[98])))
	a4 = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[103])))
	e3 = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	as = m.Env.X_PyDict_GetItem_KnownHash(m, e2, a4, e3)
	a = m.M
	if as == 0 {
		goto aS
	}
	bR = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bR {
		q = as
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bR + 1
	q = as
Y:
	e7 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	e8 = m.G21
	if e7 == e8 {
		goto aT
	}
	R = 0
	bY = -2147483646
	af = q
	bZ = b + 16 | 4
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = R
	e9 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	fa = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = fa
	fb = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fb
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e9
	fc = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[104])))
	if S == 0 {
		b8 = R
		b9 = af
		goto aV
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b0 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = b0 + 1
aW:
	k = m.Env.PyObject_Vectorcall(m, af, bZ, bY, S)
	a = m.M
	if R == 0 {
		goto C
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < b1 {
		goto C
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = b2
	if b2 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
C:
	b3 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b3 {
		goto Z
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = b4
	if b4 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
Z:
	b5 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < b5 {
		goto aa
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = b6
	if b6 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aa:
	if k != 0 {
		goto aX
	}
	b7 = 0
	b8 = b7
	b9 = b7
aV:
	aF = 0
	aG = b8
	aH = 92
	aI = b9
	aJ = p
	goto m
aS:
	bS = m.Env.PyErr_Occurred(m)
	a = m.M
	if bS == 0 {
		goto aY
	}
	e4 = m.G15
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	e6 = m.Env.PyErr_GivenExceptionMatches(m, bS, e5)
	a = m.M
	if e6 == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aY:
	bT = Fn9585(m, a4)
	a = m.M
	if bT == 0 {
		goto L
	}
	q = bT
	goto Y
aT:
	a5 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < bU {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = bU + 1
aZ:
	bV = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < bV {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = bV + 1
a0:
	bW = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bW {
		goto ab
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bX
	if bX != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ab:
	R = a6
	bY = 3
	af = a5
	bZ = b + 16
	goto aU
aX:
	ca = *(*int32)(unsafe.Add(a, uint32(k)+4))
	fd = m.G30
	if ca == fd {
		goto a1
	}
	fe = m.G31
	if ca != fe {
		goto a2
	}
a1:
	cb = *(*int32)(unsafe.Add(a, uint32(k)))
	if cb <= 1073741823 {
		goto a3
	}
	aO = p
	C = k
	ah = 0
	goto X
ac:
	if 1073741823 < a7 {
		r = aL
		B = p
		ag = aM
		at = aN
		goto o
	}
	ch = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ch
	if ch != 0 {
		r = aL
		B = p
		ag = aM
		at = aN
		goto o
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	r = aL
	B = p
	ag = aM
	at = aN
	goto o
a2:
	ce = 0
	cf = 92
	aK = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if aK != 0 {
		goto a4
	}
	aF = k
	aG = ce
	aH = cf
	aI = 0
	aJ = p
	goto m
a3:
	cc = cb + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = cc
	cd = 0
	a7 = cc
	aL = k
	aM = cd
	aN = cd
	goto ac
a4:
	ff = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(ff)+112))
	if cg == 0 {
		aF = k
		aG = ce
		aH = cf
		aI = aK
		aJ = p
		goto m
	}
	fg = *(*int32)(unsafe.Add(a, uint32(k)))
	a7 = fg
	aL = aK
	aM = cg
	aN = -1
	goto ac
aO:
	bE = 0
	bF = 101
	bG = ci
	bH = cj
	goto x
D:
	cx = bb
	h = aO
	l = C
	cy = 0
	cz = ah + 1
	goto M
ad:
	*(*int32)(unsafe.Add(a, uint32(ba))) = cn + 1
	bb = ba
	goto D
aM:
	if ah < ck {
		goto a5
	}
	ai = C
	aj = aO
	goto n
aN:
	fl = *(*int32)(unsafe.Add(a, uint32(C)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(fl+ah<<2)))
	cl = *(*int32)(unsafe.Add(a, uint32(a8)))
	if cl < 1073741824 {
		ba = a8
		cn = cl
		goto ad
	}
	bb = a8
	goto D
a5:
	a9 = *(*int32)(unsafe.Add(a, uint32(C+ah<<2+16)))
	cm = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < cm {
		bb = a9
		goto D
	}
	ba = a9
	cn = cm
	goto ad
aL:
	cp = m.Env.PyErr_Occurred(m)
	a = m.M
	if cp == 0 {
		ai = r
		aj = B
		goto n
	}
	fm = m.G25
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	fo = Fn9604(m, cp, fn)
	a = m.M
	if fo == 0 {
		bE = 0
		bF = 92
		bG = r
		bH = B
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	ai = r
	aj = B
	goto n
e:
	eB = 0
	H = l0
	I = l1
	J = E
	K = b
	L = eB
	N = eB
	O = F
	P = l
	Q = G
	goto i
k:
	if al != 0 {
		f = al
		goto N
	}
	E = 0
	F = 92
	G = h
	goto e
a6:
	cJ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if cH != 0 {
		goto a7
	}
	cK = cJ
a8:
	fz = m.Env.PyLong_FromLong(m, cK+1)
	a = m.M
	al = fz
	goto k
az:
	fw = m.G33
	if cF != fw {
		goto a9
	}
	hv = *(*float64)(unsafe.Add(a, uint32(h)+8))
	fx = m.Env.PyFloat_FromDouble(m, base.F64_add(hv, float64(1)))
	a = m.M
	al = fx
	goto k
aA:
	cH = bc & 2
	cI = int32(uint32(bc) >> 3)
	if cI == 1 {
		goto a6
	}
	if cI != 2 {
		goto ba
	}
	ht = int64(*(*uint32)(unsafe.Add(a, uint32(h)+16)))
	hu = int64(*(*uint32)(unsafe.Add(a, uint32(h)+12)))
	eO = ht<<30 | hu
	if cH != 0 {
		goto bb
	}
	eP = eO
bc:
	fr = m.Env.PyLong_FromLongLong(m, eP+1)
	a = m.M
	al = fr
	goto k
ba:
	fs = m.G34
	ft = *(*int32)(unsafe.Add(a, uint32(fs)+48))
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	fv = m.T0[fu].(func(*base.Module, int32, int32) int32)(m, h, ak)
	a = m.M
	al = fv
	goto k
bb:
	eP = 0 - eO
	goto bc
a9:
	fy = m.Env.PyNumber_Add(m, h, ak)
	a = m.M
	al = fy
	goto k
a7:
	cK = 0 - cJ
	goto a8
p:
	E = 0
	F = 93
	G = f
	goto e
A:
	eA = 0
	H = l0
	I = l1
	J = eA
	K = b
	L = eA
	N = bC
	O = bD
	P = l
	Q = f
	goto i
S:
	E = 0
	F = ez
	G = f
	goto e
b:
	gy = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[102])))
	gz = m.G5
	if U == gz {
		goto ae
	}
	if i == U {
		goto q
	}
	dz = *(*int32)(unsafe.Add(a, uint32(i)+4))
	gA = m.G33
	if dz != gA {
		goto bd
	}
	gB = Fn9702(m, i, U)
	a = m.M
	bw = gB
be:
	dH = 0
	if dH <= bw {
		dJ = bw
		goto af
	}
	E = dH
	F = 97
	G = f
	goto e
f:
	if T != 0 {
		goto a
	}
	gf = *(*int32)(unsafe.Add(a, uint32(d)+16))
	i = gf
	goto b
r:
	T = int32(uint32(aU^-1) >> 31)
	goto f
E:
	if ax == 0 {
		goto a
	}
	if av&2 != 0 {
		goto bf
	}
	c8 = ax
bg:
	aU = c8
	goto r
bh:
	gd = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ge = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ax = gd - ge
	goto E
g:
	c7 = 0
	if c7 <= D {
		T = D
		goto f
	}
	E = c7
	F = 93
	G = f
	goto e
F:
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
	D = bm
	goto g
j:
	u = m.Env.PyObject_RichCompare(m, c, e, int32(5))
	a = m.M
	if u == 0 {
		goto p
	}
	f8 = m.G12
	if u == f8 {
		goto ag
	}
	f9 = m.G11
	if u == f9 {
		goto ag
	}
	ga = m.G5
	if u != ga {
		goto bi
	}
ag:
	gb = m.G12
	aT = base.B2i32(u == gb)
bj:
	c5 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < c5 {
		D = aT
		goto g
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = c6
	if c6 != 0 {
		D = aT
		goto g
	}
	bl = u
	bm = aT
	goto F
aB:
	fJ = m.G34
	if au != fJ {
		goto bk
	}
	if c == e {
		goto a
	}
	cR = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fK = m.G34
	if cR != fK {
		goto bl
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+8))
	be = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if av != be {
		goto bm
	}
	aw = int32(uint32(av) >> 3)
bn:
	if aw == 0 {
		goto a
	}
	if aw == 1 {
		goto bh
	}
	cX = aw<<2 + 8
	bg = c + cX
	bh = aw
	bi = e + cX
bo:
	fL = *(*int32)(unsafe.Add(a, uint32(bg)))
	fM = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = fL - fM
	if uint32(bh) < 2 {
		ax = bj
		goto E
	}
	cY = -4
	if bj == 0 {
		bg = bg + cY
		bh = bh + -1
		bi = bi + cY
		goto bo
	}
	ax = bj
	goto E
aC:
	fC = m.G34
	if cN != fC {
		goto j
	}
	aq = *(*float64)(unsafe.Add(a, uint32(c)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(bd) {
		goto bp
	}
	fD = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if base.F64_ge(aq, base.F64_convert_i32_s(fD*(1-bd&3))) == 0 {
		i = c
		goto b
	}
	goto a
bp:
	if uint64(base.I64_reinterpret_f64(aq)<<1) < 18437736874454810624 {
		goto bq
	}
	if base.F64_ge(aq, float64(0)) == 0 {
		i = c
		goto b
	}
	goto a
bq:
	cO = bd & 3
	if base.F64_ge(aq, float64(0)) == 0 {
		goto br
	}
	if 1 < uint32(cO) {
		goto a
	}
	if base.F64_lt(aq, float64(1.073741824e+09)) != 0 {
		i = c
		goto b
	}
bs:
	s = m.Env.PyObject_RichCompare(m, c, e, int32(5))
	a = m.M
	if s == 0 {
		goto p
	}
	fE = m.G12
	if s == fE {
		goto ah
	}
	fF = m.G11
	if s == fF {
		goto ah
	}
	fG = m.G5
	if s != fG {
		goto bt
	}
ah:
	fH = m.G12
	aR = base.B2i32(s == fH)
bu:
	cP = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cP {
		D = aR
		goto g
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cQ
	if cQ == 0 {
		bl = s
		bm = aR
		goto F
	}
	D = aR
	goto g
br:
	if cO == 0 {
		i = c
		goto b
	}
	if base.F64_gt(aq, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto bs
bt:
	fI = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	aR = fI
	goto bu
bk:
	fU = m.G20
	if au != fU {
		goto bv
	}
	if c == e {
		goto a
	}
	fV = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fW = m.G20
	if fV != fW {
		goto j
	}
	c2 = m.Env.PyUnicode_Compare(m, c, e)
	a = m.M
	if c2 != -1 {
		goto bw
	}
	fX = m.Env.PyErr_Occurred(m)
	a = m.M
	if fX != 0 {
		goto p
	}
bw:
	T = int32(uint32(c2^-1) >> 31)
	goto f
bl:
	fN = m.G33
	if cR != fN {
		goto j
	}
	ar = *(*float64)(unsafe.Add(a, uint32(e)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(bk) {
		goto bx
	}
	fO = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if base.F64_le(ar, base.F64_convert_i32_s(fO*(1-bk&3))) != 0 {
		goto a
	}
	i = c
	goto b
bm:
	cS = 3
	bf = av & cS
	cT = be & cS
	if !(uint32(bf) <= uint32(cT)) {
		aU = -1
		goto r
	}
	if !(uint32(cT) <= uint32(bf)) {
		aU = 1
		goto r
	}
	cU = 3
	cV = int32(uint32(av) >> (uint(cU) % 32))
	cW = (cV - int32(uint32(be)>>(uint(cU)%32))) * (1 - bf)
	if cW != 0 {
		aU = cW
		goto r
	}
	aw = cV
	goto bn
bx:
	if uint64(base.I64_reinterpret_f64(ar)<<1) < 18437736874454810624 {
		goto by
	}
	if base.F64_le(ar, float64(0)) == 0 {
		i = c
		goto b
	}
	goto a
by:
	cZ = bk & 3
	if base.F64_ge(ar, float64(0)) == 0 {
		goto bz
	}
	if 1 < uint32(cZ) {
		i = c
		goto b
	}
	if base.F64_lt(ar, float64(1.073741824e+09)) != 0 {
		goto a
	}
bA:
	t = m.Env.PyObject_RichCompare(m, c, e, int32(5))
	a = m.M
	if t == 0 {
		goto p
	}
	fP = m.G12
	if t == fP {
		goto ai
	}
	fQ = m.G11
	if t == fQ {
		goto ai
	}
	fR = m.G5
	if t != fR {
		goto bB
	}
ai:
	fS = m.G12
	aS = base.B2i32(t == fS)
bC:
	c0 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < c0 {
		D = aS
		goto g
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = c1
	if c1 == 0 {
		bl = t
		bm = aS
		goto F
	}
	D = aS
	goto g
bz:
	if cZ == 0 {
		goto a
	}
	if base.F64_gt(ar, float64(-1.073741824e+09)) != 0 {
		i = c
		goto b
	}
	goto bA
bB:
	fT = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	aS = fT
	goto bC
bv:
	fY = m.G35
	if au != fY {
		goto bD
	}
	if c == e {
		goto a
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fZ = m.G35
	if c3 != fZ {
		goto bE
	}
	f0 = Fn9698(m, c, e)
	a = m.M
	T = f0
	goto f
bD:
	f3 = m.G36
	if au != f3 {
		goto j
	}
	if c == e {
		goto a
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f4 = m.G36
	if c4 != f4 {
		goto bF
	}
	f5 = Fn9700(m, c, e)
	a = m.M
	T = f5
	goto f
bE:
	f1 = m.G36
	if c3 != f1 {
		goto j
	}
	f2 = Fn9699(m, c, e)
	a = m.M
	T = f2
	goto f
bF:
	f6 = m.G35
	if c4 != f6 {
		goto j
	}
	f7 = Fn9701(m, c, e)
	a = m.M
	T = f7
	goto f
bi:
	gc = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	aT = gc
	goto bj
bf:
	c8 = 0 - ax
	goto bg
aj:
	E = 0
	F = 94
	G = f
	goto e
aD:
	db = m.Env.PyErr_Occurred(m)
	a = m.M
	if db == 0 {
		goto bG
	}
	gi = m.G15
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	gk = m.Env.PyErr_GivenExceptionMatches(m, db, gj)
	a = m.M
	if gk == 0 {
		goto aj
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bG:
	dc = Fn9585(m, bn)
	a = m.M
	if dc == 0 {
		goto aj
	}
	v = dc
	goto P
aE:
	gp = m.Env.PyObject_GetAttr(m, v, dd)
	a = m.M
	w = gp
	goto aF
aG:
	bo = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(w)+12))
	di = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < di {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = di + 1
bH:
	dj = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < dj {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = dj + 1
bI:
	dk = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dk {
		goto ak
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dl
	if dl != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ak:
	dm = b + 16
	az = bo
	am = bp
	dn = 2
	goto aH
al:
	aX = 97
	aY = 0
	gJ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dL = m.Env.PyObject_Size(m, gJ)
	a = m.M
	if dL == -1 {
		bC = aY
		bD = aX
		goto A
	}
	g = m.Env.PyLong_FromSsize_t(m, dL+dK)
	a = m.M
	if g == 0 {
		bC = aY
		bD = aX
		goto A
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+20))
	gK = m.G5
	if j == gK {
		goto bJ
	}
	gL = m.G5
	if g == gL {
		goto G
	}
	dM = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 15 < uint32(dM) {
		goto bK
	}
	gM = *(*int32)(unsafe.Add(a, uint32(j)+12))
	dN = gM * (1 - dM&3)
	if dN != 0 {
		goto bL
	}
	dO = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dO {
		n = g
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = dO + 1
	n = g
d:
	if n != 0 {
		goto bM
	}
	H = l0
	I = l1
	J = g
	K = b
	L = 0
	N = aY
	O = aX
	P = l
	Q = f
	goto i
q:
	dK = 0
	goto al
af:
	if dJ != 0 {
		dK = 1
		goto al
	}
	goto q
s:
	dJ = base.B2i32(0 < aW)
	goto af
H:
	if aC == 0 {
		goto q
	}
	if aA&2 != 0 {
		goto bN
	}
	dI = aC
bO:
	aW = dI
	goto s
bP:
	gH = *(*int32)(unsafe.Add(a, uint32(i)+12))
	gI = *(*int32)(unsafe.Add(a, uint32(U)+12))
	aC = gH - gI
	goto H
ae:
	gF = m.Env.PyObject_RichCompare(m, i, U, int32(4))
	a = m.M
	gG = Fn9682(m, gF)
	a = m.M
	bw = gG
	goto be
bd:
	gC = m.G34
	if dz != gC {
		goto ae
	}
	aA = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if aA != bq {
		goto bQ
	}
	aB = int32(uint32(aA) >> 3)
bR:
	if aB == 0 {
		goto q
	}
	if aB == 1 {
		goto bP
	}
	dF = aB<<2 + 8
	bs = i + dF
	bt = aB
	bu = U + dF
bS:
	gD = *(*int32)(unsafe.Add(a, uint32(bs)))
	gE = *(*int32)(unsafe.Add(a, uint32(bu)))
	bv = gD - gE
	if uint32(bt) < 2 {
		aC = bv
		goto H
	}
	dG = -4
	if bv == 0 {
		bs = bs + dG
		bt = bt + -1
		bu = bu + dG
		goto bS
	}
	aC = bv
	goto H
bQ:
	dA = 3
	br = aA & dA
	dB = bq & dA
	if !(uint32(br) <= uint32(dB)) {
		aW = -1
		goto s
	}
	if !(uint32(dB) <= uint32(br)) {
		aW = 1
		goto s
	}
	dC = 3
	dD = int32(uint32(aA) >> (uint(dC) % 32))
	dE = (dD - int32(uint32(bq)>>(uint(dC)%32))) * (1 - br)
	if dE != 0 {
		aW = dE
		goto s
	}
	aB = dD
	goto bR
bN:
	dI = 0 - aC
	goto bO
bJ:
	g5 = m.G5
	g6 = m.Env.PyNumber_InPlaceAdd(m, g5, g)
	a = m.M
	n = g6
	goto d
G:
	gS = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dV = *(*int32)(unsafe.Add(a, uint32(gS)+48))
	if dV == 0 {
		goto t
	}
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	if dW == 0 {
		goto t
	}
	gT = m.G38
	dX = m.T0[dW].(func(*base.Module, int32, int32) int32)(m, j, g)
	a = m.M
	if gT != dX {
		n = dX
		goto d
	}
	gU = m.G38
	dY = *(*int32)(unsafe.Add(a, uint32(gU)))
	if 1073741823 < dY {
		goto t
	}
	gV = m.G38
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(gV))) = dZ
	if dZ != 0 {
		goto t
	}
	gW = m.G38
	m.Env.X_Py_Dealloc(m, gW)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 15659
	gX = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gY = *(*int32)(unsafe.Add(a, uint32(gX)+12))
	gZ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gY
	g1 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 16
	g2 = m.G10
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	g4 = m.Env.PyErr_Format(m, g3, g1+95158, b)
	a = m.M
	H = l0
	I = l1
	J = g
	K = b
	L = 0
	N = aY
	O = aX
	P = l
	Q = f
	goto i
am:
	gQ = m.G34
	dT = *(*int32)(unsafe.Add(a, uint32(gQ)+48))
	if dT == 0 {
		goto G
	}
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	if dU == 0 {
		goto G
	}
	gR = m.T0[dU].(func(*base.Module, int32, int32) int32)(m, j, g)
	a = m.M
	n = gR
	goto d
bK:
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if gP&1 == 0 {
		goto am
	}
	dS = *(*int32)(unsafe.Add(a, uint32(j)))
	if dS <= 1073741823 {
		goto bT
	}
	n = j
	goto d
bL:
	dP = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 15 < uint32(dP) {
		goto am
	}
	gN = *(*int32)(unsafe.Add(a, uint32(g)+12))
	dQ = gN * (1 - dP&3)
	if dQ != 0 {
		goto bU
	}
	dR = *(*int32)(unsafe.Add(a, uint32(j)))
	if dR <= 1073741823 {
		goto bV
	}
	n = j
	goto d
bU:
	gO = m.Env.PyLong_FromSsize_t(m, dQ+dN)
	a = m.M
	n = gO
	goto d
bV:
	*(*int32)(unsafe.Add(a, uint32(j))) = dR + 1
	n = j
	goto d
bT:
	*(*int32)(unsafe.Add(a, uint32(j))) = dS + 1
	n = j
	goto d
bM:
	d0 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < d0 {
		goto an
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = d1
	if d1 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
an:
	bx = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = n
	d2 = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < d2 {
		goto ao
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = d3
	if d3 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
ao:
	aZ = 0
	g7 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	g8 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	d4 = Fn9692(m, g7, g8)
	a = m.M
	if !(aZ <= d4) {
		E = aZ
		F = 98
		G = f
		goto e
	}
	if d4 == 0 {
		goto bW
	}
	d5 = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[98])))
	by = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[99])))
	ha = *(*int32)(unsafe.Add(a, uint32(by)+12))
	aD = m.Env.X_PyDict_GetItem_KnownHash(m, g9, by, ha)
	a = m.M
	if aD == 0 {
		goto bX
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < d6 {
		x = aD
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = d6 + 1
	x = aD
ap:
	he = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[100])))
	hf = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ea = *(*int32)(unsafe.Add(a, uint32(hf)+72))
	if ea == 0 {
		goto bY
	}
	hg = m.T0[ea].(func(*base.Module, int32, int32) int32)(m, x, d9)
	a = m.M
	y = hg
bZ:
	eb = 99
	if y != 0 {
		goto b0
	}
	H = l0
	I = l1
	J = aZ
	K = b
	L = x
	N = 0
	O = eb
	P = l
	Q = f
	goto i
aq:
	E = aZ
	F = 99
	G = f
	goto e
bW:
	bB = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ev = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < ev {
		ew = bB
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = ev + 1
	hq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ew = hq
b1:
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = cy
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = cz
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if a1 == 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ex = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < ex {
		goto I
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = ey
	if ey != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
I:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	bK = b
	bL = ew
	goto K
bX:
	d7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d7 == 0 {
		goto b2
	}
	hb = m.G15
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	hd = m.Env.PyErr_GivenExceptionMatches(m, d7, hc)
	a = m.M
	if hd == 0 {
		goto aq
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b2:
	d8 = Fn9585(m, by)
	a = m.M
	if d8 == 0 {
		goto aq
	}
	x = d8
	goto ap
bY:
	hh = m.Env.PyObject_GetAttr(m, x, d9)
	a = m.M
	y = hh
	goto bZ
b0:
	ec = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ec {
		goto ar
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ed
	if ed != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ar:
	hi = *(*int32)(unsafe.Add(a, uint32(y)+4))
	hj = m.G21
	if hi == hj {
		goto b3
	}
	ei = b + 20
	an = 0
	aE = y
	ej = -2147483647
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = an
	hk = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = hl
	a0 = Fn9572(m, aE, ei, ej)
	a = m.M
	if an == 0 {
		goto J
	}
	ek = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ek {
		goto J
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = el
	if el != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
J:
	em = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < em {
		goto as
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = en
	if en != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
as:
	if a0 == 0 {
		ez = eb
		goto S
	}
	eo = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < eo {
		goto at
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = ep
	if ep != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
at:
	hm = m.G5
	eq = *(*int32)(unsafe.Add(a, uint32(hm)))
	if 1073741823 < eq {
		goto b5
	}
	hn = m.G5
	*(*int32)(unsafe.Add(a, uint32(hn))) = eq + 1
b5:
	er = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < er {
		goto au
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = es
	if es != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
au:
	et = *(*int32)(unsafe.Add(a, uint32(l)))
	ho = m.G5
	if 1073741823 < et {
		o = l0
		z = b
		A = ho
		goto c
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eu
	hp = m.G5
	if eu == 0 {
		goto aJ
	}
	o = l0
	z = b
	A = hp
	goto c
b3:
	bz = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(y)+12))
	ee = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < ee {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = ee + 1
b6:
	ef = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < ef {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = ef + 1
b7:
	eg = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eg {
		goto av
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eh
	if eh != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
av:
	ei = b + 16
	an = bA
	aE = bz
	ej = 2
	goto b4
}
func Fn11015(m *base.Module) int32 {
	a := m.M
	var bp, b, an, c, w, bq, br, bs, bt, bu, bv, ao, x, bw, bx, by int32
	var bz, bA, bB, ap, y, bC, bD, bE, bF, bG, bH, aq, K, bI, bJ, bK int32
	var bL, bM, ar, z, bN, bO, bP, bQ, bR, bS, as, p, bT, bU, bV, bW int32
	var bX, bY, bZ, at, i, b0, b1, b2, b3, b4, b5, b6, b7, au, q, b8 int32
	var b9, ca, cb, cc, cd, ce, av, A, cf, cg, ch, ci, cj, ck, aw, L int32
	var cl, cm, cn, co, cp, ax, r, cq, cr, cs, ct, cu, cv, cw, ay, f int32
	var cx, cy, cz, cA, cB, cC, cD, cE, cF, az, N, cG, cH, cI, cJ, cK int32
	var aA, s, cL, cM, cN, cO, cP, cQ, aB, O, cR, cS, cT, cU, cV, aC int32
	var P, cW, cX, cY, cZ, c0, aD, Q, c1, c2, c3, c4, c5, aE, j, c6 int32
	var c7, c8, c9, da, db, dc, dd, aF, B, de, df, dg, dh, di, dj, aG int32
	var C, dk, dl, dm, dn, do, dp, aH, R, dq, dr, ds, dt, du, aI, S int32
	var dv, dw, dx, dy, dz, aJ, k, dA, dB, dC, dD, dE, dF, dG, dH, aK int32
	var l, dI, dJ, dK, dL, dM, dN, dO, dP, aL, g, dQ, dR, dS, dT, dU int32
	var dV, dW, dX, dY, aM, n, dZ, d0, d1, d2, d3, d4, d5, d6, aN, D int32
	var d7, aO, d8, d9, ea, eb, aP, d, ec, ed, ee, ef, eg, eh, ei, ej int32
	var ek, el, em, en, aQ, T, eo, ep, eq, er, es, aR, U, et, eu, ev int32
	var ew, ex, aS, V, ey, ez, eA, eB, eC, aT, W, eD, eE, eF, eG, eH int32
	var aU, e, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS, aV, X, eT int32
	var eU, eV, eW, eX, aW, Y, eY, eZ, e0, e1, e2, aX, Z, e3, e4, e5 int32
	var e6, e7, aY, aa, e8, e9, fa, fb, fc, aZ, ab, fd, fe, ff, fg, fh int32
	var a0, ac, fi, fj, fk, fl, fm, a1, ad, fn, fo, fp, fq, fr, a2, E int32
	var fs, ft, fu, fv, fw, fx, a3, F, fy, fz, fA, fB, fC, fD, a4, ae int32
	var fE, fF, fG, fH, fI, a5, G, fJ, fK, fL, fM, fN, fO, a6, af, fP int32
	var fQ, fR, fS, fT, a7, ag, fU, fV, fW, fX, fY, a8, H, fZ, f0, f1 int32
	var f2, f3, f4, a9, I, f5, f6, f7, f8, f9, ga, ba, t, gb, gc, gd int32
	var ge, gf, gg, gh, bb, o, gi, gj, gk, gl, gm, gn, gp, gq, bc, u int32
	var gr, gs, gt, gu, gv, gw, gx, bd, J, gy, gz, gA, gB, gC, gD, be int32
	var v, gE, gF, gG, gH, gI, gJ, gK, bf, h, gL, gM, gN, gO, gP, gQ int32
	var gR, gS, gT, bg, ah, gU, gV, gW, gX, gY, bh, ai, gZ, g0, g1, g2 int32
	var g3, bi, aj, g4, g5, g6, g7, g8, bj, bk, bl, al, bm, am, bn, bo int32
	var ak int32
	var g9 int64
	bp = m.G0
	b = bp - 272
	m.G0 = b
	an = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		ak = an
		goto b
	}
	w = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[109])))
	bu = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[110])))
	bv = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[111])))
	ao = Fn11034(m, b+236, b+240, bt, bu, bv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[112]))) = ao
	if ao == 0 {
		goto a
	}
	x = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[109])))
	bA = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[114])))
	bB = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[115])))
	ap = Fn11034(m, b+232, b+240, bz, bA, bB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[116]))) = ap
	if ap == 0 {
		goto a
	}
	y = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[109])))
	bG = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[120])))
	bH = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[121])))
	aq = Fn11034(m, b+228, b+240, bF, bG, bH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[122]))) = aq
	if aq == 0 {
		goto a
	}
	K = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[109])))
	bL = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[124])))
	bM = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[125])))
	ar = Fn11034(m, b+224, b+240, bK, bL, bM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[126]))) = ar
	if ar == 0 {
		goto a
	}
	z = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[109])))
	bR = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[129])))
	bS = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[130])))
	as = Fn11034(m, b+220, b+240, bQ, bR, bS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[131]))) = as
	if as == 0 {
		goto a
	}
	p = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[109])))
	bY = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[133])))
	bZ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[134])))
	at = Fn11034(m, b+216, b+240, bX, bY, bZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[135]))) = at
	if at == 0 {
		goto a
	}
	i = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[109])))
	b6 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[139])))
	b7 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[140])))
	au = Fn11034(m, b+212, b+240, b5, b6, b7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[141]))) = au
	if au == 0 {
		goto a
	}
	q = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[109])))
	cd = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[144])))
	ce = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[145])))
	av = Fn11034(m, b+208, b+240, cc, cd, ce, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[146]))) = av
	if av == 0 {
		goto a
	}
	A = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[109])))
	cj = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[148])))
	ck = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[149])))
	aw = Fn11034(m, b+204, b+240, ci, cj, ck, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[150]))) = aw
	if aw == 0 {
		goto a
	}
	L = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[109])))
	co = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[152])))
	cp = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[153])))
	ax = Fn11034(m, b+200, b+240, cn, co, cp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[154]))) = ax
	if ax == 0 {
		goto a
	}
	r = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[109])))
	cv = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[158])))
	cw = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[159])))
	ay = Fn11034(m, b+196, b+240, cu, cv, cw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[160]))) = ay
	if ay == 0 {
		goto a
	}
	f = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[109])))
	cE = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[164])))
	cF = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[165])))
	az = Fn11034(m, b+192, b+240, cD, cE, cF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[166]))) = az
	if az == 0 {
		goto a
	}
	N = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[109])))
	cJ = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[168])))
	cK = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[169])))
	aA = Fn11034(m, b+188, b+240, cI, cJ, cK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[170]))) = aA
	if aA == 0 {
		goto a
	}
	s = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cL
	g9 = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+244)) = g9
	cM = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[109])))
	cP = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[174])))
	cQ = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[175])))
	aB = Fn11034(m, b+184, b+240, cO, cP, cQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[176]))) = aB
	if aB == 0 {
		goto a
	}
	O = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[109])))
	cU = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[179])))
	cV = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[180])))
	aC = Fn11034(m, b+180, b+240, cT, cU, cV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[181]))) = aC
	if aC == 0 {
		goto a
	}
	P = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[109])))
	cZ = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[183])))
	c0 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[184])))
	aD = Fn11034(m, b+176, b+240, cY, cZ, c0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[185]))) = aD
	if aD == 0 {
		goto a
	}
	Q = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[109])))
	c4 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[187])))
	c5 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[188])))
	aE = Fn11034(m, b+172, b+240, c3, c4, c5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[189]))) = aE
	if aE == 0 {
		goto a
	}
	j = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = da
	db = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[109])))
	dc = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[192])))
	dd = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[193])))
	aF = Fn11034(m, b+168, b+240, db, dc, dd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[194]))) = aF
	if aF == 0 {
		goto a
	}
	B = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = de
	df = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[109])))
	di = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[197])))
	dj = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[198])))
	aG = Fn11034(m, b+164, b+240, dh, di, dj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[199]))) = aG
	if aG == 0 {
		goto a
	}
	C = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[109])))
	do = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[201])))
	dp = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[202])))
	aH = Fn11034(m, b+160, b+240, dn, do, dp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[203]))) = aH
	if aH == 0 {
		goto a
	}
	R = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[109])))
	dt = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[205])))
	du = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[206])))
	aI = Fn11034(m, b+156, b+240, ds, dt, du, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[207]))) = aI
	if aI == 0 {
		goto a
	}
	S = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[109])))
	dy = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[209])))
	dz = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[210])))
	aJ = Fn11034(m, b+152, b+240, dx, dy, dz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[211]))) = aJ
	if aJ == 0 {
		goto a
	}
	k = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[109])))
	dG = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[214])))
	dH = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[215])))
	aK = Fn11034(m, b+148, b+240, dF, dG, dH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[216]))) = aK
	if aK == 0 {
		goto a
	}
	l = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = dK
	dL = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dM
	dN = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[109])))
	dO = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[219])))
	dP = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[220])))
	aL = Fn11034(m, b+144, b+240, dN, dO, dP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[221]))) = aL
	if aL == 0 {
		goto a
	}
	g = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = dR
	dS = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dU
	dV = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dV
	dW = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[109])))
	dX = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[224])))
	dY = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[225])))
	aM = Fn11034(m, b+140, b+240, dW, dX, dY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[226]))) = aM
	if aM == 0 {
		goto a
	}
	n = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = d0
	d1 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = d1
	d2 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = d2
	d3 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[109])))
	d5 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[228])))
	d6 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[229])))
	aN = Fn11034(m, b+136, b+240, d4, d5, d6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[230]))) = aN
	if aN == 0 {
		goto a
	}
	D = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = d7
	aO = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = aO
	d8 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[109])))
	ea = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[232])))
	eb = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[233])))
	aP = Fn11034(m, b+132, b+240, d9, ea, eb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[234]))) = aP
	if aP == 0 {
		goto a
	}
	d = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ee
	ef = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = ef
	eg = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = eg
	eh = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = eh
	ei = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = ej
	ek = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[109])))
	el = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[239])))
	em = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[240])))
	en = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = en
	aQ = Fn11034(m, b+128, b+240, ek, el, em, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[242]))) = aQ
	if aQ == 0 {
		goto a
	}
	T = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[109])))
	er = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[179])))
	es = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[244])))
	aR = Fn11034(m, b+124, b+240, eq, er, es, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[245]))) = aR
	if aR == 0 {
		goto a
	}
	U = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = et
	eu = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eu
	ev = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[109])))
	ew = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[247])))
	ex = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[248])))
	aS = Fn11034(m, b+120, b+240, ev, ew, ex, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[249]))) = aS
	if aS == 0 {
		goto a
	}
	V = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ey
	ez = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ez
	eA = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[109])))
	eB = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[251])))
	eC = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[252])))
	aT = Fn11034(m, b+116, b+240, eA, eB, eC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[253]))) = aT
	if aT == 0 {
		goto a
	}
	W = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = eD
	eE = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = eE
	eF = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[109])))
	eG = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[255])))
	eH = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[256])))
	aU = Fn11034(m, b+112, b+240, eF, eG, eH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[257]))) = aU
	if aU == 0 {
		goto a
	}
	e = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = eI
	eJ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = eJ
	eK = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = eK
	eL = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = eL
	eM = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = eM
	eN = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = eN
	eO = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = eO
	eP = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[109])))
	eQ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[264])))
	eR = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[265])))
	eS = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eS
	aV = Fn11034(m, b+108, b+240, eP, eQ, eR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[267]))) = aV
	if aV == 0 {
		goto a
	}
	X = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = eT
	eU = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eU
	eV = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[109])))
	eW = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[269])))
	eX = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[270])))
	aW = Fn11034(m, b+104, b+240, eV, eW, eX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[271]))) = aW
	if aW == 0 {
		goto a
	}
	Y = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = eY
	eZ = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = eZ
	e0 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[109])))
	e1 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[258])))
	e2 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[273])))
	aX = Fn11034(m, b+100, b+240, e0, e1, e2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[274]))) = aX
	if aX == 0 {
		goto a
	}
	Z = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = e3
	e4 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = e4
	e5 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[109])))
	e6 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[259])))
	e7 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[276])))
	aY = Fn11034(m, b+96, b+240, e5, e6, e7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[277]))) = aY
	if aY == 0 {
		goto a
	}
	aa = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = e8
	e9 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[278])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = e9
	fa = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[109])))
	fb = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[260])))
	fc = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[279])))
	aZ = Fn11034(m, b+92, b+240, fa, fb, fc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[280]))) = aZ
	if aZ == 0 {
		goto a
	}
	ab = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = fd
	fe = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fe
	ff = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[109])))
	fg = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[261])))
	fh = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[282])))
	a0 = Fn11034(m, b+88, b+240, ff, fg, fh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[283]))) = a0
	if a0 == 0 {
		goto a
	}
	ac = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = fi
	fj = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fj
	fk = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[109])))
	fl = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[262])))
	fm = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[282])))
	a1 = Fn11034(m, b+84, b+240, fk, fl, fm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[285]))) = a1
	if a1 == 0 {
		goto a
	}
	ad = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = fn
	fo = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fo
	fp = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[109])))
	fq = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[263])))
	fr = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[273])))
	a2 = Fn11034(m, b+80, b+240, fp, fq, fr, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[287]))) = a2
	if a2 == 0 {
		goto a
	}
	E = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = fs
	ft = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = ft
	fu = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[289])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fu
	fv = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[109])))
	fw = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[290])))
	fx = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[291])))
	a3 = Fn11034(m, b+76, b+240, fv, fw, fx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[292]))) = a3
	if a3 == 0 {
		goto a
	}
	F = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = fy
	fz = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = fz
	fA = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fA
	fB = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[109])))
	fC = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[294])))
	fD = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[295])))
	a4 = Fn11034(m, b+72, b+240, fB, fC, fD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[296]))) = a4
	if a4 == 0 {
		goto a
	}
	ae = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = fE
	fF = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fF
	fG = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[109])))
	fH = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[214])))
	fI = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[298])))
	a5 = Fn11034(m, b+68, b+240, fG, fH, fI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[299]))) = a5
	if a5 == 0 {
		goto a
	}
	G = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = fJ
	fK = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = fK
	fL = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fL
	fM = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[109])))
	fN = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[192])))
	fO = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[301])))
	a6 = Fn11034(m, b+64, b+240, fM, fN, fO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[302]))) = a6
	if a6 == 0 {
		goto a
	}
	af = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = fP
	fQ = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fQ
	fR = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[109])))
	fS = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[124])))
	fT = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[304])))
	a7 = Fn11034(m, b+60, b+240, fR, fS, fT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[305]))) = a7
	if a7 == 0 {
		goto a
	}
	ag = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = fU
	fV = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fV
	fW = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[109])))
	fX = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[152])))
	fY = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[307])))
	a8 = Fn11034(m, b+56, b+240, fW, fX, fY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[308]))) = a8
	if a8 == 0 {
		goto a
	}
	H = m.G1
	fZ = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = f0
	f1 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[309])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = f1
	f2 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[109])))
	f3 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[120])))
	f4 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[310])))
	a9 = Fn11034(m, b+52, b+240, f2, f3, f4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[311]))) = a9
	if a9 == 0 {
		goto a
	}
	I = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = f5
	f6 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = f6
	f7 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = f7
	f8 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[109])))
	f9 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[129])))
	ga = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[313])))
	ba = Fn11034(m, b+48, b+240, f8, f9, ga, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[314]))) = ba
	if ba == 0 {
		goto a
	}
	t = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = gb
	gc = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = gc
	gd = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = gd
	ge = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[315])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ge
	gf = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[109])))
	gg = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[133])))
	gh = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[316])))
	bb = Fn11034(m, b+44, b+240, gf, gg, gh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[317]))) = bb
	if bb == 0 {
		goto a
	}
	o = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = gi
	gj = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = gj
	gk = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = gk
	gl = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = gl
	gm = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = gm
	gn = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[109])))
	gp = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[139])))
	gq = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[319])))
	bc = Fn11034(m, b+40, b+240, gn, gp, gq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[320]))) = bc
	if bc == 0 {
		goto a
	}
	u = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = gr
	gs = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = gs
	gt = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = gt
	gu = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[321])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = gu
	gv = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[109])))
	gw = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[144])))
	gx = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[322])))
	bd = Fn11034(m, b+36, b+240, gv, gw, gx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[323]))) = bd
	if bd == 0 {
		goto a
	}
	J = m.G1
	gy = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = gy
	gz = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = gz
	gA = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = gA
	gB = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[109])))
	gC = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[148])))
	gD = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[325])))
	be = Fn11034(m, b+32, b+240, gB, gC, gD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[326]))) = be
	if be == 0 {
		goto a
	}
	v = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = gE
	gF = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = gF
	gG = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = gG
	gH = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[327])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = gH
	gI = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[109])))
	gJ = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[158])))
	gK = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[328])))
	bf = Fn11034(m, b+28, b+240, gI, gJ, gK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[329]))) = bf
	if bf == 0 {
		goto a
	}
	h = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = gL
	gM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = gM
	gN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = gN
	gO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = gO
	gP = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = gP
	gQ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[330])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = gQ
	gR = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[109])))
	gS = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[164])))
	gT = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[331])))
	bg = Fn11034(m, b+24, b+240, gR, gS, gT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[332]))) = bg
	if bg == 0 {
		goto a
	}
	ah = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = gU
	gV = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[333])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gV
	gW = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[109])))
	gX = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[214])))
	gY = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[334])))
	bh = Fn11034(m, b+20, b+240, gW, gX, gY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[335]))) = bh
	if bh == 0 {
		goto a
	}
	ai = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = gZ
	g0 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[336])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g0
	g1 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[109])))
	g2 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[337])))
	g3 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[338])))
	bi = Fn11034(m, b+16, b+240, g1, g2, g3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[339]))) = bi
	if bi == 0 {
		goto a
	}
	aj = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = g4
	g5 = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[340])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g5
	g6 = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[109])))
	g7 = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[341])))
	g8 = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[342])))
	bj = Fn11034(m, b+12, b+240, g6, g7, g8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[343]))) = bj
	if bj == 0 {
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bk {
		ak = 0
		goto b
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bl
	al = 0
	if bl == al {
		bo = al
		goto c
	}
	ak = al
b:
	m.G0 = b + 272
	return ak
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ak = bo
	goto b
a:
	bm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bm {
		ak = an
		goto b
	}
	am = -1
	bn = bm + am
	*(*int32)(unsafe.Add(a, uint32(c))) = bn
	if bn != 0 {
		ak = am
		goto b
	}
	bo = am
	goto c
}
