//go:build !arm64 && !amd64

package p51

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p50"
	"unsafe"
)

func Fn1421(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bm, dU, b, dV, aG, aH, bn, dW, dX, D, ai, dY, dZ, d0, aj, bo int32
	var c, bp, bq, br, d1, aI, d2, R, bs, ak, d3, d4, d5, bt, bu, bv int32
	var d6, d7, d8, bw, aJ, bx, S, by, bz, bA, bB, bC, aK, d9, ea, eb int32
	var ec, bD, aL, ed, ee, aM, bE, bF, bG, bH, g, ef, eg, bI, aN, T int32
	var bJ, eh, I, aO, ei, ej, n, bK, bL, aP, bM, bN, al, bO, bP, ek int32
	var el, bQ, em, en, eo, ep, aQ, aR, bR, bS, aS, E, eq, aT, F, er int32
	var bT, aU, bU, aV, bV, es, J, o, p, bW, bX, et, aW, eu, U, bY int32
	var bZ, ev, ew, ex, aX, x, ey, ez, am, an, b0, b1, b2, b3, V, b4 int32
	var K, b5, d, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci int32
	var cj, aY, eA, eB, l, ck, cl, cm, cn, eC, eD, eE, eF, ao, co, cp int32
	var ap, cq, cr, y, aZ, cs, L, ct, N, cu, q, e, cv, eG, a0, eH int32
	var W, cw, cx, eI, eJ, eK, cy, f, eL, eM, eN, eO, cz, eP, cA, a1 int32
	var cB, a2, a3, cC, cD, a4, cE, eQ, X, cF, a5, a6, cG, eR, cH, a7 int32
	var O, eS, eT, eU, aq, a8, cI, a9, cJ, eV, cK, ba, cL, eW, cM, Y int32
	var bb, eX, ar, cN, cO, eY, eZ, as, cP, cQ, cR, cS, cT, cU, P, at int32
	var e0, bc, e1, Z, cV, cW, e2, e3, e4, cX, cY, cZ, c0, c1, c2, bd int32
	var c3, e5, e6, z, c4, e7, c5, e8, c6, e9, fa, r, c7, c8, fb, fc int32
	var Q, aa, c9, da, be, bf, db, dc, au, G, av, aw, dd, fd, fe, de int32
	var df, dg, bg, ab, dh, di, dj, dk, s, ff, dl, fg, dm, fh, fi, t int32
	var ac, dn, do, fj, fk, ad, ae, dp, dq, bh, bi, dr, ds, A, H, ax int32
	var ay, dt, af, du, dv, dw, dx, ag, dy, dz, dA, u, v, dB, az, dC int32
	var dD, dE, dF, dG, dH, h, i, j, aA, dI, dJ, bj, aB, k, w, B int32
	var aC, dK, dL, aD, dM, dN, dO, dP, dQ, fl, bk, aE, bl, dR, C, aF int32
	var dS, dT, ah int32
	var fm int64
	_, _, _, _ = d0, d5, ep, eZ
	bm = 0
	dU = m.G0
	b = dU - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bm
	dV = m.G1
	fm = *(*int64)(unsafe.Add(a, uint32(dV)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fm
	if l3 == bm {
		goto I
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aG < 0 {
		goto d
	}
	if aG == 0 {
		goto I
	}
	switch l2 {
	case 0:
		goto J
	case 1:
		goto an
	default:
	}
ao:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ak + 24262
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ak + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ak + 89434
	d3 = m.G13
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = m.Env.PyErr_Format(m, d4, ak+88888, b+16)
	a = m.M
d:
	bx = m.G1
	Fn1227(m, bx+24239, 340, bx+1069)
	a = m.M
	ah = 0
j:
	m.G0 = b + 96
	return ah
f:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aF == 0 {
		ah = C
		goto j
	}
	dS = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dS {
		ah = C
		goto j
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dT
	if dT != 0 {
		ah = C
		goto j
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	ah = C
	goto j
K:
	if 1073741823 < bk {
		C = aE
		goto f
	}
	dR = bk + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = dR
	if dR != 0 {
		C = aE
		goto f
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
	C = aE
	goto f
b:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aC == 0 {
		goto k
	}
	dK = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dK {
		goto k
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dL
	if dL != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
k:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aD == 0 {
		goto l
	}
	dM = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dM {
		goto l
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dN
	if dN != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
l:
	if k == 0 {
		goto m
	}
	dO = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dO {
		goto m
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dP
	if dP != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
m:
	dQ = m.G1
	Fn1227(m, dQ+24239, B, dQ+1069)
	a = m.M
	fl = *(*int32)(unsafe.Add(a, uint32(w)))
	bk = fl
	aE = 0
	bl = w
	goto K
L:
	by = m.Env.PyObject_IsInstance(m, c, S)
	a = m.M
	if by != -1 {
		goto ap
	}
	h = 0
	i = c
	j = 341
c:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aA == 0 {
		k = h
		w = i
		B = j
		goto b
	}
	dI = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dI {
		k = h
		w = i
		B = j
		goto b
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dJ
	if dJ != 0 {
		k = h
		w = i
		B = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	k = h
	w = i
	B = j
	goto b
aq:
	bv = m.Env.PyErr_Occurred(m)
	a = m.M
	if bv == 0 {
		goto M
	}
	d6 = m.G15
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d8 = m.Env.PyErr_GivenExceptionMatches(m, bv, d7)
	a = m.M
	if d8 != 0 {
		goto ar
	}
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bw
	k = bw
	w = c
	B = 341
	goto b
as:
	if D == 0 {
		goto d
	}
	bt = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bt {
		goto d
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bu
	if bu != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto d
n:
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bq {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bq + 1
at:
	br = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[1])))
	aI = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[2])))
	d2 = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, d1, aI, d2)
	a = m.M
	if R == 0 {
		goto aq
	}
	bs = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bs {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bs + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = R
	S = R
	goto L
I:
	if l2 != 1 {
		goto ao
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	bo = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bo {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bo + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aj
	c = aj
	goto n
J:
	dW = m.G1
	dX = Fn1354(m, l3, l1+l2<<2, b+72, b+68, l2, aG, dW+24262)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if dX < 0 {
		goto as
	}
	if l2 != 0 {
		c = D
		goto n
	}
	if D != 0 {
		c = D
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	ai = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ai + 24262
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ai + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ai + 89434
	dY = m.G13
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = m.Env.PyErr_Format(m, dZ, ai+88888, b+48)
	a = m.M
	goto d
an:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)))
	bn = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bn {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bn + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aH
	goto J
M:
	aJ = Fn1230(m, aI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aJ
	if aJ != 0 {
		S = aJ
		goto L
	}
	k = 0
	w = c
	B = 341
	goto b
ar:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto M
N:
	*(*int32)(unsafe.Add(a, uint32(aB))) = bj
	bk = bj
	aE = aB
	bl = aB
	goto K
ap:
	bz = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bz {
		goto O
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bA
	if bA != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
O:
	bB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bB
	if by == bB {
		goto ax
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c)))
	if bC <= 1073741823 {
		goto ay
	}
	C = c
	goto f
ax:
	aK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d9 = *(*int32)(unsafe.Add(a, uint32(aK)+84))
	ea = m.G41
	if aK == ea {
		goto o
	}
	if d9&134217728 != 0 {
		goto o
	}
	eb = m.G41
	ec = m.Env.PyType_IsSubtype(m, aK, eb)
	a = m.M
	if ec != 0 {
		goto o
	}
	g = c
az:
	ef = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eg = m.G10
	if ef != eg {
		goto aA
	}
	bI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bI {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bI + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	T = g
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = T
	bJ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bJ {
		I = T
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bJ + 1
	eh = *(*int32)(unsafe.Add(a, uint32(b)+88))
	I = eh
aD:
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	ei = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[3])))
	n = m.Env.PyObject_VectorcallMethod(m, ej, b+72, int32(-2147483647), aO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = n
	if I == aO {
		goto p
	}
	bK = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bK {
		goto p
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bL
	if bL != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	aP = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bM = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bM {
		goto P
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = bN
	if bN != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
P:
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = al
	bO = 346
	if n == al {
		aQ = al
		aR = bO
		goto Q
	}
	bP = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ek = m.G10
	if bP == ek {
		goto R
	}
	el = m.G5
	if n == el {
		goto R
	}
	bQ = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(bP)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = bQ + 18771
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = em
	en = m.G13
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	ep = m.Env.PyErr_Format(m, eo, bQ+18399, b)
	a = m.M
	aQ = al
	aR = bO
Q:
	h = aQ
	i = g
	j = aR
	goto c
ay:
	bj = bC + 1
	aB = c
	goto N
o:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	bD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bD {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bD + 1
aE:
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aL
	ed = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	aM = m.Env.PyObject_VectorcallMethod(m, ee, b+72, int32(-2147483647), aL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aM
	bE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bE {
		goto S
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bF
	if bF != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	if aM == 0 {
		h = aL
		i = c
		j = 344
		goto c
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bG {
		goto T
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bH
	if bH != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	g = aM
	goto az
R:
	bR = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bR {
		goto U
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bS
	if bS != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
U:
	aS = b + 76
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	E = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	eq = *(*int32)(unsafe.Add(a, uint32(E)+92))
	aT = eq
aF:
	F = *(*int32)(unsafe.Add(a, uint32(aT)))
	if F == 0 {
		goto aG
	}
	er = m.G5
	if F != er {
		goto aH
	}
aG:
	bT = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	if bT != 0 {
		aT = bT
		goto aF
	}
	aU = 0
	J = aU
	o = aU
	p = aU
aI:
	bW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bW
	bX = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[1])))
	aW = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[2])))
	eu = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, et, aW, eu)
	a = m.M
	if U == bW {
		goto aJ
	}
	bY = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bY {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bY + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = U
	x = U
aL:
	ey = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ez = m.G28
	if ey == ez {
		goto aM
	}
	V = x
	b4 = -2147483647
	K = 0
	b5 = aS
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = K
	d = Fn1223(m, V, b5, b4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	if K == 0 {
		goto q
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < b6 {
		goto q
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = b7
	if b7 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	b8 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b8 {
		goto V
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = b9
	if b9 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
V:
	if d == 0 {
		goto aO
	}
	ca = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ca {
		goto W
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cb
	if cb != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
W:
	cc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cc
	if o == cc {
		goto r
	}
	cd = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cd {
		goto r
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ce
	if ce != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
r:
	if J == 0 {
		goto s
	}
	cf = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cf {
		goto s
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cg
	if cg != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
s:
	if p == 0 {
		goto t
	}
	ch = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ch {
		goto t
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ci
	if ci != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	cj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cj {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cj + 1
aP:
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aY
	eA = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	l = m.Env.PyObject_VectorcallMethod(m, eB, b+72, int32(-2147483647), aY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l
	ck = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ck {
		goto X
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cl
	if cl != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
X:
	cm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cm
	cn = 353
	if l == cm {
		h = aY
		i = d
		j = cn
		goto c
	}
	eC = m.G11
	if l == eC {
		goto Y
	}
	eD = m.G12
	if l == eD {
		goto Y
	}
	eE = m.G5
	if l != eE {
		goto aQ
	}
Y:
	eF = m.G11
	c0 = base.B2i32(l == eF)
aR:
	c1 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < c1 {
		goto Z
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = c2
	if c2 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Z:
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bd
	if c0 != 0 {
		goto aS
	}
	c3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c3
	e5 = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[6])))
	z = Fn1220(m, e6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z
	c4 = 354
	if z == c3 {
		h = bd
		i = d
		j = c4
		goto c
	}
	e7 = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[7])))
	e8 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(e8)+72))
	if c6 == 0 {
		goto aT
	}
	e9 = m.T0[c6].(func(*base.Module, int32, int32) int32)(m, z, c5)
	a = m.M
	r = e9
aU:
	if r == 0 {
		h = bd
		i = d
		j = c4
		goto c
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < c7 {
		goto aa
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = c8
	if c8 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	fb = *(*int32)(unsafe.Add(a, uint32(r)+4))
	fc = m.G28
	if fb == fc {
		goto aV
	}
	au = 0
	G = r
	av = -2147483648
	aw = aS
u:
	dd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dd
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = au
	fd = Fn1223(m, G, aw, av)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fd
	fe = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn1203(m, fe)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < de {
		goto ab
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = df
	if df != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ab:
	dg = 354
	bg = 0
	ab = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ab == bg {
		k = bg
		w = d
		B = dg
		goto b
	}
	dh = 0
	Fn1264(m, ab, dh, dh)
	a = m.M
	di = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < di {
		goto ac
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dj
	if dj != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	k = bg
	w = d
	B = dg
	goto b
aA:
	aN = m.Env.PyObject_Str(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aN
	if aN != 0 {
		T = aN
		goto aC
	}
	aQ = 0
	aR = 346
	goto Q
aH:
	bU = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bU {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bU + 1
aW:
	aV = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bV {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bV + 1
aX:
	es = m.Env.PyException_GetTraceback(m, F)
	a = m.M
	J = F
	o = aV
	p = es
	goto aI
a:
	dB = *(*int32)(unsafe.Add(a, uint32(E)+92))
	az = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = J
	if az == 0 {
		goto v
	}
	dC = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dC {
		goto v
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dD
	if dD != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
v:
	if o == 0 {
		goto w
	}
	dE = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dE {
		goto w
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dF
	if dF != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
w:
	if p == 0 {
		goto x
	}
	dG = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dG {
		goto x
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dH
	if dH != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
x:
	h = u
	i = n
	j = v
	goto c
ad:
	u = 0
	v = 350
	goto a
y:
	ff = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[8])))
	fg = *(*int32)(unsafe.Add(a, uint32(s)+4))
	dm = *(*int32)(unsafe.Add(a, uint32(fg)+72))
	if dm == 0 {
		goto aY
	}
	fh = m.T0[dm].(func(*base.Module, int32, int32) int32)(m, s, dl)
	a = m.M
	t = fh
aZ:
	ac = 351
	if t != 0 {
		goto a0
	}
	u = s
	v = ac
	goto a
aQ:
	cY = 0
	cZ = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if cZ < cY {
		h = cY
		i = d
		j = cn
		goto c
	}
	c0 = cZ
	goto aR
e:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ap == 0 {
		goto z
	}
	cq = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cq {
		goto z
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cr
	if cr != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
z:
	y = *(*int32)(unsafe.Add(a, uint32(E)+88))
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(E)+88)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = y
	if y != 0 {
		goto a1
	}
	cs = 0
	q = cs
	e = cs
A:
	cv = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[1])))
	a0 = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[9])))
	eH = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, eG, a0, eH)
	a = m.M
	if W == 0 {
		goto a2
	}
	cw = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cw {
		f = W
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = cw + 1
	f = W
ae:
	if e == f {
		ar = 1
		goto B
	}
	eL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eM = *(*int32)(unsafe.Add(a, uint32(eL)+84))
	if -1 < eM {
		goto C
	}
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if eN&64 == 0 {
		goto C
	}
	eO = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(eO)+84))
	if -1 < cz {
		goto af
	}
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if eP&64 == 0 {
		goto af
	}
	cA = 1
	if e == f {
		X = cA
		goto g
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if a1 == 0 {
		goto a3
	}
	cB = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	if 1 <= cB {
		goto a4
	}
	cF = 0
a5:
	ar = cF
B:
	cN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cN {
		goto ag
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cO
	if cO != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ag:
	if y == 0 {
		goto ah
	}
	eY = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if eY == q {
		goto ah
	}
	eZ = m.Env.PyException_SetTraceback(m, y, q)
	a = m.M
ah:
	as = *(*int32)(unsafe.Add(a, uint32(E)+88))
	*(*int32)(unsafe.Add(a, uint32(E)+88)) = y
	if as == 0 {
		goto D
	}
	cP = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cP {
		goto D
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cQ
	if cQ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
D:
	if e == 0 {
		goto E
	}
	cR = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cR {
		goto E
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cS
	if cS != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
E:
	if q == 0 {
		goto F
	}
	cT = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cT {
		goto F
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cU
	if cU != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
F:
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = P
	if ar != 0 {
		goto a6
	}
	u = P
	v = 349
	goto a
aJ:
	bZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bZ == 0 {
		goto a7
	}
	ev = m.G15
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ex = m.Env.PyErr_GivenExceptionMatches(m, bZ, ew)
	a = m.M
	if ex == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a7:
	aX = Fn1230(m, aW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aX
	if aX == 0 {
		goto e
	}
	x = aX
	goto aL
aM:
	am = *(*int32)(unsafe.Add(a, uint32(x)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = am
	an = *(*int32)(unsafe.Add(a, uint32(x)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < b0 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = b0 + 1
a8:
	b1 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < b1 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = b1 + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = an
	b2 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < b2 {
		goto ai
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = b3
	if b3 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ai:
	V = an
	b4 = 2
	K = am
	b5 = b + 72
	goto aN
aO:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ao == 0 {
		goto e
	}
	co = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < co {
		goto e
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cp
	if cp != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	goto e
a1:
	L = *(*int32)(unsafe.Add(a, uint32(y)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = L
	ct = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ct {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ct + 1
ba:
	N = *(*int32)(unsafe.Add(a, uint32(y)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = N
	if N == 0 {
		q = 0
		e = L
		goto A
	}
	cu = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cu {
		q = N
		e = L
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = cu + 1
	q = N
	e = L
	goto A
a2:
	cx = m.Env.PyErr_Occurred(m)
	a = m.M
	if cx == 0 {
		goto bb
	}
	eI = m.G15
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	eK = m.Env.PyErr_GivenExceptionMatches(m, cx, eJ)
	a = m.M
	if eK == 0 {
		goto ad
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bb:
	cy = Fn1230(m, a0)
	a = m.M
	if cy == 0 {
		goto ad
	}
	f = cy
	goto ae
C:
	eX = m.Env.PyErr_GivenExceptionMatches(m, e, f)
	a = m.M
	ar = eX
	goto B
af:
	if cz&67108864 == 0 {
		goto C
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 1 <= a5 {
		goto bc
	}
	bb = 0
aj:
	ar = bb
	goto B
g:
	cF = X
	goto a5
a3:
	a4 = e
bd:
	if a4 == 0 {
		goto be
	}
	cE = *(*int32)(unsafe.Add(a, uint32(a4)+128))
	if cE != f {
		a4 = cE
		goto bd
	}
	X = cA
	goto g
a4:
	a2 = a1 + 16
	a3 = cB + -1
bf:
	cC = *(*int32)(unsafe.Add(a, uint32(a2)))
	cD = base.B2i32(cC == f)
	if cC == f {
		X = cD
		goto g
	}
	if a3 != 0 {
		a2 = a2 + 4
		a3 = a3 + -1
		goto bf
	}
	X = cD
	goto g
be:
	eQ = m.G18
	X = base.B2i32(f == eQ)
	goto g
bc:
	a6 = f + 16
	cG = a5
bg:
	eR = *(*int32)(unsafe.Add(a, uint32(a6)))
	if e == eR {
		goto bh
	}
	cH = cG + -1
	if cH != 0 {
		a6 = a6 + 4
		cG = cH
		goto bg
	}
	a7 = 0
bi:
	O = *(*int32)(unsafe.Add(a, uint32(f+16+a7<<2)))
	eS = *(*int32)(unsafe.Add(a, uint32(O)+4))
	eT = *(*int32)(unsafe.Add(a, uint32(eS)+84))
	if -1 < eT {
		goto h
	}
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(O)+87)))
	if eU&64 == 0 {
		goto h
	}
	aq = 1
	if e == O {
		Y = aq
		goto i
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if a8 == 0 {
		goto bj
	}
	cI = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	if cI < 1 {
		goto h
	}
	a9 = a8 + 16
	cJ = cI
bk:
	eV = *(*int32)(unsafe.Add(a, uint32(a9)))
	if eV == O {
		Y = aq
		goto i
	}
	cK = cJ + -1
	if cK == 0 {
		goto h
	}
	a9 = a9 + 4
	cJ = cK
	goto bk
bh:
	bb = 1
	goto aj
i:
	bb = Y
	goto aj
bl:
	Y = 0
	goto i
h:
	cM = a7 + 1
	if cM != a5 {
		a7 = cM
		goto bi
	}
	goto bl
bj:
	ba = e
bm:
	if ba == 0 {
		goto bn
	}
	cL = *(*int32)(unsafe.Add(a, uint32(ba)+128))
	if cL != O {
		ba = cL
		goto bm
	}
	Y = aq
	goto i
bn:
	eW = m.G18
	if O == eW {
		Y = aq
		goto i
	}
	goto h
a6:
	at = m.G1
	Fn1227(m, at+24239, 349, at+1069)
	a = m.M
	Fn1364(m, E, b+84, b+88, b+92)
	a = m.M
	e0 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[1])))
	bc = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[6])))
	e1 = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, e0, bc, e1)
	a = m.M
	if Z == 0 {
		goto bo
	}
	cV = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cV {
		s = Z
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = cV + 1
	s = Z
	goto y
bo:
	cW = m.Env.PyErr_Occurred(m)
	a = m.M
	if cW == 0 {
		goto ak
	}
	e2 = m.G15
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	e4 = m.Env.PyErr_GivenExceptionMatches(m, cW, e3)
	a = m.M
	if e4 != 0 {
		goto bp
	}
	u = P
	v = 351
	goto a
ak:
	cX = Fn1230(m, bc)
	a = m.M
	if cX != 0 {
		s = cX
		goto y
	}
	u = P
	v = 351
	goto a
bp:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ak
aS:
	dk = *(*int32)(unsafe.Add(a, uint32(d)))
	if dk <= 1073741823 {
		goto bq
	}
	C = d
	goto f
aT:
	fa = m.Env.PyObject_GetAttr(m, z, c5)
	a = m.M
	r = fa
	goto aU
aV:
	Q = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Q
	aa = *(*int32)(unsafe.Add(a, uint32(r)+8))
	c9 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < c9 {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = c9 + 1
br:
	da = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < da {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = da + 1
bs:
	be = 1
	bf = b + 72
	db = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < db {
		au = Q
		G = aa
		av = be
		aw = bf
		goto u
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dc
	if dc != 0 {
		au = Q
		G = aa
		av = be
		aw = bf
		goto u
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	au = Q
	G = aa
	av = be
	aw = bf
	goto u
bq:
	bj = dk + 1
	aB = d
	goto N
aY:
	fi = m.Env.PyObject_GetAttr(m, s, dl)
	a = m.M
	t = fi
	goto aZ
a0:
	dn = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dn {
		goto al
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = do
	if do != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
al:
	fj = *(*int32)(unsafe.Add(a, uint32(t)+4))
	fk = m.G28
	if fj == fk {
		goto bt
	}
	A = 0
	H = t
	ax = aS
	ay = -2147483648
G:
	dt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dt
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	af = Fn1223(m, H, ax, ay)
	a = m.M
	if A == dt {
		goto H
	}
	du = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < du {
		goto H
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dv
	if dv != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
H:
	dw = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dw {
		goto am
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dx
	if dx != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
am:
	ag = 0
	if af == ag {
		u = ag
		v = ac
		goto a
	}
	dy = 0
	Fn1264(m, af, dy, dy)
	a = m.M
	dz = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dz {
		u = ag
		v = ac
		goto a
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dA
	if dA != 0 {
		u = ag
		v = ac
		goto a
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	u = ag
	v = ac
	goto a
bt:
	ad = *(*int32)(unsafe.Add(a, uint32(t)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(t)+12))
	dp = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dp {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = dp + 1
bu:
	dq = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dq {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = dq + 1
bv:
	bh = 1
	bi = b + 72
	dr = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dr {
		A = ae
		H = ad
		ax = bi
		ay = bh
		goto G
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ds
	if ds != 0 {
		A = ae
		H = ad
		ax = bi
		ay = bh
		goto G
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	A = ae
	H = ad
	ax = bi
	ay = bh
	goto G
}
func Fn3286(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fJ, b, a2, fK, a3, a4, bR, a5, bS, a6, bT, a7, bU, fL, fM, bV int32
	var fN, bW, fO, bX, ae, fP, a8, fQ, a9, fR, aw, bY, ba, bb, bZ, bc int32
	var b0, bd, b1, fS, b2, fT, b3, af, fU, b4, b5, fV, fW, fX, J, ax int32
	var be, d, b6, ay, fY, bf, K, fZ, b7, bg, b8, bh, b9, f0, X, v int32
	var w, f1, ca, f2, cb, f3, f4, k, cc, f5, f6, l, cd, ce, cf, cg int32
	var ch, ci, cj, f7, f8, f9, ga, c, ck, cl, cm, cn, bi, co, cp, cq int32
	var cr, cs, ct, gb, cu, gc, cv, gd, cw, cx, cy, cz, cA, bj, cB, ge int32
	var az, L, C, gf, cC, gg, gh, gi, gj, gk, bk, cD, bl, cE, gl, cF int32
	var bm, cG, gm, gn, bn, bo, ag, gp, gq, gr, bp, q, gs, x, aA, cH int32
	var aB, cI, bq, cJ, gt, gu, gv, gw, gx, gy, gz, br, gA, gB, cK, cL int32
	var cM, cN, gC, gD, cO, gE, bs, cP, gF, gG, bt, gH, D, cQ, bu, cR int32
	var cS, bv, cT, gI, bw, gJ, ah, cU, cV, gK, gL, gM, cW, bx, cX, ai int32
	var h, by, cY, cZ, gN, gO, gP, gQ, c0, c1, c2, N, c3, gR, c4, gS int32
	var c5, gT, gU, n, aj, bz, r, c6, c7, gV, bA, gW, ak, c8, c9, gX int32
	var gY, gZ, da, bB, al, i, bC, db, dc, g0, g1, g2, g3, dd, de, df int32
	var O, dg, g4, dh, g5, di, g6, g7, o, am, bD, t, dj, E, dk, dl int32
	var dm, dn, do, bE, g8, bF, P, g9, dp, bG, dq, bH, dr, ha, Y, y int32
	var z, hb, ds, hc, dt, hd, he, j, du, hf, dv, hg, dw, hh, hi, Q int32
	var hj, hk, an, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ int32
	var dK, dL, dM, dN, A, hl, dO, hm, dP, hn, ho, R, dQ, dR, dS, dT int32
	var dU, hp, F, dV, hq, hr, u, dW, dX, dY, dZ, d0, d1, hs, d2, ht int32
	var d3, hu, hv, S, bI, hw, d4, hx, d5, hy, hz, T, hA, d6, d7, d8 int32
	var d9, Z, ea, eb, aa, aC, ec, ed, ee, ef, eg, aD, eh, ei, aE, ej int32
	var ek, el, aF, em, en, eo, U, hB, hC, hD, ep, hE, eq, er, es, aG int32
	var bJ, hF, hG, hH, et, eu, hI, hJ, s, aH, ev, ew, ex, ey, ez, eA int32
	var hK, hL, ao, eB, bK, eC, eD, eE, eF, eG, eH, eI, ab, aI, aJ, hM int32
	var hN, aK, eJ, eK, eL, eM, eN, eO, bL, V, eP, aL, eQ, eR, eS, eT int32
	var eU, eV, G, bM, eW, eX, bN, hO, hP, eY, eZ, e0, hQ, ac, e1, hR int32
	var e2, e3, B, e4, aM, e5, e6, e7, e8, e9, fa, fb, e, f, g, fc int32
	var ap, aq, ar, as, fd, fe, W, ad, at, aN, ff, fg, aO, fh, fi, aP int32
	var fj, fk, aQ, fl, fm, fn, hS, bO, aR, bP, aS, fo, H, p, I, fp int32
	var fq, aT, fr, fs, aU, ft, fu, aV, fv, fw, aW, fx, fy, bQ, aX, hT int32
	var hU, hV, aY, fz, fA, aZ, fB, fC, a0, fD, fE, a1, fF, fG, fH, au int32
	var av int32
	var fI, hW, hX int64
	_, _, _, _ = fU, fX, hN, hV
	fJ = m.G0
	b = fJ - 144
	m.G0 = b
	fI = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fI
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fI
	a2 = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fK
	hW = *(*int64)(unsafe.Add(a, uint32(a2)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(a2)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hX
	if l3 == 0 {
		goto Z
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a3 < 0 {
		goto n
	}
	if a3 == 0 {
		goto Z
	}
	switch l2 {
	case 0:
		goto aa
	case 1:
		goto ab
	case 2:
		goto ac
	case 3:
		goto ad
	case 4:
		goto aV
	default:
	}
aW:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	af = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = af + 2830
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = af + 18628
	fU = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto aX
	}
	b4 = af + 4318
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b4
	if l2 < 3 {
		goto aZ
	}
	b5 = 4
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b5
	fV = m.G13
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	fX = m.Env.PyErr_Format(m, fW, af+88888, b)
	a = m.M
h:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aZ == 0 {
		goto o
	}
	fB = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fB {
		goto o
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fC
	if fC != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
o:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if a0 == 0 {
		goto p
	}
	fD = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fD {
		goto p
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fE
	if fE != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
p:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if a1 == 0 {
		goto q
	}
	fF = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fF {
		goto q
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = fG
	if fG != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
q:
	fH = m.G1
	Fn3185(m, fH+2767, 361, fH+1049)
	a = m.M
	au = 0
	av = b
i:
	m.G0 = av + 144
	return au
n:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aY == 0 {
		goto h
	}
	fz = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fz {
		goto h
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = fA
	if fA != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	goto h
r:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bQ
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	aX = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aX + 2830
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aX + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aX + 18628
	hT = m.G13
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	hV = m.Env.PyErr_Format(m, hU, aX+88888, b+32)
	a = m.M
	goto n
f:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+104))
	be = *(*int32)(unsafe.Add(a, uint32(b)+100))
	d = *(*int32)(unsafe.Add(a, uint32(b)+96))
	b6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b6
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = b6
	ay = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fY = *(*int32)(unsafe.Add(a, uint32(ay)+92))
	bf = fY
a1:
	K = *(*int32)(unsafe.Add(a, uint32(bf)))
	if K == 0 {
		goto a2
	}
	fZ = m.G5
	if K != fZ {
		goto a3
	}
a2:
	b7 = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	if b7 != 0 {
		bf = b7
		goto a1
	}
	bg = 0
	X = bg
	v = bg
	w = bg
a4:
	f1 = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[13])))
	f2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(f2)+72))
	if cb == 0 {
		goto a5
	}
	f3 = m.T0[cb].(func(*base.Module, int32, int32) int32)(m, d, ca)
	a = m.M
	k = f3
a6:
	if k != 0 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
j:
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bj
	cB = *(*int32)(unsafe.Add(a, uint32(ay)+88))
	ge = m.G46
	az = 363
	if cB == bj {
		B = az
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(cB)+4))
	C = *(*int32)(unsafe.Add(a, uint32(ge)))
	if L == C {
		goto s
	}
	gf = *(*int32)(unsafe.Add(a, uint32(C)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(gf)+84))
	if cC&67108864 == 0 {
		goto a8
	}
	gg = Fn3226(m, L, C)
	a = m.M
	bn = gg
ae:
	if bn == 0 {
		B = az
		goto b
	}
s:
	bo = m.G1
	Fn3185(m, bo+2767, 363, bo+1049)
	a = m.M
	Fn3228(m, ay, b+132, b+136, b+140)
	a = m.M
	ag = m.Env.PyObject_Repr(m, be)
	a = m.M
	if ag != 0 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
t:
	B = 365
b:
	e4 = *(*int32)(unsafe.Add(a, uint32(ay)+92))
	aM = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = X
	if aM == 0 {
		goto u
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < e5 {
		goto u
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = e6
	if e6 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
u:
	if v == 0 {
		goto v
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < e7 {
		goto v
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = e8
	if e8 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
v:
	e9 = 0
	if w == e9 {
		goto w
	}
	fa = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fa {
		goto w
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fb
	if fb != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
w:
	e = 0
	f = e9
	g = B
a:
	fc = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if fc == 0 {
		W = e
		ad = f
		at = g
		goto k
	}
	ap = fc
	aq = e
	ar = f
	as = g
af:
	fd = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fd {
		W = aq
		ad = ar
		at = as
		goto k
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fe
	if fe != 0 {
		W = aq
		ad = ar
		at = as
		goto k
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	W = aq
	ad = ar
	at = as
k:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aN == 0 {
		goto x
	}
	ff = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ff {
		goto x
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = fg
	if fg != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
x:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aO == 0 {
		goto y
	}
	fh = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fh {
		goto y
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = fi
	if fi != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
y:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aP == 0 {
		goto z
	}
	fj = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < fj {
		goto z
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = fk
	if fk != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
z:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aQ == 0 {
		goto A
	}
	fl = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fl {
		goto A
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fm
	if fm != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
A:
	fn = m.G1
	Fn3185(m, fn+2767, at, fn+1049)
	a = m.M
	if W != 0 {
		goto ba
	}
	H = 0
	p = b
	I = ad
l:
	if I == 0 {
		goto B
	}
	fp = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fp {
		goto B
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fq
	if fq != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
B:
	aT = *(*int32)(unsafe.Add(a, uint32(p)+96))
	if aT == 0 {
		goto C
	}
	fr = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fr {
		goto C
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = fs
	if fs != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
C:
	aU = *(*int32)(unsafe.Add(a, uint32(p)+100))
	if aU == 0 {
		goto D
	}
	ft = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < ft {
		goto D
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = fu
	if fu != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
D:
	aV = *(*int32)(unsafe.Add(a, uint32(p)+104))
	if aV == 0 {
		goto E
	}
	fv = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < fv {
		goto E
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = fw
	if fw != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
E:
	aW = *(*int32)(unsafe.Add(a, uint32(p)+108))
	if aW == 0 {
		au = H
		av = p
		goto i
	}
	fx = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < fx {
		au = H
		av = p
		goto i
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = fy
	if fy != 0 {
		au = H
		av = p
		goto i
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
	au = H
	av = p
	goto i
Z:
	switch l2 + -3 {
	case 0:
		ba = 0
		goto ag
	case 1:
		goto bb
	default:
		goto aW
	}
aa:
	fL = m.G1
	fM = Fn3225(m, l3, l1+l2<<2, b+64, b+96, l2, a3, fL+2830)
	a = m.M
	if fM < 0 {
		goto n
	}
	bV = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bV != 0 {
		ae = bV
		goto bc
	}
	fN = m.G5
	bW = *(*int32)(unsafe.Add(a, uint32(fN)))
	if 1073741823 < bW {
		goto bd
	}
	fO = m.G5
	*(*int32)(unsafe.Add(a, uint32(fO))) = bW + 1
bd:
	bX = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bX
	ae = bX
bc:
	if 2 < uint32(l2) {
		J = ae
		goto f
	}
	fP = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if fP != 0 {
		goto be
	}
	bQ = l2
	goto r
ab:
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bU = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < bU {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = bU + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a7
	goto aa
ac:
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < bT {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = bT + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a6
	goto ab
ad:
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < bS {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = bS + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a5
	goto ac
aV:
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bR = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < bR {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = bR + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a4
	goto ad
be:
	a8 = l2 + 1
	if a8 == 3 {
		J = ae
		goto f
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(b+96+a8<<2)))
	if fQ == 0 {
		bQ = a8
		goto r
	}
	a9 = l2 + 2
	if a9 == 3 {
		J = ae
		goto f
	}
	fR = *(*int32)(unsafe.Add(a, uint32(b+96+a9<<2)))
	if fR == 0 {
		bQ = a9
		goto r
	}
	J = ae
	goto f
ag:
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < bZ {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = bZ + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < b0 {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = b0 + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(l1)))
	b1 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < b1 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = b1 + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bd
	if ba != 0 {
		J = ba
		goto f
	}
	fS = m.G5
	b2 = *(*int32)(unsafe.Add(a, uint32(fS)))
	if 1073741823 < b2 {
		goto bm
	}
	fT = m.G5
	*(*int32)(unsafe.Add(a, uint32(fT))) = b2 + 1
bm:
	b3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b3
	J = b3
	goto f
bb:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bY = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bY {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bY + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aw
	ba = aw
	goto ag
aX:
	b4 = af + 5029
	goto aY
aZ:
	b5 = 3
	goto a0
a3:
	b8 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < b8 {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = b8 + 1
bo:
	bh = *(*int32)(unsafe.Add(a, uint32(K)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < b9 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = b9 + 1
bp:
	f0 = m.Env.PyException_GetTraceback(m, K)
	a = m.M
	X = K
	v = bh
	w = f0
	goto a4
a5:
	f4 = m.Env.PyObject_GetAttr(m, d, ca)
	a = m.M
	k = f4
	goto a6
ah:
	if 1073741823 < bP {
		H = aR
		p = b
		I = aS
		goto l
	}
	fo = bP + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = fo
	if fo != 0 {
		H = aR
		p = b
		I = aS
		goto l
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
	H = aR
	p = b
	I = aS
	goto l
g:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+124))
	eW = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < eW {
		goto ai
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = eX
	if eX != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
ai:
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = G
	hO = m.G46
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	eY = Fn3178(m, hP, b+68, -2147483647, bN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = eY
	eZ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eZ {
		ac = eY
		goto bq
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = e0
	if e0 != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
br:
	hQ = *(*int32)(unsafe.Add(a, uint32(b)+128))
	ac = hQ
bq:
	e1 = 365
	if ac == 0 {
		B = e1
		goto b
	}
	hR = m.G5
	Fn3229(m, ac, hR)
	a = m.M
	e2 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < e2 {
		goto aj
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = e3
	if e3 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	B = e1
	goto b
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = D
	if D != 0 {
		goto bs
	}
	W = c
	ad = 0
	at = 368
	goto k
bt:
	gH = m.Env.PyObject_GetAttr(m, c, cu)
	a = m.M
	D = gH
	goto ak
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = d
	cc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cc {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cc + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = be
	f5 = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	l = m.Env.PyObject_VectorcallMethod(m, f6, b+64, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = l
	cd = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cd {
		goto al
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ce
	if ce != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
al:
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cf
	if l == cf {
		goto am
	}
	cg = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+52))
	ci = *(*int32)(unsafe.Add(a, uint32(cg)+56))
	if ci == 0 {
		goto an
	}
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	if cj == 0 {
		goto an
	}
	f7 = m.T0[cj].(func(*base.Module, int32, int32) int32)(m, k, l)
	a = m.M
	c = f7
ao:
	if c == 0 {
		goto am
	}
	ck = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ck {
		goto ap
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cl
	if cl != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	cm = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cm {
		goto aq
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cn
	if cn != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aq:
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bi
	if v == bi {
		goto F
	}
	co = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < co {
		goto F
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cp
	if cp != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
F:
	if X == 0 {
		goto G
	}
	cq = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cq {
		goto G
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cr
	if cr != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
G:
	if w == 0 {
		goto H
	}
	cs = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cs {
		goto H
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ct
	if ct != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
H:
	gb = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[15])))
	gc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(gc)+72))
	if cv == 0 {
		goto bt
	}
	gd = m.T0[cv].(func(*base.Module, int32, int32) int32)(m, c, cu)
	a = m.M
	D = gd
	goto ak
am:
	cw = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cw {
		goto ar
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cx
	if cx != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ar:
	cy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cy
	if l == cy {
		goto j
	}
	cz = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cz {
		goto j
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cA
	if cA != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto j
an:
	if ch == 0 {
		goto bv
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(ch)+12))
	if f8 != 0 {
		f9 = Fn3250(m, k, l)
		a = m.M
		c = f9
		goto ao
	}
bv:
	ga = Fn3251(m, k, l)
	a = m.M
	c = ga
	goto ao
a8:
	gh = *(*int32)(unsafe.Add(a, uint32(L)+4))
	gi = *(*int32)(unsafe.Add(a, uint32(gh)+84))
	if -1 < gi {
		goto m
	}
	if -1 < cC {
		goto m
	}
	gj = *(*int32)(unsafe.Add(a, uint32(L)+84))
	if gj&1073741824 == 0 {
		goto m
	}
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(C)+87)))
	if gk&64 == 0 {
		goto m
	}
	bk = *(*int32)(unsafe.Add(a, uint32(L)+172))
	if bk == 0 {
		goto bw
	}
	cD = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	if cD < 1 {
		B = az
		goto b
	}
	bl = bk + 16
	cE = cD
bx:
	gl = *(*int32)(unsafe.Add(a, uint32(bl)))
	if gl == C {
		goto s
	}
	cF = cE + -1
	if cF == 0 {
		B = az
		goto b
	}
	bl = bl + 4
	cE = cF
	goto bx
m:
	gn = m.Env.PyErr_GivenExceptionMatches(m, L, C)
	a = m.M
	bn = gn
	goto ae
bw:
	bm = L
by:
	if bm == 0 {
		goto bz
	}
	cG = *(*int32)(unsafe.Add(a, uint32(bm)+128))
	if cG != C {
		bm = cG
		goto by
	}
	goto s
bz:
	gm = m.G18
	bn = base.B2i32(C == gm)
	goto ae
a9:
	gp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[16])))
	gq = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	gr = m.G10
	if gq != gr {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ag
	q = ag
bB:
	gs = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[17])))
	aA = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if aA != 0 {
		goto bC
	}
	cH = *(*int32)(unsafe.Add(a, uint32(x)))
	if cH < 1073741824 {
		bq = x
		cJ = cH
		goto as
	}
	G = x
	goto g
bA:
	bp = Fn3287(m, ag, gp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bp
	if bp == 0 {
		goto t
	}
	q = bp
	goto bB
bD:
	if aA <= aB^2147483647 {
		goto bE
	}
	gt = m.G1
	gu = m.G23
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	m.Env.PyErr_SetString(m, gv, gt+10099)
	a = m.M
	goto t
as:
	*(*int32)(unsafe.Add(a, uint32(bq))) = cJ + 1
	G = bq
	goto g
bC:
	aB = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if aB != 0 {
		goto bD
	}
	cI = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741824 <= cI {
		G = q
		goto g
	}
	bq = q
	cJ = cI
	goto as
bE:
	if q == x {
		goto c
	}
	gw = *(*int32)(unsafe.Add(a, uint32(q)))
	if gw != 1 {
		goto c
	}
	gx = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if gx != -1 {
		goto c
	}
	gy = *(*int32)(unsafe.Add(a, uint32(q)+4))
	gz = m.G10
	if gy != gz {
		goto c
	}
	br = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if br&3 != 0 {
		goto c
	}
	gA = *(*int32)(unsafe.Add(a, uint32(x)+4))
	gB = m.G10
	if gA != gB {
		goto c
	}
	cK = *(*int32)(unsafe.Add(a, uint32(x)+16))
	cL = 2
	cM = 7
	if uint32(int32(uint32(br)>>(uint(cL)%32))&cM) < uint32(int32(uint32(cK)>>(uint(cL)%32))&cM) {
		goto c
	}
	if br&64 == 0 {
		goto bF
	}
	if cK&64 == 0 {
		goto c
	}
bF:
	cN = 365
	gC = m.Env.PyUnicode_Resize(m, b+124, aB+aA)
	a = m.M
	if gC != 0 {
		B = cN
		goto b
	}
	gD = *(*int32)(unsafe.Add(a, uint32(b)+124))
	cO = 0
	gE = m.Env.PyUnicode_CopyCharacters(m, gD, aA, x, cO, aB)
	a = m.M
	if gE < cO {
		B = cN
		goto b
	}
	bs = *(*int32)(unsafe.Add(a, uint32(b)+124))
	cP = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < cP {
		G = bs
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = cP + 1
	gF = *(*int32)(unsafe.Add(a, uint32(b)+124))
	bt = gF
bG:
	if bt != 0 {
		G = bt
		goto g
	}
	goto t
c:
	gG = m.Env.PyUnicode_Concat(m, q, x)
	a = m.M
	bt = gG
	goto bG
bs:
	cQ = 0
	bu = Fn3269(m, ax, D)
	a = m.M
	if !(cQ <= bu) {
		ap = D
		aq = c
		ar = cQ
		as = 368
		goto af
	}
	cR = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cR {
		goto at
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cS
	if cS != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
at:
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bv
	if bu == bv {
		A = bv
		goto au
	}
	cT = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[18])))
	bw = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[19])))
	gJ = *(*int32)(unsafe.Add(a, uint32(bw)+12))
	ah = m.Env.X_PyDict_GetItem_KnownHash(m, gI, bw, gJ)
	a = m.M
	if ah == 0 {
		goto bH
	}
	cU = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cU {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = cU + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ah
	ai = ah
bJ:
	h = Fn3265(m, ax, ai)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = h
	by = 369
	if h != 0 {
		goto bK
	}
	e = c
	f = 0
	g = by
	goto a
I:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aC == 0 {
		goto J
	}
	ec = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ec {
		goto J
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = ed
	if ed != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
J:
	ee = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ee
	if aa == ee {
		goto K
	}
	ef = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ef {
		goto K
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = eg
	if eg != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
K:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aD == 0 {
		goto L
	}
	eh = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eh {
		goto L
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = ei
	if ei != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
L:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aE == 0 {
		goto M
	}
	ej = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < ej {
		goto M
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = ek
	if ek != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
M:
	el = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = el
	aF = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aF == el {
		goto N
	}
	em = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < em {
		goto N
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = en
	if en != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
N:
	eo = m.G1
	Fn3185(m, eo+2767, 372, eo+1049)
	a = m.M
	Fn3228(m, bE, b+128, b+140, b+136)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if U != 0 {
		goto bL
	}
	hB = m.G1
	hC = m.G6
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	m.Env.PyErr_SetString(m, hD, hB+36336)
	a = m.M
	V = 374
O:
	eP = *(*int32)(unsafe.Add(a, uint32(bE)+92))
	aL = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = Y
	if aL == 0 {
		goto P
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < eQ {
		goto P
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = eR
	if eR != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
P:
	if y == 0 {
		goto Q
	}
	eS = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eS {
		goto Q
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eT
	if eT != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
Q:
	if z != 0 {
		goto bM
	}
	e = c
	f = E
	g = V
	goto a
au:
	hl = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[20])))
	hm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dP = *(*int32)(unsafe.Add(a, uint32(hm)+72))
	if dP == 0 {
		goto bN
	}
	hn = m.T0[dP].(func(*base.Module, int32, int32) int32)(m, c, dO)
	a = m.M
	R = hn
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = R
	dQ = 377
	if R == 0 {
		e = c
		f = A
		g = dQ
		goto a
	}
	dR = Fn3269(m, J, R)
	a = m.M
	if dR < 0 {
		e = c
		f = A
		g = dQ
		goto a
	}
	dS = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dS {
		goto av
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dT
	if dT != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
av:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	if dR|bu != 0 {
		goto bP
	}
	Z = c
bQ:
	ea = *(*int32)(unsafe.Add(a, uint32(Z)))
	if ea <= 1073741823 {
		goto bR
	}
	H = Z
	p = b
	I = A
	goto l
bH:
	cV = m.Env.PyErr_Occurred(m)
	a = m.M
	if cV == 0 {
		goto aw
	}
	gK = m.G15
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	gM = m.Env.PyErr_GivenExceptionMatches(m, cV, gL)
	a = m.M
	if gM != 0 {
		goto bS
	}
	cW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cW
	cX = cW
bT:
	e = c
	f = cX
	g = 369
	goto a
aw:
	bx = Fn3191(m, bw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bx
	if bx != 0 {
		ai = bx
		goto bJ
	}
	cX = 0
	goto bT
bS:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aw
bK:
	cY = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cY {
		goto ax
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cZ
	if cZ != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	gN = m.G11
	if h == gN {
		goto ay
	}
	gO = m.G12
	if h == gO {
		goto ay
	}
	gP = m.G5
	if h != gP {
		goto bU
	}
ay:
	gQ = m.G11
	c2 = base.B2i32(h == gQ)
bV:
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	if c2 == 0 {
		goto bW
	}
	if 1073741823 < N {
		goto az
	}
	c3 = N + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = c3
	if c3 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
az:
	gR = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[21])))
	gS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(gS)+72))
	if c5 == 0 {
		goto bX
	}
	gT = m.T0[c5].(func(*base.Module, int32, int32) int32)(m, d, c4)
	a = m.M
	n = gT
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = n
	if n != 0 {
		goto bZ
	}
	e = c
	f = 0
	g = by
	goto a
bU:
	c0 = 0
	c1 = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if c1 < c0 {
		e = c
		f = c0
		g = by
		goto a
	}
	c2 = c1
	goto bV
d:
	c6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c6
	c7 = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[18])))
	bA = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[22])))
	gW = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	ak = m.Env.X_PyDict_GetItem_KnownHash(m, gV, bA, gW)
	a = m.M
	if ak == c6 {
		goto b0
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < c8 {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = c8 + 1
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ak
	al = ak
b2:
	i = Fn3265(m, ax, al)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = i
	bC = 370
	if i != 0 {
		goto b3
	}
	e = c
	f = 0
	g = bC
	goto a
aA:
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
	r = bz
	goto d
bZ:
	aj = *(*int32)(unsafe.Add(a, uint32(n)))
	if aj < 1073741824 {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = n
	r = n
	goto d
bW:
	if N < 1073741824 {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = h
	r = h
	goto d
bX:
	gU = m.Env.PyObject_GetAttr(m, d, c4)
	a = m.M
	n = gU
	goto bY
b5:
	*(*int32)(unsafe.Add(a, uint32(h))) = N + 1
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = h
	if N == 1073741823 {
		r = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = N
	if N == 0 {
		bz = h
		goto aA
	}
	r = h
	goto d
b4:
	*(*int32)(unsafe.Add(a, uint32(n))) = aj + 1
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = n
	if aj == 1073741823 {
		r = n
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aj
	if aj != 0 {
		r = n
		goto d
	}
	bz = n
	goto aA
b0:
	c9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c9 == 0 {
		goto aB
	}
	gX = m.G15
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	gZ = m.Env.PyErr_GivenExceptionMatches(m, c9, gY)
	a = m.M
	if gZ != 0 {
		goto b6
	}
	da = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = da
	e = c
	f = da
	g = 370
	goto a
aB:
	bB = Fn3191(m, bA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bB
	if bB != 0 {
		al = bB
		goto b2
	}
	e = c
	f = 0
	g = 370
	goto a
b6:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aB
b3:
	db = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < db {
		goto aC
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dc
	if dc != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	g0 = m.G11
	if i == g0 {
		goto aD
	}
	g1 = m.G12
	if i == g1 {
		goto aD
	}
	g2 = m.G5
	if i != g2 {
		goto b7
	}
aD:
	g3 = m.G11
	df = base.B2i32(i == g3)
b8:
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if df == 0 {
		goto b9
	}
	if 1073741823 < O {
		goto aE
	}
	dg = O + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dg
	if dg != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aE:
	g4 = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[23])))
	g5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	di = *(*int32)(unsafe.Add(a, uint32(g5)+72))
	if di == 0 {
		goto ca
	}
	g6 = m.T0[di].(func(*base.Module, int32, int32) int32)(m, d, dh)
	a = m.M
	o = g6
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = o
	if o != 0 {
		goto cc
	}
	e = c
	f = 0
	g = bC
	goto a
b7:
	dd = 0
	de = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if de < dd {
		e = c
		f = dd
		g = bC
		goto a
	}
	df = de
	goto b8
e:
	dj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dj
	E = Fn3264(m, r, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = E
	if E != 0 {
		goto cd
	}
	ap = r
	aq = c
	ar = dj
	as = 370
	goto af
aF:
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
	t = bD
	goto e
cc:
	am = *(*int32)(unsafe.Add(a, uint32(o)))
	if am < 1073741824 {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = o
	t = o
	goto e
b9:
	if O < 1073741824 {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = i
	t = i
	goto e
ca:
	g7 = m.Env.PyObject_GetAttr(m, d, dh)
	a = m.M
	o = g7
	goto cb
cf:
	*(*int32)(unsafe.Add(a, uint32(i))) = O + 1
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = i
	if O == 1073741823 {
		t = i
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = O
	if O == 0 {
		bD = i
		goto aF
	}
	t = i
	goto e
ce:
	*(*int32)(unsafe.Add(a, uint32(o))) = am + 1
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = o
	if am == 1073741823 {
		t = o
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = am
	if am != 0 {
		t = o
		goto e
	}
	bD = o
	goto aF
cd:
	dk = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dk {
		goto aG
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dl
	if dl != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	dm = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dm {
		goto aH
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dn
	if dn != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aH:
	do = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = do
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = do
	bE = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	g8 = *(*int32)(unsafe.Add(a, uint32(bE)+92))
	bF = g8
cg:
	P = *(*int32)(unsafe.Add(a, uint32(bF)))
	if P == 0 {
		goto ch
	}
	g9 = m.G5
	if P != g9 {
		goto ci
	}
ch:
	dp = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	if dp != 0 {
		bF = dp
		goto cg
	}
	bG = 0
	Y = bG
	y = bG
	z = bG
cj:
	hb = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[24])))
	hc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(hc)+72))
	if dt == 0 {
		goto ck
	}
	hd = m.T0[dt].(func(*base.Module, int32, int32) int32)(m, d, ds)
	a = m.M
	j = hd
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = j
	if j != 0 {
		goto cm
	}
	aa = 0
	goto I
ci:
	dq = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dq {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = dq + 1
cn:
	bH = *(*int32)(unsafe.Add(a, uint32(P)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < dr {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = dr + 1
co:
	ha = m.Env.PyException_GetTraceback(m, P)
	a = m.M
	Y = P
	y = bH
	z = ha
	goto cj
ck:
	he = m.Env.PyObject_GetAttr(m, d, ds)
	a = m.M
	j = he
	goto cl
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = j
	du = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < du {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = du + 1
cp:
	hf = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[25])))
	hg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dw = *(*int32)(unsafe.Add(a, uint32(hg)+72))
	if dw == 0 {
		goto cq
	}
	hh = m.T0[dw].(func(*base.Module, int32, int32) int32)(m, c, dv)
	a = m.M
	Q = hh
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = Q
	if Q != 0 {
		goto cs
	}
	aa = j
	goto I
cq:
	hi = m.Env.PyObject_GetAttr(m, c, dv)
	a = m.M
	Q = hi
	goto cr
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Q
	hj = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	an = m.Env.PyObject_VectorcallMethod(m, hk, b+64, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = an
	dx = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dx {
		goto aI
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dy
	if dy != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	dz = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dz {
		goto aJ
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dA
	if dA != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aJ:
	dB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dC {
		goto aK
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dD
	if dD != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aK:
	dE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dE
	if an == dE {
		aa = dB
		goto I
	}
	dF = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dF {
		goto aL
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dG
	if dG != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aL:
	dH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dH
	if y == dH {
		goto R
	}
	dI = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dI {
		goto R
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dJ
	if dJ != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
R:
	if Y == 0 {
		goto S
	}
	dK = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dK {
		goto S
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dL
	if dL != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
S:
	if z == 0 {
		goto T
	}
	dM = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dM {
		goto T
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dN
	if dN != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
T:
	A = E
	goto au
bN:
	ho = m.Env.PyObject_GetAttr(m, c, dO)
	a = m.M
	R = ho
	goto bO
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c
	dU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dU {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dU + 1
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	hp = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = F
	if F == 0 {
		goto cu
	}
	dV = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dV {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = dV + 1
cv:
	hq = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[28])))
	u = m.Env.PyObject_VectorcallMethod(m, hr, b+64, int32(-2147483647), F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = u
	dW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dW {
		goto aM
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dX
	if dX != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	dY = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dY {
		goto aN
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dZ
	if dZ != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	if u != 0 {
		goto cw
	}
cu:
	e = c
	f = A
	g = 381
	goto a
cw:
	d0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d0 {
		goto aO
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = d1
	if d1 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aO:
	hs = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[13])))
	ht = *(*int32)(unsafe.Add(a, uint32(d)+4))
	d3 = *(*int32)(unsafe.Add(a, uint32(ht)+72))
	if d3 == 0 {
		goto cx
	}
	hu = m.T0[d3].(func(*base.Module, int32, int32) int32)(m, d, d2)
	a = m.M
	S = hu
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = S
	bI = 382
	if S != 0 {
		goto cz
	}
	e = u
	f = A
	g = bI
	goto a
cx:
	hv = m.Env.PyObject_GetAttr(m, d, d2)
	a = m.M
	S = hv
	goto cy
cz:
	hw = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[25])))
	hx = *(*int32)(unsafe.Add(a, uint32(u)+4))
	d5 = *(*int32)(unsafe.Add(a, uint32(hx)+72))
	if d5 == 0 {
		goto cA
	}
	hy = m.T0[d5].(func(*base.Module, int32, int32) int32)(m, u, d4)
	a = m.M
	T = hy
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = T
	if T != 0 {
		goto cC
	}
	e = u
	f = A
	g = bI
	goto a
cA:
	hz = m.Env.PyObject_GetAttr(m, u, d4)
	a = m.M
	T = hz
	goto cB
cC:
	hA = m.Env.PyObject_SetItem(m, S, T, u)
	a = m.M
	if !(0 <= hA) {
		e = u
		f = A
		g = bI
		goto a
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < d6 {
		goto aP
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = d7
	if d7 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	d8 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < d8 {
		goto aQ
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = d9
	if d9 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	Z = u
	goto bQ
bR:
	eb = ea + 1
	*(*int32)(unsafe.Add(a, uint32(Z))) = eb
	bO = Z
	aR = Z
	bP = eb
	aS = A
	goto ah
bL:
	ep = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ep {
		eq = 0
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ep + 1
	hE = *(*int32)(unsafe.Add(a, uint32(b)+124))
	eq = hE
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eq
	er = b + 68
	es = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[29])))
	bJ = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	hF = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[30])))
	if bJ != hF {
		goto cE
	}
	et = 24
cF:
	eu = *(*int32)(unsafe.Add(a, uint32(aG+et)))
	if eu == 0 {
		goto aR
	}
	hI = m.T0[eu].(func(*base.Module, int32, int32, int32, int32) int32)(m, aG, er, -2147483646, 0)
	a = m.M
	s = hI
cG:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aH == 0 {
		goto U
	}
	ev = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ev {
		goto U
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = ew
	if ew != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	ex = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ex {
		goto aS
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ey
	if ey != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aS:
	ez = 374
	if s == 0 {
		V = ez
		goto O
	}
	eA = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eA {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = eA + 1
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = be
	hK = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	ao = m.Env.PyObject_VectorcallMethod(m, hL, b+64, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ao
	eB = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eB {
		goto V
	}
	bK = eB + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bK
	if bK != 0 {
		eD = bK
		goto cI
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	eC = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eC {
		goto V
	}
	eD = eC
cI:
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eE
	if eE != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
V:
	if ao == 0 {
		V = ez
		goto O
	}
	eF = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < eF {
		goto aT
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = eG
	if eG != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aT:
	eH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = eH
	eI = m.Env.PyThreadState_Get(m)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(b)+136))
	aI = *(*int32)(unsafe.Add(a, uint32(b)+128))
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aJ == eH {
		goto aU
	}
	hM = *(*int32)(unsafe.Add(a, uint32(aJ)+20))
	if hM == ab {
		goto aU
	}
	hN = m.Env.PyException_SetTraceback(m, aJ, ab)
	a = m.M
aU:
	aK = *(*int32)(unsafe.Add(a, uint32(eI)+88))
	*(*int32)(unsafe.Add(a, uint32(eI)+88)) = aJ
	if aK == 0 {
		goto W
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eJ {
		goto W
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = eK
	if eK != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
W:
	if aI == 0 {
		goto X
	}
	eL = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < eL {
		goto X
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = eM
	if eM != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
X:
	if ab == 0 {
		goto Y
	}
	eN = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eN {
		goto Y
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = eO
	if eO != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
Y:
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bL
	V = 375
	goto O
aR:
	hJ = m.Env.PyObject_VectorcallDict(m, aG, er, int32(-2147483646), int32(0))
	a = m.M
	s = hJ
	goto cG
cE:
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(bJ)+85)))
	if hG&8 == 0 {
		goto aR
	}
	hH = *(*int32)(unsafe.Add(a, uint32(bJ)+28))
	et = hH
	goto cF
bM:
	eU = *(*int32)(unsafe.Add(a, uint32(z)))
	if !(eU <= 1073741823) {
		e = c
		f = E
		g = V
		goto a
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eV
	if eV != 0 {
		e = c
		f = E
		g = V
		goto a
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	e = c
	f = E
	g = V
	goto a
ba:
	hS = *(*int32)(unsafe.Add(a, uint32(W)))
	bO = W
	aR = 0
	bP = hS
	aS = ad
	goto ah
}
func Fn3293(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ij, b, dZ, ik, cL, cM, d0, cN, d1, il, im, d2, in, d3, io, d4 int32
	var cO, ip, bX, iq, ir, is, bY, d5, d6, bZ, d7, cP, cQ, d8, it, d9 int32
	var iu, ea, e, F, eb, iv, iw, cR, ec, ix, iy, b0, iz, ed, ee, ef int32
	var a2, iA, eg, eh, ei, iB, iC, iD, b1, ej, ek, el, iE, iF, em, iG int32
	var cS, en, iH, iI, b2, eo, ep, eq, iJ, cT, iK, a9, er, es, iL, iM int32
	var iN, et, G, iO, eu, iP, ev, iQ, iR, C, H, ew, ex, ey, iS, iT int32
	var b3, iU, iV, iW, iX, iY, iZ, U, V, i0, i1, cU, cV, ez, eA, eB int32
	var eC, a3, ba, eD, eE, eF, D, eG, eH, eI, eJ, eK, eL, eM, i2, i3 int32
	var b4, i4, i5, i6, i7, i8, i9, Y, A, eN, eO, eP, eQ, cW, cX, d int32
	var ja, eR, jb, eS, jc, jd, Z, cY, W, eT, eU, c, eV, eW, aa, je int32
	var cZ, ab, jf, eX, c0, eY, c1, eZ, jg, ac, t, u, jh, e0, ji, e1 int32
	var jj, jk, n, e2, bb, jl, jm, g, e3, e4, e5, e6, e7, e8, e9, fa int32
	var fb, fc, fd, fe, jn, ff, jo, fg, jp, fh, c2, fi, fj, fk, bc, jq int32
	var ad, X, jr, fl, js, jt, ju, jv, jw, c3, fm, fn, c4, jx, fo, c5 int32
	var fp, jy, jz, c6, jA, b5, fq, b6, fr, fs, ft, fu, b7, fv, fw, fx int32
	var fy, fz, fA, fB, fC, b8, fD, fE, fF, fG, fH, fI, fJ, fK, x, jB int32
	var h, fL, fM, jC, jD, fN, fO, fP, b9, jE, fQ, bd, c7, i, ca, cb int32
	var E, v, w, s, j, jF, jG, fR, jH, c8, fS, c9, fT, da, fU, db int32
	var fV, fW, jI, jJ, jK, fX, fY, fZ, o, be, f0, jL, jM, f1, f2, cc int32
	var f3, jN, f4, dc, f5, f6, bf, jO, jP, jQ, jR, dd, f7, f8, f9, jS int32
	var jT, jU, cd, ga, de, gb, gc, gd, df, bg, bh, ge, gf, y, gg, gh int32
	var jV, dg, ae, bi, gi, jW, jX, gj, gk, gl, gm, gn, l, k, gp, gq int32
	var gr, gs, gt, jY, jZ, f, gu, gv, dh, gw, gx, j0, j1, j2, j3, gy int32
	var gz, gA, j4, di, j5, bj, gB, gC, j6, j7, j8, gD, af, gE, p, gF int32
	var gG, gH, j9, ka, kb, kc, gI, gJ, gK, ag, gL, gM, kd, dj, ke, bk int32
	var gN, gO, gP, kf, kg, kh, dk, ki, a4, ah, dl, r, gQ, kj, dm, kk int32
	var bl, gR, gS, kl, km, kn, gT, ai, q, gU, gV, ko, kp, kq, kr, gW int32
	var gX, aj, gY, gZ, ks, dn, kt, bm, g0, g1, g2, ku, kv, kw, do, kx int32
	var a5, ak, dp, z, al, g3, g4, g5, g6, g7, g8, ky, g9, kz, ha, kA int32
	var kB, am, hb, dq, hc, hd, B, he, hf, hg, ce, hh, kC, kD, hi, hj int32
	var dr, ds, hk, hl, hm, hn, ho, dt, hp, hq, hr, kE, hs, ht, kF, kG int32
	var kH, hu, hv, hw, hx, hy, hz, du, dv, hA, dw, dx, dy, dz, dA, bn int32
	var cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, a6, hB, hC int32
	var dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, cs, ct, cu int32
	var cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, hD, hE, bo, bp, bq, br int32
	var bs, bt, bu, bv, bw, bx, by, bz, an, ao, ap, aq, ar, as, at, au int32
	var av, aw, ax, ay, hF, hG, I, J, K, L, N, O, P, Q, R, S int32
	var T, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, hH, hI, aK, aL int32
	var aM, aN, aO, aP, aQ, aR, aS, aT, aU, hJ, hK, hL, hM, hN, hO, hP int32
	var hQ, hR, hS, hT, hU, hV, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX int32
	var bA, bB, bC, bD, bE, bF, bG, cF, bH, bI, hW, dY, bJ, bK, bL, bM int32
	var bN, bO, bP, bQ, bR, bS, hX, hY, aV, aW, cG, cH, aX, aY, aZ, cI int32
	var a0, hZ, h0, h1, h2, h3, h4, h5, h6, h7, h8, h9, ia, a7, a8, ib int32
	var bT, a1, bU, ic, id, cJ, ie, ig, cK, ih, ii, bV, bW int32
	var kI int64
	var kJ, kK, kL, kM float64
	_, _, _, _, _, _ = is, iA, iD, jR, jU, kH
	ij = m.G0
	b = ij - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	dZ = m.G1
	ik = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ik
	kI = *(*int64)(unsafe.Add(a, uint32(dZ)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = kI
	if l3 == 0 {
		goto ab
	}
	cL = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cL < 0 {
		goto x
	}
	if cL == 0 {
		goto ab
	}
	switch l2 {
	case 0:
		goto ac
	case 1:
		goto ad
	case 2:
		goto a3
	default:
	}
a4:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	a2 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = a2 + 9346
	iA = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto a5
	}
	eg = a2 + 4318
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eg
	if l2 < 1 {
		goto a7
	}
	eh = 2
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eh
	if l2 < 1 {
		goto a9
	}
	ei = a2 + 18628
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ei
	iB = m.G13
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	iD = m.Env.PyErr_Format(m, iC, a2+88888, b)
	a = m.M
i:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if b1 == 0 {
		goto y
	}
	ej = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < ej {
		goto y
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = ek
	if ek != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
y:
	el = m.G1
	Fn3185(m, el+9225, 435, el+1049)
	a = m.M
	bV = 0
	bW = b
j:
	m.G0 = bW + 128
	return bV
ae:
	if bU == 0 {
		goto z
	}
	ic = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < ic {
		goto z
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = id
	if id != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
z:
	cJ = *(*int32)(unsafe.Add(a, uint32(a1)+104))
	if cJ == 0 {
		goto A
	}
	ie = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < ie {
		goto A
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = ig
	if ig != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
A:
	cK = *(*int32)(unsafe.Add(a, uint32(a1)+108))
	if cK == 0 {
		bV = bT
		bW = a1
		goto j
	}
	ih = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < ih {
		bV = bT
		bW = a1
		goto j
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = ii
	if ii != 0 {
		bV = bT
		bW = a1
		goto j
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
	bV = bT
	bW = a1
	goto j
e:
	ib = m.G1
	Fn3185(m, ib+9225, a7, ib+1049)
	a = m.M
	bT = 0
	a1 = b
	bU = a8
	goto ae
k:
	if a0 == 0 {
		goto B
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < hZ {
		goto B
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = h0
	if h0 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
B:
	if aV == 0 {
		goto C
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < h1 {
		goto C
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = h2
	if h2 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
C:
	if aW == 0 {
		goto D
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < h3 {
		goto D
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = h4
	if h4 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
D:
	if aX == 0 {
		goto E
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < h5 {
		goto E
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = h6
	if h6 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
E:
	if aY == 0 {
		goto F
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < h7 {
		goto F
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = h8
	if h8 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
F:
	if aZ == 0 {
		goto G
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < h9 {
		goto G
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ia
	if ia != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
G:
	bT = cG
	a1 = cH
	bU = cI
	goto ae
H:
	hX = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < hX {
		aV = bJ
		aW = bK
		cG = bL
		cH = bM
		aX = bN
		aY = bO
		aZ = bP
		cI = bQ
		a0 = bS
		goto k
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = hY
	if hY != 0 {
		aV = bJ
		aW = bK
		cG = bL
		cH = bM
		aX = bN
		aY = bO
		aZ = bP
		cI = bQ
		a0 = bS
		goto k
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
	aV = bJ
	aW = bK
	cG = bL
	cH = bM
	aX = bN
	aY = bO
	aZ = bP
	cI = bQ
	a0 = bS
	goto k
l:
	hW = m.G1
	Fn3185(m, hW+9225, cF, hW+1049)
	a = m.M
	dY = 0
	if bH == dY {
		aV = bA
		aW = bB
		cG = dY
		cH = bC
		aX = bD
		aY = bE
		aZ = bF
		cI = bG
		a0 = bI
		goto k
	}
	bJ = bA
	bK = bB
	bL = dY
	bM = bC
	bN = bD
	bO = bE
	bP = bF
	bQ = bG
	bR = bH
	bS = bI
	goto H
I:
	bA = dT
	bB = dU
	bC = dO
	bD = dV
	bE = dW
	bF = dX
	bG = dP
	cF = dQ
	bH = dR
	bI = dS
	goto l
af:
	m.Env.X_Py_Dealloc(m, hV)
	a = m.M
	dO = hL
	dP = hM
	dQ = hN
	dR = hO
	dS = hP
	dT = hQ
	dU = hR
	dV = hS
	dW = hT
	dX = hU
	goto I
m:
	if aU == 0 {
		dO = aK
		dP = aL
		dQ = aM
		dR = aN
		dS = aO
		dT = aP
		dU = aQ
		dV = aR
		dW = aS
		dX = aT
		goto I
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < hJ {
		dO = aK
		dP = aL
		dQ = aM
		dR = aN
		dS = aO
		dT = aP
		dU = aQ
		dV = aR
		dW = aS
		dX = aT
		goto I
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = hK
	if hK != 0 {
		bA = aP
		bB = aQ
		bC = aK
		bD = aR
		bE = aS
		bF = aT
		bG = aL
		cF = aM
		bH = aN
		bI = aO
		goto l
	}
	hL = aK
	hM = aL
	hN = aM
	hO = aN
	hP = aO
	hQ = aP
	hR = aQ
	hS = aR
	hT = aS
	hU = aT
	hV = aU
	goto af
g:
	hH = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < hH {
		aK = b
		aL = aA
		aM = aB
		aN = aC
		aO = aD
		aP = aE
		aQ = aF
		aR = aG
		aS = aH
		aT = aI
		aU = aJ
		goto m
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = hI
	if hI != 0 {
		aK = b
		aL = aA
		aM = aB
		aN = aC
		aO = aD
		aP = aE
		aQ = aF
		aR = aG
		aS = aH
		aT = aI
		aU = aJ
		goto m
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	aK = b
	aL = aA
	aM = aB
	aN = aC
	aO = aD
	aP = aE
	aQ = aF
	aR = aG
	aS = aH
	aT = aI
	aU = aJ
	goto m
a:
	if I == 0 {
		aK = b
		aL = J
		aM = K
		aN = L
		aO = N
		aP = O
		aQ = P
		aR = Q
		aS = R
		aT = S
		aU = T
		goto m
	}
	az = I
	aA = J
	aB = K
	aC = L
	aD = N
	aE = O
	aF = P
	aG = Q
	aH = R
	aI = S
	aJ = T
	goto g
h:
	hF = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < hF {
		I = ao
		J = ap
		K = aq
		L = ar
		N = as
		O = at
		P = au
		Q = av
		R = aw
		S = ax
		T = ay
		goto a
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = hG
	if hG != 0 {
		I = ao
		J = ap
		K = aq
		L = ar
		N = as
		O = at
		P = au
		Q = av
		R = aw
		S = ax
		T = ay
		goto a
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	I = ao
	J = ap
	K = aq
	L = ar
	N = as
	O = at
	P = au
	Q = av
	R = aw
	S = ax
	T = ay
	goto a
n:
	if bo == 0 {
		I = bp
		J = bq
		K = br
		L = bs
		N = bt
		O = bu
		P = bv
		Q = bw
		R = bx
		S = by
		T = bz
		goto a
	}
	an = bo
	ao = bp
	ap = bq
	aq = br
	ar = bs
	as = bt
	at = bu
	au = bv
	av = bw
	aw = bx
	ax = by
	ay = bz
	goto h
ag:
	hD = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < hD {
		bo = cs
		bp = ct
		bq = cu
		br = cv
		bs = cw
		bt = cx
		bu = cy
		bv = cz
		bw = cA
		bx = cB
		by = cC
		bz = cD
		goto n
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = hE
	if hE != 0 {
		bo = cs
		bp = ct
		bq = cu
		br = cv
		bs = cw
		bt = cx
		bu = cy
		bv = cz
		bw = cA
		bx = cB
		by = cC
		bz = cD
		goto n
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
	bo = cs
	bp = ct
	bq = cu
	br = cv
	bs = cw
	bt = cx
	bu = cy
	bv = cz
	bw = cA
	bx = cB
	by = cC
	bz = cD
	goto n
ah:
	if dN == 0 {
		bo = dB
		bp = dC
		bq = dD
		br = dE
		bs = dF
		bt = dG
		bu = dH
		bv = dI
		bw = dJ
		bx = dK
		by = dL
		bz = dM
		goto n
	}
	cs = dB
	ct = dC
	cu = dD
	cv = dE
	cw = dF
	cx = dG
	cy = dH
	cz = dI
	cA = dJ
	cB = dK
	cC = dL
	cD = dM
	cE = dN
	goto ag
o:
	hB = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < hB {
		goto ai
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = hC
	if hC != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
ai:
	dB = cg
	dC = ci
	dD = ch
	dE = ck
	dF = cl
	dG = cm
	dH = cf
	dI = cn
	dJ = co
	dK = cp
	dL = cq
	dM = cr
	dN = cj
	goto ah
b:
	ja = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[13])))
	jb = *(*int32)(unsafe.Add(a, uint32(F)+4))
	eS = *(*int32)(unsafe.Add(a, uint32(jb)+72))
	if eS == 0 {
		goto bb
	}
	jc = m.T0[eS].(func(*base.Module, int32, int32) int32)(m, F, eR)
	a = m.M
	Z = jc
bc:
	if Z != 0 {
		goto bd
	}
	a7 = 448
	a8 = d
	goto e
J:
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
	d = cX
	goto b
be:
	iE = m.G1
	iF = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[34])))
	em = Fn3289(m, e, iF)
	a = m.M
	if 0 <= em {
		goto bf
	}
	a7 = 438
	a8 = e
	goto e
p:
	F = *(*int32)(unsafe.Add(a, uint32(b)+104))
	eb = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eb {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = eb + 1
bg:
	iv = m.G5
	if e != iv {
		goto be
	}
	iw = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[35])))
	ec = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < ec {
		b0 = cR
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = ec + 1
	ix = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[35])))
	b0 = iy
bh:
	iz = m.G5
	ed = *(*int32)(unsafe.Add(a, uint32(iz)))
	if 1073741823 < ed {
		d = b0
		goto b
	}
	ee = m.G5
	ef = ed + -1
	*(*int32)(unsafe.Add(a, uint32(ee))) = ef
	if ef == 0 {
		cW = ee
		cX = b0
		goto J
	}
	d = b0
	goto b
ab:
	switch l2 + -1 {
	case 0:
		cP = 0
		goto aj
	case 1:
		goto bi
	default:
		goto a4
	}
x:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bY == 0 {
		goto i
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < d5 {
		goto i
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = d6
	if d6 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
	goto i
ac:
	il = m.G1
	im = Fn3225(m, l3, l1+l2<<2, b+112, b+104, l2, cL, il+9346)
	a = m.M
	if im < 0 {
		goto x
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if d2 != 0 {
		cO = d2
		goto bj
	}
	in = m.G5
	d3 = *(*int32)(unsafe.Add(a, uint32(in)))
	if 1073741823 < d3 {
		goto bk
	}
	io = m.G5
	*(*int32)(unsafe.Add(a, uint32(io))) = d3 + 1
bk:
	d4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = d4
	cO = d4
bj:
	if l2 != 0 {
		e = cO
		goto p
	}
	ip = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ip != 0 {
		e = cO
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	bX = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bX + 9346
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bX + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bX + 89434
	iq = m.G13
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	is = m.Env.PyErr_Format(m, ir, bX+88888, b+80)
	a = m.M
	goto x
ad:
	cN = *(*int32)(unsafe.Add(a, uint32(l1)))
	d1 = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < d1 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = d1 + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cN
	goto ac
a3:
	cM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < d0 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = d0 + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cM
	goto ad
aj:
	cQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	d8 = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < d8 {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(cQ))) = d8 + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cQ
	if cP != 0 {
		e = cP
		goto p
	}
	it = m.G5
	d9 = *(*int32)(unsafe.Add(a, uint32(it)))
	if 1073741823 < d9 {
		goto bo
	}
	iu = m.G5
	*(*int32)(unsafe.Add(a, uint32(iu))) = d9 + 1
bo:
	ea = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ea
	e = ea
	goto p
bi:
	bZ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < d7 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = d7 + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bZ
	cP = bZ
	goto aj
a5:
	eg = a2 + 5029
	goto a6
a7:
	eh = 1
	goto a8
a9:
	ei = a2 + 89434
	goto ba
bf:
	if em == 0 {
		goto bq
	}
	iG = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[34])))
	en = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < en {
		b2 = cS
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = en + 1
	iH = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[34])))
	b2 = iI
br:
	eo = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eo {
		d = b2
		goto b
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ep
	if ep == 0 {
		cW = e
		cX = b2
		goto J
	}
	d = b2
	goto b
bq:
	eq = m.G1
	iJ = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[18])))
	cT = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[36])))
	iK = *(*int32)(unsafe.Add(a, uint32(cT)+12))
	a9 = m.Env.X_PyDict_GetItem_KnownHash(m, iJ, cT, iK)
	a = m.M
	if a9 == 0 {
		goto bs
	}
	er = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < er {
		G = a9
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = er + 1
	G = a9
ak:
	iO = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[37])))
	iP = *(*int32)(unsafe.Add(a, uint32(G)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(iP)+72))
	if ev == 0 {
		goto bt
	}
	iQ = m.T0[ev].(func(*base.Module, int32, int32) int32)(m, G, eu)
	a = m.M
	C = iQ
bu:
	if C != 0 {
		goto bv
	}
	H = 0
	an = G
	ao = H
	ap = e
	aq = 443
	ar = H
	as = H
	at = H
	au = H
	av = H
	aw = H
	ax = H
	ay = H
	goto h
bs:
	es = m.Env.PyErr_Occurred(m)
	a = m.M
	if es == 0 {
		goto al
	}
	iL = m.G15
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	iN = m.Env.PyErr_GivenExceptionMatches(m, es, iM)
	a = m.M
	if iN != 0 {
		goto bw
	}
	a7 = 443
	a8 = e
	goto e
al:
	et = Fn3191(m, cT)
	a = m.M
	if et != 0 {
		G = et
		goto ak
	}
	a7 = 443
	a8 = e
	goto e
bw:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto al
bt:
	iR = m.Env.PyObject_GetAttr(m, G, eu)
	a = m.M
	C = iR
	goto bu
bv:
	ew = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ew {
		goto am
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ex
	if ex != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
am:
	ey = *(*int32)(unsafe.Add(a, uint32(e)+4))
	iS = m.G27
	iT = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[38])))
	if ey != iS {
		goto bx
	}
	iU = m.G5
	if b3 == iU {
		goto by
	}
	kJ = *(*float64)(unsafe.Add(a, uint32(b3)+8))
	kK = *(*float64)(unsafe.Add(a, uint32(e)+8))
	iV = m.Env.PyFloat_FromDouble(m, base.F64_mul(kJ, kK))
	a = m.M
	U = iV
K:
	if U != 0 {
		goto bz
	}
	V = 0
	az = C
	aA = e
	aB = 443
	aC = V
	aD = V
	aE = V
	aF = V
	aG = V
	aH = V
	aI = V
	aJ = V
	goto g
bx:
	iX = m.G26
	if ey != iX {
		goto bA
	}
	iY = Fn3291(m, e, b3)
	a = m.M
	U = iY
	goto K
by:
	iW = Fn3290(m, e)
	a = m.M
	U = iW
	goto K
bA:
	iZ = m.Env.PyNumber_Multiply(m, e, b3)
	a = m.M
	U = iZ
	goto K
bz:
	i0 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	i1 = m.G28
	if i0 == i1 {
		goto bB
	}
	a3 = 0
	ba = C
	eD = b + 116
	eE = -2147483647
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a3
	eF = 0
	D = Fn3178(m, ba, eD, eE, eF)
	a = m.M
	if a3 == eF {
		goto L
	}
	eG = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < eG {
		goto L
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = eH
	if eH != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
L:
	eI = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < eI {
		goto an
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = eJ
	if eJ != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
an:
	eK = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < eK {
		goto ao
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = eL
	if eL != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
ao:
	if D != 0 {
		goto bD
	}
	a7 = 443
	a8 = e
	goto e
bB:
	cU = *(*int32)(unsafe.Add(a, uint32(C)+8))
	cV = *(*int32)(unsafe.Add(a, uint32(C)+12))
	ez = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < ez {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(cV))) = ez + 1
bE:
	eA = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < eA {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(cU))) = eA + 1
bF:
	eB = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eB {
		goto ap
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eC
	if eC != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ap:
	a3 = cV
	ba = cU
	eD = b + 112
	eE = 2
	goto bC
bD:
	eM = *(*int32)(unsafe.Add(a, uint32(D)+4))
	i2 = m.G27
	i3 = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[39])))
	if eM != i2 {
		goto bG
	}
	i4 = m.G5
	if b4 == i4 {
		goto bH
	}
	kL = *(*float64)(unsafe.Add(a, uint32(b4)+8))
	kM = *(*float64)(unsafe.Add(a, uint32(D)+8))
	i5 = m.Env.PyFloat_FromDouble(m, base.F64_mul(kL, kM))
	a = m.M
	Y = i5
M:
	if Y != 0 {
		goto bI
	}
	A = 0
	cf = A
	cg = A
	ch = e
	ci = A
	cj = A
	ck = 443
	cl = A
	cm = A
	cn = A
	co = A
	cp = A
	cq = A
	cr = A
	a6 = D
	goto o
bG:
	i7 = m.G26
	if eM != i7 {
		goto bJ
	}
	i8 = Fn3291(m, D, b4)
	a = m.M
	Y = i8
	goto M
bH:
	i6 = Fn3290(m, D)
	a = m.M
	Y = i6
	goto M
bJ:
	i9 = m.Env.PyNumber_Multiply(m, D, b4)
	a = m.M
	Y = i9
	goto M
bI:
	eN = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eN {
		goto aq
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eO
	if eO != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aq:
	eP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eP {
		d = Y
		goto b
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eQ
	if eQ != 0 {
		d = Y
		goto b
	}
	cW = e
	cX = Y
	goto J
bb:
	jd = m.Env.PyObject_GetAttr(m, F, eR)
	a = m.M
	Z = jd
	goto bc
bd:
	cY = m.Env.PyObject_Size(m, Z)
	a = m.M
	if cY == -1 {
		W = 0
		az = Z
		aA = d
		aB = 448
		aC = W
		aD = W
		aE = W
		aF = W
		aG = W
		aH = W
		aI = W
		aJ = W
		goto g
	}
	eT = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < eT {
		goto ar
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = eU
	if eU != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ar:
	c = m.Env.PyList_New(m, int32(0))
	a = m.M
	if c == 0 {
		a7 = 450
		a8 = d
		goto e
	}
	eV = 1
	if uint32(eV) < uint32(cY) {
		goto bK
	}
	eW = eV
bL:
	aa = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	je = *(*int32)(unsafe.Add(a, uint32(aa)+92))
	cZ = je
bM:
	ab = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if ab == 0 {
		goto bN
	}
	jf = m.G5
	if ab != jf {
		goto bO
	}
bN:
	eX = *(*int32)(unsafe.Add(a, uint32(cZ)+4))
	if eX != 0 {
		cZ = eX
		goto bM
	}
	c0 = 0
	ac = c0
	t = c0
	u = c0
bP:
	jh = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[24])))
	ji = *(*int32)(unsafe.Add(a, uint32(F)+4))
	e1 = *(*int32)(unsafe.Add(a, uint32(ji)+72))
	if e1 == 0 {
		goto bQ
	}
	jj = m.T0[e1].(func(*base.Module, int32, int32) int32)(m, F, e0)
	a = m.M
	n = jj
bR:
	if n == 0 {
		goto f
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < e2 {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = e2 + 1
bS:
	bb = m.Env.PyLong_FromSsize_t(m, eW)
	a = m.M
	if bb == 0 {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d
	jl = m.G1
	jm = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = n
	g = m.Env.PyObject_VectorcallMethod(m, jm, b+112, int32(-2147483645), int32(0))
	a = m.M
	e3 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < e3 {
		goto as
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = e4
	if e4 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
as:
	e5 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < e5 {
		goto at
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = e6
	if e6 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
at:
	e7 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < e7 {
		goto au
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = e8
	if e8 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
au:
	if g == 0 {
		goto f
	}
	if t == 0 {
		goto N
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < e9 {
		goto N
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fa
	if fa != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
N:
	if ac == 0 {
		goto O
	}
	fb = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fb {
		goto O
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fc
	if fc != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
O:
	if u == 0 {
		goto P
	}
	fd = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fd {
		goto P
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fe
	if fe != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
P:
	jn = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[13])))
	jo = *(*int32)(unsafe.Add(a, uint32(F)+4))
	fg = *(*int32)(unsafe.Add(a, uint32(jo)+72))
	if fg == 0 {
		goto bU
	}
	jp = m.T0[fg].(func(*base.Module, int32, int32) int32)(m, F, ff)
	a = m.M
	h = jp
bV:
	fL = 0
	if h != 0 {
		goto bW
	}
	dw = 0
	dx = fL
	dy = 456
	dz = g
av:
	dA = 0
	bA = dw
	bB = dx
	bC = b
	bD = dA
	bE = dA
	bF = dA
	bG = d
	cF = dy
	bH = c
	bI = dz
	goto l
bK:
	eW = cY
	goto bL
bO:
	eY = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eY {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = eY + 1
bX:
	c1 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	eZ = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < eZ {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(c1))) = eZ + 1
bY:
	jg = m.Env.PyException_GetTraceback(m, ab)
	a = m.M
	ac = ab
	t = c1
	u = jg
	goto bP
bQ:
	jk = m.Env.PyObject_GetAttr(m, F, e0)
	a = m.M
	n = jk
	goto bR
q:
	bn = 0
	bJ = bn
	bK = bn
	bL = c
	bM = b
	bN = bn
	bO = bn
	bP = bn
	bQ = d
	bR = c
	bS = fz
	goto H
aw:
	hA = 0
	dw = hA
	dx = hA
	dy = 452
	dz = fH
	goto av
bU:
	jB = m.Env.PyObject_GetAttr(m, F, ff)
	a = m.M
	h = jB
	goto bV
f:
	bc = *(*int32)(unsafe.Add(a, uint32(aa)+88))
	jq = m.G60
	if bc == 0 {
		goto r
	}
	ad = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	X = *(*int32)(unsafe.Add(a, uint32(jq)))
	if ad != X {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(aa)+88)) = 0
	b6 = bc
b0:
	fr = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < fr {
		goto Q
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = fs
	if fs != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
Q:
	ft = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ft {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ft + 1
b1:
	fu = *(*int32)(unsafe.Add(a, uint32(aa)+92))
	b7 = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = ac
	if b7 == 0 {
		goto R
	}
	fv = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < fv {
		goto R
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = fw
	if fw != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
R:
	if t == 0 {
		goto S
	}
	fx = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fx {
		goto S
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fy
	if fy != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
S:
	fz = 0
	if u == fz {
		goto q
	}
	fA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fA {
		goto q
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fB
	if fB != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto q
bT:
	fh = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fh {
		goto f
	}
	c2 = fh + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = c2
	if c2 != 0 {
		fj = c2
		goto b2
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	fi = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fi {
		goto f
	}
	fj = fi
b2:
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fk
	if fk != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto f
r:
	fC = *(*int32)(unsafe.Add(a, uint32(aa)+92))
	b8 = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = ac
	if b8 == 0 {
		goto T
	}
	fD = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < fD {
		goto T
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = fE
	if fE != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
T:
	if t == 0 {
		goto U
	}
	fF = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fF {
		goto U
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fG
	if fG != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
U:
	fH = 0
	if u == fH {
		goto aw
	}
	fI = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fI {
		goto aw
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fJ
	fK = 452
	x = 0
	if fJ != 0 {
		bA = x
		bB = x
		bC = b
		bD = x
		bE = x
		bF = x
		bG = d
		cF = fK
		bH = c
		bI = x
		goto l
	}
	hL = b
	hM = d
	hN = fK
	hO = c
	hP = x
	hQ = x
	hR = x
	hS = x
	hT = x
	hU = x
	hV = u
	goto af
bZ:
	jr = *(*int32)(unsafe.Add(a, uint32(X)+4))
	fl = *(*int32)(unsafe.Add(a, uint32(jr)+84))
	if fl&67108864 == 0 {
		goto b3
	}
	js = Fn3226(m, ad, X)
	a = m.M
	c6 = js
ax:
	if c6 == 0 {
		goto r
	}
	jA = *(*int32)(unsafe.Add(a, uint32(aa)+88))
	b5 = jA
ay:
	fq = 0
	*(*int32)(unsafe.Add(a, uint32(aa)+88)) = fq
	if b5 == fq {
		goto Q
	}
	b6 = b5
	goto b0
b3:
	jt = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	ju = *(*int32)(unsafe.Add(a, uint32(jt)+84))
	if -1 < ju {
		goto s
	}
	if -1 < fl {
		goto s
	}
	jv = *(*int32)(unsafe.Add(a, uint32(ad)+84))
	if jv&1073741824 == 0 {
		goto s
	}
	jw = int32(*(*uint8)(unsafe.Add(a, uint32(X)+87)))
	if jw&64 == 0 {
		goto s
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(ad)+172))
	if c3 == 0 {
		goto b4
	}
	fm = *(*int32)(unsafe.Add(a, uint32(c3)+8))
	if fm < 1 {
		goto r
	}
	fn = fm
	c4 = c3 + 16
b5:
	jx = *(*int32)(unsafe.Add(a, uint32(c4)))
	if jx == X {
		b5 = bc
		goto ay
	}
	fo = fn + -1
	if fo == 0 {
		goto r
	}
	fn = fo
	c4 = c4 + 4
	goto b5
s:
	jz = m.Env.PyErr_GivenExceptionMatches(m, ad, X)
	a = m.M
	c6 = jz
	goto ax
b4:
	c5 = ad
b6:
	if c5 == 0 {
		goto b7
	}
	fp = *(*int32)(unsafe.Add(a, uint32(c5)+128))
	if fp != X {
		c5 = fp
		goto b6
	}
	b5 = bc
	goto ay
b7:
	jy = m.G18
	c6 = base.B2i32(X == jy)
	goto ax
bW:
	fM = *(*int32)(unsafe.Add(a, uint32(g)+4))
	jC = m.G20
	if fM == jC {
		goto b8
	}
	jD = m.G21
	if fM != jD {
		goto b9
	}
b8:
	fN = 0
	fO = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fO {
		c7 = fN
		i = g
		ca = fN
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = fO + 1
	fP = 0
	c7 = fP
	i = g
	ca = fP
az:
	cb = 0
	E = c7
	v = cb
	w = cb
	s = cb
	j = cb
t:
	if ca != 0 {
		goto ca
	}
	jF = *(*int32)(unsafe.Add(a, uint32(i)+4))
	jG = m.G20
	fR = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if jF != jG {
		goto cb
	}
	if fR <= E {
		goto u
	}
	jH = *(*int32)(unsafe.Add(a, uint32(i)+12))
	c8 = *(*int32)(unsafe.Add(a, uint32(jH+E<<2)))
	fS = *(*int32)(unsafe.Add(a, uint32(c8)))
	if fS < 1073741824 {
		da = c8
		fU = fS
		goto aA
	}
	db = c8
aB:
	o = db
	be = E + 1
cc:
	f0 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	jL = m.G21
	if f0 == jL {
		goto cd
	}
	jM = m.G20
	if f0 != jM {
		goto ce
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if f1 != 2 {
		bf = f1
		goto aC
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cc = *(*int32)(unsafe.Add(a, uint32(f2)))
	f3 = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < f3 {
		f4 = f2
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = f3 + 1
	jN = *(*int32)(unsafe.Add(a, uint32(o)+12))
	f4 = jN
cf:
	dc = *(*int32)(unsafe.Add(a, uint32(f4)+4))
	f5 = *(*int32)(unsafe.Add(a, uint32(dc)))
	if f5 <= 1073741823 {
		gc = f5
		gd = cc
		df = dc
		goto aD
	}
	bg = cc
	bh = dc
aE:
	ge = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ge {
		l = bg
		k = bh
		goto v
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = gf
	if gf == 0 {
		gl = o
		gm = bg
		gn = bh
		goto aF
	}
	l = bg
	k = bh
v:
	if v == 0 {
		goto V
	}
	gp = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gp {
		goto V
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gq
	if gq != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
V:
	if w == 0 {
		goto W
	}
	gr = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gr {
		goto W
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = gs
	if gs != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
W:
	gt = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gt {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = gt + 1
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l
	jY = m.G1
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = h
	f = m.Env.PyObject_VectorcallMethod(m, jZ, b+112, int32(-2147483646), int32(0))
	a = m.M
	gu = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gu {
		goto aG
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = gv
	if gv != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aG:
	dh = 0
	if f != 0 {
		goto ch
	}
	I = i
	J = d
	K = 458
	L = c
	N = g
	O = h
	P = l
	Q = k
	R = s
	S = j
	T = dh
	goto a
b9:
	b9 = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if b9 == 0 {
		dw = h
		dx = fL
		dy = 457
		dz = g
		goto av
	}
	jE = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	fQ = *(*int32)(unsafe.Add(a, uint32(jE)+112))
	if fQ != 0 {
		c7 = -1
		i = b9
		ca = fQ
		goto az
	}
	bd = 0
	az = b9
	aA = d
	aB = 457
	aC = c
	aD = g
	aE = h
	aF = bd
	aG = bd
	aH = bd
	aI = bd
	aJ = bd
	goto g
X:
	an = o
	ao = i
	ap = d
	aq = du
	ar = c
	as = g
	at = h
	au = v
	av = w
	aw = s
	ax = j
	ay = dv
	goto h
aH:
	dB = hu
	dC = i
	dD = d
	dE = hv
	dF = c
	dG = g
	dH = h
	dI = hw
	dJ = hx
	dK = hy
	dL = j
	dM = 0
	dN = hz
	goto ah
aI:
	hq = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hq {
		goto aJ
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = hr
	if hr != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aJ:
	kE = Fn3260(m)
	a = m.M
	if kE != 0 {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = hp
	hs = m.G1
	if ae != 0 {
		goto cj
	}
	ht = 18628
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hs + ht
	kF = m.G38
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	kH = m.Env.PyErr_Format(m, kG, hs+37992, b+64)
	a = m.M
ci:
	hu = 0
	hv = 457
	hw = v
	hx = w
	hy = s
	hz = ae
	goto aH
Y:
	I = i
	J = d
	K = 460
	L = c
	N = g
	O = h
	P = l
	Q = k
	R = f
	S = j
	T = dt
	goto a
w:
	an = r
	ao = i
	ap = d
	aq = 461
	ar = c
	as = g
	at = h
	au = l
	av = k
	aw = f
	ax = j
	ay = 0
	goto h
aK:
	cs = hk
	ct = i
	cu = d
	cv = hl
	cw = c
	cx = g
	cy = h
	cz = l
	cA = k
	cB = f
	cC = hm
	cD = hn
	cE = ho
	goto ag
cl:
	I = i
	J = d
	K = dr
	L = c
	N = g
	O = h
	P = l
	Q = k
	R = f
	S = al
	T = ds
	goto a
u:
	fX = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fX {
		goto aL
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fY
	if fY != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aL:
	fZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fZ {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fZ + 1
cm:
	bJ = h
	bK = v
	bL = c
	bM = b
	bN = w
	bO = s
	bP = j
	bQ = d
	bR = c
	bS = g
	goto H
ca:
	fV = m.T0[ca].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if fV != 0 {
		o = fV
		be = E
		goto cc
	}
	fW = m.Env.PyErr_Occurred(m)
	a = m.M
	if fW == 0 {
		goto u
	}
	jI = m.G37
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	jK = Fn3238(m, fW, jJ)
	a = m.M
	if jK != 0 {
		goto cn
	}
	az = i
	aA = d
	aB = 457
	aC = c
	aD = g
	aE = h
	aF = v
	aG = w
	aH = s
	aI = j
	aJ = 0
	goto g
aA:
	*(*int32)(unsafe.Add(a, uint32(da))) = fU + 1
	db = da
	goto aB
cb:
	if fR <= E {
		goto u
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(i+16+E<<2)))
	fT = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < fT {
		db = c9
		goto aB
	}
	da = c9
	fU = fT
	goto aA
cn:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
aF:
	m.Env.X_Py_Dealloc(m, gl)
	a = m.M
	l = gm
	k = gn
	goto v
co:
	gg = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < gg {
		goto aM
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = gh
	if gh != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aM:
	jV = *(*int32)(unsafe.Add(a, uint32(y)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(jV)+112))
	ae = m.T0[dg].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	if ae != 0 {
		goto cp
	}
	hp = 0
	goto aI
aN:
	du = 457
	dv = 0
	goto X
ce:
	y = m.Env.PyObject_GetIter(m, o)
	a = m.M
	if y != 0 {
		goto co
	}
	goto aN
aD:
	*(*int32)(unsafe.Add(a, uint32(df))) = gc + 1
	bg = gd
	bh = df
	goto aE
cq:
	cd = *(*int32)(unsafe.Add(a, uint32(o)+16))
	ga = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < ga {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = ga + 1
cr:
	de = *(*int32)(unsafe.Add(a, uint32(o)+20))
	gb = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741824 <= gb {
		bg = cd
		bh = de
		goto aE
	}
	gc = gb
	gd = cd
	df = de
	goto aD
aC:
	if bf < 3 {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	jO = m.G1
	jP = m.G38
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	jR = m.Env.PyErr_Format(m, jQ, jO+88972, b+32)
	a = m.M
	goto aN
cd:
	f6 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if f6 == 2 {
		goto cq
	}
	bf = f6
	goto aC
cs:
	dd = 0
	f7 = 457
	if bf < dd {
		du = f7
		dv = dd
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bf
	f8 = m.G1
	if bf == 1 {
		goto ct
	}
	f9 = 18628
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = f8 + f9
	jS = m.G38
	jT = *(*int32)(unsafe.Add(a, uint32(jS)))
	jU = m.Env.PyErr_Format(m, jT, f8+37992, b+48)
	a = m.M
	du = f7
	dv = dd
	goto X
ct:
	f9 = 89434
	goto cu
cp:
	bi = m.T0[dg].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	if bi == 0 {
		hp = 1
		goto aI
	}
	gi = 0
	jW = m.T0[dg].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	jX = Fn3262(m, jW, 2)
	a = m.M
	if !(gi <= jX) {
		cf = h
		cg = gi
		ch = d
		ci = i
		cj = ae
		ck = 457
		cl = c
		cm = g
		cn = v
		co = w
		cp = s
		cq = j
		cr = y
		a6 = bi
		goto o
	}
	gj = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < gj {
		l = ae
		k = bi
		goto v
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = gk
	if gk != 0 {
		l = ae
		k = bi
		goto v
	}
	gl = y
	gm = ae
	gn = bi
	goto aF
ch:
	if s == 0 {
		goto Z
	}
	gw = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < gw {
		goto Z
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = gx
	if gx != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
Z:
	j0 = m.G11
	if f == j0 {
		goto aO
	}
	j1 = m.G12
	if f == j1 {
		goto aO
	}
	j2 = m.G5
	if f != j2 {
		goto cv
	}
aO:
	j3 = m.G11
	gz = base.B2i32(f == j3)
cw:
	if gz == 0 {
		E = be
		v = l
		w = k
		s = f
		goto t
	}
	gA = m.G1
	j4 = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[18])))
	di = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[42])))
	j5 = *(*int32)(unsafe.Add(a, uint32(di)+12))
	bj = m.Env.X_PyDict_GetItem_KnownHash(m, j4, di, j5)
	a = m.M
	if bj == 0 {
		goto cx
	}
	gB = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < gB {
		af = bj
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = gB + 1
	af = bj
aP:
	gE = 0
	p = Fn3265(m, k, af)
	a = m.M
	if p != 0 {
		goto cy
	}
	gF = 0
	cf = h
	cg = gF
	ch = d
	ci = i
	cj = gF
	ck = 460
	cl = c
	cm = g
	cn = l
	co = k
	cp = f
	cq = j
	cr = gE
	a6 = af
	goto o
cv:
	gy = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= gy {
		gz = gy
		goto cw
	}
	I = i
	J = d
	K = 459
	L = c
	N = g
	O = h
	P = l
	Q = k
	R = f
	S = j
	T = 0
	goto a
cx:
	gC = m.Env.PyErr_Occurred(m)
	a = m.M
	if gC == 0 {
		goto cz
	}
	j6 = m.G15
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)))
	j8 = m.Env.PyErr_GivenExceptionMatches(m, gC, j7)
	a = m.M
	if j8 == 0 {
		dt = dh
		goto Y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cz:
	gD = Fn3191(m, di)
	a = m.M
	if gD == 0 {
		dt = dh
		goto Y
	}
	af = gD
	goto aP
cy:
	gG = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gG {
		goto aQ
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gH
	if gH != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aQ:
	j9 = m.G11
	if p == j9 {
		goto aR
	}
	ka = m.G12
	if p == ka {
		goto aR
	}
	kb = m.G5
	if p != kb {
		goto cA
	}
aR:
	kc = m.G11
	gK = base.B2i32(p == kc)
cB:
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	if gK == 0 {
		goto cC
	}
	if 1073741823 < ag {
		goto aS
	}
	gL = ag + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = gL
	if gL != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aS:
	gM = m.G1
	kd = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[18])))
	dj = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[22])))
	ke = *(*int32)(unsafe.Add(a, uint32(dj)+12))
	bk = m.Env.X_PyDict_GetItem_KnownHash(m, kd, dj, ke)
	a = m.M
	if bk == 0 {
		goto cD
	}
	gN = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < gN {
		r = bk
		goto c
	}
	gO = gN + 1
	*(*int32)(unsafe.Add(a, uint32(bk))) = gO
	a4 = gO
	ah = bk
cE:
	if 1073741823 < a4 {
		r = ah
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = a4 + 1
	if a4 == 1073741823 {
		r = ah
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = a4
	if a4 != 0 {
		r = ah
		goto c
	}
	dl = ah
cF:
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
	r = dl
c:
	gQ = m.G1
	kj = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[18])))
	dm = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[43])))
	kk = *(*int32)(unsafe.Add(a, uint32(dm)+12))
	bl = m.Env.X_PyDict_GetItem_KnownHash(m, kj, dm, kk)
	a = m.M
	if bl == 0 {
		goto cG
	}
	gR = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < gR {
		ai = bl
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = gR + 1
	ai = bl
aT:
	q = Fn3265(m, k, ai)
	a = m.M
	if q != 0 {
		goto cH
	}
	cf = h
	cg = r
	ch = d
	ci = i
	cj = 0
	ck = 461
	cl = c
	cm = g
	cn = l
	co = k
	cp = f
	cq = j
	cr = gE
	a6 = ai
	goto o
cA:
	gI = 0
	gJ = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if gI <= gJ {
		gK = gJ
		goto cB
	}
	hu = gI
	hv = 460
	hw = l
	hx = k
	hy = f
	hz = p
	goto aH
aU:
	dt = 0
	goto Y
cC:
	if 1073741823 < ag {
		r = p
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ag + 1
	if ag == 1073741823 {
		r = p
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ag
	if ag != 0 {
		r = p
		goto c
	}
	dl = p
	goto cF
cD:
	gP = m.Env.PyErr_Occurred(m)
	a = m.M
	if gP == 0 {
		goto cI
	}
	kf = m.G15
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	kh = m.Env.PyErr_GivenExceptionMatches(m, gP, kg)
	a = m.M
	if kh == 0 {
		goto aU
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cI:
	dk = Fn3191(m, dj)
	a = m.M
	if dk == 0 {
		goto aU
	}
	ki = *(*int32)(unsafe.Add(a, uint32(dk)))
	a4 = ki
	ah = dk
	goto cE
cG:
	gS = m.Env.PyErr_Occurred(m)
	a = m.M
	if gS == 0 {
		goto cJ
	}
	kl = m.G15
	km = *(*int32)(unsafe.Add(a, uint32(kl)))
	kn = m.Env.PyErr_GivenExceptionMatches(m, gS, km)
	a = m.M
	if kn == 0 {
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cJ:
	gT = Fn3191(m, dm)
	a = m.M
	if gT == 0 {
		goto w
	}
	ai = gT
	goto aT
cH:
	gU = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gU {
		goto aV
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gV
	if gV != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aV:
	ko = m.G11
	if q == ko {
		goto aW
	}
	kp = m.G12
	if q == kp {
		goto aW
	}
	kq = m.G5
	if q != kq {
		goto cK
	}
aW:
	kr = m.G11
	gX = base.B2i32(q == kr)
cL:
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	if gX == 0 {
		goto cM
	}
	if 1073741823 < aj {
		goto aX
	}
	gY = aj + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = gY
	if gY != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aX:
	gZ = m.G1
	ks = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[18])))
	dn = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[19])))
	kt = *(*int32)(unsafe.Add(a, uint32(dn)+12))
	bm = m.Env.X_PyDict_GetItem_KnownHash(m, ks, dn, kt)
	a = m.M
	if bm == 0 {
		goto cN
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < g0 {
		z = bm
		goto d
	}
	g1 = g0 + 1
	*(*int32)(unsafe.Add(a, uint32(bm))) = g1
	a5 = g1
	ak = bm
cO:
	if 1073741823 < a5 {
		z = ak
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = a5 + 1
	if a5 == 1073741823 {
		z = ak
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = a5
	if a5 != 0 {
		z = ak
		goto d
	}
	dp = ak
cP:
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
	z = dp
d:
	al = Fn3264(m, r, z)
	a = m.M
	if al != 0 {
		goto cQ
	}
	hk = r
	hl = 461
	hm = j
	hn = 0
	ho = z
	goto aK
cK:
	gW = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if 0 <= gW {
		gX = gW
		goto cL
	}
	an = r
	ao = i
	ap = d
	aq = 461
	ar = c
	as = g
	at = h
	au = l
	av = k
	aw = f
	ax = j
	ay = q
	goto h
cM:
	if 1073741823 < aj {
		z = q
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aj + 1
	if aj == 1073741823 {
		z = q
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aj
	if aj != 0 {
		z = q
		goto d
	}
	dp = q
	goto cP
cN:
	g2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g2 == 0 {
		goto cR
	}
	ku = m.G15
	kv = *(*int32)(unsafe.Add(a, uint32(ku)))
	kw = m.Env.PyErr_GivenExceptionMatches(m, g2, kv)
	a = m.M
	if kw == 0 {
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cR:
	do = Fn3191(m, dn)
	a = m.M
	if do == 0 {
		goto w
	}
	kx = *(*int32)(unsafe.Add(a, uint32(do)))
	a5 = kx
	ak = do
	goto cO
cQ:
	g3 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < g3 {
		goto aY
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = g4
	if g4 != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aY:
	g5 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < g5 {
		goto aZ
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = g6
	if g6 != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aZ:
	if j == 0 {
		goto aa
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < g7 {
		goto aa
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = g8
	if g8 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aa:
	ky = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[15])))
	kz = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ha = *(*int32)(unsafe.Add(a, uint32(kz)+72))
	if ha == 0 {
		goto cS
	}
	kA = m.T0[ha].(func(*base.Module, int32, int32) int32)(m, f, g9)
	a = m.M
	am = kA
cT:
	hb = 462
	if am != 0 {
		goto cU
	}
	dr = hb
	ds = 0
a0:
	goto cl
cS:
	kB = m.Env.PyObject_GetAttr(m, f, g9)
	a = m.M
	am = kB
	goto cT
cU:
	dq = Fn3265(m, al, am)
	a = m.M
	if dq == 0 {
		dr = hb
		ds = am
		goto a0
	}
	hc = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < hc {
		goto a1
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = hd
	if hd != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
a1:
	B = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if B == 0 {
		he = 0
		hk = he
		hl = 462
		hm = al
		hn = he
		ho = dq
		goto aK
	}
	hf = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < hf {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = hf + 1
cV:
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = dq
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = f
	hg = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ce = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if hg <= ce {
		goto a2
	}
	if ce <= hg>>1 {
		goto a2
	}
	hh = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < hh {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = hh + 1
cW:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ce + 1
	kC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(kC+ce<<2))) = B
cX:
	hi = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < hi {
		E = be
		v = l
		w = k
		s = f
		j = al
		goto t
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = hj
	if hj != 0 {
		E = be
		v = l
		w = k
		s = f
		j = al
		goto t
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	E = be
	v = l
	w = k
	s = f
	j = al
	goto t
a2:
	kD = m.Env.PyList_Append(m, c, B)
	a = m.M
	if kD != -1 {
		goto cX
	}
	dr = 462
	ds = B
	goto a0
cj:
	ht = 89434
	goto ck
}
func Fn3619(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b6, gl, b, b7, aI, b8, bl, b9, bm, ca, bn, cb, gm, cc, gn, bo int32
	var cd, bp, ce, bq, cf, aJ, gp, gq, gr, gs, cg, gt, ch, ci, br, bs int32
	var gu, bt, bu, X, Y, gv, gw, gx, gy, cj, gz, g, h, i, ck, aK int32
	var gA, bv, I, gB, cl, bw, cm, bx, cn, gC, Z, k, l, co, cp, gD int32
	var gE, aa, cq, cr, cs, ct, gF, gG, v, cu, cv, cw, cx, cy, cz, cA int32
	var cB, cC, aL, gH, by, J, gI, cD, bz, cE, bA, cF, gJ, ab, n, o int32
	var cG, cH, gK, bB, gL, ar, cI, cJ, gM, gN, gO, bC, w, gP, cK, gQ int32
	var cL, gR, gS, j, cM, cN, gT, gU, ac, ad, cO, cP, bD, bE, cQ, cR int32
	var x, aM, K, aN, cS, as, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2 int32
	var c3, c4, c5, c6, c7, c8, c9, da, aO, db, dc, dd, aP, de, df, dg int32
	var aQ, dh, di, dj, aR, dk, dl, dm, dn, gV, aS, L, y, gW, do, gX int32
	var gY, gZ, g0, g1, bF, dp, bG, dq, g2, dr, bH, ds, g3, g4, bI, dt int32
	var c, du, g5, dv, g6, dw, g7, g8, z, dx, g9, dy, ha, dz, hb, hc int32
	var dA, bJ, dB, dC, hd, dD, he, dE, hf, hg, A, dF, hh, dG, hi, dH int32
	var hj, hk, dI, ae, dJ, dK, hl, dL, hm, dM, hn, ho, f, B, dN, hp int32
	var bK, hq, at, dO, dP, hr, hs, ht, dQ, p, hu, dR, hv, dS, hw, hx int32
	var N, dT, dU, dV, dW, dX, dY, bL, hy, hz, C, hA, dZ, hB, d0, hC int32
	var hD, O, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, hE, eb, ec, ed int32
	var hF, bM, hG, au, ee, ef, hH, hI, hJ, eg, q, hK, hL, av, aw, eh int32
	var ei, bN, bO, ej, ek, D, aT, aU, P, el, hM, em, en, eo, ep, eq int32
	var ax, er, aV, es, et, Q, R, d, r, e, ay, S, eu, ev, ew, ex int32
	var aW, ey, ez, eA, s, hN, bP, hO, eB, eC, bQ, eD, az, eE, bR, eF int32
	var bS, af, ag, eG, eH, eI, aX, eJ, eK, eL, eM, eN, eO, ah, aY, aZ int32
	var hP, hQ, a0, eP, eQ, eR, eS, eT, eU, ai, E, eV, a1, eW, eX, eY int32
	var eZ, e0, e1, aj, bT, e2, hR, T, F, hS, e3, hT, hU, hV, hW, hX int32
	var bU, e4, bV, e5, hY, e6, bW, e7, hZ, h0, bX, e8, ak, e9, fa, h1 int32
	var bY, h2, aA, fb, fc, h3, h4, h5, fd, t, h6, h7, aB, aC, fe, ff int32
	var bZ, b0, fg, fh, G, U, a2, a3, fi, h8, fj, fk, fl, fm, aD, b1 int32
	var fn, fo, aE, fp, u, a4, h9, fq, fr, b2, fs, aF, ft, b3, fu, al int32
	var am, b4, fv, fw, fx, a5, fy, fz, fA, fB, fC, fD, an, a6, a7, ia int32
	var ib, a8, fE, fF, fG, fH, fI, fJ, ao, H, fK, a9, fL, fM, fN, fO int32
	var b5, fP, fQ, fR, fS, fT, fU, V, W, ba, fV, fW, bb, fX, fY, bc int32
	var fZ, f0, bd, f1, f2, f3, ap, aq, f4, f5, f6, f7, be, f8, f9, bf int32
	var ga, gb, bg, gc, gd, aG, bh, ic, id, ie, bi, ge, gf, bj, gg, gh int32
	var bk, gi, gj, gk, aH int32
	var ig, ih int64
	_, _, _, _ = gr, hQ, ib, ie
	b6 = 0
	gl = m.G0
	b = gl - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	b7 = m.G1
	ig = *(*int64)(unsafe.Add(a, uint32(b7)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(b7)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ih
	if l3 == b6 {
		goto ak
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aI < 0 {
		goto g
	}
	if aI == 0 {
		goto ak
	}
	b8 = l1 + l2<<2
	switch l2 {
	case 0:
		goto aV
	case 1:
		goto al
	case 2:
		goto am
	case 3:
		goto aW
	default:
	}
aX:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	aJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aJ + 50630
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aJ + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aJ + 18628
	gp = m.G13
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	gr = m.Env.PyErr_Format(m, gq, aJ+88888, b)
	a = m.M
h:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bj == 0 {
		goto o
	}
	gg = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < gg {
		goto o
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = gh
	if gh != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
o:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bk == 0 {
		goto p
	}
	gi = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < gi {
		goto p
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = gj
	if gj != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
p:
	gk = m.G1
	Fn3477(m, gk+50623, 98, gk+1979)
	a = m.M
	aH = 0
i:
	m.G0 = b + 144
	return aH
g:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bi == 0 {
		goto h
	}
	ge = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < ge {
		goto h
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = gf
	if gf != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
	goto h
e:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	bh = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bh + 50630
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bh + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bh + 18628
	ic = m.G13
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	ie = m.Env.PyErr_Format(m, id, bh+88888, b+32)
	a = m.M
	goto g
aY:
	aG = Y + 2
	goto e
aZ:
	aG = Y + 3
	goto e
a0:
	aG = l2 + bs
	goto e
j:
	gz = *(*int32)(unsafe.Add(a, uint32(b)+72))
	g = *(*int32)(unsafe.Add(a, uint32(b)+68))
	h = *(*int32)(unsafe.Add(a, uint32(b)+64))
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = i
	ck = b + 84
	aK = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	gA = *(*int32)(unsafe.Add(a, uint32(aK)+92))
	bv = gA
a1:
	I = *(*int32)(unsafe.Add(a, uint32(bv)))
	if I == 0 {
		goto a2
	}
	gB = m.G5
	if I != gB {
		goto a3
	}
a2:
	cl = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	if cl != 0 {
		bv = cl
		goto a1
	}
	bw = 0
	Z = bw
	k = bw
	l = bw
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = h
	co = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < co {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = co + 1
a5:
	cp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cp
	gD = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h
	aa = m.Env.PyObject_VectorcallMethod(m, gE, b+80, int32(-2147483647), cp)
	a = m.M
	cq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cq {
		goto an
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cr
	if cr != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
an:
	if aa != 0 {
		goto a6
	}
	aj = 103
a7:
	bT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bT
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bT
	e2 = *(*int32)(unsafe.Add(a, uint32(aK)+88))
	hR = m.G15
	if e2 == bT {
		H = aj
		goto k
	}
	T = *(*int32)(unsafe.Add(a, uint32(e2)+4))
	F = *(*int32)(unsafe.Add(a, uint32(hR)))
	if T == F {
		goto q
	}
	hS = *(*int32)(unsafe.Add(a, uint32(F)+4))
	e3 = *(*int32)(unsafe.Add(a, uint32(hS)+84))
	if e3&67108864 == 0 {
		goto a8
	}
	hT = Fn3499(m, T, F)
	a = m.M
	bX = hT
ao:
	if bX == 0 {
		H = aj
		goto k
	}
q:
	e8 = m.G1
	Fn3477(m, e8+50623, aj, e8+1979)
	a = m.M
	Fn3478(m, aK, b+140, b+136, b+132)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(b)+136))
	e9 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < e9 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = e9 + 1
a9:
	fa = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[47])))
	bY = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[48])))
	h2 = *(*int32)(unsafe.Add(a, uint32(bY)+12))
	aA = m.Env.X_PyDict_GetItem_KnownHash(m, h1, bY, h2)
	a = m.M
	if aA == 0 {
		goto ba
	}
	fb = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < fb {
		t = aA
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = fb + 1
	t = aA
ap:
	h6 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	h7 = m.G28
	if h6 == h7 {
		goto bb
	}
	G = 0
	U = t
	a2 = -2147483647
	a3 = ck
r:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = G
	fi = 0
	h8 = Fn3502(m, U, a3, a2, fi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = h8
	if G == fi {
		goto s
	}
	fj = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fj {
		goto s
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fk
	if fk != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
s:
	fl = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fl {
		goto aq
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fm
	if fm != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aq:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aD == 0 {
		goto f
	}
	b1 = 0
	Fn3531(m, aD, b1, b1, b1)
	a = m.M
	fn = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < fn {
		goto f
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = fo
	if fo != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
f:
	aE = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fp = *(*int32)(unsafe.Add(a, uint32(aE)+92))
	u = *(*int32)(unsafe.Add(a, uint32(fp)))
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(fp))) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = a4
	if u == a4 {
		goto bc
	}
	h9 = m.G5
	if u != h9 {
		goto bd
	}
bc:
	if u == 0 {
		goto t
	}
	fq = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fq {
		goto t
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fr
	if fr != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
t:
	fu = 0
	al = fu
	am = fu
	b4 = a4
be:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b4
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = al
	Fn3478(m, aE, b+124, b+120, b+116)
	a = m.M
	fv = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < fv {
		goto ar
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = fw
	if fw != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ar:
	fx = *(*int32)(unsafe.Add(a, uint32(aE)+92))
	a5 = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = b4
	if a5 == 0 {
		goto u
	}
	fy = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fy {
		goto u
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = fz
	if fz != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
u:
	if am == 0 {
		goto v
	}
	fA = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < fA {
		goto v
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = fB
	if fB != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
v:
	if al == 0 {
		goto w
	}
	fC = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fC {
		goto w
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = fD
	if fD != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
w:
	an = *(*int32)(unsafe.Add(a, uint32(b)+116))
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if a7 == 0 {
		goto as
	}
	ia = *(*int32)(unsafe.Add(a, uint32(a7)+20))
	if ia == an {
		goto as
	}
	ib = m.Env.PyException_SetTraceback(m, a7, an)
	a = m.M
as:
	a8 = *(*int32)(unsafe.Add(a, uint32(aE)+88))
	*(*int32)(unsafe.Add(a, uint32(aE)+88)) = a7
	if a8 == 0 {
		goto x
	}
	fE = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < fE {
		goto x
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = fF
	if fF != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
x:
	if a6 == 0 {
		goto y
	}
	fG = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < fG {
		goto y
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = fH
	if fH != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
y:
	if an == 0 {
		goto z
	}
	fI = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < fI {
		goto z
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = fJ
	if fJ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
z:
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ao
	H = 106
k:
	fK = *(*int32)(unsafe.Add(a, uint32(aK)+92))
	a9 = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = Z
	if a9 == 0 {
		goto A
	}
	fL = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < fL {
		goto A
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = fM
	if fM != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
A:
	if l == 0 {
		goto B
	}
	fN = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fN {
		goto B
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fO
	if fO != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
B:
	b5 = 0
	if k == b5 {
		V = b5
		W = H
		goto c
	}
	fP = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fP {
		V = b5
		W = H
		goto c
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fQ
	fR = 0
	if fQ != 0 {
		V = fR
		W = H
		goto c
	}
	fS = fR
	fT = k
	fU = H
bf:
	m.Env.X_Py_Dealloc(m, fT)
	a = m.M
	V = fS
	W = fU
c:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if ba == 0 {
		goto C
	}
	fV = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < fV {
		goto C
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = fW
	if fW != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
C:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bb == 0 {
		goto D
	}
	fX = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < fX {
		goto D
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = fY
	if fY != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
D:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bc == 0 {
		goto E
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fZ {
		goto E
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = f0
	if f0 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
E:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bd == 0 {
		goto F
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < f1 {
		goto F
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = f2
	if f2 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
F:
	f3 = m.G1
	Fn3477(m, f3+50623, W, f3+1979)
	a = m.M
	ap = 0
	aq = V
at:
	if aa == 0 {
		goto G
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < f4 {
		goto G
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = f5
	if f5 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
G:
	if aq == 0 {
		goto H
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < f6 {
		goto H
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = f7
	if f7 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
H:
	be = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if be == 0 {
		goto I
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < f8 {
		goto I
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = f9
	if f9 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
I:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bf == 0 {
		goto J
	}
	ga = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < ga {
		goto J
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = gb
	if gb != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
J:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bg == 0 {
		aH = ap
		goto i
	}
	gc = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < gc {
		aH = ap
		goto i
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = gd
	if gd != 0 {
		aH = ap
		goto i
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
	aH = ap
	goto i
au:
	ch = 3
	ci = l2 & ch
	if ci == ch {
		bu = l2
		goto bg
	}
	br = b + 64 + l2<<2
	bs = 0
bh:
	gu = *(*int32)(unsafe.Add(a, uint32(br)))
	if gu == 0 {
		goto a0
	}
	bt = bs + 1
	if ci^bt != 3 {
		br = br + 4
		bs = bt
		goto bh
	}
	bu = l2 + bt
bg:
	if uint32(l2) < 3 {
		goto j
	}
	X = b + 64 + bu<<2
	Y = bu
bi:
	gv = *(*int32)(unsafe.Add(a, uint32(X)))
	if gv == 0 {
		aG = Y
		goto e
	}
	gw = *(*int32)(unsafe.Add(a, uint32(X+4)))
	if gw != 0 {
		goto bj
	}
	aG = Y + 1
	goto e
aV:
	gs = m.G1
	cg = 0
	gt = Fn3620(m, l3, b8, b+80, b+64, l2, aI, gs+50630, cg)
	a = m.M
	if gt < cg {
		goto g
	}
	goto au
ak:
	if l2 != 3 {
		goto aX
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l1)))
	cd = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < cd {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = cd + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < ce {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = ce + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < cf {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = cf + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bq
	goto j
al:
	bn = *(*int32)(unsafe.Add(a, uint32(l1)))
	cb = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < cb {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = cb + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bn
	gm = m.G1
	cc = 0
	gn = Fn3620(m, l3, b8, b+80, b+64, l2, aI, gm+50630, cc)
	a = m.M
	if gn < cc {
		goto g
	}
	if 2 < uint32(l2) {
		goto j
	}
	goto au
am:
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < ca {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = ca + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bm
	goto al
aW:
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < b9 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = b9 + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bl
	goto am
bj:
	gx = *(*int32)(unsafe.Add(a, uint32(X+8)))
	if gx == 0 {
		goto aY
	}
	gy = *(*int32)(unsafe.Add(a, uint32(X+12)))
	if gy == 0 {
		goto aZ
	}
	cj = Y + 4
	if cj != 3 {
		X = X + 16
		Y = cj
		goto bi
	}
	goto j
a3:
	cm = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cm {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = cm + 1
bq:
	bx = *(*int32)(unsafe.Add(a, uint32(I)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < cn {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = cn + 1
br:
	gC = m.Env.PyException_GetTraceback(m, I)
	a = m.M
	Z = I
	k = gC
	l = bx
	goto a4
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = g
	cs = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cs {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cs + 1
bs:
	ct = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ct
	gF = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g
	v = m.Env.PyObject_VectorcallMethod(m, gG, b+80, int32(-2147483647), ct)
	a = m.M
	cu = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cu {
		goto av
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cv
	if cv != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
av:
	if v == 0 {
		aj = 104
		goto a7
	}
	cw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cw
	if l == cw {
		goto K
	}
	cx = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cx {
		goto K
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cy
	if cy != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
K:
	if Z == 0 {
		goto L
	}
	cz = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cz {
		goto L
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cA
	if cA != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
L:
	if k == 0 {
		goto M
	}
	cB = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cB {
		goto M
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cC
	if cC != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
M:
	aL = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	gH = *(*int32)(unsafe.Add(a, uint32(aL)+92))
	by = gH
bt:
	J = *(*int32)(unsafe.Add(a, uint32(by)))
	if J == 0 {
		goto bu
	}
	gI = m.G5
	if J != gI {
		goto bv
	}
bu:
	cD = *(*int32)(unsafe.Add(a, uint32(by)+4))
	if cD != 0 {
		by = cD
		goto bt
	}
	bz = 0
	ab = bz
	n = bz
	o = bz
bw:
	cG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cG
	cH = m.G1
	gK = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[47])))
	bB = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[49])))
	gL = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	ar = m.Env.X_PyDict_GetItem_KnownHash(m, gK, bB, gL)
	a = m.M
	if ar == cG {
		goto bx
	}
	cI = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cI {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = cI + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ar
	w = ar
bz:
	gP = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[50])))
	gQ = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(gQ)+72))
	if cL == 0 {
		goto bA
	}
	gR = m.T0[cL].(func(*base.Module, int32, int32) int32)(m, w, cK)
	a = m.M
	j = gR
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = j
	if j == 0 {
		aO = w
		goto aw
	}
	cM = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cM {
		goto ax
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cN
	if cN != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	gT = *(*int32)(unsafe.Add(a, uint32(j)+4))
	gU = m.G28
	if gT == gU {
		goto bC
	}
	x = 0
	aM = b + 80 | 4
	K = j
	aN = -2147483645
N:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = gz
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = x
	cS = 0
	as = Fn3502(m, K, aM, aN, cS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = as
	if x == cS {
		goto O
	}
	cT = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cT {
		goto O
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cU
	if cU != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
O:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	cV = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cV {
		goto ay
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cW
	if cW != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ay:
	cX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cX
	if as == cX {
		goto bD
	}
	cY = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cY {
		goto az
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cZ
	if cZ != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
az:
	c0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c0
	if o == c0 {
		goto P
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < c1 {
		goto P
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = c2
	if c2 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
P:
	if ab == 0 {
		goto Q
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < c3 {
		goto Q
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = c4
	if c4 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
Q:
	if n == 0 {
		goto R
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c5 {
		goto R
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = c6
	if c6 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
R:
	c7 = m.G5
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < c8 {
		ap = c7
		aq = v
		goto at
	}
	c9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c9))) = c8 + 1
	ap = c9
	aq = v
	goto at
bv:
	cE = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cE {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = cE + 1
bE:
	bA = *(*int32)(unsafe.Add(a, uint32(J)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < cF {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = cF + 1
bF:
	gJ = m.Env.PyException_GetTraceback(m, J)
	a = m.M
	ab = J
	n = gJ
	o = bA
	goto bw
d:
	dd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dd
	aP = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aP == dd {
		goto S
	}
	de = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < de {
		goto S
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = df
	if df != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
S:
	dg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dg
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aQ == dg {
		goto T
	}
	dh = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < dh {
		goto T
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = di
	if di != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
T:
	dj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dj
	aR = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aR == dj {
		goto U
	}
	dk = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < dk {
		goto U
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = dl
	if dl != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
U:
	dm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(aL)+88))
	gV = m.G54
	aS = 109
	if dn == dm {
		E = aS
		goto l
	}
	L = *(*int32)(unsafe.Add(a, uint32(dn)+4))
	y = *(*int32)(unsafe.Add(a, uint32(gV)))
	if L == y {
		goto V
	}
	gW = *(*int32)(unsafe.Add(a, uint32(y)+4))
	do = *(*int32)(unsafe.Add(a, uint32(gW)+84))
	if do&67108864 == 0 {
		goto bG
	}
	gX = Fn3499(m, L, y)
	a = m.M
	bI = gX
aA:
	if bI == 0 {
		E = aS
		goto l
	}
V:
	dt = m.G1
	Fn3477(m, dt+50623, 109, dt+1979)
	a = m.M
	Fn3478(m, aL, b+132, b+128, b+136)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+128))
	du = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < du {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = du + 1
bH:
	g5 = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[51])))
	g6 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dw = *(*int32)(unsafe.Add(a, uint32(g6)+72))
	if dw == 0 {
		goto bI
	}
	g7 = m.T0[dw].(func(*base.Module, int32, int32) int32)(m, h, dv)
	a = m.M
	z = g7
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = z
	dx = 111
	if z == 0 {
		er = dx
		goto aB
	}
	g9 = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[52])))
	ha = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(ha)+76))
	if dz == 0 {
		goto bK
	}
	hb = m.T0[dz].(func(*base.Module, int32, int32, int32) int32)(m, c, dy, z)
	a = m.M
	dA = hb
bL:
	bJ = 0
	if dA < bJ {
		Q = bJ
		R = dx
		goto b
	}
	dB = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dB {
		goto aC
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dC
	if dC != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aC:
	hd = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[51])))
	he = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dE = *(*int32)(unsafe.Add(a, uint32(he)+72))
	if dE == 0 {
		goto bM
	}
	hf = m.T0[dE].(func(*base.Module, int32, int32) int32)(m, g, dD)
	a = m.M
	A = hf
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = A
	dF = 112
	if A == 0 {
		Q = bJ
		R = dF
		goto b
	}
	hh = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[53])))
	hi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dH = *(*int32)(unsafe.Add(a, uint32(hi)+76))
	if dH == 0 {
		goto bO
	}
	hj = m.T0[dH].(func(*base.Module, int32, int32, int32) int32)(m, c, dG, A)
	a = m.M
	dI = hj
bP:
	ae = 0
	if ae <= dI {
		goto bQ
	}
	d = 0
	r = dF
	e = ae
a:
	ay = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	S = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = S
	if e == S {
		goto W
	}
	eu = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eu {
		goto W
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ev
	if ev != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
W:
	if d == 0 {
		goto X
	}
	ew = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ew {
		goto X
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ex
	if ex != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
X:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aW == 0 {
		goto Y
	}
	ey = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < ey {
		goto Y
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = ez
	if ez != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
Y:
	eA = *(*int32)(unsafe.Add(a, uint32(ay)+92))
	s = *(*int32)(unsafe.Add(a, uint32(eA)))
	hN = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(eA))) = hN
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bP
	if s == bP {
		goto bR
	}
	hO = m.G5
	if s != hO {
		goto bS
	}
bR:
	if s == 0 {
		goto Z
	}
	eB = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eB {
		goto Z
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eC
	if eC != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
Z:
	eF = 0
	bS = bP
	af = eF
	ag = eF
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bS
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ag
	Fn3478(m, ay, b+104, b+108, b+112)
	a = m.M
	eG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eG {
		goto aD
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eH
	if eH != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aD:
	eI = *(*int32)(unsafe.Add(a, uint32(ay)+92))
	aX = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = bS
	if aX == 0 {
		goto aa
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < eJ {
		goto aa
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = eK
	if eK != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
aa:
	if af == 0 {
		goto ab
	}
	eL = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < eL {
		goto ab
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = eM
	if eM != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ab:
	if ag == 0 {
		goto ac
	}
	eN = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < eN {
		goto ac
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = eO
	if eO != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ac:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+112))
	aY = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aZ == 0 {
		goto aE
	}
	hP = *(*int32)(unsafe.Add(a, uint32(aZ)+20))
	if hP == ah {
		goto aE
	}
	hQ = m.Env.PyException_SetTraceback(m, aZ, ah)
	a = m.M
aE:
	a0 = *(*int32)(unsafe.Add(a, uint32(ay)+88))
	*(*int32)(unsafe.Add(a, uint32(ay)+88)) = aZ
	if a0 == 0 {
		goto ad
	}
	eP = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < eP {
		goto ad
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = eQ
	if eQ != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
ad:
	if aY == 0 {
		goto ae
	}
	eR = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < eR {
		goto ae
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = eS
	if eS != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
ae:
	if ah == 0 {
		goto af
	}
	eT = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < eT {
		goto af
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = eU
	if eU != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
af:
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ai
	E = r
l:
	eV = *(*int32)(unsafe.Add(a, uint32(aL)+92))
	a1 = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = ab
	if a1 == 0 {
		goto ag
	}
	eW = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < eW {
		goto ag
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = eX
	if eX != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
ag:
	if o == 0 {
		goto ah
	}
	eY = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eY {
		goto ah
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eZ
	if eZ != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ah:
	if n == 0 {
		V = v
		W = E
		goto c
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < e0 {
		V = v
		W = E
		goto c
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = e1
	if e1 != 0 {
		V = v
		W = E
		goto c
	}
	fS = v
	fT = n
	fU = E
	goto bf
bx:
	cJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cJ == 0 {
		goto bU
	}
	gM = m.G15
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	gO = m.Env.PyErr_GivenExceptionMatches(m, cJ, gN)
	a = m.M
	if gO == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bU:
	bC = Fn3501(m, bB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bC
	if bC == 0 {
		goto d
	}
	w = bC
	goto bz
bA:
	gS = m.Env.PyObject_GetAttr(m, w, cK)
	a = m.M
	j = gS
	goto bB
aw:
	db = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < db {
		goto d
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = dc
	if dc != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	goto d
bC:
	ac = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cO = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cO {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = cO + 1
bV:
	cP = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cP {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = cP + 1
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ad
	bD = 4
	bE = b + 80
	cQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cQ {
		x = ac
		aM = bE
		K = ad
		aN = bD
		goto N
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cR
	if cR != 0 {
		x = ac
		aM = bE
		K = ad
		aN = bD
		goto N
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	x = ac
	aM = bE
	K = ad
	aN = bD
	goto N
bD:
	da = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if da == 0 {
		goto d
	}
	aO = da
	goto aw
bG:
	gY = *(*int32)(unsafe.Add(a, uint32(L)+4))
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)+84))
	if -1 < gZ {
		goto m
	}
	if -1 < do {
		goto m
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(L)+84))
	if g0&1073741824 == 0 {
		goto m
	}
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(y)+87)))
	if g1&64 == 0 {
		goto m
	}
	bF = *(*int32)(unsafe.Add(a, uint32(L)+172))
	if bF == 0 {
		goto bX
	}
	dp = *(*int32)(unsafe.Add(a, uint32(bF)+8))
	if dp < 1 {
		E = aS
		goto l
	}
	bG = bF + 16
	dq = dp
bY:
	g2 = *(*int32)(unsafe.Add(a, uint32(bG)))
	if g2 == y {
		goto V
	}
	dr = dq + -1
	if dr == 0 {
		E = aS
		goto l
	}
	bG = bG + 4
	dq = dr
	goto bY
m:
	g4 = m.Env.PyErr_GivenExceptionMatches(m, L, y)
	a = m.M
	bI = g4
	goto aA
bX:
	bH = L
bZ:
	if bH == 0 {
		goto b0
	}
	ds = *(*int32)(unsafe.Add(a, uint32(bH)+128))
	if ds != y {
		bH = ds
		goto bZ
	}
	goto V
b0:
	g3 = m.G18
	bI = base.B2i32(y == g3)
	goto aA
bI:
	g8 = m.Env.PyObject_GetAttr(m, h, dv)
	a = m.M
	z = g8
	goto bJ
b:
	d = Q
	r = R
	e = 0
	goto a
aF:
	Q = 0
	R = 114
	goto b
b1:
	aV = 0
	Fn3531(m, ax, aV, aV, aV)
	a = m.M
	es = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < es {
		goto aG
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = et
	if et != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	Q = aV
	R = eq
	goto b
aB:
	Q = 0
	R = er
	goto b
bK:
	hc = m.Env.PyObject_SetAttr(m, c, dy, z)
	a = m.M
	dA = hc
	goto bL
bM:
	hg = m.Env.PyObject_GetAttr(m, g, dD)
	a = m.M
	A = hg
	goto bN
bO:
	hk = m.Env.PyObject_SetAttr(m, c, dG, A)
	a = m.M
	dI = hk
	goto bP
bQ:
	dJ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dJ {
		goto aH
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dK
	if dK != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aH:
	hl = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[54])))
	hm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dM = *(*int32)(unsafe.Add(a, uint32(hm)+72))
	if dM == 0 {
		goto b2
	}
	hn = m.T0[dM].(func(*base.Module, int32, int32) int32)(m, c, dL)
	a = m.M
	f = hn
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = f
	B = 113
	if f != 0 {
		goto b4
	}
	d = 0
	r = B
	e = ae
	goto a
b2:
	ho = m.Env.PyObject_GetAttr(m, c, dL)
	a = m.M
	f = ho
	goto b3
b4:
	dN = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[47])))
	bK = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[54])))
	hq = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	at = m.Env.X_PyDict_GetItem_KnownHash(m, hp, bK, hq)
	a = m.M
	if at == 0 {
		goto b5
	}
	dO = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dO {
		p = at
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = dO + 1
	p = at
aI:
	hu = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[55])))
	hv = *(*int32)(unsafe.Add(a, uint32(p)+4))
	dS = *(*int32)(unsafe.Add(a, uint32(hv)+72))
	if dS == 0 {
		goto b6
	}
	hw = m.T0[dS].(func(*base.Module, int32, int32) int32)(m, p, dR)
	a = m.M
	N = hw
b7:
	if N == 0 {
		d = p
		r = B
		e = ae
		goto a
	}
	dT = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dT {
		goto aJ
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dU
	if dU != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aJ:
	dV = 0
	dW = Fn3621(m, f, N)
	a = m.M
	if dV <= dW {
		goto b8
	}
	d = dV
	r = B
	e = N
	goto a
b5:
	dP = m.Env.PyErr_Occurred(m)
	a = m.M
	if dP == 0 {
		goto aK
	}
	hr = m.G15
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	ht = m.Env.PyErr_GivenExceptionMatches(m, dP, hs)
	a = m.M
	if ht != 0 {
		goto b9
	}
	d = 0
	r = B
	e = ae
	goto a
aK:
	dQ = Fn3501(m, bK)
	a = m.M
	if dQ != 0 {
		p = dQ
		goto aI
	}
	d = 0
	r = B
	e = ae
	goto a
b9:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aK
b6:
	hx = m.Env.PyObject_GetAttr(m, p, dR)
	a = m.M
	N = hx
	goto b7
b8:
	dX = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dX {
		goto aL
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dY
	if dY != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aL:
	if dW != 0 {
		goto ca
	}
	bL = 0
	hy = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[54])))
	C = Fn3481(m, hz)
	a = m.M
	if C == bL {
		Q = bL
		R = B
		goto b
	}
	hA = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[56])))
	hB = *(*int32)(unsafe.Add(a, uint32(C)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(hB)+72))
	if d0 == 0 {
		goto cb
	}
	hC = m.T0[d0].(func(*base.Module, int32, int32) int32)(m, C, dZ)
	a = m.M
	O = hC
cc:
	if O == 0 {
		d = bL
		r = B
		e = C
		goto a
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < d1 {
		goto aM
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = d2
	if d2 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aM:
	d3 = 0
	d4 = Fn3621(m, f, O)
	a = m.M
	if d3 <= d4 {
		goto cd
	}
	d = O
	r = B
	e = d3
	goto a
aN:
	ed = m.G1
	hF = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[47])))
	bM = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[48])))
	hG = *(*int32)(unsafe.Add(a, uint32(bM)+12))
	au = m.Env.X_PyDict_GetItem_KnownHash(m, hF, bM, hG)
	a = m.M
	if au == 0 {
		goto ce
	}
	ee = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < ee {
		q = au
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = ee + 1
	q = au
aO:
	hK = *(*int32)(unsafe.Add(a, uint32(q)+4))
	hL = m.G28
	if hK == hL {
		goto cf
	}
	D = 0
	aT = ck
	aU = -2147483647
	P = q
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D
	el = 0
	hM = Fn3502(m, P, aT, aU, el)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = hM
	if D == el {
		goto aj
	}
	em = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < em {
		goto aj
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = en
	if en != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aj:
	eo = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eo {
		goto aP
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ep
	if ep != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aP:
	eq = 114
	ax = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if ax != 0 {
		goto b1
	}
	er = eq
	goto aB
ca:
	eb = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eb {
		goto aQ
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ec
	if ec != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	goto aN
cb:
	hD = m.Env.PyObject_GetAttr(m, C, dZ)
	a = m.M
	O = hD
	goto cc
cd:
	d5 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < d5 {
		goto aR
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = d6
	if d6 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aR:
	d7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < d7 {
		goto aS
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = d8
	if d8 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aS:
	d9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d9
	if d4 != 0 {
		goto aN
	}
	ea = 0
	hE = m.G5
	Fn3531(m, c, ea, ea, hE)
	a = m.M
	Q = d9
	R = 116
	goto b
ce:
	ef = m.Env.PyErr_Occurred(m)
	a = m.M
	if ef == 0 {
		goto cg
	}
	hH = m.G15
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	hJ = m.Env.PyErr_GivenExceptionMatches(m, ef, hI)
	a = m.M
	if hJ == 0 {
		goto aF
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cg:
	eg = Fn3501(m, bM)
	a = m.M
	if eg == 0 {
		goto aF
	}
	q = eg
	goto aO
cf:
	av = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(q)+12))
	eh = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < eh {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = eh + 1
ch:
	ei = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < ei {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = ei + 1
ci:
	bN = 2
	bO = b + 80
	ej = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ej {
		D = aw
		aT = bO
		aU = bN
		P = av
		goto ai
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ek
	if ek != 0 {
		D = aw
		aT = bO
		aU = bN
		P = av
		goto ai
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	D = aw
	aT = bO
	aU = bN
	P = av
	goto ai
bS:
	bQ = *(*int32)(unsafe.Add(a, uint32(s)+4))
	eD = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < eD {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = eD + 1
cj:
	az = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if az != 0 {
		goto ck
	}
	bR = 0
aT:
	bS = s
	af = bQ
	ag = bR
	goto bT
ck:
	eE = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < eE {
		bR = az
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = eE + 1
	bR = az
	goto aT
a8:
	hU = *(*int32)(unsafe.Add(a, uint32(T)+4))
	hV = *(*int32)(unsafe.Add(a, uint32(hU)+84))
	if -1 < hV {
		goto n
	}
	if -1 < e3 {
		goto n
	}
	hW = *(*int32)(unsafe.Add(a, uint32(T)+84))
	if hW&1073741824 == 0 {
		goto n
	}
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(F)+87)))
	if hX&64 == 0 {
		goto n
	}
	bU = *(*int32)(unsafe.Add(a, uint32(T)+172))
	if bU == 0 {
		goto cl
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(bU)+8))
	if e4 < 1 {
		H = aj
		goto k
	}
	bV = bU + 16
	e5 = e4
cm:
	hY = *(*int32)(unsafe.Add(a, uint32(bV)))
	if hY == F {
		goto q
	}
	e6 = e5 + -1
	if e6 == 0 {
		H = aj
		goto k
	}
	bV = bV + 4
	e5 = e6
	goto cm
n:
	h0 = m.Env.PyErr_GivenExceptionMatches(m, T, F)
	a = m.M
	bX = h0
	goto ao
cl:
	bW = T
cn:
	if bW == 0 {
		goto co
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(bW)+128))
	if e7 != F {
		bW = e7
		goto cn
	}
	goto q
co:
	hZ = m.G18
	bX = base.B2i32(F == hZ)
	goto ao
ba:
	fc = m.Env.PyErr_Occurred(m)
	a = m.M
	if fc == 0 {
		goto cp
	}
	h3 = m.G15
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	h5 = m.Env.PyErr_GivenExceptionMatches(m, fc, h4)
	a = m.M
	if h5 == 0 {
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cp:
	fd = Fn3501(m, bY)
	a = m.M
	if fd == 0 {
		goto f
	}
	t = fd
	goto ap
bb:
	aB = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(t)+12))
	fe = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fe {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = fe + 1
cq:
	ff = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ff {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = ff + 1
cr:
	bZ = 2
	b0 = b + 80
	fg = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fg {
		G = aC
		U = aB
		a2 = bZ
		a3 = b0
		goto r
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fh
	if fh != 0 {
		G = aC
		U = aB
		a2 = bZ
		a3 = b0
		goto r
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	G = aC
	U = aB
	a2 = bZ
	a3 = b0
	goto r
bd:
	b2 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	fs = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < fs {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = fs + 1
cs:
	aF = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if aF != 0 {
		goto ct
	}
	b3 = 0
aU:
	al = b3
	am = b2
	b4 = u
	goto be
ct:
	ft = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ft {
		b3 = aF
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = ft + 1
	b3 = aF
	goto aU
}
func Fn3749(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cu, gE, b, gF, bs, bt, cv, gG, cw, gH, aw, gI, bu, cx, gJ, bv int32
	var cy, ax, gK, cz, cA, gL, gM, gN, cB, cC, bw, cD, bx, aW, aF, aX int32
	var by, bz, ay, gO, bA, Q, gP, cE, bB, cF, bC, cG, gQ, R, S, T int32
	var cH, gR, bD, gS, aG, cI, cJ, gT, gU, gV, cK, A, gW, cL, gX, cM int32
	var gY, gZ, B, cN, cO, cP, g0, g1, cQ, g2, g3, g4, r, cR, cS, g5 int32
	var g6, cT, cU, cV, g7, bE, aY, cW, U, cX, cY, cZ, c0, c1, c2, c3 int32
	var bF, c4, c5, bG, c6, g8, c7, g9, ha, hb, hc, hd, aZ, c8, c9, da int32
	var he, bH, db, hf, hg, dc, e, az, hh, bI, V, hi, dd, bJ, de, bK int32
	var df, hj, W, X, Y, dg, hk, bL, hl, aH, dh, di, hm, hn, ho, dj int32
	var C, hp, dk, hq, dl, hr, hs, D, dm, dn, do, ht, hu, dp, hv, hw int32
	var hx, s, dq, dr, hy, hz, ds, dt, du, hA, bM, a0, dv, Z, dw, dx int32
	var dy, dz, dA, dB, dC, a1, dD, bN, bO, bP, dE, hB, dF, hC, hD, hE int32
	var hF, hG, a2, dG, dH, dI, hH, bQ, dJ, hI, hJ, dK, d, dL, dM, hK int32
	var hL, dN, dO, hM, hN, dP, aa, hO, bR, ab, hP, dQ, bS, dR, bT, dS int32
	var hQ, ac, p, t, dT, hR, bU, hS, aI, dU, dV, hT, hU, hV, bV, ad int32
	var hW, dW, hX, dX, hY, hZ, q, dY, dZ, d0, d1, h0, bW, h1, aJ, d2 int32
	var d3, h2, h3, h4, d4, E, h5, d5, h6, d6, h7, h8, x, d7, d8, d9 int32
	var bX, h9, ia, aA, ea, bY, eb, ec, ed, ib, ic, aB, aK, ee, ef, bZ int32
	var b0, eg, eh, ae, K, a3, a4, ei, aC, ej, ek, el, em, en, eo, ep int32
	var eq, er, es, et, eu, ev, ew, b1, aD, ex, ey, ez, eA, eB, a5, eC int32
	var eD, eE, a6, eF, eG, eH, a7, id, af, L, ie, eI, ig, ih, ii, ij int32
	var ik, b2, eJ, eK, b3, il, eL, b4, eM, im, in, b5, io, b6, eN, ip int32
	var ag, N, iq, eO, ir, is, it, iu, iv, b7, eP, eQ, b8, iw, eR, b9 int32
	var eS, ix, iy, ca, iz, iA, iB, a8, iC, cb, iD, aL, eT, eU, iE, iF int32
	var iG, eV, F, iH, eW, iI, eX, iJ, iK, G, eY, eZ, e0, iL, iM, aM int32
	var aN, e1, e2, cc, cd, e3, e4, ah, O, a9, ba, e5, aO, e6, e7, e8 int32
	var e9, bb, fa, fb, fc, bc, fd, fe, ff, bd, fg, fh, fi, be, fj, fk int32
	var fl, fm, fn, fo, fp, fq, f, ce, iN, iO, fr, iP, fs, iQ, ft, iR int32
	var iS, g, cf, iT, iU, iV, iW, fu, fv, fw, ai, fx, bf, y, aP, cg int32
	var aj, fy, fz, ak, ch, iX, iY, fA, iZ, fB, i0, fC, i1, i2, h, ci int32
	var i3, i4, i5, i6, fD, fE, fF, al, fG, fH, z, aQ, cj, am, fI, fJ int32
	var u, v, c, H, fK, fL, i7, ck, i8, aR, fM, fN, i9, ja, jb, fO int32
	var cl, an, jc, fP, jd, fQ, je, jf, w, fR, fS, cm, fT, jg, cn, fU int32
	var jh, co, ji, jj, jk, bg, cp, fV, fW, fX, fY, aS, fZ, f0, f1, f2 int32
	var jl, bh, f3, f4, cq, f5, f6, f7, f8, f9, ga, gb, cr, cs, gc, gd int32
	var ao, ap, ge, bi, gf, gg, gh, gi, aT, gj, gk, j, i, k, l, n int32
	var o, bj, gl, gm, I, aq, ar, J, as, aE, bk, gn, gp, bl, gq, gr int32
	var gs, gt, gu, ct, bm, bn, bo, bp, bq, gv, gw, at, P, au, av, gx int32
	var gy, gz, gA, br, gB, gC, gD, aU, aV int32
	var jm int64
	_ = gN
	cu = 0
	gE = m.G0
	b = gE - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cu
	gF = m.G1
	jm = *(*int64)(unsafe.Add(a, uint32(gF)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = jm
	if l3 == cu {
		goto aa
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bs <= -1 {
		goto g
	}
	if bs == 0 {
		goto aa
	}
	switch l2 {
	case 0:
		goto ab
	case 1:
		goto aU
	default:
	}
aV:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	ax = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ax + 40643
	gK = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gK
	if -1 < l2 {
		goto aW
	}
	cz = ax + 5029
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cz
	if -1 < l2 {
		goto aY
	}
	cA = ax + 18628
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cA
	gL = m.G13
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	gN = m.Env.PyErr_Format(m, gM, ax+88888, b)
	a = m.M
g:
	gD = m.G1
	Fn3477(m, gD+40636, 1507, gD+1979)
	a = m.M
	aU = b
	aV = 0
i:
	m.G0 = aU + 48
	return aV
ac:
	by = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = by
	bz = b + 28
	ay = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	gO = *(*int32)(unsafe.Add(a, uint32(ay)+92))
	bA = gO
a0:
	Q = *(*int32)(unsafe.Add(a, uint32(bA)))
	if Q == 0 {
		goto a1
	}
	gP = m.G5
	if Q != gP {
		goto a2
	}
a1:
	cE = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	if cE != 0 {
		bA = cE
		goto a0
	}
	bB = 0
	R = bB
	S = bB
	T = bB
a3:
	cH = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[47])))
	bD = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[58])))
	gS = *(*int32)(unsafe.Add(a, uint32(bD)+12))
	aG = m.Env.X_PyDict_GetItem_KnownHash(m, gR, bD, gS)
	a = m.M
	if aG == 0 {
		goto a4
	}
	cI = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < cI {
		A = aG
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = cI + 1
	A = aG
ad:
	gW = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[59])))
	gX = *(*int32)(unsafe.Add(a, uint32(A)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(gX)+72))
	if cM == 0 {
		goto a5
	}
	gY = m.T0[cM].(func(*base.Module, int32, int32) int32)(m, A, cL)
	a = m.M
	B = gY
a6:
	if B == 0 {
		bF = A
		goto q
	}
	cN = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cN {
		goto ae
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cO
	if cO != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	cP = *(*int32)(unsafe.Add(a, uint32(B)+4))
	g0 = m.G9
	g1 = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[60])))
	if cP == g0 {
		goto a7
	}
	g2 = m.G22
	if cP != g2 {
		goto a8
	}
a7:
	g3 = Fn3734(m, B, cQ)
	a = m.M
	r = g3
a9:
	if r != 0 {
		goto ba
	}
	c4 = B
	c5 = 0
bb:
	Fn3459(m, c5)
	a = m.M
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bG
	Fn3459(m, c4)
	a = m.M
	c6 = *(*int32)(unsafe.Add(a, uint32(ay)+88))
	if c6 == bG {
		c7 = bG
		goto bc
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(c6)+4))
	c7 = g8
bc:
	g9 = m.G38
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	hb = m.G46
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	hd = Fn3532(m, c7, hc, ha)
	a = m.M
	if hd == 0 {
		goto bd
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(ay)+88))
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(ay)+88)) = c8
	if aZ == c8 {
		goto r
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < c9 {
		goto r
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = da
	if da != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
r:
	he = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[61])))
	db = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < db {
		dc = bH
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = db + 1
	hf = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[61])))
	dc = hg
be:
	Fn3479(m, ay, S, R, T)
	a = m.M
	e = dc
j:
	az = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	hh = *(*int32)(unsafe.Add(a, uint32(az)+92))
	bI = hh
bf:
	V = *(*int32)(unsafe.Add(a, uint32(bI)))
	if V == 0 {
		goto bg
	}
	hi = m.G5
	if V != hi {
		goto bh
	}
bg:
	dd = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	if dd != 0 {
		bI = dd
		goto bf
	}
	bJ = 0
	W = bJ
	X = bJ
	Y = bJ
bi:
	dg = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[47])))
	bL = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[58])))
	hl = *(*int32)(unsafe.Add(a, uint32(bL)+12))
	aH = m.Env.X_PyDict_GetItem_KnownHash(m, hk, bL, hl)
	a = m.M
	if aH == 0 {
		goto bj
	}
	dh = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dh {
		C = aH
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = dh + 1
	C = aH
af:
	hp = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[59])))
	hq = *(*int32)(unsafe.Add(a, uint32(C)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(hq)+72))
	if dl == 0 {
		goto bk
	}
	hr = m.T0[dl].(func(*base.Module, int32, int32) int32)(m, C, dk)
	a = m.M
	D = hr
bl:
	if D != 0 {
		goto bm
	}
	bN = 0
	bO = C
ag:
	Fn3459(m, bN)
	a = m.M
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bP
	Fn3459(m, bO)
	a = m.M
	dE = *(*int32)(unsafe.Add(a, uint32(az)+88))
	if dE == bP {
		dF = bP
		goto bn
	}
	hB = *(*int32)(unsafe.Add(a, uint32(dE)+4))
	dF = hB
bn:
	hC = m.G38
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	hE = m.G46
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	hG = Fn3532(m, dF, hF, hD)
	a = m.M
	if hG == 0 {
		goto bo
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(az)+88))
	dG = 0
	*(*int32)(unsafe.Add(a, uint32(az)+88)) = dG
	if a2 == dG {
		goto s
	}
	dH = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < dH {
		goto s
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = dI
	if dI != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
s:
	hH = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[61])))
	dJ = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < dJ {
		dK = bQ
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = dJ + 1
	hI = m.G1
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[61])))
	dK = hJ
bp:
	Fn3479(m, az, X, W, Y)
	a = m.M
	d = dK
k:
	dL = 0
	dM = 1538
	hK = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[61])))
	dN = Fn3750(m, e, hL)
	a = m.M
	if dL <= dN {
		goto bq
	}
	j = dL
	i = b
	k = 0
	l = e
	n = d
	o = dM
a:
	bj = *(*int32)(unsafe.Add(a, uint32(i)+44))
	if bj == 0 {
		goto t
	}
	gl = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < gl {
		goto t
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = gm
	if gm != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
t:
	I = j
	aq = n
	ar = l
	J = i
	as = k
	aE = o
h:
	bk = *(*int32)(unsafe.Add(a, uint32(J)+40))
	if bk == 0 {
		goto u
	}
	gn = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < gn {
		goto u
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = gp
	if gp != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
u:
	bl = *(*int32)(unsafe.Add(a, uint32(J)+36))
	if bl == 0 {
		goto v
	}
	gq = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < gq {
		goto v
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = gr
	if gr != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
v:
	if I == 0 {
		goto w
	}
	gs = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < gs {
		goto w
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = gt
	if gt != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
w:
	gu = m.G1
	Fn3477(m, gu+40636, aE, gu+1979)
	a = m.M
	ct = 0
	if ar == ct {
		at = aq
		P = J
		au = as
		av = ct
		goto x
	}
	bm = aq
	bn = ar
	bo = J
	bp = as
	bq = ct
br:
	gv = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < gv {
		at = bm
		P = bo
		au = bp
		av = bq
		goto x
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = gw
	if gw != 0 {
		at = bm
		P = bo
		au = bp
		av = bq
		goto x
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
	at = bm
	P = bo
	au = bp
	av = bq
x:
	if at == 0 {
		goto y
	}
	gx = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < gx {
		goto y
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = gy
	if gy != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
y:
	if au == 0 {
		goto z
	}
	gz = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < gz {
		goto z
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = gA
	if gA != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
z:
	br = *(*int32)(unsafe.Add(a, uint32(P)+20))
	if br == 0 {
		aU = P
		aV = av
		goto i
	}
	gB = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < gB {
		aU = P
		aV = av
		goto i
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = gC
	if gC != 0 {
		aU = P
		aV = av
		goto i
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
	aU = P
	aV = av
	goto i
l:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aF
	aX = aF
	goto ac
A:
	*(*int32)(unsafe.Add(a, uint32(aW))) = bx + 1
	aF = aW
	goto l
bs:
	bw = *(*int32)(unsafe.Add(a, uint32(l1)))
	cD = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741824 <= cD {
		aF = bw
		goto l
	}
	bx = cD
	aW = bw
	goto A
bt:
	if aw == 0 {
		goto g
	}
	cB = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < cB {
		goto g
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = cC
	if cC != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	goto g
aa:
	switch l2 {
	case 0:
		goto bu
	case 1:
		goto bs
	default:
		goto aV
	}
ab:
	gG = m.G1
	cw = 0
	gH = Fn3620(m, l3, l1+l2<<2, b+24, b+20, l2, bs, gG+40643, cw)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if gH < cw {
		goto bt
	}
	if aw != 0 {
		aX = aw
		goto ac
	}
	gI = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[62])))
	cx = *(*int32)(unsafe.Add(a, uint32(bu)))
	if cx < 1073741824 {
		bx = cx
		aW = bu
		goto A
	}
	aF = bu
	goto l
aU:
	bt = *(*int32)(unsafe.Add(a, uint32(l1)))
	cv = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < cv {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = cv + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bt
	goto ab
bu:
	gJ = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[62])))
	cy = *(*int32)(unsafe.Add(a, uint32(bv)))
	if cy < 1073741824 {
		bx = cy
		aW = bv
		goto A
	}
	aF = bv
	goto l
aW:
	cz = ax + 4318
	goto aX
aY:
	cA = ax + 89434
	goto aZ
a2:
	cF = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cF {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = cF + 1
bw:
	bC = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < cG {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = cG + 1
bx:
	gQ = m.Env.PyException_GetTraceback(m, Q)
	a = m.M
	R = Q
	S = bC
	T = gQ
	goto a3
m:
	ge = *(*int32)(unsafe.Add(a, uint32(aa)+92))
	bi = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = ac
	if bi == 0 {
		goto B
	}
	gf = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < gf {
		goto B
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = gg
	if gg != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
B:
	if p == 0 {
		goto C
	}
	gh = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < gh {
		goto C
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = gi
	if gi != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
C:
	aT = 0
	if t == aT {
		j = ao
		i = b
		k = aT
		l = e
		n = d
		o = ap
		goto a
	}
	gj = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gj {
		j = ao
		i = b
		k = aT
		l = e
		n = d
		o = ap
		goto a
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gk
	if gk != 0 {
		j = ao
		i = b
		k = aT
		l = e
		n = d
		o = ap
		goto a
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	j = ao
	i = b
	k = aT
	l = e
	n = d
	o = ap
	goto a
ah:
	ao = 0
	ap = 1544
	goto m
D:
	fK = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = fK
	fL = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[47])))
	ck = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[58])))
	i8 = *(*int32)(unsafe.Add(a, uint32(ck)+12))
	aR = m.Env.X_PyDict_GetItem_KnownHash(m, i7, ck, i8)
	a = m.M
	if aR == fK {
		goto by
	}
	fM = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < fM {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = fM + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aR
	an = aR
bA:
	jc = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[63])))
	jd = *(*int32)(unsafe.Add(a, uint32(an)+4))
	fQ = *(*int32)(unsafe.Add(a, uint32(jd)+72))
	if fQ == 0 {
		goto bB
	}
	je = m.T0[fQ].(func(*base.Module, int32, int32) int32)(m, an, fP)
	a = m.M
	w = je
bC:
	if w != 0 {
		goto bD
	}
	gb = 0
bE:
	j = gb
	i = c
	k = H
	l = v
	n = u
	o = 1550
	goto a
c:
	ce = 0
	iN = m.G1
	iO = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[61])))
	fr = Fn3750(m, e, iO)
	a = m.M
	if ce <= fr {
		goto bF
	}
	j = ce
	i = b
	k = f
	l = e
	n = d
	o = 1545
	goto a
ai:
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	f = fq
	goto c
e:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if a5 == 0 {
		goto E
	}
	eC = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < eC {
		goto E
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = eD
	if eD != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
E:
	eE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = eE
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if a6 == eE {
		goto F
	}
	eF = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < eF {
		goto F
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = eG
	if eG != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
F:
	eH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eH
	a7 = *(*int32)(unsafe.Add(a, uint32(aa)+88))
	id = m.G4
	if a7 == eH {
		goto n
	}
	af = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	L = *(*int32)(unsafe.Add(a, uint32(id)))
	if af == L {
		goto b
	}
	ie = *(*int32)(unsafe.Add(a, uint32(L)+4))
	eI = *(*int32)(unsafe.Add(a, uint32(ie)+84))
	if eI&67108864 == 0 {
		goto bG
	}
	ig = Fn3499(m, af, L)
	a = m.M
	b5 = ig
aj:
	if b5 != 0 {
		goto b
	}
	io = *(*int32)(unsafe.Add(a, uint32(aa)+88))
	b6 = io
bH:
	if b6 == 0 {
		goto n
	}
	eN = b6
bI:
	ip = m.G38
	ag = *(*int32)(unsafe.Add(a, uint32(eN)+4))
	N = *(*int32)(unsafe.Add(a, uint32(ip)))
	if ag == N {
		goto b
	}
	iq = *(*int32)(unsafe.Add(a, uint32(N)+4))
	eO = *(*int32)(unsafe.Add(a, uint32(iq)+84))
	if eO&67108864 == 0 {
		goto bJ
	}
	ir = Fn3499(m, ag, N)
	a = m.M
	ca = ir
ak:
	if ca != 0 {
		goto b
	}
n:
	iz = m.G54
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	iB = Fn3476(m, aa, iA)
	a = m.M
	if iB != 0 {
		goto b
	}
	ao = 0
	ap = 1540
	goto m
al:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	goto e
G:
	ex = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ex {
		goto am
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ey
	if ey != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
am:
	ez = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ez
	if aD == ez {
		goto e
	}
	eA = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eA {
		goto e
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = eB
	if eB != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	goto e
an:
	aD = 0
	goto G
bo:
	Fn3479(m, az, X, W, Y)
	a = m.M
	b1 = 0
	j = b1
	i = b
	k = b1
	l = e
	n = b1
	o = 1533
	goto a
ao:
	bN = dD
	bO = 0
	goto ag
ap:
	dD = 0
	goto ao
bd:
	Fn3479(m, ay, S, R, T)
	a = m.M
	a1 = 0
	j = a1
	i = b
	k = a1
	l = a1
	n = a1
	o = 1528
	goto a
q:
	c4 = 0
	c5 = bF
	goto bb
aq:
	bF = 0
	goto q
a4:
	cJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cJ == 0 {
		goto bK
	}
	gT = m.G15
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	gV = m.Env.PyErr_GivenExceptionMatches(m, cJ, gU)
	a = m.M
	if gV == 0 {
		goto aq
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bK:
	cK = Fn3501(m, bD)
	a = m.M
	if cK == 0 {
		goto aq
	}
	A = cK
	goto ad
a5:
	gZ = m.Env.PyObject_GetAttr(m, A, cL)
	a = m.M
	B = gZ
	goto a6
a8:
	g4 = m.Env.PyObject_GetItem(m, B, cQ)
	a = m.M
	r = g4
	goto a9
ba:
	cR = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cR {
		goto ar
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cS
	if cS != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ar:
	g5 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	g6 = m.G26
	if g5 != g6 {
		goto bL
	}
	cT = *(*int32)(unsafe.Add(a, uint32(r)))
	if cT <= 1073741823 {
		goto bM
	}
	U = r
H:
	cX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cX
	if S == cX {
		goto I
	}
	cY = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cY {
		goto I
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cZ
	if cZ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
I:
	if R == 0 {
		goto J
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < c0 {
		goto J
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = c1
	if c1 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
J:
	if T == 0 {
		e = U
		goto j
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < c2 {
		e = U
		goto j
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = c3
	if c3 != 0 {
		e = U
		goto j
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	e = U
	goto j
as:
	if 1073741823 < bE {
		U = aY
		goto H
	}
	cW = bE + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cW
	if cW != 0 {
		U = aY
		goto H
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	U = aY
	goto H
bL:
	cV = m.Env.PyNumber_Long(m, r)
	a = m.M
	if cV == 0 {
		bF = r
		goto q
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(r)))
	bE = g7
	aY = cV
	goto as
bM:
	cU = cT + 1
	*(*int32)(unsafe.Add(a, uint32(r))) = cU
	bE = cU
	aY = r
	goto as
bh:
	de = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < de {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = de + 1
bN:
	bK = *(*int32)(unsafe.Add(a, uint32(V)+4))
	df = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < df {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = df + 1
bO:
	hj = m.Env.PyException_GetTraceback(m, V)
	a = m.M
	W = V
	X = bK
	Y = hj
	goto bi
bj:
	di = m.Env.PyErr_Occurred(m)
	a = m.M
	if di == 0 {
		goto bP
	}
	hm = m.G15
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	ho = m.Env.PyErr_GivenExceptionMatches(m, di, hn)
	a = m.M
	if ho == 0 {
		goto ap
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bP:
	dj = Fn3501(m, bL)
	a = m.M
	if dj == 0 {
		goto ap
	}
	C = dj
	goto af
bk:
	hs = m.Env.PyObject_GetAttr(m, C, dk)
	a = m.M
	D = hs
	goto bl
bm:
	dm = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dm {
		goto at
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dn
	if dn != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
at:
	do = *(*int32)(unsafe.Add(a, uint32(D)+4))
	ht = m.G9
	hu = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[64])))
	if do == ht {
		goto bQ
	}
	hv = m.G22
	if do != hv {
		goto bR
	}
bQ:
	hw = Fn3734(m, D, dp)
	a = m.M
	s = hw
bS:
	if s == 0 {
		dD = D
		goto ao
	}
	dq = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dq {
		goto au
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dr
	if dr != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
au:
	hy = *(*int32)(unsafe.Add(a, uint32(s)+4))
	hz = m.G26
	if hy != hz {
		goto bT
	}
	ds = *(*int32)(unsafe.Add(a, uint32(s)))
	if ds <= 1073741823 {
		goto bU
	}
	Z = s
K:
	dw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dw
	if X == dw {
		goto L
	}
	dx = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dx {
		goto L
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dy
	if dy != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
L:
	if W == 0 {
		goto M
	}
	dz = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dz {
		goto M
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dA
	if dA != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
M:
	if Y == 0 {
		d = Z
		goto k
	}
	dB = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dB {
		d = Z
		goto k
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dC
	if dC != 0 {
		d = Z
		goto k
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	d = Z
	goto k
bR:
	hx = m.Env.PyObject_GetItem(m, D, dp)
	a = m.M
	s = hx
	goto bS
av:
	if 1073741823 < bM {
		Z = a0
		goto K
	}
	dv = bM + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dv
	if dv != 0 {
		Z = a0
		goto K
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	Z = a0
	goto K
bT:
	du = m.Env.PyNumber_Long(m, s)
	a = m.M
	if du != 0 {
		goto bV
	}
	bN = 0
	bO = s
	goto ag
bU:
	dt = ds + 1
	*(*int32)(unsafe.Add(a, uint32(s))) = dt
	bM = dt
	a0 = s
	goto av
bV:
	hA = *(*int32)(unsafe.Add(a, uint32(s)))
	bM = hA
	a0 = du
	goto av
bq:
	if dN != 0 {
		goto aw
	}
	dO = 0
	hM = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[61])))
	dP = Fn3750(m, d, hN)
	a = m.M
	if dO <= dP {
		goto bW
	}
	j = dO
	i = b
	k = 0
	l = e
	n = d
	o = dM
	goto a
aw:
	aa = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	hO = *(*int32)(unsafe.Add(a, uint32(aa)+92))
	bR = hO
bX:
	ab = *(*int32)(unsafe.Add(a, uint32(bR)))
	if ab == 0 {
		goto bY
	}
	hP = m.G5
	if ab != hP {
		goto bZ
	}
bY:
	dQ = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	if dQ != 0 {
		bR = dQ
		goto bX
	}
	bS = 0
	ac = bS
	p = bS
	t = bS
b0:
	dT = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[47])))
	bU = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[58])))
	hS = *(*int32)(unsafe.Add(a, uint32(bU)+12))
	aI = m.Env.X_PyDict_GetItem_KnownHash(m, hR, bU, hS)
	a = m.M
	if aI == 0 {
		goto b1
	}
	dU = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dU {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = dU + 1
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aI
	ad = aI
b3:
	hW = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[65])))
	hX = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	dX = *(*int32)(unsafe.Add(a, uint32(hX)+72))
	if dX == 0 {
		goto b4
	}
	hY = m.T0[dX].(func(*base.Module, int32, int32) int32)(m, ad, dW)
	a = m.M
	q = hY
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q
	if q == 0 {
		goto ax
	}
	dY = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dY {
		goto ay
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dZ
	if dZ != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ay:
	d0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d0
	d1 = m.G1
	h0 = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[47])))
	bW = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[66])))
	h1 = *(*int32)(unsafe.Add(a, uint32(bW)+12))
	aJ = m.Env.X_PyDict_GetItem_KnownHash(m, h0, bW, h1)
	a = m.M
	if aJ == d0 {
		goto b6
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < d2 {
		E = aJ
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = d2 + 1
	E = aJ
az:
	h5 = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[67])))
	h6 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(h6)+72))
	if d6 == 0 {
		goto b7
	}
	h7 = m.T0[d6].(func(*base.Module, int32, int32) int32)(m, E, d5)
	a = m.M
	x = h7
b8:
	if x == 0 {
		aD = E
		goto G
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < d7 {
		goto aA
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = d8
	if d8 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aA:
	d9 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < d9 {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = d9 + 1
b9:
	bX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bX
	h9 = m.G1
	ia = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = x
	aA = m.Env.PyObject_VectorcallMethod(m, ia, b+24, int32(-2147483647), bX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aA
	ea = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ea {
		goto N
	}
	bY = ea + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bY
	if bY != 0 {
		ec = bY
		goto ca
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	eb = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eb {
		goto N
	}
	ec = eb
ca:
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ed
	if ed != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
N:
	if aA == 0 {
		aD = bX
		goto G
	}
	ib = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ic = m.G28
	if ib == ic {
		goto cb
	}
	ae = q
	K = 0
	a3 = bz
	a4 = -2147483647
O:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = K
	ei = 0
	aC = Fn3502(m, ae, a3, a4, ei)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aC
	if K == ei {
		goto P
	}
	ej = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ej {
		goto P
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ek
	if ek != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
P:
	el = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < el {
		goto aB
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = em
	if em != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	en = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < en {
		goto aC
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = eo
	if eo != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aC:
	ep = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ep
	if aC == ep {
		goto ax
	}
	eq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = eq
	if p == eq {
		goto Q
	}
	er = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < er {
		goto Q
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = es
	if es != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
Q:
	if ac == 0 {
		goto R
	}
	et = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < et {
		goto R
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = eu
	if eu != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
R:
	if t == 0 {
		f = aC
		goto c
	}
	ev = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ev {
		f = aC
		goto c
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ew
	if ew == 0 {
		fq = aC
		goto ai
	}
	f = aC
	goto c
bW:
	if dP != 0 {
		goto aw
	}
	u = d
	v = e
	c = b
	H = 0
	goto D
bZ:
	dR = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dR {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = dR + 1
cc:
	bT = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	dS = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < dS {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = dS + 1
cd:
	hQ = m.Env.PyException_GetTraceback(m, ab)
	a = m.M
	ac = ab
	p = bT
	t = hQ
	goto b0
b1:
	dV = m.Env.PyErr_Occurred(m)
	a = m.M
	if dV == 0 {
		goto aD
	}
	hT = m.G15
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	hV = m.Env.PyErr_GivenExceptionMatches(m, dV, hU)
	a = m.M
	if hV != 0 {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	goto al
aD:
	bV = Fn3501(m, bU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bV
	if bV == 0 {
		goto al
	}
	ad = bV
	goto b3
ce:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aD
b4:
	hZ = m.Env.PyObject_GetAttr(m, ad, dW)
	a = m.M
	q = hZ
	goto b5
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	goto e
b6:
	d3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d3 == 0 {
		goto cf
	}
	h2 = m.G15
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	h4 = m.Env.PyErr_GivenExceptionMatches(m, d3, h3)
	a = m.M
	if h4 == 0 {
		goto an
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cf:
	d4 = Fn3501(m, bW)
	a = m.M
	if d4 == 0 {
		goto an
	}
	E = d4
	goto az
b7:
	h8 = m.Env.PyObject_GetAttr(m, E, d5)
	a = m.M
	x = h8
	goto b8
cb:
	aB = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(q)+12))
	ee = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < ee {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = ee + 1
cg:
	ef = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ef {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = ef + 1
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aB
	bZ = 2
	b0 = b + 24
	eg = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eg {
		ae = aB
		K = aK
		a3 = b0
		a4 = bZ
		goto O
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eh
	if eh != 0 {
		ae = aB
		K = aK
		a3 = b0
		a4 = bZ
		goto O
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	ae = aB
	K = aK
	a3 = b0
	a4 = bZ
	goto O
b:
	a8 = m.G1
	Fn3477(m, a8+40636, 1540, a8+1979)
	a = m.M
	Fn3478(m, aa, b+44, b+36, b+40)
	a = m.M
	iC = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[47])))
	cb = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[58])))
	iD = *(*int32)(unsafe.Add(a, uint32(cb)+12))
	aL = m.Env.X_PyDict_GetItem_KnownHash(m, iC, cb, iD)
	a = m.M
	if aL == 0 {
		goto ci
	}
	eT = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < eT {
		F = aL
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = eT + 1
	F = aL
aE:
	iH = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[63])))
	iI = *(*int32)(unsafe.Add(a, uint32(F)+4))
	eX = *(*int32)(unsafe.Add(a, uint32(iI)+72))
	if eX == 0 {
		goto cj
	}
	iJ = m.T0[eX].(func(*base.Module, int32, int32) int32)(m, F, eW)
	a = m.M
	G = iJ
ck:
	eY = 1544
	if G == 0 {
		ao = F
		ap = eY
		goto m
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eZ {
		goto aF
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = e0
	if e0 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aF:
	iL = *(*int32)(unsafe.Add(a, uint32(G)+4))
	iM = m.G28
	if iL == iM {
		goto cl
	}
	ah = G
	O = 0
	a9 = -2147483647
	ba = bz
S:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = O
	e5 = 0
	aO = Fn3502(m, ah, ba, a9, e5)
	a = m.M
	if O == e5 {
		goto T
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < e6 {
		goto T
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = e7
	if e7 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
T:
	e8 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < e8 {
		goto aG
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = e9
	if e9 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aG:
	if aO != 0 {
		goto cm
	}
	ao = 0
	ap = eY
	goto m
bG:
	ih = *(*int32)(unsafe.Add(a, uint32(af)+4))
	ii = *(*int32)(unsafe.Add(a, uint32(ih)+84))
	if -1 < ii {
		goto o
	}
	if -1 < eI {
		goto o
	}
	ij = *(*int32)(unsafe.Add(a, uint32(af)+84))
	if ij&1073741824 == 0 {
		goto o
	}
	ik = int32(*(*uint8)(unsafe.Add(a, uint32(L)+87)))
	if ik&64 == 0 {
		goto o
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(af)+172))
	if b2 == 0 {
		goto cn
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(b2)+8))
	if eJ < 1 {
		eN = a7
		goto bI
	}
	eK = eJ
	b3 = b2 + 16
co:
	il = *(*int32)(unsafe.Add(a, uint32(b3)))
	if il == L {
		goto b
	}
	eL = eK + -1
	if eL == 0 {
		b6 = a7
		goto bH
	}
	eK = eL
	b3 = b3 + 4
	goto co
o:
	in = m.Env.PyErr_GivenExceptionMatches(m, af, L)
	a = m.M
	b5 = in
	goto aj
cn:
	b4 = af
cp:
	if b4 == 0 {
		goto cq
	}
	eM = *(*int32)(unsafe.Add(a, uint32(b4)+128))
	if eM == L {
		goto b
	}
	b4 = eM
	goto cp
cq:
	im = m.G18
	b5 = base.B2i32(L == im)
	goto aj
bJ:
	is = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	it = *(*int32)(unsafe.Add(a, uint32(is)+84))
	if -1 < it {
		goto p
	}
	if -1 < eO {
		goto p
	}
	iu = *(*int32)(unsafe.Add(a, uint32(ag)+84))
	if iu&1073741824 == 0 {
		goto p
	}
	iv = int32(*(*uint8)(unsafe.Add(a, uint32(N)+87)))
	if iv&64 == 0 {
		goto p
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(ag)+172))
	if b7 == 0 {
		goto cr
	}
	eP = *(*int32)(unsafe.Add(a, uint32(b7)+8))
	if eP < 1 {
		goto n
	}
	eQ = eP
	b8 = b7 + 16
cs:
	iw = *(*int32)(unsafe.Add(a, uint32(b8)))
	if iw == N {
		goto b
	}
	eR = eQ + -1
	if eR == 0 {
		goto n
	}
	eQ = eR
	b8 = b8 + 4
	goto cs
p:
	iy = m.Env.PyErr_GivenExceptionMatches(m, ag, N)
	a = m.M
	ca = iy
	goto ak
cr:
	b9 = ag
ct:
	if b9 == 0 {
		goto cu
	}
	eS = *(*int32)(unsafe.Add(a, uint32(b9)+128))
	if eS == N {
		goto b
	}
	b9 = eS
	goto ct
cu:
	ix = m.G18
	ca = base.B2i32(N == ix)
	goto ak
ci:
	eU = m.Env.PyErr_Occurred(m)
	a = m.M
	if eU == 0 {
		goto cv
	}
	iE = m.G15
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	iG = m.Env.PyErr_GivenExceptionMatches(m, eU, iF)
	a = m.M
	if iG == 0 {
		goto ah
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cv:
	eV = Fn3501(m, cb)
	a = m.M
	if eV == 0 {
		goto ah
	}
	F = eV
	goto aE
cj:
	iK = m.Env.PyObject_GetAttr(m, F, eW)
	a = m.M
	G = iK
	goto ck
cl:
	aM = *(*int32)(unsafe.Add(a, uint32(G)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(G)+12))
	e1 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < e1 {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = e1 + 1
cw:
	e2 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < e2 {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = e2 + 1
cx:
	cc = 2
	cd = b + 24
	e3 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < e3 {
		ah = aM
		O = aN
		a9 = cc
		ba = cd
		goto S
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = e4
	if e4 != 0 {
		ah = aM
		O = aN
		a9 = cc
		ba = cd
		goto S
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	ah = aM
	O = aN
	a9 = cc
	ba = cd
	goto S
cm:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if bb == 0 {
		goto U
	}
	fa = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < fa {
		goto U
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = fb
	if fb != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
U:
	fc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = fc
	bc = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if bc == fc {
		goto V
	}
	fd = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fd {
		goto V
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = fe
	if fe != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
V:
	ff = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ff
	bd = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bd == ff {
		goto W
	}
	fg = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fg {
		goto W
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = fh
	if fh != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
W:
	fi = *(*int32)(unsafe.Add(a, uint32(aa)+92))
	be = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = ac
	fj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fj
	if be == fj {
		goto X
	}
	fk = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < fk {
		goto X
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = fl
	if fl != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
X:
	if p == 0 {
		goto Y
	}
	fm = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fm {
		goto Y
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fn
	if fn != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
Y:
	if t == 0 {
		f = aO
		goto c
	}
	fo = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fo {
		f = aO
		goto c
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fp
	if fp != 0 {
		f = aO
		goto c
	}
	fq = aO
	goto ai
bF:
	if fr != 0 {
		goto cy
	}
	ak = e
cz:
	ch = 0
	iX = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[61])))
	fA = Fn3750(m, d, iY)
	a = m.M
	if ch <= fA {
		goto cA
	}
	j = ch
	i = b
	k = f
	l = ak
	n = d
	o = 1547
	goto a
cy:
	iP = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[68])))
	iQ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ft = *(*int32)(unsafe.Add(a, uint32(iQ)+72))
	if ft == 0 {
		goto cB
	}
	iR = m.T0[ft].(func(*base.Module, int32, int32) int32)(m, f, fs)
	a = m.M
	g = iR
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g
	cf = 1546
	if g == 0 {
		j = ce
		i = b
		k = f
		l = e
		n = d
		o = cf
		goto a
	}
	iT = m.G11
	if g == iT {
		goto aH
	}
	iU = m.G12
	if g == iU {
		goto aH
	}
	iV = m.G5
	if g != iV {
		goto cD
	}
aH:
	iW = m.G11
	fw = base.B2i32(g == iW)
cE:
	ai = *(*int32)(unsafe.Add(a, uint32(g)))
	if fw != 0 {
		goto cF
	}
	if 1073741823 < ai {
		goto aI
	}
	fx = ai + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fx
	if fx != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aI:
	bf = 0
	y = Fn3680(m, aX, bf, bf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y
	if y == bf {
		j = bf
		i = b
		k = f
		l = e
		n = d
		o = cf
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(y)))
	if aP < 1073741824 {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = y
	aj = y
f:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	fy = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fy {
		goto aJ
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fz
	if fz != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	ak = aj
	goto cz
cB:
	iS = m.Env.PyObject_GetAttr(m, f, fs)
	a = m.M
	g = iS
	goto cC
cD:
	fu = 0
	fv = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if fv < fu {
		j = fu
		i = b
		k = f
		l = e
		n = d
		o = cf
		goto a
	}
	fw = fv
	goto cE
aK:
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
	aj = cg
	goto f
cG:
	*(*int32)(unsafe.Add(a, uint32(y))) = aP + 1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = y
	if aP == 1073741823 {
		aj = y
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aP
	if aP != 0 {
		aj = y
		goto f
	}
	cg = y
	goto aK
cF:
	if !(ai < 1073741824) {
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = g
		aj = g
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ai + 1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g
	if ai == 1073741823 {
		aj = g
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ai
	if ai == 0 {
		cg = g
		goto aK
	}
	aj = g
	goto f
cA:
	if fA == 0 {
		u = d
		v = ak
		c = b
		H = f
		goto D
	}
	iZ = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[69])))
	i0 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fC = *(*int32)(unsafe.Add(a, uint32(i0)+72))
	if fC == 0 {
		goto cH
	}
	i1 = m.T0[fC].(func(*base.Module, int32, int32) int32)(m, f, fB)
	a = m.M
	h = i1
cI:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	ci = 1548
	if h != 0 {
		goto cJ
	}
	j = ch
	i = b
	k = f
	l = ak
	n = d
	o = ci
	goto a
cH:
	i2 = m.Env.PyObject_GetAttr(m, f, fB)
	a = m.M
	h = i2
	goto cI
cJ:
	i3 = m.G11
	if h == i3 {
		goto aL
	}
	i4 = m.G12
	if h == i4 {
		goto aL
	}
	i5 = m.G5
	if h != i5 {
		goto cK
	}
aL:
	i6 = m.G11
	fF = base.B2i32(h == i6)
cL:
	al = *(*int32)(unsafe.Add(a, uint32(h)))
	if fF != 0 {
		goto cM
	}
	if 1073741823 < al {
		goto aM
	}
	fG = al + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fG
	if fG != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aM:
	fH = 0
	z = Fn3680(m, aX, 1, fH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z
	if z != 0 {
		goto cN
	}
	j = fH
	i = b
	k = f
	l = ak
	n = d
	o = ci
	goto a
cK:
	fD = 0
	fE = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if fD <= fE {
		fF = fE
		goto cL
	}
	j = fD
	i = b
	k = f
	l = ak
	n = d
	o = ci
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	fI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fI {
		goto aN
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fJ
	if fJ != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	u = am
	v = ak
	c = b
	H = f
	goto D
aO:
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
	am = cj
	goto d
cN:
	aQ = *(*int32)(unsafe.Add(a, uint32(z)))
	if aQ < 1073741824 {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = z
	am = z
	goto d
cM:
	if !(al < 1073741824) {
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
		am = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = al + 1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	if al == 1073741823 {
		am = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = al
	if al == 0 {
		cj = h
		goto aO
	}
	am = h
	goto d
cO:
	*(*int32)(unsafe.Add(a, uint32(z))) = aQ + 1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = z
	if aQ == 1073741823 {
		am = z
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aQ
	if aQ != 0 {
		am = z
		goto d
	}
	cj = z
	goto aO
by:
	fN = m.Env.PyErr_Occurred(m)
	a = m.M
	if fN == 0 {
		goto aP
	}
	i9 = m.G15
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	jb = m.Env.PyErr_GivenExceptionMatches(m, fN, ja)
	a = m.M
	if jb != 0 {
		goto cP
	}
	fO = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = fO
	I = fO
	aq = u
	ar = v
	J = c
	as = H
	aE = 1550
	goto h
aP:
	cl = Fn3501(m, ck)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = cl
	if cl != 0 {
		an = cl
		goto bA
	}
	I = 0
	aq = u
	ar = v
	J = c
	as = H
	aE = 1550
	goto h
cP:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aP
bB:
	jf = m.Env.PyObject_GetAttr(m, an, fP)
	a = m.M
	w = jf
	goto bC
cQ:
	cr = 0
	cs = 1550
	gc = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gc {
		I = cr
		aq = u
		ar = v
		J = c
		as = H
		aE = cs
		goto h
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = gd
	if gd != 0 {
		I = cr
		aq = u
		ar = v
		J = c
		as = H
		aE = cs
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	I = cr
	aq = u
	ar = v
	J = c
	as = H
	aE = cs
	goto h
cR:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	bm = u
	bn = v
	bo = c
	bp = H
	bq = ga
	goto br
bD:
	fR = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < fR {
		goto aQ
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = fS
	if fS != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aQ:
	cm = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = cm
	if cm == 0 {
		goto cQ
	}
	fT = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fT {
		cn = cm
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = fT + 1
	jg = *(*int32)(unsafe.Add(a, uint32(c)+44))
	cn = jg
cS:
	*(*int32)(unsafe.Add(a, uint32(cn)+16)) = v
	fU = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fU {
		co = cn
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = fU + 1
	jh = *(*int32)(unsafe.Add(a, uint32(c)+44))
	co = jh
cT:
	*(*int32)(unsafe.Add(a, uint32(co)+20)) = u
	ji = *(*int32)(unsafe.Add(a, uint32(w)+4))
	jj = m.G28
	if ji == jj {
		goto cU
	}
	jk = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aS = w
	fZ = jk
	f0 = bz
	f1 = -2147483647
cV:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = co
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = fZ
	f2 = 0
	jl = Fn3502(m, aS, f0, f1, f2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = jl
	bh = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if bh == f2 {
		goto Z
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < f3 {
		goto Z
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = f4
	if f4 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
Z:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 0
	cq = *(*int32)(unsafe.Add(a, uint32(c)+44))
	f5 = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < f5 {
		goto aR
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = f6
	if f6 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
aR:
	f7 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = f7
	f8 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < f8 {
		goto aS
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = f9
	if f9 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aS:
	ga = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if ga != 0 {
		goto cR
	}
	gb = f7
	goto bE
cU:
	bg = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bg
	cp = *(*int32)(unsafe.Add(a, uint32(w)+8))
	fV = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < fV {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = fV + 1
cW:
	fW = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < fW {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = fW + 1
cX:
	fX = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fX {
		goto aT
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fY
	if fY != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aT:
	aS = cp
	fZ = bg
	f0 = c + 24
	f1 = 2
	goto cV
}
func Fn4833(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, ic, b, d, dj, dk, e, dl, dm, id, cz, cA, dn, do, dp, ie int32
	var ig, G, dq, dr, ds, dt, du, dv, dw, dx, bT, dy, H, ih, cB, ii int32
	var dz, bU, ij, ik, il, dA, dB, im, in, dC, io, ip, bV, dD, dE, dF int32
	var o, iq, dG, ir, cC, is, au, dH, dI, it, iu, iv, dJ, I, iw, ix int32
	var cD, cE, dK, dL, dM, dN, dO, av, af, dP, dQ, B, dR, dS, dT, dU int32
	var dV, dW, cF, iy, iz, J, dX, cG, dY, dZ, d0, d1, iA, cH, iB, aw int32
	var d2, d3, iC, iD, iE, d4, K, iF, iG, cI, cJ, d5, d6, d7, d8, ax int32
	var d9, ea, ag, eb, C, ec, ed, ee, ef, cK, eg, bW, iH, iI, ah, eh int32
	var cL, ei, ej, ek, bX, el, em, en, eo, ep, eq, c, iJ, iK, iL, iM int32
	var er, es, et, cM, eu, N, iN, iO, iP, ev, iQ, cN, iR, ay, ew, ex int32
	var iS, iT, iU, ey, iV, iW, iX, ez, iY, cO, iZ, az, eA, eB, i0, i1 int32
	var i2, eC, eD, i3, cP, i4, aA, eE, eF, i5, i6, i7, eG, L, i8, i9 int32
	var cQ, cR, eH, eI, eJ, eK, ai, aB, eL, eM, ja, jb, eN, bY, eO, eP int32
	var eQ, eR, eS, eT, eU, eV, p, eW, jc, cS, jd, aC, eX, eY, je, jf int32
	var jg, eZ, r, e0, jh, cT, ji, aD, e1, e2, jj, jk, jl, e3, aE, e4 int32
	var jm, cU, jn, aF, e5, e6, jo, jp, jq, e7, bZ, D, cV, e8, e9, fa int32
	var fb, jr, js, jt, ju, P, cW, fc, fd, fe, ff, jv, jw, cX, cY, fg int32
	var fh, fi, fj, aj, fk, fl, aG, fm, s, fn, fo, fp, fq, fr, fs, ft int32
	var fu, fv, cZ, jx, jy, v, fw, fx, jz, jA, jB, fy, fz, fA, jC, c0 int32
	var b0, fB, c1, b1, b2, t, fC, jD, c2, jE, aH, fD, fE, jF, jG, jH int32
	var fF, w, fG, jI, c3, jJ, aI, fH, fI, jK, jL, jM, fJ, b3, fK, jN int32
	var c4, jO, aJ, fL, fM, jP, jQ, jR, fN, b4, fO, E, fP, fQ, fR, fS int32
	var fT, jS, jT, jU, jV, Q, aK, fU, fV, fW, fX, jW, jX, c5, c6, fY int32
	var fZ, f0, f1, aL, ak, f2, f3, f4, u, f5, f6, f7, f8, f9, ga, gb int32
	var gc, gd, c7, jY, jZ, x, ge, gf, j0, j1, j2, gg, gh, gi, c8, j3 int32
	var c9, b5, gj, gk, gl, gm, f, q, F, gn, da, z, A, db, gp, gq int32
	var j4, j5, n, gr, gs, j6, j7, gt, gu, b6, gv, j8, gw, dc, gx, gy int32
	var aM, j9, ka, kb, kc, dd, gz, gA, kd, ke, kf, b7, gB, de, gC, df int32
	var gD, gE, aN, aO, gF, gG, y, gH, gI, kg, dg, R, aP, gJ, kh, ki int32
	var gK, gL, gM, gN, gO, S, T, gP, gQ, gR, gS, kj, b8, gT, gU, gV int32
	var gW, gX, gY, kk, gZ, kl, g0, km, kn, g1, g2, g3, g4, g5, ko, g6 int32
	var kp, g7, kq, kr, g8, g9, ha, hb, hc, hd, he, hf, ks, hg, hh, kt int32
	var ku, kv, hi, b9, hj, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, hk int32
	var hl, aQ, aR, aS, U, aT, hm, hn, dh, ho, di, hp, hq, hr, hs, ht int32
	var aU, aV, aW, aX, hu, hv, hw, hx, hy, hz, hA, hB, hC, hD, hE, ck int32
	var aY, al, aZ, a0, a1, a2, a3, a4, a5, a6, hF, hG, a7, a8, a9, ba int32
	var bb, bc, bd, be, bf, hH, hI, bg, bh, bi, bj, bk, bl, bm, bn, am int32
	var an, ao, ap, aq, ar, as, at, hJ, hK, bo, bp, bq, br, bs, bt, bu int32
	var bv, bw, bx, by, bz, bA, bB, hL, hM, bC, bD, bE, bF, bG, bH, cl int32
	var cm, cn, co, cp, cq, cr, cs, ct, hN, hO, V, W, X, Y, Z, aa int32
	var ab, ac, hP, hQ, hR, hS, bI, bJ, bK, bL, bM, bN, bO, bP, g, h int32
	var i, j, k, l, hT, bQ, cu, cv, cw, bR, bS, hU, hV, hW, hX, cx int32
	var hY, hZ, h0, h1, h2, h3, h4, h5, h6, cy, kw, kx, ky, h7, h8, h9 int32
	var ia, ib, ad, ae int32
	var kz int64
	_, _, _, _, _ = il, kc, kf, kv, ky
	O = 0
	ic = m.G0
	b = ic - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = O
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == O {
		ad = b
		ae = O
		goto d
	}
	dj = 1
	if dj < l2 {
		goto ba
	}
	dk = dj
bb:
	e = m.Env.PyTuple_FromArray(m, l1+4, dk+-1)
	a = m.M
	if e != 0 {
		goto bc
	}
	dl = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dl {
		ad = b
		ae = O
		goto d
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dm
	if dm == 0 {
		h4 = b
		h5 = O
		h6 = d
		goto L
	}
	ad = b
	ae = O
d:
	m.G0 = ad + 128
	return ae
c:
	h7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < h7 {
		goto M
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = h8
	if h8 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
M:
	h9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < h9 {
		goto N
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ia
	if ia != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
N:
	ib = m.G1
	Fn4649(m, ib+63906, 280, ib+1526)
	a = m.M
	ad = b
	ae = O
	goto d
O:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	cy = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cy + 68419
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cy + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cy + 89434
	kw = m.G13
	kx = *(*int32)(unsafe.Add(a, uint32(kw)))
	ky = m.Env.PyErr_Format(m, kx, cy+88888, b+80)
	a = m.M
	goto c
L:
	m.Env.X_Py_Dealloc(m, h6)
	a = m.M
	ad = h4
	ae = h5
	goto d
bc:
	id = m.G1
	kz = *(*int64)(unsafe.Add(a, uint32(id)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = kz
	if l3 == 0 {
		goto P
	}
	cz = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cz < 0 {
		goto c
	}
	if cz == 0 {
		goto P
	}
	if l2 == 0 {
		goto bd
	}
	cA = *(*int32)(unsafe.Add(a, uint32(l1)))
	dn = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < dn {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = dn + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cA
bd:
	do = 1
	if l2 < do {
		goto bf
	}
	dp = do
bg:
	ie = m.G1
	ig = Fn4767(m, l3, l1+l2<<2, b+112, d, b+108, dp, cz, ie+68419, 1)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ig < 0 {
		goto bh
	}
	if 0 < l2 {
		H = G
		goto p
	}
	dq = (1 - l2) & 7
	if dq == 0 {
		dv = l2
		goto bi
	}
	dr = l2
	ds = dq
bj:
	if G == 0 {
		goto O
	}
	dt = dr + 1
	du = ds + -1
	if du != 0 {
		dr = dt
		ds = du
		goto bj
	}
	dv = dt
bi:
	if uint32(l2+6) < 7 {
		H = G
		goto p
	}
	dw = dv + -1
bk:
	if G == 0 {
		goto O
	}
	dx = dw + 8
	if dx != 0 {
		dw = dx
		goto bk
	}
	H = G
p:
	ih = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ii = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[71])))
	if ii == 0 {
		goto Q
	}
	dz = 287
	if cB != -1 {
		goto bl
	}
	bO = dz
	bP = 0
g:
	g = b
	h = bO
	i = d
	j = e
	k = bP
	l = 0
a:
	hT = m.G1
	Fn4649(m, hT+63906, h, hT+1526)
	a = m.M
	bQ = g
	cu = 0
	cv = i
	cw = j
	bR = k
	bS = l
bm:
	if bR == 0 {
		goto q
	}
	hU = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < hU {
		goto q
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = hV
	if hV != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
q:
	if bS == 0 {
		goto r
	}
	hW = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < hW {
		goto r
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = hX
	if hX != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
r:
	cx = *(*int32)(unsafe.Add(a, uint32(bQ)+108))
	if cx == 0 {
		goto s
	}
	hY = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < hY {
		goto s
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = hZ
	if hZ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
s:
	h0 = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < h0 {
		goto R
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = h1
	if h1 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
R:
	h2 = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < h2 {
		ad = bQ
		ae = cu
		goto d
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = h3
	if h3 != 0 {
		ad = bQ
		ae = cu
		goto d
	}
	h4 = bQ
	h5 = cu
	h6 = cv
	goto L
ba:
	dk = l2
	goto bb
Q:
	if cB == 0 {
		goto bn
	}
	bV = *(*int32)(unsafe.Add(a, uint32(e)+16))
	dD = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < dD {
		o = bV
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = dD + 1
	o = bV
S:
	iq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if iq != 0 {
		goto bo
	}
	c = o
t:
	iJ = m.G11
	if c == iJ {
		goto T
	}
	iK = m.G12
	if c == iK {
		goto T
	}
	iL = m.G5
	if c != iL {
		goto bp
	}
T:
	iM = m.G11
	et = base.B2i32(c == iM)
bq:
	if et != 0 {
		goto br
	}
	cM = 0
	eu = m.Env.PyList_New(m, cM)
	a = m.M
	if eu == cM {
		goto bs
	}
	f = eu
	q = c
b:
	F = m.Env.PyDict_New(m)
	a = m.M
	if F != 0 {
		goto bt
	}
	g = b
	h = 305
	i = d
	j = e
	k = q
	l = f
	goto a
bl:
	if cB < 2 {
		goto Q
	}
	im = m.G1
	in = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[72])))
	dC = 0
	io = m.G50
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	Fn4683(m, ip, in, dC)
	a = m.M
	bO = dz
	bP = dC
	goto g
bh:
	if G == 0 {
		goto c
	}
	dA = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dA {
		goto c
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dB
	if dB != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto c
bu:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	bU = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bU + 68419
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bU + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bU + 89434
	ij = m.G13
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	il = m.Env.PyErr_Format(m, ik, bU+88888, b)
	a = m.M
	goto c
P:
	if l2 < 1 {
		goto bu
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l1)))
	dy = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < dy {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = dy + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bT
	H = bT
	goto p
bf:
	dp = l2
	goto bg
bn:
	dE = 0
	dF = m.Env.PyList_New(m, dE)
	a = m.M
	if dF != 0 {
		o = dF
		goto S
	}
	bO = 289
	bP = dE
	goto g
U:
	g = b
	h = 291
	i = d
	j = e
	k = o
	l = 0
	goto a
e:
	g = bI
	h = bJ
	i = bK
	j = bL
	k = bN
	l = bM
	goto a
h:
	if V == 0 {
		goto u
	}
	hP = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < hP {
		goto u
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = hQ
	if hQ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
u:
	if aa == 0 {
		bI = W
		bJ = X
		bK = Y
		bL = Z
		bM = ab
		bN = ac
		goto e
	}
	hR = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < hR {
		bI = W
		bJ = X
		bK = Y
		bL = Z
		bM = ab
		bN = ac
		goto e
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = hS
	if hS != 0 {
		bI = W
		bJ = X
		bK = Y
		bL = Z
		bM = ab
		bN = ac
		goto e
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	bI = W
	bJ = X
	bK = Y
	bL = Z
	bM = ab
	bN = ac
	goto e
V:
	hN = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < hN {
		V = cl
		W = cn
		X = co
		Y = cp
		Z = cq
		aa = cr
		ab = cs
		ac = ct
		goto h
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = hO
	if hO != 0 {
		V = cl
		W = cn
		X = co
		Y = cp
		Z = cq
		aa = cr
		ab = cs
		ac = ct
		goto h
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
	V = cl
	W = cn
	X = co
	Y = cp
	Z = cq
	aa = cr
	ab = cs
	ac = ct
	goto h
i:
	if bD == 0 {
		V = bC
		W = b
		X = bE
		Y = d
		Z = e
		aa = bF
		ab = bG
		ac = bH
		goto h
	}
	cl = bC
	cm = bD
	cn = b
	co = bE
	cp = d
	cq = e
	cr = bF
	cs = bG
	ct = bH
	goto V
v:
	hL = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < hL {
		bC = bv
		bD = bw
		bE = bx
		bF = by
		bG = bz
		bH = bA
		goto i
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = hM
	if hM != 0 {
		bC = bv
		bD = bw
		bE = bx
		bF = by
		bG = bz
		bH = bA
		goto i
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
	bC = bv
	bD = bw
	bE = bx
	bF = by
	bG = bz
	bH = bA
	goto i
j:
	if bu == 0 {
		bC = bo
		bD = bp
		bE = bq
		bF = br
		bG = bs
		bH = bt
		goto i
	}
	bv = bo
	bw = bp
	bx = bq
	by = br
	bz = bs
	bA = bt
	bB = bu
	goto v
k:
	hJ = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < hJ {
		bo = am
		bp = an
		bq = ao
		br = ap
		bs = aq
		bt = ar
		bu = at
		goto j
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = hK
	if hK != 0 {
		bo = am
		bp = an
		bq = ao
		br = ap
		bs = aq
		bt = ar
		bu = at
		goto j
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	bo = am
	bp = an
	bq = ao
	br = ap
	bs = aq
	bt = ar
	bu = at
	goto j
l:
	if bm == 0 {
		bo = bg
		bp = bh
		bq = bi
		br = bj
		bs = bk
		bt = bl
		bu = bn
		goto j
	}
	am = bg
	an = bh
	ao = bi
	ap = bj
	aq = bk
	ar = bl
	as = bm
	at = bn
	goto k
w:
	hH = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < hH {
		bg = a7
		bh = a8
		bi = a9
		bj = ba
		bk = bb
		bl = bc
		bm = bd
		bn = bf
		goto l
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = hI
	if hI != 0 {
		bg = a7
		bh = a8
		bi = a9
		bj = ba
		bk = bb
		bl = bc
		bm = bd
		bn = bf
		goto l
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
	bg = a7
	bh = a8
	bi = a9
	bj = ba
	bk = bb
	bl = bc
	bm = bd
	bn = bf
	goto l
m:
	hF = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < hF {
		goto W
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = hG
	if hG != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
W:
	if a5 == 0 {
		bg = aY
		bh = aZ
		bi = a0
		bj = a1
		bk = a2
		bl = a3
		bm = a4
		bn = a6
		goto l
	}
	a7 = aY
	a8 = aZ
	a9 = a0
	ba = a1
	bb = a2
	bc = a3
	bd = a4
	be = a5
	bf = a6
	goto w
X:
	ck = 0
	aY = ck
	al = hz
	aZ = ck
	a0 = hA
	a1 = ck
	a2 = hB
	a3 = hC
	a4 = hD
	a5 = hE
	a6 = ck
	goto m
Y:
	hz = hu
	hA = hv
	hB = hw
	hC = hx
	hD = 0
	hE = hy
	goto X
f:
	hu = aU
	hv = aV
	hw = aW
	hx = aX
	hy = 0
	goto Y
Z:
	aU = J
	aV = 291
	aW = 0
	aX = o
	goto f
bo:
	dG = m.G1
	ir = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[73])))
	cC = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[74])))
	is = *(*int32)(unsafe.Add(a, uint32(cC)+12))
	au = m.Env.X_PyDict_GetItem_KnownHash(m, ir, cC, is)
	a = m.M
	if au == 0 {
		goto bw
	}
	dH = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dH {
		I = au
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = dH + 1
	I = au
aa:
	iw = *(*int32)(unsafe.Add(a, uint32(I)+4))
	ix = m.G28
	if iw == ix {
		goto bx
	}
	dO = b + 116
	av = I
	af = 0
	dP = -2147483647
by:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = af
	dQ = 0
	B = Fn4644(m, av, dO, dP, dQ)
	a = m.M
	if af == dQ {
		goto x
	}
	dR = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dR {
		goto x
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dS
	if dS != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
x:
	dT = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dT {
		goto ab
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dU
	if dU != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
ab:
	dV = 291
	if B != 0 {
		goto bz
	}
	g = b
	h = dV
	i = d
	j = e
	k = o
	l = 0
	goto a
bw:
	dI = m.Env.PyErr_Occurred(m)
	a = m.M
	if dI == 0 {
		goto bA
	}
	it = m.G15
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	iv = m.Env.PyErr_GivenExceptionMatches(m, dI, iu)
	a = m.M
	if iv == 0 {
		goto U
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bA:
	dJ = Fn4652(m, cC)
	a = m.M
	if dJ == 0 {
		goto U
	}
	I = dJ
	goto aa
bx:
	cD = *(*int32)(unsafe.Add(a, uint32(I)+8))
	cE = *(*int32)(unsafe.Add(a, uint32(I)+12))
	dK = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < dK {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = dK + 1
bB:
	dL = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < dL {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = dL + 1
bC:
	dM = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dM {
		goto ac
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dN
	if dN != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ac:
	dO = b + 112
	av = cD
	af = cE
	dP = 2
	goto by
bz:
	dW = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dW {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = dW + 1
bD:
	cF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cF
	iy = m.G1
	iz = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = B
	J = m.Env.PyObject_VectorcallMethod(m, iz, b+112, int32(-2147483647), cF)
	a = m.M
	dX = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dX {
		goto y
	}
	cG = dX + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cG
	if cG != 0 {
		dZ = cG
		goto bE
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	dY = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dY {
		goto y
	}
	dZ = dY
bE:
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = d0
	if d0 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
y:
	if J == 0 {
		bI = b
		bJ = dV
		bK = d
		bL = e
		bM = cF
		bN = o
		goto e
	}
	d1 = m.G1
	iA = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[73])))
	cH = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[74])))
	iB = *(*int32)(unsafe.Add(a, uint32(cH)+12))
	aw = m.Env.X_PyDict_GetItem_KnownHash(m, iA, cH, iB)
	a = m.M
	if aw == 0 {
		goto bF
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < d2 {
		K = aw
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = d2 + 1
	K = aw
ad:
	iF = *(*int32)(unsafe.Add(a, uint32(K)+4))
	iG = m.G28
	if iF == iG {
		goto bG
	}
	ax = K
	d9 = b + 116
	ea = -2147483647
	ag = 0
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ag
	eb = 0
	C = Fn4644(m, ax, d9, ea, eb)
	a = m.M
	if ag == eb {
		goto z
	}
	ec = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ec {
		goto z
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ed
	if ed != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
z:
	ee = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ee {
		goto ae
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = ef
	if ef != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
ae:
	cK = 291
	if C != 0 {
		goto bI
	}
	aU = J
	aV = cK
	aW = 0
	aX = o
	goto f
bF:
	d3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d3 == 0 {
		goto bJ
	}
	iC = m.G15
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	iE = m.Env.PyErr_GivenExceptionMatches(m, d3, iD)
	a = m.M
	if iE == 0 {
		goto Z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bJ:
	d4 = Fn4652(m, cH)
	a = m.M
	if d4 == 0 {
		goto Z
	}
	K = d4
	goto ad
bG:
	cI = *(*int32)(unsafe.Add(a, uint32(K)+8))
	cJ = *(*int32)(unsafe.Add(a, uint32(K)+12))
	d5 = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < d5 {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(cJ))) = d5 + 1
bK:
	d6 = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < d6 {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = d6 + 1
bL:
	d7 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < d7 {
		goto af
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = d8
	if d8 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
af:
	ax = cI
	d9 = b + 112
	ea = 2
	ag = cJ
	goto bH
bI:
	eg = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eg {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = eg + 1
bM:
	bW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bW
	iH = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = C
	ah = m.Env.PyObject_VectorcallMethod(m, iI, b+112, int32(-2147483647), bW)
	a = m.M
	eh = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eh {
		goto A
	}
	cL = eh + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cL
	if cL != 0 {
		ej = cL
		goto bN
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	ei = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ei {
		goto A
	}
	ej = ei
bN:
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ek
	if ek != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
A:
	if ah == 0 {
		aU = J
		aV = cK
		aW = bW
		aX = o
		goto f
	}
	bX = Fn4834(m, J, ah)
	a = m.M
	if bX == 0 {
		hz = J
		hA = cK
		hB = bW
		hC = o
		hD = ah
		hE = 0
		goto X
	}
	el = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < el {
		goto ag
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = em
	if em != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ag:
	en = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < en {
		goto ah
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = eo
	if eo != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
ah:
	ep = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ep {
		c = bX
		goto t
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eq
	if eq != 0 {
		c = bX
		goto t
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	c = bX
	goto t
bp:
	er = 0
	es = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if er <= es {
		et = es
		goto bq
	}
	g = b
	h = 293
	i = d
	j = e
	k = c
	l = er
	goto a
ai:
	aU = t
	aV = 296
	aW = 0
	aX = c
	goto f
aj:
	hu = t
	hv = 296
	hw = 0
	hx = c
	hy = w
	goto Y
ak:
	ht = 0
	aY = b3
	al = t
	aZ = ht
	a0 = hp
	a1 = ht
	a2 = hq
	a3 = c
	a4 = hr
	a5 = w
	a6 = hs
	goto m
al:
	di = 0
	hp = 296
	hq = di
	hr = di
	hs = di
	goto ak
br:
	N = 0
	iN = m.G1
	iO = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[75])))
	iP = m.Env.PyObject_HasAttrWithError(m, c, iO)
	a = m.M
	switch iP + 1 {
	case 0:
		g = b
		h = 295
		i = d
		j = e
		k = c
		l = N
		goto a
	case 1:
		goto bO
	default:
	}
	ev = m.G1
	iQ = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[73])))
	cN = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[76])))
	iR = *(*int32)(unsafe.Add(a, uint32(cN)+12))
	ay = m.Env.X_PyDict_GetItem_KnownHash(m, iQ, cN, iR)
	a = m.M
	if ay == 0 {
		goto bP
	}
	ew = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ew {
		t = ay
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = ew + 1
	t = ay
am:
	fC = m.G1
	jD = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[73])))
	c2 = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[74])))
	jE = *(*int32)(unsafe.Add(a, uint32(c2)+12))
	aH = m.Env.X_PyDict_GetItem_KnownHash(m, jD, c2, jE)
	a = m.M
	if aH == 0 {
		goto bQ
	}
	fD = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < fD {
		w = aH
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = fD + 1
	w = aH
an:
	fG = m.G1
	jI = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[73])))
	c3 = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[77])))
	jJ = *(*int32)(unsafe.Add(a, uint32(c3)+12))
	aI = m.Env.X_PyDict_GetItem_KnownHash(m, jI, c3, jJ)
	a = m.M
	if aI == 0 {
		goto bR
	}
	fH = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < fH {
		b3 = aI
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = fH + 1
	b3 = aI
ao:
	fK = m.G1
	jN = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[73])))
	c4 = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[78])))
	jO = *(*int32)(unsafe.Add(a, uint32(c4)+12))
	aJ = m.Env.X_PyDict_GetItem_KnownHash(m, jN, c4, jO)
	a = m.M
	if aJ == 0 {
		goto bS
	}
	fL = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < fL {
		b4 = aJ
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = fL + 1
	b4 = aJ
ap:
	fO = 296
	E = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if E != 0 {
		goto bT
	}
	fP = 0
	hp = fO
	hq = fP
	hr = fP
	hs = b4
	goto ak
bs:
	g = b
	h = 294
	i = d
	j = e
	k = c
	l = cM
	goto a
aq:
	m.Env.X_Py_Dealloc(m, gk)
	a = m.M
	f = gl
	q = gm
	goto b
bO:
	iV = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[79])))
	iX = m.Env.PyObject_HasAttrWithError(m, c, iW)
	a = m.M
	switch iX + 1 {
	case 0:
		g = b
		h = 298
		i = d
		j = e
		k = c
		l = N
		goto a
	case 1:
		goto bU
	default:
	}
	ez = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[73])))
	cO = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[76])))
	iZ = *(*int32)(unsafe.Add(a, uint32(cO)+12))
	az = m.Env.X_PyDict_GetItem_KnownHash(m, iY, cO, iZ)
	a = m.M
	if az == 0 {
		goto bV
	}
	eA = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < eA {
		p = az
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = eA + 1
	p = az
ar:
	eW = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[73])))
	cS = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[80])))
	jd = *(*int32)(unsafe.Add(a, uint32(cS)+12))
	aC = m.Env.X_PyDict_GetItem_KnownHash(m, jc, cS, jd)
	a = m.M
	if aC == 0 {
		goto bW
	}
	eX = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < eX {
		r = aC
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = eX + 1
	r = aC
as:
	e0 = m.G1
	jh = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[73])))
	cT = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[77])))
	ji = *(*int32)(unsafe.Add(a, uint32(cT)+12))
	aD = m.Env.X_PyDict_GetItem_KnownHash(m, jh, cT, ji)
	a = m.M
	if aD == 0 {
		goto bX
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < e1 {
		aE = aD
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = e1 + 1
	aE = aD
at:
	e4 = m.G1
	jm = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[73])))
	cU = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[78])))
	jn = *(*int32)(unsafe.Add(a, uint32(cU)+12))
	aF = m.Env.X_PyDict_GetItem_KnownHash(m, jm, cU, jn)
	a = m.M
	if aF == 0 {
		goto bY
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < e5 {
		bZ = aF
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = e5 + 1
	bZ = aF
au:
	D = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if D != 0 {
		goto bZ
	}
	cV = 0
	a7 = cV
	a8 = cV
	a9 = 299
	ba = aE
	bb = cV
	bc = c
	bd = r
	be = bZ
	bf = p
	goto w
bP:
	ex = m.Env.PyErr_Occurred(m)
	a = m.M
	if ex == 0 {
		goto av
	}
	iS = m.G15
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	iU = m.Env.PyErr_GivenExceptionMatches(m, ex, iT)
	a = m.M
	if iU != 0 {
		goto b0
	}
	g = b
	h = 296
	i = d
	j = e
	k = c
	l = N
	goto a
av:
	ey = Fn4652(m, cN)
	a = m.M
	if ey != 0 {
		t = ey
		goto am
	}
	g = b
	h = 296
	i = d
	j = e
	k = c
	l = N
	goto a
b0:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto av
bU:
	eD = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[73])))
	cP = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[76])))
	i4 = *(*int32)(unsafe.Add(a, uint32(cP)+12))
	aA = m.Env.X_PyDict_GetItem_KnownHash(m, i3, cP, i4)
	a = m.M
	if aA == 0 {
		goto b1
	}
	eE = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < eE {
		L = aA
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = eE + 1
	L = aA
aw:
	i8 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	i9 = m.G28
	if i8 == i9 {
		goto b2
	}
	ai = 0
	aB = L
	eL = b + 116
	eM = -2147483646
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c
	ja = m.G1
	jb = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = jb
	eN = 0
	bY = Fn4644(m, aB, eL, eM, eN)
	a = m.M
	if ai == eN {
		goto B
	}
	eO = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < eO {
		goto B
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = eP
	if eP != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
B:
	eQ = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < eQ {
		goto ax
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = eR
	if eR != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
ax:
	eS = 0
	if bY != 0 {
		goto b4
	}
	g = b
	h = 302
	i = d
	j = e
	k = c
	l = eS
	goto a
bV:
	eB = m.Env.PyErr_Occurred(m)
	a = m.M
	if eB == 0 {
		goto ay
	}
	i0 = m.G15
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	i2 = m.Env.PyErr_GivenExceptionMatches(m, eB, i1)
	a = m.M
	if i2 != 0 {
		goto b5
	}
	g = b
	h = 299
	i = d
	j = e
	k = c
	l = N
	goto a
ay:
	eC = Fn4652(m, cO)
	a = m.M
	if eC != 0 {
		p = eC
		goto ar
	}
	g = b
	h = 299
	i = d
	j = e
	k = c
	l = N
	goto a
b5:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ay
b1:
	eF = m.Env.PyErr_Occurred(m)
	a = m.M
	if eF == 0 {
		goto az
	}
	i5 = m.G15
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	i7 = m.Env.PyErr_GivenExceptionMatches(m, eF, i6)
	a = m.M
	if i7 != 0 {
		goto b6
	}
	g = b
	h = 302
	i = d
	j = e
	k = c
	l = N
	goto a
az:
	eG = Fn4652(m, cP)
	a = m.M
	if eG != 0 {
		L = eG
		goto aw
	}
	g = b
	h = 302
	i = d
	j = e
	k = c
	l = N
	goto a
b6:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto az
b2:
	cQ = *(*int32)(unsafe.Add(a, uint32(L)+8))
	cR = *(*int32)(unsafe.Add(a, uint32(L)+12))
	eH = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < eH {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = eH + 1
b7:
	eI = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < eI {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(cQ))) = eI + 1
b8:
	eJ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < eJ {
		goto aA
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = eK
	if eK != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aA:
	ai = cR
	aB = cQ
	eL = b + 112
	eM = 3
	goto b3
b4:
	eT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eT {
		goto aB
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eU
	if eU != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aB:
	eV = m.Env.PySequence_List(m, bY)
	a = m.M
	if eV != 0 {
		f = eV
		q = bY
		goto b
	}
	g = b
	h = 303
	i = d
	j = e
	k = bY
	l = eS
	goto a
aC:
	b2 = 0
	bv = b2
	bw = b2
	bx = 299
	by = b2
	bz = b2
	bA = c
	bB = p
	goto v
bW:
	eY = m.Env.PyErr_Occurred(m)
	a = m.M
	if eY == 0 {
		goto b9
	}
	je = m.G15
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	jg = m.Env.PyErr_GivenExceptionMatches(m, eY, jf)
	a = m.M
	if jg == 0 {
		goto aC
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b9:
	eZ = Fn4652(m, cS)
	a = m.M
	if eZ == 0 {
		goto aC
	}
	r = eZ
	goto as
aD:
	b1 = 0
	am = b1
	an = b1
	ao = 299
	ap = b1
	aq = b1
	ar = c
	as = r
	at = p
	goto k
bX:
	e2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e2 == 0 {
		goto ca
	}
	jj = m.G15
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	jl = m.Env.PyErr_GivenExceptionMatches(m, e2, jk)
	a = m.M
	if jl == 0 {
		goto aD
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ca:
	e3 = Fn4652(m, cT)
	a = m.M
	if e3 == 0 {
		goto aD
	}
	aE = e3
	goto at
aE:
	c1 = 0
	am = c1
	an = c1
	ao = 299
	ap = aE
	aq = c1
	ar = c
	as = r
	at = p
	goto k
bY:
	e6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e6 == 0 {
		goto cb
	}
	jo = m.G15
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	jq = m.Env.PyErr_GivenExceptionMatches(m, e6, jp)
	a = m.M
	if jq == 0 {
		goto aE
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cb:
	e7 = Fn4652(m, cU)
	a = m.M
	if e7 == 0 {
		goto aE
	}
	bZ = e7
	goto au
bZ:
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = bZ
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = aE
	e8 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)+52))
	fa = *(*int32)(unsafe.Add(a, uint32(e8)+56))
	if fa == 0 {
		goto aF
	}
	fb = *(*int32)(unsafe.Add(a, uint32(fa)+4))
	if fb == 0 {
		goto aF
	}
	jr = m.T0[fb].(func(*base.Module, int32, int32) int32)(m, r, D)
	a = m.M
	P = jr
aG:
	if P != 0 {
		goto cc
	}
	cW = 0
	am = D
	an = cW
	ao = 299
	ap = cW
	aq = cW
	ar = c
	as = r
	at = p
	goto k
aF:
	if e9 == 0 {
		goto cd
	}
	js = *(*int32)(unsafe.Add(a, uint32(e9)+12))
	if js != 0 {
		jt = Fn4657(m, r, D)
		a = m.M
		P = jt
		goto aG
	}
cd:
	ju = Fn4658(m, r, D)
	a = m.M
	P = ju
	goto aG
cc:
	fc = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fc {
		goto aH
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fd
	if fd != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aH:
	fe = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fe {
		goto aI
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ff
	if ff != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aI:
	jv = *(*int32)(unsafe.Add(a, uint32(p)+4))
	jw = m.G28
	if jv == jw {
		goto ce
	}
	aj = 0
	fk = b + 116
	fl = -2147483646
	aG = p
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aj
	fm = 0
	s = Fn4644(m, aG, fk, fl, fm)
	a = m.M
	if aj == fm {
		goto C
	}
	fn = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < fn {
		goto C
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = fo
	if fo != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
C:
	fp = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fp {
		goto aJ
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fq
	if fq != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aJ:
	fr = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < fr {
		goto aK
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = fs
	if fs != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aK:
	if s != 0 {
		goto cg
	}
	bO = 299
	bP = c
	goto g
ce:
	cX = *(*int32)(unsafe.Add(a, uint32(p)+8))
	cY = *(*int32)(unsafe.Add(a, uint32(p)+12))
	fg = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < fg {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = fg + 1
ch:
	fh = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < fh {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = fh + 1
ci:
	fi = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fi {
		goto aL
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fj
	if fj != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aL:
	aj = cY
	fk = b + 112
	fl = 3
	aG = cX
	goto cf
cg:
	ft = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ft {
		goto aM
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fu
	if fu != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aM:
	fv = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fv {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = fv + 1
cj:
	cZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cZ
	jx = m.G1
	jy = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = s
	v = m.Env.PyObject_VectorcallMethod(m, jy, b+112, int32(-2147483647), cZ)
	a = m.M
	fw = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fw {
		goto aN
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fx
	if fx != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aN:
	if v == 0 {
		g = b
		h = 300
		i = d
		j = e
		k = s
		l = cZ
		goto a
	}
	jz = *(*int32)(unsafe.Add(a, uint32(v)+4))
	jA = m.G20
	if jz != jA {
		goto aO
	}
	jB = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, v)
	a = m.M
	if jB == 0 {
		goto aO
	}
	fy = *(*int32)(unsafe.Add(a, uint32(v)))
	if fy <= 1073741823 {
		goto ck
	}
	f = v
	q = s
	goto b
aP:
	if 1073741823 < c0 {
		f = b0
		q = s
		goto b
	}
	fB = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fB
	if fB != 0 {
		f = b0
		q = s
		goto b
	}
	gk = v
	gl = b0
	gm = s
	goto aq
aO:
	fA = m.Env.PySequence_List(m, v)
	a = m.M
	if fA != 0 {
		goto cl
	}
	aU = v
	aV = 300
	aW = 0
	aX = s
	goto f
ck:
	fz = fy + 1
	*(*int32)(unsafe.Add(a, uint32(v))) = fz
	c0 = fz
	b0 = v
	goto aP
cl:
	jC = *(*int32)(unsafe.Add(a, uint32(v)))
	c0 = jC
	b0 = fA
	goto aP
bQ:
	fE = m.Env.PyErr_Occurred(m)
	a = m.M
	if fE == 0 {
		goto cm
	}
	jF = m.G15
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	jH = m.Env.PyErr_GivenExceptionMatches(m, fE, jG)
	a = m.M
	if jH == 0 {
		goto ai
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cm:
	fF = Fn4652(m, c2)
	a = m.M
	if fF == 0 {
		goto ai
	}
	w = fF
	goto an
bR:
	fI = m.Env.PyErr_Occurred(m)
	a = m.M
	if fI == 0 {
		goto cn
	}
	jK = m.G15
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	jM = m.Env.PyErr_GivenExceptionMatches(m, fI, jL)
	a = m.M
	if jM == 0 {
		goto aj
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cn:
	fJ = Fn4652(m, c3)
	a = m.M
	if fJ == 0 {
		goto aj
	}
	b3 = fJ
	goto ao
bS:
	fM = m.Env.PyErr_Occurred(m)
	a = m.M
	if fM == 0 {
		goto co
	}
	jP = m.G15
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	jR = m.Env.PyErr_GivenExceptionMatches(m, fM, jQ)
	a = m.M
	if jR == 0 {
		goto al
	}
	m.Env.PyErr_Clear(m)
	a = m.M
co:
	fN = Fn4652(m, c4)
	a = m.M
	if fN == 0 {
		goto al
	}
	b4 = fN
	goto ap
bT:
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = b4
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = b3
	fQ = *(*int32)(unsafe.Add(a, uint32(w)+4))
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)+52))
	fS = *(*int32)(unsafe.Add(a, uint32(fQ)+56))
	if fS == 0 {
		goto aQ
	}
	fT = *(*int32)(unsafe.Add(a, uint32(fS)+4))
	if fT == 0 {
		goto aQ
	}
	jS = m.T0[fT].(func(*base.Module, int32, int32) int32)(m, w, E)
	a = m.M
	Q = jS
aR:
	if Q != 0 {
		goto cp
	}
	aK = 0
	aY = aK
	al = t
	aZ = aK
	a0 = fO
	a1 = E
	a2 = aK
	a3 = c
	a4 = aK
	a5 = w
	a6 = aK
	goto m
aQ:
	if fR == 0 {
		goto cq
	}
	jT = *(*int32)(unsafe.Add(a, uint32(fR)+12))
	if jT != 0 {
		jU = Fn4657(m, w, E)
		a = m.M
		Q = jU
		goto aR
	}
cq:
	jV = Fn4658(m, w, E)
	a = m.M
	Q = jV
	goto aR
cp:
	fU = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fU {
		goto aS
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fV
	if fV != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aS:
	fW = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fW {
		goto aT
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fX
	if fX != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aT:
	jW = *(*int32)(unsafe.Add(a, uint32(t)+4))
	jX = m.G28
	if jW == jX {
		goto cr
	}
	aL = t
	ak = 0
	f2 = b + 116
	f3 = -2147483646
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ak
	f4 = 0
	u = Fn4644(m, aL, f2, f3, f4)
	a = m.M
	if ak == f4 {
		goto D
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < f5 {
		goto D
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = f6
	if f6 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
D:
	f7 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < f7 {
		goto aU
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = f8
	if f8 != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aU:
	f9 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < f9 {
		goto aV
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = ga
	if ga != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aV:
	if u != 0 {
		goto ct
	}
	bO = 296
	bP = c
	goto g
cr:
	c5 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	c6 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	fY = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < fY {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(c6))) = fY + 1
cu:
	fZ = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < fZ {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(c5))) = fZ + 1
cv:
	f0 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < f0 {
		goto aW
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = f1
	if f1 != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aW:
	aL = c5
	ak = c6
	f2 = b + 112
	f3 = 3
	goto cs
ct:
	gb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gb {
		goto aX
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gc
	if gc != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aX:
	gd = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < gd {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = gd + 1
cw:
	c7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c7
	jY = m.G1
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = u
	x = m.Env.PyObject_VectorcallMethod(m, jZ, b+112, int32(-2147483647), c7)
	a = m.M
	ge = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ge {
		goto aY
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = gf
	if gf != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aY:
	if x == 0 {
		g = b
		h = 297
		i = d
		j = e
		k = u
		l = c7
		goto a
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	j1 = m.G20
	if j0 != j1 {
		goto aZ
	}
	j2 = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, x)
	a = m.M
	if j2 == 0 {
		goto aZ
	}
	gg = *(*int32)(unsafe.Add(a, uint32(x)))
	if gg <= 1073741823 {
		goto cx
	}
	f = x
	q = u
	goto b
a0:
	if 1073741823 < c9 {
		f = b5
		q = u
		goto b
	}
	gj = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = gj
	if gj != 0 {
		f = b5
		q = u
		goto b
	}
	gk = x
	gl = b5
	gm = u
	goto aq
aZ:
	gi = m.Env.PySequence_List(m, x)
	a = m.M
	if gi != 0 {
		goto cy
	}
	c8 = 0
	cl = c8
	cm = x
	cn = b
	co = 297
	cp = d
	cq = e
	cr = c8
	cs = c8
	ct = u
	goto V
cx:
	gh = gg + 1
	*(*int32)(unsafe.Add(a, uint32(x))) = gh
	c9 = gh
	b5 = x
	goto a0
cy:
	j3 = *(*int32)(unsafe.Add(a, uint32(x)))
	c9 = j3
	b5 = gi
	goto a0
bt:
	gn = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gn {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = gn + 1
cz:
	da = 0
	z = da
	A = da
	db = da
	gp = -1
cA:
	gq = gp + 1
	j4 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if j4 <= gq {
		goto cB
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	n = *(*int32)(unsafe.Add(a, uint32(j5+db)))
	gr = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < gr {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = gr + 1
cC:
	gs = *(*int32)(unsafe.Add(a, uint32(n)+4))
	j6 = m.G21
	if gs == j6 {
		goto cD
	}
	j7 = m.G20
	if gs != j7 {
		goto cE
	}
	gt = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if gt != 2 {
		aM = gt
		goto a1
	}
	gu = *(*int32)(unsafe.Add(a, uint32(n)+12))
	b6 = *(*int32)(unsafe.Add(a, uint32(gu)))
	gv = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < gv {
		gw = gu
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = gv + 1
	j8 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	gw = j8
cF:
	dc = *(*int32)(unsafe.Add(a, uint32(gw)+4))
	gx = *(*int32)(unsafe.Add(a, uint32(dc)))
	if gx <= 1073741823 {
		df = dc
		gD = b6
		gE = gx
		goto a2
	}
	aN = dc
	aO = b6
a3:
	gF = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < gF {
		S = aN
		T = aO
		goto n
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = gG
	if gG == 0 {
		gM = aN
		gN = n
		gO = aO
		goto a4
	}
	S = aN
	T = aO
n:
	if A == 0 {
		goto E
	}
	gP = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < gP {
		goto E
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = gQ
	if gQ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
E:
	if z == 0 {
		goto F
	}
	gR = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < gR {
		goto F
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = gS
	if gS != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
F:
	kj = m.Env.PyDict_SetItem(m, F, T, S)
	a = m.M
	if kj == 0 {
		z = S
		A = T
		db = db + 4
		gp = gq
		goto cA
	}
	b8 = 0
	ce = b8
	cf = b8
	cg = b8
	ch = T
	ci = S
	cj = b8
cG:
	hk = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < hk {
		aQ = ce
		aR = cf
		aS = cg
		U = ci
		aT = cj
		goto G
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = hl
	if hl != 0 {
		aQ = ce
		aR = cf
		aS = cg
		U = ci
		aT = cj
		goto G
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
	aQ = ce
	aR = cf
	aS = cg
	U = ci
	aT = cj
G:
	if U == 0 {
		goto H
	}
	hm = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < hm {
		goto H
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = hn
	if hn != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
H:
	dh = 0
	ho = 305
	if aR == dh {
		a7 = aQ
		a8 = aS
		a9 = ho
		ba = dh
		bb = f
		bc = q
		bd = aT
		be = f
		bf = F
		goto w
	}
	aY = aQ
	al = aR
	aZ = aS
	a0 = ho
	a1 = dh
	a2 = f
	a3 = q
	a4 = aT
	a5 = f
	a6 = F
	goto m
I:
	if A == 0 {
		aQ = ca
		aR = cb
		aS = cc
		U = z
		aT = cd
		goto G
	}
	ce = ca
	cf = cb
	cg = cc
	ch = A
	ci = z
	cj = cd
	goto cG
o:
	hj = 0
	ca = b9
	cb = n
	cc = hj
	cd = hj
	goto I
a5:
	he = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < he {
		goto a6
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = hf
	if hf != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
a6:
	ks = Fn4776(m)
	a = m.M
	if ks != 0 {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = hd
	hg = m.G1
	if R != 0 {
		goto cI
	}
	hh = 18628
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hg + hh
	kt = m.G38
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	kv = m.Env.PyErr_Format(m, ku, hg+37992, b+64)
	a = m.M
cH:
	hi = 0
	ca = 0
	cb = hi
	cc = R
	cd = hi
	goto I
cB:
	gT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gT {
		goto a7
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = gU
	if gU != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
a7:
	if A == 0 {
		goto J
	}
	gV = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < gV {
		goto J
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = gW
	if gW != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
J:
	if z == 0 {
		goto K
	}
	gX = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < gX {
		goto K
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = gY
	if gY != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
K:
	kk = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[82])))
	kl = *(*int32)(unsafe.Add(a, uint32(H)+4))
	g0 = *(*int32)(unsafe.Add(a, uint32(kl)+76))
	if g0 == 0 {
		goto cK
	}
	km = m.T0[g0].(func(*base.Module, int32, int32, int32) int32)(m, H, gZ, F)
	a = m.M
	g1 = km
cL:
	g2 = 0
	if g2 <= g1 {
		goto cM
	}
	g3 = 0
	bv = g3
	bw = g3
	bx = 305
	by = g2
	bz = f
	bA = q
	bB = F
	goto v
a4:
	m.Env.X_Py_Dealloc(m, gN)
	a = m.M
	S = gM
	T = gO
	goto n
cE:
	y = m.Env.PyObject_GetIter(m, n)
	a = m.M
	if y != 0 {
		goto cN
	}
	b9 = 0
	goto o
a2:
	*(*int32)(unsafe.Add(a, uint32(df))) = gE + 1
	aN = df
	aO = gD
	goto a3
cO:
	b7 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	gB = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < gB {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = gB + 1
cP:
	de = *(*int32)(unsafe.Add(a, uint32(n)+20))
	gC = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741824 <= gC {
		aN = de
		aO = b7
		goto a3
	}
	df = de
	gD = b7
	gE = gC
	goto a2
a1:
	if aM < 3 {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	j9 = m.G1
	ka = m.G38
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	kc = m.Env.PyErr_Format(m, kb, j9+88972, b+32)
	a = m.M
	b9 = 0
	goto o
cD:
	gy = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if gy == 2 {
		goto cO
	}
	aM = gy
	goto a1
cQ:
	dd = 0
	if aM < dd {
		b9 = dd
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aM
	gz = m.G1
	if aM == 1 {
		goto cR
	}
	gA = 18628
cS:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gz + gA
	kd = m.G38
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	kf = m.Env.PyErr_Format(m, ke, gz+37992, b+48)
	a = m.M
	b9 = dd
	goto o
cR:
	gA = 89434
	goto cS
cN:
	gH = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < gH {
		goto a8
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = gI
	if gI != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
a8:
	kg = *(*int32)(unsafe.Add(a, uint32(y)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(kg)+112))
	R = m.T0[dg].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	if R == 0 {
		hd = 0
		goto a5
	}
	aP = m.T0[dg].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	if aP == 0 {
		hd = 1
		goto a5
	}
	gJ = 0
	kh = m.T0[dg].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	ki = Fn4773(m, kh, 2)
	a = m.M
	if ki < gJ {
		ca = aP
		cb = gJ
		cc = R
		cd = y
		goto I
	}
	gK = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < gK {
		S = aP
		T = R
		goto n
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = gL
	if gL != 0 {
		S = aP
		T = R
		goto n
	}
	gM = aP
	gN = y
	gO = R
	goto a4
cK:
	kn = m.Env.PyObject_SetAttr(m, H, gZ, F)
	a = m.M
	g1 = kn
	goto cL
cM:
	g4 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < g4 {
		goto a9
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = g5
	if g5 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
a9:
	ko = m.G1
	g6 = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[83])))
	kp = *(*int32)(unsafe.Add(a, uint32(H)+4))
	g7 = *(*int32)(unsafe.Add(a, uint32(kp)+76))
	if g7 == 0 {
		goto cT
	}
	kq = m.T0[g7].(func(*base.Module, int32, int32, int32) int32)(m, H, g6, f)
	a = m.M
	g8 = kq
cU:
	if 0 <= g8 {
		goto cV
	}
	g = b
	h = 306
	i = d
	j = e
	k = q
	l = f
	goto a
cT:
	kr = m.Env.PyObject_SetAttr(m, H, g6, f)
	a = m.M
	g8 = kr
	goto cU
cV:
	g9 = m.G5
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	if 1073741823 < ha {
		hc = g9
		goto cW
	}
	hb = m.G5
	*(*int32)(unsafe.Add(a, uint32(hb))) = ha + 1
	hc = hb
cW:
	bQ = b
	cu = hc
	cv = d
	cw = e
	bR = q
	bS = f
	goto bm
cI:
	hh = 89434
	goto cJ
}
func Fn8113(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fQ, b, bp, fR, aV, aW, bq, aX, br, aY, fS, fT, bs, fU, bt, fV int32
	var bu, aZ, fW, ak, fX, fY, fZ, al, bv, bw, am, bx, a0, a1, by, f0 int32
	var bz, f1, bA, w, c, V, bB, f2, f3, bC, f4, bD, f5, G, f6, bE int32
	var bF, bG, f7, f8, f9, an, bH, bI, bJ, ga, H, gb, gc, bK, gd, bL int32
	var ge, v, gf, bM, gg, bN, gh, gi, q, gj, bO, bP, x, gk, bQ, bR int32
	var bS, e, gl, bT, bU, y, bV, bW, bX, ao, gm, z, bY, gn, ap, a2 int32
	var bZ, b0, b1, b2, W, I, b3, b4, b5, X, b6, b7, b8, b9, ca, cb int32
	var cc, cd, ce, Y, gp, a3, A, gq, cf, a4, cg, a5, ch, gr, aq, i int32
	var j, ci, a6, gs, gt, Z, cj, ck, cl, cm, gu, cn, gv, co, gw, gx int32
	var d, gy, cp, gz, cq, gA, gB, f, cr, gC, gD, J, a7, cs, ct, cu int32
	var gE, gF, gG, gH, gI, gJ, gK, gL, cv, cw, gM, B, gN, gO, a8, cx int32
	var cy, gP, gQ, K, cz, cA, cB, gR, cC, gS, cD, gT, gU, cE, gV, cF int32
	var cG, cH, gW, gX, L, a9, cI, cJ, cK, gY, gZ, g0, g1, g2, g3, g4 int32
	var g5, cL, cM, g6, C, aa, g7, cN, g8, cO, g9, ha, D, cP, cQ, cR int32
	var cS, cT, ar, cU, hb, hc, ab, cV, cW, cX, cY, hd, he, ac, cZ, c0 int32
	var c1, c2, c3, c4, hf, c5, hg, c6, hh, hi, h, c7, hj, hk, c8, ba int32
	var hl, c9, da, hm, hn, ho, hp, hq, hr, hs, ht, db, dc, hu, k, dd int32
	var de, df, hv, dg, hw, dh, hx, hy, di, dj, dk, dl, dm, hz, hA, ad int32
	var dn, do, dp, dq, dr, as, ds, dt, du, dv, dw, dx, dy, hB, dz, hC int32
	var dA, hD, hE, hF, dB, hG, hH, hI, hJ, N, dC, dD, dE, dF, bb, hK int32
	var ae, dG, O, at, dH, dI, dJ, au, dK, dL, dM, av, dN, dO, dP, r int32
	var bc, hL, dQ, dR, dS, bd, dT, af, dU, be, dV, bf, s, t, hM, dW int32
	var hN, dX, hO, hP, g, bg, dY, hQ, hR, dZ, bh, hS, d0, d1, hT, hU int32
	var hV, hW, hX, hY, hZ, h0, d2, d3, h1, l, d4, d5, d6, h2, d7, h3 int32
	var d8, h4, h5, d9, ea, eb, ec, ed, bi, h6, h7, ag, ee, ef, eg, eh int32
	var ei, aw, ej, ek, el, em, en, eo, ep, P, ax, ay, h8, h9, az, eq int32
	var er, es, et, eu, ev, bj, aA, aB, ew, aC, ex, ey, ez, eA, eB, eC int32
	var aD, eD, eE, eF, aE, eG, eH, eI, aF, eJ, eK, bk, bl, ah, bm, eL int32
	var eM, u, aG, eN, eO, n, E, aH, eP, eQ, eR, Q, R, S, T, ia int32
	var eS, ib, ic, id, eT, ie, ig, ih, ii, p, eU, eV, eW, eX, ij, ik int32
	var il, im, in, bn, eY, eZ, io, bo, e0, e1, e2, e3, e4, e5, e6, e7 int32
	var e8, aI, e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, aJ, fk, fl int32
	var fm, fn, fo, fp, o, aK, fq, fr, ai, fs, ft, fu, aL, fv, fw, aM int32
	var fx, fy, fz, aN, aO, aP, aQ, aR, aS, fA, fB, F, U, fC, fD, aT int32
	var fE, fF, aU, fG, fH, aj int32
	var ip, iq, ir, fI, fJ, is, it, fK, fL, iu, iv, fM, fN, iw, ix, fO int64
	var fP int64
	var iy, iz, iA, iB float64
	_, _, _, _ = fZ, f6, f9, h9
	fQ = m.G0
	b = fQ - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	bp = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fR
	ip = *(*int64)(unsafe.Add(a, uint32(bp)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ip
	if l3 == 0 {
		goto ac
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aV < 0 {
		goto o
	}
	if aV == 0 {
		goto ac
	}
	switch l2 {
	case 0:
		goto ad
	case 1:
		goto ae
	case 2:
		goto aW
	default:
	}
aX:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = G + 8255
	f6 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto aY
	}
	bE = G + 4318
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bE
	if l2 < 1 {
		goto a0
	}
	bF = 2
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bF
	if l2 < 1 {
		goto a2
	}
	bG = G + 18628
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bG
	f7 = m.G13
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	f9 = m.Env.PyErr_Format(m, f8, G+88888, b)
	a = m.M
i:
	an = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if an == 0 {
		goto p
	}
	bH = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bH {
		goto p
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = bI
	if bI != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
p:
	bJ = m.G1
	Fn7925(m, bJ+8212, 714, bJ+2114)
	a = m.M
	aj = 0
j:
	m.G0 = b + 112
	return aj
k:
	fC = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fC {
		goto af
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fD
	if fD != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
af:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aT == 0 {
		goto q
	}
	fE = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fE {
		goto q
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = fF
	if fF != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
q:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aU == 0 {
		aj = F
		goto j
	}
	fG = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < fG {
		aj = F
		goto j
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = fH
	if fH != 0 {
		aj = F
		goto j
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	aj = F
	goto j
ag:
	fA = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < fA {
		F = aQ
		U = aR
		goto k
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = fB
	if fB != 0 {
		F = aQ
		U = aR
		goto k
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	F = aQ
	U = aR
	goto k
r:
	if aP == 0 {
		F = aN
		U = aO
		goto k
	}
	aQ = aN
	aR = aO
	aS = aP
	goto ag
ah:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aL == 0 {
		goto s
	}
	fv = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < fv {
		goto s
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = fw
	if fw != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
s:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aM == 0 {
		goto t
	}
	fx = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < fx {
		goto t
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = fy
	if fy != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
t:
	fz = m.G1
	Fn7925(m, fz+8212, fu, fz+2114)
	a = m.M
	aN = 0
	aO = fs
	aP = ft
	goto r
l:
	gf = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[86])))
	gg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(gg)+72))
	if bN == 0 {
		goto a4
	}
	gh = m.T0[bN].(func(*base.Module, int32, int32) int32)(m, c, bM)
	a = m.M
	q = gh
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = q
	if q != 0 {
		goto a6
	}
	ai = 0
m:
	fs = v
	ft = ai
	fu = 725
	goto ah
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = H
	gb = m.G5
	if H != 0 {
		goto a7
	}
	fs = gb
	ft = 0
	fu = 724
	goto ah
a8:
	ga = m.Env.PyObject_GetAttr(m, c, bC)
	a = m.M
	H = ga
	goto ai
n:
	c = *(*int32)(unsafe.Add(a, uint32(b)+64))
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = V
	bB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bB {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bB + 1
a9:
	f2 = m.G5
	if w != f2 {
		v = w
		goto l
	}
	f3 = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[87])))
	f4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(f4)+72))
	if bD == 0 {
		goto a8
	}
	f5 = m.T0[bD].(func(*base.Module, int32, int32) int32)(m, c, bC)
	a = m.M
	H = f5
	goto ai
ac:
	switch l2 + -1 {
	case 0:
		a0 = 0
		goto aj
	case 1:
		goto ba
	default:
		goto aX
	}
o:
	al = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if al == 0 {
		goto i
	}
	bv = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bv {
		goto i
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = bw
	if bw != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	goto i
ad:
	aY = 0
	fS = m.G1
	fT = Fn8017(m, l3, l1+l2<<2, b+72, aY, b+64, l2, aV, fS+8255, aY)
	a = m.M
	if fT < aY {
		goto o
	}
	bs = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bs != 0 {
		aZ = bs
		goto bb
	}
	fU = m.G5
	bt = *(*int32)(unsafe.Add(a, uint32(fU)))
	if 1073741823 < bt {
		goto bc
	}
	fV = m.G5
	*(*int32)(unsafe.Add(a, uint32(fV))) = bt + 1
bc:
	bu = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bu
	aZ = bu
bb:
	if l2 != 0 {
		w = aZ
		goto n
	}
	fW = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if fW != 0 {
		w = aZ
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ak + 8255
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ak + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ak + 89434
	fX = m.G13
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	fZ = m.Env.PyErr_Format(m, fY, ak+88888, b+32)
	a = m.M
	goto o
ae:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)))
	br = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < br {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = br + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aX
	goto ad
aW:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bq {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bq + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aW
	goto ae
aj:
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	by = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < by {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = by + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a1
	if a0 != 0 {
		w = a0
		goto n
	}
	f0 = m.G5
	bz = *(*int32)(unsafe.Add(a, uint32(f0)))
	if 1073741823 < bz {
		goto bg
	}
	f1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(f1))) = bz + 1
bg:
	bA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bA
	w = bA
	goto n
ba:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bx {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bx + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = am
	a0 = am
	goto aj
aY:
	bE = G + 5029
	goto aZ
a0:
	bF = 1
	goto a1
a2:
	bG = G + 89434
	goto a3
a7:
	gc = m.G5
	bK = *(*int32)(unsafe.Add(a, uint32(gc)))
	if 1073741823 < bK {
		v = H
		goto l
	}
	gd = m.G5
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(gd))) = bL
	if bL != 0 {
		v = H
		goto l
	}
	ge = m.G5
	m.Env.X_Py_Dealloc(m, ge)
	a = m.M
	v = H
	goto l
a4:
	gi = m.Env.PyObject_GetAttr(m, c, bM)
	a = m.M
	q = gi
	goto a5
a6:
	gj = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[88])))
	x = m.Env.X_PyType_Lookup(m, bO, bP)
	a = m.M
	if x == 0 {
		goto bi
	}
	gk = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(gk)+136))
	if bQ != 0 {
		goto bj
	}
	bR = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bR {
		e = x
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bR + 1
	e = x
ak:
	gl = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[89])))
	y = m.Env.X_PyType_Lookup(m, bT, bU)
	a = m.M
	if y == 0 {
		goto bk
	}
	bV = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+136))
	if bW != 0 {
		goto bl
	}
	bX = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bX {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bX + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = y
	z = y
	bY = bV
bn:
	gn = m.G28
	if bY == gn {
		goto bo
	}
	W = z
	I = 0
	b3 = b + 76
	b4 = -2147483648
bp:
	b5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	X = Fn7937(m, W, b3, b4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = X
	if I == b5 {
		goto u
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < b6 {
		goto u
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = b7
	if b7 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
u:
	b8 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < b8 {
		goto al
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = b9
	if b9 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
al:
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ca
	if X == ca {
		goto v
	}
	cb = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cb {
		goto am
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cc
	if cc != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
am:
	cd = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cd {
		goto an
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ce
	if ce != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
an:
	Y = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	gp = *(*int32)(unsafe.Add(a, uint32(Y)+92))
	a3 = gp
bq:
	A = *(*int32)(unsafe.Add(a, uint32(a3)))
	if A == 0 {
		goto br
	}
	gq = m.G5
	if A != gq {
		goto bs
	}
br:
	cf = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	if cf != 0 {
		a3 = cf
		goto bq
	}
	a4 = 0
	aq = a4
	i = a4
	j = a4
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	ci = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ci {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ci + 1
bu:
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a6
	gs = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	Z = m.Env.PyObject_VectorcallMethod(m, gt, b+72, int32(-2147483647), a6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Z
	cj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cj {
		goto ao
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ck
	if ck != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if Z != 0 {
		goto bv
	}
	n = a6
	E = 726
b:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aH == 0 {
		goto w
	}
	eP = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eP {
		goto w
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = eQ
	if eQ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
w:
	eR = m.G1
	Fn7925(m, eR+8212, E, eR+2114)
	a = m.M
	Fn7926(m, Y, b+108, b+104, b+100)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = R
	S = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = S
	T = m.Env.PyTuple_FromArray(m, b+72, int32(3))
	a = m.M
	if T == 0 {
		goto x
	}
	ia = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eS = *(*int32)(unsafe.Add(a, uint32(ia)+64))
	if eS != 0 {
		goto bw
	}
	ib = m.Env.PyObject_Call(m, e, T, int32(0))
	a = m.M
	p = ib
ap:
	eU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eU {
		goto aq
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eV
	if eV != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aq:
	eW = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eW {
		goto ar
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = eX
	if eX != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ar:
	if p == 0 {
		goto x
	}
	ij = m.G11
	if p == ij {
		goto as
	}
	ik = m.G12
	if p == ik {
		goto as
	}
	il = m.G5
	if p != il {
		goto bx
	}
as:
	im = m.G11
	bn = base.B2i32(p == im)
by:
	eY = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eY {
		goto at
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eZ
	if eZ != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
at:
	if bn < 0 {
		goto x
	}
	if bn != 0 {
		goto bz
	}
	io = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn8015(m, io, Q, R, S)
	a = m.M
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bo
x:
	fj = *(*int32)(unsafe.Add(a, uint32(Y)+92))
	aJ = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = aq
	if aJ == 0 {
		goto y
	}
	fk = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < fk {
		goto y
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = fl
	if fl != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
y:
	if i == 0 {
		goto z
	}
	fm = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fm {
		goto z
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fn
	if fn != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
z:
	if j == 0 {
		o = n
		goto a
	}
	fo = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fo {
		o = n
		goto a
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fp
	if fp != 0 {
		o = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	o = n
a:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aK == 0 {
		ai = o
		goto m
	}
	fq = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fq {
		ai = o
		goto m
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = fr
	if fr != 0 {
		ai = o
		goto m
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	ai = o
	goto m
c:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aG == 0 {
		n = d
		E = u
		goto b
	}
	eN = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < eN {
		n = d
		E = u
		goto b
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = eO
	if eO != 0 {
		n = d
		E = u
		goto b
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	n = d
	E = u
	goto b
A:
	eL = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < eL {
		goto au
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = eM
	if eM != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
au:
	u = bm
	goto c
av:
	cz = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cz {
		goto aw
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cA
	if cA != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aw:
	cB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cB
	gR = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[91])))
	gS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(gS)+76))
	if cD == cB {
		goto bA
	}
	gT = m.T0[cD].(func(*base.Module, int32, int32, int32) int32)(m, c, cC, K)
	a = m.M
	cE = gT
bB:
	if -1 < cE {
		goto bC
	}
	gV = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bk = gV
	bl = 728
bD:
	if bk == 0 {
		u = bl
		goto c
	}
	ah = bk
	bm = bl
	goto A
ax:
	o = 0
	goto a
bi:
	gP = m.G4
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	m.Env.PyErr_SetObject(m, gQ, bP)
	a = m.M
	goto ax
bj:
	bS = m.T0[bQ].(func(*base.Module, int32, int32, int32) int32)(m, x, q, bO)
	a = m.M
	if bS == 0 {
		goto ax
	}
	e = bS
	goto ak
v:
	a8 = 0
	cx = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cx {
		o = a8
		goto a
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cy
	if cy != 0 {
		o = a8
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	o = a8
	goto a
bk:
	gN = m.G4
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	m.Env.PyErr_SetObject(m, gO, bU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	goto v
bl:
	ao = m.T0[bW].(func(*base.Module, int32, int32, int32) int32)(m, y, q, bT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ao
	if ao == 0 {
		goto v
	}
	gm = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	z = ao
	bY = gm
	goto bn
bo:
	ap = *(*int32)(unsafe.Add(a, uint32(z)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	bZ = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < bZ {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = bZ + 1
bE:
	b0 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < b0 {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = b0 + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ap
	b1 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < b1 {
		goto ay
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = b2
	if b2 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ay:
	W = ap
	I = a2
	b3 = b + 72
	b4 = 1
	goto bp
bs:
	cg = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cg {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = cg + 1
bG:
	a5 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < ch {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = ch + 1
bH:
	gr = m.Env.PyException_GetTraceback(m, A)
	a = m.M
	aq = A
	i = a5
	j = gr
	goto bt
bv:
	cl = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cl {
		goto az
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cm
	if cm != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
az:
	gu = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[91])))
	gv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	co = *(*int32)(unsafe.Add(a, uint32(gv)+72))
	if co == 0 {
		goto bI
	}
	gw = m.T0[co].(func(*base.Module, int32, int32) int32)(m, c, cn)
	a = m.M
	d = gw
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = d
	if d != 0 {
		goto bK
	}
	u = 727
	goto c
bI:
	gx = m.Env.PyObject_GetAttr(m, c, cn)
	a = m.M
	d = gx
	goto bJ
bK:
	gy = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[91])))
	gz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(gz)+72))
	if cq == 0 {
		goto bL
	}
	gA = m.T0[cq].(func(*base.Module, int32, int32) int32)(m, c, cp)
	a = m.M
	f = gA
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = f
	if f != 0 {
		goto bN
	}
	u = 728
	goto c
bL:
	gB = m.Env.PyObject_GetAttr(m, c, cp)
	a = m.M
	f = gB
	goto bM
bN:
	cr = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gC = m.G26
	gD = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[92])))
	if cr != gC {
		goto bO
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if a7&1 == 0 {
		goto bP
	}
	cs = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cs {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = cs + 1
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = J
	K = J
	goto av
d:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	if B != 0 {
		K = B
		goto av
	}
	ah = f
	bm = 728
	goto A
bR:
	cv = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if ct != 0 {
		goto bS
	}
	cw = cv
bT:
	gM = m.Env.PyLong_FromLong(m, cw+1)
	a = m.M
	B = gM
	goto d
bO:
	gJ = m.G27
	if cr != gJ {
		goto bU
	}
	iy = *(*float64)(unsafe.Add(a, uint32(f)+8))
	gK = m.Env.PyFloat_FromDouble(m, base.F64_add(iy, float64(1)))
	a = m.M
	B = gK
	goto d
bP:
	ct = a7 & 2
	cu = int32(uint32(a7) >> 3)
	if cu == 1 {
		goto bR
	}
	if cu != 2 {
		goto bV
	}
	iq = int64(*(*uint32)(unsafe.Add(a, uint32(f)+16)))
	ir = int64(*(*uint32)(unsafe.Add(a, uint32(f)+12)))
	fI = iq<<30 | ir
	if ct != 0 {
		goto bW
	}
	fJ = fI
bX:
	gE = m.Env.PyLong_FromLongLong(m, fJ+1)
	a = m.M
	B = gE
	goto d
bV:
	gF = m.G26
	gG = *(*int32)(unsafe.Add(a, uint32(gF)+48))
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	gI = m.T0[gH].(func(*base.Module, int32, int32) int32)(m, f, J)
	a = m.M
	B = gI
	goto d
bW:
	fJ = 0 - fI
	goto bX
bU:
	gL = m.Env.PyNumber_InPlaceAdd(m, f, J)
	a = m.M
	B = gL
	goto d
bS:
	cw = 0 - cv
	goto bT
bA:
	gU = m.Env.PyObject_SetAttr(m, c, cC, K)
	a = m.M
	cE = gU
	goto bB
bC:
	cF = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cF {
		goto aA
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cG
	if cG != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aA:
	cH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gW = m.G26
	gX = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[92])))
	if cH != gW {
		goto bY
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if a9&1 == 0 {
		goto bZ
	}
	cI = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cI {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = cI + 1
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = L
	aa = L
b1:
	g7 = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[93])))
	g8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(g8)+72))
	if cO == 0 {
		goto b2
	}
	g9 = m.T0[cO].(func(*base.Module, int32, int32) int32)(m, c, cN)
	a = m.M
	D = g9
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = D
	if D != 0 {
		goto b4
	}
	ae = 0
	dG = 730
b5:
	O = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	at = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = at
	if ae == at {
		goto B
	}
	dH = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dH {
		goto B
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dI
	if dI != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
B:
	dJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dJ
	au = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if au == dJ {
		goto C
	}
	dK = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dK {
		goto C
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dL
	if dL != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
C:
	dM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dM
	av = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if av == dM {
		goto D
	}
	dN = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dN {
		goto D
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dO
	if dO != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
D:
	dP = *(*int32)(unsafe.Add(a, uint32(O)+92))
	r = *(*int32)(unsafe.Add(a, uint32(dP)))
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(dP))) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bc
	if r == bc {
		goto b6
	}
	hL = m.G5
	if r != hL {
		goto b7
	}
b6:
	dQ = 0
	if r == dQ {
		goto E
	}
	dR = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dR {
		goto E
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dS
	if dS != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
E:
	dV = 0
	bf = dQ
	s = dV
	t = dV
b8:
	Fn7926(m, O, b+96, b+92, b+88)
	a = m.M
	hM = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[91])))
	hN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dX = *(*int32)(unsafe.Add(a, uint32(hN)+72))
	if dX == 0 {
		goto b9
	}
	hO = m.T0[dX].(func(*base.Module, int32, int32) int32)(m, c, dW)
	a = m.M
	g = hO
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = g
	bg = 738
	if g != 0 {
		goto cb
	}
	aA = 0
	aB = bg
F:
	ew = *(*int32)(unsafe.Add(a, uint32(O)+92))
	aC = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = bf
	if aC == 0 {
		goto G
	}
	ex = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ex {
		goto G
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = ey
	if ey != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
G:
	if s == 0 {
		goto H
	}
	ez = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ez {
		goto H
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eA
	if eA != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
H:
	if t == 0 {
		goto I
	}
	eB = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eB {
		goto I
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eC
	if eC != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
I:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aD == 0 {
		goto J
	}
	eD = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eD {
		goto J
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = eE
	if eE != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
J:
	eF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = eF
	aE = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aE == eF {
		goto K
	}
	eG = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < eG {
		goto K
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = eH
	if eH != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
K:
	eI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = eI
	aF = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aF == eI {
		goto L
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < eJ {
		goto L
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = eK
	if eK != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	bk = aA
	bl = aB
	goto bD
M:
	hK = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ae = hK
	dG = bb
	goto b5
aB:
	bb = 730
	goto M
e:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = C
	if C == 0 {
		goto aB
	}
	aa = C
	goto b1
cc:
	cL = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if cJ != 0 {
		goto cd
	}
	cM = cL
ce:
	g6 = m.Env.PyLong_FromLong(m, cM+1)
	a = m.M
	C = g6
	goto e
bY:
	g3 = m.G27
	if cH != g3 {
		goto cf
	}
	iz = *(*float64)(unsafe.Add(a, uint32(d)+8))
	g4 = m.Env.PyFloat_FromDouble(m, base.F64_add(iz, float64(1)))
	a = m.M
	C = g4
	goto e
bZ:
	cJ = a9 & 2
	cK = int32(uint32(a9) >> 3)
	if cK == 1 {
		goto cc
	}
	if cK != 2 {
		goto cg
	}
	is = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	it = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	fK = is<<30 | it
	if cJ != 0 {
		goto ch
	}
	fL = fK
ci:
	gY = m.Env.PyLong_FromLongLong(m, fL+1)
	a = m.M
	C = gY
	goto e
cg:
	gZ = m.G26
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)+48))
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	g2 = m.T0[g1].(func(*base.Module, int32, int32) int32)(m, d, L)
	a = m.M
	C = g2
	goto e
ch:
	fL = 0 - fK
	goto ci
cf:
	g5 = m.Env.PyNumber_Add(m, d, L)
	a = m.M
	C = g5
	goto e
cd:
	cM = 0 - cL
	goto ce
b2:
	ha = m.Env.PyObject_GetAttr(m, c, cN)
	a = m.M
	D = ha
	goto b3
b4:
	cP = Fn8043(m, aa, D)
	a = m.M
	if cP < 0 {
		goto aB
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cQ {
		goto aC
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cR
	if cR != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aC:
	cS = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cS {
		goto aD
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cT
	if cT != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if cP == 0 {
		goto cj
	}
	if 1073741823 < ar {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ar + 1
ck:
	cU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cU
	hb = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	ab = m.Env.PyObject_VectorcallMethod(m, hc, b+72, int32(-2147483647), cU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ab
	cV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cV {
		goto aE
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cW
	if cW != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if ab != 0 {
		goto cl
	}
	bb = 732
	goto M
f:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	c4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c4 {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = c4 + 1
cm:
	hf = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[91])))
	hg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(hg)+72))
	if c6 == 0 {
		goto cn
	}
	hh = m.T0[c6].(func(*base.Module, int32, int32) int32)(m, c, c5)
	a = m.M
	h = hh
co:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = h
	if h != 0 {
		goto cp
	}
	n = d
	E = 738
	goto b
aF:
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
	goto f
cj:
	if 1073741823 < ar {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ar + 1
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	hd = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	ac = m.Env.PyObject_VectorcallMethod(m, he, b+72, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ac
	cZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cZ {
		goto aG
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c0
	if c0 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if ac != 0 {
		goto cr
	}
	bb = 735
	goto M
cl:
	cX = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cX {
		goto f
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cY
	if cY == 0 {
		c3 = ab
		goto aF
	}
	goto f
cr:
	c1 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < c1 {
		goto f
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = c2
	if c2 != 0 {
		goto f
	}
	c3 = ac
	goto aF
cn:
	hi = m.Env.PyObject_GetAttr(m, c, c5)
	a = m.M
	h = hi
	goto co
cp:
	c7 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	hj = m.G26
	hk = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[92])))
	if c7 != hj {
		goto cs
	}
	ba = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if ba&1 == 0 {
		goto ct
	}
	hl = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	k = hl
g:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = k
	if k != 0 {
		goto cu
	}
	u = 738
	goto c
cv:
	db = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if c9 != 0 {
		goto cw
	}
	dc = db
cx:
	hu = m.Env.PyLong_FromLong(m, dc+-1)
	a = m.M
	k = hu
	goto g
cs:
	hr = m.G27
	if c7 != hr {
		goto cy
	}
	iA = *(*float64)(unsafe.Add(a, uint32(h)+8))
	hs = m.Env.PyFloat_FromDouble(m, base.F64_add(iA, float64(-1)))
	a = m.M
	k = hs
	goto g
ct:
	c9 = ba & 2
	da = int32(uint32(ba) >> 3)
	if da == 1 {
		goto cv
	}
	if da != 2 {
		goto cz
	}
	iu = int64(*(*uint32)(unsafe.Add(a, uint32(h)+16)))
	iv = int64(*(*uint32)(unsafe.Add(a, uint32(h)+12)))
	fM = iu<<30 | iv
	if c9 != 0 {
		goto cA
	}
	fN = fM
cB:
	hm = m.Env.PyLong_FromLongLong(m, fN+-1)
	a = m.M
	k = hm
	goto g
cz:
	hn = m.G26
	ho = *(*int32)(unsafe.Add(a, uint32(hn)+48))
	hp = *(*int32)(unsafe.Add(a, uint32(ho)+4))
	hq = m.T0[hp].(func(*base.Module, int32, int32) int32)(m, h, c8)
	a = m.M
	k = hq
	goto g
cA:
	fN = 0 - fM
	goto cB
cy:
	ht = m.Env.PyNumber_InPlaceSubtract(m, h, c8)
	a = m.M
	k = ht
	goto g
cw:
	dc = 0 - db
	goto cx
cu:
	dd = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dd {
		goto aH
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = de
	if de != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aH:
	df = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = df
	hv = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[91])))
	hw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(hw)+76))
	if dh == df {
		goto cC
	}
	hx = m.T0[dh].(func(*base.Module, int32, int32, int32) int32)(m, c, dg, k)
	a = m.M
	di = hx
cD:
	if 0 <= di {
		goto cE
	}
	ah = k
	bm = 738
	goto A
cC:
	hy = m.Env.PyObject_SetAttr(m, c, dg, k)
	a = m.M
	di = hy
	goto cD
cE:
	dj = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dj {
		goto aI
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dk
	if dk != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	dl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dl {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dl + 1
cF:
	dm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dm
	hz = m.G1
	hA = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	ad = m.Env.PyObject_VectorcallMethod(m, hA, b+72, int32(-2147483647), dm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ad
	dn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dn {
		goto aJ
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = do
	if do != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if ad == 0 {
		n = d
		E = 740
		goto b
	}
	dp = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dp {
		goto aK
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dq
	if dq != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aK:
	dr = *(*int32)(unsafe.Add(a, uint32(Y)+92))
	as = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = aq
	ds = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ds
	if as == ds {
		goto N
	}
	dt = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dt {
		goto N
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = du
	if du != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
N:
	if i == 0 {
		goto O
	}
	dv = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dv {
		goto O
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dw
	if dw != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
O:
	if j == 0 {
		goto P
	}
	dx = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dx {
		goto P
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dy
	if dy != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
P:
	hB = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[97])))
	hC = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dA = *(*int32)(unsafe.Add(a, uint32(hC)+64))
	if dA != 0 {
		goto cG
	}
	hD = m.Env.PyObject_Call(m, e, dz, int32(0))
	a = m.M
	N = hD
aL:
	dC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dC {
		goto aM
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dD
	if dD != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aM:
	if N == 0 {
		o = d
		goto a
	}
	dE = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dE {
		goto aN
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dF
	if dF != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aN:
	aQ = d
	aR = v
	aS = d
	goto ag
cG:
	hE = m.G1
	hF = m.Env.Py_EnterRecursiveCall(m, hE+9520)
	a = m.M
	if hF != 0 {
		goto aO
	}
	dB = m.T0[dA].(func(*base.Module, int32, int32, int32) int32)(m, e, dz, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if dB != 0 {
		N = dB
		goto aL
	}
	hG = m.Env.PyErr_Occurred(m)
	a = m.M
	if hG != 0 {
		goto aO
	}
	hH = m.G1
	hI = m.G16
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	m.Env.PyErr_SetString(m, hJ, hH+36487)
	a = m.M
aO:
	N = 0
	goto aL
b7:
	bd = *(*int32)(unsafe.Add(a, uint32(r)+4))
	dT = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < dT {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = dT + 1
cH:
	af = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if af != 0 {
		goto cI
	}
	be = 0
aP:
	bf = r
	s = bd
	t = be
	goto b8
cI:
	dU = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dU {
		be = af
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = dU + 1
	be = af
	goto aP
b9:
	hP = m.Env.PyObject_GetAttr(m, c, dW)
	a = m.M
	g = hP
	goto ca
cb:
	dY = *(*int32)(unsafe.Add(a, uint32(g)+4))
	hQ = m.G26
	hR = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[92])))
	if dY != hQ {
		goto cJ
	}
	bh = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if bh&1 == 0 {
		goto cK
	}
	hS = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	l = hS
h:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l
	if l == 0 {
		aA = g
		aB = bg
		goto F
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < d4 {
		goto aQ
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = d5
	if d5 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aQ:
	d6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = d6
	h2 = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[91])))
	h3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d8 = *(*int32)(unsafe.Add(a, uint32(h3)+76))
	if d8 == d6 {
		goto cL
	}
	h4 = m.T0[d8].(func(*base.Module, int32, int32, int32) int32)(m, c, d7, l)
	a = m.M
	d9 = h4
cM:
	ea = 0
	if d9 < ea {
		aA = ea
		aB = bg
		goto F
	}
	eb = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eb {
		goto aR
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ec
	if ec != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c
	ed = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ed {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ed + 1
cN:
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bi
	h6 = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	ag = m.Env.PyObject_VectorcallMethod(m, h7, b+72, int32(-2147483647), bi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ag
	ee = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ee {
		goto aS
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ef
	if ef != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	if ag != 0 {
		goto cO
	}
	aA = bi
	aB = 740
	goto F
cP:
	d2 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if d0 != 0 {
		goto cQ
	}
	d3 = d2
cR:
	h1 = m.Env.PyLong_FromLong(m, d3+-1)
	a = m.M
	l = h1
	goto h
cJ:
	hY = m.G27
	if dY != hY {
		goto cS
	}
	iB = *(*float64)(unsafe.Add(a, uint32(g)+8))
	hZ = m.Env.PyFloat_FromDouble(m, base.F64_add(iB, float64(-1)))
	a = m.M
	l = hZ
	goto h
cK:
	d0 = bh & 2
	d1 = int32(uint32(bh) >> 3)
	if d1 == 1 {
		goto cP
	}
	if d1 != 2 {
		goto cT
	}
	iw = int64(*(*uint32)(unsafe.Add(a, uint32(g)+16)))
	ix = int64(*(*uint32)(unsafe.Add(a, uint32(g)+12)))
	fO = iw<<30 | ix
	if d0 != 0 {
		goto cU
	}
	fP = fO
cV:
	hT = m.Env.PyLong_FromLongLong(m, fP+-1)
	a = m.M
	l = hT
	goto h
cT:
	hU = m.G26
	hV = *(*int32)(unsafe.Add(a, uint32(hU)+48))
	hW = *(*int32)(unsafe.Add(a, uint32(hV)+4))
	hX = m.T0[hW].(func(*base.Module, int32, int32) int32)(m, g, dZ)
	a = m.M
	l = hX
	goto h
cU:
	fP = 0 - fO
	goto cV
cS:
	h0 = m.Env.PyNumber_InPlaceSubtract(m, g, dZ)
	a = m.M
	l = h0
	goto h
cQ:
	d3 = 0 - d2
	goto cR
cL:
	h5 = m.Env.PyObject_SetAttr(m, c, d7, l)
	a = m.M
	d9 = h5
	goto cM
cO:
	eg = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < eg {
		goto aT
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = eh
	if eh != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aT:
	ei = *(*int32)(unsafe.Add(a, uint32(O)+92))
	aw = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = bf
	ej = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ej
	if aw == ej {
		goto Q
	}
	ek = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ek {
		goto Q
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = el
	if el != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
Q:
	if s == 0 {
		goto R
	}
	em = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < em {
		goto R
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = en
	if en != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
R:
	if t == 0 {
		goto S
	}
	eo = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eo {
		goto S
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ep
	if ep != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
S:
	P = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ax = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ay == 0 {
		goto aU
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(ay)+20))
	if h8 == P {
		goto aU
	}
	h9 = m.Env.PyException_SetTraceback(m, ay, P)
	a = m.M
aU:
	az = *(*int32)(unsafe.Add(a, uint32(O)+88))
	*(*int32)(unsafe.Add(a, uint32(O)+88)) = ay
	if az == 0 {
		goto T
	}
	eq = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < eq {
		goto T
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = er
	if er != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
T:
	if ax == 0 {
		goto U
	}
	es = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < es {
		goto U
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = et
	if et != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
U:
	if P == 0 {
		goto V
	}
	eu = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eu {
		goto V
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ev
	if ev != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
V:
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bj
	u = dG
	goto c
bw:
	ic = m.G1
	id = m.Env.Py_EnterRecursiveCall(m, ic+9520)
	a = m.M
	if id != 0 {
		goto aV
	}
	eT = m.T0[eS].(func(*base.Module, int32, int32, int32) int32)(m, e, T, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if eT != 0 {
		p = eT
		goto ap
	}
	ie = m.Env.PyErr_Occurred(m)
	a = m.M
	if ie != 0 {
		goto aV
	}
	ig = m.G1
	ih = m.G16
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	m.Env.PyErr_SetString(m, ii, ig+36487)
	a = m.M
aV:
	p = 0
	goto ap
bx:
	in = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	bn = in
	goto by
bz:
	if Q == 0 {
		goto W
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < e0 {
		goto W
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = e1
	if e1 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
W:
	e2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = e2
	if R == e2 {
		goto X
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < e3 {
		goto X
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = e4
	if e4 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
X:
	e5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = e5
	if S == e5 {
		goto Y
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < e6 {
		goto Y
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = e7
	if e7 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
Y:
	e8 = *(*int32)(unsafe.Add(a, uint32(Y)+92))
	aI = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = aq
	e9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e9
	if aI == e9 {
		goto Z
	}
	fa = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < fa {
		goto Z
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = fb
	if fb != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
Z:
	if i == 0 {
		goto aa
	}
	fc = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fc {
		goto aa
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fd
	if fd != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aa:
	if j == 0 {
		goto ab
	}
	fe = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fe {
		goto ab
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ff
	if ff != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ab:
	fg = m.G5
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	if !(fh <= 1073741823) {
		aN = fg
		aO = v
		aP = n
		goto r
	}
	fi = m.G5
	*(*int32)(unsafe.Add(a, uint32(fi))) = fh + 1
	aN = fi
	aO = v
	aP = n
	goto r
}
func Fn9741(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dp, i9, b, ea, dq, dr, eb, ds, ec, dt, ed, ja, jb, ee, jc, b4 int32
	var ef, b5, jd, du, je, b6, eg, dv, dw, eh, dx, ei, jf, b7, ej, aF int32
	var jg, ek, el, jh, ji, jj, aG, c, e, em, jk, en, jl, eo, jm, jn int32
	var Q, f, ep, eq, er, jo, jp, es, jq, et, jr, js, D, R, eu, ev int32
	var ew, ex, jt, ey, ju, ez, jv, jw, eA, eB, eC, eD, jx, eE, jy, eF int32
	var jz, jA, S, eG, eH, eI, jB, dy, eJ, jC, jD, eK, eL, jE, dz, jF int32
	var aH, eM, eN, jG, jH, jI, eO, y, jJ, eP, jK, eQ, jL, jM, u, eR int32
	var eS, eT, jN, eU, jO, eV, jP, jQ, E, aI, eW, eX, eY, jR, jS, jT int32
	var jU, jV, jW, jX, aJ, eZ, e0, e1, e2, aK, e3, e4, jY, jZ, b8, dA int32
	var e5, e6, e7, e8, e9, an, aL, fa, j0, j1, h, fb, fc, fd, fe, ff int32
	var fg, fh, fi, j2, j3, fj, j4, dB, fk, fl, dC, j5, j6, j7, j8, fm int32
	var fn, fo, fp, fq, j9, ka, kb, dD, fr, fs, dE, aM, ft, fu, v, fv int32
	var fw, kc, fx, aN, fy, kd, ke, dF, fz, fA, fB, fC, fD, fE, fF, fG int32
	var fH, fI, fJ, fK, fL, fM, fN, kf, dG, fO, kg, kh, ki, d, kj, fP int32
	var kk, fQ, kl, km, T, fR, fS, fT, fU, r, fV, kn, ko, ao, dH, fW int32
	var fX, fY, kp, kq, kr, ks, kt, ku, kv, kw, fZ, f0, kx, ap, s, ky int32
	var f1, f2, kz, aO, dI, f3, dJ, f4, f5, f6, f7, aP, f8, dK, dL, dM int32
	var kA, kB, dN, f9, kC, kD, kE, kF, dO, ga, aQ, kG, kH, aR, gb, b9 int32
	var aS, gc, gd, ge, gf, gg, kI, dP, gh, kJ, kK, kL, kM, F, kN, gi int32
	var kO, gj, kP, kQ, g, gk, gl, gm, ca, G, kR, kS, H, gn, gp, gq int32
	var gr, gs, kT, gt, kU, gu, kV, kW, p, gv, gw, gx, kX, kY, I, kZ int32
	var gy, k0, gz, k1, k2, q, cb, gA, gB, k3, k4, J, gC, k5, gD, k6 int32
	var gE, k7, k8, z, dQ, gF, gG, k9, gH, la, gI, lb, lc, K, gJ, ld int32
	var le, aq, gK, aT, aU, gL, gM, gN, gO, gP, gQ, lf, lg, dR, dS, gR int32
	var gS, gT, gU, dT, gV, aV, gW, dU, gX, gY, gZ, g0, g1, g2, dV, U int32
	var lh, li, lj, cc, dW, g3, g4, g5, g6, cd, ar, g7, g8, lk, V, g9 int32
	var W, ha, hb, hc, hd, he, hf, hg, hh, hi, ll, hj, lm, hk, ln, lo int32
	var hl, hm, hn, ho, lp, hp, lq, hq, lr, ls, L, lt, lu, as, X, dX int32
	var hr, hs, ht, hu, hv, hw, hx, hy, hz, hA, hB, hC, lv, hD, lw, hE int32
	var lx, ly, hF, hG, A, N, lz, hH, lA, hI, lB, lC, w, hJ, hK, lD int32
	var lE, x, hL, dY, hM, hN, hO, lF, hP, lG, hQ, lH, lI, B, lJ, hR int32
	var lK, hS, lL, lM, O, hT, hU, hV, hW, hX, hY, dZ, hZ, h0, lN, h1 int32
	var lO, h2, lP, lQ, h3, h4, ce, h5, h6, h7, h8, h9, ia, ib, ic, id int32
	var ie, ig, ih, ii, aW, ij, ik, cf, cg, ch, ci, cj, ck, cl, il, d0 int32
	var d1, d2, d3, d4, d5, d6, d7, d8, cm, cn, co, cp, cq, cr, cs, ct int32
	var cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ int32
	var cK, cL, cM, im, in, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7 int32
	var a8, a9, io, Y, ba, ip, cN, cO, cP, iq, ir, is, it, iu, iv, bb int32
	var bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, iw, ix, bp int32
	var bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, cQ, cR, cS, cT, cU int32
	var cV, cW, cX, cY, cZ, c0, c1, iy, iz, bB, bC, bD, bE, bF, bG, bH int32
	var bI, bJ, bK, bL, d9, at, au, av, aw, ax, ay, az, aA, aB, aC, aD int32
	var aE, iA, iB, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, c2, c3 int32
	var c4, c5, c6, c7, c8, c9, da, db, dc, iC, iD, Z, aa, ab, ac, ad int32
	var ae, af, ag, ah, ai, iE, iF, iG, iH, iI, iJ, iK, iL, i, j, k int32
	var l, n, o, iM, dd, de, df, dg, dh, bX, bY, bZ, b0, b1, iN, iO int32
	var aj, ak, al, am, iP, iQ, P, t, C, iR, iS, di, iT, iU, dj, iV int32
	var iW, dk, iX, iY, iZ, dl, lR, lS, lT, dm, i0, i1, dn, i2, i3, do int32
	var i4, i5, i6, b2, b3 int32
	var lU, lV, lW, lX, i7, i8 int64
	var lY float64
	_, _, _, _, _, _, _ = jg, jj, jV, j8, kb, ki, lT
	dp = 0
	i9 = m.G0
	b = i9 - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 0
	ea = m.G1
	lU = *(*int64)(unsafe.Add(a, uint32(ea)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = lU
	lV = *(*int64)(unsafe.Add(a, uint32(ea)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = lV
	if l3 == dp {
		goto G
	}
	dq = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if dq < 0 {
		goto t
	}
	if dq == 0 {
		goto G
	}
	switch l2 {
	case 0:
		goto H
	case 1:
		goto I
	case 2:
		goto J
	case 3:
		goto aU
	default:
	}
aV:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	aF = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aF + 11950
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aF + 18628
	jg = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto aW
	}
	ek = aF + 4318
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ek
	if l2 < 2 {
		goto aY
	}
	el = 3
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = el
	jh = m.G13
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	jj = m.Env.PyErr_Format(m, ji, aF+88888, b)
	a = m.M
f:
	dn = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if dn == 0 {
		goto u
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < i2 {
		goto u
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(dn))) = i3
	if i3 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
u:
	do = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if do == 0 {
		goto v
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < i4 {
		goto v
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = i5
	if i5 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
v:
	i6 = m.G1
	Fn9467(m, i6+11925, 798, i6+2593)
	a = m.M
	b2 = b
	b3 = 0
g:
	m.G0 = b2 + 176
	return b3
t:
	dm = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if dm == 0 {
		goto f
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < i0 {
		goto f
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = i1
	if i1 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
	goto f
K:
	*(*int32)(unsafe.Add(a, uint32(b+112))) = iZ
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 2
	dl = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dl + 11950
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dl + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dl + 18628
	lR = m.G13
	lS = *(*int32)(unsafe.Add(a, uint32(lR)))
	lT = m.Env.PyErr_Format(m, lS, dl+88888, b+96)
	a = m.M
	goto t
b:
	c = *(*int32)(unsafe.Add(a, uint32(b)+152))
	e = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	em = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < em {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = em + 1
a0:
	jk = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[100])))
	jl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eo = *(*int32)(unsafe.Add(a, uint32(jl)+72))
	if eo == 0 {
		goto a1
	}
	jm = m.T0[eo].(func(*base.Module, int32, int32) int32)(m, c, en)
	a = m.M
	Q = jm
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = Q
	f = 0
	if Q != 0 {
		goto a3
	}
	ba = 799
h:
	ip = 0
	i = e
	j = b
	k = ip
	l = f
	n = ba
	o = ip
a:
	iM = m.G1
	Fn9467(m, iM+11925, n, iM+2593)
	a = m.M
	dd = i
	de = j
	df = k
	dg = l
	dh = o
L:
	if dh == 0 {
		aj = dd
		ak = de
		al = df
		am = dg
		goto w
	}
	bX = dd
	bY = de
	bZ = df
	b0 = dg
	b1 = dh
M:
	iN = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < iN {
		aj = bX
		ak = bY
		al = bZ
		am = b0
		goto w
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = iO
	if iO != 0 {
		aj = bX
		ak = bY
		al = bZ
		am = b0
		goto w
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
	aj = bX
	ak = bY
	al = bZ
	am = b0
w:
	if al == 0 {
		P = aj
		t = ak
		C = am
		goto c
	}
	iP = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < iP {
		P = aj
		t = ak
		C = am
		goto c
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = iQ
	if iQ != 0 {
		P = aj
		t = ak
		C = am
		goto c
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	P = aj
	t = ak
	C = am
c:
	iR = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < iR {
		goto N
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = iS
	if iS != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
N:
	di = *(*int32)(unsafe.Add(a, uint32(t)+152))
	if di == 0 {
		goto x
	}
	iT = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < iT {
		goto x
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = iU
	if iU != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
x:
	dj = *(*int32)(unsafe.Add(a, uint32(t)+156))
	if dj == 0 {
		goto y
	}
	iV = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < iV {
		goto y
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(dj))) = iW
	if iW != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
y:
	dk = *(*int32)(unsafe.Add(a, uint32(t)+160))
	if dk == 0 {
		b2 = t
		b3 = C
		goto g
	}
	iX = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < iX {
		b2 = t
		b3 = C
		goto g
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = iY
	if iY != 0 {
		b2 = t
		b3 = C
		goto g
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
	b2 = t
	b3 = C
	goto g
G:
	switch l2 + -2 {
	case 0:
		dv = dp
		goto O
	case 1:
		goto a4
	default:
		goto aV
	}
H:
	ja = m.G1
	jb = Fn9620(m, l3, l1+l2<<2, b+128, b+152, l2, dq, ja+11950)
	a = m.M
	if jb < 0 {
		goto t
	}
	ee = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if ee != 0 {
		b5 = ee
		goto a5
	}
	jc = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[101])))
	ef = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < ef {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = ef + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b4
	b5 = b4
a5:
	if 1 < uint32(l2) {
		aG = b5
		goto b
	}
	jd = *(*int32)(unsafe.Add(a, uint32(b+152+l2<<2)))
	if jd == 0 {
		iZ = l2
		goto K
	}
	du = l2 + 1
	if du == 2 {
		aG = b5
		goto b
	}
	je = *(*int32)(unsafe.Add(a, uint32(b+152+du<<2)))
	if je == 0 {
		iZ = du
		goto K
	}
	aG = b5
	goto b
I:
	dt = *(*int32)(unsafe.Add(a, uint32(l1)))
	ed = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < ed {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(dt))) = ed + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dt
	goto H
J:
	ds = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ec = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < ec {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(ds))) = ec + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ds
	goto I
aU:
	dr = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	eb = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < eb {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(dr))) = eb + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dr
	goto J
O:
	dw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eh = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < eh {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(dw))) = eh + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(l1)))
	ei = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < ei {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(dx))) = ei + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dx
	if dv != 0 {
		aG = dv
		goto b
	}
	jf = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[101])))
	ej = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < ej {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = ej + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b7
	aG = b7
	goto b
a4:
	b6 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	eg = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < eg {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = eg + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b6
	dv = b6
	goto O
aW:
	ek = aF + 5029
	goto aX
aY:
	el = 2
	goto aZ
a1:
	jn = m.Env.PyObject_GetAttr(m, c, en)
	a = m.M
	Q = jn
	goto a2
i:
	if ag == 0 {
		goto z
	}
	iE = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < iE {
		goto z
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = iF
	if iF != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
z:
	if ah == 0 {
		goto A
	}
	iG = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < iG {
		goto A
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = iH
	if iH != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
A:
	if ai == 0 {
		goto B
	}
	iI = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < iI {
		goto B
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = iJ
	if iJ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
B:
	if af == 0 {
		i = Z
		j = aa
		k = ab
		l = ac
		n = ad
		o = ae
		goto a
	}
	iK = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < iK {
		i = Z
		j = aa
		k = ab
		l = ac
		n = ad
		o = ae
		goto a
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = iL
	if iL != 0 {
		i = Z
		j = aa
		k = ab
		l = ac
		n = ad
		o = ae
		goto a
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	i = Z
	j = aa
	k = ab
	l = ac
	n = ad
	o = ae
	goto a
P:
	iC = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < iC {
		Z = c2
		aa = c3
		ab = c4
		ac = c5
		ad = c6
		ae = c7
		af = c8
		ag = c9
		ah = da
		ai = db
		goto i
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = iD
	if iD != 0 {
		Z = c2
		aa = c3
		ab = c4
		ac = c5
		ad = c6
		ae = c7
		af = c8
		ag = c9
		ah = da
		ai = db
		goto i
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
	Z = c2
	aa = c3
	ab = c4
	ac = c5
	ad = c6
	ae = c7
	af = c8
	ag = c9
	ah = da
	ai = db
	goto i
j:
	if bW == 0 {
		Z = bM
		aa = bN
		ab = bO
		ac = bP
		ad = bQ
		ae = bR
		af = bS
		ag = bT
		ah = bU
		ai = bV
		goto i
	}
	c2 = bM
	c3 = bN
	c4 = bO
	c5 = bP
	c6 = bQ
	c7 = bR
	c8 = bS
	c9 = bT
	da = bU
	db = bV
	dc = bW
	goto P
k:
	iA = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < iA {
		bM = at
		bN = au
		bO = av
		bP = ax
		bQ = ay
		bR = az
		bS = aA
		bT = aB
		bU = aC
		bV = aD
		bW = aE
		goto j
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = iB
	if iB != 0 {
		bM = at
		bN = au
		bO = av
		bP = ax
		bQ = ay
		bR = az
		bS = aA
		bT = aB
		bU = aC
		bV = aD
		bW = aE
		goto j
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	bM = at
	bN = au
	bO = av
	bP = ax
	bQ = ay
	bR = az
	bS = aA
	bT = aB
	bU = aC
	bV = aD
	bW = aE
	goto j
l:
	d9 = 0
	if bD == d9 {
		bM = bB
		bN = bC
		bO = d9
		bP = bE
		bQ = bF
		bR = bG
		bS = bH
		bT = bI
		bU = bJ
		bV = bK
		bW = bL
		goto j
	}
	at = bB
	au = bC
	av = d9
	aw = bD
	ax = bE
	ay = bF
	az = bG
	aA = bH
	aB = bI
	aC = bJ
	aD = bK
	aE = bL
	goto k
Q:
	iy = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < iy {
		bB = cQ
		bC = cR
		bD = cS
		bE = cT
		bF = cU
		bG = cV
		bH = cW
		bI = cY
		bJ = cZ
		bK = c0
		bL = c1
		goto l
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = iz
	if iz != 0 {
		bB = cQ
		bC = cR
		bD = cS
		bE = cT
		bF = cU
		bG = cV
		bH = cW
		bI = cY
		bJ = cZ
		bK = c0
		bL = c1
		goto l
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
	bB = cQ
	bC = cR
	bD = cS
	bE = cT
	bF = cU
	bG = cV
	bH = cW
	bI = cY
	bJ = cZ
	bK = c0
	bL = c1
	goto l
m:
	if bw == 0 {
		bB = bp
		bC = bq
		bD = br
		bE = bs
		bF = bt
		bG = bu
		bH = bv
		bI = bx
		bJ = by
		bK = bz
		bL = bA
		goto l
	}
	cQ = bp
	cR = bq
	cS = br
	cT = bs
	cU = bt
	cV = bu
	cW = bv
	cX = bw
	cY = bx
	cZ = by
	c0 = bz
	c1 = bA
	goto Q
C:
	iw = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < iw {
		bp = bd
		bq = be
		br = bf
		bs = bg
		bt = bh
		bu = bi
		bv = bj
		bw = bk
		bx = bl
		by = bm
		bz = bn
		bA = bo
		goto m
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = ix
	if ix != 0 {
		bp = bd
		bq = be
		br = bf
		bs = bg
		bt = bh
		bu = bi
		bv = bj
		bw = bk
		bx = bl
		by = bm
		bz = bn
		bA = bo
		goto m
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
	bp = bd
	bq = be
	br = bf
	bs = bg
	bt = bh
	bu = bi
	bv = bj
	bw = bk
	bx = bl
	by = bm
	bz = bn
	bA = bo
	goto m
R:
	bb = 0
	bc = ir
	bd = e
	be = b
	bf = bb
	bg = f
	bh = is
	bi = bb
	bj = it
	bk = bb
	bl = iu
	bm = iv
	bn = bb
	bo = bb
	goto C
n:
	iq = 0
	ir = cN
	is = cO
	it = cP
	iu = iq
	iv = iq
	goto R
a3:
	ep = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ep {
		goto S
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = eq
	if eq != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
S:
	er = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = er
	jo = m.G5
	if Q != jo {
		A = e
		N = er
		goto T
	}
	jp = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[102])))
	jq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	et = *(*int32)(unsafe.Add(a, uint32(jq)+72))
	if et == 0 {
		goto be
	}
	jr = m.T0[et].(func(*base.Module, int32, int32) int32)(m, c, es)
	a = m.M
	D = jr
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = D
	if D != 0 {
		goto bg
	}
	ba = 800
	goto h
U:
	ba = 803
	goto h
V:
	Y = 0
	bc = io
	bd = e
	be = b
	bf = Y
	bg = f
	bh = 804
	bi = d
	bj = Y
	bk = Y
	bl = Y
	bm = Y
	bn = Y
	bo = Y
	goto C
o:
	if aX == 0 {
		bp = aY
		bq = aZ
		br = a0
		bs = a1
		bt = a2
		bu = a3
		bv = a4
		bw = a5
		bx = a6
		by = a7
		bz = a8
		bA = a9
		goto m
	}
	bc = aX
	bd = aY
	be = aZ
	bf = a0
	bg = a1
	bh = a2
	bi = a3
	bj = a4
	bk = a5
	bl = a6
	bm = a7
	bn = a8
	bo = a9
	goto C
W:
	im = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < im {
		aX = cz
		aY = cA
		aZ = cB
		a0 = cD
		a1 = cE
		a2 = cF
		a3 = cG
		a4 = cH
		a5 = cI
		a6 = cJ
		a7 = cK
		a8 = cL
		a9 = cM
		goto o
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = in
	if in != 0 {
		aX = cz
		aY = cA
		aZ = cB
		a0 = cD
		a1 = cE
		a2 = cF
		a3 = cG
		a4 = cH
		a5 = cI
		a6 = cJ
		a7 = cK
		a8 = cL
		a9 = cM
		goto o
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
	aX = cz
	aY = cA
	aZ = cB
	a0 = cD
	a1 = cE
	a2 = cF
	a3 = cG
	a4 = cH
	a5 = cI
	a6 = cJ
	a7 = cK
	a8 = cL
	a9 = cM
	goto o
p:
	cz = cm
	cA = cn
	cB = co
	cC = cp
	cD = cq
	cE = cr
	cF = cs
	cG = ct
	cH = 0
	cI = cu
	cJ = cv
	cK = cw
	cL = cx
	cM = cy
	goto W
D:
	cm = d0
	cn = e
	co = b
	cp = d1
	cq = d2
	cr = f
	cs = d3
	ct = d4
	cu = d5
	cv = 0
	cw = d6
	cx = d7
	cy = d8
	goto p
q:
	il = 0
	d0 = cf
	d1 = cg
	d2 = ch
	d3 = ci
	d4 = cj
	d5 = ck
	d6 = il
	d7 = il
	d8 = cl
	goto D
X:
	ik = 0
	cf = ij
	cg = g
	ch = ik
	ci = 808
	cj = d
	ck = p
	cl = ik
	goto q
Y:
	aW = 0
	at = e
	au = b
	av = aW
	aw = ig
	ax = f
	ay = ih
	az = d
	aA = ii
	aB = aW
	aC = aW
	aD = aW
	aE = aW
	goto k
bh:
	i = dX
	j = b
	k = hG
	l = f
	n = 812
	o = d
	goto a
Z:
	d0 = h9
	d1 = ia
	d2 = ib
	d3 = ic
	d4 = d
	d5 = p
	d6 = id
	d7 = 0
	d8 = ie
	goto D
bi:
	h8 = 0
	h9 = cd
	ia = ar
	ib = h8
	ic = ca
	id = U
	ie = h8
	goto Z
bj:
	hZ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < hZ {
		goto aa
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = h0
	if h0 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aa:
	lN = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(lN)+uint32(_consts[103])))
	lO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h2 = *(*int32)(unsafe.Add(a, uint32(lO)+76))
	if h2 == 0 {
		goto bk
	}
	lP = m.T0[h2].(func(*base.Module, int32, int32, int32) int32)(m, c, h1, O)
	a = m.M
	h3 = lP
bl:
	h4 = 0
	if h4 <= h3 {
		goto bm
	}
	ce = 0
	at = A
	au = b
	av = x
	aw = O
	ax = f
	ay = 815
	az = N
	aA = h4
	aB = ce
	aC = ce
	aD = ce
	aE = ce
	goto k
ab:
	dZ = 0
	c2 = hT
	c3 = b
	c4 = hU
	c5 = f
	c6 = hV
	c7 = hW
	c8 = dZ
	c9 = dZ
	da = dZ
	db = hX
	dc = hY
	goto P
T:
	lz = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[100])))
	lA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hI = *(*int32)(unsafe.Add(a, uint32(lA)+72))
	if hI == 0 {
		goto bn
	}
	lB = m.T0[hI].(func(*base.Module, int32, int32) int32)(m, c, hH)
	a = m.M
	w = lB
bo:
	hJ = 814
	if w != 0 {
		goto bp
	}
	i = A
	j = b
	k = 0
	l = f
	n = hJ
	o = N
	goto a
be:
	js = m.Env.PyObject_GetAttr(m, c, es)
	a = m.M
	D = js
	goto bf
bg:
	R = Fn9667(m, D, e, 1)
	a = m.M
	if R != 0 {
		goto bq
	}
	eu = 0
	gn = eu
	gp = D
	gq = 800
	gr = eu
br:
	gs = 0
	hr = gn
	hs = gp
	ht = gs
	hu = gq
	hv = gr
	hw = gs
bs:
	cf = hr
	cg = hs
	ch = ht
	ci = hu
	cj = hv
	ck = hw
	cl = 0
	goto q
bt:
	hx = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < hx {
		goto ac
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = hy
	if hy != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ac:
	hz = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < hz {
		goto ad
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = hA
	if hA != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	hB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < hB {
		goto ae
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = hC
	if hC != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ae:
	lv = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(lv)+uint32(_consts[102])))
	lw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hE = *(*int32)(unsafe.Add(a, uint32(lw)+76))
	if hE == 0 {
		goto bu
	}
	lx = m.T0[hE].(func(*base.Module, int32, int32, int32) int32)(m, c, hD, 0)
	a = m.M
	hF = lx
bv:
	hG = 0
	if hF < hG {
		goto bh
	}
	A = dX
	N = d
	goto T
bw:
	kT = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[104])))
	kU = *(*int32)(unsafe.Add(a, uint32(H)+4))
	gu = *(*int32)(unsafe.Add(a, uint32(kU)+72))
	if gu == 0 {
		goto bx
	}
	kV = m.T0[gu].(func(*base.Module, int32, int32) int32)(m, H, gt)
	a = m.M
	p = kV
by:
	if p != 0 {
		goto bz
	}
	gv = 0
	cf = G
	cg = g
	ch = gv
	ci = ca
	cj = d
	ck = gv
	cl = H
	goto q
bq:
	ev = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ev {
		goto af
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ew
	if ew != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
af:
	ex = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ex
	jt = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[102])))
	ju = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ez = *(*int32)(unsafe.Add(a, uint32(ju)+76))
	if ez == ex {
		goto bA
	}
	jv = m.T0[ez].(func(*base.Module, int32, int32, int32) int32)(m, c, ey, R)
	a = m.M
	eA = jv
bB:
	eB = 0
	if eB <= eA {
		goto bC
	}
	cN = R
	cO = 800
	cP = eB
	goto n
bA:
	jw = m.Env.PyObject_SetAttr(m, c, ey, R)
	a = m.M
	eA = jw
	goto bB
bC:
	eC = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < eC {
		goto ag
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = eD
	if eD != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ag:
	jx = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[102])))
	jy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eF = *(*int32)(unsafe.Add(a, uint32(jy)+72))
	if eF == 0 {
		goto bD
	}
	jz = m.T0[eF].(func(*base.Module, int32, int32) int32)(m, c, eE)
	a = m.M
	S = jz
bE:
	if S != 0 {
		goto bF
	}
	ba = 801
	goto h
bD:
	jA = m.Env.PyObject_GetAttr(m, c, eE)
	a = m.M
	S = jA
	goto bE
bF:
	eG = m.Env.PyObject_Size(m, S)
	a = m.M
	if eG == -1 {
		cN = S
		cO = 801
		cP = 0
		goto n
	}
	eH = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eH {
		goto ah
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eI
	if eI != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ah:
	if 4 < eG {
		goto bG
	}
	jB = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[105])))
	eJ = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < eJ {
		P = e
		t = b
		C = dy
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(dy))) = eJ + 1
	jC = m.G1
	jD = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[105])))
	P = e
	t = b
	C = jD
	goto c
bG:
	eK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eK
	eL = m.G1
	jE = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[106])))
	dz = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[107])))
	jF = *(*int32)(unsafe.Add(a, uint32(dz)+12))
	aH = m.Env.X_PyDict_GetItem_KnownHash(m, jE, dz, jF)
	a = m.M
	if aH == eK {
		goto bH
	}
	eM = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eM {
		y = aH
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = eM + 1
	y = aH
ai:
	jJ = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[108])))
	jK = *(*int32)(unsafe.Add(a, uint32(y)+4))
	eQ = *(*int32)(unsafe.Add(a, uint32(jK)+72))
	if eQ == 0 {
		goto bI
	}
	jL = m.T0[eQ].(func(*base.Module, int32, int32) int32)(m, y, eP)
	a = m.M
	u = jL
bJ:
	if u != 0 {
		goto bK
	}
	eR = 0
	eZ = eR
	e0 = 803
	e1 = eR
	e2 = y
bL:
	aK = 0
	cQ = e
	cR = b
	cS = eZ
	cT = f
	cU = e0
	cV = e1
	cW = aK
	cX = e2
	cY = aK
	cZ = aK
	c0 = aK
	c1 = aK
	goto Q
bH:
	eN = m.Env.PyErr_Occurred(m)
	a = m.M
	if eN == 0 {
		goto bM
	}
	jG = m.G15
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	jI = m.Env.PyErr_GivenExceptionMatches(m, eN, jH)
	a = m.M
	if jI == 0 {
		goto U
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bM:
	eO = Fn9486(m, dz)
	a = m.M
	if eO == 0 {
		goto U
	}
	y = eO
	goto ai
bI:
	jM = m.Env.PyObject_GetAttr(m, y, eP)
	a = m.M
	u = jM
	goto bJ
d:
	kj = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[102])))
	kk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fQ = *(*int32)(unsafe.Add(a, uint32(kk)+72))
	if fQ == 0 {
		goto bN
	}
	kl = m.T0[fQ].(func(*base.Module, int32, int32) int32)(m, c, fP)
	a = m.M
	T = kl
bO:
	if T != 0 {
		goto bP
	}
	i = e
	j = b
	k = fh
	l = f
	n = 804
	o = d
	goto a
bQ:
	fL = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fL {
		goto aj
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fM
	if fM != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aj:
	fN = 803
	kf = Fn9628(m)
	a = m.M
	if kf != 0 {
		ba = fN
		goto h
	}
	dG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dG
	fO = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fO + 18628
	kg = m.G38
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	ki = m.Env.PyErr_Format(m, kh, fO+37992, b+80)
	a = m.M
	i = e
	j = b
	k = dG
	l = f
	n = fN
	o = dG
	goto a
ak:
	m.Env.X_Py_Dealloc(m, fJ)
	a = m.M
	d = fK
	goto d
bR:
	fH = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fH {
		d = aN
		goto d
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fI
	if fI != 0 {
		d = aN
		goto d
	}
	fJ = v
	fK = aN
	goto ak
al:
	fG = 0
	at = e
	au = b
	av = fG
	aw = fz
	ax = f
	ay = fA
	az = fG
	aA = fB
	aB = fC
	aC = fD
	aD = fE
	aE = fF
	goto k
bS:
	e3 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < e3 {
		goto am
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = e4
	if e4 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
am:
	jY = *(*int32)(unsafe.Add(a, uint32(u)+4))
	jZ = m.G28
	if jY == jZ {
		goto bT
	}
	e9 = b + 132
	an = 0
	aL = u
	fa = -2147483646
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aJ
	j0 = m.G1
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = j1
	h = Fn9476(m, aL, e9, fa)
	a = m.M
	if an == 0 {
		goto E
	}
	fb = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < fb {
		goto E
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = fc
	if fc != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	fd = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < fd {
		goto an
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = fe
	if fe != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
an:
	ff = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ff {
		goto ao
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = fg
	if fg != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
ao:
	fh = 0
	if h != 0 {
		goto bV
	}
	i = e
	j = b
	k = fh
	l = f
	n = 803
	o = 0
	goto a
bK:
	eS = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eS {
		goto ap
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eT
	if eT != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ap:
	jN = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[102])))
	jO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eV = *(*int32)(unsafe.Add(a, uint32(jO)+72))
	if eV == 0 {
		goto bW
	}
	jP = m.T0[eV].(func(*base.Module, int32, int32) int32)(m, c, eU)
	a = m.M
	E = jP
bX:
	if E != 0 {
		goto bY
	}
	aI = 0
	fz = u
	fA = 803
	fB = aI
	fC = aI
	fD = aI
	fE = aI
	fF = aI
	goto al
bW:
	jQ = m.Env.PyObject_GetAttr(m, c, eU)
	a = m.M
	E = jQ
	goto bX
bY:
	eW = *(*int32)(unsafe.Add(a, uint32(E)+4))
	eX = *(*int32)(unsafe.Add(a, uint32(eW)+56))
	if eX == 0 {
		goto bZ
	}
	eY = *(*int32)(unsafe.Add(a, uint32(eX)+4))
	if eY != 0 {
		goto b0
	}
bZ:
	jR = *(*int32)(unsafe.Add(a, uint32(eW)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = jR
	jS = m.G1
	jT = m.G13
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	jV = m.Env.PyErr_Format(m, jU, jS+52105, b+32)
	a = m.M
b1:
	eZ = u
	e0 = 803
	e1 = 0
	e2 = E
	goto bL
b0:
	jW = m.G1
	jX = *(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[110])))
	aJ = m.T0[eY].(func(*base.Module, int32, int32) int32)(m, E, jX)
	a = m.M
	if aJ != 0 {
		goto bS
	}
	goto b1
bT:
	b8 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = b8
	dA = *(*int32)(unsafe.Add(a, uint32(u)+8))
	e5 = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < e5 {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = e5 + 1
b2:
	e6 = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < e6 {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(dA))) = e6 + 1
b3:
	e7 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < e7 {
		goto aq
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = e8
	if e8 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aq:
	e9 = b + 128
	an = b8
	aL = dA
	fa = 3
	goto bU
bV:
	fi = *(*int32)(unsafe.Add(a, uint32(h)+4))
	j2 = m.G21
	if fi == j2 {
		goto b4
	}
	j3 = m.G20
	if fi != j3 {
		goto b5
	}
	fj = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if fj != 1 {
		dC = fj
		goto ar
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	dB = *(*int32)(unsafe.Add(a, uint32(j4)))
	fk = *(*int32)(unsafe.Add(a, uint32(dB)))
	if fk <= 1073741823 {
		fs = fk
		dE = dB
		goto as
	}
	aM = dB
at:
	ft = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ft {
		d = aM
		goto d
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fu
	if fu == 0 {
		fJ = h
		fK = aM
		goto ak
	}
	d = aM
	goto d
b6:
	fv = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fv {
		goto au
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fw
	if fw != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
au:
	kc = *(*int32)(unsafe.Add(a, uint32(v)+4))
	fx = *(*int32)(unsafe.Add(a, uint32(kc)+112))
	aN = m.T0[fx].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	if aN == 0 {
		goto bQ
	}
	fy = 0
	kd = m.T0[fx].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	ke = Fn9627(m, kd, 1)
	a = m.M
	if fy <= ke {
		goto bR
	}
	dF = 0
	fz = aN
	fA = 803
	fB = fy
	fC = dF
	fD = dF
	fE = dF
	fF = v
	goto al
av:
	cN = h
	cO = 803
	cP = 0
	goto n
b5:
	v = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if v != 0 {
		goto b6
	}
	goto av
as:
	*(*int32)(unsafe.Add(a, uint32(dE))) = fs + 1
	aM = dE
	goto at
b7:
	dD = *(*int32)(unsafe.Add(a, uint32(h)+16))
	fr = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741824 <= fr {
		aM = dD
		goto at
	}
	fs = fr
	dE = dD
	goto as
ar:
	if dC < 2 {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 1
	j5 = m.G1
	j6 = m.G38
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)))
	j8 = m.Env.PyErr_Format(m, j7, j5+88972, b+48)
	a = m.M
	goto av
b4:
	fl = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if fl == 1 {
		goto b7
	}
	dC = fl
	goto ar
b8:
	fm = 0
	fn = 803
	if !(fm <= dC) {
		fo = 0
		ir = h
		is = fn
		it = fo
		iu = fo
		iv = fm
		goto R
	}
	fp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fp
	fq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fq + 18628
	j9 = m.G38
	ka = *(*int32)(unsafe.Add(a, uint32(j9)))
	kb = m.Env.PyErr_Format(m, ka, fq+37992, b+64)
	a = m.M
	cN = h
	cO = fn
	cP = fp
	goto n
bN:
	km = m.Env.PyObject_GetAttr(m, c, fP)
	a = m.M
	T = km
	goto bO
bP:
	fR = m.Env.PyObject_Size(m, T)
	a = m.M
	if fR == -1 {
		io = T
		goto V
	}
	fS = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fS {
		goto aw
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fT
	if fT != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aw:
	fU = 0
	r = m.Env.PyLong_FromSsize_t(m, fR)
	a = m.M
	if r == 0 {
		i = e
		j = b
		k = fU
		l = f
		n = 804
		o = d
		goto a
	}
	fV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	kn = m.G26
	ko = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[111])))
	if fV != kn {
		goto b9
	}
	dH = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dH&1 == 0 {
		goto ca
	}
	fW = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fW {
		s = ao
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = fW + 1
	s = ao
ax:
	ky = m.G5
	if r == ky {
		goto ay
	}
	f1 = 1
	if r == s {
		aS = f1
		goto r
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	kz = m.G26
	if f2 != kz {
		goto cb
	}
	aO = *(*int32)(unsafe.Add(a, uint32(r)+8))
	dI = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if aO != dI {
		goto cc
	}
	aP = int32(uint32(aO) >> 3)
cd:
	if aP == 0 {
		aS = f1
		goto r
	}
	if aP == 1 {
		goto ce
	}
	f8 = aP<<2 + 8
	dK = s + f8
	dL = r + f8
	dM = aP
cf:
	kA = *(*int32)(unsafe.Add(a, uint32(dL)))
	kB = *(*int32)(unsafe.Add(a, uint32(dK)))
	dN = kA - kB
	if uint32(dM) < 2 {
		aR = dN
		goto az
	}
	f9 = -4
	if dN == 0 {
		dK = dK + f9
		dL = dL + f9
		dM = dM + -1
		goto cf
	}
	aR = dN
az:
	if aR != 0 {
		goto cg
	}
	aS = 1
r:
	gc = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gc {
		goto aA
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gd
	if gd != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aA:
	ge = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ge {
		goto aB
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = gf
	if gf != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aB:
	if aS == 0 {
		goto ch
	}
	gg = 0
	kI = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[105])))
	gh = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < gh {
		bX = e
		bY = b
		bZ = gg
		b0 = dP
		b1 = d
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(dP))) = gh + 1
	kJ = m.G1
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)+uint32(_consts[105])))
	bX = e
	bY = b
	bZ = gg
	b0 = kK
	b1 = d
	goto M
e:
	if ap == 0 {
		io = r
		goto V
	}
	s = ap
	goto ax
ci:
	fZ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if fX != 0 {
		goto cj
	}
	f0 = fZ
ck:
	kx = m.Env.PyLong_FromLong(m, f0+4)
	a = m.M
	ap = kx
	goto e
b9:
	ku = m.G27
	if fV != ku {
		goto cl
	}
	lY = *(*float64)(unsafe.Add(a, uint32(d)+8))
	kv = m.Env.PyFloat_FromDouble(m, base.F64_add(lY, float64(4)))
	a = m.M
	ap = kv
	goto e
ca:
	fX = dH & 2
	fY = int32(uint32(dH) >> 3)
	if fY == 1 {
		goto ci
	}
	if fY != 2 {
		goto cm
	}
	lW = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	lX = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	i7 = lW<<30 | lX
	if fX != 0 {
		goto cn
	}
	i8 = i7
co:
	kp = m.Env.PyLong_FromLongLong(m, i8+4)
	a = m.M
	ap = kp
	goto e
cm:
	kq = m.G26
	kr = *(*int32)(unsafe.Add(a, uint32(kq)+48))
	ks = *(*int32)(unsafe.Add(a, uint32(kr)))
	kt = m.T0[ks].(func(*base.Module, int32, int32) int32)(m, ao, d)
	a = m.M
	ap = kt
	goto e
cn:
	i8 = 0 - i7
	goto co
cl:
	kw = m.Env.PyNumber_Add(m, ao, d)
	a = m.M
	ap = kw
	goto e
cj:
	f0 = 0 - fZ
	goto ck
s:
	aS = base.B2i32(b9 < 1)
	goto r
ce:
	kG = *(*int32)(unsafe.Add(a, uint32(r)+12))
	kH = *(*int32)(unsafe.Add(a, uint32(s)+12))
	aR = kG - kH
	goto az
aC:
	ga = 0
	if ga <= dO {
		aS = dO
		goto r
	}
	aQ = 0
	aX = r
	aY = e
	aZ = b
	a0 = s
	a1 = f
	a2 = 804
	a3 = d
	a4 = aQ
	a5 = ga
	a6 = aQ
	a7 = aQ
	a8 = aQ
	a9 = aQ
	goto o
ay:
	kE = m.Env.PyObject_RichCompare(m, r, s, int32(1))
	a = m.M
	kF = Fn9640(m, kE)
	a = m.M
	dO = kF
	goto aC
cb:
	kC = m.G27
	if f2 != kC {
		goto ay
	}
	kD = Fn9742(m, r, s)
	a = m.M
	dO = kD
	goto aC
cc:
	f3 = 3
	dJ = aO & f3
	f4 = dI & f3
	if !(uint32(dJ) <= uint32(f4)) {
		b9 = -1
		goto s
	}
	if !(uint32(f4) <= uint32(dJ)) {
		b9 = 1
		goto s
	}
	f5 = 3
	f6 = int32(uint32(aO) >> (uint(f5) % 32))
	f7 = (f6 - int32(uint32(dI)>>(uint(f5)%32))) * (1 - dJ)
	if f7 != 0 {
		b9 = f7
		goto s
	}
	aP = f6
	goto cd
cg:
	if aO&2 != 0 {
		goto cp
	}
	gb = aR
cq:
	b9 = gb
	goto s
cp:
	gb = 0 - aR
	goto cq
ch:
	kL = m.G1
	kM = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[112])))
	F = Fn9465(m, kM)
	a = m.M
	if F == 0 {
		i = e
		j = b
		k = fU
		l = f
		n = 807
		o = d
		goto a
	}
	kN = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[113])))
	kO = *(*int32)(unsafe.Add(a, uint32(F)+4))
	gj = *(*int32)(unsafe.Add(a, uint32(kO)+72))
	if gj == 0 {
		goto cr
	}
	kP = m.T0[gj].(func(*base.Module, int32, int32) int32)(m, F, gi)
	a = m.M
	g = kP
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = g
	if g != 0 {
		goto ct
	}
	gk = 0
	hT = e
	hU = gk
	hV = 807
	hW = d
	hX = gk
	hY = F
	goto ab
cr:
	kQ = m.Env.PyObject_GetAttr(m, F, gi)
	a = m.M
	g = kQ
	goto cs
ct:
	gl = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < gl {
		goto aD
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = gm
	if gm != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aD:
	ca = 807
	G = 0
	kR = m.G1
	kS = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[112])))
	H = Fn9465(m, kS)
	a = m.M
	if H != 0 {
		goto bw
	}
	gn = G
	gp = g
	gq = ca
	gr = d
	goto br
bx:
	kW = m.Env.PyObject_GetAttr(m, H, gt)
	a = m.M
	p = kW
	goto by
bz:
	gw = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < gw {
		goto aE
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = gx
	if gx != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aE:
	kX = m.G1
	kY = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[112])))
	I = Fn9465(m, kY)
	a = m.M
	if I == 0 {
		ij = G
		goto X
	}
	kZ = m.G1
	gy = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[114])))
	k0 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	gz = *(*int32)(unsafe.Add(a, uint32(k0)+72))
	if gz == 0 {
		goto cu
	}
	k1 = m.T0[gz].(func(*base.Module, int32, int32) int32)(m, I, gy)
	a = m.M
	q = k1
cv:
	if q != 0 {
		goto cw
	}
	cb = 0
	cm = G
	cn = e
	co = b
	cp = g
	cq = cb
	cr = f
	cs = 808
	ct = d
	cu = p
	cv = I
	cw = cb
	cx = cb
	cy = cb
	goto p
cu:
	k2 = m.Env.PyObject_GetAttr(m, I, gy)
	a = m.M
	q = k2
	goto cv
cw:
	gA = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < gA {
		goto aF
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = gB
	if gB != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aF:
	k3 = m.G1
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[112])))
	J = Fn9465(m, k4)
	a = m.M
	if J == 0 {
		gC = 0
		h9 = G
		ia = g
		ib = gC
		ic = 808
		id = q
		ie = gC
		goto Z
	}
	k5 = m.G1
	gD = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[115])))
	k6 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	gE = *(*int32)(unsafe.Add(a, uint32(k6)+72))
	if gE == 0 {
		goto cx
	}
	k7 = m.T0[gE].(func(*base.Module, int32, int32) int32)(m, J, gD)
	a = m.M
	z = k7
cy:
	if z != 0 {
		goto cz
	}
	dQ = 0
	cm = G
	cn = e
	co = b
	cp = g
	cq = dQ
	cr = f
	cs = 808
	ct = d
	cu = p
	cv = J
	cw = q
	cx = dQ
	cy = dQ
	goto p
cx:
	k8 = m.Env.PyObject_GetAttr(m, J, gD)
	a = m.M
	z = k8
	goto cy
cz:
	gF = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < gF {
		goto aG
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = gG
	if gG != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aG:
	k9 = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[102])))
	la = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gI = *(*int32)(unsafe.Add(a, uint32(la)+72))
	if gI == 0 {
		goto cA
	}
	lb = m.T0[gI].(func(*base.Module, int32, int32) int32)(m, c, gH)
	a = m.M
	K = lb
cB:
	if K != 0 {
		goto cC
	}
	gJ = 0
	d0 = G
	d1 = g
	d2 = gJ
	d3 = 809
	d4 = d
	d5 = p
	d6 = q
	d7 = z
	d8 = gJ
	goto D
cA:
	lc = m.Env.PyObject_GetAttr(m, c, gH)
	a = m.M
	K = lc
	goto cB
cC:
	ld = m.G1
	le = *(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[111])))
	aq = Fn9630(m, le, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aq
	if aq == 0 {
		gK = 0
		cm = G
		cn = e
		co = b
		cp = g
		cq = gK
		cr = f
		cs = 809
		ct = d
		cu = p
		cv = K
		cw = q
		cx = z
		cy = gK
		goto p
	}
	aT = 0
	aU = Fn9629(m, K, 4, aT, aT, b+168, aT, 1, aT)
	a = m.M
	if aU == 0 {
		gL = 0
		cz = aT
		cA = e
		cB = b
		cC = g
		cD = gL
		cE = f
		cF = 809
		cG = d
		cH = aq
		cI = p
		cJ = K
		cK = q
		cL = z
		cM = gL
		goto W
	}
	gM = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < gM {
		goto aH
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = gN
	if gN != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aH:
	gO = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < gO {
		goto aI
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = gP
	if gP != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aI:
	gQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = gQ
	lf = *(*int32)(unsafe.Add(a, uint32(q)+4))
	lg = m.G28
	if lf == lg {
		goto cD
	}
	dT = gQ
	gV = -2147483646
	aV = q
	gW = b + 132
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dT
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = z
	dU = Fn9476(m, aV, gW, gV)
	a = m.M
	Fn9445(m, dT)
	a = m.M
	gX = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < gX {
		goto aJ
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = gY
	if gY != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aJ:
	gZ = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < gZ {
		goto aK
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = g0
	if g0 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
aK:
	g1 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < g1 {
		goto aL
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = g2
	if g2 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
aL:
	dV = 0
	if dU == dV {
		ij = dV
		goto X
	}
	U = m.Env.PyList_New(m, int32(1))
	a = m.M
	if U != 0 {
		goto cF
	}
	cf = dV
	cg = g
	ch = 0
	ci = ca
	cj = d
	ck = p
	cl = dU
	goto q
cD:
	dR = *(*int32)(unsafe.Add(a, uint32(q)+8))
	dS = *(*int32)(unsafe.Add(a, uint32(q)+12))
	gR = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < gR {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(dS))) = gR + 1
cG:
	gS = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < gS {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(dR))) = gS + 1
cH:
	gT = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gT {
		goto aM
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = gU
	if gU != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aM:
	dT = dS
	gV = 3
	aV = dR
	gW = b + 128
	goto cE
cF:
	lh = *(*int32)(unsafe.Add(a, uint32(U)+12))
	*(*int32)(unsafe.Add(a, uint32(lh))) = dU
	li = *(*int32)(unsafe.Add(a, uint32(g)+4))
	lj = m.G28
	if li == lj {
		goto cI
	}
	cd = 0
	ar = g
	g7 = b + 132
	g8 = -2147483647
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cd
	lk = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(lk)+uint32(_consts[116])))
	if V == 0 {
		goto bi
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < g9 {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = g9 + 1
cK:
	W = m.Env.PyObject_Vectorcall(m, ar, g7, g8, V)
	a = m.M
	Fn9445(m, cd)
	a = m.M
	ha = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ha {
		goto aN
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = hb
	if hb != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aN:
	hc = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < hc {
		goto aO
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = hd
	if hd != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aO:
	he = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < he {
		goto aP
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = hf
	if hf != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aP:
	hg = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < hg {
		goto aQ
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = hh
	if hh != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aQ:
	hi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = hi
	if W != 0 {
		goto cL
	}
	i = e
	j = b
	k = hi
	l = f
	n = 807
	o = d
	goto a
cI:
	cc = *(*int32)(unsafe.Add(a, uint32(g)+8))
	dW = *(*int32)(unsafe.Add(a, uint32(g)+12))
	g3 = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < g3 {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(dW))) = g3 + 1
cM:
	g4 = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < g4 {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = g4 + 1
cN:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cc
	g5 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < g5 {
		goto aR
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = g6
	if g6 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aR:
	cd = dW
	ar = cc
	g7 = b + 128
	g8 = 2
	goto cJ
cL:
	ll = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(ll)+uint32(_consts[100])))
	lm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hk = *(*int32)(unsafe.Add(a, uint32(lm)+76))
	if hk == 0 {
		goto cO
	}
	ln = m.T0[hk].(func(*base.Module, int32, int32, int32) int32)(m, c, hj, W)
	a = m.M
	hl = ln
cP:
	hm = 0
	if hm <= hl {
		goto cQ
	}
	ig = W
	ih = 807
	ii = hm
	goto Y
cO:
	lo = m.Env.PyObject_SetAttr(m, c, hj, W)
	a = m.M
	hl = lo
	goto cP
cQ:
	hn = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < hn {
		goto aS
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ho
	if ho != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aS:
	lp = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[102])))
	lq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hq = *(*int32)(unsafe.Add(a, uint32(lq)+72))
	if hq == 0 {
		goto cR
	}
	lr = m.T0[hq].(func(*base.Module, int32, int32) int32)(m, c, hp)
	a = m.M
	L = lr
cS:
	if L != 0 {
		goto cT
	}
	i = e
	j = b
	k = 0
	l = f
	n = 811
	o = d
	goto a
cR:
	ls = m.Env.PyObject_GetAttr(m, c, hp)
	a = m.M
	L = ls
	goto cS
cT:
	lt = m.G1
	lu = *(*int32)(unsafe.Add(a, uint32(lt)+uint32(_consts[111])))
	as = Fn9630(m, lu, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = as
	if as == 0 {
		ig = L
		ih = 811
		ii = 0
		goto Y
	}
	X = 0
	dX = Fn9629(m, L, X, X, b+172, X, X, X, X)
	a = m.M
	if dX != 0 {
		goto bt
	}
	hr = X
	hs = as
	ht = L
	hu = 811
	hv = d
	hw = 0
	goto bs
bu:
	ly = m.Env.PyObject_SetAttr(m, c, hD, int32(0))
	a = m.M
	hF = ly
	goto bv
bn:
	lC = m.Env.PyObject_GetAttr(m, c, hH)
	a = m.M
	w = lC
	goto bo
bp:
	hK = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < hK {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = hK + 1
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = A
	lD = m.G1
	lE = *(*int32)(unsafe.Add(a, uint32(lD)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = w
	x = m.Env.PyObject_VectorcallMethod(m, lE, b+128, int32(-2147483645), int32(0))
	a = m.M
	hL = *(*int32)(unsafe.Add(a, uint32(w)))
	if hL < 1073741824 {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
F:
	if x != 0 {
		goto cW
	}
	i = A
	j = b
	k = 0
	l = f
	n = hJ
	o = N
	goto a
cV:
	dY = hL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dY
	if dY == 0 {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	hN = dY
cY:
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = hO
	if hO != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto F
cX:
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	hM = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < hM {
		goto F
	}
	hN = hM
	goto cY
cW:
	lF = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[100])))
	lG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hQ = *(*int32)(unsafe.Add(a, uint32(lG)+72))
	if hQ == 0 {
		goto cZ
	}
	lH = m.T0[hQ].(func(*base.Module, int32, int32) int32)(m, c, hP)
	a = m.M
	B = lH
c0:
	if B != 0 {
		goto c1
	}
	i = A
	j = b
	k = x
	l = f
	n = 815
	o = N
	goto a
cZ:
	lI = m.Env.PyObject_GetAttr(m, c, hP)
	a = m.M
	B = lI
	goto c0
c1:
	lJ = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[103])))
	lK = *(*int32)(unsafe.Add(a, uint32(B)+4))
	hS = *(*int32)(unsafe.Add(a, uint32(lK)+72))
	if hS == 0 {
		goto c2
	}
	lL = m.T0[hS].(func(*base.Module, int32, int32) int32)(m, B, hR)
	a = m.M
	O = lL
c3:
	if O != 0 {
		goto bj
	}
	hT = A
	hU = x
	hV = 815
	hW = N
	hX = 0
	hY = B
	goto ab
c2:
	lM = m.Env.PyObject_GetAttr(m, B, hR)
	a = m.M
	O = lM
	goto c3
bk:
	lQ = m.Env.PyObject_SetAttr(m, c, h1, O)
	a = m.M
	h3 = lQ
	goto bl
bm:
	h5 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < h5 {
		goto aT
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = h6
	if h6 != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aT:
	h7 = *(*int32)(unsafe.Add(a, uint32(x)))
	if !(h7 <= 1073741823) {
		dd = A
		de = b
		df = x
		dg = x
		dh = N
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = h7 + 1
	dd = A
	de = b
	df = x
	dg = x
	dh = N
	goto L
}
