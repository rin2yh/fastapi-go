//go:build !arm64 && !amd64

package p89

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p88"
	"unsafe"
)

func Fn553(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bx, dZ, b, d0, aR, aS, by, aT, d1, d2, x, aq, d3, d4, d5, ar int32
	var bz, S, bA, as, bB, d6, bC, bD, V, d7, at, d8, d9, ea, bE, bF int32
	var aU, eb, bG, bH, bI, bJ, bK, bL, e, bM, ec, au, ed, bN, ee, bO int32
	var ef, eg, o, bP, av, bQ, eh, bR, bS, y, ei, ej, bT, bU, bV, bW int32
	var r, bX, bY, ek, W, el, em, en, eo, ep, c, bZ, b0, b1, b2, f int32
	var X, b3, b4, b5, b6, eq, b7, aV, er, b8, es, et, z, b9, eu, ev int32
	var ew, ca, cb, ex, cc, aW, ey, cd, ez, eA, A, ce, eB, eC, eD, cf int32
	var cg, k, ch, eE, eF, ci, cj, ck, cl, aw, eG, cm, cn, co, g, aX int32
	var ax, h, cp, i, p, j, eH, eI, cq, eJ, aY, cr, aZ, cs, ct, a0 int32
	var a1, cu, cv, eK, eL, eM, cw, cx, cy, cz, cA, cB, cC, cD, eN, eO int32
	var eP, cE, cF, d, Y, cG, eQ, eR, cH, cI, ay, cJ, eS, cK, a2, cL int32
	var cM, Z, eT, eU, eV, eW, a3, cN, cO, eX, eY, eZ, az, cP, a4, cQ int32
	var a5, cR, cS, aa, ab, cT, cU, n, cV, cW, e0, a6, s, ac, cX, e1 int32
	var e2, cY, cZ, c0, c1, c2, l, q, c3, c4, c5, c6, c7, e3, a7, e4 int32
	var ad, c8, c9, da, e5, e6, e7, a8, e8, a9, ae, db, e9, aA, dc, dd int32
	var de, df, fa, dg, dh, fb, fc, fd, B, C, di, ba, bb, bc, bd, aB int32
	var aC, aD, aE, aF, aG, dj, dk, D, E, F, G, H, dl, dm, dn, do int32
	var dp, dq, dr, ds, dt, du, dv, dw, dx, dy, be, bf, bg, bh, bi, bj int32
	var bk, bl, bm, bn, bo, dz, dA, dB, dC, dD, bp, bq, br, bs, bt, bu int32
	var bv, af, ag, ah, ai, T, aj, ak, al, am, dE, dF, bw, an, aH, aI int32
	var aJ, aK, aL, aM, aN, aO, dG, dH, I, J, K, L, N, O, P, dI int32
	var dJ, dK, dL, dM, dN, dO, dP, dQ, dR, t, u, v, dS, w, U, Q int32
	var R, dT, dU, dV, dW, aP, dX, dY, ao, ap int32
	var fe, aQ int64
	_, _, _, _, _, _, _ = d5, d7, ea, ei, eW, eZ, fd
	bx = 0
	dZ = m.G0
	b = dZ - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bx
	d0 = m.G1
	fe = *(*int64)(unsafe.Add(a, uint32(d0)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fe
	if l3 == bx {
		goto B
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aR < 0 {
		goto c
	}
	if aR == 0 {
		goto B
	}
	switch l2 {
	case 0:
		goto C
	case 1:
		goto ae
	default:
	}
af:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	at = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = at + 92834
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = at + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = at + 102944
	d8 = m.G15
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = m.Env.PyErr_Format(m, d9, at+102398, b+48)
	a = m.M
c:
	bL = m.G1
	Fn359(m, bL+92702, 430, bL+2146)
	a = m.M
	ao = b
	ap = 0
d:
	m.G0 = ao + 128
	return ap
e:
	if Q == 0 {
		goto k
	}
	dT = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dT {
		goto k
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dU
	if dU != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
k:
	dV = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dV {
		goto D
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dW
	if dW != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
D:
	aP = *(*int32)(unsafe.Add(a, uint32(w)+124))
	if aP == 0 {
		ao = w
		ap = R
		goto d
	}
	dX = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < dX {
		ao = w
		ap = R
		goto d
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = dY
	if dY != 0 {
		ao = w
		ap = R
		goto d
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	ao = w
	ap = R
	goto d
a:
	dS = m.G1
	Fn359(m, dS+92702, v, dS+2146)
	a = m.M
	w = b
	U = t
	Q = u
	R = 0
	goto e
E:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = S
	bM = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bM {
		au = S
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bM + 1
	ec = *(*int32)(unsafe.Add(a, uint32(e)+8))
	au = ec
ag:
	ed = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[1])))
	ee = *(*int32)(unsafe.Add(a, uint32(au)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(ee)+72))
	if bO == 0 {
		goto ah
	}
	ef = m.T0[bO].(func(*base.Module, int32, int32) int32)(m, au, bN)
	a = m.M
	o = ef
ai:
	if o != 0 {
		goto aj
	}
	t = e
	u = 0
	v = 431
	goto a
F:
	aU = 0
	eb = *(*int32)(unsafe.Add(a, uint32(as)+152))
	bG = m.T0[eb].(func(*base.Module, int32, int32) int32)(m, as, aU)
	a = m.M
	if bG != 0 {
		e = bG
		goto E
	}
	bH = 430
	bI = m.G5
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < bJ {
		t = bI
		u = aU
		v = bH
		goto a
	}
	bK = m.G5
	*(*int32)(unsafe.Add(a, uint32(bK))) = bJ + 1
	t = bK
	u = aU
	v = bH
	goto a
ak:
	if x == 0 {
		goto c
	}
	bE = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bE {
		goto c
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bF
	if bF != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto c
l:
	bA = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[2])))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[3])))
	if bB < 1 {
		goto F
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(as)+16))
	if d6 != 12 {
		goto F
	}
	bC = m.G1
	bD = bB + -1
	*(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[3]))) = bD
	V = *(*int32)(unsafe.Add(a, uint32(bC+860884+bD<<2)+2880))
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(V))) = 0
	d7 = m.Env.PyObject_Init(m, V, as)
	a = m.M
	m.Env.PyObject_GC_Track(m, V)
	a = m.M
	e = V
	goto E
B:
	if l2 != 1 {
		goto af
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	bz = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bz {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bz + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ar
	S = ar
	goto l
C:
	aT = 0
	d1 = m.G1
	d2 = Fn490(m, l3, l1+l2<<2, b+112, aT, b+124, l2, aR, d1+92834, aT)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if d2 < aT {
		goto ak
	}
	if l2 != 0 {
		S = x
		goto l
	}
	if x != 0 {
		S = x
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	aq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aq + 92834
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aq + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aq + 102944
	d3 = m.G15
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = m.Env.PyErr_Format(m, d4, aq+102398, b+80)
	a = m.M
	goto c
ae:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)))
	by = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < by {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = by + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aS
	goto C
ah:
	eg = m.Env.PyObject_GetAttr(m, au, bN)
	a = m.M
	o = eg
	goto ai
aj:
	bP = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[4])))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[5])))
	if bQ < 1 {
		goto G
	}
	eh = *(*int32)(unsafe.Add(a, uint32(av)+16))
	if eh != 32 {
		goto G
	}
	bR = m.G1
	bS = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[5]))) = bS
	y = *(*int32)(unsafe.Add(a, uint32(bR+860884+bS<<2)+2916))
	aQ = 0
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = aQ
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = aQ
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = aQ
	*(*int64)(unsafe.Add(a, uint32(y))) = aQ
	ei = m.Env.PyObject_Init(m, y, av)
	a = m.M
	m.Env.PyObject_GC_Track(m, y)
	a = m.M
	r = y
an:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = e
	bX = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bX {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bX + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = o
	bY = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bY {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = bY + 1
ap:
	ek = m.G2
	W = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[6])))
	em = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[7])))
	en = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[8])))
	eo = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[9])))
	ep = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[10])))
	c = Fn526(m, el, ek+72, em, r, en, eo, ep)
	a = m.M
	if c == 0 {
		X = r
		goto m
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bZ {
		goto H
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b0
	if b0 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
H:
	b1 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b1 {
		goto I
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b2
	if b2 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
I:
	f = m.Env.PyDict_New(m)
	a = m.M
	if f != 0 {
		goto aq
	}
	t = e
	u = c
	v = 433
	goto a
f:
	if I == 0 {
		goto n
	}
	dI = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dI {
		goto n
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dJ
	if dJ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
n:
	if P == 0 {
		goto o
	}
	dK = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dK {
		goto o
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dL
	if dL != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
o:
	if N == 0 {
		goto p
	}
	dM = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dM {
		goto p
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dN
	if dN != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
p:
	if O == 0 {
		goto q
	}
	dO = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dO {
		goto q
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dP
	if dP != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
q:
	if J == 0 {
		t = e
		u = K
		v = L
		goto a
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dQ {
		t = e
		u = K
		v = L
		goto a
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dR
	if dR != 0 {
		t = e
		u = K
		v = L
		goto a
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	t = e
	u = K
	v = L
	goto a
J:
	dG = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < dG {
		I = aH
		J = aI
		K = aJ
		L = aK
		N = aM
		O = aN
		P = aO
		goto f
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = dH
	if dH != 0 {
		I = aH
		J = aI
		K = aJ
		L = aK
		N = aM
		O = aN
		P = aO
		goto f
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	I = aH
	J = aI
	K = aJ
	L = aK
	N = aM
	O = aN
	P = aO
	goto f
r:
	an = 0
	aH = an
	aI = an
	aJ = c
	aK = bw
	aL = f
	aM = an
	aN = an
	aO = an
	goto J
g:
	dE = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dE {
		goto K
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dF
	if dF != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
K:
	if aj == 0 {
		I = af
		J = ag
		K = ah
		L = ai
		N = ak
		O = al
		P = am
		goto f
	}
	aH = af
	aI = ag
	aJ = ah
	aK = ai
	aL = aj
	aM = ak
	aN = al
	aO = am
	goto J
s:
	bv = 0
	af = bp
	ag = bq
	ah = br
	ai = bs
	T = bt
	aj = bu
	ak = bv
	al = bv
	am = bv
	goto g
L:
	bp = dz
	bq = 0
	br = dA
	bs = dB
	bt = dC
	bu = dD
	goto s
t:
	dz = bn
	dA = c
	dB = 433
	dC = bo
	dD = f
	goto L
u:
	af = bl
	ag = bm
	ah = bh
	ai = bi
	T = bk
	aj = bj
	ak = bg
	al = be
	am = bf
	goto g
M:
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
	be = dq
	bf = dr
	bg = ds
	bh = dt
	bi = du
	bj = dv
	bk = dw
	bl = dx
	bm = dy
	goto u
v:
	cp = 0
	i = cp
	p = aX
	j = cp
h:
	if ax != 0 {
		goto ar
	}
	eH = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eI = m.G12
	cq = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if eH != eI {
		goto as
	}
	if cq <= p {
		goto i
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(eJ+p<<2)))
	cr = *(*int32)(unsafe.Add(a, uint32(aY)))
	if cr < 1073741824 {
		ct = cr
		a0 = aY
		goto N
	}
	a1 = aY
O:
	d = a1
	Y = p + 1
at:
	cG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eQ = m.G29
	if cG == eQ {
		goto au
	}
	eR = m.G12
	if cG != eR {
		goto av
	}
	cH = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cH != 2 {
		Z = cH
		goto P
	}
	cI = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(cI)))
	cJ = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < cJ {
		cK = cI
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = cJ + 1
	eS = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cK = eS
aw:
	a2 = *(*int32)(unsafe.Add(a, uint32(cK)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(a2)))
	if cL <= 1073741823 {
		a5 = a2
		cR = ay
		cS = cL
		goto Q
	}
	aa = a2
	ab = ay
R:
	cT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cT {
		l = aa
		q = ab
		goto j
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cU
	if cU == 0 {
		c0 = aa
		c1 = d
		c2 = ab
		goto S
	}
	l = aa
	q = ab
j:
	if j == 0 {
		goto w
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < c3 {
		goto w
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = c4
	if c4 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
w:
	if i == 0 {
		goto x
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < c5 {
		goto x
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = c6
	if c6 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	c7 = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[11])))
	a7 = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[12])))
	e4 = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	ad = m.Env.X_PyDict_GetItem_KnownHash(m, e3, a7, e4)
	a = m.M
	if ad == 0 {
		goto ax
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if c8 < 1073741824 {
		goto ay
	}
	if l == ad {
		i = l
		p = Y
		j = q
		goto h
	}
T:
	e9 = m.Env.PyDict_SetItem(m, k, q, l)
	a = m.M
	if e9 == 0 {
		i = l
		p = Y
		j = q
		goto h
	}
U:
	aA = 0
	aB = l
	aC = aA
	aD = aA
	aE = q
	aF = aA
	aG = aA
az:
	dj = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dj {
		D = aB
		E = aC
		F = aD
		G = aF
		H = aG
		goto y
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dk
	if dk != 0 {
		D = aB
		E = aC
		F = aD
		G = aF
		H = aG
		goto y
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	D = aB
	E = aC
	F = aD
	G = aF
	H = aG
y:
	dl = 435
	if D == 0 {
		be = E
		bf = F
		bg = G
		bh = c
		bi = dl
		bj = f
		bk = k
		bl = h
		bm = H
		goto u
	}
	dm = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dm {
		be = E
		bf = F
		bg = G
		bh = c
		bi = dl
		bj = f
		bk = k
		bl = h
		bm = H
		goto u
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dn
	do = 435
	if dn != 0 {
		af = h
		ag = H
		ah = c
		ai = do
		T = k
		aj = f
		ak = G
		al = E
		am = F
		goto g
	}
	dp = D
	dq = E
	dr = F
	ds = G
	dt = c
	du = do
	dv = f
	dw = k
	dx = h
	dy = H
	goto M
aA:
	cn = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cn
	co = 431
	g = 0
	if cn != 0 {
		af = g
		ag = g
		ah = g
		ai = co
		T = o
		aj = g
		ak = g
		al = g
		am = g
		goto g
	}
	dp = X
	dq = g
	dr = g
	ds = g
	dt = g
	du = co
	dv = g
	dw = o
	dx = g
	dy = g
	goto M
aq:
	eq = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[13])))
	aV = *(*int32)(unsafe.Add(a, uint32(e)+8))
	er = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(er)+72))
	if b8 == 0 {
		goto aB
	}
	es = m.T0[b8].(func(*base.Module, int32, int32) int32)(m, aV, b7)
	a = m.M
	z = es
aC:
	if z != 0 {
		goto aD
	}
	bw = 433
	goto r
m:
	b3 = 431
	b4 = m.G1
	Fn359(m, b4+26235, b3, b4+2146)
	a = m.M
	b5 = *(*int32)(unsafe.Add(a, uint32(X)))
	if b5 <= 1073741823 {
		goto aA
	}
	b6 = 0
	dz = b6
	dA = 0
	dB = b3
	dC = o
	dD = b6
	goto L
G:
	ej = *(*int32)(unsafe.Add(a, uint32(av)+152))
	bT = m.T0[ej].(func(*base.Module, int32, int32) int32)(m, av, 0)
	a = m.M
	if bT != 0 {
		r = bT
		goto an
	}
	bU = m.G5
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < bV {
		X = bU
		goto m
	}
	bW = m.G5
	*(*int32)(unsafe.Add(a, uint32(bW))) = bV + 1
	X = bW
	goto m
aB:
	et = m.Env.PyObject_GetAttr(m, aV, b7)
	a = m.M
	z = et
	goto aC
aD:
	b9 = 0
	eu = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[13])))
	ew = m.Env.PyDict_SetItem(m, f, ev, z)
	a = m.M
	if ew < b9 {
		bn = b9
		bo = z
		goto t
	}
	ca = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ca {
		goto V
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cb
	if cb != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
V:
	ex = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[14])))
	aW = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ey = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(ey)+72))
	if cd == 0 {
		goto aE
	}
	ez = m.T0[cd].(func(*base.Module, int32, int32) int32)(m, aW, cc)
	a = m.M
	A = ez
aF:
	if A != 0 {
		goto aG
	}
	bw = 434
	goto r
aE:
	eA = m.Env.PyObject_GetAttr(m, aW, cc)
	a = m.M
	A = eA
	goto aF
aG:
	ce = 0
	eB = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[14])))
	eD = m.Env.PyDict_SetItem(m, f, eC, A)
	a = m.M
	if eD < ce {
		bn = ce
		bo = A
		goto t
	}
	cf = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cf {
		goto W
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cg
	if cg != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
W:
	k = m.Env.PyDict_New(m)
	a = m.M
	if k == 0 {
		bw = 435
		goto r
	}
	ch = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eE = m.G12
	if ch == eE {
		goto aH
	}
	eF = m.G29
	if ch != eF {
		goto aI
	}
aH:
	ci = 0
	cj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cj {
		aX = ci
		ax = ci
		h = c
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cj + 1
	ck = 0
	aX = ck
	ax = ck
	h = c
	goto v
aI:
	cl = 0
	aw = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if aw == 0 {
		bp = 0
		bq = cl
		br = c
		bs = 435
		bt = k
		bu = f
		goto s
	}
	eG = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(eG)+112))
	if cm != 0 {
		aX = -1
		ax = cm
		h = aw
		goto v
	}
	bp = aw
	bq = cl
	br = c
	bs = 435
	bt = k
	bu = f
	goto s
X:
	if j == 0 {
		D = i
		E = ba
		F = bb
		G = bc
		H = bd
		goto y
	}
	aB = i
	aC = ba
	aD = bb
	aE = j
	aF = bc
	aG = bd
	goto az
b:
	di = 0
	ba = di
	bb = B
	bc = C
	bd = di
	goto X
Y:
	dd = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dd {
		goto Z
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = de
	if de != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
Z:
	df = 0
	fa = Fn513(m)
	a = m.M
	if fa != 0 {
		B = df
		C = s
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dc
	dg = m.G1
	if s != 0 {
		goto aJ
	}
	dh = 21592
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dg + dh
	fb = m.G35
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	fd = m.Env.PyErr_Format(m, fc, dg+44210, b+32)
	a = m.M
	B = df
	C = s
	goto b
i:
	cx = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cx {
		goto aa
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cy
	if cy != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aa:
	if j == 0 {
		goto z
	}
	cz = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cz {
		goto z
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cA
	if cA != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
z:
	if i == 0 {
		goto A
	}
	cB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cB {
		goto A
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cC
	if cC != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
A:
	cD = 0
	eN = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[15])))
	eP = m.Env.PyDict_SetItem(m, f, eO, k)
	a = m.M
	if eP < cD {
		bn = cD
		bo = k
		goto t
	}
	cE = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cE {
		w = b
		U = e
		Q = c
		R = f
		goto e
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cF
	if cF != 0 {
		w = b
		U = e
		Q = c
		R = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	w = b
	U = e
	Q = c
	R = f
	goto e
ar:
	cu = m.T0[ax].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if cu != 0 {
		d = cu
		Y = p
		goto at
	}
	cv = m.Env.PyErr_Occurred(m)
	a = m.M
	if cv == 0 {
		goto i
	}
	eK = m.G30
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	eM = Fn383(m, cv, eL)
	a = m.M
	if eM != 0 {
		goto aL
	}
	cw = 0
	B = cw
	C = cw
	goto b
N:
	*(*int32)(unsafe.Add(a, uint32(a0))) = ct + 1
	a1 = a0
	goto O
as:
	if cq <= p {
		goto i
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(h+16+p<<2)))
	cs = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < cs {
		a1 = aZ
		goto O
	}
	ct = cs
	a0 = aZ
	goto N
aL:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto i
S:
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
	l = c0
	q = c2
	goto j
av:
	n = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if n != 0 {
		goto aM
	}
	B = d
	C = 0
	goto b
Q:
	*(*int32)(unsafe.Add(a, uint32(a5))) = cS + 1
	aa = a5
	ab = cR
	goto R
aN:
	az = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cP = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cP {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = cP + 1
aO:
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cQ = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741824 <= cQ {
		aa = a4
		ab = az
		goto R
	}
	a5 = a4
	cR = az
	cS = cQ
	goto Q
P:
	if Z < 3 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	eT = m.G1
	eU = m.G35
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	eW = m.Env.PyErr_Format(m, eV, eT+102482, b)
	a = m.M
	B = d
	C = 0
	goto b
au:
	cM = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cM == 2 {
		goto aN
	}
	Z = cM
	goto P
aP:
	a3 = 0
	if Z < a3 {
		B = d
		C = a3
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Z
	cN = m.G1
	if Z == 1 {
		goto aQ
	}
	cO = 21592
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cN + cO
	eX = m.G35
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	eZ = m.Env.PyErr_Format(m, eY, cN+44210, b+16)
	a = m.M
	B = d
	C = a3
	goto b
aQ:
	cO = 102944
	goto aR
aM:
	cV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cV {
		goto ab
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cW
	if cW != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ab:
	e0 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(e0)+112))
	s = m.T0[a6].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if s == 0 {
		dc = 0
		goto Y
	}
	ac = m.T0[a6].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if ac == 0 {
		dc = 1
		goto Y
	}
	cX = 0
	e1 = m.T0[a6].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	e2 = Fn514(m, e1, 2)
	a = m.M
	if e2 < cX {
		ba = ac
		bb = cX
		bc = s
		bd = n
		goto X
	}
	cY = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cY {
		l = ac
		q = s
		goto j
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cZ
	if cZ != 0 {
		l = ac
		q = s
		goto j
	}
	c0 = ac
	c1 = n
	c2 = s
	goto S
ac:
	if 1073741823 < a9 {
		goto ad
	}
	db = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = db
	if db != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	if l == ae {
		i = l
		p = Y
		j = q
		goto h
	}
	goto T
ax:
	da = m.Env.PyErr_Occurred(m)
	a = m.M
	if da == 0 {
		goto aS
	}
	e5 = m.G17
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	e7 = m.Env.PyErr_GivenExceptionMatches(m, da, e6)
	a = m.M
	if e7 == 0 {
		goto U
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aS:
	a8 = Fn362(m, a7)
	a = m.M
	if a8 == 0 {
		goto U
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = e8
	ae = a8
	goto ac
ay:
	c9 = c8 + 1
	*(*int32)(unsafe.Add(a, uint32(ad))) = c9
	a9 = c9
	ae = ad
	goto ac
ad:
	if l == ae {
		i = l
		p = Y
		j = q
		goto h
	}
	goto T
aJ:
	dh = 102944
	goto aK
}
func Fn755(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var cP, d, aZ, cQ, au, cR, H, a0, cS, a1, a2, cT, cU, cV, av, cW int32
	var I, aw, a3, cX, cY, a4, cZ, ax, c0, J, a5, a6, c1, c2, c3, a7 int32
	var p, c4, a8, c5, a9, c6, c7, l, ba, bb, bc, bd, c8, ay, c9, K int32
	var be, bf, da, db, dc, bg, e, az, dd, bh, bi, de, df, dg, dh, di int32
	var dj, dk, dl, dm, dn, do, Z, dp, aA, aa, bj, b, bk, dq, aB, dr int32
	var L, bl, bm, ds, dt, du, bn, f, aC, dv, bo, bp, dw, dx, dy, dz int32
	var dA, dB, dC, dD, dE, dF, dG, ab, dH, aD, ac, bq, c, br, dI, aE int32
	var dJ, N, bs, bt, dK, dL, dM, bu, g, aF, dN, bv, bw, dO, dP, dQ int32
	var dR, dS, dT, dU, dV, dW, dX, dY, ad, dZ, aG, ae, bx, h, by, d0 int32
	var aH, d1, O, bz, bA, d2, d3, d4, bB, i, aI, d5, bC, bD, d6, d7 int32
	var d8, d9, ea, eb, ec, ed, ee, ef, eg, af, eh, aJ, ag, bE, n, bF int32
	var ei, aK, ej, P, bG, bH, ek, el, em, bI, j, aL, en, bJ, bK, eo int32
	var ep, eq, er, es, et, eu, ev, ew, ex, ey, ah, ez, ai, aM, bL, o int32
	var eA, eB, bM, bN, eC, eD, eE, eF, eG, Q, R, S, T, bO, bP, bQ int32
	var x, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, eH, aN, eI, U int32
	var b2, b3, eJ, eK, eL, b4, q, eM, b5, eN, b6, eO, eP, F, aj, b7 int32
	var b8, eQ, eR, aO, aP, b9, ca, cb, cc, G, V, cd, ce, cf, y, cg int32
	var ch, ci, cj, ck, cl, cm, cn, ak, co, eS, eT, eU, al, cp, cq, eV int32
	var aQ, eW, W, cr, cs, eX, eY, eZ, ct, cu, cv, aR, am, X, aS, aT int32
	var cw, cx, cy, cz, aU, aV, aW, aX, aY, Y, an, ao, ap, aq, ar, as int32
	var cA, cB, r, s, t, u, v, w, cC, cD, z, A, B, C, D, E int32
	var cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, k, cO, at int32
	cP = m.G0
	d = cP - 48
	m.G0 = d
	aZ = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[16])))
	au = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[17])))
	cR = *(*int32)(unsafe.Add(a, uint32(au)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, cQ, au, cR)
	a = m.M
	if H == 0 {
		goto ai
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(H)))
	if a0 < 1073741824 {
		goto aj
	}
	cS = m.G5
	if H == cS {
		goto e
	}
c:
	cq = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[16])))
	aQ = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[17])))
	eW = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, eV, aQ, eW)
	a = m.M
	if W == 0 {
		goto ak
	}
	cr = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cr {
		at = W
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = cr + 1
	at = W
f:
	m.G0 = d + 48
	return at
a:
	cO = m.G1
	Fn632(m, cO+3754, k, cO+1605)
	a = m.M
	at = 0
	goto f
d:
	if B == 0 {
		goto g
	}
	cE = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cE {
		goto g
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cF
	if cF != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
g:
	if C == 0 {
		goto h
	}
	cG = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cG {
		goto h
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cH
	if cH != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
h:
	if D == 0 {
		goto i
	}
	cI = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cI {
		goto i
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cJ
	if cJ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
i:
	if E == 0 {
		goto j
	}
	cK = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cK {
		goto j
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cL
	if cL != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
j:
	if A == 0 {
		k = z
		goto a
	}
	cM = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cM {
		k = z
		goto a
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cN
	if cN != 0 {
		k = z
		goto a
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	k = z
	goto a
b:
	cC = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cC {
		z = r
		A = s
		B = t
		C = u
		D = v
		E = w
		goto d
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cD
	if cD != 0 {
		z = r
		A = s
		B = t
		C = u
		D = v
		E = w
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	z = r
	A = s
	B = t
	C = u
	D = v
	E = w
	goto d
k:
	cA = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cA {
		goto t
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cB
	if cB != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
t:
	if l == 0 {
		z = an
		A = ao
		B = ap
		C = aq
		D = ar
		E = as
		goto d
	}
	r = an
	s = ao
	t = ap
	u = aq
	v = ar
	w = as
	goto b
l:
	Y = aU
	an = aV
	ao = ba
	ap = aW
	aq = aX
	ar = aY
	as = 0
	goto k
u:
	cz = 0
	aU = cw
	aV = cx
	aW = cy
	aX = cz
	aY = cz
	goto l
m:
	cw = aS
	cx = aT
	cy = 0
	goto u
v:
	X = 0
	r = 133
	s = X
	t = X
	u = X
	v = X
	w = X
	goto b
w:
	am = 0
	r = 133
	s = am
	t = b
	u = am
	v = am
	w = am
	goto b
x:
	aR = 0
	r = 135
	s = aR
	t = b
	u = c
	v = aR
	w = aR
	goto b
y:
	cv = 0
	r = 135
	s = cv
	t = b
	u = c
	v = h
	w = cv
	goto b
z:
	r = 135
	s = 0
	t = b
	u = c
	v = h
	w = n
	goto b
A:
	aS = x
	aT = 136
	goto m
al:
	if 1073741823 < al {
		k = ak
		goto a
	}
	cu = al + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cu
	if cu != 0 {
		k = ak
		goto a
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	k = ak
	goto a
e:
	a4 = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[16])))
	ax = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[18])))
	c0 = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, cZ, ax, c0)
	a = m.M
	if J == 0 {
		goto am
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a5 {
		p = J
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = a5 + 1
	p = J
B:
	c4 = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[19])))
	c5 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(c5)+72))
	if a9 == 0 {
		goto an
	}
	c6 = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, p, a8)
	a = m.M
	l = c6
ao:
	ba = 0
	if l != 0 {
		goto ap
	}
	aS = p
	aT = 132
	goto m
C:
	if 1073741823 < aw {
		goto D
	}
	a3 = aw + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a3
	if a3 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	cX = m.G5
	if I == cX {
		goto e
	}
	goto c
ai:
	a2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a2 == 0 {
		goto E
	}
	cT = m.G17
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = m.Env.PyErr_GivenExceptionMatches(m, a2, cU)
	a = m.M
	if cV != 0 {
		goto aq
	}
	k = 131
	goto a
aj:
	a1 = a0 + 1
	*(*int32)(unsafe.Add(a, uint32(H))) = a1
	I = H
	aw = a1
	goto C
E:
	av = Fn635(m, au)
	a = m.M
	if av != 0 {
		goto ar
	}
	k = 131
	goto a
aq:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto E
ar:
	cW = *(*int32)(unsafe.Add(a, uint32(av)))
	I = av
	aw = cW
	goto C
D:
	cY = m.G5
	if I != cY {
		goto c
	}
	goto e
am:
	a6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a6 == 0 {
		goto F
	}
	c1 = m.G17
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = m.Env.PyErr_GivenExceptionMatches(m, a6, c2)
	a = m.M
	if c3 != 0 {
		goto as
	}
	k = 132
	goto a
F:
	a7 = Fn635(m, ax)
	a = m.M
	if a7 != 0 {
		p = a7
		goto B
	}
	k = 132
	goto a
as:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto F
an:
	c7 = m.Env.PyObject_GetAttr(m, p, a8)
	a = m.M
	l = c7
	goto ao
ap:
	bb = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bb {
		goto G
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bc
	if bc != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
G:
	bd = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[16])))
	ay = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[20])))
	c9 = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, c8, ay, c9)
	a = m.M
	if K == 0 {
		goto at
	}
	be = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < be {
		e = K
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = be + 1
	e = K
H:
	az = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dd = m.G11
	if az != dd {
		goto au
	}
	bh = *(*int32)(unsafe.Add(a, uint32(e)))
	if bh <= 1073741823 {
		goto av
	}
	b = e
n:
	bk = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[16])))
	aB = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[21])))
	dr = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, dq, aB, dr)
	a = m.M
	if L == 0 {
		goto aw
	}
	bl = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bl {
		f = L
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bl + 1
	f = L
I:
	aC = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dv = m.G11
	if aC != dv {
		goto ax
	}
	bo = *(*int32)(unsafe.Add(a, uint32(f)))
	if bo <= 1073741823 {
		goto ay
	}
	c = f
o:
	br = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[16])))
	aE = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[22])))
	dJ = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, dI, aE, dJ)
	a = m.M
	if N == 0 {
		goto az
	}
	bs = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bs {
		g = N
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bs + 1
	g = N
J:
	aF = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dN = m.G11
	if aF != dN {
		goto aA
	}
	bv = *(*int32)(unsafe.Add(a, uint32(g)))
	if bv <= 1073741823 {
		goto aB
	}
	h = g
p:
	by = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[16])))
	aH = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[23])))
	d1 = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, d0, aH, d1)
	a = m.M
	if O == 0 {
		goto aC
	}
	bz = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bz {
		i = O
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bz + 1
	i = O
K:
	aI = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d5 = m.G11
	if aI != d5 {
		goto aD
	}
	bC = *(*int32)(unsafe.Add(a, uint32(i)))
	if bC <= 1073741823 {
		goto aE
	}
	n = i
q:
	bF = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[16])))
	aK = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[24])))
	ej = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, ei, aK, ej)
	a = m.M
	if P == 0 {
		goto aF
	}
	bG = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bG {
		j = P
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bG + 1
	j = P
L:
	aL = *(*int32)(unsafe.Add(a, uint32(j)+4))
	en = m.G11
	if aL != en {
		goto aG
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if bJ <= 1073741823 {
		goto aH
	}
	o = j
r:
	eA = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = eB
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = b
	bM = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = c
	bN = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = h
	eC = *(*int32)(unsafe.Add(a, uint32(b)+8))
	eD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	eE = *(*int32)(unsafe.Add(a, uint32(h)+8))
	eF = *(*int32)(unsafe.Add(a, uint32(n)+8))
	eG = *(*int32)(unsafe.Add(a, uint32(o)+8))
	Q = 25
	R = 31
	S = 2
	T = 7
	bO = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bP = *(*int32)(unsafe.Add(a, uint32(n)+16))
	bQ = *(*int32)(unsafe.Add(a, uint32(o)+16))
	x = Fn754(m, d+16, 6, eC+eD+eE+eF+eG+18, bN<<(uint(Q)%32)>>(uint(R)%32)+int32(uint32(bN)>>(uint(S)%32))&T|(bM<<(uint(Q)%32)>>(uint(R)%32)+int32(uint32(bM)>>(uint(S)%32))&T)|(bO<<(uint(Q)%32)>>(uint(R)%32)+int32(uint32(bO)>>(uint(S)%32))&T)|(bP<<(uint(Q)%32)>>(uint(R)%32)+int32(uint32(bP)>>(uint(S)%32))&T)|(bQ<<(uint(Q)%32)>>(uint(R)%32)+int32(uint32(bQ)>>(uint(S)%32))&T))
	a = m.M
	if x != 0 {
		goto aI
	}
	r = 133
	s = o
	t = b
	u = c
	v = h
	w = n
	goto b
at:
	bf = m.Env.PyErr_Occurred(m)
	a = m.M
	if bf == 0 {
		goto aJ
	}
	da = m.G17
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = m.Env.PyErr_GivenExceptionMatches(m, bf, db)
	a = m.M
	if dc == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aJ:
	bg = Fn635(m, ay)
	a = m.M
	if bg == 0 {
		goto v
	}
	e = bg
	goto H
M:
	if 1073741823 < aA {
		b = aa
		goto n
	}
	bj = aA + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bj
	if bj != 0 {
		b = aa
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b = aa
	goto n
au:
	de = m.G25
	if az != de {
		goto aK
	}
	df = m.G25
	dg = *(*int32)(unsafe.Add(a, uint32(df)+44))
	dh = m.T0[dg].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	Z = dh
N:
	if Z != 0 {
		goto aL
	}
	aS = e
	aT = 133
	goto m
av:
	bi = bh + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = bi
	aA = bi
	aa = e
	goto M
aK:
	di = m.G22
	if az == di {
		dj = m.G22
		dk = *(*int32)(unsafe.Add(a, uint32(dj)+44))
		dl = m.T0[dk].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		Z = dl
		goto N
	}
	dm = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[26])))
	do = m.Env.PyObject_Format(m, e, dn)
	a = m.M
	Z = do
	goto N
aL:
	dp = *(*int32)(unsafe.Add(a, uint32(e)))
	aA = dp
	aa = Z
	goto M
