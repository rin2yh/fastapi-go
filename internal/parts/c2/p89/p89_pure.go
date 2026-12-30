//go:build !arm64 && !amd64

package p89

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p88"
	"unsafe"
)

func Fn343(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ca, c, aB, cb, F, aC, W, aD, X, aE, cc, cd, Y, aF, Z, aG int32
	var G, ce, cf, cg, ch, ci, aH, aa, ab, aI, cj, aJ, aK, ac, l, n int32
	var ck, cl, cm, cn, aL, b, f, u, co, aM, cp, cq, cr, ad, cs, ct int32
	var cu, aN, cv, cw, cx, aO, cy, v, ae, aP, af, aQ, cz, aR, aS, aT int32
	var w, aU, ag, ah, ai, cA, cB, aj, aV, cC, ak, cD, cE, cF, aW, cG int32
	var cH, cI, cJ, cK, aX, cL, cM, cN, aY, cO, aZ, cP, H, al, I, cQ int32
	var cR, cS, am, a0, cT, J, cU, a1, cV, cW, cX, a2, cY, cZ, c0, c1 int32
	var c2, c3, c4, a3, x, a4, a5, c5, c6, o, a6, d, y, c7, a7, c8 int32
	var c9, da, an, db, dc, dd, a8, de, df, dg, a9, dh, z, ao, di, ba int32
	var ap, bb, bc, bd, be, A, bf, aq, ar, as, dj, dk, at, bg, dl, au int32
	var dm, dn, do, bh, dp, dq, dr, ds, dt, bi, du, dv, dw, bj, dx, bk int32
	var dy, K, av, L, dz, dA, dB, aw, bl, dC, N, dD, bm, dE, dF, dG int32
	var bn, dH, dI, dJ, dK, dL, dM, dN, bo, bp, B, bq, br, dO, dP, p int32
	var bs, e, bt, dQ, O, dR, dS, dT, bu, dU, bv, bw, dV, dW, dX, dY int32
	var bx, by, dZ, bz, bA, d0, bB, d1, bC, d2, bD, d3, d4, d5, d6, d7 int32
	var d8, d9, ea, eb, ec, ax, ed, bE, bF, ee, bG, bH, ef, eg, eh, bI int32
	var ei, bJ, bK, ej, ek, bL, el, em, bM, bN, en, bO, eo, bP, ep, bQ int32
	var eq, er, es, et, eu, ev, ew, ex, ey, ez, eA, g, eB, P, Q, ay int32
	var bR, j, bS, bT, h, bU, bV, bW, bX, bY, k, i, R, bZ, b0, S int32
	var b1, b2, C, T, eC, eD, eE, U, b3, b4, V, b5, b6, b7, D, E int32
	var eF int64
	var eG, eH, q, r, eI, eJ, s, t, eK, eL, b8, az, eM, b9, aA, eN float64
	_, _, _, _ = cg, eb, ey, eE
	ca = m.G0
	c = ca - 112
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = 0
	aB = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = cb
	eF = *(*int64)(unsafe.Add(a, uint32(aB)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = eF
	if l3 == 0 {
		goto F
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto l
	}
	if F == 0 {
		goto F
	}
	aC = l1 + l2<<2
	switch l2 {
	case 0:
		goto Q
	case 1:
		goto G
	case 2:
		goto R
	default:
	}
S:
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 2
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = G + 51164
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = G + 4654
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = G + 27538
	ce = m.G15
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = m.Env.PyErr_Format(m, cf, G+124398, c+32)
	a = m.M
m:
	V = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if V == 0 {
		goto t
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b5 {
		goto t
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = b6
	if b6 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
t:
	b7 = m.G1
	Fn248(m, b7+51157, 32, b7+3496)
	a = m.M
	D = 0
	E = c
n:
	m.G0 = E + 112
	return D
l:
	U = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if U == 0 {
		goto m
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < b3 {
		goto m
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = b4
	if b4 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	goto m
j:
	*(*int32)(unsafe.Add(a, uint32(c+80))) = C
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 2
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = T + 51164
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = T + 4654
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = T + 27538
	eC = m.G15
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	eE = m.Env.PyErr_Format(m, eD, T+124398, c+64)
	a = m.M
	goto l
T:
	C = l + 2
	goto j
U:
	C = l + 3
	goto j
o:
	b = *(*int32)(unsafe.Add(a, uint32(c)+108))
	f = *(*int32)(unsafe.Add(a, uint32(c)+104))
	u = *(*int32)(unsafe.Add(a, uint32(f)+4))
	co = m.G10
	if u != co {
		goto V
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cp = m.G10
	if aM != cp {
		goto W
	}
	eG = *(*float64)(unsafe.Add(a, uint32(b)+8))
	eH = *(*float64)(unsafe.Add(a, uint32(f)+8))
	cq = m.G18
	if base.F64_gt(eH, eG) == 0 {
		goto c
	}
	d = cq
a:
	y = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c7 = m.G10
	if y != c7 {
		goto X
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	c8 = m.G10
	if a7 != c8 {
		goto Y
	}
	eI = *(*float64)(unsafe.Add(a, uint32(b)+8))
	eJ = *(*float64)(unsafe.Add(a, uint32(f)+8))
	c9 = m.G18
	if base.F64_lt(eJ, eI) == 0 {
		goto d
	}
	e = c9
b:
	bt = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dQ = m.G10
	if bt != dQ {
		goto Z
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dR = m.G10
	if O != dR {
		goto aa
	}
	eK = *(*float64)(unsafe.Add(a, uint32(d)+8))
	eL = *(*float64)(unsafe.Add(a, uint32(e)+8))
	dS = m.Env.PyFloat_FromDouble(m, base.F64_sub(eK, eL))
	a = m.M
	g = dS
g:
	if g != 0 {
		goto ab
	}
	h = e
h:
	bU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bU {
		goto H
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bV
	if bV != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
H:
	if h == 0 {
		goto k
	}
	bW = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bW {
		goto k
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bX
	if bX != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	bY = m.G1
	Fn248(m, bY+51157, 36, bY+3496)
	a = m.M
	k = 0
	i = c
u:
	R = *(*int32)(unsafe.Add(a, uint32(i)+104))
	if R == 0 {
		goto v
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bZ {
		goto v
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = b0
	if b0 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
v:
	S = *(*int32)(unsafe.Add(a, uint32(i)+108))
	if S == 0 {
		D = k
		E = i
		goto n
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b1 {
		D = k
		E = i
		goto n
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = b2
	if b2 != 0 {
		D = k
		E = i
		goto n
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	D = k
	E = i
	goto n
I:
	aH = (2 - l2) & 3
	if aH == 0 {
		ac = l2
		goto ac
	}
	aa = l2
	ab = c + 104 + l2<<2
	aI = aH
ad:
	cj = *(*int32)(unsafe.Add(a, uint32(ab)))
	if cj == 0 {
		C = aa
		goto j
	}
	aJ = aa + 1
	aK = aI + -1
	if aK != 0 {
		aa = aJ
		ab = ab + 4
		aI = aK
		goto ad
	}
	ac = aJ
ac:
	if uint32(l2+1) < 3 {
		goto o
	}
	l = ac
	n = c + 104 + ac<<2
ae:
	ck = *(*int32)(unsafe.Add(a, uint32(n)))
	if ck == 0 {
		C = l
		goto j
	}
	cl = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if cl != 0 {
		goto af
	}
	C = l + 1
	goto j
Q:
	ch = m.G1
	ci = Fn344(m, l3, aC, c+88, c+104, l2, F, ch+51164)
	a = m.M
	if ci < 0 {
		goto l
	}
	goto I
F:
	if l2 != 2 {
		goto S
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	aF = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aF {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aF + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aG {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aG + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = Z
	goto o
G:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	aE = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aE {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aE + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = X
	cc = m.G1
	cd = Fn344(m, l3, aC, c+88, c+104, l2, F, cc+51164)
	a = m.M
	if cd < 0 {
		goto l
	}
	if 1 < uint32(l2) {
		goto o
	}
	goto I
R:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aD {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aD + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = W
	goto G
af:
	cm = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if cm == 0 {
		goto T
	}
	cn = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if cn == 0 {
		goto U
	}
	aL = l + 4
	if aL != 2 {
		l = aL
		n = n + 16
		goto ae
	}
	goto o
w:
	a6 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a6 {
		d = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = a6 + 1
	d = o
	goto a
p:
	c6 = m.G17
	o = c6
	goto w
J:
	c5 = m.G18
	if 0 < a5 {
		o = c5
		goto w
	}
	goto p
x:
	if x == 0 {
		goto p
	}
	if v&2 != 0 {
		goto ak
	}
	a4 = x
al:
	a5 = a4
	goto J
e:
	a3 = m.Env.PyObject_RichCompare(m, f, b, int32(4))
	a = m.M
	if a3 != 0 {
		d = a3
		goto a
	}
	goto k
c:
	c4 = m.G17
	d = c4
	goto a
V:
	cx = m.G26
	if u != cx {
		goto am
	}
	if f == b {
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cy = m.G26
	if aO != cy {
		goto an
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if v != ae {
		goto ao
	}
	w = int32(uint32(v) >> 3)
ap:
	if w == 0 {
		goto p
	}
	if w == 1 {
		goto aq
	}
	aU = w<<2 + 8
	ag = w
	ah = f + aU
	ai = b + aU
ar:
	cA = *(*int32)(unsafe.Add(a, uint32(ah)))
	cB = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = cA - cB
	if uint32(ag) < 2 {
		x = aj
		goto x
	}
	aV = -4
	if aj == 0 {
		ag = ag + -1
		ah = ah + aV
		ai = ai + aV
		goto ar
	}
	x = aj
	goto x
W:
	cr = m.G26
	if aM != cr {
		goto e
	}
	q = *(*float64)(unsafe.Add(a, uint32(f)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 15 < uint32(ad) {
		goto as
	}
	cs = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ct = m.G18
	if base.F64_gt(q, base.F64_convert_i32_s(cs*(1-ad&3))) == 0 {
		goto c
	}
	d = ct
	goto a
as:
	if uint64(base.I64_reinterpret_f64(q)<<1) < 18437736874454810624 {
		goto at
	}
	cu = m.G18
	if base.F64_gt(q, float64(0)) == 0 {
		goto c
	}
	d = cu
	goto a
at:
	aN = ad & 3
	if base.F64_ge(q, float64(0)) == 0 {
		goto au
	}
	cv = m.G18
	if 1 < uint32(aN) {
		d = cv
		goto a
	}
	if base.F64_lt(q, float64(1.073741824e+09)) == 0 {
		goto e
	}
	goto c
au:
	if aN == 0 {
		goto c
	}
	cw = m.G18
	if base.F64_gt(q, float64(-1.073741824e+09)) == 0 {
		goto e
	}
	d = cw
	goto a
aq:
	c2 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	x = c2 - c3
	goto x
am:
	cI = m.G27
	if u != cI {
		goto av
	}
	if f == b {
		goto c
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cK = m.G27
	if cJ != cK {
		goto e
	}
	aX = m.Env.PyUnicode_Compare(m, f, b)
	a = m.M
	if aX != -1 {
		goto aw
	}
	cL = m.Env.PyErr_Occurred(m)
	a = m.M
	if cL != 0 {
		goto k
	}
aw:
	cM = m.G17
	cN = m.G18
	if 0 < aX {
		goto ax
	}
	aY = cM
ay:
	d = aY
	goto a
an:
	cC = m.G10
	if aO != cC {
		goto e
	}
	r = *(*float64)(unsafe.Add(a, uint32(b)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 15 < uint32(ak) {
		goto az
	}
	cD = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cE = m.G18
	if base.F64_lt(r, base.F64_convert_i32_s(cD*(1-ak&3))) == 0 {
		goto c
	}
	d = cE
	goto a
ao:
	aP = 3
	af = v & aP
	aQ = ae & aP
	if uint32(aQ) < uint32(af) {
		goto p
	}
	cz = m.G18
	if uint32(af) < uint32(aQ) {
		o = cz
		goto w
	}
	aR = 3
	aS = int32(uint32(v) >> (uint(aR) % 32))
	aT = (aS - int32(uint32(ae)>>(uint(aR)%32))) * (1 - af)
	if aT != 0 {
		a5 = aT
		goto J
	}
	w = aS
	goto ap
az:
	if uint64(base.I64_reinterpret_f64(r)<<1) < 18437736874454810624 {
		goto aA
	}
	cF = m.G18
	if base.F64_lt(r, float64(0)) == 0 {
		goto c
	}
	d = cF
	goto a
aA:
	aW = ak & 3
	if base.F64_ge(r, float64(0)) == 0 {
		goto aB
	}
	if 1 < uint32(aW) {
		goto c
	}
	cG = m.G18
	if base.F64_lt(r, float64(1.073741824e+09)) != 0 {
		d = cG
		goto a
	}
	goto e
aB:
	cH = m.G18
	if aW == 0 {
		d = cH
		goto a
	}
	if base.F64_gt(r, float64(-1.073741824e+09)) == 0 {
		goto e
	}
	goto c
av:
	cO = m.G31
	if u != cO {
		goto aC
	}
	if f == b {
		goto c
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cP = m.G31
	if aZ != cP {
		goto aD
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)+8))
	al = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if H < al {
		goto aE
	}
	I = al
aF:
	if I != 0 {
		goto aG
	}
	cQ = m.G18
	if H == 0 {
		goto c
	}
	d = cQ
	goto a
ax:
	aY = cN
	goto ay
aC:
	cX = m.G32
	if u != cX {
		goto e
	}
	if f == b {
		goto c
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cY = m.G32
	if a2 != cY {
		goto aH
	}
	cZ = Fn346(m, f, b)
	a = m.M
	d = cZ
	goto a
aD:
	cV = m.G32
	if aZ != cV {
		goto e
	}
	cW = Fn345(m, f, b)
	a = m.M
	d = cW
	goto a
aG:
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	am = cR - cS
	if I < 2 {
		J = am
		goto K
	}
	if am != 0 {
		J = am
		goto K
	}
	a0 = 16
	cT = m.Env.Memcmp(m, f+a0, b+a0, I)
	a = m.M
	J = cT
K:
	cU = m.G18
	if J != 0 {
		goto aI
	}
	a1 = H - al
aJ:
	if 0 < a1 {
		d = cU
		goto a
	}
	goto c
aE:
	I = H
	goto aF
aI:
	a1 = J
	goto aJ
aH:
	c0 = m.G31
	if a2 != c0 {
		goto e
	}
	c1 = Fn347(m, f, b)
	a = m.M
	d = c1
	goto a
ak:
	a4 = 0 - x
	goto al
y:
	bs = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bs {
		e = p
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bs + 1
	e = p
	goto b
q:
	dP = m.G17
	p = dP
	goto y
L:
	dO = m.G18
	if br < 0 {
		p = dO
		goto y
	}
	goto q
z:
	if B == 0 {
		goto q
	}
	if z&2 != 0 {
		goto aK
	}
	bq = B
aL:
	br = bq
	goto L
f:
	bo = 0
	bp = m.Env.PyObject_RichCompare(m, f, b, bo)
	a = m.M
	if bp != 0 {
		e = bp
		goto b
	}
	h = bo
	goto h
d:
	dN = m.G17
	e = dN
	goto b
X:
	dg = m.G26
	if y != dg {
		goto aM
	}
	if f == b {
		goto d
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dh = m.G26
	if a9 != dh {
		goto aN
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if z != ao {
		goto aO
	}
	A = int32(uint32(z) >> 3)
aP:
	if A == 0 {
		goto q
	}
	if A == 1 {
		goto aQ
	}
	bf = A<<2 + 8
	aq = A
	ar = b + bf
	as = f + bf
aR:
	dj = *(*int32)(unsafe.Add(a, uint32(as)))
	dk = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = dj - dk
	if uint32(aq) < 2 {
		B = at
		goto z
	}
	bg = -4
	if at == 0 {
		aq = aq + -1
		ar = ar + bg
		as = as + bg
		goto aR
	}
	B = at
	goto z
Y:
	da = m.G26
	if a7 != da {
		goto f
	}
	s = *(*float64)(unsafe.Add(a, uint32(f)+8))
	an = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 15 < uint32(an) {
		goto aS
	}
	db = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dc = m.G18
	if base.F64_lt(s, base.F64_convert_i32_s(db*(1-an&3))) == 0 {
		goto d
	}
	e = dc
	goto b
aS:
	if uint64(base.I64_reinterpret_f64(s)<<1) < 18437736874454810624 {
		goto aT
	}
	dd = m.G18
	if base.F64_lt(s, float64(0)) == 0 {
		goto d
	}
	e = dd
	goto b
aT:
	a8 = an & 3
	if base.F64_ge(s, float64(0)) == 0 {
		goto aU
	}
	if 1 < uint32(a8) {
		goto d
	}
	de = m.G18
	if base.F64_lt(s, float64(1.073741824e+09)) == 0 {
		goto f
	}
	e = de
	goto b
aU:
	df = m.G18
	if a8 == 0 {
		e = df
		goto b
	}
	if base.F64_gt(s, float64(-1.073741824e+09)) == 0 {
		goto f
	}
	goto d
aQ:
	dL = *(*int32)(unsafe.Add(a, uint32(f)+12))
	dM = *(*int32)(unsafe.Add(a, uint32(b)+12))
	B = dL - dM
	goto z
aM:
	dr = m.G27
	if y != dr {
		goto aV
	}
	if f == b {
		goto d
	}
	ds = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dt = m.G27
	if ds != dt {
		goto f
	}
	bi = m.Env.PyUnicode_Compare(m, f, b)
	a = m.M
	if bi != -1 {
		goto M
	}
	du = m.Env.PyErr_Occurred(m)
	a = m.M
	if du == 0 {
		goto M
	}
	h = 0
	goto h
aN:
	dl = m.G10
	if a9 != dl {
		goto f
	}
	t = *(*float64)(unsafe.Add(a, uint32(b)+8))
	au = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 15 < uint32(au) {
		goto aW
	}
	dm = *(*int32)(unsafe.Add(a, uint32(f)+12))
	dn = m.G18
	if base.F64_gt(t, base.F64_convert_i32_s(dm*(1-au&3))) == 0 {
		goto d
	}
	e = dn
	goto b
aO:
	di = m.G18
	ba = 3
	ap = z & ba
	bb = ao & ba
	if uint32(bb) < uint32(ap) {
		p = di
		goto y
	}
	if uint32(ap) < uint32(bb) {
		goto q
	}
	bc = 3
	bd = int32(uint32(z) >> (uint(bc) % 32))
	be = (bd - int32(uint32(ao)>>(uint(bc)%32))) * (1 - ap)
	if be != 0 {
		br = be
		goto L
	}
	A = bd
	goto aP
aW:
	if uint64(base.I64_reinterpret_f64(t)<<1) < 18437736874454810624 {
		goto aX
	}
	do = m.G18
	if base.F64_gt(t, float64(0)) == 0 {
		goto d
	}
	e = do
	goto b
aX:
	bh = au & 3
	if base.F64_ge(t, float64(0)) == 0 {
		goto aY
	}
	dp = m.G18
	if 1 < uint32(bh) {
		e = dp
		goto b
	}
	if base.F64_lt(t, float64(1.073741824e+09)) != 0 {
		goto d
	}
	goto f
aY:
	if bh == 0 {
		goto d
	}
	dq = m.G18
	if base.F64_gt(t, float64(-1.073741824e+09)) == 0 {
		goto f
	}
	e = dq
	goto b
aV:
	dx = m.G31
	if y != dx {
		goto aZ
	}
	if f == b {
		goto d
	}
	bk = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dy = m.G31
	if bk != dy {
		goto a0
	}
	K = *(*int32)(unsafe.Add(a, uint32(f)+8))
	av = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if K < av {
		goto a1
	}
	L = av
a2:
	if L != 0 {
		goto a3
	}
	dz = m.G18
	if K != 0 {
		goto d
	}
	e = dz
	goto b
M:
	dv = m.G17
	dw = m.G18
	if bi < 0 {
		goto a4
	}
	bj = dv
a5:
	e = bj
	goto b
a4:
	bj = dw
	goto a5
aZ:
	dG = m.G32
	if y != dG {
		goto f
	}
	if f == b {
		goto d
	}
	bn = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dH = m.G32
	if bn != dH {
		goto a6
	}
	dI = Fn349(m, f, b)
	a = m.M
	e = dI
	goto b
a0:
	dE = m.G32
	if bk != dE {
		goto f
	}
	dF = Fn348(m, f, b)
	a = m.M
	e = dF
	goto b
a3:
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	aw = dA - dB
	if L < 2 {
		N = aw
		goto N
	}
	if aw != 0 {
		N = aw
		goto N
	}
	bl = 16
	dC = m.Env.Memcmp(m, f+bl, b+bl, L)
	a = m.M
	N = dC
N:
	dD = m.G18
	if N != 0 {
		goto a7
	}
	bm = K - av
a8:
	if bm < 0 {
		e = dD
		goto b
	}
	goto d
a1:
	L = K
	goto a2
a7:
	bm = N
	goto a8
a6:
	dJ = m.G31
	if bn != dJ {
		goto f
	}
	dK = Fn350(m, f, b)
	a = m.M
	e = dK
	goto b
aK:
	bq = 0 - B
	goto aL
i:
	bS = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bS {
		k = j
		i = c
		goto u
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bT
	if bT != 0 {
		k = j
		i = c
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	k = j
	i = c
	goto u
O:
	if 1073741823 < ay {
		j = Q
		goto i
	}
	bR = ay + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bR
	if bR != 0 {
		j = Q
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	j = Q
	goto i
A:
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	Q = d
	ay = P
	goto O
Z:
	ec = m.G26
	if bt != ec {
		goto a9
	}
	ax = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ed = m.G26
	if ax != ed {
		goto ba
	}
	bE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(bE) {
		goto bb
	}
	bF = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(bF) {
		goto P
	}
	ee = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bG = ee * (1 - bF&3)
	if bG != 0 {
		goto bc
	}
	bH = *(*int32)(unsafe.Add(a, uint32(d)))
	if bH <= 1073741823 {
		goto bd
	}
	j = d
	goto i
aa:
	dT = m.G26
	if O != dT {
		goto be
	}
	bu = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(bu) {
		goto bf
	}
	dU = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bv = dU * (1 - bu&3)
	if bv != 0 {
		goto bg
	}
	bw = *(*int32)(unsafe.Add(a, uint32(d)))
	if bw <= 1073741823 {
		goto bh
	}
	j = d
	goto i
be:
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(O)+87)))
	if dX&1 == 0 {
		goto B
	}
	dY = m.G10
	bx = *(*int32)(unsafe.Add(a, uint32(dY)+48))
	if bx == 0 {
		goto B
	}
	by = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	if by == 0 {
		goto B
	}
	dZ = m.T0[by].(func(*base.Module, int32, int32) int32)(m, d, e)
	a = m.M
	g = dZ
	goto g
C:
	eM = *(*float64)(unsafe.Add(a, uint32(d)+8))
	dW = m.Env.PyFloat_FromDouble(m, base.F64_sub(eM, az))
	a = m.M
	g = dW
	goto g
bg:
	az = base.F64_convert_i32_s(bv)
	goto C
bf:
	b8 = m.Env.PyLong_AsDouble(m, e)
	a = m.M
	if base.F64_ne(b8, float64(-1)) != 0 {
		az = b8
		goto C
	}
	dV = m.Env.PyErr_Occurred(m)
	a = m.M
	if dV == 0 {
		az = float64(-1)
		goto C
	}
	h = e
	goto h
bh:
	P = bw + 1
	goto A
B:
	bz = *(*int32)(unsafe.Add(a, uint32(O)+48))
	if bz == 0 {
		goto r
	}
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	if bA == 0 {
		goto r
	}
	d0 = m.G33
	bB = m.T0[bA].(func(*base.Module, int32, int32) int32)(m, d, e)
	a = m.M
	if d0 != bB {
		g = bB
		goto g
	}
	d1 = m.G33
	bC = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < bC {
		goto r
	}
	d2 = m.G33
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(d2))) = bD
	if bD != 0 {
		goto r
	}
	d3 = m.G33
	m.Env.X_Py_Dealloc(m, d3)
	a = m.M
r:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 45
	d4 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+12))
	d6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d7
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d5
	d8 = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 88
	d9 = m.G15
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	eb = m.Env.PyErr_Format(m, ea, d8+124702, c)
	a = m.M
	h = e
	goto h
D:
	eN = *(*float64)(unsafe.Add(a, uint32(e)+8))
	eA = m.Env.PyFloat_FromDouble(m, base.F64_sub(aA, eN))
	a = m.M
	g = eA
	goto g
a9:
	ez = m.Env.PyNumber_Subtract(m, d, e)
	a = m.M
	g = ez
	goto g
E:
	bM = *(*int32)(unsafe.Add(a, uint32(ax)+48))
	if bM == 0 {
		goto s
	}
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	if bN == 0 {
		goto s
	}
	en = m.G33
	bO = m.T0[bN].(func(*base.Module, int32, int32) int32)(m, d, e)
	a = m.M
	if en != bO {
		g = bO
		goto g
	}
	eo = m.G33
	bP = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < bP {
		goto s
	}
	ep = m.G33
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(ep))) = bQ
	if bQ != 0 {
		goto s
	}
	eq = m.G33
	m.Env.X_Py_Dealloc(m, eq)
	a = m.M
s:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 45
	er = *(*int32)(unsafe.Add(a, uint32(e)+4))
	es = *(*int32)(unsafe.Add(a, uint32(er)+12))
	et = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eu = *(*int32)(unsafe.Add(a, uint32(et)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = eu
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = es
	ev = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 88
	ew = m.G15
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = m.Env.PyErr_Format(m, ex, ev+124702, c+16)
	a = m.M
	h = e
	goto h
ba:
	ek = m.G10
	if ax != ek {
		goto E
	}
	bL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(bL) {
		goto bi
	}
	el = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aA = base.F64_convert_i32_s(el * (1 - bL&3))
	goto D
P:
	ei = m.G26
	bJ = *(*int32)(unsafe.Add(a, uint32(ei)+48))
	if bJ == 0 {
		goto E
	}
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	if bK == 0 {
		goto E
	}
	ej = m.T0[bK].(func(*base.Module, int32, int32) int32)(m, d, e)
	a = m.M
	g = ej
	goto g
bb:
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if eh&1 == 0 {
		goto P
	}
	bI = *(*int32)(unsafe.Add(a, uint32(d)))
	if bI <= 1073741823 {
		goto bj
	}
	j = d
	goto i
bc:
	ef = *(*int32)(unsafe.Add(a, uint32(d)+12))
	eg = m.Env.PyLong_FromSsize_t(m, ef*(1-bE&3)-bG)
	a = m.M
	g = eg
	goto g
bd:
	P = bH + 1
	goto A
bj:
	P = bI + 1
	goto A
bi:
	b9 = m.Env.PyLong_AsDouble(m, d)
	a = m.M
	if base.F64_ne(b9, float64(-1)) != 0 {
		aA = b9
		goto D
	}
	em = m.Env.PyErr_Occurred(m)
	a = m.M
	if em == 0 {
		aA = float64(-1)
		goto D
	}
	h = e
	goto h
ab:
	eB = *(*int32)(unsafe.Add(a, uint32(d)))
	Q = g
	ay = eB
	goto O
}
func Fn1040(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c == 0 {
		goto b
	}
	d = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, c, l2)
	a = m.M
	if d != 0 {
		b = d
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e == 0 {
		goto c
	}
	f = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, e, l2)
	a = m.M
	if f != 0 {
		b = f
		goto a
	}
c:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if g == 0 {
		goto d
	}
	h = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, g, l2)
	a = m.M
	if h != 0 {
		b = h
		goto a
	}
d:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if i == 0 {
		goto e
	}
	j = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, i, l2)
	a = m.M
	if j != 0 {
		b = j
		goto a
	}
e:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if k == 0 {
		goto f
	}
	l = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, k, l2)
	a = m.M
	if l != 0 {
		b = l
		goto a
	}
f:
	b = 0
a:
	return b
}
func Fn2971(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var N, c4, b, f, c5, c6, aP, c7, c8, c9, da, u, aQ, db, dc, dd int32
	var aR, aS, de, df, r, aT, aU, aV, E, dg, aW, aX, y, dh, aY, aZ int32
	var di, dj, a0, g, dk, a1, a2, z, a3, a4, a5, W, dl, a6, A, dm int32
	var X, ai, a7, a8, a9, ba, F, O, bb, bc, bd, P, be, bf, bg, bh int32
	var bi, bj, bk, bl, bm, dn, aj, B, do, bn, ak, bo, al, bp, dp, l int32
	var n, o, dq, dr, bq, ds, dt, du, Q, dv, p, br, dw, am, dx, bs int32
	var dy, dz, an, dA, dB, dC, dD, ao, c, bt, bu, dE, ap, dF, dG, dH int32
	var dI, dJ, dK, bv, bw, dL, bx, by, bz, bA, dM, dN, dO, dP, bB, dQ int32
	var dR, Y, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, aq int32
	var ar, as, at, bC, bD, bE, bF, bG, bH, d5, d6, bI, bJ, h, d7, au int32
	var d8, d9, ea, eb, ec, av, bK, bL, ed, ee, ef, eg, eh, ei, aw, bM int32
	var bN, d, ej, bO, ek, el, em, en, eo, ep, bP, bQ, eq, bR, bS, R int32
	var bT, bU, er, bV, es, bW, bX, et, eu, Z, bY, bZ, b0, G, e, ax int32
	var b1, b2, ev, ew, aa, b3, b4, ex, ay, H, az, s, I, b5, ab, b6 int32
	var b7, b8, b9, ca, cb, cc, ey, cd, ez, ce, eA, cf, eB, eC, eD, cg int32
	var eE, eF, eG, eH, J, ch, ci, cj, ck, v, C, w, q, x, D, cl int32
	var cm, eI, eJ, eK, S, t, cn, co, cp, cq, eL, eM, eN, eO, eP, aA int32
	var cr, cs, eQ, eR, eS, eT, aB, eU, aC, eV, eW, ct, cu, eX, k, ac int32
	var cv, cw, ad, cx, cy, ae, cz, cA, eY, cB, cC, eZ, i, e0, j, e1 int32
	var e2, e3, e4, cD, e5, cE, aD, cF, aE, aF, cG, cH, aG, cI, e6, T int32
	var cJ, aH, aI, cK, e7, cL, aJ, K, e8, e9, fa, af, aK, cM, aL, cN int32
	var fb, cO, aM, cP, fc, cQ, U, aN, fd, aO, ag, cR, cS, ah, cT, cU int32
	var cV, fe, ff, L, V, cW, cX, fg, fh, cY, cZ, c0, c1, fi, c2 int32
	var c3 int64
	_, _, _, _ = dd, du, d4, ec
	N = 0
	c4 = m.G0
	b = c4 - 112
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = N
	c5 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch c5 {
	case 0:
		goto aa
	case 1:
		goto ab
	default:
		c2 = N
	}
ac:
	m.G0 = b + 112
	return c2
A:
	fi = *(*int32)(unsafe.Add(a, uint32(b)+100))
	c2 = fi
	goto ac
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn2864(m, l0)
	a = m.M
	goto A
b:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ac == 0 {
		goto l
	}
	cv = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cv {
		goto l
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cw
	if cw != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
l:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ad == 0 {
		goto m
	}
	cx = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cx {
		goto m
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cy
	if cy != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
m:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ae == 0 {
		goto n
	}
	cz = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cz {
		goto n
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cA
	if cA != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
n:
	eY = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if eY == 0 {
		goto f
	}
	cB = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cC = *(*int32)(unsafe.Add(a, uint32(cB)+88))
	if cC != 0 {
		goto ad
	}
	i = 0
ae:
	e0 = m.G25
	j = *(*int32)(unsafe.Add(a, uint32(e0)))
	if i == j {
		goto af
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)+84))
	if -1 < e2 {
		goto o
	}
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if e3&64 == 0 {
		goto o
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(e4)+84))
	if -1 < cD {
		goto B
	}
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+87)))
	if e5&64 == 0 {
		goto B
	}
	cE = 1
	if i == j {
		T = cE
		goto g
	}
	aD = *(*int32)(unsafe.Add(a, uint32(i)+172))
	if aD == 0 {
		goto ag
	}
	cF = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	if 1 <= cF {
		goto ah
	}
	cJ = 0
ai:
	aO = cJ
C:
	if aO == 0 {
		goto d
	}
af:
	Fn2963(m, cB, b+76, b+108, b+104)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ag == 0 {
		goto p
	}
	cR = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cR {
		goto p
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cS
	if cS != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
p:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ah == 0 {
		goto q
	}
	cT = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cT {
		goto q
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cU
	if cU != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
q:
	cV = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = cV + 48525
	fe = m.G6
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	L = m.Env.PyObject_CallFunction(m, ff, cV+27538, b)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if L != 0 {
		goto aj
	}
	if V == 0 {
		goto d
	}
	cW = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cW {
		goto d
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cX
	if cX == 0 {
		c0 = V
		goto D
	}
d:
	c1 = m.G1
	Fn2851(m, c1+41602, k, c1+2605)
	a = m.M
	goto f
c:
	Fn2831(m, C)
	a = m.M
	cl = 0
	Fn2831(m, cl)
	a = m.M
	Fn2831(m, D)
	a = m.M
	cm = m.G1
	Fn2851(m, cm+41539, 54, cm+2605)
	a = m.M
	Fn2963(m, l1, b+92, b+96, b+88)
	a = m.M
	eI = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eI
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eJ
	eK = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eK
	S = m.Env.PyTuple_FromArray(m, b+76, int32(3))
	a = m.M
	if S == cl {
		goto r
	}
	t = Fn2887(m, q, S, 0)
	a = m.M
	cn = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cn {
		goto E
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = co
	if co != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
E:
	cp = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cp {
		goto F
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cq
	if cq != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
F:
	if t == 0 {
		goto r
	}
	eL = m.G18
	if t == eL {
		goto G
	}
	eM = m.G17
	if t == eM {
		goto G
	}
	eN = m.G5
	if t != eN {
		goto ak
	}
G:
	eO = m.G18
	aA = base.B2i32(t == eO)
al:
	cr = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cr {
		goto H
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cs
	if cs != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
H:
	if aA < 0 {
		goto r
	}
	if aA != 0 {
		goto am
	}
	eQ = m.Env.PyThreadState_Get(m)
	a = m.M
	eR = *(*int32)(unsafe.Add(a, uint32(b)+92))
	eS = *(*int32)(unsafe.Add(a, uint32(b)+96))
	eT = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn2880(m, eQ, eR, eS, eT)
	a = m.M
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aB
r:
	Fn2962(m, l1, v, w, x)
	a = m.M
	k = 53
	goto b
s:
	b5 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	ab = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = az
	b6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b6
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ay
	if ab == b6 {
		goto t
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < b7 {
		goto t
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = b8
	if b8 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
t:
	if H == 0 {
		goto u
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < b9 {
		goto u
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ca
	if ca != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
u:
	if I == 0 {
		goto v
	}
	cb = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cb {
		goto v
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cc
	if cc != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
v:
	ey = *(*int32)(unsafe.Add(a, uint32(b)+100))
	cd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cd
	if s == cd {
		goto j
	}
	ez = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[2])))
	eA = *(*int32)(unsafe.Add(a, uint32(s)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(eA)+64))
	if cf != 0 {
		goto an
	}
	eB = m.Env.PyObject_Call(m, s, ce, int32(0))
	a = m.M
	J = eB
I:
	ch = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ch {
		goto J
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ci
	if ci != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
J:
	if J != 0 {
		goto ao
	}
	k = 53
	goto b
a:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+92))
	b1 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < b1 {
		goto K
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = b2
	if b2 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
K:
	if e == 1 {
		goto ap
	}
	if e == 0 {
		goto aq
	}
	ev = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ew = *(*int32)(unsafe.Add(a, uint32(b)+96))
	v = l
	C = ew
	w = n
	q = g
	x = o
	D = ev
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = G
	e = 1
	goto a
w:
	ej = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ek = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[3])))
	if bO != ek {
		goto ar
	}
	el = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if el == 0 {
		goto as
	}
	em = m.G1
	en = m.G6
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	m.Env.PyErr_SetString(m, eo, em+4964)
	a = m.M
	R = -1
L:
	bT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bT {
		e = R
		goto a
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bU
	if bU == 0 {
		b0 = R
		goto M
	}
	e = R
	goto a
k:
	if h != 0 {
		goto at
	}
	Fn2972(m, c)
	a = m.M
	e = -1
	goto a
x:
	bI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bI {
		k = E
		goto b
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bJ
	if bJ != 0 {
		k = E
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	k = E
	goto b
au:
	d5 = m.G4
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	m.Env.PyErr_SetObject(m, d6, a2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	goto x
av:
	bH = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < bH {
		ay = l2
		H = aq
		az = at
		s = ar
		I = as
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bH + 1
	ay = l2
	H = aq
	az = at
	s = ar
	I = as
	goto s
N:
	bG = 0
	v = bC
	C = bG
	w = bD
	q = bE
	x = bF
	D = bG
	goto c
ab:
	aq = *(*int32)(unsafe.Add(a, uint32(f)+24))
	ar = *(*int32)(unsafe.Add(a, uint32(f)+20))
	c3 = 0
	*(*int64)(unsafe.Add(a, uint32(f)+20)) = c3
	as = *(*int32)(unsafe.Add(a, uint32(f)+32))
	at = *(*int32)(unsafe.Add(a, uint32(f)+28))
	*(*int64)(unsafe.Add(a, uint32(f)+28)) = c3
	if l2 != 0 {
		goto av
	}
	bC = aq
	bD = at
	bE = ar
	bF = as
	goto N
aa:
	c6 = m.G5
	if l2 == c6 {
		goto aw
	}
	aP = 51
	if l2 == 0 {
		k = aP
		goto b
	}
	c7 = m.G1
	c8 = m.G15
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	m.Env.PyErr_SetString(m, c9, c7+63005)
	a = m.M
	k = aP
	goto b
aw:
	da = *(*int32)(unsafe.Add(a, uint32(f)+8))
	u = *(*int32)(unsafe.Add(a, uint32(da)+12))
	if u == 0 {
		aQ = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = aQ + 56813
		db = m.G11
		dc = *(*int32)(unsafe.Add(a, uint32(db)))
		dd = m.Env.PyErr_Format(m, dc, aQ+62460, b+16)
		a = m.M
		k = 53
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = u
	aR = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aR {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aR + 1
ax:
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aS
	de = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	r = m.Env.PyObject_VectorcallMethod(m, df, b+76, int32(-2147483647), aS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = r
	aT = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aT {
		goto O
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aU
	if aU != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
O:
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aV
	E = 53
	if r == aV {
		k = E
		goto b
	}
	dg = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[5])))
	y = m.Env.X_PyType_Lookup(m, aW, aX)
	a = m.M
	if y == 0 {
		goto ay
	}
	dh = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(dh)+136))
	if aY != 0 {
		goto az
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aZ {
		g = y
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aZ + 1
	g = y
P:
	dk = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[6])))
	z = m.Env.X_PyType_Lookup(m, a1, a2)
	a = m.M
	if z == 0 {
		goto au
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+136))
	if a4 != 0 {
		goto aA
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a5 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = a5 + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = z
	a6 = a3
	A = z
aC:
	dm = m.G12
	if a6 == dm {
		goto aD
	}
	F = 0
	O = A
	bb = b + 80
	bc = -2147483648
aE:
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	P = Fn2843(m, O, bb, bc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = P
	if F == bd {
		goto y
	}
	be = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < be {
		goto y
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bf
	if bf != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
y:
	bg = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bg {
		goto Q
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bh
	if bh != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
Q:
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bi
	if P == bi {
		goto x
	}
	bj = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bj {
		goto R
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bk
	if bk != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	bl = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bl {
		goto S
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bm
	if bm != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	dn = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aj = dn
aF:
	B = *(*int32)(unsafe.Add(a, uint32(aj)))
	if B == 0 {
		goto aG
	}
	do = m.G5
	if B != do {
		goto aH
	}
aG:
	bn = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	if bn != 0 {
		aj = bn
		goto aF
	}
	ak = 0
	l = ak
	n = ak
	o = ak
aI:
	dq = *(*int32)(unsafe.Add(a, uint32(f)+8))
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+8))
	if dr != 0 {
		goto aJ
	}
	bq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bq + 73301
	ds = m.G11
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = m.Env.PyErr_Format(m, dt, bq+62460, b+32)
	a = m.M
	bC = l
	bD = n
	bE = g
	bF = o
	goto N
az:
	a0 = m.T0[aY].(func(*base.Module, int32, int32, int32) int32)(m, y, r, aW)
	a = m.M
	if a0 == 0 {
		k = E
		goto b
	}
	g = a0
	goto P
ay:
	di = m.G4
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	m.Env.PyErr_SetObject(m, dj, aX)
	a = m.M
	k = E
	goto b
aA:
	W = m.T0[a4].(func(*base.Module, int32, int32, int32) int32)(m, z, r, a1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = W
	if W == 0 {
		goto x
	}
	dl = *(*int32)(unsafe.Add(a, uint32(W)+4))
	a6 = dl
	A = W
	goto aC
aD:
	X = *(*int32)(unsafe.Add(a, uint32(A)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(A)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < a7 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = a7 + 1
aK:
	a8 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < a8 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = a8 + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = X
	a9 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a9 {
		goto T
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ba
	if ba != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
T:
	F = ai
	O = X
	bb = b + 76
	bc = 1
	goto aE
aH:
	bo = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bo {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bo + 1
aM:
	al = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bp {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bp + 1
aN:
	dp = m.Env.PyException_GetTraceback(m, B)
	a = m.M
	l = al
	n = B
	o = dp
	goto aI
aJ:
	Q = 0
	dv = *(*int32)(unsafe.Add(a, uint32(f)+16))
	p = m.Env.PyDict_Copy(m, dv)
	a = m.M
	if p == 0 {
		v = l
		C = 0
		w = n
		q = g
		x = o
		D = Q
		goto c
	}
	br = *(*int32)(unsafe.Add(a, uint32(f)+12))
	dw = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(dw)+8))
	dx = *(*int32)(unsafe.Add(a, uint32(am)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(dx)+64))
	if bs == 0 {
		goto aO
	}
	dy = m.G1
	dz = m.Env.Py_EnterRecursiveCall(m, dy+12755)
	a = m.M
	if dz != 0 {
		v = l
		C = p
		w = n
		q = g
		x = o
		D = Q
		goto c
	}
	an = m.T0[bs].(func(*base.Module, int32, int32, int32) int32)(m, am, br, p)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if an == 0 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = an
	c = an
aQ:
	bt = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bt {
		goto U
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bu
	if bu != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	dE = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[3])))
	if ap != dF {
		goto aR
	}
	dG = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if dG == 0 {
		goto aS
	}
	dH = m.G1
	dI = m.G6
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	m.Env.PyErr_SetString(m, dJ, dH+4964)
	a = m.M
	e = -1
	goto a
aO:
	ao = m.Env.PyObject_Call(m, am, br, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ao
	if ao == 0 {
		v = l
		C = p
		w = n
		q = g
		x = o
		D = Q
		goto c
	}
	c = ao
	goto aQ
aP:
	dA = m.Env.PyErr_Occurred(m)
	a = m.M
	if dA != 0 {
		v = l
		C = p
		w = n
		q = g
		x = o
		D = Q
		goto c
	}
	dB = m.G1
	dC = m.G20
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	m.Env.PyErr_SetString(m, dD, dB+51292)
	a = m.M
	v = l
	C = p
	w = n
	q = g
	x = o
	D = Q
	goto c
aR:
	bz = *(*int32)(unsafe.Add(a, uint32(ap)+40))
	if bz == 0 {
		goto V
	}
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	if bA == 0 {
		goto V
	}
	dM = m.T0[bA].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	h = dM
	goto k
aS:
	dK = m.G5
	bv = Fn2869(m, c, dK, b+100)
	a = m.M
	if bv != 1 {
		e = bv
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bw {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bw + 1
aT:
	dL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(dL)+40))
	if bx == 0 {
		G = c
		goto e
	}
	by = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	if by == 0 {
		G = c
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = by
	G = c
	goto e
V:
	dN = m.G50
	if ap != dN {
		goto W
	}
	dO = m.Env.PyGen_GetCode(m, c)
	a = m.M
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(dO)+25)))
	if dP&1 == 0 {
		goto W
	}
	bB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= bB {
		d = c
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bB + 1
	d = c
	goto w
W:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
	dQ = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[7])))
	Y = m.Env.PyObject_VectorcallMethod(m, dR, b+76, int32(-2147483647), int32(0))
	a = m.M
	if Y != 0 {
		h = Y
		goto k
	}
	dS = m.G4
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = m.Env.PyErr_ExceptionMatches(m, dT)
	a = m.M
	if dU == 0 {
		h = Y
		goto k
	}
	dV = m.G1
	dW = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	dX = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[7])))
	dY = m.Env.PyObject_HasAttr(m, c, dX)
	a = m.M
	m.Env.PyErr_SetRaisedException(m, dW)
	a = m.M
	if dY != 0 {
		h = Y
		goto k
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d0
	d1 = m.G1
	d2 = m.G15
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = m.Env.PyErr_Format(m, d3, d1+48731, b+64)
	a = m.M
	e = -1
	goto a
at:
	d7 = m.Env.PyIter_Check(m, h)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if d7 != 0 {
		goto aU
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(au)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d8
	d9 = m.G1
	ea = m.G15
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	ec = m.Env.PyErr_Format(m, eb, d9+124651, b+48)
	a = m.M
	av = -1
	bK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bK {
		e = av
		goto a
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bL
	if bL != 0 {
		e = av
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	e = av
	goto a
aU:
	ed = m.G51
	ee = m.G1
	if au == ed {
		goto aV
	}
	ef = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[3])))
	if au != ef {
		d = h
		goto w
	}
aV:
	eg = m.G1
	eh = m.G15
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	m.Env.PyErr_SetString(m, ei, eg+63132)
	a = m.M
	aw = -1
	bM = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bM {
		e = aw
		goto a
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bN
	if bN != 0 {
		e = aw
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	e = aw
	goto a
M:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = b0
	goto a
ar:
	er = *(*int32)(unsafe.Add(a, uint32(bO)+112))
	bV = m.T0[er].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bV
	if bV == 0 {
		goto aW
	}
	es = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(es)+40))
	if bW == 0 {
		G = d
		goto e
	}
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+12))
	if bX == 0 {
		G = d
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = bX
	G = d
	goto e
as:
	ep = m.G5
	bP = Fn2869(m, d, ep, b+100)
	a = m.M
	if bP != 1 {
		R = bP
		goto L
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bQ {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bQ + 1
aX:
	eq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(eq)+40))
	if bR == 0 {
		goto X
	}
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+12))
	if bS == 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = bS
X:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = d
	R = 1
	goto L
aW:
	et = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	eu = Fn2884(m, et, b+100)
	a = m.M
	if eu != 0 {
		goto aY
	}
	Z = 0
aZ:
	bY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bY {
		e = Z
		goto a
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bZ
	if bZ != 0 {
		e = Z
		goto a
	}
	b0 = Z
	goto M
aY:
	Z = -1
	goto aZ
aq:
	ex = *(*int32)(unsafe.Add(a, uint32(b)+100))
	ay = ex
	H = l
	az = n
	s = g
	I = o
	goto s
ap:
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = g
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aa == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	b3 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < b3 {
		goto z
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = b4
	if b4 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto A
j:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ey
	goto f
an:
	eC = m.G1
	eD = m.Env.Py_EnterRecursiveCall(m, eC+12755)
	a = m.M
	if eD != 0 {
		goto Y
	}
	cg = m.T0[cf].(func(*base.Module, int32, int32, int32) int32)(m, s, ce, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cg != 0 {
		J = cg
		goto I
	}
	eE = m.Env.PyErr_Occurred(m)
	a = m.M
	if eE != 0 {
		goto Y
	}
	eF = m.G1
	eG = m.G20
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	m.Env.PyErr_SetString(m, eH, eF+51292)
	a = m.M
Y:
	J = 0
	goto I
ao:
	cj = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cj {
		goto j
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ck
	if ck != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto j
am:
	eU = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn2831(m, eU)
	a = m.M
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aC
	eV = *(*int32)(unsafe.Add(a, uint32(b)+96))
	Fn2831(m, eV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aC
	eW = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn2831(m, eW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aC
	Fn2962(m, l1, v, w, x)
	a = m.M
	ct = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < cu {
		goto f
	}
	eX = m.G5
	*(*int32)(unsafe.Add(a, uint32(eX))) = cu + 1
	goto f
ak:
	eP = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	aA = eP
	goto al
ad:
	eZ = *(*int32)(unsafe.Add(a, uint32(cC)+4))
	i = eZ
	goto ae
o:
	fd = m.Env.PyErr_GivenExceptionMatches(m, i, j)
	a = m.M
	aO = fd
	goto C
B:
	if cD&67108864 == 0 {
		goto o
	}
	aH = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 1 <= aH {
		goto a0
	}
	aN = 0
Z:
	aO = aN
	goto C
g:
	cJ = T
	goto ai
ag:
	aG = i
a1:
	if aG == 0 {
		goto a2
	}
	cI = *(*int32)(unsafe.Add(a, uint32(aG)+128))
	if cI != j {
		aG = cI
		goto a1
	}
	T = cE
	goto g
ah:
	aE = aD + 16
	aF = cF + -1
a3:
	cG = *(*int32)(unsafe.Add(a, uint32(aE)))
	cH = base.B2i32(cG == j)
	if cG == j {
		T = cH
		goto g
	}
	if aF != 0 {
		aE = aE + 4
		aF = aF + -1
		goto a3
	}
	T = cH
	goto g
a2:
	e6 = m.G24
	T = base.B2i32(j == e6)
	goto g
a0:
	aI = j + 16
	cK = aH
a4:
	e7 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if i == e7 {
		goto a5
	}
	cL = cK + -1
	if cL != 0 {
		aI = aI + 4
		cK = cL
		goto a4
	}
	aJ = 0
a6:
	K = *(*int32)(unsafe.Add(a, uint32(j+16+aJ<<2)))
	e8 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)+84))
	if -1 < e9 {
		goto h
	}
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(K)+87)))
	if fa&64 == 0 {
		goto h
	}
	af = 1
	if i == K {
		U = af
		goto i
	}
	aK = *(*int32)(unsafe.Add(a, uint32(i)+172))
	if aK == 0 {
		goto a7
	}
	cM = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	if cM < 1 {
		goto h
	}
	aL = aK + 16
	cN = cM
a8:
	fb = *(*int32)(unsafe.Add(a, uint32(aL)))
	if fb == K {
		U = af
		goto i
	}
	cO = cN + -1
	if cO == 0 {
		goto h
	}
	aL = aL + 4
	cN = cO
	goto a8
a5:
	aN = 1
	goto Z
i:
	aN = U
	goto Z
a9:
	U = 0
	goto i
h:
	cQ = aJ + 1
	if cQ != aH {
		aJ = cQ
		goto a6
	}
	goto a9
a7:
	aM = i
ba:
	if aM == 0 {
		goto bb
	}
	cP = *(*int32)(unsafe.Add(a, uint32(aM)+128))
	if cP != K {
		aM = cP
		goto ba
	}
	U = af
	goto i
bb:
	fc = m.G24
	if K == fc {
		U = af
		goto i
	}
	goto h
D:
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
	goto d
aj:
	m.Env.PyException_SetCause(m, L, V)
	a = m.M
	fg = m.G6
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	m.Env.PyErr_SetObject(m, fh, L)
	a = m.M
	cY = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cY {
		goto d
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cZ
	if cZ != 0 {
		goto d
	}
	c0 = L
	goto D
}
func Fn3670(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bb, dk, b, dl, aG, aH, bc, aI, dm, dn, p, ao, do, dp, dq, ap int32
	var bd, c, aq, dr, ds, i, dt, aJ, be, du, dv, E, bf, aK, dw, dx int32
	var q, bg, dy, dz, ar, bh, bi, bj, bk, as, at, dA, dB, dC, bl, bm int32
	var bn, bo, bp, r, dD, dE, j, bq, br, dF, dG, dH, dI, bs, bt, N int32
	var bu, bv, bw, bx, au, dJ, dK, av, dL, dM, O, F, by, bz, dN, bA int32
	var dO, bB, dP, dQ, d, bC, bD, dR, aw, f, dS, bE, aL, dT, dU, dV int32
	var dW, P, aM, bF, bG, dX, bH, dY, dZ, d0, d1, d2, bI, d3, bJ, d4 int32
	var Q, bK, d5, bL, R, bM, bN, d6, d7, G, bO, aN, d8, d9, s, bP int32
	var bQ, bR, bS, bT, ea, eb, ec, ed, ee, ef, eg, ax, bU, bV, eh, ei int32
	var ej, ek, bW, bX, bY, el, aO, bZ, em, en, aP, b0, aQ, eo, ep, b1 int32
	var b2, b3, eq, aR, b4, er, es, ay, et, eu, b5, b6, b7, b8, b9, g int32
	var h, ca, ev, ew, H, ex, ey, e, S, cb, cc, cd, ce, ez, aS, eA int32
	var T, cf, cg, eB, eC, eD, ch, k, eE, ci, eF, cj, eG, eH, l, ck int32
	var cl, cm, eI, eJ, aT, aU, cn, co, cp, cq, I, U, cr, cs, ct, V int32
	var cu, cv, cw, cx, eK, eL, W, X, cy, cz, aV, aW, cA, cB, n, az int32
	var aA, t, cC, J, cD, cE, cF, cG, cH, cI, aB, cJ, cK, aX, aY, Y int32
	var aC, Z, aa, ab, ac, ad, cL, cM, cN, cO, cP, aD, cQ, cR, cS, ae int32
	var af, ag, ah, cT, cU, cV, aE, cW, cX, cY, cZ, c0, c1, aZ, a0, a1 int32
	var a2, a3, ai, aj, ak, al, am, c2, a4, a5, c3, K, L, a6, u, v int32
	var w, x, y, c4, a7, a8, a9, ba, z, A, B, C, D, c5, c6, c7 int32
	var c8, c9, da, db, dc, dd, de, df, dg, o, aF, dh, di, dj, an int32
	var eM int64
	_, _, _ = dq, dC, ee
	bb = 0
	dk = m.G0
	b = dk - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bb
	dl = m.G1
	eM = *(*int64)(unsafe.Add(a, uint32(dl)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eM
	if l3 == bb {
		goto x
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aG < 0 {
		goto b
	}
	if aG == 0 {
		goto x
	}
	switch l2 {
	case 0:
		goto y
	case 1:
		goto ac
	default:
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	at = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = at + 52969
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = at + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = at + 124857
	dA = m.G15
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	dC = m.Env.PyErr_Format(m, dB, at+124398, b+16)
	a = m.M
b:
	dj = m.G1
	Fn3445(m, dj+52932, 522, dj+4445)
	a = m.M
	an = 0
g:
	m.G0 = b + 96
	return an
d:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aF == 0 {
		an = o
		goto g
	}
	dh = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dh {
		an = o
		goto g
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = di
	if di != 0 {
		an = o
		goto g
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	an = o
	goto g
h:
	c5 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < c5 {
		goto z
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = c6
	if c6 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
z:
	if E == 0 {
		goto k
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < c7 {
		goto k
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = c8
	if c8 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
k:
	if A == 0 {
		goto l
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < c9 {
		goto l
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = da
	if da != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
l:
	if D == 0 {
		goto m
	}
	db = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < db {
		goto m
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dc
	if dc != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
m:
	if B == 0 {
		goto n
	}
	dd = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dd {
		goto n
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = de
	if de != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
n:
	if C == 0 {
		o = z
		goto d
	}
	df = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < df {
		o = z
		goto d
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dg
	if dg != 0 {
		o = z
		goto d
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	o = z
	goto d
o:
	z = 0
	A = a7
	B = a8
	C = a9
	D = ba
	goto h
a:
	c4 = m.G1
	Fn3445(m, c4+52932, y, c4+4445)
	a = m.M
	a7 = u
	a8 = v
	a9 = w
	ba = x
	goto o
c:
	a6 = 0
	u = a6
	v = a6
	w = K
	x = a6
	y = L
	goto a
p:
	c3 = 0
	u = d
	v = a4
	w = c3
	x = c3
	y = a5
	goto a
e:
	c2 = m.G1
	Fn3445(m, c2+52932, ak, c2+4445)
	a = m.M
	a7 = ai
	a8 = aj
	a9 = al
	ba = am
	goto o
q:
	ai = aZ
	aj = a3
	ak = a0
	al = a1
	am = a2
	goto e
A:
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
	aZ = cX
	a0 = cY
	a1 = cZ
	a2 = c0
	a3 = c1
	goto q
r:
	cT = *(*int32)(unsafe.Add(a, uint32(ae)))
	if cT <= 1073741823 {
		goto ae
	}
	cU = 0
	ai = af
	aj = cU
	ak = ag
	al = cU
	am = ah
	goto e
B:
	ae = s
	af = d
	ag = 535
	ah = G
	goto r
C:
	cQ = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < cQ {
		goto D
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = cR
	if cR != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
D:
	cS = m.G1
	Fn3445(m, cS+52932, cP, cS+4445)
	a = m.M
	a7 = d
	a8 = g
	a9 = e
	ba = h
	goto o
E:
	cL = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cL {
		goto F
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = cM
	if cM != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
F:
	if Y == 0 {
		aZ = Z
		a0 = aa
		a1 = ab
		a2 = ac
		a3 = ad
		goto q
	}
	cN = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cN {
		aZ = Z
		a0 = aa
		a1 = ab
		a2 = ac
		a3 = ad
		goto q
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cO
	if cO != 0 {
		ai = Z
		aj = ad
		ak = aa
		al = ab
		am = ac
		goto e
	}
	cW = Y
	cX = Z
	cY = aa
	cZ = ab
	c0 = ac
	c1 = ad
	goto A
G:
	bw = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bw {
		goto H
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bx
	if bx != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
H:
	if bv != 0 {
		goto af
	}
	au = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = au
	dJ = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dK
	av = 529
	dL = m.G9
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	O = Fn3456(m, dM, b+84, -2147483647, au)
	a = m.M
	if O == au {
		K = au
		L = av
		goto c
	}
	F = 0
	Fn3493(m, O, F, F, F)
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < by {
		K = F
		L = av
		goto c
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bz
	if bz != 0 {
		K = F
		L = av
		goto c
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	K = F
	L = av
	goto c
ag:
	bu = m.G1
	Fn3445(m, bu+52932, 524, bu+4445)
	a = m.M
	o = aq
	goto d
ah:
	N = 0
	Y = N
	aC = i
	Z = N
	aa = 527
	ab = N
	ac = N
	ad = N
	goto E
ai:
	bn = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bn {
		goto I
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = bo
	if bo != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
I:
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bp {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bp + 1
aj:
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = r
	dD = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	j = m.Env.PyObject_VectorcallMethod(m, dE, b+80, int32(-2147483647), r)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bq {
		goto J
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = br
	if br != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
J:
	if j != 0 {
		goto ak
	}
	K = r
	L = 528
	goto c
al:
	if p == 0 {
		goto b
	}
	bl = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bl {
		goto b
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bm
	if bm != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto b
s:
	aq = 0
	dr = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[9])))
	i = Fn3440(m, ds, aq, aq)
	a = m.M
	if i == aq {
		goto ag
	}
	dt = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[10])))
	be = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < be {
		E = aJ
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = be + 1
	du = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[10])))
	E = dv
am:
	bf = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bf {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bf + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	aK = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dx
	q = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[13])))
	if q == 0 {
		goto ah
	}
	bg = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bg {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bg + 1
ao:
	dy = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[16])))
	ar = m.Env.PyObject_VectorcallMethod(m, dz, b+80, int32(-2147483645), q)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bh {
		goto K
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bi
	if bi != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
K:
	bj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bj {
		goto L
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bk
	if bk != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
L:
	if ar != 0 {
		goto ai
	}
	as = 0
	ai = as
	aj = as
	ak = 527
	al = as
	am = as
	goto e
x:
	if l2 != 1 {
		goto ad
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	bd = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bd {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bd + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ap
	c = ap
	goto s
y:
	aI = 0
	dm = m.G1
	dn = Fn3571(m, l3, l1+l2<<2, b+80, aI, b+76, l2, aG, dm+52969, aI)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if dn < aI {
		goto al
	}
	if l2 != 0 {
		c = p
		goto s
	}
	if p != 0 {
		c = p
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	ao = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ao + 52969
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ao + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ao + 124857
	do = m.G15
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = m.Env.PyErr_Format(m, dp, ao+124398, b+48)
	a = m.M
	goto b
ac:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)))
	bc = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bc {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bc + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aH
	goto y
ak:
	dF = m.G18
	if j == dF {
		goto M
	}
	dG = m.G17
	if j == dG {
		goto M
	}
	dH = m.G5
	if j != dH {
		goto ar
	}
M:
	dI = m.G18
	bv = base.B2i32(j == dI)
	goto G
ar:
	bs = 0
	bt = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if bs <= bt {
		bv = bt
		goto G
	}
	ae = j
	af = bs
	ag = 528
	ah = 0
	goto r
af:
	dN = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[17])))
	dO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(dO)+72))
	if bB == 0 {
		goto as
	}
	dP = m.T0[bB].(func(*base.Module, int32, int32) int32)(m, c, bA)
	a = m.M
	d = dP
at:
	if d != 0 {
		goto au
	}
	K = r
	L = 531
	goto c
as:
	dQ = m.Env.PyObject_GetAttr(m, c, bA)
	a = m.M
	d = dQ
	goto at
au:
	bC = 532
	bD = 0
	dR = m.Env.PyObject_Size(m, d)
	a = m.M
	switch dR + 1 {
	case 0:
		u = d
		v = bD
		w = r
		x = bD
		y = bC
		goto a
	default:
	case 3:
		goto av
	}
aw:
	eh = m.G18
	if d == eh {
		goto N
	}
	ei = m.G17
	if d == ei {
		goto N
	}
	ej = m.G5
	if d != ej {
		goto ax
	}
N:
	ek = m.G18
	bY = base.B2i32(d == ek)
ay:
	if bY == 0 {
		goto az
	}
	el = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[18])))
	bZ = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bZ {
		aP = aO
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bZ + 1
	em = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[18])))
	aP = en
aA:
	b0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b0 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b0 + 1
aB:
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aQ
	eo = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	b1 = m.Env.PyObject_VectorcallMethod(m, ep, b+80, int32(-2147483647), aQ)
	a = m.M
	b2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b2 {
		goto O
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b3
	if b3 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
O:
	if b1 == 0 {
		goto aC
	}
	g = b1
	h = aP
f:
	ca = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ev
	ew = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[21])))
	H = Fn3440(m, ew, b+80, 1)
	a = m.M
	if H != 0 {
		goto aD
	}
	u = d
	v = g
	w = r
	x = h
	y = 544
	goto a
P:
	u = d
	v = b7
	w = 0
	x = b8
	y = b9
	goto a
av:
	aw = 0
	f = Fn3588(m, d, 1, aw)
	a = m.M
	if f == aw {
		a4 = aw
		a5 = bC
		goto p
	}
	dS = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[22])))
	if f == bE {
		goto Q
	}
	aL = 0
	dT = m.G5
	if f == dT {
		R = aL
		goto i
	}
	dU = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dV = m.G27
	if dU != dV {
		goto aE
	}
	dW = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if dW != 1 {
		R = aL
		goto i
	}
	P = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aM = P & 32
	bF = int32(uint32(P)>>2) & 7
	if bF == 1 {
		goto aF
	}
	if bF != 2 {
		goto aG
	}
	if aM == 0 {
		goto aH
	}
	if P&64 != 0 {
		goto aI
	}
	bG = 28
aJ:
	dX = int32(*(*uint16)(unsafe.Add(a, uint32(f+bG))))
	Q = dX
j:
	if Q == 58 {
		goto Q
	}
	R = aL
i:
	bM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bM {
		goto R
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bN
	if bN != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
R:
	if R == 0 {
		goto aw
	}
	d6 = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[23])))
	G = m.Env.PyNumber_Add(m, d7, d)
	a = m.M
	if G != 0 {
		goto aK
	}
	a4 = aw
	a5 = 534
	goto p
Q:
	R = 1
	goto i
aE:
	bK = 0
	d5 = m.Env.PyObject_RichCompare(m, f, bE, int32(2))
	a = m.M
	bL = Fn3579(m, d5)
	a = m.M
	if bK <= bL {
		R = bL
		goto i
	}
	ae = f
	af = d
	ag = 532
	ah = bK
	goto r
aG:
	if aM == 0 {
		goto aL
	}
	if P&64 != 0 {
		goto aM
	}
	bI = 28
aN:
	bJ = f + bI
aO:
	d4 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	Q = d4
	goto j
aH:
	d1 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	d2 = int32(*(*uint16)(unsafe.Add(a, uint32(d1))))
	Q = d2
	goto j
aF:
	if aM == 0 {
		goto aP
	}
	if P&64 != 0 {
		goto aQ
	}
	bH = 28
aR:
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(f+bH))))
	Q = dY
	goto j
aI:
	bG = 20
	goto aJ
aP:
	dZ = *(*int32)(unsafe.Add(a, uint32(f)+28))
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(dZ))))
	Q = d0
	goto j
aQ:
	bH = 20
	goto aR
aL:
	d3 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	bJ = d3
	goto aO
aM:
	bI = 20
	goto aN
aK:
	bO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bO {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bO + 1
aS:
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aN
	d8 = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	s = m.Env.PyObject_VectorcallMethod(m, d9, b+80, int32(-2147483647), aN)
	a = m.M
	bP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bP {
		goto S
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bQ
	if bQ != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
S:
	if s == 0 {
		b7 = aN
		b8 = G
		b9 = 535
		goto P
	}
	bR = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+56))
	if bS == 0 {
		goto aT
	}
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	if bT != 0 {
		goto aU
	}
aT:
	ea = *(*int32)(unsafe.Add(a, uint32(bR)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = ea
	eb = m.G1
	ec = m.G15
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = m.Env.PyErr_Format(m, ed, eb+65605, b)
	a = m.M
	goto B
aU:
	ef = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[24])))
	ax = m.T0[bT].(func(*base.Module, int32, int32) int32)(m, s, eg)
	a = m.M
	if ax == 0 {
		goto B
	}
	bU = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bU {
		g = ax
		h = G
		goto f
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bV
	if bV != 0 {
		g = ax
		h = G
		goto f
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	g = ax
	h = G
	goto f
ax:
	bW = 0
	bX = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if bW <= bX {
		bY = bX
		goto ay
	}
	a4 = bW
	a5 = 536
	goto p
aC:
	b7 = aQ
	b8 = aP
	b9 = 539
	goto P
az:
	eq = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[25])))
	b4 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < b4 {
		ay = aR
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = b4 + 1
	er = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[25])))
	ay = es
aV:
	et = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eu = m.G27
	if et != eu {
		goto aW
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b5 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b5 + 1
aX:
	g = c
	h = ay
	goto f
aW:
	b6 = m.Env.PyObject_Str(m, c)
	a = m.M
	if b6 != 0 {
		g = b6
		h = ay
		goto f
	}
	u = d
	v = 0
	w = r
	x = ay
	y = 543
	goto a
aD:
	ex = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[20])))
	e = Fn3442(m, H, ey)
	a = m.M
	if e == 0 {
		cP = 544
		aD = H
		goto C
	}
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < S {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = S + 1
	if S == 1073741823 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = S
	if S != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	cb = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cb {
		goto T
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cc
	if cc != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
T:
	cd = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cd {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cd + 1
aY:
	ce = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[26])))
	aS = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[27])))
	eA = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	T = m.Env.X_PyDict_GetItem_KnownHash(m, ez, aS, eA)
	a = m.M
	if T == 0 {
		goto aZ
	}
	cf = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cf {
		k = T
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = cf + 1
	k = T
U:
	eE = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[28])))
	eF = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(eF)+72))
	if cj == 0 {
		goto a0
	}
	eG = m.T0[cj].(func(*base.Module, int32, int32) int32)(m, k, ci)
	a = m.M
	l = eG
a1:
	ck = 545
	if l == 0 {
		aX = k
		aY = ck
		goto V
	}
	cl = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cl {
		goto W
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cm
	if cm != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
W:
	eI = *(*int32)(unsafe.Add(a, uint32(l)+4))
	eJ = m.G12
	if eI == eJ {
		goto a2
	}
	I = 0
	U = l
	cr = b + 84
	cs = -2147483647
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = I
	ct = 0
	V = Fn3456(m, U, cr, cs, ct)
	a = m.M
	if I == ct {
		goto u
	}
	cu = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cu {
		goto u
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cv
	if cv != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
u:
	cw = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cw {
		goto X
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cx
	if cx != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
X:
	if V != 0 {
		goto a4
	}
	aX = 0
	aY = ck
V:
	Y = aX
	aC = e
	Z = d
	aa = aY
	ab = e
	ac = h
	ad = g
	goto E
Y:
	aX = 0
	aY = 545
	goto V
aZ:
	cg = m.Env.PyErr_Occurred(m)
	a = m.M
	if cg == 0 {
		goto a5
	}
	eB = m.G22
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = m.Env.PyErr_GivenExceptionMatches(m, cg, eC)
	a = m.M
	if eD == 0 {
		goto Y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a5:
	ch = Fn3464(m, aS)
	a = m.M
	if ch == 0 {
		goto Y
	}
	k = ch
	goto U
a0:
	eH = m.Env.PyObject_GetAttr(m, k, ci)
	a = m.M
	l = eH
	goto a1
a2:
	aT = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cn = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < cn {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = cn + 1
a6:
	co = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < co {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = co + 1
a7:
	cp = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cp {
		goto Z
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cq
	if cq != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Z:
	I = aU
	U = aT
	cr = b + 80
	cs = 2
	goto a3
a4:
	eK = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eL = m.G12
	if eK == eL {
		goto a8
	}
	n = 0
	az = b + 84
	aA = -2147483647
	t = e
v:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = n
	cC = 0
	J = Fn3456(m, t, az, aA, cC)
	a = m.M
	if n == cC {
		goto w
	}
	cD = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cD {
		goto w
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cE
	if cE != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
w:
	cF = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cF {
		goto aa
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cG
	if cG != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aa:
	cH = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cH {
		goto ab
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cI
	if cI != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ab:
	if J != 0 {
		goto a9
	}
	u = d
	v = g
	w = e
	x = h
	y = 545
	goto a
a8:
	W = *(*int32)(unsafe.Add(a, uint32(e)+8))
	X = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cy = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cy {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = cy + 1
ba:
	cz = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cz {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = cz + 1
bb:
	aV = 2
	aW = b + 80
	cA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cA {
		n = X
		az = aW
		aA = aV
		t = W
		goto v
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cB
	if cB != 0 {
		n = X
		az = aW
		aA = aV
		t = W
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	n = X
	az = aW
	aA = aV
	t = W
	goto v
a9:
	aB = Fn3635(m, h, J)
	a = m.M
	if aB == 0 {
		cP = 545
		aD = J
		goto C
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cJ {
		z = aB
		A = d
		B = g
		C = e
		D = h
		goto h
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cK
	if cK != 0 {
		z = aB
		A = d
		B = g
		C = e
		D = h
		goto h
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	z = aB
	A = d
	B = g
	C = e
	D = h
	goto h
ae:
	cV = cT + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cV
	aE = 0
	if cV != 0 {
		ai = af
		aj = aE
		ak = ag
		al = aE
		am = ah
		goto e
	}
	cW = ae
	cX = af
	cY = ag
	cZ = aE
	c0 = ah
	c1 = aE
	goto A
}
func Fn3723(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var dI, c, b, dJ, dK, bh, dL, dM, dN, bi, dO, aC, dP, J, bj, bk int32
	var dQ, dR, dS, bl, ad, aD, bm, bn, dT, i, dU, bo, dV, bp, dW, dX int32
	var j, bq, br, dY, dZ, aE, aF, bs, bt, bu, bv, A, K, bw, bx, d0 int32
	var d1, d2, by, ae, bz, bA, bB, bC, bD, bE, B, d3, d4, bF, bG, aG int32
	var L, d5, d6, d7, d8, bH, bI, bJ, d9, aH, ea, N, bK, bL, eb, ec int32
	var ed, bM, k, ee, bN, ef, bO, eg, eh, aI, af, bP, bQ, aJ, bR, bS int32
	var bT, ei, aK, ej, O, bU, bV, ek, el, em, bW, l, en, bX, eo, bY int32
	var ep, eq, n, aL, bZ, b0, er, es, aM, aN, b1, b2, b3, b4, C, P int32
	var b5, b6, et, eu, b7, s, b8, b9, ca, cb, ag, ev, ew, cc, cd, ah int32
	var ex, ce, cf, aO, v, t, ey, cg, ez, aP, ch, aQ, ci, aR, cj, aS int32
	var ck, D, aT, cl, cm, eA, eB, eC, cn, E, co, cp, cq, cr, cs, d int32
	var ct, g, cu, cv, eD, eE, cw, cx, ai, cy, eF, aU, aj, cz, eG, cA int32
	var aV, cB, cC, Q, eH, eI, eJ, eK, cD, cE, cF, eL, eM, eN, ak, cG int32
	var al, cH, aW, cI, aX, cJ, cK, cL, R, S, T, cM, cN, f, cO, cP int32
	var eO, cQ, eP, am, w, eQ, F, eR, U, eS, eT, cR, cS, cT, cU, cV int32
	var cW, V, W, X, an, cX, cY, ao, cZ, c0, ap, c1, c2, eU, h, eV int32
	var eW, eX, Y, aY, c3, c4, eY, c5, eZ, e0, e1, e2, e3, c6, e4, c7 int32
	var e5, Z, c8, c9, da, db, e6, e7, e8, e9, fa, fb, fc, dc, dd, aZ int32
	var de, df, G, dg, fd, fe, ff, dh, a0, di, dj, dk, dl, aa, a1, dm int32
	var fg, dn, a2, do, fh, dp, aq, dq, dr, ar, a3, a4, ds, dt, fi, fj int32
	var fk, fl, fm, du, ab, a5, a6, a7, a8, ac, a9, dv, dw, ba, bb, bc int32
	var bd, be, as, at, au, av, aw, dx, dy, u, H, I, dz, dA, o, p int32
	var q, r, ax, ay, az, aA, dB, dC, x, y, z, dD, dE, dF, dG, e int32
	var bf, fn, dH, aB, bg int32
	var fo, fp int64
	_, _, _, _ = eK, eN, fa, fm
	dI = m.G0
	c = dI - 96
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	dJ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch dJ {
	case 0:
		goto ad
	case 1:
		goto ae
	default:
		bg = 0
	}
v:
	m.G0 = c + 96
	return bg
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn3472(m, l0)
	a = m.M
	bg = aB
	goto v
a:
	bf = 0
	fn = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if fn == bf {
		aB = bf
		goto e
	}
	dH = m.G1
	Fn3586(m)
	a = m.M
	Fn3445(m, dH+52755, e, dH+4445)
	a = m.M
	aB = bf
	goto e
f:
	if y == 0 {
		goto k
	}
	dD = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dD {
		goto k
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dE
	if dE != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
k:
	if x == 0 {
		e = z
		goto a
	}
	dF = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dF {
		e = z
		goto a
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dG
	if dG != 0 {
		e = z
		goto a
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	e = z
	goto a
w:
	dB = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dB {
		x = ax
		y = ay
		z = az
		goto f
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dC
	if dC != 0 {
		x = ax
		y = ay
		z = az
		goto f
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	x = ax
	y = ay
	z = az
	goto f
b:
	if r == 0 {
		x = o
		y = p
		z = q
		goto f
	}
	ax = o
	ay = p
	az = q
	aA = r
	goto w
c:
	dz = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dz {
		goto x
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dA
	if dA != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
x:
	o = 0
	p = 0
	q = H
	r = I
	goto b
y:
	dx = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dx {
		o = at
		p = au
		q = av
		r = aw
		goto b
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dy
	if dy != 0 {
		o = at
		p = au
		q = av
		r = aw
		goto b
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	o = at
	p = au
	q = av
	r = aw
	goto b
z:
	if ba == 0 {
		o = bb
		p = bc
		q = bd
		r = be
		goto b
	}
	as = ba
	at = bb
	au = bc
	av = bd
	aw = be
	goto y
l:
	dv = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dv {
		goto A
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dw
	if dw != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
A:
	ba = a5
	bb = a9
	bc = a6
	bd = a7
	be = a8
	goto z
m:
	ds = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ds {
		goto B
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dt
	if dt != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	fi = Fn3640(m)
	a = m.M
	if fi != 0 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = a4
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = a3
	fj = m.G1
	fk = m.G9
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	fm = m.Env.PyErr_Format(m, fl, fj+52812, c+48)
	a = m.M
af:
	du = 1088
	ab = 0
	if w == ab {
		ba = ar
		bb = ab
		bc = ab
		bd = du
		be = g
		goto z
	}
	a5 = ar
	a6 = ab
	a7 = du
	a8 = g
	ac = w
	a9 = ab
	goto l
ag:
	aa = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if aa != 0 {
		goto ah
	}
	u = a0
	H = 1091
	I = g
	goto c
C:
	o = 0
	p = dk
	q = 1091
	r = dl
	goto b
D:
	cv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eD = m.G13
	if cv == eD {
		goto ai
	}
	eE = m.G14
	if cv != eE {
		goto aj
	}
	cw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cw != 3 {
		Q = cw
		goto E
	}
	cx = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(cx)))
	cy = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cy {
		aU = cx
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = cy + 1
	eF = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aU = eF
ak:
	aj = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cz {
		cA = aU
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = cz + 1
	eG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cA = eG
al:
	aV = *(*int32)(unsafe.Add(a, uint32(cA)+8))
	cB = *(*int32)(unsafe.Add(a, uint32(aV)))
	if cB <= 1073741823 {
		aX = aV
		cJ = ai
		cK = cB
		cL = aj
		goto F
	}
	R = aV
	S = ai
	T = aj
G:
	cM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cM {
		V = R
		W = S
		X = T
		goto g
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cN
	if cN == 0 {
		cT = d
		cU = R
		cV = S
		cW = T
		goto H
	}
	V = R
	W = S
	X = T
g:
	an = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = W
	if an == 0 {
		goto n
	}
	cX = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cX {
		goto n
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cY
	if cY != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
n:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = X
	if ao == 0 {
		goto o
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cZ {
		goto o
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = c0
	if c0 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
o:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = V
	if ap == 0 {
		goto p
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < c1 {
		goto p
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = c2
	if c2 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
p:
	eU = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(b)+32))
	eV = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[33])))
	if h == eV {
		goto am
	}
	eW = m.G5
	if h == eW {
		goto d
	}
	eX = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if eX != 1 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aY = Y & 32
	c3 = int32(uint32(Y)>>2) & 7
	if c3 == 1 {
		goto an
	}
	if c3 != 2 {
		goto ao
	}
	if aY == 0 {
		goto ap
	}
	if Y&64 != 0 {
		goto aq
	}
	c4 = 28
ar:
	eY = int32(*(*uint16)(unsafe.Add(a, uint32(h+c4))))
	Z = eY
h:
	if Z != 46 {
		goto d
	}
am:
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+4))
	da = *(*int32)(unsafe.Add(a, uint32(c9)+56))
	if da == 0 {
		goto as
	}
	db = *(*int32)(unsafe.Add(a, uint32(da)+4))
	if db != 0 {
		goto at
	}
as:
	e6 = *(*int32)(unsafe.Add(a, uint32(c9)+12))
	*(*int32)(unsafe.Add(a, uint32(c))) = e6
	e7 = m.G1
	e8 = m.G15
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	fa = m.Env.PyErr_Format(m, e9, e7+65605, c)
	a = m.M
au:
	dd = 0
	o = dd
	p = dd
	q = 1090
	r = g
	goto b
i:
	co = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < co {
		goto I
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cp
	if cp != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
I:
	cq = m.G5
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < cr {
		aB = cq
		goto e
	}
	cs = m.G5
	*(*int32)(unsafe.Add(a, uint32(cs))) = cr + 1
	aB = cs
	goto e
J:
	cl = m.T0[aT].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	if cl != 0 {
		d = cl
		ct = ck
		g = D
		cu = aT
		goto D
	}
	cm = m.Env.PyErr_Occurred(m)
	a = m.M
	if cm == 0 {
		E = D
		goto i
	}
	eA = m.G25
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = Fn3483(m, cm, eB)
	a = m.M
	if eC != 0 {
		goto av
	}
	cn = 0
	o = cn
	p = cn
	q = 1088
	r = D
	goto b
q:
	ey = m.G14
	cg = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if aO != ey {
		goto aw
	}
	if cg <= v {
		E = t
		goto i
	}
	ez = *(*int32)(unsafe.Add(a, uint32(t)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(ez+v<<2)))
	ch = *(*int32)(unsafe.Add(a, uint32(aP)))
	if ch < 1073741824 {
		aR = aP
		cj = ch
		goto K
	}
	aS = aP
L:
	d = aS
	ct = v + 1
	g = t
	cu = 0
	goto D
r:
	dU = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[30])))
	dV = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(dV)+72))
	if bp == 0 {
		goto ax
	}
	dW = m.T0[bp].(func(*base.Module, int32, int32) int32)(m, i, bo)
	a = m.M
	j = dW
ay:
	if j != 0 {
		goto az
	}
	u = i
	H = 1083
	I = 0
	goto c
ae:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aD
	if l2 == aD {
		dk = aD
		dl = ad
		goto C
	}
	bm = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bn = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bn != 0 {
		ck = bm
		D = ad
		aT = bn
		goto J
	}
	dT = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	aO = dT
	v = bm
	t = ad
	goto q
ad:
	dK = m.G5
	if l2 == dK {
		goto aA
	}
	bh = 1081
	if l2 == 0 {
		e = bh
		goto a
	}
	dL = m.G1
	dM = m.G15
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	m.Env.PyErr_SetString(m, dN, dL+36494)
	a = m.M
	e = bh
	goto a
aA:
	bi = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[26])))
	aC = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[29])))
	dP = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, dO, aC, dP)
	a = m.M
	if J == 0 {
		goto aB
	}
	bj = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bj {
		i = J
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bj + 1
	i = J
	goto r
aB:
	bk = m.Env.PyErr_Occurred(m)
	a = m.M
	if bk == 0 {
		goto M
	}
	dQ = m.G22
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = m.Env.PyErr_GivenExceptionMatches(m, bk, dR)
	a = m.M
	if dS != 0 {
		goto aC
	}
	e = 1083
	goto a
M:
	bl = Fn3464(m, aC)
	a = m.M
	if bl != 0 {
		i = bl
		goto r
	}
	e = 1083
	goto a
aC:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto M
ax:
	dX = m.Env.PyObject_GetAttr(m, i, bo)
	a = m.M
	j = dX
	goto ay
az:
	bq = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bq {
		goto N
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = br
	if br != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
N:
	dY = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dZ = m.G12
	if dY == dZ {
		goto aD
	}
	A = 0
	K = j
	bw = -2147483644
	bx = c + 64 | 4
aE:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = A
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = d0
	d1 = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = d2
	fo = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+76)) = base.I64_rotl(fo, int64(32))
	by = 0
	ae = Fn3456(m, K, bx, bw, by)
	a = m.M
	if A == by {
		goto s
	}
	bz = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bz {
		goto s
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bA
	if bA != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
s:
	bB = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bB {
		goto O
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bC
	if bC != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
O:
	if ae != 0 {
		goto aF
	}
	e = 1083
	goto a
aD:
	aE = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bs {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bs + 1
aG:
	bt = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bt {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bt + 1
aH:
	bu = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bu {
		goto P
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bv
	if bv != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
P:
	A = aF
	K = aE
	bw = 5
	bx = c + 64
	goto aE
aF:
	bD = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bD {
		goto Q
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = bE
	if bE != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
Q:
	B = *(*int32)(unsafe.Add(a, uint32(b)+36))
	d3 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	d4 = m.G27
	if d3 != d4 {
		goto aI
	}
	bF = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bF {
		aG = B
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bF + 1
	aG = B
R:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aG
	L = *(*int32)(unsafe.Add(a, uint32(b)+16))
	d5 = m.G18
	if L == d5 {
		goto S
	}
	d6 = m.G17
	if L == d6 {
		goto S
	}
	d7 = m.G5
	if L != d7 {
		goto aJ
	}
S:
	d8 = m.G18
	bI = base.B2i32(L == d8)
aK:
	if bI != 0 {
		goto j
	}
	bJ = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[26])))
	aH = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[27])))
	ea = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, d9, aH, ea)
	a = m.M
	if N == 0 {
		goto aL
	}
	bK = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bK {
		k = N
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bK + 1
	k = N
T:
	ee = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[34])))
	ef = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(ef)+72))
	if bO == 0 {
		goto aM
	}
	eg = m.T0[bO].(func(*base.Module, int32, int32) int32)(m, k, bN)
	a = m.M
	aI = eg
aN:
	if aI != 0 {
		goto aO
	}
	af = 0
	a5 = af
	a6 = af
	a7 = 1086
	a8 = af
	ac = k
	a9 = af
	goto l
aI:
	bG = m.Env.PyObject_Str(m, B)
	a = m.M
	if bG != 0 {
		aG = bG
		goto R
	}
	e = 1084
	goto a
aJ:
	bH = m.Env.PyObject_IsTrue(m, L)
	a = m.M
	if 0 <= bH {
		bI = bH
		goto aK
	}
	e = 1085
	goto a
j:
	bT = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[26])))
	aK = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[27])))
	ej = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, ei, aK, ej)
	a = m.M
	if O == 0 {
		goto aP
	}
	bU = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bU {
		l = O
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bU + 1
	l = O
U:
	en = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[32])))
	eo = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(eo)+72))
	if bY == 0 {
		goto aQ
	}
	ep = m.T0[bY].(func(*base.Module, int32, int32) int32)(m, l, bX)
	a = m.M
	n = ep
aR:
	if n != 0 {
		goto aS
	}
	aL = 0
	as = l
	at = aL
	au = aL
	av = 1087
	aw = aL
	goto y
aL:
	bL = m.Env.PyErr_Occurred(m)
	a = m.M
	if bL == 0 {
		goto V
	}
	eb = m.G22
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = m.Env.PyErr_GivenExceptionMatches(m, bL, ec)
	a = m.M
	if ed != 0 {
		goto aT
	}
	e = 1086
	goto a
V:
	bM = Fn3464(m, aH)
	a = m.M
	if bM != 0 {
		k = bM
		goto T
	}
	e = 1086
	goto a
aT:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto V
aM:
	eh = m.Env.PyObject_GetAttr(m, k, bN)
	a = m.M
	aI = eh
	goto aN
aO:
	bP = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bP {
		goto W
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bQ
	if bQ != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
W:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aI
	bR = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bR {
		goto j
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bS
	if bS != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	goto j
aP:
	bV = m.Env.PyErr_Occurred(m)
	a = m.M
	if bV == 0 {
		goto X
	}
	ek = m.G22
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = m.Env.PyErr_GivenExceptionMatches(m, bV, el)
	a = m.M
	if em != 0 {
		goto aU
	}
	e = 1087
	goto a
X:
	bW = Fn3464(m, aK)
	a = m.M
	if bW != 0 {
		l = bW
		goto U
	}
	e = 1087
	goto a
aU:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto X
aQ:
	eq = m.Env.PyObject_GetAttr(m, l, bX)
	a = m.M
	n = eq
	goto aR
aS:
	bZ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bZ {
		goto Y
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b0
	if b0 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Y:
	er = *(*int32)(unsafe.Add(a, uint32(n)+4))
	es = m.G12
	if er == es {
		goto aV
	}
	C = 0
	P = n
	b5 = -2147483644
	b6 = c + 64 | 4
aW:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = C
	et = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = et
	eu = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = eu
	fp = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+76)) = base.I64_rotl(fp, int64(32))
	b7 = 0
	s = Fn3456(m, P, b6, b5, b7)
	a = m.M
	if C == b7 {
		goto t
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < b8 {
		goto t
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = b9
	if b9 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
t:
	ca = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ca {
		goto Z
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cb
	if cb != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
Z:
	if s != 0 {
		goto aX
	}
	e = 1087
	goto a
aV:
	aM = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(n)+12))
	b1 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < b1 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = b1 + 1
aY:
	b2 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < b2 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = b2 + 1
aZ:
	b3 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b3 {
		goto aa
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b4
	if b4 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aa:
	C = aN
	P = aM
	b5 = 5
	b6 = c + 64
	goto aW
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s
	ag = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ev = m.G14
	if ag == ev {
		goto a0
	}
	ew = m.G13
	if ag != ew {
		goto a1
	}
a0:
	cc = 0
	cd = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cd {
		aO = ag
		v = cc
		t = s
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = cd + 1
	aO = ag
	v = cc
	t = s
	goto q
a1:
	ah = m.Env.PyObject_GetIter(m, s)
	a = m.M
	if ah == 0 {
		e = 1088
		goto a
	}
	ex = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(ex)+112))
	if ce != 0 {
		ck = -1
		D = ah
		aT = ce
		goto J
	}
	cf = 0
	ax = cf
	ay = cf
	az = 1088
	aA = ah
	goto w
K:
	*(*int32)(unsafe.Add(a, uint32(aR))) = cj + 1
	aS = aR
	goto L
aw:
	if cg <= v {
		E = t
		goto i
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(t+v<<2+16)))
	ci = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < ci {
		aS = aQ
		goto L
	}
	aR = aQ
	cj = ci
	goto K
av:
	m.Env.PyErr_Clear(m)
	a = m.M
	E = D
	goto i
H:
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
	V = cU
	W = cV
	X = cW
	goto g
aj:
	f = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if f != 0 {
		goto a2
	}
	u = d
	H = 1088
	I = g
	goto c
F:
	*(*int32)(unsafe.Add(a, uint32(aX))) = cK + 1
	R = aX
	S = cJ
	T = cL
	goto G
a3:
	ak = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cG = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cG {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = cG + 1
a4:
	al = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cH = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cH {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = cH + 1
a5:
	aW = *(*int32)(unsafe.Add(a, uint32(d)+24))
	cI = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741824 <= cI {
		R = aW
		S = ak
		T = al
		goto G
	}
	aX = aW
	cJ = ak
	cK = cI
	cL = al
	goto F
E:
	if Q < 4 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 3
	eH = m.G1
	eI = m.G9
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	eK = m.Env.PyErr_Format(m, eJ, eH+124482, c+16)
	a = m.M
	u = d
	H = 1088
	I = g
	goto c
ai:
	cC = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cC == 3 {
		goto a3
	}
	Q = cC
	goto E
a6:
	cD = 1088
	if Q < 0 {
		u = d
		H = cD
		I = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = Q
	cE = m.G1
	if Q == 1 {
		goto a7
	}
	cF = 27538
a8:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = cE + cF
	eL = m.G9
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	eN = m.Env.PyErr_Format(m, eM, cE+52812, c+32)
	a = m.M
	u = d
	H = cD
	I = g
	goto c
a7:
	cF = 124857
	goto a8
a2:
	cO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cO {
		goto ab
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cP
	if cP != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ab:
	eO = m.G1
	cQ = 0
	eP = *(*int32)(unsafe.Add(a, uint32(f)+4))
	am = *(*int32)(unsafe.Add(a, uint32(eP)+112))
	w = m.T0[am].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if w == 0 {
		ar = cQ
		a3 = eO + 27538
		a4 = 0
		goto m
	}
	eQ = m.G1
	F = m.T0[am].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if F == 0 {
		ar = cQ
		a3 = eQ + 124857
		a4 = 1
		goto m
	}
	eR = m.G1
	U = m.T0[am].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if U == 0 {
		ar = F
		a3 = eR + 27538
		a4 = 2
		goto m
	}
	eS = m.T0[am].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	eT = Fn3639(m, eS, 3)
	a = m.M
	if !(0 <= eT) {
		a5 = F
		a6 = U
		a7 = 1088
		a8 = g
		ac = w
		a9 = f
		goto l
	}
	cR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cR {
		V = U
		W = w
		X = F
		goto g
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cS
	if cS != 0 {
		V = U
		W = w
		X = F
		goto g
	}
	cT = f
	cU = U
	cV = w
	cW = F
	goto H
d:
	G = *(*int32)(unsafe.Add(a, uint32(b)+36))
	dg = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dg {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = dg + 1
a9:
	fd = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = fd
	fe = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = G
	dh = 0
	a0 = m.Env.PyObject_VectorcallMethod(m, ff, c+64, int32(-2147483646), dh)
	a = m.M
	di = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < di {
		goto ac
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dj
	if dj != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ac:
	if a0 != 0 {
		goto ag
	}
	dk = dh
	dl = g
	goto C
ao:
	if aY == 0 {
		goto ba
	}
	if Y&64 != 0 {
		goto bb
	}
	c6 = 28
bc:
	c7 = h + c6
bd:
	e5 = *(*int32)(unsafe.Add(a, uint32(c7)))
	Z = e5
	goto h
ap:
	e2 = *(*int32)(unsafe.Add(a, uint32(h)+28))
	e3 = int32(*(*uint16)(unsafe.Add(a, uint32(e2))))
	Z = e3
	goto h
an:
	if aY == 0 {
		goto be
	}
	if Y&64 != 0 {
		goto bf
	}
	c5 = 28
bg:
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(h+c5))))
	Z = eZ
	goto h
aq:
	c4 = 20
	goto ar
be:
	e0 = *(*int32)(unsafe.Add(a, uint32(h)+28))
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(e0))))
	Z = e1
	goto h
bf:
	c5 = 20
	goto bg
ba:
	e4 = *(*int32)(unsafe.Add(a, uint32(h)+28))
	c7 = e4
	goto bd
bb:
	c6 = 20
	goto bc
bh:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dc
	de = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < de {
		goto d
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = df
	if df != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
	goto d
at:
	fb = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[24])))
	dc = m.T0[db].(func(*base.Module, int32, int32) int32)(m, c8, fc)
	a = m.M
	if dc != 0 {
		goto bh
	}
	goto au
ah:
	*(*int32)(unsafe.Add(a, uint32(aa)+16)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dm = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < dm {
		dn = a1
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = dm + 1
	fg = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dn = fg
bi:
	*(*int32)(unsafe.Add(a, uint32(aa)+20)) = dn
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	do = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < do {
		dp = a2
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = do + 1
	fh = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dp = fh
bj:
	*(*int32)(unsafe.Add(a, uint32(aa)+24)) = dp
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cu
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ct
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aq == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	dq = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dq {
		goto u
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dr
	if dr != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	bg = aa
	goto v
}
func Fn5905(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cW, b, Z, cX, aa, ab, aB, ac, aC, ad, aD, ae, aE, cY, cZ, aF int32
	var c0, aG, c1, aH, L, aI, c2, aJ, c3, aK, N, c4, af, c5, ag, O int32
	var aL, aM, P, aN, ah, ai, aj, aO, ak, aP, c6, aQ, c7, aR, al, c8 int32
	var aS, c9, aT, z, da, aU, aV, db, dc, dd, e, t, aW, de, d, df int32
	var am, dg, A, aX, aY, dh, di, dj, aZ, g, dk, dl, an, ao, a0, a1 int32
	var a2, a3, a4, B, u, a5, n, a6, a7, a8, a9, dm, ba, dn, bb, do int32
	var dp, bc, bd, be, dq, dr, ds, dt, bf, bg, bh, bi, du, ap, dv, C int32
	var bj, bk, dw, dx, dy, bl, h, dz, dA, aq, ar, bm, bn, bo, bp, v int32
	var D, bq, br, bs, i, bt, bu, bv, bw, E, f, dB, bx, dC, by, dD int32
	var dE, bz, bA, bB, dF, bC, dG, bD, dH, dI, bE, bF, dJ, as, dK, F int32
	var bG, bH, dL, dM, dN, bI, j, dO, dP, at, au, bJ, bK, bL, bM, bN int32
	var w, bO, G, bP, o, bQ, bR, bS, bT, dQ, bU, dR, bV, dS, dT, bW int32
	var bX, bY, bZ, dU, av, dV, H, b0, b1, dW, dX, dY, b2, k, dZ, d0 int32
	var aw, ax, b3, b4, b5, b6, b7, x, b8, I, b9, p, ca, cb, cc, cd int32
	var d1, ce, d2, cf, d3, d4, cg, ch, ci, cj, d5, d6, l, d7, d8, ay int32
	var az, ck, cl, cm, cn, co, aA, J, cp, q, cq, cr, d9, cs, ea, ct int32
	var eb, ec, cu, cv, cw, cx, cy, cz, r, s, cA, cB, c, cC, y, Q int32
	var cD, cE, R, cF, cG, S, cH, cI, T, cJ, cK, cL, U, ed, ee, ef int32
	var V, cM, cN, W, cO, cP, X, cQ, cR, Y, cS, cT, cU, K int32
	var cV, eg, eh int64
	_, _, _ = da, dd, ef
	cW = m.G0
	b = cW - 112
	m.G0 = b
	cV = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cV
	Z = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cX
	eg = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eh
	if l3 == 0 {
		goto r
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aa < 0 {
		goto g
	}
	if aa == 0 {
		goto r
	}
	switch l2 {
	case 0:
		goto s
	case 1:
		goto t
	case 2:
		goto u
	case 3:
		goto v
	case 4:
		goto Y
	default:
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 93776
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 27538
	da = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto aa
	}
	aU = z + 6718
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aU
	if l2 < 2 {
		goto ac
	}
	aV = 4
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aV
	db = m.G15
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = m.Env.PyErr_Format(m, dc, z+124398, b)
	a = m.M
d:
	W = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if W == 0 {
		goto h
	}
	cO = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cO {
		goto h
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cP
	if cP != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
h:
	X = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if X == 0 {
		goto i
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cQ {
		goto i
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cR
	if cR != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
i:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if Y == 0 {
		goto j
	}
	cS = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cS {
		goto j
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cT
	if cT != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
j:
	cU = m.G1
	Fn5680(m, cU+93607, 408, cU+3791)
	a = m.M
	K = 0
e:
	m.G0 = b + 112
	return K
g:
	V = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if V == 0 {
		goto d
	}
	cM = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cM {
		goto d
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cN
	if cN != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	goto d
w:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = cL
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = U + 93776
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = U + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = U + 27538
	ed = m.G15
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	ef = m.Env.PyErr_Format(m, ee, U+124398, b+32)
	a = m.M
	goto g
b:
	aW = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(b)+100))
	d = *(*int32)(unsafe.Add(a, uint32(b)+96))
	df = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[39])))
	am = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[40])))
	dg = *(*int32)(unsafe.Add(a, uint32(am)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, df, am, dg)
	a = m.M
	if A == 0 {
		goto ae
	}
	aX = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aX {
		g = A
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aX + 1
	g = A
x:
	dk = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dl = m.G12
	if dk == dl {
		goto af
	}
	a4 = b + 68
	B = g
	u = 0
	a5 = -2147483647
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = de
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
	n = Fn5667(m, B, a4, a5)
	a = m.M
	if u == 0 {
		goto k
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a6 {
		goto k
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a7
	if a7 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
k:
	a8 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a8 {
		goto y
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a9
	if a9 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
y:
	if n != 0 {
		goto ah
	}
	c = 415
a:
	cC = m.G1
	Fn5680(m, cC+93607, c, cC+3791)
	a = m.M
	y = 0
z:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if Q == 0 {
		goto l
	}
	cD = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cD {
		goto l
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cE
	if cE != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
l:
	R = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if R == 0 {
		goto m
	}
	cF = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cF {
		goto m
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cG
	if cG != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
m:
	S = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if S == 0 {
		goto n
	}
	cH = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cH {
		goto n
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cI
	if cI != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
n:
	T = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if T == 0 {
		K = y
		goto e
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cJ {
		K = y
		goto e
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cK
	if cK != 0 {
		K = y
		goto e
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	K = y
	goto e
r:
	ag = 0
	switch l2 + -2 {
	case 0:
		ah = ag
		ai = ag
		goto A
	case 1:
		aM = ag
		goto B
	case 2:
		goto ai
	default:
		goto Z
	}
s:
	cY = m.G1
	cZ = Fn5882(m, l3, l1+l2<<2, b+64, b+96, l2, aa, cY+93776)
	a = m.M
	if cZ < 0 {
		goto g
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aF != 0 {
		L = aF
		goto aj
	}
	c0 = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < aG {
		goto ak
	}
	c1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c1))) = aG + 1
ak:
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aH
	L = aH
aj:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aI != 0 {
		N = aI
		goto al
	}
	c2 = m.G5
	aJ = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < aJ {
		goto am
	}
	c3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c3))) = aJ + 1
am:
	aK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aK
	N = aK
al:
	if 1 < uint32(l2) {
		e = L
		t = N
		goto b
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if c4 == 0 {
		cL = l2
		goto w
	}
	af = l2 + 1
	if af == 2 {
		e = L
		t = N
		goto b
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(b+96+af<<2)))
	if c5 == 0 {
		cL = af
		goto w
	}
	e = L
	t = N
	goto b
t:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	aE = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aE {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aE + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ae
	goto s
u:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aD {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aD + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ad
	goto t
v:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aC {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aC + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ac
	goto u
Y:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aB {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aB + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ab
	goto v
A:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aO {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aO + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	aP = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aP {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aP + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ak
	if ah != 0 {
		al = ah
		goto at
	}
	c6 = m.G5
	aQ = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < aQ {
		goto au
	}
	c7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c7))) = aQ + 1
au:
	aR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aR
	al = aR
at:
	if ai != 0 {
		e = al
		t = ai
		goto b
	}
	c8 = m.G5
	aS = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < aS {
		goto av
	}
	c9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c9))) = aS + 1
av:
	aT = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aT
	e = al
	t = aT
	goto b
B:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aN {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aN + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = P
	ah = P
	ai = aM
	goto A
ai:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aL {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aL + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = O
	aM = O
	goto B
aa:
	aU = z + 7192
	goto ab
ac:
	aV = 2
	goto ad
ae:
	aY = m.Env.PyErr_Occurred(m)
	a = m.M
	if aY == 0 {
		goto C
	}
	dh = m.G22
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = m.Env.PyErr_GivenExceptionMatches(m, aY, di)
	a = m.M
	if dj != 0 {
		goto ay
	}
	c = 415
	goto a
C:
	aZ = Fn5683(m, am)
	a = m.M
	if aZ != 0 {
		g = aZ
		goto x
	}
	c = 415
	goto a
ay:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto C
af:
	an = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < a0 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = a0 + 1
az:
	a1 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < a1 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = a1 + 1
aA:
	a2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a2 {
		goto D
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a3
	if a3 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
D:
	a4 = b + 64
	B = an
	u = ao
	a5 = 2
	goto ag
ah:
	dm = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[41])))
	dn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(dn)+76))
	if bb == 0 {
		goto aB
	}
	do = m.T0[bb].(func(*base.Module, int32, int32, int32) int32)(m, d, ba, n)
	a = m.M
	bc = do
aC:
	if 0 <= bc {
		goto aD
	}
	r = n
	s = 415
f:
	cA = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cA {
		c = s
		goto a
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cB
	if cB != 0 {
		c = s
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	c = s
	goto a
aB:
	dp = m.Env.PyObject_SetAttr(m, d, ba, n)
	a = m.M
	bc = dp
	goto aC
aD:
	bd = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bd {
		goto E
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = be
	if be != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
E:
	dq = m.G18
	if e == dq {
		goto F
	}
	dr = m.G17
	if e == dr {
		goto F
	}
	ds = m.G5
	if e != ds {
		goto aE
	}
F:
	dt = m.G18
	bg = base.B2i32(e == dt)
aF:
	if bg == 0 {
		goto aG
	}
	bh = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bh {
		f = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bh + 1
	f = e
c:
	dB = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[43])))
	dC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	by = *(*int32)(unsafe.Add(a, uint32(dC)+76))
	if by == 0 {
		goto aH
	}
	dD = m.T0[by].(func(*base.Module, int32, int32, int32) int32)(m, d, bx, f)
	a = m.M
	bz = dD
aI:
	if 0 <= bz {
		goto aJ
	}
	r = f
	s = 416
	goto f
aE:
	bf = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= bf {
		bg = bf
		goto aF
	}
	c = 416
	goto a
aG:
	bi = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[39])))
	ap = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[42])))
	dv = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, du, ap, dv)
	a = m.M
	if C == 0 {
		goto aK
	}
	bj = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bj {
		h = C
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bj + 1
	h = C
G:
	dz = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dA = m.G12
	if dz == dA {
		goto aL
	}
	v = 0
	D = h
	bq = -2147483648
	br = b + 68
aM:
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
	i = Fn5667(m, D, br, bq)
	a = m.M
	if v == bs {
		goto o
	}
	bt = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bt {
		goto o
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bu
	if bu != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
o:
	bv = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bv {
		goto H
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bw
	if bw != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
H:
	if i != 0 {
		goto aN
	}
	c = 416
	goto a
aK:
	bk = m.Env.PyErr_Occurred(m)
	a = m.M
	if bk == 0 {
		goto I
	}
	dw = m.G22
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = m.Env.PyErr_GivenExceptionMatches(m, bk, dx)
	a = m.M
	if dy != 0 {
		goto aO
	}
	c = 416
	goto a
I:
	bl = Fn5683(m, ap)
	a = m.M
	if bl != 0 {
		h = bl
		goto G
	}
	c = 416
	goto a
aO:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto I
aL:
	aq = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bm {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bm + 1
aP:
	bn = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bn {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bn + 1
aQ:
	bo = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bo {
		goto J
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bp
	if bp != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
J:
	v = ar
	D = aq
	bq = 1
	br = b + 64
	goto aM
aN:
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < E {
		f = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = E + 1
	if E == 1073741823 {
		f = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = E
	if E != 0 {
		f = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	f = i
	goto c
aH:
	dE = m.Env.PyObject_SetAttr(m, d, bx, f)
	a = m.M
	bz = dE
	goto aI
aJ:
	bA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bA {
		goto K
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bB
	if bB != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
K:
	dF = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[44])))
	dG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(dG)+76))
	if bD == 0 {
		goto aR
	}
	dH = m.T0[bD].(func(*base.Module, int32, int32, int32) int32)(m, d, bC, t)
	a = m.M
	bE = dH
aS:
	if 0 <= bE {
		goto aT
	}
	c = 417
	goto a
aR:
	dI = m.Env.PyObject_SetAttr(m, d, bC, t)
	a = m.M
	bE = dI
	goto aS
aT:
	bF = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[39])))
	as = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[45])))
	dK = *(*int32)(unsafe.Add(a, uint32(as)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, dJ, as, dK)
	a = m.M
	if F == 0 {
		goto aU
	}
	bG = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bG {
		j = F
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bG + 1
	j = F
L:
	dO = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dP = m.G12
	if dO == dP {
		goto aV
	}
	bN = b + 68
	w = 0
	bO = -2147483648
	G = j
aW:
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bP
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w
	o = Fn5667(m, G, bN, bO)
	a = m.M
	if w == bP {
		goto p
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bQ {
		goto p
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bR
	if bR != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
p:
	bS = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bS {
		goto M
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bT
	if bT != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
M:
	if o != 0 {
		goto aX
	}
	c = 418
	goto a
aU:
	bH = m.Env.PyErr_Occurred(m)
	a = m.M
	if bH == 0 {
		goto N
	}
	dL = m.G22
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = m.Env.PyErr_GivenExceptionMatches(m, bH, dM)
	a = m.M
	if dN != 0 {
		goto aY
	}
	c = 418
	goto a
N:
	bI = Fn5683(m, as)
	a = m.M
	if bI != 0 {
		j = bI
		goto L
	}
	c = 418
	goto a
aY:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto N
aV:
	at = *(*int32)(unsafe.Add(a, uint32(j)+8))
	au = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bJ = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bJ {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bJ + 1
aZ:
	bK = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bK {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bK + 1
a0:
	bL = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bL {
		goto O
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bM
	if bM != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
O:
	bN = b + 64
	w = au
	bO = 1
	G = at
	goto aW
aX:
	dQ = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[46])))
	dR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(dR)+76))
	if bV == 0 {
		goto a1
	}
	dS = m.T0[bV].(func(*base.Module, int32, int32, int32) int32)(m, d, bU, o)
	a = m.M
	bW = dS
a2:
	if 0 <= bW {
		goto a3
	}
	r = o
	s = 418
	goto f
a1:
	dT = m.Env.PyObject_SetAttr(m, d, bU, o)
	a = m.M
	bW = dT
	goto a2
a3:
	bX = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bX {
		goto P
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bY
	if bY != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
P:
	bZ = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[39])))
	av = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[47])))
	dV = *(*int32)(unsafe.Add(a, uint32(av)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, dU, av, dV)
	a = m.M
	if H == 0 {
		goto a4
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < b0 {
		k = H
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = b0 + 1
	k = H
Q:
	dZ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	d0 = m.G12
	if dZ == d0 {
		goto a5
	}
	b7 = b + 68
	x = 0
	b8 = -2147483648
	I = k
a6:
	b9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b9
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = x
	p = Fn5667(m, I, b7, b8)
	a = m.M
	if x == b9 {
		goto q
	}
	ca = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ca {
		goto q
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cb
	if cb != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
q:
	cc = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cc {
		goto R
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cd
	if cd != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
R:
	if p != 0 {
		goto a7
	}
	c = 419
	goto a
a4:
	b1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b1 == 0 {
		goto S
	}
	dW = m.G22
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	dY = m.Env.PyErr_GivenExceptionMatches(m, b1, dX)
	a = m.M
	if dY != 0 {
		goto a8
	}
	c = 419
	goto a
S:
	b2 = Fn5683(m, av)
	a = m.M
	if b2 != 0 {
		k = b2
		goto Q
	}
	c = 419
	goto a
a8:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto S
a5:
	aw = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(k)+12))
	b3 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < b3 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = b3 + 1
a9:
	b4 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < b4 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = b4 + 1
ba:
	b5 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b5 {
		goto T
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b6
	if b6 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
T:
	b7 = b + 64
	x = ax
	b8 = 1
	I = aw
	goto a6
a7:
	d1 = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[48])))
	d2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(d2)+76))
	if cf == 0 {
		goto bb
	}
	d3 = m.T0[cf].(func(*base.Module, int32, int32, int32) int32)(m, d, ce, p)
	a = m.M
	cg = d3
bc:
	if 0 <= cg {
		goto bd
	}
	r = p
	s = 419
	goto f
bb:
	d4 = m.Env.PyObject_SetAttr(m, d, ce, p)
	a = m.M
	cg = d4
	goto bc
bd:
	ch = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ch {
		goto U
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ci
	if ci != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
U:
	cj = 420
	d5 = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[49])))
	l = Fn5661(m, d6)
	a = m.M
	if l == 0 {
		c = cj
		goto a
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	d8 = m.G12
	if d7 == d8 {
		goto be
	}
	co = b + 68
	aA = 0
	J = l
	cp = -2147483648
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aA
	q = Fn5667(m, J, co, cp)
	a = m.M
	Fn5630(m, aA)
	a = m.M
	cq = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cq {
		goto V
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cr
	if cr != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
V:
	if q == 0 {
		c = cj
		goto a
	}
	d9 = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[50])))
	ea = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(ea)+76))
	if ct == 0 {
		goto bg
	}
	eb = m.T0[ct].(func(*base.Module, int32, int32, int32) int32)(m, d, cs, q)
	a = m.M
	cu = eb
bh:
	if 0 <= cu {
		goto bi
	}
	r = q
	s = 420
	goto f
be:
	ay = *(*int32)(unsafe.Add(a, uint32(l)+8))
	az = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ck = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < ck {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = ck + 1
bj:
	cl = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < cl {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = cl + 1
bk:
	cm = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cm {
		goto W
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cn
	if cn != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
W:
	co = b + 64
	aA = az
	J = ay
	cp = 1
	goto bf
bg:
	ec = m.Env.PyObject_SetAttr(m, d, cs, q)
	a = m.M
	cu = ec
	goto bh
bi:
	cv = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cv {
		goto X
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cw
	if cw != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
X:
	cx = m.G5
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < cy {
		y = cx
		goto z
	}
	cz = m.G5
	*(*int32)(unsafe.Add(a, uint32(cz))) = cy + 1
	y = cz
	goto z
}
func Fn6118(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dy, b, aZ, dz, ai, a0, aw, a1, ax, a2, dA, dB, ay, a3, az, a4 int32
	var aj, dC, dD, dE, dF, dG, a5, aA, aB, a6, dH, a7, a8, aC, L, N int32
	var dI, dJ, dK, dL, a9, W, X, ba, bb, dM, dN, bc, bd, ak, aD, dO int32
	var be, aE, e, aF, bf, aG, o, d, p, f, h, dP, dQ, bg, dR, aH int32
	var bh, aI, bi, bj, aJ, aK, bk, bl, dS, dT, dU, aL, bm, bn, bo, c int32
	var al, bp, bq, br, dV, aM, dW, Y, bs, bt, dX, dY, dZ, bu, j, d0 int32
	var bv, d1, bw, d2, d3, q, am, aN, d4, bx, d5, by, d6, d7, r, d8 int32
	var bz, d9, bA, ea, eb, z, bB, bC, ec, ed, aO, aP, bD, bE, bF, bG int32
	var bH, A, O, bI, bJ, ee, B, bK, g, bL, bM, bN, bO, bP, bQ, bR int32
	var bS, bT, bU, an, bV, bW, bX, bY, bZ, b0, ef, eg, eh, ei, b1, b2 int32
	var b3, b4, b5, aQ, b6, b7, aR, b8, b9, ca, cb, ej, i, cc, cd, ce int32
	var ek, aS, el, Z, cf, cg, em, en, eo, ch, k, ep, ci, eq, cj, er int32
	var es, s, aa, aT, aU, et, ck, eu, cl, ev, ew, ao, cm, cn, n, co int32
	var cp, cq, cr, cs, ct, ex, ey, ez, eA, l, cu, cv, cw, cx, eB, cy int32
	var eC, cz, eD, eE, P, cA, eF, eG, aV, aW, cB, cC, cD, cE, ab, Q int32
	var cF, cG, ap, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, aX, cS int32
	var cT, cU, cV, cW, cX, aY, C, D, E, F, G, H, I, J, K, cY int32
	var t, R, u, v, w, x, y, S, T, U, V, cZ, c0, c1, c2, c3 int32
	var c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, df, dg, ac, aq, ad int32
	var ae, af, dh, di, dj, dk, dl, dm, dn, do, ar, dp, dq, as, dr, ds int32
	var ag, at, eH, eI, eJ, au, dt, du, av, dv, dw, dx, ah int32
	var eK int64
	_, _ = dE, eJ
	dy = m.G0
	b = dy - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aZ = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dz
	eK = *(*int64)(unsafe.Add(a, uint32(aZ)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eK
	if l3 == 0 {
		goto y
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ai < 0 {
		goto d
	}
	if ai == 0 {
		goto y
	}
	a0 = l1 + l2<<2
	switch l2 {
	case 0:
		goto ad
	case 1:
		goto z
	case 2:
		goto ae
	default:
	}
af:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aj + 16988
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aj + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aj + 27538
	dC = m.G15
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = m.Env.PyErr_Format(m, dD, aj+124398, b)
	a = m.M
e:
	av = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if av == 0 {
		goto i
	}
	dv = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dv {
		goto i
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dw
	if dw != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
i:
	dx = m.G1
	Fn5680(m, dx+16952, 2671, dx+3791)
	a = m.M
	ah = 0
f:
	m.G0 = b + 80
	return ah
d:
	au = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if au == 0 {
		goto e
	}
	dt = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dt {
		goto e
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = du
	if du != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	at = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = at + 16988
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = at + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = at + 27538
	eH = m.G15
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = m.Env.PyErr_Format(m, eI, at+124398, b+32)
	a = m.M
	goto d
ag:
	ag = L + 2
	goto b
ah:
	ag = L + 3
	goto b
g:
	W = *(*int32)(unsafe.Add(a, uint32(b)+60))
	X = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ba = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ba {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ba + 1
ai:
	bb = *(*int32)(unsafe.Add(a, uint32(W)+4))
	dM = m.G14
	if bb == dM {
		goto aj
	}
	dN = m.G13
	if bb != dN {
		goto ak
	}
aj:
	bc = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bc {
		bd = 0
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bc + 1
	bd = 0
al:
	e = W
	aF = bd
	bf = 0
am:
	aG = 0
	o = aG
	d = X
	p = bf
	f = aG
	h = aG
j:
	if aF != 0 {
		goto an
	}
	dP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dQ = m.G14
	bg = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if dP != dQ {
		goto ao
	}
	if bg <= p {
		goto h
	}
	dR = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(dR+p<<2)))
	bh = *(*int32)(unsafe.Add(a, uint32(aH)))
	if bh < 1073741824 {
		bj = bh
		aJ = aH
		goto A
	}
	aK = aH
B:
	c = aK
	al = p + 1
ap:
	if o == 0 {
		goto k
	}
	bp = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bp {
		goto k
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bq
	if bq != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
k:
	br = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[39])))
	aM = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[53])))
	dW = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, dV, aM, dW)
	a = m.M
	if Y == 0 {
		goto aq
	}
	bs = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bs {
		j = Y
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bs + 1
	j = Y
C:
	d0 = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[54])))
	d1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(d1)+72))
	if bw == 0 {
		goto ar
	}
	d2 = m.T0[bw].(func(*base.Module, int32, int32) int32)(m, c, bv)
	a = m.M
	q = d2