aw:
	bm = m.Env.PyErr_Occurred(m)
	a = m.M
	if bm == 0 {
		goto aM
	}
	ds = m.G17
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = m.Env.PyErr_GivenExceptionMatches(m, bm, dt)
	a = m.M
	if du == 0 {
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aM:
	bn = Fn635(m, aB)
	a = m.M
	if bn == 0 {
		goto w
	}
	f = bn
	goto I
O:
	if 1073741823 < aD {
		c = ac
		goto o
	}
	bq = aD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bq
	if bq != 0 {
		c = ac
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	c = ac
	goto o
ax:
	dw = m.G25
	if aC != dw {
		goto aN
	}
	dx = m.G25
	dy = *(*int32)(unsafe.Add(a, uint32(dx)+44))
	dz = m.T0[dy].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	ab = dz
P:
	if ab != 0 {
		goto aO
	}
	cw = f
	cx = 133
	cy = b
	goto u
ay:
	bp = bo + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = bp
	aD = bp
	ac = f
	goto O
aN:
	dA = m.G22
	if aC == dA {
		dB = m.G22
		dC = *(*int32)(unsafe.Add(a, uint32(dB)+44))
		dD = m.T0[dC].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		ab = dD
		goto P
	}
	dE = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[26])))
	dG = m.Env.PyObject_Format(m, f, dF)
	a = m.M
	ab = dG
	goto P
aO:
	dH = *(*int32)(unsafe.Add(a, uint32(f)))
	aD = dH
	ac = ab
	goto O
az:
	bt = m.Env.PyErr_Occurred(m)
	a = m.M
	if bt == 0 {
		goto aP
	}
	dK = m.G17
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = m.Env.PyErr_GivenExceptionMatches(m, bt, dL)
	a = m.M
	if dM == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aP:
	bu = Fn635(m, aE)
	a = m.M
	if bu == 0 {
		goto x
	}
	g = bu
	goto J
Q:
	if 1073741823 < aG {
		h = ae
		goto p
	}
	bx = aG + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bx
	if bx != 0 {
		h = ae
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	h = ae
	goto p
aA:
	dO = m.G25
	if aF != dO {
		goto aQ
	}
	dP = m.G25
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+44))
	dR = m.T0[dQ].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	ad = dR
R:
	if ad != 0 {
		goto aR
	}
	aU = g
	aV = 135
	aW = b
	aX = c
	aY = 0
	goto l
aB:
	bw = bv + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = bw
	aG = bw
	ae = g
	goto Q
aQ:
	dS = m.G22
	if aF == dS {
		dT = m.G22
		dU = *(*int32)(unsafe.Add(a, uint32(dT)+44))
		dV = m.T0[dU].(func(*base.Module, int32) int32)(m, g)
		a = m.M
		ad = dV
		goto R
	}
	dW = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[26])))
	dY = m.Env.PyObject_Format(m, g, dX)
	a = m.M
	ad = dY
	goto R
aR:
	dZ = *(*int32)(unsafe.Add(a, uint32(g)))
	aG = dZ
	ae = ad
	goto Q
aC:
	bA = m.Env.PyErr_Occurred(m)
	a = m.M
	if bA == 0 {
		goto aS
	}
	d2 = m.G17
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = m.Env.PyErr_GivenExceptionMatches(m, bA, d3)
	a = m.M
	if d4 == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aS:
	bB = Fn635(m, aH)
	a = m.M
	if bB == 0 {
		goto y
	}
	i = bB
	goto K
S:
	if 1073741823 < aJ {
		n = ag
		goto q
	}
	bE = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bE
	if bE != 0 {
		n = ag
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	n = ag
	goto q
aD:
	d6 = m.G25
	if aI != d6 {
		goto aT
	}
	d7 = m.G25
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)+44))
	d9 = m.T0[d8].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	af = d9
T:
	if af != 0 {
		goto aU
	}
	aU = i
	aV = 135
	aW = b
	aX = c
	aY = h
	goto l
aE:
	bD = bC + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = bD
	aJ = bD
	ag = i
	goto S
aT:
	ea = m.G22
	if aI == ea {
		eb = m.G22
		ec = *(*int32)(unsafe.Add(a, uint32(eb)+44))
		ed = m.T0[ec].(func(*base.Module, int32) int32)(m, i)
		a = m.M
		af = ed
		goto T
	}
	ee = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[26])))
	eg = m.Env.PyObject_Format(m, i, ef)
	a = m.M
	af = eg
	goto T
aU:
	eh = *(*int32)(unsafe.Add(a, uint32(i)))
	aJ = eh
	ag = af
	goto S
aF:
	bH = m.Env.PyErr_Occurred(m)
	a = m.M
	if bH == 0 {
		goto aV
	}
	ek = m.G17
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = m.Env.PyErr_GivenExceptionMatches(m, bH, el)
	a = m.M
	if em == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aV:
	bI = Fn635(m, aK)
	a = m.M
	if bI == 0 {
		goto z
	}
	j = bI
	goto L
U:
	if 1073741823 < aM {
		o = ai
		goto r
	}
	bL = aM + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bL
	if bL != 0 {
		o = ai
		goto r
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	o = ai
	goto r
aG:
	eo = m.G25
	if aL != eo {
		goto aW
	}
	ep = m.G25
	eq = *(*int32)(unsafe.Add(a, uint32(ep)+44))
	er = m.T0[eq].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	ah = er
V:
	if ah != 0 {
		goto aX
	}
	Y = j
	an = 135
	ao = ba
	ap = b
	aq = c
	ar = h
	as = n
	goto k
aH:
	bK = bJ + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = bK
	ai = j
	aM = bK
	goto U
aW:
	es = m.G22
	if aL == es {
		et = m.G22
		eu = *(*int32)(unsafe.Add(a, uint32(et)+44))
		ev = m.T0[eu].(func(*base.Module, int32) int32)(m, j)
		a = m.M
		ah = ev
		goto V
	}
	ew = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[26])))
	ey = m.Env.PyObject_Format(m, j, ex)
	a = m.M
	ah = ey
	goto V
aX:
	ez = *(*int32)(unsafe.Add(a, uint32(j)))
	ai = ah
	aM = ez
	goto U
aI:
	bR = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bR {
		goto W
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bS
	if bS != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
W:
	bT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bT {
		goto X
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bU
	if bU != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
X:
	bV = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bV {
		goto Y
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bW
	if bW != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
Y:
	bX = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bX {
		goto Z
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bY
	if bY != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
Z:
	bZ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bZ {
		goto aa
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b0
	if b0 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aa:
	b1 = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[16])))
	aN = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[18])))
	eI = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, eH, aN, eI)
	a = m.M
	if U == 0 {
		goto aY
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < b2 {
		q = U
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = b2 + 1
	q = U
ab:
	eM = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[27])))
	eN = *(*int32)(unsafe.Add(a, uint32(q)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(eN)+72))
	if b6 == 0 {
		goto aZ
	}
	eO = m.T0[b6].(func(*base.Module, int32, int32) int32)(m, q, b5)
	a = m.M
	F = eO
a0:
	if F != 0 {
		goto a1
	}
	aj = 0
	Y = x
	an = 136
	ao = q
	ap = aj
	aq = aj
	ar = aj
	as = aj
	goto k
aY:
	b3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b3 == 0 {
		goto a2
	}
	eJ = m.G17
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eL = m.Env.PyErr_GivenExceptionMatches(m, b3, eK)
	a = m.M
	if eL == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a2:
	b4 = Fn635(m, aN)
	a = m.M
	if b4 == 0 {
		goto A
	}
	q = b4
	goto ab
aZ:
	eP = m.Env.PyObject_GetAttr(m, q, b5)
	a = m.M
	F = eP
	goto a0
a1:
	b7 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b7 {
		goto ac
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b8
	if b8 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ac:
	eQ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	eR = m.G28
	if eQ == eR {
		goto a3
	}
	G = 0
	V = l
	cd = d + 8
	ce = -2147483646
a4:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = G
	cf = 0
	y = Fn628(m, V, cd, ce, cf)
	a = m.M
	if G == cf {
		goto s
	}
	cg = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cg {
		goto s
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ch
	if ch != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
s:
	ci = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ci {
		goto ad
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cj
	if cj != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ad:
	ck = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ck {
		goto ae
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cl
	if cl != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ae:
	cm = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cm {
		goto af
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cn
	if cn != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
af:
	ak = 132
	if y == 0 {
		k = ak
		goto a
	}
	co = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[16])))
	eT = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[17])))
	eU = m.Env.PyDict_SetItem(m, eS, eT, y)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(y)))
	if eU < 0 {
		goto al
	}
	if 1073741823 < al {
		goto c
	}
	cp = al + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cp
	if cp != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto c
a3:
	aO = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(l)+12))
	b9 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < b9 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = b9 + 1
a5:
	ca = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ca {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = ca + 1
a6:
	cb = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cb {
		goto ag
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cc
	if cc != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ag:
	G = aP
	V = aO
	cd = d + 4
	ce = 3
	goto a4
ak:
	cs = m.Env.PyErr_Occurred(m)
	a = m.M
	if cs == 0 {
		goto ah
	}
	eX = m.G17
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	eZ = m.Env.PyErr_GivenExceptionMatches(m, cs, eY)
	a = m.M
	if eZ != 0 {
		goto a7
	}
	k = 138
	goto a
ah:
	ct = Fn635(m, aQ)
	a = m.M
	if ct != 0 {
		at = ct
		goto f
	}
	k = 138
	goto a
a7:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ah
}
func Fn1653(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var au, b, D, av, n, E, w, F, x, G, aw, ax, y, H, z, I int32
	var o, ay, az, aA, aB, aC, J, A, B, K, aD, L, N, C, g, h int32
	var aE, aF, aG, aH, O, c, P, Q, aI, aJ, d, R, S, aK, aL, aM int32
	var aN, T, U, V, W, aO, aP, e, aQ, X, aR, Y, aS, aT, i, Z int32
	var aa, ab, ac, ad, ae, af, p, q, ag, ah, ai, aj, f, ak, j, r int32
	var al, am, s, an, ao, k, t, aU, aV, aW, u, ap, aq, v, ar, as int32
	var at, l int32
	var aX int64
	_, _ = aA, aW
	au = m.G0
	b = au - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	D = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = av
	aX = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aX
	if l3 == 0 {
		goto i
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto c
	}
	if n == 0 {
		goto i
	}
	E = l1 + l2<<2
	switch l2 {
	case 0:
		goto s
	case 1:
		goto j
	case 2:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 13643
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 21592
	ay = m.G15
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, o+102398, b)
	a = m.M
d:
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if v == 0 {
		goto g
	}
	ar = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ar {
		goto g
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = as
	if as != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	at = m.G1
	Fn1309(m, at+13607, 1018, at+1774)
	a = m.M
	l = 0
e:
	m.G0 = b + 80
	return l
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if u == 0 {
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ap {
		goto d
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aq
	if aq != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 13643
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 21592
	aU = m.G15
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_Format(m, aV, t+102398, b+32)
	a = m.M
	goto c
v:
	k = g + 2
	goto b
w:
	k = g + 3
	goto b
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = P + 1
x:
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Q
	aI = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	d = m.Env.PyObject_VectorcallMethod(m, aJ, b+56, int32(-2147483647), Q)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto k
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	if d != 0 {
		goto y
	}
	f = 1020
a:
	ak = m.G1
	Fn1309(m, ak+13607, f, ak+1774)
	a = m.M
	j = 0
l:
	r = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if r == 0 {
		goto h
	}
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < al {
		goto h
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = am
	if am != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
h:
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if s == 0 {
		l = j
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < an {
		l = j
		goto e
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ao
	if ao != 0 {
		l = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	l = j
	goto e
m:
	J = (2 - l2) & 3
	if J == 0 {
		C = l2
		goto z
	}
	A = l2
	B = b + 72 + l2<<2
	K = J
A:
	aD = *(*int32)(unsafe.Add(a, uint32(B)))
	if aD == 0 {
		k = A
		goto b
	}
	L = A + 1
	N = K + -1
	if N != 0 {
		A = L
		B = B + 4
		K = N
		goto A
	}
	C = L
z:
	if uint32(l2+1) < 3 {
		goto f
	}
	g = C
	h = b + 72 + C<<2
B:
	aE = *(*int32)(unsafe.Add(a, uint32(h)))
	if aE == 0 {
		k = g
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aF != 0 {
		goto C
	}
	k = g + 1
	goto b
s:
	aB = m.G1
	aC = Fn1520(m, l3, E, b+56, b+72, l2, n, aB+13643)
	a = m.M
	if aC < 0 {
		goto c
	}
	goto m
i:
	if l2 != 2 {
		goto u
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < H {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = H + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < I {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = I + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	goto f
j:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < G {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = G + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	aw = m.G1
	ax = Fn1520(m, l3, E, b+56, b+72, l2, n, aw+13643)
	a = m.M
	if ax < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto m
t:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < F {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = F + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	goto j
C:
	aG = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if aG == 0 {
		goto v
	}
	aH = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aH == 0 {
		goto w
	}
	O = g + 4
	if O != 2 {
		g = O
		h = h + 16
		goto B
	}
	goto f
y:
	aK = m.G23
	if d == aK {
		goto n
	}
	aL = m.G24
	if d == aL {
		goto n
	}
	aM = m.G5
	if d != aM {
		goto H
	}
n:
	aN = m.G23
	U = base.B2i32(d == aN)
I:
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < V {
		goto o
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	if W != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	if U != 0 {
		goto J
	}
	aO = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[31])))
	e = Fn1296(m, aP)
	a = m.M
	if e != 0 {
		goto K
	}
	f = 1021
	goto a
p:
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	f = aj
	goto a
q:
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ag {
		f = q
		goto a
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ah
	if ah != 0 {
		f = q
		goto a
	}
	ai = p
	aj = q
	goto p
H:
	T = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= T {
		U = T
		goto I
	}
	p = d
	q = 1020
	goto q
J:
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		j = c
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = af + 1
	j = c
	goto l
K:
	aQ = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[32])))
	aR = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(aR)+72))
	if Y == 0 {
		goto L
	}
	aS = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, e, X)
	a = m.M
	i = aS
M:
	if i != 0 {
		goto N
	}
	p = e
	q = 1021
	goto q
L:
	aT = m.Env.PyObject_GetAttr(m, e, X)
	a = m.M
	i = aT
	goto M
N:
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto r
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	ab = 0
	Fn1350(m, i, ab, ab)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	if !(ac <= 1073741823) {
		f = 1021
		goto a
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ad
	ae = 1021
	if ad != 0 {
		f = ae
		goto a
	}
	ai = i
	aj = ae
	goto p
}
func Fn2386(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cF, b, aW, cG, W, aX, as, aY, at, aZ, cH, cI, au, a0, av, a1 int32
	var X, cJ, cK, cL, cM, cN, a2, aw, ax, a3, cO, a4, a5, ay, F, G int32
	var cP, cQ, cR, cS, a6, u, H, cT, cU, a7, cV, a8, a9, v, cW, az int32
	var w, cX, ba, aA, bb, aB, bc, cY, aC, g, h, bd, cZ, c0, x, be int32
	var bf, c1, bg, Y, bh, bi, bj, bk, bl, bm, Z, c2, aa, c3, y, z int32
	var A, n, c4, bn, c5, c6, c7, c8, c9, aD, bo, aE, bp, da, bq, aF int32
	var br, db, dc, aG, dd, aH, bs, de, B, o, df, bt, dg, dh, di, dj int32
	var dk, aI, bu, aJ, bv, dl, bw, aK, bx, dm, dn, aL, aM, do, aN, dp int32
	var K, by, bz, dq, dr, ds, dt, du, bA, i, dv, bB, dw, bC, dx, dy int32
	var j, dz, aO, bD, bE, dA, dB, L, N, bF, bG, aP, aQ, bH, bI, p int32
	var ab, ac, C, bJ, O, bK, bL, bM, bN, dC, ad, dD, bO, bP, dE, bQ int32
	var aR, dF, aS, dG, P, bR, bS, dH, dI, dJ, dK, dL, bT, k, dM, bU int32
	var dN, bV, dO, dP, l, dQ, aT, bW, bX, dR, dS, Q, R, bY, bZ, aU int32
	var aV, b0, b1, D, q, ae, af, b2, S, b3, b4, b5, b6, dT, b7, b8 int32
	var b9, ag, dU, ca, cb, dV, cc, cd, ce, dW, e, f, c, r, d, s int32
	var cf, ah, cg, ch, ci, cj, ck, cl, ai, cm, cn, aj, co, cp, ak, cq int32
	var cr, cs, ct, cu, cv, dX, dY, I, J, al, am, an, cw, cx, E, t int32
	var ao, cy, cz, T, ap, dZ, d0, d1, aq, cA, cB, ar, cC, cD, cE, U int32
	var V int32
	var d2 int64
	_, _ = cL, d1
	cF = m.G0
	b = cF - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	aW = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cG
	d2 = *(*int64)(unsafe.Add(a, uint32(aW)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d2
	if l3 == 0 {
		goto C
	}
	W = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if W < 0 {
		goto d
	}
	if W == 0 {
		goto C
	}
	aX = l1 + l2<<2
	switch l2 {
	case 0:
		goto S
	case 1:
		goto D
	case 2:
		goto T
	default:
	}
U:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = X + 36546
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = X + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = X + 21592
	cJ = m.G15
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = m.Env.PyErr_Format(m, cK, X+102398, b)
	a = m.M
e:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ar == 0 {
		goto l
	}
	cC = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cC {
		goto l
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = cD
	if cD != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
l:
	cE = m.G1
	Fn2173(m, cE+36523, 535, cE+1168)
	a = m.M
	U = 0
	V = b
f:
	m.G0 = V + 96
	return U
d:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aq == 0 {
		goto e
	}
	cA = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cA {
		goto e
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cB
	if cB != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ap = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ap + 36546
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ap + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ap + 21592
	dZ = m.G15
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d1 = m.Env.PyErr_Format(m, d0, ap+102398, b+32)
	a = m.M
	goto d
V:
	T = F + 2
	goto c
W:
	T = F + 3
	goto c
g:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	H = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	cT = m.G5
	if H != cT {
		goto X
	}
	cU = m.G5
	a7 = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < a7 {
		goto Y
	}
	cV = m.G5
	*(*int32)(unsafe.Add(a, uint32(cV))) = a7 + 1
Y:
	a8 = m.G5
	al = a8
	am = b
	an = a8
Z:
	cw = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cw {
		E = al
		t = am
		goto m
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cx
	if cx != 0 {
		E = al
		t = am
		goto m
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	E = al
	t = am
m:
	ao = *(*int32)(unsafe.Add(a, uint32(t)+76))
	if ao == 0 {
		U = E
		V = t
		goto f
	}
	cy = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cy {
		U = E
		V = t
		goto f
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cz
	if cz != 0 {
		U = E
		V = t
		goto f
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	U = E
	V = t
	goto f
E:
	a2 = (2 - l2) & 3
	if a2 == 0 {
		ay = l2
		goto aa
	}
	aw = l2
	ax = b + 72 + l2<<2
	a3 = a2
ab:
	cO = *(*int32)(unsafe.Add(a, uint32(ax)))
	if cO == 0 {
		T = aw
		goto c
	}
	a4 = aw + 1
	a5 = a3 + -1
	if a5 != 0 {
		aw = a4
		ax = ax + 4
		a3 = a5
		goto ab
	}
	ay = a4
aa:
	if uint32(l2+1) < 3 {
		goto g
	}
	F = ay
	G = b + 72 + ay<<2
ac:
	cP = *(*int32)(unsafe.Add(a, uint32(G)))
	if cP == 0 {
		T = F
		goto c
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(G+4)))
	if cQ != 0 {
		goto ad
	}
	T = F + 1
	goto c
S:
	cM = m.G1
	cN = Fn2300(m, l3, aX, b+56, b+72, l2, W, cM+36546)
	a = m.M
	if cN < 0 {
		goto d
	}
	goto E
C:
	if l2 != 2 {
		goto U
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	a0 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < a0 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = a0 + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = au
	av = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < a1 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = a1 + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = av
	goto g
D:
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	aZ = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < aZ {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = aZ + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = at
	cH = m.G1
	cI = Fn2300(m, l3, aX, b+56, b+72, l2, W, cH+36546)
	a = m.M
	if cI < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto E
T:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aY {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aY + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = as
	goto D
ad:
	cR = *(*int32)(unsafe.Add(a, uint32(G+8)))
	if cR == 0 {
		goto V
	}
	cS = *(*int32)(unsafe.Add(a, uint32(G+12)))
	if cS == 0 {
		goto W
	}
	a6 = F + 4
	if a6 != 2 {
		F = a6
		G = G + 16
		goto ac
	}
	goto g
X:
	a9 = b + 60
	v = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cW = *(*int32)(unsafe.Add(a, uint32(v)+92))
	az = cW
ai:
	w = *(*int32)(unsafe.Add(a, uint32(az)))
	if w == 0 {
		goto aj
	}
	cX = m.G5
	if w != cX {
		goto ak
	}
aj:
	ba = *(*int32)(unsafe.Add(a, uint32(az)+4))
	if ba != 0 {
		az = ba
		goto ai
	}
	aA = 0
	aC = aA
	g = aA
	h = aA
al:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = u
	bd = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bd {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bd + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	cZ = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = u
	x = m.Env.PyObject_VectorcallMethod(m, c0, b+56, int32(-2147483646), int32(0))
	a = m.M
	be = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < be {
		goto F
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bf
	if bf != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
F:
	c1 = m.G1
	if x == 0 {
		goto an
	}
	bg = *(*int32)(unsafe.Add(a, uint32(v)+92))
	Y = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = aC
	if Y == 0 {
		goto n
	}
	bh = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bh {
		goto n
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bi
	if bi != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
n:
	if g == 0 {
		goto o
	}
	bj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bj {
		goto o
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bk
	if bk != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	if h == 0 {
		I = x
		J = H
		goto h
	}
	bl = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bl {
		I = x
		J = H
		goto h
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bm
	if bm != 0 {
		I = x
		J = H
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	I = x
	J = H
h:
	if J == 0 {
		E = I
		t = b
		goto m
	}
	al = I
	am = b
	an = J
	goto Z
ak:
	bb = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bb {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bb + 1
ao:
	aB = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bc {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bc + 1
ap:
	cY = m.Env.PyException_GetTraceback(m, w)
	a = m.M
	aC = w
	g = aB
	h = cY
	goto al
an:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Z
	c2 = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(v)+88))
	c3 = m.G35
	if aa != 0 {
		goto aq
	}
	e = 540
	f = c2 + 1168
a:
	c = 0
	r = e
	d = Z
	s = f
b:
	cf = *(*int32)(unsafe.Add(a, uint32(v)+92))
	ah = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = aC
	if ah == 0 {
		goto p
	}
	cg = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cg {
		goto p
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ch
	if ch != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
p:
	if g == 0 {
		goto q
	}
	ci = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ci {
		goto q
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cj
	if cj != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
q:
	if h == 0 {
		goto r
	}
	ck = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ck {
		goto r
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cl
	if cl != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
r:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ai == 0 {
		goto s
	}
	cm = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cm {
		goto s
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cn
	if cn != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
s:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aj == 0 {
		goto t
	}
	co = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < co {
		goto t
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cp
	if cp != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
t:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ak == 0 {
		goto u
	}
	cq = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cq {
		goto u
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cr
	if cr != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
u:
	if d == 0 {
		goto v
	}
	cs = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cs {
		goto v
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ct
	if ct != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	if c == 0 {
		goto w
	}
	cu = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cu {
		goto w
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cv
	if cv != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	dX = m.G1
	Fn2173(m, dX+36523, r, s)
	a = m.M
	dY = *(*int32)(unsafe.Add(a, uint32(b)+72))
	I = 0
	J = dY
	goto h
aq:
	if x != 0 {
		goto ar
	}
	y = 540
as:
	if x != 0 {
		goto at
	}
	z = c1 + 1168
au:
	A = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	n = *(*int32)(unsafe.Add(a, uint32(c3)))
	if A == n {
		goto i
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(c4)+84))
	if bn&67108864 == 0 {
		goto av
	}
	c5 = Fn2313(m, A, n)
	a = m.M
	aG = c5
G:
	if aG != 0 {
		goto i
	}
	dd = *(*int32)(unsafe.Add(a, uint32(v)+88))
	aH = dd
aw:
	if aH == 0 {
		e = y
		f = z
		goto a
	}
	bs = aH
ax:
	de = m.G15
	B = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	o = *(*int32)(unsafe.Add(a, uint32(de)))
	if B == o {
		goto x
	}
	df = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(df)+84))
	if bt&67108864 == 0 {
		goto ay
	}
	dg = Fn2313(m, B, o)
	a = m.M
	aL = dg
H:
	if aL == 0 {
		e = y
		f = z
		goto a
	}
x:
	aM = m.G1
	Fn2173(m, aM+36523, y, z)
	a = m.M
	Fn2310(m, v, b+84, b+88, b+92)
	a = m.M
	do = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[36])))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[37])))
	dp = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, do, aN, dp)
	a = m.M
	if K == 0 {
		goto az
	}
	by = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < by {
		i = K
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = by + 1
	i = K
I:
	dv = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[38])))
	dw = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(dw)+72))
	if bC == 0 {
		goto aA
	}
	dx = m.T0[bC].(func(*base.Module, int32, int32) int32)(m, i, bB)
	a = m.M
	j = dx
aB:
	dz = m.G1
	aO = 544
	if j != 0 {
		goto aC
	}
	c = 0
	r = aO
	d = i
	s = dz + 1168
	goto b
ar:
	y = 0
	goto as
at:
	z = 0
	goto au
J:
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
	dW = m.G1
	e = ce
	f = dW + 1168
	goto a
aD:
	ag = 0
	Fn2210(m, S, ag, ag)
	a = m.M
	dU = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(S)))
	if ca <= 1073741823 {
		goto aE
	}
	c = ag
	r = aT
	d = 0
	s = dU + 1168
	goto b
K:
	b9 = 0
	c = b9
	r = b7
	d = b9
	s = b8
	goto b
i:
	aR = m.G1
	Fn2173(m, aR+36523, y, z)
	a = m.M
	Fn2310(m, v, b+92, b+88, b+84)
	a = m.M
	dF = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[36])))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[37])))
	dG = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, dF, aS, dG)
	a = m.M
	if P == 0 {
		goto aF
	}
	bR = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bR {
		k = P
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bR + 1
	k = P
L:
	dM = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[39])))
	dN = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(dN)+72))
	if bV == 0 {
		goto aG
	}
	dO = m.T0[bV].(func(*base.Module, int32, int32) int32)(m, k, bU)
	a = m.M
	l = dO
aH:
	dQ = m.G1
	aT = 542
	if l != 0 {
		goto aI
	}
	c = k
	r = aT
	d = Z
	s = dQ + 1168
	goto b
av:
	c6 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+84))
	if -1 < c7 {
		goto j
	}
	if -1 < bn {
		goto j
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(A)+84))
	if c8&1073741824 == 0 {
		goto j
	}
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if c9&64 == 0 {
		goto j
	}
	aD = *(*int32)(unsafe.Add(a, uint32(A)+172))
	if aD == 0 {
		goto aJ
	}
	bo = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	if bo < 1 {
		bs = aa
		goto ax
	}
	aE = aD + 16
	bp = bo
aK:
	da = *(*int32)(unsafe.Add(a, uint32(aE)))
	if da == n {
		goto i
	}
	bq = bp + -1
	if bq == 0 {
		aH = aa
		goto aw
	}
	aE = aE + 4
	bp = bq
	goto aK
j:
	dc = m.Env.PyErr_GivenExceptionMatches(m, A, n)
	a = m.M
	aG = dc
	goto G
aJ:
	aF = A
aL:
	if aF == 0 {
		goto aM
	}
	br = *(*int32)(unsafe.Add(a, uint32(aF)+128))
	if br == n {
		goto i
	}
	aF = br
	goto aL
aM:
	db = m.G20
	aG = base.B2i32(n == db)
	goto G
ay:
	dh = *(*int32)(unsafe.Add(a, uint32(B)+4))
	di = *(*int32)(unsafe.Add(a, uint32(dh)+84))
	if -1 < di {
		goto k
	}
	if -1 < bt {
		goto k
	}
	dj = *(*int32)(unsafe.Add(a, uint32(B)+84))
	if dj&1073741824 == 0 {
		goto k
	}
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(o)+87)))
	if dk&64 == 0 {
		goto k
	}
	aI = *(*int32)(unsafe.Add(a, uint32(B)+172))
	if aI == 0 {
		goto aN
	}
	bu = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	if bu < 1 {
		e = y
		f = z
		goto a
	}
	aJ = aI + 16
	bv = bu
aO:
	dl = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if dl == o {
		goto x
	}
	bw = bv + -1
	if bw == 0 {
		e = y
		f = z
		goto a
	}
	aJ = aJ + 4
	bv = bw
	goto aO
k:
	dn = m.Env.PyErr_GivenExceptionMatches(m, B, o)
	a = m.M
	aL = dn
	goto H
aN:
	aK = B
aP:
	if aK == 0 {
		goto aQ
	}
	bx = *(*int32)(unsafe.Add(a, uint32(aK)+128))
	if bx != o {
		aK = bx
		goto aP
	}
	goto x
aQ:
	dm = m.G20
	aL = base.B2i32(o == dm)
	goto H
az:
	bz = m.Env.PyErr_Occurred(m)
	a = m.M
	if bz == 0 {
		goto M
	}
	dq = m.G1
	dr = m.G17
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = m.Env.PyErr_GivenExceptionMatches(m, bz, ds)
	a = m.M
	if dt != 0 {
		goto aR
	}
	e = 544
	f = dq + 1168
	goto a
M:
	du = m.G1
	bA = Fn2176(m, aN)
	a = m.M
	if bA != 0 {
		i = bA
		goto I
	}
	e = 544
	f = du + 1168
	goto a
aR:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto M
aA:
	dy = m.Env.PyObject_GetAttr(m, i, bB)
	a = m.M
	j = dy
	goto aB