as:
	am = 2689
	aN = 0
	if q != 0 {
		goto at
	}
	C = 0
	D = c
	E = aN
	F = j
	G = e
	H = f
	I = am
	J = h
	K = d
a:
	cY = 0
	t = C
	R = D
	u = cY
	v = cY
	w = E
	x = F
	y = G
	S = H
	T = I
	U = J
	V = K
c:
	cZ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cZ {
		goto D
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = c0
	if c0 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
D:
	if w == 0 {
		goto l
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < c1 {
		goto l
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = c2
	if c2 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
l:
	if x == 0 {
		goto m
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < c3 {
		goto m
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = c4
	if c4 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
m:
	if t == 0 {
		goto n
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < c5 {
		goto n
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = c6
	if c6 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
n:
	if v == 0 {
		goto o
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < c7 {
		goto o
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = c8
	if c8 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
o:
	if u == 0 {
		goto p
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < c9 {
		goto p
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = da
	if da != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
p:
	db = R
	dc = V
	dd = S
	de = T
	df = U
au:
	dg = m.G1
	Fn5680(m, dg+16952, de, dg+3791)
	a = m.M
	ac = db
	aq = dc
	ad = dd
	ae = df
	af = 0
av:
	if ac == 0 {
		goto q
	}
	dh = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dh {
		goto q
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = di
	if di != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
q:
	if ae == 0 {
		goto r
	}
	dj = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dj {
		goto r
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dk
	if dk != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
r:
	if ad == 0 {
		goto s
	}
	dl = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dl {
		goto s
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dm
	if dm != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
s:
	dn = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dn {
		goto E
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = do
	if do != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
E:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ar == 0 {
		goto t
	}
	dp = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dp {
		goto t
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dq
	if dq != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
t:
	as = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if as == 0 {
		ah = af
		goto f
	}
	dr = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dr {
		ah = af
		goto f
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = ds
	if ds != 0 {
		ah = af
		goto f
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	ah = af
	goto f
F:
	a5 = (2 - l2) & 3
	if a5 == 0 {
		aC = l2
		goto aw
	}
	aA = l2
	aB = b + 56 + l2<<2
	a6 = a5
ax:
	dH = *(*int32)(unsafe.Add(a, uint32(aB)))
	if dH == 0 {
		ag = aA
		goto b
	}
	a7 = aA + 1
	a8 = a6 + -1
	if a8 != 0 {
		aA = a7
		aB = aB + 4
		a6 = a8
		goto ax
	}
	aC = a7
aw:
	if uint32(l2+1) < 3 {
		goto g
	}
	L = aC
	N = b + 56 + aC<<2
ay:
	dI = *(*int32)(unsafe.Add(a, uint32(N)))
	if dI == 0 {
		ag = L
		goto b
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(N+4)))
	if dJ != 0 {
		goto az
	}
	ag = L + 1
	goto b
ad:
	dF = m.G1
	dG = Fn5882(m, l3, a0, b+64, b+56, l2, ai, dF+16988)
	a = m.M
	if dG < 0 {
		goto d
	}
	goto F
y:
	if l2 != 2 {
		goto af
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < a3 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = a3 + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < a4 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = a4 + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = az
	goto g
z:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < a2 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = a2 + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ax
	dA = m.G1
	dB = Fn5882(m, l3, a0, b+64, b+56, l2, ai, dA+16988)
	a = m.M
	if dB < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto F
ae:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < a1 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = a1 + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aw
	goto z
az:
	dK = *(*int32)(unsafe.Add(a, uint32(N+8)))
	if dK == 0 {
		goto ag
	}
	dL = *(*int32)(unsafe.Add(a, uint32(N+12)))
	if dL == 0 {
		goto ah
	}
	a9 = L + 4
	if a9 != 2 {
		L = a9
		N = N + 16
		goto ay
	}
	goto g
G:
	aY = 0
	C = aY
	D = cS
	E = aY
	F = aY
	G = cT
	H = cU
	I = cV
	J = cW
	K = cX
	goto a
ak:
	ak = m.Env.PyObject_GetIter(m, W)
	a = m.M
	if ak == 0 {
		aD = 0
		db = aD
		dc = X
		dd = aD
		de = 2686
		df = aD
		goto au
	}
	dO = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	be = *(*int32)(unsafe.Add(a, uint32(dO)+112))
	if be != 0 {
		e = ak
		aF = be
		bf = -1
		goto am
	}
	aE = 0
	cS = aE
	cT = ak
	cU = aE
	cV = 2686
	cW = aE
	cX = X
	goto G
H:
	cS = c
	cT = e
	cU = f
	cV = 2689
	cW = h
	cX = d
	goto G
I:
	aX = 0
	C = aX
	D = c
	E = aX
	F = aX
	G = e
	H = i
	I = cR
	J = g
	K = d
	goto a
J:
	cR = 2692
	goto I
aE:
	cQ = 0
	t = cQ
	R = c
	u = cP
	v = k
	w = aT
	x = cQ
	y = e
	S = i
	T = aa
	U = g
	V = d
	goto c
h:
	bm = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bm {
		goto K
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bn
	if bn != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
K:
	bo = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bo {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bo + 1
aF:
	ac = o
	aq = d
	ad = f
	ae = h
	af = d
	goto av
an:
	bk = m.T0[aF].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if bk != 0 {
		c = bk
		al = p
		goto ap
	}
	bl = m.Env.PyErr_Occurred(m)
	a = m.M
	if bl == 0 {
		goto h
	}
	dS = m.G25
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = Fn5704(m, bl, dT)
	a = m.M
	if dU != 0 {
		goto aG
	}
	aL = 0
	C = aL
	D = o
	E = aL
	F = aL
	G = e
	H = f
	I = 2686
	J = h
	K = d
	goto a
A:
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bj + 1
	aK = aJ
	goto B
ao:
	if bg <= p {
		goto h
	}
	aI = *(*int32)(unsafe.Add(a, uint32(e+16+p<<2)))
	bi = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bi {
		aK = aI
		goto B
	}
	bj = bi
	aJ = aI
	goto A
aG:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
aq:
	bt = m.Env.PyErr_Occurred(m)
	a = m.M
	if bt == 0 {
		goto aH
	}
	dX = m.G22
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	dZ = m.Env.PyErr_GivenExceptionMatches(m, bt, dY)
	a = m.M
	if dZ == 0 {
		goto H
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aH:
	bu = Fn5683(m, aM)
	a = m.M
	if bu == 0 {
		goto H
	}
	j = bu
	goto C
ar:
	d3 = m.Env.PyObject_GetAttr(m, c, bv)
	a = m.M
	q = d3
	goto as
at:
	d4 = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[55])))
	d5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	by = *(*int32)(unsafe.Add(a, uint32(d5)+72))
	if by == 0 {
		goto aI
	}
	d6 = m.T0[by].(func(*base.Module, int32, int32) int32)(m, c, bx)
	a = m.M
	r = d6
aJ:
	if r == 0 {
		C = q
		D = c
		E = aN
		F = j
		G = e
		H = f
		I = am
		J = h
		K = d
		goto a
	}
	d8 = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[56])))
	d9 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(d9)+72))
	if bA == 0 {
		goto aK
	}
	ea = m.T0[bA].(func(*base.Module, int32, int32) int32)(m, r, bz)
	a = m.M
	z = ea
aL:
	if z != 0 {
		goto aM
	}
	t = q
	R = c
	u = 0
	v = r
	w = aN
	x = j
	y = e
	S = f
	T = am
	U = h
	V = d
	goto c
aI:
	d7 = m.Env.PyObject_GetAttr(m, c, bx)
	a = m.M
	r = d7
	goto aJ
aK:
	eb = m.Env.PyObject_GetAttr(m, r, bz)
	a = m.M
	z = eb
	goto aL
aM:
	bB = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bB {
		goto L
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bC
	if bC != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
L:
	ec = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ed = m.G12
	if ec == ed {
		goto aN
	}
	bH = -2147483647
	A = 0
	O = j
	bI = b + 64 | 4
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = A
	bJ = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ee
	B = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[58])))
	if B == 0 {
		bV = q
		bW = z
		bX = A
		bY = O
		goto aP
	}
	bK = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bK {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bK + 1
aQ:
	g = m.Env.PyObject_Vectorcall(m, O, bI, bH, B)
	a = m.M
	if A == 0 {
		goto u
	}
	bL = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bL {
		goto u
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bM
	if bM != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
u:
	bN = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bN {
		goto M
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bO
	if bO != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
M:
	bP = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bP {
		goto N
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bQ
	if bQ != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
N:
	bR = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bR {
		goto O
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bS
	if bS != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
O:
	bT = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bT {
		goto P
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bU
	if bU != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
P:
	if g != 0 {
		goto aR
	}
	an = 0
	bV = an
	bW = an
	bX = an
	bY = an
aP:
	t = bV
	R = c
	u = bW
	v = 0
	w = bX
	x = bY
	y = e
	S = f
	T = am
	U = h
	V = d
	goto c
aN:
	aO = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bD {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bD + 1
aS:
	bE = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bE {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bE + 1
aT:
	bF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bF {
		goto Q
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bG
	if bG != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
Q:
	bH = 2
	A = aP
	O = aO
	bI = b + 64
	goto aO
aR:
	if h == 0 {
		goto v
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bZ {
		goto v
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b0
	if b0 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	ef = m.G18
	if g == ef {
		goto R
	}
	eg = m.G17
	if g == eg {
		goto R
	}
	eh = m.G5
	if g != eh {
		goto aU
	}
R:
	ei = m.G18
	b4 = base.B2i32(g == ei)
aV:
	if b4 == 0 {
		goto aW
	}
	b5 = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[59])))
	b6 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741824 <= b6 {
		i = aQ
		goto S
	}
	b9 = b5 + 997760
	ca = b6
	cb = aQ
aX:
	*(*int32)(unsafe.Add(a, uint32(cb))) = ca + 1
	ej = *(*int32)(unsafe.Add(a, uint32(b9)))
	i = ej
S:
	if f == 0 {
		goto w
	}
	cc = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cc {
		goto w
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cd
	if cd != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	ce = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[39])))
	aS = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[60])))
	el = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, ek, aS, el)
	a = m.M
	if Z == 0 {
		goto aY
	}
	cf = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cf {
		k = Z
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = cf + 1
	k = Z
T:
	ep = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[55])))
	eq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(eq)+72))
	if cj == 0 {
		goto aZ
	}
	er = m.T0[cj].(func(*base.Module, int32, int32) int32)(m, c, ci)
	a = m.M
	s = er
a0:
	aa = 2692
	aT = 0
	if s != 0 {
		goto a1
	}
	aU = 0
	t = aU
	R = c
	u = aU
	v = k
	w = aT
	x = aU
	y = e
	S = i
	T = aa
	U = g
	V = d
	goto c
aU:
	b1 = 0
	b2 = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if b1 <= b2 {
		b4 = b2
		goto aV
	}
	b3 = 0
	C = b3
	D = c
	E = b1
	F = b3
	G = e
	H = f
	I = 2690
	J = g
	K = d
	goto a
aW:
	b7 = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[61])))
	b8 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < b8 {
		i = aR
		goto S
	}
	b9 = b7 + 997520
	ca = b8
	cb = aR
	goto aX
aY:
	cg = m.Env.PyErr_Occurred(m)
	a = m.M
	if cg == 0 {
		goto a2
	}
	em = m.G22
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	eo = m.Env.PyErr_GivenExceptionMatches(m, cg, en)
	a = m.M
	if eo == 0 {
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a2:
	ch = Fn5683(m, aS)
	a = m.M
	if ch == 0 {
		goto J
	}
	k = ch
	goto T
aZ:
	es = m.Env.PyObject_GetAttr(m, c, ci)
	a = m.M
	s = es
	goto a0
a1:
	et = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[56])))
	eu = *(*int32)(unsafe.Add(a, uint32(s)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(eu)+72))
	if cl == 0 {
		goto a3
	}
	ev = m.T0[cl].(func(*base.Module, int32, int32) int32)(m, s, ck)
	a = m.M
	ao = ev
a4:
	if ao == 0 {
		cP = s
		goto U
	}
	cm = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cm {
		goto V
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cn
	if cn != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
V:
	n = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if n != 0 {
		goto a5
	}
	co = 0
	t = ao
	R = c
	u = co
	v = k
	w = aT
	x = co
	y = e
	S = i
	T = aa
	U = g
	V = d
	goto c
a3:
	ew = m.Env.PyObject_GetAttr(m, s, ck)
	a = m.M
	ao = ew
	goto a4
U:
	goto aE
a5:
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = ao
	cp = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cp {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = cp + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = i
	cq = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+52))
	cs = *(*int32)(unsafe.Add(a, uint32(cq)+56))
	if cs == 0 {
		goto W
	}
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	if ct == 0 {
		goto W
	}
	ex = m.T0[ct].(func(*base.Module, int32, int32) int32)(m, k, n)
	a = m.M
	l = ex
X:
	if l == 0 {
		cP = n
		goto U
	}
	cu = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cu {
		goto Y
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cv
	if cv != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
Y:
	cw = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cw {
		goto Z
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cx
	if cx != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
Z:
	eB = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[54])))
	eC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(eC)+72))
	if cz == 0 {
		goto a7
	}
	eD = m.T0[cz].(func(*base.Module, int32, int32) int32)(m, c, cy)
	a = m.M
	P = eD
a8:
	if P != 0 {
		goto a9
	}
	cA = 0
	C = l
	D = c
	E = cA
	F = cA
	G = e
	H = i
	I = aa
	J = g
	K = d
	goto a
W:
	if cr == 0 {
		goto ba
	}
	ey = *(*int32)(unsafe.Add(a, uint32(cr)+12))
	if ey != 0 {
		ez = Fn5684(m, k, n)
		a = m.M
		l = ez
		goto X
	}
ba:
	eA = Fn5685(m, k, n)
	a = m.M
	l = eA
	goto X
a7:
	eE = m.Env.PyObject_GetAttr(m, c, cy)
	a = m.M
	P = eE
	goto a8
a9:
	eF = *(*int32)(unsafe.Add(a, uint32(l)+4))
	eG = m.G12
	if eF == eG {
		goto bb
	}
	ab = l
	Q = 0
	cF = -2147483646
	cG = b + 68
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Q
	ap = Fn5667(m, ab, cG, cF)
	a = m.M
	if Q == 0 {
		goto x
	}
	cH = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cH {
		goto x
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cI
	if cI != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
x:
	cJ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cJ {
		goto aa
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cK
	if cK != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aa:
	cL = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cL {
		goto ab
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cM
	if cM != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ab:
	if ap == 0 {
		cR = aa
		goto I
	}
	cN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cN {
		o = c
		d = ap
		p = al
		f = i
		h = g
		goto j
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cO
	if cO != 0 {
		o = c
		d = ap
		p = al
		f = i
		h = g
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	o = c
	d = ap
	p = al
	f = i
	h = g
	goto j
bb:
	aV = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cB = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < cB {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = cB + 1
bd:
	cC = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < cC {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = cC + 1
be:
	cD = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cD {
		goto ac
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cE
	if cE != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ac:
	ab = aV
	Q = aW
	cF = 3
	cG = b + 64
	goto bc
}
func Fn6122(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dj, b, aR, dk, aa, aS, at, aT, au, aU, dl, dm, av, aV, aw, aW int32
	var ab, dn, do, dp, dq, dr, aX, ax, ay, aY, ds, aZ, a0, az, A, B int32
	var dt, du, dv, dw, a1, dx, a2, C, c, dy, a3, dz, dA, e, dB, dC int32
	var dD, dE, a4, a5, a6, a7, a8, a9, ba, dF, aA, dG, J, bb, bc, dH int32
	var dI, dJ, bd, dK, be, dL, bf, dM, dN, t, bg, dO, aB, dP, K, bh int32
	var bi, dQ, dR, dS, bj, D, bk, bl, bm, bn, bo, dT, aC, dU, L, bp int32
	var bq, dV, dW, dX, br, bs, l, dY, bt, dZ, bu, d0, d1, f, bv, bw int32
	var d2, bx, d3, by, d4, d5, o, bz, d6, bA, d7, bB, d8, d9, u, ea int32
	var eb, aD, aE, bC, bD, bE, bF, E, v, bG, bH, ec, w, bI, bJ, bK int32
	var bL, bM, bN, bO, bP, bQ, bR, bS, bT, ac, bU, bV, bW, bX, aF, aG int32
	var aH, aI, aJ, aK, ad, ae, af, ag, ah, bY, bZ, n, ed, b0, ee, b1 int32
	var ef, eg, d, b2, b3, b4, eh, b5, ei, b6, ej, ek, h, b7, b8, el int32
	var aL, em, N, b9, ca, en, eo, ep, cb, i, eq, cc, er, cd, es, et int32
	var F, eu, ev, aM, aN, ce, cf, cg, ch, O, ci, G, cj, x, ck, cl int32
	var cm, cn, co, cp, aO, ew, cq, ex, cr, ey, ez, y, eA, eB, aP, aQ int32
	var cs, ct, cu, cv, j, H, cw, cx, eC, z, cy, cz, cA, cB, cC, cD int32
	var cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, P int32
	var Q, I, R, S, cT, cU, ai, aj, ak, al, cV, cW, cX, cY, cZ, c0 int32
	var c1, c2, p, q, k, r, c3, c4, T, U, V, c5, c6, W, X, am int32
	var an, c7, c8, g, c9, s, ao, da, db, ap, dc, dd, Y, aq, eD, eE int32
	var eF, ar, de, df, as, dg, dh, di, Z int32
	var eG int64
	_, _ = dp, eF
	dj = m.G0
	b = dj - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aR = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dk
	eG = *(*int64)(unsafe.Add(a, uint32(aR)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eG
	if l3 == 0 {
		goto r
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aa < 0 {
		goto d
	}
	if aa == 0 {
		goto r
	}
	aS = l1 + l2<<2
	switch l2 {
	case 0:
		goto ad
	case 1:
		goto s
	case 2:
		goto ae
	default:
	}
af:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	ab = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ab + 9745
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ab + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ab + 27538
	dn = m.G15
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = m.Env.PyErr_Format(m, do, ab+124398, b)
	a = m.M
e:
	as = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if as == 0 {
		goto i
	}
	dg = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dg {
		goto i
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dh
	if dh != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
i:
	di = m.G1
	Fn5680(m, di+9709, 2768, di+3791)
	a = m.M
	Z = 0
f:
	m.G0 = b + 96
	return Z
d:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ar == 0 {
		goto e
	}
	de = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < de {
		goto e
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = df
	if df != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aq + 9745
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aq + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aq + 27538
	eD = m.G15
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = m.Env.PyErr_Format(m, eE, aq+124398, b+32)
	a = m.M
	goto d
ag:
	Y = A + 2
	goto c
ah:
	Y = A + 3
	goto c
g:
	dx = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[64])))
	C = *(*int32)(unsafe.Add(a, uint32(b)+60))
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	dy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(dy)+72))
	if a3 == 0 {
		goto ai
	}
	dz = m.T0[a3].(func(*base.Module, int32, int32) int32)(m, c, a2)
	a = m.M
	e = dz
aj:
	if e != 0 {
		goto ak
	}
	g = 2778
a:
	c9 = m.G1
	Fn5680(m, c9+9709, g, c9+3791)
	a = m.M
	s = 0
h:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ao == 0 {
		goto j
	}
	da = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < da {
		goto j
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = db
	if db != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
j:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ap == 0 {
		Z = s
		goto f
	}
	dc = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dc {
		Z = s
		goto f
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dd
	if dd != 0 {
		Z = s
		goto f
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	Z = s
	goto f
t:
	aX = (2 - l2) & 3
	if aX == 0 {
		az = l2
		goto al
	}
	ax = l2
	ay = b + 56 + l2<<2
	aY = aX
am:
	ds = *(*int32)(unsafe.Add(a, uint32(ay)))
	if ds == 0 {
		Y = ax
		goto c
	}
	aZ = ax + 1
	a0 = aY + -1
	if a0 != 0 {
		ax = aZ
		ay = ay + 4
		aY = a0
		goto am
	}
	az = aZ
al:
	if uint32(l2+1) < 3 {
		goto g
	}
	A = az
	B = b + 56 + az<<2
an:
	dt = *(*int32)(unsafe.Add(a, uint32(B)))
	if dt == 0 {
		Y = A
		goto c
	}
	du = *(*int32)(unsafe.Add(a, uint32(B+4)))
	if du != 0 {
		goto ao
	}
	Y = A + 1
	goto c
ad:
	dq = m.G1
	dr = Fn5882(m, l3, aS, b+64, b+56, l2, aa, dq+9745)
	a = m.M
	if dr < 0 {
		goto d
	}
	goto t
r:
	if l2 != 2 {
		goto af
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	aV = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aV {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = aV + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < aW {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = aW + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aw
	goto g
s:
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	aU = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < aU {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = aU + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = au
	dl = m.G1
	dm = Fn5882(m, l3, aS, b+64, b+56, l2, aa, dl+9745)
	a = m.M
	if dm < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto t
ae:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < aT {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = aT + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = at
	goto s
ao:
	dv = *(*int32)(unsafe.Add(a, uint32(B+8)))
	if dv == 0 {
		goto ag
	}
	dw = *(*int32)(unsafe.Add(a, uint32(B+12)))
	if dw == 0 {
		goto ah
	}
	a1 = A + 4
	if a1 != 2 {
		A = a1
		B = B + 16
		goto an
	}
	goto g
ai:
	dA = m.Env.PyObject_GetAttr(m, c, a2)
	a = m.M
	e = dA
	goto aj
ak:
	dB = m.G18
	if e == dB {
		goto u
	}
	dC = m.G17
	if e == dC {
		goto u
	}
	dD = m.G5
	if e != dD {
		goto at
	}
u:
	dE = m.G18
	a7 = base.B2i32(e == dE)
au:
	a8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a8 {
		goto v
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a9
	if a9 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	if a7 == 0 {
		goto av
	}
	ba = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[39])))
	aA = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[65])))
	dG = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, dF, aA, dG)
	a = m.M
	if J == 0 {
		goto aw
	}
	bb = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bb {
		n = J
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bb + 1
	n = J
w:
	ed = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[66])))
	ee = *(*int32)(unsafe.Add(a, uint32(n)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(ee)+72))
	if b1 == 0 {
		goto ax
	}
	ef = m.T0[b1].(func(*base.Module, int32, int32) int32)(m, n, b0)
	a = m.M
	d = ef
ay:
	b2 = 2779
	if d != 0 {
		goto az
	}
	cP = 0
	cQ = n
	cR = b2
aA:
	cS = 0
	P = cS
	Q = cP
	I = cQ
	R = cS
	S = cR
k:
	cT = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cT {
		goto x
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cU
	if cU != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
x:
	if Q != 0 {
		ai = P
		aj = Q
		ak = R
		al = S
		goto y
	}
	p = P
	q = 0
	k = R
	r = S
b:
	if k == 0 {
		goto l
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < c3 {
		goto l
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = c4
	if c4 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
l:
	if p == 0 {
		W = q
		X = r
		goto m
	}
	T = p
	U = q
	V = r
z:
	c5 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < c5 {
		W = U
		X = V
		goto m
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = c6
	if c6 != 0 {
		W = U
		X = V
		goto m
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	W = U
	X = V
m:
	if W == 0 {
		g = X
		goto a
	}
	am = W
	an = X
aB:
	c7 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < c7 {
		g = an
		goto a
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = c8
	if c8 != 0 {
		g = an
		goto a
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	g = an
	goto a
A:
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
	p = cY
	q = c0
	k = c1
	r = c2
	goto b
B:
	bY = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bY {
		p = ad
		q = af
		k = ag
		r = ah
		goto b
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = bZ
	if bZ == 0 {
		cY = ad
		cZ = ae
		c0 = af
		c1 = ag
		c2 = ah
		goto A
	}
	p = ad
	q = af
	k = ag
	r = ah
	goto b
C:
	aK = 0
	ad = aK
	ae = t
	af = aK
	ag = aK
	ah = 2785
	goto B
D:
	if aG == 0 {
		p = aF
		q = aH
		k = aI
		r = aJ
		goto b
	}
	ad = aF
	ae = aG
	af = aH
	ag = aI
	ah = aJ
	goto B
at:
	a4 = 0
	a5 = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if a4 <= a5 {
		a7 = a5
		goto au
	}
	a6 = 0
	aF = a6
	aG = e
	aH = a4
	aI = a6
	aJ = 2778
	goto D
av:
	dK = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[67])))
	dL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(dL)+72))
	if bf == 0 {
		goto aC
	}
	dM = m.T0[bf].(func(*base.Module, int32, int32) int32)(m, c, be)
	a = m.M
	t = dM
aD:
	if t != 0 {
		goto aE
	}
	g = 2785
	goto a
aw:
	bc = m.Env.PyErr_Occurred(m)
	a = m.M
	if bc == 0 {
		goto E
	}
	dH = m.G22
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = m.Env.PyErr_GivenExceptionMatches(m, bc, dI)
	a = m.M
	if dJ != 0 {
		goto aF
	}
	g = 2779
	goto a
E:
	bd = Fn5683(m, aA)
	a = m.M
	if bd != 0 {
		n = bd
		goto w
	}
	g = 2779
	goto a
aF:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto E
aC:
	dN = m.Env.PyObject_GetAttr(m, c, be)
	a = m.M
	t = dN
	goto aD
aE:
	bg = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[39])))
	aB = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[68])))
	dP = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, dO, aB, dP)
	a = m.M
	if K == 0 {
		goto aG
	}
	bh = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bh {
		D = K
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bh + 1
	D = K
F:
	bk = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bk {
		goto G
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bl
	if bl != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
G:
	bm = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bm {
		goto H
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bn
	if bn != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
H:
	if t == D {
		goto aH
	}
	bo = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[39])))
	aC = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[65])))
	dU = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, dT, aC, dU)
	a = m.M
	if L == 0 {
		goto aI
	}
	bp = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bp {
		l = L
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bp + 1
	l = L
I:
	dY = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[66])))
	dZ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(dZ)+72))
	if bu == 0 {
		goto aJ
	}
	d0 = m.T0[bu].(func(*base.Module, int32, int32) int32)(m, l, bt)
	a = m.M
	f = d0