aC:
	bD = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bD {
		goto N
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bE
	if bE != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
N:
	dA = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dB = m.G28
	if dA == dB {
		goto aS
	}
	p = 0
	ab = -2147483648
	ac = a9
	C = j
y:
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = p
	O = Fn2169(m, C, ac, ab)
	a = m.M
	if p == bJ {
		goto z
	}
	bK = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bK {
		goto z
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bL
	if bL != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
z:
	bM = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bM {
		goto O
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bN
	if bN != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
O:
	dC = m.G1
	if O != 0 {
		goto aT
	}
	b7 = aO
	b8 = dC + 1168
	goto K
aS:
	L = *(*int32)(unsafe.Add(a, uint32(j)+8))
	N = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bF = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bF {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bF + 1
aU:
	bG = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bG {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bG + 1
aV:
	aP = 1
	aQ = b + 56
	bH = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bH {
		p = N
		ab = aP
		ac = aQ
		C = L
		goto y
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bI
	if bI != 0 {
		p = N
		ab = aP
		ac = aQ
		C = L
		goto y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	p = N
	ab = aP
	ac = aQ
	C = L
	goto y
aT:
	ad = 0
	Fn2210(m, O, ad, ad)
	a = m.M
	dD = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(O)))
	if !(bO <= 1073741823) {
		c = ad
		r = aO
		d = 0
		s = dD + 1168
		goto b
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bP
	dE = m.G1
	bQ = 544
	if bP == 0 {
		cd = O
		ce = bQ
		goto J
	}
	c = ad
	r = bQ
	d = 0
	s = dE + 1168
	goto b
aF:
	bS = m.Env.PyErr_Occurred(m)
	a = m.M
	if bS == 0 {
		goto P
	}
	dH = m.G1
	dI = m.G17
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = m.Env.PyErr_GivenExceptionMatches(m, bS, dJ)
	a = m.M
	if dK != 0 {
		goto aW
	}
	e = 542
	f = dH + 1168
	goto a
P:
	dL = m.G1
	bT = Fn2176(m, aS)
	a = m.M
	if bT != 0 {
		k = bT
		goto L
	}
	e = 542
	f = dL + 1168
	goto a
aW:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto P
aG:
	dP = m.Env.PyObject_GetAttr(m, k, bU)
	a = m.M
	l = dP
	goto aH
aI:
	bW = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bW {
		goto Q
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bX
	if bX != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
Q:
	dR = *(*int32)(unsafe.Add(a, uint32(l)+4))
	dS = m.G28
	if dR == dS {
		goto aX
	}
	D = l
	q = 0
	ae = a9
	af = -2147483648
A:
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = q
	S = Fn2169(m, D, ae, af)
	a = m.M
	if q == b2 {
		goto B
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b3 {
		goto B
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b4
	if b4 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
B:
	b5 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < b5 {
		goto R
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = b6
	if b6 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
R:
	dT = m.G1
	if S != 0 {
		goto aD
	}
	b7 = aT
	b8 = dT + 1168
	goto K
aX:
	Q = *(*int32)(unsafe.Add(a, uint32(l)+8))
	R = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bY = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bY {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bY + 1
aY:
	bZ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bZ {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = bZ + 1
aZ:
	aU = 1
	aV = b + 56
	b0 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b0 {
		D = Q
		q = R
		ae = aV
		af = aU
		goto A
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b1
	if b1 != 0 {
		D = Q
		q = R
		ae = aV
		af = aU
		goto A
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	D = Q
	q = R
	ae = aV
	af = aU
	goto A
aE:
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cb
	dV = m.G1
	cc = 542
	if cb == 0 {
		cd = S
		ce = cc
		goto J
	}
	c = ag
	r = cc
	d = 0
	s = dV + 1168
	goto b
}
func Fn3357(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cW, b, aQ, cX, Y, aR, aA, aS, aB, aT, cY, cZ, aC, aU, aD, aV int32
	var Z, c0, c1, c2, c3, c4, aW, aE, aF, aX, c5, aY, aZ, aG, D, E int32
	var c6, c7, c8, c9, a0, da, a1, a2, c, db, a3, dc, dd, f, de, df int32
	var dg, dh, a4, a5, a6, a7, a8, a9, di, dj, G, ba, bb, bc, bd, dk int32
	var be, dl, bf, dm, dn, do, dp, bg, bh, bi, aa, dq, dr, ds, bj, d int32
	var dt, bk, du, bl, dv, dw, p, bm, u, bn, bo, dx, bp, dy, bq, dz int32
	var dA, q, aH, br, bs, bt, bu, bv, bw, aI, dB, bx, dC, by, dD, dE int32
	var n, dF, bz, dG, bA, dH, dI, v, bB, bC, i, bD, bE, bF, bG, bH int32
	var bI, bJ, bK, bL, dJ, dK, bM, bN, bO, bP, dL, aJ, ab, bQ, j, dM int32
	var bR, dN, bS, dO, dP, e, bT, bU, dQ, bV, dR, bW, dS, dT, w, dU int32
	var bX, dV, bY, dW, dX, F, bZ, dY, dZ, ac, b0, b1, b2, b3, b4, b5 int32
	var b6, b7, b8, b9, ca, cb, cc, cd, g, x, d0, ce, d1, cf, d2, d3 int32
	var y, r, cg, ch, ci, d4, cj, d5, ck, d6, d7, cl, cm, cn, co, cp int32
	var aK, d8, d9, ea, H, cq, cr, cs, ct, cu, cv, aL, aM, aN, cw, ad int32
	var ae, af, ag, ah, cx, cy, cz, ai, I, aj, ak, al, am, an, cA, cB int32
	var J, K, L, N, O, P, cC, cD, Q, R, S, T, U, ao, ap, aq int32
	var ar, as, cE, cF, z, A, B, C, cG, cH, h, k, l, cI, eb, aO int32
	var at, aP, au, cJ, s, t, cK, cL, V, cM, o, av, cN, cO, aw, cP int32
	var cQ, W, ax, ec, ed, ee, ay, cR, cS, az, cT, cU, cV, X int32
	var ef int64
	_, _ = c2, ee
	cW = m.G0
	b = cW - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aQ = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cX
	ef = *(*int64)(unsafe.Add(a, uint32(aQ)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ef
	if l3 == 0 {
		goto r
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Y < 0 {
		goto e
	}
	if Y == 0 {
		goto r
	}
	aR = l1 + l2<<2
	switch l2 {
	case 0:
		goto V
	case 1:
		goto s
	case 2:
		goto W
	default:
	}
X:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	Z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Z + 50120
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Z + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Z + 21592
	c0 = m.G15
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = m.Env.PyErr_Format(m, c1, Z+102398, b)
	a = m.M
f:
	az = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if az == 0 {
		goto m
	}
	cT = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cT {
		goto m
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = cU
	if cU != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
m:
	cV = m.G1
	Fn3161(m, cV+49606, 757, cV+811)
	a = m.M
	X = 0
g:
	m.G0 = b + 96
	return X
e:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ay == 0 {
		goto f
	}
	cR = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < cR {
		goto f
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = cS
	if cS != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	goto f
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ax = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ax + 50120
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ax + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ax + 21592
	ec = m.G15
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = m.Env.PyErr_Format(m, ed, ax+102398, b+32)
	a = m.M
	goto e
Y:
	W = D + 2
	goto b
Z:
	W = D + 3
	goto b
h:
	da = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[42])))
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	db = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(db)+72))
	if a3 == 0 {
		goto aa
	}
	dc = m.T0[a3].(func(*base.Module, int32, int32) int32)(m, c, a1)
	a = m.M
	f = dc
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = f
	if f != 0 {
		goto ac
	}
	V = 767
i:
	cM = m.G1
	Fn3161(m, cM+49606, V, cM+811)
	a = m.M
	o = 0
c:
	av = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if av == 0 {
		goto n
	}
	cN = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < cN {
		goto n
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = cO
	if cO != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
n:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aw == 0 {
		X = o
		goto g
	}
	cP = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < cP {
		X = o
		goto g
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = cQ
	if cQ != 0 {
		X = o
		goto g
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	X = o
	goto g
t:
	aW = (2 - l2) & 3
	if aW == 0 {
		aG = l2
		goto ad
	}
	aE = l2
	aF = b + 56 + l2<<2
	aX = aW
ae:
	c5 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if c5 == 0 {
		W = aE
		goto b
	}
	aY = aE + 1
	aZ = aX + -1
	if aZ != 0 {
		aE = aY
		aF = aF + 4
		aX = aZ
		goto ae
	}
	aG = aY
ad:
	if uint32(l2+1) < 3 {
		goto h
	}
	D = aG
	E = b + 56 + aG<<2
af:
	c6 = *(*int32)(unsafe.Add(a, uint32(E)))
	if c6 == 0 {
		W = D
		goto b
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(E+4)))
	if c7 != 0 {
		goto ag
	}
	W = D + 1
	goto b
V:
	c3 = m.G1
	c4 = Fn3268(m, l3, aR, b+64, b+56, l2, Y, c3+50120)
	a = m.M
	if c4 < 0 {
		goto e
	}
	goto t
r:
	if l2 != 2 {
		goto X
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l1)))
	aU = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < aU {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = aU + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < aV {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = aV + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aD
	goto h
s:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	aT = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < aT {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = aT + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aB
	cY = m.G1
	cZ = Fn3268(m, l3, aR, b+64, b+56, l2, Y, cY+50120)
	a = m.M
	if cZ < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto t
W:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < aS {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = aS + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aA
	goto s
ag:
	c8 = *(*int32)(unsafe.Add(a, uint32(E+8)))
	if c8 == 0 {
		goto Y
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(E+12)))
	if c9 == 0 {
		goto Z
	}
	a0 = D + 4
	if a0 != 2 {
		D = a0
		E = E + 16
		goto af
	}
	goto h
aa:
	dd = m.Env.PyObject_GetAttr(m, c, a1)
	a = m.M
	f = dd
	goto ab
ac:
	de = m.G23
	if f == de {
		goto u
	}
	df = m.G24
	if f == df {
		goto u
	}
	dg = m.G5
	if f != dg {
		goto al
	}
u:
	dh = m.G23
	a5 = base.B2i32(f == dh)
am:
	a6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a6 {
		goto v
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a7
	if a7 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	if a5 != 0 {
		goto w
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a8 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a8 + 1
an:
	a9 = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	G = m.Env.PyObject_VectorcallMethod(m, dj, b+64, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = G
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ba {
		goto x
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bb
	if bb != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	if G != 0 {
		goto ao
	}
	V = 768
	goto i
d:
	if t == 0 {
		o = s
		goto c
	}
	cK = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cK {
		o = s
		goto c
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cL
	if cL != 0 {
		o = s
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	o = s
	goto c
y:
	if 1073741823 < aO {
		s = at
		t = au
		goto d
	}
	cJ = aO + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = cJ
	if cJ != 0 {
		s = at
		t = au
		goto d
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	s = at
	t = au
	goto d
a:
	cI = m.G1
	Fn3161(m, cI+49606, l, cI+811)
	a = m.M
	if h != 0 {
		goto ap
	}
	s = 0
	t = k
	goto d
j:
	if B == 0 {
		h = z
		k = A
		l = C
		goto a
	}
	cG = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cG {
		h = z
		k = A
		l = C
		goto a
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cH
	if cH != 0 {
		h = z
		k = A
		l = C
		goto a
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	h = z
	k = A
	l = C
	goto a
z:
	cE = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cE {
		z = ap
		A = aq
		B = ar
		C = as
		goto j
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cF
	if cF != 0 {
		z = ap
		A = aq
		B = ar
		C = as
		goto j
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	z = ap
	A = aq
	B = ar
	C = as
	goto j
k:
	if Q == 0 {
		z = R
		A = S
		B = T
		C = U
		goto j
	}
	ao = Q
	ap = R
	aq = S
	ar = T
	as = U
	goto z
o:
	cC = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cC {
		Q = J
		R = L
		S = N
		T = O
		U = P
		goto k
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cD
	if cD != 0 {
		Q = J
		R = L
		S = N
		T = O
		U = P
		goto k
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	Q = J
	R = L
	S = N
	T = O
	U = P
	goto k
p:
	cA = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cA {
		goto A
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cB
	if cB != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
A:
	if aj == 0 {
		Q = ai
		R = ak
		S = al
		T = am
		U = an
		goto k
	}
	J = ai
	K = aj
	L = ak
	N = al
	O = am
	P = an
	goto o
B:
	ai = e
	I = e
	aj = 0
	ak = d
	al = j
	am = cy
	an = cz
	goto p
l:
	cx = 0
	ai = cx
	I = ad
	aj = cx
	ak = ae
	al = af
	am = ag
	an = ah
	goto p
C:
	if aL == 0 {
		goto aq
	}
	aN = 0
	ad = aL
	ae = aN
	af = aN
	ag = aN
	ah = aM
	goto l
al:
	a4 = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= a4 {
		a5 = a4
		goto am
	}
	aL = f
	aM = 767
	goto C
w:
	bh = 772
	bi = m.Env.PyObject_Size(m, a2)
	a = m.M
	if bi == -1 {
		V = bh
		goto i
	}
	aa = m.Env.PyLong_FromSsize_t(m, bi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aa
	if aa == 0 {
		V = bh
		goto i
	}
	dq = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	dr = m.G25
	if dq == dr {
		d = aa
		goto ar
	}
	ds = Fn3358(m, b+92)
	a = m.M
	bj = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ds < 0 {
		goto as
	}
	d = bj
ar:
	dt = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[45])))
	du = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(du)+72))
	if bl == 0 {
		goto at
	}
	dv = m.T0[bl].(func(*base.Module, int32, int32) int32)(m, c, bk)
	a = m.M
	p = dv
au:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = p
	bm = 0
	if p != 0 {
		goto av
	}
	h = d
	k = bm
	l = 773
	goto a
ao:
	bc = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bc {
		goto D
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bd
	if bd != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
D:
	dk = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[42])))
	dl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(dl)+76))
	if bf == 0 {
		goto aw
	}
	dm = m.G23
	dn = m.T0[bf].(func(*base.Module, int32, int32, int32) int32)(m, c, be, dm)
	a = m.M
	bg = dn
ax:
	if 0 <= bg {
		goto w
	}
	V = 769
	goto i
aw:
	do = m.G23
	dp = m.Env.PyObject_SetAttr(m, c, be, do)
	a = m.M
	bg = dp
	goto ax
as:
	aL = bj
	aM = 772
	goto C
at:
	dw = m.Env.PyObject_GetAttr(m, c, bk)
	a = m.M
	p = dw
	goto au
av:
	u = Fn3359(m, p, d, 0)
	a = m.M
	if u == 0 {
		ad = p
		ae = d
		af = bm
		ag = 0
		ah = 773
		goto l
	}
	bn = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bn {
		goto E
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bo
	if bo != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
E:
	dx = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[46])))
	dy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(dy)+72))
	if bq == 0 {
		goto ay
	}
	dz = m.T0[bq].(func(*base.Module, int32, int32) int32)(m, c, bp)
	a = m.M
	q = dz
az:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = q
	if q != 0 {
		goto aA
	}
	aH = 0
	J = aH
	K = u
	L = d
	N = aH
	O = aH
	P = 773
	goto o
ay:
	dA = m.Env.PyObject_GetAttr(m, c, bp)
	a = m.M
	q = dA
	goto az
aA:
	br = 0
	bs = Fn3330(m, u, q)
	a = m.M
	if br <= bs {
		goto aB
	}
	bD = q
	bE = u
	bF = br
	bG = 773
aC:
	bH = 0
	ai = bH
	I = bD
	aj = bE
	ak = d
	al = bF
	am = bH
	an = bG
	goto p
F:
	d0 = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[45])))
	d1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(d1)+72))
	if cf == 0 {
		goto aD
	}
	d2 = m.T0[cf].(func(*base.Module, int32, int32) int32)(m, c, ce)
	a = m.M
	y = d2
aE:
	if y != 0 {
		goto aF
	}
	h = g
	k = x
	l = 786
	goto a
aG:
	bI = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bI {
		goto G
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bJ
	if bJ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	bK = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bK {
		goto H
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bL
	if bL != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
H:
	dJ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dK = m.G25
	if dJ != dK {
		goto aH
	}
	bM = *(*int32)(unsafe.Add(a, uint32(i)))
	if bM <= 1073741823 {
		goto aI
	}
	j = i
q:
	dM = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[47])))
	dN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(dN)+72))
	if bS == 0 {
		goto aJ
	}
	dO = m.T0[bS].(func(*base.Module, int32, int32) int32)(m, c, bR)
	a = m.M
	e = dO
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = e
	bT = 776
	if e == 0 {
		h = d
		k = j
		l = bT
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bU {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bU + 1
aL:
	dQ = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[45])))
	dR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(dR)+72))
	if bW == 0 {
		goto aM
	}
	dS = m.T0[bW].(func(*base.Module, int32, int32) int32)(m, c, bV)
	a = m.M
	w = dS
aN:
	if w != 0 {
		goto aO
	}
	cy = 0
	cz = 778
	goto B
aB:
	bt = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bt {
		goto I
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bu
	if bu != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
I:
	bv = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bv {
		goto J
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bw
	if bw != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
J:
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aI
	if bs == aI {
		g = d
		x = aI
		goto F
	}
	dB = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[46])))
	dC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	by = *(*int32)(unsafe.Add(a, uint32(dC)+72))
	if by == 0 {
		goto aP
	}
	dD = m.T0[by].(func(*base.Module, int32, int32) int32)(m, c, bx)
	a = m.M
	n = dD
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = n
	if n != 0 {
		goto aR
	}
	h = d
	k = 0
	l = 775
	goto a
aP:
	dE = m.Env.PyObject_GetAttr(m, c, bx)
	a = m.M
	n = dE
	goto aQ
aR:
	dF = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[45])))
	dG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(dG)+72))
	if bA == 0 {
		goto aS
	}
	dH = m.T0[bA].(func(*base.Module, int32, int32) int32)(m, c, bz)
	a = m.M
	v = dH
aT:
	bB = 775
	bC = 0
	if v != 0 {
		goto aU
	}
	ad = n
	ae = d
	af = bC
	ag = 0
	ah = bB
	goto l
aS:
	dI = m.Env.PyObject_GetAttr(m, c, bz)
	a = m.M
	v = dI
	goto aT
aU:
	i = Fn3360(m, n, v)
	a = m.M
	if i != 0 {
		goto aG
	}
	bD = n
	bE = v
	bF = bC
	bG = bB
	goto aC
K:
	if 1073741823 < aJ {
		j = ab
		goto q
	}
	bQ = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bQ
	if bQ != 0 {
		j = ab
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	j = ab
	goto q
aH:
	bO = m.Env.PyNumber_Long(m, i)
	a = m.M
	if bO != 0 {
		goto aV
	}
	bP = 0
	ao = i
	ap = d
	aq = bP
	ar = bP
	as = 775
	goto z
aI:
	bN = bM + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = bN
	aJ = bN
	ab = i
	goto K
aV:
	dL = *(*int32)(unsafe.Add(a, uint32(i)))
	aJ = dL
	ab = bO
	goto K
aJ:
	dP = m.Env.PyObject_GetAttr(m, c, bR)
	a = m.M
	e = dP
	goto aK
aM:
	dT = m.Env.PyObject_GetAttr(m, c, bV)
	a = m.M
	w = dT
	goto aN
aO:
	dU = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[46])))
	dV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(dV)+72))
	if bY == 0 {
		goto aW
	}
	dW = m.T0[bY].(func(*base.Module, int32, int32) int32)(m, c, bX)
	a = m.M
	F = dW
aX:
	if F != 0 {
		goto aY
	}
	cy = w
	cz = 779
	goto B
aW:
	dX = m.Env.PyObject_GetAttr(m, c, bX)
	a = m.M
	F = dX
	goto aX
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	bZ = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	ac = m.Env.PyObject_VectorcallMethod(m, dZ, b+64, int32(-2147483642), int32(0))
	a = m.M
	b0 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b0 {
		goto L
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b1
	if b1 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
L:
	b2 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < b2 {
		goto M
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = b3
	if b3 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
M:
	b4 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < b4 {
		goto N
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = b5
	if b5 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
N:
	b6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b6 {
		goto O
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b7
	if b7 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
O:
	b8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b8
	if ac == b8 {
		h = d
		k = j
		l = bT
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < b9 {
		goto P
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ca
	if ca != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
P:
	cb = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cb {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = cb + 1
aZ:
	cc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cc {
		goto Q
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cd
	if cd != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
Q:
	g = j
	x = j
	goto F
aD:
	d3 = m.Env.PyObject_GetAttr(m, c, ce)
	a = m.M
	y = d3
	goto aE
aF:
	r = Fn3359(m, y, g, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = r
	if r == 0 {
		cg = 0
		J = cg
		K = y
		L = g
		N = x
		O = cg
		P = 786
		goto o
	}
	ch = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ch {
		goto R
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ci
	if ci != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
R:
	d4 = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[45])))
	d5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(d5)+76))
	if ck == 0 {
		goto a0
	}
	d6 = m.T0[ck].(func(*base.Module, int32, int32, int32) int32)(m, c, cj, r)
	a = m.M
	cl = d6
a1:
	cm = 0
	if cm <= cl {
		goto a2
	}
	ad = r
	ae = g
	af = x
	ag = cm
	ah = 786
	goto l
a0:
	d7 = m.Env.PyObject_SetAttr(m, c, cj, r)
	a = m.M
	cl = d7
	goto a1
a2:
	cn = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cn {
		goto S
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = co
	if co != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
S:
	cp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cp {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cp + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g
	aK = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d9
	ea = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	H = m.Env.PyObject_VectorcallMethod(m, ea, b+64, int32(-2147483643), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = H
	cq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cq {
		goto T
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cr
	if cr != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
T:
	if H == 0 {
		h = g
		k = x
		l = 787
		goto a
	}
	cs = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cs {
		goto U
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ct
	if ct != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	cu = *(*int32)(unsafe.Add(a, uint32(g)))
	if !(cu <= 1073741823) {
		s = g
		t = x
		goto d
	}
	cv = cu + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = cv
	aO = cv
	at = g
	aP = g
	au = x
	goto y
aq:
	cw = m.G1
	Fn3161(m, cw+49606, aM, cw+811)
	a = m.M
	o = 0
	goto c
ap:
	eb = *(*int32)(unsafe.Add(a, uint32(h)))
	aO = eb
	at = 0
	aP = h
	au = k
	goto y
}
func Fn3868(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cX, b, au, cY, av, aw, a5, ax, a6, ay, a7, az, a8, cZ, a9, c0 int32
	var ba, c1, J, bb, aA, bc, c2, K, bd, aB, be, c3, bf, c4, bg, aC int32
	var c5, L, c6, c7, c8, N, bh, bi, q, O, bj, bk, P, bl, bm, bn int32
	var Q, bo, aD, aE, aF, aG, bp, c9, R, bq, aH, da, S, br, aI, db int32
	var bs, dc, bt, f, d, B, r, bu, bv, bw, aJ, dd, de, e, bx, by int32
	var s, df, bz, bA, bB, dg, dh, di, T, bC, bD, U, bE, bF, V, bG int32
	var bH, bI, t, dj, aK, i, dk, bJ, aL, bK, aM, bL, dl, j, k, l int32
	var dm, dn, aN, bM, do, dp, aO, u, v, W, aP, dq, dr, ds, X, bN int32
	var bO, bP, bQ, bR, bS, bT, bU, c, bV, bW, bX, bY, bZ, b0, b1, b2 int32
	var dt, du, dv, dw, aQ, dx, dy, dz, dA, Y, b3, b4, b5, dB, dC, dD int32
	var dE, aR, dF, dG, dH, dI, aS, b6, b7, C, Z, aa, ab, h, b8, dJ int32
	var aT, dK, D, b9, ca, dL, dM, dN, cb, g, aU, E, dO, dP, aV, aW int32
	var cc, cd, ce, cf, F, cg, w, ch, x, ci, cj, ck, cl, cm, cn, aX int32
	var y, co, cp, cq, cr, cs, ct, cu, cv, cw, ac, ad, cx, cy, ae, af int32
	var cz, cA, n, cB, cC, aY, aZ, ag, ah, ai, aj, ak, cD, a0, a1, a2 int32
	var a3, a4, al, am, an, ao, ap, cE, cF, o, z, A, p, cG, cH, cI int32
	var cJ, cK, cL, aq, cM, cN, ar, cO, cP, as, cQ, cR, at, cS, cT, G int32
	var cU, dQ, dR int64
	var dS, cV, H, dT, cW, I float64
	_, _, _ = c8, df, di
	cX = m.G0
	b = cX - 112
	m.G0 = b
	cU = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cU
	au = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cY
	dQ = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dR
	if l3 == 0 {
		goto z
	}
	av = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if av < 0 {
		goto j
	}
	if av == 0 {
		goto z
	}
	switch l2 {
	case 0:
		goto A
	case 1:
		goto B
	case 2:
		goto C
	case 3:
		goto D
	case 4:
		goto ad
	default:
	}
ae:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 33511
	df = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto af
	}
	bz = s + 4913
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bz
	if l2 < 1 {
		goto ah
	}
	bA = 4
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bA
	if l2 < 1 {
		goto aj
	}
	bB = s + 21592
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bB
	dg = m.G15
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = m.Env.PyErr_Format(m, dh, s+102398, b)
	a = m.M
b:
	T = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if T == 0 {
		goto k
	}
	bC = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bC {
		goto k
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bD
	if bD != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
k:
	U = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if U == 0 {
		goto l
	}
	bE = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bE {
		goto l
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bF
	if bF != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
l:
	V = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if V == 0 {
		goto m
	}
	bG = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bG {
		goto m
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bH
	if bH != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
m:
	bI = m.G1
	Fn3701(m, bI+33497, 511, bI+2189)
	a = m.M
	G = 0
c:
	m.G0 = b + 112
	return G
d:
	if o == 0 {
		goto n
	}
	cG = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cG {
		goto n
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cH
	if cH != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
n:
	cI = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cI {
		goto E
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cJ
	if cJ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
E:
	cK = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cK {
		goto F
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cL
	if cL != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
F:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aq == 0 {
		goto o
	}
	cM = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cM {
		goto o
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cN
	if cN != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
o:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ar == 0 {
		goto p
	}
	cO = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cO {
		goto p
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = cP
	if cP != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
p:
	as = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if as == 0 {
		goto q
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cQ {
		goto q
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cR
	if cR != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
q:
	at = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if at == 0 {
		G = p
		goto c
	}
	cS = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cS {
		G = p
		goto c
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = cT
	if cT != 0 {
		G = p
		goto c
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	G = p
	goto c
G:
	cE = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cE {
		o = al
		z = am
		A = an
		p = ao
		goto d
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cF
	if cF != 0 {
		o = al
		z = am
		A = an
		p = ao
		goto d
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	o = al
	z = am
	A = an
	p = ao
	goto d
H:
	if a4 == 0 {
		o = a0
		z = a1
		A = a2
		p = a3
		goto d
	}
	al = a0
	am = a1
	an = a2
	ao = a3
	ap = a4
	goto G
e:
	cD = m.G1
	Fn3701(m, cD+33497, ak, cD+2189)
	a = m.M
	a0 = ag
	a1 = ah
	a2 = ai
	a3 = 0
	a4 = aj
	goto H
al:
	t = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dj = *(*int32)(unsafe.Add(a, uint32(t)+92))
	aK = dj
am:
	i = *(*int32)(unsafe.Add(a, uint32(aK)))
	if i == 0 {
		goto an
	}
	dk = m.G5
	if i != dk {
		goto ao
	}
an:
	bJ = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	if bJ != 0 {
		aK = bJ
		goto am
	}
	aL = 0
	j = aL
	k = aL
	l = aL
ap:
	dm = m.G5
	if B != dm {
		goto aq
	}
	dn = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[55])))
	bM = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bM {
		c = aN
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bM + 1
	do = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[55])))
	c = dp
f:
	if k == 0 {
		goto r
	}
	bV = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bV {
		goto r
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bW
	if bW != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
r:
	if j == 0 {
		goto s
	}
	bX = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bX {
		goto s
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bY
	if bY != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	if l == 0 {
		goto t
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bZ {
		goto t
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b0
	if b0 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
t:
	b1 = Fn3869(m, e, c)
	a = m.M
	if 0 <= b1 {
		goto ar
	}
	aY = c
	aZ = 530
I:
	ag = aY
	ah = d
	ai = f
	aj = e
	ak = aZ
	goto e
g:
	r = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bu = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bu {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bu + 1
as:
	bv = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bv {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bv + 1
at:
	bw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bw {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bw + 1
au:
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aJ
	dd = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r
	e = m.Env.PyObject_VectorcallMethod(m, de, b+64, int32(-2147483647), aJ)
	a = m.M
	bx = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bx {
		goto J
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = by
	if by != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
J:
	if e != 0 {
		goto al
	}
	ag = aJ
	ah = d
	ai = f
	aj = 0
	ak = 525
	goto e
z:
	q = 0
	switch l2 + -1 {
	case 0:
		aD = q
		aE = q
		aF = q
		goto K
	case 1:
		bm = q
		bn = q
		goto L
	case 2:
		bk = q
		goto M
	case 3:
		goto av
	default:
		goto ae
	}
j:
	N = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if N == 0 {
		goto b
	}
	bh = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bh {
		goto b
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bi
	if bi != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto b
A:
	cZ = m.G1
	a9 = 0
	c0 = Fn3786(m, l3, l1+l2<<2, b+64, b+96, l2, av, cZ+33511, a9)
	a = m.M
	if c0 < a9 {
		goto j
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ba != 0 {
		aA = ba
		goto aw
	}
	c1 = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[57])))
	bb = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bb {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bb + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = J
	aA = J
aw:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bc != 0 {
		aB = bc
		goto ay
	}
	c2 = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[58])))
	bd = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bd {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bd + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = K
	aB = K
ay:
	be = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if be != 0 {
		aC = be
		goto aA
	}
	c3 = m.G5
	bf = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < bf {
		goto aB
	}
	c4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c4))) = bf + 1
aB:
	bg = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bg
	aC = bg
aA:
	if l2 != 0 {
		f = aB
		d = aA
		B = aC
		goto g
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if c5 != 0 {
		f = aB
		d = aA
		B = aC
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L + 33511
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = L + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L + 102944
	c6 = m.G15
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = m.Env.PyErr_Format(m, c7, L+102398, b+32)
	a = m.M
	goto j
B:
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	a8 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < a8 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = a8 + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = az
	goto A
C:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < a7 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = a7 + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ay
	goto B
D:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < a6 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = a6 + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ax
	goto C
ad:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < a5 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = a5 + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aw
	goto D
K:
	aG = *(*int32)(unsafe.Add(a, uint32(l1)))
	bp = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bp {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bp + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aG
	if aE != 0 {
		aH = aE
		goto aH
	}
	c9 = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[57])))
	bq = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bq {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bq + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = R
	aH = R
aH:
	if aD != 0 {
		aI = aD
		goto aJ
	}
	da = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[58])))
	br = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < br {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = br + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = S
	aI = S
aJ:
	if aF != 0 {
		f = aI
		d = aH
		B = aF
		goto g
	}
	db = m.G5
	bs = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < bs {
		goto aL
	}
	dc = m.G5
	*(*int32)(unsafe.Add(a, uint32(dc))) = bs + 1
aL:
	bt = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bt
	f = aI
	d = aH
	B = bt
	goto g
L:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bo {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = bo + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Q
	aD = bm
	aE = Q
	aF = bn
	goto K
M:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bl {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bl + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = P
	bm = P
	bn = bk
	goto L
av:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bj {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bj + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = O
	bk = O
	goto M
af:
	bz = s + 5666
	goto ag
ah:
	bA = 1
	goto ai
aj:
	bB = s + 102944
	goto ak
ao:
	bK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bK {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bK + 1
aP:
	aM = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bL {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bL + 1
aQ:
	dl = m.Env.PyException_GetTraceback(m, i)
	a = m.M
	j = i
	k = aM
	l = dl
	goto ap
N:
	aY = c
	aZ = 531
	goto I
O:
	ag = c
	ah = d
	ai = f
	aj = Y
	ak = 532
	goto e
P:
	h = Fn3828(m, ab, C)
	a = m.M
	if h == 0 {
		goto h
	}
	b8 = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[59])))
	aT = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[60])))
	dK = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, dJ, aT, dK)
	a = m.M
	if D == 0 {
		goto aR
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < b9 {
		g = D
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = b9 + 1
	g = D
Q:
	aU = 0
	E = Fn3827(m, Z, aa, aU)
	a = m.M
	if E == aU {
		ac = g
		ad = aU
		goto u
	}
	dO = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dP = m.G28
	if dO == dP {
		goto aS
	}
	F = g
	cg = -2147483647
	w = 0
	ch = b + 68
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w
	x = Fn3687(m, F, ch, cg)
	a = m.M
	if w == 0 {
		goto v
	}
	ci = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ci {
		goto v
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cj
	if cj != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
v:
	ck = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ck {
		goto R
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cl
	if cl != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
R:
	cm = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cm {
		goto S
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cn
	if cn != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
S:
	if x == 0 {
		goto w
	}
	aX = 0
	y = Fn3827(m, h, x, aX)
	a = m.M
	if y == aX {
		ac = aX
		ad = x
		goto u
	}
	co = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < co {
		goto T
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cp
	if cp != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
T:
	cq = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cq {
		goto U
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cr
	if cr != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
U:
	cs = 0
	ct = Fn3798(m, C, y, cs)
	a = m.M
	if ct != 0 {
		goto aU
	}
	ae = y
	af = cs
aV:
	cz = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cz {
		n = af
		goto x
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cA
	if cA != 0 {
		n = af
		goto x
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	n = af
x:
	if n == 0 {
		goto h
	}
	cB = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cB {
		goto h
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cC
	if cC != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
h:
	ag = aa
	ah = C
	ai = ab
	aj = Z
	ak = 534
	goto e
V:
	if Y == 0 {
		goto N
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b3 {
		goto W
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b4
	if b4 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
W:
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dB = m.G22
	dC = m.G1
	if b5 != dB {
		goto aW
	}
	dT = *(*float64)(unsafe.Add(a, uint32(c)+8))
	I = dT
i:
	dI = m.Env.PyFloat_FromDouble(m, base.F64_sub(float64(1), I))
	a = m.M
	aS = dI
aX:
	if aS == 0 {
		goto O
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b6 {
		goto X
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b7
	if b7 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
X:
	C = f
	Z = Y
	aa = aS
	ab = d
	goto P
a:
	dA = m.Env.PyFloat_FromDouble(m, base.F64_sub(float64(1), H))
	a = m.M
	Y = dA
	goto V
aY:
	Fn3797(m, t, k, j, l)
	a = m.M
	aY = 0
	aZ = 527
	goto I
aq:
	aO = 0
	u = Fn3828(m, B, d)
	a = m.M
	if u == aO {
		aP = aO
		goto Y
	}
	v = Fn3828(m, f, d)
	a = m.M
	if v == 0 {
		aP = aO
		goto Y
	}
	W = m.Env.PyNumber_TrueDivide(m, u, v)
	a = m.M
	if W != 0 {
		goto aZ
	}
	aP = v
Y:
	Fn3674(m, u)
	a = m.M
	Fn3674(m, aP)
	a = m.M
	dq = m.G53
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ds = Fn3803(m, t, dr)
	a = m.M
	if ds == 0 {
		goto aY
	}
	X = *(*int32)(unsafe.Add(a, uint32(t)+88))
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(t)+88)) = bN
	if X == bN {
		goto y
	}
	bO = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bO {
		goto y
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bP
	if bP != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
y:
	bQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bQ {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bQ + 1
a0:
	Fn3797(m, t, k, j, l)
	a = m.M
	a0 = 0
	a1 = d
	a2 = f
	a3 = d
	a4 = e
	goto H
aZ:
	bR = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bR {
		goto Z
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bS
	if bS != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
Z:
	bT = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bT {
		c = W
		goto f
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bU
	if bU != 0 {
		c = W
		goto f
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	c = W
	goto f
ar:
	if b1 == 0 {
		C = d
		Z = e
		aa = c
		ab = f
		goto P
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dt = m.G22
	du = m.G1
	if b2 == dt {
		dS = *(*float64)(unsafe.Add(a, uint32(e)+8))
		H = dS
		goto a
	}
	dv = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[58])))
	dw = m.G25
	if b2 != dw {
		goto a1
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aQ&1 != 0 {
		H = float64(0)
		goto a
	}
	if 15 < uint32(aQ) {
		goto a2
	}
	dx = *(*int32)(unsafe.Add(a, uint32(e)+12))
	H = base.F64_convert_i32_s(dx * (1 - aQ&2))
	goto a
a1:
	dz = m.Env.PyNumber_Subtract(m, dv, e)
	a = m.M
	Y = dz
	goto V
a2:
	cV = m.Env.PyLong_AsDouble(m, e)
	a = m.M
	if base.F64_ne(cV, float64(-1)) != 0 {
		H = cV
		goto a
	}
	dy = m.Env.PyErr_Occurred(m)
	a = m.M
	if dy == 0 {
		H = float64(-1)
		goto a
	}
	goto N
aW:
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[58])))
	dE = m.G25
	if b5 != dE {
		goto a3
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aR&1 != 0 {
		I = float64(0)
		goto i
	}
	if 15 < uint32(aR) {
		goto a4
	}
	dF = *(*int32)(unsafe.Add(a, uint32(c)+12))
	I = base.F64_convert_i32_s(dF * (1 - aR&2))
	goto i
a3:
	dH = m.Env.PyNumber_Subtract(m, dD, c)
	a = m.M
	aS = dH
	goto aX
a4:
	cW = m.Env.PyLong_AsDouble(m, c)
	a = m.M
	if base.F64_ne(cW, float64(-1)) != 0 {
		I = cW
		goto i
	}
	dG = m.Env.PyErr_Occurred(m)
	a = m.M
	if dG == 0 {
		I = float64(-1)
		goto i
	}
	goto O
u:
	cx = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cx {
		goto aa
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cy
	if cy != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aa:
	if ac == 0 {
		n = ad
		goto x
	}
	ae = ac
	af = ad
	goto aV
w:
	cw = 0
	ac = cw
	ad = cw
	goto u
aR:
	ca = m.Env.PyErr_Occurred(m)
	a = m.M
	if ca == 0 {
		goto a5
	}
	dL = m.G17
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = m.Env.PyErr_GivenExceptionMatches(m, ca, dM)
	a = m.M
	if dN == 0 {
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a5:
	cb = Fn3704(m, aT)
	a = m.M
	if cb == 0 {
		goto w
	}
	g = cb
	goto Q
aS:
	aV = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cc = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < cc {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = cc + 1
a6:
	cd = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < cd {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = cd + 1
a7:
	ce = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ce {
		goto ab
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cf
	if cf != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ab:
	F = aV
	cg = 2
	w = aW
	ch = b + 64
	goto aT
aU:
	cu = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cu {
		goto ac
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cv
	if cv != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ac:
	al = aa
	am = C
	an = ab
	ao = ct
	ap = Z
	goto G
}
func Fn3909(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aM, cW, b, cX, az, aA, aN, cY, aO, cZ, w, V, c0, c1, c2, W int32
	var aP, aB, X, c3, c4, e, aQ, c5, aR, c6, aS, c7, Y, c8, c9, da int32
	var aT, aU, db, x, aC, dc, y, aV, dd, de, c, aW, aX, aY, aZ, a0 int32
	var a1, a2, a3, a4, a5, a6, Z, df, dg, d, a7, a8, dh, a9, di, ba int32
	var dj, dk, h, aD, l, bb, dl, dm, dn, bc, do, dp, dq, dr, bd, ds int32
	var be, aE, dt, du, bf, dv, dw, dx, dy, bg, aa, bh, bi, bj, bk, bl int32
	var bm, dz, bn, dA, bo, dB, dC, f, ab, g, bp, dD, dE, dF, dG, bq int32
	var br, dH, dI, dJ, D, bs, dK, dL, dM, dN, bt, dO, bu, aF, dP, dQ int32
	var bv, dR, dS, dT, dU, bw, ac, bx, by, bz, bA, bB, bC, dV, bD, dW int32
	var bE, dX, dY, o, ad, n, dZ, d0, d1, d2, bF, d3, d4, d5, bG, d6 int32
	var d7, d8, d9, ea, ae, bH, bI, bJ, bK, bL, bM, bN, eb, bO, ec, bP int32
	var ed, ee, z, ef, af, eg, eh, ei, A, bQ, ej, ek, ag, bR, bS, bT int32
	var bU, bV, bW, bX, bY, bZ, ah, el, em, en, B, b0, eo, ep, ai, b1 int32
	var b2, b3, b4, b5, aG, aH, aI, aJ, aK, aj, ak, al, am, an, b6, b7 int32
	var Q, R, S, T, b8, b9, ca, cb, cc, cd, ce, cf, eq, er, C, cg int32
	var ch, ci, cj, es, et, aL, ck, cl, ao, cm, i, j, k, cn, co, cp int32
	var cq, cr, cs, ct, cu, cv, p, q, r, s, t, u, cw, cx, cy, cz int32
	var cA, cB, cC, cD, E, F, G, H, I, ap, aq, ar, as, at, cE, cF int32
	var au, av, aw, ax, cG, J, K, cH, cI, cJ, cK, L, N, O, P, cL int32
	var cM, cN, cO, cP, cQ, cR, cS, v, ay, cT, cU, cV, U int32
	var eu int64
	_, _ = c2, da
	aM = 0
	cW = m.G0
	b = cW - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aM
	cX = m.G1
	eu = *(*int64)(unsafe.Add(a, uint32(cX)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eu
	if l3 == aM {
		goto n
	}
	az = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if az < 0 {
		goto c
	}
	if az == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto T
	default:
	}
U:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	Y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Y + 17153
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Y + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Y + 102944
	c8 = m.G15
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = m.Env.PyErr_Format(m, c9, Y+102398, b)
	a = m.M
c:
	cV = m.G1
	Fn3701(m, cV+17146, 1020, cV+2189)
	a = m.M
	U = 0
g:
	m.G0 = b + 96
	return U
e:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ay == 0 {
		U = v
		goto g
	}
	cT = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < cT {
		U = v
		goto g
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = cU
	if cU != 0 {
		U = v
		goto g
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	U = v
	goto g
i:
	cL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cL {
		goto p
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cM
	if cM != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	if L == 0 {
		goto j
	}
	cN = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cN {
		goto j
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cO
	if cO != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
j:
	if N == 0 {
		goto k
	}
	cP = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cP {
		goto k
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cQ
	if cQ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
k:
	if P == 0 {
		v = O
		goto e
	}
	cR = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cR {
		v = O
		goto e
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cS
	if cS != 0 {
		v = O
		goto e
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	v = O
	goto e
q:
	L = cI
	N = cJ
	O = 0
	P = cK
	goto i
d:
	cH = m.G1
	Fn3701(m, cH+17146, J, cH+2189)
	a = m.M
	cI = c
	cJ = d
	cK = K
	goto q
h:
	cG = m.G1
	Fn3701(m, cG+17146, ax, cG+2189)
	a = m.M
	cI = au
	cJ = av
	cK = aw
	goto q
r:
	cE = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cE {
		au = ap
		av = aq
		aw = as
		ax = at
		goto h
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = cF
	if cF != 0 {
		au = ap
		av = aq
		aw = as
		ax = at
		goto h
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	au = ap
	av = aq
	aw = as
	ax = at
	goto h
f:
	if G == 0 {
		au = E
		av = F
		aw = H
		ax = I
		goto h
	}
	ap = E
	aq = F
	ar = G
	as = H
	at = I
	goto r
s:
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
	E = cy
	F = cA
	G = cB
	H = cC
	I = cD
	goto f
b:
	cw = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cw {
		E = p
		F = r
		G = s
		H = t
		I = u
		goto f
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cx
	if cx != 0 {
		E = p
		F = r
		G = s
		H = t
		I = u
		goto f
	}
	cy = p
	cz = q
	cA = r
	cB = s
	cC = t
	cD = u
	goto s
t:
	cu = m.G1
	Fn3701(m, cu+17146, ct, cu+2189)
	a = m.M
	cv = 0
	L = cr
	N = cs
	O = cv
	P = cv
	goto i
V:
	cq = m.G1
	Fn3701(m, cq+17146, 1021, cq+2189)
	a = m.M
	v = X
	goto e
u:
	if x != 0 {
		goto W
	}
	aC = 0
	aj = aC
	ak = aC
	al = aC
	am = e
	an = 1023
X:
	b6 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < b6 {
		Q = aj
		R = ak
		S = al
		T = an
		goto l
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = b7
	if b7 != 0 {
		Q = aj
		R = ak
		S = al
		T = an
		goto l
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	Q = aj
	R = ak
	S = al
	T = an
l:
	if R == 0 {
		cr = Q
		cs = S
		ct = T
		goto t
	}
	b8 = Q
	b9 = R
	ca = S
	cb = T
Y:
	cc = 0
	p = b8
	q = b9
	r = ca
	s = cc
	t = cc
	u = cb
	goto b
Z:
	db = m.Env.PyObject_GetAttr(m, e, aR)
	a = m.M
	x = db
	goto u
aa:
	if w == 0 {
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aT {
		goto c
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aU
	if aU != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto c
m:
	X = 0
	c3 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[62])))
	e = Fn3683(m, c4, X, X)
	a = m.M
	if e == X {
		goto V
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aQ {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aQ + 1
ab:
	c5 = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[63])))
	c6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(c6)+72))
	if aS == 0 {
		goto Z
	}
	c7 = m.T0[aS].(func(*base.Module, int32, int32) int32)(m, e, aR)
	a = m.M
	x = c7
	goto u
n:
	if l2 != 1 {
		goto U
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	aP = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aP {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aP + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = W
	aB = W
	goto m
o:
	cY = m.G1
	aO = 0
	cZ = Fn3786(m, l3, l1+l2<<2, b+64, b+60, l2, az, cY+17153, aO)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if cZ < aO {
		goto aa
	}
	if l2 != 0 {
		aB = w
		goto m
	}
	if w != 0 {
		aB = w
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = V + 17153
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = V + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = V + 102944
	c0 = m.G15
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = m.Env.PyErr_Format(m, c1, V+102398, b+32)
	a = m.M
	goto c
T:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)))
	aN = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < aN {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = aN + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aA
	goto o
a:
	cn = *(*int32)(unsafe.Add(a, uint32(i)))
	if cn <= 1073741823 {
		goto ae
	}
	E = c
	F = d
	G = j
	H = 0
	I = k
	goto f
af:
	i = z
	j = d
	k = 1034
	goto a
ag:
	cd = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cd {
		goto v
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ce
	if ce != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
v:
	cf = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cf {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cf + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aB
	eq = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	C = m.Env.PyObject_VectorcallMethod(m, er, b+64, int32(-2147483646), int32(0))
	a = m.M
	cg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cg {
		goto w
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ch
	if ch != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	if C != 0 {
		goto ai
	}
	J = 1043
	K = 0
	goto d
W:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	dc = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[64])))
	if y != 0 {
		goto aj
	}
	a3 = x
	a4 = e
ak:
	a5 = 0
	aG = a5
	aH = a3
	aI = a5
	aJ = a4
	aK = 1022
al:
	if aJ == 0 {
		Q = aG
		R = aH
		S = aI
		T = aK
		goto l
	}
	aj = aG
	ak = aH
	al = aI
	am = aJ
	an = aK
	goto X
am:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a6 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a6 + 1
an:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Z
	df = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	d = m.Env.PyObject_VectorcallMethod(m, dg, b+64, int32(-2147483647), Z)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a7 {
		goto x
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a8
	if a8 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	if d != 0 {
		goto ao
	}
	J = 1024
	K = Z
	goto d
aj:
	aV = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aV {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aV + 1
ap:
	dd = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[65])))
	c = m.Env.PyObject_VectorcallMethod(m, de, b+64, int32(-2147483647), y)
	a = m.M
	aW = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aW {
		goto y
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aX
	if aX != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	aY = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aY {
		goto z
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aZ
	if aZ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
z:
	a0 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a0 {
		goto A
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a1
	if a1 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
A:
	if c != 0 {
		goto am
	}
	a2 = 0
	a3 = a2
	a4 = a2
	goto ak
ao:
	dh = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[67])))
	di = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(di)+72))
	if ba == 0 {
		goto aq
	}
	dj = m.T0[ba].(func(*base.Module, int32, int32) int32)(m, d, a9)
	a = m.M
	h = dj
ar:
	if h != 0 {
		goto as
	}
	J = 1025
	K = Z
	goto d
aq:
	dk = m.Env.PyObject_GetAttr(m, d, a9)
	a = m.M
	h = dk
	goto ar
as:
	aD = 1026
	l = m.Env.PyDict_New(m)
	a = m.M
	if l == 0 {
		i = h
		j = 0
		k = aD
		goto a
	}
	bb = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[68])))
	dm = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[69])))
	dn = m.Env.PyDict_SetItem(m, l, dl, dm)
	a = m.M
	if dn < 0 {
		i = h
		j = l
		k = aD
		goto a
	}
	bc = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[70])))
	dp = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[71])))
	dq = m.Env.PyDict_SetItem(m, l, do, dp)
	a = m.M
	if dq < 0 {
		i = h
		j = l
		k = aD
		goto a
	}
	dr = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[73])))
	ds = *(*int32)(unsafe.Add(a, uint32(h)+4))
	be = *(*int32)(unsafe.Add(a, uint32(ds)+64))
	if be == 0 {
		goto at
	}
	aE = 1025
	dt = m.G1
	du = m.Env.Py_EnterRecursiveCall(m, dt+10679)
	a = m.M
	if du != 0 {
		i = h
		j = l
		k = aE
		goto a
	}
	bf = m.T0[be].(func(*base.Module, int32, int32, int32) int32)(m, h, bd, l)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bf != 0 {
		aa = bf
		goto B
	}
	dv = m.Env.PyErr_Occurred(m)
	a = m.M
	if dv != 0 {
		i = h
		j = l
		k = aE
		goto a
	}
	dw = m.G1
	dx = m.G16
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	m.Env.PyErr_SetString(m, dy, dw+42561)
	a = m.M
	i = h
	j = l
	k = aE
	goto a
B:
	bh = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bh {
		goto C
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bi
	if bi != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
C:
	bj = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bj {
		goto D
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bk
	if bk != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
D:
	bl = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bl {
		goto E
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bm
	if bm != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
E:
	dz = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[67])))
	dA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(dA)+72))
	if bo == 0 {
		goto au
	}
	dB = m.T0[bo].(func(*base.Module, int32, int32) int32)(m, d, bn)
	a = m.M
	f = dB
av:
	if f != 0 {
		goto aw
	}
	J = 1028
	K = 0
	goto d
at:
	bg = m.Env.PyObject_Call(m, h, bd, l)
	a = m.M
	if bg != 0 {
		aa = bg
		goto B
	}
	i = h
	j = l
	k = 1025
	goto a
au:
	dC = m.Env.PyObject_GetAttr(m, d, bn)
	a = m.M
	f = dC
	goto av
aw:
	ab = 1029
	g = m.Env.PyDict_New(m)
	a = m.M
	if g == 0 {
		b8 = c
		b9 = f
		ca = d
		cb = ab
		goto Y
	}
	bp = 0
	dD = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[74])))
	dF = m.G25
	dG = m.Env.PyDict_SetItem(m, g, dE, dF)
	a = m.M
	if dG < bp {
		p = c
		q = f
		r = d
		s = g
		t = bp
		u = ab
		goto b
	}
	bq = 0
	br = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[75])))
	dI = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[76])))
	dJ = m.Env.PyDict_SetItem(m, g, dH, dI)
	a = m.M
	if dJ < bq {
		p = c
		q = f
		r = d
		s = g
		t = bq
		u = ab
		goto b
	}
	D = 0
	bs = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[70])))
	dL = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[77])))
	dM = m.Env.PyDict_SetItem(m, g, dK, dL)
	a = m.M
	if dM < D {
		p = c
		q = f
		r = d
		s = g
		t = D
		u = ab
		goto b
	}
	dN = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[78])))
	dO = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(dO)+64))
	if bu == 0 {
		goto ax
	}
	aF = 1028
	dP = m.G1
	dQ = m.Env.Py_EnterRecursiveCall(m, dP+10679)
	a = m.M
	if dQ != 0 {
		p = c
		q = f
		r = d
		s = g
		t = D
		u = aF
		goto b
	}
	bv = m.T0[bu].(func(*base.Module, int32, int32, int32) int32)(m, f, bt, g)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bv != 0 {
		ac = bv
		goto F
	}
	dR = m.Env.PyErr_Occurred(m)
	a = m.M
	if dR != 0 {
		p = c
		q = f
		r = d
		s = g
		t = D
		u = aF
		goto b
	}
	dS = m.G1
	dT = m.G16
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	m.Env.PyErr_SetString(m, dU, dS+42561)
	a = m.M
	p = c
	q = f
	r = d
	s = g
	t = D
	u = aF
	goto b
F:
	bx = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bx {
		goto G
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = by
	if by != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
G:
	bz = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bz {
		goto H
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bA
	if bA != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
H:
	bB = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bB {
		goto I
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bC
	if bC != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
I:
	dV = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[67])))
	dW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(dW)+72))
	if bE == 0 {
		goto ay
	}
	dX = m.T0[bE].(func(*base.Module, int32, int32) int32)(m, d, bD)
	a = m.M
	o = dX
az:
	if o != 0 {
		goto aA
	}
	J = 1031
	K = 0
	goto d
ax:
	bw = m.Env.PyObject_Call(m, f, bt, g)
	a = m.M
	if bw != 0 {
		ac = bw
		goto F
	}
	p = c
	q = f
	r = d
	s = g
	t = D
	u = 1028
	goto b
ay:
	dY = m.Env.PyObject_GetAttr(m, d, bD)
	a = m.M
	o = dY
	goto az
aA:
	ad = 1032
	n = m.Env.PyDict_New(m)
	a = m.M
	if n == 0 {
		i = o
		j = 0
		k = ad
		goto a
	}
	dZ = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[74])))
	d1 = m.G22
	d2 = m.Env.PyDict_SetItem(m, n, d0, d1)
	a = m.M
	if d2 < 0 {
		i = o
		j = n
		k = ad
		goto a
	}
	bF = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[75])))
	d4 = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[76])))
	d5 = m.Env.PyDict_SetItem(m, n, d3, d4)
	a = m.M
	if d5 < 0 {
		i = o
		j = n
		k = ad
		goto a
	}
	bG = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[70])))
	d7 = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[79])))
	d8 = m.Env.PyDict_SetItem(m, n, d6, d7)
	a = m.M
	if d8 < 0 {
		i = o
		j = n
		k = ad
		goto a
	}
	d9 = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[80])))
	ae = Fn3735(m, o, ea, n)
	a = m.M
	if ae == 0 {
		i = o
		j = n
		k = 1031
		goto a
	}
	bH = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bH {
		goto J
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bI
	if bI != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
J:
	bJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bJ {
		goto K
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bK
	if bK != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
K:
	bL = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bL {
		goto L
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = bM
	if bM != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
L:
	bN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bN {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bN + 1
aB:
	eb = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[81])))
	ec = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(ec)+72))
	if bP == 0 {
		goto aC
	}
	ed = m.T0[bP].(func(*base.Module, int32, int32) int32)(m, e, bO)
	a = m.M
	z = ed
aD:
	if z != 0 {
		goto aE
	}
	ap = c
	aq = d
	ar = d
	as = 0
	at = 1036
	goto r
aC:
	ee = m.Env.PyObject_GetAttr(m, e, bO)
	a = m.M
	z = ee
	goto aD
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	ef = m.G25
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ef
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z
	af = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eg
	eh = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eh
	ei = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ei
	A = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[85])))
	if A == 0 {
		goto af
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bQ {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bQ + 1
aF:
	ej = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[67])))
	ag = m.Env.PyObject_VectorcallMethod(m, ek, b+64, int32(-2147483646), A)
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bR {
		goto M
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bS
	if bS != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
M:
	bT = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bT {
		goto N
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bU
	if bU != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
N:
	bV = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bV {
		goto O
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bW
	if bW != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
O:
	if ag == 0 {
		cr = c
		cs = d
		ct = 1034
		goto t
	}
	bX = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bX {
		goto P
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = bY
	if bY != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
P:
	bZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bZ {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bZ + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ah = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = el
	em = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = em
	en = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = en
	B = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[89])))
	if B == 0 {
		b5 = c
		goto aH
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < b0 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = b0 + 1
aI:
	eo = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[67])))
	ai = m.Env.PyObject_VectorcallMethod(m, ep, b+64, int32(-2147483646), B)
	a = m.M
	b1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b1 {
		goto Q
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b2
	if b2 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Q:
	b3 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < b3 {
		goto R
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = b4
	if b4 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
R:
	if ai != 0 {
		goto ag
	}
	b5 = 0
aH:
	aG = c
	aH = 0
	aI = d
	aJ = b5
	aK = 1037
	goto al
ai:
	ci = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ci {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ci + 1
aJ:
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cj
	es = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aL = m.Env.PyObject_VectorcallMethod(m, et, b+64, int32(-2147483647), cj)
	a = m.M
	ck = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ck {
		goto S
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cl
	if cl != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
S:
	if aL == 0 {
		J = 1044
		K = C
		goto d
	}
	ao = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if ao == 0 {
		p = c
		q = aL
		r = d
		s = 0
		t = C
		u = 1044
		goto b
	}
	cm = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cm {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = cm + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(ao)+20)) = aL
	*(*int32)(unsafe.Add(a, uint32(ao)+16)) = C
	L = c
	N = d
	O = ao
	P = C
	goto i
ae:
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = co
	cp = 0
	if co != 0 {
		E = c
		F = d
		G = j
		H = cp
		I = k
		goto f
	}
	cy = c
	cz = i
	cA = d
	cB = j
	cC = cp
	cD = k
	goto s
}
func Fn4366(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ai, cG, b, ay, aj, ak, az, al, aA, am, aB, cH, cI, aC, cJ, aD int32
	var cK, aE, N, cL, an, cM, O, aF, ao, ap, aG, aq, aH, cN, aI, cO int32
	var aJ, z, cP, aK, aL, cQ, cR, cS, n, i, aM, c, cT, cU, aN, cV int32
	var ar, cW, A, aO, aP, cX, cY, cZ, aQ, j, c0, c1, as, at, aR, aS int32
	var aT, aU, B, t, aV, aW, aX, aY, aZ, a0, a1, a2, a3, d, c2, a4 int32
	var c3, a5, c4, c5, g, a6, c6, a7, c7, a8, c8, c9, u, au, a9, da int32
	var ba, db, bb, dc, dd, C, de, bc, df, bd, dg, dh, P, l, di, dj int32
	var Q, be, bf, bg, bh, bi, bj, bk, bl, dk, bm, dl, bn, dm, dn, bo int32
	var do, bp, dp, bq, dq, dr, br, bs, bt, bu, ds, bv, dt, du, bw, dv int32
	var bx, dw, by, dx, dy, h, bz, dz, dA, dB, dC, bA, bB, bC, bD, dD int32
	var dE, R, dF, bE, dG, dH, k, bF, dI, S, dJ, dK, dL, bG, v, bH int32
	var bI, dM, dN, D, bJ, bK, dO, dP, T, bL, bM, bN, bO, dQ, bP, dR int32
	var dS, o, dT, bQ, U, dU, dV, dW, bR, w, bS, bT, dX, dY, E, bU int32
	var bV, dZ, d0, V, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7 int32
	var b8, b9, av, ca, cb, cc, cd, ce, x, F, G, H, I, J, cf, cg int32
	var W, X, Y, Z, aa, ch, ci, p, q, r, s, cj, ck, cl, cm, cn int32
	var co, aw, ax, e, f, cp, y, K, cq, cr, ab, cs, ct, ac, cu, cv int32
	var ad, cw, cx, cy, ae, d1, d2, d3, af, cz, cA, ag, cB, cC, ah, cD int32
	var cE, cF, L int32
	var d4, d5 int64
	_, _, _ = cP, cS, d3
	ai = 0
	cG = m.G0
	b = cG - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	ay = m.G1
	d4 = *(*int64)(unsafe.Add(a, uint32(ay)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(ay)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d5
	if l3 == ai {
		goto p
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aj < 0 {
		goto f
	}
	if aj == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto r
	case 2:
		goto s
	case 3:
		goto U
	default:
	}
V:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 61843
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 21592
	cP = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto W
	}
	aK = z + 4913
X:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aK
	if l2 < 2 {
		goto Y
	}
	aL = 3
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aL
	cQ = m.G15
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = m.Env.PyErr_Format(m, cR, z+102398, b)
	a = m.M
d:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ag == 0 {
		goto g
	}
	cB = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cB {
		goto g
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cC
	if cC != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
g:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ah == 0 {
		goto h
	}
	cD = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cD {
		goto h
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cE
	if cE != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
h:
	cF = m.G1
	Fn4278(m, cF+61831, 76, cF+752)
	a = m.M
	L = 0
e:
	m.G0 = b + 96
	return L
f:
	af = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if af == 0 {
		goto d
	}
	cz = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cz {
		goto d
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cA
	if cA != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	goto d
t:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = cy
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ae = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ae + 61843
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ae + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ae + 21592
	d1 = m.G15
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = m.Env.PyErr_Format(m, d2, ae+102398, b+32)
	a = m.M
	goto f
c:
	i = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aM = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aM {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aM + 1
aa:
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	cT = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(cT)+87)))
	if cU&16 == 0 {
		d = i
		goto u
	}
	aN = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[100])))
	ar = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[101])))
	cW = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, cV, ar, cW)
	a = m.M
	if A == 0 {
		goto ab
	}
	aO = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aO {
		j = A
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aO + 1
	j = A
v:
	c0 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c1 = m.G28
	if c0 == c1 {
		goto ac
	}
	B = j
	t = 0
	aV = b + 68
	aW = -2147483647
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t
	aX = Fn4270(m, B, aV, aW)
	a = m.M
	if t == 0 {
		goto i
	}
	aY = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aY {
		goto i
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aZ
	if aZ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
i:
	a0 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a0 {
		goto w
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a1
	if a1 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
w:
	if aX != 0 {
		goto ae
	}
	e = i
	f = 79
a:
	cp = m.G1
	Fn4278(m, cp+61831, f, cp+752)
	a = m.M
	y = 0
	K = e
x:
	cq = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cq {
		goto y
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cr
	if cr != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
y:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ab == 0 {
		goto j
	}
	cs = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cs {
		goto j
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ct
	if ct != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
j:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ac == 0 {
		goto k
	}
	cu = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cu {
		goto k
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cv
	if cv != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
k:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ad == 0 {
		L = y
		goto e
	}
	cw = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cw {
		L = y
		goto e
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cx
	if cx != 0 {
		L = y
		goto e
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	L = y
	goto e
p:
	switch l2 + -2 {
	case 0:
		ao = ai
		goto z
	case 1:
		goto af
	default:
		goto V
	}
q:
	cH = m.G1
	cI = Fn4357(m, l3, l1+l2<<2, b+64, b+80, l2, aj, cH+61843)
	a = m.M
	if cI < 0 {
		goto f
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aC != 0 {
		N = aC
		goto ag
	}
	cJ = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < aD {
		goto ah
	}
	cK = m.G5
	*(*int32)(unsafe.Add(a, uint32(cK))) = aD + 1
ah:
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aE
	N = aE
ag:
	if 1 < uint32(l2) {
		n = N
		goto c
	}
	cL = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if cL == 0 {
		cy = l2
		goto t
	}
	an = l2 + 1
	if an == 2 {
		n = N
		goto c
	}
	cM = *(*int32)(unsafe.Add(a, uint32(b+80+an<<2)))
	if cM == 0 {
		cy = an
		goto t
	}
	n = N
	goto c
r:
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	aB = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aB {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aB + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = am
	goto q
s:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aA {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aA + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = al
	goto r
U:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	az = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < az {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = az + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ak
	goto s
z:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aG {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aG + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	aH = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aH {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aH + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aq
	if ao != 0 {
		n = ao
		goto c
	}
	cN = m.G5
	aI = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < aI {
		goto an
	}
	cO = m.G5
	*(*int32)(unsafe.Add(a, uint32(cO))) = aI + 1
an:
	aJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aJ
	n = aJ
	goto c
af:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aF {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aF + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = O
	ao = O
	goto z
W:
	aK = z + 5666
	goto X
Y:
	aL = 2
	goto Z
u:
	c2 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[93])))
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(c3)+72))
	if a5 == 0 {
		goto ap
	}
	c4 = m.T0[a5].(func(*base.Module, int32, int32) int32)(m, c, a4)
	a = m.M
	g = c4
aq:
	if g != 0 {
		goto ar
	}
	e = d
	f = 80
	goto a
ab:
	aP = m.Env.PyErr_Occurred(m)
	a = m.M
	if aP == 0 {
		goto A
	}
	cX = m.G17
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = m.Env.PyErr_GivenExceptionMatches(m, aP, cY)
	a = m.M
	if cZ != 0 {
		goto as
	}
	e = i
	f = 79
	goto a
A:
	aQ = Fn4287(m, ar)
	a = m.M
	if aQ != 0 {
		j = aQ
		goto v
	}
	e = i
	f = 79
	goto a
as:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto A
ac:
	as = *(*int32)(unsafe.Add(a, uint32(j)+8))
	at = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < aR {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = aR + 1
at:
	aS = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aS {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aS + 1
au:
	aT = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aT {
		goto B
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aU
	if aU != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
B:
	B = as
	t = at
	aV = b + 64
	aW = 2
	goto ad
ae:
	a2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a2 {
		goto C
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a3
	if a3 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
C:
	d = aX
	goto u
ap:
	c5 = m.Env.PyObject_GetAttr(m, c, a4)
	a = m.M
	g = c5
	goto aq
ar:
	a6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a6 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = a6 + 1
av:
	c6 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[94])))
	c7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(c7)+72))
	if a8 == 0 {
		goto aw
	}
	c8 = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, c, a7)
	a = m.M
	u = c8
ax:
	au = 80
	a9 = 0
	if u != 0 {
		goto ay
	}
	ce = 0
az:
	x = g
	F = g
	G = a9
	H = au
	I = ce
	J = 0
l:
	cf = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cf {
		goto D
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cg
	if cg != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
D:
	if F == 0 {
		p = G
		q = H
		r = I
		s = J
		goto m
	}
	W = F
	X = G
	Y = H
	Z = I
	aa = J
aA:
	ch = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ch {
		p = X
		q = Y
		r = Z
		s = aa
		goto m
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ci
	if ci != 0 {
		p = X
		q = Y
		r = Z
		s = aa
		goto m
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	p = X
	q = Y
	r = Z
	s = aa
m:
	if r == 0 {
		goto n
	}
	cj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cj {
		goto n
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ck
	if ck != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
n:
	if s == 0 {
		goto o
	}
	cl = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cl {
		goto o
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cm
	if cm != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
o:
	if p == 0 {
		e = d
		f = q
		goto a
	}
	cn = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cn {
		e = d
		f = q
		goto a
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = co
	if co != 0 {
		e = d
		f = q
		goto a
	}
	aw = p
	ax = q
E:
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	e = d
	f = ax
	goto a
aw:
	c9 = m.Env.PyObject_GetAttr(m, c, a7)
	a = m.M
	u = c9
	goto ax
ay:
	da = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[95])))
	db = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(db)+72))
	if bb == 0 {
		goto aB
	}
	dc = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, c, ba)
	a = m.M
	C = dc
aC:
	if C != 0 {
		goto aD
	}
	ce = u
	goto az
aB:
	dd = m.Env.PyObject_GetAttr(m, c, ba)
	a = m.M
	C = dd
	goto aC
aD:
	de = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[96])))
	df = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(df)+72))
	if bd == 0 {
		goto aE
	}
	dg = m.T0[bd].(func(*base.Module, int32, int32) int32)(m, c, bc)
	a = m.M
	P = dg
aF:
	if P != 0 {
		goto aG
	}
	x = g
	F = g
	G = a9
	H = au
	I = u
	J = C
	goto l
aE:
	dh = m.Env.PyObject_GetAttr(m, c, bc)
	a = m.M
	P = dh
	goto aF
aG:
	l = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if l == 0 {
		x = g
		F = g
		G = P
		H = au
		I = u
		J = C
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = P
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	di = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	Q = m.Env.PyObject_VectorcallMethod(m, dj, b+64, int32(-2147483646), int32(0))
	a = m.M
	be = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < be {
		goto F
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bf
	if bf != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
F:
	bg = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bg {
		goto G
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bh
	if bh != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
G:
	bi = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bi {
		goto H
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bj
	if bj != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
H:
	if Q == 0 {
		e = d
		f = 80
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bk {
		goto I
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bl
	if bl != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
I:
	dk = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[94])))
	dl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(dl)+76))
	if bn == 0 {
		goto aH
	}
	dm = m.T0[bn].(func(*base.Module, int32, int32, int32) int32)(m, c, bm, n)
	a = m.M
	bo = dm
aI:
	if 0 <= bo {
		goto aJ
	}
	e = d
	f = 81
	goto a
aH:
	dn = m.Env.PyObject_SetAttr(m, c, bm, n)
	a = m.M
	bo = dn
	goto aI
aJ:
	do = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[95])))
	dp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(dp)+76))
	if bq == 0 {
		goto aK
	}
	dq = m.T0[bq].(func(*base.Module, int32, int32, int32) int32)(m, c, bp, d)
	a = m.M
	br = dq
aL:
	if 0 <= br {
		goto aM
	}
	e = d
	f = 82
	goto a
aK:
	dr = m.Env.PyObject_SetAttr(m, c, bp, d)
	a = m.M
	br = dr
	goto aL
aM:
	bs = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[98])))
	bu = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[96])))
	ds = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(ds)+76))
	if bv == 0 {
		goto aN
	}
	dt = m.T0[bv].(func(*base.Module, int32, int32, int32) int32)(m, c, bu, bt)
	a = m.M
	bw = dt
aO:
	if 0 <= bw {
		goto aP
	}
	e = d
	f = 83
	goto a
aN:
	du = m.Env.PyObject_SetAttr(m, c, bu, bt)
	a = m.M
	bw = du
	goto aO
aP:
	dv = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[99])))
	dw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	by = *(*int32)(unsafe.Add(a, uint32(dw)+72))
	if by == 0 {
		goto aQ
	}
	dx = m.T0[by].(func(*base.Module, int32, int32) int32)(m, c, bx)
	a = m.M
	h = dx
aR:
	bz = 84
	if h == 0 {
		e = d
		f = bz
		goto a
	}
	dz = m.G23
	if h == dz {
		goto J
	}
	dA = m.G24
	if h == dA {
		goto J
	}
	dB = m.G5
	if h != dB {
		goto aS
	}
J:
	dC = m.G23
	bB = base.B2i32(h == dC)
aT:
	bC = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bC {
		goto K
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bD
	if bD != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
K:
	if bB == 0 {
		goto b
	}
	dD = m.G5
	dE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	R = *(*int32)(unsafe.Add(a, uint32(dE)+72))
	if n == dD {
		goto aU
	}
	dF = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[94])))
	if R == 0 {
		goto aV
	}
	dG = m.T0[R].(func(*base.Module, int32, int32) int32)(m, c, bE)
	a = m.M
	k = dG
aW:
	bF = 86
	if k == 0 {
		e = d
		f = bF
		goto a
	}
	dI = m.G1
	S = m.Env.PyObject_Str(m, k)
	a = m.M
	if S == 0 {
		goto L
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[102])))
	dK = *(*int32)(unsafe.Add(a, uint32(S)+4))
	dL = m.G11
	if dK == dL {
		v = S
		goto aX
	}
	bG = Fn4367(m, S, dJ)
	a = m.M
	if bG == 0 {
		goto L
	}
	v = bG
aX:
	bH = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bH {
		goto M
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bI
	if bI != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
M:
	dM = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[103])))
	D = m.Env.PyUnicode_Concat(m, dN, v)
	a = m.M
	if D != 0 {
		goto aY
	}
	ca = v
	cb = 0
	cc = 86
aZ:
	cd = 0
	W = ca
	X = cb
	Y = cc
	Z = cd
	aa = cd
	goto aA
aQ:
	dy = m.Env.PyObject_GetAttr(m, c, bx)
	a = m.M
	h = dy
	goto aR
N:
	av = 0
	x = o
	F = av
	G = av
	H = 88
	I = bQ
	J = av
	goto l
L:
	b7 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b7 {
		e = d
		f = bF
		goto a
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b8
	b9 = 86
	if b8 != 0 {
		e = d
		f = b9
		goto a
	}
	aw = k
	ax = b9
	goto E
a0:
	b4 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b4 {
		e = d
		f = bz
		goto a
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b5
	b6 = 84
	if b5 == 0 {
		aw = h
		ax = b6
		goto E
	}
	e = d
	f = b6
	goto a
aS:
	bA = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if bA < 0 {
		goto a0
	}
	bB = bA
	goto aT
b:
	b1 = m.G5
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < b2 {
		y = b1
		K = d
		goto x
	}
	b3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b3))) = b2 + 1
	y = b3
	K = d
	goto x
O:
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
	goto b
aU:
	dQ = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[95])))
	if R == 0 {
		goto a1
	}
	dR = m.T0[R].(func(*base.Module, int32, int32) int32)(m, c, bP)
	a = m.M
	o = dR
a2:
	if o != 0 {
		goto a3
	}
	e = d
	f = 88
	goto a
aV:
	dH = m.Env.PyObject_GetAttr(m, c, bE)
	a = m.M
	k = dH
	goto aW
aY:
	bJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bJ {
		goto P
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bK
	if bK != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	dO = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = D
	T = Fn4270(m, dP, b+68, -2147483647)
	a = m.M
	bL = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bL {
		goto Q
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bM
	if bM != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
Q:
	if T == 0 {
		e = d
		f = 86
		goto a
	}
	bN = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bN {
		goto b
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bO
	if bO == 0 {
		b0 = T
		goto O
	}
	goto b
a1:
	dS = m.Env.PyObject_GetAttr(m, c, bP)
	a = m.M
	o = dS
	goto a2
a3:
	dT = m.G1
	bQ = 0
	U = m.Env.PyObject_Str(m, o)
	a = m.M
	if U == bQ {
		goto N
	}
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[102])))
	dV = *(*int32)(unsafe.Add(a, uint32(U)+4))
	dW = m.G11
	if dV == dW {
		w = U
		goto a4
	}
	bR = Fn4367(m, U, dU)
	a = m.M
	if bR == 0 {
		goto N
	}
	w = bR