aK:
	if f != 0 {
		goto aL
	}
	am = l
	an = 2786
	goto aB
aG:
	bi = m.Env.PyErr_Occurred(m)
	a = m.M
	if bi == 0 {
		goto aM
	}
	dQ = m.G22
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = m.Env.PyErr_GivenExceptionMatches(m, bi, dR)
	a = m.M
	if dS == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aM:
	bj = Fn5683(m, aB)
	a = m.M
	if bj == 0 {
		goto C
	}
	D = bj
	goto F
aH:
	bs = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bs {
		s = C
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bs + 1
	s = C
	goto h
aI:
	bq = m.Env.PyErr_Occurred(m)
	a = m.M
	if bq == 0 {
		goto J
	}
	dV = m.G22
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = m.Env.PyErr_GivenExceptionMatches(m, bq, dW)
	a = m.M
	if dX != 0 {
		goto aN
	}
	g = 2786
	goto a
J:
	br = Fn5683(m, aC)
	a = m.M
	if br != 0 {
		l = br
		goto I
	}
	g = 2786
	goto a
aN:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto J
aJ:
	d1 = m.Env.PyObject_GetAttr(m, l, bt)
	a = m.M
	f = d1
	goto aK
aL:
	bv = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bv {
		goto K
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bw
	if bw != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
K:
	d2 = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[67])))
	d3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	by = *(*int32)(unsafe.Add(a, uint32(d3)+72))
	if by == 0 {
		goto aO
	}
	d4 = m.T0[by].(func(*base.Module, int32, int32) int32)(m, c, bx)
	a = m.M
	o = d4