a4:
	bS = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bS {
		goto R
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bT
	if bT != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
R:
	dX = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[105])))
	E = m.Env.PyUnicode_Concat(m, dY, w)
	a = m.M
	if E == 0 {
		ca = w
		cb = 0
		cc = 88
		goto aZ
	}
	bU = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bU {
		goto S
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bV
	if bV != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	dZ = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = E
	V = Fn4270(m, d0, b+68, -2147483647)
	a = m.M
	bW = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bW {
		goto T
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bX
	if bX != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
T:
	if V == 0 {
		e = d
		f = 88
		goto a
	}
	bY = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bY {
		goto b
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bZ
	if bZ != 0 {
		goto b
	}
	b0 = V
	goto O
}
func Fn5986(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cB, b, aN, cC, Z, aO, ap, aP, aq, aQ, ar, cD, cE, as, aR, at int32
	var aS, aa, cF, cG, cH, au, cI, cJ, aT, av, aw, aU, cK, aV, aW, ax int32
	var r, s, cL, cM, cN, cO, aX, cP, aY, ab, t, cQ, aZ, cR, cS, k int32
	var a0, a1, a2, a3, a4, a5, a6, cT, a7, cU, a8, cV, cW, j, a9, cX int32
	var ay, cY, J, ba, bb, cZ, c0, c1, bc, g, c2, c3, az, aA, bd, be int32
	var bf, bg, K, bh, u, bi, c4, c5, bj, v, bk, bl, bm, bn, aB, c6 int32
	var l, bo, c7, c8, c, bp, bq, br, bs, bt, bu, bv, bw, bx, c9, by int32
	var da, bz, db, dc, f, w, ac, bA, dd, aC, de, L, bB, bC, df, dg int32
	var dh, bD, h, di, dj, aD, aE, bE, bF, bG, bH, bI, N, x, bJ, dk int32
	var dl, bK, y, bL, bM, bN, bO, ad, dm, n, bP, dn, do, d, bQ, bR int32
	var bS, bT, bU, bV, O, dp, bW, dq, dr, ds, aF, dt, du, bX, dv, dw int32
	var bY, dx, ae, aG, bZ, b0, b1, b2, P, dy, b3, aH, aI, aJ, dz, dA int32
	var aK, b4, dB, aL, dC, dD, b5, dE, dF, dG, dH, dI, dJ, dK, dL, b6 int32
	var dM, dN, b7, dO, dP, dQ, dR, dS, dT, b8, dU, dV, dW, dX, dY, dZ int32
	var b9, aM, d0, d1, z, ca, e, cb, cc, cd, ce, cf, A, B, C, D int32
	var Q, R, af, S, T, cg, ch, U, ci, cj, E, F, G, H, ck, ag int32
	var ah, ai, aj, cl, cm, o, p, q, cn, co, cp, cq, I, cr, i, ak int32
	var cs, ct, al, cu, cv, V, am, d2, d3, d4, an, cw, cx, ao, cy, cz int32
	var cA, W int32
	var d5 int64
	var d6, d7, X, Y float64
	_, _ = cH, d4
	cB = m.G0
	b = cB - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aN = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cC
	d5 = *(*int64)(unsafe.Add(a, uint32(aN)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d5
	if l3 == 0 {
		goto w
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Z < 0 {
		goto h
	}
	if Z == 0 {
		goto w
	}
	aO = l1 + l2<<2
	switch l2 {
	case 0:
		goto P
	case 1:
		goto x
	case 2:
		goto Q
	default:
	}
R:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aa + 88411
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aa + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aa + 21592
	cF = m.G15
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = m.Env.PyErr_Format(m, cG, aa+102398, b)
	a = m.M
i:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ao == 0 {
		goto m
	}
	cy = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cy {
		goto m
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cz
	if cz != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
m:
	cA = m.G1
	Fn5790(m, cA+87970, 335, cA+1713)
	a = m.M
	W = 0
j:
	m.G0 = b + 80
	return W
h:
	an = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if an == 0 {
		goto i
	}
	cw = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cw {
		goto i
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cx
	if cx != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	goto i
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	am = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = am + 88411
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = am + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = am + 21592
	d2 = m.G15
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = m.Env.PyErr_Format(m, d3, am+102398, b+32)
	a = m.M
	goto h
S:
	V = r + 2
	goto d
T:
	V = r + 3
	goto d
k:
	cP = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[108])))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+60))
	t = *(*int32)(unsafe.Add(a, uint32(b)+56))
	cQ = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(cQ)+72))
	if aZ == 0 {
		goto U
	}
	cR = m.T0[aZ].(func(*base.Module, int32, int32) int32)(m, t, aY)
	a = m.M
	k = cR
V:
	if k != 0 {
		goto W
	}
	I = 336
e:
	cr = m.G1
	Fn5790(m, cr+87970, I, cr+1713)
	a = m.M
	i = 0
f:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ak == 0 {
		goto n
	}
	cs = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cs {
		goto n
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = ct
	if ct != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
n:
	al = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if al == 0 {
		W = i
		goto j
	}
	cu = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cu {
		W = i
		goto j
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cv
	if cv != 0 {
		W = i
		goto j
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	W = i
	goto j
y:
	aT = (2 - l2) & 3
	if aT == 0 {
		ax = l2
		goto X
	}
	av = l2
	aw = b + 56 + l2<<2
	aU = aT
Y:
	cK = *(*int32)(unsafe.Add(a, uint32(aw)))
	if cK == 0 {
		V = av
		goto d
	}
	aV = av + 1
	aW = aU + -1
	if aW != 0 {
		av = aV
		aw = aw + 4
		aU = aW
		goto Y
	}
	ax = aV
X:
	if uint32(l2+1) < 3 {
		goto k
	}
	r = ax
	s = b + 56 + ax<<2
Z:
	cL = *(*int32)(unsafe.Add(a, uint32(s)))
	if cL == 0 {
		V = r
		goto d
	}
	cM = *(*int32)(unsafe.Add(a, uint32(s+4)))
	if cM != 0 {
		goto aa
	}
	V = r + 1
	goto d
P:
	au = 0
	cI = m.G1
	cJ = Fn5908(m, l3, aO, b+64, au, b+56, l2, Z, cI+88411, au)
	a = m.M
	if cJ < au {
		goto h
	}
	goto y
w:
	if l2 != 2 {
		goto R
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	aR = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aR {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aR + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = as
	at = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < aS {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = aS + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = at
	goto k
x:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aQ {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aQ + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aq
	ar = 0
	cD = m.G1
	cE = Fn5908(m, l3, aO, b+64, ar, b+56, l2, Z, cD+88411, ar)
	a = m.M
	if cE < ar {
		goto h
	}
	if 1 < uint32(l2) {
		goto k
	}
	goto y
Q:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aP {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aP + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ap
	goto x
aa:
	cN = *(*int32)(unsafe.Add(a, uint32(s+8)))
	if cN == 0 {
		goto S
	}
	cO = *(*int32)(unsafe.Add(a, uint32(s+12)))
	if cO == 0 {
		goto T
	}
	aX = r + 4
	if aX != 2 {
		r = aX
		s = s + 16
		goto Z
	}
	goto k
U:
	cS = m.Env.PyObject_GetAttr(m, t, aY)
	a = m.M
	k = cS
	goto V
W:
	a0 = m.Env.PyObject_IsInstance(m, ab, k)
	a = m.M
	if a0 != -1 {
		goto af
	}
	a1 = 0
	A = a1
	B = k
	C = a1
	D = 336
g:
	Q = A
	R = 0
	af = B
	S = C
	T = D
ag:
	cg = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cg {
		goto z
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ch
	if ch != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
z:
	U = 0
	if R == U {
		E = Q
		F = U
		G = S
		H = T
		goto l
	}
	ci = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ci {
		E = Q
		F = U
		G = S
		H = T
		goto l
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cj
	if cj != 0 {
		E = Q
		F = U
		G = S
		H = T
		goto l
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	E = Q
	F = U
	G = S
	H = T
l:
	if E == 0 {
		o = F
		p = G
		q = H
		goto o
	}
	ag = E
	ah = F
	ai = G
	aj = H
ah:
	cl = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cl {
		o = ah
		p = ai
		q = aj
		goto o
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cm
	if cm != 0 {
		o = ah
		p = ai
		q = aj
		goto o
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	o = ah
	p = ai
	q = aj
o:
	if o == 0 {
		goto p
	}
	cn = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cn {
		goto p
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = co
	if co != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
p:
	if p == 0 {
		I = q
		goto e
	}
	cp = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cp {
		I = q
		goto e
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cq
	if cq != 0 {
		I = q
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	I = q
	goto e
q:
	ck = 0
	ag = j
	ah = ck
	ai = ck
	aj = 338
	goto ah
af:
	a2 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a2 {
		goto A
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a3
	if a3 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
A:
	if a0 != 0 {
		goto ai
	}
	a4 = m.G24
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < a5 {
		i = a4
		goto f
	}
	a6 = m.G24
	*(*int32)(unsafe.Add(a, uint32(a6))) = a5 + 1
	i = a6
	goto f
ai:
	cT = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[109])))
	cU = *(*int32)(unsafe.Add(a, uint32(t)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(cU)+72))
	if a8 == 0 {
		goto aj
	}
	cV = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, t, a7)
	a = m.M
	j = cV
ak:
	if j != 0 {
		goto al
	}
	I = 338
	goto e
aj:
	cW = m.Env.PyObject_GetAttr(m, t, a7)
	a = m.M
	j = cW
	goto ak
al:
	a9 = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[110])))
	ay = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[111])))
	cY = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, cX, ay, cY)
	a = m.M
	if J == 0 {
		goto am
	}
	ba = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ba {
		g = J
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ba + 1
	g = J
B:
	c2 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c3 = m.G28
	if c2 == c3 {
		goto an
	}
	K = g
	bh = b + 68
	u = 0
	bi = -2147483647
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
	c4 = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c5
	bj = 0
	v = Fn5785(m, K, bh, bi, bj)
	a = m.M
	if u == bj {
		goto r
	}
	bk = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bk {
		goto r
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bl
	if bl != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
r:
	bm = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bm {
		goto C
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bn
	if bn != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
C:
	if v == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aB
	c6 = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[113])))
	if l == aB {
		bw = j
		bx = v
		goto ap
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bo {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bo + 1
aq:
	c7 = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[114])))
	c = m.Env.PyObject_Vectorcall(m, c8, b+68, int32(-2147483647), l)
	a = m.M
	bp = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bp {
		goto D
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bq
	if bq != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
D:
	br = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < br {
		goto E
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bs
	if bs != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
E:
	bt = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bt {
		goto F
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bu
	if bu != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
F:
	if c != 0 {
		goto ar
	}
	bv = 0
	bw = bv
	bx = bv
ap:
	E = bw
	F = bx
	G = aB
	H = 338
	goto l
am:
	bb = m.Env.PyErr_Occurred(m)
	a = m.M
	if bb == 0 {
		goto as
	}
	cZ = m.G17
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = m.Env.PyErr_GivenExceptionMatches(m, bb, c0)
	a = m.M
	if c1 == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
as:
	bc = Fn5793(m, ay)
	a = m.M
	if bc == 0 {
		goto q
	}
	g = bc
	goto B
an:
	az = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bd {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bd + 1
at:
	be = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < be {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = be + 1
au:
	bf = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bf {
		goto G
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bg
	if bg != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
G:
	K = az
	bh = b + 64
	u = aA
	bi = 2
	goto ao
ar:
	c9 = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[109])))
	da = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(da)+72))
	if bz == 0 {
		goto av
	}
	db = m.T0[bz].(func(*base.Module, int32, int32) int32)(m, ab, by)
	a = m.M
	f = db
aw:
	w = 338
	ac = 0
	if f == ac {
		cf = ac
		goto H
	}
	bA = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[110])))
	aC = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[111])))
	de = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, dd, aC, de)
	a = m.M
	if L == 0 {
		goto ax
	}
	bB = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bB {
		h = L
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bB + 1
	h = L
I:
	di = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dj = m.G28
	if di == dj {
		goto ay
	}
	bI = b + 68
	N = h
	x = 0
	bJ = -2147483647
az:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = x
	dk = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dl
	bK = 0
	y = Fn5785(m, N, bI, bJ, bK)
	a = m.M
	if x == bK {
		goto s
	}
	bL = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bL {
		goto s
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bM
	if bM != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
s:
	bN = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bN {
		goto J
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bO
	if bO != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
J:
	if y != 0 {
		goto aA
	}
	A = f
	B = c
	C = 0
	D = w
	goto g
av:
	dc = m.Env.PyObject_GetAttr(m, ab, by)
	a = m.M
	f = dc
	goto aw
H:
	A = 0
	B = c
	C = cf
	D = w
	goto g
ax:
	bC = m.Env.PyErr_Occurred(m)
	a = m.M
	if bC == 0 {
		goto aB
	}
	df = m.G17
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = m.Env.PyErr_GivenExceptionMatches(m, bC, dg)
	a = m.M
	if dh == 0 {
		A = f
		B = c
		C = ac
		D = w
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aB:
	bD = Fn5793(m, aC)
	a = m.M
	if bD == 0 {
		A = f
		B = c
		C = ac
		D = w
		goto g
	}
	h = bD
	goto I
ay:
	aD = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bE {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bE + 1
aC:
	bF = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bF {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bF + 1
aD:
	bG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bG {
		goto K
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bH
	if bH != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
K:
	bI = b + 64
	N = aD
	x = aE
	bJ = 2
	goto az
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	dm = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[113])))
	if n == ad {
		Q = f
		R = y
		af = c
		S = ad
		T = w
		goto ag
	}
	bP = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bP {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bP + 1
aE:
	dn = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[114])))
	d = m.Env.PyObject_Vectorcall(m, do, b+68, int32(-2147483647), n)
	a = m.M
	bQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bQ {
		goto L
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bR
	if bR != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
L:
	bS = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bS {
		goto M
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bT
	if bT != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
M:
	bU = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bU {
		goto N
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bV
	if bV != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
N:
	if d == 0 {
		cf = ad
		goto H
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dp = m.G22
	if O != dp {
		goto aF
	}
	bW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dq = m.G22
	if bW != dq {
		goto aG
	}
	d6 = *(*float64)(unsafe.Add(a, uint32(d)+8))
	d7 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	dr = m.G23
	if base.F64_ne(d7, d6) != 0 {
		goto b
	}
	e = dr
a:
	cb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cb {
		goto O
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cc
	if cc != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
O:
	cd = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cd {
		i = e
		goto f
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ce
	if ce != 0 {
		i = e
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	i = e
	goto f
t:
	ca = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ca {
		e = z
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ca + 1
	e = z
	goto a
u:
	d1 = m.G24
	z = d1
	goto t
v:
	d0 = m.G23
	if aM == 0 {
		z = d0
		goto t
	}
	goto u
c:
	b9 = m.Env.PyObject_RichCompare(m, c, d, int32(2))
	a = m.M
	if b9 != 0 {
		e = b9
		goto a
	}
	A = 0
	B = c
	C = d
	D = w
	goto g
aH:
	dY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dZ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aM = dY - dZ
	goto v
aI:
	dF = m.G11
	if O != dF {
		goto aJ
	}
	dG = m.G23
	if c == d {
		e = dG
		goto a
	}
	dH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dI = m.G11
	if dH != dI {
		goto c
	}
	dJ = m.G24
	dK = m.G23
	dL = m.Env.PyUnicode_Equal(m, c, d)
	a = m.M
	if dL != 0 {
		goto aK
	}
	b6 = dJ
aL:
	e = b6
	goto a
b:
	dE = m.G24
	e = dE
	goto a
aF:
	dv = m.G25
	if O != dv {
		goto aI
	}
	dw = m.G23
	if c == d {
		e = dw
		goto a
	}
	bY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dx = m.G25
	if bY != dx {
		goto aM
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ae != aG {
		goto aN
	}
	P = int32(uint32(ae) >> 3)
aO:
	dy = m.G23
	if P == 0 {
		z = dy
		goto t
	}
	if P == 1 {
		goto aH
	}
	b3 = P<<2 + 8
	aH = c + b3
	aI = P
	aJ = d + b3
aP:
	dz = *(*int32)(unsafe.Add(a, uint32(aH)))
	dA = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = dz - dA
	if uint32(aI) < 2 {
		aM = aK
		goto v
	}
	b4 = -4
	if aK == 0 {
		aH = aH + b4
		aI = aI + -1
		aJ = aJ + b4
		goto aP
	}
	aM = aK
	goto v
aG:
	ds = m.G25
	if bW != ds {
		goto c
	}
	X = *(*float64)(unsafe.Add(a, uint32(c)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(aF) {
		goto aQ
	}
	dt = *(*int32)(unsafe.Add(a, uint32(d)+12))
	du = m.G23
	if base.F64_ne(X, base.F64_convert_i32_s(dt*(1-aF&3))) != 0 {
		goto b
	}
	e = du
	goto a
aQ:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(X)<<1) {
		goto b
	}
	bX = aF & 3
	if base.F64_ge(X, float64(0)) == 0 {
		goto aR
	}
	if 1 < uint32(bX) {
		goto b
	}
	if base.F64_lt(X, float64(1.073741824e+09)) == 0 {
		goto c
	}
	goto b
aR:
	if bX == 0 {
		goto b
	}
	if base.F64_gt(X, float64(-1.073741824e+09)) == 0 {
		goto c
	}
	goto b
aM:
	dB = m.G22
	if bY != dB {
		goto c
	}
	Y = *(*float64)(unsafe.Add(a, uint32(d)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(aL) {
		goto aS
	}
	dC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dD = m.G23
	if base.F64_ne(Y, base.F64_convert_i32_s(dC*(1-aL&3))) != 0 {
		goto b
	}
	e = dD
	goto a
aN:
	bZ = 3
	b0 = ae & bZ
	if b0 != aG&bZ {
		goto u
	}
	b1 = 3
	b2 = int32(uint32(ae) >> (uint(b1) % 32))
	if base.B2i32(b2-int32(uint32(aG)>>(uint(b1)%32)) != 0)&base.B2i32(b0 != 1) != 0 {
		goto u
	}
	P = b2
	goto aO
aS:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(Y)<<1) {
		goto b
	}
	b5 = aL & 3
	if base.F64_ge(Y, float64(0)) == 0 {
		goto aT
	}
	if 1 < uint32(b5) {
		goto b
	}
	if base.F64_lt(Y, float64(1.073741824e+09)) != 0 {
		goto b
	}
	goto c
aT:
	if b5 == 0 {
		goto b
	}
	if base.F64_gt(Y, float64(-1.073741824e+09)) == 0 {
		goto c
	}
	goto b
aJ:
	dM = m.G10
	if O != dM {
		goto aU
	}
	dN = m.G23
	if c == d {
		e = dN
		goto a
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dO = m.G10
	if b7 != dO {
		goto aV
	}
	dP = Fn5987(m, c, d)
	a = m.M
	e = dP
	goto a
aK:
	b6 = dK
	goto aL
aU:
	dS = m.G26
	if O != dS {
		goto c
	}
	dT = m.G23
	if c == d {
		e = dT
		goto a
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dU = m.G26
	if b8 != dU {
		goto aW
	}
	dV = Fn5989(m, c, d)
	a = m.M
	e = dV
	goto a
aV:
	dQ = m.G26
	if b7 != dQ {
		goto c
	}
	dR = Fn5988(m, c, d)
	a = m.M
	e = dR
	goto a
aW:
	dW = m.G10
	if b8 != dW {
		goto c
	}
	dX = Fn5990(m, c, d)
	a = m.M
	e = dX
	goto a
}
func Fn8353(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var az, cP, b, d, cQ, cR, aA, cS, cT, cU, x, aB, cV, cW, cX, e int32
	var aC, aD, aE, cY, cZ, aF, aG, V, aH, c0, aI, aa, aJ, aK, B, c1 int32
	var c2, c3, c4, ab, aL, aM, aN, c5, c6, c7, W, aO, ac, aP, ad, aQ int32
	var aR, C, D, aS, aT, f, aU, aV, c8, ae, i, E, c9, da, aW, aX int32
	var aY, aZ, a0, F, G, a1, db, af, dc, H, a2, a3, dd, de, df, a4 int32
	var g, dg, a5, dh, a6, di, dj, y, a7, a8, dk, a9, ba, h, bb, dl int32
	var dm, bc, dn, do, dp, o, bd, dq, dr, be, bf, bg, bh, ds, dt, j int32
	var du, dv, ag, ah, bi, bj, bk, bl, I, p, bm, bn, ai, dw, dx, q int32
	var bo, J, bp, bq, br, bs, bt, dy, k, dz, dA, aj, ak, bu, bv, bw int32
	var bx, K, by, bz, al, dB, dC, dD, L, bA, bB, bC, bD, bE, bF, am int32
	var bG, bH, an, bI, dE, dF, bJ, dG, dH, dI, r, bK, dJ, dK, bL, bM int32
	var bN, bO, dL, dM, l, dN, dO, ao, ap, bP, bQ, bR, bS, N, bT, aq int32
	var bU, bV, O, bW, bX, bY, dP, n, dQ, dR, ar, as, bZ, b0, b1, b2 int32
	var at, P, b3, b4, dS, dT, dU, Q, b5, b6, b7, b8, b9, ca, au, cb int32
	var cc, cd, dV, dW, dX, X, ce, cf, cg, ch, Y, ci, dY, dZ, d0, d1 int32
	var d2, cj, R, ck, cl, cm, cn, av, co, cp, cq, cr, d3, cs, s, t int32
	var u, ct, cu, cv, cw, cx, d4, cy, cz, cA, cB, d5, cC, cD, d6, d7 int32
	var d8, z, A, cE, cF, cG, aw, ax, Z, ay, cH, cI, S, T, U, cJ int32
	var cK, v, w, cL, cM, c, d9, cN, ea, cO int32
	_, _, _ = c4, c7, d8
	az = 0
	cP = m.G0
	b = cP - 80
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = az
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch cQ {
	case 0:
		goto R
	case 1:
		goto S
	case 2:
		goto T
	case 3:
		goto U
	default:
		cO = az
	}
V:
	m.G0 = b + 80
	return cO
f:
	ea = *(*int32)(unsafe.Add(a, uint32(b)+76))
	cO = ea
	goto V
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn8126(m, l0)
	a = m.M
	goto f
a:
	d9 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if d9 == 0 {
		goto c
	}
	cN = m.G1
	Fn8322(m)
	a = m.M
	Fn8113(m, cN+92072, c, cN+2298)
	a = m.M
	goto c
g:
	if w == 0 {
		c = v
		goto a
	}
	cL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cL {
		c = v
		goto a
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cM
	if cM != 0 {
		c = v
		goto a
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	c = v
	goto a
j:
	cJ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cJ {
		v = T
		w = U
		goto g
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cK
	if cK != 0 {
		v = T
		w = U
		goto g
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	v = T
	w = U
	goto g
l:
	cH = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cH {
		goto m
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cI
	if cI != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
m:
	if aw == 0 {
		v = ax
		w = ay
		goto g
	}
	S = aw
	T = ax
	U = ay
	goto j
n:
	cG = 0
	aw = cG
	ax = cE
	Z = cF
	ay = cG
	goto l
d:
	if A == 0 {
		c = z
		goto a
	}
	cE = z
	cF = A
	goto n
o:
	cz = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cz {
		goto p
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cA
	if cA != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	cB = 206
	d5 = Fn8344(m)
	a = m.M
	if d5 != 0 {
		z = cB
		A = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cy
	cC = m.G1
	if i != 0 {
		goto W
	}
	cD = 21592
X:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cC + cD
	d6 = m.G35
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d8 = m.Env.PyErr_Format(m, d7, cC+44210, b+32)
	a = m.M
	z = cB
	A = i
	goto d
b:
	cw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < cx {
		goto c
	}
	d4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d4))) = cx + 1
	goto c
q:
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
	goto b
e:
	ct = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ct {
		z = t
		A = u
		goto d
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cu
	if cu != 0 {
		z = t
		A = u
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	z = t
	A = u
	goto d
Y:
	cs = 209
	if I == 0 {
		cE = cs
		cF = p
		goto n
	}
	s = I
	t = cs
	u = p
	goto e
Z:
	Fn8136(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	goto f
h:
	cq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < cr {
		goto c
	}
	d3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d3))) = cr + 1
	goto c
k:
	dg = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[118])))
	dh = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(dh)+72))
	if a6 == 0 {
		goto aa
	}
	di = m.T0[a6].(func(*base.Module, int32, int32) int32)(m, g, a5)
	a = m.M
	y = di
ab:
	if y != 0 {
		goto ac
	}
	s = g
	t = 207
	u = 0
	goto e
U:
	if l2 != 0 {
		goto h
	}
	c = 217
	goto a
T:
	if l2 != 0 {
		goto b
	}
	c = 213
	goto a
S:
	if l2 != 0 {
		goto b
	}
	c = 210
	goto a
R:
	cR = m.G5
	if l2 == cR {
		goto ad
	}
	aA = 200
	if l2 == 0 {
		c = aA
		goto a
	}
	cS = m.G1
	cT = m.G15
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	m.Env.PyErr_SetString(m, cU, cS+56199)
	a = m.M
	c = aA
	goto a
ad:
	x = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aB = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aB {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aB + 1
ae:
	cV = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cV
	cW = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = x
	e = m.Env.PyObject_VectorcallMethod(m, cX, b+48, int32(-2147483646), int32(0))
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aC {
		goto r
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aD
	if aD != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
r:
	if e == 0 {
		c = 206
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cY = m.G29
	if aE == cY {
		goto af
	}
	cZ = m.G12
	if aE != cZ {
		goto ag
	}
	aF = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aF != 2 {
		B = aF
		goto s
	}
	aG = *(*int32)(unsafe.Add(a, uint32(e)+12))
	V = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aH {
		aI = aG
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aH + 1
	c0 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aI = c0
ah:
	aa = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if aJ <= 1073741823 {
		ad = aa
		aQ = aJ
		aR = V
		goto t
	}
	C = aa
	D = V
u:
	aS = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aS {
		F = C
		G = D
		goto i
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aT
	if aT == 0 {
		aY = C
		aZ = e
		a0 = D
		goto v
	}
	F = C
	G = D
i:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = G
	a1 = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[116])))
	af = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[117])))
	dc = *(*int32)(unsafe.Add(a, uint32(af)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, db, af, dc)
	a = m.M
	if H == 0 {
		goto ai
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a2 {
		g = H
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = a2 + 1
	g = H
	goto k
v:
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
	F = aY
	G = a0
	goto i
aj:
	aU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aU {
		goto w
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aV
	if aV != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	c8 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(c8)+112))
	i = m.T0[ae].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if i != 0 {
		goto ak
	}
	cy = 0
	goto o
x:
	s = e
	t = 206
	u = 0
	goto e
ag:
	f = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if f != 0 {
		goto aj
	}
	goto x
t:
	*(*int32)(unsafe.Add(a, uint32(ad))) = aQ + 1
	C = ad
	D = aR
	goto u
al:
	W = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aO {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aO + 1
am:
	ac = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aP = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741824 <= aP {
		C = ac
		D = W
		goto u
	}
	ad = ac
	aQ = aP
	aR = W
	goto t
s:
	if B < 3 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	c1 = m.G1
	c2 = m.G35
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = m.Env.PyErr_Format(m, c3, c1+102482, b)
	a = m.M
	goto x
af:
	aK = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aK == 2 {
		goto al
	}
	B = aK
	goto s
an:
	ab = 0
	aL = 206
	if B < ab {
		s = e
		t = aL
		u = ab
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = B
	aM = m.G1
	if B == 1 {
		goto ao
	}
	aN = 21592
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aM + aN
	c5 = m.G35
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = m.Env.PyErr_Format(m, c6, aM+44210, b+16)
	a = m.M
	s = e
	t = aL
	u = ab
	goto e
ao:
	aN = 102944
	goto ap
ak:
	E = m.T0[ae].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if E == 0 {
		cy = 1
		goto o
	}
	c9 = m.T0[ae].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	da = Fn8343(m, c9, 2)
	a = m.M
	if !(0 <= da) {
		aw = E
		ax = 206
		Z = i
		ay = f
		goto l
	}
	aW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aW {
		F = E
		G = i
		goto i
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aX
	if aX != 0 {
		F = E
		G = i
		goto i
	}
	aY = E
	aZ = f
	a0 = i
	goto v
ai:
	a3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a3 == 0 {
		goto y
	}
	dd = m.G17
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = m.Env.PyErr_GivenExceptionMatches(m, a3, de)
	a = m.M
	if df != 0 {
		goto aq
	}
	c = 207
	goto a
y:
	a4 = Fn8120(m, af)
	a = m.M
	if a4 != 0 {
		g = a4
		goto k
	}
	c = 207
	goto a
aq:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
aa:
	dj = m.Env.PyObject_GetAttr(m, g, a5)
	a = m.M
	y = dj
	goto ab
ac:
	a7 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a7 {
		goto z
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a8
	if a8 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
z:
	dk = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a9 {
		goto A
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ba
	if ba != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
A:
	h = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if dk != y {
		goto ar
	}
	bb = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dl = m.G9
	dm = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[121])))
	if bb == dl {
		goto as
	}
	dn = m.G33
	if bb != dn {
		goto at
	}
as:
	do = Fn8354(m, h, bc)
	a = m.M
	o = do
au:
	if o != 0 {
		goto av
	}
	c = 208
	goto a
ar:
	cd = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cd {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = cd + 1
aw:
	dV = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dV
	dW = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = h
	X = m.Env.PyObject_VectorcallMethod(m, dX, b+48, int32(-2147483646), int32(0))
	a = m.M
	ce = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ce {
		goto B
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cf
	if cf != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
B:
	if X != 0 {
		goto ax
	}
	c = 216
	goto a
at:
	dp = m.Env.PyObject_GetItem(m, h, bc)
	a = m.M
	o = dp
	goto au
av:
	bd = 0
	dq = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[122])))
	be = Fn8346(m, o, dr)
	a = m.M
	if !(bd <= be) {
		S = o
		T = 208
		U = bd
		goto j
	}
	bf = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bf {
		goto C
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bg
	if bg != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
C:
	if be == 0 {
		goto ay
	}
	bh = 209
	ds = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[123])))
	j = Fn8110(m, dt)
	a = m.M
	if j == 0 {
		c = bh
		goto a
	}
	du = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dv = m.G28
	if du == dv {
		goto az
	}
	I = 0
	p = j
	bm = b + 52
	bn = -2147483647
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = I
	ai = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dx
	q = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[126])))
	if q == 0 {
		goto Y
	}
	bo = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bo {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bo + 1
aB:
	J = m.Env.PyObject_Vectorcall(m, p, bm, bn, q)
	a = m.M
	Fn8074(m, I)
	a = m.M
	bp = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bp {
		goto D
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bq
	if bq != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
D:
	br = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < br {
		goto E
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bs
	if bs != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
E:
	if J == 0 {
		c = bh
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = J
	bt = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bt {
		k = J
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bt + 1
	dy = *(*int32)(unsafe.Add(a, uint32(d)+20))
	k = dy
aC:
	dz = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dA = m.G28
	if dz == dA {
		goto aD
	}
	K = k
	by = b + 48 | 4
	bz = -2147483645
	al = 0
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = al
	dB = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dD
	L = Fn8111(m, K, by, bz, 0)
	a = m.M
	Fn8074(m, al)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bA {
		goto F
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bB
	if bB != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
F:
	bC = 210
	if L == 0 {
		c = bC
		goto a
	}
	bD = Fn8321(m, l0, L, b+76)
	a = m.M
	bE = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bE {
		goto G
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bF
	if bF != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
G:
	if bD == 1 {
		goto aF
	}
	if bD != 0 {
		c = bC
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bG = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bG {
		goto b
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = bH
	if bH != 0 {
		goto b
	}
	cv = am
	goto q
ay:
	an = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bI = *(*int32)(unsafe.Add(a, uint32(an)+4))
	dE = m.G9
	dF = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[121])))
	if bI == dE {
		goto aG
	}
	dG = m.G33
	if bI != dG {
		goto aH
	}
aG:
	dH = Fn8354(m, an, bJ)
	a = m.M
	r = dH
aI:
	if r != 0 {
		goto aJ
	}
	c = 211
	goto a
az:
	ag = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bi {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bi + 1
aK:
	bj = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bj {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bj + 1
aL:
	bk = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bk {
		goto H
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bl
	if bl != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
H:
	I = ah
	p = ag
	bm = b + 48
	bn = 2
	goto aA
aD:
	aj = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bu {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bu + 1
aM:
	bv = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bv {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bv + 1
aN:
	bw = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bw {
		goto I
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bx
	if bx != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
I:
	K = aj
	by = b + 48
	bz = 4
	al = ak
	goto aE
aF:
	Fn8136(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto f
aH:
	dI = m.Env.PyObject_GetItem(m, an, bJ)
	a = m.M
	r = dI
	goto aI
aJ:
	bK = 0
	dJ = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[127])))
	bL = Fn8346(m, r, dK)
	a = m.M
	if !(bK <= bL) {
		S = r
		T = 211
		U = bK
		goto j
	}
	bM = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bM {
		goto J
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bN
	if bN != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
J:
	if bL == 0 {
		goto b
	}
	bO = 212
	dL = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[128])))
	l = Fn8110(m, dM)
	a = m.M
	if l == 0 {
		c = bO
		goto a
	}
	dN = *(*int32)(unsafe.Add(a, uint32(l)+4))
	dO = m.G28
	if dN == dO {
		goto aO
	}
	N = l
	bT = b + 52
	aq = 0
	bU = -2147483648
aP:
	bV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bV
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aq
	O = Fn8111(m, N, bT, bU, bV)
	a = m.M
	Fn8074(m, aq)
	a = m.M
	bW = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bW {
		goto K
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bX
	if bX != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
K:
	if O == 0 {
		c = bO
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = O
	bY = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bY {
		n = O
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bY + 1
	dP = *(*int32)(unsafe.Add(a, uint32(d)+36))
	n = dP
aQ:
	dQ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	dR = m.G28
	if dQ == dR {
		goto aR
	}
	at = 0
	P = n
	b3 = -2147483645
	b4 = b + 48 | 4
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = at
	dS = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dU
	Q = Fn8111(m, P, b4, b3, 0)
	a = m.M
	Fn8074(m, at)
	a = m.M
	b5 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < b5 {
		goto L
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = b6
	if b6 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
L:
	b7 = 213
	if Q == 0 {
		c = b7
		goto a
	}
	b8 = Fn8321(m, l0, Q, b+76)
	a = m.M
	b9 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < b9 {
		goto M
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ca
	if ca != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
M:
	if b8 == 1 {
		goto aT
	}
	if b8 != 0 {
		c = b7
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+76))
	cb = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cb {
		goto b
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = cc
	if cc == 0 {
		cv = au
		goto q
	}
	goto b
aO:
	ao = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bP {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bP + 1
aU:
	bQ = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bQ {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bQ + 1
aV:
	bR = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bR {
		goto N
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bS
	if bS != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
N:
	N = ao
	bT = b + 48
	aq = ap
	bU = 1
	goto aP
aR:
	ar = *(*int32)(unsafe.Add(a, uint32(n)+8))
	as = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bZ = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bZ {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bZ + 1
aW:
	b0 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < b0 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = b0 + 1
aX:
	b1 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b1 {
		goto O
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b2
	if b2 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
O:
	at = as
	P = ar
	b3 = 4
	b4 = b + 48
	goto aS
aT:
	Fn8136(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	goto f
ax:
	cg = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cg {
		goto P
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ch
	if ch != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
P:
	Y = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ci = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ci {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = ci + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Y
	dY = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d0
	d1 = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[120])))
	cj = 0
	R = m.Env.PyObject_VectorcallMethod(m, d2, b+48, int32(-2147483644), cj)
	a = m.M
	Fn8074(m, Y)
	a = m.M
	ck = 217
	if R == cj {
		c = ck
		goto a
	}
	cl = Fn8321(m, l0, R, b+76)
	a = m.M
	cm = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cm {
		goto Q
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cn
	if cn != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
Q:
	if cl == 1 {
		goto Z
	}
	if cl != 0 {
		c = ck
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+76))
	co = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < co {
		goto h
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = cp
	if cp != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	goto h
W:
	cD = 102944
	goto X
}
func Fn9431(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var L, cO, b, aD, cP, ac, cQ, w, aE, cR, aF, aG, cS, cT, cU, ad int32
	var cV, x, ae, aH, cW, cX, aI, cY, af, cZ, y, aJ, aK, c0, c1, c2 int32
	var aL, e, c3, aM, c4, aN, c5, c6, h, N, aO, c7, c8, ag, ah, aP int32
	var aQ, aR, aS, r, z, aT, aU, aV, O, aW, aX, aY, aZ, a0, a1, a2 int32
	var c9, ai, da, A, a3, db, a4, a5, dc, dd, de, aj, df, B, ak, a6 int32
	var dg, dh, a7, di, al, dj, C, a8, a9, dk, dl, dm, dn, ba, do, am int32
	var bb, i, dp, dq, an, ao, bc, bd, be, bf, D, s, bg, bh, bi, q int32
	var bj, bk, bl, bm, dr, bn, ds, dt, du, bo, bp, bq, dv, ap, dw, E int32
	var br, bs, dx, dy, dz, bt, aq, ar, bu, bv, f, dA, bw, dB, bx, dC int32
	var dD, j, P, by, dE, dF, as, at, bz, bA, bB, bC, t, F, bD, bE int32
	var bF, Q, bG, bH, bI, bJ, bK, bL, au, bM, dG, g, d, bN, k, av int32
	var dH, bO, bP, aw, bQ, G, bR, ax, bS, l, n, ay, bT, dI, az, dJ int32
	var H, bU, bV, dK, dL, dM, bW, o, dN, bX, dO, bY, dP, dQ, p, bZ int32
	var b0, dR, dS, aA, aB, b1, b2, b3, b4, u, I, b5, b6, b7, R, b8 int32
	var b9, ca, cb, cc, cd, ce, S, cf, cg, ch, ci, cj, ck, v, T, U int32
	var dT, dU, V, cl, cm, cn, co, cp, cq, J, cr, W, cs, ct, cu, cv int32
	var cw, cx, X, cy, cz, cA, Y, cB, cC, cD, Z, cE, cF, cG, aa, cH int32
	var cI, cJ, dV, aC, dW, K, cK, cL, dX, dY, dZ, cM, c, cN, ab int32
	_ = dU
	L = 0
	cO = m.G0
	b = cO - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = L
	aD = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[129])))
	ac = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[130])))
	cQ = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, cP, ac, cQ)
	a = m.M
	if w == L {
		goto ac
	}
	aE = *(*int32)(unsafe.Add(a, uint32(w)))
	if aE < 1073741824 {
		goto ad
	}
	cR = m.G5
	if w == cR {
		goto e
	}
d:
	cJ = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[129])))
	aC = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[130])))
	dW = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, dV, aC, dW)
	a = m.M
	if K == 0 {
		goto ae
	}
	cK = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cK {
		ab = K
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = cK + 1
	ab = K
f:
	m.G0 = b + 32
	return ab
a:
	cN = m.G1
	Fn9284(m, cN+19846, c, cN+2460)
	a = m.M
	ab = 0
	goto f
e:
	aI = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[129])))
	af = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[131])))
	cZ = *(*int32)(unsafe.Add(a, uint32(af)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, cY, af, cZ)
	a = m.M
	if y == 0 {
		goto af
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aJ {
		e = y
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aJ + 1
	e = y
z:
	c3 = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[132])))
	c4 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(c4)+72))
	if aN == 0 {
		goto ag
	}
	c5 = m.T0[aN].(func(*base.Module, int32, int32) int32)(m, e, aM)
	a = m.M
	h = c5
ah:
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	if h == 0 {
		goto ai
	}
	if 1073741823 < N {
		goto A
	}
	aO = N + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aO
	if aO != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
A:
	c7 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c8 = m.G28
	if c7 == c8 {
		goto aj
	}
	r = 0
	z = h
	aT = b + 16
	aU = -2147483648
ak:
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	O = Fn9278(m, z, aT, aU)
	a = m.M
	if r == aV {
		goto g
	}
	aW = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aW {
		goto g
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aX
	if aX != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	aY = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aY {
		goto B
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aZ
	if aZ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
B:
	if O != 0 {
		goto al
	}
	c = 234
	goto a
C:
	if 1073741823 < ae {
		goto D
	}
	aH = ae + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aH
	if aH != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	cW = m.G5
	if x != cW {
		goto d
	}
	goto e
ac:
	aG = m.Env.PyErr_Occurred(m)
	a = m.M
	if aG == 0 {
		goto E
	}
	cS = m.G17
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = m.Env.PyErr_GivenExceptionMatches(m, aG, cT)
	a = m.M
	if cU != 0 {
		goto am
	}
	c = 233
	goto a
ad:
	aF = aE + 1
	*(*int32)(unsafe.Add(a, uint32(w))) = aF
	x = w
	ae = aF
	goto C
E:
	ad = Fn9297(m, ac)
	a = m.M
	if ad != 0 {
		goto an
	}
	c = 233
	goto a
am:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto E
an:
	cV = *(*int32)(unsafe.Add(a, uint32(ad)))
	x = ad
	ae = cV
	goto C
D:
	cX = m.G5
	if x != cX {
		goto d
	}
	goto e
af:
	aK = m.Env.PyErr_Occurred(m)
	a = m.M
	if aK == 0 {
		goto F
	}
	c0 = m.G17
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = m.Env.PyErr_GivenExceptionMatches(m, aK, c1)
	a = m.M
	if c2 != 0 {
		goto ao
	}
	c = 234
	goto a
F:
	aL = Fn9297(m, af)
	a = m.M
	if aL != 0 {
		e = aL
		goto z
	}
	c = 234
	goto a
ao:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto F
ag:
	c6 = m.Env.PyObject_GetAttr(m, e, aM)
	a = m.M
	h = c6
	goto ah
b:
	bN = *(*int32)(unsafe.Add(a, uint32(d)+92))
	k = *(*int32)(unsafe.Add(a, uint32(bN)))
	av = 0
	*(*int32)(unsafe.Add(a, uint32(bN))) = av
	if k == av {
		goto ap
	}
	dH = m.G5
	if k != dH {
		goto aq
	}
ap:
	if k == 0 {
		goto h
	}
	bO = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bO {
		goto h
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bP
	if bP != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
h:
	bS = 0
	l = bS
	n = bS
	ay = av
ar:
	Fn9285(m, d, b+28, b+24, b+20)
	a = m.M
	bT = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[129])))
	az = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[131])))
	dJ = *(*int32)(unsafe.Add(a, uint32(az)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, dI, az, dJ)
	a = m.M
	if H == 0 {
		goto as
	}
	bU = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bU {
		o = H
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bU + 1
	o = H
G:
	dN = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[133])))
	dO = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(dO)+72))
	if bY == 0 {
		goto at
	}
	dP = m.T0[bY].(func(*base.Module, int32, int32) int32)(m, o, bX)
	a = m.M
	p = dP
au:
	if p == 0 {
		J = o
		goto H
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bZ {
		goto I
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b0
	if b0 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
I:
	dR = *(*int32)(unsafe.Add(a, uint32(p)+4))
	dS = m.G28
	if dR == dS {
		goto av
	}
	u = 0
	I = p
	b5 = b + 16
	b6 = -2147483648
aw:
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b7
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	R = Fn9278(m, I, b5, b6)
	a = m.M
	if u == b7 {
		goto i
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b8 {
		goto i
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = b9
	if b9 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
i:
	ca = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ca {
		goto J
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cb
	if cb != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
J:
	if R == 0 {
		goto j
	}
	cc = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cc {
		goto K
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cd
	if cd != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
K:
	ce = *(*int32)(unsafe.Add(a, uint32(d)+92))
	S = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = ay
	if S == 0 {
		goto k
	}
	cf = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cf {
		goto k
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cg
	if cg != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
k:
	if n == 0 {
		goto l
	}
	ch = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ch {
		goto l
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ci
	if ci != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
l:
	if l == 0 {
		goto m
	}
	cj = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cj {
		goto m
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ck
	if ck != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
m:
	v = *(*int32)(unsafe.Add(a, uint32(b)+20))
	T = *(*int32)(unsafe.Add(a, uint32(b)+28))
	U = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if U == 0 {
		goto L
	}
	dT = *(*int32)(unsafe.Add(a, uint32(U)+20))
	if dT == v {
		goto L
	}
	dU = m.Env.PyException_SetTraceback(m, U, v)
	a = m.M
L:
	V = *(*int32)(unsafe.Add(a, uint32(d)+88))
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = U
	if V == 0 {
		goto n
	}
	cl = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cl {
		goto n
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cm
	if cm != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
n:
	if T == 0 {
		goto o
	}
	cn = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cn {
		goto o
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = co
	if co != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
o:
	if v == 0 {
		c = g
		goto a
	}
	cp = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cp {
		c = g
		goto a
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cq
	if cq != 0 {
		c = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	c = g
	goto a
M:
	dG = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	g = 236
	d = dG
	goto b
p:
	dA = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[133])))
	dB = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(dB)+72))
	if bx == 0 {
		goto ax
	}
	dC = m.T0[bx].(func(*base.Module, int32, int32) int32)(m, f, bw)
	a = m.M
	j = dC
ay:
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if j == 0 {
		goto az
	}
	if 1073741823 < P {
		goto N
	}
	by = P + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = by
	if by != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
N:
	dE = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dF = m.G28
	if dE == dF {
		goto aA
	}
	t = 0
	F = j
	bD = b + 16
	bE = -2147483648
aB:
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bF
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	Q = Fn9278(m, F, bD, bE)
	a = m.M
	if t == bF {
		goto q
	}
	bG = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bG {
		goto q
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bH
	if bH != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
q:
	bI = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bI {
		goto O
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bJ
	if bJ != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
O:
	if Q != 0 {
		goto aC
	}
	c = 239
	goto a
aD:
	aq = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ar = 237
	bu = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bu {
		g = ar
		d = aq
		goto b
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bv
	if bv != 0 {
		g = ar
		d = aq
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	g = ar
	d = aq
	goto b
c:
	bq = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[129])))
	ap = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[131])))
	dw = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, dv, ap, dw)
	a = m.M
	if E == 0 {
		goto aE
	}
	br = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < br {
		f = E
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = br + 1
	f = E
	goto p
r:
	dp = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dq = m.G28
	if dp == dq {
		goto aF
	}
	D = i
	s = 0
	bg = b + 16
	bh = -2147483648
aG:
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	q = Fn9278(m, D, bg, bh)
	a = m.M
	if s == bi {
		goto s
	}
	bj = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bj {
		goto s
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bk
	if bk != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	bl = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bl {
		goto P
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bm
	if bm != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
P:
	if q != 0 {
		goto aH
	}
	dr = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	g = 237
	d = dr
	goto b
ai:
	am = 234
	if 1073741823 < N {
		c = am
		goto a
	}
	bb = N + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bb
	if bb != 0 {
		c = am
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = am
	goto a
aj:
	ag = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aP {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aP + 1
aI:
	aQ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aQ {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aQ + 1
aJ:
	aR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aR {
		goto Q
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aS
	if aS != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
Q:
	r = ah
	z = ag
	aT = b + 12
	aU = 1
	goto ak
al:
	a0 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < a0 {
		goto R
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = a1
	if a1 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
R:
	a2 = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[129])))
	ai = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[130])))
	da = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, c9, ai, da)
	a = m.M
	if A == 0 {
		goto aK
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(A)))
	if a3 < 1073741824 {
		goto aL
	}
	db = m.G5
	if A != db {
		goto c
	}
S:
	a7 = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[129])))
	al = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[134])))
	dj = *(*int32)(unsafe.Add(a, uint32(al)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, di, al, dj)
	a = m.M
	if C == 0 {
		goto aM
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a8 {
		i = C
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = a8 + 1
	i = C
	goto r
T:
	if 1073741823 < ak {
		goto U
	}
	a6 = ak + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a6
	if a6 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	dg = m.G5
	if B == dg {
		goto S
	}
	goto c
aK:
	a5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a5 == 0 {
		goto aN
	}
	dc = m.G17
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = m.Env.PyErr_GivenExceptionMatches(m, a5, dd)
	a = m.M
	if de == 0 {
		goto M
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aN:
	aj = Fn9297(m, ai)
	a = m.M
	if aj == 0 {
		goto M
	}
	df = *(*int32)(unsafe.Add(a, uint32(aj)))
	B = aj
	ak = df
	goto T
aL:
	a4 = a3 + 1
	*(*int32)(unsafe.Add(a, uint32(A))) = a4
	B = A
	ak = a4
	goto T
U:
	dh = m.G5
	if B != dh {
		goto c
	}
	goto S
aM:
	a9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a9 == 0 {
		goto V
	}
	dk = m.G17
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = m.Env.PyErr_GivenExceptionMatches(m, a9, dl)
	a = m.M
	if dm != 0 {
		goto aO
	}
	dn = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	g = 237
	d = dn
	goto b
V:
	ba = Fn9297(m, al)
	a = m.M
	if ba != 0 {
		i = ba
		goto r
	}
	do = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	g = 237
	d = do
	goto b
aO:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto V
aF:
	an = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bc {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bc + 1
aP:
	bd = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bd {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bd + 1
aQ:
	be = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < be {
		goto W
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bf
	if bf != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
W:
	D = an
	s = ao
	bg = b + 12
	bh = 1
	goto aG
aH:
	bn = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[129])))
	dt = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[130])))
	du = m.Env.PyDict_SetItem(m, ds, dt, q)
	a = m.M
	if du < 0 {
		goto aD
	}
	bo = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bo {
		goto c
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bp
	if bp != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto c
aE:
	bs = m.Env.PyErr_Occurred(m)
	a = m.M
	if bs == 0 {
		goto X
	}
	dx = m.G17
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = m.Env.PyErr_GivenExceptionMatches(m, bs, dy)
	a = m.M
	if dz != 0 {
		goto aR
	}
	c = 239
	goto a
X:
	bt = Fn9297(m, ap)
	a = m.M
	if bt != 0 {
		f = bt
		goto p
	}
	c = 239
	goto a
aR:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto X
ax:
	dD = m.Env.PyObject_GetAttr(m, f, bw)
	a = m.M
	j = dD
	goto ay
az:
	au = 239
	if 1073741823 < P {
		c = au
		goto a
	}
	bM = P + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bM
	if bM != 0 {
		c = au
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	c = au
	goto a
aA:
	as = *(*int32)(unsafe.Add(a, uint32(j)+8))
	at = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bz {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bz + 1
aS:
	bA = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bA {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bA + 1
aT:
	bB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bB {
		goto Y
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bC
	if bC != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
Y:
	t = at
	F = as
	bD = b + 12
	bE = 1
	goto aB
aC:
	bK = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bK {
		goto d
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bL
	if bL != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	goto d
aq:
	aw = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bQ {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bQ + 1
aU:
	G = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if G != 0 {
		goto aV
	}
	ax = 0
Z:
	l = ax
	n = aw
	ay = k
	goto ar
aV:
	bR = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bR {
		ax = G
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bR + 1
	ax = G
	goto Z
H:
	cr = *(*int32)(unsafe.Add(a, uint32(d)+92))
	W = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ay
	if W == 0 {
		goto t
	}
	cs = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cs {
		goto t
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ct
	if ct != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
t:
	if n == 0 {
		goto u
	}
	cu = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cu {
		goto u
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cv
	if cv != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
u:
	if l == 0 {
		goto v
	}
	cw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cw {
		goto v
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cx
	if cx != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
v:
	X = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if X == 0 {
		goto w
	}
	cy = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cy {
		goto w
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cz
	if cz != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
w:
	cA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cA
	Y = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if Y == cA {
		goto x
	}
	cB = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cB {
		goto x
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cC
	if cC != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
x:
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cD
	Z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if Z == cD {
		goto y
	}
	cE = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cE {
		goto y
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cF
	if cF != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
y:
	cG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cG
	aa = 239
	if J == cG {
		c = aa
		goto a
	}
	cH = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cH {
		c = aa
		goto a
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cI
	if cI != 0 {
		c = aa
		goto a
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	c = aa
	goto a
j:
	J = 0
	goto H
as:
	bV = m.Env.PyErr_Occurred(m)
	a = m.M
	if bV == 0 {
		goto aW
	}
	dK = m.G17
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = m.Env.PyErr_GivenExceptionMatches(m, bV, dL)
	a = m.M
	if dM == 0 {
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aW:
	bW = Fn9297(m, az)
	a = m.M
	if bW == 0 {
		goto j
	}
	o = bW
	goto G
at:
	dQ = m.Env.PyObject_GetAttr(m, o, bX)
	a = m.M
	p = dQ
	goto au
av:
	aA = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(p)+12))
	b1 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < b1 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = b1 + 1
aX:
	b2 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < b2 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = b2 + 1
aY:
	b3 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b3 {
		goto aa
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = b4
	if b4 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aa:
	u = aB
	I = aA
	b5 = b + 12
	b6 = 1
	goto aw
ae:
	cL = m.Env.PyErr_Occurred(m)
	a = m.M
	if cL == 0 {
		goto ab
	}
	dX = m.G17
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	dZ = m.Env.PyErr_GivenExceptionMatches(m, cL, dY)
	a = m.M
	if dZ != 0 {
		goto aZ
	}
	c = 240
	goto a
ab:
	cM = Fn9297(m, aC)
	a = m.M
	if cM != 0 {
		ab = cM
		goto f
	}
	c = 240
	goto a
aZ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ab
}
func Fn9446(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var L, cO, b, aD, cP, ac, cQ, w, aE, cR, aF, aG, cS, cT, cU, ad int32
	var cV, x, ae, aH, cW, cX, aI, cY, af, cZ, y, aJ, aK, c0, c1, c2 int32
	var aL, e, c3, aM, c4, aN, c5, c6, h, N, aO, c7, c8, ag, ah, aP int32
	var aQ, aR, aS, r, z, aT, aU, aV, O, aW, aX, aY, aZ, a0, a1, a2 int32
	var c9, ai, da, A, a3, db, a4, a5, dc, dd, de, aj, df, B, ak, a6 int32
	var dg, dh, a7, di, al, dj, C, a8, a9, dk, dl, dm, dn, ba, do, am int32
	var bb, i, dp, dq, an, ao, bc, bd, be, bf, D, s, bg, bh, bi, q int32
	var bj, bk, bl, bm, dr, bn, ds, dt, du, bo, bp, bq, dv, ap, dw, E int32
	var br, bs, dx, dy, dz, bt, aq, ar, bu, bv, f, dA, bw, dB, bx, dC int32
	var dD, j, P, by, dE, dF, as, at, bz, bA, bB, bC, t, F, bD, bE int32
	var bF, Q, bG, bH, bI, bJ, bK, bL, au, bM, dG, g, d, bN, k, av int32
	var dH, bO, bP, aw, bQ, G, bR, ax, bS, l, n, ay, bT, dI, az, dJ int32
	var H, bU, bV, dK, dL, dM, bW, o, dN, bX, dO, bY, dP, dQ, p, bZ int32
	var b0, dR, dS, aA, aB, b1, b2, b3, b4, u, I, b5, b6, b7, R, b8 int32
	var b9, ca, cb, cc, cd, ce, S, cf, cg, ch, ci, cj, ck, v, T, U int32
	var dT, dU, V, cl, cm, cn, co, cp, cq, J, cr, W, cs, ct, cu, cv int32
	var cw, cx, X, cy, cz, cA, Y, cB, cC, cD, Z, cE, cF, cG, aa, cH int32
	var cI, cJ, dV, aC, dW, K, cK, cL, dX, dY, dZ, cM, c, cN, ab int32
	_ = dU
	L = 0
	cO = m.G0
	b = cO - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = L
	aD = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[129])))
	ac = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[135])))
	cQ = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, cP, ac, cQ)
	a = m.M
	if w == L {
		goto ac
	}
	aE = *(*int32)(unsafe.Add(a, uint32(w)))
	if aE < 1073741824 {
		goto ad
	}
	cR = m.G5
	if w == cR {
		goto e
	}
d:
	cJ = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[129])))
	aC = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[135])))
	dW = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, dV, aC, dW)
	a = m.M
	if K == 0 {
		goto ae
	}
	cK = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cK {
		ab = K
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = cK + 1
	ab = K
f:
	m.G0 = b + 32
	return ab
a:
	cN = m.G1
	Fn9284(m, cN+30371, c, cN+2460)
	a = m.M
	ab = 0
	goto f
e:
	aI = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[129])))
	af = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[131])))
	cZ = *(*int32)(unsafe.Add(a, uint32(af)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, cY, af, cZ)
	a = m.M
	if y == 0 {
		goto af
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aJ {
		e = y
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aJ + 1
	e = y
z:
	c3 = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[132])))
	c4 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(c4)+72))
	if aN == 0 {
		goto ag
	}
	c5 = m.T0[aN].(func(*base.Module, int32, int32) int32)(m, e, aM)
	a = m.M
	h = c5