aP:
	bz = 2787
	if o != 0 {
		goto aQ
	}
	T = f
	U = 0
	V = bz
	goto z
aO:
	d5 = m.Env.PyObject_GetAttr(m, c, bx)
	a = m.M
	o = d5
	goto aP
aQ:
	d6 = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[69])))
	d7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(d7)+72))
	if bB == 0 {
		goto aR
	}
	d8 = m.T0[bB].(func(*base.Module, int32, int32) int32)(m, c, bA)
	a = m.M
	u = d8
aS:
	if u == 0 {
		T = f
		U = o
		V = bz
		goto z
	}
	ea = *(*int32)(unsafe.Add(a, uint32(f)+4))
	eb = m.G12
	if ea == eb {
		goto aT
	}
	E = f
	v = 0
	bG = b + 64 | 4
	bH = -2147483647
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
	ec = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[70])))
	if w == 0 {
		bU = E
		bV = v
		bW = o
		bX = u
		goto aV
	}
	bI = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bI {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bI + 1
aW:
	bJ = m.Env.PyObject_Vectorcall(m, E, bG, bH, w)
	a = m.M
	if v == 0 {
		goto n
	}
	bK = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bK {
		goto n
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bL
	if bL != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
n:
	bM = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bM {
		goto L
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bN
	if bN != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
L:
	bO = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bO {
		goto M
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bP
	if bP != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
M:
	bQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bQ {
		goto N
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bR
	if bR != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
N:
	bS = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bS {
		goto O
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bT
	if bT != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
O:
	if bJ != 0 {
		s = bJ
		goto h
	}
	ac = 0
	bU = ac
	bV = ac
	bW = ac
	bX = ac
aV:
	aF = bU
	aG = bV
	aH = bW
	aI = bX
	aJ = 2786
	goto D
aR:
	d9 = m.Env.PyObject_GetAttr(m, c, bA)
	a = m.M
	u = d9
	goto aS
aT:
	aD = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bC {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bC + 1
aX:
	bD = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bD {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bD + 1
aY:
	bE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bE {
		goto P
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bF
	if bF != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
P:
	E = aD
	v = aE
	bG = b + 64
	bH = 2
	goto aU
ax:
	eg = m.Env.PyObject_GetAttr(m, n, b0)
	a = m.M
	d = eg
	goto ay
y:
	cV = *(*int32)(unsafe.Add(a, uint32(aj)))
	if cV <= 1073741823 {
		goto aZ
	}
	p = ai
	q = 0
	k = ak
	r = al
	goto b
az:
	b3 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b3 {
		goto Q
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b4
	if b4 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
Q:
	eh = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[64])))
	ei = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(ei)+72))
	if b6 == 0 {
		goto a0
	}
	ej = m.T0[b6].(func(*base.Module, int32, int32) int32)(m, c, b5)
	a = m.M
	h = ej
a1:
	if h != 0 {
		goto a2
	}
	b7 = 0
	ai = b7
	aj = d
	ak = b7
	al = 2781
	goto y
a0:
	ek = m.Env.PyObject_GetAttr(m, c, b5)
	a = m.M
	h = ek
	goto a1
a2:
	b8 = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[39])))
	aL = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[71])))
	em = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, el, aL, em)
	a = m.M
	if N == 0 {
		goto a3
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b9 {
		i = N
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = b9 + 1
	i = N
R:
	eq = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[64])))
	er = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(er)+72))
	if cd == 0 {
		goto a4
	}
	es = m.T0[cd].(func(*base.Module, int32, int32) int32)(m, c, cc)
	a = m.M
	F = es
a5:
	if F == 0 {
		cO = i
		goto S
	}
	eu = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ev = m.G12
	if eu == ev {
		goto a6
	}
	O = i
	ci = b + 68
	G = 0
	cj = -2147483647
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = G
	x = Fn5667(m, O, ci, cj)
	a = m.M
	if G == 0 {
		goto o
	}
	ck = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ck {
		goto o
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cl
	if cl != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
o:
	cm = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cm {
		goto T
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cn
	if cn != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
T:
	co = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < co {
		goto U
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cp
	if cp != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
U:
	aO = 0
	if x == aO {
		cO = aO
		goto S
	}
	ew = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[69])))
	ex = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(ex)+72))
	if cr == 0 {
		goto a8
	}
	ey = m.T0[cr].(func(*base.Module, int32, int32) int32)(m, c, cq)
	a = m.M
	y = ey
a9:
	if y != 0 {
		goto ba
	}
	P = aO
	Q = d
	I = h
	R = x
	S = 2783
	goto k
V:
	cP = d
	cQ = h
	cR = 2782
	goto aA
a3:
	ca = m.Env.PyErr_Occurred(m)
	a = m.M
	if ca == 0 {
		goto bb
	}
	en = m.G22
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	ep = m.Env.PyErr_GivenExceptionMatches(m, ca, eo)
	a = m.M
	if ep == 0 {
		goto V
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bb:
	cb = Fn5683(m, aL)
	a = m.M
	if cb == 0 {
		goto V
	}
	i = cb
	goto R
a4:
	et = m.Env.PyObject_GetAttr(m, c, cc)
	a = m.M
	F = et
	goto a5
S:
	P = cO
	Q = d
	I = h
	R = 0
	S = 2782
	goto k
a6:
	aM = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ce = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ce {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = ce + 1
bc:
	cf = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < cf {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = cf + 1
bd:
	cg = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cg {
		goto W
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ch
	if ch != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
W:
	O = aM
	ci = b + 64
	G = aN
	cj = 2
	goto a7
a8:
	ez = m.Env.PyObject_GetAttr(m, c, cq)
	a = m.M
	y = ez
	goto a9
ba:
	eA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eB = m.G12
	if eA == eB {
		goto be
	}
	j = 0
	H = d
	cw = b + 64 | 4
	cx = -2147483647
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	eC = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[72])))
	if z == 0 {
		goto bg
	}
	cy = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cy {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = cy + 1
bh:
	cz = m.Env.PyObject_Vectorcall(m, H, cw, cx, z)
	a = m.M
	if j == 0 {
		goto p
	}
	cA = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cA {
		goto p
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cB
	if cB != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
p:
	cC = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cC {
		goto X
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cD
	if cD != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
X:
	cE = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cE {
		goto Y
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cF
	if cF != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
Y:
	cG = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cG {
		goto Z
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cH
	if cH != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
Z:
	cI = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cI {
		goto aa
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cJ
	if cJ != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aa:
	cK = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cK {
		goto ab
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cL
	if cL != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ab:
	if cz != 0 {
		s = cz
		goto h
	}
	g = 2779
	goto a
be:
	aP = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cs = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < cs {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = cs + 1
bi:
	ct = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ct {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = ct + 1
bj:
	cu = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cu {
		goto ac
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cv
	if cv != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ac:
	j = aQ
	H = aP
	cw = b + 64
	cx = 2
	goto bf
bg:
	if j == 0 {
		goto q
	}
	cM = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cM {
		goto q
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cN
	if cN != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	P = y
	Q = H
	I = h
	R = x
	S = b2
	goto k
aZ:
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cW
	cX = 0
	if cW != 0 {
		p = ai
		q = cX
		k = ak
		r = al
		goto b
	}
	cY = ai
	cZ = aj
	c0 = cX
	c1 = ak
	c2 = al
	goto A
}
func Fn8467(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dj, b, as, dk, at, au, aT, av, aU, aw, aV, ax, aW, ay, dl, dm int32
	var aX, dn, aY, do, aZ, Y, a0, dp, a1, dq, a2, Z, dr, az, ds, aA int32
	var aa, a3, a4, ab, a5, aB, aC, aD, a6, aE, a7, dt, a8, du, a9, aF int32
	var dv, ba, dw, bb, C, dx, bc, bd, dy, dz, dA, D, E, be, dB, e int32
	var dC, aG, dD, F, bf, bg, dE, dF, dG, bh, j, dH, bi, dI, bj, dJ int32
	var dK, i, bk, bl, bm, dL, bn, dM, bo, dN, dO, u, dP, dQ, aH, aI int32
	var bp, bq, br, bs, G, v, bt, bu, bv, f, bw, bx, by, bz, bA, bB int32
	var bC, dR, aJ, dS, H, bD, bE, dT, dU, dV, bF, k, dW, bG, dX, bH int32
	var dY, dZ, l, bI, bJ, d0, d1, aK, aL, bK, bL, bM, bN, w, I, bO int32
	var bP, bQ, c, bR, bS, bT, bU, bV, d2, d3, bW, bX, ac, bY, d4, bZ int32
	var aM, b0, b1, J, d5, d6, d7, d8, aN, b2, b3, b4, d9, ea, eb, ad int32
	var b5, aO, b6, b7, aP, b8, K, L, b9, ca, h, cb, cc, ec, aQ, n int32
	var N, ed, ee, cd, ce, cf, cg, ch, d, g, ci, cj, ef, ck, eg, cl int32
	var eh, ei, cm, ej, ek, el, em, cn, co, cp, en, cq, eo, cr, ep, eq int32
	var er, es, cs, et, ct, eu, cu, ev, ew, o, ex, cv, ey, cw, ez, eA int32
	var cx, cy, cz, cA, cB, cC, cD, cE, cF, eB, cG, cH, eC, eD, eE, cI int32
	var cJ, cK, aR, aS, cL, cM, cN, O, P, Q, R, cO, cP, S, T, U int32
	var ae, af, ag, cQ, cR, ah, V, cS, ai, x, y, z, A, cT, cU, p int32
	var q, r, cV, W, s, t, cW, cX, cY, cZ, B, aj, c0, c1, ak, c2 int32
	var c3, al, c4, c5, am, c6, c7, c8, an, eF, eG, eH, ao, c9, da, ap int32
	var db, dc, aq, dd, de, ar, df, dg, dh, X int32
	var di, eI, eJ int64
	_, _, _, _, _, _ = dx, dA, d8, eb, eE, eH
	dj = m.G0
	b = dj - 160
	m.G0 = b
	di = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = di
	as = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dk
	eI = *(*int64)(unsafe.Add(a, uint32(as)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(as)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eJ
	if l3 == 0 {
		goto w
	}
	at = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if at < 0 {
		goto i
	}
	if at == 0 {
		goto w
	}
	switch l2 {
	case 0:
		goto x
	case 1:
		goto y
	case 2:
		goto z
	case 3:
		goto A
	case 4:
		goto ad
	default:
	}
ae:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 45517
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C + 27538
	dx = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto af
	}
	bc = C + 6718
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bc
	if l2 < 2 {
		goto ah
	}
	bd = 4
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bd
	dy = m.G15
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = m.Env.PyErr_Format(m, dz, C+124398, b)
	a = m.M
c:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if ap == 0 {
		goto j
	}
	db = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < db {
		goto j
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dc
	if dc != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
j:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if aq == 0 {
		goto k
	}
	dd = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dd {
		goto k
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = de
	if de != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
k:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if ar == 0 {
		goto l
	}
	df = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < df {
		goto l
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dg
	if dg != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
l:
	dh = m.G1
	Fn8298(m, dh+45491, 950, dh+2515)
	a = m.M
	X = 0
d:
	m.G0 = b + 160
	return X
i:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if ao == 0 {
		goto c
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < c9 {
		goto c
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = da
	if da != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	goto c
B:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = c8
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	an = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = an + 45517
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = an + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = an + 27538
	eF = m.G15
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	eH = m.Env.PyErr_Format(m, eG, an+124398, b+80)
	a = m.M
	goto i
b:
	be = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(b)+148))
	e = *(*int32)(unsafe.Add(a, uint32(b)+144))
	dC = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[76])))
	aG = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[77])))
	dD = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, dC, aG, dD)
	a = m.M
	if F == 0 {
		goto aj
	}
	bf = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bf {
		j = F
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bf + 1
	j = F
C:
	dH = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[78])))
	dI = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(dI)+72))
	if bj == 0 {
		goto ak
	}
	dJ = m.T0[bj].(func(*base.Module, int32, int32) int32)(m, j, bi)
	a = m.M
	i = dJ
al:
	if i != 0 {
		goto am
	}
	bk = 0
	O = j
	P = bk
	Q = 971
	R = bk
D:
	cO = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cO {
		S = P
		T = Q
		U = R
		goto m
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cP
	if cP != 0 {
		S = P
		T = Q
		U = R
		goto m
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	S = P
	T = Q
	U = R
m:
	if S == 0 {
		ah = T
		V = U
		goto n
	}
	ae = S
	af = T
	ag = U
an:
	cQ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cQ {
		ah = af
		V = ag
		goto n
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cR
	if cR != 0 {
		ah = af
		V = ag
		goto n
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	ah = af
	V = ag
n:
	cS = m.G1
	Fn8298(m, cS+45491, ah, cS+2515)
	a = m.M
	ai = 0
	if V == ai {
		B = ai
		goto E
	}
	W = ai
	s = ai
	t = V
e:
	cW = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cW {
		goto F
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cX
	if cX != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
F:
	if s == 0 {
		goto o
	}
	cY = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cY {
		goto o
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cZ
	if cZ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
o:
	B = W
E:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if aj == 0 {
		goto p
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < c0 {
		goto p
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = c1
	if c1 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
p:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if ak == 0 {
		goto q
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < c2 {
		goto q
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = c3
	if c3 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
q:
	al = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if al == 0 {
		goto r
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < c4 {
		goto r
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = c5
	if c5 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
r:
	am = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if am == 0 {
		X = B
		goto d
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < c6 {
		X = B
		goto d
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = c7
	if c7 != 0 {
		X = B
		goto d
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	X = B
	goto d
w:
	aA = 0
	switch l2 + -2 {
	case 0:
		aB = aA
		aC = aA
		goto G
	case 1:
		a4 = aA
		goto H
	case 2:
		goto ao
	default:
		goto ae
	}
x:
	ay = 0
	dl = m.G1
	dm = Fn8423(m, l3, l1+l2<<2, b+112, ay, b+144, l2, at, dl+45517, ay)
	a = m.M
	if dm < ay {
		goto i
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if aX != 0 {
		Y = aX
		goto ap
	}
	dn = m.G5
	aY = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < aY {
		goto aq
	}
	do = m.G5
	*(*int32)(unsafe.Add(a, uint32(do))) = aY + 1
aq:
	aZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aZ
	Y = aZ
ap:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if a0 != 0 {
		Z = a0
		goto ar
	}
	dp = m.G5
	a1 = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < a1 {
		goto as
	}
	dq = m.G5
	*(*int32)(unsafe.Add(a, uint32(dq))) = a1 + 1
as:
	a2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = a2
	Z = a2
ar:
	if 1 < uint32(l2) {
		D = Y
		E = Z
		goto b
	}
	dr = *(*int32)(unsafe.Add(a, uint32(b+144+l2<<2)))
	if dr == 0 {
		c8 = l2
		goto B
	}
	az = l2 + 1
	if az == 2 {
		D = Y
		E = Z
		goto b
	}
	ds = *(*int32)(unsafe.Add(a, uint32(b+144+az<<2)))
	if ds == 0 {
		c8 = az
		goto B
	}
	D = Y
	E = Z
	goto b
y:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)))
	aW = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < aW {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = aW + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ax
	goto x
z:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < aV {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = aV + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aw
	goto y
A:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aU {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = aU + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = av
	goto z
ad:
	au = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < aT {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = aT + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = au
	goto A
G:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < a6 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = a6 + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(l1)))
	a7 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < a7 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = a7 + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aE
	if aB != 0 {
		aF = aB
		goto az
	}
	dt = m.G5
	a8 = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < a8 {
		goto aA
	}
	du = m.G5
	*(*int32)(unsafe.Add(a, uint32(du))) = a8 + 1
aA:
	a9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = a9
	aF = a9
az:
	if aC != 0 {
		D = aF
		E = aC
		goto b
	}
	dv = m.G5
	ba = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < ba {
		goto aB
	}
	dw = m.G5
	*(*int32)(unsafe.Add(a, uint32(dw))) = ba + 1
aB:
	bb = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bb
	D = aF
	E = bb
	goto b
H:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < a5 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = a5 + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ab
	aB = ab
	aC = a4
	goto G
ao:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < a3 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = a3 + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aa
	a4 = aa
	goto H
af:
	bc = C + 7192
	goto ag
ah:
	bd = 2
	goto ai
a:
	cV = m.G1
	Fn8298(m, cV+45491, p, cV+2515)
	a = m.M
	W = 0
	s = q
	t = r
	goto e
s:
	p = 972
	q = 0
	r = f
	goto a
f:
	cT = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cT {
		p = x
		q = y
		r = z
		goto a
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cU
	if cU != 0 {
		p = x
		q = y
		r = z
		goto a
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	p = x
	q = y
	r = z
	goto a
I:
	cL = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cL {
		goto J
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cM
	if cM != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
J:
	cN = 972
	if aR == 0 {
		S = aS
		T = cN
		U = f
		goto m
	}
	O = aR
	P = aS
	Q = cN
	R = f
	goto D
K:
	cE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cE {
		goto L
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cF
	if cF != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
L:
	eB = Fn8433(m)
	a = m.M
	if eB != 0 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cD
	cG = m.G1
	if n != 0 {
		goto aF
	}
	cH = 27538
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cG + cH
	eC = m.G9
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	eE = m.Env.PyErr_Format(m, eD, cG+52812, b+64)
	a = m.M
aE:
	cI = 0
	if n != 0 {
		aR = cI
		aS = cI
		goto I
	}
	cJ = m.G1
	Fn8298(m, cJ+45491, 972, cJ+2515)
	a = m.M
	cK = 0
	W = cK
	s = cK
	t = f
	goto e
M:
	if cp != 0 {
		goto g
	}
	en = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[80])))
	eo = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(eo)+76))
	if cr == 0 {
		goto aH
	}
	ep = m.G17
	eq = m.T0[cr].(func(*base.Module, int32, int32, int32) int32)(m, e, cq, ep)
	a = m.M
	cs = eq
aI:
	if 0 <= cs {
		goto aJ
	}
	p = 975
	q = d
	r = g
	goto a
t:
	co = m.G1
	Fn8298(m, co+45491, 971, co+2515)
	a = m.M
	B = 0
	goto E
aj:
	bg = m.Env.PyErr_Occurred(m)
	a = m.M
	if bg == 0 {
		goto aK
	}
	dE = m.G22
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = m.Env.PyErr_GivenExceptionMatches(m, bg, dF)
	a = m.M
	if dG == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aK:
	bh = Fn8301(m, aG)
	a = m.M
	if bh == 0 {
		goto t
	}
	j = bh
	goto C
ak:
	dK = m.Env.PyObject_GetAttr(m, j, bi)
	a = m.M
	i = dK
	goto al
am:
	bl = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bl {
		goto N
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bm
	if bm != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
N:
	dL = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[79])))
	dM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(dM)+72))
	if bo == 0 {
		goto aL
	}
	dN = m.T0[bo].(func(*base.Module, int32, int32) int32)(m, e, bn)
	a = m.M
	u = dN
aM:
	if u != 0 {
		goto aN
	}
	ae = i
	af = 971
	ag = 0
	goto an
aL:
	dO = m.Env.PyObject_GetAttr(m, e, bn)
	a = m.M
	u = dO
	goto aM
aN:
	dP = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dQ = m.G12
	if dP == dQ {
		goto aO
	}
	G = i
	v = 0
	bt = b + 116
	bu = -2147483646
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dB
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = v
	bv = 0
	f = Fn8283(m, G, bt, bu, bv)
	a = m.M
	if v == bv {
		goto u
	}
	bw = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bw {
		goto u
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bx
	if bx != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
u:
	by = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < by {
		goto O
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bz
	if bz != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
O:
	bA = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bA {
		goto P
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bB
	if bB != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
P:
	if f == 0 {
		goto t
	}
	bC = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[76])))
	aJ = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[81])))
	dS = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, dR, aJ, dS)
	a = m.M
	if H == 0 {
		goto aQ
	}
	bD = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bD {
		k = H
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bD + 1
	k = H
Q:
	dW = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[82])))
	dX = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(dX)+72))
	if bH == 0 {
		goto aR
	}
	dY = m.T0[bH].(func(*base.Module, int32, int32) int32)(m, k, bG)
	a = m.M
	l = dY
aS:
	if l != 0 {
		goto aT
	}
	O = k
	P = 0
	Q = 972
	R = f
	goto D
aO:
	aH = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bp {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bp + 1
aU:
	bq = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bq {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bq + 1
aV:
	br = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < br {
		goto R
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bs
	if bs != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
R:
	G = aH
	v = aI
	bt = b + 112
	bu = 3
	goto aP
aQ:
	bE = m.Env.PyErr_Occurred(m)
	a = m.M
	if bE == 0 {
		goto aW
	}
	dT = m.G22
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = m.Env.PyErr_GivenExceptionMatches(m, bE, dU)
	a = m.M
	if dV == 0 {
		goto s
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aW:
	bF = Fn8301(m, aJ)
	a = m.M
	if bF == 0 {
		goto s
	}
	k = bF
	goto Q
aR:
	dZ = m.Env.PyObject_GetAttr(m, k, bG)
	a = m.M
	l = dZ
	goto aS
aT:
	bI = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bI {
		goto S
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bJ
	if bJ != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
S:
	d0 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	d1 = m.G12
	if d0 == d1 {
		goto aX
	}
	w = 0
	I = l
	bO = b + 112 | 4
	bP = -2147483645
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = w
	bQ = 0
	c = Fn8283(m, I, bO, bP, bQ)
	a = m.M
	if w == bQ {
		goto v
	}
	bR = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bR {
		goto v
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bS
	if bS != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
v:
	bT = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bT {
		goto T
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bU
	if bU != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
T:
	if c == 0 {
		goto s
	}
	bV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d2 = m.G13
	if bV == d2 {
		goto aZ
	}
	d3 = m.G14
	if bV != d3 {
		goto a0
	}
	bW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bW != 2 {
		J = bW
		goto U
	}
	bX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(bX)))
	bY = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bY {
		bZ = bX
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bY + 1
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bZ = d4
a1:
	aM = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if b0 <= 1073741823 {
		b7 = b0
		aP = aM
		b8 = ac
		goto V
	}
	K = aM
	L = ac
W:
	b9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b9 {
		d = K
		g = L
		goto h
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ca
	if ca == 0 {
		cf = K
		cg = c
		ch = L
		goto X
	}
	d = K
	g = L
h:
	ci = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ci {
		goto Y
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cj
	if cj != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
Y:
	ef = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[79])))
	eg = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(eg)+76))
	if cl == 0 {
		goto a2
	}
	eh = m.T0[cl].(func(*base.Module, int32, int32, int32) int32)(m, e, ck, g)
	a = m.M
	cm = eh
a3:
	if 0 <= cm {
		goto a4
	}
	p = 973
	q = d
	r = g
	goto a
aX:
	aK = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bK {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bK + 1
a5:
	bL = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bL {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bL + 1
a6:
	bM = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bM {
		goto Z
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bN
	if bN != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Z:
	w = aL
	I = aK
	bO = b + 112
	bP = 4
	goto aY
X:
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
	d = cf
	g = ch
	goto h
a7:
	cb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cb {
		goto aa
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cc
	if cc != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aa:
	ec = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(ec)+112))
	n = m.T0[aQ].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if n != 0 {
		goto a8
	}
	cD = 0
	goto K
ab:
	x = 972
	y = 0
	z = f
	A = c
	goto f
a0:
	h = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if h != 0 {
		goto a7
	}
	goto ab
V:
	*(*int32)(unsafe.Add(a, uint32(aP))) = b7 + 1
	K = aP
	L = b8
	goto W
a9:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+16))
	b5 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < b5 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = b5 + 1
ba:
	aO = *(*int32)(unsafe.Add(a, uint32(c)+20))
	b6 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741824 <= b6 {
		K = aO
		L = ad
		goto W
	}
	b7 = b6
	aP = aO
	b8 = ad
	goto V
U:
	if J < 3 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	d5 = m.G1
	d6 = m.G9
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d8 = m.Env.PyErr_Format(m, d7, d5+124482, b+32)
	a = m.M
	goto ab
aZ:
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if b1 == 2 {
		goto a9
	}
	J = b1
	goto U
bb:
	aN = 0
	b2 = 972
	if J < aN {
		x = b2
		y = aN
		z = f
		A = c
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = J
	b3 = m.G1
	if J == 1 {
		goto bc
	}
	b4 = 27538
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b3 + b4
	d9 = m.G9
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	eb = m.Env.PyErr_Format(m, ea, b3+52812, b+48)
	a = m.M
	x = b2
	y = aN
	z = f
	A = c
	goto f
bc:
	b4 = 124857
	goto bd
a8:
	N = m.T0[aQ].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if N == 0 {
		cD = 1
		goto K
	}
	ed = m.T0[aQ].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	ee = Fn8437(m, ed, 2)
	a = m.M
	if ee < 0 {
		aR = h
		aS = N
		goto I
	}
	cd = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cd {
		d = N
		g = n
		goto h
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ce
	if ce != 0 {
		d = N
		g = n
		goto h
	}
	cf = N
	cg = h
	ch = n
	goto X
a2:
	ei = m.Env.PyObject_SetAttr(m, e, ck, g)
	a = m.M
	cm = ei
	goto a3
a4:
	ej = m.G18
	if d == ej {
		goto ac
	}
	ek = m.G17
	if d == ek {
		goto ac
	}
	el = m.G5
	if d != el {
		goto be
	}
ac:
	em = m.G18
	cp = base.B2i32(d == em)
	goto M
be:
	cn = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= cn {
		cp = cn
		goto M
	}
	p = 974
	q = d
	r = g
	goto a
g:
	cA = m.G5
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	if cB <= 1073741823 {
		goto bf
	}
	W = cA
	s = d
	t = g
	goto e
aH:
	er = m.G17
	es = m.Env.PyObject_SetAttr(m, e, cq, er)
	a = m.M
	cs = es
	goto aI
aJ:
	et = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[79])))
	eu = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(eu)+72))
	if cu == 0 {
		goto bg
	}
	ev = m.T0[cu].(func(*base.Module, int32, int32) int32)(m, e, ct)
	a = m.M
	o = ev
bh:
	if o != 0 {
		goto bi
	}
	p = 976
	q = d
	r = g
	goto a
bg:
	ew = m.Env.PyObject_GetAttr(m, e, ct)
	a = m.M
	o = ew
	goto bh
bi:
	ex = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[83])))
	ey = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(ey)+76))
	if cw == 0 {
		goto bj
	}
	ez = m.T0[cw].(func(*base.Module, int32, int32, int32) int32)(m, e, cv, o)
	a = m.M
	cx = ez
bk:
	if 0 <= cx {
		goto bl
	}
	x = 976
	y = d
	z = g
	A = o
	goto f
bj:
	eA = m.Env.PyObject_SetAttr(m, e, cv, o)
	a = m.M
	cx = eA
	goto bk
bl:
	cy = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cy {
		goto g
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cz
	if cz != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto g
bf:
	cC = m.G5
	*(*int32)(unsafe.Add(a, uint32(cC))) = cB + 1
	W = cC
	s = d
	t = g
	goto e
aF:
	cH = 124857
	goto aG
}
func Fn8486(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, cj, b, d, ck, c, n, o, p, aR, cl, cm, cn, q, aS, co int32
	var r, aT, cp, s, aU, cq, t, aV, cr, u, aW, cs, v, aX, ct, w int32
	var aY, cu, x, aZ, cv, y, a0, cw, z, a1, cx, A, a2, cy, B, a3 int32
	var cz, C, a4, cA, D, a5, cB, E, a6, cC, F, a7, cD, G, a8, cE int32
	var H, a9, cF, I, ba, cG, J, bb, cH, K, bc, cI, L, bd, cJ, N int32
	var be, cK, O, bf, cL, P, bg, cM, Q, bh, cN, R, bi, cO, S, bj int32
	var cP, T, bk, cQ, U, bl, cR, V, bm, cS, W, bn, cT, X, bo, cU int32
	var Y, bp, cV, Z, bq, br, i, bs, aa, bt, ab, bu, ac, bv, ad, cW int32
	var ae, bw, cX, af, bx, cY, ag, by, cZ, ah, bz, c0, ai, bA, c1, aj int32
	var bB, c2, ak, bC, c3, al, bD, c4, am, bE, c5, an, bF, c6, ao, bG int32
	var c7, ap, bH, c8, aq, bI, c9, ar, bJ, da, as, bK, db, at, bL, dc int32
	var au, bM, dd, av, bN, de, aw, bO, df, ax, bP, dg, ay, bQ, dh, az int32
	var bR, di, aA, bS, dj, aB, bT, dk, aC, bU, dl, aD, bV, dm, aE, bW int32
	var dn, aF, bX, do, aG, bY, dp, aH, bZ, dq, aI, b0, dr, aJ, b1, ds int32
	var aK, b2, dt, aL, b3, b4, j, b5, e, du, b6, b7, dv, dw, dx, aM int32
	var aN, k, b8, b9, ca, cb, cc, cd, f, aO, dy, dz, dA, dB, dC, dD int32
	var dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT int32
	var dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, aP, aQ, l int32
	var ce, cf, cg, ch, ci, g int32
	_ = dx
	h = 0
	cj = m.G0
	b = cj - 336
	m.G0 = b
	base.MemoryFill(m, b+192, h, int32(144))
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == h {
		g = h
		goto a
	}
	ck = m.G1
	base.MemoryCopy(m, b+32, ck+890304, int32(148))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto g
	}
	n = 0
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < n {
		aM = n
		goto h
	}
	if o == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 70389
	du = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = du
	if -1 < l2 {
		goto n
	}
	b6 = e + 7192
o:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b6
	if -1 < l2 {
		goto p
	}
	b7 = e + 27538
q:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b7
	dv = m.G15
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = m.Env.PyErr_Format(m, dw, e+124398, b)
	a = m.M
	aM = 0
h:
	aN = aM
r:
	k = *(*int32)(unsafe.Add(a, uint32(b+192+aN)))
	if k == 0 {
		goto c
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b8 {
		goto c
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b9
	if b9 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
c:
	ca = aN + 4
	if ca != 144 {
		aN = ca
		goto r
	}
	cb = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cb {
		goto j
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cc
	if cc != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	cd = m.G1
	Fn8298(m, cd+70348, 1327, cd+2515)
	a = m.M
	g = h
a:
	m.G0 = b + 336
	return g
d:
	dy = *(*int32)(unsafe.Add(a, uint32(b)+192))
	dz = *(*int32)(unsafe.Add(a, uint32(b)+196))
	dA = *(*int32)(unsafe.Add(a, uint32(b)+200))
	dB = *(*int32)(unsafe.Add(a, uint32(b)+204))
	dC = *(*int32)(unsafe.Add(a, uint32(b)+208))
	dD = *(*int32)(unsafe.Add(a, uint32(b)+212))
	dE = *(*int32)(unsafe.Add(a, uint32(b)+216))
	dF = *(*int32)(unsafe.Add(a, uint32(b)+220))
	dG = *(*int32)(unsafe.Add(a, uint32(b)+224))
	dH = *(*int32)(unsafe.Add(a, uint32(b)+228))
	dI = *(*int32)(unsafe.Add(a, uint32(b)+232))
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+236))
	dK = *(*int32)(unsafe.Add(a, uint32(b)+240))
	dL = *(*int32)(unsafe.Add(a, uint32(b)+244))
	dM = *(*int32)(unsafe.Add(a, uint32(b)+248))
	dN = *(*int32)(unsafe.Add(a, uint32(b)+252))
	dO = *(*int32)(unsafe.Add(a, uint32(b)+256))
	dP = *(*int32)(unsafe.Add(a, uint32(b)+260))
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+264))
	dR = *(*int32)(unsafe.Add(a, uint32(b)+268))
	dS = *(*int32)(unsafe.Add(a, uint32(b)+272))
	dT = *(*int32)(unsafe.Add(a, uint32(b)+276))
	dU = *(*int32)(unsafe.Add(a, uint32(b)+280))
	dV = *(*int32)(unsafe.Add(a, uint32(b)+284))
	dW = *(*int32)(unsafe.Add(a, uint32(b)+288))
	dX = *(*int32)(unsafe.Add(a, uint32(b)+292))
	dY = *(*int32)(unsafe.Add(a, uint32(b)+296))
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+300))
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+304))
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+308))
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+312))
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+316))
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+320))
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+324))
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+328))
	aP = Fn8487(m, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, aO, d)
	a = m.M
	aQ = 0