ah:
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	if h == 0 {
		goto ai
	}
	if 1073741823 < N {
		goto A
	}
	aO = N + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aO
	if aO != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
A:
	c7 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c8 = m.G28
	if c7 == c8 {
		goto aj
	}
	r = 0
	z = h
	aT = b + 16
	aU = -2147483648
ak:
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	O = Fn9278(m, z, aT, aU)
	a = m.M
	if r == aV {
		goto g
	}
	aW = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aW {
		goto g
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aX
	if aX != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	aY = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aY {
		goto B
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aZ
	if aZ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
B:
	if O != 0 {
		goto al
	}
	c = 356
	goto a
C:
	if 1073741823 < ae {
		goto D
	}
	aH = ae + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aH
	if aH != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	cW = m.G5
	if x != cW {
		goto d
	}
	goto e
ac:
	aG = m.Env.PyErr_Occurred(m)
	a = m.M
	if aG == 0 {
		goto E
	}
	cS = m.G17
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = m.Env.PyErr_GivenExceptionMatches(m, aG, cT)
	a = m.M
	if cU != 0 {
		goto am
	}
	c = 355
	goto a
ad:
	aF = aE + 1
	*(*int32)(unsafe.Add(a, uint32(w))) = aF
	x = w
	ae = aF
	goto C
E:
	ad = Fn9297(m, ac)
	a = m.M
	if ad != 0 {
		goto an
	}
	c = 355
	goto a
am:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto E
an:
	cV = *(*int32)(unsafe.Add(a, uint32(ad)))
	x = ad
	ae = cV
	goto C
D:
	cX = m.G5
	if x != cX {
		goto d
	}
	goto e
af:
	aK = m.Env.PyErr_Occurred(m)
	a = m.M
	if aK == 0 {
		goto F
	}
	c0 = m.G17
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = m.Env.PyErr_GivenExceptionMatches(m, aK, c1)
	a = m.M
	if c2 != 0 {
		goto ao
	}
	c = 356
	goto a
F:
	aL = Fn9297(m, af)
	a = m.M
	if aL != 0 {
		e = aL
		goto z
	}
	c = 356
	goto a
ao:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto F
ag:
	c6 = m.Env.PyObject_GetAttr(m, e, aM)
	a = m.M
	h = c6
	goto ah
b:
	bN = *(*int32)(unsafe.Add(a, uint32(d)+92))
	k = *(*int32)(unsafe.Add(a, uint32(bN)))
	av = 0
	*(*int32)(unsafe.Add(a, uint32(bN))) = av
	if k == av {
		goto ap
	}
	dH = m.G5
	if k != dH {
		goto aq
	}
ap:
	if k == 0 {
		goto h
	}
	bO = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bO {
		goto h
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bP
	if bP != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
h:
	bS = 0
	l = bS
	n = bS
	ay = av
ar:
	Fn9285(m, d, b+28, b+24, b+20)
	a = m.M
	bT = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[129])))
	az = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[131])))
	dJ = *(*int32)(unsafe.Add(a, uint32(az)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, dI, az, dJ)
	a = m.M
	if H == 0 {
		goto as
	}
	bU = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bU {
		o = H
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bU + 1
	o = H
G:
	dN = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[133])))
	dO = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(dO)+72))
	if bY == 0 {
		goto at
	}
	dP = m.T0[bY].(func(*base.Module, int32, int32) int32)(m, o, bX)
	a = m.M
	p = dP
au:
	if p == 0 {
		J = o
		goto H
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bZ {
		goto I
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b0
	if b0 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
I:
	dR = *(*int32)(unsafe.Add(a, uint32(p)+4))
	dS = m.G28
	if dR == dS {
		goto av
	}
	u = 0
	I = p
	b5 = b + 16
	b6 = -2147483648
aw:
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b7
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	R = Fn9278(m, I, b5, b6)
	a = m.M
	if u == b7 {
		goto i
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b8 {
		goto i
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = b9
	if b9 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
i:
	ca = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ca {
		goto J
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cb
	if cb != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
J:
	if R == 0 {
		goto j
	}
	cc = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cc {
		goto K
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cd
	if cd != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
K:
	ce = *(*int32)(unsafe.Add(a, uint32(d)+92))
	S = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = ay
	if S == 0 {
		goto k
	}
	cf = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cf {
		goto k
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cg
	if cg != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
k:
	if n == 0 {
		goto l
	}
	ch = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ch {
		goto l
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ci
	if ci != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
l:
	if l == 0 {
		goto m
	}
	cj = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cj {
		goto m
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ck
	if ck != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
m:
	v = *(*int32)(unsafe.Add(a, uint32(b)+20))
	T = *(*int32)(unsafe.Add(a, uint32(b)+28))
	U = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if U == 0 {
		goto L
	}
	dT = *(*int32)(unsafe.Add(a, uint32(U)+20))
	if dT == v {
		goto L
	}
	dU = m.Env.PyException_SetTraceback(m, U, v)
	a = m.M
L:
	V = *(*int32)(unsafe.Add(a, uint32(d)+88))
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = U
	if V == 0 {
		goto n
	}
	cl = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cl {
		goto n
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cm
	if cm != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
n:
	if T == 0 {
		goto o
	}
	cn = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cn {
		goto o
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = co
	if co != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
o:
	if v == 0 {
		c = g
		goto a
	}
	cp = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cp {
		c = g
		goto a
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cq
	if cq != 0 {
		c = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	c = g
	goto a
M:
	dG = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	g = 358
	d = dG
	goto b
p:
	dA = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[133])))
	dB = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(dB)+72))
	if bx == 0 {
		goto ax
	}
	dC = m.T0[bx].(func(*base.Module, int32, int32) int32)(m, f, bw)
	a = m.M
	j = dC
ay:
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if j == 0 {
		goto az
	}
	if 1073741823 < P {
		goto N
	}
	by = P + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = by
	if by != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
N:
	dE = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dF = m.G28
	if dE == dF {
		goto aA
	}
	t = 0
	F = j
	bD = b + 16
	bE = -2147483648
aB:
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bF
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	Q = Fn9278(m, F, bD, bE)
	a = m.M
	if t == bF {
		goto q
	}
	bG = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bG {
		goto q
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bH
	if bH != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
q:
	bI = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bI {
		goto O
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bJ
	if bJ != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
O:
	if Q != 0 {
		goto aC
	}
	c = 361
	goto a
aD:
	aq = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ar = 359
	bu = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bu {
		g = ar
		d = aq
		goto b
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bv
	if bv != 0 {
		g = ar
		d = aq
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	g = ar
	d = aq
	goto b
c:
	bq = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[129])))
	ap = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[131])))
	dw = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, dv, ap, dw)
	a = m.M
	if E == 0 {
		goto aE
	}
	br = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < br {
		f = E
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = br + 1
	f = E
	goto p
r:
	dp = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dq = m.G28
	if dp == dq {
		goto aF
	}
	D = i
	s = 0
	bg = b + 16
	bh = -2147483648
aG:
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	q = Fn9278(m, D, bg, bh)
	a = m.M
	if s == bi {
		goto s
	}
	bj = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bj {
		goto s
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bk
	if bk != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	bl = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bl {
		goto P
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bm
	if bm != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
P:
	if q != 0 {
		goto aH
	}
	dr = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	g = 359
	d = dr
	goto b
ai:
	am = 356
	if 1073741823 < N {
		c = am
		goto a
	}
	bb = N + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bb
	if bb != 0 {
		c = am
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = am
	goto a
aj:
	ag = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aP {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aP + 1
aI:
	aQ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aQ {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aQ + 1
aJ:
	aR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aR {
		goto Q
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aS
	if aS != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
Q:
	r = ah
	z = ag
	aT = b + 12
	aU = 1
	goto ak
al:
	a0 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < a0 {
		goto R
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = a1
	if a1 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
R:
	a2 = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[129])))
	ai = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[135])))
	da = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, c9, ai, da)
	a = m.M
	if A == 0 {
		goto aK
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(A)))
	if a3 < 1073741824 {
		goto aL
	}
	db = m.G5
	if A != db {
		goto c
	}
S:
	a7 = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[129])))
	al = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[136])))
	dj = *(*int32)(unsafe.Add(a, uint32(al)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, di, al, dj)
	a = m.M
	if C == 0 {
		goto aM
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a8 {
		i = C
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = a8 + 1
	i = C
	goto r
T:
	if 1073741823 < ak {
		goto U
	}
	a6 = ak + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a6
	if a6 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	dg = m.G5
	if B == dg {
		goto S
	}
	goto c
aK:
	a5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a5 == 0 {
		goto aN
	}
	dc = m.G17
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = m.Env.PyErr_GivenExceptionMatches(m, a5, dd)
	a = m.M
	if de == 0 {
		goto M
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aN:
	aj = Fn9297(m, ai)
	a = m.M
	if aj == 0 {
		goto M
	}
	df = *(*int32)(unsafe.Add(a, uint32(aj)))
	B = aj
	ak = df
	goto T
aL:
	a4 = a3 + 1
	*(*int32)(unsafe.Add(a, uint32(A))) = a4
	B = A
	ak = a4
	goto T
U:
	dh = m.G5
	if B != dh {
		goto c
	}
	goto S
aM:
	a9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a9 == 0 {
		goto V
	}
	dk = m.G17
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = m.Env.PyErr_GivenExceptionMatches(m, a9, dl)
	a = m.M
	if dm != 0 {
		goto aO
	}
	dn = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	g = 359
	d = dn
	goto b
V:
	ba = Fn9297(m, al)
	a = m.M
	if ba != 0 {
		i = ba
		goto r
	}
	do = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	g = 359
	d = do
	goto b
aO:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto V
aF:
	an = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bc {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bc + 1
aP:
	bd = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bd {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bd + 1
aQ:
	be = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < be {
		goto W
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bf
	if bf != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
W:
	D = an
	s = ao
	bg = b + 12
	bh = 1
	goto aG
aH:
	bn = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[129])))
	dt = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[135])))
	du = m.Env.PyDict_SetItem(m, ds, dt, q)
	a = m.M
	if du < 0 {
		goto aD
	}
	bo = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bo {
		goto c
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bp
	if bp != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto c
aE:
	bs = m.Env.PyErr_Occurred(m)
	a = m.M
	if bs == 0 {
		goto X
	}
	dx = m.G17
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = m.Env.PyErr_GivenExceptionMatches(m, bs, dy)
	a = m.M
	if dz != 0 {
		goto aR
	}
	c = 361
	goto a
X:
	bt = Fn9297(m, ap)
	a = m.M
	if bt != 0 {
		f = bt
		goto p
	}
	c = 361
	goto a
aR:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto X
ax:
	dD = m.Env.PyObject_GetAttr(m, f, bw)
	a = m.M
	j = dD
	goto ay
az:
	au = 361
	if 1073741823 < P {
		c = au
		goto a
	}
	bM = P + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bM
	if bM != 0 {
		c = au
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	c = au
	goto a
aA:
	as = *(*int32)(unsafe.Add(a, uint32(j)+8))
	at = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bz {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bz + 1
aS:
	bA = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bA {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bA + 1
aT:
	bB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bB {
		goto Y
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bC
	if bC != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
Y:
	t = at
	F = as
	bD = b + 12
	bE = 1
	goto aB
aC:
	bK = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bK {
		goto d
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bL
	if bL != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	goto d
aq:
	aw = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bQ {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bQ + 1
aU:
	G = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if G != 0 {
		goto aV
	}
	ax = 0
Z:
	l = ax
	n = aw
	ay = k
	goto ar
aV:
	bR = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bR {
		ax = G
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bR + 1
	ax = G
	goto Z
H:
	cr = *(*int32)(unsafe.Add(a, uint32(d)+92))
	W = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ay
	if W == 0 {
		goto t
	}
	cs = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cs {
		goto t
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ct
	if ct != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
t:
	if n == 0 {
		goto u
	}
	cu = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cu {
		goto u
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cv
	if cv != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
u:
	if l == 0 {
		goto v
	}
	cw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cw {
		goto v
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cx
	if cx != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
v:
	X = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if X == 0 {
		goto w
	}
	cy = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cy {
		goto w
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cz
	if cz != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
w:
	cA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cA
	Y = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if Y == cA {
		goto x
	}
	cB = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cB {
		goto x
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cC
	if cC != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
x:
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cD
	Z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if Z == cD {
		goto y
	}
	cE = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cE {
		goto y
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cF
	if cF != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
y:
	cG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cG
	aa = 361
	if J == cG {
		c = aa
		goto a
	}
	cH = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cH {
		c = aa
		goto a
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cI
	if cI != 0 {
		c = aa
		goto a
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	c = aa
	goto a
j:
	J = 0
	goto H
as:
	bV = m.Env.PyErr_Occurred(m)
	a = m.M
	if bV == 0 {
		goto aW
	}
	dK = m.G17
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = m.Env.PyErr_GivenExceptionMatches(m, bV, dL)
	a = m.M
	if dM == 0 {
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aW:
	bW = Fn9297(m, az)
	a = m.M
	if bW == 0 {
		goto j
	}
	o = bW
	goto G
at:
	dQ = m.Env.PyObject_GetAttr(m, o, bX)
	a = m.M
	p = dQ
	goto au
av:
	aA = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(p)+12))
	b1 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < b1 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = b1 + 1
aX:
	b2 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < b2 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = b2 + 1
aY:
	b3 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b3 {
		goto aa
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = b4
	if b4 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aa:
	u = aB
	I = aA
	b5 = b + 12
	b6 = 1
	goto aw
ae:
	cL = m.Env.PyErr_Occurred(m)
	a = m.M
	if cL == 0 {
		goto ab
	}
	dX = m.G17
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	dZ = m.Env.PyErr_GivenExceptionMatches(m, cL, dY)
	a = m.M
	if dZ != 0 {
		goto aZ
	}
	c = 362
	goto a
ab:
	cM = Fn9297(m, aC)
	a = m.M
	if cM != 0 {
		ab = cM
		goto f
	}
	c = 362
	goto a
aZ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ab
}
func Fn9895(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cx, b, ap, cy, Z, aa, aq, ab, ar, ac, cz, cA, as, cB, at, cC int32
	var au, ad, cD, F, cE, cF, cG, G, av, aw, H, ax, ae, af, ay, cH int32
	var az, cI, aA, I, k, ag, cJ, aB, cK, aC, cL, s, cM, aD, aE, aF int32
	var cN, cO, cP, J, aG, aH, aI, cQ, i, cR, aJ, aK, n, cS, aL, aM int32
	var aN, c, cT, aO, aP, o, aQ, aR, aS, K, cU, p, aT, cV, L, ah int32
	var aU, aV, aW, aX, B, t, aY, aZ, a0, C, a1, a2, a3, a4, a5, a6 int32
	var a7, a8, a9, D, cW, ai, q, cX, ba, aj, bb, ak, bc, cY, N, e int32
	var f, cZ, bd, c0, be, c1, c2, d, c3, c4, c5, c6, bf, c7, c8, al int32
	var bg, bh, c9, da, bi, db, bj, dc, bk, dd, de, g, bl, bm, df, dg int32
	var bn, bo, am, bp, bq, br, bs, bt, bu, j, bv, bw, O, bx, by, bz int32
	var bA, bB, bC, dh, bD, di, bE, dj, dk, dl, bF, dm, dn, do, dp, u int32
	var bG, bH, bI, bJ, P, bK, v, w, x, y, dq, bL, dr, ds, dt, bM int32
	var du, dv, dw, dx, h, bN, bO, bP, bQ, dy, dz, dA, dB, dC, an, bR int32
	var bS, dD, ao, bT, bU, bV, bW, bX, bY, bZ, b0, b1, Q, b2, b3, b4 int32
	var b5, b6, b7, b8, b9, ca, cb, cc, R, cd, ce, cf, cg, ch, ci, l int32
	var S, cj, ck, cl, T, cm, cn, U, co, cp, cq, V, W, z, A, cr int32
	var cs, r, X, ct, cu, Y, cv, cw, E int32
	var dE int64
	_, _, _ = cG, cM, cP
	cx = m.G0
	b = cx - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	ap = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cy
	dE = *(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dE
	if l3 == 0 {
		goto C
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Z < 0 {
		goto e
	}
	if Z == 0 {
		goto C
	}
	switch l2 {
	case 0:
		goto D
	case 1:
		goto E
	case 2:
		goto aa
	default:
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 9214
	cM = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto ac
	}
	aD = s + 4913
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aD
	if l2 < 1 {
		goto ae
	}
	aE = 2
af:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aE
	if l2 < 1 {
		goto ag
	}
	aF = s + 21592
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aF
	cN = m.G15
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = m.Env.PyErr_Format(m, cO, s+102398, b)
	a = m.M
b:
	J = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if J == 0 {
		goto f
	}
	aG = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aG {
		goto f
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = aH
	if aH != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
f:
	aI = m.G1
	Fn9710(m, aI+9150, 646, aI+2355)
	a = m.M
	E = 0
c:
	m.G0 = b + 96
	return E
F:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = i
	if i != 0 {
		goto ai
	}
	cl = 0
aj:
	T = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if T == 0 {
		goto g
	}
	cm = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cm {
		goto g
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cn
	if cn != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
g:
	U = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if U == 0 {
		goto h
	}
	co = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < co {
		goto h
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cp
	if cp != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
h:
	cq = m.G1
	Fn9710(m, cq+9150, 662, cq+2355)
	a = m.M
	V = 0
	W = cl
G:
	if W == 0 {
		r = V
		goto i
	}
	z = V
	A = W
j:
	cr = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cr {
		r = z
		goto i
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cs
	if cs != 0 {
		r = z
		goto i
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	r = z
i:
	X = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if X == 0 {
		goto k
	}
	ct = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ct {
		goto k
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cu
	if cu != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
k:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if Y == 0 {
		E = r
		goto c
	}
	cv = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cv {
		E = r
		goto c
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cw
	if cw != 0 {
		E = r
		goto c
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	E = r
	goto c
ak:
	cQ = m.Env.PyObject_GetAttr(m, k, aB)
	a = m.M
	i = cQ
	goto F
d:
	k = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ag
	cJ = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[139])))
	cK = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(cK)+72))
	if aC == ag {
		goto ak
	}
	cL = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, k, aB)
	a = m.M
	i = cL
	goto F
C:
	switch l2 + -1 {
	case 0:
		ae = 0
		goto H
	case 1:
		goto al
	default:
		goto ab
	}
e:
	G = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if G == 0 {
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < av {
		goto b
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aw
	if aw != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto b
D:
	ac = 0
	cz = m.G1
	cA = Fn9802(m, l3, l1+l2<<2, b+72, ac, b+64, l2, Z, cz+9214, ac)
	a = m.M
	if cA < ac {
		goto e
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if as != 0 {
		ad = as
		goto am
	}
	cB = m.G5
	at = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < at {
		goto an
	}
	cC = m.G5
	*(*int32)(unsafe.Add(a, uint32(cC))) = at + 1
an:
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = au
	ad = au
am:
	if l2 != 0 {
		I = ad
		goto d
	}
	cD = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if cD != 0 {
		I = ad
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 9214
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 102944
	cE = m.G15
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = m.Env.PyErr_Format(m, cF, F+102398, b+32)
	a = m.M
	goto e
E:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	ar = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ar {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = ar + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ab
	goto D
aa:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aq {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aq + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aa
	goto E
H:
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ay {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = ay + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = af
	if ae != 0 {
		I = ae
		goto d
	}
	cH = m.G5
	az = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < az {
		goto ar
	}
	cI = m.G5
	*(*int32)(unsafe.Add(a, uint32(cI))) = az + 1
ar:
	aA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aA
	I = aA
	goto d
al:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ax {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ax + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = H
	ae = H
	goto H
ac:
	aD = s + 5666
	goto ad
ae:
	aE = 1
	goto af
ag:
	aF = s + 102944
	goto ah
ai:
	cR = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[140])))
	n = m.Env.X_PyType_Lookup(m, aJ, aK)
	a = m.M
	if n == 0 {
		goto at
	}
	cS = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(cS)+136))
	if aL != 0 {
		goto au
	}
	aM = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aM {
		c = n
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aM + 1
	c = n
I:
	cT = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[141])))
	o = m.Env.X_PyType_Lookup(m, aO, aP)
	a = m.M
	if o == 0 {
		goto av
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+136))
	if aR != 0 {
		goto aw
	}
	aS = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aS {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aS + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = o
	p = o
	aT = aQ
ay:
	cV = m.G28
	if aT == cV {
		goto az
	}
	B = p
	t = 0
	aY = b + 76
	aZ = -2147483648
aA:
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	C = Fn9722(m, B, aY, aZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	if t == a0 {
		goto l
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a1 {
		goto l
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a2
	if a2 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
l:
	a3 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a3 {
		goto J
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a4
	if a4 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
J:
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a5
	if C == a5 {
		goto m
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a6 {
		goto K
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a7
	if a7 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	a8 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a8 {
		goto L
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a9
	if a9 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	D = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cW = *(*int32)(unsafe.Add(a, uint32(D)+92))
	ai = cW
aB:
	q = *(*int32)(unsafe.Add(a, uint32(ai)))
	if q == 0 {
		goto aC
	}
	cX = m.G5
	if q != cX {
		goto aD
	}
aC:
	ba = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	if ba != 0 {
		ai = ba
		goto aB
	}
	aj = 0
	N = aj
	e = aj
	f = aj
aE:
	cZ = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[142])))
	c0 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	be = *(*int32)(unsafe.Add(a, uint32(c0)+72))
	if be == 0 {
		goto aF
	}
	c1 = m.T0[be].(func(*base.Module, int32, int32) int32)(m, k, bd)
	a = m.M
	d = c1
aG:
	if d != 0 {
		goto aH
	}
	P = 663
n:
	bK = m.G1
	Fn9710(m, bK+9150, P, bK+2355)
	a = m.M
	Fn9711(m, D, b+92, b+84, b+88)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	w = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	x = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = x
	y = m.Env.PyTuple_FromArray(m, b+72, int32(3))
	a = m.M
	if y == 0 {
		goto o
	}
	dq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(dq)+64))
	if bL != 0 {
		goto aI
	}
	dr = m.Env.PyObject_Call(m, c, y, int32(0))
	a = m.M
	h = dr
M:
	bN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bN {
		goto N
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bO
	if bO != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
N:
	bP = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bP {
		goto O
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bQ
	if bQ != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
O:
	if h == 0 {
		goto o
	}
	dy = m.G23
	if h == dy {
		goto P
	}
	dz = m.G24
	if h == dz {
		goto P
	}
	dA = m.G5
	if h != dA {
		goto aJ
	}
P:
	dB = m.G23
	an = base.B2i32(h == dB)
aK:
	bR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bR {
		goto Q
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bS
	if bS != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
Q:
	if an < 0 {
		goto o
	}
	if an != 0 {
		goto aL
	}
	dD = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn9800(m, dD, v, w, x)
	a = m.M
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ao
o:
	cc = *(*int32)(unsafe.Add(a, uint32(D)+92))
	R = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = N
	if R == 0 {
		goto p
	}
	cd = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cd {
		goto p
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ce
	if ce != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
p:
	if e == 0 {
		goto q
	}
	cf = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cf {
		goto q
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cg
	if cg != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	if f == 0 {
		l = d
		goto a
	}
	ch = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ch {
		l = d
		goto a
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ci
	if ci != 0 {
		l = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	l = d
a:
	S = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if S == 0 {
		goto r
	}
	cj = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cj {
		goto r
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ck
	if ck != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
r:
	cl = l
	goto aj
R:
	if bi == 0 {
		goto aM
	}
	j = d
aN:
	bv = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bv {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bv + 1
aO:
	bw = *(*int32)(unsafe.Add(a, uint32(D)+92))
	O = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = N
	if O == 0 {
		goto s
	}
	bx = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bx {
		goto s
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = by
	if by != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
s:
	if e == 0 {
		goto t
	}
	bz = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bz {
		goto t
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bA
	if bA != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	if f == 0 {
		goto u
	}
	bB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bB {
		goto u
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bC
	if bC != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	dh = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[143])))
	di = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(di)+64))
	if bE != 0 {
		goto aP
	}
	dj = m.Env.PyObject_Call(m, c, bD, int32(0))
	a = m.M
	u = dj
S:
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
	if u != 0 {
		goto aQ
	}
	l = j
	goto a
U:
	l = 0
	goto a
at:
	c9 = m.G4
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	m.Env.PyErr_SetObject(m, da, aK)
	a = m.M
	goto U
au:
	aN = m.T0[aL].(func(*base.Module, int32, int32, int32) int32)(m, n, i, aJ)
	a = m.M
	if aN == 0 {
		goto U
	}
	c = aN
	goto I
m:
	al = 0
	bg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bg {
		l = al
		goto a
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bh
	if bh != 0 {
		l = al
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	l = al
	goto a
av:
	c7 = m.G4
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	m.Env.PyErr_SetObject(m, c8, aP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	goto m
aw:
	K = m.T0[aR].(func(*base.Module, int32, int32, int32) int32)(m, o, i, aO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = K
	if K == 0 {
		goto m
	}
	cU = *(*int32)(unsafe.Add(a, uint32(K)+4))
	p = K
	aT = cU
	goto ay
az:
	L = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aU {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aU + 1
aR:
	aV = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aV {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aV + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = L
	aW = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aW {
		goto V
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aX
	if aX != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
V:
	B = L
	t = ah
	aY = b + 72
	aZ = 1
	goto aA
aD:
	bb = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bb {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bb + 1
aT:
	ak = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bc {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bc + 1
aU:
	cY = m.Env.PyException_GetTraceback(m, q)
	a = m.M
	N = q
	e = ak
	f = cY
	goto aE
aF:
	c2 = m.Env.PyObject_GetAttr(m, k, bd)
	a = m.M
	d = c2
	goto aG
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	c3 = m.G23
	if d == c3 {
		goto W
	}
	c4 = m.G24
	if d == c4 {
		goto W
	}
	c5 = m.G5
	if d != c5 {
		goto aV
	}
W:
	c6 = m.G23
	bi = base.B2i32(d == c6)
	goto R
aV:
	bf = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= bf {
		bi = bf
		goto R
	}
	P = 664
	goto n
aM:
	db = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[139])))
	dc = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(dc)+72))
	if bk == 0 {
		goto aW
	}
	dd = m.T0[bk].(func(*base.Module, int32, int32) int32)(m, k, bj)
	a = m.M
	g = dd
aX:
	bl = 665
	if g == 0 {
		P = bl
		goto n
	}
	bm = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bm {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bm + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = I
	df = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	bn = m.Env.PyObject_VectorcallMethod(m, dg, b+72, int32(-2147483646), int32(0))
	a = m.M
	bo = *(*int32)(unsafe.Add(a, uint32(g)))
	if bo < 1073741824 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
v:
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bs
	if bn == bs {
		P = bl
		goto n
	}
	bt = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bt {
		goto X
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bu
	if bu != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	j = bn
	goto aN
aW:
	de = m.Env.PyObject_GetAttr(m, k, bj)
	a = m.M
	g = de
	goto aX
aZ:
	am = bo + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = am
	if am == 0 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	bq = am
a1:
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = br
	if br != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto v
a0:
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	bp = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bp {
		goto v
	}
	bq = bp
	goto a1
aP:
	dk = m.G1
	dl = m.Env.Py_EnterRecursiveCall(m, dk+10679)
	a = m.M
	if dl != 0 {
		goto Y
	}
	bF = m.T0[bE].(func(*base.Module, int32, int32, int32) int32)(m, c, bD, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bF != 0 {
		u = bF
		goto S
	}
	dm = m.Env.PyErr_Occurred(m)
	a = m.M
	if dm != 0 {
		goto Y
	}
	dn = m.G1
	do = m.G16
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	m.Env.PyErr_SetString(m, dp, dn+42561)
	a = m.M
Y:
	u = 0
	goto S
aQ:
	bI = *(*int32)(unsafe.Add(a, uint32(u)))
	if !(bI <= 1073741823) {
		z = j
		A = j
		goto j
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bJ
	if bJ != 0 {
		z = j
		A = j
		goto j
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	z = j
	A = j
	goto j
aI:
	ds = m.G1
	dt = m.Env.Py_EnterRecursiveCall(m, ds+10679)
	a = m.M
	if dt != 0 {
		goto Z
	}
	bM = m.T0[bL].(func(*base.Module, int32, int32, int32) int32)(m, c, y, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bM != 0 {
		h = bM
		goto M
	}
	du = m.Env.PyErr_Occurred(m)
	a = m.M
	if du != 0 {
		goto Z
	}
	dv = m.G1
	dw = m.G16
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	m.Env.PyErr_SetString(m, dx, dv+42561)
	a = m.M
Z:
	h = 0
	goto M
aJ:
	dC = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	an = dC
	goto aK
aL:
	if v == 0 {
		goto w
	}
	bT = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bT {
		goto w
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bU
	if bU != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
w:
	bV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bV
	if w == bV {
		goto x
	}
	bW = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bW {
		goto x
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bX
	if bX != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
x:
	bY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bY
	if x == bY {
		goto y
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bZ {
		goto y
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = b0
	if b0 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
y:
	b1 = *(*int32)(unsafe.Add(a, uint32(D)+92))
	Q = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = N
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b2
	if Q == b2 {
		goto z
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < b3 {
		goto z
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = b4
	if b4 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
z:
	if e == 0 {
		goto A
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b5 {
		goto A
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b6
	if b6 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
A:
	if f == 0 {
		goto B
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b7 {
		goto B
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b8
	if b8 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	b9 = m.G5
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	if !(ca <= 1073741823) {
		V = b9
		W = d
		goto G
	}
	cb = m.G5
	*(*int32)(unsafe.Add(a, uint32(cb))) = ca + 1
	V = cb
	W = d
	goto G
}
func Fn10576(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var dl, c, b, dm, dn, aZ, do, dp, dq, dr, ar, a0, ds, dt, a1, a2 int32
	var du, as, dv, J, a3, a4, dw, dx, dy, a5, y, K, dz, dA, a6, dB int32
	var at, dC, L, a7, a8, dD, dE, dF, a9, o, au, av, dG, N, dH, dI int32
	var aw, ax, ba, bb, bc, bd, be, O, D, bf, p, bg, bh, bi, bj, bk int32
	var bl, bm, dJ, dK, dL, dM, bn, bo, bp, ay, bq, br, bs, Z, bt, bu int32
	var aa, az, aA, aB, aC, bv, dN, bw, aD, bx, by, bz, bA, bB, aE, aF int32
	var q, dO, bC, dP, bD, dQ, dR, r, bE, bF, bG, dS, dT, aG, aH, bH int32
	var bI, bJ, bK, E, bL, P, bM, dU, f, bN, bO, bP, bQ, bR, dV, dW int32
	var bS, bT, bU, bV, ab, dX, bW, dY, aI, ac, ad, ae, bX, n, z, t int32
	var u, F, dZ, d0, bY, d1, aJ, bZ, aK, b0, aL, b1, aM, b2, b3, d2 int32
	var d3, d4, b4, b5, b6, G, b7, b8, b9, ca, aN, d5, cb, d6, cc, Q int32
	var d7, cd, ce, cf, af, cg, ch, d8, d9, ea, eb, ec, ci, g, cj, ck int32
	var ag, cl, cm, H, cn, I, ed, ee, d, co, cp, cq, ef, eg, cr, cs int32
	var ah, ct, eh, cu, aO, cv, cw, R, ei, ej, ek, el, cx, cy, cz, em int32
	var en, eo, ai, cA, aP, cB, aQ, cC, cD, S, T, cE, cF, h, cG, cH int32
	var ep, aR, s, U, eq, er, cI, cJ, cK, cL, cM, V, W, aj, cN, cO int32
	var ak, cP, cQ, cR, cS, aS, es, cT, et, eu, ev, X, ew, cU, cV, cW int32
	var al, cX, cY, ex, ey, ez, eA, eB, cZ, c0, c1, c2, c3, eC, c4, c5 int32
	var eD, eE, eF, aT, aU, aV, c6, c7, c8, v, w, x, aW, c9, da, A int32
	var B, C, db, am, an, ao, ap, aX, dc, dd, i, j, k, l, de, df int32
	var dg, dh, di, dj, e, aY, eG, dk, aq, Y int32
	_, _, _, _, _ = ec, el, eo, eB, eF
	dl = m.G0
	c = dl - 80
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	dm = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch dm {
	case 0:
		goto ac
	case 1:
		goto ad
	case 2:
		goto ae
	case 3:
		goto af
	default:
		Y = 0
	}
f:
	m.G0 = c + 80
	return Y
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn10351(m, l0)
	a = m.M
	Y = aq
	goto f
a:
	aY = 0
	eG = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if eG == aY {
		aq = aY
		goto g
	}
	dk = m.G1
	Fn10480(m)
	a = m.M
	Fn10340(m, dk+12365, e, dk+2409)
	a = m.M
	aq = aY
	goto g
b:
	if k == 0 {
		goto j
	}
	de = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < de {
		goto j
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = df
	if df != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	if l == 0 {
		goto k
	}
	dg = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dg {
		goto k
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dh
	if dh != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
k:
	if i == 0 {
		e = j
		goto a
	}
	di = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < di {
		e = j
		goto a
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dj
	if dj != 0 {
		e = j
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	e = j
	goto a
w:
	aX = 0
	dc = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dc {
		i = aX
		j = an
		k = ao
		l = ap
		goto b
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dd
	if dd != 0 {
		i = aX
		j = an
		k = ao
		l = ap
		goto b
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	i = aX
	j = an
	k = ao
	l = ap
	goto b
x:
	i = 0
	j = 829
	k = g
	l = db
	goto b
c:
	i = 0
	j = A
	k = B
	l = C
	goto b
d:
	aW = 0
	c9 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < c9 {
		A = w
		B = x
		C = aW
		goto c
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = da
	if da != 0 {
		A = w
		B = x
		C = aW
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	A = w
	B = x
	C = aW
	goto c
y:
	c6 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < c6 {
		goto z
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = c7
	if c7 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
z:
	c8 = 829
	if aU != 0 {
		am = aU
		an = c8
		ao = g
		ap = aV
		goto w
	}
	A = c8
	B = g
	C = aV
	goto c
A:
	c2 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < c2 {
		goto B
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = c3
	if c3 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
B:
	eC = Fn10502(m)
	a = m.M
	if eC != 0 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = c1
	c4 = m.G1
	if s != 0 {
		goto ah
	}
	c5 = 21592
ai:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = c4 + c5
	eD = m.G35
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = m.Env.PyErr_Format(m, eE, c4+44210, c+48)
	a = m.M
ag:
	aT = 0
	if s == aT {
		db = aT
		goto x
	}
	aU = 0
	aV = aT
	goto y
C:
	i = 0
	j = 830
	k = cZ
	l = c0
	goto b
D:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ci
	if ag == 0 {
		goto l
	}
	cl = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cl {
		goto l
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cm
	if cm != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
l:
	H = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cn {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = cn + 1
aj:
	I = 0
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = I
	ed = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = H
	d = m.Env.PyObject_VectorcallMethod(m, ee, c+68, int32(-2147483647), I)
	a = m.M
	co = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < co {
		goto E
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cp
	if cp != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
E:
	if d == 0 {
		db = I
		goto x
	}
	cq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ef = m.G29
	if cq == ef {
		goto ak
	}
	eg = m.G12
	if cq != eg {
		goto al
	}
	cr = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cr != 2 {
		R = cr
		goto F
	}
	cs = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(cs)))
	ct = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ct {
		cu = cs
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = ct + 1
	eh = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cu = eh
am:
	aO = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(aO)))
	if cv <= 1073741823 {
		aQ = aO
		cC = ah
		cD = cv
		goto G
	}
	S = aO
	T = ah
H:
	cE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cE {
		V = S
		W = T
		goto h
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cF
	if cF == 0 {
		cK = S
		cL = d
		cM = T
		goto I
	}
	V = S
	W = T
h:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = W
	if aj == 0 {
		goto m
	}
	cN = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cN {
		goto m
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cO
	if cO != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
m:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = V
	if ak == 0 {
		goto n
	}
	cP = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cP {
		goto n
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cQ
	if cQ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
n:
	cR = *(*int32)(unsafe.Add(a, uint32(b)+32))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(cS)+56))
	if aS == 0 {
		goto J
	}
	es = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	if es == 0 {
		goto J
	}
	cT = 830
	et = *(*int32)(unsafe.Add(a, uint32(b)+24))
	eu = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ev = m.G5
	X = m.Env.PySlice_New(m, et, eu, ev)
	a = m.M
	if X == 0 {
		A = cT
		B = g
		C = I
		goto c
	}
	ew = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	cU = m.T0[ew].(func(*base.Module, int32, int32) int32)(m, cR, X)
	a = m.M
	cV = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cV {
		goto K
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cW
	if cW != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
K:
	if cU == 0 {
		A = cT
		B = g
		C = I
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ck
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cj
	al = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if al == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	cX = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cX {
		goto o
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cY
	if cY != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	Y = cU
	goto f
i:
	b7 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < b7 {
		goto L
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = b8
	if b8 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
L:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(ca)+56))
	if aN == 0 {
		goto M
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	if d5 == 0 {
		goto M
	}
	cb = 834
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cc = m.G5
	Q = m.Env.PySlice_New(m, d6, cc, cc)
	a = m.M
	if Q == 0 {
		e = cb
		goto a
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	cd = m.T0[d7].(func(*base.Module, int32, int32) int32)(m, b9, Q)
	a = m.M
	ce = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ce {
		goto N
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cf
	if cf != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
N:
	if cd == 0 {
		e = cb
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if af == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	cg = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cg {
		goto p
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ch
	if ch != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	Y = cd
	goto f
an:
	m.Env.PyErr_Clear(m)
	a = m.M
	G = n
	goto i
O:
	b6 = 0
	i = b6
	j = b4
	k = b5
	l = b6
	goto b
ao:
	b2 = m.T0[t].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if b2 != 0 {
		ci = b2
		g = n
		cj = z
		ck = t
		goto D
	}
	b3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b3 == 0 {
		G = n
		goto i
	}
	d2 = m.G30
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = Fn10362(m, b3, d3)
	a = m.M
	if d4 != 0 {
		goto an
	}
	b4 = 828
	b5 = n
	goto O
P:
	dZ = *(*int32)(unsafe.Add(a, uint32(u)+4))
	d0 = m.G12
	bY = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if dZ != d0 {
		goto ap
	}
	if bY <= F {
		G = u
		goto i
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(d1+F<<2)))
	bZ = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if bZ < 1073741824 {
		aL = aJ
		b1 = bZ
		goto Q
	}
	aM = aJ
R:
	ci = aM
	g = u
	cj = F + 1
	ck = 0
	goto D
e:
	if t != 0 {
		goto ao
	}
	u = n
	F = z
	goto P
q:
	dO = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[148])))
	dP = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(dP)+72))
	if bD == 0 {
		goto aq
	}
	dQ = m.T0[bD].(func(*base.Module, int32, int32) int32)(m, q, bC)
	a = m.M
	r = dQ
ar:
	if r != 0 {
		goto as
	}
	bE = 0
	am = q
	an = 828
	ao = bE
	ap = bE
	goto w
r:
	i = 0
	j = 832
	k = aE
	l = aF
	goto b
af:
	if l2 != 0 {
		goto at
	}
	e = 834
	goto a
ae:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+36))
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = az
	if l2 == az {
		aE = aa
		aF = az
		goto r
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aC = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bv = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bv {
		bw = aC
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bv + 1
	dN = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bw = dN
au:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bx {
		n = aa
		z = aA
		t = aB
		goto e
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = by
	if by != 0 {
		n = aa
		z = aA
		t = aB
		goto e
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	n = aa
	z = aA
	t = aB
	goto e
ad:
	y = *(*int32)(unsafe.Add(a, uint32(b)+36))
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = K
	if l2 == K {
		cZ = y
		c0 = K
		goto C
	}
	dz = *(*int32)(unsafe.Add(a, uint32(b)+44))
	dA = *(*int32)(unsafe.Add(a, uint32(b)+40))
	a6 = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[146])))
	at = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[150])))
	dC = *(*int32)(unsafe.Add(a, uint32(at)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, dB, at, dC)
	a = m.M
	if L == 0 {
		goto av
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < a7 {
		o = L
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = a7 + 1
	o = L
S:
	au = 832
	av = 0
	dG = *(*int32)(unsafe.Add(a, uint32(b)+8))
	N = Fn10494(m, dG, 1, av)
	a = m.M
	if N == av {
		i = o
		j = au
		k = y
		l = av
		goto b
	}
	dH = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dI = m.G28
	if dH == dI {
		goto aw
	}
	be = c + 72
	O = o
	D = 0
	bf = -2147483647
ax:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = N
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = D
	p = Fn10330(m, O, be, bf)
	a = m.M
	if D == 0 {
		goto s
	}
	bg = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bg {
		goto s
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bh
	if bh != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
s:
	bi = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bi {
		goto T
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bj
	if bj != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
T:
	bk = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bk {
		goto U
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bl
	if bl != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
U:
	if p == 0 {
		b4 = au
		b5 = y
		goto O
	}
	bm = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bm {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bm + 1
ay:
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = dK
	dL = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = p
	bn = 0
	bo = m.Env.PyObject_VectorcallMethod(m, dM, c+68, int32(-2147483645), bn)
	a = m.M
	bp = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bp {
		goto t
	}
	ay = bp + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ay
	if ay != 0 {
		br = ay
		goto az
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bq {
		goto t
	}
	br = bq
az:
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bs
	if bs != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
t:
	if bo == 0 {
		A = au
		B = y
		C = bn
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dz
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dA
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if Z == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bt = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bt {
		goto u
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bu
	if bu != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	Y = bo
	goto f
ac:
	dn = m.G5
	if l2 == dn {
		goto aA
	}
	aZ = 826
	if l2 == 0 {
		e = aZ
		goto a
	}
	do = m.G1
	dp = m.G15
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	m.Env.PyErr_SetString(m, dq, do+26685)
	a = m.M
	e = aZ
	goto a
aA:
	dr = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[145])))
	a0 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < a0 {
		a1 = ar
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = a0 + 1
	ds = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[145])))
	a1 = dt
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a1
	a2 = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[146])))
	as = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[147])))
	dv = *(*int32)(unsafe.Add(a, uint32(as)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, du, as, dv)
	a = m.M
	if J == 0 {
		goto aC
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a3 {
		q = J
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = a3 + 1
	q = J
	goto q
aC:
	a4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a4 == 0 {
		goto V
	}
	dw = m.G17
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = m.Env.PyErr_GivenExceptionMatches(m, a4, dx)
	a = m.M
	if dy != 0 {
		goto aD
	}
	e = 828
	goto a
V:
	a5 = Fn10347(m, as)
	a = m.M
	if a5 != 0 {
		q = a5
		goto q
	}
	e = 828
	goto a
aD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto V
av:
	a8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a8 == 0 {
		goto aE
	}
	dD = m.G17
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = m.Env.PyErr_GivenExceptionMatches(m, a8, dE)
	a = m.M
	if dF == 0 {
		aE = y
		aF = K
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aE:
	a9 = Fn10347(m, at)
	a = m.M
	if a9 == 0 {
		aE = y
		aF = K
		goto r
	}
	o = a9
	goto S
aw:
	aw = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(o)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ba {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = ba + 1
aF:
	bb = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bb {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bb + 1
aG:
	bc = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bc {
		goto W
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bd
	if bd != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
W:
	be = c + 68
	O = aw
	D = ax
	bf = 2
	goto ax
at:
	bz = m.G5
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < bA {
		aq = bz
		goto g
	}
	bB = m.G5
	*(*int32)(unsafe.Add(a, uint32(bB))) = bA + 1
	aq = bB
	goto g
aq:
	dR = m.Env.PyObject_GetAttr(m, q, bC)
	a = m.M
	r = dR
	goto ar
as:
	bF = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bF {
		goto X
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bG
	if bG != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
X:
	dS = *(*int32)(unsafe.Add(a, uint32(r)+4))
	dT = m.G28
	if dS == dT {
		goto aH
	}
	E = 0
	bL = c + 72
	P = r
	bM = -2147483647
aI:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = E
	dU = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = dU
	f = Fn10330(m, P, bL, bM)
	a = m.M
	if E == 0 {
		goto v
	}
	bN = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bN {
		goto v
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bO
	if bO != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
v:
	bP = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bP {
		goto Y
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bQ
	if bQ != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
Y:
	if f != 0 {
		goto aJ
	}
	e = 828
	goto a
aH:
	aG = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bH {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bH + 1
aK:
	bI = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bI {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bI + 1
aL:
	bJ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bJ {
		goto Z
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bK
	if bK != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
Z:
	E = aH
	bL = c + 68
	P = aG
	bM = 2
	goto aI
aJ:
	bR = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dV = m.G12
	if bR == dV {
		goto aM
	}
	dW = m.G29
	if bR != dW {
		goto aN
	}
aM:
	bS = *(*int32)(unsafe.Add(a, uint32(f)))
	if bS <= 1073741823 {
		goto aO
	}
	u = f
	F = 0
	goto P
aa:
	if 1073741823 < aI {
		n = ac
		z = ad
		t = ae
		goto e
	}
	bX = aI + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bX
	if bX != 0 {
		n = ac
		z = ad
		t = ae
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	n = ac
	z = ad
	t = ae
	goto e
aN:
	bV = 828
	ab = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if ab != 0 {
		goto aP
	}
	v = f
	w = bV
	x = 0
	goto d
aO:
	bT = bS + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = bT
	bU = 0
	aI = bT
	ac = f
	ad = bU
	ae = bU
	goto aa
aP:
	dX = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(dX)+112))
	if bW == 0 {
		v = f
		w = bV
		x = ab
		goto d
	}
	dY = *(*int32)(unsafe.Add(a, uint32(f)))
	aI = dY
	ac = ab
	ad = -1
	ae = bW
	goto aa
Q:
	*(*int32)(unsafe.Add(a, uint32(aL))) = b1 + 1
	aM = aL
	goto R
ap:
	if bY <= F {
		G = u
		goto i
	}
	aK = *(*int32)(unsafe.Add(a, uint32(u+F<<2+16)))
	b0 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < b0 {
		aM = aK
		goto R
	}
	aL = aK
	b1 = b0
	goto Q
M:
	d8 = *(*int32)(unsafe.Add(a, uint32(ca)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = d8
	d9 = m.G1
	ea = m.G15
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	ec = m.Env.PyErr_Format(m, eb, d9+60018, c+64)
	a = m.M
	e = 834
	goto a
I:
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
	V = cK
	W = cM
	goto h
al:
	h = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if h != 0 {
		goto aQ
	}
	v = d
	w = 829
	x = g
	goto d
G:
	*(*int32)(unsafe.Add(a, uint32(aQ))) = cD + 1
	S = aQ
	T = cC
	goto H
aR:
	ai = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cA = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cA {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = cA + 1
aS:
	aP = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cB = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741824 <= cB {
		S = aP
		T = ai
		goto H
	}
	aQ = aP
	cC = ai
	cD = cB
	goto G
F:
	if R < 3 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 2
	ei = m.G1
	ej = m.G35
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	el = m.Env.PyErr_Format(m, ek, ei+102482, c+16)
	a = m.M
	v = d
	w = 829
	x = g
	goto d
ak:
	cw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cw == 2 {
		goto aR
	}
	R = cw
	goto F
aT:
	cx = 829
	if R < 0 {
		v = d
		w = cx
		x = g
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = R
	cy = m.G1
	if R == 1 {
		goto aU
	}
	cz = 21592
aV:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = cy + cz
	em = m.G35
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	eo = m.Env.PyErr_Format(m, en, cy+44210, c+32)
	a = m.M
	v = d
	w = cx
	x = g
	goto d
aU:
	cz = 102944
	goto aV
aQ:
	cG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cG {
		goto ab
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cH
	if cH != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ab:
	ep = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(ep)+112))
	s = m.T0[aR].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if s == 0 {
		c1 = 0
		goto A
	}
	U = m.T0[aR].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if U == 0 {
		c1 = 1
		goto A
	}
	eq = m.T0[aR].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	er = Fn10500(m, eq, 2)
	a = m.M
	if !(0 <= er) {
		aU = U
		aV = h
		goto y
	}
	cI = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cI {
		V = U
		W = s
		goto h
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cJ
	if cJ != 0 {
		V = U
		W = s
		goto h
	}
	cK = U
	cL = h
	cM = s
	goto I
J:
	ex = *(*int32)(unsafe.Add(a, uint32(cS)+12))
	*(*int32)(unsafe.Add(a, uint32(c))) = ex
	ey = m.G1
	ez = m.G15
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	eB = m.Env.PyErr_Format(m, eA, ey+60018, c)
	a = m.M
	cZ = g
	c0 = I
	goto C
ah:
	c5 = 102944
	goto ai
}
func Fn10599(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aY, df, b, dg, aA, aB, aZ, aC, dh, di, s, ac, dj, dk, dl, ad int32
	var a0, w, a1, dm, aD, dn, K, a2, do, ae, dp, dq, dr, a3, a4, a5 int32
	var a6, ds, dt, du, aE, dv, aF, L, a7, dw, dx, a8, dy, aG, dz, N int32
	var a9, ba, dA, dB, dC, bb, n, dD, bc, dE, bd, dF, dG, e, be, bf int32
	var bg, dH, aH, dI, O, bh, bi, dJ, dK, dL, bj, o, dM, bk, dN, bl int32
	var dO, dP, x, bm, bn, dQ, dR, aI, aJ, bo, bp, bq, br, bs, y, P int32
	var bt, dS, dT, z, bu, bv, bw, bx, by, bz, bA, bB, dU, dV, dW, bC int32
	var bD, bE, bF, dX, aK, dY, Q, bG, bH, dZ, d0, d1, bI, p, d2, bJ int32
	var d3, bK, d4, d5, q, bL, bM, d6, d7, aL, aM, bN, bO, bP, bQ, bR int32
	var A, R, bS, c, bT, bU, bV, bW, bX, bY, d8, d9, ea, eb, bZ, b0 int32
	var af, b1, b2, b3, b4, ag, b5, b6, aN, ec, ed, d, b7, b8, b9, ee int32
	var ef, ca, cb, ah, cc, eg, cd, aO, ce, cf, S, eh, ei, ej, ek, cg int32
	var ch, ci, el, em, en, ai, cj, aP, ck, cl, aQ, cm, T, U, cn, co int32
	var g, cp, cq, cr, eo, aR, r, V, ep, eq, cs, ct, cu, cv, cw, f int32
	var l, cx, cy, er, es, aS, cz, cA, aj, B, C, D, E, F, cB, cC int32
	var cD, ak, et, cE, eu, ev, cF, cG, cH, cI, cJ, ew, cK, cL, ex, ey int32
	var ez, aT, al, am, cM, cN, cO, cP, cQ, cR, cS, cT, G, H, I, J int32
	var cU, an, ao, ap, aq, cV, cW, W, X, Y, ar, as, at, cX, cY, au int32
	var cZ, c0, c1, c2, c3, Z, aa, c4, h, i, j, k, c5, aU, aV, aW int32
	var aX, av, aw, ax, ay, c6, c7, t, u, v, c8, c9, da, db, az, dc int32
	var dd, de, ab int32
	var eA int64
	_, _, _, _, _ = dl, dr, ek, en, ez
	aY = 0
	df = m.G0
	b = df - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aY
	dg = m.G1
	eA = *(*int64)(unsafe.Add(a, uint32(dg)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eA
	if l3 == aY {
		goto r
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aA < 0 {
		goto b
	}
	if aA == 0 {
		goto r
	}
	switch l2 {
	case 0:
		goto s
	case 1:
		goto ad
	default:
	}
ae:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	ae = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ae + 54634
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ae + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ae + 102944
	dp = m.G15
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = m.Env.PyErr_Format(m, dq, ae+102398, b+48)
	a = m.M
b:
	de = m.G1
	Fn10340(m, de+54621, 1244, de+2409)
	a = m.M
	ab = 0
f:
	m.G0 = b + 128
	return ab
g:
	if t == 0 {
		goto k
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < c8 {
		goto k
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = c9
	if c9 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
k:
	if u == 0 {
		goto l
	}
	da = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < da {
		goto l
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = db
	if db != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
l:
	az = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if az == 0 {
		ab = v
		goto f
	}
	dc = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dc {
		ab = v
		goto f
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dd
	if dd != 0 {
		ab = v
		goto f
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	ab = v
	goto f
t:
	c6 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < c6 {
		t = aw
		u = ax
		v = ay
		goto g
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = c7
	if c7 != 0 {
		t = aw
		u = ax
		v = ay
		goto g
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	t = aw
	u = ax
	v = ay
	goto g
u:
	if aU == 0 {
		t = aV
		u = aW
		v = aX
		goto g
	}
	av = aU
	aw = aV
	ax = aW
	ay = aX
	goto t
a:
	c5 = m.G1
	Fn10340(m, c5+54621, k, c5+2409)
	a = m.M
	aU = h
	aV = i
	aW = j
	aX = 0
	goto u
d:
	c4 = 0
	h = Z
	i = c4
	j = c4
	k = aa
	goto a
v:
	Z = 0
	aa = 1247
	goto d
m:
	Z = 0
	aa = 1248
	goto d
w:
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
	h = cZ
	i = c1
	j = c2
	k = c3
	goto a
x:
	cX = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cX {
		Z = ar
		aa = at
		goto d
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cY
	au = 0
	if cY != 0 {
		h = ar
		i = au
		j = au
		k = at
		goto a
	}
	cZ = ar
	c0 = as
	c1 = au
	c2 = au
	c3 = at
	goto w
h:
	if Y == 0 {
		Z = W
		aa = X
		goto d
	}
	ar = W
	as = Y
	at = X
	goto x
y:
	cV = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cV {
		W = an
		X = ap
		Y = aq
		goto h
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cW
	if cW != 0 {
		W = an
		X = ap
		Y = aq
		goto h
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	W = an
	X = ap
	Y = aq
	goto h
z:
	cU = 0
	an = cU
	ao = e
	ap = 1248
	aq = cU
	goto y
A:
	Z = 0
	aa = 1250
	goto d
e:
	if H == 0 {
		W = G
		X = I
		Y = J
		goto h
	}
	an = G
	ao = H
	ap = I
	aq = J
	goto y
B:
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
	G = cP
	H = cR
	I = cS
	J = cT
	goto e
af:
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cN
	cO = 1252
	if cN != 0 {
		G = c
		H = al
		I = cO
		J = am
		goto e
	}
	cP = c
	cQ = r
	cR = al
	cS = cO
	cT = am
	goto B
ag:
	h = c
	i = 0
	j = aT
	k = 1252
	goto a
C:
	cM = *(*int32)(unsafe.Add(a, uint32(r)))
	if cM <= 1073741823 {
		goto af
	}
	G = c
	H = al
	I = 1252
	J = am
	goto e
D:
	cI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cI {
		goto E
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cJ
	if cJ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
E:
	ew = Fn10502(m)
	a = m.M
	if ew != 0 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cH
	cK = m.G1
	if r != 0 {
		goto ai
	}
	cL = 21592
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cK + cL
	ex = m.G35
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	ez = m.Env.PyErr_Format(m, ey, cK+44210, b+32)
	a = m.M
ah:
	aT = 0
	if r == aT {
		goto ag
	}
	al = aT
	am = 0
	goto C
ak:
	ak = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if ak != 0 {
		goto al
	}
	h = c
	i = bX
	j = 0
	k = 1254
	goto a
am:
	*(*int32)(unsafe.Add(a, uint32(aj)+16)) = aS
	cD = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cD {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = cD + 1
an:
	*(*int32)(unsafe.Add(a, uint32(aj)+20)) = l
	av = c
	aw = f
	ax = l
	ay = aj
	goto t
i:
	cB = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cB {
		h = B
		i = D
		j = E
		k = F
		goto a
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cC
	if cC == 0 {
		cZ = B
		c0 = C
		c1 = D
		c2 = E
		c3 = F
		goto w
	}
	h = B
	i = D
	j = E
	k = F
	goto a
F:
	if b5 == 0 {
		goto ak
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b6 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b6 + 1
ao:
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aN
	ec = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	d = m.Env.PyObject_VectorcallMethod(m, ed, b+112, int32(-2147483647), aN)
	a = m.M
	b7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b7 {
		goto G
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b8
	if b8 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
G:
	if d != 0 {
		goto ap
	}
	h = c
	i = aN
	j = 0
	k = 1252
	goto a
H:
	b1 = *(*int32)(unsafe.Add(a, uint32(af)))
	if b1 <= 1073741823 {
		goto aq
	}
	b2 = 0
	G = b2
	H = e
	I = 1248
	J = b2
	goto e
c:
	bF = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[146])))
	aK = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[153])))
	dY = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, dX, aK, dY)
	a = m.M
	if Q == 0 {
		goto ar
	}
	bG = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bG {
		p = Q
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = bG + 1
	p = Q
I:
	d2 = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[155])))
	d3 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(d3)+72))
	if bK == 0 {
		goto as
	}
	d4 = m.T0[bK].(func(*base.Module, int32, int32) int32)(m, p, bJ)
	a = m.M
	q = d4
at:
	if q != 0 {
		goto au
	}
	ar = 0
	as = p
	at = 1250
	goto x
n:
	a8 = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[146])))
	aG = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[156])))
	dz = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, dy, aG, dz)
	a = m.M
	if N == 0 {
		goto av
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < a9 {
		n = N
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = a9 + 1
	n = N
J:
	dD = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[157])))
	dE = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(dE)+72))
	if bd == 0 {
		goto aw
	}
	dF = m.T0[bd].(func(*base.Module, int32, int32) int32)(m, n, bc)
	a = m.M
	e = dF
ax:
	if e == 0 {
		af = n
		goto H
	}
	be = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < be {
		goto K
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bf
	if bf != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
K:
	bg = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[146])))
	aH = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[156])))
	dI = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, dH, aH, dI)
	a = m.M
	if O == 0 {
		goto ay
	}
	bh = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bh {
		o = O
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bh + 1
	o = O
L:
	dM = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[158])))
	dN = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(dN)+72))
	if bl == 0 {
		goto az
	}
	dO = m.T0[bl].(func(*base.Module, int32, int32) int32)(m, o, bk)
	a = m.M
	x = dO
aA:
	if x == 0 {
		af = o
		goto H
	}
	bm = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bm {
		goto M
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bn
	if bn != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
M:
	dQ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dR = m.G28
	if dQ == dR {
		goto aB
	}
	bs = b + 116
	y = 0
	P = e
	bt = -2147483646
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = x
	dS = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dT
	z = Fn10330(m, P, bs, bt)
	a = m.M
	if y == 0 {
		goto o
	}
	bu = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bu {
		goto o
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bv
	if bv != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
o:
	bw = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bw {
		goto N
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bx
	if bx != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
N:
	by = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < by {
		goto O
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bz
	if bz != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
O:
	if z == 0 {
		goto m
	}
	bA = 0
	bB = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[146])))
	dV = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[153])))
	dW = m.Env.PyDict_SetItem(m, dU, dV, z)
	a = m.M
	if bA <= dW {
		goto aD
	}
	bC = 0
	B = bA
	C = z
	D = bC
	E = bC
	F = 1248
	goto i
P:
	if 1073741823 < aF {
		goto Q
	}
	a7 = aF + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = a7
	if a7 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	dw = m.G5
	if L == dw {
		goto n
	}
	goto c
aE:
	a6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a6 == 0 {
		goto aF
	}
	ds = m.G17
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = m.Env.PyErr_GivenExceptionMatches(m, a6, dt)
	a = m.M
	if du == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aF:
	aE = Fn10347(m, aD)
	a = m.M
	if aE == 0 {
		goto v
	}
	dv = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = dv
	L = aE
	goto P
aG:
	a5 = a2 + 1
	*(*int32)(unsafe.Add(a, uint32(K))) = a5
	aF = a5
	L = K
	goto P
aH:
	if s == 0 {
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a3 {
		goto b
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a4
	if a4 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto b
p:
	a1 = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[146])))
	aD = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[153])))
	dn = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, dm, aD, dn)
	a = m.M
	if K == 0 {
		goto aE
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(K)))
	if a2 < 1073741824 {
		goto aG
	}
	do = m.G5
	if K == do {
		goto n
	}
	goto c
r:
	if l2 != 1 {
		goto ae
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	a0 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < a0 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = a0 + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ad
	w = ad
	goto p
s:
	aC = 0
	dh = m.G1
	di = Fn10470(m, l3, l1+l2<<2, b+112, aC, b+108, l2, aA, dh+54634, aC)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if di < aC {
		goto aH
	}
	if l2 != 0 {
		w = s
		goto p
	}
	if s != 0 {
		w = s
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ac + 54634
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ac + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ac + 102944
	dj = m.G15
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = m.Env.PyErr_Format(m, dk, ac+102398, b+80)
	a = m.M
	goto b
ad:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < aZ {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = aZ + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aB
	goto s
Q:
	dx = m.G5
	if L != dx {
		goto c
	}
	goto n
av:
	ba = m.Env.PyErr_Occurred(m)
	a = m.M
	if ba == 0 {
		goto aK
	}
	dA = m.G17
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	dC = m.Env.PyErr_GivenExceptionMatches(m, ba, dB)
	a = m.M
	if dC == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aK:
	bb = Fn10347(m, aG)
	a = m.M
	if bb == 0 {
		goto m
	}
	n = bb
	goto J
aw:
	dG = m.Env.PyObject_GetAttr(m, n, bc)
	a = m.M
	e = dG
	goto ax
ay:
	bi = m.Env.PyErr_Occurred(m)
	a = m.M
	if bi == 0 {
		goto aL
	}
	dJ = m.G17
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = m.Env.PyErr_GivenExceptionMatches(m, bi, dK)
	a = m.M
	if dL == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aL:
	bj = Fn10347(m, aH)
	a = m.M
	if bj == 0 {
		goto z
	}
	o = bj
	goto L
az:
	dP = m.Env.PyObject_GetAttr(m, o, bk)
	a = m.M
	x = dP
	goto aA
aB:
	aI = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bo {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bo + 1
aM:
	bp = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bp {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bp + 1
aN:
	bq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bq {
		goto R
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = br
	if br != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
R:
	bs = b + 112
	y = aJ
	P = aI
	bt = 3
	goto aC
aD:
	bD = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bD {
		goto c
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bE
	if bE != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto c
ar:
	bH = m.Env.PyErr_Occurred(m)
	a = m.M
	if bH == 0 {
		goto aO
	}
	dZ = m.G17
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d1 = m.Env.PyErr_GivenExceptionMatches(m, bH, d0)
	a = m.M
	if d1 == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aO:
	bI = Fn10347(m, aK)
	a = m.M
	if bI == 0 {
		goto A
	}
	p = bI
	goto I
as:
	d5 = m.Env.PyObject_GetAttr(m, p, bJ)
	a = m.M
	q = d5
	goto at
au:
	bL = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bL {
		goto S
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bM
	if bM != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
S:
	d6 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	d7 = m.G28
	if d6 == d7 {
		goto aP
	}
	bR = b + 116
	A = 0
	R = q
	bS = -2147483647
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = A
	c = Fn10330(m, R, bR, bS)
	a = m.M
	if A == 0 {
		goto q
	}
	bT = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bT {
		goto q
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bU
	if bU != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
q:
	bV = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bV {
		goto T
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bW
	if bW != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
T:
	bX = 0
	if c != 0 {
		goto aR
	}
	bY = 0
	h = bY
	i = bX
	j = bY
	k = 1250
	goto a
aP:
	aL = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bN {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bN + 1
aS:
	bO = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bO {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bO + 1
aT:
	bP = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bP {
		goto U
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bQ
	if bQ != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
U:
	bR = b + 112
	A = aM
	R = aL
	bS = 2
	goto aQ
aR:
	d8 = m.G23
	if c == d8 {
		goto V
	}
	d9 = m.G24
	if c == d9 {
		goto V
	}
	ea = m.G5
	if c != ea {
		goto aU
	}
V:
	eb = m.G23
	b5 = base.B2i32(c == eb)
	goto F
aU:
	bZ = 0
	b0 = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if bZ <= b0 {
		b5 = b0
		goto F
	}
	h = c
	i = 0
	j = bZ
	k = 1251
	goto a
aq:
	b3 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = b3
	b4 = 1248
	ag = 0
	if b3 != 0 {
		G = ag
		H = e
		I = b4
		J = ag
		goto e
	}
	cP = ag
	cQ = af
	cR = e
	cS = b4
	cT = ag
	goto B
ap:
	b9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ee = m.G29
	if b9 == ee {
		goto aV
	}
	ef = m.G12
	if b9 != ef {
		goto aW
	}
	ca = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ca != 2 {
		S = ca
		goto W
	}
	cb = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(cb)))
	cc = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cc {
		cd = cb
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = cc + 1
	eg = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cd = eg
aX:
	aO = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(aO)))
	if ce <= 1073741823 {
		cl = ah
		aQ = aO
		cm = ce
		goto X
	}
	T = ah
	U = aO
Y:
	cn = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cn {
		f = T
		l = U
		goto j
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = co
	if co == 0 {
		cu = d
		cv = T
		cw = U
		goto Z
	}
	f = T
	l = U
j:
	cx = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cx {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cx + 1
aY:
	cy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cy
	er = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = f
	aS = m.Env.PyObject_VectorcallMethod(m, es, b+112, int32(-2147483647), cy)
	a = m.M
	cz = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cz {
		goto aa
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cA
	if cA != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aa:
	if aS != 0 {
		goto aZ
	}
	h = c
	i = f
	j = l
	k = 1253
	goto a
Z:
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
	f = cv
	l = cw
	goto j
a0:
	cq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cq {
		goto ab
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cr
	if cr != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ab:
	eo = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(eo)+112))
	r = m.T0[aR].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if r != 0 {
		goto a1
	}
	cH = 0
	goto D
ac:
	cp = 0
	B = c
	C = d
	D = cp
	E = cp
	F = 1252
	goto i
aW:
	g = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if g != 0 {
		goto a0
	}
	goto ac
X:
	*(*int32)(unsafe.Add(a, uint32(aQ))) = cm + 1
	T = cl
	U = aQ
	goto Y
a2:
	ai = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cj {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = cj + 1
a3:
	aP = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ck = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741824 <= ck {
		T = ai
		U = aP
		goto Y
	}
	cl = ai
	aQ = aP
	cm = ck
	goto X
W:
	if S < 3 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	eh = m.G1
	ei = m.G35
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = m.Env.PyErr_Format(m, ej, eh+102482, b)
	a = m.M
	goto ac
aV:
	cf = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cf == 2 {
		goto a2
	}
	S = cf
	goto W
a4:
	cg = 0
	if S < cg {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = S
	ch = m.G1
	if S == 1 {
		goto a6
	}
	ci = 21592
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ch + ci
	el = m.G35
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	en = m.Env.PyErr_Format(m, em, ch+44210, b+16)
	a = m.M
a5:
	B = c
	C = d
	D = cg
	E = 0
	F = 1252
	goto i
a6:
	ci = 102944
	goto a7
a1:
	V = m.T0[aR].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if V == 0 {
		cH = 1
		goto D
	}
	ep = m.T0[aR].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	eq = Fn10500(m, ep, 2)
	a = m.M
	if eq < 0 {
		al = V
		am = g
		goto C
	}
	cs = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cs {
		f = r
		l = V
		goto j
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ct
	if ct != 0 {
		f = r
		l = V
		goto j
	}
	cu = g
	cv = r
	cw = V
	goto Z
aZ:
	aj = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if aj != 0 {
		goto am
	}
	B = c
	C = aS
	D = f
	E = l
	F = 1253
	goto i
al:
	et = m.G5
	cE = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < cE {
		goto a8
	}
	eu = m.G5
	*(*int32)(unsafe.Add(a, uint32(eu))) = cE + 1
a8:
	ev = m.G5
	*(*int32)(unsafe.Add(a, uint32(ak)+16)) = ev
	cF = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cF {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = cF + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(ak)+20)) = w
	cG = 0
	aU = c
	aV = cG
	aW = cG
	aX = ak
	goto u
ai:
	cL = 102944
	goto aj
}
func Fn10607(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aY, df, b, dg, az, aA, aZ, aB, dh, di, p, ac, dj, dk, dl, ad int32
	var a0, h, a1, a2, dm, aC, dn, I, a3, do, ae, dp, dq, dr, a4, a5 int32
	var a6, a7, ds, dt, du, aD, dv, aE, J, a8, dw, dx, a9, dy, aF, dz int32
	var K, ba, bb, dA, dB, dC, bc, j, dD, bd, dE, be, dF, dG, f, bf int32
	var bg, bh, dH, aG, dI, L, bi, bj, dJ, dK, dL, bk, k, dM, bl, dN int32
	var bm, dO, dP, y, bn, bo, dQ, dR, aH, aI, bp, bq, br, bs, bt, z int32
	var N, bu, dS, dT, A, bv, bw, bx, by, bz, bA, bB, bC, dU, dV, dW int32
	var bD, bE, bF, dX, aJ, dY, O, bG, bH, dZ, d0, d1, bI, l, d2, bJ int32
	var d3, bK, d4, d5, n, bL, bM, d6, d7, aK, aL, bN, bO, bP, bQ, bR int32
	var B, P, bS, c, bT, bU, bV, bW, d8, d9, ea, eb, bX, bY, af, bZ int32
	var b0, b1, b2, ag, b3, b4, aM, ec, ed, d, b5, b6, b7, ee, ef, b8 int32
	var b9, ah, ca, eg, cb, aN, cc, cd, Q, eh, ei, ej, ek, ce, cf, cg int32
	var el, em, en, ai, ch, aO, ci, cj, aP, ck, R, S, cl, cm, g, cn int32
	var co, eo, aQ, o, T, ep, eq, cp, cq, cr, cs, ct, i, e, cu, cv int32
	var er, es, et, eu, cw, cx, aj, cy, cz, cA, cB, cC, ev, cD, cE, ew int32
	var ex, ey, aR, ak, al, cF, cG, cH, cI, cJ, cK, cL, cM, C, D, E int32
	var F, q, r, s, cN, cO, cP, cQ, G, aS, am, cR, ez, cS, eA, eB int32
	var cT, an, ao, ap, aq, cU, cV, U, V, W, ar, as, at, cW, cX, cY int32
	var cZ, c0, c1, c2, c3, t, u, v, aT, c4, X, Y, Z, aa, c5, aU int32
	var aV, aW, aX, au, av, aw, ax, c6, c7, w, H, x, c8, c9, da, db int32
	var ay, dc, dd, de, ab int32
	var eC int64
	_, _, _, _, _ = dl, dr, ek, en, ey
	aY = 0
	df = m.G0
	b = df - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aY
	dg = m.G1
	eC = *(*int64)(unsafe.Add(a, uint32(dg)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eC
	if l3 == aY {
		goto s
	}
	az = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if az < 0 {
		goto b
	}
	if az == 0 {
		goto s
	}
	switch l2 {
	case 0:
		goto t
	case 1:
		goto ah
	default:
	}
ai:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	ae = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ae + 5688
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ae + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ae + 102944
	dp = m.G15
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = m.Env.PyErr_Format(m, dq, ae+102398, b+48)
	a = m.M
b:
	de = m.G1
	Fn10340(m, de+5675, 1315, de+2409)
	a = m.M
	ab = 0
g:
	m.G0 = b + 128
	return ab
h:
	if x == 0 {
		goto k
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < c8 {
		goto k
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = c9
	if c9 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
k:
	da = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < da {
		goto u
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = db
	if db != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
u:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ay == 0 {
		ab = w
		goto g
	}
	dc = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dc {
		ab = w
		goto g
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dd
	if dd != 0 {
		ab = w
		goto g
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	ab = w
	goto g
v:
	c6 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < c6 {
		w = av
		H = aw
		x = ax
		goto h
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = c7
	if c7 != 0 {
		w = av
		H = aw
		x = ax
		goto h
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	w = av
	H = aw
	x = ax
	goto h
w:
	if aU == 0 {
		w = aV
		H = aW
		x = aX
		goto h
	}
	au = aU
	av = aV
	aw = aW
	ax = aX
	goto v
d:
	c5 = m.G1
	Fn10340(m, c5+5675, aa, c5+2409)
	a = m.M
	aU = X
	aV = 0
	aW = Y
	aX = Z
	goto w
l:
	c4 = 0
	X = c4
	Y = h
	Z = c4
	aa = aT
	goto d
x:
	aT = 1318
	goto l
m:
	aT = 1319
	goto l
a:
	X = t
	Y = h
	Z = u
	aa = v
	goto d
y:
	t = c2
	u = 0
	v = c3
	goto a
z:
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
	c2 = cZ
	c3 = c1
	goto y
A:
	cW = 0
	cX = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cX {
		t = ar
		u = cW
		v = at
		goto a
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cY
	if cY != 0 {
		t = ar
		u = cW
		v = at
		goto a
	}
	cZ = ar
	c0 = as
	c1 = at
	goto z
i:
	if W == 0 {
		c2 = U
		c3 = V
		goto y
	}
	ar = U
	as = W
	at = V
	goto A
B:
	cU = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cU {
		U = an
		V = ap
		W = aq
		goto i
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cV
	if cV != 0 {
		U = an
		V = ap
		W = aq
		goto i
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	U = an
	V = ap
	W = aq
	goto i
C:
	cT = 0
	an = cT
	ao = f
	ap = 1319
	aq = cT
	goto B
n:
	aT = 1321
	goto l
D:
	am = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if am != 0 {
		goto aj
	}
	X = c
	Y = G
	Z = aS
	aa = 1326
	goto d
E:
	t = c
	u = cQ
	v = 1323
	goto a
e:
	cN = 0
	cO = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cO {
		t = q
		u = cN
		v = s
		goto a
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cP
	if cP == 0 {
		cZ = q
		c0 = r
		c1 = s
		goto z
	}
	t = q
	u = cN
	v = s
	goto a
f:
	if D == 0 {
		U = C
		V = E
		W = F
		goto i
	}
	an = C
	ao = D
	ap = E
	aq = F
	goto B
F:
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
	C = cI
	D = cK
	E = cL
	F = cM
	goto f
G:
	if b3 != 0 {
		goto ak
	}
	G = h
	aS = 0
	goto D
H:
	bZ = *(*int32)(unsafe.Add(a, uint32(af)))
	if bZ <= 1073741823 {
		goto al
	}
	b0 = 0
	C = b0
	D = f
	E = 1319
	F = b0
	goto f
c:
	bF = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[146])))
	aJ = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[162])))
	dY = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, dX, aJ, dY)
	a = m.M
	if O == 0 {
		goto am
	}
	bG = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bG {
		l = O
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bG + 1
	l = O
I:
	d2 = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[163])))
	d3 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(d3)+72))
	if bK == 0 {
		goto an
	}
	d4 = m.T0[bK].(func(*base.Module, int32, int32) int32)(m, l, bJ)
	a = m.M
	n = d4
ao:
	if n != 0 {
		goto ap
	}
	ar = 0
	as = l
	at = 1321
	goto A
o:
	a9 = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[146])))
	aF = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[156])))
	dz = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, dy, aF, dz)
	a = m.M
	if K == 0 {
		goto aq
	}
	ba = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ba {
		j = K
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ba + 1
	j = K
J:
	dD = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[157])))
	dE = *(*int32)(unsafe.Add(a, uint32(j)+4))
	be = *(*int32)(unsafe.Add(a, uint32(dE)+72))
	if be == 0 {
		goto ar
	}
	dF = m.T0[be].(func(*base.Module, int32, int32) int32)(m, j, bd)
	a = m.M
	f = dF
as:
	if f == 0 {
		af = j
		goto H
	}
	bf = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bf {
		goto K
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bg
	if bg != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
K:
	bh = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[146])))
	aG = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[156])))
	dI = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, dH, aG, dI)
	a = m.M
	if L == 0 {
		goto at
	}
	bi = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bi {
		k = L
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bi + 1
	k = L
L:
	dM = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[158])))
	dN = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(dN)+72))
	if bm == 0 {
		goto au
	}
	dO = m.T0[bm].(func(*base.Module, int32, int32) int32)(m, k, bl)
	a = m.M
	y = dO
av:
	if y == 0 {
		af = k
		goto H
	}
	bn = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bn {
		goto M
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bo
	if bo != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
M:
	dQ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dR = m.G28
	if dQ == dR {
		goto aw
	}
	bt = b + 116
	z = 0
	N = f
	bu = -2147483646
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = y
	dS = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dT
	A = Fn10330(m, N, bt, bu)
	a = m.M
	if z == 0 {
		goto p
	}
	bv = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bv {
		goto p
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bw
	if bw != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
p:
	bx = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bx {
		goto N
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = by
	if by != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
N:
	bz = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bz {
		goto O
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bA
	if bA != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
O:
	if A == 0 {
		goto m
	}
	bB = 0
	bC = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[146])))
	dV = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[162])))
	dW = m.Env.PyDict_SetItem(m, dU, dV, A)
	a = m.M
	if bB <= dW {
		goto ay
	}
	q = bB
	r = A
	s = 1319
	goto e
P:
	if 1073741823 < aE {
		goto Q
	}
	a8 = aE + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = a8
	if a8 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	dw = m.G5
	if J == dw {
		goto o
	}
	goto c
az:
	a7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a7 == 0 {
		goto aA
	}
	ds = m.G17
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = m.Env.PyErr_GivenExceptionMatches(m, a7, dt)
	a = m.M
	if du == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aA:
	aD = Fn10347(m, aC)
	a = m.M
	if aD == 0 {
		goto x
	}
	dv = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = dv
	J = aD
	goto P
aB:
	a6 = a3 + 1
	*(*int32)(unsafe.Add(a, uint32(I))) = a6
	aE = a6
	J = I
	goto P
aC:
	if p == 0 {
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a4 {
		goto b
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a5
	if a5 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto b
q:
	a1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a1 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = a1 + 1
aD:
	a2 = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[146])))
	aC = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[162])))
	dn = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, dm, aC, dn)
	a = m.M
	if I == 0 {
		goto az
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(I)))
	if a3 < 1073741824 {
		goto aB
	}
	do = m.G5
	if I == do {
		goto o
	}
	goto c
s:
	if l2 != 1 {
		goto ai
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	a0 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < a0 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = a0 + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ad
	h = ad
	goto q
t:
	aB = 0
	dh = m.G1
	di = Fn10470(m, l3, l1+l2<<2, b+112, aB, b+108, l2, az, dh+5688, aB)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if di < aB {
		goto aC
	}
	if l2 != 0 {
		h = p
		goto q
	}
	if p != 0 {
		h = p
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ac + 5688
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ac + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ac + 102944
	dj = m.G15
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = m.Env.PyErr_Format(m, dk, ac+102398, b+80)
	a = m.M
	goto b
ah:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < aZ {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = aZ + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aA
	goto t
Q:
	dx = m.G5
	if J != dx {
		goto c
	}
	goto o
aq:
	bb = m.Env.PyErr_Occurred(m)
	a = m.M
	if bb == 0 {
		goto aG
	}
	dA = m.G17
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	dC = m.Env.PyErr_GivenExceptionMatches(m, bb, dB)
	a = m.M
	if dC == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aG:
	bc = Fn10347(m, aF)
	a = m.M
	if bc == 0 {
		goto m
	}
	j = bc
	goto J
ar:
	dG = m.Env.PyObject_GetAttr(m, j, bd)
	a = m.M
	f = dG
	goto as
at:
	bj = m.Env.PyErr_Occurred(m)
	a = m.M
	if bj == 0 {
		goto aH
	}
	dJ = m.G17
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = m.Env.PyErr_GivenExceptionMatches(m, bj, dK)
	a = m.M
	if dL == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aH:
	bk = Fn10347(m, aG)
	a = m.M
	if bk == 0 {
		goto C
	}
	k = bk
	goto L
au:
	dP = m.Env.PyObject_GetAttr(m, k, bl)
	a = m.M
	y = dP
	goto av
aw:
	aH = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bp {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bp + 1
aI:
	bq = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bq {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bq + 1
aJ:
	br = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < br {
		goto R
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bs
	if bs != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
R:
	bt = b + 112
	z = aI
	N = aH
	bu = 3
	goto ax
ay:
	bD = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bD {
		goto c
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bE
	if bE != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto c
am:
	bH = m.Env.PyErr_Occurred(m)
	a = m.M
	if bH == 0 {
		goto aK
	}
	dZ = m.G17
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d1 = m.Env.PyErr_GivenExceptionMatches(m, bH, d0)
	a = m.M
	if d1 == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aK:
	bI = Fn10347(m, aJ)
	a = m.M
	if bI == 0 {
		goto n
	}
	l = bI
	goto I
an:
	d5 = m.Env.PyObject_GetAttr(m, l, bJ)
	a = m.M
	n = d5
	goto ao
ap:
	bL = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bL {
		goto S
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bM
	if bM != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
S:
	d6 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	d7 = m.G28
	if d6 == d7 {
		goto aL
	}
	bR = b + 116
	B = 0
	P = n
	bS = -2147483647
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = B
	c = Fn10330(m, P, bR, bS)
	a = m.M
	if B == 0 {
		goto r
	}
	bT = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bT {
		goto r
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bU
	if bU != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
r:
	bV = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bV {
		goto T
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bW
	if bW != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
T:
	if c == 0 {
		goto n
	}
	d8 = m.G23
	if c == d8 {
		goto U
	}
	d9 = m.G24
	if c == d9 {
		goto U
	}
	ea = m.G5
	if c != ea {
		goto aN
	}
U:
	eb = m.G23
	b3 = base.B2i32(c == eb)
	goto G
aL:
	aK = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bN {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bN + 1
aO:
	bO = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bO {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bO + 1
aP:
	bP = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bP {
		goto V
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bQ
	if bQ != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
V:
	bR = b + 112
	B = aL
	P = aK
	bS = 2
	goto aM
aN:
	bX = 0
	bY = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if bX <= bY {
		b3 = bY
		goto G
	}
	t = c
	u = bX
	v = 1322
	goto a
al:
	b1 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = b1
	b2 = 1319
	ag = 0
	if b1 != 0 {
		C = ag
		D = f
		E = b2
		F = ag
		goto f
	}
	cI = ag
	cJ = af
	cK = f
	cL = b2
	cM = ag
	goto F
ak:
	b4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b4 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b4 + 1
aQ:
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aM
	ec = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	d = m.Env.PyObject_VectorcallMethod(m, ed, b+112, int32(-2147483647), aM)
	a = m.M
	b5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b5 {
		goto W
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b6
	if b6 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
W:
	if d == 0 {
		cQ = aM
		goto E
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ee = m.G29
	if b7 == ee {
		goto aR
	}
	ef = m.G12
	if b7 != ef {
		goto aS
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if b8 != 2 {
		Q = b8
		goto X
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(b9)))
	ca = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ca {
		cb = b9
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = ca + 1
	eg = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cb = eg
aT:
	aN = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(aN)))
	if cc <= 1073741823 {
		cj = ah
		aP = aN
		ck = cc
		goto Y
	}
	R = ah
	S = aN
Z:
	cl = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cl {
		i = R
		e = S
		goto j
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cm
	if cm == 0 {
		cr = d
		cs = R
		ct = S
		goto aa
	}
	i = R
	e = S
j:
	cu = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cu {
		goto ab
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cv
	if cv != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ab:
	er = m.G23
	if e == er {
		goto ac
	}
	es = m.G24
	if e == es {
		goto ac
	}
	et = m.G5
	if e != et {
		goto aU
	}
ac:
	eu = m.G23
	cx = base.B2i32(e == eu)
aV:
	if cx == 0 {
		G = i
		aS = e
		goto D
	}
	aj = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if aj != 0 {
		goto aW
	}
	X = c
	Y = i
	Z = e
	aa = 1325
	goto d
ad:
	cF = *(*int32)(unsafe.Add(a, uint32(o)))
	if cF <= 1073741823 {
		goto aX
	}
	C = c
	D = ak
	E = 1323
	F = al
	goto f
ae:
	cB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cB {
		goto af
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cC
	if cC != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
af:
	ev = Fn10502(m)
	a = m.M
	if ev != 0 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cA
	cD = m.G1
	if o != 0 {
		goto aZ
	}
	cE = 21592
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cD + cE
	ew = m.G35
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = m.Env.PyErr_Format(m, ex, cD+44210, b+32)
	a = m.M
aY:
	aR = 0
	if o == aR {
		cQ = aR
		goto E
	}
	ak = aR
	al = 0
	goto ad
aa:
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
	i = cs
	e = ct
	goto j
aS:
	g = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if g != 0 {
		goto a1
	}
	q = c
	r = d
	s = 1323
	goto e
Y:
	*(*int32)(unsafe.Add(a, uint32(aP))) = ck + 1
	R = cj
	S = aP
	goto Z
a2:
	ai = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ch = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ch {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = ch + 1
a3:
	aO = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ci = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741824 <= ci {
		R = ai
		S = aO
		goto Z
	}
	cj = ai
	aP = aO
	ck = ci
	goto Y
X:
	if Q < 3 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	eh = m.G1
	ei = m.G35
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = m.Env.PyErr_Format(m, ej, eh+102482, b)
	a = m.M
	q = c
	r = d
	s = 1323
	goto e
aR:
	cd = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cd == 2 {
		goto a2
	}
	Q = cd
	goto X
a4:
	ce = 1323
	if Q < 0 {
		q = c
		r = d
		s = ce
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Q
	cf = m.G1
	if Q == 1 {
		goto a5
	}
	cg = 21592
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cf + cg
	el = m.G35
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	en = m.Env.PyErr_Format(m, em, cf+44210, b+16)
	a = m.M
	q = c
	r = d
	s = ce
	goto e
a5:
	cg = 102944
	goto a6
a1:
	cn = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cn {
		goto ag
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = co
	if co != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ag:
	eo = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(eo)+112))
	o = m.T0[aQ].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if o == 0 {
		cA = 0
		goto ae
	}
	T = m.T0[aQ].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if T == 0 {
		cA = 1
		goto ae
	}
	ep = m.T0[aQ].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	eq = Fn10500(m, ep, 2)
	a = m.M
	if eq < 0 {
		ak = T
		al = g
		goto ad
	}
	cp = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cp {
		i = o
		e = T
		goto j
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cq
	if cq != 0 {
		i = o
		e = T
		goto j
	}
	cr = g
	cs = o
	ct = T
	goto aa
aU:
	cw = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= cw {
		cx = cw
		goto aV
	}
	X = c
	Y = i
	Z = e
	aa = 1324
	goto d
aW:
	cy = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cy {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = cy + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(aj)+16)) = i
	cz = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cz {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cz + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(aj)+20)) = e
	au = c
	av = aj
	aw = i
	ax = e
	goto v
aZ:
	cE = 102944
	goto a0
aX:
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cG
	cH = 1323
	if cG != 0 {
		C = c
		D = ak
		E = cH
		F = al
		goto f
	}
	cI = c
	cJ = o
	cK = ak
	cL = cH
	cM = al
	goto F
aj:
	cR = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cR {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = cR + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(am)+16)) = G
	ez = m.G5
	cS = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < cS {
		goto ba
	}
	eA = m.G5
	*(*int32)(unsafe.Add(a, uint32(eA))) = cS + 1
ba:
	eB = m.G5
	*(*int32)(unsafe.Add(a, uint32(am)+20)) = eB
	aU = c
	aV = am
	aW = G
	aX = aS
	goto w
}