s:
	l = *(*int32)(unsafe.Add(a, uint32(b+192+aQ)))
	if l == 0 {
		goto e
	}
	ce = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ce {
		goto e
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cf
	if cf != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
e:
	cg = aQ + 4
	if cg != 144 {
		aQ = cg
		goto s
	}
	ch = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ch {
		g = aP
		goto a
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ci
	if ci != 0 {
		g = aP
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	g = aP
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = f
	aO = f
	goto d
g:
	switch l2 {
	case 0:
		goto t
	case 1:
		goto u
	default:
		goto m
	}
i:
	cl = m.G1
	cm = Fn8423(m, l3, l1+l2<<2, b+32, d, b+192, l2, o, cl+70389, 1)
	a = m.M
	if cm < 0 {
		aM = n
		goto h
	}
	cn = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if cn != 0 {
		goto v
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aS {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aS + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = q
v:
	co = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if co != 0 {
		goto x
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aT {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aT + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = r
x:
	cp = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if cp != 0 {
		goto z
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aU {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aU + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = s
z:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if cq != 0 {
		goto B
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aV = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aV {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aV + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = t
B:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if cr != 0 {
		goto D
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aW = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aW {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aW + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = u
D:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if cs != 0 {
		goto F
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aX = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aX {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aX + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = v
F:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if ct != 0 {
		goto H
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aY = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aY {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aY + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = w
H:
	cu = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if cu != 0 {
		goto J
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aZ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aZ {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aZ + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = x
J:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if cv != 0 {
		goto L
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+40))
	a0 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = a0 + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = y
L:
	cw = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if cw != 0 {
		goto N
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+44))
	a1 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a1 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = a1 + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = z
N:
	cx = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if cx != 0 {
		goto P
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+48))
	a2 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a2 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = a2 + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = A
P:
	cy = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if cy != 0 {
		goto R
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+52))
	a3 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a3 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = a3 + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = B
R:
	cz = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if cz != 0 {
		goto T
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+56))
	a4 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a4 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = a4 + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = C
T:
	cA = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if cA != 0 {
		goto V
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+60))
	a5 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a5 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = a5 + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = D
V:
	cB = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if cB != 0 {
		goto X
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+64))
	a6 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a6 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = a6 + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = E
X:
	cC = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if cC != 0 {
		goto Z
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+68))
	a7 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a7 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = a7 + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = F
Z:
	cD = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if cD != 0 {
		goto ab
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+72))
	a8 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a8 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = a8 + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = G
ab:
	cE = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if cE != 0 {
		goto ad
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+76))
	a9 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a9 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = a9 + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = H
ad:
	cF = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if cF != 0 {
		goto af
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+80))
	ba = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ba {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ba + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = I
af:
	cG = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if cG != 0 {
		goto ah
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+84))
	bb = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bb {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bb + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = J
ah:
	cH = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if cH != 0 {
		goto aj
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+88))
	bc = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bc {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bc + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = K
aj:
	cI = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if cI != 0 {
		goto al
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+92))
	bd = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bd {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bd + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = L
al:
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if cJ != 0 {
		goto an
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+96))
	be = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < be {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = be + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = N
an:
	cK = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if cK != 0 {
		goto ap
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+100))
	bf = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bf {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bf + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = O
ap:
	cL = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if cL != 0 {
		goto ar
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+104))
	bg = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bg {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bg + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = P
ar:
	cM = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if cM != 0 {
		goto at
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+108))
	bh = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bh {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = bh + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = Q
at:
	cN = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if cN != 0 {
		goto av
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+112))
	bi = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bi {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bi + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = R
av:
	cO = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if cO != 0 {
		goto ax
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+116))
	bj = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bj {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bj + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = S
ax:
	cP = *(*int32)(unsafe.Add(a, uint32(b)+304))
	if cP != 0 {
		goto az
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+120))
	bk = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bk {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bk + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = T
az:
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+308))
	if cQ != 0 {
		goto aB
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+124))
	bl = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bl {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bl + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = U
aB:
	cR = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if cR != 0 {
		goto aD
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+128))
	bm = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bm {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bm + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = V
aD:
	cS = *(*int32)(unsafe.Add(a, uint32(b)+316))
	if cS != 0 {
		goto aF
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+132))
	bn = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bn {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bn + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = W
aF:
	cT = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if cT != 0 {
		goto aH
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+136))
	bo = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bo {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bo + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = X
aH:
	cU = *(*int32)(unsafe.Add(a, uint32(b)+324))
	if cU != 0 {
		goto aJ
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+140))
	bp = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bp {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bp + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = Y
aJ:
	cV = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if cV != 0 {
		goto aL
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+144))
	bq = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bq {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bq + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = Z
aL:
	br = *(*int32)(unsafe.Add(a, uint32(b)+332))
	if br != 0 {
		aO = br
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+148))
	bs = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bs {
		f = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bs + 1
	f = i
	goto b
l:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	aR = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aR {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aR + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = p
	goto i
f:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ad
	cW = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if cW != 0 {
		goto aO
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bw {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bw + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ae
aO:
	cX = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if cX != 0 {
		goto aQ
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bx = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bx {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bx + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = af
aQ:
	cY = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if cY != 0 {
		goto aS
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+20))
	by = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < by {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = by + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ag
aS:
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if cZ != 0 {
		goto aU
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bz = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bz {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bz + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ah
aU:
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if c0 != 0 {
		goto aW
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bA = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bA {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bA + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = ai
aW:
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if c1 != 0 {
		goto aY
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bB = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bB {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bB + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = aj
aY:
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if c2 != 0 {
		goto a0
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bC = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bC {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bC + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = ak
a0:
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if c3 != 0 {
		goto a2
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bD = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bD {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bD + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = al
a2:
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if c4 != 0 {
		goto a4
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bE = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bE {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bE + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = am
a4:
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if c5 != 0 {
		goto a6
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bF = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bF {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bF + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = an
a6:
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if c6 != 0 {
		goto a8
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bG = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bG {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bG + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = ao
a8:
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if c7 != 0 {
		goto ba
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bH = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bH {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bH + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ap
ba:
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if c8 != 0 {
		goto bc
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bI = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bI {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bI + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = aq
bc:
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if c9 != 0 {
		goto be
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bJ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bJ {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bJ + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ar
be:
	da = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if da != 0 {
		goto bg
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)+68))
	bK = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bK {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bK + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = as
bg:
	db = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if db != 0 {
		goto bi
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+72))
	bL = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bL {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bL + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = at
bi:
	dc = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if dc != 0 {
		goto bk
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+76))
	bM = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bM {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bM + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = au
bk:
	dd = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if dd != 0 {
		goto bm
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+80))
	bN = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bN {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bN + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = av
bm:
	de = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if de != 0 {
		goto bo
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+84))
	bO = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bO {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bO + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = aw
bo:
	df = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if df != 0 {
		goto bq
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)+88))
	bP = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bP {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bP + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = ax
bq:
	dg = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if dg != 0 {
		goto bs
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+92))
	bQ = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bQ {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bQ + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = ay
bs:
	dh = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if dh != 0 {
		goto bu
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+96))
	bR = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bR {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bR + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = az
bu:
	di = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if di != 0 {
		goto bw
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+100))
	bS = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bS {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bS + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = aA
bw:
	dj = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if dj != 0 {
		goto by
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)+104))
	bT = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bT {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bT + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = aB
by:
	dk = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if dk != 0 {
		goto bA
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)+108))
	bU = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bU {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bU + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = aC
bA:
	dl = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if dl != 0 {
		goto bC
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)+112))
	bV = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bV {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bV + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = aD
bC:
	dm = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if dm != 0 {
		goto bE
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)+116))
	bW = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bW {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bW + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = aE
bE:
	dn = *(*int32)(unsafe.Add(a, uint32(b)+304))
	if dn != 0 {
		goto bG
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)+120))
	bX = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bX {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bX + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = aF
bG:
	do = *(*int32)(unsafe.Add(a, uint32(b)+308))
	if do != 0 {
		goto bI
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)+124))
	bY = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bY {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bY + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = aG
bI:
	dp = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if dp != 0 {
		goto bK
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)+128))
	bZ = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bZ {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bZ + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = aH
bK:
	dq = *(*int32)(unsafe.Add(a, uint32(b)+316))
	if dq != 0 {
		goto bM
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)+132))
	b0 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < b0 {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = b0 + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = aI
bM:
	dr = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if dr != 0 {
		goto bO
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+136))
	b1 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < b1 {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = b1 + 1
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = aJ
bO:
	ds = *(*int32)(unsafe.Add(a, uint32(b)+324))
	if ds != 0 {
		goto bQ
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+140))
	b2 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < b2 {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = b2 + 1
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = aK
bQ:
	dt = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if dt != 0 {
		goto bS
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)+144))
	b3 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < b3 {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = b3 + 1
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = aL
bS:
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+332))
	if b4 != 0 {
		aO = b4
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+148))
	b5 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b5 {
		f = j
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = b5 + 1
	f = j
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(ac))) = bv + 1
	ad = ac
	goto f
t:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bu {
		ad = ab
		goto f
	}
	ac = ab
	bv = bu
	goto k
u:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	bt = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bt < 1073741824 {
		ac = aa
		bv = bt
		goto k
	}
	ad = aa
	goto f
n:
	b6 = e + 6718
	goto o
p:
	b7 = e + 124857
	goto q
}
func Fn9293(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dd, b, aX, de, O, aY, ar, aZ, as, a0, df, dg, at, a1, au, a2 int32
	var P, dh, di, dj, dk, dl, a3, av, aw, a4, dm, a5, a6, ax, x, y int32
	var dn, do, dp, dq, a7, a8, a9, n, dr, ay, s, ds, ba, az, bb, aA int32
	var bc, dt, Q, e, f, bd, be, du, aB, dv, D, bf, bg, dw, dx, dy int32
	var aC, o, dz, dA, R, S, bh, bi, bj, bk, z, E, bl, bm, A, bn int32
	var bo, bp, bq, br, T, bs, bt, bu, bv, bw, bx, U, by, bz, bA, V int32
	var bB, bC, aD, F, dB, t, p, dC, bD, dD, dE, dF, dG, dH, aE, bE int32
	var aF, bF, dI, bG, aG, bH, dJ, dK, aH, dL, W, bI, X, bJ, bK, bL int32
	var Y, bM, bN, bO, bP, bQ, bR, G, dM, aI, u, dN, bS, aJ, bT, Z int32
	var bU, bV, bW, bX, aK, bY, bZ, b0, aL, b1, b2, aM, b3, dO, aN, j int32
	var k, b4, b5, dP, aO, dQ, H, b6, b7, dR, dS, dT, aP, q, dU, dV int32
	var aa, ab, b8, b9, ca, cb, B, I, cc, cd, C, ce, cf, cg, ch, ci int32
	var ac, cj, ck, cl, cm, cn, co, ad, cp, cq, l, ae, cr, cs, ct, cu int32
	var dW, af, v, r, dX, cv, dY, dZ, d0, d1, d2, aQ, cw, aR, cx, d3 int32
	var cy, aS, cz, d4, d5, aT, ag, d6, aU, d7, J, cA, cB, d8, d9, ea int32
	var cC, g, eb, cD, ec, cE, aV, ed, ee, cF, ef, eg, eh, ei, cG, K int32
	var cH, cI, ah, aW, cJ, cK, c, d, cL, ai, cM, cN, cO, cP, cQ, cR int32
	var cS, cT, cU, i, w, aj, cV, cW, ak, cX, cY, al, cZ, c0, c1, c2 int32
	var c3, h, am, c4, c5, an, c6, c7, L, ao, ej, ek, el, ap, c8, c9 int32
	var aq, da, db, dc, N int32
	var em int64
	_, _ = dj, el
	dd = m.G0
	b = dd - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	aX = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = de
	em = *(*int64)(unsafe.Add(a, uint32(aX)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = em
	if l3 == 0 {
		goto K
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if O < 0 {
		goto g
	}
	if O == 0 {
		goto K
	}
	aY = l1 + l2<<2
	switch l2 {
	case 0:
		goto Z
	case 1:
		goto L
	case 2:
		goto aa
	default:
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = P + 86903
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = P + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = P + 27538
	dh = m.G15
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = m.Env.PyErr_Format(m, di, P+124398, b)
	a = m.M
h:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aq == 0 {
		goto n
	}
	da = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < da {
		goto n
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = db
	if db != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
n:
	dc = m.G1
	Fn9125(m, dc+86627, 1227, dc+2093)
	a = m.M
	N = 0
i:
	m.G0 = b + 96
	return N
g:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ap == 0 {
		goto h
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < c8 {
		goto h
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = c9
	if c9 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	goto h
f:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ao = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ao + 86903
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ao + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ao + 27538
	ej = m.G15
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	el = m.Env.PyErr_Format(m, ek, ao+124398, b+32)
	a = m.M
	goto g
ac:
	L = x + 2
	goto f
ad:
	L = x + 3
	goto f
j:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	a9 = b + 60
	n = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dr = *(*int32)(unsafe.Add(a, uint32(n)+92))
	ay = dr
ae:
	s = *(*int32)(unsafe.Add(a, uint32(ay)))
	if s == 0 {
		goto af
	}
	ds = m.G5
	if s != ds {
		goto ag
	}
af:
	ba = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	if ba != 0 {
		ay = ba
		goto ae
	}
	az = 0
	Q = az
	e = az
	f = az
ah:
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bd
	be = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[86])))
	aB = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[87])))
	dv = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, du, aB, dv)
	a = m.M
	if D == bd {
		goto ai
	}
	bf = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bf {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bf + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = D
	o = D
ak:
	dz = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dA = m.G12
	if dz == dA {
		goto al
	}
	z = 0
	E = o
	bl = -2147483647
	bm = a9
am:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = z
	A = Fn9118(m, E, bm, bl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = A
	if z == 0 {
		goto o
	}
	bn = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bn {
		goto o
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bo
	if bo != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	bp = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bp {
		goto M
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bq
	if bq != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
M:
	if A == 0 {
		goto an
	}
	br = *(*int32)(unsafe.Add(a, uint32(n)+92))
	T = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(br))) = Q
	if T == 0 {
		goto p
	}
	bs = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bs {
		goto p
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bt
	if bt != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
p:
	if f == 0 {
		goto q
	}
	bu = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bu {
		goto q
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bv
	if bv != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	if e == 0 {
		h = A
		goto b
	}
	bw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bw {
		h = A
		goto b
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bx
	if bx != 0 {
		h = A
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	h = A
b:
	am = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if am == 0 {
		goto r
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < c4 {
		goto r
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = c5
	if c5 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
r:
	an = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if an == 0 {
		N = h
		goto i
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < c6 {
		N = h
		goto i
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = c7
	if c7 != 0 {
		N = h
		goto i
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	N = h
	goto i
N:
	a3 = (2 - l2) & 3
	if a3 == 0 {
		ax = l2
		goto ao
	}
	av = l2
	aw = b + 72 + l2<<2
	a4 = a3
ap:
	dm = *(*int32)(unsafe.Add(a, uint32(aw)))
	if dm == 0 {
		L = av
		goto f
	}
	a5 = av + 1
	a6 = a4 + -1
	if a6 != 0 {
		av = a5
		aw = aw + 4
		a4 = a6
		goto ap
	}
	ax = a5
ao:
	if uint32(l2+1) < 3 {
		goto j
	}
	x = ax
	y = b + 72 + ax<<2
aq:
	dn = *(*int32)(unsafe.Add(a, uint32(y)))
	if dn == 0 {
		L = x
		goto f
	}
	do = *(*int32)(unsafe.Add(a, uint32(y+4)))
	if do != 0 {
		goto ar
	}
	L = x + 1
	goto f
Z:
	dk = m.G1
	dl = Fn9182(m, l3, aY, b+56, b+72, l2, O, dk+86903)
	a = m.M
	if dl < 0 {
		goto g
	}
	goto N
K:
	if l2 != 2 {
		goto ab
	}
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	a1 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < a1 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = a1 + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = at
	au = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < a2 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = a2 + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = au
	goto j
L:
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	a0 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < a0 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = a0 + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = as
	df = m.G1
	dg = Fn9182(m, l3, aY, b+56, b+72, l2, O, df+86903)
	a = m.M
	if dg < 0 {
		goto g
	}
	if 1 < uint32(l2) {
		goto j
	}
	goto N
aa:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aZ {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aZ + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ar
	goto L
ar:
	dp = *(*int32)(unsafe.Add(a, uint32(y+8)))
	if dp == 0 {
		goto ac
	}
	dq = *(*int32)(unsafe.Add(a, uint32(y+12)))
	if dq == 0 {
		goto ad
	}
	a7 = x + 4
	if a7 != 2 {
		x = a7
		y = y + 16
		goto aq
	}
	goto j
ag:
	bb = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bb {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bb + 1
aw:
	aA = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bc {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bc + 1
ax:
	dt = m.Env.PyException_GetTraceback(m, s)
	a = m.M
	Q = s
	e = dt
	f = aA
	goto ah
d:
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bA
	V = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if V == bA {
		goto s
	}
	bB = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bB {
		goto s
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bC
	if bC != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
s:
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aD
	F = *(*int32)(unsafe.Add(a, uint32(n)+88))
	dB = m.G9
	if F == aD {
		goto k
	}
	t = *(*int32)(unsafe.Add(a, uint32(F)+4))
	p = *(*int32)(unsafe.Add(a, uint32(dB)))
	if t != p {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(n)+88)) = 0
	X = F
az:
	bJ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bJ {
		goto t
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bK
	if bK != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
t:
	bL = *(*int32)(unsafe.Add(a, uint32(n)+92))
	Y = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = Q
	if Y == 0 {
		goto u
	}
	bM = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bM {
		goto u
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bN
	if bN != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
u:
	if f == 0 {
		goto v
	}
	bO = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bO {
		goto v
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bP
	if bP != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	if e == 0 {
		goto w
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bQ {
		goto w
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bR
	if bR != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	G = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dM = *(*int32)(unsafe.Add(a, uint32(G)+92))
	aI = dM
aA:
	u = *(*int32)(unsafe.Add(a, uint32(aI)))
	if u == 0 {
		goto aB
	}
	dN = m.G5
	if u != dN {
		goto aC
	}
aB:
	bS = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	if bS != 0 {
		aI = bS
		goto aA
	}
	aJ = 0
	aN = aJ
	j = aJ
	k = aJ
aD:
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b4
	b5 = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[86])))
	aO = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[88])))
	dQ = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, dP, aO, dQ)
	a = m.M
	if H == b4 {
		goto aE
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < b6 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = b6 + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = H
	q = H
aG:
	dU = *(*int32)(unsafe.Add(a, uint32(q)+4))
	dV = m.G12
	if dU == dV {
		goto aH
	}
	B = 0
	I = q
	cc = -2147483647
	cd = a9
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B
	C = Fn9118(m, I, cd, cc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = C
	if B == 0 {
		goto x
	}
	ce = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ce {
		goto x
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cf
	if cf != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	cg = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cg {
		goto O
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ch
	if ch != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
O:
	if C == 0 {
		goto aJ
	}
	ci = *(*int32)(unsafe.Add(a, uint32(G)+92))
	ac = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = aN
	if ac == 0 {
		goto y
	}
	cj = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cj {
		goto y
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ck
	if ck != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
y:
	if k == 0 {
		goto z
	}
	cl = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cl {
		goto z
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cm
	if cm != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
z:
	if j == 0 {
		h = C
		goto b
	}
	cn = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cn {
		h = C
		goto b
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = co
	if co != 0 {
		h = C
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	h = C
	goto b
ai:
	bg = m.Env.PyErr_Occurred(m)
	a = m.M
	if bg == 0 {
		goto aK
	}
	dw = m.G22
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = m.Env.PyErr_GivenExceptionMatches(m, bg, dx)
	a = m.M
	if dy == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aK:
	aC = Fn9128(m, aB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aC
	if aC == 0 {
		goto d
	}
	o = aC
	goto ak
al:
	R = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = R
	S = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bh {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bh + 1
aL:
	bi = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bi {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bi + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = S
	bj = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bj {
		goto P
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bk
	if bk != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
P:
	z = R
	E = S
	bl = 2
	bm = b + 56
	goto am
an:
	U = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if U == 0 {
		goto d
	}
	by = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < by {
		goto d
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bz
	if bz != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	goto d
c:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aj == 0 {
		goto A
	}
	cV = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cV {
		goto A
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cW
	if cW != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
A:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ak == 0 {
		goto B
	}
	cX = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cX {
		goto B
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cY
	if cY != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
B:
	al = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if al == 0 {
		goto C
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cZ {
		goto C
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = c0
	if c0 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
C:
	if i == 0 {
		goto D
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < c1 {
		goto D
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = c2
	if c2 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
D:
	c3 = m.G1
	Fn9125(m, c3+86627, w, c3+2093)
	a = m.M
	h = 0
	goto b
Q:
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
	i = cS
	w = cU
	goto c
aC:
	b2 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b2 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = b2 + 1
aN:
	aM = *(*int32)(unsafe.Add(a, uint32(u)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < b3 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = b3 + 1
aO:
	dO = m.Env.PyException_GetTraceback(m, u)
	a = m.M
	aN = u
	j = dO
	k = aM
	goto aD
k:
	bT = *(*int32)(unsafe.Add(a, uint32(n)+92))
	Z = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = Q
	if Z == 0 {
		goto E
	}
	bU = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bU {
		goto E
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bV
	if bV != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
E:
	if f == 0 {
		goto F
	}
	bW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bW {
		goto F
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bX
	if bX != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
F:
	aK = 0
	bY = 1230
	if e == aK {
		i = aK
		w = bY
		goto c
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bZ {
		i = aK
		w = bY
		goto c
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b0
	aL = 0
	b1 = 1230
	if b0 == aL {
		cS = aL
		cT = e
		cU = b1
		goto Q
	}
	i = aL
	w = b1
	goto c
ay:
	dC = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(dC)+84))
	if bD&67108864 == 0 {
		goto aP
	}
	dD = Fn9276(m, t, p)
	a = m.M
	aH = dD
R:
	if aH == 0 {
		goto k
	}
	dL = *(*int32)(unsafe.Add(a, uint32(n)+88))
	W = dL
S:
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(n)+88)) = bI
	if W == bI {
		goto t
	}
	X = W
	goto az
aP:
	dE = *(*int32)(unsafe.Add(a, uint32(t)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)+84))
	if -1 < dF {
		goto l
	}
	if -1 < bD {
		goto l
	}
	dG = *(*int32)(unsafe.Add(a, uint32(t)+84))
	if dG&1073741824 == 0 {
		goto l
	}
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(p)+87)))
	if dH&64 == 0 {
		goto l
	}
	aE = *(*int32)(unsafe.Add(a, uint32(t)+172))
	if aE == 0 {
		goto aQ
	}
	bE = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	if bE < 1 {
		goto k
	}
	aF = aE + 16
	bF = bE
aR:
	dI = *(*int32)(unsafe.Add(a, uint32(aF)))
	if dI == p {
		W = F
		goto S
	}
	bG = bF + -1
	if bG == 0 {
		goto k
	}
	aF = aF + 4
	bF = bG
	goto aR
l:
	dK = m.Env.PyErr_GivenExceptionMatches(m, t, p)
	a = m.M
	aH = dK
	goto R
aQ:
	aG = t
aS:
	if aG == 0 {
		goto aT
	}
	bH = *(*int32)(unsafe.Add(a, uint32(aG)+128))
	if bH != p {
		aG = bH
		goto aS
	}
	W = F
	goto S
aT:
	dJ = m.G24
	aH = base.B2i32(p == dJ)
	goto R
e:
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l
	ae = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ae == l {
		goto G
	}
	cr = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cr {
		goto G
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cs
	if cs != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
G:
	ct = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(G)+88))
	dW = m.G9
	af = 1235
	if cu == ct {
		c = l
		d = af
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	r = *(*int32)(unsafe.Add(a, uint32(dW)))
	if v == r {
		goto H
	}
	dX = *(*int32)(unsafe.Add(a, uint32(r)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(dX)+84))
	if cv&67108864 == 0 {
		goto aU
	}
	dY = Fn9276(m, v, r)
	a = m.M
	aT = dY
T:
	if aT == 0 {
		c = l
		d = af
		goto a
	}
H:
	ag = m.G1
	Fn9125(m, ag+86627, 1235, ag+2093)
	a = m.M
	Fn9277(m, G, b+92, b+88, b+84)
	a = m.M
	d6 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[86])))
	aU = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[89])))
	d7 = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, d6, aU, d7)
	a = m.M
	if J == 0 {
		goto aV
	}
	cA = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cA {
		g = J
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = cA + 1
	g = J
U:
	eb = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[90])))
	ec = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(ec)+64))
	if cE == 0 {
		goto aW
	}
	aV = 1237
	ed = m.G1
	ee = m.Env.Py_EnterRecursiveCall(m, ed+12755)
	a = m.M
	if ee == 0 {
		goto aX
	}
	c = g
	d = aV
a:
	cL = *(*int32)(unsafe.Add(a, uint32(G)+92))
	ai = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = aN
	if ai == 0 {
		goto I
	}
	cM = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cM {
		goto I
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cN
	if cN != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
I:
	if k == 0 {
		goto J
	}
	cO = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cO {
		goto J
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cP
	if cP != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
J:
	if j == 0 {
		i = c
		w = d
		goto c
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cQ {
		i = c
		w = d
		goto c
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cR
	if cR != 0 {
		i = c
		w = d
		goto c
	}
	cS = c
	cT = j
	cU = d
	goto Q
aE:
	b7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b7 == 0 {
		goto aY
	}
	dR = m.G22
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	dT = m.Env.PyErr_GivenExceptionMatches(m, b7, dS)
	a = m.M
	if dT == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aY:
	aP = Fn9128(m, aO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aP
	if aP == 0 {
		goto e
	}
	q = aP
	goto aG
aH:
	aa = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(q)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < b8 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = b8 + 1
aZ:
	b9 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < b9 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = b9 + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ab
	ca = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ca {
		goto V
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cb
	if cb != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
V:
	B = aa
	I = ab
	cc = 2
	cd = b + 56
	goto aI
aJ:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ad == 0 {
		goto e
	}
	cp = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cp {
		goto e
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cq
	if cq != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	goto e
aU:
	dZ = *(*int32)(unsafe.Add(a, uint32(v)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)+84))
	if -1 < d0 {
		goto m
	}
	if -1 < cv {
		goto m
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(v)+84))
	if d1&1073741824 == 0 {
		goto m
	}
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if d2&64 == 0 {
		goto m
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(v)+172))
	if aQ == 0 {
		goto a1
	}
	cw = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	if cw < 1 {
		c = l
		d = af
		goto a
	}
	aR = aQ + 16
	cx = cw
a2:
	d3 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if d3 == r {
		goto H
	}
	cy = cx + -1
	if cy == 0 {
		c = l
		d = af
		goto a
	}
	aR = aR + 4
	cx = cy
	goto a2
m:
	d5 = m.Env.PyErr_GivenExceptionMatches(m, v, r)
	a = m.M
	aT = d5
	goto T
a1:
	aS = v
a3:
	if aS == 0 {
		goto a4
	}
	cz = *(*int32)(unsafe.Add(a, uint32(aS)+128))
	if cz != r {
		aS = cz
		goto a3
	}
	goto H
a4:
	d4 = m.G24
	aT = base.B2i32(r == d4)
	goto T
aV:
	cB = m.Env.PyErr_Occurred(m)
	a = m.M
	if cB == 0 {
		goto W
	}
	d8 = m.G22
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = m.Env.PyErr_GivenExceptionMatches(m, cB, d9)
	a = m.M
	if ea != 0 {
		goto a5
	}
	c = l
	d = 1237
	goto a
W:
	cC = Fn9128(m, aU)
	a = m.M
	if cC != 0 {
		g = cC
		goto U
	}
	c = l
	d = 1237
	goto a
a5:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto W
X:
	cH = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cH {
		goto Y
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cI
	if cI != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
Y:
	ah = 0
	Fn9194(m, K, ah)
	a = m.M
	aW = 1237
	cJ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cJ {
		c = ah
		d = aW
		goto a
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cK
	if cK != 0 {
		c = ah
		d = aW
		goto a
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	c = ah
	d = aW
	goto a
aW:
	cG = m.Env.PyObject_Call(m, g, cD, int32(0))
	a = m.M
	if cG != 0 {
		K = cG
		goto X
	}
	c = g
	d = 1237
	goto a
aX:
	cF = m.T0[cE].(func(*base.Module, int32, int32, int32) int32)(m, g, cD, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cF != 0 {
		K = cF
		goto X
	}
	ef = m.Env.PyErr_Occurred(m)
	a = m.M
	if ef != 0 {
		c = g
		d = aV
		goto a
	}
	eg = m.G1
	eh = m.G20
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	m.Env.PyErr_SetString(m, ei, eg+51292)
	a = m.M
	c = g
	d = aV
	goto a
}
func Fn9297(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dd, b, aX, de, O, aY, ar, aZ, as, a0, df, dg, at, a1, au, a2 int32
	var P, dh, di, dj, dk, dl, a3, av, aw, a4, dm, a5, a6, ax, x, y int32
	var dn, do, dp, dq, a7, a8, a9, n, dr, ay, s, ds, ba, az, bb, aA int32
	var bc, dt, Q, e, f, bd, be, du, aB, dv, D, bf, bg, dw, dx, dy int32
	var aC, o, dz, dA, R, S, bh, bi, bj, bk, z, E, bl, bm, A, bn int32
	var bo, bp, bq, br, T, bs, bt, bu, bv, bw, bx, U, by, bz, bA, V int32
	var bB, bC, aD, F, dB, t, p, dC, bD, dD, dE, dF, dG, dH, aE, bE int32
	var aF, bF, dI, bG, aG, bH, dJ, dK, aH, dL, W, bI, X, bJ, bK, bL int32
	var Y, bM, bN, bO, bP, bQ, bR, G, dM, aI, u, dN, bS, aJ, bT, Z int32
	var bU, bV, bW, bX, aK, bY, bZ, b0, aL, b1, b2, aM, b3, dO, aN, j int32
	var k, b4, b5, dP, aO, dQ, H, b6, b7, dR, dS, dT, aP, q, dU, dV int32
	var aa, ab, b8, b9, ca, cb, B, I, cc, cd, C, ce, cf, cg, ch, ci int32
	var ac, cj, ck, cl, cm, cn, co, ad, cp, cq, l, ae, cr, cs, ct, cu int32
	var dW, af, v, r, dX, cv, dY, dZ, d0, d1, d2, aQ, cw, aR, cx, d3 int32
	var cy, aS, cz, d4, d5, aT, ag, d6, aU, d7, J, cA, cB, d8, d9, ea int32
	var cC, g, eb, cD, ec, cE, aV, ed, ee, cF, ef, eg, eh, ei, cG, K int32
	var cH, cI, ah, aW, cJ, cK, c, d, cL, ai, cM, cN, cO, cP, cQ, cR int32
	var cS, cT, cU, i, w, aj, cV, cW, ak, cX, cY, al, cZ, c0, c1, c2 int32
	var c3, h, am, c4, c5, an, c6, c7, L, ao, ej, ek, el, ap, c8, c9 int32
	var aq, da, db, dc, N int32
	var em int64
	_, _ = dj, el
	dd = m.G0
	b = dd - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	aX = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = de
	em = *(*int64)(unsafe.Add(a, uint32(aX)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = em
	if l3 == 0 {
		goto K
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if O < 0 {
		goto g
	}
	if O == 0 {
		goto K
	}
	aY = l1 + l2<<2
	switch l2 {
	case 0:
		goto Z
	case 1:
		goto L
	case 2:
		goto aa
	default:
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = P + 86903
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = P + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = P + 27538
	dh = m.G15
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = m.Env.PyErr_Format(m, di, P+124398, b)
	a = m.M
h:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aq == 0 {
		goto n
	}
	da = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < da {
		goto n
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = db
	if db != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
n:
	dc = m.G1
	Fn9125(m, dc+86869, 1266, dc+2093)
	a = m.M
	N = 0
i:
	m.G0 = b + 96
	return N
g:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ap == 0 {
		goto h
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < c8 {
		goto h
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = c9
	if c9 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	goto h
f:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ao = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ao + 86903
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ao + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ao + 27538
	ej = m.G15
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	el = m.Env.PyErr_Format(m, ek, ao+124398, b+32)
	a = m.M
	goto g
ac:
	L = x + 2
	goto f
ad:
	L = x + 3
	goto f
j:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	a9 = b + 60
	n = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dr = *(*int32)(unsafe.Add(a, uint32(n)+92))
	ay = dr
ae:
	s = *(*int32)(unsafe.Add(a, uint32(ay)))
	if s == 0 {
		goto af
	}
	ds = m.G5
	if s != ds {
		goto ag
	}
af:
	ba = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	if ba != 0 {
		ay = ba
		goto ae
	}
	az = 0
	Q = az
	e = az
	f = az
ah:
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bd
	be = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[86])))
	aB = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[91])))
	dv = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, du, aB, dv)
	a = m.M
	if D == bd {
		goto ai
	}
	bf = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bf {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bf + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = D
	o = D
ak:
	dz = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dA = m.G12
	if dz == dA {
		goto al
	}
	z = 0
	E = o
	bl = -2147483647
	bm = a9
am:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = z
	A = Fn9118(m, E, bm, bl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = A
	if z == 0 {
		goto o
	}
	bn = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bn {
		goto o
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bo
	if bo != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	bp = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bp {
		goto M
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bq
	if bq != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
M:
	if A == 0 {
		goto an
	}
	br = *(*int32)(unsafe.Add(a, uint32(n)+92))
	T = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(br))) = Q
	if T == 0 {
		goto p
	}
	bs = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bs {
		goto p
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bt
	if bt != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
p:
	if f == 0 {
		goto q
	}
	bu = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bu {
		goto q
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bv
	if bv != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	if e == 0 {
		h = A
		goto b
	}
	bw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bw {
		h = A
		goto b
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bx
	if bx != 0 {
		h = A
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	h = A
b:
	am = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if am == 0 {
		goto r
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < c4 {
		goto r
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = c5
	if c5 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
r:
	an = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if an == 0 {
		N = h
		goto i
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < c6 {
		N = h
		goto i
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = c7
	if c7 != 0 {
		N = h
		goto i
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	N = h
	goto i
N:
	a3 = (2 - l2) & 3
	if a3 == 0 {
		ax = l2
		goto ao
	}
	av = l2
	aw = b + 72 + l2<<2
	a4 = a3
ap:
	dm = *(*int32)(unsafe.Add(a, uint32(aw)))
	if dm == 0 {
		L = av
		goto f
	}
	a5 = av + 1
	a6 = a4 + -1
	if a6 != 0 {
		av = a5
		aw = aw + 4
		a4 = a6
		goto ap
	}
	ax = a5
ao:
	if uint32(l2+1) < 3 {
		goto j
	}
	x = ax
	y = b + 72 + ax<<2
aq:
	dn = *(*int32)(unsafe.Add(a, uint32(y)))
	if dn == 0 {
		L = x
		goto f
	}
	do = *(*int32)(unsafe.Add(a, uint32(y+4)))
	if do != 0 {
		goto ar
	}
	L = x + 1
	goto f
Z:
	dk = m.G1
	dl = Fn9182(m, l3, aY, b+56, b+72, l2, O, dk+86903)
	a = m.M
	if dl < 0 {
		goto g
	}
	goto N
K:
	if l2 != 2 {
		goto ab
	}
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	a1 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < a1 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = a1 + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = at
	au = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < a2 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = a2 + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = au
	goto j
L:
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	a0 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < a0 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = a0 + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = as
	df = m.G1
	dg = Fn9182(m, l3, aY, b+56, b+72, l2, O, df+86903)
	a = m.M
	if dg < 0 {
		goto g
	}
	if 1 < uint32(l2) {
		goto j
	}
	goto N
aa:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aZ {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aZ + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ar
	goto L
ar:
	dp = *(*int32)(unsafe.Add(a, uint32(y+8)))
	if dp == 0 {
		goto ac
	}
	dq = *(*int32)(unsafe.Add(a, uint32(y+12)))
	if dq == 0 {
		goto ad
	}
	a7 = x + 4
	if a7 != 2 {
		x = a7
		y = y + 16
		goto aq
	}
	goto j
ag:
	bb = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bb {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bb + 1
aw:
	aA = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bc {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bc + 1
ax:
	dt = m.Env.PyException_GetTraceback(m, s)
	a = m.M
	Q = s
	e = dt
	f = aA
	goto ah
d:
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bA
	V = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if V == bA {
		goto s
	}
	bB = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bB {
		goto s
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bC
	if bC != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
s:
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aD
	F = *(*int32)(unsafe.Add(a, uint32(n)+88))
	dB = m.G9
	if F == aD {
		goto k
	}
	t = *(*int32)(unsafe.Add(a, uint32(F)+4))
	p = *(*int32)(unsafe.Add(a, uint32(dB)))
	if t != p {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(n)+88)) = 0
	X = F
az:
	bJ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bJ {
		goto t
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bK
	if bK != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
t:
	bL = *(*int32)(unsafe.Add(a, uint32(n)+92))
	Y = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = Q
	if Y == 0 {
		goto u
	}
	bM = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bM {
		goto u
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bN
	if bN != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
u:
	if f == 0 {
		goto v
	}
	bO = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bO {
		goto v
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bP
	if bP != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	if e == 0 {
		goto w
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bQ {
		goto w
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bR
	if bR != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	G = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dM = *(*int32)(unsafe.Add(a, uint32(G)+92))
	aI = dM
aA:
	u = *(*int32)(unsafe.Add(a, uint32(aI)))
	if u == 0 {
		goto aB
	}
	dN = m.G5
	if u != dN {
		goto aC
	}
aB:
	bS = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	if bS != 0 {
		aI = bS
		goto aA
	}
	aJ = 0
	aN = aJ
	j = aJ
	k = aJ
aD:
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b4
	b5 = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[86])))
	aO = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[92])))
	dQ = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, dP, aO, dQ)
	a = m.M
	if H == b4 {
		goto aE
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < b6 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = b6 + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = H
	q = H
aG:
	dU = *(*int32)(unsafe.Add(a, uint32(q)+4))
	dV = m.G12
	if dU == dV {
		goto aH
	}
	B = 0
	I = q
	cc = -2147483647
	cd = a9
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B
	C = Fn9118(m, I, cd, cc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = C
	if B == 0 {
		goto x
	}
	ce = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ce {
		goto x
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cf
	if cf != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	cg = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cg {
		goto O
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ch
	if ch != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
O:
	if C == 0 {
		goto aJ
	}
	ci = *(*int32)(unsafe.Add(a, uint32(G)+92))
	ac = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = aN
	if ac == 0 {
		goto y
	}
	cj = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cj {
		goto y
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ck
	if ck != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
y:
	if k == 0 {
		goto z
	}
	cl = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cl {
		goto z
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cm
	if cm != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
z:
	if j == 0 {
		h = C
		goto b
	}
	cn = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cn {
		h = C
		goto b
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = co
	if co != 0 {
		h = C
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	h = C
	goto b
ai:
	bg = m.Env.PyErr_Occurred(m)
	a = m.M
	if bg == 0 {
		goto aK
	}
	dw = m.G22
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = m.Env.PyErr_GivenExceptionMatches(m, bg, dx)
	a = m.M
	if dy == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aK:
	aC = Fn9128(m, aB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aC
	if aC == 0 {
		goto d
	}
	o = aC
	goto ak
al:
	R = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = R
	S = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bh {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bh + 1
aL:
	bi = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bi {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bi + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = S
	bj = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bj {
		goto P
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bk
	if bk != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
P:
	z = R
	E = S
	bl = 2
	bm = b + 56
	goto am
an:
	U = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if U == 0 {
		goto d
	}
	by = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < by {
		goto d
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bz
	if bz != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	goto d
c:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aj == 0 {
		goto A
	}
	cV = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cV {
		goto A
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cW
	if cW != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
A:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ak == 0 {
		goto B
	}
	cX = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cX {
		goto B
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cY
	if cY != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
B:
	al = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if al == 0 {
		goto C
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cZ {
		goto C
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = c0
	if c0 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
C:
	if i == 0 {
		goto D
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < c1 {
		goto D
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = c2
	if c2 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
D:
	c3 = m.G1
	Fn9125(m, c3+86869, w, c3+2093)
	a = m.M
	h = 0
	goto b
Q:
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
	i = cS
	w = cU
	goto c
aC:
	b2 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b2 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = b2 + 1
aN:
	aM = *(*int32)(unsafe.Add(a, uint32(u)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < b3 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = b3 + 1
aO:
	dO = m.Env.PyException_GetTraceback(m, u)
	a = m.M
	aN = u
	j = dO
	k = aM
	goto aD
k:
	bT = *(*int32)(unsafe.Add(a, uint32(n)+92))
	Z = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = Q
	if Z == 0 {
		goto E
	}
	bU = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bU {
		goto E
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bV
	if bV != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
E:
	if f == 0 {
		goto F
	}
	bW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bW {
		goto F
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bX
	if bX != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
F:
	aK = 0
	bY = 1269
	if e == aK {
		i = aK
		w = bY
		goto c
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bZ {
		i = aK
		w = bY
		goto c
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b0
	aL = 0
	b1 = 1269
	if b0 == aL {
		cS = aL
		cT = e
		cU = b1
		goto Q
	}
	i = aL
	w = b1
	goto c
ay:
	dC = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(dC)+84))
	if bD&67108864 == 0 {
		goto aP
	}
	dD = Fn9276(m, t, p)
	a = m.M
	aH = dD
R:
	if aH == 0 {
		goto k
	}
	dL = *(*int32)(unsafe.Add(a, uint32(n)+88))
	W = dL
S:
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(n)+88)) = bI
	if W == bI {
		goto t
	}
	X = W
	goto az
aP:
	dE = *(*int32)(unsafe.Add(a, uint32(t)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)+84))
	if -1 < dF {
		goto l
	}
	if -1 < bD {
		goto l
	}
	dG = *(*int32)(unsafe.Add(a, uint32(t)+84))
	if dG&1073741824 == 0 {
		goto l
	}
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(p)+87)))
	if dH&64 == 0 {
		goto l
	}
	aE = *(*int32)(unsafe.Add(a, uint32(t)+172))
	if aE == 0 {
		goto aQ
	}
	bE = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	if bE < 1 {
		goto k
	}
	aF = aE + 16
	bF = bE
aR:
	dI = *(*int32)(unsafe.Add(a, uint32(aF)))
	if dI == p {
		W = F
		goto S
	}
	bG = bF + -1
	if bG == 0 {
		goto k
	}
	aF = aF + 4
	bF = bG
	goto aR
l:
	dK = m.Env.PyErr_GivenExceptionMatches(m, t, p)
	a = m.M
	aH = dK
	goto R
aQ:
	aG = t
aS:
	if aG == 0 {
		goto aT
	}
	bH = *(*int32)(unsafe.Add(a, uint32(aG)+128))
	if bH != p {
		aG = bH
		goto aS
	}
	W = F
	goto S
aT:
	dJ = m.G24
	aH = base.B2i32(p == dJ)
	goto R
e:
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l
	ae = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ae == l {
		goto G
	}
	cr = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cr {
		goto G
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cs
	if cs != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
G:
	ct = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(G)+88))
	dW = m.G9
	af = 1274
	if cu == ct {
		c = l
		d = af
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	r = *(*int32)(unsafe.Add(a, uint32(dW)))
	if v == r {
		goto H
	}
	dX = *(*int32)(unsafe.Add(a, uint32(r)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(dX)+84))
	if cv&67108864 == 0 {
		goto aU
	}
	dY = Fn9276(m, v, r)
	a = m.M
	aT = dY
T:
	if aT == 0 {
		c = l
		d = af
		goto a
	}
H:
	ag = m.G1
	Fn9125(m, ag+86869, 1274, ag+2093)
	a = m.M
	Fn9277(m, G, b+92, b+88, b+84)
	a = m.M
	d6 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[86])))
	aU = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[89])))
	d7 = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, d6, aU, d7)
	a = m.M
	if J == 0 {
		goto aV
	}
	cA = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cA {
		g = J
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = cA + 1
	g = J
U:
	eb = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[93])))
	ec = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(ec)+64))
	if cE == 0 {
		goto aW
	}
	aV = 1276
	ed = m.G1
	ee = m.Env.Py_EnterRecursiveCall(m, ed+12755)
	a = m.M
	if ee == 0 {
		goto aX
	}
	c = g
	d = aV
a:
	cL = *(*int32)(unsafe.Add(a, uint32(G)+92))
	ai = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = aN
	if ai == 0 {
		goto I
	}
	cM = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cM {
		goto I
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cN
	if cN != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
I:
	if k == 0 {
		goto J
	}
	cO = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cO {
		goto J
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cP
	if cP != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
J:
	if j == 0 {
		i = c
		w = d
		goto c
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cQ {
		i = c
		w = d
		goto c
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cR
	if cR != 0 {
		i = c
		w = d
		goto c
	}
	cS = c
	cT = j
	cU = d
	goto Q
aE:
	b7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b7 == 0 {
		goto aY
	}
	dR = m.G22
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	dT = m.Env.PyErr_GivenExceptionMatches(m, b7, dS)
	a = m.M
	if dT == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aY:
	aP = Fn9128(m, aO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aP
	if aP == 0 {
		goto e
	}
	q = aP
	goto aG
aH:
	aa = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(q)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < b8 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = b8 + 1
aZ:
	b9 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < b9 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = b9 + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ab
	ca = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ca {
		goto V
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cb
	if cb != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
V:
	B = aa
	I = ab
	cc = 2
	cd = b + 56
	goto aI
aJ:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ad == 0 {
		goto e
	}
	cp = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cp {
		goto e
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cq
	if cq != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	goto e
aU:
	dZ = *(*int32)(unsafe.Add(a, uint32(v)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)+84))
	if -1 < d0 {
		goto m
	}
	if -1 < cv {
		goto m
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(v)+84))
	if d1&1073741824 == 0 {
		goto m
	}
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if d2&64 == 0 {
		goto m
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(v)+172))
	if aQ == 0 {
		goto a1
	}
	cw = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	if cw < 1 {
		c = l
		d = af
		goto a
	}
	aR = aQ + 16
	cx = cw
a2:
	d3 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if d3 == r {
		goto H
	}
	cy = cx + -1
	if cy == 0 {
		c = l
		d = af
		goto a
	}
	aR = aR + 4
	cx = cy
	goto a2
m:
	d5 = m.Env.PyErr_GivenExceptionMatches(m, v, r)
	a = m.M
	aT = d5
	goto T
a1:
	aS = v
a3:
	if aS == 0 {
		goto a4
	}
	cz = *(*int32)(unsafe.Add(a, uint32(aS)+128))
	if cz != r {
		aS = cz
		goto a3
	}
	goto H
a4:
	d4 = m.G24
	aT = base.B2i32(r == d4)
	goto T
aV:
	cB = m.Env.PyErr_Occurred(m)
	a = m.M
	if cB == 0 {
		goto W
	}
	d8 = m.G22
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = m.Env.PyErr_GivenExceptionMatches(m, cB, d9)
	a = m.M
	if ea != 0 {
		goto a5
	}
	c = l
	d = 1276
	goto a
W:
	cC = Fn9128(m, aU)
	a = m.M
	if cC != 0 {
		g = cC
		goto U
	}
	c = l
	d = 1276
	goto a
a5:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto W
X:
	cH = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cH {
		goto Y
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cI
	if cI != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
Y:
	ah = 0
	Fn9194(m, K, ah)
	a = m.M
	aW = 1276
	cJ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cJ {
		c = ah
		d = aW
		goto a
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cK
	if cK != 0 {
		c = ah
		d = aW
		goto a
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	c = ah
	d = aW
	goto a
aW:
	cG = m.Env.PyObject_Call(m, g, cD, int32(0))
	a = m.M
	if cG != 0 {
		K = cG
		goto X
	}
	c = g
	d = 1276
	goto a
aX:
	cF = m.T0[cE].(func(*base.Module, int32, int32, int32) int32)(m, g, cD, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cF != 0 {
		K = cF
		goto X
	}
	ef = m.Env.PyErr_Occurred(m)
	a = m.M
	if ef != 0 {
		c = g
		d = aV
		goto a
	}
	eg = m.G1
	eh = m.G20
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	m.Env.PyErr_SetString(m, ei, eg+51292)
	a = m.M
	c = g
	d = aV
	goto a
}
func Fn9301(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dd, b, aX, de, O, aY, ar, aZ, as, a0, df, dg, at, a1, au, a2 int32
	var P, dh, di, dj, dk, dl, a3, av, aw, a4, dm, a5, a6, ax, x, y int32
	var dn, do, dp, dq, a7, a8, a9, n, dr, ay, s, ds, ba, az, bb, aA int32
	var bc, dt, Q, e, f, bd, be, du, aB, dv, D, bf, bg, dw, dx, dy int32
	var aC, o, dz, dA, R, S, bh, bi, bj, bk, z, E, bl, bm, A, bn int32
	var bo, bp, bq, br, T, bs, bt, bu, bv, bw, bx, U, by, bz, bA, V int32
	var bB, bC, aD, F, dB, t, p, dC, bD, dD, dE, dF, dG, dH, aE, bE int32
	var aF, bF, dI, bG, aG, bH, dJ, dK, aH, dL, W, bI, X, bJ, bK, bL int32
	var Y, bM, bN, bO, bP, bQ, bR, G, dM, aI, u, dN, bS, aJ, bT, Z int32
	var bU, bV, bW, bX, aK, bY, bZ, b0, aL, b1, b2, aM, b3, dO, aN, j int32
	var k, b4, b5, dP, aO, dQ, H, b6, b7, dR, dS, dT, aP, q, dU, dV int32
	var aa, ab, b8, b9, ca, cb, B, I, cc, cd, C, ce, cf, cg, ch, ci int32
	var ac, cj, ck, cl, cm, cn, co, ad, cp, cq, l, ae, cr, cs, ct, cu int32
	var dW, af, v, r, dX, cv, dY, dZ, d0, d1, d2, aQ, cw, aR, cx, d3 int32
	var cy, aS, cz, d4, d5, aT, ag, d6, aU, d7, J, cA, cB, d8, d9, ea int32
	var cC, g, eb, cD, ec, cE, aV, ed, ee, cF, ef, eg, eh, ei, cG, K int32
	var cH, cI, ah, aW, cJ, cK, c, d, cL, ai, cM, cN, cO, cP, cQ, cR int32
	var cS, cT, cU, i, w, aj, cV, cW, ak, cX, cY, al, cZ, c0, c1, c2 int32
	var c3, h, am, c4, c5, an, c6, c7, L, ao, ej, ek, el, ap, c8, c9 int32
	var aq, da, db, dc, N int32
	var em int64
	_, _ = dj, el
	dd = m.G0
	b = dd - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	aX = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = de
	em = *(*int64)(unsafe.Add(a, uint32(aX)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = em
	if l3 == 0 {
		goto K
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if O < 0 {
		goto g
	}
	if O == 0 {
		goto K
	}
	aY = l1 + l2<<2
	switch l2 {
	case 0:
		goto Z
	case 1:
		goto L
	case 2:
		goto aa
	default:
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = P + 86903
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = P + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = P + 27538
	dh = m.G15
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = m.Env.PyErr_Format(m, di, P+124398, b)
	a = m.M
h:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aq == 0 {
		goto n
	}
	da = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < da {
		goto n
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = db
	if db != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
n:
	dc = m.G1
	Fn9125(m, dc+86729, 1305, dc+2093)
	a = m.M
	N = 0
i:
	m.G0 = b + 96
	return N
g:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ap == 0 {
		goto h
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < c8 {
		goto h
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = c9
	if c9 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	goto h
f:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ao = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ao + 86903
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ao + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ao + 27538
	ej = m.G15
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	el = m.Env.PyErr_Format(m, ek, ao+124398, b+32)
	a = m.M
	goto g
ac:
	L = x + 2
	goto f
ad:
	L = x + 3
	goto f
j:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	a9 = b + 60
	n = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dr = *(*int32)(unsafe.Add(a, uint32(n)+92))
	ay = dr
ae:
	s = *(*int32)(unsafe.Add(a, uint32(ay)))
	if s == 0 {
		goto af
	}
	ds = m.G5
	if s != ds {
		goto ag
	}
af:
	ba = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	if ba != 0 {
		ay = ba
		goto ae
	}
	az = 0
	Q = az
	e = az
	f = az
ah:
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bd
	be = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[86])))
	aB = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[94])))
	dv = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, du, aB, dv)
	a = m.M
	if D == bd {
		goto ai
	}
	bf = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bf {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bf + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = D
	o = D
ak:
	dz = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dA = m.G12
	if dz == dA {
		goto al
	}
	z = 0
	E = o
	bl = -2147483647
	bm = a9
am:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = z
	A = Fn9118(m, E, bm, bl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = A
	if z == 0 {
		goto o
	}
	bn = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bn {
		goto o
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bo
	if bo != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	bp = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bp {
		goto M
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bq
	if bq != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
M:
	if A == 0 {
		goto an
	}
	br = *(*int32)(unsafe.Add(a, uint32(n)+92))
	T = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(br))) = Q
	if T == 0 {
		goto p
	}
	bs = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bs {
		goto p
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bt
	if bt != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
p:
	if f == 0 {
		goto q
	}
	bu = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bu {
		goto q
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bv
	if bv != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	if e == 0 {
		h = A
		goto b
	}
	bw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bw {
		h = A
		goto b
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bx
	if bx != 0 {
		h = A
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	h = A
b:
	am = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if am == 0 {
		goto r
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < c4 {
		goto r
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = c5
	if c5 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
r:
	an = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if an == 0 {
		N = h
		goto i
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < c6 {
		N = h
		goto i
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = c7
	if c7 != 0 {
		N = h
		goto i
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	N = h
	goto i
N:
	a3 = (2 - l2) & 3
	if a3 == 0 {
		ax = l2
		goto ao
	}
	av = l2
	aw = b + 72 + l2<<2
	a4 = a3
ap:
	dm = *(*int32)(unsafe.Add(a, uint32(aw)))
	if dm == 0 {
		L = av
		goto f
	}
	a5 = av + 1
	a6 = a4 + -1
	if a6 != 0 {
		av = a5
		aw = aw + 4
		a4 = a6
		goto ap
	}
	ax = a5
ao:
	if uint32(l2+1) < 3 {
		goto j
	}
	x = ax
	y = b + 72 + ax<<2
aq:
	dn = *(*int32)(unsafe.Add(a, uint32(y)))
	if dn == 0 {
		L = x
		goto f
	}
	do = *(*int32)(unsafe.Add(a, uint32(y+4)))
	if do != 0 {
		goto ar
	}
	L = x + 1
	goto f
Z:
	dk = m.G1
	dl = Fn9182(m, l3, aY, b+56, b+72, l2, O, dk+86903)
	a = m.M
	if dl < 0 {
		goto g
	}
	goto N
K:
	if l2 != 2 {
		goto ab
	}
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	a1 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < a1 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = a1 + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = at
	au = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < a2 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = a2 + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = au
	goto j
L:
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	a0 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < a0 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = a0 + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = as
	df = m.G1
	dg = Fn9182(m, l3, aY, b+56, b+72, l2, O, df+86903)
	a = m.M
	if dg < 0 {
		goto g
	}
	if 1 < uint32(l2) {
		goto j
	}
	goto N
aa:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aZ {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aZ + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ar
	goto L
ar:
	dp = *(*int32)(unsafe.Add(a, uint32(y+8)))
	if dp == 0 {
		goto ac
	}
	dq = *(*int32)(unsafe.Add(a, uint32(y+12)))
	if dq == 0 {
		goto ad
	}
	a7 = x + 4
	if a7 != 2 {
		x = a7
		y = y + 16
		goto aq
	}
	goto j
ag:
	bb = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bb {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bb + 1
aw:
	aA = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bc {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bc + 1
ax:
	dt = m.Env.PyException_GetTraceback(m, s)
	a = m.M
	Q = s
	e = dt
	f = aA
	goto ah
d:
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bA
	V = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if V == bA {
		goto s
	}
	bB = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bB {
		goto s
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bC
	if bC != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
s:
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aD
	F = *(*int32)(unsafe.Add(a, uint32(n)+88))
	dB = m.G9
	if F == aD {
		goto k
	}
	t = *(*int32)(unsafe.Add(a, uint32(F)+4))
	p = *(*int32)(unsafe.Add(a, uint32(dB)))
	if t != p {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(n)+88)) = 0
	X = F
az:
	bJ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bJ {
		goto t
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bK
	if bK != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
t:
	bL = *(*int32)(unsafe.Add(a, uint32(n)+92))
	Y = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = Q
	if Y == 0 {
		goto u
	}
	bM = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bM {
		goto u
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bN
	if bN != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
u:
	if f == 0 {
		goto v
	}
	bO = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bO {
		goto v
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bP
	if bP != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	if e == 0 {
		goto w
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bQ {
		goto w
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bR
	if bR != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	G = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dM = *(*int32)(unsafe.Add(a, uint32(G)+92))
	aI = dM
aA:
	u = *(*int32)(unsafe.Add(a, uint32(aI)))
	if u == 0 {
		goto aB
	}
	dN = m.G5
	if u != dN {
		goto aC
	}
aB:
	bS = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	if bS != 0 {
		aI = bS
		goto aA
	}
	aJ = 0
	aN = aJ
	j = aJ
	k = aJ
aD:
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b4
	b5 = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[86])))
	aO = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[95])))
	dQ = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, dP, aO, dQ)
	a = m.M
	if H == b4 {
		goto aE
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < b6 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = b6 + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = H
	q = H
aG:
	dU = *(*int32)(unsafe.Add(a, uint32(q)+4))
	dV = m.G12
	if dU == dV {
		goto aH
	}
	B = 0
	I = q
	cc = -2147483647
	cd = a9
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B
	C = Fn9118(m, I, cd, cc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = C
	if B == 0 {
		goto x
	}
	ce = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ce {
		goto x
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cf
	if cf != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	cg = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cg {
		goto O
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ch
	if ch != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
O:
	if C == 0 {
		goto aJ
	}
	ci = *(*int32)(unsafe.Add(a, uint32(G)+92))
	ac = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = aN
	if ac == 0 {
		goto y
	}
	cj = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cj {
		goto y
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ck
	if ck != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
y:
	if k == 0 {
		goto z
	}
	cl = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cl {
		goto z
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cm
	if cm != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
z:
	if j == 0 {
		h = C
		goto b
	}
	cn = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cn {
		h = C
		goto b
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = co
	if co != 0 {
		h = C
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	h = C
	goto b
ai:
	bg = m.Env.PyErr_Occurred(m)
	a = m.M
	if bg == 0 {
		goto aK
	}
	dw = m.G22
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = m.Env.PyErr_GivenExceptionMatches(m, bg, dx)
	a = m.M
	if dy == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aK:
	aC = Fn9128(m, aB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aC
	if aC == 0 {
		goto d
	}
	o = aC
	goto ak
al:
	R = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = R
	S = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bh {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bh + 1
aL:
	bi = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bi {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bi + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = S
	bj = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bj {
		goto P
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bk
	if bk != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
P:
	z = R
	E = S
	bl = 2
	bm = b + 56
	goto am
an:
	U = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if U == 0 {
		goto d
	}
	by = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < by {
		goto d
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bz
	if bz != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	goto d
c:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aj == 0 {
		goto A
	}
	cV = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cV {
		goto A
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cW
	if cW != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
A:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ak == 0 {
		goto B
	}
	cX = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cX {
		goto B
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cY
	if cY != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
B:
	al = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if al == 0 {
		goto C
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cZ {
		goto C
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = c0
	if c0 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
C:
	if i == 0 {
		goto D
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < c1 {
		goto D
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = c2
	if c2 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
D:
	c3 = m.G1
	Fn9125(m, c3+86729, w, c3+2093)
	a = m.M
	h = 0
	goto b
Q:
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
	i = cS
	w = cU
	goto c
aC:
	b2 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b2 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = b2 + 1
aN:
	aM = *(*int32)(unsafe.Add(a, uint32(u)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < b3 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = b3 + 1
aO:
	dO = m.Env.PyException_GetTraceback(m, u)
	a = m.M
	aN = u
	j = dO
	k = aM
	goto aD
k:
	bT = *(*int32)(unsafe.Add(a, uint32(n)+92))
	Z = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = Q
	if Z == 0 {
		goto E
	}
	bU = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bU {
		goto E
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bV
	if bV != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
E:
	if f == 0 {
		goto F
	}
	bW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bW {
		goto F
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bX
	if bX != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
F:
	aK = 0
	bY = 1310
	if e == aK {
		i = aK
		w = bY
		goto c
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bZ {
		i = aK
		w = bY
		goto c
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b0
	aL = 0
	b1 = 1310
	if b0 == aL {
		cS = aL
		cT = e
		cU = b1
		goto Q
	}
	i = aL
	w = b1
	goto c
ay:
	dC = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(dC)+84))
	if bD&67108864 == 0 {
		goto aP
	}
	dD = Fn9276(m, t, p)
	a = m.M
	aH = dD
R:
	if aH == 0 {
		goto k
	}
	dL = *(*int32)(unsafe.Add(a, uint32(n)+88))
	W = dL
S:
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(n)+88)) = bI
	if W == bI {
		goto t
	}
	X = W
	goto az
aP:
	dE = *(*int32)(unsafe.Add(a, uint32(t)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)+84))
	if -1 < dF {
		goto l
	}
	if -1 < bD {
		goto l
	}
	dG = *(*int32)(unsafe.Add(a, uint32(t)+84))
	if dG&1073741824 == 0 {
		goto l
	}
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(p)+87)))
	if dH&64 == 0 {
		goto l
	}
	aE = *(*int32)(unsafe.Add(a, uint32(t)+172))
	if aE == 0 {
		goto aQ
	}
	bE = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	if bE < 1 {
		goto k
	}
	aF = aE + 16
	bF = bE
aR:
	dI = *(*int32)(unsafe.Add(a, uint32(aF)))
	if dI == p {
		W = F
		goto S
	}
	bG = bF + -1
	if bG == 0 {
		goto k
	}
	aF = aF + 4
	bF = bG
	goto aR
l:
	dK = m.Env.PyErr_GivenExceptionMatches(m, t, p)
	a = m.M
	aH = dK
	goto R
aQ:
	aG = t
aS:
	if aG == 0 {
		goto aT
	}
	bH = *(*int32)(unsafe.Add(a, uint32(aG)+128))
	if bH != p {
		aG = bH
		goto aS
	}
	W = F
	goto S
aT:
	dJ = m.G24
	aH = base.B2i32(p == dJ)
	goto R
e:
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l
	ae = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ae == l {
		goto G
	}
	cr = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cr {
		goto G
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cs
	if cs != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
G:
	ct = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(G)+88))
	dW = m.G9
	af = 1315
	if cu == ct {
		c = l
		d = af
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	r = *(*int32)(unsafe.Add(a, uint32(dW)))
	if v == r {
		goto H
	}
	dX = *(*int32)(unsafe.Add(a, uint32(r)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(dX)+84))
	if cv&67108864 == 0 {
		goto aU
	}
	dY = Fn9276(m, v, r)
	a = m.M
	aT = dY
T:
	if aT == 0 {
		c = l
		d = af
		goto a
	}
H:
	ag = m.G1
	Fn9125(m, ag+86729, 1315, ag+2093)
	a = m.M
	Fn9277(m, G, b+92, b+88, b+84)
	a = m.M
	d6 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[86])))
	aU = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[89])))
	d7 = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, d6, aU, d7)
	a = m.M
	if J == 0 {
		goto aV
	}
	cA = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cA {
		g = J
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = cA + 1
	g = J
U:
	eb = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[96])))
	ec = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(ec)+64))
	if cE == 0 {
		goto aW
	}
	aV = 1317
	ed = m.G1
	ee = m.Env.Py_EnterRecursiveCall(m, ed+12755)
	a = m.M
	if ee == 0 {
		goto aX
	}
	c = g
	d = aV
a:
	cL = *(*int32)(unsafe.Add(a, uint32(G)+92))
	ai = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = aN
	if ai == 0 {
		goto I
	}
	cM = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cM {
		goto I
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cN
	if cN != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
I:
	if k == 0 {
		goto J
	}
	cO = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cO {
		goto J
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cP
	if cP != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
J:
	if j == 0 {
		i = c
		w = d
		goto c
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cQ {
		i = c
		w = d
		goto c
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cR
	if cR != 0 {
		i = c
		w = d
		goto c
	}
	cS = c
	cT = j
	cU = d
	goto Q
aE:
	b7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b7 == 0 {
		goto aY
	}
	dR = m.G22
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	dT = m.Env.PyErr_GivenExceptionMatches(m, b7, dS)
	a = m.M
	if dT == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aY:
	aP = Fn9128(m, aO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aP
	if aP == 0 {
		goto e
	}
	q = aP
	goto aG
aH:
	aa = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(q)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < b8 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = b8 + 1
aZ:
	b9 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < b9 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = b9 + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ab
	ca = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ca {
		goto V
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cb
	if cb != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
V:
	B = aa
	I = ab
	cc = 2
	cd = b + 56
	goto aI
aJ:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ad == 0 {
		goto e
	}
	cp = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cp {
		goto e
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cq
	if cq != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	goto e
aU:
	dZ = *(*int32)(unsafe.Add(a, uint32(v)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)+84))
	if -1 < d0 {
		goto m
	}
	if -1 < cv {
		goto m
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(v)+84))
	if d1&1073741824 == 0 {
		goto m
	}
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if d2&64 == 0 {
		goto m
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(v)+172))
	if aQ == 0 {
		goto a1
	}
	cw = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	if cw < 1 {
		c = l
		d = af
		goto a
	}
	aR = aQ + 16
	cx = cw
a2:
	d3 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if d3 == r {
		goto H
	}
	cy = cx + -1
	if cy == 0 {
		c = l
		d = af
		goto a
	}
	aR = aR + 4
	cx = cy
	goto a2
m:
	d5 = m.Env.PyErr_GivenExceptionMatches(m, v, r)
	a = m.M
	aT = d5
	goto T
a1:
	aS = v
a3:
	if aS == 0 {
		goto a4
	}
	cz = *(*int32)(unsafe.Add(a, uint32(aS)+128))
	if cz != r {
		aS = cz
		goto a3
	}
	goto H
a4:
	d4 = m.G24
	aT = base.B2i32(r == d4)
	goto T
aV:
	cB = m.Env.PyErr_Occurred(m)
	a = m.M
	if cB == 0 {
		goto W
	}
	d8 = m.G22
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = m.Env.PyErr_GivenExceptionMatches(m, cB, d9)
	a = m.M
	if ea != 0 {
		goto a5
	}
	c = l
	d = 1317
	goto a
W:
	cC = Fn9128(m, aU)
	a = m.M
	if cC != 0 {
		g = cC
		goto U
	}
	c = l
	d = 1317
	goto a
a5:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto W
X:
	cH = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cH {
		goto Y
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cI
	if cI != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
Y:
	ah = 0
	Fn9194(m, K, ah)
	a = m.M
	aW = 1317
	cJ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cJ {
		c = ah
		d = aW
		goto a
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cK
	if cK != 0 {
		c = ah
		d = aW
		goto a
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	c = ah
	d = aW
	goto a
aW:
	cG = m.Env.PyObject_Call(m, g, cD, int32(0))
	a = m.M
	if cG != 0 {
		K = cG
		goto X
	}
	c = g
	d = 1317
	goto a
aX:
	cF = m.T0[cE].(func(*base.Module, int32, int32, int32) int32)(m, g, cD, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cF != 0 {
		K = cF
		goto X
	}
	ef = m.Env.PyErr_Occurred(m)
	a = m.M
	if ef != 0 {
		c = g
		d = aV
		goto a
	}
	eg = m.G1
	eh = m.G20
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	m.Env.PyErr_SetString(m, ei, eg+51292)
	a = m.M
	c = g
	d = aV
	goto a
}
func Fn10390(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cU, b, aP, cV, an, ao, aQ, cW, cX, aR, cY, aS, cZ, aT, ap, c0 int32
	var U, c1, c2, c3, V, aU, aV, aq, aW, c4, aX, c5, aY, v, c, h int32
	var c6, aZ, c7, a0, c8, W, c9, da, db, X, a1, a2, a3, dc, i, a4 int32
	var ar, dd, a5, de, a6, df, dg, w, Y, a7, a8, a9, dh, ba, di, as int32
	var dj, K, bb, bc, dk, dl, dm, at, au, bd, be, av, dn, do, aw, bf int32
	var bg, bh, Z, bi, r, bj, dp, ax, dq, L, bk, bl, dr, ds, dt, bm int32
	var g, e, ay, bn, du, C, dv, bo, dw, bp, dx, dy, bq, br, bs, bt int32
	var dz, dA, dB, dC, s, bu, bv, bw, bx, by, az, dD, dE, D, bz, bA int32
	var dF, dG, aa, aA, bB, bC, bD, bE, E, N, bF, bG, d, bH, bI, bJ int32
	var bK, bL, bM, bN, bO, dH, F, dI, aB, x, dJ, bP, aC, bQ, aD, bR int32
	var dK, ab, y, z, bS, dL, aE, dM, O, bT, bU, dN, dO, dP, bV, aF int32
	var bW, p, bX, bY, bZ, b0, dQ, dR, dS, dT, t, b1, b2, b3, ac, aG int32
	var b4, b5, b6, b7, b8, b9, aH, ad, dU, dV, dW, dX, ca, f, cb, dY int32
	var dZ, d0, d1, cc, cd, ce, cf, d2, d3, cg, ch, ci, cj, ck, aI, cl int32
	var cm, aJ, cn, co, cp, cq, cr, d4, d5, ae, d6, d7, P, cs, ct, cu int32
	var G, af, cv, cw, d8, d9, ea, eb, ec, ed, H, cx, cy, Q, R, ag int32
	var cz, cA, cB, cC, cD, aK, aL, aM, ah, ai, cE, j, k, l, n, aj int32
	var cF, cG, cH, cI, q, I, J, ak, cJ, cK, cL, cM, cN, aN, aO, A int32
	var B, cO, cP, o, u, al, cQ, cR, am, cS, cT, S, T int32
	var ee int64
	_, _ = c3, db
	cU = m.G0
	b = cU - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aP = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cV
	ee = *(*int64)(unsafe.Add(a, uint32(aP)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ee
	if l3 == 0 {
		goto t
	}
	an = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if an < 0 {
		goto i
	}
	if an == 0 {
		goto t
	}
	switch l2 {
	case 0:
		goto u
	case 1:
		goto Z
	default:
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	W = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = W + 71338
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = W + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = W + 124857
	c9 = m.G15
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = m.Env.PyErr_Format(m, da, W+124398, b)
	a = m.M
d:
	X = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if X == 0 {
		goto j
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < a1 {
		goto j
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = a2
	if a2 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
j:
	a3 = m.G1
	Fn10248(m, a3+71314, 92, a3+2765)
	a = m.M
	S = b
	T = 0
e:
	m.G0 = S + 112
	return T
v:
	a4 = 93
	ar = 0
	if i == ar {
		ah = ar
		ai = a4
		goto f
	}
	dd = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[99])))
	de = *(*int32)(unsafe.Add(a, uint32(i)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(de)+72))
	if a6 == 0 {
		goto ab
	}
	df = m.T0[a6].(func(*base.Module, int32, int32) int32)(m, i, a5)
	a = m.M
	w = df
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = w
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	if w == 0 {
		goto ad
	}
	if 1073741823 < Y {
		goto w
	}
	a7 = Y + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a7
	if a7 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
w:
	a8 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a8 {
		goto x
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a9
	if a9 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	dh = m.G5
	if w != dh {
		goto ae
	}
	ba = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[100])))
	as = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[101])))
	dj = *(*int32)(unsafe.Add(a, uint32(as)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, di, as, dj)
	a = m.M
	if K == 0 {
		goto af
	}
	bb = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bb {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bb + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = K
	r = K
ah:
	bj = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[100])))
	ax = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[102])))
	dq = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, dp, ax, dq)
	a = m.M
	if L == 0 {
		goto ai
	}
	bk = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bk {
		g = L
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bk + 1
	g = L
y:
	e = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e
	ay = 94
	bn = 0
	if e != 0 {
		goto aj
	}
	j = g
	k = bn
	l = 0
	n = ay
a:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aj == 0 {
		goto k
	}
	cF = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cF {
		goto k
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cG
	if cG != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
k:
	if j == 0 {
		q = k
		I = l
		J = n
		goto b
	}
	cH = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cH {
		q = k
		I = l
		J = n
		goto b
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cI
	if cI != 0 {
		q = k
		I = l
		J = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	q = k
	I = l
	J = n
b:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ak == 0 {
		goto l
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cJ {
		goto l
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cK
	if cK != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
l:
	if q == 0 {
		goto m
	}
	cL = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cL {
		goto m
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cM
	if cM != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
m:
	cN = m.G1
	Fn10248(m, cN+71314, J, cN+2765)
	a = m.M
	aN = 0
	aO = I
ak:
	if aO == 0 {
		o = b
		u = aN
		goto g
	}
	A = aN
	B = aO
h:
	cO = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cO {
		o = b
		u = A
		goto g
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cP
	if cP != 0 {
		o = b
		u = A
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	o = b
	u = A
g:
	al = *(*int32)(unsafe.Add(a, uint32(o)+56))
	if al == 0 {
		goto n
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cQ {
		goto n
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cR
	if cR != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
n:
	am = *(*int32)(unsafe.Add(a, uint32(o)+60))
	if am == 0 {
		S = o
		T = u
		goto e
	}
	cS = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cS {
		S = o
		T = u
		goto e
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cT
	if cT != 0 {
		S = o
		T = u
		goto e
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	S = o
	T = u
	goto e
al:
	dc = m.Env.PyObject_GetAttr(m, c, aZ)
	a = m.M
	i = dc
	goto v
o:
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = h
	c6 = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[103])))
	c7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(c7)+72))
	if a0 == h {
		goto al
	}
	c8 = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, c, aZ)
	a = m.M
	i = c8
	goto v
t:
	if l2 != 1 {
		goto aa
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	aW = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aW {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aW + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aq
	c4 = m.G17
	aX = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < aX {
		goto an
	}
	c5 = m.G17
	*(*int32)(unsafe.Add(a, uint32(c5))) = aX + 1
an:
	aY = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aY
	v = aY
	goto o
i:
	V = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if V == 0 {
		goto d
	}
	aU = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aU {
		goto d
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = aV
	if aV != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	goto d
u:
	cW = m.G1
	cX = Fn10381(m, l3, l1+l2<<2, b+64, b+56, l2, an, cW+71338)
	a = m.M
	if cX < 0 {
		goto i
	}
	aR = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aR != 0 {
		ap = aR
		goto ao
	}
	cY = m.G17
	aS = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < aS {
		goto ap
	}
	cZ = m.G17
	*(*int32)(unsafe.Add(a, uint32(cZ))) = aS + 1
ap:
	aT = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aT
	ap = aT
ao:
	if l2 != 0 {
		v = ap
		goto o
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if c0 != 0 {
		v = ap
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = U + 71338
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = U + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = U + 124857
	c1 = m.G15
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = m.Env.PyErr_Format(m, c2, U+124398, b+32)
	a = m.M
	goto i
Z:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	aQ = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aQ {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aQ + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ao
	goto u
f:
	cE = 0
	j = cE
	k = ah
	l = cE
	n = ai
	goto a
ab:
	dg = m.Env.PyObject_GetAttr(m, i, a5)
	a = m.M
	w = dg
	goto ac
z:
	ah = 0
	ai = 94
	goto f
p:
	j = 0
	k = aK
	l = aL
	n = aM
	goto a
A:
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
	aK = 0
	aL = cC
	aM = cD
	goto p
ad:
	if 1073741823 < Y {
		ah = ar
		ai = a4
		goto f
	}
	bh = Y + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bh
	Z = 0
	bi = 93
	if bh != 0 {
		j = Z
		k = Z
		l = Z
		n = bi
		goto a
	}
	cB = i
	cC = Z
	cD = bi
	goto A
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < be {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = be + 1
ar:
	av = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = av
	dn = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aw = m.Env.PyObject_VectorcallMethod(m, do, b+64, int32(-2147483647), av)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aw
	bf = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bf {
		goto B
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bg
	if bg != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	if aw != 0 {
		o = b
		u = aw
		goto g
	}
	ah = av
	ai = 103
	goto f
af:
	bc = m.Env.PyErr_Occurred(m)
	a = m.M
	if bc == 0 {
		goto C
	}
	dk = m.G22
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = m.Env.PyErr_GivenExceptionMatches(m, bc, dl)
	a = m.M
	if dm != 0 {
		goto as
	}
	at = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = at
	q = at
	I = at
	J = 94
	goto b
C:
	au = Fn10251(m, as)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = au
	if au != 0 {
		r = au
		goto ah
	}
	bd = 0
	q = bd
	I = bd
	J = 94
	goto b
as:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto C
ai:
	bl = m.Env.PyErr_Occurred(m)
	a = m.M
	if bl == 0 {
		goto at
	}
	dr = m.G22
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = m.Env.PyErr_GivenExceptionMatches(m, bl, ds)
	a = m.M
	if dt == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
at:
	bm = Fn10251(m, ax)
	a = m.M
	if bm == 0 {
		goto z
	}
	g = bm
	goto y
aj:
	du = m.G26
	C = *(*int32)(unsafe.Add(a, uint32(du)))
	if C < 1073741824 {
		goto au
	}
	dv = m.G26
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = dv
av:
	dw = m.G26
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = dw
D:
	dy = m.G26
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = dy
	bq = *(*int32)(unsafe.Add(a, uint32(g)+4))
	br = *(*int32)(unsafe.Add(a, uint32(bq)+52))
	bs = *(*int32)(unsafe.Add(a, uint32(bq)+56))
	if bs == 0 {
		goto E
	}
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	if bt == 0 {
		goto E
	}
	dz = m.T0[bt].(func(*base.Module, int32, int32) int32)(m, g, e)
	a = m.M
	s = dz
F:
	if s != 0 {
		goto aw
	}
	j = g
	k = bn
	l = 0
	n = ay
	goto a
ax:
	bp = m.G26
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = bp
	*(*int32)(unsafe.Add(a, uint32(bp))) = C + 2
	if 1073741821 < C {
		goto D
	}
	dx = m.G26
	*(*int32)(unsafe.Add(a, uint32(dx))) = C + 3
	goto D
au:
	bo = m.G26
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = bo
	*(*int32)(unsafe.Add(a, uint32(bo))) = C + 1
	if C != 1073741823 {
		goto ax
	}
	goto av
E:
	if br == 0 {
		goto ay
	}
	dA = *(*int32)(unsafe.Add(a, uint32(br)+12))
	if dA != 0 {
		dB = Fn10252(m, g, e)
		a = m.M
		s = dB
		goto F
	}
ay:
	dC = Fn10253(m, g, e)
	a = m.M
	s = dC
	goto F
aw:
	bu = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bu {
		goto G
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bv
	if bv != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
G:
	bw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bw {
		goto H
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bx
	if bx != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
H:
	by = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < by {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = by + 1
az:
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = az
	dD = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	D = m.Env.PyObject_VectorcallMethod(m, dE, b+64, int32(-2147483647), az)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = D
	bz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bz {
		goto I
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bA
	if bA != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
I:
	if D == 0 {
		j = az
		k = s
		l = 0
		n = ay
		goto a
	}
	dF = *(*int32)(unsafe.Add(a, uint32(r)+4))
	dG = m.G12
	if dF == dG {
		goto aA
	}
	E = 0
	N = r
	bF = b + 68
	bG = -2147483646
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = E
	d = Fn10241(m, N, bF, bG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = d
	if E == 0 {
		goto q
	}
	bH = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bH {
		goto q
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bI
	if bI != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
q:
	bJ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bJ {
		goto J
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bK
	if bK != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
J:
	bL = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bL {
		goto K
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bM
	if bM != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	bN = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bN {
		goto L
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bO
	if bO != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if d != 0 {
		goto aC
	}
	dH = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Q = dH
	R = 94
aD:
	ag = 0
	if Q == ag {
		aK = ag
		aL = d
		aM = R
		goto p
	}
	cz = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cz {
		aK = ag
		aL = d
		aM = R
		goto p
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cA
	if cA != 0 {
		j = 0
		k = ag
		l = d
		n = R
		goto a
	}
	cB = Q
	cC = d
	cD = R
	goto A
aA:
	aa = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bB {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bB + 1
aE:
	bC = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bC {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bC + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aa
	bD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bD {
		goto M
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bE
	if bE != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
M:
	E = aA
	N = aa
	bF = b + 64
	bG = 3
	goto aB
aC:
	F = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dI = *(*int32)(unsafe.Add(a, uint32(F)+92))
	aB = dI
aG:
	x = *(*int32)(unsafe.Add(a, uint32(aB)))
	if x == 0 {
		goto aH
	}
	dJ = m.G5
	if x != dJ {
		goto aI
	}
aH:
	bP = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	if bP != 0 {
		aB = bP
		goto aG
	}
	aC = 0
	ab = aC
	y = aC
	z = aC
aJ:
	bS = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[100])))
	aE = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[106])))
	dM = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, dL, aE, dM)
	a = m.M
	if O == 0 {
		goto aK
	}
	bT = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bT {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bT + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = O
	p = O
aM:
	bX = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+52))
	bZ = *(*int32)(unsafe.Add(a, uint32(bX)+56))
	if bZ == 0 {
		goto N
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	if b0 == 0 {
		goto N
	}
	dQ = m.T0[b0].(func(*base.Module, int32, int32) int32)(m, p, d)
	a = m.M
	t = dQ
O:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = t
	if t != 0 {
		goto aN
	}
	aH = p
P:
	Fn10214(m, aH)
	a = m.M
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ad
	dU = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn10214(m, dU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ad
	dV = m.G36
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = Fn10391(m, F, dW)
	a = m.M
	if dX != 0 {
		goto aO
	}
	cx = ad
	cy = 96
aP:
	Fn10393(m, F, y, ab, z)
	a = m.M
	Q = cx
	R = cy
	goto aD
aI:
	bQ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bQ {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bQ + 1
aQ:
	aD = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bR {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bR + 1
aR:
	dK = m.Env.PyException_GetTraceback(m, x)
	a = m.M
	ab = x
	y = aD
	z = dK
	goto aJ
aK:
	bU = m.Env.PyErr_Occurred(m)
	a = m.M
	if bU == 0 {
		goto Q
	}
	dN = m.G22
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = m.Env.PyErr_GivenExceptionMatches(m, bU, dO)
	a = m.M
	if dP != 0 {
		goto aS
	}
	bV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bV
	aH = bV
	goto P
Q:
	aF = Fn10251(m, aE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aF
	bW = 0
	if aF == bW {
		aH = bW
		goto P
	}
	p = aF
	goto aM
aS:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Q
N:
	if bY == 0 {
		goto aT
	}
	dR = *(*int32)(unsafe.Add(a, uint32(bY)+12))
	if dR != 0 {
		dS = Fn10252(m, p, d)
		a = m.M
		t = dS
		goto O
	}
aT:
	dT = Fn10253(m, p, d)
	a = m.M
	t = dT
	goto O
aN:
	b1 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b1 {
		goto R
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = b2
	if b2 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
R:
	b3 = *(*int32)(unsafe.Add(a, uint32(F)+92))
	ac = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = ab
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aG
	if ac == aG {
		goto r
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < b4 {
		goto r
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = b5
	if b5 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
r:
	if y == 0 {
		goto s
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b6 {
		goto s
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = b7
	if b7 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
s:
	if z == 0 {
		A = t
		B = d
		goto h
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < b8 {
		A = t
		B = d
		goto h
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = b9
	if b9 != 0 {
		A = t
		B = d
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	A = t
	B = d
	goto h
aO:
	ca = m.G1
	Fn10248(m, ca+71314, 96, ca+2765)
	a = m.M
	Fn10392(m, F, b+104, b+108, b+100)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cb = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cb {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cb + 1
aU:
	dY = m.G18
	if v == dY {
		goto S
	}
	dZ = m.G17
	if v == dZ {
		goto S
	}
	d0 = m.G5
	if v != d0 {
		goto aV
	}
S:
	d1 = m.G18
	cd = base.B2i32(v == d1)
aW:
	if cd == 0 {
		goto aX
	}
	ce = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ce {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ce + 1
aY:
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cf
	d2 = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	cg = m.Env.PyObject_VectorcallMethod(m, d3, b+64, int32(-2147483647), cf)
	a = m.M
	ch = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ch {
		goto T
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ci
	if ci != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
T:
	if cg != 0 {
		goto aZ
	}
	G = 99
c:
	af = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	Fn10394(m, af, b+84, b+80, b+76)
	a = m.M
	Fn10392(m, af, b+96, b+92, b+88)
	a = m.M
	cv = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cv {
		goto U
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cw
	if cw != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
U:
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ea = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn10393(m, af, d8, d9, ea)
	a = m.M
	eb = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ec = *(*int32)(unsafe.Add(a, uint32(b)+92))
	ed = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn10276(m, af, eb, ec, ed)
	a = m.M
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	cx = f
	cy = G
	goto aP
aV:
	cc = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	if 0 <= cc {
		cd = cc
		goto aW
	}
	G = 98
	goto c
aX:
	cr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cr
	d4 = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d5
	ae = 101
	d6 = m.G9
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	P = Fn10241(m, d7, b+68, -2147483647)
	a = m.M
	if P == cr {
		G = ae
		goto c
	}
	cs = 0
	Fn10286(m, P, cs, cs, f)
	a = m.M
	ct = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ct {
		G = ae
		goto c
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cu
	if cu != 0 {
		G = ae
		goto c
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	G = ae
	goto c
aZ:
	cj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cj {
		goto V
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ck
	if ck != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	aI = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cl = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < cl {
		goto W
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = cm
	if cm != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	cn = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < cn {
		goto X
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = co
	if co != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	cp = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cp {
		goto Y
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cq
	if cq != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	Fn10393(m, F, y, ab, z)
	a = m.M
	aN = cg
	aO = d
	goto ak
}
func Fn10519(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cQ, b, aQ, cR, W, aR, as, aS, at, aT, au, cS, cT, av, aU, aw int32
	var aV, X, cU, cV, cW, ax, cX, cY, aW, ay, az, aX, cZ, aY, aZ, aA int32
	var D, E, c0, c1, c2, c3, a0, c4, a1, a2, g, c5, a3, c6, c7, i int32
	var a4, c8, c9, p, a5, aB, a6, a7, a8, da, a9, Y, ba, db, dc, dd int32
	var bb, bc, bd, c, Z, de, df, be, dg, bf, dh, bg, di, dj, h, dk int32
	var bh, dl, bi, aC, dm, dn, bj, do, dp, dq, dr, bk, aa, bl, bm, bn int32
	var bo, ds, bp, dt, bq, du, dv, j, br, dw, bs, dx, bt, dy, dz, bu int32
	var dA, dB, dC, dD, bv, bw, f, bx, by, dE, v, dF, ab, bz, dG, aD int32
	var bA, dH, bB, bC, w, dI, dJ, dK, dL, dM, ac, bD, bE, dN, G, aE int32
	var bF, aF, bG, bH, bI, bJ, H, bK, aG, aH, aI, dO, dP, aJ, bL, dQ int32
	var dR, I, dS, dT, J, bM, ad, q, bN, bO, dU, bP, dV, bQ, dW, dX int32
	var k, dY, dZ, d0, d1, bR, x, y, z, bS, bT, aK, bU, bV, bW, bX int32
	var d2, d3, d, bY, bZ, b0, d4, d5, b1, b2, d6, d7, e, K, aL, d8 int32
	var b3, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ae, b4, b5, aM int32
	var af, b6, A, ek, el, L, ag, b7, b8, em, en, N, b9, ca, cb, cc int32
	var aN, cd, ce, cf, eo, C, cg, ep, eq, ah, ch, ci, cj, ck, cl, cm int32
	var O, cn, aO, aP, ai, co, cp, cq, cr, cs, ct, cu, aj, ak, al, am int32
	var r, s, t, cv, cw, cx, l, n, o, cy, cz, cA, P, Q, R, S int32
	var cB, cC, cD, cE, cF, cG, B, u, an, cH, cI, ao, cJ, cK, T, ap int32
	var er, es, et, aq, cL, cM, ar, cN, cO, cP, U, V int32
	var eu int64
	var F float64
	_, _ = cW, et
	cQ = m.G0
	b = cQ - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aQ = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cR
	eu = *(*int64)(unsafe.Add(a, uint32(aQ)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eu
	if l3 == 0 {
		goto y
	}
	W = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if W < 0 {
		goto g
	}
	if W == 0 {
		goto y
	}
	aR = l1 + l2<<2
	switch l2 {
	case 0:
		goto W
	case 1:
		goto z
	case 2:
		goto X
	default:
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = X + 46337
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = X + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = X + 27538
	cU = m.G15
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = m.Env.PyErr_Format(m, cV, X+124398, b)
	a = m.M
h:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ar == 0 {
		goto r
	}
	cN = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cN {
		goto r
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = cO
	if cO != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
r:
	cP = m.G1
	Fn10467(m, cP+46307, 117, cP+3285)
	a = m.M
	U = 0
	V = b
i:
	m.G0 = V + 80
	return U
g:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aq == 0 {
		goto h
	}
	cL = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cL {
		goto h
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cM
	if cM != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	goto h
e:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ap = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ap + 46337
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ap + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ap + 27538
	er = m.G15
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	et = m.Env.PyErr_Format(m, es, ap+124398, b+32)
	a = m.M
	goto g
Z:
	T = D + 2
	goto e
aa:
	T = D + 3
	goto e
j:
	c4 = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[110])))
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	g = *(*int32)(unsafe.Add(a, uint32(b)+56))
	c5 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(c5)+72))
	if a3 == 0 {
		goto ab
	}
	c6 = m.T0[a3].(func(*base.Module, int32, int32) int32)(m, g, a1)
	a = m.M
	i = c6
ac:
	if i == 0 {
		goto A
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a4 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = a4 + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a2
	c8 = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	p = m.Env.PyObject_VectorcallMethod(m, c9, b+64, int32(-2147483646), int32(0))
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a5 {
		goto s
	}
	aB = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aB
	if aB != 0 {
		a7 = aB
		goto ae
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a6 {
		goto s
	}
	a7 = a6
ae:
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a8
	if a8 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
s:
	if p == 0 {
		goto A
	}
	da = *(*int32)(unsafe.Add(a, uint32(p)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(da)+84))
	if a9&268435456 == 0 {
		goto af
	}
	Y = m.Env.PyDict_New(m)
	a = m.M
	if Y != 0 {
		goto ag
	}
	cw = 126
ah:
	cx = 0
	l = cx
	n = cx
	o = cw
a:
	cy = m.G1
	Fn10467(m, cy+46307, o, cy+3285)
	a = m.M
	cz = l
	cA = n
ai:
	P = cz
	Q = 0
	R = b
	S = cA
aj:
	cB = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cB {
		goto B
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cC
	if cC != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
B:
	if P == 0 {
		goto t
	}
	cD = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cD {
		goto t
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cE
	if cE != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
t:
	if S == 0 {
		B = Q
		u = R
		goto k
	}
	cF = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cF {
		B = Q
		u = R
		goto k
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cG
	if cG != 0 {
		B = Q
		u = R
		goto k
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	B = Q
	u = R
k:
	an = *(*int32)(unsafe.Add(a, uint32(u)+56))
	if an == 0 {
		goto u
	}
	cH = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cH {
		goto u
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cI
	if cI != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
u:
	ao = *(*int32)(unsafe.Add(a, uint32(u)+60))
	if ao == 0 {
		U = B
		V = u
		goto i
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cJ {
		U = B
		V = u
		goto i
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cK
	if cK != 0 {
		U = B
		V = u
		goto i
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	U = B
	V = u
	goto i
C:
	aW = (2 - l2) & 3
	if aW == 0 {
		aA = l2
		goto ak
	}
	ay = l2
	az = b + 56 + l2<<2
	aX = aW
al:
	cZ = *(*int32)(unsafe.Add(a, uint32(az)))
	if cZ == 0 {
		T = ay
		goto e
	}
	aY = ay + 1
	aZ = aX + -1
	if aZ != 0 {
		ay = aY
		az = az + 4
		aX = aZ
		goto al
	}
	aA = aY
ak:
	if uint32(l2+1) < 3 {
		goto j
	}
	D = aA
	E = b + 56 + aA<<2
am:
	c0 = *(*int32)(unsafe.Add(a, uint32(E)))
	if c0 == 0 {
		T = D
		goto e
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(E+4)))
	if c1 != 0 {
		goto an
	}
	T = D + 1
	goto e
W:
	ax = 0
	cX = m.G1
	cY = Fn10509(m, l3, aR, b+64, ax, b+56, l2, W, cX+46337, ax)
	a = m.M
	if cY < ax {
		goto g
	}
	goto C
y:
	if l2 != 2 {
		goto Y
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	aU = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aU {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = aU + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < aV {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = aV + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aw
	goto j
z:
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	aT = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < aT {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = aT + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = at
	au = 0
	cS = m.G1
	cT = Fn10509(m, l3, aR, b+64, au, b+56, l2, W, cS+46337, au)
	a = m.M
	if cT < au {
		goto g
	}
	if 1 < uint32(l2) {
		goto j
	}
	goto C
X:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aS {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aS + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = as
	goto z
an:
	c2 = *(*int32)(unsafe.Add(a, uint32(E+8)))
	if c2 == 0 {
		goto Z
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(E+12)))
	if c3 == 0 {
		goto aa
	}
	a0 = D + 4
	if a0 != 2 {
		D = a0
		E = E + 16
		goto am
	}
	goto j
ab:
	c7 = m.Env.PyObject_GetAttr(m, g, a1)
	a = m.M
	i = c7
	goto ac
b:
	cv = m.G1
	Fn10467(m, cv+46307, t, cv+3285)
	a = m.M
	cz = r
	cA = s
	goto ai
l:
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	r = aj
	s = al
	t = am
	goto b
m:
	cr = *(*int32)(unsafe.Add(a, uint32(j)))
	if cr <= 1073741823 {
		goto as
	}
	r = c
	s = 0
	t = 135
	goto b
at:
	if ag <= 1073741823 {
		goto au
	}
	r = c
	s = d
	t = 138
	goto b
D:
	if 1073741823 < aO {
		r = c
		s = d
		t = ai
		goto b
	}
	co = aO + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = co
	if co == 0 {
		aj = c
		ak = aP
		al = d
		am = ai
		goto l
	}
	r = c
	s = d
	t = ai
	goto b
av:
	aO = ce
	aP = c
	ai = 139
	goto D
f:
	cn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cn {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cn + 1
aw:
	P = c
	Q = c
	R = b
	S = O
	goto aj
E:
	bV = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bV {
		goto F
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bW
	if bW != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
F:
	if bU != 0 {
		goto ax
	}
	O = 0
	goto f
d:
	bS = *(*int32)(unsafe.Add(a, uint32(y)))
	if bS <= 1073741823 {
		goto ay
	}
	r = x
	s = 0
	t = z
	goto b
n:
	Z = 0
	de = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[112])))
	be = m.Env.PySequence_Contains(m, c, df)
	a = m.M
	if Z <= be {
		goto az
	}
	l = c
	n = Z
	o = 132
	goto a
A:
	bd = m.G1
	Fn10467(m, bd+46307, 123, bd+3285)
	a = m.M
	B = 0
	u = b
	goto k
aA:
	x = ba
	y = Y
	z = 126
	goto d
af:
	if a9&536870912 == 0 {
		goto aB
	}
	bb = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bb {
		c = p
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bb + 1
	c = p
	goto n
ag:
	ba = 0
	db = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[112])))
	dd = m.Env.PyDict_SetItem(m, Y, dc, p)
	a = m.M
	if dd < ba {
		goto aA
	}
	c = Y
	goto n
aB:
	bc = m.Env.PyDict_New(m)
	a = m.M
	if bc != 0 {
		c = bc
		goto n
	}
	cw = 130
	goto ah
az:
	if be != 1 {
		goto o
	}
	dg = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[113])))
	dh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(dh)+72))
	if bg == 0 {
		goto aC
	}
	di = m.T0[bg].(func(*base.Module, int32, int32) int32)(m, c, bf)
	a = m.M
	h = di
aD:
	if h != 0 {
		goto aE
	}
	l = c
	n = Z
	o = 133
	goto a
o:
	ds = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[111])))
	dt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(dt)+72))
	if bq == 0 {
		goto aF
	}
	du = m.T0[bq].(func(*base.Module, int32, int32) int32)(m, c, bp)
	a = m.M
	j = du
aG:
	br = 135
	if j == 0 {
		l = c
		n = Z
		o = br
		goto a
	}
	dw = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[114])))
	dx = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(dx)+64))
	if bt == 0 {
		goto aH
	}
	dy = m.G1
	dz = m.Env.Py_EnterRecursiveCall(m, dy+12755)
	a = m.M
	if dz != 0 {
		goto m
	}
	bu = m.T0[bt].(func(*base.Module, int32, int32, int32) int32)(m, j, bs, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bu != 0 {
		f = bu
		goto G
	}
	dA = m.Env.PyErr_Occurred(m)
	a = m.M
	if dA != 0 {
		goto m
	}
	dB = m.G1
	dC = m.G20
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	m.Env.PyErr_SetString(m, dD, dB+51292)
	a = m.M
	goto m
aC:
	dj = m.Env.PyObject_GetAttr(m, c, bf)
	a = m.M
	h = dj
	goto aD
aE:
	dk = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[115])))
	dl = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(dl)+64))
	if bi == 0 {
		goto aI
	}
	aC = 133
	dm = m.G1
	dn = m.Env.Py_EnterRecursiveCall(m, dm+12755)
	a = m.M
	if dn != 0 {
		x = c
		y = h
		z = aC
		goto d
	}
	bj = m.T0[bi].(func(*base.Module, int32, int32, int32) int32)(m, h, bh, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bj != 0 {
		aa = bj
		goto H
	}
	do = m.Env.PyErr_Occurred(m)
	a = m.M
	if do != 0 {
		x = c
		y = h
		z = aC
		goto d
	}
	dp = m.G1
	dq = m.G20
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	m.Env.PyErr_SetString(m, dr, dp+51292)
	a = m.M
	x = c
	y = h
	z = aC
	goto d
H:
	bl = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bl {
		goto I
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bm
	if bm != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
I:
	bn = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bn {
		goto o
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bo
	if bo != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	goto o
aI:
	bk = m.Env.PyObject_Call(m, h, bh, int32(0))
	a = m.M
	if bk != 0 {
		aa = bk
		goto H
	}
	x = c
	y = h
	z = 133
	goto d
aF:
	dv = m.Env.PyObject_GetAttr(m, c, bp)
	a = m.M
	j = dv
	goto aG
G:
	bx = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bx {
		goto J
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = by
	if by != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
J:
	dE = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[116])))
	dF = m.G5
	if v == dF {
		goto K
	}
	ab = 1
	if f == v {
		q = ab
		goto c
	}
	bz = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dG = m.G10
	if bz != dG {
		goto aJ
	}
	F = *(*float64)(unsafe.Add(a, uint32(f)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if 15 < uint32(aD) {
		goto aK
	}
	bA = 1
	dH = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if base.F64_le(F, base.F64_convert_i32_s(dH*(bA-aD&3))) != 0 {
		q = bA
		goto c
	}
v:
	q = 0
c:
	bN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bN {
		goto L
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bO
	if bO != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
L:
	if q != 0 {
		goto aL
	}
	O = 0
	goto f
aH:
	bv = 0
	bw = m.Env.PyObject_Call(m, j, bs, bv)
	a = m.M
	if bw == bv {
		goto m
	}
	f = bw
	goto G
M:
	x = c
	y = f
	z = 135
	goto d
p:
	q = base.B2i32(ad < 1)
	goto c
w:
	if J != 0 {
		goto aM
	}
	q = 1
	goto c
aN:
	dS = *(*int32)(unsafe.Add(a, uint32(f)+12))
	dT = *(*int32)(unsafe.Add(a, uint32(v)+12))
	J = dS - dT
	goto w
q:
	if I < 0 {
		goto M
	}
	q = I
	goto c
K:
	dQ = m.Env.PyObject_RichCompare(m, f, v, int32(1))
	a = m.M
	dR = Fn10520(m, dQ)
	a = m.M
	I = dR
	goto q
aJ:
	dN = m.G26
	if bz != dN {
		goto K
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if G != aE {
		goto aO
	}
	H = int32(uint32(G) >> 3)
aP:
	if H == 0 {
		q = ab
		goto c
	}
	if H == 1 {
		goto aN
	}
	bK = H<<2 + 8
	aG = H
	aH = f + bK
	aI = v + bK
aQ:
	dO = *(*int32)(unsafe.Add(a, uint32(aH)))
	dP = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = dO - dP
	if uint32(aG) < 2 {
		J = aJ
		goto w
	}
	bL = -4
	if aJ == 0 {
		aG = aG + -1
		aH = aH + bL
		aI = aI + bL
		goto aQ
	}
	J = aJ
	goto w
aK:
	if uint64(base.I64_reinterpret_f64(F)<<1) < 18437736874454810624 {
		goto aR
	}
	if base.F64_le(F, float64(0)) == 0 {
		goto v
	}
	q = ab
	goto c
aR:
	bB = aD & 3
	if base.F64_ge(F, float64(0)) == 0 {
		goto aS
	}
	bC = 1
	if uint32(bC) < uint32(bB) {
		goto v
	}
	if base.F64_lt(F, float64(1.073741824e+09)) != 0 {
		q = bC
		goto c
	}
aT:
	w = m.Env.PyObject_RichCompare(m, f, v, int32(1))
	a = m.M
	if w == 0 {
		goto M
	}
	dI = m.G18
	if w == dI {
		goto N
	}
	dJ = m.G17
	if w == dJ {
		goto N
	}
	dK = m.G5
	if w != dK {
		goto aU
	}
N:
	dL = m.G18
	ac = base.B2i32(w == dL)
aV:
	bD = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bD {
		I = ac
		goto q
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bE
	if bE != 0 {
		I = ac
		goto q
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	I = ac
	goto q
aS:
	if bB == 0 {
		q = ab
		goto c
	}
	if base.F64_gt(F, float64(-1.073741824e+09)) != 0 {
		goto v
	}
	goto aT
aU:
	dM = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	ac = dM
	goto aV
aO:
	bF = 3
	aF = G & bF
	bG = aE & bF
	if !(uint32(aF) <= uint32(bG)) {
		ad = -1
		goto p
	}
	if !(uint32(bG) <= uint32(aF)) {
		ad = 1
		goto p
	}
	bH = 3
	bI = int32(uint32(G) >> (uint(bH) % 32))
	bJ = (bI - int32(uint32(aE)>>(uint(bH)%32))) * (1 - aF)
	if bJ != 0 {
		ad = bJ
		goto p
	}
	H = bI
	goto aP
aM:
	if G&2 != 0 {
		goto aW
	}
	bM = J
aX:
	ad = bM
	goto p
aW:
	bM = 0 - J
	goto aX
aL:
	dU = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[117])))
	dV = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(dV)+72))
	if bQ == 0 {
		goto aY
	}
	dW = m.T0[bQ].(func(*base.Module, int32, int32) int32)(m, g, bP)
	a = m.M
	k = dW
aZ:
	if k != 0 {
		goto a0
	}
	l = c
	n = 0
	o = br
	goto a
aY:
	dX = m.Env.PyObject_GetAttr(m, g, bP)
	a = m.M
	k = dX
	goto aZ
a0:
	dY = m.G18
	if k == dY {
		goto O
	}
	dZ = m.G17
	if k == dZ {
		goto O
	}
	d0 = m.G5
	if k != d0 {
		goto a1
	}
O:
	d1 = m.G18
	bU = base.B2i32(k == d1)
	goto E
a1:
	bR = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if 0 <= bR {
		bU = bR
		goto E
	}
	x = c
	y = k
	z = 135
	goto d
ay:
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bT
	aK = 0
	if bT == aK {
		aj = x
		ak = y
		al = aK
		am = z
		goto l
	}
	r = x
	s = aK
	t = z
	goto b
ax:
	bX = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bX {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bX + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a2
	d2 = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	d = m.Env.PyObject_VectorcallMethod(m, d3, b+64, int32(-2147483646), int32(0))
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bY {
		goto P
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bZ
	if bZ != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
P:
	if d == 0 {
		l = c
		n = 0
		o = 136
		goto a
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(b0)+87)))
	if d4&16 != 0 {
		goto a3
	}
	d5 = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[118])))
	b2 = *(*int32)(unsafe.Add(a, uint32(b0)+72))
	if b2 == 0 {
		goto a4
	}
	d6 = m.T0[b2].(func(*base.Module, int32, int32) int32)(m, d, b1)
	a = m.M
	e = d6
a5:
	K = 138
	if e == 0 {
		l = c
		n = d
		o = K
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d8 = m.G27
	if aL != d8 {
		goto a6
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if b3 <= 1073741823 {
		goto a7
	}
	A = e
x:
	ek = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[119])))
	L = m.Env.PyUnicode_Concat(m, el, A)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(A)))
	if L == 0 {
		goto at
	}
	if 1073741823 < ag {
		goto Q
	}
	b7 = ag + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b7
	if b7 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
Q:
	b8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b8
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = L
	em = m.G15
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	N = Fn10462(m, en, b+68, -2147483647, b8)
	a = m.M
	b9 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < b9 {
		goto R
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ca
	if ca != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
R:
	if N == 0 {
		l = c
		n = d
		o = K
		goto a
	}
	Fn10521(m, N)
	a = m.M
	cb = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cb {
		l = c
		n = d
		o = K
		goto a
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cc
	if cc != 0 {
		l = c
		n = d
		o = K
		goto a
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	l = c
	n = d
	o = K
	goto a
a3:
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aN {
		ce = aN
		goto a8
	}
	cd = aN + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = cd
	ce = cd
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	cf = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eo
	C = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[120])))
	if C == 0 {
		goto av
	}
	cg = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cg {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = cg + 1
a9:
	ep = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[121])))
	ah = m.Env.PyObject_VectorcallMethod(m, eq, b+64, int32(-2147483647), C)
	a = m.M
	ch = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ch {
		goto S
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ci
	if ci != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
S:
	cj = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cj {
		goto T
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ck
	if ck != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
T:
	if ah != 0 {
		goto ba
	}
	r = c
	s = d
	t = 139
	goto b
a4:
	d7 = m.Env.PyObject_GetAttr(m, d, b1)
	a = m.M
	e = d7
	goto a5
U:
	if 1073741823 < aM {
		A = af
		goto x
	}
	b6 = aM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b6
	if b6 != 0 {
		A = af
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	A = af
	goto x
a7:
	b5 = b3 + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = b5
	aM = b5
	af = e
	goto U
a6:
	d9 = m.G26
	if aL != d9 {
		goto bb
	}
	ea = m.G26
	eb = *(*int32)(unsafe.Add(a, uint32(ea)+44))
	ec = m.T0[eb].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	ae = ec
V:
	b4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if ae != 0 {
		aM = b4
		af = ae
		goto U
	}
	aO = b4
	aP = e
	ai = 138
	goto D
bb:
	ed = m.G10
	if aL == ed {
		ee = m.G10
		ef = *(*int32)(unsafe.Add(a, uint32(ee)+44))
		eg = m.T0[ef].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		ae = eg
		goto V
	}
	eh = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[122])))
	ej = m.Env.PyObject_Format(m, e, ei)
	a = m.M
	ae = ej
	goto V
ba:
	cl = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cl {
		O = d
		goto f
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cm
	if cm != 0 {
		O = d
		goto f
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	O = d
	goto f
au:
	cp = ag + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cp
	cq = 138
	if cp != 0 {
		r = c
		s = d
		t = cq
		goto b
	}
	aj = c
	ak = A
	al = d
	am = cq
	goto l
as:
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cs
	ct = 135
	cu = 0
	if cs != 0 {
		r = c
		s = cu
		t = ct
		goto b
	}
	aj = c
	ak = j
	al = cu
	am = ct
	goto l
}
